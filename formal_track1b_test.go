package goblin_test

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	gb "github.com/paulourio/goblin"
	"github.com/paulourio/goblin/bench"
	"github.com/paulourio/goblin/internal/mad"
)

func TestFormalTrack1B_MADCheck(t *testing.T) {
	t.Parallel()
	if !formalFuzzEnabled() {
		t.Skip("set GOBLIN_FORMAL=1 to run Lean Track 1B mad-check tests")
	}

	t.Run("SampleFixturesAndBatch", func(t *testing.T) {
		t.Parallel()
		posRaw, err := os.ReadFile(filepath.Join("testdata", "formal", "mad_sample.json"))
		if err != nil {
			t.Fatalf("read mad_sample.json: %v", err)
		}
		negRaw, err := os.ReadFile(filepath.Join("testdata", "formal", "mad_negative.json"))
		if err != nil {
			t.Fatalf("read mad_negative.json: %v", err)
		}

		gotObj, err := checkFormalMADJSONL(t, posRaw)
		if err != nil {
			t.Fatalf("mad_sample.json rejected: %v", err)
		}
		if gotObj.Cmp(big.NewRat(25, 1)) != 0 {
			t.Fatalf("mad_sample.json objective=%s, want 25", gotObj.RatString())
		}

		if _, err := checkFormalMADJSONL(t, negRaw); err == nil {
			t.Fatal("mad_negative.json was unexpectedly accepted in optimal mode")
		}

		// The same suboptimal assignment must pass --eval (its per-group (m, n) are optimal).
		evalRaw := strings.Replace(string(negRaw), `"optimal"`, `"eval"`, 1)
		evalObj, err := checkFormalMADJSONL(t, []byte(evalRaw))
		if err != nil {
			t.Fatalf("mad_negative.json in eval mode rejected: %v", err)
		}
		if evalObj.Cmp(big.NewRat(35, 1)) != 0 {
			t.Fatalf("mad_negative.json eval objective=%s, want 35", evalObj.RatString())
		}

		batchOut, err := gb.FormalOracleBatch(t, "mad-check", [][]byte{posRaw, []byte(evalRaw)})
		if err != nil {
			t.Fatalf("mad-check --batch failed: %v (%s)", err, batchOut)
		}
		if !strings.Contains(batchOut, "VERIFIED (2 items)") {
			t.Fatalf("unexpected mad-check --batch output: %q", batchOut)
		}
	})

	t.Run("LiveCertifiedMADAndVIPRParity", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			prob mad.Problem
		}{
			{
				name: "unrounded_negative_even_T",
				prob: mad.Problem{
					Groups:    2,
					Baselines: [][]float64{{-5, -1, 3, 7}, {2, -4, 0, 6}},
					Items:     [][]float64{{1, 2, -1, 3}, {4, 0, 2, -2}, {-1, 3, 1, 0}},
				},
			},
			{
				name: "rounded_wr_lt_T_nondyadic",
				prob: mad.Problem{
					Groups:      2,
					Baselines:   [][]float64{{0.1, 0.3, 0.7}, {0.2, 0.4, 0.8}},
					Items:       [][]float64{{0.3, 0.1, 0.5}, {0.6, 0.2, 0.1}, {0.1, 0.7, 0.3}},
					Step:        0.3,
					RoundWeight: 0.5,
				},
			},
			{
				name: "rounded_wr_ge_T_allow_zero_step",
				prob: mad.Problem{
					Groups:        2,
					Baselines:     [][]float64{{-2, 1, 2}, {0, 0, 0}},
					Items:         [][]float64{{1, 1, 1}, {2, 0, 3}},
					Step:          2.5,
					RoundWeight:   5.0,
					AllowZeroStep: true,
				},
			},
			{
				name: "direct_step_wr_eq_T",
				prob: mad.Problem{
					Groups:      2,
					Baselines:   [][]float64{{1, 4, 9, 2}, {3, 3, 8, 0}},
					Items:       [][]float64{{2, 1, 0, 3}, {0, 2, 5, 1}, {1, 1, 1, 1}},
					Step:        1.5,
					RoundWeight: 4,
				},
			},
			{
				name: "designated_bijective_no_baselines",
				prob: mad.Problem{
					Groups:          3,
					Items:           [][]float64{{10, 12, 14}, {20, 22, 24}, {30, 32, 34}, {1, 2, 3}, {5, 4, 3}},
					Step:            10,
					RoundWeight:     1.0,
					DesignatedItems: []int{0, 1, 2},
				},
			},
			{
				name: "zero_items_baselines_only",
				prob: mad.Problem{
					Groups:    2,
					Baselines: [][]float64{{3, 9, 15}, {-4, -2, -1}},
				},
			},
			{
				name: "ten_pow_14_tie_stress",
				prob: mad.Problem{
					Groups:      2,
					Baselines:   [][]float64{{1e14, 1e14 + 1, 1e14 + 2}, {1e14, 1e14 + 2, 1e14 + 4}},
					Items:       [][]float64{{0.25, 0.5, 0.75}, {0.75, 0.5, 0.25}},
					Step:        100,
					RoundWeight: 1,
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				ctx := t.Context()

				// 1. Validate internal/mad certified solver directly against Lean mad-check.
				certRes, err := mad.Solve(ctx, tc.prob, mad.WithCertified(true))
				if err != nil {
					t.Fatalf("mad.Solve(WithCertified) failed: %v", err)
				}
				leanMADObj := verifyFormalMADResult(t, tc.name+"/mad_check", tc.prob, certRes, "optimal")

				// 2. Validate automatic Model.Solve certified MAD dispatch (mad_detect.go + certified.go).
				m, err := bench.BuildMADModel(tc.prob)
				if err != nil {
					t.Fatalf("BuildMADModel: %v", err)
				}
				p, err := m.CompileChecked()
				if err != nil {
					t.Fatalf("CompileChecked: %v", err)
				}
				var cwAuto gb.CertifiedWitness
				resAuto, err := gb.SolveCompiled(ctx, p, gb.WithCertifiedWitness(&cwAuto))
				if err != nil {
					t.Fatalf("SolveCompiled(auto certified) failed: %v", err)
				}
				if resAuto.Status != gb.StatusOptimal || cwAuto.Objective == nil || cwAuto.BestBound == nil {
					t.Fatalf("unexpected auto certified result: status=%v witness=%+v", resAuto.Status, cwAuto)
				}
				if cwAuto.Objective.Cmp(leanMADObj) != 0 || cwAuto.BestBound.Cmp(leanMADObj) != 0 {
					t.Fatalf("auto certified witness (obj=%s bound=%s) != Lean mad-check %s",
						cwAuto.Objective.RatString(), cwAuto.BestBound.RatString(), leanMADObj.RatString())
				}

				// 3. A weight of at least T makes bench.BuildMADModel emit the direct-step form, whose
				// certified solution must pass mad-check on its own.
				if tc.prob.Step > 0 && tc.prob.RoundWeight >= float64(madPeriods(tc.prob)) {
					checkDirectStepThroughMADCheck(t, tc.name, tc.prob, p, resAuto, leanMADObj)
				}

				// 4. Cross-check against pure Branch-and-Cut + VIPRTrace verified by Lean vipr-check.
				if tc.name == "ten_pow_14_tie_stress" {
					// 1e14 conditioning exercises exact dyadic MAD precision beyond float64 LP tolerances.
					return
				}
				tr := gb.NewVIPRTrace()
				var cwVIPR gb.CertifiedWitness
				resVIPR, err := gb.SolveCompiled(ctx, p,
					gb.WithPureGo(),
					gb.WithCombinatorialSearch(false),
					gb.WithCertifiedWitness(&cwVIPR),
					gb.WithVIPRTrace(tr),
				)
				if err != nil {
					t.Fatalf("SolveCompiled(VIPR) failed: %v", err)
				}
				if err := checkFormalVIPRResult(t, tc.name+"/vipr_check", p, resVIPR, tr, 0, 0); err != nil {
					t.Fatalf("vipr-check failed: %v", err)
				}
				if cwVIPR.Objective.Cmp(leanMADObj) != 0 {
					t.Fatalf("Lean vipr-check optimum %s != Lean mad-check optimum %s",
						cwVIPR.Objective.RatString(), leanMADObj.RatString())
				}
			})
		}
	})

	t.Run("EvalModeAboveMaxDPItems", func(t *testing.T) {
		t.Parallel()
		items := make([][]float64, 15)
		for i := range items {
			items[i] = []float64{float64(i + 1), float64((i * 3) % 7)}
		}
		prob1G := mad.Problem{
			Groups:    1,
			Baselines: [][]float64{{0, 0}},
			Items:     items,
		}
		res1G, err := mad.Solve(t.Context(), prob1G, mad.WithCertified(true))
		if err != nil {
			t.Fatalf("mad.Solve(G=1, I=15) failed: %v", err)
		}
		verifyFormalMADResult(t, "I15_1g_eval", prob1G, res1G, "eval")
		verifyFormalMADResult(t, "I15_1g_optimal", prob1G, res1G, "optimal")

		prob2G := mad.Problem{
			Groups:    2,
			Baselines: [][]float64{{0, 0}, {1, 1}},
			Items:     items,
		}
		res2G, err := mad.Solve(t.Context(), prob2G, mad.WithStrategy(mad.StrategyDP))
		if err != nil {
			t.Fatalf("mad.Solve(G=2, I=15) failed: %v", err)
		}
		verifyFormalMADResult(t, "I15_2g_eval", prob2G, res2G, "eval")

		rawOpt, _, err := encodeFormalMADCheckJSON(prob2G, res2G, "optimal")
		if err != nil {
			t.Fatalf("encode optimal: %v", err)
		}
		if _, err := checkFormalMADJSONL(t, rawOpt); err == nil {
			t.Fatal("expected optimal mode to fail closed when numGroups=2 and numItems=15 > maxDPItems=14")
		}
	})

	t.Run("RawBitsEncodingObjectiveAndBestBound", func(t *testing.T) {
		t.Parallel()
		bitsStr := func(v float64) string {
			return strconv.FormatUint(math.Float64bits(v), 10)
		}
		// 1 group, 2 periods, 1 item: series is [0+2, 2+4] = [2, 6]; level 4 gives |2-4| + |6-4| = 4.
		posBits := fmt.Sprintf(
			`{"mode":"optimal","encoding":"bits","groups":1,"periods":2,"baselines":[[%s,%s]],"items":[[%s,%s]],"assignment":[0],"levels":[%s],"steps":[0],"objective":%s,"bestBound":%s}`,
			bitsStr(0), bitsStr(2), bitsStr(2), bitsStr(4), bitsStr(4), bitsStr(4), bitsStr(4),
		)
		gotObj, err := checkFormalMADJSONL(t, []byte(posBits))
		if err != nil {
			t.Fatalf("bits encoding payload with raw uint64 objective/bestBound rejected: %v", err)
		}
		if gotObj.Cmp(big.NewRat(4, 1)) != 0 {
			t.Fatalf("bits encoding objective=%s, want 4", gotObj.RatString())
		}

		// Raw UInt64 NaN/Inf bits in objective or bestBound must fail closed.
		nanBits := bitsStr(math.NaN())
		infBits := bitsStr(math.Inf(1))
		badObj := fmt.Sprintf(
			`{"mode":"eval","encoding":"bits","groups":1,"periods":2,"baselines":[[%s,%s]],"items":[[%s,%s]],"assignment":[0],"levels":[%s],"steps":[0],"objective":%s,"bestBound":%s}`,
			bitsStr(0), bitsStr(2), bitsStr(2), bitsStr(4), bitsStr(4), nanBits, bitsStr(4),
		)
		if _, err := checkFormalMADJSONL(t, []byte(badObj)); err == nil {
			t.Fatal("mad-check unexpectedly accepted NaN bits in objective")
		}
		badBound := fmt.Sprintf(
			`{"mode":"eval","encoding":"bits","groups":1,"periods":2,"baselines":[[%s,%s]],"items":[[%s,%s]],"assignment":[0],"levels":[%s],"steps":[0],"objective":%s,"bestBound":%s}`,
			bitsStr(0), bitsStr(2), bitsStr(2), bitsStr(4), bitsStr(4), bitsStr(4), infBits,
		)
		if _, err := checkFormalMADJSONL(t, []byte(badBound)); err == nil {
			t.Fatal("mad-check unexpectedly accepted +Inf bits in bestBound")
		}
	})

	t.Run("NegativeControlsFailClosed", func(t *testing.T) {
		t.Parallel()
		negPayloads := []struct {
			name string
			json string
		}{
			{
				name: "suboptimal_level",
				json: `{"mode":"eval","groups":1,"periods":3,"baselines":[[0,10,20]],"items":[],"assignment":[],"levels":[9],"steps":[0],"objective":21,"bestBound":21}`,
			},
			{
				name: "negative_level",
				json: `{"mode":"eval","groups":1,"periods":2,"baselines":[[-5,-5]],"items":[],"assignment":[],"levels":[-5],"steps":[0],"objective":0,"bestBound":0}`,
			},
			{
				name: "step_below_nMin",
				json: `{"mode":"eval","groups":1,"periods":2,"baselines":[[0,0]],"items":[],"step":10,"roundWeight":1,"allowZeroStep":false,"assignment":[],"levels":[0],"steps":[0],"objective":0,"bestBound":0}`,
			},
			{
				name: "nonzero_step_when_unrounded",
				json: `{"mode":"eval","groups":1,"periods":2,"baselines":[[5,5]],"items":[],"assignment":[],"levels":[5],"steps":[1],"objective":0,"bestBound":0}`,
			},
			{
				name: "suboptimal_step",
				json: `{"mode":"eval","groups":1,"periods":3,"baselines":[[10,10,10]],"items":[],"step":10,"roundWeight":1,"allowZeroStep":false,"assignment":[],"levels":[10],"steps":[2],"objective":10,"bestBound":10}`,
			},
			{
				name: "designated_collision",
				json: `{"mode":"eval","groups":2,"periods":2,"baselines":[[0,0],[0,0]],"items":[[1,1],[2,2]],"designated":[0,1],"assignment":[0,0],"levels":[3,0],"steps":[0,0],"objective":0,"bestBound":0}`,
			},
			{
				name: "wrong_objective",
				json: `{"mode":"optimal","groups":1,"periods":3,"baselines":[[0,10,20]],"items":[],"assignment":[],"levels":[10],"steps":[0],"objective":19,"bestBound":19}`,
			},
			{
				name: "inflated_bestBound",
				json: `{"mode":"optimal","groups":1,"periods":3,"baselines":[[0,10,20]],"items":[],"assignment":[],"levels":[10],"steps":[0],"objective":20,"bestBound":21}`,
			},
			{
				name: "duplicate_json_key",
				json: `{"mode":"optimal","mode":"optimal","groups":1,"periods":1,"baselines":[[0]],"items":[],"assignment":[],"levels":[0],"steps":[0],"objective":0}`,
			},
			{
				name: "oom_groups_guard",
				json: `{"mode":"eval","groups":1000000000000,"periods":1,"items":[],"assignment":[],"levels":[],"steps":[],"objective":0}`,
			},
			{
				name: "non_finite_bits_nan",
				json: `{"mode":"eval","encoding":"bits","groups":1,"periods":1,"baselines":[[` +
					big.NewInt(0).SetUint64(math.Float64bits(math.NaN())).String() +
					`]],"items":[],"assignment":[],"levels":[0],"steps":[0],"objective":0}`,
			},
		}

		for _, tc := range negPayloads {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if _, err := checkFormalMADJSONL(t, []byte(tc.json)); err == nil {
					t.Fatalf("[%s] mad-check unexpectedly accepted invalid payload", tc.name)
				}
			})
		}
	})
}

func madPeriods(prob mad.Problem) int {
	if prob.Baselines != nil {
		return len(prob.Baselines[0])
	}
	return len(prob.Items[0])
}

// checkDirectStepThroughMADCheck sends the certified solution of a direct-step MILP, which
// substitutes m_g = B n_g and has no r_g columns, to mad-check as a rounded instance with the same
// weight. The Lean theorem direct_step_optimal_of_checkMADOptimal makes an accepted certificate an
// optimal direct-step solution whenever the weight is at least the number of periods.
func checkDirectStepThroughMADCheck(t *testing.T, tag string, prob mad.Problem, p *gb.CompiledProblem, res gb.Result, want *big.Rat) {
	t.Helper()
	groups := prob.Groups
	if prob.Baselines != nil {
		groups = len(prob.Baselines)
	}
	direct := mad.Result{Assignment: make([]int, len(prob.Items)), Steps: make([]int64, groups), BestBound: 0}
	stepCols := 0
	for j := range p.NumVars() {
		name := p.VarName(j)
		var g, i int
		if strings.HasPrefix(name, "m_") || strings.HasPrefix(name, "r_") {
			t.Fatalf("[%s] model has column %s, want the direct-step form", tag, name)
		}
		if _, err := fmt.Sscanf(name, "x_%d_%d", &g, &i); err == nil {
			if math.Round(res.Values[j]) == 1 {
				direct.Assignment[i] = g
			}
		} else if _, err := fmt.Sscanf(name, "n_%d", &g); err == nil {
			direct.Steps[g] = int64(math.Round(res.Values[j]))
			stepCols++
		}
	}
	if stepCols != groups {
		t.Fatalf("[%s] found %d step columns, want %d", tag, stepCols, groups)
	}
	got := verifyFormalMADResult(t, tag+"/direct_step_mad_check", prob, direct, "optimal")
	if got.Cmp(want) != 0 {
		t.Fatalf("[%s] direct-step mad-check optimum %s != mad-check optimum %s", tag, got.RatString(), want.RatString())
	}
}
