package formalcheck

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestCompactAndParseResponse(t *testing.T) {
	t.Parallel()

	pretty := []byte("{\n  \"mode\": \"safe-bound\",\n  \"msg\": \"line1\\nline2\"\n}\n")
	line, err := CompactJSONLine(pretty)
	if err != nil {
		t.Fatalf("CompactJSONLine failed: %v", err)
	}
	if bytes.ContainsAny(line, "\r\n") {
		t.Fatalf("compacted line still contains newline: %q", line)
	}
	if _, err := CompactJSONLine([]byte(" \n\t ")); err == nil {
		t.Fatal("expected error on whitespace-only payload")
	}

	rawOK := []byte(`{"ok":true,"detail":"VERIFIED","mode":"bound","bound":{"num":"-17","den":"4"},"objective":{"num":"5","den":"1"},"gapTol":{"num":"0","den":"1"},"result":{"gcd":6,"arr":[1,true,null,"x"]}}`)
	resp, err := ParseResponse(rawOK)
	if err != nil {
		t.Fatalf("ParseResponse(ok): %v", err)
	}
	if !resp.OK || resp.Detail != "VERIFIED" || resp.Mode != "bound" || resp.Bound == nil || resp.Objective == nil || resp.GapTol == nil {
		t.Fatalf("unexpected parsed ok response: %+v", resp)
	}
	if resp.Bound.Num != "-17" || resp.Bound.Den != "4" {
		t.Fatalf("Bound = %+v, want -17/4", resp.Bound)
	}
	if resp.Objective.Num != "5" || resp.Objective.Den != "1" {
		t.Fatalf("Objective = %+v, want 5/1", resp.Objective)
	}

	if num, den := FormatDyadicLimbsRat([]uint64{0}, -1074, false); num != "0" || den != "1" {
		t.Fatalf("FormatDyadicLimbsRat(0) = %s/%s, want 0/1", num, den)
	}
	if num, den := FormatDyadicLimbsRat([]uint64{20}, -2, true); num != "-5" || den != "1" {
		t.Fatalf("FormatDyadicLimbsRat(-20*2^-2) = %s/%s, want -5/1", num, den)
	}
	if num, den := FormatDyadicLimbsRat([]uint64{6}, -3, false); num != "3" || den != "4" {
		t.Fatalf("FormatDyadicLimbsRat(6*2^-3) = %s/%s, want 3/4", num, den)
	}
	if num, den := FormatDyadicLimbsRat([]uint64{3}, 64, false); num != "55340232221128654848" || den != "1" {
		t.Fatalf("FormatDyadicLimbsRat(3*2^64) = %s/%s", num, den)
	}

	rawErr := []byte(`{"ok":false,"error":"bad \"cert\""}`)
	errResp, err := ParseResponse(rawErr)
	if err != nil {
		t.Fatalf("ParseResponse(err): %v", err)
	}
	if errResp.OK || errResp.Error != `bad "cert"` {
		t.Fatalf("unexpected parsed error response: %+v", errResp)
	}

	for _, bad := range []string{`{}`, `[]`, `{"detail":"missing ok"}`, `{"ok":true`, `{"ok":true} extra`} {
		if _, err := ParseResponse([]byte(bad)); err == nil {
			t.Fatalf("ParseResponse(%q) unexpectedly succeeded", bad)
		}
	}
}

func TestResolveBinaryAndCallJSONL(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("shell mock script test requires POSIX /bin/sh")
	}

	tmp := t.TempDir()
	if _, err := ResolveBinary(tmp, "missing-check"); err == nil {
		t.Fatal("expected ResolveBinary to fail on missing binary")
	}

	nonExec := filepath.Join(tmp, "nonexec-check")
	if err := os.WriteFile(nonExec, []byte("#!/bin/sh\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveBinary(tmp, "nonexec-check"); err == nil {
		t.Fatal("expected ResolveBinary to fail on non-executable file")
	}

	mockExe := filepath.Join(tmp, "mock-check")
	script := `#!/bin/sh
if [ "$1" != "--jsonl" ]; then
  echo "expected --jsonl" >&2
  exit 2
fi
while IFS= read -r line; do
  case "$line" in
    *sleep*)
      exec sleep 5
      ;;
    *reject*)
      echo '{"ok":false,"error":"rejected by mock"}'
      ;;
    *)
      echo '{"ok":true,"detail":"VERIFIED","mode":"optimal","bound":{"num":"7","den":"2"}}'
      ;;
  esac
done
`
	if err := os.WriteFile(mockExe, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ClosePools)

	resolved, err := ResolveBinary(tmp, "mock-check")
	if err != nil {
		t.Fatalf("ResolveBinary(mock-check): %v", err)
	}

	resp, err := CallJSONL(t.Context(), resolved, nil, []byte(`{"mode":"optimal"}`))
	if err != nil || !resp.OK || resp.Mode != "optimal" || resp.Bound == nil {
		t.Fatalf("CallJSONL(ok) = %+v, %v", resp, err)
	}
	rej, err := CallJSONL(t.Context(), resolved, nil, []byte(`{"mode":"reject"}`))
	if err != nil || rej.OK || rej.Error != "rejected by mock" {
		t.Fatalf("CallJSONL(reject) = %+v, %v", rej, err)
	}

	if !KillOneIdleWorkerForTest(resolved) {
		t.Fatal("expected idle mock worker to kill")
	}
	resp2, err := CallJSONL(t.Context(), resolved, nil, []byte(`{"mode":"optimal"}`))
	if err != nil || !resp2.OK {
		t.Fatalf("CallJSONL after respawn = %+v, %v", resp2, err)
	}

	shortCtx, cancel := context.WithTimeout(t.Context(), 80*time.Millisecond)
	defer cancel()
	if _, err := CallJSONL(shortCtx, resolved, nil, []byte(`{"mode":"sleep"}`)); err == nil {
		t.Fatal("expected context deadline error on slow mock worker")
	}
}
