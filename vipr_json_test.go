package goblin

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestVIPRSparseVecMissingOrNullTermsRejected(t *testing.T) {
	t.Parallel()

	validCases := []struct {
		name  string
		n     int
		raw   string
		terms int
	}{
		{
			name:  "zero_dim_empty_terms",
			n:     0,
			raw:   `{"terms":[]}`,
			terms: 0,
		},
		{
			name:  "single_term",
			n:     2,
			raw:   `{"terms":[{"col":1,"coeff":3}]}`,
			terms: 1,
		},
		{
			name:  "cancelling_duplicate_terms",
			n:     2,
			raw:   `{"terms":[{"col":0,"coeff":2},{"col":0,"coeff":-2}]}`,
			terms: 0,
		},
	}
	for _, tc := range validCases {
		_, gotTerms, ok := decodeVIPRVec(tc.n, viprRawJSON(tc.raw))
		if !ok || len(gotTerms) != tc.terms {
			t.Fatalf("%s: decodeVIPRVec(%d, %s) got (ok=%v, len=%d), want (true, %d)",
				tc.name, tc.n, tc.raw, ok, len(gotTerms), tc.terms)
		}
	}

	invalidSparse := []struct {
		name string
		n    int
		raw  string
	}{
		{name: "empty_object", n: 1, raw: `{}`},
		{name: "unrelated_key_only", n: 1, raw: `{"coffs":[]}`},
		{name: "terms_null", n: 1, raw: `{"terms":null}`},
		{name: "terms_int", n: 1, raw: `{"terms":123}`},
		{name: "term_empty_obj", n: 1, raw: `{"terms":[{}]}`},
		{name: "term_missing_coeff", n: 1, raw: `{"terms":[{"col":0}]}`},
		{name: "term_missing_col", n: 1, raw: `{"terms":[{"coeff":1}]}`},
		{name: "term_null_col", n: 1, raw: `{"terms":[{"col":null,"coeff":1}]}`},
		{name: "term_string_col", n: 1, raw: `{"terms":[{"col":"0","coeff":1}]}`},
		{name: "term_null_coeff", n: 1, raw: `{"terms":[{"col":0,"coeff":null}]}`},
		{name: "term_non_object", n: 1, raw: `{"terms":[1]}`},
	}
	for _, tc := range invalidSparse {
		if _, ok := unmarshalCertSparseVecJSON(viprRawJSON(tc.raw)); ok && tc.name != "term_null_coeff" {
			t.Fatalf("%s: unmarshalCertSparseVecJSON(%s) accepted malformed sparse vector", tc.name, tc.raw)
		}
		if _, _, okVec := decodeVIPRVec(tc.n, viprRawJSON(tc.raw)); okVec {
			t.Fatalf("%s: decodeVIPRVec(%d, %s) accepted malformed sparse vector", tc.name, tc.n, tc.raw)
		}
	}
}

func TestVIPRLinConCorruptedCoeffsRepro(t *testing.T) {
	t.Parallel()

	// Positive control: inline sparse constraint without "coeffs" uses "terms".
	inlineSparse := `{"terms":[{"col":0,"coeff":1}],"sense":"<=","rhs":-1}`
	lc, ok := decodeVIPRLinCon(1, viprRawJSON(inlineSparse))
	if !ok || len(lc.terms) != 1 || lc.terms[0].col != 0 || lc.terms[0].val.Cmp(big.NewRat(1, 1)) != 0 {
		t.Fatalf("inline sparse lincon failed: ok=%v lc=%+v", ok, lc)
	}

	// Negative controls: corrupted or missing "coeffs" without "terms" must fail closed.
	badLinCons := []string{
		`{"coffs":[1],"sense":"<=","rhs":-1}`,
		`{"sense":"<=","rhs":-1}`,
		`{"coeffs":null,"sense":"<=","rhs":-1}`,
		`{"coeffs":{},"sense":"<=","rhs":-1}`,
		`{"coeffs":{"terms":null},"sense":"<=","rhs":-1}`,
	}
	for _, raw := range badLinCons {
		if _, okBad := decodeVIPRLinCon(1, viprRawJSON(raw)); okBad {
			t.Fatalf("decodeVIPRLinCon accepted malformed constraint %s", raw)
		}
	}

	// End-to-end certificate repro: mutating "coeffs" to "coffs" previously made Go
	// decode 0*x <= -1 and accept a bogus infeasible proof.
	tamperedCert := `{
		"n": 1,
		"objConst": 0,
		"obj": [1],
		"isInt": [true],
		"lb": [0],
		"ub": [5],
		"baseRows": [{"coffs": [1], "sense": "<=", "rhs": -1}],
		"mode": "infeasible",
		"steps": [{"rule": "conIndex", "row": 0}],
		"rootStep": 0
	}`
	if _, err := verifyMiniVIPRBytesPoll([]byte(tamperedCert), nil, nil); !errors.Is(err, ErrCertificationFailed) {
		t.Fatalf("tampered baseRows[0] got err=%v, want ErrCertificationFailed", err)
	}
}

func TestFormalVIPRJSONParserParityWithLean(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		raw       string
		wantValid bool
	}{
		{
			name: "valid_zero_dim_infeasible",
			raw: `{
				"n": 0, "objConst": 0, "obj": [], "isInt": [], "lb": [], "ub": [],
				"baseRows": [{"coeffs": [], "sense": "<=", "rhs": -1}],
				"mode": "infeasible",
				"steps": [{"rule": "conIndex", "row": 0}],
				"rootStep": 0
			}`,
			wantValid: true,
		},
		{
			name: "valid_zero_dim_optimal_sparse_incumbent",
			raw: `{
				"n": 0, "objConst": 0, "obj": {"terms": []}, "isInt": [], "lb": [], "ub": [],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": {"terms": []},
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: true,
		},
		{
			name: "valid_sparse_incumbent_optimal",
			raw: `{
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [2], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": {"terms": [{"col": 0, "coeff": 2}]},
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: true,
		},
		{
			name: "valid_inline_sparse_base_row",
			raw: `{
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [{"terms": [{"col": 0, "coeff": 1}], "sense": ">=", "rhs": 2}],
				"mode": "optimal",
				"incumbent": [2],
				"steps": [{"rule": "safeDual", "refs": [{"id": 0, "mult": 1}]}],
				"rootStep": 0
			}`,
			wantValid: true,
		},
		{
			name: "valid_explicit_min_sense_and_maximize_false",
			raw: `{
				"sense": "  MINIMIZE ", "maximize": false,
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": [0],
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: true,
		},
		{
			name: "valid_presolve_orig_extra_key",
			raw: `{
				"orig": {"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5], "baseRows": [], "extra": 1},
				"presolve": [],
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": [0],
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: true,
		},
		{
			name: "valid_leading_zeros_in_small_exponent",
			raw: `{
				"n": 1, "objConst": 0, "obj": [1e00000], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": [0],
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: true,
		},
		{
			name: "reject_corrupted_coeffs_key_in_baseRows",
			raw: `{
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [{"coffs": [1], "sense": "<=", "rhs": -1}],
				"mode": "infeasible",
				"steps": [{"rule": "conIndex", "row": 0}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_null_terms_in_sparse_obj",
			raw: `{
				"n": 0, "objConst": 0, "obj": {"terms": null}, "isInt": [], "lb": [], "ub": [],
				"baseRows": [{"coeffs": [], "sense": "<=", "rhs": -1}],
				"mode": "infeasible",
				"steps": [{"rule": "conIndex", "row": 0}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_missing_terms_in_sparse_obj",
			raw: `{
				"n": 0, "objConst": 0, "obj": {}, "isInt": [], "lb": [], "ub": [],
				"baseRows": [{"coeffs": [], "sense": "<=", "rhs": -1}],
				"mode": "infeasible",
				"steps": [{"rule": "conIndex", "row": 0}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_missing_baseRows",
			raw: `{
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"mode": "optimal",
				"incumbent": [0],
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_null_baseRows",
			raw: `{
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": null,
				"mode": "optimal",
				"incumbent": [0],
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_zero_dim_missing_isInt",
			raw: `{
				"n": 0, "objConst": 0, "obj": [], "lb": [], "ub": [],
				"baseRows": [{"coeffs": [], "sense": "<=", "rhs": -1}],
				"mode": "infeasible",
				"steps": [{"rule": "conIndex", "row": 0}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_zero_dim_null_lb",
			raw: `{
				"n": 0, "objConst": 0, "obj": [], "isInt": [], "lb": null, "ub": [],
				"baseRows": [{"coeffs": [], "sense": "<=", "rhs": -1}],
				"mode": "infeasible",
				"steps": [{"rule": "conIndex", "row": 0}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_zero_dim_missing_ub",
			raw: `{
				"n": 0, "objConst": 0, "obj": [], "isInt": [], "lb": [],
				"baseRows": [{"coeffs": [], "sense": "<=", "rhs": -1}],
				"mode": "infeasible",
				"steps": [{"rule": "conIndex", "row": 0}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_zero_dim_missing_incumbent_optimal",
			raw: `{
				"n": 0, "objConst": 0, "obj": [], "isInt": [], "lb": [], "ub": [],
				"baseRows": [],
				"mode": "optimal",
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_zero_dim_null_incumbent_optimal",
			raw: `{
				"n": 0, "objConst": 0, "obj": [], "isInt": [], "lb": [], "ub": [],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": null,
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_maximize_true_on_instance",
			raw: `{
				"maximize": true,
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": [0],
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_sense_max_on_orig",
			raw: `{
				"orig": {"sense": "max", "n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5], "baseRows": []},
				"presolve": [],
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": [0],
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_string_bound_in_assume",
			raw: `{
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [2], "ub": [5],
				"baseRows": [],
				"mode": "infeasible",
				"steps": [
					{"rule": "assume", "col": 0, "sense": "<=", "bound": "1"},
					{"rule": "assume", "col": 0, "sense": ">=", "bound": 2},
					{"rule": "boundConflict", "col": 0, "ubRef": 0},
					{"rule": "boundConflict", "col": 0, "lbRef": 1},
					{"rule": "branch", "col": 0, "splitVal": 1, "leftAsm": 0, "rightAsm": 1, "left": 2, "right": 3}
				],
				"rootStep": 4
			}`,
			wantValid: false,
		},
		{
			name: "reject_string_splitVal_in_branch",
			raw: `{
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": [0],
				"steps": [
					{"rule": "assume", "col": 0, "sense": "<=", "bound": 0},
					{"rule": "assume", "col": 0, "sense": ">=", "bound": 1},
					{"rule": "safeDual", "refs": [], "boundAsms": [0]},
					{"rule": "safeDual", "refs": [], "boundAsms": [1]},
					{"rule": "branch", "col": 0, "splitVal": "0", "leftAsm": 0, "rightAsm": 1, "left": 2, "right": 3}
				],
				"rootStep": 4
			}`,
			wantValid: false,
		},
		{
			name: "reject_string_divisor_in_presolve_gcdRowDiv",
			raw: `{
				"orig": {"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5], "baseRows": [{"coeffs": [2], "sense": ">=", "rhs": 2}]},
				"presolve": [{"op": "gcdRowDiv", "row": 0, "divisor": "2"}],
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [{"coeffs": [1], "sense": ">=", "rhs": 1}],
				"mode": "optimal",
				"incumbent": [1],
				"steps": [{"rule": "safeDual", "refs": [{"id": 0, "mult": 1}]}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_string_col_in_presolve",
			raw: `{
				"orig": {"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5], "baseRows": []},
				"presolve": [{"op": "redundantRow", "row": "0"}],
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": [0],
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_huge_zero_exponent_in_rat",
			raw: `{
				"n": 1, "objConst": 0e-50000, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": [0],
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "valid_zero_at_exact_exponent_bound",
			raw: `{
				"n": 1, "objConst": 0e10000, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": [0],
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: true,
		},
		{
			name: "reject_zero_past_exponent_bound",
			raw: `{
				"n": 1, "objConst": 0e10001, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": [0],
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "valid_bound_mode_sparse_incumbent",
			raw: `{
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [2], "ub": [5],
				"baseRows": [],
				"mode": "bound",
				"targetLB": 2,
				"incumbent": {"terms": [{"col": 0, "coeff": 2}]},
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: true,
		},
		{
			name: "reject_null_steps",
			raw: `{
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": [0],
				"steps": null,
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_missing_steps",
			raw: `{
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [0], "ub": [5],
				"baseRows": [],
				"mode": "optimal",
				"incumbent": [0],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_bound_mode_bad_incumbent_zero_dim",
			raw: `{
				"n": 0, "objConst": 0, "obj": [], "isInt": [], "lb": [], "ub": [],
				"baseRows": [],
				"mode": "bound",
				"targetLB": 0,
				"incumbent": 123,
				"steps": [{"rule": "safeDual", "refs": []}],
				"rootStep": 0
			}`,
			wantValid: false,
		},
		{
			name: "reject_string_lbRef_in_boundConflict",
			raw: `{
				"n": 1, "objConst": 0, "obj": [1], "isInt": [true], "lb": [2], "ub": [5],
				"baseRows": [],
				"mode": "infeasible",
				"steps": [
					{"rule": "assume", "col": 0, "sense": ">=", "bound": 3},
					{"rule": "assume", "col": 0, "sense": "<=", "bound": 2},
					{"rule": "boundConflict", "col": 0, "lbRef": "0", "ubRef": 1},
					{"rule": "branch", "col": 0, "splitVal": 2, "leftAsm": 1, "rightAsm": 0, "left": 2, "right": 2}
				],
				"rootStep": 3
			}`,
			wantValid: false,
		},
		{
			name: "reject_string_orbitAsms_in_orbitBranch",
			raw: `{
				"n": 2, "objConst": 0, "obj": [1, 1], "isInt": [true, true], "lb": [0, 0], "ub": [1, 1],
				"baseRows": [{"coeffs": [1, 1], "sense": ">=", "rhs": 1}],
				"mode": "optimal",
				"incumbent": [1, 0],
				"steps": [
					{"rule": "assume", "col": 0, "sense": "<=", "bound": 0},
					{"rule": "assume", "col": 1, "sense": "<=", "bound": 0},
					{"rule": "farkas", "refs": [{"id": 0, "mult": -1}, {"id": 1, "mult": 1}, {"id": 2, "mult": 1}]},
					{"rule": "assume", "col": 0, "sense": ">=", "bound": 1},
					{"rule": "safeDual", "refs": [], "boundAsms": [4]},
					{
						"rule": "orbitBranch", "col": 0, "leftAsm": 1, "rightAsm": 4, "left": 3, "right": 5,
						"orbitAsms": ["2"],
						"witnesses": [{"companion": 1, "colPerm": [1, 0], "rowPerm": [0]}]
					}
				],
				"rootStep": 5
			}`,
			wantValid: false,
		},
	}

	checkLean := FormalOracleEnabled()
	for _, tc := range cases {
		_, goErr := verifyMiniVIPRBytesPoll([]byte(tc.raw), nil, nil)
		goOK := goErr == nil
		if goOK != tc.wantValid {
			t.Fatalf("%s: Go verifyMiniVIPRBytes ok=%v (err=%v), want %v", tc.name, goOK, goErr, tc.wantValid)
		}
		if checkLean {
			resp, err := FormalCheckVIPRJSONL(t, []byte(tc.raw))
			if err != nil {
				t.Fatalf("%s: FormalCheckVIPRJSONL transport error: %v", tc.name, err)
			}
			if resp.OK != tc.wantValid {
				t.Fatalf("%s: Lean vipr-check ok=%v (err=%s), want %v", tc.name, resp.OK, resp.Error, tc.wantValid)
			}
		}
	}
}

// TestDecodeVIPRVecTermsContract pins the vector parser that base rows, the objective, and
// incumbents share: decodeVIPRVecTerms returns the nonzero terms in increasing column order,
// summing the sparse terms of one column, and decodeVIPRVec returns the same terms with their
// dense form. Each rejected input fails one check of the parser.
func TestDecodeVIPRVecTermsContract(t *testing.T) {
	t.Parallel()
	type term struct {
		col int
		val string
	}
	accept := []struct {
		name string
		n    int
		raw  string
		want []term
	}{
		{"dense", 3, `[0,{"num":"3","den":"2"},-2]`, []term{{1, "3/2"}, {2, "-2"}}},
		{"dense_all_zero", 2, `[0,"0/7"]`, nil},
		{"sparse_unsorted_duplicates", 4, `{"terms":[{"col":3,"coeff":1},{"col":0,"coeff":"2"},{"col":3,"coeff":"1/2"}]}`, []term{{0, "2"}, {3, "3/2"}}},
		{"sparse_cancel_then_reappear", 2, `{"terms":[{"col":1,"coeff":1},{"col":1,"coeff":-1},{"col":1,"coeff":5}]}`, []term{{1, "5"}}},
		{"sparse_zero_coeff", 2, `{"terms":[{"col":0,"coeff":0}]}`, nil},
		{"sparse_empty", 0, `{"terms":[]}`, nil},
	}
	for _, tc := range accept {
		terms, ok := decodeVIPRVecTerms(tc.n, viprRawJSON(tc.raw))
		dense, denseTerms, okDense := decodeVIPRVec(tc.n, viprRawJSON(tc.raw))
		if !ok || !okDense {
			t.Fatalf("%s: %s rejected (terms ok=%v, dense ok=%v)", tc.name, tc.raw, ok, okDense)
		}
		want := make([]*big.Rat, tc.n)
		for j := range want {
			want[j] = new(big.Rat)
		}
		for _, w := range tc.want {
			if _, okW := want[w.col].SetString(w.val); !okW {
				t.Fatalf("%s: bad expected value %q", tc.name, w.val)
			}
		}
		for _, got := range [][]certRatTerm{terms, denseTerms} {
			if len(got) != len(tc.want) {
				t.Fatalf("%s: %d terms, want %d", tc.name, len(got), len(tc.want))
			}
			for k, w := range tc.want {
				if got[k].col != w.col || got[k].val.Cmp(want[w.col]) != 0 {
					t.Fatalf("%s: term %d is (%d, %s), want (%d, %s)", tc.name, k, got[k].col, got[k].val.RatString(), w.col, w.val)
				}
			}
		}
		if len(dense) != tc.n {
			t.Fatalf("%s: dense length %d, want %d", tc.name, len(dense), tc.n)
		}
		for j := range dense {
			if dense[j].Cmp(want[j]) != 0 {
				t.Fatalf("%s: dense[%d] = %s, want %s", tc.name, j, dense[j].RatString(), want[j].RatString())
			}
		}
	}

	reject := []struct {
		name string
		n    int
		raw  string
	}{
		{"negative_dimension", -1, `[]`},
		{"dense_too_long", 2, `[1,2,3]`},
		{"dense_bad_element", 2, `[1,"x"]`},
		{"sparse_col_past_end", 2, `{"terms":[{"col":2,"coeff":1}]}`},
		{"sparse_negative_col", 2, `{"terms":[{"col":-1,"coeff":1}]}`},
		{"sparse_zero_denominator", 2, `{"terms":[{"col":0,"coeff":"1/0"}]}`},
		{"not_a_vector", 1, `"1"`},
		{"empty", 1, ``},
	}
	for _, tc := range reject {
		if _, ok := decodeVIPRVecTerms(tc.n, viprRawJSON(tc.raw)); ok {
			t.Fatalf("%s: decodeVIPRVecTerms(%d, %s) accepted", tc.name, tc.n, tc.raw)
		}
		if _, _, ok := decodeVIPRVec(tc.n, viprRawJSON(tc.raw)); ok {
			t.Fatalf("%s: decodeVIPRVec(%d, %s) accepted", tc.name, tc.n, tc.raw)
		}
	}
}

// TestVIPRJSONObjectDuplicateKeysMatchJSONText checks the duplicate-key check of both object
// scanners against encoding/json/jsontext, which rejects a repeated member name by default. The
// objects hold 1 to 40 keys and repeat a key among the first viprSmallObjectKeys keys, which the
// scanners compare linearly, at the next key, where they move the keys into a map, and past it.
func TestVIPRJSONObjectDuplicateKeysMatchJSONText(t *testing.T) {
	t.Parallel()
	build := func(n, dupAt, dupOf int) string {
		var sb strings.Builder
		sb.WriteByte('{')
		for i := range n {
			if i > 0 {
				sb.WriteByte(',')
			}
			k := i
			if i == dupAt {
				k = dupOf
			}
			fmt.Fprintf(&sb, `"k%d":%d`, k, i)
		}
		sb.WriteByte('}')
		return sb.String()
	}
	cases, rejected := 0, 0
	for _, n := range []int{1, 2, 3, 4, 15, 16, 17, 18, 40} {
		for dupAt := -1; dupAt < n; dupAt++ {
			dupOfs := []int{0, dupAt - 1}
			if dupAt <= 0 {
				dupOfs = []int{-1}
			}
			for _, dupOf := range dupOfs {
				obj := build(n, dupAt, dupOf)
				want := jsontext.Value(obj).IsValid()
				for _, raw := range []string{obj, "[" + obj + "]"} {
					if _, got := trimVIPRJSON(viprRawJSON(raw)); got != want {
						t.Fatalf("trimVIPRJSON(%s) = %v, jsontext %v", raw, got, want)
					}
				}
				if got := viprScanObject(viprRawJSON(obj), func(string, viprRawJSON) bool { return true }); got != want {
					t.Fatalf("viprScanObject(%s) = %v, jsontext %v", obj, got, want)
				}
				cases++
				if !want {
					rejected++
				}
			}
		}
	}
	if cases < 200 || rejected < 100 {
		t.Fatalf("weak coverage: %d objects, %d with a repeated key", cases, rejected)
	}
}

// TestVIPRJSONStringScannersAgree checks the contract of scanVIPRJSONStringBytes: a string
// without escapes takes its own loop, an escaped one falls back to scanVIPRJSONString, and both
// accept the same inputs and decode them to the same bytes. The strings mix plain bytes, every
// JSON escape, \u sequences with and without surrogates, malformed escapes, control bytes, and
// truncation, and over half of them reach the fallback.
func TestVIPRJSONStringScannersAgree(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewPCG(0x57, 0x2a))
	pieces := []string{
		"a", "z", " ", "\u00e9", "é", "\\", "\\\"", "\\/", "\\b", "\\f", "\\n", "\\r", "\\t",
		"\\u0041", "\\u00E9", "\\ud83d\\ude00", "\\ud83d", "\\ude00", "\\u12", "\\x", "\\",
		"\x01", "\x1f", "\"", "\xff",
	}
	agreed, escaped := 0, 0
	for range 50_000 {
		var sb strings.Builder
		sb.WriteByte('"')
		for range rng.IntN(8) {
			sb.WriteString(pieces[rng.IntN(len(pieces))])
		}
		if rng.IntN(5) > 0 {
			sb.WriteByte('"')
		}
		b := []byte(sb.String())
		if rng.IntN(10) == 0 {
			b = b[:rng.IntN(len(b)+1)]
		}
		got, gotNext, gotOK := scanVIPRJSONStringBytes(b, 0)
		want, wantNext, wantOK := scanVIPRJSONString(b, 0)
		if gotOK != wantOK || (gotOK && (gotNext != wantNext || string(got) != want)) {
			t.Fatalf("%q: bytes scanner (%q, %d, %v), string scanner (%q, %d, %v)", b, got, gotNext, gotOK, want, wantNext, wantOK)
		}
		agreed++
		if strings.Contains(string(b), "\\") {
			escaped++
		}
	}
	if escaped < agreed/2 {
		t.Fatalf("weak coverage: %d of %d strings hold an escape", escaped, agreed)
	}
}
