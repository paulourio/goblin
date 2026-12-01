package goblin

import (
	"math"
	"math/big"
	"slices"
	"time"
)

const (
	// hnfMaxCompRows and hnfMaxCompCols bound per-component Column HNF work
	// so large feasible equality blocks stay fast.
	hnfMaxCompRows = 64
	hnfMaxCompCols = 128

	// hnfMaxEntryBits caps intermediate big.Int growth during unimodular
	// column reduction and triangular back-substitution.
	hnfMaxEntryBits = 512

	// hnfFloatMaxShift allows exact power-of-two scaling (up to 1024) on
	// default float64 rows while keeping scale * presolveFeasTol < 0.5.
	hnfFloatMaxShift = 10

	// hnfMaxRatDenomBits caps per-row LCM denominator bit length in exact mode.
	hnfMaxRatDenomBits = 2048
)

var hnfBigOne = big.NewInt(1)

// intEqHNFProof certifies that a pure-integer equality subsystem A x = b has
// no integer solution. For denom > 0, every entry of (u^T A) is divisible by
// denom while (u^T b) is not. For denom == 0, (u^T A) == 0 and (u^T b) != 0.
type intEqHNFProof struct {
	// origRows holds the problem constraint indices for rows in the combination.
	origRows []int
	// mults holds the integer multipliers u_r applied to the scaled integer rows.
	mults []*big.Int
	// scales holds the positive integer clearing scales s_r (1 when already integral).
	scales []*big.Int
	// denom is g > 0 for a GCD contradiction, or 0 for a linear contradiction.
	denom *big.Int
	// combRHS is u^T b for the scaled integer rows.
	combRHS *big.Int
	// For default-mode observer export, sysRows/sysRHS hold the dense integer matrix.
	sysCols int
	sysRows [][]*big.Int
	sysRHS  []*big.Int
}

// intEqSparseRow is one exact integer equality row after clearing denominators
// and substituting any fixed variables.
type intEqSparseRow struct {
	origRow int
	cols    []int
	vals    []*big.Int
	rhs     *big.Int
	scale   *big.Int
}

// hasInfeasibleIntegerEqSystem checks whether the pure-integer equality rows of p
// admit no integer point, using exact Column HNF per connected component.
// In default mode (exactMode == false), only rows with exact integer (or exact
// small power-of-two) coefficients and uniquely pinned integer RHS within
// presolveFeasTol participate, so non-dyadic float models are never falsely rejected.
func hasInfeasibleIntegerEqSystem(p *CompiledProblem, exactMode bool, deadline time.Time, done <-chan struct{}) bool {
	if p == nil || !p.isMIP || p.numConstraints < 2 || p.numVars == 0 {
		return false
	}
	if exactMode {
		_, ok := findExactIntEqSystemInfeas(p, deadline, done)
		return ok
	}
	_, ok := findFloatIntEqSystemInfeas(p, deadline, done)
	return ok
}

// floatPow2Scale returns the smallest shift in [0, hnfFloatMaxShift] such that
// math.Ldexp(v, shift) is an exact integer with magnitude <= presolveGCDMaxCoeff.
func floatPow2Scale(v float64) (int, bool) {
	if isNonFinite(v) {
		return 0, false
	}
	if v == 0 {
		return 0, true
	}
	for shift := 0; shift <= hnfFloatMaxShift; shift++ {
		sv := math.Ldexp(v, shift)
		if math.Abs(sv) > presolveGCDMaxCoeff {
			return 0, false
		}
		if sv == math.Round(sv) {
			return shift, true
		}
	}
	return 0, false
}

// extractFloatIntEqRow converts a float64 equality row into an exact integer row
// when all non-fixed variables are integer, all coefficients scale exactly by a
// power of two <= 2^hnfFloatMaxShift, and the tolerance interval [s*rhs - s*tol,
// s*rhs + s*tol] pins a unique integer RHS. If that interval is empty, singleRowInf
// is returned as true.
func extractFloatIntEqRow(
	origRow int,
	cols []int,
	vals []float64,
	rhs float64,
	varCat []VarCategory,
	lb, ub []float64,
) (row intEqSparseRow, ok bool, singleRowInf bool) {
	if len(cols) == 0 || isNonFinite(rhs) {
		return intEqSparseRow{}, false, false
	}
	maxShift := 0
	adjRHS := rhs
	freeCount := 0
	for k, col := range cols {
		v := vals[k]
		if v == 0 {
			continue
		}
		if isNonFinite(v) {
			return intEqSparseRow{}, false, false
		}
		if lb[col] == ub[col] && !isNonFinite(lb[col]) {
			// Fixed variable: subtract v * lb[col] only when both are exact small integers
			// or exact small dyadics so float rounding cannot perturb adjRHS.
			sV, okV := floatPow2Scale(v)
			sX, okX := floatPow2Scale(lb[col])
			if !okV || !okX || sV+sX > hnfFloatMaxShift {
				return intEqSparseRow{}, false, false
			}
			prod := v * lb[col]
			if math.Abs(prod) > presolveGCDMaxCoeff {
				return intEqSparseRow{}, false, false
			}
			adjRHS -= prod
			if math.Abs(adjRHS) > presolveGCDMaxCoeff {
				return intEqSparseRow{}, false, false
			}
			if sV+sX > maxShift {
				maxShift = sV + sX
			}
			continue
		}
		if varCat[col] == Continuous {
			return intEqSparseRow{}, false, false
		}
		sh, okS := floatPow2Scale(v)
		if !okS {
			return intEqSparseRow{}, false, false
		}
		if sh > maxShift {
			maxShift = sh
		}
		freeCount++
	}
	if freeCount == 0 {
		if math.Abs(adjRHS) > presolveFeasTol {
			return intEqSparseRow{}, false, true
		}
		return intEqSparseRow{}, false, false
	}
	// Verify every scaled coefficient fits safely within presolveGCDMaxCoeff.
	for k, col := range cols {
		v := vals[k]
		if v == 0 || (lb[col] == ub[col] && !isNonFinite(lb[col])) {
			continue
		}
		sv := math.Ldexp(v, maxShift)
		if math.Abs(sv) > presolveGCDMaxCoeff || sv != math.Round(sv) {
			return intEqSparseRow{}, false, false
		}
	}
	srhs := math.Ldexp(adjRHS, maxShift)
	if math.Abs(srhs) > presolveGCDMaxCoeff {
		return intEqSparseRow{}, false, false
	}
	tol := math.Ldexp(presolveFeasTol, maxShift)
	loInt := int64(math.Ceil(srhs - tol))
	hiInt := int64(math.Floor(srhs + tol))
	if loInt > hiInt {
		return intEqSparseRow{}, false, true
	}
	if loInt != hiInt {
		return intEqSparseRow{}, false, false
	}
	outCols := make([]int, 0, freeCount)
	outVals := make([]*big.Int, 0, freeCount)
	for k, col := range cols {
		v := vals[k]
		if v == 0 || (lb[col] == ub[col] && !isNonFinite(lb[col])) {
			continue
		}
		iv := int64(math.Round(math.Ldexp(v, maxShift)))
		if iv == 0 {
			continue
		}
		outCols = append(outCols, col)
		outVals = append(outVals, big.NewInt(iv))
	}
	if len(outCols) == 0 {
		return intEqSparseRow{}, false, loInt != 0
	}
	return intEqSparseRow{
		origRow: origRow,
		cols:    outCols,
		vals:    outVals,
		rhs:     big.NewInt(loInt),
		scale:   big.NewInt(1 << maxShift),
	}, true, false
}

// countCandidateFloatEqRows performs a zero-allocation pre-scan to avoid any
// allocations when fewer than two pure-integer equality rows exist.
func countCandidateFloatEqRows(p *CompiledProblem) int {
	cnt := 0
	for i := range p.numConstraints {
		if p.rowSense[i] != Equal {
			continue
		}
		s, e := p.rowPtr[i], p.rowPtr[i+1]
		if s == e {
			continue
		}
		allInt := true
		for k := s; k < e; k++ {
			col := p.colIdx[k]
			if p.rowVal[k] == 0 {
				continue
			}
			if p.varCat[col] == Continuous && !(p.varLB[col] == p.varUB[col] && !isNonFinite(p.varLB[col])) {
				allInt = false
				break
			}
		}
		if allInt {
			cnt++
			if cnt >= 2 {
				return cnt
			}
		}
	}
	return cnt
}

// collectSmallSharedRowGroups partitions candidate row indices [0..numCand-1]
// into connected components by shared non-fixed columns, returning only
// components with 2 <= size <= hnfMaxCompRows. When no two candidate rows share
// a column (for example, disjoint assignment equalities), it returns nil after
// a single flat scan with zero big.Int or map allocations.
func collectSmallSharedRowGroups(
	numVars, numCand int,
	forEachRowCol func(candIdx int, visit func(col int)),
) [][]int {
	if numCand < 2 || numVars <= 0 {
		return nil
	}
	colOwner := make([]int, numVars)
	hasShared := false
	curID := 0
	scanVisit := func(col int) {
		if prev := colOwner[col]; prev == 0 {
			colOwner[col] = curID
		} else if prev != curID {
			hasShared = true
		}
	}
	for idx := range numCand {
		curID = idx + 1
		forEachRowCol(idx, scanVisit)
	}
	if !hasShared {
		return nil
	}
	parent := make([]int, numCand)
	for i := range numCand {
		parent[i] = i
	}
	find := func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	union := func(a, b int) {
		ra, rb := find(a), find(b)
		if ra != rb {
			if ra < rb {
				parent[rb] = ra
			} else {
				parent[ra] = rb
			}
		}
	}
	clear(colOwner)
	curIdx := 0
	unionVisit := func(col int) {
		if prev := colOwner[col]; prev == 0 {
			colOwner[col] = curID
		} else if prev != curID {
			union(prev-1, curIdx)
		}
	}
	for idx := range numCand {
		curIdx = idx
		curID = idx + 1
		forEachRowCol(idx, unionVisit)
	}
	compSize := make([]int, numCand)
	for i := range numCand {
		compSize[find(i)]++
	}
	qualCount := 0
	for i := range numCand {
		if parent[i] == i && compSize[i] >= 2 && compSize[i] <= hnfMaxCompRows {
			qualCount++
		}
	}
	if qualCount == 0 {
		return nil
	}
	rootToSlot := make([]int, numCand)
	groups := make([][]int, 0, qualCount)
	for i := range numCand {
		if parent[i] == i && compSize[i] >= 2 && compSize[i] <= hnfMaxCompRows {
			rootToSlot[i] = len(groups) + 1
			groups = append(groups, make([]int, 0, compSize[i]))
		}
	}
	for i := range numCand {
		root := find(i)
		if slot := rootToSlot[root]; slot > 0 {
			groups[slot-1] = append(groups[slot-1], i)
		}
	}
	return groups
}

func findFloatIntEqSystemInfeas(p *CompiledProblem, deadline time.Time, done <-chan struct{}) (*intEqHNFProof, bool) {
	if countCandidateFloatEqRows(p) < 2 {
		return nil, false
	}
	candRows := make([]int, 0, 8)
	for i := range p.numConstraints {
		if p.rowSense[i] != Equal {
			continue
		}
		s, e := p.rowPtr[i], p.rowPtr[i+1]
		if s == e {
			continue
		}
		allInt := true
		for k := s; k < e; k++ {
			if p.rowVal[k] == 0 {
				continue
			}
			col := p.colIdx[k]
			if p.varCat[col] == Continuous && (p.varLB[col] != p.varUB[col] || isNonFinite(p.varLB[col])) {
				allInt = false
				break
			}
		}
		if allInt {
			candRows = append(candRows, i)
		}
	}
	groups := collectSmallSharedRowGroups(p.numVars, len(candRows), func(ci int, visit func(int)) {
		rIdx := candRows[ci]
		for k := p.rowPtr[rIdx]; k < p.rowPtr[rIdx+1]; k++ {
			if p.rowVal[k] == 0 {
				continue
			}
			col := p.colIdx[k]
			if p.varLB[col] == p.varUB[col] && !isNonFinite(p.varLB[col]) {
				continue
			}
			visit(col)
		}
	})
	for _, grp := range groups {
		if stopRequested(deadline, done) {
			return nil, false
		}
		eqRows := make([]intEqSparseRow, 0, len(grp))
		for _, ci := range grp {
			i := candRows[ci]
			s, e := p.rowPtr[i], p.rowPtr[i+1]
			r, ok, singleInf := extractFloatIntEqRow(i, p.colIdx[s:e], p.rowVal[s:e], p.rowRHS[i], p.varCat, p.varLB, p.varUB)
			if singleInf {
				return nil, true
			}
			if ok {
				eqRows = append(eqRows, r)
			}
		}
		if len(eqRows) < 2 {
			continue
		}
		if proof, infeas := checkSparseIntEqComponents(eqRows, p.numVars, false, deadline, done); infeas {
			return proof, true
		}
	}
	return nil, false
}

// checkPresolveIntEqSystem checks the active pure-integer equality rows inside
// presolveWithObserver, optionally reporting any discovered HNF infeasibility
// proof to obs for Track 2A verification.
func checkPresolveIntEqSystem(
	orig *CompiledProblem,
	rows []presolveWorkRow,
	lb, ub []float64,
	obs *presolveObserver,
	deadline time.Time,
	done <-chan struct{},
) bool {
	if !orig.isMIP || len(rows) < 2 {
		return false
	}
	// Zero-allocation pre-scan: skip immediately when fewer than two pure-integer
	// equality rows exist.
	cand := 0
	for i := range rows {
		r := &rows[i]
		if !r.active || r.sense != Equal || len(r.cols) == 0 {
			continue
		}
		allInt := true
		for k, col := range r.cols {
			if r.vals[k] == 0 {
				continue
			}
			if orig.varCat[col] == Continuous && (lb[col] != ub[col] || isNonFinite(lb[col])) {
				allInt = false
				break
			}
		}
		if allInt {
			cand++
			if cand >= 2 {
				break
			}
		}
	}
	if cand < 2 {
		return false
	}

	candRows := make([]int, 0, 8)
	for i := range rows {
		r := &rows[i]
		if !r.active || r.sense != Equal || len(r.cols) == 0 {
			continue
		}
		allInt := true
		for k, col := range r.cols {
			if r.vals[k] == 0 {
				continue
			}
			if orig.varCat[col] == Continuous && (lb[col] != ub[col] || isNonFinite(lb[col])) {
				allInt = false
				break
			}
		}
		if allInt {
			candRows = append(candRows, i)
		}
	}
	groups := collectSmallSharedRowGroups(orig.numVars, len(candRows), func(ci int, visit func(int)) {
		r := &rows[candRows[ci]]
		for k, col := range r.cols {
			if r.vals[k] == 0 || (lb[col] == ub[col] && !isNonFinite(lb[col])) {
				continue
			}
			visit(col)
		}
	})
	if len(groups) == 0 {
		return false
	}

	wantDetail := obs != nil && obs.onMultiRowIntEqInfeas != nil
	for _, grp := range groups {
		if stopRequested(deadline, done) {
			return false
		}
		eqRows := make([]intEqSparseRow, 0, len(grp))
		for _, ci := range grp {
			i := candRows[ci]
			r := &rows[i]
			sr, ok, singleInf := extractFloatIntEqRow(i, r.cols, r.vals, r.rhs, orig.varCat, lb, ub)
			if singleInf {
				return true
			}
			if ok {
				eqRows = append(eqRows, sr)
			}
		}
		if len(eqRows) < 2 {
			continue
		}
		proof, infeas := checkSparseIntEqComponents(eqRows, orig.numVars, wantDetail, deadline, done)
		if infeas {
			if wantDetail && proof != nil {
				obs.onMultiRowIntEqInfeas(proof)
			}
			return true
		}
	}
	return false
}

// findExactIntEqSystemInfeas runs exact rational denominator clearing + Column HNF
// directly on p (honoring exactOrig when present).
func findExactIntEqSystemInfeas(p *CompiledProblem, deadline time.Time, done <-chan struct{}) (*intEqHNFProof, bool) {
	if p == nil || !p.isMIP || p.numConstraints < 2 || p.numVars == 0 {
		return nil, false
	}
	if p.exactOrig == nil && countCandidateFloatEqRows(p) < 2 {
		return nil, false
	}
	type candExact struct {
		rowIdx int
		cols   []int
		vals   []*big.Rat
		rhs    *big.Rat
	}
	fixedVal := func(col int) (*big.Rat, bool) {
		hasLB, lb, okL := exactVarLBRat(p, col)
		hasUB, ub, okU := exactVarUBRat(p, col)
		if okL && okU && hasLB && hasUB && lb.Cmp(ub) == 0 {
			return lb, true
		}
		return nil, false
	}
	// Pre-filter candidate row indices using the compiled sparsity pattern when exactOrig is absent.
	var cands []candExact
	if p.exactOrig == nil {
		candRows := make([]int, 0, 8)
		for i := range p.numConstraints {
			if p.rowSense[i] != Equal || p.rowPtr[i] == p.rowPtr[i+1] {
				continue
			}
			allInt := true
			for k := p.rowPtr[i]; k < p.rowPtr[i+1]; k++ {
				if p.rowVal[k] == 0 {
					continue
				}
				col := p.colIdx[k]
				if p.varCat[col] == Continuous && (p.varLB[col] != p.varUB[col] || isNonFinite(p.varLB[col])) {
					allInt = false
					break
				}
			}
			if allInt {
				candRows = append(candRows, i)
			}
		}
		groups := collectSmallSharedRowGroups(p.numVars, len(candRows), func(ci int, visit func(int)) {
			rIdx := candRows[ci]
			for k := p.rowPtr[rIdx]; k < p.rowPtr[rIdx+1]; k++ {
				if p.rowVal[k] == 0 {
					continue
				}
				col := p.colIdx[k]
				if p.varLB[col] == p.varUB[col] && !isNonFinite(p.varLB[col]) {
					continue
				}
				visit(col)
			}
		})
		isIntCol := func(col int) bool { return p.varCat[col] != Continuous }
		for _, grp := range groups {
			if stopRequested(deadline, done) {
				return nil, false
			}
			eqRows := make([]intEqSparseRow, 0, len(grp))
			for _, ci := range grp {
				i := candRows[ci]
				cols, vals, okC := exactCanonicalRowTermsRat(p, i)
				if !okC || len(cols) == 0 {
					continue
				}
				rhsRat, okR := exactRowRHSRat(p, i)
				if !okR {
					continue
				}
				sr, ok, singleInf := extractRatIntEqRow(i, cols, vals, rhsRat, isIntCol, fixedVal)
				if singleInf {
					return nil, true
				}
				if ok {
					eqRows = append(eqRows, sr)
				}
			}
			if len(eqRows) < 2 {
				continue
			}
			if proof, infeas := checkSparseIntEqComponents(eqRows, p.numVars, false, deadline, done); infeas {
				return proof, true
			}
		}
		return nil, false
	}

	cands = make([]candExact, 0, 8)
	for i := range p.numConstraints {
		if p.rowSense[i] != Equal {
			continue
		}
		cols, vals, okC := exactCanonicalRowTermsRat(p, i)
		if !okC || len(cols) == 0 {
			continue
		}
		rhsRat, okR := exactRowRHSRat(p, i)
		if !okR {
			continue
		}
		cands = append(cands, candExact{rowIdx: i, cols: cols, vals: vals, rhs: rhsRat})
	}
	if len(cands) < 2 {
		return nil, false
	}
	isIntCol := func(col int) bool { return p.varCat[col] != Continuous }
	eqRows := make([]intEqSparseRow, 0, len(cands))
	for _, ce := range cands {
		sr, ok, singleInf := extractRatIntEqRow(ce.rowIdx, ce.cols, ce.vals, ce.rhs, isIntCol, fixedVal)
		if singleInf {
			return nil, true
		}
		if ok {
			eqRows = append(eqRows, sr)
		}
	}
	if len(eqRows) < 2 {
		return nil, false
	}
	return checkSparseIntEqComponents(eqRows, p.numVars, false, deadline, done)
}

// extractRatIntEqRow clears denominators of a rational equality row into an
// exact integer equality row after substituting fixed variables.
func extractRatIntEqRow(
	origRow int,
	cols []int,
	vals []*big.Rat,
	rhs *big.Rat,
	isIntCol func(col int) bool,
	fixedVal func(col int) (*big.Rat, bool),
) (row intEqSparseRow, ok bool, singleRowInf bool) {
	if len(cols) == 0 || rhs == nil {
		return intEqSparseRow{}, false, false
	}
	adjRHS := new(big.Rat).Set(rhs)
	var freeCols []int
	var freeVals []*big.Rat
	var prod big.Rat
	for k, col := range cols {
		v := vals[k]
		if v == nil || v.Sign() == 0 {
			continue
		}
		if fv, isFixed := fixedVal(col); isFixed {
			prod.Mul(v, fv)
			adjRHS.Sub(adjRHS, &prod)
			continue
		}
		if !isIntCol(col) {
			return intEqSparseRow{}, false, false
		}
		freeCols = append(freeCols, col)
		freeVals = append(freeVals, v)
	}
	if len(freeCols) == 0 {
		return intEqSparseRow{}, false, adjRHS.Sign() != 0
	}
	// Compute LCM of denominators across all free coefficients and adjRHS.
	lcm := big.NewInt(1)
	var g, tmp big.Int
	updateLCM := func(den *big.Int) bool {
		if den.Cmp(hnfBigOne) == 0 {
			return true
		}
		g.GCD(nil, nil, lcm, den)
		tmp.Quo(den, &g)
		lcm.Mul(lcm, &tmp)
		return lcm.BitLen() <= hnfMaxRatDenomBits
	}
	for _, v := range freeVals {
		if !updateLCM(v.Denom()) {
			return intEqSparseRow{}, false, false
		}
	}
	if !updateLCM(adjRHS.Denom()) {
		return intEqSparseRow{}, false, false
	}
	intVals := make([]*big.Int, len(freeVals))
	for k, v := range freeVals {
		q := new(big.Int).Quo(lcm, v.Denom())
		q.Mul(q, v.Num())
		if q.BitLen() > hnfMaxEntryBits {
			return intEqSparseRow{}, false, false
		}
		intVals[k] = q
	}
	intRHS := new(big.Int).Quo(lcm, adjRHS.Denom())
	intRHS.Mul(intRHS, adjRHS.Num())
	if intRHS.BitLen() > hnfMaxEntryBits {
		return intEqSparseRow{}, false, false
	}
	return intEqSparseRow{
		origRow: origRow,
		cols:    freeCols,
		vals:    intVals,
		rhs:     intRHS,
		scale:   lcm,
	}, true, false
}

// checkSparseIntEqComponents partitions sparse integer equality rows into
// connected components by shared variable columns and runs Column HNF on each
// component with 2 <= rows <= hnfMaxCompRows and cols <= hnfMaxCompCols.
func checkSparseIntEqComponents(
	eqRows []intEqSparseRow,
	numVars int,
	wantDetail bool,
	deadline time.Time,
	done <-chan struct{},
) (*intEqHNFProof, bool) {
	k := len(eqRows)
	if k < 2 {
		return nil, false
	}
	// Union-find over rows using last seen row per column.
	parent := make([]int, k)
	for i := range k {
		parent[i] = i
	}
	find := func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	union := func(a, b int) {
		ra, rb := find(a), find(b)
		if ra != rb {
			if ra < rb {
				parent[rb] = ra
			} else {
				parent[ra] = rb
			}
		}
	}

	// Sparse column -> first row index map; avoids allocating an O(numVars) array
	// when numVars is large and only a few equality rows exist.
	colOwner := make(map[int]int, min(numVars, k*4))
	for i, r := range eqRows {
		for _, col := range r.cols {
			if prev, exists := colOwner[col]; exists {
				union(prev, i)
			} else {
				colOwner[col] = i
			}
		}
	}

	compRows := make(map[int][]int, k)
	compRoots := make([]int, 0, k)
	for i := range k {
		root := find(i)
		if _, exists := compRows[root]; !exists {
			compRoots = append(compRoots, root)
		}
		compRows[root] = append(compRows[root], i)
	}
	slices.Sort(compRoots)

	for _, root := range compRoots {
		if stopRequested(deadline, done) {
			return nil, false
		}
		rIdxs := compRows[root]
		if len(rIdxs) < 2 || len(rIdxs) > hnfMaxCompRows {
			continue
		}
		// Collect sorted unique columns in this component.
		colMap := make(map[int]int, len(rIdxs)*3)
		compCols := make([]int, 0, len(rIdxs)*3)
		tooWide := false
		for _, ri := range rIdxs {
			for _, col := range eqRows[ri].cols {
				if _, seen := colMap[col]; !seen {
					colMap[col] = len(compCols)
					compCols = append(compCols, col)
					if len(compCols) > hnfMaxCompCols {
						tooWide = true
						break
					}
				}
			}
			if tooWide {
				break
			}
		}
		if tooWide || len(compCols) == 0 {
			continue
		}
		slices.Sort(compCols)
		for localIdx, col := range compCols {
			colMap[col] = localIdx
		}

		m := len(rIdxs)
		n := len(compCols)
		matA := make([][]*big.Int, m)
		vecB := make([]*big.Int, m)
		for i, ri := range rIdxs {
			rowVec := make([]*big.Int, n)
			for j := range n {
				rowVec[j] = new(big.Int)
			}
			r := eqRows[ri]
			for t, col := range r.cols {
				lc := colMap[col]
				rowVec[lc].Add(rowVec[lc], r.vals[t])
			}
			matA[i] = rowVec
			vecB[i] = new(big.Int).Set(r.rhs)
		}

		mults, denom, combRHS, infeas := solveIntEqSystemHNF(matA, vecB, deadline, done)
		if !infeas {
			continue
		}
		// Filter zero multipliers while keeping exact alignment with origRows/scales.
		origRows := make([]int, 0, m)
		nzMults := make([]*big.Int, 0, m)
		scales := make([]*big.Int, 0, m)
		for i, ri := range rIdxs {
			if mults[i].Sign() == 0 {
				continue
			}
			origRows = append(origRows, eqRows[ri].origRow)
			nzMults = append(nzMults, mults[i])
			scales = append(scales, new(big.Int).Set(eqRows[ri].scale))
		}
		if len(origRows) == 0 {
			continue
		}
		proof := &intEqHNFProof{
			origRows: origRows,
			mults:    nzMults,
			scales:   scales,
			denom:    denom,
			combRHS:  combRHS,
		}
		if wantDetail {
			sysRows := make([][]*big.Int, 0, len(origRows))
			sysRHS := make([]*big.Int, 0, len(origRows))
			for i := range m {
				if mults[i].Sign() == 0 {
					continue
				}
				sysRows = append(sysRows, matA[i])
				sysRHS = append(sysRHS, vecB[i])
			}
			proof.sysCols = n
			proof.sysRows = sysRows
			proof.sysRHS = sysRHS
		}
		return proof, true
	}
	return nil, false
}

// roundDivBigInt returns the nearest-integer quotient round(a / b) for b != 0.
func roundDivBigInt(a, b *big.Int) *big.Int {
	q, r := new(big.Int).QuoRem(a, b, new(big.Int))
	if r.Sign() == 0 {
		return q
	}
	twoAbsR := new(big.Int).Abs(r)
	twoAbsR.Lsh(twoAbsR, 1)
	absB := new(big.Int).Abs(b)
	if twoAbsR.Cmp(absB) > 0 {
		if (a.Sign() >= 0) == (b.Sign() >= 0) {
			q.Add(q, hnfBigOne)
		} else {
			q.Sub(q, hnfBigOne)
		}
	}
	return q
}

// solveIntEqSystemHNF decides whether A x = b (A in Z^{m x n}, b in Z^m) admits
// an integer solution x in Z^n via unimodular Column Hermite Normal Form.
// When infeasible, it returns a verified certificate (u, g, u^T b) where:
//   - g > 1, every entry of u^T A is divisible by g, and g does not divide u^T b; or
//   - g == 0, every entry of u^T A is 0, and u^T b != 0.
//
// If intermediate entries exceed hnfMaxEntryBits or the deadline expires, it
// returns (nil, nil, nil, false) safely.
func solveIntEqSystemHNF(
	matA [][]*big.Int,
	vecB []*big.Int,
	deadline time.Time,
	done <-chan struct{},
) (mults []*big.Int, denom, combRHS *big.Int, infeasible bool) {
	m := len(matA)
	if m == 0 {
		return nil, nil, nil, false
	}
	n := len(matA[0])
	if n == 0 {
		for i := range m {
			if vecB[i].Sign() != 0 {
				u := make([]*big.Int, m)
				for r := range m {
					u[r] = new(big.Int)
				}
				u[i].SetInt64(1)
				return u, new(big.Int), new(big.Int).Set(vecB[i]), true
			}
		}
		return nil, nil, nil, false
	}

	// Copy A into working column-HNF matrix H (row-major m x n).
	H := make([][]*big.Int, m)
	for i := range m {
		H[i] = make([]*big.Int, n)
		for j := range n {
			H[i][j] = new(big.Int).Set(matA[i][j])
		}
	}

	pivotRows := make([]int, 0, min(m, n))
	nonPivotRows := make([]int, 0, m)
	var tmp big.Int
	rank := 0

	for i := range m {
		if stopRequested(deadline, done) {
			return nil, nil, nil, false
		}
		if rank == n {
			nonPivotRows = append(nonPivotRows, i)
			continue
		}
		// Repeatedly reduce active columns [rank..n-1] in row i via Euclidean
		// column operations until at most one nonzero entry remains.
		for {
			pivCol := -1
			nzCount := 0
			for c := rank; c < n; c++ {
				if H[i][c].Sign() == 0 {
					continue
				}
				nzCount++
				if pivCol < 0 || H[i][c].CmpAbs(H[i][pivCol]) < 0 {
					pivCol = c
				}
			}
			if nzCount == 0 {
				nonPivotRows = append(nonPivotRows, i)
				break
			}
			if nzCount == 1 {
				if pivCol != rank {
					for r := i; r < m; r++ {
						H[r][rank], H[r][pivCol] = H[r][pivCol], H[r][rank]
					}
				}
				if H[i][rank].Sign() < 0 {
					for r := i; r < m; r++ {
						H[r][rank].Neg(H[r][rank])
					}
				}
				// Kannan-Bachem off-diagonal reduction on columns 0..rank-1:
				// H[0..i-1][rank] is identically zero, so prior rows stay untouched.
				diag := H[i][rank]
				for c := range rank {
					if H[i][c].Sign() == 0 {
						continue
					}
					q := roundDivBigInt(H[i][c], diag)
					if q.Sign() == 0 {
						continue
					}
					for r := i; r < m; r++ {
						if H[r][rank].Sign() == 0 {
							continue
						}
						tmp.Mul(q, H[r][rank])
						H[r][c].Sub(H[r][c], &tmp)
						if H[r][c].BitLen() > hnfMaxEntryBits {
							return nil, nil, nil, false
						}
					}
				}
				pivotRows = append(pivotRows, i)
				rank++
				break
			}
			// Reduce every other nonzero column in [rank..n-1] modulo H[i][pivCol].
			pivVal := H[i][pivCol]
			for c := rank; c < n; c++ {
				if c == pivCol || H[i][c].Sign() == 0 {
					continue
				}
				q := roundDivBigInt(H[i][c], pivVal)
				if q.Sign() == 0 {
					continue
				}
				for r := i; r < m; r++ {
					if H[r][pivCol].Sign() == 0 {
						continue
					}
					tmp.Mul(q, H[r][pivCol])
					H[r][c].Sub(H[r][c], &tmp)
					if H[r][c].BitLen() > hnfMaxEntryBits {
						return nil, nil, nil, false
					}
				}
			}
		}
	}

	// Forward substitution on the lower-triangular r x r block L = H[pivotRows, 0..rank-1].
	z := make([]*big.Int, rank)
	for j := range rank {
		pr := pivotRows[j]
		rem := new(big.Int).Set(vecB[pr])
		for t := range j {
			if H[pr][t].Sign() == 0 || z[t].Sign() == 0 {
				continue
			}
			tmp.Mul(H[pr][t], z[t])
			rem.Sub(rem, &tmp)
		}
		q, mod := new(big.Int).QuoRem(rem, H[pr][j], new(big.Int))
		if mod.Sign() != 0 {
			// Lattice GCD contradiction at pivot j: solve y^T L_{0..j} = e_j^T.
			yRat, okY := backSolveLowerTrans(H, pivotRows[:j+1], nil)
			if !okY {
				return nil, nil, nil, false
			}
			u, g, okC := clearRatMultipliers(m, pivotRows[:j+1], yRat, true)
			if !okC {
				return nil, nil, nil, false
			}
			rhsComb, okV := verifyIntEqHNFProof(matA, vecB, u, g)
			if !okV {
				return nil, nil, nil, false
			}
			return u, g, rhsComb, true
		}
		z[j] = q
	}

	// All pivot variables are integral; check dependent (non-pivot) rows for
	// linear inconsistency (Case 2: u^T A = 0, u^T b != 0).
	for _, nr := range nonPivotRows {
		lhs := new(big.Int)
		for t := range rank {
			if H[nr][t].Sign() == 0 || z[t].Sign() == 0 {
				continue
			}
			tmp.Mul(H[nr][t], z[t])
			lhs.Add(lhs, &tmp)
		}
		if lhs.Cmp(vecB[nr]) == 0 {
			continue
		}
		// Solve w^T L = H[nr][0..rank-1], then y = e_nr - sum_t w_t e_{pivotRows[t]}.
		wRat, okW := backSolveLowerTrans(H, pivotRows, H[nr][:rank])
		if !okW {
			return nil, nil, nil, false
		}
		idxs := make([]int, 0, rank+1)
		rats := make([]*big.Rat, 0, rank+1)
		for t := range rank {
			if wRat[t].Sign() == 0 {
				continue
			}
			idxs = append(idxs, pivotRows[t])
			rats = append(rats, new(big.Rat).Neg(wRat[t]))
		}
		idxs = append(idxs, nr)
		rats = append(rats, big.NewRat(1, 1))
		u, _, okC := clearRatMultipliers(m, idxs, rats, false)
		if !okC {
			return nil, nil, nil, false
		}
		zeroG := new(big.Int)
		rhsComb, okV := verifyIntEqHNFProof(matA, vecB, u, zeroG)
		if !okV {
			return nil, nil, nil, false
		}
		return u, zeroG, rhsComb, true
	}

	return nil, nil, nil, false
}

// backSolveLowerTrans solves y^T L = rhsVec where L is the k x k lower-triangular
// submatrix H[pivotRows[0..k-1], 0..k-1] with positive diagonal entries.
// When rhsVec is nil, it solves y^T L = e_{k-1}^T.
func backSolveLowerTrans(hMat [][]*big.Int, pivotRows []int, rhsVec []*big.Int) ([]*big.Rat, bool) {
	k := len(pivotRows)
	y := make([]*big.Rat, k)
	var term, diagRat big.Rat
	for col := k - 1; col >= 0; col-- {
		sum := new(big.Rat)
		if rhsVec == nil {
			if col == k-1 {
				sum.SetInt64(1)
			}
		} else if rhsVec[col].Sign() != 0 {
			sum.SetInt(rhsVec[col])
		}
		for row := col + 1; row < k; row++ {
			coeff := hMat[pivotRows[row]][col]
			if coeff.Sign() == 0 || y[row].Sign() == 0 {
				continue
			}
			term.SetInt(coeff)
			term.Mul(&term, y[row])
			sum.Sub(sum, &term)
		}
		diag := hMat[pivotRows[col]][col]
		if diag.Sign() <= 0 {
			return nil, false
		}
		diagRat.SetInt(diag)
		sum.Quo(sum, &diagRat)
		if sum.Num().BitLen() > hnfMaxEntryBits || sum.Denom().BitLen() > hnfMaxEntryBits {
			return nil, false
		}
		y[col] = sum
	}
	return y, true
}

// clearRatMultipliers converts sparse rational row multipliers into primitive
// integer multipliers u of length m and denominator g = lcm(denoms(y)).
// When keepDenom is true (GCD case), g is reduced by gcd(u, g) and required > 1.
func clearRatMultipliers(m int, idxs []int, rats []*big.Rat, keepDenom bool) ([]*big.Int, *big.Int, bool) {
	lcm := big.NewInt(1)
	var g, tmp big.Int
	for _, r := range rats {
		if r == nil || r.Sign() == 0 {
			continue
		}
		den := r.Denom()
		if den.Cmp(hnfBigOne) == 0 {
			continue
		}
		g.GCD(nil, nil, lcm, den)
		tmp.Quo(den, &g)
		lcm.Mul(lcm, &tmp)
		if lcm.BitLen() > hnfMaxEntryBits {
			return nil, nil, false
		}
	}
	u := make([]*big.Int, m)
	for i := range m {
		u[i] = new(big.Int)
	}
	for k, idx := range idxs {
		r := rats[k]
		if r == nil || r.Sign() == 0 {
			continue
		}
		q := new(big.Int).Quo(lcm, r.Denom())
		q.Mul(q, r.Num())
		u[idx].Add(u[idx], q)
	}
	// Reduce by overall GCD across u (and lcm when keepDenom is true).
	common := new(big.Int)
	if keepDenom {
		common.Set(lcm)
	}
	for _, ui := range u {
		if ui.Sign() == 0 {
			continue
		}
		tmp.Abs(ui)
		if common.Sign() == 0 {
			common.Set(&tmp)
		} else {
			common.GCD(nil, nil, common, &tmp)
		}
	}
	if common.Cmp(hnfBigOne) > 0 {
		for _, ui := range u {
			if ui.Sign() != 0 {
				ui.Quo(ui, common)
			}
		}
		if keepDenom {
			lcm.Quo(lcm, common)
		}
	}
	if keepDenom && lcm.Cmp(hnfBigOne) <= 0 {
		return nil, nil, false
	}
	return u, lcm, true
}

// verifyIntEqHNFProof directly checks the certificate (u, denom) against the
// original integer matrix (matA, vecB) as a runtime defense-in-depth guard.
func verifyIntEqHNFProof(matA [][]*big.Int, vecB, u []*big.Int, denom *big.Int) (*big.Int, bool) {
	m := len(matA)
	if m == 0 || len(vecB) != m || len(u) != m || denom == nil || denom.Sign() < 0 {
		return nil, false
	}
	n := len(matA[0])
	var prod, rem big.Int
	combRHS := new(big.Int)
	for i := range m {
		if u[i].Sign() == 0 {
			continue
		}
		prod.Mul(u[i], vecB[i])
		combRHS.Add(combRHS, &prod)
	}
	if denom.Sign() == 0 {
		if combRHS.Sign() == 0 {
			return nil, false
		}
		for j := range n {
			colSum := new(big.Int)
			for i := range m {
				if u[i].Sign() == 0 || matA[i][j].Sign() == 0 {
					continue
				}
				prod.Mul(u[i], matA[i][j])
				colSum.Add(colSum, &prod)
			}
			if colSum.Sign() != 0 {
				return nil, false
			}
		}
		return combRHS, true
	}
	// GCD contradiction: denom > 0 must divide every combined column and not combRHS.
	rem.Rem(combRHS, denom)
	if rem.Sign() == 0 {
		return nil, false
	}
	for j := range n {
		colSum := new(big.Int)
		for i := range m {
			if u[i].Sign() == 0 || matA[i][j].Sign() == 0 {
				continue
			}
			prod.Mul(u[i], matA[i][j])
			colSum.Add(colSum, &prod)
		}
		rem.Rem(colSum, denom)
		if rem.Sign() != 0 {
			return nil, false
		}
	}
	return combRHS, true
}
