// Package formalcheck manages a bounded pool of persistent Lean 4 checker CLI
// subprocesses communicating over line-delimited JSON (--jsonl).
package formalcheck

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

const (
	maxWorkersPerExe = 4
	scannerInitBuf   = 64 * 1024
	scannerMaxBuf    = 32 * 1024 * 1024
)

// RatJSON encodes an exact rational numerator/denominator pair emitted by Lean checkers.
type RatJSON struct {
	Num string `json:"num"`
	Den string `json:"den"`
}

// Response represents one JSONL response line from a proved Lean checker CLI.
type Response struct {
	OK        bool
	Detail    string
	Mode      string
	Error     string
	Bound     *RatJSON
	Objective *RatJSON
	GapTol    *RatJSON
	Raw       []byte
}

// ResolveBinary resolves exeName from binDir (when non-empty), from GOBLIN_FORMAL_BIN_DIR
// (when binDir is empty and the environment variable is set), or from PATH.
func ResolveBinary(binDir, exeName string) (string, error) {
	if exeName == "" || strings.ContainsAny(exeName, `/\`) {
		return "", fmt.Errorf("formalcheck: invalid executable name %q", exeName)
	}
	dir := strings.TrimSpace(binDir)
	if dir == "" {
		dir = strings.TrimSpace(os.Getenv("GOBLIN_FORMAL_BIN_DIR"))
	}
	if dir != "" {
		cand := filepath.Join(filepath.Clean(dir), exeName)
		//nolint:gosec // G703: binDir is a caller-supplied directory for proved Lean checker binaries.
		info, err := os.Stat(cand)
		if err != nil {
			return "", fmt.Errorf("formalcheck: checker %q not found in %q: %w", exeName, dir, err)
		}
		if info.IsDir() {
			return "", fmt.Errorf("formalcheck: checker path %q is a directory", cand)
		}
		if info.Mode()&0o111 == 0 {
			return "", fmt.Errorf("formalcheck: checker %q is not executable", cand)
		}
		if abs, absErr := filepath.Abs(cand); absErr == nil {
			return abs, nil
		}
		return cand, nil
	}
	found, err := exec.LookPath(exeName)
	if err != nil {
		return "", fmt.Errorf("formalcheck: checker %q not found on PATH: %w", exeName, err)
	}
	return found, nil
}

// CompactJSONLine ensures raw is a single non-empty JSON line with no embedded newlines.
func CompactJSONLine(raw []byte) ([]byte, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, errors.New("formalcheck: empty JSONL request payload")
	}
	if bytes.IndexByte(trimmed, '\n') < 0 && bytes.IndexByte(trimmed, '\r') < 0 {
		return trimmed, nil
	}
	out := make([]byte, 0, len(trimmed))
	inStr := false
	escaped := false
	for _, b := range trimmed {
		if inStr {
			if b == '\n' || b == '\r' {
				return nil, errors.New("formalcheck: raw newline inside JSON string literal")
			}
			out = append(out, b)
			if escaped {
				escaped = false
			} else if b == '\\' {
				escaped = true
			} else if b == '"' {
				inStr = false
			}
			continue
		}
		switch b {
		case ' ', '\t', '\r', '\n':
			continue
		case '"':
			inStr = true
			out = append(out, b)
		default:
			out = append(out, b)
		}
	}
	if inStr || len(out) == 0 {
		return nil, errors.New("formalcheck: malformed JSONL request payload")
	}
	return out, nil
}

type jsonlWorker struct {
	cmd    *exec.Cmd
	cancel context.CancelFunc
	stdin  *bufio.Writer
	inPipe interface{ Close() error }
	stdout *bufio.Scanner
	stderr *bytes.Buffer
}

func (w *jsonlWorker) close() {
	if w == nil {
		return
	}
	if w.inPipe != nil {
		_ = w.inPipe.Close()
	}
	if w.cancel != nil {
		w.cancel()
	}
	if w.cmd != nil {
		_ = w.cmd.Wait()
	}
}

func (w *jsonlWorker) kill() {
	if w == nil {
		return
	}
	if w.cancel != nil {
		w.cancel()
	}
	if w.cmd != nil && w.cmd.Process != nil {
		_ = w.cmd.Process.Kill()
	}
}

type exePool struct {
	binPath   string
	extraArgs []string
	sem       chan struct{}
	idle      chan *jsonlWorker
}

var (
	poolsMu    sync.Mutex
	pools      map[string]*exePool
	spawnCount atomic.Int64
)

// SpawnCount reports how many persistent checker worker processes have been started.
func SpawnCount() int64 {
	return spawnCount.Load()
}

func workerParentContext(baseCtx context.Context) context.Context {
	if baseCtx != nil {
		return context.WithoutCancel(baseCtx)
	}
	return context.Background()
}

func spawnWorker(baseCtx context.Context, binPath string, extraArgs ...string) (*jsonlWorker, error) {
	ctx, cancel := context.WithCancel(workerParentContext(baseCtx))
	args := make([]string, 0, len(extraArgs)+1)
	args = append(args, extraArgs...)
	args = append(args, "--jsonl")
	//nolint:gosec // G204: binPath is a resolved proved checker executable path.
	cmd := exec.CommandContext(ctx, binPath, args...)
	inPipe, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("formalcheck: stdin pipe for %s: %w", binPath, err)
	}
	outPipe, err := cmd.StdoutPipe()
	if err != nil {
		_ = inPipe.Close()
		cancel()
		return nil, fmt.Errorf("formalcheck: stdout pipe for %s: %w", binPath, err)
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf
	if err := cmd.Start(); err != nil {
		_ = inPipe.Close()
		_ = outPipe.Close()
		cancel()
		return nil, fmt.Errorf("formalcheck: start %s %v: %w", binPath, args, err)
	}
	spawnCount.Add(1)
	scanner := bufio.NewScanner(outPipe)
	scanner.Buffer(make([]byte, scannerInitBuf), scannerMaxBuf)
	return &jsonlWorker{
		cmd:    cmd,
		cancel: cancel,
		stdin:  bufio.NewWriterSize(inPipe, scannerInitBuf),
		inPipe: inPipe,
		stdout: scanner,
		stderr: &stderrBuf,
	}, nil
}

func (w *jsonlWorker) roundTrip(ctx context.Context, line []byte) ([]byte, error) {
	var doneCh chan struct{}
	if ctx != nil && ctx.Done() != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		doneCh = make(chan struct{})
		go func() {
			select {
			case <-ctx.Done():
				w.kill()
			case <-doneCh:
			}
		}()
		defer close(doneCh)
	}

	if _, err := w.stdin.Write(line); err != nil {
		if ctx != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	if err := w.stdin.WriteByte('\n'); err != nil {
		if ctx != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	if err := w.stdin.Flush(); err != nil {
		if ctx != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	if !w.stdout.Scan() {
		if ctx != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		scanErr := w.stdout.Err()
		if scanErr == nil {
			scanErr = errors.New("unexpected EOF from checker stdout")
		}
		return nil, fmt.Errorf("%w (stderr: %s)", scanErr, strings.TrimSpace(w.stderr.String()))
	}
	raw := w.stdout.Bytes()
	cp := make([]byte, len(raw))
	copy(cp, raw)
	return cp, nil
}

func poolKey(binPath string, extraArgs []string) string {
	if len(extraArgs) == 0 {
		return binPath
	}
	return binPath + "\x00" + strings.Join(extraArgs, "\x00")
}

func getPool(binPath string, extraArgs []string) *exePool {
	key := poolKey(binPath, extraArgs)
	poolsMu.Lock()
	defer poolsMu.Unlock()
	if pools == nil {
		pools = make(map[string]*exePool)
	}
	if p, ok := pools[key]; ok {
		return p
	}
	argsCopy := make([]string, len(extraArgs))
	copy(argsCopy, extraArgs)
	p := &exePool{
		binPath:   binPath,
		extraArgs: argsCopy,
		sem:       make(chan struct{}, maxWorkersPerExe),
		idle:      make(chan *jsonlWorker, maxWorkersPerExe),
	}
	pools[key] = p
	return p
}

// CallJSONL sends one JSON request line to a persistent `<binPath> [extraArgs...] --jsonl`
// worker process, auto-respawning once if an idle worker pipe breaks.
func CallJSONL(ctx context.Context, binPath string, extraArgs []string, payload []byte) (Response, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return Response{}, err
		}
	}
	line, err := CompactJSONLine(payload)
	if err != nil {
		return Response{}, err
	}
	p := getPool(binPath, extraArgs)

	if ctx != nil && ctx.Done() != nil {
		select {
		case p.sem <- struct{}{}:
		case <-ctx.Done():
			return Response{}, ctx.Err()
		}
	} else {
		p.sem <- struct{}{}
	}
	defer func() { <-p.sem }()

	var w *jsonlWorker
	select {
	case w = <-p.idle:
	default:
		w, err = spawnWorker(ctx, p.binPath, p.extraArgs...)
		if err != nil {
			return Response{}, err
		}
	}

	respBytes, ioErr := w.roundTrip(ctx, line)
	if ioErr != nil {
		w.close()
		if ctx != nil && ctx.Err() != nil {
			return Response{}, ctx.Err()
		}
		w, err = spawnWorker(ctx, p.binPath, p.extraArgs...)
		if err != nil {
			return Response{}, fmt.Errorf("formalcheck: respawn after %w: %w", ioErr, err)
		}
		respBytes, ioErr = w.roundTrip(ctx, line)
		if ioErr != nil {
			w.close()
			if ctx != nil && ctx.Err() != nil {
				return Response{}, ctx.Err()
			}
			return Response{}, fmt.Errorf("formalcheck: retry roundTrip failed: %w", ioErr)
		}
	}

	resp, parseErr := ParseResponse(respBytes)
	if parseErr != nil {
		w.close()
		return Response{}, fmt.Errorf("formalcheck: parse checker response %q: %w", respBytes, parseErr)
	}

	p.idle <- w
	return resp, nil
}

// ClosePools shuts down all pooled Lean checker subprocesses.
func ClosePools() {
	poolsMu.Lock()
	defer poolsMu.Unlock()
	for name, p := range pools {
		for {
			select {
			case w := <-p.idle:
				w.close()
			default:
				delete(pools, name)
				goto nextPool
			}
		}
	nextPool:
	}
}

// KillOneIdleWorkerForTest terminates one idle worker process in the pool for binPath
// so tests can verify broken-pipe respawn handling.
func KillOneIdleWorkerForTest(binPath string, extraArgs ...string) bool {
	key := poolKey(binPath, extraArgs)
	poolsMu.Lock()
	p := pools[key]
	poolsMu.Unlock()
	if p == nil {
		return false
	}
	select {
	case w := <-p.idle:
		if w.cmd != nil && w.cmd.Process != nil {
			_ = w.cmd.Process.Kill()
			_ = w.cmd.Wait()
		}
		p.idle <- w
		return true
	default:
		return false
	}
}

// ParseResponse decodes one JSONL response object from a Lean checker without reflection.
func ParseResponse(raw []byte) (Response, error) {
	sc := respScanner{b: raw}
	sc.skipWS()
	if !sc.consume('{') {
		return Response{}, errors.New("expected JSON object")
	}
	resp := Response{Raw: raw}
	hasOK := false
	sc.skipWS()
	if sc.consume('}') {
		return Response{}, errors.New("missing required 'ok' field")
	}
	for {
		sc.skipWS()
		key, err := sc.parseString()
		if err != nil {
			return Response{}, err
		}
		sc.skipWS()
		if !sc.consume(':') {
			return Response{}, fmt.Errorf("expected ':' after key %q", key)
		}
		sc.skipWS()
		switch key {
		case "ok":
			v, err := sc.parseBool()
			if err != nil {
				return Response{}, err
			}
			resp.OK = v
			hasOK = true
		case "detail":
			s, err := sc.parseOptString()
			if err != nil {
				return Response{}, err
			}
			resp.Detail = s
		case "mode":
			s, err := sc.parseOptString()
			if err != nil {
				return Response{}, err
			}
			resp.Mode = s
		case "error":
			s, err := sc.parseOptString()
			if err != nil {
				return Response{}, err
			}
			resp.Error = s
		case "bound":
			r, err := sc.parseOptRat()
			if err != nil {
				return Response{}, err
			}
			resp.Bound = r
		case "objective":
			r, err := sc.parseOptRat()
			if err != nil {
				return Response{}, err
			}
			resp.Objective = r
		case "gapTol":
			r, err := sc.parseOptRat()
			if err != nil {
				return Response{}, err
			}
			resp.GapTol = r
		default:
			if err := sc.skipValue(); err != nil {
				return Response{}, err
			}
		}
		sc.skipWS()
		if sc.consume(',') {
			continue
		}
		if sc.consume('}') {
			break
		}
		return Response{}, errors.New("expected ',' or '}' in response object")
	}
	sc.skipWS()
	if sc.pos != len(sc.b) {
		return Response{}, errors.New("trailing bytes after JSON object")
	}
	if !hasOK {
		return Response{}, errors.New("missing required 'ok' field")
	}
	return resp, nil
}

type respScanner struct {
	b   []byte
	pos int
}

func (s *respScanner) skipWS() {
	for s.pos < len(s.b) {
		switch s.b[s.pos] {
		case ' ', '\t', '\r', '\n':
			s.pos++
		default:
			return
		}
	}
}

func (s *respScanner) consume(ch byte) bool {
	if s.pos < len(s.b) && s.b[s.pos] == ch {
		s.pos++
		return true
	}
	return false
}

func (s *respScanner) consumeLiteral(lit string) bool {
	if len(s.b)-s.pos < len(lit) {
		return false
	}
	if string(s.b[s.pos:s.pos+len(lit)]) == lit {
		s.pos += len(lit)
		return true
	}
	return false
}

func (s *respScanner) parseBool() (bool, error) {
	if s.consumeLiteral("true") {
		return true, nil
	}
	if s.consumeLiteral("false") {
		return false, nil
	}
	return false, errors.New("expected boolean")
}

func (s *respScanner) parseOptString() (string, error) {
	if s.consumeLiteral("null") {
		return "", nil
	}
	return s.parseString()
}

func (s *respScanner) parseString() (string, error) {
	if !s.consume('"') {
		return "", errors.New("expected string")
	}
	start := s.pos
	hasEscape := false
	for s.pos < len(s.b) {
		ch := s.b[s.pos]
		if ch == '"' {
			raw := s.b[start:s.pos]
			s.pos++
			if !hasEscape {
				return string(raw), nil
			}
			unq, err := strconv.Unquote(`"` + string(raw) + `"`)
			if err != nil {
				return "", fmt.Errorf("invalid escaped string: %w", err)
			}
			return unq, nil
		}
		if ch == '\\' {
			hasEscape = true
			s.pos += 2
			continue
		}
		if ch < 0x20 {
			return "", errors.New("control character in string")
		}
		s.pos++
	}
	return "", errors.New("unterminated string")
}

func (s *respScanner) parseOptRat() (*RatJSON, error) {
	if s.consumeLiteral("null") {
		return nil, nil
	}
	if !s.consume('{') {
		return nil, errors.New("expected rational object")
	}
	var out RatJSON
	hasNum, hasDen := false, false
	s.skipWS()
	if s.consume('}') {
		return nil, errors.New("empty rational object")
	}
	for {
		s.skipWS()
		key, err := s.parseString()
		if err != nil {
			return nil, err
		}
		s.skipWS()
		if !s.consume(':') {
			return nil, errors.New("expected ':' in rational object")
		}
		s.skipWS()
		val, err := s.parseString()
		if err != nil {
			return nil, err
		}
		switch key {
		case "num":
			out.Num = val
			hasNum = true
		case "den":
			out.Den = val
			hasDen = true
		}
		s.skipWS()
		if s.consume(',') {
			continue
		}
		if s.consume('}') {
			break
		}
		return nil, errors.New("expected ',' or '}' in rational object")
	}
	if !hasNum || !hasDen {
		return nil, errors.New("rational object missing num or den")
	}
	return &out, nil
}

func (s *respScanner) skipValue() error {
	s.skipWS()
	if s.pos >= len(s.b) {
		return errors.New("unexpected end of JSON")
	}
	switch s.b[s.pos] {
	case '"':
		_, err := s.parseString()
		return err
	case '{':
		s.pos++
		s.skipWS()
		if s.consume('}') {
			return nil
		}
		for {
			s.skipWS()
			if _, err := s.parseString(); err != nil {
				return err
			}
			s.skipWS()
			if !s.consume(':') {
				return errors.New("expected ':' in skipped object")
			}
			if err := s.skipValue(); err != nil {
				return err
			}
			s.skipWS()
			if s.consume(',') {
				continue
			}
			if s.consume('}') {
				return nil
			}
			return errors.New("expected ',' or '}' in skipped object")
		}
	case '[':
		s.pos++
		s.skipWS()
		if s.consume(']') {
			return nil
		}
		for {
			if err := s.skipValue(); err != nil {
				return err
			}
			s.skipWS()
			if s.consume(',') {
				continue
			}
			if s.consume(']') {
				return nil
			}
			return errors.New("expected ',' or ']' in skipped array")
		}
	case 't':
		if s.consumeLiteral("true") {
			return nil
		}
		return errors.New("invalid literal")
	case 'f':
		if s.consumeLiteral("false") {
			return nil
		}
		return errors.New("invalid literal")
	case 'n':
		if s.consumeLiteral("null") {
			return nil
		}
		return errors.New("invalid literal")
	default:
		start := s.pos
		for s.pos < len(s.b) {
			c := s.b[s.pos]
			if (c >= '0' && c <= '9') || c == '-' || c == '+' || c == '.' || c == 'e' || c == 'E' {
				s.pos++
				continue
			}
			break
		}
		if s.pos == start {
			return fmt.Errorf("unexpected token %q", s.b[s.pos])
		}
		return nil
	}
}
