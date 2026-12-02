package goblin_test

import (
	"errors"
	"math"
	"path/filepath"
	"testing"

	gb "github.com/paulourio/goblin"
	"github.com/paulourio/goblin/assign"
	"github.com/paulourio/goblin/bench"
	"github.com/paulourio/goblin/internal/mad"
)

// TestFormalProvedCheckerOption verifies end-to-end live routing of certified
// verdicts through all four proved Lean 4 CLI checkers (lp-check, vipr-check,
// mad-check, and lsap-check) under GOBLIN_FORMAL=1.
func TestFormalProvedCheckerOption(t *testing.T) {
	t.Parallel()
	if !formalFuzzEnabled() {
		t.Skip("set GOBLIN_FORMAL=1 to run live proved-checker option tests")
	}

	binDir := filepath.Join("formal", ".lake", "build", "bin")

	t.Run("LP_Optimal_Infeasible_Unbounded_Limit", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()

		// 1. Optimal Min LP (0-gap exact) + Maximize LP + nonzero gap safe-bound.
		mMin := gb.NewModel("lp_min", gb.Minimize)
		x := mMin.AddContVar("x", 0, math.Inf(1))
		y := mMin.AddContVar("y", 0, math.Inf(1))
		mMin.SetObjective(gb.NewExpr(x.T(3), y.T(2)).AddConstant(1.5))
		mMin.AddConstraint("c1", gb.Ge(gb.NewExpr(x.T(2), y.T(1)), 4))
		mMin.AddConstraint("c2", gb.Ge(gb.NewExpr(x.T(1), y.T(3)), 5))
		pMin := mMin.Compile()

		var cw gb.CertifiedWitness
		tr := gb.NewVIPRTrace()
		res, err := gb.SolveCompiled(ctx, pMin,
			gb.WithProvedChecker(binDir),
			gb.WithCertifiedWitness(&cw),
			gb.WithVIPRTrace(tr),
		)
		if err != nil || res.Status != gb.StatusOptimal || cw.Objective == nil {
			t.Fatalf("LP min WithProvedChecker failed: status=%v err=%v cw=%+v", res.Status, err, cw)
		}
		if !tr.HasCertificate() {
			t.Fatal("expected VIPRTrace certificate on LP with WithVIPRTrace+WithProvedChecker")
		}

		// Nonzero gap tolerance routes through lp-check safe-bound.
		resGap, errGap := gb.SolveCompiled(ctx, pMin, gb.WithProvedChecker(binDir), gb.WithRelGapTol(1e-3))
		if errGap != nil || resGap.Status != gb.StatusOptimal {
			t.Fatalf("LP safe-bound WithProvedChecker failed: status=%v err=%v", resGap.Status, errGap)
		}

		// Maximize LP.
		mMax := gb.NewModel("lp_max", gb.Maximize)
		a := mMax.AddContVar("a", 0, 5)
		b := mMax.AddContVar("b", 0, 4)
		mMax.SetObjective(gb.NewExpr(a.T(4), b.T(5)).AddConstant(2))
		mMax.AddConstraint("c1", gb.Le(gb.NewExpr(a.T(1), b.T(2)), 8))
		resMax, errMax := mMax.Solve(ctx, gb.WithProvedChecker(binDir))
		if errMax != nil || resMax.Status != gb.StatusOptimal || math.Abs(resMax.Objective-29.5) > 1e-9 {
			t.Fatalf("LP max WithProvedChecker: status=%v obj=%g err=%v", resMax.Status, resMax.Objective, errMax)
		}

		// 2. Infeasible LP via Farkas ray.
		mInf := gb.NewModel("lp_farkas", gb.Minimize)
		u := mInf.AddContVar("u", 0, math.Inf(1))
		v := mInf.AddContVar("v", 0, math.Inf(1))
		mInf.SetObjective(gb.NewExpr(u.T(1), v.T(1)))
		mInf.AddConstraint("c1", gb.Le(gb.NewExpr(u.T(1), v.T(1)), 2))
		mInf.AddConstraint("c2", gb.Ge(gb.NewExpr(u.T(1), v.T(1)), 5))
		resInf, errInf := mInf.Solve(ctx, gb.WithProvedChecker(binDir))
		if errInf != nil || resInf.Status != gb.StatusInfeasible {
			t.Fatalf("LP farkas WithProvedChecker: status=%v err=%v", resInf.Status, errInf)
		}

		// 3. Infeasible LP via direct bound conflict (lb > ub).
		mBC := gb.NewModel("lp_bc", gb.Minimize)
		z := mBC.AddContVar("z", 5, 2)
		mBC.SetObjective(gb.NewExpr(z.T(1)))
		resBC, errBC := mBC.Solve(ctx, gb.WithProvedChecker(binDir))
		if errBC != nil || resBC.Status != gb.StatusInfeasible {
			t.Fatalf("LP bound-conflict WithProvedChecker: status=%v err=%v", resBC.Status, errBC)
		}

		// 4. Unbounded LP via lp-check unbounded.
		mUnb := gb.NewModel("lp_unb", gb.Minimize)
		ux := mUnb.AddContVar("x", 0, math.Inf(1))
		uy := mUnb.AddContVar("y", 0, 10)
		mUnb.SetObjective(gb.NewExpr(ux.T(-3), uy.T(2)))
		mUnb.AddConstraint("ge", gb.Ge(gb.NewExpr(ux.T(5), uy.T(1)), 2))
		resUnb, errUnb := mUnb.Solve(ctx, gb.WithProvedChecker(binDir))
		if errUnb != nil || resUnb.Status != gb.StatusUnbounded {
			t.Fatalf("LP unbounded WithProvedChecker: status=%v err=%v", resUnb.Status, errUnb)
		}
	})

	t.Run("MILP_Optimal_Infeasible_Unbounded_Limit", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()

		// 1. Optimal MILP (knapsack with presolve + cuts + VIPR proof).
		cases := bench.BuildCorpus()
		var knapModel *gb.Model
		for _, c := range cases {
			if c.ID == "t1_knapsack_12" {
				knapModel = c.Model
				break
			}
		}
		if knapModel == nil {
			t.Fatal("missing t1_knapsack_12 in corpus")
		}
		pKnap := knapModel.Compile()
		var cwKnap gb.CertifiedWitness
		resKnap, errKnap := gb.SolveCompiled(ctx, pKnap,
			gb.WithProvedChecker(binDir),
			gb.WithCertifiedWitness(&cwKnap),
		)
		if errKnap != nil || resKnap.Status != gb.StatusOptimal || cwKnap.Objective == nil {
			t.Fatalf("MILP knapsack WithProvedChecker: status=%v err=%v", resKnap.Status, errKnap)
		}

		// Nonzero gap tolerance MILP (bound mode).
		resGap, errGap := gb.SolveCompiled(ctx, pKnap, gb.WithProvedChecker(binDir), gb.WithRelGapTol(0.05))
		if errGap != nil || resGap.Status != gb.StatusOptimal {
			t.Fatalf("MILP gap WithProvedChecker: status=%v err=%v", resGap.Status, errGap)
		}

		// 2. Infeasible MILP (multi-row integer equality HNF infeasibility).
		mInf := gb.NewModel("mip_hnf_inf", gb.Minimize)
		x0 := mInf.AddIntVar("x0", 0, 10)
		x1 := mInf.AddIntVar("x1", 0, 10)
		x2 := mInf.AddIntVar("x2", 0, 10)
		mInf.SetObjective(gb.NewExpr(x0.T(1), x1.T(1), x2.T(1)))
		mInf.AddConstraint("e1", gb.Eq(gb.NewExpr(x0.T(2), x1.T(4), x2.T(1)), 3))
		mInf.AddConstraint("e2", gb.Eq(gb.NewExpr(x0.T(4), x1.T(6), x2.T(1)), 4))
		resInf, errInf := mInf.Solve(ctx, gb.WithProvedChecker(binDir))
		if errInf != nil || resInf.Status != gb.StatusInfeasible {
			t.Fatalf("MILP infeasible WithProvedChecker: status=%v err=%v", resInf.Status, errInf)
		}

		// 3. Unbounded MILP via lp-check milp-unbounded (Meyer ray).
		mUnb := gb.NewModel("mip_unb", gb.Minimize)
		mx := mUnb.AddIntVar("x", 2, math.Inf(1))
		my := mUnb.AddIntVar("y", 0, math.Inf(1))
		mc := mUnb.AddContVar("c", 0, math.Inf(1))
		mUnb.SetObjective(gb.NewExpr(mx.T(-2), my.T(1)))
		mUnb.AddConstraint("dio", gb.Eq(gb.NewExpr(mx.T(3), my.T(-2)), 0))
		mUnb.AddConstraint("cont", gb.Eq(gb.NewExpr(mc.T(3), mx.T(-1)), 0))
		resUnb, errUnb := mUnb.Solve(ctx, gb.WithProvedChecker(binDir))
		if errUnb != nil || resUnb.Status != gb.StatusUnbounded {
			t.Fatalf("MILP unbounded WithProvedChecker: status=%v err=%v", resUnb.Status, errUnb)
		}

		// 4. Node-limited MILP -> bound-mode VIPR verified by vipr-check.
		var mkpModel *gb.Model
		for _, c := range cases {
			if c.ID == "t2_mkp_30" {
				mkpModel = c.Model
				break
			}
		}
		resLim, errLim := mkpModel.Solve(ctx,
			gb.WithProvedChecker(binDir),
			gb.WithCuts(false),
			gb.WithHeuristics(false),
			gb.WithMaxNodes(1),
		)
		if errLim != nil || (resLim.Status != gb.StatusNodeLimit && resLim.Status != gb.StatusOptimal) {
			t.Fatalf("MILP node-limit WithProvedChecker: status=%v err=%v", resLim.Status, errLim)
		}
	})

	t.Run("MAD_Direct_And_AutoDispatch", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()

		prob := mad.Problem{
			Groups:      2,
			Baselines:   [][]float64{{0.1, 0.3, 0.7}, {0.2, 0.4, 0.8}},
			Items:       [][]float64{{0.3, 0.1, 0.5}, {0.6, 0.2, 0.1}, {0.1, 0.7, 0.3}},
			Step:        0.3,
			RoundWeight: 0.5,
		}
		resDirect, errDirect := mad.Solve(ctx, prob, mad.WithProvedChecker(binDir))
		if errDirect != nil || resDirect.Status != mad.StatusOptimal {
			t.Fatalf("mad.Solve WithProvedChecker: status=%v err=%v", resDirect.Status, errDirect)
		}

		m, err := bench.BuildMADModel(prob)
		if err != nil {
			t.Fatalf("BuildMADModel: %v", err)
		}
		p := m.Compile()
		var cwAuto, cwVIPR gb.CertifiedWitness
		resAuto, errAuto := gb.SolveCompiled(ctx, p, gb.WithProvedChecker(binDir), gb.WithCertifiedWitness(&cwAuto))
		if errAuto != nil || resAuto.Status != gb.StatusOptimal || cwAuto.Objective == nil {
			t.Fatalf("Model.Solve(MAD auto) WithProvedChecker: status=%v err=%v", resAuto.Status, errAuto)
		}
		resVIPR, errVIPR := gb.SolveCompiled(ctx, p,
			gb.WithProvedChecker(binDir),
			gb.WithCombinatorialSearch(false),
			gb.WithCertifiedWitness(&cwVIPR),
		)
		if errVIPR != nil || resVIPR.Status != gb.StatusOptimal || cwVIPR.Objective == nil {
			t.Fatalf("Model.Solve(MAD VIPR) WithProvedChecker: status=%v err=%v", resVIPR.Status, errVIPR)
		}
		if cwAuto.Objective.Cmp(cwVIPR.Objective) != 0 {
			t.Fatalf("mad-check objective %s != vipr-check objective %s",
				cwAuto.Objective.RatString(), cwVIPR.Objective.RatString())
		}

		// 1e14 conditioning stress with exact non-float64 levels.
		stress := mad.Problem{
			Groups:      2,
			Baselines:   [][]float64{{1e14, 1e14 + 1, 1e14 + 2}, {1e14, 1e14 + 2, 1e14 + 4}},
			Items:       [][]float64{{0.25, 0.5, 0.75}, {0.75, 0.5, 0.25}},
			Step:        100,
			RoundWeight: 1,
		}
		if resS, errS := mad.Solve(ctx, stress, mad.WithProvedChecker(binDir)); errS != nil || resS.Status != mad.StatusOptimal {
			t.Fatalf("mad.Solve 1e14 stress WithProvedChecker: status=%v err=%v", resS.Status, errS)
		}
	})

	t.Run("LSAP_Exact_Rect_Forbidden_Hall_SolveInto", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()

		// 1. Square Minimize + non-dyadic decimals.
		resSq, errSq := assign.LinearSum(ctx, [][]float64{
			{0.1, 0.7, 0.3},
			{0.4, 0.2, 0.9},
			{0.8, 0.6, 0.2},
		}, assign.Minimize, assign.WithProvedChecker(binDir))
		if errSq != nil || len(resSq.RowInd) != 3 {
			t.Fatalf("LSAP square WithProvedChecker: res=%+v err=%v", resSq, errSq)
		}

		// 2. Tall rectangular Maximize with forbidden (-Inf) entries.
		tall := [][]float64{
			{10, math.Inf(-1)},
			{4, 9},
			{7, 8},
		}
		resTall, errTall := assign.LinearSum(ctx, tall, assign.Maximize, assign.WithProvedChecker(binDir))
		if errTall != nil || resTall.Objective != 19 {
			t.Fatalf("LSAP tall max WithProvedChecker: obj=%g err=%v", resTall.Objective, errTall)
		}

		// 3. SolveInto with flat matrix + wide Minimize.
		ws := assign.AcquireWorkspace(2, 3)
		defer assign.ReleaseWorkspace(ws)
		rInd := make([]int, 2)
		cInd := make([]int, 2)
		objInto, errInto := assign.SolveInto(ctx, 2, 3, []float64{5, 1, 4, 2, 6, 3}, assign.Minimize, rInd, cInd, ws, assign.WithProvedChecker(binDir))
		if errInto != nil || objInto != 3 {
			t.Fatalf("LSAP SolveInto WithProvedChecker: obj=%g err=%v", objInto, errInto)
		}

		// 4. Hall-infeasible matrix verified by lsap-check mode="hall".
		infeas := [][]float64{
			{1, math.Inf(1), math.Inf(1)},
			{2, math.Inf(1), math.Inf(1)},
			{3, 4, 5},
		}
		if _, errInf := assign.LinearSum(ctx, infeas, assign.Minimize, assign.WithProvedChecker(binDir)); !errors.Is(errInf, assign.ErrInfeasible) {
			t.Fatalf("LSAP Hall WithProvedChecker: err=%v, want ErrInfeasible", errInf)
		}

		// 5. Empty matrix (0x3) verified by lsap-check.
		if resEmp, errEmp := assign.LinearSumFlat(ctx, 0, 3, nil, assign.Minimize, assign.WithProvedChecker(binDir)); errEmp != nil || resEmp.Objective != 0 {
			t.Fatalf("LSAP empty WithProvedChecker: res=%+v err=%v", resEmp, errEmp)
		}
	})
}
