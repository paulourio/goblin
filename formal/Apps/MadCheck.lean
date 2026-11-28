/-
Apps.MadCheck: CLI verifier for combinatorial L1/MAD optimality and exact group-evaluation
certificates using GoblinFormal.Track1B (`checkMADOptimal` and `checkMADEval`).
-/

import Apps.Common
import GoblinFormal.Track1B

open Apps.Common
open GoblinFormal
open GoblinFormal.Track1B

namespace Apps.MadCheck

private inductive Mode where
  | optimal
  | eval
  deriving BEq

private def Mode.toStr : Mode → String
  | .optimal => "optimal"
  | .eval => "eval"

private structure ParsedArgs where
  modeOverride : Option Mode := none
  jsonl : Bool := false
  batchPath : Option String := none
  filePath : Option String := none
  showHelp : Bool := false

private structure VerifyResult where
  mode : Mode
  obj : Rat

private def maxVerifierDim : Nat := 10_000_000

private def usageText : String :=
  "Usage: mad-check [--optimal | --eval] [--jsonl | --batch <array.json | ->] [<certificate.json | ->]\n" ++
  "  --optimal       Verify primal witness, per-group exact optimality, and global subset-DP optimality (default)\n" ++
  "  --eval          Verify primal witness, exact objective, bestBound <= obj, and per-group exact optimality\n" ++
  "  --jsonl         Stream line-delimited JSON requests from stdin\n" ++
  "  --batch <path>  Verify non-empty JSON array of certificates from file or '-'\n" ++
  "  -h, --help      Show this help message"

private def parseArgs : List String → ParsedArgs → Except String ParsedArgs
  | [], acc => .ok acc
  | "--help" :: rest, acc => parseArgs rest { acc with showHelp := true }
  | "-h" :: rest, acc => parseArgs rest { acc with showHelp := true }
  | "--optimal" :: rest, acc => parseArgs rest { acc with modeOverride := some .optimal }
  | "--eval" :: rest, acc => parseArgs rest { acc with modeOverride := some .eval }
  | "--jsonl" :: rest, acc => parseArgs rest { acc with jsonl := true }
  | "--batch" :: raw :: rest, acc =>
    if acc.batchPath.isSome then .error "duplicate --batch flag"
    else parseArgs rest { acc with batchPath := some raw }
  | ["--batch"], _ => .error "missing path after --batch"
  | arg :: rest, acc =>
    if arg.startsWith "-" && arg != "-" then
      .error s!"unknown flag '{arg}'"
    else
      match acc.filePath with
      | some prev => .error s!"unexpected extra positional argument '{arg}' (already got '{prev}')"
      | none => parseArgs rest { acc with filePath := some arg }

private def parseMode (root : JsonVal) (override : Option Mode) : Except String Mode := do
  let jsonMode? ←
    match optNonNullField? root "mode" with
    | none => pure none
    | some mv => do
      let s ← mv.asString
      let low := s.toLower
      if low == "optimal" then pure (some .optimal)
      else if low == "eval" then pure (some .eval)
      else throw s!"invalid mode '{s}' (expected 'optimal' or 'eval')"
  match override, jsonMode? with
  | some cliM, some jm =>
    if cliM == jm then .ok cliM
    else .error s!"CLI mode '{cliM.toStr}' conflicts with JSON mode '{jm.toStr}'"
  | some cliM, none => .ok cliM
  | none, some jm => .ok jm
  | none, none => .ok .optimal

private def parseEncodingFlag (root : JsonVal) : Except String Bool := do
  match optNonNullField? root "encoding" with
  | none => .ok false
  | some ev =>
    let s ← ev.asString
    let low := s.toLower
    if low == "rat" || low == "default" then .ok false
    else if low == "bits" then .ok true
    else .error s!"invalid encoding '{s}' (expected 'rat' or 'bits')"

private def asRatCell (v : JsonVal) (bitsEncoding : Bool) (label : String) : Except String Rat := do
  if bitsEncoding then
    let bits ← v.asUInt64
    match float64BitsToRat bits with
    | some r => .ok r
    | none => .error s!"{label}: non-finite float64 bits (Inf/NaN)"
  else
    asRatOrBitsWith JsonVal.asUInt64 v

private def parseSizedRatArray (v : JsonVal) (expectedLen : Nat) (bitsEncoding : Bool)
    (label : String) : Except String (Array Rat) := do
  let arr ← v.asArray
  if arr.size != expectedLen then
    .error s!"{label}: expected length {expectedLen}, got {arr.size}"
  else
    let mut out : Array Rat := Array.mkEmpty expectedLen
    for idx in [:arr.size] do
      let r ← asRatCell arr[idx]! bitsEncoding s!"{label}[{idx}]"
      out := out.push r
    .ok out

private def parseFlatRatMatrix (v : JsonVal) (rows cols : Nat) (bitsEncoding : Bool)
    (label : String) : Except String (Array Rat) := do
  let rowVals ← v.asArray
  if rowVals.size != rows then
    .error s!"{label}: expected {rows} rows, got {rowVals.size}"
  else if rows * cols > maxVerifierDim then
    .error s!"{label}: cell count {rows * cols} exceeds maxVerifierDim ({maxVerifierDim})"
  else
    let mut parsedRows : Array (Array JsonVal) := Array.mkEmpty rows
    for r in [:rows] do
      let rowArr ← rowVals[r]!.asArray
      if rowArr.size != cols then
        throw s!"{label}[{r}]: expected length {cols}, got {rowArr.size}"
      parsedRows := parsedRows.push rowArr
    let mut flat : Array Rat := Array.mkEmpty (rows * cols)
    for r in [:rows] do
      let rowArr := parsedRows[r]!
      for c in [:cols] do
        let cell ← asRatCell rowArr[c]! bitsEncoding s!"{label}[{r}][{c}]"
        flat := flat.push cell
    .ok flat

private def parseDistinctFinArray (v : JsonVal) (expectedLen bound : Nat) (label : String) :
    Except String (Array (Fin bound)) := do
  let arr ← v.asArray
  if arr.size != expectedLen then
    .error s!"{label}: expected length {expectedLen}, got {arr.size}"
  else if expectedLen > bound then
    .error s!"{label}: length {expectedLen} exceeds bound {bound}"
  else
    let mut out : Array (Fin bound) := Array.mkEmpty expectedLen
    let mut seen : Array Bool := Array.replicate bound false
    for idx in [:arr.size] do
      let x ← arr[idx]!.asNat
      if h : x < bound then
        if seen[x]! then
          throw s!"{label}: duplicate index {x}"
        seen := seen.set! x true
        out := out.push ⟨x, h⟩
      else
        throw s!"{label}: index {x} out of range [0, {bound})"
    .ok out

private def parseFinArray (v : JsonVal) (expectedLen bound : Nat) (label : String) :
    Except String (Array (Fin bound)) := do
  let arr ← v.asArray
  if arr.size != expectedLen then
    .error s!"{label}: expected length {expectedLen}, got {arr.size}"
  else
    let mut out : Array (Fin bound) := Array.mkEmpty expectedLen
    for idx in [:arr.size] do
      let x ← arr[idx]!.asNat
      if h : x < bound then
        out := out.push ⟨x, h⟩
      else
        throw s!"{label}[{idx}]: index {x} out of range [0, {bound})"
    .ok out

private def parseSizedIntArray (v : JsonVal) (expectedLen : Nat) (label : String) :
    Except String (Array Int) := do
  let arr ← v.asArray
  if arr.size != expectedLen then
    .error s!"{label}: expected length {expectedLen}, got {arr.size}"
  else
    let mut out : Array Int := Array.mkEmpty expectedLen
    for idx in [:arr.size] do
      let x ← arr[idx]!.asInt
      out := out.push x
    .ok out

private theorem flatIdx_lt {rows cols : Nat} (r : Fin rows) (c : Fin cols) :
    r.val * cols + c.val < rows * cols := by
  have h1 : (r.val + 1) * cols ≤ rows * cols := Nat.mul_le_mul_right cols r.isLt
  rw [Nat.add_mul, Nat.one_mul] at h1
  omega

private def verifyJson (root : JsonVal) (modeOverride : Option Mode) :
    Except String VerifyResult := do
  let mode ← parseMode root modeOverride
  let bitsEncoding ← parseEncodingFlag root

  let baselinesVal? := optNonNullField? root "baselines"
  let itemsVal? := optNonNullField? root "items"

  let numGroups ←
    match optNonNullField? root "groups" with
    | some gv => gv.asNat
    | none =>
      match baselinesVal? with
      | some bv => pure (← bv.asArray).size
      | none => throw "missing required field 'groups' (or 'baselines')"

  let numItems ←
    match itemsVal? with
    | none => pure 0
    | some iv => pure (← iv.asArray).size

  let numPeriods ←
    match optNonNullField? root "periods" with
    | some pv => pv.asNat
    | none =>
      match baselinesVal? with
      | some bv =>
        let rows ← bv.asArray
        if rows.size > 0 then pure (← rows[0]!.asArray).size
        else
          match itemsVal? with
          | some iv =>
            let irows ← iv.asArray
            if irows.size > 0 then pure (← irows[0]!.asArray).size
            else throw "cannot infer 'periods' from empty 'baselines' and 'items'"
          | none => throw "cannot infer 'periods' from empty 'baselines'"
      | none =>
        match itemsVal? with
        | some iv =>
          let irows ← iv.asArray
          if irows.size > 0 then pure (← irows[0]!.asArray).size
          else throw "cannot infer 'periods' when both 'baselines' and 'items' are empty"
        | none => throw "missing required field 'periods' (or non-empty 'baselines'/'items')"

  if numGroups == 0 || numPeriods == 0 then
    throw s!"dimensions require groups > 0 and periods > 0, got groups={numGroups}, periods={numPeriods}"
  if numGroups > maxVerifierDim || numItems > maxVerifierDim || numPeriods > maxVerifierDim then
    throw s!"dimensions ({numGroups}, {numItems}, {numPeriods}) exceed maxVerifierDim ({maxVerifierDim})"

  let baselinesFn : Fin numGroups → Fin numPeriods → Rat ←
    match baselinesVal? with
    | none => pure (fun _ _ => 0)
    | some bv => do
      let flat ← parseFlatRatMatrix bv numGroups numPeriods bitsEncoding "baselines"
      if hsz : flat.size = numGroups * numPeriods then
        pure (fun g t => flat[g.val * numPeriods + t.val]'(hsz ▸ flatIdx_lt g t))
      else
        throw "internal baselines size mismatch"

  let itemsFn : Fin numItems → Fin numPeriods → Rat ←
    match itemsVal? with
    | none => pure (fun _ _ => 0)
    | some iv => do
      let flat ← parseFlatRatMatrix iv numItems numPeriods bitsEncoding "items"
      if hsz : flat.size = numItems * numPeriods then
        pure (fun i t => flat[i.val * numPeriods + t.val]'(hsz ▸ flatIdx_lt i t))
      else
        throw "internal items size mismatch"

  let step ←
    match optNonNullField? root "step" with
    | none => pure (0 : Rat)
    | some sv => asRatCell sv bitsEncoding "step"
  let roundWeight ←
    match optNonNullField? root "roundWeight" with
    | none => pure (0 : Rat)
    | some wv => asRatCell wv bitsEncoding "roundWeight"
  if step < 0 || roundWeight < 0 then
    throw s!"negative rounding parameter (step={step}, roundWeight={roundWeight})"
  let allowZeroStep ←
    match optNonNullField? root "allowZeroStep" with
    | none => pure false
    | some av => av.asBool
  let rounded := decide (0 < step) && decide (0 < roundWeight)
  let nMin : Int := if allowZeroStep then 0 else 1

  let designatedFn? : Option (Fin numGroups → Fin numItems) ←
    match optNonNullField? root "designated" with
    | none => pure none
    | some dv => do
      let raw ← dv.asArray
      if raw.isEmpty then
        pure none
      else
        let arr ← parseDistinctFinArray dv numGroups numItems "designated"
        let fn ← toFinFn arr numGroups "designated length mismatch"
        pure (some fn)

  let inst : MADInstance := {
    numGroups := numGroups
    numItems := numItems
    numPeriods := numPeriods
    baselines := baselinesFn
    items := itemsFn
    rounded := rounded
    step := step
    roundWeight := roundWeight
    nMin := nMin
    designated := designatedFn?
  }

  let assignVal ←
    match optNonNullField? root "assignment" with
    | some v => pure v
    | none =>
      if numItems == 0 then pure (JsonVal.arr #[])
      else throw "missing required field 'assignment'"
  let assignArr ← parseFinArray assignVal numItems numGroups "assignment"
  let assignFn ← toFinFn assignArr numItems "assignment length mismatch"

  let levelsVal ← root.getField "levels"
  let levelsArr ← parseSizedRatArray levelsVal numGroups bitsEncoding "levels"
  let levelsFn ← toFinFn levelsArr numGroups "levels length mismatch"

  let stepsArr ←
    match optNonNullField? root "steps" with
    | some sv => parseSizedIntArray sv numGroups "steps"
    | none =>
      if rounded then throw "missing required field 'steps' for rounded MAD instance"
      else pure (Array.replicate numGroups (0 : Int))
  let stepsFn ← toFinFn stepsArr numGroups "steps length mismatch"

  let objVal ← root.getField "objective"
  let objClaim ← asRatCell objVal false "objective"
  let bestBoundClaim ←
    match optNonNullField? root "bestBound" with
    | none => pure objClaim
    | some bv => asRatCell bv false "bestBound"

  let cert : MADCert inst := {
    assign := assignFn
    levels := levelsFn
    steps := stepsFn
    objective := objClaim
    bestBound := bestBoundClaim
  }

  let verifiedObj ←
    match mode with
    | .optimal => checkMADOptimal inst cert
    | .eval => checkMADEval inst cert
  .ok { mode := mode, obj := verifiedObj }

private def verifyOneJsonl (modeOverride : Option Mode) (v : JsonVal) : Except String String := do
  let res ← verifyJson v modeOverride
  let detail := s!"VERIFIED mode={res.mode.toStr}"
  .ok ("{\"ok\":true,\"mode\":" ++ jsonQuote res.mode.toStr ++
    ",\"bound\":" ++ ratObjJson res.obj ++
    ",\"detail\":" ++ jsonQuote detail ++ "}")

private def madBatchFormat : BatchFormat := {
  readErr := fun path err => s!"ERROR: failed to read batch '{path}': {err}"
  parseErr := fun path msg => s!"ERROR: invalid JSON array in '{path}': {msg}"
  emptyErr := fun path => s!"ERROR: batch '{path}' must be a non-empty JSON array"
}

private def runBatch (path : String) (modeOverride : Option Mode) : IO UInt32 :=
  runBatchWith madBatchFormat path fun v => do
    let _ ← verifyJson v modeOverride
    .ok ()

private def runSingle (path : String) (modeOverride : Option Mode) : IO UInt32 := do
  let raw ←
    try
      readInput path
    catch err =>
      IO.eprintln s!"ERROR: failed to read '{path}': {err}"
      return 1
  match parseJsonStrict raw >>= fun v => verifyJson v modeOverride with
  | .error msg =>
    IO.eprintln s!"INVALID: {msg}"
    return 1
  | .ok res =>
    IO.println s!"VERIFIED mode={res.mode.toStr} obj={res.obj}"
    return 0

/-- CLI entrypoint for `mad-check`. -/
def main (args : List String) : IO UInt32 := do
  match parseArgs args {} with
  | .error msg =>
    IO.eprintln s!"ERROR: {msg}"
    IO.eprintln usageText
    return 2
  | .ok parsed =>
    if parsed.showHelp then
      IO.println usageText
      return 0
    if parsed.jsonl then
      if parsed.batchPath.isSome || parsed.filePath.isSome then
        IO.eprintln "ERROR: --jsonl cannot be combined with --batch or a file path"
        return 2
      let stdin ← IO.getStdin
      let stdout ← IO.getStdout
      runJsonlLoop stdin stdout (verifyOneJsonl parsed.modeOverride)
    else if let some bpath := parsed.batchPath then
      if parsed.filePath.isSome then
        IO.eprintln "ERROR: --batch cannot be combined with a positional file path"
        return 2
      runBatch bpath parsed.modeOverride
    else
      match parsed.filePath with
      | none =>
        IO.eprintln usageText
        return 2
      | some path =>
        runSingle path parsed.modeOverride

end Apps.MadCheck

/-- Executable entrypoint forwarding to `Apps.MadCheck.main`. -/
def main (args : List String) : IO UInt32 :=
  Apps.MadCheck.main args
