/-
GoblinFormal.Track1B: Verified Combinatorial MAD Optimality Checker and MILP Epigraph Bound.
Certifies exact rational solutions for separable group-item L1/MAD allocation problems
(with optional baselines, step-rounding penalties, and bijective designated items),
proving per-group continuous/integer optimality via subgradient duality, global
combinatorial optimality via verified subset-bitmask dynamic programming, and a lower
bound on every feasible point of the algebraic MILP epigraph formulation.
-/

import GoblinFormal.Common.Basic
import GoblinFormal.Track1

namespace GoblinFormal.Track1B

open GoblinFormal
open GoblinFormal.Track1

/-! ### 1. Problem Formulation and Exact Rational Semantics -/

/-- Exact rational specification of a separable group-item L1/MAD problem. -/
structure MADInstance where
  /-- Number of groups `G`. -/
  numGroups : Nat
  /-- Number of items `I`. -/
  numItems : Nat
  /-- Number of time periods `T`. -/
  numPeriods : Nat
  /-- Per-group baseline series `b_{g,t}`. -/
  baselines : Fin numGroups → Fin numPeriods → Rat
  /-- Per-item period contribution `a_{i,t}`. -/
  items : Fin numItems → Fin numPeriods → Rat
  /-- Whether step-rounding penalties `w_r |m_g - B n_g|` are active. -/
  rounded : Bool
  /-- Rounding step size `B > 0` (used when `rounded = true`). -/
  step : Rat
  /-- Rounding penalty weight `w_r > 0` (used when `rounded = true`). -/
  roundWeight : Rat
  /-- Minimum allowed integer step count (`0` when `allowZeroStep`, else `1`). -/
  nMin : Int
  /-- Optional bijective designated-item set of size `G` requiring distinct groups. -/
  designated : Option (Fin numGroups → Fin numItems)

/-- Group series `y_t(g, S) = b_{g,t} + ∑_{i ∈ S} a_{i,t}` over exact `Rat`. -/
def groupSeries (inst : MADInstance) (g : Fin inst.numGroups)
    (S : Fin inst.numItems → Bool) (t : Fin inst.numPeriods) : Rat :=
  inst.baselines g t + finSum inst.numItems (fun i => if S i then inst.items i t else 0)

/-- Unrounded group L1 objective `∑_t |y_t - m|`. -/
def groupObjUnrounded (T : Nat) (y : Fin T → Rat) (m : Rat) : Rat :=
  finSum T (fun t => (y t - m).abs)

/-- Rounded group L1 + step-penalty objective `∑_t |y_t - m| + w_r |m - B n|`. -/
def groupObjRounded (T : Nat) (y : Fin T → Rat) (step wr m : Rat) (n : Int) : Rat :=
  finSum T (fun t => (y t - m).abs) + wr * (m - step * (n : Rat)).abs

/-- Group objective dispatching on `inst.rounded`. -/
def groupObj (inst : MADInstance) (g : Fin inst.numGroups)
    (S : Fin inst.numItems → Bool) (m : Rat) (n : Int) : Rat :=
  if inst.rounded then
    groupObjRounded inst.numPeriods (groupSeries inst g S) inst.step inst.roundWeight m n
  else
    groupObjUnrounded inst.numPeriods (groupSeries inst g S) m

/-- Total MAD objective across all groups for an assignment, levels, and steps. -/
def totalMADObj (inst : MADInstance)
    (assign : Fin inst.numItems → Fin inst.numGroups)
    (levels : Fin inst.numGroups → Rat)
    (steps : Fin inst.numGroups → Int) : Rat :=
  finSum inst.numGroups (fun g => groupObj inst g (fun i => assign i == g) (levels g) (steps g))

/-- Feasibility of an item-to-group assignment (enforcing distinct groups on designated items). -/
def ValidMADAssignment (inst : MADInstance)
    (assign : Fin inst.numItems → Fin inst.numGroups) : Prop :=
  match inst.designated with
  | none => True
  | some d => ∀ g₁ g₂ : Fin inst.numGroups, assign (d g₁) = assign (d g₂) → g₁ = g₂

/-- Feasibility of per-group continuous levels `m_g ≥ 0` and integer steps `n_g ≥ nMin`. -/
def ValidMADLevelsSteps (inst : MADInstance)
    (levels : Fin inst.numGroups → Rat)
    (steps : Fin inst.numGroups → Int) : Prop :=
  (∀ g : Fin inst.numGroups, 0 ≤ levels g) ∧
  (inst.rounded = true → ∀ g : Fin inst.numGroups, inst.nMin ≤ steps g)

/-- Witness certificate produced by a MAD solver. -/
structure MADCert (inst : MADInstance) where
  /-- Item-to-group assignment `σ : Fin I → Fin G`. -/
  assign : Fin inst.numItems → Fin inst.numGroups
  /-- Per-group levels `m_g ≥ 0`. -/
  levels : Fin inst.numGroups → Rat
  /-- Per-group integer step counts `n_g` (`0` when unrounded). -/
  steps : Fin inst.numGroups → Int
  /-- Claimed exact objective value (checked against `totalMADObj`). -/
  objective : Rat
  /-- Claimed outward global lower bound (`bestBound ≤ objective`). -/
  bestBound : Rat

/-! ### 2. Elementary `Rat` Order/Field Helpers and Subgradient Duality -/

private theorem rat_lt_or_eq_of_le {a b : Rat} (h : a ≤ b) : a < b ∨ a = b := by
  by_cases hlt : a < b
  · exact Or.inl hlt
  · exact Or.inr (Rat.le_antisymm h (Rat.not_lt.mp hlt))

private theorem rat_lt_trichotomy (a b : Rat) : a < b ∨ a = b ∨ b < a := by
  rcases Rat.le_total (a := a) (b := b) with hab | hba
  · rcases rat_lt_or_eq_of_le hab with h | h
    · exact Or.inl h
    · exact Or.inr (Or.inl h)
  · rcases rat_lt_or_eq_of_le hba with h | h
    · exact Or.inr (Or.inr h)
    · exact Or.inr (Or.inl h.symm)

private theorem rat_min_le_left {a b : Rat} : min a b ≤ a := by
  rw [Rat.min_def]
  split
  · exact Rat.le_refl
  · next h => exact Rat.le_of_lt (Rat.not_le.mp h)

private theorem rat_min_le_right {a b : Rat} : min a b ≤ b := by
  rw [Rat.min_def]
  split
  · assumption
  · exact Rat.le_refl

private theorem rat_div_self {a : Rat} (ha : a ≠ 0) : a / a = 1 := by
  rw [Rat.div_def, Rat.mul_inv_cancel a ha]

private theorem rat_neg_div (a b : Rat) : (-a) / b = -(a / b) := by
  rw [Rat.div_def, Rat.div_def, Rat.neg_mul]

private theorem rat_neg_abs_le (a : Rat) : -a.abs ≤ a :=
  (rat_abs_le_iff.mp Rat.le_refl).1

private theorem rat_mul_le_abs_of_le_one {s x : Rat} (hlo : -1 ≤ s) (hhi : s ≤ 1) :
    s * x ≤ x.abs := by
  have hsabs : s.abs ≤ 1 := rat_abs_le_iff.mpr ⟨hlo, hhi⟩
  have h1 : s * x ≤ (s * x).abs := rat_le_abs (s * x)
  rw [rat_abs_mul] at h1
  have h2 : s.abs * x.abs ≤ 1 * x.abs :=
    Rat.mul_le_mul_of_nonneg_right hsabs Rat.abs_nonneg
  rw [Rat.one_mul] at h2
  exact Rat.le_trans h1 h2

private theorem abs_sub_ge_subgrad {y m mStar s : Rat}
    (hlo : -1 ≤ s) (hhi : s ≤ 1)
    (hlt : y < mStar → s = 1) (hgt : mStar < y → s = -1) :
    (y - mStar).abs + s * (m - mStar) ≤ (y - m).abs := by
  rcases rat_lt_trichotomy y mStar with hylt | hyeq | hygt
  · have hs : s = 1 := hlt hylt
    subst hs
    have hneg : y - mStar ≤ 0 := by
      have := rat_sub_le_sub (Rat.le_of_lt hylt) (Rat.le_refl (a := mStar))
      rwa [Rat.sub_self] at this
    rw [Rat.abs_of_nonpos hneg, Rat.one_mul]
    have hcalc : -(y - mStar) + (m - mStar) = -(y - m) := by
      rw [Rat.sub_eq_add_neg, Rat.sub_eq_add_neg, Rat.sub_eq_add_neg,
          Rat.neg_add, Rat.neg_neg, Rat.neg_add, Rat.neg_neg]
      rw [Rat.add_assoc, Rat.add_left_comm mStar m (-mStar),
          Rat.add_neg_cancel, Rat.add_zero, Rat.add_comm (-y) m]
    rw [hcalc]
    simpa using Rat.neg_le_neg (rat_neg_abs_le (y - m))
  · subst hyeq
    rw [Rat.sub_self, Rat.abs_of_nonneg Rat.le_refl, Rat.zero_add]
    have hneg : s * (m - y) = (-s) * (y - m) := by
      rw [Rat.sub_eq_add_neg, Rat.sub_eq_add_neg, Rat.mul_add, Rat.mul_neg,
          Rat.neg_mul, Rat.mul_add, Rat.mul_neg, Rat.neg_add, Rat.neg_neg, Rat.add_comm]
    rw [hneg]
    have hlo' : -1 ≤ -s := by simpa using Rat.neg_le_neg hhi
    have hhi' : -s ≤ 1 := by simpa using Rat.neg_le_neg hlo
    exact rat_mul_le_abs_of_le_one hlo' hhi'
  · have hs : s = -1 := hgt hygt
    subst hs
    have hpos : 0 ≤ y - mStar := by
      have := rat_sub_le_sub (Rat.le_of_lt hygt) (Rat.le_refl (a := mStar))
      rwa [Rat.sub_self] at this
    rw [Rat.abs_of_nonneg hpos]
    have hcalc : (y - mStar) + (-1) * (m - mStar) = y - m := by
      rw [Rat.neg_mul, Rat.one_mul, Rat.sub_eq_add_neg, Rat.sub_eq_add_neg, Rat.sub_eq_add_neg,
          Rat.neg_add, Rat.neg_neg, Rat.add_assoc, Rat.add_left_comm (-mStar) (-m) mStar,
          Rat.neg_add_cancel, Rat.add_zero]
    rw [hcalc]
    exact rat_le_abs (y - m)

private theorem penalty_ge_subgrad {wr m p mStar pStar lam : Rat}
    (hwr : 0 ≤ wr) (hlo : -wr ≤ lam) (hhi : lam ≤ wr)
    (hgt : pStar < mStar → lam = wr) (hlt : mStar < pStar → lam = -wr) :
    wr * (mStar - pStar).abs + lam * ((m - mStar) - (p - pStar)) ≤ wr * (m - p).abs := by
  by_cases hwr0 : wr = 0
  · subst hwr0
    have hlam0 : lam = 0 := by
      have h1 : 0 ≤ lam := by simpa using hlo
      exact Rat.le_antisymm hhi h1
    subst hlam0
    simp [Rat.zero_mul, Rat.add_zero]
  · have hwrpos : 0 < wr := by
      rcases rat_lt_or_eq_of_le hwr with h | h
      · exact h
      · exact absurd h.symm hwr0
    let s : Rat := lam / wr
    have hsLo : -1 ≤ s := by
      rw [show (-1 : Rat) = (-wr) / wr by rw [rat_neg_div, rat_div_self hwr0]]
      exact rat_div_le_div_of_pos hlo hwrpos
    have hsHi : s ≤ 1 := by
      rw [show (1 : Rat) = wr / wr by rw [rat_div_self hwr0]]
      exact rat_div_le_div_of_pos hhi hwrpos
    have hsub := abs_sub_ge_subgrad (y := pStar) (m := m - p + pStar)
      (mStar := mStar) (s := s) hsLo hsHi
      (fun h => by
        have hlw := hgt h
        simp [s, hlw, rat_div_self hwr0])
      (fun h => by
        have hlw := hlt h
        simp [s, hlw, rat_neg_div, rat_div_self hwr0])
    have heq2 : (pStar - mStar).abs = (mStar - pStar).abs := by
      rw [show pStar - mStar = -(mStar - pStar) by
            rw [Rat.sub_eq_add_neg, Rat.sub_eq_add_neg, Rat.neg_add, Rat.neg_neg, Rat.add_comm],
          Rat.abs_neg]
    have heq3 : (pStar - (m - p + pStar)).abs = (m - p).abs := by
      have hinner : pStar - (m - p + pStar) = -(m - p) := by
        rw [Rat.sub_eq_add_neg, Rat.neg_add, Rat.add_comm (-(m - p)) (-pStar),
            ← Rat.add_assoc, Rat.add_neg_cancel, Rat.zero_add]
      rw [hinner, Rat.abs_neg]
    have heq4 : m - p + pStar - mStar = (m - mStar) - (p - pStar) := by
      rw [Rat.sub_eq_add_neg, Rat.sub_eq_add_neg, Rat.sub_eq_add_neg, Rat.sub_eq_add_neg,
          Rat.sub_eq_add_neg, Rat.neg_add, Rat.neg_neg]
      rw [Rat.add_assoc, Rat.add_assoc, Rat.add_assoc]
      congr 1
      rw [Rat.add_comm (-p) (pStar + -mStar), Rat.add_assoc,
          Rat.add_comm (-mStar) (-p), ← Rat.add_assoc,
          Rat.add_comm (pStar + -p) (-mStar), Rat.add_comm pStar (-p)]
    rw [heq2, heq3, heq4] at hsub
    have hmul := Rat.mul_le_mul_of_nonneg_left hsub hwr
    rw [Rat.mul_add, ← Rat.mul_assoc] at hmul
    have hwr_s : wr * s = lam := by
      rw [show s = lam / wr from rfl, Rat.mul_comm, Rat.div_mul_cancel hwr0]
    rwa [hwr_s] at hmul

/-- Left subgradient sum at `mStar` (`-1` on ties `y_t = mStar`). -/
def sumSignLo (T : Nat) (y : Fin T → Rat) (mStar : Rat) : Rat :=
  finSum T (fun t => if y t < mStar then (1 : Rat) else -1)

/-- Right subgradient sum at `mStar` (`+1` on ties `y_t = mStar`). -/
def sumSignHi (T : Nat) (y : Fin T → Rat) (mStar : Rat) : Rat :=
  finSum T (fun t => if y t ≤ mStar then (1 : Rat) else -1)

private theorem sumSignLo_le_sumSignHi (T : Nat) (y : Fin T → Rat) (mStar : Rat) :
    sumSignLo T y mStar ≤ sumSignHi T y mStar := by
  apply finSum_le_finSum
  intro t
  by_cases hlt : y t < mStar
  · have hle : y t ≤ mStar := Rat.le_of_lt hlt
    simp [hlt, hle]
  · by_cases hle : y t ≤ mStar
    · simp only [hlt, hle, ↓reduceIte]
      decide
    · simp [hlt, hle]

private theorem rat_sub_pos_of_lt {a b : Rat} (h : a < b) : 0 < b - a := by
  have hle : 0 ≤ b - a := by
    have := rat_sub_le_sub (Rat.le_of_lt h) (Rat.le_refl (a := a))
    rwa [Rat.sub_self] at this
  rcases rat_lt_or_eq_of_le hle with hp | hz
  · exact hp
  · exfalso
    have heq : b = a := by
      calc b = b - a + a := by
            rw [Rat.sub_eq_add_neg, Rat.add_assoc, Rat.neg_add_cancel, Rat.add_zero]
        _ = 0 + a := by rw [hz.symm]
        _ = a := Rat.zero_add a
    exact Rat.not_le.mpr h (heq ▸ Rat.le_refl)

private theorem groupObjUnrounded_ge_slope {T : Nat} (y : Fin T → Rat)
    (mStar m g : Rat)
    (hgLo : sumSignLo T y mStar ≤ g) (hgHi : g ≤ sumSignHi T y mStar) :
    groupObjUnrounded T y mStar + g * (m - mStar) ≤ groupObjUnrounded T y m := by
  let L := sumSignLo T y mStar
  let H := sumSignHi T y mStar
  have hLleH : L ≤ H := sumSignLo_le_sumSignHi T y mStar
  let θ : Rat := if L = H then 0 else (g - L) / (H - L)
  have hθ0 : 0 ≤ θ := by
    dsimp only [θ]
    split
    · exact Rat.le_refl
    · next hne =>
      have hLltH : L < H := by
        rcases rat_lt_or_eq_of_le hLleH with h | h
        · exact h
        · exact absurd h hne
      have hpos : 0 < H - L := rat_sub_pos_of_lt hLltH
      have hnum : 0 ≤ g - L := by
        have := rat_sub_le_sub hgLo (Rat.le_refl (a := L))
        rwa [Rat.sub_self] at this
      rw [Rat.div_def]
      exact Rat.mul_nonneg hnum (Rat.le_of_lt (Rat.inv_pos.mpr hpos))
  have hθ1 : θ ≤ 1 := by
    dsimp only [θ]
    split
    · decide
    · next hne =>
      have hLltH : L < H := by
        rcases rat_lt_or_eq_of_le hLleH with h | h
        · exact h
        · exact absurd h hne
      have hpos : 0 < H - L := rat_sub_pos_of_lt hLltH
      rw [rat_div_le_iff hpos, Rat.one_mul]
      exact rat_sub_le_sub hgHi Rat.le_refl
  let s : Fin T → Rat := fun t =>
    (1 - θ) * (if y t < mStar then (1 : Rat) else -1) +
      θ * (if y t ≤ mStar then (1 : Rat) else -1)
  have hsum : finSum T s = g := by
    have hsplit : finSum T s = (1 - θ) * L + θ * H := by
      dsimp only [s, L, H, sumSignLo, sumSignHi]
      rw [finSum_add, finSum_const_mul, finSum_const_mul]
    rw [hsplit]
    dsimp only [θ]
    split
    · next heq =>
      have hgL : g = L := Rat.le_antisymm (heq ▸ hgHi) hgLo
      rw [rat_sub_zero, Rat.one_mul, Rat.zero_mul, Rat.add_zero, hgL]
    · next hne =>
      have hHLne : H - L ≠ 0 := by
        intro hz
        have hHL : H = L := by
          calc H = H - L + L := by
                rw [Rat.sub_eq_add_neg, Rat.add_assoc, Rat.neg_add_cancel, Rat.add_zero]
            _ = 0 + L := by rw [hz]
            _ = L := Rat.zero_add L
        exact hne hHL.symm
      let q : Rat := (g - L) / (H - L)
      have hcalc : (1 - q) * L + q * H = L + q * (H - L) := by
        rw [rat_sub_mul, Rat.one_mul, rat_mul_sub]
        rw [Rat.sub_eq_add_neg L (q * L), Rat.sub_eq_add_neg (q * H) (q * L),
            Rat.add_assoc, Rat.add_comm (-(q * L)) (q * H)]
      change (1 - q) * L + q * H = g
      rw [hcalc]
      dsimp only [q]
      rw [Rat.div_mul_cancel hHLne, Rat.sub_eq_add_neg, Rat.add_comm g (-L),
          ← Rat.add_assoc, Rat.add_neg_cancel, Rat.zero_add]
  have hpoint : ∀ t : Fin T, (y t - mStar).abs + s t * (m - mStar) ≤ (y t - m).abs := by
    intro t
    have h1m : 0 ≤ 1 - θ := by
      have := rat_sub_le_sub hθ1 (Rat.le_refl (a := θ))
      rwa [Rat.sub_self] at this
    have hsLo : -1 ≤ s t := by
      dsimp only [s]
      have h1 : -1 ≤ (if y t < mStar then (1 : Rat) else -1) := by split <;> decide
      have h2 : -1 ≤ (if y t ≤ mStar then (1 : Rat) else -1) := by split <;> decide
      have hc := rat_add_le_add
        (Rat.mul_le_mul_of_nonneg_left h1 h1m)
        (Rat.mul_le_mul_of_nonneg_left h2 hθ0)
      have hlhs : (1 - θ) * (-1) + θ * (-1) = -1 := by
        rw [← Rat.add_mul, Rat.sub_eq_add_neg, Rat.add_assoc, Rat.neg_add_cancel,
            Rat.add_zero, Rat.one_mul]
      rwa [hlhs] at hc
    have hsHi : s t ≤ 1 := by
      dsimp only [s]
      have h1 : (if y t < mStar then (1 : Rat) else -1) ≤ 1 := by split <;> decide
      have h2 : (if y t ≤ mStar then (1 : Rat) else -1) ≤ 1 := by split <;> decide
      have hc := rat_add_le_add
        (Rat.mul_le_mul_of_nonneg_left h1 h1m)
        (Rat.mul_le_mul_of_nonneg_left h2 hθ0)
      have hrhs : (1 - θ) * 1 + θ * 1 = 1 := by
        rw [Rat.mul_one, Rat.mul_one, Rat.sub_eq_add_neg, Rat.add_assoc, Rat.neg_add_cancel,
            Rat.add_zero]
      rwa [hrhs] at hc
    apply abs_sub_ge_subgrad hsLo hsHi
    · intro hlt
      have hle : y t ≤ mStar := Rat.le_of_lt hlt
      dsimp only [s]
      simp only [hlt, hle, ↓reduceIte, Rat.mul_one]
      rw [Rat.sub_eq_add_neg, Rat.add_assoc, Rat.neg_add_cancel, Rat.add_zero]
    · intro hgt
      have hnotlt : ¬(y t < mStar) := fun h => Rat.not_le.mpr h (Rat.le_of_lt hgt)
      have hnotle : ¬(y t ≤ mStar) := Rat.not_le.mpr hgt
      dsimp only [s]
      simp only [hnotlt, hnotle, ↓reduceIte]
      rw [← Rat.add_mul, Rat.sub_eq_add_neg, Rat.add_assoc, Rat.neg_add_cancel,
          Rat.add_zero, Rat.one_mul]
  have hsumLe := finSum_le_finSum hpoint
  rw [finSum_add, finSum_mul_const, hsum] at hsumLe
  exact hsumLe

/-- Boolean optimality check for an unrounded level `mStar ≥ 0`. -/
def checkUnroundedOpt (T : Nat) (y : Fin T → Rat) (mStar : Rat) : Bool :=
  decide (0 ≤ mStar) &&
  decide (0 ≤ sumSignHi T y mStar) &&
  (decide (mStar = 0) || decide (sumSignLo T y mStar ≤ 0))

/-- Soundness of `checkUnroundedOpt`: `mStar` globally minimizes `∑_t |y_t - m|` over all `m ≥ 0`. -/
theorem checkUnroundedOpt_sound {T : Nat} (y : Fin T → Rat) (mStar : Rat)
    (hok : checkUnroundedOpt T y mStar = true) :
    0 ≤ mStar ∧ ∀ m : Rat, 0 ≤ m → groupObjUnrounded T y mStar ≤ groupObjUnrounded T y m := by
  unfold checkUnroundedOpt at hok
  simp only [Bool.and_eq_true, Bool.or_eq_true, decide_eq_true_eq] at hok
  rcases hok with ⟨⟨hm0, hHi⟩, hLo⟩
  refine ⟨hm0, fun m hm => ?_⟩
  rcases hLo with hzero | hLoLe
  · subst hzero
    have h := groupObjUnrounded_ge_slope y 0 m (sumSignHi T y 0)
      (sumSignLo_le_sumSignHi T y 0) Rat.le_refl
    have hnonneg : 0 ≤ sumSignHi T y 0 * (m - 0) := by
      rw [rat_sub_zero]
      exact Rat.mul_nonneg hHi hm
    exact Rat.le_trans (by simpa [Rat.add_zero] using rat_add_le_add Rat.le_refl hnonneg) h
  · have h := groupObjUnrounded_ge_slope y mStar m 0 hLoLe hHi
    simpa [Rat.zero_mul, Rat.add_zero] using h

private theorem rat_neg_le_of_nonneg {a : Rat} (h : 0 ≤ a) : -a ≤ a :=
  Rat.le_trans (by simpa using Rat.neg_le_neg h) h

private theorem rat_add_nonneg {a b : Rat} (ha : 0 ≤ a) (hb : 0 ≤ b) : 0 ≤ a + b := by
  simpa [Rat.add_zero] using rat_add_le_add ha hb

private theorem rat_comb_subgrad (A B g lam dm dp : Rat) :
    (A + g * dm) + (B + lam * (dm - dp)) =
      (A + B) + ((g + lam) * dm + (-lam) * dp) := by
  rw [rat_mul_sub, Rat.sub_eq_add_neg (lam * dm), ← Rat.neg_mul,
      Rat.add_mul, Rat.add_assoc, Rat.add_assoc, Rat.add_assoc]
  congr 1
  rw [Rat.add_left_comm (g * dm) B]

private theorem rat_neg_mul_sub_eq (q p pStar : Rat) :
    (-q) * (p - pStar) = q * (pStar - p) := by
  rw [Rat.neg_mul, rat_mul_sub, rat_mul_sub, Rat.sub_eq_add_neg, Rat.sub_eq_add_neg,
      Rat.neg_add, Rat.neg_neg, Rat.add_comm]

/-- Boolean directional optimality check certifying `(mStar, nStar)` beats every `(m ≥ 0, n ≥ nStar)`. -/
def checkRoundedRightOpt (T : Nat) (y : Fin T → Rat) (step wr mStar : Rat) (nStar : Int) : Bool :=
  let pStar := step * (nStar : Rat)
  decide (0 < step) && decide (0 < wr) && decide (0 ≤ mStar) &&
  decide (mStar ≤ pStar) &&
  if mStar < pStar then
    decide (wr ≤ sumSignHi T y mStar) &&
    (decide (mStar = 0) || decide (sumSignLo T y mStar ≤ wr))
  else
    decide (0 ≤ sumSignHi T y mStar) &&
    (decide (mStar = 0) || decide (sumSignLo T y mStar ≤ wr))

/-- Soundness of `checkRoundedRightOpt`: `(mStar, nStar)` beats all `(m ≥ 0, n ≥ nStar)`. -/
theorem checkRoundedRightOpt_sound {T : Nat} (y : Fin T → Rat) (step wr mStar : Rat) (nStar : Int)
    (hok : checkRoundedRightOpt T y step wr mStar nStar = true) :
    0 ≤ mStar ∧
      ∀ (m : Rat) (n : Int), 0 ≤ m → nStar ≤ n →
        groupObjRounded T y step wr mStar nStar ≤ groupObjRounded T y step wr m n := by
  unfold checkRoundedRightOpt at hok
  dsimp only at hok
  have hstep : 0 < step := by
    simp only [Bool.and_eq_true, decide_eq_true_eq] at hok; exact hok.1.1.1.1
  have hwr : 0 < wr := by
    simp only [Bool.and_eq_true, decide_eq_true_eq] at hok; exact hok.1.1.1.2
  have hm0 : 0 ≤ mStar := by
    simp only [Bool.and_eq_true, decide_eq_true_eq] at hok; exact hok.1.1.2
  have hmp : mStar ≤ step * (nStar : Rat) := by
    simp only [Bool.and_eq_true, decide_eq_true_eq] at hok; exact hok.1.2
  have hbranch :
      (if mStar < step * (nStar : Rat) then
        decide (wr ≤ sumSignHi T y mStar) &&
        (decide (mStar = 0) || decide (sumSignLo T y mStar ≤ wr))
      else
        decide (0 ≤ sumSignHi T y mStar) &&
        (decide (mStar = 0) || decide (sumSignLo T y mStar ≤ wr))) = true := by
    simp only [Bool.and_eq_true] at hok; exact hok.2
  refine ⟨hm0, fun m n hm hn => ?_⟩
  let pStar := step * (nStar : Rat)
  let p := step * (n : Rat)
  have hpLe : pStar ≤ p :=
    Rat.mul_le_mul_of_nonneg_left (Rat.intCast_le_intCast.mpr hn) (Rat.le_of_lt hstep)
  have hpDiff : 0 ≤ p - pStar := by
    have := rat_sub_le_sub hpLe (Rat.le_refl (a := pStar))
    rwa [Rat.sub_self] at this
  show groupObjUnrounded T y mStar + wr * (mStar - pStar).abs ≤
      groupObjUnrounded T y m + wr * (m - p).abs
  by_cases hlt : mStar < step * (nStar : Rat)
  · simp only [hlt, ↓reduceIte, Bool.and_eq_true, Bool.or_eq_true, decide_eq_true_eq] at hbranch
    rcases hbranch with ⟨hwrHi, hloCase⟩
    have hpen := penalty_ge_subgrad (wr := wr) (m := m) (p := p) (mStar := mStar)
      (pStar := pStar) (lam := -wr) (Rat.le_of_lt hwr) Rat.le_refl
      (rat_neg_le_of_nonneg (Rat.le_of_lt hwr))
      (fun h => absurd h (Rat.not_lt.mpr hmp)) (fun _ => rfl)
    rcases hloCase with hmZero | hLoLe
    · subst hmZero
      have hunr := groupObjUnrounded_ge_slope y 0 m (sumSignHi T y 0)
        (sumSignLo_le_sumSignHi T y 0) Rat.le_refl
      have hcomb := rat_add_le_add hunr hpen
      rw [rat_comb_subgrad, Rat.neg_neg, rat_sub_zero] at hcomb
      have h1 : 0 ≤ sumSignHi T y 0 + -wr := by
        have := rat_sub_le_sub hwrHi (Rat.le_refl (a := wr))
        rw [Rat.sub_self, Rat.sub_eq_add_neg] at this
        exact this
      have hrem : 0 ≤ (sumSignHi T y 0 + -wr) * m + wr * (p - pStar) :=
        rat_add_nonneg (Rat.mul_nonneg h1 hm) (Rat.mul_nonneg (Rat.le_of_lt hwr) hpDiff)
      exact Rat.le_trans (by simpa [Rat.add_zero] using rat_add_le_add Rat.le_refl hrem) hcomb
    · have hunr := groupObjUnrounded_ge_slope y mStar m wr hLoLe hwrHi
      have hcomb := rat_add_le_add hunr hpen
      rw [rat_comb_subgrad, Rat.add_neg_cancel, Rat.zero_mul, Rat.zero_add, Rat.neg_neg] at hcomb
      have hrem : 0 ≤ wr * (p - pStar) := Rat.mul_nonneg (Rat.le_of_lt hwr) hpDiff
      exact Rat.le_trans (by simpa [Rat.add_zero] using rat_add_le_add Rat.le_refl hrem) hcomb
  · simp only [hlt, ↓reduceIte, Bool.and_eq_true, Bool.or_eq_true, decide_eq_true_eq] at hbranch
    rcases hbranch with ⟨h0Hi, hloCase⟩
    rcases hloCase with hmZero | hLoLe
    · subst hmZero
      let q : Rat := min wr (sumSignHi T y 0)
      have hq0 : 0 ≤ q := rat_le_min_iff.mpr ⟨Rat.le_of_lt hwr, h0Hi⟩
      have hqWr : q ≤ wr := rat_min_le_left
      have hqHi : q ≤ sumSignHi T y 0 := rat_min_le_right
      have hpen := penalty_ge_subgrad (wr := wr) (m := m) (p := p) (mStar := 0)
        (pStar := pStar) (lam := -q) (Rat.le_of_lt hwr)
        (Rat.neg_le_neg hqWr)
        (Rat.le_trans (by simpa [Rat.neg_zero] using Rat.neg_le_neg hq0) (Rat.le_of_lt hwr))
        (fun h => absurd h (Rat.not_lt.mpr hmp))
        (fun h => absurd h hlt)
      have hunr := groupObjUnrounded_ge_slope y 0 m (sumSignHi T y 0)
        (sumSignLo_le_sumSignHi T y 0) Rat.le_refl
      have hcomb := rat_add_le_add hunr hpen
      rw [rat_comb_subgrad, Rat.neg_neg, rat_sub_zero] at hcomb
      have h1 : 0 ≤ sumSignHi T y 0 + -q := by
        have := rat_sub_le_sub hqHi (Rat.le_refl (a := q))
        rw [Rat.sub_self, Rat.sub_eq_add_neg] at this
        exact this
      have hrem : 0 ≤ (sumSignHi T y 0 + -q) * m + q * (p - pStar) :=
        rat_add_nonneg (Rat.mul_nonneg h1 hm) (Rat.mul_nonneg hq0 hpDiff)
      exact Rat.le_trans (by simpa [Rat.add_zero] using rat_add_le_add Rat.le_refl hrem) hcomb
    · let q : Rat := max 0 (sumSignLo T y mStar)
      have hq0 : 0 ≤ q := rat_le_max_left
      have hqLo : sumSignLo T y mStar ≤ q := rat_le_max_right
      have hqHi : q ≤ sumSignHi T y mStar := by
        dsimp only [q]; rw [Rat.max_def]; split
        · exact sumSignLo_le_sumSignHi T y mStar
        · exact h0Hi
      have hqWr : q ≤ wr := by
        dsimp only [q]; rw [Rat.max_def]; split
        · exact hLoLe
        · exact Rat.le_of_lt hwr
      have hpen := penalty_ge_subgrad (wr := wr) (m := m) (p := p) (mStar := mStar)
        (pStar := pStar) (lam := -q) (Rat.le_of_lt hwr)
        (Rat.neg_le_neg hqWr)
        (Rat.le_trans (by simpa [Rat.neg_zero] using Rat.neg_le_neg hq0) (Rat.le_of_lt hwr))
        (fun h => absurd h (Rat.not_lt.mpr hmp))
        (fun h => absurd h hlt)
      have hunr := groupObjUnrounded_ge_slope y mStar m q hqLo hqHi
      have hcomb := rat_add_le_add hunr hpen
      rw [rat_comb_subgrad, Rat.add_neg_cancel, Rat.zero_mul, Rat.zero_add, Rat.neg_neg] at hcomb
      have hrem : 0 ≤ q * (p - pStar) := Rat.mul_nonneg hq0 hpDiff
      exact Rat.le_trans (by simpa [Rat.add_zero] using rat_add_le_add Rat.le_refl hrem) hcomb

/-- Boolean directional optimality check certifying `(mStar, nStar)` beats every `(m ≥ 0, n ≤ nStar)`. -/
def checkRoundedLeftOpt (T : Nat) (y : Fin T → Rat) (step wr mStar : Rat) (nStar : Int) : Bool :=
  let pStar := step * (nStar : Rat)
  decide (0 < step) && decide (0 < wr) && decide (0 ≤ mStar) &&
  decide (pStar ≤ mStar) &&
  if pStar < mStar then
    decide (-wr ≤ sumSignHi T y mStar) &&
    (decide (mStar = 0) || decide (sumSignLo T y mStar ≤ -wr))
  else
    decide (-wr ≤ sumSignHi T y mStar) &&
    (decide (mStar = 0) || decide (sumSignLo T y mStar ≤ 0))

/-- Soundness of `checkRoundedLeftOpt`: `(mStar, nStar)` beats all `(m ≥ 0, n ≤ nStar)`. -/
theorem checkRoundedLeftOpt_sound {T : Nat} (y : Fin T → Rat) (step wr mStar : Rat) (nStar : Int)
    (hok : checkRoundedLeftOpt T y step wr mStar nStar = true) :
    0 ≤ mStar ∧
      ∀ (m : Rat) (n : Int), 0 ≤ m → n ≤ nStar →
        groupObjRounded T y step wr mStar nStar ≤ groupObjRounded T y step wr m n := by
  unfold checkRoundedLeftOpt at hok
  dsimp only at hok
  have hstep : 0 < step := by
    simp only [Bool.and_eq_true, decide_eq_true_eq] at hok; exact hok.1.1.1.1
  have hwr : 0 < wr := by
    simp only [Bool.and_eq_true, decide_eq_true_eq] at hok; exact hok.1.1.1.2
  have hm0 : 0 ≤ mStar := by
    simp only [Bool.and_eq_true, decide_eq_true_eq] at hok; exact hok.1.1.2
  have hpm : step * (nStar : Rat) ≤ mStar := by
    simp only [Bool.and_eq_true, decide_eq_true_eq] at hok; exact hok.1.2
  have hbranch :
      (if step * (nStar : Rat) < mStar then
        decide (-wr ≤ sumSignHi T y mStar) &&
        (decide (mStar = 0) || decide (sumSignLo T y mStar ≤ -wr))
      else
        decide (-wr ≤ sumSignHi T y mStar) &&
        (decide (mStar = 0) || decide (sumSignLo T y mStar ≤ 0))) = true := by
    simp only [Bool.and_eq_true] at hok; exact hok.2
  refine ⟨hm0, fun m n hm hn => ?_⟩
  let pStar := step * (nStar : Rat)
  let p := step * (n : Rat)
  have hpLe : p ≤ pStar :=
    Rat.mul_le_mul_of_nonneg_left (Rat.intCast_le_intCast.mpr hn) (Rat.le_of_lt hstep)
  have hpDiff : 0 ≤ pStar - p := by
    have := rat_sub_le_sub hpLe (Rat.le_refl (a := p))
    rwa [Rat.sub_self] at this
  show groupObjUnrounded T y mStar + wr * (mStar - pStar).abs ≤
      groupObjUnrounded T y m + wr * (m - p).abs
  by_cases hlt : step * (nStar : Rat) < mStar
  · simp only [hlt, ↓reduceIte, Bool.and_eq_true, Bool.or_eq_true, decide_eq_true_eq] at hbranch
    rcases hbranch with ⟨hnwrHi, hloCase⟩
    have hpen := penalty_ge_subgrad (wr := wr) (m := m) (p := p) (mStar := mStar)
      (pStar := pStar) (lam := wr) (Rat.le_of_lt hwr)
      (rat_neg_le_of_nonneg (Rat.le_of_lt hwr))
      Rat.le_refl (fun _ => rfl) (fun h => absurd h (Rat.not_lt.mpr hpm))
    rcases hloCase with hmZero | hLoLe
    · subst hmZero
      have hunr := groupObjUnrounded_ge_slope y 0 m (sumSignHi T y 0)
        (sumSignLo_le_sumSignHi T y 0) Rat.le_refl
      have hcomb := rat_add_le_add hunr hpen
      rw [rat_comb_subgrad, rat_sub_zero, rat_neg_mul_sub_eq] at hcomb
      have h1 : 0 ≤ sumSignHi T y 0 + wr := by
        have := rat_add_le_add hnwrHi (Rat.le_refl (a := wr))
        rwa [Rat.neg_add_cancel] at this
      have hrem : 0 ≤ (sumSignHi T y 0 + wr) * m + wr * (pStar - p) :=
        rat_add_nonneg (Rat.mul_nonneg h1 hm) (Rat.mul_nonneg (Rat.le_of_lt hwr) hpDiff)
      exact Rat.le_trans (by simpa [Rat.add_zero] using rat_add_le_add Rat.le_refl hrem) hcomb
    · have hunr := groupObjUnrounded_ge_slope y mStar m (-wr) hLoLe hnwrHi
      have hcomb := rat_add_le_add hunr hpen
      rw [rat_comb_subgrad, Rat.neg_add_cancel, Rat.zero_mul, Rat.zero_add,
          rat_neg_mul_sub_eq] at hcomb
      have hrem : 0 ≤ wr * (pStar - p) := Rat.mul_nonneg (Rat.le_of_lt hwr) hpDiff
      exact Rat.le_trans (by simpa [Rat.add_zero] using rat_add_le_add Rat.le_refl hrem) hcomb
  · simp only [hlt, ↓reduceIte, Bool.and_eq_true, Bool.or_eq_true, decide_eq_true_eq] at hbranch
    rcases hbranch with ⟨hnwrHi, hloCase⟩
    rcases hloCase with hmZero | hLoLe
    · subst hmZero
      let q : Rat := max 0 (-sumSignHi T y 0)
      have hq0 : 0 ≤ q := rat_le_max_left
      have hqWr : q ≤ wr := by
        dsimp only [q]; rw [Rat.max_def]; split
        · simpa using Rat.neg_le_neg hnwrHi
        · exact Rat.le_of_lt hwr
      have hqAdd : 0 ≤ sumSignHi T y 0 + q := by
        have h1 : -sumSignHi T y 0 ≤ q := rat_le_max_right
        have h2 := rat_add_le_add (Rat.le_refl (a := sumSignHi T y 0)) h1
        rwa [Rat.add_neg_cancel] at h2
      have hpen := penalty_ge_subgrad (wr := wr) (m := m) (p := p) (mStar := 0)
        (pStar := pStar) (lam := q) (Rat.le_of_lt hwr)
        (Rat.le_trans (by simpa [Rat.neg_zero] using Rat.neg_le_neg (Rat.le_of_lt hwr)) hq0)
        hqWr (fun h => absurd h hlt) (fun h => absurd h (Rat.not_lt.mpr hpm))
      have hunr := groupObjUnrounded_ge_slope y 0 m (sumSignHi T y 0)
        (sumSignLo_le_sumSignHi T y 0) Rat.le_refl
      have hcomb := rat_add_le_add hunr hpen
      rw [rat_comb_subgrad, rat_sub_zero, rat_neg_mul_sub_eq] at hcomb
      have hrem : 0 ≤ (sumSignHi T y 0 + q) * m + q * (pStar - p) :=
        rat_add_nonneg (Rat.mul_nonneg hqAdd hm) (Rat.mul_nonneg hq0 hpDiff)
      exact Rat.le_trans (by simpa [Rat.add_zero] using rat_add_le_add Rat.le_refl hrem) hcomb
    · let g : Rat := min 0 (sumSignHi T y mStar)
      have hgLe0 : g ≤ 0 := rat_min_le_left
      have hgHi : g ≤ sumSignHi T y mStar := rat_min_le_right
      have hgLo : sumSignLo T y mStar ≤ g :=
        rat_le_min_iff.mpr ⟨hLoLe, sumSignLo_le_sumSignHi T y mStar⟩
      have hng0 : 0 ≤ -g := rat_neg_nonneg hgLe0
      have hngWr : -g ≤ wr := by
        have h1 : -wr ≤ g := rat_le_min_iff.mpr
          ⟨by simpa using Rat.neg_le_neg (Rat.le_of_lt hwr), hnwrHi⟩
        simpa using Rat.neg_le_neg h1
      have hpen := penalty_ge_subgrad (wr := wr) (m := m) (p := p) (mStar := mStar)
        (pStar := pStar) (lam := -g) (Rat.le_of_lt hwr)
        (Rat.le_trans (by simpa [Rat.neg_zero] using Rat.neg_le_neg (Rat.le_of_lt hwr)) hng0)
        hngWr (fun h => absurd h hlt) (fun h => absurd h (Rat.not_lt.mpr hpm))
      have hunr := groupObjUnrounded_ge_slope y mStar m g hgLo hgHi
      have hcomb := rat_add_le_add hunr hpen
      rw [rat_comb_subgrad, Rat.add_neg_cancel, Rat.zero_mul, Rat.zero_add,
          rat_neg_mul_sub_eq] at hcomb
      have hrem : 0 ≤ (-g) * (pStar - p) := Rat.mul_nonneg hng0 hpDiff
      exact Rat.le_trans (by simpa [Rat.add_zero] using rat_add_le_add Rat.le_refl hrem) hcomb

/-! ### 3. Verified Computable Group-Optimum Oracle -/

private def insertSortedRat (arr : Array Rat) (x : Rat) : Array Rat :=
  let rec go (i : Nat) (acc : Array Rat) : Array Rat :=
    if h : i < arr.size then
      if x ≤ arr[i] then
        (acc.push x) ++ arr.extract i arr.size
      else
        go (i + 1) (acc.push arr[i])
    else
      acc.push x
  termination_by arr.size - i
  go 0 (Array.mkEmpty (arr.size + 1))

private def sortRatArray (arr : Array Rat) : Array Rat :=
  arr.foldl insertSortedRat (Array.mkEmpty arr.size)

private def ratFloorInt (r : Rat) : Int :=
  Int.ediv r.num (Int.ofNat r.den)

private def ratCeilInt (r : Rat) : Int :=
  -ratFloorInt (-r)

private def bestLevelForFixedN (T : Nat) (y : Fin T → Rat) (sorted : Array Rat)
    (step wr : Rat) (n : Int) : Rat :=
  let p := max 0 (step * (n : Rat))
  if wr ≥ (T : Rat) then p
  else
    let init : Rat × Rat := (p, groupObjRounded T y step wr p n)
    let best := sorted.foldl (fun (acc : Rat × Rat) v =>
      let cand := max 0 v
      let c := groupObjRounded T y step wr cand n
      if c < acc.2 then (cand, c) else acc) init
    best.1

/-- Computable, self-certifying group-optimum oracle returning `some optCost` only when
    verified subgradient optimality holds over all `m ≥ 0` and `n ≥ inst.nMin`. -/
def evalGroupOptChecked (inst : MADInstance) (g : Fin inst.numGroups)
    (S : Fin inst.numItems → Bool) : Option Rat :=
  let T := inst.numPeriods
  if T == 0 then none
  else
    let y : Fin T → Rat := groupSeries inst g S
    let raw : Array Rat := Array.ofFn y
    let sorted := sortRatArray raw
    let uLo := max 0 (sorted[(T - 1) / 2]?.getD 0)
    let uHi := max 0 (sorted[T / 2]?.getD 0)
    if !inst.rounded then
      if checkUnroundedOpt T y uLo then
        some (groupObjUnrounded T y uLo)
      else
        none
    else
      if !(decide (0 < inst.step) && decide (0 < inst.roundWeight)) then
        none
      else
        let nLo := max inst.nMin (ratCeilInt (uLo / inst.step))
        let nHi := ratFloorInt (uHi / inst.step)
        if nLo ≤ nHi then
          let mStar := inst.step * (nLo : Rat)
          if decide (inst.nMin ≤ nLo) && checkUnroundedOpt T y mStar then
            some (groupObjRounded T y inst.step inst.roundWeight mStar nLo)
          else
            none
        else if nHi < inst.nMin then
          let mStar := bestLevelForFixedN T y sorted inst.step inst.roundWeight inst.nMin
          if checkRoundedRightOpt T y inst.step inst.roundWeight mStar inst.nMin then
            some (groupObjRounded T y inst.step inst.roundWeight mStar inst.nMin)
          else
            none
        else
          let nL := nHi
          let nR := nHi + 1
          let mL := bestLevelForFixedN T y sorted inst.step inst.roundWeight nL
          let mR := bestLevelForFixedN T y sorted inst.step inst.roundWeight nR
          if checkRoundedLeftOpt T y inst.step inst.roundWeight mL nL &&
             checkRoundedRightOpt T y inst.step inst.roundWeight mR nR then
            let cL := groupObjRounded T y inst.step inst.roundWeight mL nL
            let cR := groupObjRounded T y inst.step inst.roundWeight mR nR
            some (min cL cR)
          else
            none

/-- Soundness of `evalGroupOptChecked`: whenever it returns `some c`, `c` is a rigorous lower bound
    on `groupObj inst g S m n` for every `m ≥ 0` and every `n ≥ inst.nMin`. -/
theorem evalGroupOptChecked_sound (inst : MADInstance) (g : Fin inst.numGroups)
    (S : Fin inst.numItems → Bool) (c : Rat)
    (hok : evalGroupOptChecked inst g S = some c) :
    ∀ (m : Rat) (n : Int), 0 ≤ m → (inst.rounded = true → inst.nMin ≤ n) →
      c ≤ groupObj inst g S m n := by
  unfold evalGroupOptChecked at hok
  dsimp only at hok
  split at hok
  · cases hok
  · split at hok
    · next hnotRnd =>
      have hrf : inst.rounded = false := by cases h : inst.rounded <;> simp_all
      split at hok
      · next hchk =>
        injection hok with hceq
        subst hceq
        intro m n hm _
        unfold groupObj
        rw [hrf]
        exact (checkUnroundedOpt_sound _ _ hchk).2 m hm
      · cases hok
    · next hnotNotRnd =>
      have hrt : inst.rounded = true := by cases h : inst.rounded <;> simp_all
      split at hok
      · cases hok
      · next hpos =>
        have hposT : (decide (0 < inst.step) && decide (0 < inst.roundWeight)) = true := by
          cases h : (decide (0 < inst.step) && decide (0 < inst.roundWeight)) <;> simp_all
        simp only [Bool.and_eq_true, decide_eq_true_eq] at hposT
        have hwrPos : 0 < inst.roundWeight := hposT.2
        split at hok
        · split at hok
          · next hchk =>
            simp only [Bool.and_eq_true, decide_eq_true_eq] at hchk
            injection hok with hceq
            subst hceq
            intro m n hm _
            unfold groupObj
            rw [hrt]
            unfold groupObjRounded
            rw [Rat.sub_self, Rat.abs_of_nonneg Rat.le_refl, Rat.mul_zero, Rat.add_zero]
            have h1 := (checkUnroundedOpt_sound _ _ hchk.2).2 m hm
            unfold groupObjUnrounded at h1
            have hpen : 0 ≤ inst.roundWeight * (m - inst.step * (n : Rat)).abs :=
              Rat.mul_nonneg (Rat.le_of_lt hwrPos) Rat.abs_nonneg
            exact Rat.le_trans h1
              (by simpa [Rat.add_zero] using rat_add_le_add Rat.le_refl hpen)
          · cases hok
        · split at hok
          · split at hok
            · next hchk =>
              injection hok with hceq
              subst hceq
              intro m n hm hn
              unfold groupObj
              rw [hrt]
              exact (checkRoundedRightOpt_sound _ _ _ _ _ hchk).2 m n hm (hn hrt)
            · cases hok
          · split at hok
            · next hchk =>
              simp only [Bool.and_eq_true] at hchk
              injection hok with hceq
              subst hceq
              intro m n hm _
              unfold groupObj
              rw [hrt]
              let nHi := ratFloorInt
                (max 0 ((sortRatArray (Array.ofFn (groupSeries inst g S)))[inst.numPeriods / 2]?.getD 0) /
                  inst.step)
              by_cases hle : n ≤ nHi
              · exact Rat.le_trans rat_min_le_left
                  ((checkRoundedLeftOpt_sound _ _ _ _ _ hchk.1).2 m n hm hle)
              · have hge : nHi + 1 ≤ n := by omega
                exact Rat.le_trans rat_min_le_right
                  ((checkRoundedRightOpt_sound _ _ _ _ _ hchk.2).2 m n hm hge)
            · cases hok

/-! ### 4. Bitmask Representation, Pigeonhole for Designated Items, and Verified Subset DP -/

/-- Bitmask of items `i < k` satisfying predicate `p`. -/
def maskOfPredAux (I : Nat) (p : Fin I → Bool) : (k : Nat) → k ≤ I → Nat
  | 0, _ => 0
  | k + 1, hk =>
    let rest := maskOfPredAux I p k (by omega)
    if p ⟨k, hk⟩ then rest ||| (1 <<< k) else rest

/-- Bitmask of all items `i : Fin I` satisfying predicate `p`. -/
def maskOfPred (I : Nat) (p : Fin I → Bool) : Nat :=
  maskOfPredAux I p I (Nat.le_refl I)

private theorem testBit_maskOfPredAux (I : Nat) (p : Fin I → Bool) (k : Nat) (hk : k ≤ I) (j : Nat) :
    Nat.testBit (maskOfPredAux I p k hk) j =
      if h : j < k then p ⟨j, Nat.lt_of_lt_of_le h hk⟩ else false := by
  induction k with
  | zero =>
    simp [maskOfPredAux]
  | succ k ih =>
    unfold maskOfPredAux
    by_cases hpk : p ⟨k, hk⟩ = true
    · simp only [hpk, ↓reduceIte, Nat.testBit_or, Nat.testBit_shiftLeft, ge_iff_le]
      rw [ih (by omega)]
      by_cases hjk : j < k
      · have hjk1 : j < k + 1 := by omega
        have hnotge : ¬(k ≤ j) := by omega
        simp [hjk, hjk1, hnotge]
      · by_cases hjeq : j = k
        · subst hjeq
          have hlt1 : j < j + 1 := by omega
          simp [hjk, hlt1, hpk]
        · have hnot1 : ¬(j < k + 1) := by omega
          have hsub : j - k ≠ 0 := by omega
          have htb1 : Nat.testBit 1 (j - k) = false := by
            cases hdiff : j - k with
            | zero => exact absurd hdiff hsub
            | succ d => simp [Nat.testBit_succ]
          simp [hjk, hnot1, htb1]
    · have hpkf : p ⟨k, hk⟩ = false := Bool.eq_false_iff.mpr hpk
      simp only [hpkf, Bool.false_eq_true, ↓reduceIte]
      rw [ih (by omega)]
      by_cases hjk : j < k
      · have hjk1 : j < k + 1 := by omega
        simp [hjk, hjk1]
      · by_cases hjeq : j = k
        · subst hjeq
          have hlt1 : j < j + 1 := by omega
          simp [hjk, hlt1, hpkf]
        · have hnot1 : ¬(j < k + 1) := by omega
          simp [hjk, hnot1]

private theorem testBit_maskOfPred (I : Nat) (p : Fin I → Bool) (j : Nat) :
    Nat.testBit (maskOfPred I p) j = if h : j < I then p ⟨j, h⟩ else false :=
  testBit_maskOfPredAux I p I (Nat.le_refl I) j

private theorem nat_or_two_pow_eq_add {a k : Nat} (ha : a < 2 ^ k) :
    a ||| (2 ^ k) = a + 2 ^ k := by
  apply Nat.eq_of_testBit_eq
  intro j
  rw [Nat.testBit_or, Nat.testBit_two_pow]
  have hlt : ∀ j' ≥ k, Nat.testBit a j' = false := fun j' hj' => by
    have ha' : a < 2 ^ j' := Nat.lt_of_lt_of_le ha (Nat.pow_le_pow_right (by omega) hj')
    rw [Nat.testBit, Nat.shiftRight_eq_div_pow, Nat.div_eq_of_lt ha']
    decide
  have hadd : Nat.testBit (a + 2 ^ k) j =
      if j < k then Nat.testBit a j else decide (j = k) := by
    rw [Nat.testBit, Nat.testBit]
    by_cases hjk : j < k
    · simp only [hjk, ↓reduceIte]
      have hpow : 2 ^ k = 2 ^ j * 2 ^ (k - j) := by
        rw [← Nat.pow_add, Nat.add_sub_cancel' (Nat.le_of_lt hjk)]
      have hdiv : (a + 2 ^ k) >>> j = (a >>> j) + 2 ^ (k - j) := by
        rw [Nat.shiftRight_eq_div_pow, Nat.shiftRight_eq_div_pow, hpow,
            Nat.add_mul_div_left _ _ (Nat.two_pow_pos j)]
      rw [hdiv]
      have hge1 : 1 ≤ k - j := by omega
      have heven : 2 ∣ 2 ^ (k - j) := by
        have : 2 ^ (k - j) = 2 * 2 ^ (k - j - 1) := by
          conv => lhs; rw [show k - j = (k - j - 1) + 1 by omega]
          rw [Nat.pow_succ, Nat.mul_comm]
        exact ⟨2 ^ (k - j - 1), this⟩
      rcases heven with ⟨q, hq⟩
      rw [hq]
      simp
    · simp only [hjk, ↓reduceIte]
      have hkj : k ≤ j := by omega
      by_cases hjeq : j = k
      · subst hjeq
        simp only [decide_true]
        rw [Nat.shiftRight_eq_div_pow, Nat.add_div_right _ (Nat.two_pow_pos j),
            Nat.div_eq_of_lt ha, Nat.zero_add]
        decide
      · have hgt : k < j := by omega
        have hlt2 : a + 2 ^ k < 2 ^ j := by
          have h1 : 2 ^ k + 2 ^ k = 2 ^ (k + 1) := by rw [Nat.pow_succ]; omega
          have h2 : 2 ^ (k + 1) ≤ 2 ^ j := Nat.pow_le_pow_right (by omega) (by omega)
          omega
        simp only [hjeq, decide_false]
        rw [Nat.shiftRight_eq_div_pow, Nat.div_eq_of_lt hlt2]
        decide
  rw [hadd]
  by_cases hjk : j < k
  · have hne : k ≠ j := by omega
    simp [hjk, hne]
  · have ha0 : Nat.testBit a j = false := hlt j (by omega)
    simp only [hjk, ↓reduceIte, ha0, Bool.false_or]
    by_cases hjeq : j = k
    · subst hjeq; simp
    · have hne : k ≠ j := fun h => hjeq h.symm
      simp [hjeq, hne]

private theorem maskOfPredAux_lt (I : Nat) (p : Fin I → Bool) (k : Nat) (hk : k ≤ I) :
    maskOfPredAux I p k hk < 2 ^ k := by
  induction k with
  | zero => simp [maskOfPredAux]
  | succ k ih =>
    unfold maskOfPredAux
    dsimp only
    have hprev := ih (by omega)
    have hsh : 1 <<< k = 2 ^ k := by simp [Nat.shiftLeft_eq]
    split
    · rw [hsh, nat_or_two_pow_eq_add hprev, Nat.pow_succ]
      omega
    · rw [Nat.pow_succ]
      omega

private theorem maskOfPred_lt (I : Nat) (p : Fin I → Bool) :
    maskOfPred I p < 2 ^ I :=
  maskOfPredAux_lt I p I (Nat.le_refl I)

private theorem maskOfPred_false (I : Nat) :
    maskOfPred I (fun _ => false) = 0 := by
  apply Nat.eq_of_testBit_eq
  intro j
  rw [testBit_maskOfPred, Nat.zero_testBit]
  split <;> rfl

private theorem maskOfPred_true (I : Nat) :
    maskOfPred I (fun _ => true) = 2 ^ I - 1 := by
  apply Nat.eq_of_testBit_eq
  intro j
  rw [testBit_maskOfPred, Nat.testBit_two_pow_sub_one]
  by_cases h : j < I <;> simp [h]

private theorem maskOfPred_disjoint (I : Nat) (p q : Fin I → Bool)
    (h : ∀ i, !(p i && q i) = true) :
    maskOfPred I p &&& maskOfPred I q = 0 := by
  apply Nat.eq_of_testBit_eq
  intro j
  rw [Nat.testBit_and, testBit_maskOfPred, testBit_maskOfPred, Nat.zero_testBit]
  by_cases hj : j < I
  · simp only [hj, ↓reduceDIte]
    have hhi := h ⟨j, hj⟩
    cases hp : p ⟨j, hj⟩ <;> cases hq : q ⟨j, hj⟩ <;> simp_all
  · simp [hj]

private theorem maskOfPred_or (I : Nat) (p q : Fin I → Bool) :
    maskOfPred I p ||| maskOfPred I q = maskOfPred I (fun i => p i || q i) := by
  apply Nat.eq_of_testBit_eq
  intro j
  rw [Nat.testBit_or, testBit_maskOfPred, testBit_maskOfPred, testBit_maskOfPred]
  by_cases hj : j < I <;> simp [hj]

/-- Count of indices `k < m` in `Fin n` where predicate `P` holds. -/
private def countFinAux (n : Nat) (P : Fin n → Bool) : (m : Nat) → m ≤ n → Nat
  | 0, _ => 0
  | m + 1, hm => countFinAux n P m (by omega) + if P ⟨m, hm⟩ then 1 else 0

private def countFin (n : Nat) (P : Fin n → Bool) : Nat :=
  countFinAux n P n (Nat.le_refl n)

private theorem countFinAux_eq_zero {n : Nat} {P : Fin n → Bool} {m : Nat} (hm : m ≤ n)
    (hFalse : ∀ k : Fin n, k.val < m → P k = false) :
    countFinAux n P m hm = 0 := by
  induction m with
  | zero => rfl
  | succ m ih =>
    unfold countFinAux
    have hlast : P ⟨m, hm⟩ = false := hFalse ⟨m, hm⟩ (Nat.lt_succ_self m)
    rw [hlast, ih (by omega) (fun k hk => hFalse k (by omega))]
    rfl

private theorem countFinAux_eq_one {n : Nat} {P : Fin n → Bool} {m : Nat} (hm : m ≤ n)
    {k₀ : Fin n} (hk₀ : k₀.val < m) (hTrue : P k₀ = true)
    (hUniq : ∀ k : Fin n, k.val < m → P k = true → k = k₀) :
    countFinAux n P m hm = 1 := by
  induction m with
  | zero => omega
  | succ m ih =>
    unfold countFinAux
    by_cases heq : k₀.val = m
    · have hkf : (⟨m, hm⟩ : Fin n) = k₀ := Fin.ext heq.symm
      rw [hkf, hTrue]
      have hzero : countFinAux n P m (by omega) = 0 := by
        apply countFinAux_eq_zero
        intro k hk
        cases hpk : P k with
        | false => rfl
        | true =>
          have hsame := hUniq k (by omega) hpk
          have hval := congrArg Fin.val hsame
          omega
      simp [hzero]
    · have hfalse : P ⟨m, hm⟩ = false := by
        cases hpm : P ⟨m, hm⟩ with
        | false => rfl
        | true =>
          have hsame := hUniq ⟨m, hm⟩ (Nat.lt_succ_self m) hpm
          have hval := congrArg Fin.val hsame
          dsimp only at hval
          omega
      have hklt : k₀.val < m := by omega
      rw [hfalse, ih (by omega) hklt (fun k hk hpk => hUniq k (by omega) hpk)]
      simp

private theorem countFin_eq_one {n : Nat} {P : Fin n → Bool} {k₀ : Fin n}
    (hTrue : P k₀ = true) (hUniq : ∀ k : Fin n, P k = true → k = k₀) :
    countFin n P = 1 :=
  countFinAux_eq_one (Nat.le_refl n) k₀.isLt hTrue (fun k _ hpk => hUniq k hpk)

/-- Finite pigeonhole surjectivity: an injective map `Fin n → Fin n` is surjective. -/
private theorem fin_injective_surjective :
    ∀ {n : Nat} (f : Fin n → Fin n),
      (∀ a b, f a = f b → a = b) → ∀ y : Fin n, ∃ x : Fin n, f x = y
  | 0, _, _, y => Fin.elim0 y
  | n + 1, f, hinj, y => by
    by_cases hy : y = f (Fin.last n)
    · exact ⟨Fin.last n, hy.symm⟩
    · let swapY : Fin (n + 1) → Fin (n + 1) := fun z =>
        if z = Fin.last n then f (Fin.last n)
        else if z = f (Fin.last n) then Fin.last n
        else z
      have hswapInv : ∀ z, swapY (swapY z) = z := by
        intro z
        dsimp only [swapY]
        by_cases h1 : z = Fin.last n
        · subst h1
          by_cases h2 : f (Fin.last n) = Fin.last n <;> simp [h2]
        · by_cases h2 : z = f (Fin.last n)
          · subst h2; simp [h1]
          · simp [h1, h2]
      have hswapInj : ∀ a b, swapY a = swapY b → a = b := fun a b h => by
        have := congrArg swapY h
        rwa [hswapInv, hswapInv] at this
      have hlast : swapY (f (Fin.last n)) = Fin.last n := by
        dsimp only [swapY]
        by_cases h : f (Fin.last n) = Fin.last n <;> simp [h]
      have hlt : ∀ x : Fin n, (swapY (f x.castSucc)).val < n := by
        intro x
        have hne : swapY (f x.castSucc) ≠ Fin.last n := by
          intro heq
          rw [← hlast] at heq
          have hfx := hinj _ _ (hswapInj _ _ heq)
          have hv := congrArg Fin.val hfx
          simp only [Fin.val_castSucc, Fin.val_last] at hv
          omega
        have hv := (swapY (f x.castSucc)).isLt
        have hvne : (swapY (f x.castSucc)).val ≠ n := fun h => hne (Fin.ext h)
        omega
      let g : Fin n → Fin n := fun x => ⟨(swapY (f x.castSucc)).val, hlt x⟩
      have hginj : ∀ a b, g a = g b → a = b := by
        intro a b h
        have hgv : (g a).val = (g b).val := congrArg Fin.val h
        have hv : swapY (f a.castSucc) = swapY (f b.castSucc) := Fin.ext hgv
        have hf := hinj _ _ (hswapInj _ _ hv)
        exact Fin.ext (by simpa using congrArg Fin.val hf)
      have hylt : (swapY y).val < n := by
        have hne : swapY y ≠ Fin.last n := by
          intro heq
          rw [← hlast] at heq
          exact hy (hswapInj _ _ heq)
        have hv := (swapY y).isLt
        have hvne : (swapY y).val ≠ n := fun h => hne (Fin.ext h)
        omega
      rcases fin_injective_surjective g hginj ⟨(swapY y).val, hylt⟩ with ⟨x, hx⟩
      have hxv : (g x).val = (swapY y).val := congrArg Fin.val hx
      have hfx : swapY (f x.castSucc) = swapY y := Fin.ext hxv
      exact ⟨x.castSucc, hswapInj _ _ hfx⟩

/-- Predicate filtering admissible item subsets for a single group under `inst.designated`. -/
def subsetAllowed (inst : MADInstance) (mask : Nat) : Bool :=
  match inst.designated with
  | none => true
  | some d => countFin inst.numGroups (fun k => Nat.testBit mask (d k).val) == 1

private theorem subsetAllowed_of_valid (inst : MADInstance)
    (assign : Fin inst.numItems → Fin inst.numGroups)
    (hvalid : ValidMADAssignment inst assign) (g : Fin inst.numGroups) :
    subsetAllowed inst (maskOfPred inst.numItems (fun i => assign i == g)) = true := by
  unfold subsetAllowed ValidMADAssignment at *
  cases hdes : inst.designated with
  | none => rfl
  | some d =>
    rw [hdes] at hvalid
    simp only [beq_iff_eq]
    have hsurj := fin_injective_surjective (fun k => assign (d k)) hvalid g
    rcases hsurj with ⟨k₀, hk₀⟩
    apply countFin_eq_one (k₀ := k₀)
    · rw [testBit_maskOfPred]
      simp [(d k₀).isLt, hk₀]
    · intro k hk
      rw [testBit_maskOfPred] at hk
      simp only [(d k).isLt, ↓reduceDIte, beq_iff_eq] at hk
      exact hvalid k k₀ (hk.trans hk₀.symm)

/-- Combine two optional lower bounds via `min` (`none` represents `+∞`). -/
def minOptRat (a b : Option Rat) : Option Rat :=
  match a, b with
  | none, x => x
  | x, none => x
  | some x, some y => some (min x y)

private theorem minOptRat_le_left {a b : Option Rat} {v : Rat} (h : a = some v) :
    ∃ w, minOptRat a b = some w ∧ w ≤ v := by
  subst h
  cases b with
  | none => exact ⟨v, rfl, Rat.le_refl⟩
  | some y => exact ⟨min v y, rfl, rat_min_le_left⟩

private theorem minOptRat_le_right {a b : Option Rat} {v : Rat} (h : b = some v) :
    ∃ w, minOptRat a b = some w ∧ w ≤ v := by
  subst h
  cases a with
  | none => exact ⟨v, rfl, Rat.le_refl⟩
  | some x => exact ⟨min x v, rfl, rat_min_le_right⟩

private def updateSubmaskVal (entry : Option (Option Rat)) (s : Nat) (cost : Rat) (cur : Nat)
    (next : Array (Option Rat)) : Array (Option Rat) :=
  match entry with
  | some (some v) =>
    let m := cur ||| s
    if hm : m < next.size then
      next.set m (minOptRat next[m] (some (v + cost))) hm
    else next
  | _ => next

private def updateSubmaskOne (dp : Array (Option Rat)) (s : Nat) (cost : Rat) (cur : Nat)
    (next : Array (Option Rat)) : Array (Option Rat) :=
  updateSubmaskVal dp[cur]? s cost cur next

private theorem updateSubmaskVal_size (entry : Option (Option Rat)) (s : Nat) (cost : Rat) (cur : Nat)
    (next : Array (Option Rat)) :
    (updateSubmaskVal entry s cost cur next).size = next.size := by
  cases entry with
  | none => rfl
  | some o =>
    cases o with
    | none => rfl
    | some v =>
      unfold updateSubmaskVal
      dsimp only
      split
      · simp
      · rfl

private theorem updateSubmaskOne_size (dp : Array (Option Rat)) (s : Nat) (cost : Rat) (cur : Nat)
    (next : Array (Option Rat)) :
    (updateSubmaskOne dp s cost cur next).size = next.size :=
  updateSubmaskVal_size dp[cur]? s cost cur next

private theorem updateSubmaskVal_mono (entry : Option (Option Rat)) (s : Nat) (cost : Rat) (cur : Nat)
    (next : Array (Option Rat)) (m : Nat) (hm : m < next.size) (v : Rat) (hprev : next[m] = some v) :
    ∃ w, (updateSubmaskVal entry s cost cur next)[m]'(by rw [updateSubmaskVal_size]; exact hm) = some w ∧
      w ≤ v := by
  cases entry with
  | none => exact ⟨v, hprev, Rat.le_refl⟩
  | some o =>
    cases o with
    | none => exact ⟨v, hprev, Rat.le_refl⟩
    | some u =>
      unfold updateSubmaskVal
      dsimp only
      split
      · next hm' =>
        by_cases hmeq : cur ||| s = m
        · subst hmeq
          simp only [Array.getElem_set_self]
          exact minOptRat_le_left hprev
        · simp only [Array.getElem_set, hmeq, ↓reduceIte]
          exact ⟨v, hprev, Rat.le_refl⟩
      · exact ⟨v, hprev, Rat.le_refl⟩

private theorem updateSubmaskOne_mono (dp : Array (Option Rat)) (s : Nat) (cost : Rat) (cur : Nat)
    (next : Array (Option Rat)) (m : Nat) (hm : m < next.size) (v : Rat) (hprev : next[m] = some v) :
    ∃ w, (updateSubmaskOne dp s cost cur next)[m]'(by rw [updateSubmaskOne_size]; exact hm) = some w ∧
      w ≤ v :=
  updateSubmaskVal_mono dp[cur]? s cost cur next m hm v hprev

private theorem updateSubmaskOne_hits (dp : Array (Option Rat)) (s : Nat) (cost : Rat) (cur : Nat)
    (next : Array (Option Rat)) (v : Rat) (hdp : dp[cur]? = some (some v))
    (hm : (cur ||| s) < next.size) :
    ∃ w, (updateSubmaskOne dp s cost cur next)[cur ||| s]'(by
      rw [updateSubmaskOne_size]; exact hm) = some w ∧ w ≤ v + cost := by
  have hgen : ∀ (entry : Option (Option Rat)), entry = some (some v) →
      ∃ w, (updateSubmaskVal entry s cost cur next)[cur ||| s]'(by
        rw [updateSubmaskVal_size]; exact hm) = some w ∧ w ≤ v + cost := by
    intro entry hentry
    subst hentry
    unfold updateSubmaskVal
    dsimp only
    simp only [hm, ↓reduceDIte, Array.getElem_set_self]
    exact minOptRat_le_right rfl
  exact hgen dp[cur]? hdp

/-- Submask transition helper over all `prev` with `prev &&& comp = prev`, decreasing from `cur`. -/
private def updateSubmasks (dp : Array (Option Rat)) (s : Nat) (cost : Rat) (comp : Nat)
    (cur : Nat) (next : Array (Option Rat)) : Array (Option Rat) :=
  let next' := updateSubmaskOne dp s cost cur next
  if cur == 0 then
    next'
  else
    let nxt := (cur - 1) &&& comp
    if nxt < cur then
      updateSubmasks dp s cost comp nxt next'
    else
      next'
termination_by cur

private theorem updateSubmasks_size (dp : Array (Option Rat)) (s : Nat) (cost : Rat)
    (comp cur : Nat) (next : Array (Option Rat)) :
    (updateSubmasks dp s cost comp cur next).size = next.size := by
  induction cur using Nat.strongRecOn generalizing next with
  | ind cur ih =>
    unfold updateSubmasks
    dsimp only
    split
    · exact updateSubmaskOne_size dp s cost cur next
    · split
      · next hlt =>
        rw [ih _ hlt, updateSubmaskOne_size]
      · exact updateSubmaskOne_size dp s cost cur next

private theorem updateSubmasks_mono (dp : Array (Option Rat)) (s : Nat) (cost : Rat)
    (comp cur : Nat) (next : Array (Option Rat))
    (m : Nat) (hm : m < next.size) (v : Rat) (hprev : next[m] = some v) :
    ∃ w, (updateSubmasks dp s cost comp cur next)[m]'(by rw [updateSubmasks_size]; exact hm) = some w ∧ w ≤ v := by
  induction cur using Nat.strongRecOn generalizing next v with
  | ind cur ih =>
    unfold updateSubmasks
    dsimp only
    rcases updateSubmaskOne_mono dp s cost cur next m hm v hprev with ⟨w1, hw1, hw1le⟩
    split
    · exact ⟨w1, hw1, hw1le⟩
    · split
      · next hlt =>
        rcases ih _ hlt (updateSubmaskOne dp s cost cur next)
          (by rw [updateSubmaskOne_size]; exact hm) w1 hw1 with ⟨w2, hw2, hw2le⟩
        exact ⟨w2, hw2, Rat.le_trans hw2le hw1le⟩
      · exact ⟨w1, hw1, hw1le⟩

private theorem bit_and_decide_eq (a b : Nat) (ha : a < 2) (hb : b < 2) :
    decide ((a &&& b) % 2 = 1) = (decide (a % 2 = 1) && decide (b % 2 = 1)) := by
  match a, b with
  | 0, 0 => decide
  | 0, 1 => decide
  | 1, 0 => decide
  | 1, 1 => decide
  | _ + 2, _ => omega
  | _, _ + 2 => omega

private theorem bit_le_one_and_of_and_eq (a c : Nat) (ha : a < 2) (hc : c < 2)
    (h : (decide (a % 2 = 1) && decide (c % 2 = 1)) = decide (a % 2 = 1)) :
    a ≤ 1 &&& c := by
  match a, c with
  | 0, 0 => decide
  | 0, 1 => decide
  | 1, 0 => simp at h
  | 1, 1 => decide
  | _ + 2, _ => omega
  | _, _ + 2 => omega

private theorem submask_and_step_ge {cur prev comp : Nat}
    (hcur : cur &&& comp = cur) (hprev : prev &&& comp = prev) (hlt : prev < cur) :
    prev ≤ (cur - 1) &&& comp := by
  have hgen : ∀ (n a b c : Nat), b < 2 ^ n → a < b → a &&& c = a → b &&& c = b →
      a ≤ (b - 1) &&& c := by
    intro n
    induction n with
    | zero =>
      intro a b c hb hab _ _
      omega
    | succ n ih =>
      intro a b c hb hab hac hbc
      have haand : (a / 2) &&& (c / 2) = a / 2 := by
        apply Nat.eq_of_testBit_eq
        intro j
        rw [Nat.testBit_and]
        have h := congrArg (fun x => Nat.testBit x (j + 1)) hac
        rw [Nat.testBit_and, Nat.testBit_succ, Nat.testBit_succ] at h
        exact h
      have hband : (b / 2) &&& (c / 2) = b / 2 := by
        apply Nat.eq_of_testBit_eq
        intro j
        rw [Nat.testBit_and]
        have h := congrArg (fun x => Nat.testBit x (j + 1)) hbc
        rw [Nat.testBit_and, Nat.testBit_succ, Nat.testBit_succ] at h
        exact h
      have hdecom : ∀ x, x &&& c = 2 * ((x / 2) &&& (c / 2)) + ((x % 2) &&& (c % 2)) := by
        intro x
        apply Nat.eq_of_testBit_eq
        intro j
        cases j with
        | zero =>
          rw [Nat.testBit_and, Nat.testBit_zero, Nat.testBit_zero, Nat.testBit_zero]
          have hmod : (2 * ((x / 2) &&& (c / 2)) + ((x % 2) &&& (c % 2))) % 2 =
              ((x % 2) &&& (c % 2)) % 2 := by omega
          rw [hmod]
          have hbit := bit_and_decide_eq (x % 2) (c % 2) (Nat.mod_lt x (by omega)) (Nat.mod_lt c (by omega))
          have hm1 : x % 2 % 2 = x % 2 := Nat.mod_eq_of_lt (Nat.mod_lt x (by omega))
          have hm2 : c % 2 % 2 = c % 2 := Nat.mod_eq_of_lt (Nat.mod_lt c (by omega))
          rw [hm1, hm2] at hbit
          exact hbit.symm
        | succ j =>
          rw [Nat.testBit_and, Nat.testBit_succ, Nat.testBit_succ, Nat.testBit_succ]
          have hlt2 : (x % 2) &&& (c % 2) < 2 := by
            have : (x % 2) &&& (c % 2) ≤ x % 2 := Nat.and_le_left
            have : x % 2 < 2 := Nat.mod_lt x (by omega)
            omega
          have hdiv : (2 * ((x / 2) &&& (c / 2)) + ((x % 2) &&& (c % 2))) / 2 =
              (x / 2) &&& (c / 2) := by omega
          rw [hdiv, Nat.testBit_and]
      have ha0c0 : (decide (a % 2 = 1) && decide (c % 2 = 1)) = decide (a % 2 = 1) := by
        have h := congrArg (fun x => Nat.testBit x 0) hac
        rw [Nat.testBit_and, Nat.testBit_zero, Nat.testBit_zero] at h
        exact h
      rw [hdecom (b - 1)]
      by_cases hbodd : b % 2 = 1
      · have hbm1div : (b - 1) / 2 = b / 2 := by omega
        have hbm1mod : (b - 1) % 2 = 0 := by omega
        rw [hbm1div, hbm1mod, hband]
        omega
      · have hbeven : b % 2 = 0 := by omega
        have hbm1div : (b - 1) / 2 = b / 2 - 1 := by omega
        have hbm1mod : (b - 1) % 2 = 1 := by omega
        rw [hbm1div, hbm1mod]
        have hadivlt : a / 2 < b / 2 := by omega
        have hblt : b / 2 < 2 ^ n := by rw [Nat.pow_succ] at hb; omega
        have hrec := ih (a / 2) (b / 2) (c / 2) hblt hadivlt haand hband
        have ha0c0' : (decide (a % 2 % 2 = 1) && decide (c % 2 % 2 = 1)) = decide (a % 2 % 2 = 1) := by
          rw [Nat.mod_eq_of_lt (Nat.mod_lt a (by omega)), Nat.mod_eq_of_lt (Nat.mod_lt c (by omega))]
          exact ha0c0
        have hmod_le : a % 2 ≤ 1 &&& (c % 2) :=
          bit_le_one_and_of_and_eq (a % 2) (c % 2) (Nat.mod_lt a (by omega)) (Nat.mod_lt c (by omega)) ha0c0'
        omega
  exact hgen cur prev cur comp Nat.lt_two_pow_self hlt hprev hcur

private theorem updateSubmasks_hits (dp : Array (Option Rat)) (s : Nat) (cost : Rat)
    (comp cur : Nat) (next : Array (Option Rat))
    (hcur : cur &&& comp = cur)
    (prev : Nat) (hprevComp : prev &&& comp = prev) (hprevLe : prev ≤ cur)
    (v : Rat) (hdp : dp[prev]? = some (some v))
    (hm : (prev ||| s) < next.size) :
    ∃ w, (updateSubmasks dp s cost comp cur next)[prev ||| s]'(by
      rw [updateSubmasks_size]; exact hm) = some w ∧ w ≤ v + cost := by
  induction cur using Nat.strongRecOn generalizing next with
  | ind cur ih =>
    unfold updateSubmasks
    dsimp only
    by_cases hpeq : prev = cur
    · subst hpeq
      rcases updateSubmaskOne_hits dp s cost prev next v hdp hm with ⟨w1, hw1, hw1le⟩
      split
      · exact ⟨w1, hw1, hw1le⟩
      · split
        · next hlt =>
          rcases updateSubmasks_mono dp s cost comp ((prev - 1) &&& comp)
            (updateSubmaskOne dp s cost prev next)
            (prev ||| s) (by rw [updateSubmaskOne_size]; exact hm) w1 hw1 with ⟨w2, hw2, hw2le⟩
          exact ⟨w2, hw2, Rat.le_trans hw2le hw1le⟩
        · exact ⟨w1, hw1, hw1le⟩
    · have hplt : prev < cur := Nat.lt_of_le_of_ne hprevLe hpeq
      have hcurNe0 : (cur == 0) = false := beq_false_of_ne (by omega)
      have hnxtLe : prev ≤ (cur - 1) &&& comp := submask_and_step_ge hcur hprevComp hplt
      have hnxtLt : (cur - 1) &&& comp < cur := by
        have h1 : (cur - 1) &&& comp ≤ cur - 1 := Nat.and_le_left
        omega
      have hnxtComp : ((cur - 1) &&& comp) &&& comp = (cur - 1) &&& comp := by
        apply Nat.eq_of_testBit_eq
        intro j
        simp [Nat.testBit_and]
      simp only [hcurNe0, Bool.false_eq_true, ↓reduceIte, hnxtLt]
      exact ih ((cur - 1) &&& comp) hnxtLt (updateSubmaskOne dp s cost cur next)
        hnxtComp hnxtLe (by rw [updateSubmaskOne_size]; exact hm)

private def dpGroupLoop (inst : MADInstance) (g : Fin inst.numGroups)
    (dp : Array (Option Rat)) (fullMask : Nat) (s : Nat) (next : Array (Option Rat)) :
    Option (Array (Option Rat)) :=
  if s > fullMask then
    some next
  else
    if subsetAllowed inst s then
      match evalGroupOptChecked inst g (fun i => Nat.testBit s i.val) with
      | none => none
      | some c =>
        let comp := fullMask ^^^ s
        let next' := updateSubmasks dp s c comp comp next
        dpGroupLoop inst g dp fullMask (s + 1) next'
    else
      dpGroupLoop inst g dp fullMask (s + 1) next
termination_by fullMask + 1 - s

private theorem dpGroupLoop_size (inst : MADInstance) (g : Fin inst.numGroups)
    (dp : Array (Option Rat)) (fullMask s : Nat) (next out : Array (Option Rat))
    (hok : dpGroupLoop inst g dp fullMask s next = some out) :
    out.size = next.size := by
  induction d : (fullMask + 1 - s) generalizing s next with
  | zero =>
    unfold dpGroupLoop at hok
    have hgt : s > fullMask := by omega
    simp only [hgt, ↓reduceIte, Option.some.injEq] at hok
    rw [← hok]
  | succ d ih =>
    unfold dpGroupLoop at hok
    have hnotgt : ¬(s > fullMask) := by omega
    simp only [hnotgt, ↓reduceIte] at hok
    split at hok
    · cases hev : evalGroupOptChecked inst g (fun i => Nat.testBit s i.val) with
      | none => rw [hev] at hok; cases hok
      | some c =>
        rw [hev] at hok
        have hrec := ih (s + 1) _ hok (by omega)
        rw [hrec, updateSubmasks_size]
    · exact ih (s + 1) next hok (by omega)

private theorem dpGroupLoop_mono (inst : MADInstance) (g : Fin inst.numGroups)
    (dp : Array (Option Rat)) (fullMask s : Nat) (next out : Array (Option Rat))
    (hok : dpGroupLoop inst g dp fullMask s next = some out)
    (m : Nat) (hm : m < next.size) (v : Rat) (hprev : next[m] = some v) :
    ∃ w, out[m]'(by rw [dpGroupLoop_size inst g dp fullMask s next out hok]; exact hm) = some w ∧ w ≤ v := by
  induction d : (fullMask + 1 - s) generalizing s next v with
  | zero =>
    unfold dpGroupLoop at hok
    have hgt : s > fullMask := by omega
    simp only [hgt, ↓reduceIte, Option.some.injEq] at hok
    subst hok
    exact ⟨v, hprev, Rat.le_refl⟩
  | succ d ih =>
    unfold dpGroupLoop at hok
    have hnotgt : ¬(s > fullMask) := by omega
    simp only [hnotgt, ↓reduceIte] at hok
    split at hok
    · cases hev : evalGroupOptChecked inst g (fun i => Nat.testBit s i.val) with
      | none => rw [hev] at hok; cases hok
      | some c =>
        rw [hev] at hok
        rcases updateSubmasks_mono dp s c (fullMask ^^^ s) (fullMask ^^^ s) next m hm v hprev with
          ⟨w1, hw1, hw1le⟩
        rcases ih (s + 1) _ hok (by rw [updateSubmasks_size]; exact hm) w1 hw1 (by omega) with
          ⟨w2, hw2, hw2le⟩
        exact ⟨w2, hw2, Rat.le_trans hw2le hw1le⟩
    · exact ih (s + 1) next hok hm v hprev (by omega)

private theorem dpGroupLoop_hits (inst : MADInstance) (g : Fin inst.numGroups)
    (dp : Array (Option Rat)) (fullMask sStart : Nat) (next out : Array (Option Rat))
    (hok : dpGroupLoop inst g dp fullMask sStart next = some out)
    (sTarget : Nat) (hsGe : sStart ≤ sTarget) (hsLe : sTarget ≤ fullMask)
    (hallow : subsetAllowed inst sTarget = true)
    (prev : Nat) (hprevComp : prev &&& (fullMask ^^^ sTarget) = prev)
    (v : Rat) (hdp : dp[prev]? = some (some v))
    (hm : (prev ||| sTarget) < next.size) :
    ∃ c w, evalGroupOptChecked inst g (fun i => Nat.testBit sTarget i.val) = some c ∧
      out[prev ||| sTarget]'(by rw [dpGroupLoop_size inst g dp fullMask sStart next out hok]; exact hm) = some w ∧
      w ≤ v + c := by
  induction d : (fullMask + 1 - sStart) generalizing sStart next with
  | zero => omega
  | succ d ih =>
    unfold dpGroupLoop at hok
    have hnotgt : ¬(sStart > fullMask) := by omega
    simp only [hnotgt, ↓reduceIte] at hok
    by_cases hseq : sStart = sTarget
    · subst hseq
      simp only [hallow, ↓reduceIte] at hok
      cases hev : evalGroupOptChecked inst g (fun i => Nat.testBit sStart i.val) with
      | none => rw [hev] at hok; cases hok
      | some c =>
        rw [hev] at hok
        have hcompSelf : (fullMask ^^^ sStart) &&& (fullMask ^^^ sStart) = fullMask ^^^ sStart := by
          apply Nat.eq_of_testBit_eq
          intro j; simp
        have hprevLeComp : prev ≤ fullMask ^^^ sStart := by
          rw [← hprevComp]
          exact Nat.and_le_right
        rcases updateSubmasks_hits dp sStart c (fullMask ^^^ sStart) (fullMask ^^^ sStart) next
          hcompSelf prev hprevComp hprevLeComp v hdp hm with ⟨w1, hw1, hw1le⟩
        rcases dpGroupLoop_mono inst g dp fullMask (sStart + 1) _ out hok
          (prev ||| sStart) (by rw [updateSubmasks_size]; exact hm) w1 hw1 with ⟨w2, hw2, hw2le⟩
        exact ⟨c, w2, rfl, hw2, Rat.le_trans hw2le hw1le⟩
    · have hslt : sStart < sTarget := Nat.lt_of_le_of_ne hsGe hseq
      split at hok
      · cases hev : evalGroupOptChecked inst g (fun i => Nat.testBit sStart i.val) with
        | none => rw [hev] at hok; cases hok
        | some c =>
          rw [hev] at hok
          exact ih (sStart + 1) _ hok (by omega) (by rw [updateSubmasks_size]; exact hm) (by omega)
      · exact ih (sStart + 1) next hok (by omega) hm (by omega)

/-- Maximum number of items allowed for exhaustive Lean subset-bitmask DP verification. -/
def maxDPItems : Nat := 14

private def runSubsetDPAux (inst : MADInstance) (numMasks fullMask : Nat) :
    (k : Nat) → k ≤ inst.numGroups → Array (Option Rat) → Option (Array (Option Rat))
  | 0, _, dp => some dp
  | k + 1, hk, dp =>
    match runSubsetDPAux inst numMasks fullMask k (by omega) dp with
    | none => none
    | some prevDP =>
      let initNext : Array (Option Rat) := Array.replicate numMasks none
      dpGroupLoop inst ⟨k, hk⟩ prevDP fullMask 0 initNext

/-- Verified exact subset-bitmask DP returning the global lower bound over all valid assignments. -/
def runSubsetDP (inst : MADInstance) : Option Rat :=
  if inst.numGroups == 0 || inst.numPeriods == 0 || inst.numItems > maxDPItems then
    none
  else
    let numMasks := 2 ^ inst.numItems
    let fullMask := numMasks - 1
    let initDP : Array (Option Rat) := (Array.replicate numMasks none).set! 0 (some 0)
    match runSubsetDPAux inst numMasks fullMask inst.numGroups (Nat.le_refl _) initDP with
    | none => none
    | some finalDP =>
      match finalDP[fullMask]? with
      | some (some lb) => some lb
      | _ => none

private theorem runSubsetDPAux_sound (inst : MADInstance)
    (assign : Fin inst.numItems → Fin inst.numGroups)
    (levels : Fin inst.numGroups → Rat)
    (steps : Fin inst.numGroups → Int)
    (hvalid : ValidMADAssignment inst assign)
    (hls : ValidMADLevelsSteps inst levels steps)
    (k : Nat) (hk : k ≤ inst.numGroups) (out : Array (Option Rat))
    (hok : runSubsetDPAux inst (2 ^ inst.numItems) (2 ^ inst.numItems - 1) k hk
      ((Array.replicate (2 ^ inst.numItems) none).set! 0 (some 0)) = some out) :
    ∃ w, out[maskOfPred inst.numItems (fun i => decide ((assign i).val < k))]? = some (some w) ∧
      w ≤ finSum k (fun g =>
        groupObj inst ⟨g.val, Nat.lt_of_lt_of_le g.isLt hk⟩
          (fun i => assign i == ⟨g.val, Nat.lt_of_lt_of_le g.isLt hk⟩)
          (levels ⟨g.val, Nat.lt_of_lt_of_le g.isLt hk⟩)
          (steps ⟨g.val, Nat.lt_of_lt_of_le g.isLt hk⟩)) := by
  let numMasks := 2 ^ inst.numItems
  let fullMask := numMasks - 1
  let initDP : Array (Option Rat) := (Array.replicate numMasks none).set! 0 (some 0)
  have hposMasks : 0 < numMasks := Nat.two_pow_pos inst.numItems
  induction k generalizing out with
  | zero =>
    unfold runSubsetDPAux at hok
    injection hok with heq
    rw [← heq]
    have hpred : (fun i : Fin inst.numItems => decide ((assign i).val < 0)) = (fun _ => false) := by
      funext i; simp
    rw [hpred, maskOfPred_false]
    have hget : initDP[0]? = some (some 0) := by
      simp [initDP, hposMasks]
    exact ⟨0, hget, by simp [finSum_zero_n]⟩
  | succ k ih =>
    unfold runSubsetDPAux at hok
    cases hprev : runSubsetDPAux inst numMasks fullMask k (by omega) initDP with
    | none => rw [hprev] at hok; cases hok
    | some prevDP =>
      rw [hprev] at hok
      rcases ih (by omega) prevDP hprev with ⟨v, hvGet, hvLe⟩
      let g : Fin inst.numGroups := ⟨k, hk⟩
      let sTarget := maskOfPred inst.numItems (fun i => assign i == g)
      let prevMask := maskOfPred inst.numItems (fun i => decide ((assign i).val < k))
      let nextMask := maskOfPred inst.numItems (fun i => decide ((assign i).val < k + 1))
      have hsLe : sTarget ≤ fullMask := by
        have hlt := maskOfPred_lt inst.numItems (fun i => assign i == g)
        omega
      have hallow : subsetAllowed inst sTarget = true :=
        subsetAllowed_of_valid inst assign hvalid g
      have hdisj : prevMask &&& sTarget = 0 := by
        apply maskOfPred_disjoint
        intro i
        by_cases hlt : (assign i).val < k
        · have hne : (assign i == g) = false := by
            apply beq_false_of_ne
            intro heq
            have hv := congrArg Fin.val heq
            dsimp only [g] at hv
            omega
          simp [hlt, hne]
        · simp [hlt]
      have hprevComp : prevMask &&& (fullMask ^^^ sTarget) = prevMask := by
        apply Nat.eq_of_testBit_eq
        intro j
        rw [Nat.testBit_and, Nat.testBit_xor, Nat.testBit_two_pow_sub_one]
        by_cases hj : j < inst.numItems
        · simp only [hj, decide_true, Bool.true_xor]
          cases hp : Nat.testBit prevMask j with
          | false => simp
          | true =>
            have hst0 : Nat.testBit sTarget j = false := by
              have h0 := congrArg (fun x => Nat.testBit x j) hdisj
              rw [Nat.testBit_and, Nat.zero_testBit, hp, Bool.true_and] at h0
              exact h0
            simp [hst0]
        · have hp0 : Nat.testBit prevMask j = false := by
            rw [testBit_maskOfPred]; simp [hj]
          simp [hp0]
      have horEq : prevMask ||| sTarget = nextMask := by
        dsimp only [prevMask, sTarget, nextMask]
        rw [maskOfPred_or]
        congr 1
        funext i
        by_cases hlt : (assign i).val < k
        · have hlt1 : (assign i).val < k + 1 := by omega
          simp [hlt, hlt1]
        · by_cases heq : (assign i).val = k
          · have hfg : assign i = g := Fin.ext heq
            simp [hfg, g]
          · have hfg : (assign i == g) = false := beq_false_of_ne (fun h => heq (congrArg Fin.val h))
            have hnot1 : ¬((assign i).val < k + 1) := by omega
            simp [hlt, hfg, hnot1]
      have hmLt : (prevMask ||| sTarget) < (Array.replicate numMasks (none : Option Rat)).size := by
        rw [horEq, Array.size_replicate]
        exact maskOfPred_lt inst.numItems _
      rcases dpGroupLoop_hits inst g prevDP fullMask 0 (Array.replicate numMasks none) out hok
        sTarget (Nat.zero_le _) hsLe hallow prevMask hprevComp v hvGet hmLt with
        ⟨c, w, hcev, hwGet, hwLe⟩
      have hpredEq : (fun i : Fin inst.numItems => Nat.testBit sTarget i.val) =
          (fun i : Fin inst.numItems => assign i == g) := by
        funext i
        rw [testBit_maskOfPred]
        simp [i.isLt]
      rw [hpredEq] at hcev
      have hcLe : c ≤ groupObj inst g (fun i => assign i == g) (levels g) (steps g) :=
        evalGroupOptChecked_sound inst g (fun i => assign i == g) c hcev
          (levels g) (steps g) (hls.1 g) (fun hrt => hls.2 hrt g)
      have hwGetOpt : out[nextMask]? = some (some w) := by
        have hszOut : out.size = numMasks := by
          have := dpGroupLoop_size inst g prevDP fullMask 0 (Array.replicate numMasks none) out hok
          simpa using this
        have hltOut : nextMask < out.size := by
          rw [hszOut]
          exact maskOfPred_lt inst.numItems _
        rw [Array.getElem?_eq_getElem hltOut]
        congr 1
        simpa [horEq] using hwGet
      refine ⟨w, hwGetOpt, ?_⟩
      rw [finSum_succ]
      exact Rat.le_trans hwLe (rat_add_le_add hvLe hcLe)

/-- Soundness of `runSubsetDP`: whenever it returns `some lb`, `lb` is a rigorous global lower
    bound across all valid item assignments, nonnegative levels, and valid integer steps. -/
theorem runSubsetDP_sound (inst : MADInstance) (lb : Rat)
    (hok : runSubsetDP inst = some lb) :
    ∀ (assign : Fin inst.numItems → Fin inst.numGroups)
      (levels : Fin inst.numGroups → Rat)
      (steps : Fin inst.numGroups → Int),
      ValidMADAssignment inst assign →
      ValidMADLevelsSteps inst levels steps →
      lb ≤ totalMADObj inst assign levels steps := by
  unfold runSubsetDP at hok
  dsimp only at hok
  split at hok
  · cases hok
  · cases hrun : runSubsetDPAux inst (2 ^ inst.numItems) (2 ^ inst.numItems - 1)
        inst.numGroups (Nat.le_refl _)
        ((Array.replicate (2 ^ inst.numItems) none).set! 0 (some 0)) with
    | none => rw [hrun] at hok; cases hok
    | some finalDP =>
      rw [hrun] at hok
      dsimp only at hok
      intro assign levels steps hvalid hls
      rcases runSubsetDPAux_sound inst assign levels steps hvalid hls
        inst.numGroups (Nat.le_refl _) finalDP hrun with ⟨w, hwGet, hwLe⟩
      have hpredAll : (fun i : Fin inst.numItems => decide ((assign i).val < inst.numGroups)) =
          (fun _ => true) := by
        funext i
        simp [(assign i).isLt]
      rw [hpredAll, maskOfPred_true] at hwGet
      rw [hwGet] at hok
      injection hok with hwEq
      subst hwEq
      exact hwLe

/-! ### 5. Top-Level Certificate Checkers (`checkMADEval`, `checkMADOptimal`) -/

/-- Decidable check for `ValidMADAssignment`. -/
def checkValidMADAssignment (inst : MADInstance)
    (assign : Fin inst.numItems → Fin inst.numGroups) : Bool :=
  match inst.designated with
  | none => true
  | some d => checkInjective inst.numGroups inst.numGroups (fun g => assign (d g))

theorem checkValidMADAssignment_iff (inst : MADInstance)
    (assign : Fin inst.numItems → Fin inst.numGroups) :
    checkValidMADAssignment inst assign = true ↔ ValidMADAssignment inst assign := by
  unfold checkValidMADAssignment ValidMADAssignment
  cases inst.designated with
  | none => simp
  | some d => exact checkInjective_iff

/-- Decidable check for `ValidMADLevelsSteps` (plus `steps g = 0` when unrounded). -/
def checkValidMADLevelsSteps (inst : MADInstance)
    (levels : Fin inst.numGroups → Rat)
    (steps : Fin inst.numGroups → Int) : Bool :=
  allFin inst.numGroups (fun g => decide (0 ≤ levels g)) &&
  if inst.rounded then
    allFin inst.numGroups (fun g => decide (inst.nMin ≤ steps g))
  else
    allFin inst.numGroups (fun g => decide (steps g = 0))

theorem checkValidMADLevelsSteps_sound (inst : MADInstance)
    (levels : Fin inst.numGroups → Rat)
    (steps : Fin inst.numGroups → Int)
    (hok : checkValidMADLevelsSteps inst levels steps = true) :
    ValidMADLevelsSteps inst levels steps := by
  unfold checkValidMADLevelsSteps at hok
  simp only [Bool.and_eq_true] at hok
  constructor
  · intro g
    exact of_decide_eq_true (allFin_eq_true.mp hok.1 g)
  · intro hrt g
    have h2 := hok.2
    rw [hrt] at h2
    simp only [↓reduceIte] at h2
    exact of_decide_eq_true (allFin_eq_true.mp h2 g)

/-- Verify primal feasibility, exact objective, outward `bestBound ≤ obj`, and per-group exact
    `(m_g, n_g)` optimality (works for arbitrary `numItems`). -/
def checkMADEval (inst : MADInstance) (cert : MADCert inst) : Except String Rat :=
  if inst.numGroups == 0 || inst.numPeriods == 0 then
    .error "MAD instance requires numGroups > 0 and numPeriods > 0"
  else if inst.rounded && !(decide (0 < inst.step) && decide (0 < inst.roundWeight)) then
    .error "rounded MAD instance requires step > 0 and roundWeight > 0"
  else if !checkValidMADAssignment inst cert.assign then
    .error "designated-item bijection constraint violated"
  else if !checkValidMADLevelsSteps inst cert.levels cert.steps then
    .error "invalid group level (< 0) or step count (< nMin / nonzero when unrounded)"
  else
    let groupOptOk := allFin inst.numGroups fun g =>
      match evalGroupOptChecked inst g (fun i => cert.assign i == g) with
      | none => false
      | some optC =>
        decide (groupObj inst g (fun i => cert.assign i == g) (cert.levels g) (cert.steps g) = optC)
    if !groupOptOk then
      .error "group (level, step) is not exact-optimal for its assigned item subset"
    else
      let obj := totalMADObj inst cert.assign cert.levels cert.steps
      if !(decide (cert.objective = obj)) then
        .error s!"claimed objective {cert.objective} != exact totalMADObj {obj}"
      else if !(decide (cert.bestBound ≤ obj)) then
        .error s!"claimed bestBound {cert.bestBound} > exact objective {obj}"
      else
        .ok obj

/-- Soundness of `checkMADEval`: establishes primal validity, exact objective equality,
    outward `bestBound ≤ obj`, and per-group continuous/integer optimality for every group `g`. -/
theorem checkMADEval_sound (inst : MADInstance) (cert : MADCert inst) (obj : Rat)
    (hok : checkMADEval inst cert = .ok obj) :
    ValidMADAssignment inst cert.assign ∧
    ValidMADLevelsSteps inst cert.levels cert.steps ∧
    totalMADObj inst cert.assign cert.levels cert.steps = obj ∧
    cert.objective = obj ∧
    cert.bestBound ≤ obj ∧
    ∀ (g : Fin inst.numGroups) (m : Rat) (n : Int),
      0 ≤ m → (inst.rounded = true → inst.nMin ≤ n) →
      groupObj inst g (fun i => cert.assign i == g) (cert.levels g) (cert.steps g) ≤
        groupObj inst g (fun i => cert.assign i == g) m n := by
  unfold checkMADEval at hok
  split at hok
  · cases hok
  · split at hok
    · cases hok
    · split at hok
      · cases hok
      · next hAssign =>
        have hAssignT : checkValidMADAssignment inst cert.assign = true := by
          cases h : checkValidMADAssignment inst cert.assign <;> simp_all
        split at hok
        · cases hok
        · next hLS =>
          have hLST : checkValidMADLevelsSteps inst cert.levels cert.steps = true := by
            cases h : checkValidMADLevelsSteps inst cert.levels cert.steps <;> simp_all
          dsimp only at hok
          split at hok
          · cases hok
          · next hGrp =>
            have hGrpT :
                allFin inst.numGroups (fun g =>
                  match evalGroupOptChecked inst g (fun i => cert.assign i == g) with
                  | none => false
                  | some optC =>
                    decide (groupObj inst g (fun i => cert.assign i == g)
                      (cert.levels g) (cert.steps g) = optC)) = true := by
              cases h : allFin inst.numGroups (fun g =>
                match evalGroupOptChecked inst g (fun i => cert.assign i == g) with
                | none => false
                | some optC =>
                  decide (groupObj inst g (fun i => cert.assign i == g)
                    (cert.levels g) (cert.steps g) = optC)) <;> simp_all
            split at hok
            · cases hok
            · next hObjEq =>
              have hObjT : cert.objective = totalMADObj inst cert.assign cert.levels cert.steps := by
                have hdec : decide (cert.objective = totalMADObj inst cert.assign cert.levels cert.steps) = true := by
                  cases h : decide (cert.objective = totalMADObj inst cert.assign cert.levels cert.steps) <;> simp_all
                exact of_decide_eq_true hdec
              split at hok
              · cases hok
              · next hBnd =>
                have hBndT : cert.bestBound ≤ totalMADObj inst cert.assign cert.levels cert.steps := by
                  have hdec : decide (cert.bestBound ≤ totalMADObj inst cert.assign cert.levels cert.steps) = true := by
                    cases h : decide (cert.bestBound ≤ totalMADObj inst cert.assign cert.levels cert.steps) <;> simp_all
                  exact of_decide_eq_true hdec
                injection hok with hres
                subst hres
                refine ⟨(checkValidMADAssignment_iff inst cert.assign).mp hAssignT,
                  checkValidMADLevelsSteps_sound inst cert.levels cert.steps hLST,
                  rfl, hObjT, hBndT, ?_⟩
                intro g m n hm hn
                have hg := allFin_eq_true.mp hGrpT g
                cases hev : evalGroupOptChecked inst g (fun i => cert.assign i == g) with
                | none => rw [hev] at hg; cases hg
                | some optC =>
                  rw [hev] at hg
                  have heq := of_decide_eq_true hg
                  rw [heq]
                  exact evalGroupOptChecked_sound inst g (fun i => cert.assign i == g) optC hev m n hm hn

/-- Verify global combinatorial optimality of a MAD witness via `checkMADEval` and verified exact
    subset-bitmask DP (`runSubsetDP`), with a single-group fast path (`numGroups == 1`). -/
def checkMADOptimal (inst : MADInstance) (cert : MADCert inst) : Except String Rat := do
  let obj ← checkMADEval inst cert
  if inst.numGroups == 1 then
    .ok obj
  else
    match runSubsetDP inst with
    | none => .error s!"subset DP failed or numItems={inst.numItems} exceeds maxDPItems={maxDPItems}"
    | some lb =>
      if decide (obj ≤ lb) then
        .ok obj
      else
        .error s!"witness objective {obj} exceeds exact DP global optimum {lb}"

/-- Top-level global optimality theorem for `checkMADOptimal`: certifies that `cert` is feasible,
    attains `obj`, satisfies `bestBound ≤ obj`, and achieves the global minimum over ALL valid
    assignments `assign'`, nonnegative levels `levels'`, and valid integer steps `steps'`. -/
theorem checkMADOptimal_sound (inst : MADInstance) (cert : MADCert inst) (obj : Rat)
    (hok : checkMADOptimal inst cert = .ok obj) :
    ValidMADAssignment inst cert.assign ∧
    ValidMADLevelsSteps inst cert.levels cert.steps ∧
    totalMADObj inst cert.assign cert.levels cert.steps = obj ∧
    cert.objective = obj ∧
    cert.bestBound ≤ obj ∧
    ∀ (assign' : Fin inst.numItems → Fin inst.numGroups)
      (levels' : Fin inst.numGroups → Rat)
      (steps' : Fin inst.numGroups → Int),
      ValidMADAssignment inst assign' →
      ValidMADLevelsSteps inst levels' steps' →
      obj ≤ totalMADObj inst assign' levels' steps' := by
  unfold checkMADOptimal at hok
  cases heval : checkMADEval inst cert with
  | error e => rw [heval] at hok; cases hok
  | ok obj0 =>
    rw [heval] at hok
    dsimp only [bind, Except.bind] at hok
    rcases checkMADEval_sound inst cert obj0 heval with
      ⟨hA, hLS, hTot, hObj, hBnd, hGrpOpt⟩
    by_cases h1 : inst.numGroups = 1
    · have hbeq : (inst.numGroups == 1) = true := beq_iff_eq.mpr h1
      simp only [hbeq, ↓reduceIte, Except.ok.injEq] at hok
      subst hok
      refine ⟨hA, hLS, hTot, hObj, hBnd, ?_⟩
      intro assign' levels' steps' _ hLS'
      have hassign : assign' = cert.assign := by
        funext i
        apply Fin.ext
        have hi1 : (assign' i).val < inst.numGroups := (assign' i).isLt
        have hi2 : (cert.assign i).val < inst.numGroups := (cert.assign i).isLt
        omega
      rw [hassign, ← hTot]
      unfold totalMADObj
      apply finSum_le_finSum
      intro g
      exact hGrpOpt g (levels' g) (steps' g) (hLS'.1 g) (fun hrt => hLS'.2 hrt g)
    · have hbeq : (inst.numGroups == 1) = false := beq_false_of_ne h1
      simp only [hbeq, Bool.false_eq_true, ↓reduceIte] at hok
      cases hdp : runSubsetDP inst with
      | none => rw [hdp] at hok; cases hok
      | some lb =>
        rw [hdp] at hok
        dsimp only at hok
        split at hok
        · next hle =>
          injection hok with hobjeq
          subst hobjeq
          refine ⟨hA, hLS, hTot, hObj, hBnd, ?_⟩
          intro assign' levels' steps' hA' hLS'
          exact Rat.le_trans (of_decide_eq_true hle)
            (runSubsetDP_sound inst lb hdp assign' levels' steps' hA' hLS')
        · cases hok

/-! ### 6. Lower Bound on the Algebraic MILP Epigraph Formulation (`mad_detect.go`) -/

/-- Algebraic MILP epigraph feasibility for the standard L1/MAD formulation detected by
    `mad_detect.go`; section 7 covers the direct-step formulation (`m_g = B n_g`, no `r_g`). -/
structure MADMILPFeasible (inst : MADInstance)
    (assign : Fin inst.numItems → Fin inst.numGroups)
    (x : Fin inst.numGroups → Fin inst.numItems → Rat)
    (m : Fin inst.numGroups → Rat)
    (n : Fin inst.numGroups → Int)
    (z : Fin inst.numGroups → Fin inst.numPeriods → Rat)
    (r : Fin inst.numGroups → Rat) : Prop where
  /-- Binary indicator semantics `x_{g,i} = 1_{σ(i)=g}`. -/
  x_eq : ∀ g i, x g i = if assign i == g then 1 else 0
  /-- Designated-item constraints hold for `σ`. -/
  assign_valid : ValidMADAssignment inst assign
  /-- Level nonnegativity `m_g ≥ 0`. -/
  m_nonneg : ∀ g, 0 ≤ m g
  /-- Step lower bound `n_g ≥ nMin` when rounded. -/
  n_ge : inst.rounded = true → ∀ g, inst.nMin ≤ n g
  /-- Positive epigraph constraints `z_{g,t} ≥ (b_{g,t} + ∑_i a_{i,t} x_{g,i}) - m_g`. -/
  z_pos : ∀ g t,
    (inst.baselines g t + finSum inst.numItems (fun i => inst.items i t * x g i)) - m g ≤ z g t
  /-- Negative epigraph constraints `z_{g,t} ≥ m_g - (b_{g,t} + ∑_i a_{i,t} x_{g,i})`. -/
  z_neg : ∀ g t,
    m g - (inst.baselines g t + finSum inst.numItems (fun i => inst.items i t * x g i)) ≤ z g t
  /-- Rounding positive epigraph `r_g ≥ m_g - B n_g` when rounded. -/
  r_pos : inst.rounded = true → ∀ g, m g - inst.step * (n g : Rat) ≤ r g
  /-- Rounding negative epigraph `r_g ≥ B n_g - m_g` when rounded. -/
  r_neg : inst.rounded = true → ∀ g, inst.step * (n g : Rat) - m g ≤ r g

/-- Algebraic MILP objective `∑_{g,t} z_{g,t} + (if rounded then w_r ∑_g r_g else 0)`. -/
def madMILPObj (inst : MADInstance)
    (z : Fin inst.numGroups → Fin inst.numPeriods → Rat)
    (r : Fin inst.numGroups → Rat) : Rat :=
  finSum inst.numGroups (fun g =>
    finSum inst.numPeriods (fun t => z g t) +
      if inst.rounded then inst.roundWeight * r g else 0)

/-- One-sided soundness link between the algebraic MILP formulation and `checkMADOptimal`:
    any feasible MILP epigraph solution `(x, m, n, z, r)` has objective `≥ obj`.
    The converse, that some feasible solution attains `obj`, is not proved. -/
theorem mad_milp_epigraph_sound (inst : MADInstance) (cert : MADCert inst) (obj : Rat)
    (hok : checkMADOptimal inst cert = .ok obj)
    (hwr : inst.rounded = true → 0 ≤ inst.roundWeight)
    {assign x m n z r} (hfeas : MADMILPFeasible inst assign x m n z r) :
    obj ≤ madMILPObj inst z r := by
  rcases checkMADOptimal_sound inst cert obj hok with ⟨_, _, _, _, _, hopt⟩
  have hcomb := hopt assign m n hfeas.assign_valid ⟨hfeas.m_nonneg, hfeas.n_ge⟩
  apply Rat.le_trans hcomb
  unfold totalMADObj madMILPObj
  apply finSum_le_finSum
  intro g
  have hyEq : ∀ t,
      groupSeries inst g (fun i => assign i == g) t =
      inst.baselines g t + finSum inst.numItems (fun i => inst.items i t * x g i) := by
    intro t
    unfold groupSeries
    congr 1
    apply finSum_congr
    intro i
    rw [hfeas.x_eq g i]
    split <;> simp
  have hzLe : finSum inst.numPeriods (fun t =>
      (groupSeries inst g (fun i => assign i == g) t - m g).abs) ≤
      finSum inst.numPeriods (fun t => z g t) := by
    apply finSum_le_finSum
    intro t
    rw [hyEq t]
    apply rat_abs_le_iff.mpr
    constructor
    · have h := hfeas.z_neg g t
      have hneg := Rat.neg_le_neg h
      have heq : -(m g - (inst.baselines g t + finSum inst.numItems (fun i => inst.items i t * x g i))) =
          (inst.baselines g t + finSum inst.numItems (fun i => inst.items i t * x g i)) - m g := by
        rw [Rat.sub_eq_add_neg, Rat.sub_eq_add_neg, Rat.neg_add, Rat.neg_neg, Rat.add_comm]
      rwa [heq] at hneg
    · exact hfeas.z_pos g t
  unfold groupObj
  cases hrnd : inst.rounded with
  | false =>
    simp only [Bool.false_eq_true, ↓reduceIte, Rat.add_zero]
    exact hzLe
  | true =>
    simp only [↓reduceIte]
    unfold groupObjRounded
    apply rat_add_le_add hzLe
    apply Rat.mul_le_mul_of_nonneg_left _ (hwr hrnd)
    apply rat_abs_le_iff.mpr
    constructor
    · have h := hfeas.r_neg hrnd g
      have hneg := Rat.neg_le_neg h
      have heq : -(inst.step * (n g : Rat) - m g) = m g - inst.step * (n g : Rat) := by
        rw [Rat.sub_eq_add_neg, Rat.sub_eq_add_neg, Rat.neg_add, Rat.neg_neg, Rat.add_comm]
      rwa [heq] at hneg
    · exact hfeas.r_pos hrnd g

/-! ### 7. Direct-Step Models (`m_g = B n_g`, no `r_g`) -/

/-- Direct-step MAD objective `∑_g ∑_t |y_t(g) - B n_g|`: the levels are substituted by
    `m_g = B n_g` and the rounding penalty is dropped. -/
def directStepMADObj (inst : MADInstance)
    (assign : Fin inst.numItems → Fin inst.numGroups)
    (steps : Fin inst.numGroups → Int) : Rat :=
  finSum inst.numGroups (fun g =>
    groupObjUnrounded inst.numPeriods (groupSeries inst g (fun i => assign i == g))
      (inst.step * (steps g : Rat)))

private theorem rat_abs_add_le (a b : Rat) : (a + b).abs ≤ a.abs + b.abs := by
  apply rat_abs_le_iff.mpr
  constructor
  · rw [Rat.neg_add]
    exact rat_add_le_add (rat_neg_abs_le a) (rat_neg_abs_le b)
  · exact rat_add_le_add (rat_le_abs a) (rat_le_abs b)

private theorem rat_abs_sub_le_sub_add (y m p : Rat) :
    (y - p).abs ≤ (y - m).abs + (m - p).abs := by
  have h : y - p = (y - m) + (m - p) := by
    rw [Rat.sub_eq_add_neg, Rat.sub_eq_add_neg, Rat.sub_eq_add_neg, Rat.add_assoc,
      ← Rat.add_assoc (-m) m (-p), Rat.neg_add_cancel, Rat.zero_add]
  rw [h]
  exact rat_abs_add_le _ _

private theorem rat_abs_sub_self (a : Rat) : (a - a).abs = 0 := by
  rw [Rat.sub_self, Rat.abs_of_nonneg Rat.le_refl]

/-- For a fixed step count `n`, a rounding weight `w_r ≥ T` makes the level `m = B n` minimize
    the rounded group objective: moving the level by `d` lowers `∑_t |y_t - m|` by at most `T|d|`
    and raises the penalty by `w_r |d|`. -/
theorem groupObjRounded_le_at_step {T : Nat} (y : Fin T → Rat) (step wr m : Rat) (n : Int)
    (hw : (T : Rat) ≤ wr) :
    groupObjRounded T y step wr (step * (n : Rat)) n ≤ groupObjRounded T y step wr m n := by
  unfold groupObjRounded
  rw [rat_abs_sub_self, Rat.mul_zero, Rat.add_zero]
  have hsum : finSum T (fun t => (y t - step * (n : Rat)).abs) ≤
      finSum T (fun t => (y t - m).abs + (m - step * (n : Rat)).abs) :=
    finSum_le_finSum (fun t => rat_abs_sub_le_sub_add (y t) m (step * (n : Rat)))
  rw [finSum_add, finSum_const] at hsum
  apply Rat.le_trans hsum
  exact rat_add_le_add Rat.le_refl (Rat.mul_le_mul_of_nonneg_right hw Rat.abs_nonneg)

/-- On the step lattice `m_g = B n_g`, the rounded MAD objective equals the direct-step one. -/
theorem totalMADObj_at_steps (inst : MADInstance) (hr : inst.rounded = true)
    (assign : Fin inst.numItems → Fin inst.numGroups) (steps : Fin inst.numGroups → Int) :
    totalMADObj inst assign (fun g => inst.step * (steps g : Rat)) steps =
      directStepMADObj inst assign steps := by
  unfold totalMADObj directStepMADObj
  apply finSum_congr
  intro g
  unfold groupObj
  rw [hr]
  simp only [↓reduceIte]
  unfold groupObjRounded groupObjUnrounded
  rw [rat_abs_sub_self, Rat.mul_zero, Rat.add_zero]

/-- With `w_r ≥ T`, every rounded MAD point is no better than its direct-step point. -/
theorem directStepMADObj_le_totalMADObj (inst : MADInstance) (hr : inst.rounded = true)
    (hw : (inst.numPeriods : Rat) ≤ inst.roundWeight)
    (assign : Fin inst.numItems → Fin inst.numGroups)
    (levels : Fin inst.numGroups → Rat) (steps : Fin inst.numGroups → Int) :
    directStepMADObj inst assign steps ≤ totalMADObj inst assign levels steps := by
  rw [← totalMADObj_at_steps inst hr]
  unfold totalMADObj
  apply finSum_le_finSum
  intro g
  unfold groupObj
  rw [hr]
  simp only [↓reduceIte]
  exact groupObjRounded_le_at_step _ _ _ _ _ hw

/-- Direct-step soundness of `checkMADOptimal`. Encode a direct-step model as a rounded instance
    with `B ≥ 0`, `nMin ≥ 0`, and `w_r ≥ T`. If the checker accepts a certificate, then the
    certificate's assignment and step counts are an optimal direct-step solution: their
    direct-step objective is `obj`, and `obj` is at most the direct-step objective of every valid
    assignment and step vector. -/
theorem direct_step_optimal_of_checkMADOptimal (inst : MADInstance) (cert : MADCert inst)
    (obj : Rat) (hok : checkMADOptimal inst cert = .ok obj) (hr : inst.rounded = true)
    (hstep : 0 ≤ inst.step) (hnMin : 0 ≤ inst.nMin)
    (hw : (inst.numPeriods : Rat) ≤ inst.roundWeight) :
    ValidMADAssignment inst cert.assign ∧
    (∀ g, inst.nMin ≤ cert.steps g) ∧
    directStepMADObj inst cert.assign cert.steps = obj ∧
    ∀ (assign' : Fin inst.numItems → Fin inst.numGroups) (steps' : Fin inst.numGroups → Int),
      ValidMADAssignment inst assign' →
      (∀ g, inst.nMin ≤ steps' g) →
      obj ≤ directStepMADObj inst assign' steps' := by
  rcases checkMADOptimal_sound inst cert obj hok with ⟨hA, hLS, hTot, _, _, hopt⟩
  have hlower : ∀ (assign' : Fin inst.numItems → Fin inst.numGroups)
      (steps' : Fin inst.numGroups → Int),
      ValidMADAssignment inst assign' → (∀ g, inst.nMin ≤ steps' g) →
      obj ≤ directStepMADObj inst assign' steps' := by
    intro assign' steps' hA' hS'
    rw [← totalMADObj_at_steps inst hr]
    apply hopt assign' _ steps' hA'
    refine ⟨fun g => ?_, fun _ => hS'⟩
    have hn : (0 : Int) ≤ steps' g := Int.le_trans hnMin (hS' g)
    exact Rat.mul_nonneg hstep (by exact_mod_cast hn)
  have hsteps : ∀ g, inst.nMin ≤ cert.steps g := hLS.2 hr
  refine ⟨hA, hsteps, ?_, hlower⟩
  apply Rat.le_antisymm
  · rw [← hTot]
    exact directStepMADObj_le_totalMADObj inst hr hw cert.assign cert.levels cert.steps
  · exact hlower cert.assign cert.steps hA hsteps

end GoblinFormal.Track1B
