module NativeLibB

open System
open System.Text.RegularExpressions

// Idiomatic typed FP F# translations of library benchmarks 45..88
// (bin/benchmark/library-cases.json) for stock Fable 5.17.2 -> Rust.
// Every prepare<X> builds immutable fixtures once and returns a fresh-recompute
// closure `int -> int` without caching results or algebraic shortcuts.

let private eucMod (a: int) (b: int) : int =
    let r = a % b
    if r < 0 then r + b else r

// Passing a function as an argument avoids stock Fable's Rust borrow/move
// conflict when the same closure value appears both as callee and argument.
let private applyStep (f: 'a -> 'b) (x: 'a) : 'b = f x

let private mkAction (f: int -> int) : int -> int = f

let private takeArray (count: int) (arr: 'a array) : 'a array =
    let k = max 0 (min count arr.Length)
    if k = arr.Length then arr else Array.sub arr 0 k

let private weightedChecksum (values: int array) : int =
    let rec go i acc =
        if i >= values.Length then acc
        else go (i + 1) (acc + (1 + (i &&& 1)) * values.[i])
    go 0 0

type Step<'a, 'b> =
    | Loop of 'a
    | Done of 'b

let private tailRecMEffect (f: 'a -> Step<'a, 'b>) (init: 'a) : 'b =
    let rec go st =
        match applyStep f st with
        | Done v -> v
        | Loop next -> go next
    go init

let private tailRecMResult (f: 'a -> Result<Step<'a, 'b>, 'e>) (init: 'a) : Result<'b, 'e> =
    let rec go st =
        match applyStep f st with
        | Error err -> Error err
        | Ok step ->
            match step with
            | Done v -> Ok v
            | Loop next -> go next
    go init

type RefCell<'a> = { mutable Value: 'a }

let private mapUnionWith (combine: 'v -> 'v -> 'v) (left: Map<'k, 'v>) (right: Map<'k, 'v>) : Map<'k, 'v> =
    Map.fold
        (fun acc k v ->
            match Map.tryFind k acc with
            | Some existing -> Map.add k (combine existing v) acc
            | None -> Map.add k v acc)
        left
        right

let private mapFromPairsWith (combine: 'v -> 'v -> 'v) (pairs: ('k * 'v) array) : Map<'k, 'v> =
    Array.fold
        (fun acc (k, v) ->
            match Map.tryFind k acc with
            | Some existing -> Map.add k (combine existing v) acc
            | None -> Map.add k v acc)
        Map.empty
        pairs

// ============================================================================
// 45. ExceptionsThrowCatchLoop100
// ============================================================================

type ExnStep = { Ei: int; EAcc: int }

let prepareExceptionsThrowCatchLoop100 (_n: int) : (int -> int) =
    mkAction (fun count ->
        let step (st: ExnStep) : Step<ExnStep, int> =
            if st.Ei > count then
                Done st.EAcc
            else
                let len =
                    try
                        failwith "boom"
                        0
                    with ex ->
                        ex.Message.Length
                Loop { Ei = st.Ei + 1; EAcc = st.EAcc + st.Ei + len }
        tailRecMEffect step { Ei = 1; EAcc = 0 })

// ============================================================================
// 46. IntFromStringLoop1000
// ============================================================================

let private mkIntSample (i: int) : string =
    match eucMod i 4 with
    | 0 -> string (i * 13 + 7)
    | 1 -> string (-(i * 7 + 3))
    | 2 -> "notanint" + string i
    | _ -> string (i * 5 + 11)

let private tryParseInt (s: string) : int option =
    match Int32.TryParse(s) with
    | true, v -> Some v
    | false, _ -> None

let prepareIntFromStringLoop1000 (n: int) : (int -> int) =
    let len = max 0 n
    let fixture = Array.init len mkIntSample
    mkAction (fun count ->
        let samples = takeArray count fixture
        Array.fold
            (fun acc s ->
                match tryParseInt s with
                | Some v -> acc + v
                | None -> acc - 1)
            0
            samples)

// ============================================================================
// 47. NumberMathChain10000
// ============================================================================

let prepareNumberMathChain10000 (_n: int) : (int -> int) =
    mkAction (fun count ->
        let rec loop i n acc =
            if i >= n then
                acc
            else
                let x = float i * 0.001 + 1.0
                let v = Math.Sqrt(Math.Abs(Math.Sin(x)) + Math.Abs(Math.Cos(x)) + 1.0)
                loop (i + 1) n (acc + v)
        int (Math.Floor(loop 0 count 0.0 * 100.0)))

// ============================================================================
// 48. RecordMergeShow1000
// ============================================================================

type LeftRec = { La: int; Lb: string; Lc: bool }
type RightRec = { Rd: int; Re: string; Rf: int }
type MergedRec = { Ma: int; Mb: string; Mc: bool; Md: int; Me: string; Mf: int }

let private mergeRecords (l: LeftRec) (r: RightRec) : MergedRec =
    { Ma = l.La; Mb = l.Lb; Mc = l.Lc; Md = r.Rd; Me = r.Re; Mf = r.Rf }

let private showMergedRec (m: MergedRec) : string =
    let boolStr = if m.Mc then "true" else "false"
    "{ a: " + string m.Ma + ", b: \"" + m.Mb + "\", c: " + boolStr + ", d: " + string m.Md + ", e: \"" + m.Me + "\", f: " + string m.Mf + " }"

let prepareRecordMergeShow1000 (_n: int) : (int -> int) =
    let l0 = { La = 1; Lb = "hello"; Lc = true }
    let r0 = { Rd = 42; Re = "world"; Rf = 7 }
    mkAction (fun count ->
        let rec loop i n acc =
            if i >= n then
                acc
            else
                let merged = mergeRecords { l0 with La = l0.La + i } { r0 with Rf = r0.Rf + i }
                loop (i + 1) n (acc + (showMergedRec merged).Length)
        loop 0 count 0)

// ============================================================================
// 49. MapOrderedOps1000
// ============================================================================

let private mkOrderedKey (i: int) : int = eucMod (i * 7919 + 104729) 100003

let prepareMapOrderedOps1000 (n: int) : (int -> int) =
    let len = max 0 n
    let pairsFix = Array.init len (fun i -> mkOrderedKey i, i + 1)
    let queriesFix =
        Array.init len (fun i ->
            if eucMod i 2 = 0 then mkOrderedKey i else mkOrderedKey (i + len))
    let deletesFix = Array.init (len / 4) (fun i -> mkOrderedKey (i * 4))
    mkAction (fun count ->
        let pairs = takeArray count pairsFix
        let queries = takeArray count queriesFix
        let deletes = takeArray (count / 4) deletesFix
        let m0 = Array.fold (fun m (k, v) -> Map.add k v m) Map.empty pairs
        let lookupSum =
            Array.fold
                (fun acc k ->
                    match Map.tryFind k m0 with
                    | Some v -> acc + v
                    | None -> acc)
                0
                queries
        let m1 = Array.fold (fun m k -> Map.remove k m) m0 deletes
        let remSum = Map.fold (fun acc _ v -> acc + v) 0 m1
        lookupSum + remSum + Map.count m1)

// ============================================================================
// 50. AstRewrite10000
// ============================================================================

type AstExpr =
    | ELit of int
    | EVar of int
    | ENeg of AstExpr
    | EAdd of AstExpr * AstExpr
    | EMul of AstExpr * AstExpr
    | EIf of AstExpr * AstExpr * AstExpr

let rec private buildAstExpr (n: int) (seed: int) : AstExpr =
    if n <= 1 then
        if eucMod seed 3 = 0 then EVar (eucMod seed 31)
        else ELit (eucMod seed 7)
    elif n = 2 then
        ENeg (buildAstExpr 1 (eucMod (seed + 1) 100003))
    else
        match eucMod seed 4 with
        | 0 ->
            let leftN = (n - 1) / 2
            let rightN = n - 1 - leftN
            EAdd (buildAstExpr leftN (eucMod (seed * 3 + 1) 100003), buildAstExpr rightN (eucMod (seed * 5 + 2) 100003))
        | 1 ->
            let leftN = (n - 1) / 2
            let rightN = n - 1 - leftN
            EMul (buildAstExpr leftN (eucMod (seed * 7 + 3) 100003), buildAstExpr rightN (eucMod (seed * 11 + 4) 100003))
        | 2 ->
            ENeg (buildAstExpr (n - 1) (eucMod (seed + 13) 100003))
        | _ ->
            let aN = (n - 1) / 3
            let bN = (n - 1 - aN) / 2
            let cN = n - 1 - aN - bN
            EIf (
                buildAstExpr aN (eucMod (seed + 1) 100003),
                buildAstExpr bN (eucMod (seed + 2) 100003),
                buildAstExpr cN (eucMod (seed + 3) 100003)
            )

let rec private rewriteAstExpr (expr: AstExpr) : AstExpr =
    match expr with
    | ELit x -> ELit x
    | EVar v -> EVar (v + 1)
    | ENeg e ->
        let e' = rewriteAstExpr e
        match e' with
        | ENeg inner -> inner
        | ELit a -> ELit (eucMod (10007 - a) 10007)
        | _ -> ENeg e'
    | EAdd (l, r) ->
        let l' = rewriteAstExpr l
        let r' = rewriteAstExpr r
        match l' with
        | ELit a ->
            match r' with
            | ELit b -> ELit (eucMod (a + b) 10007)
            | _ -> if a = 0 then r' else EAdd (l', r')
        | _ ->
            match r' with
            | ELit b -> if b = 0 then l' else EAdd (l', r')
            | _ -> EAdd (l', r')
    | EMul (l, r) ->
        let l' = rewriteAstExpr l
        let r' = rewriteAstExpr r
        match l' with
        | ELit a ->
            match r' with
            | ELit b -> ELit (eucMod (a * b) 10007)
            | _ ->
                if a = 0 then ELit 0
                elif a = 1 then r'
                else EMul (l', r')
        | _ ->
            match r' with
            | ELit b ->
                if b = 0 then ELit 0
                elif b = 1 then l'
                else EMul (l', r')
            | _ -> EMul (l', r')
    | EIf (c, t, f) ->
        let c' = rewriteAstExpr c
        match c' with
        | ELit a -> if a = 0 then rewriteAstExpr f else rewriteAstExpr t
        | _ -> EIf (c', rewriteAstExpr t, rewriteAstExpr f)

let rec private hashAstExpr (expr: AstExpr) : int =
    match expr with
    | ELit x -> eucMod (x * 3 + 1) 1000003
    | EVar v -> eucMod (v * 5 + 2) 1000003
    | ENeg e -> eucMod (hashAstExpr e * 7 + 3) 1000003
    | EAdd (l, r) -> eucMod (hashAstExpr l * 11 + hashAstExpr r * 13 + 5) 1000003
    | EMul (l, r) -> eucMod (hashAstExpr l * 17 + hashAstExpr r * 19 + 7) 1000003
    | EIf (c, t, f) -> eucMod (hashAstExpr c * 23 + hashAstExpr t * 29 + hashAstExpr f * 31 + 11) 1000003

let prepareAstRewrite10000 (n: int) : (int -> int) =
    let fixture = buildAstExpr n 17
    mkAction (fun _count -> hashAstExpr (rewriteAstExpr fixture))

// ============================================================================
// 51. EnumFromTo10000
// ============================================================================

let prepareEnumFromTo10000 (_n: int) : (int -> int) =
    mkAction (fun count ->
        let arr = if count >= 1 then [| 1 .. count |] else [||]
        weightedChecksum arr)

// ============================================================================
// 52. FunctionsCurried5Loop10000
// ============================================================================

let private calc5Curried : int -> int -> int -> int -> int -> int =
    fun a -> fun b -> fun c -> fun d -> fun e ->
        eucMod (a * 3 + b * 2 + c - d + e) 1000003

let private loopCurried5 (f: int -> int -> int -> int -> int -> int) (n: int) : int =
    let rec go i acc =
        if i >= n then
            acc
        else
            let f1 = applyStep f acc
            let f2 = applyStep f1 (i + 1)
            let f3 = applyStep f2 (eucMod i 17)
            let f4 = applyStep f3 (eucMod i 7)
            let next = applyStep f4 (eucMod i 13 + 1)
            go (i + 1) next
    go 0 1

let prepareFunctionsCurried5Loop10000 (_n: int) : (int -> int) =
    let fn0 = calc5Curried
    mkAction (fun count -> loopCurried5 fn0 count)

// ============================================================================
// 53. FunctionsUncurriedFn5Loop10000
// ============================================================================

let private loopUncurried5 (f: Func<int, int, int, int, int, int>) (n: int) : int =
    let rec go i acc =
        if i >= n then
            acc
        else
            let next = f.Invoke(acc, i + 1, eucMod i 17, eucMod i 7, eucMod i 13 + 1)
            go (i + 1) next
    go 0 1

let prepareFunctionsUncurriedFn5Loop10000 (_n: int) : (int -> int) =
    let fn0 =
        Func<int, int, int, int, int, int>(fun a b c d e ->
            eucMod (a * 3 + b * 2 + c - d + e) 1000003)
    mkAction (fun count -> loopUncurried5 fn0 count)

// ============================================================================
// 54. NumberFromStringLoop1000
// ============================================================================

let private mkNumSample (i: int) : string =
    match eucMod i 4 with
    | 0 -> string (eucMod i 97) + ".25"
    | 1 -> "-" + string (eucMod i 53 + 1) + ".5"
    | 2 -> string (eucMod i 9 + 1) + ".5e2"
    | _ -> "badnum" + string i

let private tryParseFloat (s: string) : float option =
    match Double.TryParse(s) with
    | true, v -> Some v
    | false, _ -> None

let prepareNumberFromStringLoop1000 (n: int) : (int -> int) =
    let len = max 0 n
    let fixture = Array.init len mkNumSample
    mkAction (fun count ->
        let samples = takeArray count fixture
        let total =
            Array.fold
                (fun acc s ->
                    match tryParseFloat s with
                    | Some v -> acc + v
                    | None -> acc - 1.0)
                0.0
                samples
        int (Math.Floor(total * 100.0)))

// ============================================================================
// 55. NumberShowLoop1000
// ============================================================================

let private mkNumVal (i: int) : float =
    match eucMod i 4 with
    | 0 -> float (eucMod i 97) + 0.25
    | 1 -> -(float (eucMod i 53 + 1) + 0.5)
    | 2 -> float (eucMod i 89 + 1)
    | _ -> float (eucMod i 41) + 0.75

let private showNumber (x: float) : string =
    let s = string x
    if s.Contains(".") || s.Contains("e") || s.Contains("E") then s
    else s + ".0"

let prepareNumberShowLoop1000 (n: int) : (int -> int) =
    let len = max 0 n
    let fixture = Array.init len mkNumVal
    mkAction (fun count ->
        let nums = takeArray count fixture
        Array.fold (fun acc x -> acc + (showNumber x).Length) 0 nums)

// ============================================================================
// 56. FoldableFindLast10000
// ============================================================================

let prepareFoldableFindLast10000 (n: int) : (int -> int) =
    let len = max 0 n
    let fixture = Array.init len (fun i -> i + 1)
    mkAction (fun count ->
        let values = takeArray count fixture
        let hitTarget = count - 1
        let missTarget = -1
        let a =
            match Array.tryFind (fun x -> x = hitTarget) values with
            | Some v -> v
            | None -> 0
        let b =
            match Array.tryFind (fun x -> x = missTarget) values with
            | Some v -> v
            | None -> -1
        a + b)

// ============================================================================
// 57. FoldableTraverseWithIndex10000
// ============================================================================

let private traverseWithIndexOption (f: int -> 'a -> 'b option) (xs: 'a array) : 'b array option =
    let n = xs.Length
    let out = ResizeArray<'b>(n)
    let rec go i =
        if i >= n then
            Some (out.ToArray())
        else
            match f i xs.[i] with
            | Some v ->
                out.Add(v)
                go (i + 1)
            | None -> None
    go 0

let prepareFoldableTraverseWithIndex10000 (n: int) : (int -> int) =
    let len = max 0 n
    let fixture = Array.init len (fun i -> i + 1)
    mkAction (fun count ->
        let values = takeArray count fixture
        let res =
            traverseWithIndexOption
                (fun i x -> if x > 0 then Some (x + eucMod i 7) else None)
                values
        match res with
        | Some ys -> weightedChecksum ys
        | None -> -1)

// ============================================================================
// 58. ArrayNub1000
// ============================================================================

let prepareArrayNub1000 (n: int) : (int -> int) =
    let len = max 0 n
    let fixture = Array.init len (fun i -> eucMod (i * 37 + 13) 251)
    mkAction (fun count ->
        let xs = takeArray count fixture
        weightedChecksum (Array.distinct xs))

// ============================================================================
// 59. StringSort100
// ============================================================================

let private mkSortWord (i: int) : string =
    "word_" + string (eucMod (i * 73 + 19) 97) + "_" + string i

let prepareStringSort100 (n: int) : (int -> int) =
    let len = max 0 n
    let fixture = Array.init len mkSortWord
    mkAction (fun count ->
        let words = takeArray count fixture
        let sorted = Array.sort words
        let rec go i acc =
            if i >= sorted.Length then
                acc
            else
                let s = sorted.[i]
                let firstCode = if s.Length > 5 then int s.[5] else 0
                let next = acc + (1 + eucMod i 3) * (s.Length * 17 + firstCode)
                go (i + 1) next
        go 0 0)

// ============================================================================
// 60. StringFromCodePointArray1k
// ============================================================================

let prepareStringFromCodePointArray1k (n: int) : (int -> int) =
    let sample = String.replicate (max 0 n) "a😀é" + "z"
    let fixture = sample.ToCharArray()
    mkAction (fun _count ->
        let rebuilt = System.String(fixture)
        let chars = rebuilt.ToCharArray()
        Array.fold (fun total c -> total + int c) 0 chars)

// ============================================================================
// 61. LazyChain100
// ============================================================================

let private lazyMap (f: 'a -> 'b) (l: Lazy<'a>) : Lazy<'b> =
    lazy (applyStep f (l.Force()))

let private lazyBind (l: Lazy<'a>) (f: 'a -> Lazy<'b>) : Lazy<'b> =
    lazy ((applyStep f (l.Force())).Force())

let private lazyApply (lf: Lazy<'a -> 'b>) (lx: Lazy<'a>) : Lazy<'b> =
    lazy (applyStep (lf.Force()) (lx.Force()))

let rec private buildLazyChain (k: int) (l: Lazy<int>) : Lazy<int> =
    if k <= 0 then
        l
    else
        let mapped = lazyMap (fun x -> eucMod (x + k) 1000003) l
        let bound = lazyBind mapped (fun x -> lazy (eucMod (x * 2 + 1) 1000003))
        let fnLazy = lazyMap (fun a -> fun b -> eucMod (a + b) 1000003) bound
        let applied = lazyApply fnLazy (lazy k)
        buildLazyChain (k - 1) applied

let prepareLazyChain100 (_n: int) : (int -> int) =
    mkAction (fun count ->
        let rec runRounds r acc =
            if r <= 0 then
                acc
            else
                let baseLazy = lazy r
                let v = (buildLazyChain count baseLazy).Force()
                runRounds (r - 1) (acc + v)
        runRounds 10 0)

// ============================================================================
// 62. TransformersStateExceptEval1000
// ============================================================================

type VmState = { R0: int; R1: int; Acc: int }
type StateExcept<'s, 'e, 'a> = StateExcept of ('s -> Result<'a * 's, 'e>)

let private sePure (a: 'a) : StateExcept<'s, 'e, 'a> =
    StateExcept (fun s -> Ok (a, s))

let private seBind (StateExcept m) (f: 'a -> StateExcept<'s, 'e, 'b>) : StateExcept<'s, 'e, 'b> =
    StateExcept (fun s ->
        match applyStep m s with
        | Error err -> Error err
        | Ok (a, s1) ->
            let (StateExcept next) = applyStep f a
            applyStep next s1)

let private seGet<'s, 'e> () : StateExcept<'s, 'e, 's> =
    StateExcept (fun s -> Ok (s, s))

let private sePut (s: 's) : StateExcept<'s, 'e, unit> =
    StateExcept (fun _ -> Ok ((), s))

let private seModify (f: 's -> 's) : StateExcept<'s, 'e, unit> =
    StateExcept (fun s -> Ok ((), applyStep f s))

let private seThrow (e: 'e) : StateExcept<'s, 'e, 'a> =
    StateExcept (fun _ -> Error e)

let private seCatch (StateExcept m) (handler: 'e -> StateExcept<'s, 'e, 'a>) : StateExcept<'s, 'e, 'a> =
    StateExcept (fun s ->
        match applyStep m s with
        | Ok res -> Ok res
        | Error err ->
            let (StateExcept next) = applyStep handler err
            applyStep next s)

let private seEval (StateExcept m) (init: 's) : Result<'a, 'e> =
    match applyStep m init with
    | Ok (a, _) -> Ok a
    | Error err -> Error err

let private stepVm (op: int) : StateExcept<VmState, string, unit> =
    seBind (seGet ()) (fun st ->
        let kind = eucMod op 5
        if kind = 0 then
            sePut { st with R0 = eucMod (st.R0 + op * 3 + 7) 1000003; Acc = eucMod (st.Acc + st.R0) 1000003 }
        elif kind = 1 then
            seModify (fun s -> { s with R1 = eucMod (s.R1 + s.R0 + 11) 1000003; Acc = eucMod (s.Acc + s.R1) 1000003 })
        elif kind = 2 then
            seModify (fun s -> { s with R0 = eucMod (s.R0 * 3 + s.R1 + 1) 1000003 })
        elif kind = 3 then
            seCatch
                (if eucMod op 15 = 3 then
                    seThrow "trap"
                 else
                    seModify (fun s -> { s with Acc = eucMod (s.Acc + op) 1000003 }))
                (fun _ -> seModify (fun s -> { s with Acc = eucMod (s.Acc + 17) 1000003 }))
        else
            seModify (fun s -> { R0 = s.R1; R1 = s.R0; Acc = eucMod (s.Acc + s.R0 + s.R1) 1000003 }))

let rec private runVmProgram (i: int) (n: int) (ops: int array) : StateExcept<VmState, string, int> =
    if i >= n then
        seBind (seGet ()) (fun st -> sePure (eucMod (st.Acc + st.R0 * 7 + st.R1 * 13) 1000003))
    elif i < ops.Length then
        seBind (stepVm ops.[i]) (fun _ -> runVmProgram (i + 1) n ops)
    else
        seBind (seGet ()) (fun st -> sePure st.Acc)

let prepareTransformersStateExceptEval1000 (n: int) : (int -> int) =
    let len = max 0 n
    let opsFix = Array.init len (fun i -> eucMod (i * 37 + 13) 997)
    mkAction (fun count ->
        let ops = takeArray count opsFix
        let init = { R0 = 42; R1 = 43; Acc = 0 }
        match seEval (runVmProgram 0 ops.Length ops) init with
        | Ok v -> v
        | Error _ -> -1)

// ============================================================================
// 63. TransformersReaderStateEffect1000
// ============================================================================

type ReaderEnv = { Mul: int; Bias: int; Mask: int; EffRef: RefCell<int> }
type ReaderState<'r, 's, 'a> = ReaderState of ('r -> 's -> 'a * 's)

let private rsPure (a: 'a) : ReaderState<'r, 's, 'a> =
    ReaderState (fun _ s -> (a, s))

let private rsBind (ReaderState m) (f: 'a -> ReaderState<'r, 's, 'b>) : ReaderState<'r, 's, 'b> =
    ReaderState (fun r s ->
        let (a, s1) = m r s
        let (ReaderState next) = applyStep f a
        next r s1)

let private rsAsk<'r, 's> () : ReaderState<'r, 's, 'r> =
    ReaderState (fun r s -> (r, s))

let private rsGets (f: 's -> 'a) : ReaderState<'r, 's, 'a> =
    ReaderState (fun _ s -> (applyStep f s, s))

let private rsModify (f: 's -> 's) : ReaderState<'r, 's, unit> =
    ReaderState (fun _ s -> ((), applyStep f s))

let private rsLiftEffect (eff: unit -> 'a) : ReaderState<'r, 's, 'a> =
    ReaderState (fun _ s -> (eff (), s))

let private rsExec (ReaderState m) (env: 'r) (init: 's) : 's =
    let (_, finalState) = m env init
    finalState

let rec private rseLoop (i: int) (n: int) : ReaderState<ReaderEnv, int, unit> =
    if i >= n then
        rsPure ()
    else
        rsBind (rsAsk ()) (fun env ->
            rsBind
                (rsGets (fun s ->
                    int (int64 s * int64 env.Mul + int64 env.Bias + int64 i) &&& env.Mask))
                (fun cur ->
                    rsBind (rsModify (fun _ -> cur)) (fun _ ->
                        let maybeRef =
                            if eucMod i 4 = 0 then
                                rsLiftEffect (fun () ->
                                    env.EffRef.Value <- (env.EffRef.Value + cur) &&& env.Mask)
                            else
                                rsPure ()
                        rsBind maybeRef (fun _ -> rseLoop (i + 1) n))))

let prepareTransformersReaderStateEffect1000 (_n: int) : (int -> int) =
    mkAction (fun count ->
        let cell = { Value = 7 }
        let env = { Mul = 1103515245; Bias = 12345; Mask = 1048575; EffRef = cell }
        let finalState = rsExec (rseLoop 0 count) env 1
        (finalState + cell.Value) &&& 1048575)

// ============================================================================
// 64. TransformersWriterTell1000
// ============================================================================

type WriterBTree =
    | WLeaf of int
    | WBranch of int * WriterBTree * WriterBTree

type WriterEndo<'a, 'b> = WriterEndo of 'a * ('b -> 'b)

let private wtTell (f: 'b -> 'b) : WriterEndo<unit, 'b> =
    WriterEndo ((), f)

let private wtBind (WriterEndo (a, w1)) (k: 'a -> WriterEndo<'c, 'b>) : WriterEndo<'c, 'b> =
    let (WriterEndo (c, w2)) = applyStep k a
    WriterEndo (c, fun tail -> applyStep w1 (applyStep w2 tail))

let rec private buildWriterTree (d: int) (seed: int) : WriterBTree =
    if d <= 0 then
        WLeaf (eucMod (seed * 17 + 3) 997)
    else
        WBranch (
            eucMod (seed * 31 + d) 997,
            buildWriterTree (d - 1) (seed * 2 + 1),
            buildWriterTree (d - 1) (seed * 2 + 2)
        )

let rec private collectWriterTree (tree: WriterBTree) : WriterEndo<unit, int list> =
    match tree with
    | WLeaf v -> wtTell (fun xs -> v :: xs)
    | WBranch (v, l, r) ->
        wtBind (wtTell (fun xs -> v :: xs)) (fun _ ->
            wtBind (collectWriterTree l) (fun _ -> collectWriterTree r))

let prepareTransformersWriterTell1000 (n: int) : (int -> int) =
    let tree0 = buildWriterTree n 5
    mkAction (fun _count ->
        let (WriterEndo ((), f)) = collectWriterTree tree0
        let xs = applyStep f []
        List.fold (fun acc x -> eucMod (acc * 31 + x) 1000003) 0 xs)

// ============================================================================
// 65. EitherTraverse1000
// ============================================================================

let private traverseArrayResult (f: 'a -> Result<'b, 'e>) (xs: 'a array) : Result<'b array, 'e> =
    let n = xs.Length
    let out = ResizeArray<'b>(n)
    let rec go i =
        if i >= n then
            Ok (out.ToArray())
        else
            match applyStep f xs.[i] with
            | Ok v ->
                out.Add(v)
                go (i + 1)
            | Error err -> Error err
    go 0

let private validateEither (limit: int) (x: int) : Result<int, string> =
    if x > limit then Error "overflow"
    else Ok (x * 3 + 1)

let prepareEitherTraverse1000 (n: int) : (int -> int) =
    let len = max 0 n
    let xs0 = Array.init len (fun i -> i + 1)
    mkAction (fun count ->
        let arr = takeArray count xs0
        let r1 =
            match traverseArrayResult (validateEither 2000) arr with
            | Ok ys -> Array.fold (fun a b -> eucMod (a + b) 1000003) 0 ys
            | Error _ -> -1
        let r2 =
            match traverseArrayResult (validateEither 950) arr with
            | Ok ys -> ys.Length
            | Error _ -> 77
        r1 + r2)

// ============================================================================
// 66. TailRecMEither10000
// ============================================================================

type MachineState = { Mi: int; Ma: int; Mb: int }

let prepareTailRecMEither10000 (_n: int) : (int -> int) =
    mkAction (fun count ->
        let go (st: MachineState) : Result<Step<MachineState, int>, string> =
            if st.Mi >= count then
                Ok (Done (eucMod (st.Ma * 7 + st.Mb * 13) 1000003))
            elif st.Ma < 0 then
                Error "neg"
            else
                let nextA = eucMod (st.Ma + st.Mb + st.Mi) 1000003
                let nextB = eucMod (st.Mb * 3 + st.Ma + 1) 1000003
                Ok (Loop { Mi = st.Mi + 1; Ma = nextA; Mb = nextB })
        match tailRecMResult go { Mi = 0; Ma = 1; Mb = 2 } with
        | Ok v -> v
        | Error _ -> -1)

// ============================================================================
// 67. TailRecMEffect10000
// ============================================================================

let prepareTailRecMEffect10000 (_n: int) : (int -> int) =
    mkAction (fun count ->
        let cell = { Value = 1 }
        tailRecMEffect
            (fun i ->
                if i >= count then
                    Done cell.Value
                else
                    cell.Value <- eucMod (cell.Value * 3 + i + 7) 1000003
                    Loop (i + 1))
            0)

// ============================================================================
// 68. MapStringKeys1000
// ============================================================================

let prepareMapStringKeys1000 (n: int) : (int -> int) =
    let len = max 0 n
    let half = len / 2
    let pairsA = Array.init half (fun i -> "key_" + string (eucMod (i * 37) 500), i + 1)
    let pairsB = Array.init half (fun i -> "key_" + string (250 + eucMod (i * 41) 500), i * 2 + 3)
    let queries = Array.init len (fun i -> "key_" + string (eucMod (i * 53) 800))
    mkAction (fun count ->
        let cHalf = count / 2
        let pa = takeArray cHalf pairsA
        let pb = takeArray cHalf pairsB
        let qs = takeArray count queries
        let ma = mapFromPairsWith (+) pa
        let mb = mapFromPairsWith (+) pb
        let merged = mapUnionWith (+) ma mb
        let filtered = Map.filter (fun (k: string) v -> k.Length >= 5 && eucMod v 2 = 1) merged
        let hitSum =
            Array.fold
                (fun acc k ->
                    match Map.tryFind k filtered with
                    | Some v -> acc + v
                    | None -> acc)
                0
                qs
        let foldSum =
            Map.fold (fun acc (k: string) v -> eucMod (acc + k.Length + v) 1000003) 0 filtered
        eucMod (hitSum + foldSum) 1000003)

// ============================================================================
// 69. MapCompositeKey1000
// ============================================================================

let prepareMapCompositeKey1000 (n: int) : (int -> int) =
    let len = max 0 n
    let keysFix =
        Array.init len (fun i -> eucMod (i * 19) 97, "tag_" + string (eucMod i 29))
    mkAction (fun count ->
        let ks = takeArray count keysFix
        let m1 =
            Array.fold
                (fun m k ->
                    Map.change
                        k
                        (fun cur ->
                            match cur with
                            | Some v -> Some (v + 1)
                            | None -> Some 1)
                        m)
                Map.empty
                ks
        let first200 = takeArray 200 ks
        let m2 =
            Array.fold
                (fun m k ->
                    let cur =
                        match Map.tryFind k m with
                        | Some v -> v
                        | None -> 0
                    if eucMod cur 3 = 0 then Map.remove k m else m)
                m1
                first200
        let hitSum =
            Array.fold
                (fun acc k ->
                    match Map.tryFind k m2 with
                    | Some v -> acc + v
                    | None -> acc)
                0
                ks
        let foldSum =
            Map.fold (fun acc (a, _) v -> eucMod (acc + a * 7 + v) 1000003) 0 m2
        eucMod (hitSum + foldSum) 1000003)

// ============================================================================
// 70. SetOps1000
// ============================================================================

let prepareSetOps1000 (n: int) : (int -> int) =
    let len = max 0 n
    let arrA = Array.init len (fun i -> eucMod (i * 37 + 11) 1500)
    let arrB = Array.init len (fun i -> 500 + eucMod (i * 43 + 7) 1500)
    let queries = Array.init len (fun i -> eucMod (i * 29) 2200)
    mkAction (fun count ->
        let aSlice = takeArray count arrA
        let bSlice = takeArray count arrB
        let qSlice = takeArray count queries
        let sa = Set.ofArray aSlice
        let sb = Set.ofArray bSlice
        let su = Set.union sa sb
        let si = Set.intersect sa sb
        let sd = Set.difference sa sb
        let hits = Array.fold (fun acc x -> if Set.contains x su then acc + 1 else acc) 0 qSlice
        let sSum =
            Set.fold (fun acc x -> eucMod (acc + x) 1000003) 0 si
            + Set.fold (fun acc x -> eucMod (acc + x) 1000003) 0 sd
        eucMod (hits * 13 + sSum + Set.count su) 1000003)

// ============================================================================
// 71. ParserCombinatorExpr100
// ============================================================================

type Parser<'a> = Parser of (string -> int -> Result<int * 'a, int>)

let private runParser (Parser p) (s: string) : Result<'a, int> =
    match p s 0 with
    | Ok (_, a) -> Ok a
    | Error pos -> Error pos

let private pPure (a: 'a) : Parser<'a> =
    Parser (fun _ i -> Ok (i, a))

let private pMap (f: 'a -> 'b) (Parser p) : Parser<'b> =
    Parser (fun s i ->
        match p s i with
        | Ok (j, a) -> Ok (j, applyStep f a)
        | Error pos -> Error pos)

let private pBind (Parser pa) (f: 'a -> Parser<'b>) : Parser<'b> =
    Parser (fun s i ->
        match pa s i with
        | Error pos -> Error pos
        | Ok (j, a) ->
            let (Parser pb) = applyStep f a
            pb s j)

let private pAlt (Parser p1) (Parser p2) : Parser<'a> =
    Parser (fun s i ->
        match p1 s i with
        | Ok r -> Ok r
        | Error _ -> p2 s i)

let private pThenRight (pa: Parser<'a>) (pb: Parser<'b>) : Parser<'b> =
    pBind pa (fun _ -> pb)

let private pThenLeft (pa: Parser<'a>) (pb: Parser<'b>) : Parser<'a> =
    pBind pa (fun a -> pMap (fun _ -> a) pb)

let private charP (target: char) : Parser<char> =
    Parser (fun s i ->
        if i < s.Length then
            let c = s.[i]
            if c = target then Ok (i + 1, c) else Error i
        else
            Error i)

let private digitP : Parser<int> =
    Parser (fun s i ->
        if i < s.Length then
            let code = int s.[i]
            if code >= 48 && code <= 57 then Ok (i + 1, code - 48)
            else Error i
        else
            Error i)

let private natP : Parser<int> =
    let rec go acc =
        pAlt (pBind digitP (fun d -> go (acc * 10 + d))) (pPure acc)
    pBind digitP go

type ParseExpr =
    | PLit of int
    | PAdd of ParseExpr * ParseExpr
    | PSub of ParseExpr * ParseExpr
    | PMul of ParseExpr * ParseExpr

let rec private evalParseExpr (expr: ParseExpr) : int =
    match expr with
    | PLit v -> v
    | PAdd (l, r) -> evalParseExpr l + evalParseExpr r
    | PSub (l, r) -> evalParseExpr l - evalParseExpr r
    | PMul (l, r) -> evalParseExpr l * evalParseExpr r

let rec private exprP () : Parser<ParseExpr> =
    let rec rest lhs =
        pAlt
            (pAlt
                (pBind (pThenRight (charP '+') (termP ())) (fun rhs -> rest (PAdd (lhs, rhs))))
                (pBind (pThenRight (charP '-') (termP ())) (fun rhs -> rest (PSub (lhs, rhs)))))
            (pPure lhs)
    pBind (termP ()) rest

and private termP () : Parser<ParseExpr> =
    let rec rest lhs =
        pAlt
            (pBind (pThenRight (charP '*') (atomP ())) (fun rhs -> rest (PMul (lhs, rhs))))
            (pPure lhs)
    pBind (atomP ()) rest

and private atomP () : Parser<ParseExpr> =
    let paren =
        pThenRight
            (charP '(')
            (pThenLeft
                (Parser (fun s i ->
                    let (Parser p) = exprP ()
                    p s i))
                (charP ')'))
    pAlt paren (pMap PLit natP)

let prepareParserCombinatorExpr100 (n: int) : (int -> int) =
    let len = max 0 n
    let exprs =
        Array.init len (fun i ->
            let a = eucMod (i * 7 + 3) 40 + 1
            let b = eucMod (i * 11 + 5) 30 + 1
            let c = eucMod (i * 13 + 2) 15 + 1
            let d = eucMod (i * 5 + 1) 12 + 1
            "(" + string a + "+" + string b + ")*" + string c + "-(" + string d + "*" + string (c + 1) + "+" + string a + ")+(" + string b + "+" + string d + ")*3")
    mkAction (fun count ->
        let es = takeArray count exprs
        Array.fold
            (fun acc s ->
                match runParser (exprP ()) s with
                | Ok ast -> eucMod (acc + evalParseExpr ast + 1000003) 1000003
                | Error _ -> acc - 1)
            0
            es)

// ============================================================================
// 72. GraphBfsTopo500
// ============================================================================

type FpQueue<'a> = { Front: 'a list; Back: 'a list }
type BfsStepState = { Vis: Set<int>; Q: FpQueue<int * int> }

let private emptyQ<'a> : FpQueue<'a> = { Front = []; Back = [] }

let private pushQ (x: 'a) (q: FpQueue<'a>) : FpQueue<'a> =
    { q with Back = x :: q.Back }

let private popQ (q: FpQueue<'a>) : ('a * FpQueue<'a>) option =
    match q.Front with
    | x :: xs -> Some (x, { q with Front = xs })
    | [] ->
        match List.rev q.Back with
        | x :: xs -> Some (x, { Front = xs; Back = [] })
        | [] -> None

let private bfsGraph (adj: Map<int, int array>) (start: int) : int =
    let rec go visited q acc =
        match popQ q with
        | None -> acc
        | Some ((node, depth), q1) ->
            let nbrs =
                match Map.tryFind node adj with
                | Some ns -> ns
                | None -> [||]
            let step (state: BfsStepState) next =
                if Set.contains next state.Vis then
                    state
                else
                    { Vis = Set.add next state.Vis; Q = pushQ (next, depth + 1) state.Q }
            let res = Array.fold step { Vis = visited; Q = q1 } nbrs
            go res.Vis res.Q (eucMod (acc + node * 17 + depth * 31) 1000003)
    go (Set.singleton start) (pushQ (start, 0) emptyQ) 0

let prepareGraphBfsTopo500 (n: int) : (int -> int) =
    let size = max 1 n
    let entries =
        Array.init size (fun u ->
            let e1 = eucMod (u * 3 + 1) size
            let e2 = eucMod (u * 7 + 5) size
            let e3 = eucMod (u + 13) size
            u, [| e1; e2; e3 |])
    let graph = Array.fold (fun m (k, v) -> Map.add k v m) Map.empty entries
    mkAction (fun _count -> bfsGraph graph 0)

// ============================================================================
// 73. ListPipeline10000
// ============================================================================

let private buildIntList (n: int) : int list =
    let rec go k acc =
        if k <= 0 then acc else go (k - 1) (k :: acc)
    go n []

let prepareListPipeline10000 (_n: int) : (int -> int) =
    mkAction (fun count ->
        let xs = buildIntList count
        let evens = List.filter (fun x -> eucMod x 2 = 0) xs
        let mapped = List.map (fun x -> eucMod (x * 3 + 1) 1000003) evens
        let rev = List.rev mapped
        let zipped = List.map2 (fun a b -> eucMod (a + b) 1000003) mapped rev
        List.fold (fun acc x -> eucMod (acc + x) 1000003) 0 zipped)

// ============================================================================
// 74. ListSortGroupBy2000
// ============================================================================

let private buildRandomList (n: int) : int list =
    let rec go k acc =
        if k <= 0 then acc
        else go (k - 1) (eucMod (k * 73 + 19) 199 :: acc)
    go n []

let private groupConsecutive (xs: int list) : int list list =
    let rec takeSame target remaining grpAcc =
        match remaining with
        | h :: t when h = target -> takeSame target t (h :: grpAcc)
        | _ -> (grpAcc, remaining)
    let rec go remaining groupsAcc =
        match remaining with
        | [] -> List.rev groupsAcc
        | h :: t ->
            let (grp, rest) = takeSame h t [ h ]
            go rest (grp :: groupsAcc)
    go xs []

let prepareListSortGroupBy2000 (n: int) : (int -> int) =
    let len = max 0 n
    let xs0 = buildRandomList len
    mkAction (fun count ->
        let xs = if count >= len then xs0 else List.truncate (max 0 count) xs0
        let sorted = List.sort xs
        let groups = groupConsecutive sorted
        List.fold
            (fun acc g ->
                match g with
                | h :: _ -> eucMod (acc * 31 + h * List.length g) 1000003
                | [] -> acc)
            0
            groups)

// ============================================================================
// 75. ArraySortWithRecords2000
// ============================================================================

type SortRecord = { SId: int; SScore: int; STag: string }

let prepareArraySortWithRecords2000 (n: int) : (int -> int) =
    let len = max 0 n
    let items0 =
        Array.init len (fun i ->
            { SId = i; SScore = eucMod (i * 97 + 31) 503; STag = "item_" + string (eucMod i 17) })
    mkAction (fun count ->
        let xs = takeArray count items0
        let sorted = Array.sortBy (fun r -> r.SScore) xs
        let rec go i acc =
            if i >= sorted.Length then
                acc
            else
                let r = sorted.[i]
                go (i + 1) (eucMod (acc + (i + 1) * (r.SScore + 1) + r.SId) 1000003)
        go 0 0)

// ============================================================================
// 76. ArrayPartitionSpan5000
// ============================================================================

let private arraySpan (pred: 'a -> bool) (xs: 'a array) : 'a array * 'a array =
    let rec findSplit i =
        if i >= xs.Length then xs.Length
        elif pred xs.[i] then findSplit (i + 1)
        else i
    let idx = findSplit 0
    let init = if idx = 0 then [||] else Array.sub xs 0 idx
    let rest = if idx >= xs.Length then [||] else Array.sub xs idx (xs.Length - idx)
    (init, rest)

let prepareArrayPartitionSpan5000 (n: int) : (int -> int) =
    let len = max 0 n
    let xs0 = Array.init len (fun i -> eucMod (i * 41 + 7) 5000)
    mkAction (fun count ->
        let arr = takeArray count xs0
        let yes, no = Array.partition (fun x -> eucMod x 3 = 0) arr
        let indexed = Array.mapi (fun i x -> eucMod (x + i * 2) 1000003) yes
        let spInit, spRest = arraySpan (fun x -> x < 4500) no
        let rev = Array.rev spInit
        let s1 = Array.fold (fun a b -> eucMod (a + b) 1000003) 0 indexed
        let s2 = Array.fold (fun a b -> eucMod (a + b) 1000003) 0 rev
        eucMod (s1 + s2 + spRest.Length) 1000003)

// ============================================================================
// 77. ArraySTSpliceSort5000
// ============================================================================

let private stSplice (st: ResizeArray<int>) (start: int) (del: int) (ins: int array) : unit =
    let n = st.Count
    let s =
        if start < 0 then max 0 (start + n)
        else min start n
    let d =
        if del <= 0 then 0
        else min del (n - s)
    if d > 0 && s < n then
        st.RemoveRange(s, d)
    if s >= st.Count then
        for v in ins do
            st.Add(v)
    else
        st.InsertRange(s, ins)

let prepareArraySTSpliceSort5000 (n: int) : (int -> int) =
    let len = max 0 n
    let xs0 = Array.init len (fun i -> eucMod (i * 79 + 17) 5000)
    mkAction (fun count ->
        let arr = takeArray count xs0
        let st = ResizeArray<int>(arr.Length + 64)
        for v in arr do
            st.Add(v)
        for i = 0 to 49 do
            let idx = i * 50
            stSplice st idx 2 [| idx + 1; idx + 2; idx + 3 |]
        stSplice st -5 2 [| 999; 998 |]
        stSplice st 999999 5 [| 777 |]
        for i = 0 to 499 do
            let pos = i * 7
            if pos < st.Count then
                st.[pos] <- eucMod (i * 53 + 11) 1000
        st.Add(42)
        let frozen = st.ToArray()
        Array.sortInPlace frozen
        Array.fold (fun acc x -> eucMod (acc * 3 + x) 1000003) 0 frozen)

// ============================================================================
// 78. TypeclassGeneric2000
// ============================================================================

type GVal =
    | GNull
    | GBool of bool
    | GInt of int
    | GStr of string
    | GPair of int * string
    | GNode of int * string * int

let private showGVal (x: GVal) : string =
    match x with
    | GNull -> "GNull"
    | GBool b -> if b then "(GBool true)" else "(GBool false)"
    | GInt a -> "(GInt " + string a + ")"
    | GStr s -> "(GStr \"" + s + "\")"
    | GPair (a, s) -> "(GPair " + string a + " \"" + s + "\")"
    | GNode (a, s, c) -> "(GNode " + string a + " \"" + s + "\" " + string c + ")"

let private mkGVal (i: int) : GVal =
    match eucMod i 6 with
    | 0 -> GNull
    | 1 -> GBool (eucMod i 2 = 0)
    | 2 -> GInt (i * 7)
    | 3 -> GStr ("str_" + string (eucMod i 31))
    | 4 -> GPair (i, "p_" + string (eucMod i 19))
    | _ -> GNode (i, "n_" + string (eucMod i 23), i * 3)

let prepareTypeclassGeneric2000 (n: int) : (int -> int) =
    let len = max 0 n
    let xs0 = Array.init len mkGVal
    mkAction (fun count ->
        let arr = takeArray count xs0
        let k = arr.Length
        let rec loop i acc =
            if i + 1 >= k then
                acc
            else
                let a = arr.[i]
                let b = arr.[i + 1]
                let eqBit = if a = b then 1 else 0
                let cmp = compare a b
                let cmpBit = if cmp < 0 then 2 elif cmp = 0 then 3 else 5
                let showLen = if eucMod i 4 = 0 then (showGVal a).Length else 0
                loop (i + 1) (eucMod (acc + eqBit + cmpBit + showLen) 1000003)
        loop 0 0)

// ============================================================================
// 79. TypeclassPolyDispatch10000
// ============================================================================

type WrapInt = WrapInt of int
type PairSum = { Px: int; Py: int }

type OrdSemiring<'a> =
    { Compare: 'a -> 'a -> int
      Zero: 'a
      One: 'a
      Add: 'a -> 'a -> 'a
      Mul: 'a -> 'a -> 'a }

let private intOrdSemiring : OrdSemiring<int> =
    { Compare = compare
      Zero = 0
      One = 1
      Add = fun a b -> a + b
      Mul = fun a b -> a * b }

let private floatOrdSemiring : OrdSemiring<float> =
    { Compare = compare
      Zero = 0.0
      One = 1.0
      Add = fun a b -> a + b
      Mul = fun a b -> a * b }

let private wrapIntOrdSemiring : OrdSemiring<WrapInt> =
    { Compare = fun (WrapInt a) (WrapInt b) -> compare a b
      Zero = WrapInt 0
      One = WrapInt 1
      Add = fun (WrapInt a) (WrapInt b) -> WrapInt (a + b)
      Mul = fun (WrapInt a) (WrapInt b) -> WrapInt (a * b) }

let private pairSumOrdSemiring : OrdSemiring<PairSum> =
    { Compare =
        fun a b ->
            let cx = compare a.Px b.Px
            if cx <> 0 then cx else compare a.Py b.Py
      Zero = { Px = 0; Py = 0 }
      One = { Px = 1; Py = 1 }
      Add = fun a b -> { Px = eucMod (a.Px + b.Px) 1000003; Py = eucMod (a.Py + b.Py) 1000003 }
      Mul = fun a b -> { Px = eucMod (a.Px * b.Px) 1000003; Py = eucMod (a.Py * b.Py) 1000003 } }

let private polyStep (dict: OrdSemiring<'a>) (toInt: 'a -> int) (threshold: 'a) (xs: 'a array) : int =
    let res =
        Array.fold
            (fun acc x ->
                if dict.Compare x threshold >= 0 then
                    dict.Add acc x
                else
                    dict.Add (dict.Mul acc dict.One) x)
            dict.Zero
            xs
    eucMod (applyStep toInt res) 1000003

let prepareTypeclassPolyDispatch10000 (n: int) : (int -> int) =
    let len = max 0 n
    let ints0 = Array.init len (fun i -> eucMod (i * 13 + 5) 97)
    let nums0 =
        Array.init len (fun i ->
            (if eucMod i 2 = 0 then 1.5 else 0.5)
            + (if eucMod i 5 = 0 then 2.0 else 0.25))
    let wraps0 = Array.map WrapInt ints0
    let pairs0 = Array.init len (fun i -> { Px = eucMod i 53; Py = eucMod (i * 7) 41 })
    mkAction (fun count ->
        let ia = takeArray count ints0
        let na = takeArray count nums0
        let wa = takeArray count wraps0
        let pa = takeArray count pairs0
        let s1 = polyStep intOrdSemiring id 40 ia
        let s2 = polyStep floatOrdSemiring (fun x -> int (Math.Floor(x))) 1.0 na
        let s3 = polyStep wrapIntOrdSemiring (fun (WrapInt v) -> v) (WrapInt 40) wa
        let s4 = polyStep pairSumOrdSemiring (fun r -> r.Px + r.Py) { Px = 20; Py = 10 } pa
        eucMod (s1 + s2 + s3 + s4) 1000003)

// ============================================================================
// 80. RecordBuilderRowOps1000
// ============================================================================

type BaseRowRec = { Ba: int; Bb: string; Bc: int; Bd: bool }
type BuiltRowRec = { Ra: int; Rb: string; RCount: int; RExtra: int; RTag: string }

type RowField =
    | RFInt of int
    | RFStr of string
    | RFBool of bool

type RowBuilder = RowBuilder of (Map<string, RowField> -> Map<string, RowField>)

let private rbInsert (k: string) (v: RowField) : RowBuilder =
    RowBuilder (fun m -> Map.add k v m)

let private rbModify (k: string) (f: RowField -> RowField) : RowBuilder =
    RowBuilder (fun m ->
        match Map.tryFind k m with
        | Some cur -> Map.add k (applyStep f cur) m
        | None -> m)

let private rbRename (oldKey: string) (newKey: string) : RowBuilder =
    RowBuilder (fun m ->
        match Map.tryFind oldKey m with
        | Some v -> Map.add newKey v (Map.remove oldKey m)
        | None -> m)

let private rbDelete (k: string) : RowBuilder =
    RowBuilder (fun m -> Map.remove k m)

let private rbMerge (extra: (string * RowField) list) : RowBuilder =
    RowBuilder (fun m -> List.fold (fun acc (k, v) -> Map.add k v acc) m extra)

let private rbCompose (RowBuilder f) (RowBuilder g) : RowBuilder =
    RowBuilder (fun m -> applyStep f (applyStep g m))

let private rbBuild (RowBuilder f) (baseRec: BaseRowRec) : Map<string, RowField> =
    let m0 =
        Map.empty
        |> Map.add "a" (RFInt baseRec.Ba)
        |> Map.add "b" (RFStr baseRec.Bb)
        |> Map.add "c" (RFInt baseRec.Bc)
        |> Map.add "d" (RFBool baseRec.Bd)
    applyStep f m0

let private rfInt (m: Map<string, RowField>) (k: string) : int =
    match Map.tryFind k m with
    | Some (RFInt v) -> v
    | _ -> 0

let private rfStr (m: Map<string, RowField>) (k: string) : string =
    match Map.tryFind k m with
    | Some (RFStr s) -> s
    | _ -> ""

let prepareRecordBuilderRowOps1000 (_n: int) : (int -> int) =
    let base0 = { Ba = 10; Bb = "alpha"; Bc = 99; Bd = true }
    mkAction (fun count ->
        let rec loop i n acc =
            if i >= n then
                acc
            else
                let builder =
                    rbCompose
                        (rbInsert "extra" (RFInt (i * 3 + 1)))
                        (rbCompose
                            (rbModify "a" (fun f ->
                                match f with
                                | RFInt x -> RFInt (x + i)
                                | other -> other))
                            (rbCompose
                                (rbRename "c" "count")
                                (rbCompose
                                    (rbDelete "d")
                                    (rbMerge [ "tag", RFStr "v1" ]))))
                let builtMap = rbBuild builder base0
                let built =
                    { Ra = rfInt builtMap "a"
                      Rb = rfStr builtMap "b"
                      RCount = rfInt builtMap "count"
                      RExtra = rfInt builtMap "extra"
                      RTag = rfStr builtMap "tag" }
                let expected =
                    { Ra = base0.Ba + i
                      Rb = base0.Bb
                      RCount = base0.Bc
                      RExtra = i * 3 + 1
                      RTag = "v1" }
                let eqScore = if built = expected then 1 else 0
                loop (i + 1) n (eucMod (acc + built.Ra + built.RExtra + eqScore) 1000003)
        loop 0 count 0)

// ============================================================================
// 81. IntBitsHash10000
// ============================================================================

let private jsMul32 (a: int) (b: int) : int =
    let p = float a * float b
    let bits = uint64 (BitConverter.DoubleToInt64Bits(p))
    let exp = int ((bits >>> 52) &&& 0x7ffUL) - 1023
    if exp < 0 then
        0
    else
        let mant = (bits &&& ((1UL <<< 52) - 1UL)) ||| (1UL <<< 52)
        let u : uint32 =
            if exp <= 52 then uint32 (mant >>> (52 - exp))
            elif exp < 84 then uint32 (mant <<< (exp - 52))
            else 0u
        if (bits >>> 63) <> 0UL then int (0u - u)
        else int u

let private mix32 (h: int) (x: int) : int =
    let h1 = jsMul32 (h ^^^ x) 16777619
    let h2 = (h1 <<< 13) ||| int ((uint32 h1) >>> 19)
    let h3a = int (int64 (jsMul32 h2 5) + 386429219L)
    h3a ^^^ int ((uint32 h2) >>> 16)

let prepareIntBitsHash10000 (n: int) : (int -> int) =
    let len = max 0 n
    let xs0 = Array.init len (fun i -> jsMul32 i -1640531535 ^^^ (i * 31 + 17))
    mkAction (fun count ->
        let arr = takeArray count xs0
        let h = Array.fold mix32 -2128831035 arr
        h &&& 2147483647)

// ============================================================================
// 82. StringCharEnumFold2000
// ============================================================================

let private transformChar (c: char) : char =
    let code = int c
    let nextCode =
        if code >= 97 && code <= 122 then code - 32
        elif code >= 65 && code <= 90 then code + 32
        elif code >= 224 && code <= 246 then code - 32
        else code
    char nextCode

let prepareStringCharEnumFold2000 (n: int) : (int -> int) =
    let chunk = "Hello_World_0123_éàü_PureScript_"
    let big = String.replicate (max 0 n) chunk
    mkAction (fun _count ->
        let chars = big.ToCharArray()
        let mapped = Array.map transformChar chars
        let rebuilt = System.String(mapped)
        let rebuiltChars = rebuilt.ToCharArray()
        let hash = Array.fold (fun acc c -> eucMod (acc * 31 + int c) 1000003) 0 rebuiltChars
        eucMod (hash + rebuilt.Length) 1000003)

// ============================================================================
// 83. StringRegexReplaceFn500
// ============================================================================

let prepareStringRegexReplaceFn500 (n: int) : (int -> int) =
    let len = max 0 n
    let inputs =
        Array.init len (fun i ->
            "user_" + string i + " sent msg_" + string (eucMod (i * 17) 99) + " with code_" + string (eucMod (i * 31) 500))
    let rx = Regex("([a-z]+)_([0-9]+)")
    mkAction (fun count ->
        let xs = takeArray count inputs
        let evaluator =
            MatchEvaluator(fun m ->
                let k = m.Groups.[1].Value
                let v = m.Groups.[2].Value
                "[" + k + ":" + v + "]")
        Array.fold
            (fun acc s ->
                let replaced = rx.Replace(s, evaluator)
                eucMod (acc + replaced.Length) 1000003)
            0
            xs)

// ============================================================================
// 84. FoldableFoldMEffect5000
// ============================================================================

let private foldMResult (f: 'b -> 'a -> Result<'b, 'e>) (init: 'b) (xs: 'a array) : Result<'b, 'e> =
    let rec go i acc =
        if i >= xs.Length then
            Ok acc
        else
            match f acc xs.[i] with
            | Ok next -> go (i + 1) next
            | Error err -> Error err
    go 0 init

let private foldMEffect (f: 'b -> 'a -> 'b) (init: 'b) (xs: 'a array) : 'b =
    let rec go i acc =
        if i >= xs.Length then acc
        else go (i + 1) (f acc xs.[i])
    go 0 init

let private forE (lo: int) (hi: int) (f: int -> unit) : unit =
    let rec go i =
        if i < hi then
            applyStep f i
            go (i + 1)
    go lo

let prepareFoldableFoldMEffect5000 (n: int) : (int -> int) =
    let len = max 0 n
    let xs0 = Array.init len (fun i -> eucMod (i * 23 + 7) 997)
    mkAction (fun count ->
        let arr = takeArray count xs0
        let cell = { Value = 0 }
        forE 0 arr.Length (fun i -> cell.Value <- eucMod (cell.Value + i * 3) 1000003)
        Array.iter (fun x -> cell.Value <- eucMod (cell.Value + x) 1000003) arr
        let eRes =
            match foldMResult (fun acc x -> if x < 0 then Error "neg" else Ok (eucMod (acc + x * 5) 1000003)) 0 arr with
            | Ok v -> v
            | Error _ -> -1
        let effRes =
            foldMEffect
                (fun acc x ->
                    let cur = cell.Value
                    eucMod (acc + x + eucMod cur 17) 1000003)
                0
                arr
        eucMod (eRes + effRes + cell.Value) 1000003)

// ============================================================================
// 85. ClosuresComposeChain5000
// ============================================================================

type StageCfg = { Sa: int; Sb: int; Sc: int }

let private makeStage (cfg: StageCfg) : int -> int =
    fun x -> ((x * cfg.Sa + cfg.Sb) ^^^ cfg.Sc) &&& 1048575

let private composeIntFn (f: int -> int) (g: int -> int) : int -> int =
    fun x -> applyStep g (applyStep f x)

let private runComposeTen (k: int) (f: int -> int) (acc: int) : int =
    let rec go rem cur =
        if rem <= 0 then
            cur
        else
            go (rem - 1) (eucMod (cur + applyStep f (cur + rem)) 1000003)
    go k acc

let prepareClosuresComposeChain5000 (n: int) : (int -> int) =
    let len = max 0 n
    let stages0 =
        Array.init len (fun i ->
            { Sa = eucMod (i * 7 + 3) 19 + 1
              Sb = eucMod (i * 13 + 5) 97
              Sc = eucMod (i * 29 + 11) 251 })
    mkAction (fun count ->
        let ss = takeArray count stages0
        let pipeline = Array.fold (fun acc cfg -> composeIntFn acc (makeStage cfg)) id ss
        runComposeTen 10 pipeline 7)

// ============================================================================
// 86. MapUnionWithAsymmetric2000
// ============================================================================

let private mkSymKey (n: int) : string =
    "sym_" + string (eucMod n 503)

let prepareMapUnionWithAsymmetric2000 (n: int) : (int -> int) =
    let len = max 0 n
    let deltas0 =
        Array.init len (fun i ->
            Map.empty
            |> Map.add (mkSymKey (i * 11 + 3)) (eucMod i 17 + 1)
            |> Map.add (mkSymKey (i * 7 + 1)) (eucMod i 13 + 1))
    mkAction (fun count ->
        let deltas = takeArray count deltas0
        let merged = Array.fold (fun acc small -> mapUnionWith (+) acc small) Map.empty deltas
        let total = Map.fold (fun acc _ v -> eucMod (acc + v) 1000000007) 0 merged
        total + Map.count merged)

// ============================================================================
// 87. AstTraverseState2000
// ============================================================================

type Syntax<'a> =
    | SLit of int
    | SVar of int
    | SApp of 'a * 'a array
    | SLet of int * 'a * 'a
    | SBranch of ('a * 'a) array * 'a

type AstNode = AstNode of Syntax<AstNode>

type StateM<'s, 'a> = StateM of ('s -> 'a * 's)

let private stPure (a: 'a) : StateM<'s, 'a> = StateM (fun s -> (a, s))

let private stBind (StateM m) (f: 'a -> StateM<'s, 'b>) : StateM<'s, 'b> =
    StateM (fun s ->
        let (a, s1) = applyStep m s
        let (StateM next) = applyStep f a
        applyStep next s1)

let private stMap (f: 'a -> 'b) (StateM m) : StateM<'s, 'b> =
    StateM (fun s ->
        let (a, s1) = applyStep m s
        (applyStep f a, s1))

let private stGet<'s> () : StateM<'s, 's> = StateM (fun s -> (s, s))

let private stPut (s: 's) : StateM<'s, unit> = StateM (fun _ -> ((), s))

let private stEval (StateM m) (init: 's) : 'a =
    let (a, _) = applyStep m init
    a

let private traverseArrayState (f: 'a -> StateM<'s, 'b>) (xs: 'a array) : StateM<'s, 'b array> =
    StateM (fun s0 ->
        let out = ResizeArray<'b>(xs.Length)
        let rec go i st =
            if i >= xs.Length then
                (out.ToArray(), st)
            else
                let (StateM m) = applyStep f xs.[i]
                let (v, st1) = applyStep m st
                out.Add(v)
                go (i + 1) st1
        go 0 s0)

let private traverseSyntaxState (f: 'a -> StateM<'s, 'b>) (syn: Syntax<'a>) : StateM<'s, Syntax<'b>> =
    match syn with
    | SLit x -> stPure (SLit x)
    | SVar v -> stPure (SVar v)
    | SApp (fn, args) ->
        stBind (applyStep f fn) (fun fn' ->
            stMap (fun args' -> SApp (fn', args')) (traverseArrayState f args))
    | SLet (v, rhs, body) ->
        stBind (applyStep f rhs) (fun rhs' ->
            stMap (fun body' -> SLet (v, rhs', body')) (applyStep f body))
    | SBranch (pairs, fb) ->
        let travPair (c, b) =
            stBind (applyStep f c) (fun c' ->
                stMap (fun b' -> (c', b')) (applyStep f b))
        stBind (traverseArrayState travPair pairs) (fun pairs' ->
            stMap (fun fb' -> SBranch (pairs', fb')) (applyStep f fb))

let rec private buildAstNode (n: int) (seed: int) : AstNode =
    if n <= 1 then
        if eucMod seed 2 = 0 then AstNode (SLit (eucMod seed 19))
        else AstNode (SVar (eucMod seed 31))
    else
        match eucMod seed 3 with
        | 0 ->
            let k = n - 1
            let a = k / 3
            let b = (k - a) / 2
            let c = k - a - b
            AstNode (
                SApp (
                    buildAstNode a (eucMod (seed * 3 + 1) 1000003),
                    [| buildAstNode b (eucMod (seed * 5 + 2) 1000003)
                       buildAstNode c (eucMod (seed * 7 + 3) 1000003) |]
                )
            )
        | 1 ->
            let leftN = (n - 1) / 2
            let rightN = n - 1 - leftN
            AstNode (
                SLet (
                    eucMod seed 97,
                    buildAstNode leftN (eucMod (seed * 11 + 5) 1000003),
                    buildAstNode rightN (eucMod (seed * 13 + 7) 1000003)
                )
            )
        | _ ->
            let k = n - 1
            let a = k / 3
            let b = (k - a) / 2
            let c = k - a - b
            AstNode (
                SBranch (
                    [| buildAstNode a (eucMod (seed * 17 + 1) 1000003),
                       buildAstNode b (eucMod (seed * 19 + 2) 1000003) |],
                    buildAstNode c (eucMod (seed * 23 + 3) 1000003)
                )
            )

let rec private rewriteAstNode (AstNode syn) : StateM<int, AstNode> =
    match syn with
    | SLet (v, rhs, body) ->
        stBind (rewriteAstNode rhs) (fun rhs' ->
            stBind (rewriteAstNode body) (fun body' ->
                stBind (stGet ()) (fun n ->
                    stBind (stPut (n + 1)) (fun _ ->
                        stPure (AstNode (SLet (v + n, rhs', body')))))))
    | _ -> stMap AstNode (traverseSyntaxState rewriteAstNode syn)

let rec private hashAstNode (AstNode syn) : int =
    match syn with
    | SLit x -> eucMod (x * 3 + 1) 1000003
    | SVar v -> eucMod (v * 5 + 2) 1000003
    | SApp (fn, args) ->
        Array.fold
            (fun acc a -> eucMod (acc * 31 + hashAstNode a) 1000003)
            (hashAstNode fn * 7 + 3)
            args
    | SLet (v, rhs, body) ->
        eucMod ((v * 11 + hashAstNode rhs * 13 + hashAstNode body * 17) + 5) 1000003
    | SBranch (pairs, fb) ->
        Array.fold
            (fun acc (c, b) -> eucMod (acc * 29 + hashAstNode c * 19 + hashAstNode b * 23) 1000003)
            (hashAstNode fb + 7)
            pairs

let prepareAstTraverseState2000 (n: int) : (int -> int) =
    let tree0 = buildAstNode n 17
    mkAction (fun _count -> hashAstNode (stEval (rewriteAstNode tree0) 1))

// ============================================================================
// 88. ListSortGuardStruct1000
// ============================================================================

type GuardItem =
    { GId: int
      GName: string
      GWeight: int
      GTag: int
      GDeps: int array }

type TopoWork =
    | TReady of GuardItem
    | TVisit of int

let private mkGuardItem (i: int) : GuardItem =
    let deps =
        if i = 0 then [||]
        elif i = 1 then [| 0 |]
        elif i < 5 then [| i - 1; i - 2 |]
        else [| i - 1; i - 2; eucMod (i * 7) i; eucMod (i * 13 + 1) i |]
    { GId = i
      GName = "mod_" + string i
      GWeight = eucMod (i * 17 + 3) 97
      GTag = eucMod i 7
      GDeps = deps }

let private topoSortItems (idx0: Map<int, bool * GuardItem>) (roots0: TopoWork list) : GuardItem list =
    let rec go acc idx stk =
        match stk with
        | [] -> List.rev acc
        | head :: rest ->
            match head with
            | TReady item -> go (item :: acc) idx rest
            | TVisit key ->
                match Map.tryFind key idx with
                | Some (visited, item) ->
                    if not visited then
                        let idx' = Map.add key (true, item) idx
                        let stk' = Array.foldBack (fun d s -> TVisit d :: s) item.GDeps (TReady item :: rest)
                        go acc idx' stk'
                    else
                        go acc idx rest
                | None -> go acc idx rest
    go [] idx0 roots0

let prepareListSortGuardStruct1000 (n: int) : (int -> int) =
    let len = max 0 n
    let items0 = Array.init len mkGuardItem
    let idxFix = Array.fold (fun m it -> Map.add it.GId (false, it) m) Map.empty items0
    let rootsFix = Array.foldBack (fun it acc -> TVisit it.GId :: acc) items0 []
    mkAction (fun _count ->
        let sorted = topoSortItems idxFix rootsFix
        List.fold (fun acc it -> eucMod (acc * 31 + it.GId * 7 + it.GWeight + it.GTag) 1000003) 0 sorted)
