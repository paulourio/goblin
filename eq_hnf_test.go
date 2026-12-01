package goblin_test

import (
	"math"
	"math/big"
	"math/rand/v2"
	"testing"
	"time"

	gb "github.com/paulourio/goblin"
)

func buildR5UnboundedLPModel() *gb.Model {
	inf := math.Inf(1)
	m := gb.NewModel("r5_lp_unbounded_int_infeasible", gb.Maximize)
	x0 := m.AddIntVar("x0", -inf, inf)
	x1 := m.AddIntVar("x1", -inf, -1)
	x2 := m.AddIntVar("x2", -inf, inf)
	m.SetObjective(gb.NewExpr(x0.T(-3), x1.T(1), x2.T(-2)))
	m.AddConstraint("r0", gb.NewExpr(x0.T(-2), x1.T(2), x2.T(3)).Eq(2))
	m.AddConstraint("r1", gb.NewExpr(x0.T(2), x1.T(3), x2.T(1)).Le(-2))
	m.AddConstraint("r2", gb.NewExpr(x0.T(-2), x1.T(2), x2.T(1)).Eq(4))
	return m
}

func buildR5BoundedLPModel() *gb.Model {
	inf := math.Inf(1)
	m := gb.NewModel("r5_lp_bounded_int_infeasible", gb.Maximize)
	x0 := m.AddIntVar("x0", -inf, inf)
	x1 := m.AddIntVar("x1", -inf, 4)
	x2 := m.AddIntVar("x2", -inf, inf)
	m.SetObjective(gb.NewExpr(x0.T(2), x1.T(1), x2.T(-3)))
	m.AddConstraint("r0", gb.NewExpr(x1.T(3), x2.T(3)).Eq(3))
	m.AddConstraint("r1", gb.NewExpr(x0.T(-3), x1.T(2), x2.T(-1)).Eq(3))
	m.AddConstraint("r2", gb.NewExpr(x0.T(-2), x1.T(2)).Ge(-1))
	return m
}

func assertInfeasibleAllModes(t *testing.T, p *gb.CompiledProblem) {
	t.Helper()
	ctx := t.Context()

	modes := []struct {
		name      string
		presolve  bool
		trace     bool
		certified bool
	}{
		{"default_pre_on", true, false, false},
		{"default_pre_off", false, false, false},
		{"vipr_pre_on", true, true, false},
		{"vipr_pre_off", false, true, false},
		{"certified_pre_on", true, false, true},
		{"certified_pre_off", false, false, true},
	}

	for _, mc := range modes {
		opts := []gb.Option{
			gb.WithPresolve(mc.presolve),
			gb.WithTimeLimit(5 * time.Second),
		}
		var tr *gb.VIPRTrace
		var wit gb.CertifiedWitness
		if mc.trace {
			tr = &gb.VIPRTrace{}
			opts = append(opts, gb.WithVIPRTrace(tr))
		}
		if mc.certified {
			opts = append(opts, gb.WithCertified(true), gb.WithCertifiedWitness(&wit))
		}
		res, err := gb.SolveCompiled(ctx, p, opts...)
		if err != nil {
			t.Fatalf("%s: SolveCompiled error: %v", mc.name, err)
		}
		if res.Status != gb.StatusInfeasible {
			t.Fatalf("%s: status = %v, want StatusInfeasible (nodes=%d iters=%d)",
				mc.name, res.Status, res.Nodes, res.Iterations)
		}
		if mc.trace {
			if tr.Mode() != "infeasible" {
				t.Fatalf("%s: VIPRTrace.Mode() = %q, want %q", mc.name, tr.Mode(), "infeasible")
			}
			vOpt := gb.DefaultOptions()
			vOpt.EnablePresolve = mc.presolve
			if err := gb.VerifyVIPRTrace(p, tr, res, vOpt); err != nil {
				t.Fatalf("%s: VerifyVIPRTrace failed: %v", mc.name, err)
			}
			raw, err := tr.MarshalVIPRJSON()
			if err != nil {
				t.Fatalf("%s: MarshalVIPRJSON failed: %v", mc.name, err)
			}
			if formalFuzzEnabled() {
				if err := checkFormalVIPRSerializedResult(t, mc.name, p, res, tr, raw, 0, 0); err != nil {
					t.Fatalf("%s: formal vipr-check failed: %v", mc.name, err)
				}
			}
		}
		if mc.certified {
			if wit.Status != gb.StatusInfeasible {
				t.Fatalf("%s: CertifiedWitness.Status = %v, want StatusInfeasible", mc.name, wit.Status)
			}
		}
	}
}

func TestFormalR5FreeIntegerInfeasibleModels(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		build func() *gb.Model
	}{
		{"lp_unbounded", buildR5UnboundedLPModel},
		{"lp_bounded", buildR5BoundedLPModel},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertInfeasibleAllModes(t, tc.build().Compile())
		})
	}
}

func TestFormalMultiRowIntEqHNFEdgeCases(t *testing.T) {
	t.Parallel()
	inf := math.Inf(1)

	infeasCases := []struct {
		name  string
		build func() *gb.Model
	}{
		{
			// Row HNF leaves both rows unchanged (pivots 2 on x0 and x1),
			// whereas Column HNF detects r0 - r1: 2(x0 - x1) = 1.
			name: "column_hnf_needed",
			build: func() *gb.Model {
				m := gb.NewModel("col_hnf", gb.Minimize)
				x0 := m.AddIntVar("x0", -inf, inf)
				x1 := m.AddIntVar("x1", -inf, inf)
				x2 := m.AddIntVar("x2", -inf, inf)
				m.SetObjective(gb.NewExpr(x0.T(1)))
				m.AddConstraint("r0", gb.NewExpr(x0.T(2), x2.T(1)).Eq(1))
				m.AddConstraint("r1", gb.NewExpr(x1.T(2), x2.T(1)).Eq(0))
				return m
			},
		},
		{
			// Every 2-row pair is integer-feasible, but r0 - r1 + r2 yields 2x0 + 2x3 = 1.
			name: "three_row_chained_gcd",
			build: func() *gb.Model {
				m := gb.NewModel("three_row_gcd", gb.Minimize)
				x0 := m.AddIntVar("x0", -inf, inf)
				x1 := m.AddIntVar("x1", -inf, inf)
				x2 := m.AddIntVar("x2", -inf, inf)
				x3 := m.AddIntVar("x3", -inf, inf)
				m.SetObjective(gb.NewExpr(x0.T(1), x3.T(1)))
				m.AddConstraint("r0", gb.NewExpr(x0.T(2), x1.T(1)).Eq(0))
				m.AddConstraint("r1", gb.NewExpr(x1.T(1), x2.T(1)).Eq(0))
				m.AddConstraint("r2", gb.NewExpr(x2.T(1), x3.T(2)).Eq(1))
				return m
			},
		},
		{
			// Linear inconsistency over free integers: r0 - r1 - r2 gives 0 = -1 (denom = 0).
			name: "linear_inconsistent_system",
			build: func() *gb.Model {
				m := gb.NewModel("lin_infeas", gb.Minimize)
				x0 := m.AddIntVar("x0", -inf, inf)
				x1 := m.AddIntVar("x1", -inf, inf)
				x2 := m.AddIntVar("x2", -inf, inf)
				m.SetObjective(gb.NewExpr(x0.T(1)))
				m.AddConstraint("r0", gb.NewExpr(x0.T(1), x1.T(1)).Eq(1))
				m.AddConstraint("r1", gb.NewExpr(x1.T(1), x2.T(1)).Eq(1))
				m.AddConstraint("r2", gb.NewExpr(x0.T(1), x2.T(-1)).Eq(1))
				return m
			},
		},
		{
			// Exact small power-of-two fractional equalities: x0 + x1 = 2, x0 - x1 = 1.
			name: "dyadic_half_scaled",
			build: func() *gb.Model {
				m := gb.NewModel("dyadic_half", gb.Minimize)
				x0 := m.AddIntVar("x0", -inf, inf)
				x1 := m.AddIntVar("x1", -inf, inf)
				m.SetObjective(gb.NewExpr(x0.T(1)))
				m.AddConstraint("r0", gb.NewExpr(x0.T(0.5), x1.T(0.5)).Eq(1.0))
				m.AddConstraint("r1", gb.NewExpr(x0.T(0.5), x1.T(-0.5)).Eq(0.5))
				return m
			},
		},
		{
			// Exact rational (1/3)x0 + (2/3)x1 = 1 and (1/3)x0 - (1/3)x1 = 1/2 => x1 = 1/2.
			name: "exact_rat_thirds",
			build: func() *gb.Model {
				m := gb.NewModel("exact_thirds", gb.Minimize)
				x0 := m.AddIntVar("x0", -inf, inf)
				x1 := m.AddIntVar("x1", -inf, inf)
				m.SetObjective(gb.NewExpr(x0.T(1)))
				m.AddConstraint("r0", gb.NewExpr(
					gb.TRat(x0, big.NewRat(1, 3)),
					gb.TRat(x1, big.NewRat(2, 3)),
				).EqRat(big.NewRat(1, 1)))
				m.AddConstraint("r1", gb.NewExpr(
					gb.TRat(x0, big.NewRat(1, 3)),
					gb.TRat(x1, big.NewRat(-1, 3)),
				).EqRat(big.NewRat(1, 2)))
				return m
			},
		},
		{
			// Fixed variable x2 = 1 turns the two rows into 2x0 + x1 = 0 and 2x3 + x1 = -1.
			name: "fixed_var_substitution",
			build: func() *gb.Model {
				m := gb.NewModel("fixed_sub", gb.Minimize)
				x0 := m.AddIntVar("x0", -inf, inf)
				x1 := m.AddIntVar("x1", -inf, inf)
				x2 := m.AddIntVar("x2", 1, 1)
				x3 := m.AddIntVar("x3", -inf, inf)
				m.SetObjective(gb.NewExpr(x0.T(1)))
				m.AddConstraint("r0", gb.NewExpr(x0.T(2), x1.T(1), x2.T(1)).Eq(1))
				m.AddConstraint("r1", gb.NewExpr(x3.T(2), x1.T(1), x2.T(2)).Eq(1))
				return m
			},
		},
		{
			// Disconnected components: feasible pair on (x0, x1), infeasible pair on (x2, x3, x4).
			name: "disconnected_components",
			build: func() *gb.Model {
				m := gb.NewModel("disconn", gb.Minimize)
				x0 := m.AddIntVar("x0", -inf, inf)
				x1 := m.AddIntVar("x1", -inf, inf)
				x2 := m.AddIntVar("x2", -inf, inf)
				x3 := m.AddIntVar("x3", -inf, inf)
				x4 := m.AddIntVar("x4", -inf, inf)
				m.SetObjective(gb.NewExpr(x0.T(1)))
				m.AddConstraint("f0", gb.NewExpr(x0.T(1), x1.T(1)).Eq(5))
				m.AddConstraint("f1", gb.NewExpr(x0.T(1), x1.T(-1)).Eq(1))
				m.AddConstraint("i0", gb.NewExpr(x2.T(2), x4.T(1)).Eq(1))
				m.AddConstraint("i1", gb.NewExpr(x3.T(2), x4.T(1)).Eq(0))
				return m
			},
		},
	}

	for _, tc := range infeasCases {
		t.Run("infeas/"+tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.name == "exact_rat_thirds" {
				// Non-dyadic rational inputs are exact in certified/traced modes;
				// in default float64 mode 1/3 is non-dyadic so B&B may hit limits.
				p := tc.build().Compile()
				for _, pre := range []bool{true, false} {
					tr := &gb.VIPRTrace{}
					res, err := gb.SolveCompiled(t.Context(), p, gb.WithPresolve(pre), gb.WithVIPRTrace(tr), gb.WithTimeLimit(5*time.Second))
					if err != nil || res.Status != gb.StatusInfeasible {
						t.Fatalf("pre=%v vipr: status=%v err=%v, want Infeasible", pre, res.Status, err)
					}
					vOpt := gb.DefaultOptions()
					vOpt.EnablePresolve = pre
					if err := gb.VerifyVIPRTrace(p, tr, res, vOpt); err != nil {
						t.Fatalf("pre=%v VerifyVIPRTrace: %v", pre, err)
					}
					raw, err := tr.MarshalVIPRJSON()
					if err != nil {
						t.Fatalf("pre=%v MarshalVIPRJSON: %v", pre, err)
					}
					if formalFuzzEnabled() {
						if err := checkFormalVIPRSerializedResult(t, "exact_rat_thirds", p, res, tr, raw, 0, 0); err != nil {
							t.Fatalf("pre=%v formal vipr-check: %v", pre, err)
						}
					}
					var wit gb.CertifiedWitness
					resC, err := gb.SolveCompiled(t.Context(), p, gb.WithPresolve(pre), gb.WithCertified(true), gb.WithCertifiedWitness(&wit), gb.WithTimeLimit(5*time.Second))
					if err != nil || resC.Status != gb.StatusInfeasible || wit.Status != gb.StatusInfeasible {
						t.Fatalf("pre=%v certified: status=%v wit=%v err=%v", pre, resC.Status, wit.Status, err)
					}
				}
				return
			}
			assertInfeasibleAllModes(t, tc.build().Compile())
		})
	}

	// Negative controls: models that MUST stay feasible and reach StatusOptimal.
	t.Run("feasible/non_dyadic_float_default", func(t *testing.T) {
		t.Parallel()
		m := gb.NewModel("nondyadic_ok", gb.Minimize)
		x0 := m.AddIntVar("x0", 0, 10)
		x1 := m.AddIntVar("x1", 0, 10)
		m.SetObjective(gb.NewExpr(x0.T(1), x1.T(1)))
		m.AddConstraint("r0", gb.NewExpr(x0.T(0.1), x1.T(0.2)).Eq(0.3))
		m.AddConstraint("r1", gb.NewExpr(x0.T(0.1), x1.T(-0.1)).Eq(0.0))
		p := m.Compile()
		for _, pre := range []bool{true, false} {
			res, err := gb.SolveCompiled(t.Context(), p, gb.WithPresolve(pre))
			if err != nil || res.Status != gb.StatusOptimal {
				t.Fatalf("pre=%v: status=%v err=%v, want Optimal", pre, res.Status, err)
			}
			if math.Abs(res.Objective-2.0) > 1e-6 {
				t.Fatalf("pre=%v: obj=%g, want 2.0", pre, res.Objective)
			}
		}
	})

	t.Run("feasible/mixed_integer_continuous", func(t *testing.T) {
		t.Parallel()
		m := gb.NewModel("mixed_cont", gb.Minimize)
		x0 := m.AddIntVar("x0", -10, 10)
		x1 := m.AddIntVar("x1", -10, 10)
		y := m.AddVar("y", -10, 10, gb.Continuous)
		m.SetObjective(gb.NewExpr(y.T(1)))
		m.AddConstraint("r0", gb.NewExpr(x0.T(2), x1.T(2), y.T(1)).Eq(1))
		m.AddConstraint("r1", gb.NewExpr(x0.T(2), x1.T(-2), y.T(1)).Eq(1))
		p := m.Compile()
		for _, pre := range []bool{true, false} {
			res, err := gb.SolveCompiled(t.Context(), p, gb.WithPresolve(pre), gb.WithCertified(true))
			if err != nil || res.Status != gb.StatusOptimal {
				t.Fatalf("pre=%v: status=%v err=%v, want Optimal", pre, res.Status, err)
			}
		}
	})

	t.Run("feasible/free_int_system", func(t *testing.T) {
		t.Parallel()
		m := gb.NewModel("free_feas", gb.Minimize)
		x0 := m.AddIntVar("x0", -inf, inf)
		x1 := m.AddIntVar("x1", -inf, 0)
		x2 := m.AddIntVar("x2", -inf, inf)
		m.SetObjective(gb.NewExpr(x1.T(-1), x2.T(2)))
		m.AddConstraint("r0", gb.NewExpr(x0.T(-2), x1.T(2), x2.T(3)).Eq(3))
		m.AddConstraint("r1", gb.NewExpr(x0.T(-2), x1.T(2), x2.T(1)).Eq(1))
		p := m.Compile()
		for _, pre := range []bool{true, false} {
			res, err := gb.SolveCompiled(t.Context(), p, gb.WithPresolve(pre), gb.WithCertified(true))
			if err != nil || res.Status != gb.StatusOptimal {
				t.Fatalf("pre=%v: status=%v err=%v, want Optimal", pre, res.Status, err)
			}
			if math.Abs(res.Objective-2.0) > 1e-6 {
				t.Fatalf("pre=%v: obj=%g, want 2.0", pre, res.Objective)
			}
		}
	})

	t.Run("feasible/sub_tol_rhs_default", func(t *testing.T) {
		t.Parallel()
		m := gb.NewModel("sub_tol_rhs", gb.Minimize)
		x0 := m.AddIntVar("x0", -5, 5)
		x1 := m.AddIntVar("x1", -5, 5)
		m.SetObjective(gb.NewExpr(x0.T(1), x1.T(1)))
		m.AddConstraint("r0", gb.NewExpr(x0.T(2), x1.T(2)).Eq(2+1e-8))
		m.AddConstraint("r1", gb.NewExpr(x0.T(1), x1.T(-1)).Eq(1))
		p := m.Compile()
		for _, pre := range []bool{true, false} {
			res, err := gb.SolveCompiled(t.Context(), p, gb.WithPresolve(pre))
			if err != nil || res.Status != gb.StatusOptimal {
				t.Fatalf("pre=%v: status=%v err=%v, want Optimal", pre, res.Status, err)
			}
			if math.Abs(res.Objective-1.0) > 1e-6 {
				t.Fatalf("pre=%v: obj=%g, want 1.0", pre, res.Objective)
			}
		}
	})
}

// buildPlantedInfeasibleFreeIntModel generates a small MILP with free and
// one-sided unbounded integer columns whose equality subsystem is unimodularly
// equivalent to an integer-infeasible lower-triangular HNF system while every
// individual row stays single-row GCD feasible.
func buildPlantedInfeasibleFreeIntModel(rng *rand.Rand, idx int) *gb.Model {
	inf := math.Inf(1)
	m := gb.NewModel("planted_hnf_inf", gb.Maximize)
	if idx%2 == 0 {
		m = gb.NewModel("planted_hnf_inf", gb.Minimize)
	}
	n := 3 + rng.IntN(3)       // 3..5 variables
	k := min(2+rng.IntN(2), n) // 2..3 equality rows
	vars := make([]gb.Var, n)
	for j := range n {
		switch rng.IntN(3) {
		case 0:
			vars[j] = m.AddIntVar("x"+string(rune('0'+j)), -inf, inf)
		case 1:
			vars[j] = m.AddIntVar("x"+string(rune('0'+j)), -inf, float64(rng.IntN(9)-4))
		default:
			vars[j] = m.AddIntVar("x"+string(rune('0'+j)), float64(rng.IntN(9)-4), inf)
		}
	}
	objTerms := make([]gb.Term, 0, n)
	for j := range n {
		c := float64(rng.IntN(7) - 3)
		if c != 0 {
			objTerms = append(objTerms, vars[j].T(c))
		}
	}
	if len(objTerms) == 0 {
		objTerms = append(objTerms, vars[0].T(1))
	}
	m.SetObjective(gb.NewExpr(objTerms...))

	// Construct k x n lower-triangular base H where row 0..k-2 have diagonal 1
	// and row k-1 has diagonal g in {2, 3, 4} with non-divisible RHS remainder.
	A := make([][]int, k)
	b := make([]int, k)
	for i := range k {
		A[i] = make([]int, n)
	}
	g := 2 + rng.IntN(3) // 2, 3, or 4
	zPlant := make([]int, k-1)
	for i := range k - 1 {
		A[i][i] = 1
		for j := range i {
			A[i][j] = rng.IntN(3) - 1
		}
		zPlant[i] = rng.IntN(5) - 2
		rhs := 0
		for j := range i + 1 {
			rhs += A[i][j] * zPlant[j]
		}
		b[i] = rhs
	}
	A[k-1][k-1] = g
	for j := range k - 1 {
		A[k-1][j] = rng.IntN(3) - 1
	}
	rem := 1 + rng.IntN(g-1)
	rhsLast := g*(rng.IntN(5)-2) + rem
	for j := range k - 1 {
		rhsLast += A[k-1][j] * zPlant[j]
	}
	b[k-1] = rhsLast

	// Apply unimodular column operations so every column has non-trivial entries.
	for range 4 {
		c1 := rng.IntN(n)
		c2 := rng.IntN(n)
		if c1 == c2 {
			continue
		}
		q := rng.IntN(3) - 1
		if q == 0 {
			q = 1
		}
		for i := range k {
			A[i][c2] += q * A[i][c1]
		}
	}
	// Apply unimodular row operations so row k-1 mixes with a unit-GCD row and
	// hides the divisor g from single-row GCD tests.
	for range 3 {
		r1 := rng.IntN(k)
		r2 := rng.IntN(k)
		if r1 == r2 {
			continue
		}
		q := 1
		if rng.IntN(2) == 0 {
			q = -1
		}
		for j := range n {
			A[r2][j] += q * A[r1][j]
		}
		b[r2] += q * b[r1]
	}

	for i := range k {
		terms := make([]gb.Term, 0, n)
		for j := range n {
			if A[i][j] != 0 {
				terms = append(terms, vars[j].T(float64(A[i][j])))
			}
		}
		m.AddConstraint("eq"+string(rune('0'+i)), gb.NewExpr(terms...).Eq(float64(b[i])))
	}
	// Add 1..2 random side inequalities.
	extra := 1 + rng.IntN(2)
	for e := range extra {
		terms := make([]gb.Term, 0, n)
		for j := range n {
			c := rng.IntN(7) - 3
			if c != 0 {
				terms = append(terms, vars[j].T(float64(c)))
			}
		}
		if len(terms) == 0 {
			terms = append(terms, vars[0].T(1))
		}
		rhs := float64(rng.IntN(9) - 4)
		if e%2 == 0 {
			m.AddConstraint("ineq"+string(rune('0'+e)), gb.NewExpr(terms...).Le(rhs))
		} else {
			m.AddConstraint("ineq"+string(rune('0'+e)), gb.NewExpr(terms...).Ge(rhs))
		}
	}
	return m
}

// buildRandomFreeIntModel generates small integer models with free and
// one-sided unbounded columns in the exact regime that surfaced R5.
func buildRandomFreeIntModel(rng *rand.Rand) *gb.Model {
	inf := math.Inf(1)
	sense := gb.Maximize
	if rng.IntN(2) == 0 {
		sense = gb.Minimize
	}
	m := gb.NewModel("rand_free_int", sense)
	n := 3 + rng.IntN(2) // 3 or 4 variables
	vars := make([]gb.Var, n)
	for j := range n {
		switch rng.IntN(4) {
		case 0, 1:
			vars[j] = m.AddIntVar("x"+string(rune('0'+j)), -inf, inf)
		case 2:
			vars[j] = m.AddIntVar("x"+string(rune('0'+j)), -inf, float64(rng.IntN(9)-4))
		default:
			vars[j] = m.AddIntVar("x"+string(rune('0'+j)), float64(rng.IntN(9)-4), inf)
		}
	}
	objTerms := make([]gb.Term, 0, n)
	for j := range n {
		c := rng.IntN(7) - 3
		if c != 0 {
			objTerms = append(objTerms, vars[j].T(float64(c)))
		}
	}
	if len(objTerms) == 0 {
		objTerms = append(objTerms, vars[0].T(1))
	}
	m.SetObjective(gb.NewExpr(objTerms...))

	numRows := 3 + rng.IntN(2)
	for r := range numRows {
		terms := make([]gb.Term, 0, n)
		for j := range n {
			c := rng.IntN(7) - 3
			if c != 0 {
				terms = append(terms, vars[j].T(float64(c)))
			}
		}
		if len(terms) == 0 {
			terms = append(terms, vars[r%n].T(1))
		}
		rhs := float64(rng.IntN(9) - 4)
		// Bias first two rows toward equalities to exercise multi-row integer systems.
		var c gb.Constraint
		switch {
		case r < 2 && rng.IntN(3) != 0:
			c = gb.NewExpr(terms...).Eq(rhs)
		case rng.IntN(2) == 0:
			c = gb.NewExpr(terms...).Le(rhs)
		default:
			c = gb.NewExpr(terms...).Ge(rhs)
		}
		m.AddConstraint("r"+string(rune('0'+r)), c)
	}
	return m
}

func TestFormalFreeIntegerEqualitySystemDifferential(t *testing.T) {
	t.Parallel()

	t.Run("planted_infeasible_systems", func(t *testing.T) {
		t.Parallel()
		rng := rand.New(rand.NewPCG(0x52350001, 0x9e3779b9))
		for i := range 60 {
			p := buildPlantedInfeasibleFreeIntModel(rng, i).Compile()
			resDef, err := gb.SolveCompiled(t.Context(), p, gb.WithMaxNodes(500), gb.WithTimeLimit(2*time.Second))
			if err != nil {
				t.Fatalf("planted %d default err: %v", i, err)
			}
			if resDef.Status != gb.StatusInfeasible {
				t.Fatalf("planted %d default: status=%v (nodes=%d), want StatusInfeasible", i, resDef.Status, resDef.Nodes)
			}
			resNoPre, err := gb.SolveCompiled(t.Context(), p, gb.WithPresolve(false), gb.WithMaxNodes(500), gb.WithTimeLimit(2*time.Second))
			if err != nil || resNoPre.Status != gb.StatusInfeasible {
				t.Fatalf("planted %d no-presolve: status=%v err=%v, want StatusInfeasible", i, resNoPre.Status, err)
			}
			tr := &gb.VIPRTrace{}
			resTr, err := gb.SolveCompiled(t.Context(), p, gb.WithVIPRTrace(tr), gb.WithMaxNodes(500), gb.WithTimeLimit(2*time.Second))
			if err != nil || resTr.Status != gb.StatusInfeasible {
				t.Fatalf("planted %d vipr: status=%v err=%v, want StatusInfeasible", i, resTr.Status, err)
			}
			if err := gb.VerifyVIPRTrace(p, tr, resTr, gb.DefaultOptions()); err != nil {
				t.Fatalf("planted %d VerifyVIPRTrace: %v", i, err)
			}
			if i < 15 && formalFuzzEnabled() {
				raw, err := tr.MarshalVIPRJSON()
				if err != nil {
					t.Fatalf("planted %d MarshalVIPRJSON: %v", i, err)
				}
				if err := checkFormalVIPRSerializedResult(t, "planted_infeas", p, resTr, tr, raw, 0, 0); err != nil {
					t.Fatalf("planted %d formal vipr-check: %v", i, err)
				}
			}
			var wit gb.CertifiedWitness
			resCert, err := gb.SolveCompiled(t.Context(), p, gb.WithCertified(true), gb.WithCertifiedWitness(&wit), gb.WithMaxNodes(500), gb.WithTimeLimit(2*time.Second))
			if err != nil || resCert.Status != gb.StatusInfeasible || wit.Status != gb.StatusInfeasible {
				t.Fatalf("planted %d certified: status=%v wit=%v err=%v", i, resCert.Status, wit.Status, err)
			}
		}
	})

	t.Run("planted_feasible_free_int_systems", func(t *testing.T) {
		t.Parallel()
		rng := rand.New(rand.NewPCG(0x52350002, 0x85ebca6b))
		inf := math.Inf(1)
		for i := range 60 {
			m := gb.NewModel("planted_free_feas", gb.Minimize)
			n := 3 + rng.IntN(2)
			xStar := make([]int, n)
			vars := make([]gb.Var, n)
			for j := range n {
				xStar[j] = rng.IntN(7) - 3
				if j == 0 {
					vars[j] = m.AddIntVar("x0", float64(xStar[j]-3), float64(xStar[j]+3))
				} else {
					vars[j] = m.AddIntVar("x"+string(rune('0'+j)), -inf, inf)
				}
			}
			// Objective depends only on bounded x0 so every feasible model is bounded.
			m.SetObjective(gb.NewExpr(vars[0].T(1)))
			for r := range 2 {
				terms := make([]gb.Term, 0, n)
				rhs := 0
				for j := range n {
					c := rng.IntN(7) - 3
					if c != 0 {
						terms = append(terms, vars[j].T(float64(c)))
						rhs += c * xStar[j]
					}
				}
				if len(terms) == 0 {
					terms = append(terms, vars[0].T(1))
					rhs = xStar[0]
				}
				m.AddConstraint("eq"+string(rune('0'+r)), gb.NewExpr(terms...).Eq(float64(rhs)))
			}
			p := m.Compile()
			resDef, err := gb.SolveCompiled(t.Context(), p, gb.WithMaxNodes(500), gb.WithTimeLimit(2*time.Second))
			if err != nil {
				t.Fatalf("feasible %d default err: %v", i, err)
			}
			if resDef.Status == gb.StatusInfeasible {
				t.Fatalf("feasible %d: falsely declared StatusInfeasible (planted x*=%v)", i, xStar)
			}
			resNoPre, err := gb.SolveCompiled(t.Context(), p, gb.WithPresolve(false), gb.WithMaxNodes(500), gb.WithTimeLimit(2*time.Second))
			if err != nil {
				t.Fatalf("feasible %d no-presolve err: %v", i, err)
			}
			if resNoPre.Status == gb.StatusInfeasible {
				t.Fatalf("feasible %d no-presolve: falsely declared StatusInfeasible (planted x*=%v)", i, xStar)
			}
			if resDef.Status == gb.StatusOptimal && resNoPre.Status == gb.StatusOptimal {
				if math.Abs(resDef.Objective-resNoPre.Objective) > 1e-6 {
					t.Fatalf("feasible %d obj mismatch: pre=%g noPre=%g", i, resDef.Objective, resNoPre.Objective)
				}
			}
		}
	})

	t.Run("random_free_int_differential", func(t *testing.T) {
		t.Parallel()
		rng := rand.New(rand.NewPCG(0x52350003, 0xc2b2ae35))
		infeasVerified := 0
		for i := range 200 {
			p := buildRandomFreeIntModel(rng).Compile()
			resDef, err := gb.SolveCompiled(t.Context(), p, gb.WithMaxNodes(300), gb.WithTimeLimit(1*time.Second))
			if err != nil {
				t.Fatalf("rand %d default err: %v", i, err)
			}
			resNoPre, err := gb.SolveCompiled(t.Context(), p, gb.WithPresolve(false), gb.WithMaxNodes(300), gb.WithTimeLimit(1*time.Second))
			if err != nil {
				t.Fatalf("rand %d no-presolve err: %v", i, err)
			}
			if (resDef.Status == gb.StatusInfeasible && (resNoPre.Status == gb.StatusOptimal || resNoPre.Status == gb.StatusUnbounded)) ||
				(resNoPre.Status == gb.StatusInfeasible && (resDef.Status == gb.StatusOptimal || resDef.Status == gb.StatusUnbounded)) {
				t.Fatalf("rand %d verdict conflict: pre=%v noPre=%v", i, resDef.Status, resNoPre.Status)
			}
			if resDef.Status == gb.StatusOptimal && resNoPre.Status == gb.StatusOptimal {
				if math.Abs(resDef.Objective-resNoPre.Objective) > 1e-5*(1+math.Abs(resDef.Objective)) {
					t.Fatalf("rand %d obj conflict: pre=%g noPre=%g", i, resDef.Objective, resNoPre.Objective)
				}
			}
			if resDef.Status == gb.StatusInfeasible && infeasVerified < 25 {
				tr := &gb.VIPRTrace{}
				resTr, err := gb.SolveCompiled(t.Context(), p, gb.WithVIPRTrace(tr), gb.WithMaxNodes(300), gb.WithTimeLimit(2*time.Second))
				if err != nil {
					t.Fatalf("rand %d vipr err: %v", i, err)
				}
				if resTr.Status == gb.StatusInfeasible {
					if err := gb.VerifyVIPRTrace(p, tr, resTr, gb.DefaultOptions()); err != nil {
						t.Fatalf("rand %d VerifyVIPRTrace: %v", i, err)
					}
					if formalFuzzEnabled() {
						raw, err := tr.MarshalVIPRJSON()
						if err != nil {
							t.Fatalf("rand %d MarshalVIPRJSON: %v", i, err)
						}
						if err := checkFormalVIPRSerializedResult(t, "rand_free_int", p, resTr, tr, raw, 0, 0); err != nil {
							t.Fatalf("rand %d formal vipr-check: %v", i, err)
						}
					}
					infeasVerified++
				}
			}
		}
		if infeasVerified == 0 {
			t.Fatal("expected random free-integer generator to produce verifiable infeasible models")
		}
	})
}
