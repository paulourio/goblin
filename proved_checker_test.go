package goblin_test

import (
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	gb "github.com/paulourio/goblin"
	"github.com/paulourio/goblin/assign"
	"github.com/paulourio/goblin/bench"
	"github.com/paulourio/goblin/internal/formalcheck"
	"github.com/paulourio/goblin/internal/mad"
)

func TestProvedCheckerFailClosedAndOptionOrdering(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	emptyDir := t.TempDir()

	// 1. LP fails closed when lp-check is absent from binDir.
	mLP := gb.NewModel("lp_missing", gb.Minimize)
	x := mLP.AddContVar("x", 0, 10)
	mLP.SetObjective(gb.NewExpr(x.T(2)))
	mLP.AddConstraint("c", gb.Ge(gb.NewExpr(x.T(1)), 3))
	pLP := mLP.Compile()
	resLP, errLP := gb.SolveCompiled(ctx, pLP, gb.WithProvedChecker(emptyDir))
	if !errors.Is(errLP, gb.ErrCertificationFailed) || resLP.Status != gb.StatusNumericalError {
		t.Fatalf("LP missing binDir: status=%v err=%v, want NumericalError + ErrCertificationFailed", resLP.Status, errLP)
	}

	// Option ordering: WithProvedChecker followed by WithCertified(true) keeps proved checker.
	resOrd, errOrd := gb.SolveCompiled(ctx, pLP, gb.WithProvedChecker(emptyDir), gb.WithCertified(true))
	if !errors.Is(errOrd, gb.ErrCertificationFailed) || resOrd.Status != gb.StatusNumericalError {
		t.Fatalf("LP WithProvedChecker+WithCertified(true): status=%v err=%v, want fail-closed", resOrd.Status, errOrd)
	}

	// WithCertified(false) clears WithProvedChecker and restores default uncertified solve.
	resClr, errClr := gb.SolveCompiled(ctx, pLP, gb.WithProvedChecker(emptyDir), gb.WithCertified(false))
	if errClr != nil || resClr.Status != gb.StatusOptimal || math.Abs(resClr.Objective-6) > 1e-6 {
		t.Fatalf("LP WithProvedChecker+WithCertified(false): status=%v obj=%g err=%v", resClr.Status, resClr.Objective, errClr)
	}

	// 2. MILP fails closed when vipr-check is absent.
	mMIP := gb.NewModel("mip_missing", gb.Minimize)
	b0 := mMIP.AddBinaryVar("b0")
	b1 := mMIP.AddBinaryVar("b1")
	mMIP.SetObjective(gb.NewExpr(b0.T(2), b1.T(3)))
	mMIP.AddConstraint("c", gb.Ge(gb.NewExpr(b0.T(1), b1.T(1)), 1))
	pMIP := mMIP.Compile()
	resMIP, errMIP := gb.SolveCompiled(ctx, pMIP, gb.WithProvedChecker(emptyDir))
	if !errors.Is(errMIP, gb.ErrCertificationFailed) || resMIP.Status != gb.StatusNumericalError {
		t.Fatalf("MILP missing binDir: status=%v err=%v, want NumericalError + ErrCertificationFailed", resMIP.Status, errMIP)
	}

	// 3. Combinatorial MAD fails closed when mad-check is absent.
	probMAD := mad.Problem{
		Groups:    2,
		Baselines: [][]float64{{0, 0}, {0, 0}},
		Items:     [][]float64{{1, 3}, {2, 4}},
	}
	if _, err := mad.Solve(ctx, probMAD, mad.WithProvedChecker(emptyDir)); !errors.Is(err, mad.ErrCertificationFailed) {
		t.Fatalf("mad.Solve missing binDir: err=%v, want ErrCertificationFailed", err)
	}
	mMAD, err := bench.BuildMADModel(probMAD)
	if err != nil {
		t.Fatalf("BuildMADModel: %v", err)
	}
	resMAD, errMAD := mMAD.Solve(ctx, gb.WithProvedChecker(emptyDir))
	if !errors.Is(errMAD, gb.ErrCertificationFailed) || resMAD.Status != gb.StatusNumericalError {
		t.Fatalf("Model.Solve(MAD) missing binDir: status=%v err=%v, want fail-closed", resMAD.Status, errMAD)
	}

	// 4. LSAP fails closed when lsap-check is absent.
	if _, err := assign.LinearSum(ctx, [][]float64{{1, 2}, {3, 1}}, assign.Minimize, assign.WithProvedChecker(emptyDir)); !errors.Is(err, assign.ErrCertificationFailed) {
		t.Fatalf("assign.LinearSum missing binDir: err=%v, want ErrCertificationFailed", err)
	}
	if _, err := assign.LinearSum(ctx, [][]float64{{1, 2}, {3, 1}}, assign.Minimize, assign.WithProvedChecker(emptyDir), assign.WithCertified(true)); !errors.Is(err, assign.ErrCertificationFailed) {
		t.Fatalf("assign WithProvedChecker+WithCertified(true): err=%v, want ErrCertificationFailed", err)
	}
	ws := assign.AcquireWorkspace(2, 2)
	defer assign.ReleaseWorkspace(ws)
	if _, err := assign.SolveInto(ctx, 2, 2, []float64{1, 2, 3, 1}, assign.Minimize, make([]int, 2), make([]int, 2), ws, assign.WithProvedChecker(emptyDir)); !errors.Is(err, assign.ErrCertificationFailed) {
		t.Fatalf("assign.SolveInto missing binDir: err=%v, want ErrCertificationFailed", err)
	}
}

func TestProvedCheckerMockRejectAndAccept(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("shell mock script test requires POSIX /bin/sh")
	}
	t.Cleanup(formalcheck.ClosePools)

	writeMock := func(dir, name, respLine string) {
		t.Helper()
		script := "#!/bin/sh\nwhile IFS= read -r _; do\n  echo '" + respLine + "'\ndone\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}

	rejectDir := t.TempDir()
	for _, exe := range []string{"lp-check", "vipr-check", "lsap-check", "mad-check"} {
		writeMock(rejectDir, exe, `{"ok":false,"error":"mock reject"}`)
	}

	ctx := t.Context()
	mLP := gb.NewModel("lp_rej", gb.Minimize)
	x := mLP.AddContVar("x", 0, 10)
	mLP.SetObjective(gb.NewExpr(x.T(2)))
	mLP.AddConstraint("c", gb.Ge(gb.NewExpr(x.T(1)), 3))
	if _, err := mLP.Solve(ctx, gb.WithProvedChecker(rejectDir)); !errors.Is(err, gb.ErrCertificationFailed) {
		t.Fatalf("LP mock reject: err=%v, want ErrCertificationFailed", err)
	}

	mMIP := gb.NewModel("mip_rej", gb.Minimize)
	b := mMIP.AddBinaryVar("b")
	mMIP.SetObjective(gb.NewExpr(b.T(2)))
	mMIP.AddConstraint("c", gb.Ge(gb.NewExpr(b.T(1)), 1))
	if _, err := mMIP.Solve(ctx, gb.WithProvedChecker(rejectDir)); !errors.Is(err, gb.ErrCertificationFailed) {
		t.Fatalf("MILP mock reject: err=%v, want ErrCertificationFailed", err)
	}

	if _, err := assign.LinearSum(ctx, [][]float64{{1, 2}, {3, 1}}, assign.Minimize, assign.WithProvedChecker(rejectDir)); !errors.Is(err, assign.ErrCertificationFailed) {
		t.Fatalf("LSAP mock reject: err=%v, want ErrCertificationFailed", err)
	}

	probMAD := mad.Problem{Groups: 1, Baselines: [][]float64{{0, 2}}, Items: [][]float64{{2, 4}}}
	if _, err := mad.Solve(ctx, probMAD, mad.WithProvedChecker(rejectDir)); !errors.Is(err, mad.ErrCertificationFailed) {
		t.Fatalf("MAD mock reject: err=%v, want ErrCertificationFailed", err)
	}

	// Wrong-bound mock must still fail closed even when ok=true.
	badBoundDir := t.TempDir()
	writeMock(badBoundDir, "lp-check", `{"ok":true,"detail":"VERIFIED","mode":"optimal","bound":{"num":"999","den":"1"}}`)
	if _, err := mLP.Solve(ctx, gb.WithProvedChecker(badBoundDir)); !errors.Is(err, gb.ErrCertificationFailed) {
		t.Fatalf("LP wrong-bound mock: err=%v, want ErrCertificationFailed", err)
	}
}

func TestProvedCheckerBinaryDCE(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	tmp := t.TempDir()
	mainPath := filepath.Join(tmp, "main.go")
	binPath := filepath.Join(tmp, "goblin_cert_no_proved")
	src := `package main

import (
	"context"
	"fmt"
	gb "github.com/paulourio/goblin"
	as "github.com/paulourio/goblin/assign"
)

func main() {
	m := gb.NewModel("t", gb.Minimize)
	x := m.AddBinaryVar("x")
	m.AddConstraint("c", gb.Ge(gb.NewExpr(x.T(1)), 1))
	m.SetObjective(gb.NewExpr(x.T(2)))
	res, err := m.Solve(context.Background(), gb.WithCertified(true))
	ares, aerr := as.LinearSum(context.Background(), [][]float64{{1, 2}, {3, 1}}, as.Minimize, as.WithCertified(true))
	fmt.Println(res.Objective, err, ares.Objective, aerr)
}
`
	if err := os.WriteFile(mainPath, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	buildCmd := exec.CommandContext(ctx, "go", "build", "-o", binPath, mainPath)
	buildCmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	nmOut, err := exec.CommandContext(ctx, "go", "tool", "nm", "-size", binPath).CombinedOutput()
	if err != nil {
		t.Fatalf("go tool nm failed: %v\n%s", err, nmOut)
	}
	forbidden := regexp.MustCompile(`(formalcheck|WithProvedChecker|verifyLPWithProvedChecker|verifyMIPWithProvedChecker|certifyLinearSumProved|certifyMADProved|encoding/json)`)
	for line := range strings.SplitSeq(string(nmOut), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 3 && forbidden.MatchString(fields[len(fields)-1]) {
			t.Fatalf("unreferenced proved-checker symbol leaked into pure-Go certified binary: %s", fields[len(fields)-1])
		}
	}
}
