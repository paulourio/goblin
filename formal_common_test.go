package goblin

import (
	"encoding/json/v2"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"math"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type ratPayload struct {
	Num string `json:"num"`
	Den string `json:"den"`
}

func requireFormalEnv(tb testing.TB) {
	tb.Helper()
	if os.Getenv("GOBLIN_FORMAL") != "1" {
		tb.Skip("set GOBLIN_FORMAL=1 to run Lean 4 Prove Lane checks")
	}
}

func findFormalDir(tb testing.TB) string {
	tb.Helper()
	dir, err := os.Getwd()
	if err != nil {
		tb.Fatalf("resolve working directory: %v", err)
	}
	for {
		lakefile := filepath.Join(dir, "formal", "lakefile.toml")
		if info, statErr := os.Stat(lakefile); statErr == nil && !info.IsDir() {
			return filepath.Join(dir, "formal")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			tb.Fatalf("locate formal/lakefile.toml from %s", dir)
		}
		dir = parent
	}
}

func locateLakeBinary(tb testing.TB) string {
	tb.Helper()
	if p, err := exec.LookPath("lake"); err == nil {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		tb.Fatalf("locate lake binary and user home directory: %v", err)
	}
	candidate := filepath.Join(home, ".elan", "bin", "lake")
	if _, statErr := os.Stat(candidate); statErr != nil {
		tb.Fatalf("lake binary not found in PATH or %s: %v", candidate, statErr)
	}
	return candidate
}

func formalExe(tb testing.TB, exeName string) string {
	tb.Helper()
	formalDir := findFormalDir(tb)
	binName := exeName
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(formalDir, ".lake", "build", "bin", binName)
	if info, err := os.Stat(binPath); err == nil && !info.IsDir() {
		return binPath
	}

	lakePath := locateLakeBinary(tb)
	var cmd *exec.Cmd
	if flockPath, err := exec.LookPath("flock"); err == nil {
		lockPath := filepath.Join(os.TempDir(), "goblin-formal-lake.lock")
		cmd = exec.CommandContext(tb.Context(), flockPath, lockPath, lakePath, "build", exeName)
	} else {
		cmd = exec.CommandContext(tb.Context(), lakePath, "build", exeName)
	}
	cmd.Dir = formalDir
	cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(lakePath)+string(os.PathListSeparator)+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err != nil {
		tb.Fatalf("lake build %s failed: %v\n%s", exeName, err, out)
	}
	if _, err := os.Stat(binPath); err != nil {
		tb.Fatalf("built binary missing at %s: %v", binPath, err)
	}
	return binPath
}

func bigRatToPayload(r *big.Rat) ratPayload {
	if r == nil {
		return ratPayload{Num: "0", Den: "1"}
	}
	return ratPayload{
		Num: r.Num().String(),
		Den: r.Denom().String(),
	}
}

func float64ToPayload(v float64) (ratPayload, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return ratPayload{}, fmt.Errorf("non-finite float64 %v", v)
	}
	r := new(big.Rat).SetFloat64(v)
	if r == nil {
		return ratPayload{}, fmt.Errorf("convert float64 %v to rational failed", v)
	}
	return bigRatToPayload(r), nil
}

func int64ToPayload(v int64) ratPayload {
	return ratPayload{
		Num: strconv.FormatInt(v, 10),
		Den: "1",
	}
}

func TestFormalCommonRatPayload(t *testing.T) {
	t.Parallel()

	pInt := int64ToPayload(-42)
	if pInt.Num != "-42" || pInt.Den != "1" {
		t.Fatalf("unexpected int64 payload: %+v", pInt)
	}

	// Verify exact dyadic encoding for 0.1 without 64-bit truncation.
	pFloat, err := float64ToPayload(0.1)
	if err != nil {
		t.Fatalf("float64ToPayload(0.1) failed: %v", err)
	}
	if pFloat.Num != "3602879701896397" || pFloat.Den != "36028797018963968" {
		t.Fatalf("unexpected 0.1 dyadic payload: %+v", pFloat)
	}

	// Verify >64-bit rational serialization via big.Rat.
	bigNum, ok := new(big.Int).SetString("123456789012345678901234567890", 10)
	if !ok {
		t.Fatal("failed to parse large integer")
	}
	pBig := bigRatToPayload(new(big.Rat).SetFrac(bigNum, big.NewInt(7)))
	raw, err := json.Marshal(pBig)
	if err != nil {
		t.Fatalf("json.Marshal(ratPayload) failed: %v", err)
	}
	var decoded ratPayload
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal(ratPayload) failed: %v", err)
	}
	if decoded != pBig {
		t.Fatalf("round-trip mismatch: got %+v, want %+v", decoded, pBig)
	}

	if _, err := float64ToPayload(math.Inf(1)); err == nil {
		t.Fatal("expected error for +Inf")
	}
	if _, err := float64ToPayload(math.NaN()); err == nil {
		t.Fatal("expected error for NaN")
	}

	t.Run("FormalExeSmoke", func(t *testing.T) {
		t.Parallel()
		requireFormalEnv(t)
		exe := formalExe(t, "lp-check")
		cmd := exec.CommandContext(t.Context(), exe)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s failed: %v\n%s", exe, err, out)
		}
	})
}

// formalEnvName is the variable that turns on the Lean checks, spelled in two parts so that
// formalModeTests, which rejects the whole literal outside os.Getenv and os.LookupEnv, can name it.
const formalEnvName = "GOBLIN_" + "FORMAL"

// formalGatedPackages lists the package directories whose tests the gates run in formal mode:
// scripts/pre-commit.sh, .github/workflows/ci.yml, and scripts/verify_formal.sh all run
// ^TestFormal over . and ./assign with the variable set, beside the Fuzz seed corpora.
var formalGatedPackages = map[string]bool{".": true, "assign": true}

// TestFormalModeTestsCarryTheFormalPrefix guards the rule by which every gate selects the tests
// that need Lean: a test that reads the variable, in its own body or through any helper in its
// package's test files, is named TestFormal* or is a Fuzz target, and only the packages in
// formalGatedPackages hold such tests. A formal-mode test named otherwise passes every gate
// without running its Lean checks.
func TestFormalModeTestsCarryTheFormalPrefix(t *testing.T) {
	found := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		if path != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata" || d.Name() == "third_party" || d.Name() == "formal") {
			return filepath.SkipDir
		}
		gated, stray, err := formalModeTests(path)
		if err != nil {
			return err
		}
		found += len(gated)
		for _, pos := range stray {
			t.Errorf("%s: %s outside os.Getenv and os.LookupEnv, where this check cannot follow it", pos, formalEnvName)
		}
		for _, name := range gated {
			switch {
			case !formalGatedPackages[path]:
				t.Errorf("%s: %s reads %s, but no gate runs this package in formal mode", path, name, formalEnvName)
			case !strings.HasPrefix(name, "TestFormal") && !strings.HasPrefix(name, "Fuzz"):
				t.Errorf("%s: %s reads %s but is not named TestFormal*, so no gate runs it in formal mode", path, name, formalEnvName)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found == 0 {
		t.Fatalf("no test reads %s, so this check no longer recognizes how tests read it", formalEnvName)
	}
}

// formalModeTests parses the test files of the package in dir and returns its Test and Fuzz
// functions that read the formal variable, directly or through the functions and package-level
// variables of those files that they name, and the positions of any literal of the variable's
// name that os.Getenv or os.LookupEnv does not read. Names resolve by package: a bare name to the
// file's own package, and pkg.Name to the imported package of that directory, while x.Name may be
// any method of that name.
func formalModeTests(dir string) (gated, stray []string, err error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if err != nil || len(paths) == 0 {
		return nil, nil, err
	}
	type decl struct {
		name    string
		node    ast.Node
		pkg     string
		imports map[string]string
		target  bool
	}
	fset := token.NewFileSet()
	var decls []*decl
	named := map[string][]*decl{}   // "pkg.name" -> functions and package-level variables
	methods := map[string][]*decl{} // "name" -> methods of any receiver
	reads := map[*ast.BasicLit]bool{}
	var lits []*ast.BasicLit
	for _, path := range paths {
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, nil, err
		}
		pkg := f.Name.Name
		imports := map[string]string{}
		for _, im := range f.Imports {
			ip, _ := strconv.Unquote(im.Path.Value)
			alias := filepath.Base(ip)
			if im.Name != nil {
				alias = im.Name.Name
			}
			imports[alias] = filepath.Base(ip)
		}
		add := func(d *decl, method bool) {
			decls = append(decls, d)
			if method {
				methods[d.name] = append(methods[d.name], d)
			} else {
				named[d.pkg+"."+d.name] = append(named[d.pkg+"."+d.name], d)
			}
		}
		for _, dc := range f.Decls {
			switch dc := dc.(type) {
			case *ast.FuncDecl:
				if dc.Body == nil {
					continue
				}
				n := dc.Name.Name
				target := dc.Recv == nil && (strings.HasPrefix(n, "Test") || strings.HasPrefix(n, "Fuzz")) && len(dc.Type.Params.List) == 1
				add(&decl{name: n, node: dc.Body, pkg: pkg, imports: imports, target: target}, dc.Recv != nil)
			case *ast.GenDecl:
				for _, sp := range dc.Specs {
					if vs, ok := sp.(*ast.ValueSpec); ok {
						for k, id := range vs.Names {
							if k < len(vs.Values) {
								add(&decl{name: id.Name, node: vs.Values[k], pkg: pkg, imports: imports}, false)
							}
						}
					}
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BasicLit:
				if v, err := strconv.Unquote(n.Value); n.Kind == token.STRING && err == nil && v == formalEnvName {
					lits = append(lits, n)
				}
			case *ast.CallExpr:
				if sel, ok := n.Fun.(*ast.SelectorExpr); ok && len(n.Args) > 0 {
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == "os" && (sel.Sel.Name == "Getenv" || sel.Sel.Name == "LookupEnv") {
						if lit, ok := n.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING && lit.Value == strconv.Quote(formalEnvName) {
							reads[lit] = true
						}
					}
				}
			}
			return true
		})
	}
	for _, lit := range lits {
		if !reads[lit] {
			stray = append(stray, fset.Position(lit.Pos()).String())
		}
	}
	readers := map[*decl][]*decl{}
	reach := map[*decl]bool{}
	var work []*decl
	for _, d := range decls {
		direct := false
		seen := map[*decl]bool{}
		ast.Inspect(d.node, func(n ast.Node) bool {
			var refs []*decl
			switch n := n.(type) {
			case *ast.BasicLit:
				direct = direct || reads[n]
			case *ast.Ident:
				refs = named[d.pkg+"."+n.Name]
			case *ast.SelectorExpr:
				if id, ok := n.X.(*ast.Ident); ok && d.imports[id.Name] != "" {
					refs = named[d.imports[id.Name]+"."+n.Sel.Name]
				} else {
					refs = methods[n.Sel.Name]
				}
			}
			for _, r := range refs {
				if r != d && !seen[r] {
					seen[r] = true
					readers[r] = append(readers[r], d)
				}
			}
			return true
		})
		if direct {
			reach[d] = true
			work = append(work, d)
		}
	}
	for len(work) > 0 {
		d := work[len(work)-1]
		work = work[:len(work)-1]
		for _, r := range readers[d] {
			if !reach[r] {
				reach[r] = true
				work = append(work, r)
			}
		}
	}
	for _, d := range decls {
		if d.target && reach[d] {
			gated = append(gated, d.name)
		}
	}
	return gated, stray, nil
}
