package goblin

import (
	"cmp"
	"math"
	"math/big"
	"slices"
	"strconv"
	"time"

	"github.com/paulourio/goblin/internal/simd"
)

const (
	primalTol = 1e-7
	dualTol   = 1e-7
	pivotTol  = 1e-8
	harrisTol = 1e-9
	// minScaledPrimalTol floors the column-normalized primal tolerance on unscaled models.
	minScaledPrimalTol = 1e-12
	minRuizPrimalTol   = 1e-15
	// Dual-noise multipliers for combineDualNoiseTol scale by check sensitivity:
	// boxed complementarity (4x), phase-2 pricing (8x), and unbounded rays/slacks (16x).
	dualNoiseBoxMult       = 4.0
	dualNoisePriceMult     = 8.0
	dualNoiseUnboundedMult = 16.0
	defaultMinMaxIter      = 2000
	defaultIterMult        = 20
	minStaysFeasPivot      = 1e-3
	pivotTieRelTol         = 1e-11
	minDualPivotElem       = 1e-10
	pivAgreeRelTol         = 1e-4
	refactorSmallPivotTol  = 1e-5
	refactorRelPivotTol    = 1e-6
	minDSEWeight           = 1e-4
	maxDSEWeight           = 1e12
	minDSEColEntry         = 1e-14
	minDevexWeight         = 1.0
	maxDevexWeight         = 1e12
	minDevexPivotLimit     = 500
	devexLargeViolLimit    = 1e140
	verifyFeasTol          = 1e-5
	minBFRTFlipPivot       = 1e-5
	primalRatioTieTol      = 1e-12
	primalSnapTol          = 1e-6
	maxBFRTFlips           = 64
	scalePivotVarMin       = 100
	ruizScalePasses        = 4
	ruizScaleMaxExp        = 26
	ruizObjMaxExp          = 20
	scaleMinMatNorm        = 1e-4
	scaleMaxMatNorm        = 1e6
	scaleMinObjNorm        = 1e-5
	scaleMaxObjNorm        = 1e6
	blandMinTrigger        = 512
	blandRowMult           = 4
	blandBurstMask         = 63
	blandBurstWindow       = 16
	degenStepTol           = 1e-11
	unitRoundoff64         = 0x1p-53
	twoProdExactMin        = 0x1p-969
	optRefactorEtaCap      = 12
	optRefactorPivotInvMax = 1e4
	optRefactorResTol      = 1e-9
	dualShiftMinBound      = 1e6
	dualShiftMaxBound      = 1e9
	dualShiftWorkScaleCap  = 1e10
	dualShiftColNormCap    = 1e6
	dualShiftColProdCap    = 1e9
	minDualRatioSIMDChunks = 4
)

// LPResult holds the result of a continuous LP solve.
type LPResult struct {
	Status       Status
	ObjectiveMin float64
	Objective    float64
	Primal       []float64
	Dual         []float64
	ReducedCosts []float64
	Iterations   int
}

type dynamicRow struct {
	ColIdx   []int
	Val      []float64
	OrigVal  []float64
	RHS      float64
	OrigRHS  float64
	rowScale float64
}

// LPSolver encapsulates a Revised Dual & Primal Simplex state that can be solved
// from scratch and repeatedly warm-started with modified bounds or added cutting planes.
type LPSolver struct {
	prob        *CompiledProblem
	mat         *CompiledProblem
	ws          *Workspace
	extraRows   []dynamicRow
	extraColPtr []int
	extraRowIdx []int
	extraColVal []float64
	MaxIter     int
	Deadline    time.Time
	Done        <-chan struct{}
	DisableSIMD bool
	// SkipExactFarkas skips unscaled BTRANExact and rational Farkas certification on dual-simplex
	// infeasibility exits when callers only need a fast infeasibility status.
	SkipExactFarkas bool
	// fastHeuristicPrimal skips iterative basis refinement and dual residual certification
	// for intermediate primal-heuristic diving LPs whose final candidates are verified independently.
	fastHeuristicPrimal bool
	ownsWS              bool
	scaled              bool
	luValid             bool
	dualValid           bool
	// colTol holds the primal bound tolerance of each structural column (see feasTol).
	colTol []float64
	// slackTol holds the scaled primal tolerance of each slack variable when scaled is true.
	slackTol []float64
	// colHasEq reports whether structural column j has a nonzero in any equation row.
	colHasEq              []bool
	rowScale              []float64
	colScale              []float64
	invColScale           []float64
	colExp                []int
	origLB                []float64
	origUB                []float64
	objScale              float64
	effDualTol            float64
	varTolValid           bool
	basicBoundsValid      bool
	dualShiftActive       bool
	lastInfeasRow         int
	lastInfeasDir         float64
	lastDualPhase1Used    bool
	lastPrimalFallback    bool
	lastPerturbed         bool
	lastExactPhase1       bool
	lastDualIters         int
	lastPrimalIters       int
	extraCSCDirty         bool
	invalidBounds         bool
	invalidCut            bool
	infeasibleCut         bool
	devexActive           bool
	disableDevex          bool
	devexPivotsSinceReset int
	devexResets           int
}

func (s *LPSolver) axpy64(dst, src []float64, a float64) {
	if s.DisableSIMD {
		simd.Axpy64Scalar(dst, src, a)
	} else {
		simd.Axpy64(dst, src, a)
	}
}

// feasTol returns the primal bound tolerance of variable k. A value error e in a
// structural x_k perturbs some row activity by up to e*max_i|a_ik|, so structural columns are
// measured in column-normalized units: primalTol / max(1, max_i|a_ik|), floored at
// minScaledPrimalTol. Without this, a basic big-M indicator resting 5e-8 outside its bound
// (inside an absolute 1e-7 tolerance) shifts its row by 0.05 once the value is reported.
// Slack columns are unit columns and use primalTol.
// scaledSlackTol computes the Ruiz-scaled primal feasibility tolerance of a slack column
// so base rows, appended cuts, and restored snapshots share one threshold formula.
func scaledSlackTol(rowScale float64) float64 {
	return max(primalTol*min(1.0, rowScale), minRuizPrimalTol)
}

func (s *LPSolver) feasTol(k int) float64 {
	if k < len(s.colTol) {
		return s.colTol[k]
	}
	r := k - len(s.colTol)
	if uint(r) < uint(len(s.slackTol)) {
		return s.slackTol[r]
	}
	return primalTol
}

func (s *LPSolver) syncVarTol(tot int) []float64 {
	ws := s.ws
	if s.varTolValid && len(ws.varTol) == tot {
		return ws.varTol
	}
	if cap(ws.varTol) < tot {
		ws.varTol = make([]float64, tot)
	} else {
		ws.varTol = ws.varTol[:tot]
	}
	n := copy(ws.varTol, s.colTol)
	if len(s.slackTol) > 0 {
		n += copy(ws.varTol[n:], s.slackTol)
	}
	for k := n; k < tot; k++ {
		ws.varTol[k] = primalTol
	}
	s.varTolValid = true
	return ws.varTol
}

func (s *LPSolver) syncBasicBounds() {
	ws := s.ws
	m := s.TotalRows()
	tot := ws.totVar
	varTol := s.syncVarTol(tot)
	basis := ws.basis[:m]
	lb := ws.lb[:tot]
	ub := ws.ub[:tot]
	basicLB := ws.basicLB[:m]
	basicUB := ws.basicUB[:m]
	basicTol := ws.basicTol[:m]
	for r, bVar := range basis {
		basicLB[r] = lb[bVar]
		basicUB[r] = ub[bVar]
		basicTol[r] = varTol[bVar]
	}
	s.basicBoundsValid = true
}

// ensureExtraCSC refreshes the cached column-compressed index over active dynamic cut rows when extraRows has changed.
func (s *LPSolver) ensureExtraCSC() {
	if s.extraCSCDirty {
		s.rebuildExtraCSC()
	}
}

// rebuildExtraCSC constructs the column-compressed index over extraRows using a two-pass counting sort.
func (s *LPSolver) rebuildExtraCSC() {
	n := s.mat.numVars
	if len(s.extraRows) == 0 {
		s.extraRowIdx = s.extraRowIdx[:0]
		s.extraColVal = s.extraColVal[:0]
		if len(s.extraColPtr) > 0 {
			clear(s.extraColPtr)
		}
		s.extraCSCDirty = false
		return
	}
	if cap(s.extraColPtr) < n+1 {
		s.extraColPtr = make([]int, n+1)
	} else {
		s.extraColPtr = s.extraColPtr[:n+1]
		clear(s.extraColPtr)
	}
	ptr := s.extraColPtr
	total := 0
	for _, dr := range s.extraRows {
		cols := dr.ColIdx
		vals := dr.Val[:len(cols)]
		for k, c := range cols {
			if uint(c) < uint(n) && vals[k] != 0 {
				ptr[c+1]++
				total++
			}
		}
	}
	for j := 1; j <= n; j++ {
		ptr[j] += ptr[j-1]
	}
	if total == 0 {
		s.extraRowIdx = s.extraRowIdx[:0]
		s.extraColVal = s.extraColVal[:0]
		s.extraCSCDirty = false
		return
	}
	if cap(s.extraRowIdx) < total {
		s.extraRowIdx = make([]int, total)
	} else {
		s.extraRowIdx = s.extraRowIdx[:total]
	}
	if cap(s.extraColVal) < total {
		s.extraColVal = make([]float64, total)
	} else {
		s.extraColVal = s.extraColVal[:total]
	}
	rows := s.extraRowIdx
	outVals := s.extraColVal
	baseM := s.mat.numConstraints
	for e, dr := range s.extraRows {
		row := baseM + e
		cols := dr.ColIdx
		vals := dr.Val[:len(cols)]
		for k, c := range cols {
			if uint(c) < uint(n) {
				if v := vals[k]; v != 0 {
					idx := ptr[c]
					rows[idx] = row
					outVals[idx] = v
					ptr[c] = idx + 1
				}
			}
		}
	}
	copy(ptr[1:n+1], ptr[:n])
	ptr[0] = 0
	s.extraCSCDirty = false
}

func (s *LPSolver) rowScaleOf(r int) float64 {
	if !s.scaled {
		return 1.0
	}
	if r < len(s.rowScale) {
		return s.rowScale[r]
	}
	e := r - len(s.rowScale)
	if uint(e) < uint(len(s.extraRows)) && s.extraRows[e].rowScale > 0 {
		return s.extraRows[e].rowScale
	}
	return 1.0
}

func (s *LPSolver) unscaledBasicVal(r int) float64 {
	v := s.ws.xb[r]
	if !s.scaled || v == 0 {
		return v
	}
	bVar := s.ws.basis[r]
	if bVar < len(s.colScale) {
		return v * s.colScale[bVar]
	}
	return v / s.rowScaleOf(bVar-len(s.colScale))
}

func (s *LPSolver) unscaledTabEntryWithErr(bVar, k int) (alpha, errBound float64) {
	alpha = s.ws.tabRow[k]
	if k < len(s.ws.tabRowErr) {
		errBound = s.ws.tabRowErr[k]
	}
	if !s.scaled || (alpha == 0 && errBound == 0) {
		return alpha, errBound
	}
	cb := s.colScale[bVar]
	var scale float64
	if k < len(s.colScale) {
		scale = cb * s.invColScale[k]
	} else {
		scale = cb * s.rowScaleOf(k-len(s.colScale))
	}
	alpha *= scale
	if errBound > 0 {
		errBound = nextUp(errBound * scale)
	}
	return alpha, errBound
}

func (s *LPSolver) unscaledBound(k int, upper bool) float64 {
	if !s.scaled {
		if upper {
			return s.ws.ub[k]
		}
		return s.ws.lb[k]
	}
	if k < len(s.origLB) {
		if upper {
			return s.origUB[k]
		}
		return s.origLB[k]
	}
	if upper {
		return s.ws.ub[k] / s.rowScaleOf(k-len(s.origLB))
	}
	return s.ws.lb[k] / s.rowScaleOf(k-len(s.origLB))
}

func (s *LPSolver) unscaledRowRHS(rowIdx int) float64 {
	if rowIdx < s.prob.numConstraints {
		return s.prob.rowRHS[rowIdx]
	}
	dr := s.extraRows[rowIdx-s.prob.numConstraints]
	if s.scaled {
		return dr.OrigRHS
	}
	return dr.RHS
}

func pow2EquilibrateExp(v float64, maxExp int) int {
	if !(v > 0) || math.IsInf(v, 0) {
		return 0
	}
	_, e := math.Frexp(v)
	return min(max(-(e-1), -maxExp), maxExp)
}

func buildScaledLP(p *CompiledProblem) *scaledLPData {
	n := p.numVars
	m := p.numConstraints
	colTol := make([]float64, n)
	colHasEq := make([]bool, n)

	minColNorm := math.Inf(1)
	maxColNorm := 0.0
	minAbsElem := math.Inf(1)
	for j := range n {
		cn := 0.0
		for k := p.colPtr[j]; k < p.colPtr[j+1]; k++ {
			av := math.Abs(p.colVal[k])
			cn = max(cn, av)
			if av > 0 && av < minAbsElem {
				minAbsElem = av
			}
			if p.rowSense[p.rowIdx[k]] == Equal {
				colHasEq[j] = true
			}
		}
		if cn > 0 {
			minColNorm = min(minColNorm, cn)
			maxColNorm = max(maxColNorm, cn)
		}
		colTol[j] = max(primalTol/max(1.0, cn), minScaledPrimalTol)
	}

	minRowNorm := math.Inf(1)
	maxRowNorm := 0.0
	for i := range m {
		rn := 0.0
		for k := p.rowPtr[i]; k < p.rowPtr[i+1]; k++ {
			rn = max(rn, math.Abs(p.rowVal[k]))
		}
		if rn > 0 {
			minRowNorm = min(minRowNorm, rn)
			maxRowNorm = max(maxRowNorm, rn)
		}
	}

	maxObj := 0.0
	minPosObj := math.Inf(1)
	for j := range n {
		c := math.Abs(p.objMin[j])
		if c > maxObj {
			maxObj = c
		}
		if c > 0 && c < minPosObj {
			minPosObj = c
		}
	}

	needMat := m > 0 && n > 0 && maxRowNorm > 0 &&
		(minRowNorm < scaleMinMatNorm || maxRowNorm > scaleMaxMatNorm ||
			minColNorm < scaleMinMatNorm || maxColNorm > scaleMaxMatNorm ||
			minAbsElem < scaleMinMatNorm || maxColNorm > scaleMaxMatNorm*minAbsElem)
	needObj := m > 0 && maxObj > 0 &&
		(maxObj < scaleMinObjNorm || maxObj > scaleMaxObjNorm ||
			minPosObj < scaleMinObjNorm || maxObj > scaleMaxObjNorm*minPosObj)
	if !needMat && !needObj {
		return &scaledLPData{
			mat:      p,
			colTol:   colTol,
			colHasEq: colHasEq,
			objScale: 1.0,
		}
	}

	origColTol := slices.Clone(colTol)
	unscaledFallback := func() *scaledLPData {
		return &scaledLPData{
			mat:      p,
			colTol:   origColTol,
			colHasEq: colHasEq,
			objScale: 1.0,
		}
	}

	origColNorm := make([]float64, n)
	for j := range n {
		cn := 0.0
		for k := p.colPtr[j]; k < p.colPtr[j+1]; k++ {
			cn = max(cn, math.Abs(p.colVal[k]))
		}
		origColNorm[j] = max(1.0, cn)
	}

	rowExp := make([]int, m)
	colExp := make([]int, n)
	if needMat {
		for pass := range ruizScalePasses {
			finalPass := pass == ruizScalePasses-1
			for i := range m {
				rmax := 0.0
				for k := p.rowPtr[i]; k < p.rowPtr[i+1]; k++ {
					v := math.Ldexp(math.Abs(p.rowVal[k]), rowExp[i]+colExp[p.colIdx[k]])
					if v > rmax {
						rmax = v
					}
				}
				if rmax > 0 && !math.IsInf(rmax, 1) {
					_, e := math.Frexp(rmax)
					delta := -(e - 1) / 2
					if finalPass && (rmax < 0.25 || rmax > 4.0) {
						delta = -(e - 1)
					}
					rowExp[i] = min(max(rowExp[i]+delta, -ruizScaleMaxExp), ruizScaleMaxExp)
				}
			}
			for j := range n {
				cmax := 0.0
				for k := p.colPtr[j]; k < p.colPtr[j+1]; k++ {
					v := math.Ldexp(math.Abs(p.colVal[k]), rowExp[p.rowIdx[k]]+colExp[j])
					if v > cmax {
						cmax = v
					}
				}
				if cmax > 0 && !math.IsInf(cmax, 1) {
					_, e := math.Frexp(cmax)
					delta := -(e - 1) / 2
					if finalPass && (cmax < 0.25 || cmax > 4.0) {
						delta = -(e - 1)
					}
					colExp[j] = min(max(colExp[j]+delta, -ruizScaleMaxExp), ruizScaleMaxExp)
				}
			}
		}
	}

	rowScale := make([]float64, m)
	slackTol := make([]float64, m)
	for i := range m {
		rs := math.Ldexp(1.0, rowExp[i])
		rowScale[i] = rs
		slackTol[i] = scaledSlackTol(rs)
	}
	colScale := make([]float64, n)
	invColScale := make([]float64, n)
	maxScaledObj := 0.0
	for j := range n {
		cs := math.Ldexp(1.0, colExp[j])
		colScale[j] = cs
		invColScale[j] = math.Ldexp(1.0, -colExp[j])
		colTol[j] = max(primalTol/(cs*origColNorm[j]), minRuizPrimalTol)
		if sc := math.Ldexp(math.Abs(p.objMin[j]), colExp[j]); sc > maxScaledObj {
			maxScaledObj = sc
		}
	}
	if math.IsInf(maxScaledObj, 0) || math.IsNaN(maxScaledObj) {
		return unscaledFallback()
	}

	objExp := 0
	objScale := 1.0
	if maxScaledObj > 0 && (maxScaledObj < 1e-3 || maxScaledObj > 1e3) {
		_, oe := math.Frexp(maxScaledObj)
		objExp = min(max(oe-1, -ruizScaleMaxExp), ruizObjMaxExp)
		objScale = math.Ldexp(1.0, objExp)
	}

	cp := *p
	cp.exactOrig = nil
	cp.varLB = make([]float64, n)
	cp.varUB = make([]float64, n)
	cp.objMin = make([]float64, n)
	for j := range n {
		slb := math.Ldexp(p.varLB[j], -colExp[j])
		sub := math.Ldexp(p.varUB[j], -colExp[j])
		if !scaleBoundFiniteOK(p.varLB[j], slb) || !scaleBoundFiniteOK(p.varUB[j], sub) {
			return unscaledFallback()
		}
		cp.varLB[j] = slb
		cp.varUB[j] = sub
		if p.objMin[j] != 0 {
			so := math.Ldexp(p.objMin[j], colExp[j]-objExp)
			if !scaleBoundFiniteOK(p.objMin[j], so) {
				return unscaledFallback()
			}
			cp.objMin[j] = so
		}
	}
	cp.rowRHS = make([]float64, m)
	cp.rowLB = make([]float64, m)
	cp.rowUB = make([]float64, m)
	cp.rowVal = make([]float64, len(p.rowVal))
	if len(p.denseRows) > 0 {
		cp.denseRows = make([]float64, len(p.denseRows))
	}
	for i := range m {
		re := rowExp[i]
		srhs := math.Ldexp(p.rowRHS[i], re)
		srlb := math.Ldexp(p.rowLB[i], re)
		srub := math.Ldexp(p.rowUB[i], re)
		if !scaleBoundFiniteOK(p.rowRHS[i], srhs) || !scaleBoundFiniteOK(p.rowLB[i], srlb) || !scaleBoundFiniteOK(p.rowUB[i], srub) {
			return unscaledFallback()
		}
		cp.rowRHS[i] = srhs
		cp.rowLB[i] = srlb
		cp.rowUB[i] = srub
		var denseRow []float64
		if len(cp.denseRows) > 0 {
			denseRow = cp.denseRows[i*cp.rowStride : (i+1)*cp.rowStride]
		}
		for k := p.rowPtr[i]; k < p.rowPtr[i+1]; k++ {
			col := p.colIdx[k]
			sv := math.Ldexp(p.rowVal[k], re+colExp[col])
			if !scaleBoundFiniteOK(p.rowVal[k], sv) {
				return unscaledFallback()
			}
			cp.rowVal[k] = sv
			if denseRow != nil {
				denseRow[col] = sv
			}
		}
	}
	cp.colVal = make([]float64, len(p.colVal))
	for j := range n {
		ce := colExp[j]
		for k := p.colPtr[j]; k < p.colPtr[j+1]; k++ {
			sv := math.Ldexp(p.colVal[k], rowExp[p.rowIdx[k]]+ce)
			if !scaleBoundFiniteOK(p.colVal[k], sv) {
				return unscaledFallback()
			}
			cp.colVal[k] = sv
		}
	}
	return &scaledLPData{
		mat:         &cp,
		rowScale:    rowScale,
		colScale:    colScale,
		invColScale: invColScale,
		colTol:      colTol,
		slackTol:    slackTol,
		colExp:      colExp,
		colHasEq:    colHasEq,
		objScale:    objScale,
		scaled:      true,
	}
}

func (s *LPSolver) timeExpired() bool {
	return stopRequested(s.Deadline, s.Done)
}

func (p *CompiledProblem) getScaledLP() *scaledLPData {
	if p == nil || p.lazy == nil {
		return buildScaledLP(p)
	}
	p.lazy.scaledOnce.Do(func() {
		p.lazy.scaled = buildScaledLP(p)
	})
	return p.lazy.scaled
}

// NewLPSolver creates an LPSolver initialized for the given CompiledProblem.
func NewLPSolver(p *CompiledProblem, ws *Workspace) *LPSolver {
	return newLPSolver(p, ws, true)
}

func newLPSolver(p *CompiledProblem, ws *Workspace, initBasis bool) *LPSolver {
	if p == nil {
		return &LPSolver{}
	}
	ownsWS := false
	if ws == nil {
		ws = AcquireWorkspace(p.numVars, p.numConstraints)
		ownsWS = true
	} else {
		ws.ensureSize(p.numVars, p.numConstraints)
	}
	sc := p.getScaledLP()
	mat := sc.mat
	slackTol := slices.Clip(sc.slackTol)
	effDual := dualTol
	if sc.scaled {
		effDual = max(dualTol/max(1.0, sc.objScale), 1e-13)
	}
	s := &LPSolver{
		prob:        p,
		mat:         mat,
		ws:          ws,
		MaxIter:     max(defaultMinMaxIter, defaultIterMult*(p.numVars+p.numConstraints)),
		ownsWS:      ownsWS,
		scaled:      sc.scaled,
		colTol:      sc.colTol,
		slackTol:    slackTol,
		colHasEq:    sc.colHasEq,
		rowScale:    sc.rowScale,
		colScale:    sc.colScale,
		invColScale: sc.invColScale,
		colExp:      sc.colExp,
		objScale:    sc.objScale,
		effDualTol:  effDual,
	}
	if sc.scaled {
		s.origLB = slices.Clone(p.varLB)
		s.origUB = slices.Clone(p.varUB)
	}
	if initBasis {
		s.InitCrashBasis()
	}
	return s
}

// Close releases any internally pooled Workspace owned by s and detaches the workspace reference.
func (s *LPSolver) Close() {
	if s == nil {
		return
	}
	if s.ownsWS && s.ws != nil {
		ReleaseWorkspace(s.ws)
		s.ownsWS = false
	}
	s.ws = nil
}

// TotalRows returns the total number of rows (structural constraints plus active dynamic cuts).
func (s *LPSolver) TotalRows() int {
	if s == nil || s.prob == nil {
		return 0
	}
	return s.prob.numConstraints + len(s.extraRows)
}

// NumVars returns the number of structural columns in the LP.
func (s *LPSolver) NumVars() int {
	if s == nil || s.prob == nil {
		return 0
	}
	return s.prob.numVars
}

// NumCuts returns the number of active cutting-plane rows appended to the LP.
func (s *LPSolver) NumCuts() int {
	if s == nil {
		return 0
	}
	return len(s.extraRows)
}

// InitCrashBasis resets the solver to an all-slack basis with nonbasic structural variables placed at cost-favorable bounds.
func (s *LPSolver) InitCrashBasis() {
	if s == nil || s.prob == nil || s.ws == nil {
		return
	}
	p := s.prob
	mp := s.mat
	n := p.numVars
	m := s.TotalRows()
	ws := s.ws
	ws.ensureSize(n, m)
	if s.scaled {
		copy(s.origLB, p.varLB)
		copy(s.origUB, p.varUB)
	}

	for j := range n {
		ws.lb[j] = mp.varLB[j]
		ws.ub[j] = mp.varUB[j]
		ws.cost[j] = mp.objMin[j]
		ws.basicRow[j] = -1
		ws.status[j] = initialNonBasicStatus(ws.lb[j], ws.ub[j], ws.cost[j])
		ws.x[j] = nonBasicValue(ws.status[j], ws.lb[j], ws.ub[j])
	}

	for i := range m {
		slackVar := n + i
		ws.cost[slackVar] = 0
		if i < p.numConstraints {
			switch p.rowSense[i] {
			case LessEqual:
				ws.lb[slackVar] = 0
				ws.ub[slackVar] = math.Inf(1)
			case GreaterEqual:
				ws.lb[slackVar] = math.Inf(-1)
				ws.ub[slackVar] = 0
			case Equal:
				ws.lb[slackVar] = 0
				ws.ub[slackVar] = 0
			}
		} else {
			ws.lb[slackVar] = 0
			ws.ub[slackVar] = math.Inf(1)
		}
		ws.basis[i] = slackVar
		ws.basicRow[slackVar] = i
		ws.status[slackVar] = statusBasic
		ws.dse[i] = 1.0
	}
	s.invalidBounds = false
	s.varTolValid = false
	s.basicBoundsValid = false
	s.extraCSCDirty = len(s.extraRows) > 0
	s.luValid = false
	s.dualValid = false
	s.clearDevexState()
	if len(s.extraRows) == 0 && p.numConstraints >= 8 {
		s.crashEqualityBasis()
	}
}

// crashEqualityBasis replaces artificial slacks on equality rows with a lower-triangular,
// dual-feasible set of structural columns to avoid Phase-1 artificial clearance pivots.
// Pass 1 crashes zero-cost structural columns (preserving y == 0 identically); Pass 2
// crashes minimum cost-to-coefficient columns on disjoint positive-coefficient equality rows.
// Columns incident to dense coupling rows (> maxCrashIncRowLen) are skipped so crashing does
// not displace unit artificial slacks with dense multi-row columns that inflate LU fill-in.
func (s *LPSolver) crashEqualityBasis() {
	const (
		maxCrashEqRowLen    = 128
		maxCrashIncRowLen   = 128
		maxSmallCrashColDeg = 4
		minDenseCrashEqRows = 20
		minCrashPivotAbs    = 1e-4
		minCrashPivotRel    = 1e-6
	)
	p := s.prob
	mp := s.mat
	ws := s.ws
	n := mp.numVars
	baseM := mp.numConstraints
	if n == 0 || baseM == 0 {
		return
	}

	eqRows := ws.crashEqRows[:0]
	sameLen := true
	firstLen := -1
	for i := range baseM {
		if p.rowSense[i] != Equal {
			continue
		}
		rLen := mp.rowPtr[i+1] - mp.rowPtr[i]
		if rLen < 1 || rLen > maxCrashEqRowLen {
			continue
		}
		if firstLen == -1 {
			firstLen = rLen
		} else if rLen != firstLen {
			sameLen = false
		}
		eqRows = append(eqRows, i)
	}
	ws.crashEqRows = eqRows
	if len(eqRows) == 0 {
		return
	}
	if !sameLen && len(eqRows) > 1 {
		slices.SortFunc(eqRows, func(a, b int) int {
			la := mp.rowPtr[a+1] - mp.rowPtr[a]
			lb := mp.rowPtr[b+1] - mp.rowPtr[b]
			if c := cmp.Compare(la, lb); c != 0 {
				return c
			}
			return cmp.Compare(a, b)
		})
	}

	if cap(ws.crashRowDone) < baseM {
		ws.crashRowDone = make([]bool, baseM)
	} else {
		ws.crashRowDone = ws.crashRowDone[:baseM]
		clear(ws.crashRowDone)
	}
	if cap(ws.crashRowLoad) < baseM {
		ws.crashRowLoad = make([]int, baseM)
	} else {
		ws.crashRowLoad = ws.crashRowLoad[:baseM]
		clear(ws.crashRowLoad)
	}
	rowCrashed := ws.crashRowDone
	rowLoad := ws.crashRowLoad

	assignCrashCol := func(row, col int, pivVal float64) {
		ws.basis[row] = col
		ws.basicRow[col] = row
		ws.status[col] = statusBasic
		slackVar := n + row
		ws.basicRow[slackVar] = -1
		ws.status[slackVar] = statusFixed
		ws.x[slackVar] = 0
		rowCrashed[row] = true

		invPiv := 1.0 / pivVal
		ws.dse[row] = min(max(invPiv*invPiv, minDSEWeight), maxDSEWeight)
		for idx := mp.colPtr[col]; idx < mp.colPtr[col+1]; idx++ {
			r := mp.rowIdx[idx]
			v := mp.colVal[idx]
			if v == 0 {
				continue
			}
			rowLoad[r]++
			if r != row {
				ratio := v * invPiv
				w := ws.dse[r] + ratio*ratio
				if w > maxDSEWeight {
					w = maxDSEWeight
				}
				ws.dse[r] = w
			}
		}
	}

	allowDenseCols := len(eqRows) >= minDenseCrashEqRows

	// Pass 1: zero-cost structural columns (y remains identically 0 across all rows).
	for _, row := range eqRows {
		rStart, rEnd := mp.rowPtr[row], mp.rowPtr[row+1]
		bestCol := -1
		bestPiv := 0.0
		bestFree := 3
		bestDeg := math.MaxInt
		bestAbs := 0.0

		for k := rStart; k < rEnd; k++ {
			col := mp.colIdx[k]
			if ws.status[col] == statusBasic || ws.status[col] == statusFixed {
				continue
			}
			if ws.cost[col] != 0 {
				continue
			}
			a := mp.rowVal[k]
			absA := math.Abs(a)
			if absA < minCrashPivotAbs || isNonFinite(absA) {
				continue
			}
			cStart, cEnd := mp.colPtr[col], mp.colPtr[col+1]
			deg := cEnd - cStart
			if !allowDenseCols && deg > maxSmallCrashColDeg {
				continue
			}
			colMax := 0.0
			triOK := true
			for idx := cStart; idx < cEnd; idx++ {
				r := mp.rowIdx[idx]
				v := math.Abs(mp.colVal[idx])
				if v == 0 {
					continue
				}
				if r != row {
					if rowCrashed[r] || mp.rowPtr[r+1]-mp.rowPtr[r] > maxCrashIncRowLen {
						triOK = false
						break
					}
				}
				if v > colMax {
					colMax = v
				}
			}
			if !triOK || absA < minCrashPivotRel*colMax {
				continue
			}
			freeRank := 2
			infLB := math.IsInf(ws.lb[col], -1)
			infUB := math.IsInf(ws.ub[col], 1)
			if infLB && infUB {
				freeRank = 0
			} else if infLB || infUB {
				freeRank = 1
			}
			better := bestCol == -1 ||
				freeRank < bestFree ||
				(freeRank == bestFree && (deg < bestDeg ||
					(deg == bestDeg && absA > bestAbs)))
			if better {
				bestCol = col
				bestPiv = a
				bestFree = freeRank
				bestDeg = deg
				bestAbs = absA
			}
		}
		if bestCol != -1 {
			assignCrashCol(row, bestCol, bestPiv)
		}
	}

	// Pass 2: positive-coefficient equality rows untouched by earlier crashed columns.
	// Choosing the minimum c_j / a_ij column preserves non-negative reduced costs on the row.
	for _, row := range eqRows {
		if rowCrashed[row] || rowLoad[row] > 0 {
			continue
		}
		rStart, rEnd := mp.rowPtr[row], mp.rowPtr[row+1]
		allPosFiniteLB := true
		minRatio := math.Inf(1)
		for k := rStart; k < rEnd; k++ {
			col := mp.colIdx[k]
			a := mp.rowVal[k]
			if a <= 0 || isNonFinite(a) {
				allPosFiniteLB = false
				break
			}
			if ws.status[col] == statusFixed {
				continue
			}
			if ws.status[col] == statusBasic || math.IsInf(ws.lb[col], -1) || isNonFinite(ws.cost[col]) {
				allPosFiniteLB = false
				break
			}
			if r := ws.cost[col] / a; r < minRatio {
				minRatio = r
			}
		}
		if !allPosFiniteLB || isNonFinite(minRatio) {
			continue
		}

		bestCol := -1
		bestPiv := 0.0
		bestDeg := math.MaxInt
		bestAbs := 0.0
		for k := rStart; k < rEnd; k++ {
			col := mp.colIdx[k]
			if ws.status[col] == statusBasic || ws.status[col] == statusFixed {
				continue
			}
			a := mp.rowVal[k]
			if a < minCrashPivotAbs {
				continue
			}
			if ws.cost[col]/a != minRatio {
				continue
			}
			cStart, cEnd := mp.colPtr[col], mp.colPtr[col+1]
			deg := cEnd - cStart
			if !allowDenseCols && deg > maxSmallCrashColDeg {
				continue
			}
			colMax := 0.0
			triOK := true
			for idx := cStart; idx < cEnd; idx++ {
				r := mp.rowIdx[idx]
				v := math.Abs(mp.colVal[idx])
				if v == 0 {
					continue
				}
				if r != row {
					if rowCrashed[r] || mp.rowPtr[r+1]-mp.rowPtr[r] > maxCrashIncRowLen {
						triOK = false
						break
					}
				}
				if v > colMax {
					colMax = v
				}
			}
			if !triOK || a < minCrashPivotRel*colMax {
				continue
			}
			better := bestCol == -1 ||
				deg < bestDeg ||
				(deg == bestDeg && a > bestAbs)
			if better {
				bestCol = col
				bestPiv = a
				bestDeg = deg
				bestAbs = a
			}
		}
		if bestCol == -1 {
			continue
		}
		yRow := ws.cost[bestCol] / bestPiv
		dualOK := true
		for k := rStart; k < rEnd; k++ {
			col := mp.colIdx[k]
			if col == bestCol || ws.status[col] == statusFixed {
				continue
			}
			if ws.cost[col]-yRow*mp.rowVal[k] < -1e-12*max(1.0, math.Abs(ws.cost[col])) {
				dualOK = false
				break
			}
		}
		if dualOK {
			assignCrashCol(row, bestCol, bestPiv)
		}
	}
}

// CopyRootBasisFrom copies the root basis, bounds, duals, reduced costs, and steepest-edge weights from src when neither solver holds extra cut rows.
func (s *LPSolver) CopyRootBasisFrom(src *LPSolver) {
	if s == nil || src == nil || s.prob == nil || src.prob == nil || s.ws == nil || src.ws == nil {
		return
	}
	if len(src.extraRows) > 0 || len(s.extraRows) > 0 {
		return
	}
	if s.prob.numVars != src.prob.numVars || s.prob.numConstraints != src.prob.numConstraints {
		return
	}
	if s.scaled && !src.scaled {
		s.unscaleToOriginal()
	}
	if s.scaled != src.scaled {
		return
	}
	n := s.prob.numVars
	m := s.prob.numConstraints
	ws := s.ws
	sws := src.ws
	ws.ensureSize(n, m)
	copy(ws.cost[:n+m], sws.cost[:n+m])
	copy(ws.basis[:m], sws.basis[:m])
	copy(ws.basicRow[:n+m], sws.basicRow[:n+m])
	copy(ws.status[:n+m], sws.status[:n+m])
	copy(ws.x[:n+m], sws.x[:n+m])
	copy(ws.lb[:n+m], sws.lb[:n+m])
	copy(ws.ub[:n+m], sws.ub[:n+m])
	copy(ws.dse[:m], sws.dse[:m])
	copy(ws.y[:m], sws.y[:m])
	copy(ws.dj[:n+m], sws.dj[:n+m])
	if s.scaled {
		copy(s.origLB, src.origLB)
		copy(s.origUB, src.origUB)
	}
	s.invalidBounds = src.invalidBounds
	s.invalidCut = src.invalidCut
	s.infeasibleCut = src.infeasibleCut
	s.varTolValid = false
	s.basicBoundsValid = false
	s.luValid = false
	s.dualValid = true
	s.clearDevexState()
}

// cloneForWorker creates an independent LPSolver initialized with s's current basis,
// dynamic cut rows, bounds, duals, reduced costs, and steepest-edge weights so a parallel
// Branch-and-Bound worker can warm-start immediately with zero shared mutable state.
func (s *LPSolver) cloneForWorker() *LPSolver {
	if s == nil || s.prob == nil || s.ws == nil {
		return nil
	}
	dst := newLPSolver(s.prob, nil, false)
	if !s.scaled && dst.scaled {
		dst.unscaleToOriginal()
	}
	if len(s.extraRows) > 0 {
		clonedRows := make([]dynamicRow, len(s.extraRows))
		for i, dr := range s.extraRows {
			clonedRows[i] = dynamicRow{
				ColIdx:   slices.Clone(dr.ColIdx),
				Val:      slices.Clone(dr.Val),
				OrigVal:  slices.Clone(dr.OrigVal),
				RHS:      dr.RHS,
				OrigRHS:  dr.OrigRHS,
				rowScale: dr.rowScale,
			}
		}
		dst.addCutRows(clonedRows)
	}
	n := s.prob.numVars
	m := s.TotalRows()
	tot := n + m
	ws := dst.ws
	sws := s.ws
	ws.ensureSize(n, m)
	copy(ws.cost[:tot], sws.cost[:tot])
	copy(ws.basis[:m], sws.basis[:m])
	copy(ws.basicRow[:tot], sws.basicRow[:tot])
	copy(ws.status[:tot], sws.status[:tot])
	copy(ws.x[:tot], sws.x[:tot])
	copy(ws.xb[:m], sws.xb[:m])
	copy(ws.lb[:tot], sws.lb[:tot])
	copy(ws.ub[:tot], sws.ub[:tot])
	copy(ws.dse[:m], sws.dse[:m])
	copy(ws.y[:m], sws.y[:m])
	copy(ws.dj[:tot], sws.dj[:tot])
	if dst.scaled {
		copy(dst.origLB, s.origLB)
		copy(dst.origUB, s.origUB)
		copy(dst.slackTol, s.slackTol)
	}
	dst.Deadline = s.Deadline
	dst.Done = s.Done
	dst.DisableSIMD = s.DisableSIMD
	dst.SkipExactFarkas = s.SkipExactFarkas
	dst.fastHeuristicPrimal = s.fastHeuristicPrimal
	dst.MaxIter = s.MaxIter
	dst.invalidBounds = s.invalidBounds
	dst.invalidCut = s.invalidCut
	dst.infeasibleCut = s.infeasibleCut
	dst.varTolValid = false
	dst.basicBoundsValid = false
	dst.extraCSCDirty = len(dst.extraRows) > 0
	dst.luValid = false
	dst.dualValid = s.dualValid
	dst.clearDevexState()
	return dst
}

func initialNonBasicStatus(lb, ub, cost float64) varBasisStatus {
	if lb == ub {
		return statusFixed
	}
	hasLB := !math.IsInf(lb, -1)
	hasUB := !math.IsInf(ub, 1)
	if hasLB && hasUB {
		if cost < 0 {
			return statusAtUpper
		}
		return statusAtLower
	}
	if hasLB {
		return statusAtLower
	}
	if hasUB {
		return statusAtUpper
	}
	return statusSuperBasic
}

func nonBasicValue(st varBasisStatus, lb, ub float64) float64 {
	switch st {
	case statusAtLower, statusFixed:
		return lb
	case statusAtUpper:
		return ub
	default:
		return 0
	}
}

func scaleBoundFiniteOK(orig, scaledVal float64) bool {
	if math.IsInf(orig, 0) {
		return math.IsInf(scaledVal, 0) && math.Signbit(orig) == math.Signbit(scaledVal)
	}
	if math.IsNaN(scaledVal) || math.IsInf(scaledVal, 0) {
		return false
	}
	return orig == 0 || scaledVal != 0
}

// unscaleToOriginal converts a Ruiz-scaled LPSolver back to original problem units in place,
// preserving the current basis and dynamic cut rows when extreme bounds or cuts exceed scaled float64 range.
func (s *LPSolver) unscaleToOriginal() {
	if !s.scaled || s.prob == nil || s.ws == nil {
		return
	}
	p := s.prob
	n := p.numVars
	m := s.TotalRows()
	ws := s.ws

	colTol := make([]float64, n)
	for j := range n {
		cn := 0.0
		for k := p.colPtr[j]; k < p.colPtr[j+1]; k++ {
			cn = max(cn, math.Abs(p.colVal[k]))
		}
		colTol[j] = max(primalTol/max(1.0, cn), minScaledPrimalTol)
	}
	s.colTol = colTol
	for idx := range s.extraRows {
		dr := &s.extraRows[idx]
		if dr.OrigVal != nil {
			copy(dr.Val, dr.OrigVal)
			dr.OrigVal = nil
		}
		dr.RHS = dr.OrigRHS
		dr.rowScale = 1.0
	}
	if len(s.extraRows) > 0 {
		s.extraCSCDirty = true
	}
	for j := range n {
		ws.cost[j] = p.objMin[j]
		ws.lb[j] = s.origLB[j]
		ws.ub[j] = s.origUB[j]
		if ws.status[j] != statusBasic {
			ws.x[j] = nonBasicValue(ws.status[j], ws.lb[j], ws.ub[j])
		}
	}
	for i := range m {
		slackVar := n + i
		ws.cost[slackVar] = 0
		if ws.status[slackVar] != statusBasic {
			ws.x[slackVar] = nonBasicValue(ws.status[slackVar], ws.lb[slackVar], ws.ub[slackVar])
		}
		ws.dse[i] = 1.0
	}
	s.mat = p
	s.scaled = false
	s.slackTol = nil
	s.varTolValid = false
	s.basicBoundsValid = false
	s.rowScale = nil
	s.colScale = nil
	s.invColScale = nil
	s.colExp = nil
	s.origLB = nil
	s.origUB = nil
	s.objScale = 1.0
	s.effDualTol = dualTol
	s.luValid = false
	s.dualValid = false
	s.clearDevexState()
}

// SetStructuralBounds updates the working bounds of structural columns in place while preserving the current basis for warm-started re-solves.
func (s *LPSolver) SetStructuralBounds(lb, ub []float64) {
	if s == nil || s.prob == nil || s.ws == nil {
		return
	}
	n := s.prob.numVars
	if len(lb) < n || len(ub) < n {
		return
	}
	needUnscale := false
	for j := range n {
		lbj, ubj := lb[j], ub[j]
		if math.IsNaN(lbj) || math.IsNaN(ubj) || math.IsInf(lbj, 1) || math.IsInf(ubj, -1) {
			s.invalidBounds = true
			return
		}
		if s.scaled && !needUnscale {
			slb := math.Ldexp(lbj, -s.colExp[j])
			sub := math.Ldexp(ubj, -s.colExp[j])
			if !scaleBoundFiniteOK(lbj, slb) || !scaleBoundFiniteOK(ubj, sub) {
				needUnscale = true
			}
		}
	}
	if needUnscale {
		s.unscaleToOriginal()
	}
	s.invalidBounds = false
	if s.scaled {
		copy(s.origLB, lb[:n])
		copy(s.origUB, ub[:n])
	}
	for j := range n {
		lbj, ubj := lb[j], ub[j]
		if s.scaled {
			lbj = math.Ldexp(lbj, -s.colExp[j])
			ubj = math.Ldexp(ubj, -s.colExp[j])
		}
		s.applyScaledColBound(j, lbj, ubj)
	}
}

func (s *LPSolver) applyScaledColBound(col int, lbj, ubj float64) {
	ws := s.ws
	ws.lb[col] = lbj
	ws.ub[col] = ubj
	st := ws.status[col]
	if st == statusBasic {
		if s.basicBoundsValid {
			if r := ws.basicRow[col]; uint(r) < uint(len(ws.basicLB)) {
				ws.basicLB[r] = lbj
				ws.basicUB[r] = ubj
			}
		}
		return
	}
	hasLB := !math.IsInf(lbj, -1)
	hasUB := !math.IsInf(ubj, 1)
	if lbj == ubj {
		ws.status[col] = statusFixed
		ws.x[col] = lbj
	} else if hasLB && hasUB {
		if st == statusAtUpper || (st == statusFixed && ws.dj[col] < 0) {
			ws.status[col] = statusAtUpper
			ws.x[col] = ubj
		} else {
			ws.status[col] = statusAtLower
			ws.x[col] = lbj
		}
	} else if hasLB {
		ws.status[col] = statusAtLower
		ws.x[col] = lbj
	} else if hasUB {
		ws.status[col] = statusAtUpper
		ws.x[col] = ubj
	} else {
		ws.status[col] = statusSuperBasic
		ws.x[col] = 0
	}
}

// SetColBound updates the working bounds of structural column col in O(1) time while preserving
// the current basis and matching the exact status transitions of SetStructuralBounds.
func (s *LPSolver) SetColBound(col int, newLB, newUB float64) {
	if s == nil || s.prob == nil || s.ws == nil {
		return
	}
	n := s.prob.numVars
	if uint(col) >= uint(n) {
		return
	}
	if math.IsNaN(newLB) || math.IsNaN(newUB) || math.IsInf(newLB, 1) || math.IsInf(newUB, -1) {
		s.invalidBounds = true
		return
	}
	lbj, ubj := newLB, newUB
	if s.scaled {
		slb := math.Ldexp(newLB, -s.colExp[col])
		sub := math.Ldexp(newUB, -s.colExp[col])
		if !scaleBoundFiniteOK(newLB, slb) || !scaleBoundFiniteOK(newUB, sub) {
			s.unscaleToOriginal()
		} else {
			s.origLB[col] = newLB
			s.origUB[col] = newUB
			lbj = slb
			ubj = sub
		}
	}
	s.invalidBounds = false
	s.applyScaledColBound(col, lbj, ubj)
}

type cutBuildStatus uint8

const (
	cutBuildOK cutBuildStatus = iota
	cutBuildSkip
	cutBuildInvalid
	cutBuildInfeasible
)

func (s *LPSolver) buildCutRow(colIdx []int, val []float64, rhs float64) (dynamicRow, cutBuildStatus) {
	if math.IsNaN(rhs) {
		return dynamicRow{}, cutBuildInvalid
	}
	p := s.prob
	n := p.numVars
	kLim := min(len(colIdx), len(val))

	for k := range kLim {
		c := colIdx[k]
		v := val[k]
		if c < 0 || c >= n {
			continue
		}
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return dynamicRow{}, cutBuildInvalid
		}
	}
	if math.IsInf(rhs, 1) {
		return dynamicRow{}, cutBuildSkip
	}
	if math.IsInf(rhs, -1) {
		return dynamicRow{}, cutBuildInfeasible
	}

	// Check whether colIdx is already strictly ascending with valid indices and nonzero values.
	canonical := true
	prev := -1
	for k := range kLim {
		c := colIdx[k]
		v := val[k]
		if c <= prev || c >= n || v == 0 {
			canonical = false
			break
		}
		prev = c
	}

	var cols []int
	var vals []float64
	if canonical {
		cols = slices.Clone(colIdx[:kLim])
		vals = slices.Clone(val[:kLim])
	} else {
		type termPair struct {
			col int
			val float64
		}
		pairs := make([]termPair, 0, kLim)
		for k := range kLim {
			c := colIdx[k]
			v := val[k]
			if c < 0 || c >= n || v == 0 {
				continue
			}
			pairs = append(pairs, termPair{col: c, val: v})
		}
		slices.SortFunc(pairs, func(a, b termPair) int { return cmp.Compare(a.col, b.col) })
		cols = make([]int, 0, len(pairs))
		vals = make([]float64, 0, len(pairs))
		for i := 0; i < len(pairs); {
			start := i
			c := pairs[i].col
			sum := pairs[i].val
			for i++; i < len(pairs) && pairs[i].col == c; i++ {
				sum += pairs[i].val
			}
			if i-start > 1 {
				var w wideDotAcc
				for k := start; k < i; k++ {
					w.addVal(pairs[k].val)
				}
				sum = w.finish(math.NaN())
				if math.IsNaN(sum) || math.IsInf(sum, 0) {
					return dynamicRow{}, cutBuildInvalid
				}
			}
			if sum == 0 {
				continue
			}
			cols = append(cols, c)
			vals = append(vals, sum)
		}
	}

	origRHS := rhs
	var origVal []float64
	rowScale := 1.0
	if s.scaled {
		maxAbs := 0.0
		maxScaledExp := math.MinInt
		overflowedPre := false
		rExpLo := -2048
		rExpHi := 2048
		for k, c := range cols {
			sv := math.Ldexp(vals[k], s.colExp[c])
			_, ve := math.Frexp(math.Abs(vals[k]))
			se := (ve - 1) + s.colExp[c]
			if se > maxScaledExp {
				maxScaledExp = se
			}
			rExpLo = max(rExpLo, -1021-se)
			rExpHi = min(rExpHi, 1023-se)
			if math.IsInf(sv, 0) || math.IsNaN(sv) {
				overflowedPre = true
			} else if av := math.Abs(sv); av > maxAbs {
				maxAbs = av
			}
		}
		if rhs != 0 {
			_, re := math.Frexp(math.Abs(rhs))
			rhsE := re - 1
			rExpLo = max(rExpLo, -1021-rhsE)
			rExpHi = min(rExpHi, 1023-rhsE)
		}
		if rExpLo > rExpHi {
			s.unscaleToOriginal()
		} else {
			rExp := 0
			if overflowedPre {
				rExp = min(max(-maxScaledExp, -ruizScaleMaxExp), ruizScaleMaxExp)
			} else if maxAbs > 0 {
				rExp = pow2EquilibrateExp(maxAbs, ruizScaleMaxExp)
			}
			rExp = min(max(rExp, rExpLo), rExpHi)
			rs := math.Ldexp(1.0, rExp)
			scaledRHS := math.Ldexp(rhs, rExp)
			scaleOK := rs > 0 && !math.IsInf(rs, 0) && !math.IsNaN(rs) && scaleBoundFiniteOK(rhs, scaledRHS)
			if scaleOK {
				scaledVals := make([]float64, len(vals))
				for k, c := range cols {
					sv := math.Ldexp(vals[k], rExp+s.colExp[c])
					if !scaleBoundFiniteOK(vals[k], sv) {
						scaleOK = false
						break
					}
					scaledVals[k] = sv
				}
				if scaleOK {
					origVal = vals
					vals = scaledVals
					rhs = scaledRHS
					rowScale = rs
				}
			}
			if !scaleOK {
				s.unscaleToOriginal()
			}
		}
	}

	dr := dynamicRow{
		ColIdx:   cols,
		Val:      vals,
		OrigVal:  origVal,
		RHS:      rhs,
		OrigRHS:  origRHS,
		rowScale: rowScale,
	}
	return dr, cutBuildOK
}

// AddCut appends the cutting plane sum_k val[k]*x[colIdx[k]] <= rhs to the continuous LP.
// The new row's slack enters the basis, so the current basis stays primal-degenerate-feasible
// for all existing rows and the next Solve warm-starts with the dual simplex.
func (s *LPSolver) AddCut(colIdx []int, val []float64, rhs float64) {
	if s == nil || s.prob == nil || s.ws == nil {
		return
	}
	dr, st := s.buildCutRow(colIdx, val, rhs)
	switch st {
	case cutBuildOK:
		s.addCutRows([]dynamicRow{dr})
	case cutBuildSkip:
		return
	case cutBuildInfeasible:
		s.infeasibleCut = true
	case cutBuildInvalid:
		s.invalidCut = true
	}
}

// addCutRows appends a batch of cut rows with a single workspace resize. Dual steepest-edge
// weights of existing rows are preserved: appending rows whose slacks are basic leaves the
// existing rows of B^{-1} unchanged, so their weights ||e_r^T B^{-1}||^2 remain exact.
func (s *LPSolver) addCutRows(rows []dynamicRow) {
	if len(rows) == 0 {
		return
	}
	mp := s.mat
	n := mp.numVars
	if !s.scaled {
		for idx := range rows {
			dr := &rows[idx]
			if dr.OrigVal != nil {
				copy(dr.Val, dr.OrigVal)
				dr.OrigVal = nil
				dr.RHS = dr.OrigRHS
				dr.rowScale = 1.0
			}
		}
	}
	s.extraRows = append(s.extraRows, rows...)
	s.extraCSCDirty = true
	s.varTolValid = false
	s.basicBoundsValid = false
	if s.scaled {
		for _, dr := range rows {
			rs := dr.rowScale
			if rs <= 0 {
				rs = 1.0
			}
			s.slackTol = append(s.slackTol, scaledSlackTol(rs))
		}
	}

	ws := s.ws
	oldM := ws.m
	newM := oldM + len(rows)

	savedBasis := slices.Clone(ws.basis[:oldM])
	savedStatus := slices.Clone(ws.status[:n+oldM])
	savedLB := slices.Clone(ws.lb[:n])
	savedUB := slices.Clone(ws.ub[:n])
	savedDSE := slices.Clone(ws.dse[:oldM])

	ws.ensureSize(n, newM)
	for j := range n {
		ws.lb[j] = savedLB[j]
		ws.ub[j] = savedUB[j]
		ws.cost[j] = mp.objMin[j]
		ws.basicRow[j] = -1
		ws.status[j] = savedStatus[j]
	}
	for i := range oldM {
		slackOld := n + i
		ws.cost[slackOld] = 0
		ws.lb[slackOld], ws.ub[slackOld] = s.slackBounds(i)
		ws.basicRow[slackOld] = -1
		ws.status[slackOld] = savedStatus[slackOld]
	}

	for i := range oldM {
		bVar := savedBasis[i]
		ws.basis[i] = bVar
		ws.basicRow[bVar] = i
		ws.status[bVar] = statusBasic
		ws.dse[i] = savedDSE[i]
	}
	for i := oldM; i < newM; i++ {
		newSlack := n + i
		ws.cost[newSlack] = 0
		ws.lb[newSlack] = 0
		ws.ub[newSlack] = math.Inf(1)
		ws.status[newSlack] = statusBasic
		ws.basis[i] = newSlack
		ws.basicRow[newSlack] = i
		ws.dse[i] = 1.0
	}

	for k := range n + newM {
		if ws.status[k] != statusBasic {
			ws.x[k] = nonBasicValue(ws.status[k], ws.lb[k], ws.ub[k])
		}
	}
	s.luValid = false
	s.dualValid = false
	s.clearDevexState()
}

// lpSnapshot captures the basis and bound state of an LPSolver so that a batch of
// cutting planes can be rolled back if the re-solve fails.
type lpSnapshot struct {
	numExtra      int
	basis         []int
	status        []varBasisStatus
	lb, ub        []float64
	origLB        []float64
	origUB        []float64
	xb            []float64
	origXB        []float64
	dse           []float64
	invalidBounds bool
	invalidCut    bool
	infeasibleCut bool
}

func (s *LPSolver) snapshot() lpSnapshot {
	ws := s.ws
	n := s.prob.numVars
	m := s.TotalRows()
	snap := lpSnapshot{
		numExtra:      len(s.extraRows),
		basis:         slices.Clone(ws.basis[:m]),
		status:        slices.Clone(ws.status[:n+m]),
		lb:            slices.Clone(ws.lb[:n]),
		ub:            slices.Clone(ws.ub[:n]),
		xb:            slices.Clone(ws.xb[:m]),
		dse:           slices.Clone(ws.dse[:m]),
		invalidBounds: s.invalidBounds,
		invalidCut:    s.invalidCut,
		infeasibleCut: s.infeasibleCut,
	}
	if s.scaled {
		snap.origLB = slices.Clone(s.origLB)
		snap.origUB = slices.Clone(s.origUB)
		snap.origXB = make([]float64, m)
		for i := range m {
			snap.origXB[i] = s.unscaledBasicVal(i)
		}
	}
	return snap
}

// restore rolls the solver back to snap, discarding any cut rows added after it was taken.
func (s *LPSolver) restore(snap lpSnapshot) {
	mp := s.mat
	n := mp.numVars
	baseM := mp.numConstraints
	s.extraRows = s.extraRows[:snap.numExtra]
	s.extraCSCDirty = true
	s.invalidBounds = snap.invalidBounds
	s.invalidCut = snap.invalidCut
	s.infeasibleCut = snap.infeasibleCut
	s.varTolValid = false
	s.basicBoundsValid = false
	restLB, restUB := snap.lb, snap.ub
	unscaledSinceSnap := false
	if s.scaled {
		if len(snap.origLB) == n {
			copy(s.origLB, snap.origLB)
			copy(s.origUB, snap.origUB)
		}
		s.slackTol = s.slackTol[:baseM]
		for _, dr := range s.extraRows {
			rs := dr.rowScale
			if rs <= 0 {
				rs = 1.0
			}
			s.slackTol = append(s.slackTol, scaledSlackTol(rs))
		}
	} else if len(snap.origLB) == n {
		restLB, restUB = snap.origLB, snap.origUB
		unscaledSinceSnap = true
	}
	m := s.TotalRows()
	ws := s.ws
	ws.ensureSize(n, m)
	for j := range n {
		ws.lb[j] = restLB[j]
		ws.ub[j] = restUB[j]
		ws.cost[j] = mp.objMin[j]
		ws.basicRow[j] = -1
	}
	for i := range m {
		slack := n + i
		ws.cost[slack] = 0
		ws.lb[slack], ws.ub[slack] = s.slackBounds(i)
		ws.basicRow[slack] = -1
	}
	restXB := snap.xb
	if unscaledSinceSnap && len(snap.origXB) >= m {
		restXB = snap.origXB
	}
	copy(ws.status[:n+m], snap.status)
	copy(ws.xb[:m], restXB[:m])
	for i := range m {
		bVar := snap.basis[i]
		ws.basis[i] = bVar
		ws.basicRow[bVar] = i
		if unscaledSinceSnap {
			ws.dse[i] = 1.0
		} else {
			ws.dse[i] = snap.dse[i]
		}
		ws.x[bVar] = restXB[i]
	}
	for k := range n + m {
		if ws.status[k] != statusBasic {
			ws.x[k] = nonBasicValue(ws.status[k], ws.lb[k], ws.ub[k])
		}
	}
	s.luValid = false
	s.dualValid = false
	s.clearDevexState()
}

// lpCheckpoint stores reusable basis, bound, primal, dual, and steepest-edge buffers
// for zero-allocation checkpoint and restore cycles during strong branching and diving.
type lpCheckpoint struct {
	n             int
	m             int
	numExtra      int
	basis         []int
	status        []varBasisStatus
	lb, ub        []float64
	origLB        []float64
	origUB        []float64
	xb            []float64
	origXB        []float64
	dse           []float64
	y             []float64
	dj            []float64
	hasDual       bool
	wasScaled     bool
	invalidBounds bool
	invalidCut    bool
	infeasibleCut bool
}

func copySliceReuse[T any](dst *[]T, src []T) {
	if cap(*dst) < len(src) {
		*dst = make([]T, len(src))
	} else {
		*dst = (*dst)[:len(src)]
	}
	copy(*dst, src)
}

// captureCheckpoint records the current solver basis, bounds, and dual state into dst,
// reusing all slice backing arrays so repeated captures allocate zero bytes.
func (s *LPSolver) captureCheckpoint(dst *lpCheckpoint) {
	if s == nil || s.prob == nil || s.ws == nil || dst == nil {
		return
	}
	ws := s.ws
	n := s.prob.numVars
	m := s.TotalRows()
	tot := n + m
	dst.n = n
	dst.m = m
	dst.numExtra = len(s.extraRows)
	dst.wasScaled = s.scaled
	dst.invalidBounds = s.invalidBounds
	dst.invalidCut = s.invalidCut
	dst.infeasibleCut = s.infeasibleCut

	copySliceReuse(&dst.basis, ws.basis[:m])
	copySliceReuse(&dst.status, ws.status[:tot])
	copySliceReuse(&dst.lb, ws.lb[:n])
	copySliceReuse(&dst.ub, ws.ub[:n])
	copySliceReuse(&dst.xb, ws.xb[:m])
	copySliceReuse(&dst.dse, ws.dse[:m])

	if s.dualValid {
		dst.hasDual = true
		copySliceReuse(&dst.y, ws.y[:m])
		copySliceReuse(&dst.dj, ws.dj[:tot])
	} else {
		dst.hasDual = false
		dst.y = dst.y[:0]
		dst.dj = dst.dj[:0]
	}

	if s.scaled {
		copySliceReuse(&dst.origLB, s.origLB[:n])
		copySliceReuse(&dst.origUB, s.origUB[:n])
		origXB := ensureBuf(&dst.origXB, m, false)
		for i := range m {
			origXB[i] = s.unscaledBasicVal(i)
		}
	} else {
		dst.origLB = dst.origLB[:0]
		dst.origUB = dst.origUB[:0]
		dst.origXB = dst.origXB[:0]
	}
}

// restoreCheckpoint rolls the solver back to src without allocating heap slices,
// preserving the current LU factorization when the basis and row count are unchanged.
func (s *LPSolver) restoreCheckpoint(src *lpCheckpoint) {
	if s == nil || s.prob == nil || s.ws == nil || src == nil {
		return
	}
	mp := s.mat
	n := mp.numVars
	if src.n != n || len(src.basis) != src.m || src.numExtra > len(s.extraRows) {
		return
	}
	ws := s.ws
	m := src.m
	tot := n + m
	sameRows := len(s.extraRows) == src.numExtra
	sameScale := s.scaled == src.wasScaled

	s.invalidBounds = src.invalidBounds
	s.invalidCut = src.invalidCut
	s.infeasibleCut = src.infeasibleCut

	if sameRows && sameScale && ws.n == n && ws.m == m {
		basisSame := s.luValid && ws.lu.valid && ws.lu.m == m && slices.Equal(ws.basis[:m], src.basis[:m])
		copy(ws.lb[:n], src.lb[:n])
		copy(ws.ub[:n], src.ub[:n])
		if s.scaled && len(src.origLB) == n {
			copy(s.origLB, src.origLB)
			copy(s.origUB, src.origUB)
		}
		copy(ws.status[:tot], src.status[:tot])
		copy(ws.xb[:m], src.xb[:m])
		copy(ws.dse[:m], src.dse[:m])
		basicRow := ws.basicRow[:tot]
		for k := range tot {
			basicRow[k] = -1
		}
		syncBasic := s.varTolValid && len(ws.varTol) == tot
		var varTol []float64
		if syncBasic {
			varTol = ws.varTol[:tot]
		}
		for i := range m {
			bVar := src.basis[i]
			ws.basis[i] = bVar
			basicRow[bVar] = i
			ws.x[bVar] = src.xb[i]
			if syncBasic {
				ws.basicLB[i] = ws.lb[bVar]
				ws.basicUB[i] = ws.ub[bVar]
				ws.basicTol[i] = varTol[bVar]
			}
		}
		for k := range tot {
			if ws.status[k] != statusBasic {
				ws.x[k] = nonBasicValue(ws.status[k], ws.lb[k], ws.ub[k])
			}
		}
		s.basicBoundsValid = syncBasic
		s.luValid = basisSame
		if src.hasDual && len(src.y) == m && len(src.dj) == tot {
			copy(ws.y[:m], src.y[:m])
			copy(ws.dj[:tot], src.dj[:tot])
			s.dualValid = true
		} else {
			s.dualValid = false
		}
		s.clearDevexState()
		return
	}

	s.restore(lpSnapshot{
		numExtra:      src.numExtra,
		basis:         src.basis,
		status:        src.status[:tot],
		lb:            src.lb,
		ub:            src.ub,
		origLB:        src.origLB,
		origUB:        src.origUB,
		xb:            src.xb,
		origXB:        src.origXB,
		dse:           src.dse,
		invalidBounds: src.invalidBounds,
		invalidCut:    src.invalidCut,
		infeasibleCut: src.infeasibleCut,
	})
}

// PurgeSlackCuts drops dynamic cut rows whose slack variable is basic with primal value
// above slackTol, compacting ExtraRows and basis arrays in place while preserving primal
// feasibility, dual optimality, and steepest-edge weights.
func (s *LPSolver) PurgeSlackCuts(slackTol float64) int {
	if s == nil || s.prob == nil || s.ws == nil || !s.luValid || len(s.extraRows) == 0 {
		return 0
	}
	p := s.prob
	n := p.numVars
	baseM := p.numConstraints
	oldExtra := len(s.extraRows)
	oldM := baseM + oldExtra
	ws := s.ws

	dropExtra := make([]bool, oldExtra)
	dropped := 0
	for e := range oldExtra {
		slackVar := n + baseM + e
		if ws.status[slackVar] == statusBasic {
			bSlot := ws.basicRow[slackVar]
			thresh := slackTol * s.rowScaleOf(baseM+e)
			if bSlot >= 0 && bSlot < oldM && ws.basis[bSlot] == slackVar && ws.xb[bSlot] > thresh {
				dropExtra[e] = true
				dropped++
			}
		}
	}
	if dropped == 0 {
		return 0
	}

	rowMap := make([]int, oldM)
	for i := range baseM {
		rowMap[i] = i
	}
	newExtra := 0
	for e := range oldExtra {
		if dropExtra[e] {
			rowMap[baseM+e] = -1
			continue
		}
		if newExtra != e {
			s.extraRows[newExtra] = s.extraRows[e]
		}
		rowMap[baseM+e] = baseM + newExtra
		newExtra++
	}
	clear(s.extraRows[newExtra:])
	s.extraRows = s.extraRows[:newExtra]
	s.extraCSCDirty = true
	newM := baseM + newExtra

	newStatus := make([]varBasisStatus, n+newM)
	copy(newStatus[:n+baseM], ws.status[:n+baseM])
	for e := range oldExtra {
		if mappedRow := rowMap[baseM+e]; mappedRow >= 0 {
			newStatus[n+mappedRow] = ws.status[n+baseM+e]
		}
	}

	newBasis := make([]int, 0, newM)
	newXB := make([]float64, 0, newM)
	newDSE := make([]float64, 0, newM)
	for slot := range oldM {
		bVar := ws.basis[slot]
		if bVar >= n {
			mappedRow := rowMap[bVar-n]
			if mappedRow < 0 {
				continue
			}
			bVar = n + mappedRow
		}
		newBasis = append(newBasis, bVar)
		newXB = append(newXB, ws.xb[slot])
		newDSE = append(newDSE, ws.dse[slot])
	}

	s.restore(lpSnapshot{
		numExtra: newExtra,
		basis:    newBasis,
		status:   newStatus,
		lb:       slices.Clone(ws.lb[:n]),
		ub:       slices.Clone(ws.ub[:n]),
		xb:       newXB,
		dse:      newDSE,
	})
	return dropped
}

// slackBounds returns the bounds of the slack of row i (a_i x + s_i = rhs_i).
func (s *LPSolver) slackBounds(i int) (lb, ub float64) {
	if i >= s.prob.numConstraints {
		return 0, math.Inf(1)
	}
	switch s.prob.rowSense[i] {
	case GreaterEqual:
		return math.Inf(-1), 0
	case Equal:
		return 0, 0
	default:
		return 0, math.Inf(1)
	}
}

func (s *LPSolver) fillColumn(colVar int, dst []float64) {
	p := s.mat
	n := p.numVars
	if colVar >= n {
		row := colVar - n
		dst[row] = 1.0
		return
	}
	for k := p.colPtr[colVar]; k < p.colPtr[colVar+1]; k++ {
		dst[p.rowIdx[k]] = p.colVal[k]
	}
	if len(s.extraRows) > 0 {
		s.ensureExtraCSC()
		for k := s.extraColPtr[colVar]; k < s.extraColPtr[colVar+1]; k++ {
			dst[s.extraRowIdx[k]] = s.extraColVal[k]
		}
	}
}

func (s *LPSolver) fillColumnSparse(colVar int, dst []float64, idx []int) []int {
	p := s.mat
	n := p.numVars
	idx = idx[:0]
	if colVar >= n {
		row := colVar - n
		dst[row] = 1.0
		return append(idx, row)
	}
	for k := p.colPtr[colVar]; k < p.colPtr[colVar+1]; k++ {
		r := p.rowIdx[k]
		dst[r] = p.colVal[k]
		idx = append(idx, r)
	}
	if len(s.extraRows) > 0 {
		s.ensureExtraCSC()
		for k := s.extraColPtr[colVar]; k < s.extraColPtr[colVar+1]; k++ {
			r := s.extraRowIdx[k]
			dst[r] = s.extraColVal[k]
			idx = append(idx, r)
		}
	}
	return idx
}

func (s *LPSolver) addScaledColumn(colVar int, scale float64, dst []float64, idx []int) []int {
	if scale == 0 {
		return idx
	}
	p := s.mat
	n := p.numVars
	if colVar >= n {
		r := colVar - n
		if dst[r] == 0 {
			idx = append(idx, r)
		}
		dst[r] += scale
		return idx
	}
	for k := p.colPtr[colVar]; k < p.colPtr[colVar+1]; k++ {
		r := p.rowIdx[k]
		if dst[r] == 0 {
			idx = append(idx, r)
		}
		dst[r] += scale * p.colVal[k]
	}
	if len(s.extraRows) > 0 {
		s.ensureExtraCSC()
		for k := s.extraColPtr[colVar]; k < s.extraColPtr[colVar+1]; k++ {
			r := s.extraRowIdx[k]
			if dst[r] == 0 {
				idx = append(idx, r)
			}
			dst[r] += scale * s.extraColVal[k]
		}
	}
	return idx
}

func (s *LPSolver) appendBasisColumn(colVar int, rows []int, vals []float64) ([]int, []float64) {
	p := s.mat
	n := p.numVars
	if colVar >= n {
		rows = append(rows, colVar-n)
		vals = append(vals, 1.0)
		return rows, vals
	}
	start, end := p.colPtr[colVar], p.colPtr[colVar+1]
	rows = append(rows, p.rowIdx[start:end]...)
	vals = append(vals, p.colVal[start:end]...)
	if len(s.extraRows) > 0 {
		s.ensureExtraCSC()
		es, ee := s.extraColPtr[colVar], s.extraColPtr[colVar+1]
		rows = append(rows, s.extraRowIdx[es:ee]...)
		vals = append(vals, s.extraColVal[es:ee]...)
	}
	return rows, vals
}

func (s *LPSolver) rowRHS(i int) float64 {
	if i < s.mat.numConstraints {
		return s.mat.rowRHS[i]
	}
	return s.extraRows[i-s.mat.numConstraints].RHS
}

func (s *LPSolver) validatePreSolveBounds() (Status, bool) {
	n := s.prob.numVars
	for j := range n {
		lbj := s.unscaledBound(j, false)
		ubj := s.unscaledBound(j, true)
		if math.IsNaN(lbj) || math.IsNaN(ubj) || math.IsInf(lbj, 1) || math.IsInf(ubj, -1) {
			debugUnreachable("validatePreSolveBounds observed invalid bound on col=%d (lb=%g ub=%g)", j, lbj, ubj)
			return StatusUndefined, false
		}
		if lbj > ubj {
			return StatusInfeasible, false
		}
	}
	return StatusNotSolved, true
}

func (s *LPSolver) zeroVarFeasible() bool {
	p := s.prob
	for i := range p.numConstraints {
		if 0 < p.rowLB[i]-primalTol || 0 > p.rowUB[i]+primalTol {
			return false
		}
	}
	for _, dr := range s.extraRows {
		rhs := dr.RHS
		if s.scaled {
			rhs = dr.OrigRHS
		}
		if 0 > rhs+primalTol {
			return false
		}
	}
	return true
}

func (s *LPSolver) ensureFactorizedWithDuals(m int) (dualFresh, ok bool) {
	ws := s.ws
	copy(ws.workCost, ws.cost)
	if !s.luValid || ws.lu.m != m || ws.lu.NeedsRefactor() {
		if err := s.factorizeBasis(); err != nil {
			s.reinitCrashKeepingBounds()
			if err := s.factorizeBasis(); err != nil {
				return false, false
			}
		}
		s.computeDualsAndReducedCosts(ws.workCost)
		s.dualValid = true
		return true, true
	}
	if !s.dualValid {
		s.computeDualsAndReducedCosts(ws.workCost)
		s.dualValid = true
		return true, true
	}
	return false, true
}

// Solve optimizes the current continuous LP relaxation via revised dual simplex with a two-phase primal simplex fallback.
func (s *LPSolver) Solve() LPResult {
	if s == nil || s.prob == nil || s.prob.invalidErr != nil || s.ws == nil || s.invalidBounds || s.invalidCut {
		return LPResult{Status: StatusUndefined}
	}
	s.lastDualPhase1Used = false
	s.lastPrimalFallback = false
	s.lastInfeasRow = -1
	s.lastInfeasDir = 0
	s.lastPerturbed = false
	s.lastDualIters = 0
	s.lastPrimalIters = 0
	s.clearDevexState()
	if s.infeasibleCut {
		return LPResult{Status: StatusInfeasible}
	}
	p := s.prob
	if s.timeExpired() {
		return LPResult{Status: StatusTimeLimit}
	}
	n := p.numVars
	m := s.TotalRows()
	ws := s.ws

	if st, ok := s.validatePreSolveBounds(); !ok {
		return LPResult{Status: st}
	}
	if n == 0 {
		if !s.zeroVarFeasible() {
			return LPResult{Status: StatusInfeasible}
		}
		return LPResult{
			Status:       StatusOptimal,
			ObjectiveMin: 0,
			Objective:    p.objConstant,
			Primal:       []float64{},
			Dual:         make([]float64, p.numConstraints),
			ReducedCosts: []float64{},
		}
	}
	if m == 0 {
		return s.solveUnconstrained()
	}

	dualFresh, ok := s.ensureFactorizedWithDuals(m)
	if !ok {
		return LPResult{Status: StatusNumericalError}
	}

	dualFeasible := s.stabilizeNonBasicBounds()
	totalIter := 0

	if dualFeasible {
		s.computePrimalValues()
		status, iters, pFresh, dFresh := s.runDualSimplexLoop(ws.workCost, dualFresh, true)
		totalIter += iters
		s.lastDualIters += iters
		switch status {
		case StatusOptimal:
			s.dualValid = true
			if res, ok := s.finalizeOptimalResult(totalIter, pFresh, dFresh); ok {
				return res
			}
			if res, ok := s.retryWithDomainSlackTols(&totalIter); ok {
				return res
			}
			// Primal residual failed after dual termination; fall through to primal recovery.
		case StatusInfeasible, StatusIterationLimit, StatusTimeLimit:
			s.dualValid = false
			return LPResult{Status: status, Iterations: totalIter}
		}
	} else {
		s.captureCheckpoint(&ws.preShiftCP)
		if s.installDualPhase1Bounds(ws.workCost) {
			s.lastDualPhase1Used = true
			s.computePrimalValues()
			status, iters, pFresh, dFresh := s.runDualSimplexLoop(ws.workCost, dualFresh, true)
			totalIter += iters
			s.lastDualIters += iters
			anyPinned := s.restoreDualPhase1Bounds()
			switch status {
			case StatusOptimal:
				if !anyPinned && s.isDualFeasible() {
					s.dualValid = true
					if res, ok := s.finalizeOptimalResult(totalIter, pFresh, dFresh); ok {
						return res
					}
				}
				s.restoreCheckpoint(&ws.preShiftCP)
				if s.luValid {
					s.computePrimalValues()
				}
			case StatusInfeasible:
				if s.luValid && s.verifyDualInfeasibleRow(s.lastInfeasRow, s.lastInfeasDir) {
					s.cleanInfiniteNonBasicStatus()
					s.dualValid = false
					return LPResult{Status: StatusInfeasible, Iterations: totalIter}
				}
				s.restoreCheckpoint(&ws.preShiftCP)
				if s.luValid {
					s.computePrimalValues()
				}
			case StatusIterationLimit, StatusTimeLimit:
				s.cleanInfiniteNonBasicStatus()
				s.dualValid = false
				return LPResult{Status: status, Iterations: totalIter}
			default:
				s.restoreCheckpoint(&ws.preShiftCP)
				if s.luValid {
					s.computePrimalValues()
				}
			}
		} else {
			s.computePrimalValues()
		}
	}

	s.lastPrimalFallback = true
	s.lastInfeasRow = -1
	s.lastInfeasDir = 0
	s.dualValid = false
	remIter := s.MaxIter - totalIter
	if remIter <= 0 {
		return LPResult{Status: StatusIterationLimit, Iterations: totalIter}
	}
	status, iters, pFresh, dFresh := s.solveTwoPhasePrimalWithLimit(remIter)
	totalIter += iters
	s.lastPrimalIters += iters
	if s.lastExactPhase1 && (status == StatusOptimal || status == StatusNumericalError) {
		// Phase 1 ended on an exact verdict, so a float retry would face the same rounding:
		// only an exact solve from phase 2's basis may report this LP's optimum.
		if res, ok := s.tryExactNumericalFallback(&totalIter); ok {
			return res
		}
		s.dualValid = false
		return LPResult{Status: StatusNumericalError, Iterations: totalIter}
	}
	if status == StatusOptimal {
		s.dualValid = true
		if res, ok := s.finalizeOptimalResult(totalIter, pFresh, dFresh); ok {
			return res
		}
		if res, ok := s.retryWithDomainSlackTols(&totalIter); ok {
			return res
		}
		status = StatusNumericalError
	}
	if status == StatusNumericalError && s.lastPerturbed {
		if retryRem := s.MaxIter - totalIter; retryRem > 0 {
			s.reinitCrashKeepingBounds()
			if s.factorizeBasis() == nil {
				copy(ws.workCost, ws.cost)
				s.computeDualsAndReducedCosts(ws.workCost)
				s.dualValid = true
				if s.stabilizeNonBasicBounds() {
					s.computePrimalValues()
					savedMax := s.MaxIter
					s.MaxIter = retryRem
					dSt, dIt, pF, dF := s.runDualSimplexLoop(ws.workCost, true, false)
					s.MaxIter = savedMax
					totalIter += dIt
					s.lastDualIters += dIt
					switch dSt {
					case StatusOptimal:
						s.dualValid = true
						if res, ok := s.finalizeOptimalResult(totalIter, pF, dF); ok {
							return res
						}
					case StatusInfeasible, StatusIterationLimit, StatusTimeLimit:
						if dSt == StatusInfeasible {
							s.lastPrimalFallback = false
						}
						s.dualValid = false
						return LPResult{Status: dSt, Iterations: totalIter}
					}
				}
			}
			s.dualValid = false
		}
	}
	if status != StatusNumericalError {
		return LPResult{Status: status, Iterations: totalIter}
	}
	if res, ok := s.tryExactNumericalFallback(&totalIter); ok {
		return res
	}
	s.dualValid = false
	return LPResult{Status: StatusNumericalError, Iterations: totalIter}
}

// installDualPhase1Bounds temporarily places finite bounds on dual-infeasible unbounded or free
// nonbasic columns so the sparse dual simplex engine can solve the LP in a single pass.
// All shifted bounds are recorded in the pooled ws.dualShift buffer for exact post-solve restoration.
func (s *LPSolver) installDualPhase1Bounds(costSlice []float64) bool {
	ws := s.ws
	p := s.mat
	n := p.numVars
	m := s.TotalRows()
	tot := ws.totVar
	status := ws.status[:tot]
	lb := ws.lb[:tot]
	ub := ws.ub[:tot]
	dj := ws.dj[:tot]
	x := ws.x[:tot]
	dTol := s.effDualTol

	workScale := 1.0
	for i := range m {
		if a := math.Abs(s.rowRHS(i)); math.IsNaN(a) || math.IsInf(a, 0) {
			return false
		} else if a > workScale {
			workScale = a
		}
	}
	for k := range tot {
		if math.IsNaN(dj[k]) || math.IsInf(dj[k], 0) {
			return false
		}
		if l := lb[k]; !math.IsInf(l, -1) {
			if math.IsNaN(l) {
				return false
			}
			if a := math.Abs(l); a > workScale {
				workScale = a
			}
		}
		if u := ub[k]; !math.IsInf(u, 1) {
			if math.IsNaN(u) {
				return false
			}
			if a := math.Abs(u); a > workScale {
				workScale = a
			}
		}
	}
	if workScale > dualShiftWorkScaleCap {
		return false
	}

	baseShift := min(max(dualShiftMinBound, 100.0*workScale), dualShiftMaxBound)
	shifts := ws.dualShift[:0]
	if len(s.extraRows) > 0 {
		s.ensureExtraCSC()
	}

	colNormOf := func(k int) float64 {
		norm := 1.0
		if k >= n {
			return norm
		}
		for q := p.colPtr[k]; q < p.colPtr[k+1]; q++ {
			if av := math.Abs(p.colVal[q]); av > norm {
				norm = av
			}
		}
		if len(s.extraRows) > 0 {
			for q := s.extraColPtr[k]; q < s.extraColPtr[k+1]; q++ {
				if av := math.Abs(s.extraColVal[q]); av > norm {
					norm = av
				}
			}
		}
		return norm
	}

	for k, st := range status {
		if st == statusBasic || st == statusFixed {
			continue
		}
		lbk, ubk, djk := lb[k], ub[k], dj[k]
		hasLB := !math.IsInf(lbk, -1)
		hasUB := !math.IsInf(ubk, 1)
		if hasLB && hasUB {
			continue
		}
		needShift := false
		switch st {
		case statusAtLower:
			if !hasUB && (djk < -dTol || (djk < 0 && -djk > s.colDualNoiseTol(k, costSlice))) {
				needShift = true
			}
		case statusAtUpper:
			if !hasLB && (djk > dTol || (djk > 0 && djk > s.colDualNoiseTol(k, costSlice))) {
				needShift = true
			}
		case statusSuperBasic:
			ad := math.Abs(djk)
			if ad > dTol || (ad > 0 && ad > s.colDualNoiseTol(k, costSlice)) {
				needShift = true
			}
		}
		if !needShift {
			continue
		}
		cn := colNormOf(k)
		if math.IsNaN(cn) || math.IsInf(cn, 0) || cn > dualShiftColNormCap {
			ws.dualShift = shifts
			s.dualShiftActive = len(shifts) > 0
			s.restoreDualPhase1Bounds()
			s.cleanInfiniteNonBasicStatus()
			return false
		}
		shiftK := baseShift
		if shiftK*cn > dualShiftColProdCap {
			shiftK = max(1e4, dualShiftColProdCap/cn)
		}
		ent := dualShiftEntry{col: k, origLB: lbk, origUB: ubk}
		switch {
		case hasLB && !hasUB:
			tempUB := lbk + shiftK
			if math.IsNaN(tempUB) || math.IsInf(tempUB, 0) || !(tempUB > lbk) {
				ws.dualShift = shifts
				s.dualShiftActive = len(shifts) > 0
				s.restoreDualPhase1Bounds()
				s.cleanInfiniteNonBasicStatus()
				return false
			}
			ent.shiftU = true
			ub[k] = tempUB
			status[k] = statusAtUpper
			x[k] = tempUB
		case !hasLB && hasUB:
			tempLB := ubk - shiftK
			if math.IsNaN(tempLB) || math.IsInf(tempLB, 0) || !(tempLB < ubk) {
				ws.dualShift = shifts
				s.dualShiftActive = len(shifts) > 0
				s.restoreDualPhase1Bounds()
				s.cleanInfiniteNonBasicStatus()
				return false
			}
			ent.shiftL = true
			lb[k] = tempLB
			status[k] = statusAtLower
			x[k] = tempLB
		default:
			ent.shiftL = true
			ent.shiftU = true
			lb[k] = -shiftK
			ub[k] = shiftK
			if djk < 0 {
				status[k] = statusAtUpper
				x[k] = shiftK
			} else {
				status[k] = statusAtLower
				x[k] = -shiftK
			}
		}
		shifts = append(shifts, ent)
	}

	ws.dualShift = shifts
	if len(shifts) == 0 {
		return false
	}
	s.dualShiftActive = true
	s.basicBoundsValid = false
	if !s.stabilizeNonBasicBounds() {
		s.restoreDualPhase1Bounds()
		s.cleanInfiniteNonBasicStatus()
		return false
	}
	return true
}

// restoreDualPhase1Bounds restores all temporary bounds recorded in ws.dualShift and reports
// whether any shifted variable remained nonbasic at its temporary bound.
func (s *LPSolver) restoreDualPhase1Bounds() bool {
	ws := s.ws
	anyPinned := false
	for _, e := range ws.dualShift {
		ws.lb[e.col] = e.origLB
		ws.ub[e.col] = e.origUB
		st := ws.status[e.col]
		if (e.shiftU && st == statusAtUpper) || (e.shiftL && st == statusAtLower) {
			anyPinned = true
		}
	}
	ws.dualShift = ws.dualShift[:0]
	s.dualShiftActive = false
	s.basicBoundsValid = false
	return anyPinned
}

// cleanInfiniteNonBasicStatus resets any nonbasic column whose status references an infinite
// bound back to a finite bound or zero-valued superbasic state.
func (s *LPSolver) cleanInfiniteNonBasicStatus() {
	ws := s.ws
	tot := ws.totVar
	status := ws.status[:tot]
	lb := ws.lb[:tot]
	ub := ws.ub[:tot]
	x := ws.x[:tot]
	for k, st := range status {
		if st == statusBasic {
			continue
		}
		switch st {
		case statusAtLower:
			if math.IsInf(lb[k], -1) {
				if !math.IsInf(ub[k], 1) {
					status[k] = statusAtUpper
					x[k] = ub[k]
				} else {
					status[k] = statusSuperBasic
					x[k] = 0
				}
			}
		case statusAtUpper:
			if math.IsInf(ub[k], 1) {
				if !math.IsInf(lb[k], -1) {
					status[k] = statusAtLower
					x[k] = lb[k]
				} else {
					status[k] = statusSuperBasic
					x[k] = 0
				}
			}
		}
	}
}

// verifiedDualBoundWithShift returns a valid lower bound on shift + sum_j objMin[j]*x[j]
// when the current working iterate is dual feasible, well-conditioned, and primal-dual consistent.
// Accumulating shift inside the compensated dot products prevents float64 cancellation when
// ObjConstant offsets large linear objective terms.
func (s *LPSolver) verifiedDualBoundWithShift(shift float64) (float64, bool) {
	ws := s.ws
	n := s.prob.numVars
	m := s.TotalRows()
	tot := ws.totVar
	if s.dualShiftActive || !s.isDualFeasible() {
		return math.NaN(), false
	}
	if !ws.lu.UpdatePivotsWellConditioned(optRefactorPivotInvMax) {
		return math.NaN(), false
	}
	scaledShift := shift
	if s.scaled && shift != 0 {
		scaledShift = shift / s.objScale
		if isNonFinite(scaledShift) || scaledShift*s.objScale != shift {
			return math.NaN(), false
		}
	}
	var pAcc, dAcc dot2Acc
	if scaledShift != 0 {
		pAcc.addVal(scaledShift)
		dAcc.addVal(scaledShift)
	}
	cost := ws.cost[:n]
	x := ws.x[:tot]
	for j := range n {
		pAcc.addProd(cost[j], x[j])
	}
	y := ws.y[:m]
	for i := range m {
		dAcc.addProd(y[i], s.rowRHS(i))
	}
	status := ws.status[:tot]
	dj := ws.dj[:tot]
	lb := ws.lb[:tot]
	ub := ws.ub[:tot]
	for k, st := range status {
		if st == statusBasic {
			continue
		}
		djk := dj[k]
		if djk == 0 {
			continue
		}
		switch st {
		case statusFixed:
			dAcc.addProd(djk, lb[k])
		case statusAtLower:
			if djk > 0 {
				dAcc.addProd(djk, lb[k])
			} else if !math.IsInf(ub[k], 1) {
				dAcc.addProd(djk, ub[k])
			} else if djk < -1e-12 {
				return math.NaN(), false
			} else if k >= n && djk < 0 {
				if span, spOK := s.workingRowSpan(k - n); spOK && (-djk)*span > primalTol {
					return math.NaN(), false
				}
			}
		case statusAtUpper:
			if djk < 0 {
				dAcc.addProd(djk, ub[k])
			} else if !math.IsInf(lb[k], -1) {
				dAcc.addProd(djk, lb[k])
			} else if djk > 1e-12 {
				return math.NaN(), false
			} else if k >= n && djk > 0 {
				if span, spOK := s.workingRowSpan(k - n); spOK && djk*span > primalTol {
					return math.NaN(), false
				}
			}
		case statusSuperBasic:
			if djk > 0 {
				if !math.IsInf(lb[k], -1) {
					dAcc.addProd(djk, lb[k])
				} else if djk > 1e-12 {
					return math.NaN(), false
				}
			} else if djk < 0 {
				if !math.IsInf(ub[k], 1) {
					dAcc.addProd(djk, ub[k])
				} else if djk < -1e-12 {
					return math.NaN(), false
				}
			}
		}
	}
	pObj, pErr, pOK := pAcc.result()
	dObj, dErr, dOK := dAcc.result()
	if !pOK || !dOK || isNonFinite(pObj) || isNonFinite(dObj) {
		return math.NaN(), false
	}
	pUnscaled, dUnscaled := pObj, dObj
	pErrUnscaled, dErrUnscaled := pErr, dErr
	if s.scaled {
		pUnscaled = pObj * s.objScale
		dUnscaled = dObj * s.objScale
		pErrUnscaled = pErr * s.objScale
		dErrUnscaled = dErr * s.objScale
	}
	if isNonFinite(pUnscaled) || isNonFinite(dUnscaled) || isNonFinite(pErrUnscaled) || isNonFinite(dErrUnscaled) {
		return math.NaN(), false
	}
	tol := 1e-5 * max(1.0, max(math.Abs(pUnscaled), math.Abs(dUnscaled)))
	if pErrUnscaled > tol || dErrUnscaled > tol || math.Abs(pUnscaled-dUnscaled) > tol {
		return math.NaN(), false
	}
	bound := min(pUnscaled-pErrUnscaled, dUnscaled-dErrUnscaled)
	if isNonFinite(bound) {
		return math.NaN(), false
	}
	return bound, true
}

// SolveBoundOnly runs a lightweight dual-simplex probe capped at maxIter iterations without
// allocating result slices. The returned dualBound is a valid lower bound on the minimization
// objective (ObjectiveMin) on StatusOptimal and on dual-feasible StatusIterationLimit exits;
// it is NaN whenever dual feasibility cannot be certified.
func (s *LPSolver) SolveBoundOnly(maxIter int) (status Status, dualBound float64, iters int) {
	return s.solveBoundOnlyWithShift(maxIter, 0)
}

func (s *LPSolver) solveBoundOnlyWithShift(maxIter int, shift float64) (status Status, dualBound float64, iters int) {
	if s == nil || s.prob == nil || s.prob.invalidErr != nil || s.ws == nil || s.invalidBounds || s.invalidCut {
		return StatusUndefined, math.NaN(), 0
	}
	if s.infeasibleCut {
		return StatusInfeasible, math.NaN(), 0
	}
	p := s.prob
	if s.timeExpired() {
		return StatusTimeLimit, math.NaN(), 0
	}
	n := p.numVars
	m := s.TotalRows()
	ws := s.ws

	if st, ok := s.validatePreSolveBounds(); !ok {
		return st, math.NaN(), 0
	}
	if n == 0 {
		if !s.zeroVarFeasible() {
			return StatusInfeasible, math.NaN(), 0
		}
		return StatusOptimal, shift, 0
	}
	if m == 0 {
		var acc dot2Acc
		if shift != 0 {
			acc.addVal(shift)
		}
		for j := range n {
			c := p.objMin[j]
			lbj := s.unscaledBound(j, false)
			ubj := s.unscaledBound(j, true)
			if c > 0 {
				if math.IsInf(lbj, -1) {
					return StatusUnbounded, math.NaN(), 0
				}
				acc.addProd(c, lbj)
			} else if c < 0 {
				if math.IsInf(ubj, 1) {
					return StatusUnbounded, math.NaN(), 0
				}
				acc.addProd(c, ubj)
			}
		}
		val, eb, ok := acc.result()
		if !ok || math.IsNaN(val) || math.IsInf(val, 0) || isNonFinite(eb) {
			return StatusNumericalError, math.NaN(), 0
		}
		return StatusOptimal, val - eb, 0
	}

	savedMaxIter := s.MaxIter
	savedSkipFarkas := s.SkipExactFarkas
	s.MaxIter = max(0, maxIter)
	s.SkipExactFarkas = false
	defer func() {
		s.MaxIter = savedMaxIter
		s.SkipExactFarkas = savedSkipFarkas
	}()

	dualFresh, ok := s.ensureFactorizedWithDuals(m)
	if !ok {
		return StatusNumericalError, math.NaN(), 0
	}

	dualFeasible := s.stabilizeNonBasicBounds()
	if !dualFeasible {
		s.captureCheckpoint(&ws.preShiftCP)
		if !s.installDualPhase1Bounds(ws.workCost) {
			s.dualValid = false
			return StatusIterationLimit, math.NaN(), 0
		}
		s.computePrimalValues()
		st, it, _, _ := s.runDualSimplexLoop(ws.workCost, dualFresh, false)
		anyPinned := s.restoreDualPhase1Bounds()
		switch st {
		case StatusOptimal:
			if !anyPinned {
				if bound, ok := s.verifiedDualBoundWithShift(shift); ok {
					s.dualValid = true
					return StatusOptimal, bound, it
				}
			}
			s.restoreCheckpoint(&ws.preShiftCP)
			s.dualValid = false
			return StatusIterationLimit, math.NaN(), it
		case StatusInfeasible:
			if s.luValid && s.verifyDualInfeasibleRow(s.lastInfeasRow, s.lastInfeasDir) {
				s.cleanInfiniteNonBasicStatus()
				s.dualValid = false
				return StatusInfeasible, math.NaN(), it
			}
			s.restoreCheckpoint(&ws.preShiftCP)
			s.dualValid = false
			return StatusIterationLimit, math.NaN(), it
		case StatusTimeLimit:
			s.restoreCheckpoint(&ws.preShiftCP)
			s.dualValid = false
			return StatusTimeLimit, math.NaN(), it
		default:
			s.restoreCheckpoint(&ws.preShiftCP)
			s.dualValid = false
			return StatusIterationLimit, math.NaN(), it
		}
	}

	s.computePrimalValues()
	st, it, _, _ := s.runDualSimplexLoop(ws.workCost, dualFresh, false)
	switch st {
	case StatusOptimal:
		s.dualValid = true
		if bound, ok := s.verifiedDualBoundWithShift(shift); ok {
			return StatusOptimal, bound, it
		}
		return StatusOptimal, math.NaN(), it
	case StatusIterationLimit:
		if bound, ok := s.verifiedDualBoundWithShift(shift); ok {
			s.dualValid = true
			return StatusIterationLimit, bound, it
		}
		s.dualValid = false
		return StatusIterationLimit, math.NaN(), it
	default:
		s.dualValid = false
		return st, math.NaN(), it
	}
}

func (s *LPSolver) reinitCrashKeepingBounds() {
	n := s.prob.numVars
	var savedLB, savedUB []float64
	if s.scaled {
		savedLB = slices.Clone(s.origLB)
		savedUB = slices.Clone(s.origUB)
	} else {
		savedLB = slices.Clone(s.ws.lb[:n])
		savedUB = slices.Clone(s.ws.ub[:n])
	}
	s.InitCrashBasis()
	s.SetStructuralBounds(savedLB, savedUB)
}

func (s *LPSolver) solveUnconstrained() LPResult {
	p := s.prob
	n := p.numVars
	ws := s.ws
	primal := make([]float64, n)
	dj := make([]float64, n)
	senseSign := 1.0
	if p.sense == Maximize {
		senseSign = -1.0
	}
	for j := range n {
		c := ws.cost[j]
		dj[j] = senseSign * c
		if c > 0 {
			if math.IsInf(ws.lb[j], -1) {
				return LPResult{Status: StatusUnbounded}
			}
			primal[j] = ws.lb[j]
		} else if c < 0 {
			if math.IsInf(ws.ub[j], 1) {
				return LPResult{Status: StatusUnbounded}
			}
			primal[j] = ws.ub[j]
		} else {
			if !math.IsInf(ws.lb[j], -1) && !math.IsInf(ws.ub[j], 1) {
				if ws.lb[j] <= 0 && 0 <= ws.ub[j] {
					primal[j] = 0
				} else {
					primal[j] = ws.lb[j]
				}
			} else if !math.IsInf(ws.lb[j], -1) {
				primal[j] = max(0.0, ws.lb[j])
			} else if !math.IsInf(ws.ub[j], 1) {
				primal[j] = min(0.0, ws.ub[j])
			}
		}
	}
	objMin := evalLinearSum(0, p.objMin, primal, n)
	userObj := p.EvaluateObjective(primal)
	if math.IsNaN(objMin) || math.IsInf(objMin, 0) || math.IsNaN(userObj) || math.IsInf(userObj, 0) {
		return LPResult{Status: StatusNumericalError}
	}
	return LPResult{
		Status:       StatusOptimal,
		ObjectiveMin: objMin,
		Objective:    userObj,
		Primal:       primal,
		ReducedCosts: dj,
	}
}

func (s *LPSolver) factorizeBasis() error {
	ws := s.ws
	m := s.TotalRows()
	err := ws.lu.FactorizeSparse(m, func(col int, rows []int, vals []float64) ([]int, []float64) {
		return s.appendBasisColumn(ws.basis[col], rows, vals)
	})
	s.luValid = err == nil
	return err
}

func (s *LPSolver) computeDualsAndReducedCosts(cost []float64) {
	p := s.mat
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	tot := ws.totVar

	cost = cost[:tot]
	basis := ws.basis[:m]
	y := ws.y[:m]
	status := ws.status[:tot]
	dj := ws.dj[:tot]

	for i, bVar := range basis {
		y[i] = cost[bVar]
	}
	ws.lu.BTRANExact(ws.y)

	baseM := p.numConstraints
	colPtr := p.colPtr[:n+1]
	rowIdx := p.rowIdx
	colVal := p.colVal[:len(rowIdx)]
	for j := range n {
		if status[j] == statusBasic {
			dj[j] = 0
			continue
		}
		dot := 0.0
		start, end := colPtr[j], colPtr[j+1]
		rows := rowIdx[start:end]
		vals := colVal[start:end]
		for k, r := range rows {
			if uint(r) < uint(m) {
				dot += y[r] * vals[k]
			}
		}
		dj[j] = cost[j] - dot
	}
	for r, dr := range s.extraRows {
		yr := y[baseM+r]
		if yr == 0 {
			continue
		}
		cols := dr.ColIdx
		vals := dr.Val[:len(cols)]
		for k, c := range cols {
			if uint(c) < uint(tot) && status[c] != statusBasic {
				dj[c] -= yr * vals[k]
			}
		}
	}

	for i, yi := range y {
		slackVar := n + i
		if status[slackVar] == statusBasic {
			dj[slackVar] = 0
		} else {
			dj[slackVar] = cost[slackVar] - yi
		}
	}
}

func (s *LPSolver) colDualNoiseTol(k int, cost []float64) float64 {
	p := s.mat
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	y := ws.y[:m]
	if k >= n {
		r := k - n
		if uint(r) < uint(m) {
			ck := cost[k]
			if ck == 0 || y[r] == 0 {
				return 0
			}
			return 2.0 * unitRoundoff64 * (math.Abs(ck) + math.Abs(y[r]))
		}
		return 0
	}
	l1 := 0.0
	for q := p.colPtr[k]; q < p.colPtr[k+1]; q++ {
		r := p.rowIdx[q]
		if uint(r) < uint(m) {
			l1 += math.Abs(y[r] * p.colVal[q])
		}
	}
	if len(s.extraRows) > 0 {
		s.ensureExtraCSC()
		for q := s.extraColPtr[k]; q < s.extraColPtr[k+1]; q++ {
			r := s.extraRowIdx[q]
			if uint(r) < uint(m) {
				l1 += math.Abs(y[r] * s.extraColVal[q])
			}
		}
	}
	return 128.0 * unitRoundoff64 * l1
}

func (s *LPSolver) hasInfiniteStructuralBound() bool {
	n := s.mat.numVars
	status := s.ws.status[:n]
	lb := s.ws.lb[:n]
	ub := s.ws.ub[:n]
	for j := range n {
		if status[j] != statusFixed && (math.IsInf(lb[j], -1) || math.IsInf(ub[j], 1)) {
			return true
		}
	}
	return false
}

// slackCanMoveUnbounded reports whether row r's slack variable s_r = b_r - a_r^T x
// can move without bound toward +Inf (toPosInf == true) or -Inf (toPosInf == false)
// under the current non-fixed structural variable bounds.
func (s *LPSolver) slackCanMoveUnbounded(r int, toPosInf bool) bool {
	p := s.mat
	ws := s.ws
	n := p.numVars
	baseM := p.numConstraints
	status := ws.status[:n]
	lb := ws.lb[:n]
	ub := ws.ub[:n]
	var cols []int
	var vals []float64
	if r < baseM {
		st, en := p.rowPtr[r], p.rowPtr[r+1]
		cols = p.colIdx[st:en]
		vals = p.rowVal[st:en]
	} else {
		e := r - baseM
		if uint(e) >= uint(len(s.extraRows)) {
			return false
		}
		dr := s.extraRows[e]
		cols = dr.ColIdx
		vals = dr.Val
	}
	if toPosInf {
		for k, c := range cols {
			a := vals[k]
			if a == 0 || status[c] == statusFixed {
				continue
			}
			if (a > 0 && math.IsInf(lb[c], -1)) || (a < 0 && math.IsInf(ub[c], 1)) {
				return true
			}
		}
		return false
	}
	for k, c := range cols {
		a := vals[k]
		if a == 0 || status[c] == statusFixed {
			continue
		}
		if (a > 0 && math.IsInf(ub[c], 1)) || (a < 0 && math.IsInf(lb[c], -1)) {
			return true
		}
	}
	return false
}

func (s *LPSolver) stabilizeNonBasicBounds() bool {
	ws := s.ws
	n := s.mat.numVars
	tot := ws.totVar
	status := ws.status[:tot]
	lbSlice := ws.lb[:tot]
	ubSlice := ws.ub[:tot]
	djSlice := ws.dj[:tot]
	xSlice := ws.x[:tot]
	costSlice := ws.workCost[:tot]
	dTol := s.effDualTol
	dualFeas := true
	hasInfStruct := s.hasInfiniteStructuralBound()
	needRefinedCheck := false

	for k, st := range status {
		if st == statusBasic {
			continue
		}
		lb, ub, dj := lbSlice[k], ubSlice[k], djSlice[k]
		if math.IsNaN(dj) {
			dualFeas = false
			continue
		}
		if st == statusFixed {
			xSlice[k] = lb
			continue
		}
		hasLB := !math.IsInf(lb, -1)
		hasUB := !math.IsInf(ub, 1)

		if hasLB && hasUB {
			span := ub - lb
			if dj < -dTol || (dj < -1e-14 && (-dj)*span > primalTol && -dj > s.colDualNoiseTol(k, costSlice)) {
				status[k] = statusAtUpper
				xSlice[k] = ub
			} else if dj > dTol || (dj > 1e-14 && dj*span > primalTol && dj > s.colDualNoiseTol(k, costSlice)) {
				status[k] = statusAtLower
				xSlice[k] = lb
			} else {
				if st != statusAtUpper {
					status[k] = statusAtLower
					xSlice[k] = lb
				} else {
					xSlice[k] = ub
				}
			}
			continue
		}
		xSlice[k] = nonBasicValue(st, lb, ub)
		switch st {
		case statusAtLower:
			if dj < -dTol {
				dualFeas = false
			} else if k >= n && dj < 0 {
				if span, spOK := s.workingRowSpan(k - n); spOK && (-dj)*span > primalTol {
					dualFeas = false
				}
			}
			if dualFeas && !needRefinedCheck && hasInfStruct {
				if dj < 0 {
					if k < n || s.slackCanMoveUnbounded(k-n, true) {
						needRefinedCheck = true
					}
				} else if cNoise := s.colDualNoiseTol(k, costSlice); cNoise > 0 && dj <= cNoise {
					if k < n || s.slackCanMoveUnbounded(k-n, true) {
						needRefinedCheck = true
					}
				}
			}
		case statusAtUpper:
			if dj > dTol {
				dualFeas = false
			} else if k >= n && dj > 0 {
				if span, spOK := s.workingRowSpan(k - n); spOK && dj*span > primalTol {
					dualFeas = false
				}
			}
			if dualFeas && !needRefinedCheck && hasInfStruct {
				if dj > 0 {
					if k < n || s.slackCanMoveUnbounded(k-n, false) {
						needRefinedCheck = true
					}
				} else if cNoise := s.colDualNoiseTol(k, costSlice); cNoise > 0 && -dj <= cNoise {
					if k < n || s.slackCanMoveUnbounded(k-n, false) {
						needRefinedCheck = true
					}
				}
			}
		case statusSuperBasic:
			if dj > dTol || dj < -dTol {
				dualFeas = false
			} else if !needRefinedCheck && hasInfStruct {
				if dj != 0 || s.colDualNoiseTol(k, costSlice) > 0 {
					needRefinedCheck = true
				}
			}
		}
	}
	if dualFeas && needRefinedCheck && s.hasImprovingUnboundedColumn(costSlice) {
		return false
	}
	return dualFeas
}

func (s *LPSolver) isDualFeasible() bool {
	ws := s.ws
	n := s.mat.numVars
	tot := ws.totVar
	status := ws.status[:tot]
	djSlice := ws.dj[:tot]
	lbSlice := ws.lb[:tot]
	ubSlice := ws.ub[:tot]
	costSlice := ws.cost[:tot]
	vTol := s.effDualTol
	hasInfStruct := s.hasInfiniteStructuralBound()
	needRefinedCheck := false
	for k, st := range status {
		dj := djSlice[k]
		if math.IsNaN(dj) {
			return false
		}
		switch st {
		case statusAtLower:
			if dj < -vTol {
				return false
			}
			if math.IsInf(ubSlice[k], 1) {
				if k >= n && dj < 0 {
					if span, spOK := s.workingRowSpan(k - n); spOK && (-dj)*span > primalTol {
						return false
					}
				}
				if !needRefinedCheck && hasInfStruct {
					if dj < 0 {
						if k < n || s.slackCanMoveUnbounded(k-n, true) {
							needRefinedCheck = true
						}
					} else if cNoise := s.colDualNoiseTol(k, costSlice); cNoise > 0 && dj <= cNoise {
						if k < n || s.slackCanMoveUnbounded(k-n, true) {
							needRefinedCheck = true
						}
					}
				}
			} else if dj < -1e-14 && (-dj)*(ubSlice[k]-lbSlice[k]) > primalTol && -dj > s.colDualNoiseTol(k, costSlice) {
				return false
			}
		case statusAtUpper:
			if dj > vTol {
				return false
			}
			if math.IsInf(lbSlice[k], -1) {
				if k >= n && dj > 0 {
					if span, spOK := s.workingRowSpan(k - n); spOK && dj*span > primalTol {
						return false
					}
				}
				if !needRefinedCheck && hasInfStruct {
					if dj > 0 {
						if k < n || s.slackCanMoveUnbounded(k-n, false) {
							needRefinedCheck = true
						}
					} else if cNoise := s.colDualNoiseTol(k, costSlice); cNoise > 0 && -dj <= cNoise {
						if k < n || s.slackCanMoveUnbounded(k-n, false) {
							needRefinedCheck = true
						}
					}
				}
			} else if dj > 1e-14 && dj*(ubSlice[k]-lbSlice[k]) > primalTol && dj > s.colDualNoiseTol(k, costSlice) {
				return false
			}
		case statusSuperBasic:
			if dj > vTol || dj < -vTol {
				return false
			}
			if !needRefinedCheck && hasInfStruct && (dj != 0 || s.colDualNoiseTol(k, costSlice) > 0) {
				needRefinedCheck = true
			}
		}
	}
	if needRefinedCheck && s.hasImprovingUnboundedColumn(costSlice) {
		return false
	}
	return true
}

// recomputeWorkingRowResidualWide isolates wideDotAcc stack allocation off the fast-path frame.
//
//go:noinline
func recomputeWorkingRowResidualWide(
	cols []int,
	vals []float64,
	status []varBasisStatus,
	basicPos []int,
	xSlice, xbCand []float64,
	rhs, slackTerm float64,
	hasSlackTerm, includeBasic bool,
	n int,
	origVal float64,
) float64 {
	var w wideDotAcc
	w.addVal(rhs)
	if hasSlackTerm {
		w.addVal(slackTerm)
	}
	vals = vals[:len(cols)]
	for k, col := range cols {
		if uint(col) >= uint(n) {
			continue
		}
		if status[col] == statusBasic {
			if !includeBasic {
				continue
			}
			bSlot := basicPos[col]
			if uint(bSlot) < uint(len(xbCand)) {
				w.addProd(-vals[k], xbCand[bSlot])
			}
		} else {
			w.addProd(-vals[k], xSlice[col])
		}
	}
	if w.nonFin {
		return origVal
	}
	res := w.finish(origVal)
	if math.IsNaN(res) || math.IsInf(res, 0) {
		return origVal
	}
	return res
}

func (s *LPSolver) recomputeWorkingRowResidual(row int, includeBasic bool, xbCand []float64, origVal float64) float64 {
	p := s.mat
	ws := s.ws
	n := p.numVars
	baseM := p.numConstraints
	tot := ws.totVar
	status := ws.status[:tot]
	xSlice := ws.x[:tot]
	basicPos := ws.basicRow[:tot]

	rhs := s.rowRHS(row)
	slackVar := n + row
	var slackTerm float64
	hasSlackTerm := false
	if uint(slackVar) < uint(tot) {
		if status[slackVar] == statusBasic {
			if includeBasic {
				bSlot := basicPos[slackVar]
				if uint(bSlot) < uint(len(xbCand)) {
					slackTerm = -xbCand[bSlot]
					hasSlackTerm = true
				}
			}
		} else {
			slackTerm = -xSlice[slackVar]
			hasSlackTerm = true
		}
	}

	var cols []int
	var vals []float64
	if row < baseM {
		st, en := p.rowPtr[row], p.rowPtr[row+1]
		cols = p.colIdx[st:en]
		vals = p.rowVal[st:en]
	} else {
		dr := s.extraRows[row-baseM]
		cols = dr.ColIdx
		vals = dr.Val[:len(cols)]
	}
	vals = vals[:len(cols)]
	xN := xSlice[:n]
	basicPosN := basicPos[:n]

	// Evaluate in double-double first and escalate to wideDotAcc only on overflow, underflow, or deep cancellation.
	var acc dot2Acc
	acc.addVal(rhs)
	if hasSlackTerm {
		acc.addVal(slackTerm)
	}
	for k, col := range cols {
		if uint(col) >= uint(n) {
			continue
		}
		if bSlot := basicPosN[col]; bSlot >= 0 {
			if !includeBasic {
				continue
			}
			if bSlot < len(xbCand) {
				if xVal := xbCand[bSlot]; xVal != 0 {
					acc.addProd(-vals[k], xVal)
				}
			}
		} else if xVal := xN[col]; xVal != 0 {
			acc.addProd(-vals[k], xVal)
		}
	}
	if val, eb, ok := acc.result(); ok && (eb <= 0x1p-48*math.Abs(val) ||
		(includeBasic && (eb <= 0x1p-20*math.Abs(val) || eb <= 0x1p-88*acc.absL1))) {
		return val
	}

	return recomputeWorkingRowResidualWide(
		cols, vals, status[:n], basicPosN, xN, xbCand,
		rhs, slackTerm, hasSlackTerm, includeBasic, n, origVal,
	)
}

func (s *LPSolver) computePrimalValues() {
	p := s.mat
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	tot := ws.totVar
	status := ws.status[:tot]
	xSlice := ws.x[:tot]
	xbSlice := ws.xb[:m]
	basis := ws.basis[:m]

	rowMax := ensureBuf(&ws.rowMaxTerm, m, false)
	for i := range m {
		xb := s.rowRHS(i)
		rm := math.Abs(xb)
		slackVar := n + i
		if status[slackVar] != statusBasic {
			xs := xSlice[slackVar]
			if axs := math.Abs(xs); !(axs <= rm) {
				rm = axs
			}
			xb -= xs
		}
		rowMax[i] = rm
		xbSlice[i] = xb
	}

	baseM := p.numConstraints
	colPtr := p.colPtr[:n+1]
	rowIdx := p.rowIdx
	colVal := p.colVal[:len(rowIdx)]
	for j := range n {
		if status[j] == statusBasic {
			continue
		}
		xj := xSlice[j]
		if xj == 0 {
			continue
		}
		start, end := colPtr[j], colPtr[j+1]
		rows := rowIdx[start:end]
		vals := colVal[start:end]
		for k, r := range rows {
			if uint(r) < uint(m) {
				prod := vals[k] * xj
				if ap := math.Abs(prod); !(ap <= rowMax[r]) {
					rowMax[r] = ap
				}
				xbSlice[r] -= prod
			}
		}
	}
	for r, dr := range s.extraRows {
		sum := 0.0
		row := baseM + r
		rm := rowMax[row]
		cols := dr.ColIdx
		vals := dr.Val[:len(cols)]
		for k, c := range cols {
			if uint(c) < uint(tot) && status[c] != statusBasic {
				prod := vals[k] * xSlice[c]
				if ap := math.Abs(prod); !(ap <= rm) {
					rm = ap
				}
				sum += prod
			}
		}
		rowMax[row] = rm
		xbSlice[row] -= sum
	}
	for i := range m {
		rm := rowMax[i]
		if rm == 0 {
			continue
		}
		if !(math.Abs(xbSlice[i]) >= rm*0x1p-30) || math.IsInf(xbSlice[i], 0) || math.IsInf(rm, 0) {
			xbSlice[i] = s.recomputeWorkingRowResidual(i, false, nil, xbSlice[i])
		}
	}

	ws.lu.FTRANExact(ws.xb)
	for i, bVar := range basis {
		if uint(bVar) < uint(tot) {
			xSlice[bVar] = xbSlice[i]
		}
	}
}

func (s *LPSolver) evalExactTableauFromRho() bool {
	p := s.mat
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	baseM := p.numConstraints
	tot := ws.totVar
	rho := ws.rho[:m]
	tabRow := ws.tabRow[:tot]
	tabErr := ws.tabRowErr[:tot]

	colAcc := ws.ensureDotAcc(n)
	for _, k := range ws.tabRowIdx {
		if uint(k) < uint(tot) {
			tabRow[k] = 0
			tabErr[k] = 0
		}
	}
	tabIdx := ws.tabRowIdx[:0]
	for i := range m {
		yi := rho[i]
		if yi == 0 {
			continue
		}
		if math.IsNaN(yi) || math.IsInf(yi, 0) {
			clear(tabRow)
			clear(tabErr)
			ws.tabRowIdx = tabIdx[:0]
			return false
		}
		if i < baseM {
			for q := p.rowPtr[i]; q < p.rowPtr[i+1]; q++ {
				colAcc[p.colIdx[q]].addProd(yi, p.rowVal[q])
			}
		} else {
			dr := s.extraRows[i-baseM]
			for k, col := range dr.ColIdx {
				colAcc[col].addProd(yi, dr.Val[k])
			}
		}
		slack := n + i
		tabRow[slack] = yi
		tabErr[slack] = 0
		tabIdx = append(tabIdx, slack)
	}
	for j := range n {
		v, eb, ok := colAcc[j].result()
		if !ok {
			clear(tabRow)
			clear(tabErr)
			ws.tabRowIdx = tabIdx[:0]
			return false
		}
		tabRow[j] = v
		tabErr[j] = eb
	}
	ws.tabRowIdx = tabIdx
	return true
}

// computeExactTableauRow evaluates row r of B^{-1} [A I] using BTRANExact without intermediate
// drop tolerances, verifies that the basis identity residual satisfies ||rho^T B - e_r|| <= 1e-11,
// and recomputes and cross-checks the basic variable value from rho before GMI cut generation.
func (s *LPSolver) computeExactTableauRow(r int) (float64, bool) {
	p := s.mat
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	if uint(r) >= uint(m) || !s.luValid || !ws.lu.valid {
		return 0, false
	}
	tot := ws.totVar
	rho := ws.rho[:m]
	tabRow := ws.tabRow[:tot]
	tabErr := ws.tabRowErr[:tot]
	tabMark := ws.tabRowMark[:tot]
	basis := ws.basis[:m]
	numChunks := (n + 63) >> 6
	chunkMark := ws.tabRowChunkMark[:numChunks]

	clear(rho)
	ws.rhoIdx = ws.rhoIdx[:0]
	ws.rhoSparse = false
	for _, k := range ws.tabRowIdx {
		if uint(k) < uint(tot) {
			tabMark[k] = false
		}
	}
	ws.tabRowIdx = ws.tabRowIdx[:0]
	clear(tabRow)
	clear(tabErr)
	clear(chunkMark)
	ws.tabRowChunks = ws.tabRowChunks[:0]
	ws.tabRowSparse = false

	rho[r] = 1.0
	ws.lu.BTRANExact(ws.rho)

	if !s.evalExactTableauFromRho() {
		return 0, false
	}

	needRefine := false
	for q, bCol := range basis {
		want := 0.0
		if q == r {
			want = 1.0
		}
		if math.Abs(tabRow[bCol]-want) > 1e-13 {
			needRefine = true
			break
		}
	}
	if needRefine {
		corr := ensureBuf(&ws.refineBuf1, m, false)
		for q, bCol := range basis {
			want := 0.0
			if q == r {
				want = 1.0
			}
			corr[q] = want - tabRow[bCol]
		}
		ws.lu.BTRANExact(corr)
		for i := range m {
			rho[i] += corr[i]
		}
		if !s.evalExactTableauFromRho() {
			return 0, false
		}
	}

	for q, bCol := range basis {
		want := 0.0
		if q == r {
			want = 1.0
		}
		err := math.Abs(tabRow[bCol]-want) + tabErr[bCol]
		if math.IsNaN(err) || err > 1e-11 || err*max(1.0, math.Abs(ws.xb[q])) > 1e-10 {
			clear(tabRow)
			clear(tabErr)
			ws.tabRowIdx = ws.tabRowIdx[:0]
			return 0, false
		}
		tabRow[bCol] = want
		tabErr[bCol] = 0
	}

	var rhsW wideDotAcc
	for i := range m {
		if rho[i] != 0 {
			rhsW.addProd(rho[i], s.rowRHS(i))
		}
	}
	for k := range tot {
		if ws.status[k] != statusBasic && tabRow[k] != 0 && ws.x[k] != 0 {
			rhsW.addProd(-tabRow[k], ws.x[k])
		}
	}
	exactWorkXB := rhsW.finish(math.NaN())
	if math.IsNaN(exactWorkXB) || math.IsInf(exactWorkXB, 0) ||
		math.Abs(exactWorkXB-ws.xb[r]) > max(1e-7, 1e-9*max(1.0, math.Abs(exactWorkXB))) {
		clear(tabRow)
		clear(tabErr)
		ws.tabRowIdx = ws.tabRowIdx[:0]
		return 0, false
	}

	exactOrigXB := exactWorkXB
	if s.scaled && exactWorkXB != 0 {
		if bVar := basis[r]; bVar < len(s.colScale) {
			exactOrigXB = exactWorkXB * s.colScale[bVar]
		} else {
			exactOrigXB = exactWorkXB / s.rowScaleOf(bVar-len(s.colScale))
		}
	}

	chunks := ws.tabRowChunks[:0]
	for ch := range numChunks {
		chunkMark[ch] = true
		chunks = append(chunks, ch)
	}
	ws.tabRowChunks = chunks
	return exactOrigXB, true
}

// ComputeTableauRow evaluates row r of B^{-1} [A I] into WS.Rho and WS.TabRow, tracking either sparse nonbasic support or 64-column chunks.
func (s *LPSolver) ComputeTableauRow(r int) {
	p := s.mat
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	tot := ws.totVar
	rho := ws.rho[:m]
	tabRow := ws.tabRow[:tot]
	tabMark := ws.tabRowMark[:tot]
	status := ws.status[:tot]
	basis := ws.basis[:m]
	numChunks := (n + 63) >> 6
	chunkMark := ws.tabRowChunkMark[:numChunks]

	if cap(ws.tabRowChunks) < numChunks {
		ws.tabRowChunks = make([]int, 0, numChunks)
	}
	chunksBuf := ws.tabRowChunks[:numChunks]
	if cap(ws.tabRowIdx) < tot {
		ws.tabRowIdx = make([]int, 0, tot)
	}
	tabIdxBuf := ws.tabRowIdx[:tot]

	if ws.rhoSparse {
		for _, i := range ws.rhoIdx {
			if uint(i) < uint(m) {
				rho[i] = 0
			}
		}
		ws.rhoIdx = ws.rhoIdx[:0]
	} else {
		clear(rho)
	}
	if uint(r) < uint(m) {
		rho[r] = 1.0
	}
	var unitHint [1]int
	unitHint[0] = r
	ws.rhoIdx = ws.lu.BTRANSparseHint(ws.rho, unitHint[:], ws.rhoIdx)
	ws.rhoSparse = true

	if ws.tabRowSparse {
		for _, k := range ws.tabRowIdx {
			if uint(k) < uint(tot) {
				tabRow[k] = 0
				tabMark[k] = false
			}
		}
		ws.tabRowIdx = ws.tabRowIdx[:0]
	} else {
		for _, ch := range ws.tabRowChunks {
			if uint(ch) < uint(numChunks) {
				chunkMark[ch] = false
				start := ch << 6
				end := min(start+64, n)
				clear(tabRow[start:end])
			}
		}
		ws.tabRowChunks = ws.tabRowChunks[:0]
		for _, k := range ws.tabRowIdx {
			if uint(k) < uint(tot) {
				tabRow[k] = 0
			}
		}
		ws.tabRowIdx = ws.tabRowIdx[:0]
	}
	baseM := p.numConstraints
	rowPtr := p.rowPtr[:baseM+1]
	pColIdx := p.colIdx
	pRowVal := p.rowVal[:len(pColIdx)]
	totalNNZ := 0
	for _, i := range ws.rhoIdx {
		if uint(i) >= uint(m) {
			continue
		}
		if i < baseM {
			totalNNZ += rowPtr[i+1] - rowPtr[i]
		} else {
			totalNNZ += len(s.extraRows[i-baseM].ColIdx)
		}
	}

	if n > 0 && n <= DenseThreshold && len(p.denseRows) > 0 && len(p.denseRows) == baseM*p.rowStride && totalNNZ >= min(64, n>>1) {
		ws.tabRowSparse = false
		for ch := range numChunks {
			chunkMark[ch] = true
			chunksBuf[ch] = ch
		}
		ws.tabRowChunks = chunksBuf[:numChunks]
		stride := p.rowStride
		tabStruct := tabRow[:n]
		sparseRowCap := n >> 2
		if simd.UsingHardwareSIMDWith(s.DisableSIMD) && n >= 32 {
			sparseRowCap = max(8, n>>4)
		}
		nTabIdx := 0
		for _, i := range ws.rhoIdx {
			if uint(i) >= uint(m) {
				continue
			}
			yi := rho[i]
			if i < baseM {
				start, end := rowPtr[i], rowPtr[i+1]
				if end-start <= sparseRowCap {
					if start >= 0 && end <= len(pColIdx) {
						cols := pColIdx[start:end]
						vals := pRowVal[start:end]
						vals = vals[:len(cols)]
						for k, col := range cols {
							if uint(col) < uint(n) {
								tabStruct[col] += float64(yi * vals[k])
							}
						}
					}
				} else {
					s.axpy64(tabStruct, p.denseRows[i*stride:][:n], yi)
				}
			} else {
				dr := s.extraRows[i-baseM]
				cols := dr.ColIdx
				vals := dr.Val[:len(cols)]
				for k, col := range cols {
					if uint(col) < uint(n) {
						tabStruct[col] += float64(yi * vals[k])
					}
				}
			}
			slack := n + i
			if uint(slack) < uint(tot) && status[slack] != statusBasic {
				tabRow[slack] = yi
				if uint(nTabIdx) < uint(len(tabIdxBuf)) {
					tabIdxBuf[nTabIdx] = slack
					nTabIdx++
				}
			}
		}
		for _, bVar := range basis {
			if uint(bVar) < uint(n) {
				tabStruct[bVar] = 0
			}
		}
		br := basis[r]
		if uint(br) < uint(tot) {
			tabRow[br] = 1.0
		}
		if br >= n && uint(nTabIdx) < uint(len(tabIdxBuf)) {
			tabIdxBuf[nTabIdx] = br
			nTabIdx++
		}
		ws.tabRowIdx = tabIdxBuf[:nTabIdx]
		return
	}

	if totalNNZ >= 64 {
		ws.tabRowSparse = false
		tabStruct := tabRow[:n]
		nChunks := 0
		nTabIdx := 0
		for _, i := range ws.rhoIdx {
			if uint(i) >= uint(m) {
				continue
			}
			yi := rho[i]
			var cols []int
			var vals []float64
			if i < baseM {
				start, end := rowPtr[i], rowPtr[i+1]
				if start >= 0 && end <= len(pColIdx) {
					cols = pColIdx[start:end]
					vals = pRowVal[start:end]
				}
			} else {
				dr := s.extraRows[i-baseM]
				cols = dr.ColIdx
				vals = dr.Val
			}
			cnt := len(cols)
			vals = vals[:cnt]
			prefix := 0
			if cnt >= 32 {
				c0 := cols[0]
				if cols[cnt-1]-c0 == cnt-1 {
					prefix = cnt
				} else if cols[31]-c0 == 31 {
					lo, hi := 32, cnt-1
					for lo < hi {
						mid := int(uint(lo+hi+1) >> 1)
						if cols[mid-1]-c0 == mid-1 {
							lo = mid
						} else {
							hi = mid - 1
						}
					}
					prefix = lo
				}
				if prefix > 0 {
					s.axpy64(tabStruct[c0:][:prefix], vals[:prefix], yi)
					for ch := c0 >> 6; ch <= (c0+prefix-1)>>6; ch++ {
						if uint(ch) < uint(numChunks) && !chunkMark[ch] {
							chunkMark[ch] = true
							if uint(nChunks) < uint(len(chunksBuf)) {
								chunksBuf[nChunks] = ch
								nChunks++
							}
						}
					}
				}
			}
			if prefix < cnt {
				remCols := cols[prefix:]
				remVals := vals[prefix:]
				remVals = remVals[:len(remCols)]
				for k, col := range remCols {
					if uint(col) < uint(n) {
						tabStruct[col] += float64(yi * remVals[k])
						if ch := col >> 6; uint(ch) < uint(numChunks) && !chunkMark[ch] {
							chunkMark[ch] = true
							if uint(nChunks) < uint(len(chunksBuf)) {
								chunksBuf[nChunks] = ch
								nChunks++
							}
						}
					}
				}
			}
			slack := n + i
			if uint(slack) < uint(tot) && status[slack] != statusBasic {
				tabRow[slack] = yi
				if uint(nTabIdx) < uint(len(tabIdxBuf)) {
					tabIdxBuf[nTabIdx] = slack
					nTabIdx++
				}
			}
		}
		for _, bVar := range basis {
			if uint(bVar) < uint(n) && chunkMark[bVar>>6] {
				tabStruct[bVar] = 0
			}
		}
		br := basis[r]
		if uint(br) < uint(tot) {
			tabRow[br] = 1.0
		}
		if br < n {
			if ch := br >> 6; uint(ch) < uint(numChunks) && !chunkMark[ch] {
				chunkMark[ch] = true
				if uint(nChunks) < uint(len(chunksBuf)) {
					chunksBuf[nChunks] = ch
					nChunks++
				}
			}
		} else if uint(nTabIdx) < uint(len(tabIdxBuf)) {
			tabIdxBuf[nTabIdx] = br
			nTabIdx++
		}
		ws.tabRowChunks = chunksBuf[:nChunks]
		ws.tabRowIdx = tabIdxBuf[:nTabIdx]
	} else {
		ws.tabRowSparse = true
		nTabIdx := 0
		for _, i := range ws.rhoIdx {
			if uint(i) >= uint(m) {
				continue
			}
			yi := rho[i]
			var cols []int
			var vals []float64
			if i < baseM {
				start, end := rowPtr[i], rowPtr[i+1]
				if start >= 0 && end <= len(pColIdx) {
					cols = pColIdx[start:end]
					vals = pRowVal[start:end]
				}
			} else {
				dr := s.extraRows[i-baseM]
				cols = dr.ColIdx
				vals = dr.Val
			}
			vals = vals[:len(cols)]
			for k, col := range cols {
				if uint(col) >= uint(tot) || status[col] == statusBasic {
					continue
				}
				if !tabMark[col] {
					tabMark[col] = true
					if uint(nTabIdx) < uint(len(tabIdxBuf)) {
						tabIdxBuf[nTabIdx] = col
						nTabIdx++
					}
				}
				tabRow[col] += float64(yi * vals[k])
			}
			slack := n + i
			if uint(slack) < uint(tot) && status[slack] != statusBasic {
				if !tabMark[slack] {
					tabMark[slack] = true
					if uint(nTabIdx) < uint(len(tabIdxBuf)) {
						tabIdxBuf[nTabIdx] = slack
						nTabIdx++
					}
				}
				tabRow[slack] = yi
			}
		}
		br := basis[r]
		if uint(br) < uint(tot) {
			if !tabMark[br] {
				tabMark[br] = true
				if uint(nTabIdx) < uint(len(tabIdxBuf)) {
					tabIdxBuf[nTabIdx] = br
					nTabIdx++
				}
			}
			tabRow[br] = 1.0
		}
		ws.tabRowIdx = tabIdxBuf[:nTabIdx]
	}
}

func bfrtCandLess(a, b bfrtCand) bool {
	if a.ratio != b.ratio {
		return a.ratio < b.ratio
	}
	if a.absA != b.absA {
		return a.absA > b.absA
	}
	return a.col < b.col
}

func sortBFRTCands(a []bfrtCand) {
	for len(a) > 16 {
		mid := len(a) >> 1
		last := len(a) - 1
		if bfrtCandLess(a[mid], a[0]) {
			a[0], a[mid] = a[mid], a[0]
		}
		if bfrtCandLess(a[last], a[mid]) {
			a[mid], a[last] = a[last], a[mid]
			if bfrtCandLess(a[mid], a[0]) {
				a[0], a[mid] = a[mid], a[0]
			}
		}
		pivot := a[mid]
		i, j := 0, last
		for i <= j {
			for bfrtCandLess(a[i], pivot) {
				i++
			}
			for bfrtCandLess(pivot, a[j]) {
				j--
			}
			if i <= j {
				a[i], a[j] = a[j], a[i]
				i++
				j--
			}
		}
		if j < len(a)-i {
			if j > 0 {
				sortBFRTCands(a[:j+1])
			}
			a = a[i:]
		} else {
			if i < len(a)-1 {
				sortBFRTCands(a[i:])
			}
			a = a[:j+1]
		}
	}
	for i := 1; i < len(a); i++ {
		cur := a[i]
		k := i
		for k > 0 && bfrtCandLess(cur, a[k-1]) {
			a[k] = a[k-1]
			k--
		}
		a[k] = cur
	}
}

// evalDualRatioCand classifies tableau entry tab on a leaving row; ok reports whether column k blocks dual movement.
func evalDualRatioCand(tab, leaveDir float64, st varBasisStatus, djk float64) (absA, d float64, superBasic, ok bool) {
	alphaBar := -leaveDir * tab
	switch st {
	case statusAtLower:
		if alphaBar > pivotTol {
			return alphaBar, djk, false, true
		}
	case statusAtUpper:
		if -alphaBar > pivotTol {
			return -alphaBar, -djk, false, true
		}
	case statusSuperBasic:
		if alphaBar < 0 {
			alphaBar = -alphaBar
		}
		return alphaBar, 0, true, true
	}
	return 0, 0, false, false
}

// selectDualBFRT executes the Bound-Flipping Ratio Test over boxed nonbasic columns outside equality rows.
func (s *LPSolver) selectDualBFRT(primalInfeas, leaveDir float64) int {
	ws := s.ws
	cands := ws.bfrtCands
	if len(cands) == 0 {
		return -1
	}
	minIdx := 0
	for i := 1; i < len(cands); i++ {
		if bfrtCandLess(cands[i], cands[minIdx]) {
			minIdx = i
		}
	}
	c0 := cands[minIdx]
	if c0.ratio <= primalTol || c0.absA < minStaysFeasPivot {
		return -1
	}
	k0 := c0.col
	if (k0 < len(s.colHasEq) && s.colHasEq[k0]) || ws.status[k0] == statusSuperBasic || math.IsInf(ws.lb[k0], -1) || math.IsInf(ws.ub[k0], 1) {
		return -1
	}
	maxFlip0 := c0.absA * (ws.ub[k0] - ws.lb[k0])
	if maxFlip0 <= 0 || primalInfeas-maxFlip0 <= primalTol {
		return -1
	}

	n := s.prob.numVars
	tot := ws.totVar
	tabRow := ws.tabRow[:tot]
	status := ws.status[:tot]
	dj := ws.dj[:tot]
	cands = cands[:0]
	if !ws.tabRowSparse {
		for _, ch := range ws.tabRowChunks {
			start := ch << tabRowChunkBits
			end := min(start+tabRowChunkSize, n)
			for k := start; k < end; k++ {
				if tab := tabRow[k]; tab > pivotTol || tab < -pivotTol {
					if absA, d, super, ok := evalDualRatioCand(tab, leaveDir, status[k], dj[k]); ok {
						ratio := 0.0
						if !super && d > 0 {
							ratio = d / absA
						}
						cands = append(cands, bfrtCand{col: k, ratio: ratio, absA: absA})
					}
				}
			}
		}
	}
	for _, k := range ws.tabRowIdx {
		if uint(k) < uint(tot) {
			if tab := tabRow[k]; tab > pivotTol || tab < -pivotTol {
				if absA, d, super, ok := evalDualRatioCand(tab, leaveDir, status[k], dj[k]); ok {
					ratio := 0.0
					if !super && d > 0 {
						ratio = d / absA
					}
					cands = append(cands, bfrtCand{col: k, ratio: ratio, absA: absA})
				}
			}
		}
	}
	ws.bfrtCands = cands
	if len(cands) <= 1 {
		return -1
	}

	lbSlice := ws.lb[:tot]
	ubSlice := ws.ub[:tot]
	colHasEq := s.colHasEq
	for i := range cands {
		k := cands[i].col
		absA := cands[i].absA
		maxFlip := math.Inf(1)
		inEq := uint(k) < uint(len(colHasEq)) && colHasEq[k]
		if !inEq && absA >= minBFRTFlipPivot && uint(k) < uint(tot) && status[k] != statusSuperBasic {
			lbk, ubk := lbSlice[k], ubSlice[k]
			if !math.IsInf(lbk, -1) && !math.IsInf(ubk, 1) {
				maxFlip = absA * (ubk - lbk)
			}
		}
		cands[i].maxFlip = maxFlip
	}

	sortBFRTCands(cands)

	remInfeas := primalInfeas
	stopIdx := 0
	for stopIdx < len(cands)-1 && len(ws.flipCols) < maxBFRTFlips {
		c := cands[stopIdx]
		if math.IsInf(c.maxFlip, 1) || c.maxFlip <= 0 || c.absA < minStaysFeasPivot || remInfeas-c.maxFlip <= primalTol {
			break
		}
		ws.flipCols = append(ws.flipCols, c.col)
		remInfeas -= c.maxFlip
		stopIdx++
	}
	if len(ws.flipCols) == 0 {
		return -1
	}

	thetaLim := math.Inf(1)
	for i := stopIdx; i < len(cands); i++ {
		hr := cands[i].ratio + harrisTol/cands[i].absA
		if hr < thetaLim {
			thetaLim = hr
		}
	}

	enterVar := -1
	enterRatio := 0.0
	bestAbs := 0.0
	bestStaysFeas := false
	for i := stopIdx; i < len(cands); i++ {
		c := cands[i]
		if c.ratio > thetaLim+minScaledPrimalTol {
			break
		}
		staysFeas := c.absA >= minStaysFeasPivot && remInfeas <= c.maxFlip+primalTol
		if staysFeas && !bestStaysFeas {
			bestStaysFeas = true
			bestAbs = c.absA
			enterVar = c.col
			enterRatio = c.ratio
		} else if staysFeas == bestStaysFeas && (c.absA > bestAbs || (c.absA == bestAbs && c.col < enterVar)) {
			bestAbs = c.absA
			enterVar = c.col
			enterRatio = c.ratio
		}
	}
	if enterVar == -1 || bestAbs < minStaysFeasPivot {
		ws.flipCols = ws.flipCols[:0]
		return -1
	}
	// Only flip variables whose breakpoint is strictly before enterRatio so every
	// flipped variable moves strictly into the dual-feasible interior.
	keep := 0
	for i := 0; i < len(ws.flipCols); i++ {
		if cands[i].ratio < enterRatio-pivotTieRelTol {
			ws.flipCols[keep] = ws.flipCols[i]
			keep++
		}
	}
	ws.flipCols = ws.flipCols[:keep]
	if keep == 0 {
		return -1
	}
	return enterVar
}

func (s *LPSolver) recomputeRowBasicDeg() {
	p := s.prob
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	rowDeg := ws.rowBasicDeg[:m]
	clear(rowDeg)
	basis := ws.basis[:m]
	colPtr := p.colPtr[:n+1]
	rowIdx := p.rowIdx
	for _, bVar := range basis {
		if uint(bVar) < uint(n) {
			for _, r := range rowIdx[colPtr[bVar]:colPtr[bVar+1]] {
				rowDeg[r]++
			}
		}
	}
}

func (s *LPSolver) colBasisLoad(k int, dynamic bool) int {
	p := s.prob
	if uint(k) >= uint(p.numVars) {
		return 0
	}
	start, end := p.colPtr[k], p.colPtr[k+1]
	if !dynamic {
		return end - start
	}
	rowDeg := s.ws.rowBasicDeg
	load := 0
	for _, r := range p.rowIdx[start:end] {
		load += rowDeg[r]
	}
	return load
}

// applyDualBoundFlips flips all columns selected by selectDualBFRT to their opposite bounds and updates basic primals via a batched sparse FTRAN.
func (s *LPSolver) applyDualBoundFlips(leaveRow int, leaveDir float64) float64 {
	ws := s.ws
	m := s.TotalRows()
	tot := ws.totVar
	lb := ws.lb[:tot]
	ub := ws.ub[:tot]
	status := ws.status[:tot]
	xb := ws.xb[:m]
	basis := ws.basis[:m]

	if ws.tauSparse {
		for _, i := range ws.tauIdx {
			if uint(i) < uint(m) {
				ws.tau[i] = 0
			}
		}
		ws.tauIdx = ws.tauIdx[:0]
	} else {
		clear(ws.tau)
	}
	tauIdx := ws.tauIdx[:0]
	for _, fk := range ws.flipCols {
		lbf, ubf := lb[fk], ub[fk]
		var deltaX float64
		if status[fk] == statusAtLower {
			status[fk] = statusAtUpper
			ws.x[fk] = ubf
			deltaX = ubf - lbf
		} else {
			status[fk] = statusAtLower
			ws.x[fk] = lbf
			deltaX = lbf - ubf
		}
		tauIdx = s.addScaledColumn(fk, deltaX, ws.tau, tauIdx)
	}
	ws.tauIdx = ws.lu.FTRANSparseHint(ws.tau, tauIdx, tauIdx)
	for _, i := range ws.tauIdx {
		xb[i] -= ws.tau[i]
		ws.tau[i] = 0
		ws.x[basis[i]] = xb[i]
	}
	ws.tauIdx = ws.tauIdx[:0]
	ws.tauSparse = true
	bVar := basis[leaveRow]
	if leaveDir > 0 {
		return lb[bVar] - xb[leaveRow]
	}
	return xb[leaveRow] - ub[bVar]
}

// updateDualSteepestEdge updates row steepest-edge weights via the Forrest-Goldfarb recurrence over FColIdx.
func (s *LPSolver) updateDualSteepestEdge(leaveRow int, pivElem float64) {
	ws := s.ws
	m := s.TotalRows()
	dse := ws.dse[:m]
	invPiv := 1.0 / pivElem
	invPiv2 := invPiv * invPiv
	leaveWeight := dse[leaveRow]
	fCol := ws.fCol[:m]
	if len(ws.fColIdx) > 1 {
		tau := ws.tau[:m]
		if ws.tauSparse {
			for _, i := range ws.tauIdx {
				if uint(i) < uint(m) {
					tau[i] = 0
				}
			}
			ws.tauIdx = ws.tauIdx[:0]
		} else {
			clear(tau)
		}
		rho := ws.rho[:m]
		if ws.rhoSparse {
			ws.tauIdx = ws.lu.FTRANSparseFrom(tau, rho, ws.rhoIdx, ws.tauIdx)
		} else {
			ws.tauIdx = ws.lu.FTRANSparseFrom(tau, rho, nil, ws.tauIdx)
		}
		ws.tauSparse = true
		for _, i := range ws.fColIdx {
			if i != leaveRow && uint(i) < uint(m) {
				fi := fCol[i]
				if fi > minDSEColEntry || fi < -minDSEColEntry {
					ratio := fi * invPiv
					w := dse[i] - 2.0*ratio*tau[i] + ratio*ratio*leaveWeight
					if !(w >= minDSEWeight && w <= maxDSEWeight) {
						w = min(max(w, minDSEWeight), maxDSEWeight)
						if math.IsNaN(w) {
							w = 1.0
						}
					}
					dse[i] = w
				}
			}
		}
	}
	newLeaveWeight := leaveWeight * invPiv2
	if !(newLeaveWeight >= minDSEWeight && newLeaveWeight <= maxDSEWeight) {
		newLeaveWeight = min(max(newLeaveWeight, minDSEWeight), maxDSEWeight)
		if math.IsNaN(newLeaveWeight) {
			newLeaveWeight = 1.0
		}
	}
	dse[leaveRow] = newLeaveWeight
}

func dualBlockDir(alphaBar float64, st varBasisStatus) (absA, djSign float64, super, ok bool) {
	switch st {
	case statusAtLower:
		if alphaBar > pivotTol {
			return alphaBar, 1.0, false, true
		}
	case statusAtUpper:
		if alphaBar < -pivotTol {
			return -alphaBar, -1.0, false, true
		}
	case statusSuperBasic:
		return math.Abs(alphaBar), 0, true, true
	}
	return 0, 0, false, false
}

func dualSubTolCheck(tab, alphaBar float64, st varBasisStatus) (blocks, isNaN bool) {
	if math.IsNaN(tab) {
		return false, true
	}
	return (st == statusAtLower && alphaBar > 0) || (st == statusAtUpper && alphaBar < 0) || st == statusSuperBasic, false
}

// dualRatioPass1 runs Pass 1 of the Harris dual ratio test in registers without loading dj[k] on non-blocking columns.
func (s *LPSolver) dualRatioPass1(leaveDir float64, bland bool) (thetaMax, minRatio float64, subTol, hasNaN bool) {
	ws := s.ws
	n := s.prob.numVars
	tot := ws.totVar
	thetaMax = math.Inf(1)
	minRatio = math.Inf(1)
	if cap(ws.bfrtCands) < tot {
		ws.bfrtCands = make([]bfrtCand, 0, tot)
	}
	candsBuf := ws.bfrtCands[:tot]
	nCands := 0
	tabRow := ws.tabRow[:tot]
	status := ws.status[:tot]
	dj := ws.dj[:tot]
	effHarris := min(harrisTol, 0.01*s.effDualTol)

	if !ws.tabRowSparse {
		tabStruct := tabRow[:n]
		statusN := status[:n]
		djN := dj[:n]
		chunks := ws.tabRowChunks
		if len(chunks) >= minDualRatioSIMDChunks && simd.UsingHardwareSIMDWith(s.DisableSIMD) && math.Abs(leaveDir) == 1.0 {
			negLeaveDir := -leaveDir
			var candIdxBuf [128]int
			ci, elem := 0, 0
			for ci < len(chunks) {
				batchCap := len(candIdxBuf)
				if !bland {
					if math.IsInf(thetaMax, 1) {
						batchCap = 8
					} else if thetaMax > 1e-6 {
						batchCap = 24
					}
				}
				var cnt int
				cnt, ci, elem = simd.ScanDualRatioCand64With(
					tabStruct, djN, statusN, chunks, ci, elem,
					negLeaveDir, pivotTol, thetaMax+2*minScaledPrimalTol,
					bland, s.DisableSIMD, candIdxBuf[:batchCap],
				)
				for _, k := range candIdxBuf[:cnt] {
					if uint(k) >= uint(n) {
						continue
					}
					tab := tabStruct[k]
					if tab == 0 {
						continue
					}
					alphaBar := negLeaveDir * tab
					st := statusN[k]
					if tab > pivotTol || tab < -pivotTol {
						absA, djSign, super, ok := dualBlockDir(alphaBar, st)
						if !ok {
							continue
						}
						if super {
							thetaMax, minRatio = 0, 0
							if uint(nCands) < uint(len(candsBuf)) {
								candsBuf[nCands] = bfrtCand{col: k, ratio: 0, absA: absA}
								nCands++
							}
							continue
						}
						d := djSign * djN[k]
						if math.IsNaN(d) {
							ws.bfrtCands = candsBuf[:nCands]
							return 0, 0, false, true
						}
						if d <= 0 {
							if bland {
								minRatio = 0
							}
							if effHarris <= thetaMax*absA {
								if hr := effHarris * (1.0 / absA); hr < thetaMax {
									thetaMax = hr
								}
							}
							if uint(nCands) < uint(len(candsBuf)) {
								candsBuf[nCands] = bfrtCand{col: k, ratio: 0, absA: absA}
								nCands++
							}
							continue
						}
						if bland {
							if r0 := d / absA; r0 < minRatio {
								minRatio = r0
							}
						}
						if d <= (thetaMax+2*minScaledPrimalTol)*absA {
							invA := 1.0 / absA
							r0 := d * invA
							if hr := (d + effHarris) * invA; hr < thetaMax {
								thetaMax = hr
							}
							if uint(nCands) < uint(len(candsBuf)) {
								candsBuf[nCands] = bfrtCand{col: k, ratio: r0, absA: absA}
								nCands++
							}
						}
					} else {
						blk, nan := dualSubTolCheck(tab, alphaBar, st)
						if nan {
							ws.bfrtCands = candsBuf[:nCands]
							return 0, 0, false, true
						}
						subTol = subTol || blk
					}
				}
			}
		} else {
			for _, ch := range chunks {
				start := ch << tabRowChunkBits
				end := min(start+tabRowChunkSize, n)
				if start < 0 || start >= end {
					continue
				}
				tabChunk := tabStruct[start:end]
				stChunk := statusN[start:end]
				djChunk := djN[start:end]
				for i, tab := range tabChunk {
					if tab == 0 {
						continue
					}
					alphaBar := -leaveDir * tab
					st := stChunk[i]
					if tab > pivotTol || tab < -pivotTol {
						absA, djSign, super, ok := dualBlockDir(alphaBar, st)
						if !ok {
							continue
						}
						k := start + i
						if super {
							thetaMax, minRatio = 0, 0
							if uint(nCands) < uint(len(candsBuf)) {
								candsBuf[nCands] = bfrtCand{col: k, ratio: 0, absA: absA}
								nCands++
							}
							continue
						}
						d := djSign * djChunk[i]
						if math.IsNaN(d) {
							ws.bfrtCands = candsBuf[:nCands]
							return 0, 0, false, true
						}
						if d <= 0 {
							if bland {
								minRatio = 0
							}
							if effHarris <= thetaMax*absA {
								if hr := effHarris * (1.0 / absA); hr < thetaMax {
									thetaMax = hr
								}
							}
							if uint(nCands) < uint(len(candsBuf)) {
								candsBuf[nCands] = bfrtCand{col: k, ratio: 0, absA: absA}
								nCands++
							}
							continue
						}
						if bland {
							if r0 := d / absA; r0 < minRatio {
								minRatio = r0
							}
						}
						if d <= (thetaMax+2*minScaledPrimalTol)*absA {
							invA := 1.0 / absA
							r0 := d * invA
							if hr := (d + effHarris) * invA; hr < thetaMax {
								thetaMax = hr
							}
							if uint(nCands) < uint(len(candsBuf)) {
								candsBuf[nCands] = bfrtCand{col: k, ratio: r0, absA: absA}
								nCands++
							}
						}
					} else {
						blk, nan := dualSubTolCheck(tab, alphaBar, st)
						if nan {
							ws.bfrtCands = candsBuf[:nCands]
							return 0, 0, false, true
						}
						subTol = subTol || blk
					}
				}
			}
		}
	}
	for _, k := range ws.tabRowIdx {
		if uint(k) >= uint(tot) {
			continue
		}
		tab := tabRow[k]
		if tab == 0 {
			continue
		}
		alphaBar := -leaveDir * tab
		st := status[k]
		if !(tab > pivotTol || tab < -pivotTol) {
			blk, nan := dualSubTolCheck(tab, alphaBar, st)
			if nan {
				ws.bfrtCands = candsBuf[:nCands]
				return 0, 0, false, true
			}
			if blk {
				subTol = true
			}
			continue
		}
		absA, djSign, super, ok := dualBlockDir(alphaBar, st)
		if !ok {
			continue
		}
		if super {
			thetaMax, minRatio = 0, 0
			if uint(nCands) < uint(len(candsBuf)) {
				candsBuf[nCands] = bfrtCand{col: k, ratio: 0, absA: absA}
				nCands++
			}
			continue
		}
		d := djSign * dj[k]
		if math.IsNaN(d) {
			ws.bfrtCands = candsBuf[:nCands]
			return 0, 0, false, true
		}
		if d < 0 {
			d = 0
		}
		if bland {
			if r0 := d / absA; r0 < minRatio {
				minRatio = r0
			}
		}
		if d <= (thetaMax+2*minScaledPrimalTol)*absA {
			invA := 1.0 / absA
			r0 := d * invA
			if ratio := (d + effHarris) * invA; ratio < thetaMax {
				thetaMax = ratio
			}
			if uint(nCands) < uint(len(candsBuf)) {
				candsBuf[nCands] = bfrtCand{col: k, ratio: r0, absA: absA}
				nCands++
			}
		}
	}
	ws.bfrtCands = candsBuf[:nCands]
	return thetaMax, minRatio, subTol, false
}

// selectDualLeaveRow prices all basic rows using contiguous packed bounds and tolerances.
func selectDualLeaveRow(xb, basicLB, basicUB, basicTol, dse []float64, basis []int, tot int, bland, disableSIMD bool) (leaveRow int, leaveDir, primalInfeas float64) {
	leaveRow = -1
	m := len(xb)
	if m == 0 {
		return -1, 0, 0
	}
	if !bland {
		return simd.SelectDualLeaveRow64With(xb, basicLB, basicUB, basicTol, dse, disableSIMD)
	}
	_ = basicLB[m-1]
	_ = basicUB[m-1]
	_ = basicTol[m-1]
	_ = dse[m-1]
	_ = basis[m-1]

	bestLeaveVar := tot
	for r, val := range xb {
		lbr := basicLB[r]
		ubr := basicUB[r]
		tol := basicTol[r]
		var viol, dir float64
		if val < lbr-tol {
			viol = lbr - val
			dir = 1.0
		} else if val > ubr+tol {
			viol = val - ubr
			dir = -1.0
		}
		if viol > 0 {
			bVar := basis[r]
			if leaveRow == -1 || bVar < bestLeaveVar {
				bestLeaveVar = bVar
				leaveRow = r
				leaveDir = dir
				primalInfeas = viol
			}
		}
	}
	return leaveRow, leaveDir, primalInfeas
}

// workingOptResidualsOK checks direct primal and dual residuals against the working matrix
// and synchronizes ws.dj from ws.y when all residuals and PFI pivots are within strict bounds.
func (s *LPSolver) workingOptResidualsOK(cost []float64) bool {
	ws := s.ws
	if !ws.lu.UpdatePivotsWellConditioned(optRefactorPivotInvMax) {
		return false
	}
	p := s.mat
	n := p.numVars
	m := s.TotalRows()
	baseM := p.numConstraints
	tot := ws.totVar
	x := ws.x[:tot]
	y := ws.y[:m]
	status := ws.status[:tot]
	dj := ws.dj[:tot]

	resP := ensureBuf(&ws.refineBuf1, m, false)
	for i := range m {
		resP[i] = s.rowRHS(i) - x[n+i]
	}
	colPtr := p.colPtr[:n+1]
	rowIdx := p.rowIdx
	colVal := p.colVal[:len(rowIdx)]
	for j := range n {
		xj := x[j]
		if xj == 0 {
			continue
		}
		if math.IsNaN(xj) || math.IsInf(xj, 0) {
			return false
		}
		start, end := colPtr[j], colPtr[j+1]
		rows := rowIdx[start:end]
		vals := colVal[start:end]
		for k, r := range rows {
			resP[r] -= vals[k] * xj
		}
	}
	for e, dr := range s.extraRows {
		row := baseM + e
		sum := 0.0
		cols := dr.ColIdx
		vals := dr.Val[:len(cols)]
		for k, c := range cols {
			if xc := x[c]; xc != 0 {
				sum += vals[k] * xc
			}
		}
		resP[row] -= sum
	}
	for _, r := range resP {
		if math.IsNaN(r) || math.IsInf(r, 0) || math.Abs(r) > optRefactorResTol {
			return false
		}
	}

	for _, yi := range y {
		if math.IsNaN(yi) || math.IsInf(yi, 0) {
			return false
		}
	}
	freshDJ := ensureBuf(&ws.refineBuf2, tot, false)
	for j := range n {
		dot := 0.0
		start, end := colPtr[j], colPtr[j+1]
		rows := rowIdx[start:end]
		vals := colVal[start:end]
		for k, r := range rows {
			dot += y[r] * vals[k]
		}
		freshDJ[j] = cost[j] - dot
	}
	for e, dr := range s.extraRows {
		yr := y[baseM+e]
		if yr == 0 {
			continue
		}
		cols := dr.ColIdx
		vals := dr.Val[:len(cols)]
		for k, c := range cols {
			freshDJ[c] -= yr * vals[k]
		}
	}
	for i, yi := range y {
		freshDJ[n+i] = cost[n+i] - yi
	}
	for k, st := range status {
		fdj := freshDJ[k]
		if math.IsNaN(fdj) || math.IsInf(fdj, 0) {
			return false
		}
		if st == statusBasic {
			if math.Abs(fdj) > optRefactorResTol {
				return false
			}
		} else {
			if math.Abs(fdj-dj[k]) > optRefactorResTol {
				return false
			}
		}
	}
	for k, st := range status {
		if st == statusBasic {
			dj[k] = 0
		} else {
			dj[k] = freshDJ[k]
		}
	}
	return true
}

func (s *LPSolver) applyDualCostPerturbation(cost []float64) []float64 {
	ws := s.ws
	tot := ws.totVar
	pertCost := ensureBuf(&ws.pertCost, tot, false)
	copy(pertCost, cost[:tot])
	sumNZ := 0.0
	cntNZ := 0
	for j := range tot {
		if cj := math.Abs(cost[j]); cj > 0 {
			sumNZ += cj
			cntNZ++
		}
	}
	objScale := 1.0
	if cntNZ > 0 {
		avgNZ := sumNZ / float64(cntNZ)
		if avgNZ > objScale {
			objScale = min(1e2, avgNZ)
		}
	}
	baseMag := min(1e-6, max(1e-7, 1e-7*objScale))
	status := ws.status[:tot]
	dj := ws.dj[:tot]
	for j := range tot {
		st := status[j]
		if st != statusAtLower && st != statusAtUpper {
			continue
		}
		z := uint64(j+1) * 0x9e3779b97f4a7c15
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		z ^= z >> 31
		u := 0.5 + float64(z>>11)*(0x1p-53)
		eps := baseMag * u
		if st == statusAtLower {
			pertCost[j] += eps
			dj[j] += eps
		} else {
			pertCost[j] -= eps
			dj[j] -= eps
		}
	}
	s.lastPerturbed = true
	return pertCost
}

func (s *LPSolver) runDualSimplexLoop(cost []float64, dualFresh, allowPerturb bool) (Status, int, bool, bool) {
	primalFresh := true
	p := s.prob
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	tot := ws.totVar
	varTol := s.syncVarTol(tot)
	if !s.basicBoundsValid || len(ws.basicLB) != m {
		s.syncBasicBounds()
	}
	dse := ws.dse[:m]
	for r, w := range dse {
		if !(w >= minDSEWeight && w <= maxDSEWeight) {
			dse[r] = 1.0
		}
	}
	rowDegValid := false
	degenStreak := 0
	stallStreak := 0
	blandTrigger := max(blandMinTrigger, blandRowMult*m)
	perturbTrigger := max(128, m)
	effHarris := min(harrisTol, 0.01*s.effDualTol)
	activeCost := cost
	pertActive := false
	pertUsed := false
	lastRefLeave := -1
	lastRefEnter := -1

	basis := ws.basis[:m]
	xb := ws.xb[:m]
	basicLB := ws.basicLB[:m]
	basicUB := ws.basicUB[:m]
	basicTol := ws.basicTol[:m]
	lb := ws.lb[:tot]
	ub := ws.ub[:tot]

	refactorAndRecompute := func() error {
		if err := s.factorizeBasis(); err != nil {
			return err
		}
		s.computeDualsAndReducedCosts(activeCost)
		s.computePrimalValues()
		primalFresh = true
		dualFresh = true
		return nil
	}
	unperturb := func() error {
		pertActive = false
		activeCost = cost
		degenStreak = 0
		stallStreak = 0
		if ws.lu.numUpdates > 0 {
			if err := s.factorizeBasis(); err != nil {
				return err
			}
		}
		s.computeDualsAndReducedCosts(cost)
		s.computePrimalValues()
		primalFresh = true
		dualFresh = true
		return nil
	}
	recoverUnperturb := func() (ok, dualFeas bool) {
		if err := unperturb(); err != nil {
			return false, false
		}
		if s.isDualFeasible() {
			return true, true
		}
		if s.stabilizeNonBasicBounds() {
			s.computePrimalValues()
			primalFresh = true
			return true, false
		}
		return false, false
	}

	for iter := range s.MaxIter {
		if (iter&15 == 0) && s.timeExpired() {
			if pertActive {
				_ = unperturb()
			}
			return StatusTimeLimit, iter, false, false
		}
		if ws.lu.NeedsRefactor() {
			if err := refactorAndRecompute(); err != nil {
				return StatusNumericalError, iter, false, false
			}
		}

		if allowPerturb && !pertActive && !pertUsed && !s.dualShiftActive && m >= 32 && stallStreak >= perturbTrigger {
			activeCost = s.applyDualCostPerturbation(cost)
			pertActive = true
			pertUsed = true
			degenStreak = 0
			stallStreak = 0
		}

		bland := !pertActive && degenStreak >= blandTrigger && ((degenStreak-blandTrigger)&blandBurstMask) < blandBurstWindow
		leaveRow, leaveDir, primalInfeas := selectDualLeaveRow(xb, basicLB, basicUB, basicTol, dse, basis, tot, bland, s.DisableSIMD)

		if leaveRow == -1 {
			if pertActive {
				ok, dualFeas := recoverUnperturb()
				if !ok {
					return StatusNumericalError, iter, false, false
				}
				if dualFeas {
					lr, _, _ := selectDualLeaveRow(xb, basicLB, basicUB, basicTol, dse, basis, tot, false, s.DisableSIMD)
					if lr == -1 {
						return StatusOptimal, iter, true, true
					}
				}
				continue
			}
			if ws.lu.numUpdates > 0 {
				if !s.scaled && !s.dualShiftActive && ws.lu.numUpdates <= optRefactorEtaCap && s.workingOptResidualsOK(activeCost) {
					if s.isDualFeasible() {
						return StatusOptimal, iter, true, true
					}
				}
				if err := refactorAndRecompute(); err != nil {
					return StatusNumericalError, iter, false, false
				}
				continue
			}
			if !s.isDualFeasible() {
				return StatusNumericalError, iter, false, false
			}
			return StatusOptimal, iter, primalFresh, dualFresh
		}

		s.ComputeTableauRow(leaveRow)

		thetaMax, minRatio, hadSubTolBlocking, hasNaN := s.dualRatioPass1(leaveDir, bland)
		if hasNaN {
			return StatusNumericalError, iter, false, false
		}
		cands := ws.bfrtCands
		tabRow := ws.tabRow[:tot]
		status := ws.status[:tot]
		dj := ws.dj[:tot]

		if math.IsInf(thetaMax, 1) {
			if pertActive {
				if ok, _ := recoverUnperturb(); ok {
					continue
				}
				return StatusNumericalError, iter, false, false
			}
			if ws.lu.numUpdates > 0 && refactorAndRecompute() == nil {
				continue
			}
			if hadSubTolBlocking {
				if !s.dualShiftActive && s.verifyDualInfeasibleRow(leaveRow, leaveDir) {
					s.lastInfeasRow = leaveRow
					s.lastInfeasDir = leaveDir
					return StatusInfeasible, iter, false, false
				}
				return StatusNumericalError, iter, false, false
			}
			if s.dualShiftActive {
				s.lastInfeasRow = leaveRow
				s.lastInfeasDir = leaveDir
				return StatusInfeasible, iter, false, false
			}
			if !s.SkipExactFarkas && !s.verifyDualInfeasibleRow(leaveRow, leaveDir) {
				return StatusNumericalError, iter, false, false
			}
			s.lastInfeasRow = leaveRow
			s.lastInfeasDir = leaveDir
			return StatusInfeasible, iter, false, false
		}

		// Pass 2 of Harris ratio test: pick the largest-pivot candidate within thetaMax, preferring stays-feasible columns.
		enterVar := -1
		bestPivAbs := 0.0
		bestLoad := -1
		bestStaysFeas := false
		dynLoad := thetaMax > harrisTol && iter < 3*m
		thetaLim := thetaMax + minScaledPrimalTol
		if bland {
			blandLim := minRatio + primalRatioTieTol
			for _, c := range cands {
				if c.ratio <= blandLim && (enterVar == -1 || c.col < enterVar) {
					enterVar = c.col
				}
			}
		} else {
			scalePiv := n > scalePivotVarMin
			for _, c := range cands {
				if c.ratio <= thetaLim {
					k := c.col
					absA := c.absA
					staysFeas := absA >= minStaysFeasPivot && primalInfeas <= absA*(ub[k]-lb[k])+primalTol
					pivScore := absA
					if scalePiv {
						pivScore = absA * varTol[k]
					}
					if enterVar == -1 || (staysFeas && !bestStaysFeas) {
						bestStaysFeas = staysFeas
						bestPivAbs = pivScore
						bestLoad = -1
						enterVar = k
					} else if staysFeas == bestStaysFeas {
						if pivScore > bestPivAbs*(1.0+pivotTieRelTol) {
							bestPivAbs = pivScore
							bestLoad = -1
							enterVar = k
						} else if pivScore >= bestPivAbs*(1.0-pivotTieRelTol) {
							if dynLoad && !rowDegValid {
								s.recomputeRowBasicDeg()
								rowDegValid = true
							}
							if bestLoad < 0 {
								bestLoad = s.colBasisLoad(enterVar, dynLoad)
							}
							load := s.colBasisLoad(k, dynLoad)
							if load < bestLoad || (load == bestLoad && k < enterVar) {
								bestPivAbs = pivScore
								bestLoad = load
								enterVar = k
							}
						}
					}
				}
			}
		}

		if enterVar == -1 {
			if pertActive {
				if ok, _ := recoverUnperturb(); ok {
					continue
				}
				return StatusNumericalError, iter, false, false
			}
			if hadSubTolBlocking {
				if !s.dualShiftActive && s.verifyDualInfeasibleRow(leaveRow, leaveDir) {
					s.lastInfeasRow = leaveRow
					s.lastInfeasDir = leaveDir
					return StatusInfeasible, iter, false, false
				}
				return StatusNumericalError, iter, false, false
			}
			if s.dualShiftActive {
				if ws.lu.numUpdates > 0 && refactorAndRecompute() == nil {
					continue
				}
				s.lastInfeasRow = leaveRow
				s.lastInfeasDir = leaveDir
				return StatusInfeasible, iter, false, false
			}
			if s.SkipExactFarkas {
				if ws.lu.numUpdates > 0 {
					if err := refactorAndRecompute(); err != nil {
						return StatusNumericalError, iter, false, false
					}
					continue
				}
				s.lastInfeasRow = leaveRow
				s.lastInfeasDir = leaveDir
				return StatusInfeasible, iter, false, false
			}
			if !s.verifyDualInfeasibleRow(leaveRow, leaveDir) {
				if ws.lu.numUpdates > 0 && s.factorizeBasis() == nil && s.verifyDualInfeasibleRow(leaveRow, leaveDir) {
					s.lastInfeasRow = leaveRow
					s.lastInfeasDir = leaveDir
					return StatusInfeasible, iter, false, false
				}
				return StatusNumericalError, iter, false, false
			}
			s.lastInfeasRow = leaveRow
			s.lastInfeasDir = leaveDir
			return StatusInfeasible, iter, false, false
		}

		ws.flipCols = ws.flipCols[:0]
		if !bland && !bestStaysFeas && thetaMax > harrisTol && !math.IsInf(lb[enterVar], -1) && !math.IsInf(ub[enterVar], 1) {
			if bfrtEnter := s.selectDualBFRT(primalInfeas, leaveDir); bfrtEnter != -1 {
				enterVar = bfrtEnter
			}
		}

		if ws.fColSparse {
			for _, i := range ws.fColIdx {
				ws.fCol[i] = 0
			}
			ws.fColIdx = ws.fColIdx[:0]
		} else {
			clear(ws.fCol)
		}
		ws.fColIdx = s.fillColumnSparse(enterVar, ws.fCol, ws.fColIdx)
		ws.fColIdx = ws.lu.FTRANSparseHintSpike(ws.fCol, ws.fColIdx, ws.fColIdx)
		ws.fColSparse = true

		pivElem := ws.fCol[leaveRow]
		tabElem := tabRow[enterVar]
		absPiv := math.Abs(pivElem)
		staleSmallPiv := false
		if ws.lu.numUpdates > 0 {
			if absPiv < refactorSmallPivotTol {
				staleSmallPiv = true
			} else {
				maxFCol := absPiv
				for _, i := range ws.fColIdx {
					if uint(i) < uint(m) {
						if av := math.Abs(ws.fCol[i]); av > maxFCol {
							maxFCol = av
						}
					}
				}
				staleSmallPiv = absPiv < refactorRelPivotTol*maxFCol
			}
		}
		if staleSmallPiv ||
			(pivElem < minDualPivotElem && pivElem > -minDualPivotElem) ||
			pivElem*tabElem <= 0 ||
			math.Abs(pivElem-tabElem) > pivAgreeRelTol*max(1.0, absPiv) {
			if !staleSmallPiv && leaveRow == lastRefLeave && enterVar == lastRefEnter && ws.lu.numUpdates == 0 {
				if pertActive {
					if ok, _ := recoverUnperturb(); ok {
						lastRefLeave, lastRefEnter = -1, -1
						continue
					}
				}
				return StatusNumericalError, iter, false, false
			}
			lastRefLeave, lastRefEnter = leaveRow, enterVar
			if err := refactorAndRecompute(); err != nil {
				return StatusNumericalError, iter, false, false
			}
			continue
		}
		lastRefLeave, lastRefEnter = -1, -1

		if len(ws.flipCols) > 0 {
			primalInfeas = s.applyDualBoundFlips(leaveRow, leaveDir)
		}
		leaveVar := basis[leaveRow]
		dualTheta := 0.0
		if status[enterVar] != statusSuperBasic {
			dualTheta = -leaveDir * (dj[enterVar] / tabElem)
		}
		if dualTheta > degenStepTol && math.Abs(dj[enterVar]) > effHarris {
			degenStreak = 0
			stallStreak = 0
		} else {
			degenStreak++
			if lb[leaveVar] != ub[leaveVar] {
				stallStreak++
			}
		}

		s.updateDualSteepestEdge(leaveRow, pivElem)
		fCol := ws.fCol[:m]
		var newLeaveVal float64
		if leaveDir > 0 {
			status[leaveVar] = statusAtLower
			newLeaveVal = lb[leaveVar]
		} else {
			status[leaveVar] = statusAtUpper
			newLeaveVal = ub[leaveVar]
		}
		if lb[leaveVar] == ub[leaveVar] {
			status[leaveVar] = statusFixed
		}

		primalStep := -leaveDir * primalInfeas / pivElem
		oldEnterVal := ws.x[enterVar]
		newEnterVal := oldEnterVal + primalStep

		xSlice := ws.x[:tot]
		for _, i := range ws.fColIdx {
			if i != leaveRow && uint(i) < uint(m) {
				xb[i] -= fCol[i] * primalStep
				xSlice[basis[i]] = xb[i]
			}
		}
		xb[leaveRow] = newEnterVal
		xSlice[leaveVar] = newLeaveVal
		xSlice[enterVar] = newEnterVal

		if rowDegValid {
			if iter+1 >= 3*m {
				rowDegValid = false
			} else {
				rowDeg := ws.rowBasicDeg[:m]
				if leaveVar < n {
					for _, r := range p.rowIdx[p.colPtr[leaveVar]:p.colPtr[leaveVar+1]] {
						rowDeg[r]--
					}
				}
				if enterVar < n {
					for _, r := range p.rowIdx[p.colPtr[enterVar]:p.colPtr[enterVar+1]] {
						rowDeg[r]++
					}
				}
			}
		}
		basis[leaveRow] = enterVar
		basicLB[leaveRow] = lb[enterVar]
		basicUB[leaveRow] = ub[enterVar]
		basicTol[leaveRow] = varTol[enterVar]
		ws.basicRow[leaveVar] = -1
		ws.basicRow[enterVar] = leaveRow
		status[enterVar] = statusBasic

		if err := ws.lu.PushFTSpike(leaveRow); err != nil {
			if err := refactorAndRecompute(); err != nil {
				return StatusNumericalError, iter, false, false
			}
		} else {
			primalFresh = false
			dualFresh = false
			dualStep := dj[enterVar] / tabRow[enterVar]
			if dualStep != 0 {
				if ws.rhoSparse {
					y := ws.y[:m]
					rho := ws.rho[:m]
					for _, i := range ws.rhoIdx {
						y[i] += dualStep * rho[i]
					}
				} else {
					s.axpy64(ws.y[:m], ws.rho[:m], dualStep)
				}
				if ws.tabRowSparse {
					for _, k := range ws.tabRowIdx {
						dj[k] -= dualStep * tabRow[k]
					}
				} else {
					for _, ch := range ws.tabRowChunks {
						start := ch << 6
						end := min(start+64, n)
						s.axpy64(dj[start:end], tabRow[start:end], -dualStep)
					}
					for _, k := range ws.tabRowIdx {
						if status[k] != statusBasic {
							dj[k] -= dualStep * tabRow[k]
						}
					}
				}
			}
			dj[enterVar] = 0
		}
	}

	if pertActive {
		_ = unperturb()
	}
	return StatusIterationLimit, s.MaxIter, false, false
}

func (s *LPSolver) clearDevexState() {
	s.devexActive = false
	s.devexPivotsSinceReset = 0
	s.devexResets = 0
}

func clampDevexWeight(w float64) float64 {
	if w >= minDevexWeight && w <= maxDevexWeight {
		return w
	}
	if math.IsNaN(w) || w < minDevexWeight {
		return minDevexWeight
	}
	return maxDevexWeight
}

func updateDevexWeight(weights []float64, idx int, a, devexScale float64) {
	cand := a * a * devexScale
	if cand > weights[idx] {
		if cand > maxDevexWeight {
			cand = maxDevexWeight
		}
		weights[idx] = cand
	}
}

// resetDevexFramework initializes or rectifies the Harris Devex reference set R to the
// current nonbasic columns and resets all column weights to 1.0, sizing buffers lazily.
func (s *LPSolver) resetDevexFramework(countReset bool) {
	ws := s.ws
	tot := ws.totVar
	if tot > 0 {
		if cap(ws.devexWeight) < tot {
			ws.devexWeight = make([]float64, tot)
		} else {
			ws.devexWeight = ws.devexWeight[:tot]
		}
		if cap(ws.devexRef) < tot {
			ws.devexRef = make([]uint8, tot)
		} else {
			ws.devexRef = ws.devexRef[:tot]
		}
		status := ws.status[:tot]
		weights := ws.devexWeight[:tot]
		ref := ws.devexRef[:tot]
		_ = weights[tot-1]
		_ = ref[tot-1]
		for k, st := range status {
			weights[k] = minDevexWeight
			if st != statusBasic {
				ref[k] = 1
			} else {
				ref[k] = 0
			}
		}
	}
	s.devexActive = true
	s.devexPivotsSinceReset = 0
	if countReset {
		s.devexResets++
	} else {
		s.devexResets = 0
	}
}

func (s *LPSolver) computeDevexGammaExact(enterVar int) float64 {
	ws := s.ws
	m := s.TotalRows()
	tot := ws.totVar
	basis := ws.basis[:m]
	fCol := ws.fCol[:m]
	ref := ws.devexRef[:tot]
	gamma := 0.0
	if uint(enterVar) < uint(tot) && ref[enterVar] != 0 {
		gamma = 1.0
	}
	if ws.fColSparse {
		for _, i := range ws.fColIdx {
			if uint(i) < uint(m) {
				if bVar := basis[i]; uint(bVar) < uint(tot) && ref[bVar] != 0 {
					fi := fCol[i]
					gamma += fi * fi
				}
			}
		}
		return gamma
	}
	for i := range m {
		if fi := fCol[i]; fi != 0 {
			if bVar := basis[i]; uint(bVar) < uint(tot) && ref[bVar] != 0 {
				gamma += fi * fi
			}
		}
	}
	return gamma
}

// updateDevexWeights updates touched nonbasic Devex weights from the pre-pivot tableau row
// computed in ws.tabRow and sets the leaving column weight to max(1.0, gammaExact / pivot^2).
func (s *LPSolver) updateDevexWeights(enterVar, leaveVar int, gammaExact, invPivot float64) {
	ws := s.ws
	n := s.mat.numVars
	tot := ws.totVar
	tabRow := ws.tabRow[:tot]
	status := ws.status[:tot]
	weights := ws.devexWeight[:tot]
	devexScale := invPivot * invPivot * gammaExact

	if !ws.tabRowSparse {
		tabStruct := tabRow[:n]
		statusN := status[:n]
		weightsN := weights[:n]
		for _, ch := range ws.tabRowChunks {
			start := ch << tabRowChunkBits
			end := min(start+tabRowChunkSize, n)
			if start < 0 || start >= end {
				continue
			}
			tChunk := tabStruct[start:end]
			sChunk := statusN[start:end]
			wChunk := weightsN[start:end]
			if len(sChunk) < len(tChunk) || len(wChunk) < len(tChunk) {
				continue
			}
			for i, a := range tChunk {
				if a == 0 {
					continue
				}
				st := sChunk[i]
				if st == statusBasic || st == statusFixed || start+i == enterVar {
					continue
				}
				updateDevexWeight(wChunk, i, a, devexScale)
			}
		}
	}

	for _, j := range ws.tabRowIdx {
		if uint(j) >= uint(tot) || j == enterVar {
			continue
		}
		st := status[j]
		if st == statusBasic || st == statusFixed {
			continue
		}
		if a := tabRow[j]; a != 0 {
			updateDevexWeight(weights, j, a, devexScale)
		}
	}

	if uint(leaveVar) < uint(tot) {
		weights[leaveVar] = clampDevexWeight(devexScale)
	}
}

// phase1ExactStallIters is how many phase-1 iterations may pass without reducing the summed
// infeasibility before basisExactlyFeasible decides whether the basis is already feasible;
// phase1MaxExactChecks bounds how often one solve asks, doubling the patience after each miss.
const (
	phase1ExactStallIters = 64
	phase1MaxExactChecks  = 3
)

// basisExactlyFeasible reports whether the current basis is primal feasible over the rationals.
// float64 rounding can leave a basic variable a few units in the last place outside its bounds
// on every pivot: two identical rows give their slacks the same exact value, yet the float
// residual of whichever slack is basic stays negative, and phase 1 trades it between them until
// the iteration limit. Only the exact basic solution can tell that rounding from a genuine
// violation, since a violation hidden by cancellation looks the same in float64. The check
// solves the basis exactly, so it runs only on LPs within the exact fallback's size limits.
func (s *LPSolver) basisExactlyFeasible() bool {
	p := s.prob
	if p == nil || s.TotalRows() > exactNumericalFallbackMaxRows || p.numVars > exactNumericalFallbackMaxVars {
		return false
	}
	stop := exactStop{deadline: s.Deadline, done: s.Done}
	snap, ok := buildExactSolverSnapshot(stop, s)
	if !ok {
		return false
	}
	_, ok = snap.extractExactPrimal(stop)
	return ok
}

func phase1VarCost(val, lb, ub, tol float64) float64 {
	if val < lb-tol {
		return -1.0
	}
	if val > ub+tol {
		return 1.0
	}
	return 0.0
}

// applyPrimalDualUpdate updates dual multipliers y and reduced costs dj incrementally
// after a basis pivot using ws.rho and ws.tabRow already computed by ComputeTableauRow.
func (s *LPSolver) applyPrimalDualUpdate(phase1 bool, enterVar, leaveVar int, oldLeaveCost, dualStep float64) {
	ws := s.ws
	n := s.mat.numVars
	m := s.TotalRows()
	tot := ws.totVar
	dj := ws.dj[:tot]
	tabRow := ws.tabRow[:tot]
	status := ws.status[:tot]

	if dualStep != 0 {
		if ws.rhoSparse {
			y := ws.y[:m]
			rho := ws.rho[:m]
			for _, i := range ws.rhoIdx {
				if uint(i) < uint(m) {
					y[i] += dualStep * rho[i]
				}
			}
		} else {
			s.axpy64(ws.y[:m], ws.rho[:m], dualStep)
		}
		if ws.tabRowSparse {
			for _, k := range ws.tabRowIdx {
				if uint(k) < uint(tot) {
					dj[k] -= dualStep * tabRow[k]
				}
			}
		} else {
			for _, ch := range ws.tabRowChunks {
				start := ch << tabRowChunkBits
				end := min(start+tabRowChunkSize, n)
				if start >= 0 && start < end {
					s.axpy64(dj[start:end], tabRow[start:end], -dualStep)
				}
			}
			for _, k := range ws.tabRowIdx {
				if uint(k) < uint(tot) && status[k] != statusBasic {
					dj[k] -= dualStep * tabRow[k]
				}
			}
		}
	}

	if uint(enterVar) < uint(tot) {
		dj[enterVar] = 0
	}
	if uint(leaveVar) < uint(tot) {
		if phase1 {
			ws.workCost[leaveVar] = 0
			dj[leaveVar] = -(oldLeaveCost + dualStep)
		} else {
			dj[leaveVar] = -dualStep
		}
	}
}

func (s *LPSolver) solveTwoPhasePrimalWithLimit(maxIter int) (Status, int, bool, bool) {
	st, iters, primalFresh, dualFresh := s.solveTwoPhasePrimalCore(maxIter)
	s.devexActive = false
	return st, iters, primalFresh, dualFresh
}

func (s *LPSolver) solveTwoPhasePrimalCore(maxIter int) (Status, int, bool, bool) {
	ws := s.ws
	m := s.TotalRows()
	totalIter := 0
	primalFresh := false

	if !s.luValid || !ws.lu.valid {
		if err := s.factorizeBasis(); err != nil {
			s.reinitCrashKeepingBounds()
			if err := s.factorizeBasis(); err != nil {
				return StatusNumericalError, 0, false, false
			}
		}
		s.computePrimalValues()
		primalFresh = true
	}
	if !s.basicBoundsValid || len(ws.basicLB) != m {
		s.syncBasicBounds()
	}

	blandTrigger := max(blandMinTrigger, blandRowMult*m)
	isBland := func(streak int) bool {
		return streak >= blandTrigger && ((streak-blandTrigger)&blandBurstMask) < blandBurstWindow
	}
	retriedSmallCrash := false
	tryCleanCrash := func() bool {
		if retriedSmallCrash {
			return false
		}
		retriedSmallCrash = true
		s.reinitSmallestMagnitudeCrash()
		if err := s.factorizeBasis(); err != nil {
			return false
		}
		s.syncBasicBounds()
		s.computePrimalValues()
		primalFresh = true
		return true
	}

	refactorOrCrash := func() (restarted, ok bool) {
		if err := s.factorizeBasis(); err != nil {
			return tryCleanCrash(), false
		}
		s.computePrimalValues()
		primalFresh = true
		return false, true
	}

	// Phase 1 asks basisExactlyFeasible after a stall. When the answer ends phase 1, float64
	// cannot tell this LP's feasible points from near misses, so phase 2's residuals cannot
	// confirm its optimum either: lastExactPhase1 tells the caller to settle an Optimal or
	// NumericalError verdict exactly. When phase 2 cannot take a step from such a basis, phase 1
	// resumes there without the check, as it ran before the check existed.
	phase1StallLimit := phase1ExactStallIters
	exactChecks := 0
	s.lastExactPhase1 = false
	for {
		if !s.disableDevex {
			s.resetDevexFramework(false)
		} else {
			s.clearDevexState()
		}
		degenStreak := 0
		needRestart := false
		dualsValid := false
		dualsFresh := false
		phase1Best := math.Inf(1)
		phase1Stall := 0
		for totalIter < maxIter {
			if (totalIter&15 == 0) && s.timeExpired() {
				return StatusTimeLimit, totalIter, false, false
			}
			if ws.lu.NeedsRefactor() {
				if restarted, ok := refactorOrCrash(); !ok {
					if restarted {
						needRestart = true
						break
					}
					return StatusNumericalError, totalIter, false, false
				}
				dualsValid = false
				dualsFresh = false
			}

			clear(ws.workCost)
			anyInfeasible := false
			basicLB := ws.basicLB[:m]
			basicUB := ws.basicUB[:m]
			basicTol := ws.basicTol[:m]
			sumInf := 0.0
			for i := range m {
				if c := phase1VarCost(ws.xb[i], basicLB[i], basicUB[i], basicTol[i]); c != 0 {
					ws.workCost[ws.basis[i]] = c
					anyInfeasible = true
					sumInf += max(basicLB[i]-ws.xb[i], ws.xb[i]-basicUB[i])
				}
			}

			if !anyInfeasible {
				if ws.lu.numUpdates > 0 {
					if restarted, ok := refactorOrCrash(); !ok {
						if restarted {
							needRestart = true
							break
						}
						return StatusNumericalError, totalIter, false, false
					}
					dualsValid = false
					dualsFresh = false
					continue
				}
				break
			}
			if sumInf < phase1Best*(1-0x1p-30) {
				phase1Best = sumInf
				phase1Stall = 0
			} else if phase1Stall++; phase1Stall >= phase1StallLimit && exactChecks < phase1MaxExactChecks {
				exactChecks++
				phase1Stall = 0
				phase1StallLimit *= 2
				if s.basisExactlyFeasible() {
					s.lastExactPhase1 = true
					break
				}
			}

			if !dualsValid {
				s.computeDualsAndReducedCosts(ws.workCost)
				dualsFresh = true
			}
			stepStatus, stepLen, nextDualsValid, nextDualsFresh := s.primalSimplexStep(true, isBland(degenStreak), dualsFresh)
			dualsValid = nextDualsValid
			dualsFresh = nextDualsFresh
			totalIter++
			if stepLen > degenStepTol {
				degenStreak = 0
			} else {
				degenStreak++
			}
			if stepStatus == StatusOptimal {
				if ws.lu.numUpdates > 0 {
					if restarted, ok := refactorOrCrash(); !ok {
						if restarted {
							needRestart = true
							break
						}
						return StatusNumericalError, totalIter, false, false
					}
					dualsValid = false
					dualsFresh = false
					continue
				}
				if !dualsFresh {
					s.computeDualsAndReducedCosts(ws.workCost)
					dualsValid = true
					dualsFresh = true
					continue
				}
				if s.verifyPhase1Infeasible() {
					return StatusInfeasible, totalIter, false, false
				}
				if tryCleanCrash() {
					needRestart = true
					break
				}
				return StatusNumericalError, totalIter, false, false
			}
			if stepStatus == StatusUnbounded && (ws.lu.numUpdates > 0 || !dualsFresh) {
				if ws.lu.numUpdates > 0 {
					if restarted, ok := refactorOrCrash(); !ok {
						if restarted {
							needRestart = true
							break
						}
						return StatusNumericalError, totalIter, false, false
					}
					dualsValid = false
					dualsFresh = false
				} else {
					s.computeDualsAndReducedCosts(ws.workCost)
					dualsValid = true
					dualsFresh = true
				}
				continue
			}
			if stepStatus == StatusNumericalError {
				if tryCleanCrash() {
					needRestart = true
					break
				}
				return StatusNumericalError, totalIter, false, false
			}
			if stepStatus != StatusNotSolved {
				return stepStatus, totalIter, false, false
			}
			primalFresh = false
		}
		if needRestart {
			continue
		}

		degenStreak = 0
		dualsValid = false
		dualsFresh = false
		for totalIter < maxIter {
			if (totalIter&15 == 0) && s.timeExpired() {
				return StatusTimeLimit, totalIter, false, false
			}
			if ws.lu.NeedsRefactor() {
				if restarted, ok := refactorOrCrash(); !ok {
					if restarted {
						needRestart = true
						break
					}
					return StatusNumericalError, totalIter, false, false
				}
				dualsValid = false
				dualsFresh = false
			}
			if !dualsValid {
				s.computeDualsAndReducedCosts(ws.cost)
				dualsFresh = true
			}
			stepStatus, stepLen, nextDualsValid, nextDualsFresh := s.primalSimplexStep(false, isBland(degenStreak), dualsFresh)
			dualsValid = nextDualsValid
			dualsFresh = nextDualsFresh
			totalIter++
			if stepLen > degenStepTol {
				degenStreak = 0
			} else {
				degenStreak++
			}
			if stepStatus == StatusOptimal {
				if ws.lu.numUpdates > 0 {
					if restarted, ok := refactorOrCrash(); !ok {
						if restarted {
							needRestart = true
							break
						}
						return StatusNumericalError, totalIter, false, false
					}
					dualsValid = false
					dualsFresh = false
					continue
				}
				if !dualsFresh {
					s.computeDualsAndReducedCosts(ws.cost)
					dualsValid = true
					dualsFresh = true
					continue
				}
				basicLB := ws.basicLB[:m]
				basicUB := ws.basicUB[:m]
				basicTol := ws.basicTol[:m]
				primalDrift := false
				for i := range m {
					val := ws.xb[i]
					tol := basicTol[i]
					vTol := max(verifyFeasTol*min(1.0, tol/primalTol), tol)
					if math.IsNaN(val) || val < basicLB[i]-vTol || val > basicUB[i]+vTol {
						primalDrift = true
						break
					}
				}
				if primalDrift && !s.lastExactPhase1 {
					if tryCleanCrash() {
						needRestart = true
						break
					}
					return StatusNumericalError, totalIter, false, false
				}
				return StatusOptimal, totalIter, primalFresh, true
			}
			if stepStatus == StatusUnbounded && (ws.lu.numUpdates > 0 || !dualsFresh) {
				if ws.lu.numUpdates > 0 {
					if restarted, ok := refactorOrCrash(); !ok {
						if restarted {
							needRestart = true
							break
						}
						return StatusNumericalError, totalIter, false, false
					}
					dualsValid = false
					dualsFresh = false
				} else {
					s.computeDualsAndReducedCosts(ws.cost)
					dualsValid = true
					dualsFresh = true
				}
				continue
			}
			if stepStatus == StatusNumericalError {
				if s.lastExactPhase1 {
					s.lastExactPhase1 = false
					exactChecks = phase1MaxExactChecks
					needRestart = true
					break
				}
				if tryCleanCrash() {
					needRestart = true
					break
				}
				return StatusNumericalError, totalIter, false, false
			}
			if stepStatus != StatusNotSolved {
				return stepStatus, totalIter, false, false
			}
			primalFresh = false
		}
		if needRestart {
			continue
		}

		return StatusIterationLimit, totalIter, false, false
	}
}

func primalColViolDir(st varBasisStatus, dj float64) (viol, dir float64, ok bool) {
	switch st {
	case statusAtLower:
		return -dj, 1.0, true
	case statusAtUpper:
		return dj, -1.0, true
	case statusSuperBasic:
		if dj < 0 {
			return -dj, 1.0, true
		}
		return dj, -1.0, true
	default:
		return 0, 0, false
	}
}

func (s *LPSolver) pricePrimalEnter(phase1, bland bool) (enterVar int, enterDir float64, nanFound bool) {
	ws := s.ws
	tot := ws.totVar
	enterVar = -1
	dTol := dualTol
	if !phase1 {
		dTol = s.effDualTol
	}
	useDevex := !bland && s.devexActive
	n := s.mat.numVars
	costSlice := ws.cost[:tot]
	status := ws.status[:tot]
	djSlice := ws.dj[:tot]
	slackNoise := -1.0
	phase2NoiseTol := func(k int) float64 {
		tol := s.colDualNoiseTol(k, costSlice)
		if k >= n {
			if slackNoise < 0 {
				slackNoise = 128.0 * unitRoundoff64 * s.maxAbsWorkingDual()
			}
			tol = max(tol, slackNoise)
		}
		return tol
	}

	if useDevex {
		if len(ws.devexWeight) < tot || len(ws.devexRef) < tot {
			s.resetDevexFramework(false)
		}
		devexWeight := ws.devexWeight[:tot]
		bestScore := 0.0
		largeScale := false
		for k, st := range status {
			if st == statusBasic || st == statusFixed {
				continue
			}
			dj := djSlice[k]
			if math.IsNaN(dj) {
				return -1, 0, true
			}
			viol, dir, ok := primalColViolDir(st, dj)
			if !ok || viol <= dTol {
				continue
			}
			w := devexWeight[k]
			if !largeScale {
				if viol <= devexLargeViolLimit {
					vv := viol * viol
					if enterVar != -1 && vv <= bestScore*w {
						continue
					}
					if !phase1 && viol <= phase2NoiseTol(k) {
						continue
					}
					bestScore = vv / w
					enterVar = k
					enterDir = dir
					continue
				}
				if !phase1 && viol <= phase2NoiseTol(k) {
					continue
				}
				largeScale = true
				if enterVar != -1 {
					bestScore = math.Sqrt(bestScore)
				}
				score := viol / math.Sqrt(w)
				if enterVar == -1 || score > bestScore {
					bestScore = score
					enterVar = k
					enterDir = dir
				}
				continue
			}
			score := viol / math.Sqrt(w)
			if enterVar != -1 && score <= bestScore {
				continue
			}
			if !phase1 && viol <= phase2NoiseTol(k) {
				continue
			}
			bestScore = score
			enterVar = k
			enterDir = dir
		}
	} else {
		bestViolation := dTol
		for k, st := range status {
			if st == statusBasic || st == statusFixed {
				continue
			}
			dj := djSlice[k]
			if math.IsNaN(dj) {
				return -1, 0, true
			}
			viol, dir, ok := primalColViolDir(st, dj)
			if !ok || viol <= bestViolation {
				continue
			}
			if !phase1 && viol <= phase2NoiseTol(k) {
				continue
			}
			if bland {
				return k, dir, false
			}
			enterVar = k
			enterDir = dir
			bestViolation = viol
		}
	}

	if enterVar == -1 && phase1 {
		bestSubTolViol := 0.0
		for k := range tot {
			st := ws.status[k]
			if st == statusBasic || st == statusFixed {
				continue
			}
			dj := ws.dj[k]
			var viol, dir float64
			switch st {
			case statusAtLower:
				if !(ws.x[k] < ws.ub[k]) {
					continue
				}
				viol = -dj
				dir = 1.0
			case statusAtUpper:
				if !(ws.x[k] > ws.lb[k]) {
					continue
				}
				viol = dj
				dir = -1.0
			case statusSuperBasic:
				if dj < 0 {
					if !(ws.x[k] < ws.ub[k]) {
						continue
					}
					viol = -dj
					dir = 1.0
				} else {
					if !(ws.x[k] > ws.lb[k]) {
						continue
					}
					viol = dj
					dir = -1.0
				}
			default:
				continue
			}
			thresh := max(1e-13, 16.0*s.colDualNoiseTol(k, costSlice))
			if viol > thresh && viol > bestSubTolViol {
				if bland {
					return k, dir, false
				}
				bestSubTolViol = viol
				enterVar = k
				enterDir = dir
			}
		}
	}

	if enterVar == -1 && !phase1 {
		bestGain := 10.0 * primalTol
		for k := range tot {
			st := ws.status[k]
			if st != statusAtLower && st != statusAtUpper {
				continue
			}
			dj := ws.dj[k]
			dir := 1.0
			viol := -dj
			infeasBound := math.IsInf(ws.ub[k], 1)
			if st == statusAtUpper {
				dir = -1.0
				viol = dj
				infeasBound = math.IsInf(ws.lb[k], -1)
			}
			var span, noise float64
			if k < n {
				if !(viol > 1e-15) || infeasBound {
					continue
				}
				span = ws.ub[k] - ws.lb[k]
				noise = s.colDualNoiseTol(k, costSlice)
			} else {
				if !(viol > 0) {
					continue
				}
				var spOK bool
				span, spOK = s.workingRowSpan(k - n)
				if !spOK {
					continue
				}
				noise = phase2NoiseTol(k)
			}
			if span > 0 {
				if gain := viol * span; gain > bestGain && viol > noise {
					if bland {
						return k, dir, false
					}
					bestGain = gain
					enterVar = k
					enterDir = dir
				}
			}
		}
	}
	if enterVar == -1 && !phase1 {
		enterVar, enterDir = s.priceCompensatedPhase2Fallback(bland)
	}
	return enterVar, enterDir, false
}

func (s *LPSolver) primalSimplexStep(phase1, bland, inDualsFresh bool) (Status, float64, bool, bool) {
	ws := s.ws
	m := s.TotalRows()
	tot := ws.totVar
	if !s.basicBoundsValid || len(ws.basicLB) != m {
		s.syncBasicBounds()
	}

	enterVar, enterDir, nanFound := s.pricePrimalEnter(phase1, bland)
	if nanFound {
		return StatusNumericalError, 0, false, false
	}
	if enterVar == -1 {
		return StatusOptimal, 0, true, inDualsFresh
	}

	if ws.fColSparse {
		for _, i := range ws.fColIdx {
			ws.fCol[i] = 0
		}
		ws.fColIdx = ws.fColIdx[:0]
	} else {
		clear(ws.fCol)
	}
	ws.fColIdx = s.fillColumnSparse(enterVar, ws.fCol, ws.fColIdx)
	ws.fColIdx = ws.lu.FTRANSparseHintSpike(ws.fCol, ws.fColIdx, ws.fColIdx)
	ws.fColSparse = true

	var maxTheta float64
	if enterDir > 0 {
		maxTheta = ws.ub[enterVar] - ws.x[enterVar]
	} else {
		maxTheta = ws.x[enterVar] - ws.lb[enterVar]
	}
	leaveRow := -1
	leaveToUpper := false
	bestTheta := maxTheta
	bestPivot := 0.0
	bestLeaveVar := tot
	subTolBlocking := false

	tryLeave := func(row int, toUpper bool, theta, absD float64, bVar int) {
		better := theta < bestTheta-primalRatioTieTol
		if !better && math.Abs(theta-bestTheta) <= primalRatioTieTol {
			if bland {
				better = leaveRow == -1 || bVar < bestLeaveVar
			} else {
				better = absD > bestPivot
			}
		}
		if better {
			bestTheta = theta
			leaveRow = row
			leaveToUpper = toUpper
			bestPivot = absD
			bestLeaveVar = bVar
		}
	}

	basis := ws.basis[:m]
	xb := ws.xb[:m]
	basicLB := ws.basicLB[:m]
	basicUB := ws.basicUB[:m]
	basicTol := ws.basicTol[:m]
	fCol := ws.fCol[:m]

	evalRow := func(i int, minPiv float64) bool {
		bVar := basis[i]
		val := xb[i]
		lb, ub := basicLB[i], basicUB[i]
		d := enterDir * fCol[i]
		if math.IsNaN(d) {
			return false
		}

		if phase1 {
			tol := basicTol[i]
			if val < lb-tol {
				if d < -minPiv {
					if !math.IsInf(ub, 1) {
						tryLeave(i, true, (ub-val)/(-d), -d, bVar)
					} else {
						tryLeave(i, false, (lb-val)/(-d), -d, bVar)
					}
				} else if d < 0 {
					subTolBlocking = true
				}
				return true
			} else if val > ub+tol {
				if d > minPiv {
					if !math.IsInf(lb, -1) {
						tryLeave(i, false, (val-lb)/d, d, bVar)
					} else {
						tryLeave(i, true, (val-ub)/d, d, bVar)
					}
				} else if d > 0 {
					subTolBlocking = true
				}
				return true
			}
		}

		if d > minPiv && !math.IsInf(lb, -1) {
			tryLeave(i, false, max(0.0, val-lb)/d, d, bVar)
		} else if d < -minPiv && !math.IsInf(ub, 1) {
			tryLeave(i, true, max(0.0, ub-val)/(-d), -d, bVar)
		} else if (d > 0 && !math.IsInf(lb, -1)) || (d < 0 && !math.IsInf(ub, 1)) {
			subTolBlocking = true
		}
		return true
	}

	for _, i := range ws.fColIdx {
		if uint(i) < uint(m) && !evalRow(i, pivotTol) {
			return StatusNumericalError, 0, false, false
		}
	}

	// Fall back to exact dense FTRAN on unbounded-ray candidates, wide bound flips,
	// empty sparse support, sub-tolerance blocking entries, or small pivots so sub-drop-tolerance entries are never missed.
	needExactFTRAN := (leaveRow == -1 && (math.IsInf(maxTheta, 1) || maxTheta > 1e6 || len(ws.fColIdx) == 0 || subTolBlocking)) ||
		(leaveRow != -1 && math.Abs(fCol[leaveRow]) < 1e-6)
	if needExactFTRAN {
		for _, i := range ws.fColIdx {
			if uint(i) < uint(m) {
				fCol[i] = 0
			}
		}
		ws.fColIdx = ws.fColIdx[:0]
		ws.fColSparse = false
		s.fillColumn(enterVar, ws.fCol)
		ws.lu.FTRANExact(ws.fCol)
		leaveRow = -1
		leaveToUpper = false
		bestTheta = maxTheta
		bestPivot = 0.0
		bestLeaveVar = tot
		subTolBlocking = false
		for i := range m {
			if !evalRow(i, pivotTol) {
				return StatusNumericalError, 0, false, false
			}
		}
	}

	trySubTolPivot := func() bool {
		// Re-scan exact FTRAN entries down to 1e-13 when exact basis factorization
		// still finds a blocking sub-pivotTol coefficient on a badly scaled row.
		const subPivotTol = 1e-13
		bestTheta = maxTheta
		bestPivot = 0.0
		bestLeaveVar = tot
		subTolBlocking = false
		for i := range m {
			if !evalRow(i, subPivotTol) {
				return false
			}
		}
		return true
	}

	if leaveRow == -1 {
		if math.IsInf(maxTheta, 1) {
			if phase1 || subTolBlocking {
				if ws.lu.numUpdates > 0 {
					if err := s.factorizeBasis(); err != nil {
						return StatusNumericalError, 0, false, false
					}
					s.computePrimalValues()
					return StatusNotSolved, 0, false, false
				}
				if !phase1 && subTolBlocking {
					if verified, exactKnown := verifyExactUnboundedEdge(s, enterVar, enterDir); exactKnown && verified {
						return StatusUnbounded, 0, true, inDualsFresh
					}
				}
				if subTolBlocking {
					if !trySubTolPivot() {
						return StatusNumericalError, 0, false, false
					}
				}
				if leaveRow == -1 {
					// An improving phase-1 ray or a phase-2 ray with sub-tolerance blocking pivots
					// is not a valid certificate of infeasibility or unboundedness.
					return StatusNumericalError, 0, false, false
				}
			} else {
				if ws.lu.numUpdates == 0 && !s.verifyUnboundedRay(enterVar, enterDir, ws.fCol) {
					return StatusNumericalError, 0, false, false
				}
				return StatusUnbounded, 0, true, inDualsFresh
			}
		}
	}
	if leaveRow == -1 {
		step := enterDir * maxTheta
		if subTolBlocking {
			violates := false
			for i := range m {
				val := xb[i]
				nv := val - fCol[i]*step
				tol := basicTol[i]
				lb, ub := basicLB[i], basicUB[i]
				if math.IsNaN(nv) {
					violates = true
					break
				}
				if phase1 {
					if val < lb-tol {
						if !math.IsInf(ub, 1) {
							violates = nv > ub+tol
						} else {
							violates = nv > lb+tol
						}
					} else if val > ub+tol {
						if !math.IsInf(lb, -1) {
							violates = nv < lb-tol
						} else {
							violates = nv < ub-tol
						}
					} else {
						violates = (!math.IsInf(lb, -1) && nv < lb-tol) || (!math.IsInf(ub, 1) && nv > ub+tol)
					}
				} else {
					violates = (!math.IsInf(lb, -1) && nv < lb-tol) || (!math.IsInf(ub, 1) && nv > ub+tol)
				}
				if violates {
					break
				}
			}
			if violates {
				if ws.lu.numUpdates > 0 {
					if err := s.factorizeBasis(); err != nil {
						return StatusNumericalError, 0, false, false
					}
					s.computePrimalValues()
					return StatusNotSolved, 0, false, false
				}
				if !trySubTolPivot() {
					return StatusNumericalError, 0, false, false
				}
				if leaveRow == -1 {
					return StatusNumericalError, 0, false, false
				}
			}
		}
	}
	if leaveRow == -1 {
		step := enterDir * maxTheta
		phase1SignChanged := false
		if ws.fColSparse {
			for _, i := range ws.fColIdx {
				if uint(i) < uint(m) {
					xb[i] -= fCol[i] * step
					bVar := basis[i]
					ws.x[bVar] = xb[i]
					if phase1 && !phase1SignChanged {
						if math.IsNaN(xb[i]) || phase1VarCost(xb[i], basicLB[i], basicUB[i], basicTol[i]) != ws.workCost[bVar] {
							phase1SignChanged = true
						}
					}
				}
			}
		} else {
			for i := range m {
				xb[i] -= fCol[i] * step
				bVar := basis[i]
				ws.x[bVar] = xb[i]
				if phase1 && !phase1SignChanged {
					if math.IsNaN(xb[i]) || phase1VarCost(xb[i], basicLB[i], basicUB[i], basicTol[i]) != ws.workCost[bVar] {
						phase1SignChanged = true
					}
				}
			}
		}
		if enterDir > 0 {
			ws.status[enterVar] = statusAtUpper
			ws.x[enterVar] = ws.ub[enterVar]
		} else {
			ws.status[enterVar] = statusAtLower
			ws.x[enterVar] = ws.lb[enterVar]
		}
		if phase1SignChanged {
			return StatusNotSolved, maxTheta, false, false
		}
		return StatusNotSolved, maxTheta, true, inDualsFresh
	}

	// Refactor an updated basis before accepting a tiny absolute or spike-relative pivot
	// so Forrest-Tomlin roundoff dust cannot swap a linearly dependent column into the basis.
	if ws.lu.numUpdates > 0 {
		absPiv := math.Abs(fCol[leaveRow])
		staleSmallPiv := absPiv < refactorSmallPivotTol
		if !staleSmallPiv {
			maxFCol := absPiv
			if ws.fColSparse {
				for _, i := range ws.fColIdx {
					if uint(i) < uint(m) {
						if av := math.Abs(fCol[i]); av > maxFCol {
							maxFCol = av
						}
					}
				}
			} else {
				for i := range m {
					if av := math.Abs(fCol[i]); av > maxFCol {
						maxFCol = av
					}
				}
			}
			staleSmallPiv = absPiv < refactorRelPivotTol*maxFCol
		}
		if staleSmallPiv {
			if err := s.factorizeBasis(); err != nil {
				return StatusNumericalError, 0, false, false
			}
			s.computePrimalValues()
			return StatusNotSolved, 0, false, false
		}
	}

	step := enterDir * bestTheta
	newEnterVal := ws.x[enterVar] + step
	leaveVar := basis[leaveRow]
	piv := fCol[leaveRow]
	oldLeaveCost := 0.0
	if phase1 {
		oldLeaveCost = ws.workCost[leaveVar]
	}
	dualStep := ws.dj[enterVar] / piv

	var (
		resetDevexAfter bool
		gammaExact      float64
	)
	if s.devexActive {
		gammaExact = s.computeDevexGammaExact(enterVar)
		wq := clampDevexWeight(ws.devexWeight[enterVar])
		pivotLimit := max(minDevexPivotLimit, 2*m)
		if s.devexPivotsSinceReset >= pivotLimit || !(gammaExact >= 0.125*wq && gammaExact <= 9.0*wq) {
			resetDevexAfter = true
		}
	}

	s.ComputeTableauRow(leaveRow)
	if ws.lu.numUpdates > 0 && math.Abs(ws.tabRow[enterVar]-piv) > 1e-5*max(1.0, math.Abs(piv)) {
		if err := s.factorizeBasis(); err != nil {
			return StatusNumericalError, 0, false, false
		}
		s.computePrimalValues()
		return StatusNotSolved, 0, false, false
	}
	if s.devexActive && !resetDevexAfter {
		s.updateDevexWeights(enterVar, leaveVar, gammaExact, 1.0/piv)
		s.devexPivotsSinceReset++
	}

	phase1SignChanged := false
	if ws.fColSparse {
		for _, i := range ws.fColIdx {
			if i != leaveRow && uint(i) < uint(m) {
				xb[i] -= fCol[i] * step
				bVar := basis[i]
				ws.x[bVar] = xb[i]
				if phase1 && !phase1SignChanged {
					if math.IsNaN(xb[i]) || phase1VarCost(xb[i], basicLB[i], basicUB[i], basicTol[i]) != ws.workCost[bVar] {
						phase1SignChanged = true
					}
				}
			}
		}
		xb[leaveRow] = newEnterVal
	} else {
		for i := range m {
			if i == leaveRow {
				xb[i] = newEnterVal
				ws.x[enterVar] = newEnterVal
				continue
			}
			xb[i] -= fCol[i] * step
			bVar := basis[i]
			ws.x[bVar] = xb[i]
			if phase1 && !phase1SignChanged {
				if math.IsNaN(xb[i]) || phase1VarCost(xb[i], basicLB[i], basicUB[i], basicTol[i]) != ws.workCost[bVar] {
					phase1SignChanged = true
				}
			}
		}
	}

	if ws.lb[leaveVar] == ws.ub[leaveVar] {
		ws.status[leaveVar] = statusFixed
		ws.x[leaveVar] = ws.lb[leaveVar]
	} else if leaveToUpper {
		ws.status[leaveVar] = statusAtUpper
		ws.x[leaveVar] = ws.ub[leaveVar]
	} else {
		ws.status[leaveVar] = statusAtLower
		ws.x[leaveVar] = ws.lb[leaveVar]
	}

	enterTol := s.feasTol(enterVar)
	enterInfeas := phase1 && (math.IsNaN(newEnterVal) || phase1VarCost(newEnterVal, ws.lb[enterVar], ws.ub[enterVar], enterTol) != 0)

	ws.x[enterVar] = newEnterVal
	basis[leaveRow] = enterVar
	basicLB[leaveRow] = ws.lb[enterVar]
	basicUB[leaveRow] = ws.ub[enterVar]
	basicTol[leaveRow] = enterTol
	ws.basicRow[leaveVar] = -1
	ws.basicRow[enterVar] = leaveRow
	ws.status[enterVar] = statusBasic

	var pushErr error
	if ws.lu.spikeValid {
		pushErr = ws.lu.PushFTSpike(leaveRow)
	} else if ws.fColSparse {
		pushErr = ws.lu.PushEtaSparse(leaveRow, ws.fCol, ws.fColIdx)
	} else {
		pushErr = ws.lu.PushEta(leaveRow, ws.fCol)
	}
	if pushErr != nil {
		if err := s.factorizeBasis(); err != nil {
			return StatusNumericalError, bestTheta, false, false
		}
		s.computePrimalValues()
	}
	if resetDevexAfter {
		s.resetDevexFramework(true)
	}
	if pushErr != nil || phase1SignChanged || enterInfeas || isNonFinite(dualStep) {
		return StatusNotSolved, bestTheta, false, false
	}
	s.applyPrimalDualUpdate(phase1, enterVar, leaveVar, oldLeaveCost, dualStep)
	return StatusNotSolved, bestTheta, true, false
}

func evalColDualDot(c0 float64, rows []int, vals, y0, dy1, dy2Abs []float64) (dj, eb, dy2Scaled, yDotScaled float64, ok bool) {
	if len(vals) < len(rows) {
		return 0, 0, 0, 0, false
	}
	vals = vals[:len(rows)]
	var acc dot2Acc
	acc.addVal(c0)
	dy2Raw := 0.0
	yDotRaw := 0.0
	if dy1 == nil && dy2Abs == nil {
		for idx, r := range rows {
			if uint(r) >= uint(len(y0)) {
				continue
			}
			yr := y0[r]
			if yr == 0 {
				continue
			}
			a := vals[idx]
			acc.addProd(-yr, a)
			yDotRaw += math.Abs(yr * a)
		}
	} else {
		if dy1 != nil {
			if len(dy1) < len(y0) {
				return 0, 0, 0, 0, false
			}
			dy1 = dy1[:len(y0)]
		}
		if dy2Abs != nil {
			if len(dy2Abs) < len(y0) {
				return 0, 0, 0, 0, false
			}
			dy2Abs = dy2Abs[:len(y0)]
		}
		for idx, r := range rows {
			if uint(r) >= uint(len(y0)) {
				continue
			}
			yr := y0[r]
			d1 := 0.0
			if dy1 != nil {
				d1 = dy1[r]
			}
			d2 := 0.0
			if dy2Abs != nil {
				d2 = dy2Abs[r]
			}
			if yr == 0 && d1 == 0 && d2 == 0 {
				continue
			}
			a := vals[idx]
			if yr != 0 {
				acc.addProd(-yr, a)
			}
			if d1 != 0 {
				acc.addProd(-d1, a)
			}
			aa := math.Abs(a)
			if d2 != 0 {
				dy2Raw += d2 * aa
			}
			yDotRaw += (math.Abs(yr) + math.Abs(d1)) * aa
		}
	}
	v, errB, accOK := acc.result()
	if accOK && !isNonFinite(dy2Raw) && !isNonFinite(yDotRaw) {
		return v, errB, dy2Raw * 0x1p-32, yDotRaw * 0x1p-32, true
	}
	return evalColDualDotWide(c0, rows, vals, y0, dy1, dy2Abs)
}

// evalColDualDotWide isolates wideDotAcc stack allocation off the fast-path evalColDualDot frame.
//
//go:noinline
func evalColDualDotWide(c0 float64, rows []int, vals, y0, dy1, dy2Abs []float64) (dj, eb, dy2Scaled, yDotScaled float64, ok bool) {
	const shift = 32
	nCols := len(rows)
	if len(vals) < nCols {
		return 0, 0, 0, 0, false
	}
	if math.IsNaN(c0) || math.IsInf(c0, 0) {
		return 0, 0, 0, 0, false
	}
	rows = rows[:nCols]
	vals = vals[:nCols]
	maxExp := 0
	if c0 != 0 {
		_, ce := math.Frexp(math.Abs(c0))
		if ce > maxExp {
			maxExp = ce
		}
	}
	var w wideDotAcc
	w.addVal(c0)
	hiL1 := 0.0
	midL1 := 0.0
	if c0 != 0 {
		_, ce := math.Frexp(math.Abs(c0))
		if ce > wideExpCutoff {
			hiL1 += math.Ldexp(math.Abs(c0), -wideHiShift)
		} else {
			midL1 += math.Abs(c0)
		}
	}
	for idx := range nCols {
		r := rows[idx]
		if uint(r) >= uint(len(y0)) {
			continue
		}
		a := vals[idx]
		y0r := y0[r]
		if math.IsNaN(a) || math.IsInf(a, 0) || math.IsNaN(y0r) || math.IsInf(y0r, 0) {
			return 0, 0, 0, 0, false
		}
		w.addProd(-y0r, a)
		aa := math.Abs(a)
		if aa != 0 && y0r != 0 {
			_, ea := math.Frexp(aa)
			_, ey := math.Frexp(math.Abs(y0r))
			if ea+ey > maxExp {
				maxExp = ea + ey
			}
			if ea+ey > wideExpCutoff {
				hiL1 += math.Ldexp(math.Abs(y0r), -wideHalfShift) * math.Ldexp(aa, -wideHalfShift)
			} else {
				midL1 += math.Abs(y0r) * aa
			}
		}
		if dy1 != nil && dy1[r] != 0 {
			if math.IsNaN(dy1[r]) || math.IsInf(dy1[r], 0) {
				return 0, 0, 0, 0, false
			}
			w.addProd(-dy1[r], a)
			if aa != 0 {
				_, ea := math.Frexp(aa)
				_, ed := math.Frexp(math.Abs(dy1[r]))
				if ea+ed > maxExp {
					maxExp = ea + ed
				}
				if ea+ed > wideExpCutoff {
					hiL1 += math.Ldexp(math.Abs(dy1[r]), -wideHalfShift) * math.Ldexp(aa, -wideHalfShift)
				} else {
					midL1 += math.Abs(dy1[r]) * aa
				}
			}
		}
		if dy2Abs != nil && dy2Abs[r] != 0 && aa != 0 {
			if math.IsNaN(dy2Abs[r]) || math.IsInf(dy2Abs[r], 0) {
				return 0, 0, 0, 0, false
			}
			_, ea := math.Frexp(aa)
			_, ed2 := math.Frexp(dy2Abs[r])
			if ea+ed2 > maxExp {
				maxExp = ea + ed2
			}
		}
	}
	if w.nonFin {
		return 0, 0, 0, 0, false
	}
	dj = w.finish(math.NaN())
	if math.IsNaN(dj) || math.IsInf(dj, 0) {
		return 0, 0, 0, 0, false
	}
	dynShift := max(shift, maxExp-wideExpCutoff)
	s1 := dynShift / 2
	s2 := dynShift - s1
	dy2Dyn := 0.0
	yDotDyn := 0.0
	for idx := range nCols {
		r := rows[idx]
		if uint(r) >= uint(len(y0)) {
			continue
		}
		aas := math.Ldexp(math.Abs(vals[idx]), -s1)
		if aas == 0 {
			continue
		}
		yrS := math.Ldexp(math.Abs(y0[r]), -s2)
		if dy1 != nil && dy1[r] != 0 {
			yrS += math.Ldexp(math.Abs(dy1[r]), -s2)
		}
		yDotDyn += yrS * aas
		if dy2Abs != nil && dy2Abs[r] != 0 {
			dy2Dyn += math.Ldexp(dy2Abs[r], -s2) * aas
		}
	}
	if math.IsNaN(dy2Dyn) || math.IsInf(dy2Dyn, 0) || math.IsNaN(yDotDyn) || math.IsInf(yDotDyn, 0) {
		return 0, 0, 0, 0, false
	}
	const maxScCap = 0x1p1020
	dy2Scaled = min(maxScCap, math.Ldexp(dy2Dyn, dynShift-shift))
	yDotScaled = min(maxScCap, math.Ldexp(yDotDyn, dynShift-shift))
	ebFactor := float64(len(rows)+2) * 0x1p-103
	ebHi := math.Ldexp(ebFactor*hiL1, wideHiShift)
	ebMid := ebFactor * midL1
	if math.IsInf(ebHi, 1) || math.IsInf(ebHi+ebMid, 1) {
		eb = maxScCap
	} else {
		eb = ebHi + ebMid
	}
	return dj, eb, dy2Scaled, yDotScaled, true
}

// combineDualNoiseTol stays within the Go inline budget (cost <= 80) for dual residual checks.
func combineDualNoiseTol(eb, dy2Scaled, yDotScaled, maxBasisDualRel, mult float64) float64 {
	tail := mult * (dy2Scaled + maxBasisDualRel*yDotScaled) * 0x1p32
	if tail == math.Inf(1) {
		return math.MaxFloat64
	}
	res := eb + tail
	if res == math.Inf(1) {
		return math.MaxFloat64
	}
	return res
}

func (s *LPSolver) computeWorkingDualRefinement(cost []float64) (y0, dy1, dy2Abs []float64, ok bool) {
	p := s.mat
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	tot := ws.totVar
	if m == 0 || len(ws.y) < m || len(cost) < tot {
		return nil, nil, nil, false
	}
	y0 = ensureBuf(&ws.dualRefY0, m, false)
	copy(y0, ws.y[:m])
	if slices.ContainsFunc(y0, isNonFinite) {
		return nil, nil, nil, false
	}
	if !s.luValid || !ws.lu.valid {
		return y0, nil, nil, true
	}
	dy1 = ensureBuf(&ws.dualRefDY1, m, true)
	dy2Abs = ensureBuf(&ws.dualRefDY2, m, true)

	basis := ws.basis[:m]
	noExtra := len(s.extraRows) == 0
	var slackRow [1]int
	slackVal := [1]float64{1.0}
	evalBasicResiduals := func(useDY1 bool, dst []float64) (anyNonZero, anyErr, valid bool) {
		var curDY1 []float64
		if useDY1 {
			curDY1 = dy1
		}
		for q, bCol := range basis {
			var rSlice []int
			var vSlice []float64
			if bCol >= n {
				r := bCol - n
				if uint(r) >= uint(m) {
					return false, false, false
				}
				cb := cost[bCol]
				if cb == 0 && (curDY1 == nil || curDY1[r] == 0) {
					v := -y0[r]
					dst[q] = v
					if v != 0 {
						anyNonZero = true
					}
					continue
				}
				slackRow[0] = r
				rSlice = slackRow[:]
				vSlice = slackVal[:]
			} else if noExtra {
				st, en := p.colPtr[bCol], p.colPtr[bCol+1]
				rSlice = p.rowIdx[st:en]
				vSlice = p.colVal[st:en]
			} else {
				ws.dualRefRows, ws.dualRefVals = s.appendBasisColumn(bCol, ws.dualRefRows[:0], ws.dualRefVals[:0])
				rSlice = ws.dualRefRows
				vSlice = ws.dualRefVals
			}
			v, eb, _, _, dotOK := evalColDualDot(cost[bCol], rSlice, vSlice, y0, curDY1, nil)
			if !dotOK {
				return false, false, false
			}
			dst[q] = v
			if v != 0 {
				anyNonZero = true
			}
			if eb != 0 {
				anyErr = true
			}
		}
		return anyNonZero, anyErr, true
	}

	anyR1, anyEB1, okR1 := evalBasicResiduals(false, dy1)
	if !okR1 || (!anyR1 && !anyEB1) {
		return y0, nil, nil, true
	}
	if anyR1 {
		ws.lu.BTRANExact(dy1)
		if slices.ContainsFunc(dy1, isNonFinite) {
			return y0, nil, nil, true
		}
		dy2 := ensureBuf(&ws.dualRefTmp, m, true)
		anyR2, _, okR2 := evalBasicResiduals(true, dy2)
		if okR2 && anyR2 {
			ws.lu.BTRANExact(dy2)
			for i, v := range dy2 {
				if !isNonFinite(v) {
					dy2Abs[i] = math.Abs(v)
				}
			}
		}
	}
	parent, compSize, compMaxDual := s.computeBasisCompDualScale(y0, dy1)
	for i := range m {
		root := parent[i]
		rowScaleFloor := float64(compSize[root]+2) * 0x1p-102
		if ddFloor := rowScaleFloor * compMaxDual[root]; dy2Abs[i] < ddFloor {
			dy2Abs[i] = ddFloor
		}
	}
	return y0, dy1, dy2Abs, true
}

func (s *LPSolver) computeBasisCompDualScale(y0, dy1 []float64) (parent, compSize []int, compMaxDual []float64) {
	p := s.mat
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	basis := ws.basis[:m]
	noExtra := len(s.extraRows) == 0

	parent = ensureBuf(&ws.dualRefParent, m, false)
	compSize = ensureBuf(&ws.dualRefComp, m, false)
	for i := range m {
		parent[i] = i
		compSize[i] = 1
	}
	for _, bCol := range basis {
		if bCol >= n {
			continue
		}
		var rSlice []int
		var vSlice []float64
		if noExtra {
			st, en := p.colPtr[bCol], p.colPtr[bCol+1]
			rSlice = p.rowIdx[st:en]
			vSlice = p.colVal[st:en]
		} else {
			ws.dualRefRows, ws.dualRefVals = s.appendBasisColumn(bCol, ws.dualRefRows[:0], ws.dualRefVals[:0])
			rSlice = ws.dualRefRows
			vSlice = ws.dualRefVals
		}
		ra := -1
		for idx, r := range rSlice {
			if uint(r) >= uint(m) || vSlice[idx] == 0 {
				continue
			}
			rb := r
			for parent[rb] != rb {
				parent[rb] = parent[parent[rb]]
				rb = parent[rb]
			}
			if ra == -1 {
				ra = rb
				continue
			}
			if ra == rb {
				continue
			}
			if compSize[ra] < compSize[rb] {
				parent[ra] = rb
				compSize[rb] += compSize[ra]
				ra = rb
			} else {
				parent[rb] = ra
				compSize[ra] += compSize[rb]
			}
		}
	}
	compMaxDual = ensureBuf(&ws.dualRefMax, m, true)
	for i := range m {
		ay := math.Abs(y0[i])
		if dy1 != nil {
			ay += math.Abs(dy1[i])
		}
		root := i
		for parent[root] != root {
			parent[root] = parent[parent[root]]
			root = parent[root]
		}
		parent[i] = root
		if ay > compMaxDual[root] {
			compMaxDual[root] = ay
		}
	}
	return parent, compSize, compMaxDual
}

func (s *LPSolver) basisColCompDualSc(
	bCol int,
	origSpace bool,
	parent, compSize []int,
	compMaxDual []float64,
) (compScaleSc float64, compSz int) {
	if bCol < 0 {
		return 0, 0
	}
	m := s.TotalRows()
	p := s.mat
	if origSpace {
		p = s.prob
	}
	n := p.numVars
	scalePair := func(dualMax, norm float64) float64 {
		if dualMax <= 0 || norm <= 0 {
			return 0
		}
		var sc float64
		if dualMax < 1.0 && norm > 1.0 {
			sc = (dualMax * norm) * 0x1p-32
		} else {
			sc = (dualMax * 0x1p-32) * norm
		}
		if isNonFinite(sc) {
			return 0
		}
		return sc
	}
	if bCol >= n {
		r := bCol - n
		if uint(r) >= uint(m) {
			return 0, 0
		}
		root := parent[r]
		mult := 1.0
		if origSpace && s.scaled {
			mult = s.objScale * s.rowScaleOf(r)
		}
		return scalePair(compMaxDual[root], mult), compSize[root]
	}
	root := -1
	scaledNorm := 0.0
	accumRow := func(r int, raw float64) {
		if uint(r) >= uint(m) {
			return
		}
		v := math.Abs(raw)
		if v == 0 {
			return
		}
		if root == -1 {
			root = parent[r]
		}
		if origSpace && s.scaled {
			v *= s.objScale * s.rowScaleOf(r)
		}
		scaledNorm += v
	}
	st, en := p.colPtr[bCol], p.colPtr[bCol+1]
	rSlice := p.rowIdx[st:en]
	vSlice := p.colVal[st:en]
	for idx, r := range rSlice {
		accumRow(r, vSlice[idx])
	}
	baseM := p.numConstraints
	for e, dr := range s.extraRows {
		vals := dr.Val
		if origSpace && s.scaled && dr.OrigVal != nil {
			vals = dr.OrigVal
		}
		for k, c := range dr.ColIdx {
			if c == bCol && k < len(vals) {
				accumRow(baseM+e, vals[k])
				break
			}
		}
	}
	if root == -1 || isNonFinite(scaledNorm) {
		return 0, 0
	}
	return scalePair(compMaxDual[root], scaledNorm), compSize[root]
}

// basisDualResidualRel bounds the relative dual residual for a basic variable while
// discounting sub-roundoff noise covered by dy2Sc or the connected-component dual floor.
func basisDualResidualRel(numSc, dy2Sc, denSc, compScaleSc float64, compSz int) float64 {
	if numSc <= 0 {
		return 0
	}
	excessSc := numSc
	if dy2Sc > 0 {
		if numSc <= 2.0*dy2Sc {
			return 0
		}
		excessSc = numSc - dy2Sc
	}
	if compScaleSc > 0 {
		compFloorSc := float64(compSz+2) * 0x1p-90 * compScaleSc
		if excessSc <= compFloorSc {
			if compScaleSc > denSc {
				denSc = compScaleSc
			}
			return excessSc / denSc
		}
	}
	if dy2Sc > denSc {
		denSc = dy2Sc
	}
	if denSc <= 0 {
		return 1.0
	}
	return excessSc / denSc
}

func (s *LPSolver) evalBasisDualRel(
	bCol int,
	origSpace bool,
	numSc, dy2ColSc, denSc float64,
	yWork, dy1Work []float64,
	compBuilt *bool,
) float64 {
	if numSc <= 0 || (dy2ColSc > 0 && numSc <= 2.0*dy2ColSc) {
		return 0
	}
	if denSc > 0 && numSc <= 1e-12*denSc {
		return numSc / denSc
	}
	m := s.TotalRows()
	if !*compBuilt {
		s.computeBasisCompDualScale(yWork, dy1Work)
		*compBuilt = true
	}
	ws := s.ws
	compScaleSc, compSz := s.basisColCompDualSc(bCol, origSpace, ws.dualRefParent[:m], ws.dualRefComp[:m], ws.dualRefMax[:m])
	return basisDualResidualRel(numSc, dy2ColSc, denSc, compScaleSc, compSz)
}

func (s *LPSolver) buildExtraColBuckets(orig bool) (colOff, rows []int, vals []float64) {
	if len(s.extraRows) == 0 {
		return nil, nil, nil
	}
	if !orig || !s.scaled {
		s.ensureExtraCSC()
		if len(s.extraColVal) == 0 {
			return nil, nil, nil
		}
		return s.extraColPtr, s.extraRowIdx, s.extraColVal
	}
	n := s.prob.numVars
	baseM := s.prob.numConstraints
	colOff = make([]int, n+1)
	total := 0
	for _, dr := range s.extraRows {
		for _, c := range dr.ColIdx {
			if uint(c) < uint(n) {
				colOff[c+1]++
				total++
			}
		}
	}
	if total == 0 {
		return nil, nil, nil
	}
	for j := 1; j <= n; j++ {
		colOff[j] += colOff[j-1]
	}
	rows = make([]int, total)
	vals = make([]float64, total)
	pos := slices.Clone(colOff[:n])
	for e, dr := range s.extraRows {
		rv := dr.Val
		if orig && s.scaled && dr.OrigVal != nil {
			rv = dr.OrigVal
		}
		rowIdx := baseM + e
		for k, c := range dr.ColIdx {
			if uint(c) < uint(n) {
				idx := pos[c]
				rows[idx] = rowIdx
				vals[idx] = rv[k]
				pos[c] = idx + 1
			}
		}
	}
	return colOff, rows, vals
}

func (s *LPSolver) computeRefinedWorkingPricing(cost []float64) (djC, djE, dy2Sc, yDotSc []float64, maxBasisDualRel float64, ok bool) {
	p := s.mat
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	tot := ws.totVar
	y0, dy1, dy2Abs, refOK := s.computeWorkingDualRefinement(cost)
	if !refOK {
		return nil, nil, nil, nil, 0, false
	}
	djC = make([]float64, tot)
	djE = make([]float64, tot)
	dy2Sc = make([]float64, tot)
	yDotSc = make([]float64, tot)

	exOff, exRows, exVals := s.buildExtraColBuckets(false)
	var colRows []int
	var colVals []float64
	for j := range n {
		st, en := p.colPtr[j], p.colPtr[j+1]
		colRows = append(colRows[:0], p.rowIdx[st:en]...)
		colVals = append(colVals[:0], p.colVal[st:en]...)
		if exOff != nil {
			es, ee := exOff[j], exOff[j+1]
			colRows = append(colRows, exRows[es:ee]...)
			colVals = append(colVals, exVals[es:ee]...)
		}
		v, eb, d2s, yds, dotOK := evalColDualDot(cost[j], colRows, colVals, y0, dy1, dy2Abs)
		if !dotOK {
			return nil, nil, nil, nil, 0, false
		}
		djC[j] = v
		djE[j] = eb
		dy2Sc[j] = d2s
		yDotSc[j] = yds
	}
	for r := range m {
		k := n + r
		colRows = append(colRows[:0], r)
		colVals = append(colVals[:0], 1.0)
		v, eb, d2s, yds, dotOK := evalColDualDot(cost[k], colRows, colVals, y0, dy1, dy2Abs)
		if !dotOK {
			return nil, nil, nil, nil, 0, false
		}
		djC[k] = v
		djE[k] = eb
		dy2Sc[k] = d2s
		yDotSc[k] = yds
	}
	compBuilt := dy1 != nil
	for _, bCol := range ws.basis[:m] {
		if uint(bCol) >= uint(tot) {
			continue
		}
		denSc := yDotSc[bCol] + math.Ldexp(math.Abs(cost[bCol]), -32)
		numSc := math.Ldexp(math.Abs(djC[bCol])+djE[bCol], -32)
		if rel := s.evalBasisDualRel(bCol, false, numSc, dy2Sc[bCol], denSc, y0, dy1, &compBuilt); rel > maxBasisDualRel {
			maxBasisDualRel = rel
		}
	}
	return djC, djE, dy2Sc, yDotSc, maxBasisDualRel, true
}

func (s *LPSolver) evalRefinedCol(
	k int,
	cost []float64,
	exOff, exRows []int,
	exVals, y0, dy1, dy2Abs []float64,
) (dj, eb, dy2Sc, yDotSc float64, ok bool) {
	p := s.mat
	n := p.numVars
	if k >= n {
		var sRow [1]int
		sVal := [1]float64{1.0}
		sRow[0] = k - n
		return evalColDualDot(cost[k], sRow[:], sVal[:], y0, dy1, dy2Abs)
	}
	st, en := p.colPtr[k], p.colPtr[k+1]
	if exOff == nil {
		return evalColDualDot(cost[k], p.rowIdx[st:en], p.colVal[st:en], y0, dy1, dy2Abs)
	}
	ws := s.ws
	es, ee := exOff[k], exOff[k+1]
	if es == ee {
		return evalColDualDot(cost[k], p.rowIdx[st:en], p.colVal[st:en], y0, dy1, dy2Abs)
	}
	ws.dualRefRows = append(append(ws.dualRefRows[:0], p.rowIdx[st:en]...), exRows[es:ee]...)
	ws.dualRefVals = append(append(ws.dualRefVals[:0], p.colVal[st:en]...), exVals[es:ee]...)
	return evalColDualDot(cost[k], ws.dualRefRows, ws.dualRefVals, y0, dy1, dy2Abs)
}

func (s *LPSolver) hasImprovingUnboundedColumn(cost []float64) bool {
	if !s.hasInfiniteStructuralBound() {
		return false
	}
	ws := s.ws
	n := s.mat.numVars
	m := s.TotalRows()
	tot := ws.totVar
	status := ws.status[:tot]
	anyCand := false
	for k, st := range status {
		if st == statusBasic || st == statusFixed {
			continue
		}
		if (st == statusAtLower && math.IsInf(ws.ub[k], 1)) ||
			(st == statusAtUpper && math.IsInf(ws.lb[k], -1)) ||
			st == statusSuperBasic {
			anyCand = true
			break
		}
	}
	if !anyCand {
		return false
	}
	y0, dy1, dy2Abs, ok := s.computeWorkingDualRefinement(cost)
	if !ok {
		return true
	}
	exOff, exRows, exVals := s.buildExtraColBuckets(false)
	maxBasisDualRel := 0.0
	compBuilt := dy1 != nil
	for _, bCol := range ws.basis[:m] {
		if uint(bCol) >= uint(tot) {
			continue
		}
		v, eb, d2s, yds, dotOK := s.evalRefinedCol(bCol, cost, exOff, exRows, exVals, y0, dy1, dy2Abs)
		if !dotOK {
			return true
		}
		denSc := yds + math.Ldexp(math.Abs(cost[bCol]), -32)
		numSc := math.Ldexp(math.Abs(v)+eb, -32)
		if rel := s.evalBasisDualRel(bCol, false, numSc, d2s, denSc, y0, dy1, &compBuilt); rel > maxBasisDualRel {
			maxBasisDualRel = rel
		}
	}
	for k, st := range status {
		if st == statusBasic || st == statusFixed {
			continue
		}
		switch st {
		case statusAtLower:
			if !math.IsInf(ws.ub[k], 1) {
				continue
			}
			dj, eb, d2s, yds, dotOK := s.evalRefinedCol(k, cost, exOff, exRows, exVals, y0, dy1, dy2Abs)
			if !dotOK {
				return true
			}
			noiseTol := combineDualNoiseTol(eb, d2s, yds, maxBasisDualRel, dualNoisePriceMult)
			if -dj > noiseTol && (k < n || s.slackCanMoveUnbounded(k-n, true)) {
				return true
			}
		case statusAtUpper:
			if !math.IsInf(ws.lb[k], -1) {
				continue
			}
			dj, eb, d2s, yds, dotOK := s.evalRefinedCol(k, cost, exOff, exRows, exVals, y0, dy1, dy2Abs)
			if !dotOK {
				return true
			}
			noiseTol := combineDualNoiseTol(eb, d2s, yds, maxBasisDualRel, dualNoisePriceMult)
			if dj > noiseTol && (k < n || s.slackCanMoveUnbounded(k-n, false)) {
				return true
			}
		case statusSuperBasic:
			dj, eb, d2s, yds, dotOK := s.evalRefinedCol(k, cost, exOff, exRows, exVals, y0, dy1, dy2Abs)
			if !dotOK {
				return true
			}
			noiseTol := combineDualNoiseTol(eb, d2s, yds, maxBasisDualRel, dualNoisePriceMult)
			if math.Abs(dj) > noiseTol {
				return true
			}
		}
	}
	return false
}

func (s *LPSolver) priceCompensatedPhase2Fallback(bland bool) (int, float64) {
	ws := s.ws
	n := s.mat.numVars
	m := s.TotalRows()
	if n == 0 || m == 0 {
		return -1, 0
	}
	tot := ws.totVar
	cost := ws.cost[:tot]
	status := ws.status[:tot]

	djC, djE, dy2Sc, yDotSc, maxBasisDualRel, ok := s.computeRefinedWorkingPricing(cost)
	if !ok {
		return -1, 0
	}

	enterVar := -1
	enterDir := 0.0
	bestGain := 10.0 * primalTol
	bestInfAbs := 0.0
	hasInfCand := false

	for k := range tot {
		st := status[k]
		if st == statusBasic || st == statusFixed {
			continue
		}
		dj := djC[k]
		noiseTol := combineDualNoiseTol(djE[k], dy2Sc[k], yDotSc[k], maxBasisDualRel, dualNoisePriceMult)
		switch st {
		case statusAtLower:
			if math.IsInf(ws.ub[k], 1) {
				if -dj > noiseTol {
					if bland {
						return k, 1.0
					}
					if !hasInfCand || -dj > bestInfAbs {
						hasInfCand = true
						bestInfAbs = -dj
						enterVar = k
						enterDir = 1.0
					}
				}
				continue
			}
			if k < n {
				if span := ws.ub[k] - ws.lb[k]; span > 0 && -dj > noiseTol {
					if gain := (-dj - noiseTol) * span; gain > bestGain {
						if bland {
							return k, 1.0
						}
						if !hasInfCand {
							bestGain = gain
							enterVar = k
							enterDir = 1.0
						}
					}
				}
			}
		case statusAtUpper:
			if math.IsInf(ws.lb[k], -1) {
				if dj > noiseTol {
					if bland {
						return k, -1.0
					}
					if !hasInfCand || dj > bestInfAbs {
						hasInfCand = true
						bestInfAbs = dj
						enterVar = k
						enterDir = -1.0
					}
				}
				continue
			}
			if k < n {
				if span := ws.ub[k] - ws.lb[k]; span > 0 && dj > noiseTol {
					if gain := (dj - noiseTol) * span; gain > bestGain {
						if bland {
							return k, -1.0
						}
						if !hasInfCand {
							bestGain = gain
							enterVar = k
							enterDir = -1.0
						}
					}
				}
			}
		case statusSuperBasic:
			if math.Abs(dj) > noiseTol {
				dir := -1.0
				if dj < 0 {
					dir = 1.0
				}
				if bland {
					return k, dir
				}
				if !hasInfCand || math.Abs(dj) > bestInfAbs {
					hasInfCand = true
					bestInfAbs = math.Abs(dj)
					enterVar = k
					enterDir = dir
				}
			}
		}
	}
	return enterVar, enterDir
}

func (s *LPSolver) buildUnscaledEdgeRay(enterVar int, dir float64, fCol []float64) ([]float64, bool) {
	ws := s.ws
	n := s.prob.numVars
	m := s.TotalRows()
	if n == 0 || len(fCol) < m {
		return nil, false
	}
	ray := ensureBuf(&ws.refineBuf1, n, true)
	colSc := func(j int) float64 {
		if s.scaled && j < len(s.colScale) {
			return s.colScale[j]
		}
		return 1.0
	}
	if enterVar >= 0 && enterVar < n {
		ray[enterVar] = dir * colSc(enterVar)
	}
	for i := range m {
		bVar := ws.basis[i]
		if bVar >= 0 && bVar < n {
			fi := fCol[i]
			if isNonFinite(fi) {
				return nil, false
			}
			ray[bVar] = -dir * fi * colSc(bVar)
		}
	}
	anyNonZero := false
	for j, rj := range ray {
		if isNonFinite(rj) {
			return nil, false
		}
		if rj == 0 {
			continue
		}
		anyNonZero = true
		if rj > 0 && !math.IsInf(s.unscaledBound(j, true), 1) {
			return nil, false
		}
		if rj < 0 && !math.IsInf(s.unscaledBound(j, false), -1) {
			return nil, false
		}
	}
	if !anyNonZero {
		return nil, false
	}
	return ray, true
}

// fastCertifyUnboundedRay checks with zero heap allocations whether the concrete dyadic-rational
// float64 edge ray derived from (enterVar, enterDir, fCol) satisfies all variable bounds, row
// recession signs (including extra cut rows), and a strictly negative objective slope over Q via
// compensated dot2Acc outward enclosures. Returning false delegates cleanly to exact *big.Rat
// verification (verifyExactUnboundedEdge) so cancellation-sensitive or equality-tight bases never
// suffer false unboundedness.
func (s *LPSolver) fastCertifyUnboundedRay(enterVar int, enterDir float64, fCol []float64) bool {
	if enterDir == 0 || isNonFinite(enterDir) {
		return false
	}
	dirSign := 1.0
	if enterDir < 0 {
		dirSign = -1.0
	}
	ray, ok := s.buildUnscaledEdgeRay(enterVar, dirSign, fCol)
	if !ok {
		return false
	}
	p := s.prob
	for i := range p.numConstraints {
		st, en := p.rowPtr[i], p.rowPtr[i+1]
		var acc dot2Acc
		for k := st; k < en; k++ {
			a := p.rowVal[k]
			rj := ray[p.colIdx[k]]
			if a != 0 && rj != 0 {
				acc.addProd(a, rj)
			}
		}
		val, eb, ok := acc.result()
		if !ok {
			return false
		}
		exactZeroErr := eb == 0 && acc.errL1 == 0 && acc.lowCount == 0
		lo, hi := val-eb, val+eb
		if !exactZeroErr {
			lo = nextDown(lo)
			hi = nextUp(hi)
		}
		switch p.rowSense[i] {
		case LessEqual:
			if !(hi <= 0) {
				return false
			}
		case GreaterEqual:
			if !(lo >= 0) {
				return false
			}
		case Equal:
			if !exactZeroErr || val != 0 {
				return false
			}
		}
	}
	for _, dr := range s.extraRows {
		vals := dr.Val
		if s.scaled && dr.OrigVal != nil {
			vals = dr.OrigVal
		}
		if len(vals) < len(dr.ColIdx) {
			return false
		}
		var acc dot2Acc
		for k, col := range dr.ColIdx {
			a := vals[k]
			rj := ray[col]
			if a != 0 && rj != 0 {
				acc.addProd(a, rj)
			}
		}
		val, eb, ok := acc.result()
		if !ok {
			return false
		}
		hi := val + eb
		if eb > 0 || acc.errL1 > 0 || acc.lowCount > 0 {
			hi = nextUp(hi)
		}
		if !(hi <= 0) {
			return false
		}
	}
	var objAcc dot2Acc
	for j, rj := range ray {
		if rj != 0 && p.objMin[j] != 0 {
			objAcc.addProd(p.objMin[j], rj)
		}
	}
	val, eb, ok := objAcc.result()
	if !ok {
		return false
	}
	hi := val + eb
	if eb > 0 || objAcc.errL1 > 0 || objAcc.lowCount > 0 {
		hi = nextUp(hi)
	}
	return hi < 0
}

func (s *LPSolver) verifyUnboundedRay(enterVar int, enterDir float64, fCol []float64) bool {
	if s.fastCertifyUnboundedRay(enterVar, enterDir, fCol) {
		return true
	}
	if verified, exactKnown := verifyExactUnboundedEdge(s, enterVar, enterDir); exactKnown {
		return verified
	}
	ray, ok := s.buildUnscaledEdgeRay(enterVar, enterDir, fCol)
	if !ok {
		return false
	}
	p := s.prob
	for i := range p.numConstraints {
		st, en := p.rowPtr[i], p.rowPtr[i+1]
		act, rTol, ok := evalSparseRowResidualAndTol(p.colIdx[st:en], p.rowVal[st:en], ray, nil, nil, 0, 0, 1e-9)
		if !ok {
			return false
		}
		switch p.rowSense[i] {
		case LessEqual:
			if act > rTol {
				return false
			}
		case GreaterEqual:
			if act < -rTol {
				return false
			}
		case Equal:
			if math.Abs(act) > rTol {
				return false
			}
		}
	}
	for _, dr := range s.extraRows {
		vals := dr.Val
		if s.scaled && dr.OrigVal != nil {
			vals = dr.OrigVal
		}
		act, rTol, ok := evalSparseRowResidualAndTol(dr.ColIdx, vals, ray, nil, nil, 0, 0, 1e-9)
		if !ok || act > rTol {
			return false
		}
	}
	var objAcc dot2Acc
	for j, rj := range ray {
		if rj != 0 && p.objMin[j] != 0 {
			objAcc.addProd(p.objMin[j], rj)
		}
	}
	val, eb, ok := objAcc.result()
	if !ok {
		const shift = 32
		var objAccS dot2Acc
		for j, rj := range ray {
			if rj != 0 && p.objMin[j] != 0 {
				objAccS.addProd(math.Ldexp(p.objMin[j], -shift/2), math.Ldexp(rj, -shift/2))
			}
		}
		vs, ebs, okS := objAccS.result()
		if !okS {
			return false
		}
		return vs+ebs < 0
	}
	return val+eb < 0
}

func (s *LPSolver) refineOptimalBasis(primalFresh, dualFresh bool) {
	if !s.luValid || s.ws == nil || !s.ws.lu.valid {
		return
	}
	p := s.mat
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	tot := ws.totVar
	status := ws.status[:tot]
	xSlice := ws.x[:tot]
	xbSlice := ws.xb[:m]
	basis := ws.basis[:m]
	baseM := p.numConstraints

	if !primalFresh {
		s.computePrimalValues()
	}

	basicPos := ws.basicRow[:tot]

	evalPrimalRes := func(xbCand []float64, dst []float64) float64 {
		rowMax := ensureBuf(&ws.rowMaxTerm, m, false)
		for i := range m {
			r := s.rowRHS(i)
			rm := math.Abs(r)
			slackVar := n + i
			if q := basicPos[slackVar]; q >= 0 {
				if aq := math.Abs(xbCand[q]); !(aq <= rm) {
					rm = aq
				}
				r -= xbCand[q]
			} else {
				if as := math.Abs(xSlice[slackVar]); !(as <= rm) {
					rm = as
				}
				r -= xSlice[slackVar]
			}
			rowMax[i] = rm
			dst[i] = r
		}
		for j := range n {
			xj := xSlice[j]
			if q := basicPos[j]; q >= 0 {
				xj = xbCand[q]
			}
			if xj == 0 {
				continue
			}
			for idx := p.colPtr[j]; idx < p.colPtr[j+1]; idx++ {
				row := p.rowIdx[idx]
				prod := p.colVal[idx] * xj
				if ap := math.Abs(prod); !(ap <= rowMax[row]) {
					rowMax[row] = ap
				}
				dst[row] -= prod
			}
		}
		for e, dr := range s.extraRows {
			sum := 0.0
			row := baseM + e
			rm := rowMax[row]
			for k, c := range dr.ColIdx {
				xc := xSlice[c]
				if q := basicPos[c]; q >= 0 {
					xc = xbCand[q]
				}
				if xc != 0 {
					prod := dr.Val[k] * xc
					if ap := math.Abs(prod); !(ap <= rm) {
						rm = ap
					}
					sum += prod
				}
			}
			rowMax[row] = rm
			dst[row] -= sum
		}
		maxR := 0.0
		for i, v := range dst {
			rm := rowMax[i]
			if rm != 0 && (!(math.Abs(v) >= rm*0x1p-30) || math.IsInf(v, 0) || math.IsInf(rm, 0)) {
				v = s.recomputeWorkingRowResidual(i, true, xbCand, v)
				dst[i] = v
				if math.IsNaN(v) || math.IsInf(v, 0) {
					return math.Inf(1)
				}
			}
			if av := math.Abs(v); av > maxR {
				maxR = av
			}
		}
		return maxR
	}

	resP := ensureBuf(&ws.refineBuf1, m, false)
	oldP := evalPrimalRes(xbSlice, resP)
	if oldP > 0 && !math.IsInf(oldP, 1) && (m <= 64 || oldP > 1e-12) {
		ws.lu.FTRANExact(resP)
		candXB := ensureBuf(&ws.refineBuf2, m, false)
		okP := true
		for i := range m {
			v := xbSlice[i] + resP[i]
			if math.IsNaN(v) || math.IsInf(v, 0) {
				okP = false
				break
			}
			candXB[i] = v
		}
		if okP {
			if evalPrimalRes(candXB, resP) < oldP {
				copy(xbSlice, candXB)
				for i, bVar := range basis {
					xSlice[bVar] = candXB[i]
				}
			}
		}
	}

	if !dualFresh {
		s.computeDualsAndReducedCosts(ws.cost)
	}
	y := ws.y[:m]
	cost := ws.cost[:tot]
	dualAcc := ws.ensureDotAcc(m)
	var scratchRows []int
	var scratchVals []float64
	evalDualRes := func(yCand, dst []float64) float64 {
		clear(dualAcc)
		for q, bCol := range basis {
			dualAcc[q].addVal(cost[bCol])
			if bCol >= n {
				dualAcc[q].addVal(-yCand[bCol-n])
			} else {
				for idx := p.colPtr[bCol]; idx < p.colPtr[bCol+1]; idx++ {
					if yr := yCand[p.rowIdx[idx]]; yr != 0 {
						dualAcc[q].addProd(-yr, p.colVal[idx])
					}
				}
			}
		}
		for e, dr := range s.extraRows {
			yr := yCand[baseM+e]
			if yr == 0 {
				continue
			}
			for k, c := range dr.ColIdx {
				if q := basicPos[c]; q >= 0 {
					dualAcc[q].addProd(-yr, dr.Val[k])
				}
			}
		}
		maxR := 0.0
		for q, bCol := range basis {
			r, _, ok := dualAcc[q].result()
			if !ok {
				if bCol >= n {
					scratchRows = append(scratchRows[:0], bCol-n)
					scratchVals = append(scratchVals[:0], 1.0)
				} else {
					scratchRows, scratchVals = s.appendBasisColumn(bCol, scratchRows[:0], scratchVals[:0])
				}
				r, _, _, _, ok = evalColDualDot(cost[bCol], scratchRows, scratchVals, yCand, nil, nil)
				if !ok {
					return math.Inf(1)
				}
			}
			dst[q] = r
			if ar := math.Abs(r); ar > maxR {
				maxR = ar
			}
		}
		return maxR
	}

	resD := ensureBuf(&ws.refineBuf1, m, false)
	oldD := evalDualRes(y, resD)
	if oldD > 0 && !math.IsInf(oldD, 1) && (m <= 64 || oldD > 1e-12 || s.hasInfiniteStructuralBound()) {
		ws.lu.BTRANExact(resD)
		candY := ensureBuf(&ws.refineBuf2, m, false)
		okD := true
		for i := range m {
			v := y[i] + resD[i]
			if math.IsNaN(v) || math.IsInf(v, 0) {
				okD = false
				break
			}
			candY[i] = v
		}
		if okD {
			if evalDualRes(candY, resD) < oldD {
				copy(y, candY)
				dj := ws.dj[:tot]
				for j := range n {
					if status[j] == statusBasic {
						dj[j] = 0
						continue
					}
					dot := 0.0
					for idx := p.colPtr[j]; idx < p.colPtr[j+1]; idx++ {
						dot += y[p.rowIdx[idx]] * p.colVal[idx]
					}
					dj[j] = cost[j] - dot
				}
				for e, dr := range s.extraRows {
					yr := y[baseM+e]
					if yr == 0 {
						continue
					}
					for k, c := range dr.ColIdx {
						if status[c] != statusBasic {
							dj[c] -= yr * dr.Val[k]
						}
					}
				}
				for i, yi := range y {
					slackVar := n + i
					if status[slackVar] == statusBasic {
						dj[slackVar] = 0
					} else {
						dj[slackVar] = cost[slackVar] - yi
					}
				}
			}
		}
	}
}

func snapToBounds(val, lb, ub float64) float64 {
	snapTol := max(primalSnapTol, 1e-8*max(1.0, math.Abs(val)))
	if val < lb && lb-val <= snapTol {
		return lb
	}
	if val > ub && val-ub <= snapTol {
		return ub
	}
	return val
}

func (s *LPSolver) buildRefinedOptimalResult(totalIter int, primalFresh, dualFresh bool) LPResult {
	s.refineOptimalBasis(primalFresh, dualFresh)
	p := s.prob
	ws := s.ws
	n := p.numVars
	m := p.numConstraints

	primal := make([]float64, n)
	dj := make([]float64, n)
	duals := make([]float64, m)

	senseSign := 1.0
	if p.sense == Maximize {
		senseSign = -1.0
	}
	if s.scaled {
		objS := s.objScale
		for j := range n {
			primal[j] = snapToBounds(ws.x[j]*s.colScale[j], s.origLB[j], s.origUB[j])
			dj[j] = senseSign * objS * s.invColScale[j] * ws.dj[j]
		}
		for i := range m {
			duals[i] = senseSign * objS * s.rowScale[i] * ws.y[i]
		}
	} else {
		for j := range n {
			primal[j] = snapToBounds(ws.x[j], ws.lb[j], ws.ub[j])
			dj[j] = senseSign * ws.dj[j]
		}
		for i := range m {
			duals[i] = senseSign * ws.y[i]
		}
	}
	objMin := evalLinearSum(0, p.objMin, primal, n)

	return LPResult{
		Status:       StatusOptimal,
		ObjectiveMin: objMin,
		Objective:    p.EvaluateObjective(primal),
		Primal:       primal,
		Dual:         duals,
		ReducedCosts: dj,
		Iterations:   totalIter,
	}
}

func (s *LPSolver) buildFastPrimalResult(totalIter int, primalFresh bool) (LPResult, bool) {
	if !primalFresh {
		s.computePrimalValues()
	}
	p := s.prob
	ws := s.ws
	n := p.numVars
	primal := make([]float64, n)
	if s.scaled {
		for j := range n {
			val := ws.x[j] * s.colScale[j]
			if isNonFinite(val) {
				return LPResult{}, false
			}
			primal[j] = snapToBounds(val, s.origLB[j], s.origUB[j])
		}
	} else {
		for j := range n {
			val := ws.x[j]
			if isNonFinite(val) {
				return LPResult{}, false
			}
			primal[j] = snapToBounds(val, ws.lb[j], ws.ub[j])
		}
	}
	objMin := evalLinearSum(0, p.objMin, primal, n)
	if isNonFinite(objMin) {
		return LPResult{}, false
	}
	return LPResult{
		Status:       StatusOptimal,
		ObjectiveMin: objMin,
		Objective:    p.EvaluateObjective(primal),
		Primal:       primal,
		Iterations:   totalIter,
	}, true
}

func (s *LPSolver) finalizeOptimalResult(totalIter int, primalFresh, dualFresh bool) (LPResult, bool) {
	if s.fastHeuristicPrimal {
		if res, ok := s.buildFastPrimalResult(totalIter, primalFresh); ok {
			return res, true
		}
	}
	res := s.buildRefinedOptimalResult(totalIter, primalFresh, dualFresh)
	if !math.IsNaN(res.Objective) && !math.IsInf(res.Objective, 0) &&
		s.primalResidualsWithinTol(res.Primal) && s.dualResidualsWithinTolWithRowRes(res.Primal, res.ObjectiveMin, s.ws.evalRowRes[:s.prob.numConstraints]) {
		return res, true
	}
	if err := s.factorizeBasis(); err != nil {
		return LPResult{}, false
	}
	res = s.buildRefinedOptimalResult(totalIter, false, false)
	if !math.IsNaN(res.Objective) && !math.IsInf(res.Objective, 0) &&
		s.primalResidualsWithinTol(res.Primal) && s.dualResidualsWithinTolWithRowRes(res.Primal, res.ObjectiveMin, s.ws.evalRowRes[:s.prob.numConstraints]) {
		return res, true
	}
	return LPResult{}, false
}

// solvePrimalObjective re-optimizes the current warm basis under an alternate
// minimization objective vector costMin using Phase II primal simplex and restores
// the underlying model objective and dual tolerances before returning.
func (s *LPSolver) solvePrimalObjective(costMin []float64, maxIter int) (LPResult, int) {
	if s == nil || s.prob == nil || s.ws == nil || len(costMin) < s.prob.numVars || maxIter <= 0 {
		return LPResult{Status: StatusNotSolved}, 0
	}
	if s.invalidBounds || s.infeasibleCut {
		return LPResult{Status: StatusInfeasible}, 0
	}
	n := s.prob.numVars
	m := s.TotalRows()
	tot := n + m
	ws := s.ws

	origEffDual := s.effDualTol
	origFast := s.fastHeuristicPrimal
	origMaxIter := s.MaxIter
	defer func() {
		copy(ws.cost[:n], s.mat.objMin[:n])
		clear(ws.cost[n:tot])
		s.effDualTol = origEffDual
		s.fastHeuristicPrimal = origFast
		s.MaxIter = origMaxIter
		s.dualValid = false
		s.clearDevexState()
	}()

	maxAbs := 0.0
	for j := range n {
		c := costMin[j]
		if s.scaled {
			c *= s.colScale[j]
		}
		if math.IsNaN(c) || math.IsInf(c, 0) {
			return LPResult{Status: StatusNumericalError}, 0
		}
		ws.cost[j] = c
		if a := math.Abs(c); a > maxAbs {
			maxAbs = a
		}
	}
	clear(ws.cost[n:tot])
	if maxAbs > 0 {
		_, exp := math.Frexp(maxAbs)
		scaleExp := -exp
		for j := range n {
			if ws.cost[j] != 0 {
				ws.cost[j] = math.Ldexp(ws.cost[j], scaleExp)
			}
		}
	}

	s.effDualTol = dualTol
	s.fastHeuristicPrimal = true
	s.MaxIter = maxIter
	s.dualValid = false
	s.clearDevexState()

	st, iters, primalFresh, _ := s.solveTwoPhasePrimalWithLimit(maxIter)
	if st == StatusOptimal {
		// An optimum that phase 1 reached through basisExactlyFeasible needs the exact check
		// that heuristic mode skips, so such a projection reports no point.
		if !s.lastExactPhase1 {
			if res, ok := s.buildFastPrimalResult(iters, primalFresh); ok {
				return res, iters
			}
		}
		return LPResult{Status: StatusNumericalError, Iterations: iters}, iters
	}
	return LPResult{Status: st, Iterations: iters}, iters
}

func evalBoundedSpan(cols []int, vals, lb, ub []float64) (float64, bool) {
	span := 0.0
	for k, c := range cols {
		a := math.Abs(vals[k])
		if a == 0 {
			continue
		}
		if uint(c) >= uint(len(lb)) || uint(c) >= uint(len(ub)) {
			return 0, false
		}
		lbc := lb[c]
		ubc := ub[c]
		if math.IsInf(lbc, -1) || math.IsInf(ubc, 1) {
			return 0, false
		}
		w := ubc - lbc
		if math.IsInf(w, 1) {
			p := math.Ldexp(a, 2) * (math.Ldexp(ubc, -2) - math.Ldexp(lbc, -2))
			if math.IsNaN(p) || math.IsInf(p, 0) {
				return 0, false
			}
			span += p
		} else if w > 0 {
			span += a * w
		}
		if math.IsNaN(span) || math.IsInf(span, 0) {
			return 0, false
		}
	}
	return span, true
}

func (s *LPSolver) boundedRowSpan(cols []int, vals []float64) (float64, bool) {
	n := s.prob.numVars
	lb, ub := s.ws.lb[:n], s.ws.ub[:n]
	if s.scaled && len(s.origLB) >= n {
		lb, ub = s.origLB[:n], s.origUB[:n]
	}
	return evalBoundedSpan(cols, vals, lb, ub)
}

func (s *LPSolver) workingRowSpan(row int) (float64, bool) {
	mp := s.mat
	baseM := mp.numConstraints
	n := mp.numVars
	if row < 0 || row >= s.TotalRows() {
		return 0, false
	}
	var cols []int
	var vals []float64
	if row < baseM {
		st, en := mp.rowPtr[row], mp.rowPtr[row+1]
		cols = mp.colIdx[st:en]
		vals = mp.rowVal[st:en]
	} else {
		dr := &s.extraRows[row-baseM]
		cols = dr.ColIdx
		vals = dr.Val
	}
	return evalBoundedSpan(cols, vals, s.ws.lb[:n], s.ws.ub[:n])
}

func (s *LPSolver) maxAbsWorkingDual() float64 {
	m := s.TotalRows()
	maxY := 0.0
	for _, y := range s.ws.y[:m] {
		if ay := math.Abs(y); ay > maxY {
			maxY = ay
		}
	}
	return maxY
}

func (s *LPSolver) dualResidualsWithinTolWithRowRes(primal []float64, objMin float64, rowRes []float64) bool {
	p := s.prob
	ws := s.ws
	n := p.numVars
	m := s.TotalRows()
	if len(primal) < n || len(ws.y) < m || math.IsNaN(objMin) || math.IsInf(objMin, 0) {
		return false
	}
	hasInfStruct := s.hasInfiniteStructuralBound()
	if s.dualResidualsEval(primal, objMin, hasInfStruct, hasInfStruct, ws.y[:m], nil, nil, rowRes) {
		return true
	}
	yWork, dy1Work, dy2AbsWork, refOK := s.computeWorkingDualRefinement(ws.cost[:ws.totVar])
	if !refOK {
		return false
	}
	return s.dualResidualsEval(primal, objMin, hasInfStruct, false, yWork, dy1Work, dy2AbsWork, rowRes)
}

func (s *LPSolver) dualResidualsEval(
	primal []float64,
	objMin float64,
	hasInfStruct bool,
	strictUnrefined bool,
	yWork, dy1Work, dy2AbsWork []float64,
	rowRes []float64,
) bool {
	p := s.prob
	ws := s.ws
	n := p.numVars
	baseM := p.numConstraints
	m := s.TotalRows()

	objMinVec := p.objMin[:n]
	colPtr := p.colPtr[:n+1]
	yWork = yWork[:m]
	yMin := ensureBuf(&ws.refineBuf1, m, false)[:m]
	var dy1Min, dy2MinAbs []float64
	if dy1Work != nil {
		dy1Work = dy1Work[:m]
		dy2AbsWork = dy2AbsWork[:m]
		dy1Min = ensureBuf(&ws.refineBuf2, m, false)[:m]
		dy2MinAbs = ensureBuf(&ws.refineBuf3, m, false)[:m]
	}
	maxObj := 1.0
	for j := range n {
		if av := math.Abs(objMinVec[j]); av > maxObj {
			maxObj = av
		}
	}
	maxDual := maxObj
	for i := range m {
		mult := 1.0
		if s.scaled {
			mult = s.objScale * s.rowScaleOf(i)
		}
		yi := yWork[i] * mult
		if math.IsNaN(yi) || math.IsInf(yi, 0) {
			return false
		}
		yMin[i] = yi
		if dy1Work != nil {
			d1 := dy1Work[i] * mult
			d2 := dy2AbsWork[i] * mult
			if math.IsNaN(d1) || math.IsInf(d1, 0) || math.IsNaN(d2) || math.IsInf(d2, 0) {
				return false
			}
			dy1Min[i] = d1
			dy2MinAbs[i] = d2
		}
		if ay := math.Abs(yi); ay > maxDual {
			maxDual = ay
		}
	}

	djOrig := ensureBuf(&ws.evalDJOrig, n, false)[:n]
	djErr := ensureBuf(&ws.evalDJErr, n, false)[:n]
	dy2Sc := ensureBuf(&ws.evalDY2Sc, n, false)[:n]
	yDotSc := ensureBuf(&ws.evalYDotSc, n, dy1Work == nil && len(s.extraRows) > 0)[:n]
	if dy1Work == nil {
		if len(s.extraRows) == 0 {
			rowIdx := p.rowIdx
			colVal := p.colVal
			for j := range n {
				st, en := colPtr[j], colPtr[j+1]
				var acc dot2Acc
				acc.addVal(objMinVec[j])
				yL1 := 0.0
				rCol := rowIdx[st:en]
				vCol := colVal[st:en]
				vCol = vCol[:len(rCol)]
				for q, r := range rCol {
					yr := yMin[r]
					if yr == 0 {
						continue
					}
					av := vCol[q]
					acc.addProd(-yr, av)
					yL1 += math.Abs(yr * av)
				}
				v, eb, ok := acc.result()
				if ok && !isNonFinite(yL1) {
					djOrig[j] = v
					djErr[j] = eb
					dy2Sc[j] = 0
					yDotSc[j] = yL1 * 0x1p-32
					continue
				}
				var d2s, yds float64
				v, eb, d2s, yds, ok = evalColDualDot(objMinVec[j], rCol, vCol, yMin, nil, nil)
				if !ok {
					return false
				}
				djOrig[j] = v
				djErr[j] = eb
				dy2Sc[j] = d2s
				yDotSc[j] = yds
			}
		} else {
			colAcc := ws.ensureDotAcc(n)[:n]
			yL1 := yDotSc
			rowIdx := p.rowIdx
			colVal := p.colVal
			for j := range n {
				colAcc[j].addVal(objMinVec[j])
				st, en := colPtr[j], colPtr[j+1]
				rCol := rowIdx[st:en]
				vCol := colVal[st:en]
				vCol = vCol[:len(rCol)]
				yL1j := yL1[j]
				for q, r := range rCol {
					yr := yMin[r]
					if yr == 0 {
						continue
					}
					av := vCol[q]
					colAcc[j].addProd(-yr, av)
					yL1j += math.Abs(yr * av)
				}
				yL1[j] = yL1j
			}
			for e, dr := range s.extraRows {
				yr := yMin[baseM+e]
				if yr == 0 {
					continue
				}
				vals := dr.Val
				if s.scaled && dr.OrigVal != nil {
					vals = dr.OrigVal
				}
				cols := dr.ColIdx
				vals = vals[:len(cols)]
				for k, c := range cols {
					colAcc[c].addProd(-yr, vals[k])
					yL1[c] += math.Abs(yr * vals[k])
				}
			}
			var exOff, exRows []int
			var exVals []float64
			builtEx := false
			for j := range n {
				v, eb, ok := colAcc[j].result()
				if ok && !isNonFinite(yL1[j]) {
					djOrig[j] = v
					djErr[j] = eb
					dy2Sc[j] = 0
					yDotSc[j] = yL1[j] * 0x1p-32
					continue
				}
				if !builtEx {
					exOff, exRows, exVals = s.buildExtraColBuckets(true)
					builtEx = true
				}
				st, en := colPtr[j], colPtr[j+1]
				var rSlice []int
				var vSlice []float64
				if exOff == nil || exOff[j] == exOff[j+1] {
					rSlice = rowIdx[st:en]
					vSlice = colVal[st:en]
				} else {
					es, ee := exOff[j], exOff[j+1]
					ws.dualRefRows = append(append(ws.dualRefRows[:0], rowIdx[st:en]...), exRows[es:ee]...)
					ws.dualRefVals = append(append(ws.dualRefVals[:0], colVal[st:en]...), exVals[es:ee]...)
					rSlice = ws.dualRefRows
					vSlice = ws.dualRefVals
				}
				var d2s, yds float64
				v, eb, d2s, yds, ok = evalColDualDot(objMinVec[j], rSlice, vSlice, yMin, nil, nil)
				if !ok {
					return false
				}
				djOrig[j] = v
				djErr[j] = eb
				dy2Sc[j] = d2s
				yDotSc[j] = yds
			}
		}
	} else {
		exOff, exRows, exVals := s.buildExtraColBuckets(true)
		rowIdx := p.rowIdx
		colVal := p.colVal
		for j := range n {
			st, en := colPtr[j], colPtr[j+1]
			var rSlice []int
			var vSlice []float64
			if exOff == nil || exOff[j] == exOff[j+1] {
				rSlice = rowIdx[st:en]
				vSlice = colVal[st:en]
			} else {
				es, ee := exOff[j], exOff[j+1]
				ws.dualRefRows = append(append(ws.dualRefRows[:0], rowIdx[st:en]...), exRows[es:ee]...)
				ws.dualRefVals = append(append(ws.dualRefVals[:0], colVal[st:en]...), exVals[es:ee]...)
				rSlice = ws.dualRefRows
				vSlice = ws.dualRefVals
			}
			v, eb, d2s, yds, ok := evalColDualDot(objMinVec[j], rSlice, vSlice, yMin, dy1Min, dy2MinAbs)
			if !ok {
				return false
			}
			djOrig[j] = v
			djErr[j] = eb
			dy2Sc[j] = d2s
			yDotSc[j] = yds
		}
	}

	rowDualAt := func(r int) (yiSum, yiRem, d2Abs float64) {
		if dy1Min == nil {
			return yMin[r], 0, 0
		}
		sVal, rVal := twoSum(yMin[r], dy1Min[r])
		return sVal, rVal, dy2MinAbs[r]
	}

	maxBasisDualRel := 0.0
	compBuilt := dy1Work != nil
	for _, bCol := range ws.basis[:m] {
		var numSc, dy2ColSc, denSc float64
		if bCol < n {
			dy2ColSc = dy2Sc[bCol]
			numSc = (math.Abs(djOrig[bCol]) + djErr[bCol]) * 0x1p-32
			denSc = yDotSc[bCol] + math.Abs(objMinVec[bCol])*0x1p-32
		} else if r := bCol - n; uint(r) < uint(m) {
			slackY, slackEB, d2Abs := rowDualAt(r)
			d1Abs := 0.0
			if dy1Min != nil {
				d1Abs = math.Abs(dy1Min[r])
			}
			dy2ColSc = d2Abs * 0x1p-32
			numSc = (math.Abs(slackY) + math.Abs(slackEB)) * 0x1p-32
			denSc = (math.Abs(yMin[r]) + d1Abs) * 0x1p-32
		} else {
			continue
		}
		if rel := s.evalBasisDualRel(bCol, true, numSc, dy2ColSc, denSc, yWork, dy1Work, &compBuilt); rel > maxBasisDualRel {
			maxBasisDualRel = rel
		}
	}

	if strictUnrefined && maxBasisDualRel > 1e-12 {
		return false
	}

	signTol := max(verifyFeasTol, 1e-7*maxDual)
	gapTol := max(1e-4, 1e-5*max(1.0, math.Abs(objMin)))
	compGap := 0.0
	status := ws.status[:ws.totVar]
	statusN := status[:n]
	if len(primal) >= n {
		primal = primal[:n]
	}

	unscaledLB, unscaledUB := ws.lb[:n], ws.ub[:n]
	if s.scaled {
		unscaledLB, unscaledUB = s.origLB[:n], s.origUB[:n]
	}
	hasCachedRowRes := len(rowRes) >= baseM
	if hasCachedRowRes {
		rowRes = rowRes[:baseM]
	}
	rowPtr := p.rowPtr[:baseM+1]
	rowSense := p.rowSense[:baseM]
	rowRHS := p.rowRHS[:baseM]

	rowData := func(i int) (cols []int, vals []float64, rhs float64) {
		if i < baseM {
			st, en := rowPtr[i], rowPtr[i+1]
			return p.colIdx[st:en], p.rowVal[st:en], rowRHS[i]
		}
		dr := &s.extraRows[i-baseM]
		vals = dr.Val
		rhs = dr.RHS
		if s.scaled && dr.OrigVal != nil {
			vals = dr.OrigVal
			rhs = dr.OrigRHS
		}
		return dr.ColIdx, vals, rhs
	}

	for i := range m {
		yiSum, yiRem, d2Abs := rowDualAt(i)
		isBase := i < baseM
		sense := LessEqual
		if isBase {
			sense = rowSense[i]
		}
		slackBasic := status[n+i] == statusBasic
		d1Abs := 0.0
		if dy1Min != nil {
			d1Abs = math.Abs(dy1Min[i])
		}
		rowNoise := 0.0
		if yiSum != 0 || yiRem != 0 {
			rowNoise = combineDualNoiseTol(
				math.Abs(yiRem),
				d2Abs*0x1p-32,
				(math.Abs(yMin[i])+d1Abs)*0x1p-32,
				maxBasisDualRel,
				dualNoiseBoxMult,
			)
		}
		if isBase && hasCachedRowRes {
			res := rowRes[i]
			viol := 0.0
			needInc := false
			if sense != LessEqual && res < 0 {
				viol = -res
				needInc = true
			} else if sense != GreaterEqual && res > 0 {
				viol = res
			}
			if viol > 0 {
				rowL1 := evalRowActiveL1(p, i, primal)
				effViol := viol - 16.0*unitRoundoff64*rowL1
				if effViol > 0 {
					rate := 0.0
					if needInc && yiSum > rowNoise {
						rate = yiSum - rowNoise
					} else if !needInc && yiSum < -rowNoise {
						rate = -yiSum - rowNoise
					}
					if slackBasic {
						st, en := rowPtr[i], rowPtr[i+1]
						if mr, ok := rowDualShiftRepairRate(
							p.colIdx[st:en], p.rowVal[st:en],
							statusN, primal, unscaledLB, unscaledUB,
							djOrig, djErr, dy2Sc, yDotSc, maxBasisDualRel, needInc,
						); ok {
							rate += mr
						}
					}
					if rate > 0 {
						gapAdd := rate * effViol
						if math.IsNaN(gapAdd) || math.IsInf(gapAdd, 0) {
							return false
						}
						compGap += gapAdd
						if compGap > gapTol {
							return false
						}
					}
				}
			}
		}
		if yiSum == 0 && yiRem == 0 {
			continue
		}
		needSignCheck := (sense == LessEqual && yiSum > 0) || (sense == GreaterEqual && yiSum < 0)
		strictSign := !slackBasic && hasInfStruct && needSignCheck && s.slackCanMoveUnbounded(i, sense == LessEqual)
		rowSignTol := signTol
		if strictSign {
			if strictUnrefined {
				rowSignTol = 0
			} else {
				rowSignTol = combineDualNoiseTol(
					math.Abs(yiRem),
					d2Abs*0x1p-32,
					(math.Abs(yMin[i])+d1Abs)*0x1p-32,
					maxBasisDualRel,
					dualNoiseUnboundedMult,
				)
			}
		} else if slackBasic && math.Abs(yiSum) > signTol {
			return false
		}
		switch sense {
		case LessEqual:
			if yiSum > rowSignTol {
				return false
			}
			if yiSum > -rowNoise && !strictSign {
				cols, vals, _ := rowData(i)
				if span, spOK := s.boundedRowSpan(cols, vals); spOK {
					if yiSum > rowNoise {
						compGap += (yiSum - rowNoise) * span
					}
					if worst := (yiSum + rowNoise) * span; math.IsNaN(worst) || worst > gapTol {
						return false
					}
				} else if yiSum > rowNoise {
					return false
				}
			}
			if yiSum < -rowNoise {
				if !isBase || !hasCachedRowRes || rowRes[i] < -verifyFeasTol {
					cols, vals, rhs := rowData(i)
					res, rTol, ok := evalSparseRowResidualAndTol(cols, vals, primal, unscaledLB, unscaledUB, rhs, verifyFeasTol, 1e-8)
					if !ok {
						return false
					}
					if res < 0 {
						diff := -res
						if diff > rTol {
							compGap += (-yiSum - rowNoise) * (diff - rTol)
						}
					}
				}
			}
		case GreaterEqual:
			if yiSum < -rowSignTol {
				return false
			}
			if yiSum < rowNoise && !strictSign {
				cols, vals, _ := rowData(i)
				if span, spOK := s.boundedRowSpan(cols, vals); spOK {
					if yiSum < -rowNoise {
						compGap += (-yiSum - rowNoise) * span
					}
					if worst := (-yiSum + rowNoise) * span; math.IsNaN(worst) || worst > gapTol {
						return false
					}
				} else if yiSum < -rowNoise {
					return false
				}
			}
			if yiSum > rowNoise {
				if !hasCachedRowRes || rowRes[i] > verifyFeasTol {
					cols, vals, rhs := rowData(i)
					res, rTol, ok := evalSparseRowResidualAndTol(cols, vals, primal, unscaledLB, unscaledUB, rhs, verifyFeasTol, 1e-8)
					if !ok {
						return false
					}
					if res > rTol {
						compGap += (yiSum - rowNoise) * (res - rTol)
					}
				}
			}
		}
	}

	scaledGap := func(mag, hi, lo float64) float64 {
		rem := hi - lo
		if math.IsInf(rem, 1) {
			return (mag * 4.0) * (hi*0.25 - lo*0.25)
		}
		if rem > 0 {
			return mag * rem
		}
		return 0
	}
	for j := range n {
		dj := djOrig[j]
		if math.IsNaN(dj) || math.IsInf(dj, 0) {
			return false
		}
		lbj := unscaledLB[j]
		ubj := unscaledUB[j]
		if lbj == ubj {
			continue
		}
		colL1Sc := yDotSc[j] + math.Abs(objMinVec[j])*0x1p-32
		dTolRel := (1e-7 * colL1Sc) * 0x1p32
		if dTolRel == math.Inf(1) {
			dTolRel = math.MaxFloat64
		}
		dTol := max(verifyFeasTol, max(1e-7, dTolRel))
		pj := primal[j]
		if statusN[j] == statusBasic {
			if dy1Work == nil && math.Abs(dj) > max(verifyFeasTol, 1e-7*max(1.0, math.Abs(objMinVec[j]))) {
				return false
			}
			if math.Abs(dj) > dTol {
				return false
			}
		} else {
			var infNoise float64
			if strictUnrefined {
				infNoise = dualNoiseUnboundedMult * djErr[j]
			} else {
				infNoise = combineDualNoiseTol(djErr[j], dy2Sc[j], yDotSc[j], maxBasisDualRel, dualNoiseUnboundedMult)
			}
			if math.IsInf(ubj, 1) && dj < -infNoise {
				return false
			}
			if math.IsInf(lbj, -1) && dj > infNoise {
				return false
			}
			bTol := max(verifyFeasTol, 1e-8*max(1.0, math.Abs(pj)))
			if !math.IsInf(ubj, 1) && dj < -dTol && pj < ubj && ubj-pj > bTol {
				return false
			}
			if !math.IsInf(lbj, -1) && dj > dTol && pj > lbj && pj-lbj > bTol {
				return false
			}
		}
		boxNoise := combineDualNoiseTol(djErr[j], dy2Sc[j], yDotSc[j], maxBasisDualRel, dualNoiseBoxMult)
		if !math.IsInf(ubj, 1) && pj < ubj {
			if dj < -boxNoise {
				compGap += scaledGap(-dj-boxNoise, ubj, pj)
			}
			if dj < boxNoise {
				worst := scaledGap(-dj+boxNoise, ubj, pj)
				if math.IsNaN(worst) || worst > gapTol {
					return false
				}
			}
		}
		if !math.IsInf(lbj, -1) && pj > lbj {
			if dj > boxNoise {
				compGap += scaledGap(dj-boxNoise, pj, lbj)
			}
			if dj > -boxNoise {
				worst := scaledGap(dj+boxNoise, pj, lbj)
				if math.IsNaN(worst) || worst > gapTol {
					return false
				}
			}
		}
	}

	if math.IsNaN(compGap) || math.IsInf(compGap, 0) {
		return false
	}
	return compGap <= gapTol
}

func (s *LPSolver) primalResidualsWithinTol(primal []float64) bool {
	p := s.prob
	n := p.numVars
	if len(primal) < n {
		return false
	}
	for j := range n {
		v := primal[j]
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
		lbj := s.unscaledBound(j, false)
		ubj := s.unscaledBound(j, true)
		bTol := max(verifyFeasTol, 1e-8*max(1.0, math.Abs(v)))
		if (!math.IsInf(lbj, -1) && v < lbj && lbj-v > bTol) ||
			(!math.IsInf(ubj, 1) && v > ubj && v-ubj > bTol) {
			return false
		}
	}
	unscaledLB, unscaledUB := s.ws.lb[:n], s.ws.ub[:n]
	if s.scaled {
		unscaledLB, unscaledUB = s.origLB, s.origUB
	}
	rowRes := ensureBuf(&s.ws.evalRowRes, p.numConstraints, false)
	for i := range p.numConstraints {
		rhs := p.rowRHS[i]
		if isNonFinite(rhs) {
			return false
		}
		st, en := p.rowPtr[i], p.rowPtr[i+1]
		res := evalSparseRowResidual(p.colIdx[st:en], p.rowVal[st:en], primal, rhs)
		if isNonFinite(res) {
			return false
		}
		rowRes[i] = res
		needLo := !math.IsInf(p.rowLB[i], -1) && res < -verifyFeasTol
		needHi := !math.IsInf(p.rowUB[i], 1) && res > verifyFeasTol
		if needLo || needHi {
			rTolLo, rTolHi, ok := evalSparseRowDirTol(p.colIdx[st:en], p.rowVal[st:en], primal, unscaledLB, unscaledUB, verifyFeasTol, 1e-8)
			if !ok {
				return false
			}
			if (needLo && res < -rTolLo) || (needHi && res > rTolHi) {
				return false
			}
		} else if (!math.IsInf(p.rowLB[i], -1) && res < 0) || (!math.IsInf(p.rowUB[i], 1) && res > 0) {
			domScale := rowDomainScaleAtMost1(p.colIdx[st:en], p.rowVal[st:en], unscaledLB, unscaledUB, rhs)
			if domScale < 1.0 {
				domTol := max(verifyFeasTol*domScale, 1e-8*evalRowActiveL1(p, i, primal))
				if math.Abs(res) > domTol {
					return false
				}
			}
		}
	}
	for _, dr := range s.extraRows {
		vals := dr.Val
		rhs := dr.RHS
		if s.scaled && dr.OrigVal != nil {
			vals = dr.OrigVal
			rhs = dr.OrigRHS
		}
		if isNonFinite(rhs) {
			return false
		}
		res := evalSparseRowResidual(dr.ColIdx, vals, primal, rhs)
		if isNonFinite(res) {
			return false
		}
		if res > verifyFeasTol {
			_, rTolHi, ok := evalSparseRowDirTol(dr.ColIdx, vals, primal, unscaledLB, unscaledUB, verifyFeasTol, 1e-8)
			if !ok || res > rTolHi {
				return false
			}
		}
	}
	return true
}

// rowDomainScaleAtMost1 returns min(1.0, rowDomainMaxAbs, rowDomainActScale) for a base row.
// It tightens the residual tolerance when matrix coefficients are below 1.0 or when all finite
// variable domains and the RHS have activity magnitude below 1.0.
func rowDomainScaleAtMost1(cols []int, vals, lb, ub []float64, rhs float64) float64 {
	domMaxA := rowDomainMaxAbsAtMost1(cols, vals, lb, ub)
	domAct := math.Abs(rhs)
	if isNonFinite(domAct) || domAct >= domMaxA {
		return domMaxA
	}
	hasPos := domAct > 0
	for k, col := range cols {
		av := math.Abs(vals[k])
		if av == 0 {
			continue
		}
		l, u := lb[col], ub[col]
		var term float64
		if math.IsInf(l, 0) || math.IsInf(u, 0) {
			term = av
		} else {
			mag := max(math.Abs(l), math.Abs(u))
			if mag == 0 {
				continue
			}
			hasPos = true
			term = av * mag
		}
		if term > domAct {
			domAct = term
			if domAct >= domMaxA {
				return domMaxA
			}
		}
	}
	if !hasPos {
		return domMaxA
	}
	if domAct <= 0 {
		return math.SmallestNonzeroFloat64
	}
	return domAct
}

// rowDualShiftRepairRate returns a dual-feasible lower bound on the marginal objective cost per
// unit of row residual required to repair a violated base row whose slack is basic. It returns
// (0, false) if any column can repair the residual at zero or noise-level reduced cost, or if no
// column can move in the repair direction.
func rowDualShiftRepairRate(
	cols []int, vals []float64,
	status []varBasisStatus, primal, lb, ub []float64,
	djOrig, djErr, dy2Sc, yDotSc []float64,
	maxBasisDualRel float64, needInc bool,
) (float64, bool) {
	minRate := math.Inf(1)
	found := false
	for k, col := range cols {
		a := vals[k]
		if a == 0 {
			continue
		}
		st := status[col]
		if st == statusFixed {
			continue
		}
		wantUp := (needInc && a > 0) || (!needInc && a < 0)
		if wantUp {
			if st == statusAtUpper || (!math.IsInf(ub[col], 1) && primal[col] >= ub[col]) {
				continue
			}
		} else {
			if st == statusAtLower || (!math.IsInf(lb[col], -1) && primal[col] <= lb[col]) {
				continue
			}
		}
		found = true
		if st == statusBasic || st == statusSuperBasic {
			return 0, false
		}
		noise := combineDualNoiseTol(djErr[col], dy2Sc[col], yDotSc[col], maxBasisDualRel, 4.0)
		var effDJ float64
		if wantUp {
			effDJ = djOrig[col] - noise
		} else {
			effDJ = -djOrig[col] - noise
		}
		if effDJ <= 0 {
			return 0, false
		}
		rate := effDJ / math.Abs(a)
		if rate < minRate {
			minRate = rate
		}
	}
	if !found || math.IsInf(minRate, 1) || math.IsNaN(minRate) || minRate <= 0 {
		return 0, false
	}
	return minRate, true
}

// rowSlackRepairRateUnscaled estimates the marginal objective cost per unit of row residual
// on a basic-slack violated row directly from current workspace reduced costs.
func (s *LPSolver) rowSlackRepairRateUnscaled(cols []int, vals []float64, primal, lb, ub []float64, needInc bool) (float64, bool) {
	ws := s.ws
	if !s.dualValid || len(ws.dj) < len(primal) || len(ws.status) < len(primal) {
		return 0, false
	}
	minRate := math.Inf(1)
	found := false
	for k, col := range cols {
		a := vals[k]
		if a == 0 {
			continue
		}
		st := ws.status[col]
		if st == statusFixed {
			continue
		}
		wantUp := (needInc && a > 0) || (!needInc && a < 0)
		if wantUp {
			if st == statusAtUpper || (!math.IsInf(ub[col], 1) && primal[col] >= ub[col]) {
				continue
			}
		} else {
			if st == statusAtLower || (!math.IsInf(lb[col], -1) && primal[col] <= lb[col]) {
				continue
			}
		}
		found = true
		if st == statusBasic || st == statusSuperBasic {
			return 0, false
		}
		dj := ws.dj[col]
		if s.scaled {
			dj *= s.objScale * s.invColScale[col]
		}
		if isNonFinite(dj) {
			return 0, false
		}
		effDJ := dj
		if !wantUp {
			effDJ = -dj
		}
		if effDJ <= 0 {
			return 0, false
		}
		rate := effDJ / math.Abs(a)
		if rate < minRate {
			minRate = rate
		}
	}
	if !found || math.IsInf(minRate, 1) || math.IsNaN(minRate) || minRate <= 0 {
		return 0, false
	}
	return minRate, true
}

// tryTightenDomainSlackTols inspects violated base rows whose active domain norm is below 1.0
// or whose basic-slack residual induces a dual objective error above gapTol, and lowers
// s.slackTol on those rows so basic slacks cannot mask domain-scale or high-cost violations.
func (s *LPSolver) tryTightenDomainSlackTols() ([]float64, bool) {
	p := s.prob
	ws := s.ws
	n := p.numVars
	baseM := p.numConstraints
	if baseM == 0 || ws == nil {
		return nil, false
	}
	unscaledLB, unscaledUB := ws.lb[:n], ws.ub[:n]
	if s.scaled {
		unscaledLB, unscaledUB = s.origLB, s.origUB
	}
	primal := make([]float64, n)
	objMin := 0.0
	for j := range n {
		v := ws.x[j]
		if s.scaled {
			v *= s.colScale[j]
		}
		if isNonFinite(v) {
			return nil, false
		}
		if unscaledLB[j] == unscaledUB[j] && !isNonFinite(unscaledLB[j]) {
			v = unscaledLB[j]
		}
		primal[j] = v
		objMin += p.objMin[j] * v
	}
	gapTol := max(1e-4, 1e-5*max(1.0, math.Abs(objMin)))
	if isNonFinite(gapTol) {
		gapTol = 1e-4
	}

	var origSlack []float64
	var nextSlack []float64
	changed := false
	for i := range baseM {
		rhs := p.rowRHS[i]
		if isNonFinite(rhs) {
			continue
		}
		st, en := p.rowPtr[i], p.rowPtr[i+1]
		cols := p.colIdx[st:en]
		vals := p.rowVal[st:en]
		res := evalSparseRowResidual(cols, vals, primal, rhs)
		if isNonFinite(res) {
			continue
		}
		viol := 0.0
		needInc := false
		if !math.IsInf(p.rowLB[i], -1) && res < 0 {
			viol = -res
			needInc = true
		}
		if !math.IsInf(p.rowUB[i], 1) && res > 0 && res > viol {
			viol = res
			needInc = false
		}
		if viol == 0 {
			continue
		}
		rowL1 := evalRowActiveL1(p, i, primal)
		rs := s.rowScaleOf(i)
		minFloor := 16.0 * unitRoundoff64 * rs * rowL1
		curTol := primalTol
		if i < len(s.slackTol) {
			curTol = s.slackTol[i]
		}
		wantTol := curTol
		domScale := rowDomainScaleAtMost1(cols, vals, unscaledLB, unscaledUB, rhs)
		if domScale < 1.0 {
			domTol := max(verifyFeasTol*domScale, 1e-8*rowL1)
			if viol > domTol {
				cand := max(primalTol*rs*domScale, minFloor)
				if cand < wantTol {
					wantTol = cand
				}
			}
		}
		if n+i < len(ws.status) && ws.status[n+i] == statusBasic {
			effViol := viol - 16.0*unitRoundoff64*rowL1
			if effViol > 0 {
				if rate, ok := s.rowSlackRepairRateUnscaled(cols, vals, primal, unscaledLB, unscaledUB, needInc); ok && rate*effViol > 0.5*gapTol {
					cand := max((0.01*gapTol/rate)*rs, minFloor)
					if cand < wantTol {
						wantTol = cand
					}
				}
			}
		}
		if wantTol <= 0 || isNonFinite(wantTol) {
			wantTol = math.SmallestNonzeroFloat64
		}
		if wantTol >= curTol {
			continue
		}
		if nextSlack == nil {
			origSlack = s.slackTol
			totRows := s.TotalRows()
			nextSlack = make([]float64, totRows)
			for r := range totRows {
				if r < len(s.slackTol) {
					nextSlack[r] = s.slackTol[r]
				} else {
					nextSlack[r] = primalTol
				}
			}
		}
		nextSlack[i] = wantTol
		changed = true
	}
	if !changed {
		return nil, false
	}
	s.slackTol = nextSlack
	s.varTolValid = false
	s.basicBoundsValid = false
	return origSlack, true
}

// retryWithDomainSlackTols tightens slack tolerances on rows with small active-domain norms
// and re-runs dual simplex once from the dual-feasible basis.
func (s *LPSolver) retryWithDomainSlackTols(totalIter *int) (LPResult, bool) {
	origSlack, changed := s.tryTightenDomainSlackTols()
	if !changed {
		return s.solveStrippedFixedSubLP(totalIter)
	}
	defer func() {
		s.slackTol = origSlack
		s.varTolValid = false
		s.basicBoundsValid = false
	}()
	rem := s.MaxIter - *totalIter
	if rem <= 0 {
		return LPResult{}, false
	}
	ws := s.ws
	copy(ws.workCost, ws.cost)
	s.computeDualsAndReducedCosts(ws.workCost)
	s.dualValid = true
	if !s.stabilizeNonBasicBounds() {
		return s.solveStrippedFixedSubLP(totalIter)
	}
	savedMax := s.MaxIter
	s.MaxIter = rem
	s.computePrimalValues()
	st, it, pF, dF := s.runDualSimplexLoop(ws.workCost, true, true)
	s.MaxIter = savedMax
	*totalIter += it
	s.lastDualIters += it
	switch st {
	case StatusOptimal:
		s.dualValid = true
		if res, ok := s.finalizeOptimalResult(*totalIter, pF, dF); ok {
			return res, true
		}
	case StatusInfeasible, StatusIterationLimit, StatusTimeLimit:
		s.dualValid = false
		return LPResult{Status: st, Iterations: *totalIter}, true
	}
	return s.solveStrippedFixedSubLP(totalIter)
}

func checkFixedEmptyBaseRowExact(p *CompiledProblem, row int, x []float64, isFree []bool) (feas, exactOK bool) {
	rhsR, okR := exactRowRHSRat(p, row)
	colsR, valsR, okT := exactCanonicalRowTermsRat(p, row)
	if !okR || !okT {
		return false, false
	}
	var act, prod big.Rat
	for k, col := range colsR {
		if col < 0 || col >= p.numVars {
			return false, false
		}
		if isFree[col] {
			if valsR[k].Sign() != 0 {
				return false, false
			}
			continue
		}
		xr, okX := exactRatFromFloat(x[col])
		if !okX {
			return false, false
		}
		prod.Mul(valsR[k], xr)
		act.Add(&act, &prod)
	}
	cmp := act.Cmp(rhsR)
	switch p.rowSense[row] {
	case LessEqual:
		return cmp <= 0, true
	case GreaterEqual:
		return cmp >= 0, true
	case Equal:
		return cmp == 0, true
	default:
		return true, true
	}
}

func checkFixedEmptyCutRowExact(cols []int, vals []float64, rhs float64, x []float64, isFree []bool) (feas, exactOK bool) {
	rhsR, okR := exactRatFromFloat(rhs)
	if !okR {
		return false, false
	}
	var act, prod big.Rat
	for k, col := range cols {
		if vals[k] == 0 {
			continue
		}
		if isFree[col] {
			return false, false
		}
		vr, okV := exactRatFromFloat(vals[k])
		xr, okX := exactRatFromFloat(x[col])
		if !okV || !okX {
			return false, false
		}
		prod.Mul(vr, xr)
		act.Add(&act, &prod)
	}
	return act.Cmp(rhsR) <= 0, true
}

func (s *LPSolver) strippedSubLPBasisLift(
	subLP *LPSolver,
	freeCols []int,
	isFree []bool,
	origRowToSub []int,
	subRowToOrig []int,
) {
	ws := s.ws
	n := s.prob.numVars
	m := s.TotalRows()
	tot := n + m
	nFree := len(freeCols)

	for k := range tot {
		ws.basicRow[k] = -1
	}
	for j := range n {
		if !isFree[j] {
			ws.status[j] = statusFixed
		}
	}
	for k, origCol := range freeCols {
		ws.status[origCol] = subLP.ws.status[k]
	}
	for rOrig := range m {
		slackOrig := n + rOrig
		rSub := origRowToSub[rOrig]
		if rSub < 0 {
			ws.basis[rOrig] = slackOrig
			ws.basicRow[slackOrig] = rOrig
			ws.status[slackOrig] = statusBasic
			continue
		}
		ws.status[slackOrig] = subLP.ws.status[nFree+rSub]
		bv := subLP.ws.basis[rSub]
		origBV := slackOrig
		if bv < nFree {
			origBV = freeCols[bv]
		} else if subSlack := bv - nFree; subSlack >= 0 && subSlack < len(subRowToOrig) {
			origBV = n + subRowToOrig[subSlack]
		}
		ws.basis[rOrig] = origBV
		ws.basicRow[origBV] = rOrig
	}
}

func (s *LPSolver) computeUnscaledReducedCosts(yMin []float64, senseSign float64) ([]float64, bool) {
	p := s.prob
	n := p.numVars
	baseM := p.numConstraints
	dj := make([]float64, n)
	for j := range n {
		var acc dot2Acc
		acc.addVal(p.objMin[j])
		for k := p.colPtr[j]; k < p.colPtr[j+1]; k++ {
			yi := yMin[p.rowIdx[k]]
			if yi != 0 {
				acc.addProd(-yi, p.colVal[k])
			}
		}
		val, _, ok := acc.result()
		if !ok {
			return nil, false
		}
		dj[j] = val
	}
	for e, dr := range s.extraRows {
		yi := yMin[baseM+e]
		if yi == 0 {
			continue
		}
		vals := dr.Val
		if s.scaled && dr.OrigVal != nil {
			vals = dr.OrigVal
		}
		vals = vals[:len(dr.ColIdx)]
		for k, col := range dr.ColIdx {
			dj[col] -= yi * vals[k]
			if isNonFinite(dj[col]) {
				return nil, false
			}
		}
	}
	if senseSign < 0 {
		for j := range n {
			dj[j] = -dj[j]
		}
	}
	return dj, true
}

// extractInfeasibleDual extracts an unscaled base-row Farkas ray via BTRANExact when the solver
// terminated infeasible on either a dual leaving row or a Phase I primal basis.
func (s *LPSolver) extractInfeasibleDual() []float64 {
	if s == nil || s.prob == nil || s.ws == nil || !s.luValid {
		return nil
	}
	m := s.TotalRows()
	baseM := s.prob.numConstraints
	if m == 0 || baseM <= 0 || baseM > m {
		return nil
	}
	ws := s.ws
	d := make([]float64, m)
	hasSeed := false
	if !s.lastPrimalFallback && uint(s.lastInfeasRow) < uint(m) {
		sgn := -1.0
		if s.lastInfeasDir < 0 {
			sgn = 1.0
		}
		d[s.lastInfeasRow] = sgn
		hasSeed = true
	} else if s.lastPrimalFallback {
		for q := range m {
			if bVar := ws.basis[q]; bVar >= 0 && bVar < len(ws.workCost) {
				d[q] = ws.workCost[bVar]
			}
		}
		hasSeed = true
	}
	if !hasSeed {
		return nil
	}
	ws.lu.BTRANExact(d)
	duals := make([]float64, baseM)
	nonZero := false
	for i := range baseM {
		v := d[i] * s.rowScaleOf(i)
		if isNonFinite(v) {
			return nil
		}
		if v != 0 {
			duals[i] = v
			nonZero = true
		}
	}
	if !nonZero {
		return nil
	}
	return duals
}

// solveStrippedFixedSubLP strips fixed structural variables and solves the remaining unscaled
// continuous LP when Ruiz row scaling anchored by large fixed coefficients causes dual underflow.
func (s *LPSolver) solveStrippedFixedSubLP(totalIter *int) (LPResult, bool) {
	if s == nil || s.prob == nil || s.ws == nil || s.invalidBounds || s.invalidCut || s.infeasibleCut {
		return LPResult{}, false
	}
	if stopRequested(s.Deadline, s.Done) {
		return LPResult{}, false
	}
	p := s.prob
	ws := s.ws
	n := p.numVars
	baseM := p.numConstraints
	m := s.TotalRows()

	unscaledLB, unscaledUB := ws.lb[:n], ws.ub[:n]
	if s.scaled {
		unscaledLB, unscaledUB = s.origLB, s.origUB
	}

	isFree := make([]bool, n)
	freeCols := make([]int, 0, n)
	for j := range n {
		if unscaledLB[j] == unscaledUB[j] && !isNonFinite(unscaledLB[j]) {
			continue
		}
		isFree[j] = true
		freeCols = append(freeCols, j)
	}
	if len(freeCols) == n {
		return LPResult{}, false
	}

	remIter := s.MaxIter - *totalIter
	if len(freeCols) > 0 && remIter <= 0 {
		return LPResult{}, false
	}

	subModel := NewModel("__stripped_lp__", Minimize)
	origToSubVar := make([]int, n)
	for j := range n {
		origToSubVar[j] = -1
	}
	subVars := make([]Var, len(freeCols))
	var objTerms []Term
	for k, col := range freeCols {
		origToSubVar[col] = k
		v := subModel.AddContVar("x"+strconv.Itoa(k), unscaledLB[col], unscaledUB[col])
		subVars[k] = v
		if p.objMin[col] != 0 {
			objTerms = append(objTerms, T(v, p.objMin[col]))
		}
	}
	subModel.SetObjective(Expr{Terms: objTerms})

	origRowToSub := make([]int, m)
	for i := range m {
		origRowToSub[i] = -1
	}
	subRowToOrig := make([]int, 0, m)

	addStrippedRow := func(rowIdx int, cols []int, vals []float64, sense ConstraintSense, rhs float64, isCut bool) (statusOut LPResult, stopped, ok bool) {
		var terms []Term
		vals = vals[:len(cols)]
		for k, col := range cols {
			if isFree[col] && vals[k] != 0 {
				terms = append(terms, T(subVars[origToSubVar[col]], vals[k]))
			}
		}
		remRHS, exact, remOK := evalFixedRowResidualExact(cols, vals, unscaledLB, isFree, rhs)
		if !remOK {
			return LPResult{}, true, false
		}
		if len(terms) == 0 {
			if !exact || !emptyRowResidualFeasible(sense, remRHS, 0) {
				var feas, exactOK bool
				if isCut {
					feas, exactOK = checkFixedEmptyCutRowExact(cols, vals, rhs, unscaledLB, isFree)
				} else {
					feas, exactOK = checkFixedEmptyBaseRowExact(p, rowIdx, unscaledLB, isFree)
				}
				if !exactOK {
					return LPResult{}, true, false
				}
				if !feas {
					var duals []float64
					if !isCut && rowIdx < baseM {
						duals = make([]float64, baseM)
						duals[rowIdx] = 1.0
					}
					s.luValid = false
					s.dualValid = false
					return LPResult{Status: StatusInfeasible, Dual: duals, Iterations: *totalIter}, true, true
				}
			}
			return LPResult{}, false, true
		}
		origRowToSub[rowIdx] = len(subRowToOrig)
		subRowToOrig = append(subRowToOrig, rowIdx)
		subModel.AddConstraint("r"+strconv.Itoa(rowIdx), Constraint{
			Expr:  Expr{Terms: terms},
			Sense: sense,
			RHS:   remRHS,
		})
		return LPResult{}, false, true
	}

	for i := range baseM {
		st, en := p.rowPtr[i], p.rowPtr[i+1]
		resOut, stopped, ok := addStrippedRow(i, p.colIdx[st:en], p.rowVal[st:en], p.rowSense[i], p.rowRHS[i], false)
		if stopped {
			return resOut, ok
		}
	}
	for e, dr := range s.extraRows {
		vals := dr.Val
		rhs := dr.RHS
		if s.scaled && dr.OrigVal != nil {
			vals = dr.OrigVal
			rhs = dr.OrigRHS
		}
		resOut, stopped, ok := addStrippedRow(baseM+e, dr.ColIdx, vals, LessEqual, rhs, true)
		if stopped {
			return resOut, ok
		}
	}

	senseSign := 1.0
	if p.sense == Maximize {
		senseSign = -1.0
	}
	if len(freeCols) == 0 {
		primal := slices.Clone(unscaledLB)
		if !s.primalResidualsWithinTol(primal) {
			return LPResult{}, false
		}
		objMin := evalLinearSum(0, p.objMin, primal, n)
		userObj := p.EvaluateObjective(primal)
		if isNonFinite(objMin) || isNonFinite(userObj) {
			return LPResult{}, false
		}
		duals := make([]float64, baseM)
		dj := make([]float64, n)
		for j := range n {
			ws.status[j] = statusFixed
			ws.basicRow[j] = -1
			dj[j] = senseSign * p.objMin[j]
		}
		for i := range m {
			slackVar := n + i
			ws.basis[i] = slackVar
			ws.basicRow[slackVar] = i
			ws.status[slackVar] = statusBasic
		}
		s.luValid = false
		s.dualValid = false
		return LPResult{
			Status:       StatusOptimal,
			ObjectiveMin: objMin,
			Objective:    userObj,
			Primal:       primal,
			Dual:         duals,
			ReducedCosts: dj,
			Iterations:   *totalIter,
		}, true
	}

	subProb, err := subModel.CompileChecked()
	if err != nil || subProb.numVars != len(freeCols) || subProb.numConstraints != len(subRowToOrig) {
		return LPResult{}, false
	}
	subLP := NewLPSolver(subProb, nil)
	defer subLP.Close()
	subLP.MaxIter = remIter
	subLP.Deadline = s.Deadline
	subLP.Done = s.Done
	subLP.DisableSIMD = s.DisableSIMD
	subLP.SkipExactFarkas = s.SkipExactFarkas

	subRes := subLP.Solve()
	*totalIter += subRes.Iterations
	s.lastDualIters += subLP.lastDualIters
	s.lastPrimalIters += subLP.lastPrimalIters

	switch subRes.Status {
	case StatusInfeasible:
		rawDual := subRes.Dual
		if len(rawDual) < len(subRowToOrig) {
			rawDual = subLP.extractInfeasibleDual()
		}
		var duals []float64
		if baseM > 0 && len(rawDual) >= len(subRowToOrig) {
			duals = make([]float64, baseM)
			for rSub, rOrig := range subRowToOrig {
				if rOrig < baseM {
					duals[rOrig] = senseSign * rawDual[rSub]
				}
			}
		}
		s.strippedSubLPBasisLift(subLP, freeCols, isFree, origRowToSub, subRowToOrig)
		s.luValid = false
		s.dualValid = false
		return LPResult{Status: StatusInfeasible, Dual: duals, Iterations: *totalIter}, true

	case StatusIterationLimit, StatusTimeLimit:
		s.dualValid = false
		return LPResult{Status: subRes.Status, Iterations: *totalIter}, true

	case StatusOptimal:
		if len(subRes.Primal) != len(freeCols) {
			return LPResult{}, false
		}
		primal := slices.Clone(unscaledLB)
		for k, origCol := range freeCols {
			primal[origCol] = subRes.Primal[k]
		}
		if !s.primalResidualsWithinTol(primal) {
			return LPResult{}, false
		}
		objMin := evalLinearSum(0, p.objMin, primal, n)
		userObj := p.EvaluateObjective(primal)
		if isNonFinite(objMin) || isNonFinite(userObj) {
			return LPResult{}, false
		}
		yMin := make([]float64, m)
		for rSub, rOrig := range subRowToOrig {
			if rSub < len(subRes.Dual) {
				yMin[rOrig] = subRes.Dual[rSub]
			}
		}
		duals := make([]float64, baseM)
		for i := range baseM {
			duals[i] = senseSign * yMin[i]
		}
		dj, okDJ := s.computeUnscaledReducedCosts(yMin, senseSign)
		if !okDJ {
			return LPResult{}, false
		}
		s.strippedSubLPBasisLift(subLP, freeCols, isFree, origRowToSub, subRowToOrig)
		s.luValid = false
		s.dualValid = false
		return LPResult{
			Status:       StatusOptimal,
			ObjectiveMin: objMin,
			Objective:    userObj,
			Primal:       primal,
			Dual:         duals,
			ReducedCosts: dj,
			Iterations:   *totalIter,
		}, true

	default:
		return LPResult{}, false
	}
}

func twoSum(a, b float64) (s, err float64) {
	// Explicit float64 conversions enforce IEEE-754 rounding boundaries so GOAMD64=v3/arm64
	// cannot contract an inlined caller's a*b into s = a + b and break the error-free transform.
	a = float64(a)
	b = float64(b)
	s = float64(a + b)
	bb := float64(s - a)
	err = float64(a-float64(s-bb)) + float64(b-bb)
	return s, err
}

func twoProd(a, b float64) (p, err float64) {
	p = float64(a * b)
	err = math.FMA(a, b, -p)
	return p, err
}

type dot2Acc struct {
	s        float64
	c        float64
	errL1    float64
	absL1    float64
	count    int
	lowCount int
	hasPos   bool
	hasNeg   bool
	nonFin   bool
}

func isNonFinite(x float64) bool {
	return (math.Float64bits(x) & 0x7ff0000000000000) == 0x7ff0000000000000
}

func (acc *dot2Acc) addVal(v float64) {
	if v == 0 {
		return
	}
	if isNonFinite(v) {
		acc.nonFin = true
		return
	}
	if v > 0 {
		acc.hasPos = true
	} else {
		acc.hasNeg = true
	}
	ns, se := twoSum(acc.s, v)
	if isNonFinite(ns) {
		acc.nonFin = true
		return
	}
	acc.s = ns
	acc.c += se
	acc.errL1 += math.Abs(se)
	acc.absL1 += math.Abs(v)
	acc.count++
}

func (acc *dot2Acc) addProd(a, b float64) {
	if a == 0 || b == 0 {
		return
	}
	p, pe := twoProd(a, b)
	pBits := math.Float64bits(p)
	const signMask = uint64(1) << 63
	const expMask = uint64(0x7ff0000000000000)
	if (pBits&expMask) == expMask || isNonFinite(pe) {
		acc.nonFin = true
		return
	}
	if (pBits & signMask) == 0 {
		acc.hasPos = true
	} else {
		acc.hasNeg = true
	}
	absP := math.Abs(p)
	if absP < twoProdExactMin {
		acc.lowCount++
	}
	ns, se := twoSum(acc.s, p)
	if isNonFinite(ns) {
		acc.nonFin = true
		return
	}
	acc.s = ns
	acc.c += pe + se
	acc.errL1 += math.Abs(pe) + math.Abs(se)
	acc.absL1 += absP
	acc.count++
}

func (acc *dot2Acc) result() (val, errBound float64, ok bool) {
	if acc.nonFin || isNonFinite(acc.c) || isNonFinite(acc.errL1) {
		return 0, 0, false
	}
	if acc.count == 0 {
		return 0, 0, true
	}
	val, finalRem := twoSum(acc.s, acc.c)
	if isNonFinite(val) {
		return 0, 0, false
	}
	ku := float64(acc.count+2) * unitRoundoff64
	if ku >= 0.5 {
		return 0, 0, false
	}
	gamma := ku / (1.0 - ku)
	errBound = 2.0*(math.Abs(finalRem)+gamma*acc.errL1) + float64(acc.lowCount)*math.SmallestNonzeroFloat64
	if isNonFinite(errBound) {
		return 0, 0, false
	}
	return val, errBound, true
}

func safeTermProd(c, x float64) float64 {
	if c == 0 {
		return 0
	}
	return c * x
}

func tightenRowLeVerifyBounds(cols []int, vals []float64, rhs, sign float64, lb, ub []float64) (infeasible bool) {
	d := len(cols)
	if d == 0 {
		return sign*rhs < 0
	}
	missingCnt := 0
	missingIdx := -1
	anyTargetInf := false
	for k := range d {
		c := cols[k]
		ak := sign * vals[k]
		if ak == 0 {
			continue
		}
		if (ak > 0 && math.IsInf(ub[c], 1)) || (ak < 0 && math.IsInf(lb[c], -1)) {
			anyTargetInf = true
		}
		if (ak > 0 && math.IsInf(lb[c], -1)) || (ak < 0 && math.IsInf(ub[c], 1)) {
			missingCnt++
			missingIdx = k
			if missingCnt >= 2 {
				return false
			}
		}
	}
	if !anyTargetInf {
		return false
	}

	applyTarget := func(t int) bool {
		c := cols[t]
		at := sign * vals[t]
		if at == 0 {
			return false
		}
		if at > 0 && !math.IsInf(ub[c], 1) {
			return false
		}
		if at < 0 && !math.IsInf(lb[c], -1) {
			return false
		}
		var acc dot2Acc
		acc.addVal(sign * rhs)
		for k := range d {
			if k == t {
				continue
			}
			ak := sign * vals[k]
			if ak == 0 {
				continue
			}
			ext := lb[cols[k]]
			if ak < 0 {
				ext = ub[cols[k]]
			}
			acc.addProd(-ak, ext)
		}
		numVal, numErr, ok := acc.result()
		if !ok {
			return false
		}
		hi := numVal + numErr
		if numErr > 0 && !math.IsNaN(hi) && !math.IsInf(hi, 0) {
			hi = nextUp(hi)
		}
		if math.IsNaN(hi) || math.IsInf(hi, 0) {
			return false
		}
		q := hi / at
		if math.IsNaN(q) || math.IsInf(q, 0) {
			return false
		}
		if at > 0 {
			var bnd float64
			switch {
			case q == 0 && hi <= 0:
				bnd = 0
			case q == 0 && hi > 0:
				bnd = math.SmallestNonzeroFloat64
			default:
				bnd = nextUp(q)
			}
			if !math.IsInf(bnd, 1) && bnd < ub[c] {
				ub[c] = bnd
				if lb[c] > ub[c] {
					return true
				}
			}
		} else {
			var bnd float64
			switch {
			case q == 0 && hi <= 0:
				bnd = 0
			case q == 0 && hi > 0:
				bnd = -math.SmallestNonzeroFloat64
			default:
				bnd = nextDown(q)
			}
			if !math.IsInf(bnd, -1) && bnd > lb[c] {
				lb[c] = bnd
				if lb[c] > ub[c] {
					return true
				}
			}
		}
		return false
	}

	if missingCnt == 1 {
		return applyTarget(missingIdx)
	}
	for t := range d {
		if applyTarget(t) {
			return true
		}
	}
	return false
}

func (s *LPSolver) computeVerifyBounds() (effLB, effUB []float64, provenInfeasible, invalid bool) {
	p := s.prob
	n := p.numVars
	effLB = make([]float64, n)
	effUB = make([]float64, n)
	hasInf := false
	for j := range n {
		lbj := s.unscaledBound(j, false)
		ubj := s.unscaledBound(j, true)
		if math.IsNaN(lbj) || math.IsNaN(ubj) {
			return nil, nil, false, true
		}
		if lbj > ubj {
			return nil, nil, true, false
		}
		if math.IsInf(lbj, -1) || math.IsInf(ubj, 1) {
			hasInf = true
		}
		effLB[j] = lbj
		effUB[j] = ubj
	}
	if !hasInf {
		return effLB, effUB, false, false
	}
	for range 2 {
		for i := range p.numConstraints {
			st, en := p.rowPtr[i], p.rowPtr[i+1]
			cols := p.colIdx[st:en]
			vals := p.rowVal[st:en]
			rhs := p.rowRHS[i]
			switch p.rowSense[i] {
			case LessEqual:
				if tightenRowLeVerifyBounds(cols, vals, rhs, 1.0, effLB, effUB) {
					return effLB, effUB, true, false
				}
			case GreaterEqual:
				if tightenRowLeVerifyBounds(cols, vals, rhs, -1.0, effLB, effUB) {
					return effLB, effUB, true, false
				}
			case Equal:
				if tightenRowLeVerifyBounds(cols, vals, rhs, 1.0, effLB, effUB) ||
					tightenRowLeVerifyBounds(cols, vals, rhs, -1.0, effLB, effUB) {
					return effLB, effUB, true, false
				}
			}
		}
		for _, dr := range s.extraRows {
			vals := dr.Val
			rhs := dr.RHS
			if s.scaled && dr.OrigVal != nil {
				vals = dr.OrigVal
				rhs = dr.OrigRHS
			}
			if tightenRowLeVerifyBounds(dr.ColIdx, vals, rhs, 1.0, effLB, effUB) {
				return effLB, effUB, true, false
			}
		}
	}
	return effLB, effUB, false, false
}

func (s *LPSolver) exactColDotSign(w []float64, col int) int {
	p := s.prob
	baseM := p.numConstraints
	sum := new(big.Rat)
	term := new(big.Rat)
	rv := new(big.Rat)
	for q := p.colPtr[col]; q < p.colPtr[col+1]; q++ {
		r := p.rowIdx[q]
		if uint(r) < uint(baseM) && w[r] != 0 && p.colVal[q] != 0 {
			term.SetFloat64(w[r])
			rv.SetFloat64(p.colVal[q])
			term.Mul(term, rv)
			sum.Add(sum, term)
		}
	}
	for e, dr := range s.extraRows {
		wr := w[baseM+e]
		if wr == 0 {
			continue
		}
		vals := dr.Val
		if s.scaled && dr.OrigVal != nil {
			vals = dr.OrigVal
		}
		for k, c := range dr.ColIdx {
			if c == col && vals[k] != 0 {
				term.SetFloat64(wr)
				rv.SetFloat64(vals[k])
				term.Mul(term, rv)
				sum.Add(sum, term)
			}
		}
	}
	return sum.Sign()
}

// verifyUnscaledFarkas evaluates a basis-free Farkas infeasibility certificate directly in
// original unscaled problem space across all structural columns (basic, nonbasic, and fixed)
// and slacks: max_{x in [lb, ub], s in [slb, sub]} w^T (A x + s) < w^T b.
func (s *LPSolver) verifyUnscaledFarkas(yScaled []float64, sign float64) bool {
	p := s.prob
	n := p.numVars
	baseM := p.numConstraints
	m := s.TotalRows()
	if len(yScaled) < m || m == 0 {
		return false
	}

	effLB, effUB, provenInf, invalid := s.computeVerifyBounds()
	if invalid {
		return false
	}
	if provenInf {
		return true
	}

	w := make([]float64, m)
	wNorm := 0.0
	for i := range m {
		wi := sign * yScaled[i] * s.rowScaleOf(i)
		if math.IsNaN(wi) || math.IsInf(wi, 0) {
			return false
		}
		// Project into the exact Farkas dual cone before forming w^T A and w^T b
		// so ~1e-16 BTRAN roundoff on inactive inequality rows never invalidates a certificate.
		if i < baseM {
			switch p.rowSense[i] {
			case LessEqual:
				if wi > 0 {
					wi = 0
				}
			case GreaterEqual:
				if wi < 0 {
					wi = 0
				}
			}
		} else if wi > 0 {
			wi = 0
		}
		w[i] = wi
		if av := math.Abs(wi); av > wNorm {
			wNorm = av
		}
	}
	if wNorm == 0 {
		return false
	}
	_, wExp := math.Frexp(wNorm)
	var bAcc dot2Acc
	for i := range m {
		wi := math.Ldexp(w[i], -wExp)
		w[i] = wi
		bAcc.addProd(wi, s.unscaledRowRHS(i))
	}
	wDotB, wDotBErr, okB := bAcc.result()
	if !okB {
		return false
	}

	colAcc := s.ws.ensureDotAcc(n)
	for j := range n {
		acc := &colAcc[j]
		for q := p.colPtr[j]; q < p.colPtr[j+1]; q++ {
			r := p.rowIdx[q]
			if uint(r) < uint(baseM) {
				acc.addProd(w[r], p.colVal[q])
			}
		}
	}
	for e, dr := range s.extraRows {
		wr := w[baseM+e]
		if wr == 0 {
			continue
		}
		vals := dr.Val
		if s.scaled && dr.OrigVal != nil {
			vals = dr.OrigVal
		}
		for k, c := range dr.ColIdx {
			if uint(c) < uint(n) {
				colAcc[c].addProd(wr, vals[k])
			}
		}
	}

	var lhsAcc dot2Acc
	extraBoundErr := 0.0
	for j := range n {
		lbj := effLB[j]
		ubj := effUB[j]
		if lbj > ubj {
			return true
		}
		acc := &colAcc[j]
		a, errBound, okA := acc.result()
		if !okA {
			return false
		}
		aLo := a - errBound
		aHi := a + errBound
		if math.IsNaN(aLo) || math.IsInf(aLo, 0) || math.IsNaN(aHi) || math.IsInf(aHi, 0) {
			return false
		}
		hasL := !math.IsInf(lbj, -1)
		hasU := !math.IsInf(ubj, 1)
		if !hasU || !hasL {
			if math.Abs(a) <= errBound {
				sgn := s.exactColDotSign(w, j)
				if (!hasU && sgn > 0) || (!hasL && sgn < 0) {
					return false
				}
				if sgn == 0 {
					aLo, aHi = 0, 0
				} else if sgn < 0 {
					aHi = min(aHi, 0)
				} else {
					aLo = max(aLo, 0)
				}
			} else if (!hasU && aHi > 0) || (!hasL && aLo < 0) {
				return false
			}
		}
		var cMax float64
		switch {
		case hasL && hasU:
			cMax = max(max(safeTermProd(aLo, lbj), safeTermProd(aLo, ubj)), max(safeTermProd(aHi, lbj), safeTermProd(aHi, ubj)))
		case hasL:
			cMax = max(safeTermProd(aLo, lbj), safeTermProd(aHi, lbj))
		case hasU:
			cMax = max(safeTermProd(aLo, ubj), safeTermProd(aHi, ubj))
		default:
			cMax = 0
		}
		if math.IsNaN(cMax) || math.IsInf(cMax, 0) {
			return false
		}
		extraBoundErr += 2.0 * unitRoundoff64 * math.Abs(cMax)
		lhsAcc.addVal(cMax)
	}

	for i := range m {
		wi := w[i]
		if wi == 0 {
			continue
		}
		var slb, sub float64
		if i < baseM {
			switch p.rowSense[i] {
			case LessEqual:
				slb, sub = 0, math.Inf(1)
			case GreaterEqual:
				slb, sub = math.Inf(-1), 0
			case Equal:
				slb, sub = 0, 0
			}
		} else {
			slb, sub = 0, math.Inf(1)
		}
		if wi > 0 && math.IsInf(sub, 1) {
			return false
		}
		if wi < 0 && math.IsInf(slb, -1) {
			return false
		}
		sMax := max(safeTermProd(wi, slb), safeTermProd(wi, sub))
		if math.IsNaN(sMax) || math.IsInf(sMax, 0) {
			return false
		}
		extraBoundErr += 2.0 * unitRoundoff64 * math.Abs(sMax)
		lhsAcc.addVal(sMax)
	}

	maxLHS, lhsErr, okLHS := lhsAcc.result()
	if !okLHS || math.IsNaN(extraBoundErr) || math.IsInf(extraBoundErr, 0) {
		return false
	}
	tol := max(1e-9, 1e-10*(bAcc.absL1+lhsAcc.absL1))
	return maxLHS+lhsErr+extraBoundErr < wDotB-wDotBErr-tol
}

type ratEqEntry struct {
	col int
	val *big.Rat
}

func (s *LPSolver) buildFarkasTransposeSystem(unscaledRHS []float64) ([][]ratEqEntry, []*big.Rat, bool) {
	p := s.prob
	n := p.numVars
	baseM := p.numConstraints
	m := s.TotalRows()
	eqEntries := make([][]ratEqEntry, m)
	eqRHS := make([]*big.Rat, m)

	for q := range m {
		bVar := s.ws.basis[q]
		r := new(big.Rat)
		if unscaledRHS[q] != 0 {
			rhsVal := unscaledRHS[q]
			if s.scaled {
				if bVar < n {
					rhsVal *= s.invColScale[bVar]
				} else {
					rhsVal *= s.rowScaleOf(bVar - n)
				}
			}
			if math.IsNaN(rhsVal) || math.IsInf(rhsVal, 0) {
				return nil, nil, false
			}
			r.SetFloat64(rhsVal)
		}
		eqRHS[q] = r
		if bVar < n {
			var ents []ratEqEntry
			for idx := p.colPtr[bVar]; idx < p.colPtr[bVar+1]; idx++ {
				ri := p.rowIdx[idx]
				if uint(ri) < uint(baseM) && p.colVal[idx] != 0 {
					ents = append(ents, ratEqEntry{col: ri, val: new(big.Rat).SetFloat64(p.colVal[idx])})
				}
			}
			for e, dr := range s.extraRows {
				vals := dr.Val
				if s.scaled && dr.OrigVal != nil {
					vals = dr.OrigVal
				}
				for k, c := range dr.ColIdx {
					if c == bVar && vals[k] != 0 {
						ents = append(ents, ratEqEntry{col: baseM + e, val: new(big.Rat).SetFloat64(vals[k])})
					}
				}
			}
			eqEntries[q] = ents
		} else {
			si := bVar - n
			if uint(si) >= uint(m) {
				return nil, nil, false
			}
			eqEntries[q] = []ratEqEntry{{col: si, val: big.NewRat(1, 1)}}
		}
		if len(eqEntries[q]) == 0 {
			return nil, nil, false
		}
	}
	return eqEntries, eqRHS, true
}

func solveSparseRationalSystem(eqEntries [][]ratEqEntry, eqRHS []*big.Rat, maxNucleus int) ([]*big.Rat, bool) {
	m := len(eqEntries)
	colEqs := make([][]int, m)
	eqActive := make([]bool, m)
	eqDeg := make([]int, m)
	varDeg := make([]int, m)
	for q, ents := range eqEntries {
		eqActive[q] = true
		eqDeg[q] = len(ents)
		for _, ent := range ents {
			colEqs[ent.col] = append(colEqs[ent.col], q)
			varDeg[ent.col]++
		}
	}

	w := make([]*big.Rat, m)
	for i := range m {
		w[i] = new(big.Rat)
	}
	varKnown := make([]bool, m)
	varDeferred := make([]bool, m)
	type backStep struct {
		eq  int
		col int
	}
	var backStack []backStep
	var rowQ, colQ []int
	for q := range m {
		if eqDeg[q] == 1 {
			rowQ = append(rowQ, q)
		}
	}
	for i := range m {
		if varDeg[i] == 0 {
			return nil, false
		}
		if varDeg[i] == 1 {
			colQ = append(colQ, i)
		}
	}

	tmp := new(big.Rat)
	accR := new(big.Rat)
	for len(rowQ) > 0 || len(colQ) > 0 {
		for len(rowQ) > 0 {
			q := rowQ[len(rowQ)-1]
			rowQ = rowQ[:len(rowQ)-1]
			if !eqActive[q] || eqDeg[q] != 1 {
				continue
			}
			targetCol := -1
			var targetVal *big.Rat
			accR.Set(eqRHS[q])
			for _, ent := range eqEntries[q] {
				if varKnown[ent.col] {
					if w[ent.col].Sign() != 0 {
						tmp.Mul(ent.val, w[ent.col])
						accR.Sub(accR, tmp)
					}
				} else if !varDeferred[ent.col] {
					targetCol = ent.col
					targetVal = ent.val
				}
			}
			if targetCol < 0 || targetVal.Sign() == 0 {
				return nil, false
			}
			w[targetCol].Quo(accR, targetVal)
			varKnown[targetCol] = true
			eqActive[q] = false
			for _, q2 := range colEqs[targetCol] {
				if !eqActive[q2] {
					continue
				}
				eqDeg[q2]--
				if eqDeg[q2] == 1 {
					rowQ = append(rowQ, q2)
				}
			}
		}
		for len(colQ) > 0 && len(rowQ) == 0 {
			c := colQ[len(colQ)-1]
			colQ = colQ[:len(colQ)-1]
			if varKnown[c] || varDeferred[c] || varDeg[c] != 1 {
				continue
			}
			actEq := -1
			for _, q := range colEqs[c] {
				if eqActive[q] {
					actEq = q
					break
				}
			}
			if actEq < 0 {
				return nil, false
			}
			backStack = append(backStack, backStep{eq: actEq, col: c})
			varDeferred[c] = true
			eqActive[actEq] = false
			for _, ent := range eqEntries[actEq] {
				if !varKnown[ent.col] && !varDeferred[ent.col] {
					varDeg[ent.col]--
					if varDeg[ent.col] == 1 {
						colQ = append(colQ, ent.col)
					}
				}
			}
		}
	}

	var nucEqs, nucVars []int
	nucVarPos := make([]int, m)
	for i := range m {
		nucVarPos[i] = -1
		if eqActive[i] {
			nucEqs = append(nucEqs, i)
		}
		if !varKnown[i] && !varDeferred[i] {
			nucVarPos[i] = len(nucVars)
			nucVars = append(nucVars, i)
		}
	}
	nNuc := len(nucVars)
	if len(nucEqs) != nNuc || nNuc > maxNucleus {
		return nil, false
	}

	if nNuc > 0 {
		mat := make([][]*big.Rat, nNuc)
		for rowIdx, q := range nucEqs {
			row := make([]*big.Rat, nNuc+1)
			for k := range nNuc {
				row[k] = new(big.Rat)
			}
			rhsR := new(big.Rat).Set(eqRHS[q])
			for _, ent := range eqEntries[q] {
				if varKnown[ent.col] {
					if w[ent.col].Sign() != 0 {
						tmp.Mul(ent.val, w[ent.col])
						rhsR.Sub(rhsR, tmp)
					}
				} else if pos := nucVarPos[ent.col]; pos >= 0 {
					row[pos].Set(ent.val)
				} else {
					return nil, false
				}
			}
			row[nNuc] = rhsR
			mat[rowIdx] = row
		}

		factor := new(big.Rat)
		for col := range nNuc {
			piv := -1
			for r := col; r < nNuc; r++ {
				if mat[r][col].Sign() != 0 {
					piv = r
					break
				}
			}
			if piv == -1 {
				return nil, false
			}
			if piv != col {
				mat[col], mat[piv] = mat[piv], mat[col]
			}
			invPiv := new(big.Rat).Inv(mat[col][col])
			for c := col; c <= nNuc; c++ {
				if mat[col][c].Sign() != 0 {
					mat[col][c].Mul(mat[col][c], invPiv)
				}
			}
			for r := range nNuc {
				if r == col || mat[r][col].Sign() == 0 {
					continue
				}
				factor.Set(mat[r][col])
				mat[r][col].SetInt64(0)
				for c := col + 1; c <= nNuc; c++ {
					if mat[col][c].Sign() != 0 {
						tmp.Mul(factor, mat[col][c])
						mat[r][c].Sub(mat[r][c], tmp)
					}
				}
			}
		}
		for k, origCol := range nucVars {
			w[origCol].Set(mat[k][nNuc])
			varKnown[origCol] = true
		}
	}

	for _, bs := range slices.Backward(backStack) {
		accR.Set(eqRHS[bs.eq])
		var pivVal *big.Rat
		for _, ent := range eqEntries[bs.eq] {
			if ent.col == bs.col {
				pivVal = ent.val
			} else if varKnown[ent.col] {
				if w[ent.col].Sign() != 0 {
					tmp.Mul(ent.val, w[ent.col])
					accR.Sub(accR, tmp)
				}
			} else {
				return nil, false
			}
		}
		if pivVal == nil || pivVal.Sign() == 0 {
			return nil, false
		}
		w[bs.col].Quo(accR, pivVal)
		varKnown[bs.col] = true
	}

	for q := range m {
		if eqActive[q] && eqDeg[q] == 0 {
			accR.Set(eqRHS[q])
			for _, ent := range eqEntries[q] {
				if w[ent.col].Sign() != 0 {
					tmp.Mul(ent.val, w[ent.col])
					accR.Sub(accR, tmp)
				}
			}
			if accR.Sign() != 0 {
				return nil, false
			}
		}
	}
	return w, true
}

func (s *LPSolver) checkExactFarkasCertificate(w []*big.Rat, effLB, effUB []float64) bool {
	p := s.prob
	n := p.numVars
	baseM := p.numConstraints
	m := s.TotalRows()

	anyNonZero := false
	wDotB := new(big.Rat)
	tmp := new(big.Rat)
	for i := range m {
		wi := w[i]
		if i < baseM {
			switch p.rowSense[i] {
			case LessEqual:
				if wi.Sign() > 0 {
					wi.SetInt64(0)
				}
			case GreaterEqual:
				if wi.Sign() < 0 {
					wi.SetInt64(0)
				}
			}
		} else if wi.Sign() > 0 {
			wi.SetInt64(0)
		}
		if wi.Sign() != 0 {
			anyNonZero = true
			rhs := s.unscaledRowRHS(i)
			if rhs != 0 {
				tmp.SetFloat64(rhs)
				tmp.Mul(tmp, wi)
				wDotB.Add(wDotB, tmp)
			}
		}
	}
	if !anyNonZero {
		return false
	}

	maxLHS := new(big.Rat)
	aj := new(big.Rat)
	b1 := new(big.Rat)
	b2 := new(big.Rat)
	for j := range n {
		lbj, ubj := effLB[j], effUB[j]
		if lbj > ubj {
			return true
		}
		aj.SetInt64(0)
		for idx := p.colPtr[j]; idx < p.colPtr[j+1]; idx++ {
			ri := p.rowIdx[idx]
			if uint(ri) < uint(baseM) && w[ri].Sign() != 0 && p.colVal[idx] != 0 {
				tmp.SetFloat64(p.colVal[idx])
				tmp.Mul(tmp, w[ri])
				aj.Add(aj, tmp)
			}
		}
		for e, dr := range s.extraRows {
			if w[baseM+e].Sign() == 0 {
				continue
			}
			vals := dr.Val
			if s.scaled && dr.OrigVal != nil {
				vals = dr.OrigVal
			}
			for k, c := range dr.ColIdx {
				if c == j && vals[k] != 0 {
					tmp.SetFloat64(vals[k])
					tmp.Mul(tmp, w[baseM+e])
					aj.Add(aj, tmp)
				}
			}
		}
		sgn := aj.Sign()
		if sgn == 0 {
			continue
		}
		hasL := !math.IsInf(lbj, -1)
		hasU := !math.IsInf(ubj, 1)
		if (!hasU && sgn > 0) || (!hasL && sgn < 0) {
			return false
		}
		switch {
		case hasL && hasU:
			b1.SetFloat64(lbj)
			b1.Mul(b1, aj)
			b2.SetFloat64(ubj)
			b2.Mul(b2, aj)
			if b2.Cmp(b1) > 0 {
				maxLHS.Add(maxLHS, b2)
			} else {
				maxLHS.Add(maxLHS, b1)
			}
		case hasL:
			b1.SetFloat64(lbj)
			b1.Mul(b1, aj)
			maxLHS.Add(maxLHS, b1)
		case hasU:
			b2.SetFloat64(ubj)
			b2.Mul(b2, aj)
			maxLHS.Add(maxLHS, b2)
		}
	}
	return maxLHS.Cmp(wDotB) < 0
}

// verifyExactRationalFarkas solves the unscaled transpose basis system B_orig^T w = d in exact
// rational arithmetic (peeling slack and singleton basis equations before factoring any remaining
// nucleus of size <= 64) when floating-point BTRAN rounding prevents certifying an infeasible LP
// containing free or unbounded columns with non-dyadic multipliers.
func (s *LPSolver) verifyExactRationalFarkas(unscaledRHS []float64) bool {
	const maxExactRatRows = 64
	m := s.TotalRows()
	if m == 0 || len(unscaledRHS) < m {
		return false
	}
	effLB, effUB, provenInf, invalid := s.computeVerifyBounds()
	if invalid {
		return false
	}
	if provenInf {
		return true
	}
	eqEntries, eqRHS, ok := s.buildFarkasTransposeSystem(unscaledRHS)
	if !ok {
		return false
	}
	w, ok := solveSparseRationalSystem(eqEntries, eqRHS, maxExactRatRows)
	if !ok {
		return false
	}
	return s.checkExactFarkasCertificate(w, effLB, effUB)
}

func (s *LPSolver) addUnboundedBasisTilt(rhs []float64, skipRow int, sign float64) bool {
	ws := s.ws
	n := s.prob.numVars
	m := s.TotalRows()
	basis := ws.basis[:m]
	tilted := false
	const tiltMag = 1e-11
	for q, bVar := range basis {
		if q == skipRow || bVar >= n {
			continue
		}
		hasL := !math.IsInf(ws.lb[bVar], -1)
		hasU := !math.IsInf(ws.ub[bVar], 1)
		if hasL && !hasU {
			rhs[q] -= sign * tiltMag
			tilted = true
		} else if !hasL && hasU {
			rhs[q] += sign * tiltMag
			tilted = true
		}
	}
	return tilted
}

// verifyDualInfeasibleRow confirms a dual-simplex Farkas infeasibility certificate in
// original unscaled problem space across all columns using an un-dropped BTRAN solve.
func (s *LPSolver) verifyDualInfeasibleRow(leaveRow int, leaveDir float64) bool {
	ws := s.ws
	m := s.TotalRows()
	if uint(leaveRow) >= uint(m) {
		return false
	}

	sign := -1.0
	if leaveDir < 0 {
		sign = 1.0
	}
	rho := make([]float64, m)
	rho[leaveRow] = 1.0
	ws.lu.BTRANExact(rho)
	if s.verifyUnscaledFarkas(rho, sign) {
		return true
	}

	clear(rho)
	rho[leaveRow] = 1.0
	if s.addUnboundedBasisTilt(rho, leaveRow, sign) {
		ws.lu.BTRANExact(rho)
		if s.verifyUnscaledFarkas(rho, sign) {
			return true
		}
	}

	clear(rho)
	rho[leaveRow] = sign
	return s.verifyExactRationalFarkas(rho)
}

// verifyPhase1Infeasible confirms a Phase I infeasibility certificate in original
// unscaled problem space across all columns using an un-dropped BTRAN solve.
func (s *LPSolver) verifyPhase1Infeasible() bool {
	ws := s.ws
	m := s.TotalRows()
	y := make([]float64, m)
	for i := range m {
		y[i] = ws.workCost[ws.basis[i]]
	}
	ws.lu.BTRANExact(y)
	if s.verifyUnscaledFarkas(y, 1.0) {
		return true
	}

	for i := range m {
		y[i] = ws.workCost[ws.basis[i]]
	}
	if s.addUnboundedBasisTilt(y, -1, 1.0) {
		ws.lu.BTRANExact(y)
		if s.verifyUnscaledFarkas(y, 1.0) {
			return true
		}
	}

	for i := range m {
		y[i] = ws.workCost[ws.basis[i]]
	}
	return s.verifyExactRationalFarkas(y)
}

// reinitSmallestMagnitudeCrash resets the basis to all slacks while placing boxed nonbasic
// structurals at their smallest-magnitude bound so Phase I avoids extreme upper-bound cancellation.
func (s *LPSolver) reinitSmallestMagnitudeCrash() {
	n := s.prob.numVars
	m := s.TotalRows()
	ws := s.ws
	savedLB := slices.Clone(ws.lb[:n])
	savedUB := slices.Clone(ws.ub[:n])
	var savedOrigLB, savedOrigUB []float64
	if s.scaled {
		savedOrigLB = slices.Clone(s.origLB)
		savedOrigUB = slices.Clone(s.origUB)
	}
	s.InitCrashBasis()
	copy(ws.lb[:n], savedLB)
	copy(ws.ub[:n], savedUB)
	if s.scaled {
		copy(s.origLB, savedOrigLB)
		copy(s.origUB, savedOrigUB)
	}
	for j := range n {
		lb, ub := ws.lb[j], ws.ub[j]
		ws.basicRow[j] = -1
		switch {
		case lb == ub:
			ws.status[j] = statusFixed
			ws.x[j] = lb
		case !math.IsInf(lb, -1) && !math.IsInf(ub, 1):
			if math.Abs(lb) <= math.Abs(ub) {
				ws.status[j] = statusAtLower
				ws.x[j] = lb
			} else {
				ws.status[j] = statusAtUpper
				ws.x[j] = ub
			}
		case !math.IsInf(lb, -1):
			ws.status[j] = statusAtLower
			ws.x[j] = lb
		case !math.IsInf(ub, 1):
			ws.status[j] = statusAtUpper
			ws.x[j] = ub
		default:
			ws.status[j] = statusSuperBasic
			ws.x[j] = 0
		}
	}
	for i := range m {
		slack := n + i
		ws.basis[i] = slack
		ws.basicRow[slack] = i
		ws.status[slack] = statusBasic
		ws.dse[i] = 1.0
	}
	s.luValid = false
	s.dualValid = false
}
