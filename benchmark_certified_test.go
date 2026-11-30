package goblin_test

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"

	gb "github.com/paulourio/goblin"
)

// randomDyadicLP builds a feasible bounded LP with dyadic data: max c x subject to A x <= A x0 + s,
// 0 <= x <= 10, with entries k/8 for k in [-40, 40] and a known interior point x0.
func randomDyadicLP(rows, cols int, seed uint64) *gb.Model {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	m := gb.NewModel("random_dyadic_lp", gb.Maximize)
	xs := make([]gb.Var, cols)
	x0 := make([]float64, cols)
	obj := make([]gb.Term, cols)
	for j := range cols {
		xs[j] = m.AddContVar("", 0, 10)
		x0[j] = float64(rng.IntN(81)) / 8
		obj[j] = xs[j].T(float64(rng.IntN(40)+1) / 8)
	}
	m.SetObjective(gb.NewExpr(obj...))
	for range rows {
		terms := make([]gb.Term, 0, cols)
		act := 0.0
		for j := range cols {
			if rng.IntN(3) == 0 {
				continue
			}
			a := float64(rng.IntN(81)-40) / 8
			terms = append(terms, xs[j].T(a))
			act += a * x0[j]
		}
		m.AddConstraint("", gb.NewExpr(terms...).Le(act+float64(rng.IntN(16))/8))
	}
	return m
}

// BenchmarkCertifiedLP times certified LP solves: the LPs of
// TestFormalCertifiedLPExactOutcomesBehindFloatRounding, whose outcome float64 rounding hides, and two
// generated LPs. The certified metric reports whether certification succeeded.
func BenchmarkCertifiedLP(b *testing.B) {
	cases := []struct {
		name  string
		build func() *gb.Model
	}{
		{"fixed_var_rounded_equality", func() *gb.Model {
			m := gb.NewModel("a", gb.Maximize)
			x := m.AddContVar("x", -2.5, -2.5)
			m.SetObjective(gb.NewExpr(x.T(2)))
			m.AddConstraint("r", gb.NewExpr(x.T(0.6666666666666666)).Eq(-1.6666666666666665))
			return m
		}},
		{"fixed_var_rounded_inequality", func() *gb.Model {
			m := gb.NewModel("b", gb.Minimize)
			x := m.AddContVar("x", -3, -3)
			m.SetObjective(gb.NewExpr(x.T(-1)))
			m.AddConstraint("r0", gb.NewExpr(x.T(0.6666666666666666)).Le(-2))
			m.AddConstraint("r1", gb.NewExpr(x.T(-4)).Ge(12))
			return m
		}},
		{"decimal_chain_rounded_ge", func() *gb.Model {
			m := gb.NewModel("c", gb.Maximize)
			x := m.AddContVar("x", 1, 4)
			m.SetObjective(gb.NewExpr(x.T(-3)))
			m.AddConstraint("r0", gb.NewExpr(x.T(-1.5)).Ge(-6.75))
			m.AddConstraint("r1", gb.NewExpr(x.T(3)).Eq(7.5))
			m.AddConstraint("r2", gb.NewExpr(x.T(0.7)).Ge(1.75))
			m.AddConstraint("r3", gb.NewExpr(x.T(1)).Ge(0.5))
			return m
		}},
		{"non_dyadic_vertex", func() *gb.Model {
			m := gb.NewModel("d", gb.Maximize)
			x := m.AddContVar("x", -3, 0)
			m.SetObjective(gb.NewExpr(x.T(2)))
			m.AddConstraint("r0", gb.NewExpr(x.T(0.7)).Le(-1.9249999999999998))
			m.AddConstraint("r1", gb.NewExpr(x.T(1)).Ge(-4.75))
			m.AddConstraint("r2", gb.NewExpr(x.T(-4)).Le(13))
			m.AddConstraint("r3", gb.NewExpr(x.T(0.6666666666666666)).Eq(-1.8333333333333333))
			return m
		}},
		{"random_20x30", func() *gb.Model { return randomDyadicLP(20, 30, 1) }},
		{"random_60x80", func() *gb.Model { return randomDyadicLP(60, 80, 2) }},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			p := tc.build().Compile()
			var err error
			for b.Loop() {
				_, err = gb.SolveCompiled(b.Context(), p, gb.WithCertified(true))
			}
			ok := 0.0
			if err == nil {
				ok = 1
			}
			b.ReportMetric(ok, "certified")
		})
	}
}

// BenchmarkCertifiedMILPDeadline times certified MILP solves with and without a deadline, which
// decides whether the VIPR marshal, decode, and verify steps poll it. The hour-long limit never
// expires, so both variants do the same work.
func BenchmarkCertifiedMILPDeadline(b *testing.B) {
	byID := corpusLookup(b)
	for _, id := range []string{"t1_knapsack_12", "t2_mkp_30", "t3_mad_g4_i1000"} {
		mdl, ok := byID[id]
		if !ok {
			b.Fatalf("missing corpus model %s", id)
		}
		p := mdl.Compile()
		for _, limit := range []time.Duration{0, time.Hour} {
			name := id + "/no_limit"
			opts := []gb.Option{gb.WithCertified(true)}
			if limit > 0 {
				name = id + "/time_limit"
				opts = append(opts, gb.WithTimeLimit(limit))
			}
			b.Run(name, func(b *testing.B) {
				var err error
				for b.Loop() {
					_, err = gb.SolveCompiled(b.Context(), p, opts...)
				}
				ok := 0.0
				if err == nil {
					ok = 1
				}
				b.ReportMetric(ok, "certified")
			})
		}
	}
}

// BenchmarkFreeIntegerRoot times the free and half-unbounded integer models of
// TestFreeIntegerCMIRCutsCloseRootGap, which c-MIR cuts close at the root, under a 50,000-node
// cap so that a build without those cuts still terminates.
func BenchmarkFreeIntegerRoot(b *testing.B) {
	cases := []struct {
		name  string
		build func() *gb.Model
	}{
		{"equality_parity", func() *gb.Model {
			m := gb.NewModel("equality_parity", gb.Minimize)
			x := m.AddIntVar("x", math.Inf(-1), math.Inf(1))
			y := m.AddIntVar("y", -2, math.Inf(1))
			z := m.AddIntVar("z", math.Inf(-1), 8)
			m.SetObjective(gb.NewExpr(x.T(3), y.T(-1), z.T(3)))
			m.AddConstraint("eq", gb.NewExpr(x.T(2), y.T(-3), z.T(2)).Eq(3))
			return m
		}},
		{"half_unbounded_ge", func() *gb.Model {
			m := gb.NewModel("half_unbounded_ge", gb.Minimize)
			x0 := m.AddIntVar("x0", -3, math.Inf(1))
			x1 := m.AddIntVar("x1", 0, 5)
			x2 := m.AddIntVar("x2", math.Inf(-1), math.Inf(1))
			m.SetObjective(gb.NewExpr(x0.T(-1), x1.T(3), x2.T(-1)))
			m.AddConstraint("r", gb.NewExpr(x0.T(-2), x1.T(-3), x2.T(-2)).Ge(1))
			return m
		}},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			p := tc.build().Compile()
			var res gb.Result
			for b.Loop() {
				res, _ = gb.SolveCompiled(b.Context(), p, gb.WithMaxNodes(50000))
			}
			b.ReportMetric(float64(res.Nodes), "nodes/op")
			if res.Status == gb.StatusOptimal {
				b.ReportMetric(1, "optimal")
			} else {
				b.ReportMetric(0, "optimal")
			}
		})
	}
}
