module NativeMacroA

// Idiomatic typed FP F# translations of 20 macro benchmarks (indices 89..108
// of bin/benchmark/library-cases.json), matching src/Test/<X>/<X>.purs.
// Stock Fable 5.17.2 -> Rust compatible: nested DU patterns are split into
// separate matches, module-level values are avoided in favor of fixtures
// constructed once inside prepare<X>, and every prepare<X> returns a closure
// (Func1<i32, i32>) that recomputes the full workload fresh on every call.

let private eucMod (a: int) (b: int) : int =
    let r = a % b
    if r < 0 then r + b else r

type private FpList<'a> =
    | FpNil
    | FpCons of 'a * FpList<'a>

let rec private fpFold (f: 's -> 'a -> 's) (acc: 's) (xs: FpList<'a>) : 's =
    match xs with
    | FpNil -> acc
    | FpCons (x, rest) -> fpFold f (f acc x) rest

let rec private fpReverse (xs: FpList<'a>) (acc: FpList<'a>) : FpList<'a> =
    match xs with
    | FpNil -> acc
    | FpCons (x, rest) -> fpReverse rest (FpCons (x, acc))

let private strSlice (s: string) (start: int) (stop: int) : string =
    let len = s.Length
    let a = if start < 0 then 0 elif start > len then len else start
    let b = if stop < a then a elif stop > len then len else stop
    s.Substring(a, b - a)

// ============================================================================
// 1. PerceusRBTreeCk2000 (n = 2000, expected = 790494)
// ============================================================================

type private RbColor =
    | RbRed
    | RbBlack

type private RbTree =
    | RbLeaf
    | RbNode of RbColor * RbTree * int * int * RbTree

let private rbBalance1 (kv: int) (vv: int) (t: RbTree) (tree: RbTree) : RbTree =
    match tree with
    | RbLeaf -> RbLeaf
    | RbNode (_, left, ky, vy, r2) ->
        match left with
        | RbNode (RbRed, l, kx, vx, r1) ->
            RbNode (RbRed, RbNode (RbBlack, l, kx, vx, r1), ky, vy, RbNode (RbBlack, r2, kv, vv, t))
        | _ ->
            match r2 with
            | RbNode (RbRed, l2, kx, vx, r) ->
                RbNode (RbRed, RbNode (RbBlack, left, ky, vy, l2), kx, vx, RbNode (RbBlack, r, kv, vv, t))
            | _ ->
                RbNode (RbBlack, RbNode (RbRed, left, ky, vy, r2), kv, vv, t)

let private rbBalance2 (t: RbTree) (kv: int) (vv: int) (tree: RbTree) : RbTree =
    match tree with
    | RbLeaf -> RbLeaf
    | RbNode (_, left, ky, vy, r2) ->
        match left with
        | RbNode (RbRed, l, kx1, vx1, r1) ->
            RbNode (RbRed, RbNode (RbBlack, t, kv, vv, l), kx1, vx1, RbNode (RbBlack, r1, ky, vy, r2))
        | _ ->
            match r2 with
            | RbNode (RbRed, l2, kx2, vx2, r) ->
                RbNode (RbRed, RbNode (RbBlack, t, kv, vv, left), ky, vy, RbNode (RbBlack, l2, kx2, vx2, r))
            | _ ->
                RbNode (RbBlack, t, kv, vv, RbNode (RbRed, left, ky, vy, r2))

let private rbIsRedColor (c: RbColor) : bool =
    match c with
    | RbRed -> true
    | RbBlack -> false

let private rbIsRed (tree: RbTree) : bool =
    match tree with
    | RbNode (RbRed, _, _, _, _) -> true
    | _ -> false

let rec private rbIns (t: RbTree) (kx: int) (vx: int) : RbTree =
    match t with
    | RbLeaf -> RbNode (RbRed, RbLeaf, kx, vx, RbLeaf)
    | RbNode (col, a, ky, vy, b) ->
        if rbIsRedColor col then
            if kx < ky then RbNode (RbRed, rbIns a kx vx, ky, vy, b)
            elif ky < kx then RbNode (RbRed, a, ky, vy, rbIns b kx vx)
            else RbNode (RbRed, a, kx, vx, b)
        else
            if kx < ky then
                if rbIsRed a then rbBalance1 ky vy b (rbIns a kx vx)
                else RbNode (RbBlack, rbIns a kx vx, ky, vy, b)
            elif ky < kx then
                if rbIsRed b then rbBalance2 a ky vy (rbIns b kx vx)
                else RbNode (RbBlack, a, ky, vy, rbIns b kx vx)
            else RbNode (RbBlack, a, kx, vx, b)

let private rbSetBlack (tree: RbTree) : RbTree =
    match tree with
    | RbNode (_, l, k, v, r) -> RbNode (RbBlack, l, k, v, r)
    | RbLeaf -> RbLeaf

let private rbInsert (t: RbTree) (k: int) (v: int) : RbTree =
    if rbIsRed t then rbSetBlack (rbIns t k v)
    else rbIns t k v

let rec private rbBuildCheckpoints (i: int) (n: int) (t: RbTree) (acc: FpList<RbTree>) : FpList<RbTree> =
    if i >= n then FpCons (t, acc)
    else
        let key = eucMod (i * 37 + 13) n
        let t' = rbInsert t key (eucMod (i * 7 + 1) 997)
        let acc' = if eucMod i 5 = 0 then FpCons (t', acc) else acc
        rbBuildCheckpoints (i + 1) n t' acc'

let rec private rbFindVal (t: RbTree) (k: int) : int =
    match t with
    | RbLeaf -> 0
    | RbNode (_, l, ky, vy, r) ->
        if k < ky then rbFindVal l k
        elif ky < k then rbFindVal r k
        else vy

let rec private rbLookupSum (t: RbTree) (i: int) (stride: int) (acc: int) : int =
    if i <= 0 then acc
    else
        let v = rbFindVal t (eucMod (i * stride) 2000)
        rbLookupSum t (i - 1) stride (eucMod (acc + v) 1000003)

let preparePerceusRBTreeCk2000 (_n: int) : (int -> int) =
    let action (count: int) : int =
        let snapshots = rbBuildCheckpoints 0 count RbLeaf FpNil
        fpFold (fun acc tr -> eucMod (acc * 3 + rbLookupSum tr 12 167 0) 1000003) 0 snapshots
    action

// ============================================================================
// 2. PerceusDeriv6 (n = 6, expected = 573324)
// ============================================================================

type private DerivExpr =
    | DVal of int
    | DVar of int
    | DAdd of DerivExpr * DerivExpr
    | DMul of DerivExpr * DerivExpr
    | DPow of DerivExpr * DerivExpr
    | DLn of DerivExpr

let private derivPown (a: int) (n: int) : int =
    let rec go k acc =
        if k <= 0 then acc
        else go (k - 1) (eucMod (acc * a) 1000003)
    go n 1

let rec private derivAddE (a: DerivExpr) (b: DerivExpr) : DerivExpr =
    match a with
    | DVal n ->
        match b with
        | DVal m -> DVal (eucMod (n + m) 1000003)
        | _ ->
            if n = 0 then b
            else
                match b with
                | DAdd (b1, f) ->
                    match b1 with
                    | DVal m -> derivAddE (DVal (eucMod (n + m) 1000003)) f
                    | _ -> DAdd (a, b)
                | _ -> DAdd (a, b)
    | _ ->
        match b with
        | DVal m ->
            if m = 0 then a
            else derivAddE (DVal m) a
        | DAdd (b1, g) ->
            match b1 with
            | DVal n -> derivAddE (DVal n) (derivAddE a g)
            | _ ->
                match a with
                | DAdd (f, g2) -> derivAddE f (derivAddE g2 b)
                | _ -> DAdd (a, b)
        | _ ->
            match a with
            | DAdd (f, g) -> derivAddE f (derivAddE g b)
            | _ -> DAdd (a, b)

let rec private derivMulE (a: DerivExpr) (b: DerivExpr) : DerivExpr =
    match a with
    | DVal n ->
        match b with
        | DVal m -> DVal (eucMod (n * m) 1000003)
        | _ ->
            if n = 0 then DVal 0
            elif n = 1 then b
            else
                match b with
                | DMul (b1, f) ->
                    match b1 with
                    | DVal m -> derivMulE (DVal (eucMod (n * m) 1000003)) f
                    | _ -> DMul (a, b)
                | _ -> DMul (a, b)
    | _ ->
        match b with
        | DVal m ->
            if m = 0 then DVal 0
            elif m = 1 then a
            else derivMulE (DVal m) a
        | DMul (b1, g) ->
            match b1 with
            | DVal n -> derivMulE (DVal n) (derivMulE a g)
            | _ ->
                match a with
                | DMul (f, g2) -> derivMulE f (derivMulE g2 b)
                | _ -> DMul (a, b)
        | _ ->
            match a with
            | DMul (f, g) -> derivMulE f (derivMulE g b)
            | _ -> DMul (a, b)

let private derivPowE (a: DerivExpr) (b: DerivExpr) : DerivExpr =
    match a with
    | DVal m ->
        match b with
        | DVal n -> DVal (derivPown m n)
        | _ -> if m = 0 then DVal 0 else DPow (a, b)
    | _ ->
        match b with
        | DVal n ->
            if n = 0 then DVal 1
            elif n = 1 then a
            else DPow (a, b)
        | _ -> DPow (a, b)

let private derivLnE (e: DerivExpr) : DerivExpr =
    match e with
    | DVal n -> if n = 1 then DVal 0 else DLn e
    | _ -> DLn e

let rec private derivD (x: int) (e: DerivExpr) : DerivExpr =
    match e with
    | DVal _ -> DVal 0
    | DVar y -> if x = y then DVal 1 else DVal 0
    | DAdd (f, g) -> derivAddE (derivD x f) (derivD x g)
    | DMul (f, g) -> derivAddE (derivMulE f (derivD x g)) (derivMulE g (derivD x f))
    | DPow (f, g) ->
        derivMulE
            (derivPowE f g)
            (derivAddE
                (derivMulE (derivMulE g (derivD x f)) (derivPowE f (DVal (-1))))
                (derivMulE (derivLnE f) (derivD x g)))
    | DLn f -> derivMulE (derivD x f) (derivPowE f (DVal (-1)))

let rec private derivCountNodes (e: DerivExpr) : int =
    match e with
    | DVal _ -> 1
    | DVar _ -> 1
    | DAdd (f, g) -> 1 + derivCountNodes f + derivCountNodes g
    | DMul (f, g) -> 1 + derivCountNodes f + derivCountNodes g
    | DPow (f, g) -> 1 + derivCountNodes f + derivCountNodes g
    | DLn f -> 1 + derivCountNodes f

let rec private derivNest (i: int) (e: DerivExpr) (acc: int) : int =
    if i <= 0 then acc
    else
        let e' = derivD 1 e
        let c = derivCountNodes e'
        derivNest (i - 1) e' (eucMod (acc * 31 + c) 1000003)

let preparePerceusDeriv6 (_n: int) : (int -> int) =
    let action (count: int) : int =
        derivNest count (DPow (DVar 1, DVar 1)) 0
    action

// ============================================================================
// 3. PerceusCFold12 (n = 12, expected = 41704)
// ============================================================================

type private CFExpr =
    | CFVar of int
    | CFVal of int
    | CFAdd of CFExpr * CFExpr
    | CFMul of CFExpr * CFExpr

let rec private mkCFExpr (n: int) (v: int) : CFExpr =
    if n = 0 then
        if v = 0 then CFVar 1 else CFVal v
    else
        let nextV = if v - 1 > 0 then v - 1 else 0
        CFAdd (mkCFExpr (n - 1) (v + 1), mkCFExpr (n - 1) nextV)

let rec private cfAppendAdd (e1: CFExpr) (e2: CFExpr) : CFExpr =
    match e1 with
    | CFAdd (a, b) -> CFAdd (a, cfAppendAdd b e2)
    | _ -> CFAdd (e1, e2)

let rec private cfAppendMul (e1: CFExpr) (e2: CFExpr) : CFExpr =
    match e1 with
    | CFMul (a, b) -> CFMul (a, cfAppendMul b e2)
    | _ -> CFMul (e1, e2)

let rec private cfReassoc (e: CFExpr) : CFExpr =
    match e with
    | CFAdd (e1, e2) -> cfAppendAdd (cfReassoc e1) (cfReassoc e2)
    | CFMul (e1, e2) -> cfAppendMul (cfReassoc e1) (cfReassoc e2)
    | _ -> e

let rec private cfConstFolding (e: CFExpr) : CFExpr =
    match e with
    | CFAdd (e1, e2) ->
        let r1 = cfConstFolding e1
        let r2 = cfConstFolding e2
        match r1 with
        | CFVal a ->
            match r2 with
            | CFVal b -> CFVal (eucMod (a + b) 1000003)
            | CFAdd (x, y) ->
                match y with
                | CFVal b -> CFAdd (CFVal (eucMod (a + b) 1000003), x)
                | _ ->
                    match x with
                    | CFVal b -> CFAdd (CFVal (eucMod (a + b) 1000003), y)
                    | _ -> CFAdd (r1, r2)
            | _ -> CFAdd (r1, r2)
        | _ -> CFAdd (r1, r2)
    | CFMul (e1, e2) ->
        let r1 = cfConstFolding e1
        let r2 = cfConstFolding e2
        match r1 with
        | CFVal a ->
            match r2 with
            | CFVal b -> CFVal (eucMod (a * b) 1000003)
            | CFMul (x, y) ->
                match y with
                | CFVal b -> CFMul (CFVal (eucMod (a * b) 1000003), x)
                | _ ->
                    match x with
                    | CFVal b -> CFMul (CFVal (eucMod (a * b) 1000003), y)
                    | _ -> CFMul (r1, r2)
            | _ -> CFMul (r1, r2)
        | _ -> CFMul (r1, r2)
    | _ -> e

let rec private cfEval (e: CFExpr) : int =
    match e with
    | CFVar _ -> 0
    | CFVal v -> v
    | CFAdd (l, r) -> eucMod (cfEval l + cfEval r) 1000003
    | CFMul (l, r) -> eucMod (cfEval l * cfEval r) 1000003

let preparePerceusCFold12 (_n: int) : (int -> int) =
    let action (count: int) : int =
        let e = mkCFExpr count 1
        let v1 = cfEval e
        let v2 = cfEval (cfConstFolding (cfReassoc e))
        eucMod (v1 * 3 + v2) 1000003
    action

// ============================================================================
// 4. PerceusNQueens9 (n = 9, expected = 352)
// ============================================================================

let rec private nqSafe (queen: int) (diag: int) (qs: FpList<int>) : bool =
    match qs with
    | FpNil -> true
    | FpCons (q, rest) ->
        queen <> q
        && queen <> q + diag
        && queen <> q - diag
        && nqSafe queen (diag + 1) rest

let rec private nqAppendSafe (k: int) (soln: FpList<int>) (solns: FpList<FpList<int>>) : FpList<FpList<int>> =
    if k <= 0 then solns
    elif nqSafe k 1 soln then nqAppendSafe (k - 1) soln (FpCons (FpCons (k, soln), solns))
    else nqAppendSafe (k - 1) soln solns

let rec private nqExtend (n: int) (acc: FpList<FpList<int>>) (solns: FpList<FpList<int>>) : FpList<FpList<int>> =
    match solns with
    | FpNil -> acc
    | FpCons (soln, rest) -> nqExtend n (nqAppendSafe n soln acc) rest

let rec private nqFindSolutions (n: int) (k: int) : FpList<FpList<int>> =
    if k = 0 then FpCons (FpNil, FpNil)
    else nqExtend n FpNil (nqFindSolutions n (k - 1))

let rec private nqCountList (acc: int) (xs: FpList<'a>) : int =
    match xs with
    | FpNil -> acc
    | FpCons (_, rest) -> nqCountList (acc + 1) rest

let preparePerceusNQueens9 (_n: int) : (int -> int) =
    let action (count: int) : int =
        nqCountList 0 (nqFindSolutions count count)
    action

// ============================================================================
// 5. PerceusQuicksortST4000 (n = 4000, expected = 512883)
// ============================================================================

let private qsortBuildInput (n: int) : int array =
    let arr = Array.create n 0
    let rec fill i seed =
        if i < n then
            let next = eucMod (seed * 11035 + 12345) 65521
            arr.[i] <- next
            fill (i + 1) next
    fill 0 12345
    arr

let private qsortSwap (arr: int array) (i: int) (j: int) : unit =
    let vi = arr.[i]
    let vj = arr.[j]
    arr.[i] <- vj
    arr.[j] <- vi

let private qsortPartition (arr: int array) (lo: int) (hi: int) : int =
    let mid = (lo + hi) / 2
    qsortSwap arr mid hi
    let pivot = arr.[hi]
    let rec step i j =
        if j >= hi then
            qsortSwap arr i hi
            i
        elif arr.[j] <= pivot then
            qsortSwap arr i j
            step (i + 1) (j + 1)
        else
            step i (j + 1)
    step lo lo

let rec private qsortRec (arr: int array) (lo: int) (hi: int) : unit =
    if lo < hi then
        let p = qsortPartition arr lo hi
        qsortRec arr lo (p - 1)
        qsortRec arr (p + 1) hi

let private qsortChecksum (arr: int array) (len: int) : int =
    let rec go i acc =
        if i >= len then acc
        else go (i + 1) (eucMod (acc * 31 + arr.[i] + i) 1000003)
    go 0 0

let preparePerceusQuicksortST4000 (n: int) : (int -> int) =
    let input0 = qsortBuildInput n
    let action (count: int) : int =
        let xs = if count = n then input0 else qsortBuildInput count
        let arr = Array.copy xs
        let len = arr.Length
        if len > 1 then qsortRec arr 0 (len - 1)
        qsortChecksum arr len
    action

// ============================================================================
// 6. VmStackMachine5000 (n = 250, expected = 653037)
// ============================================================================

type private VmOp =
    | VmPush of int
    | VmAdd
    | VmSub
    | VmMul
    | VmMod of int
    | VmDup
    | VmSwap
    | VmLoad of int
    | VmStore of int
    | VmJnz of int
    | VmHalt

let private vmBuildProgram (iters: int) : VmOp array =
    [| VmPush iters; VmStore 0
       VmPush 1; VmStore 1
       VmPush 2; VmStore 2
       VmPush 0; VmStore 3
       VmLoad 1; VmLoad 2; VmAdd; VmMod 1000003; VmDup
       VmLoad 3; VmAdd; VmMod 1000003; VmStore 3
       VmLoad 2; VmStore 1
       VmStore 2
       VmLoad 1; VmLoad 2; VmSwap; VmSub; VmPush 1000003; VmAdd; VmMod 1000003
       VmLoad 3; VmAdd; VmMod 1000003; VmStore 3
       VmLoad 0; VmPush 1; VmSub; VmDup; VmStore 0
       VmJnz 8
       VmLoad 3; VmHalt |]

let private runVm (prog: VmOp array) : int =
    let stack = Array.create 64 0
    let regs = Array.create 8 0
    let progLen = prog.Length
    let rec step pc sp =
        if pc < 0 || pc >= progLen then regs.[3]
        else
            match prog.[pc] with
            | VmHalt ->
                if sp > 0 then stack.[sp - 1] else regs.[3]
            | VmPush v ->
                stack.[sp] <- v
                step (pc + 1) (sp + 1)
            | VmAdd ->
                let b = stack.[sp - 1]
                let a = stack.[sp - 2]
                stack.[sp - 2] <- a + b
                step (pc + 1) (sp - 1)
            | VmSub ->
                let b = stack.[sp - 1]
                let a = stack.[sp - 2]
                stack.[sp - 2] <- a - b
                step (pc + 1) (sp - 1)
            | VmMul ->
                let b = stack.[sp - 1]
                let a = stack.[sp - 2]
                stack.[sp - 2] <- a * b
                step (pc + 1) (sp - 1)
            | VmMod m ->
                let a = stack.[sp - 1]
                stack.[sp - 1] <- eucMod a m
                step (pc + 1) sp
            | VmDup ->
                let a = stack.[sp - 1]
                stack.[sp] <- a
                step (pc + 1) (sp + 1)
            | VmSwap ->
                let b = stack.[sp - 1]
                let a = stack.[sp - 2]
                stack.[sp - 2] <- b
                stack.[sp - 1] <- a
                step (pc + 1) sp
            | VmLoad r ->
                let rIdx = r + 0
                stack.[sp] <- regs.[rIdx]
                step (pc + 1) (sp + 1)
            | VmStore r ->
                let rIdx = r + 0
                regs.[rIdx] <- stack.[sp - 1]
                step (pc + 1) (sp - 1)
            | VmJnz target ->
                let v = stack.[sp - 1]
                let nextPc = if v <> 0 then target else pc + 1
                step nextPc (sp - 1)
    step 0 0

let prepareVmStackMachine5000 (n: int) : (int -> int) =
    let prog0 = vmBuildProgram n
    let action (count: int) : int =
        let prog = if count = n then prog0 else vmBuildProgram count
        runVm prog
    action

// ============================================================================
// 7. VmBrainfuckInterp (n = 1, expected = 277907)
// ============================================================================

type private BfInstr =
    | BfIncPtr
    | BfDecPtr
    | BfIncByte
    | BfDecByte
    | BfEmit
    | BfJmpZ of int
    | BfJmpNZ of int

let private parseBf (src: string) : BfInstr array =
    let len = src.Length
    let ops = Array.create len BfIncPtr
    let stk = Array.create len 0
    let rec loop i opLen sp =
        if i >= len then opLen
        else
            match src.[i] with
            | '>' ->
                ops.[opLen] <- BfIncPtr
                loop (i + 1) (opLen + 1) sp
            | '<' ->
                ops.[opLen] <- BfDecPtr
                loop (i + 1) (opLen + 1) sp
            | '+' ->
                ops.[opLen] <- BfIncByte
                loop (i + 1) (opLen + 1) sp
            | '-' ->
                ops.[opLen] <- BfDecByte
                loop (i + 1) (opLen + 1) sp
            | '.' ->
                ops.[opLen] <- BfEmit
                loop (i + 1) (opLen + 1) sp
            | '[' ->
                stk.[sp] <- opLen
                ops.[opLen] <- BfJmpZ 0
                loop (i + 1) (opLen + 1) (sp + 1)
            | ']' ->
                if sp > 0 then
                    let openPos = stk.[sp - 1]
                    ops.[openPos] <- BfJmpZ opLen
                    ops.[opLen] <- BfJmpNZ openPos
                    loop (i + 1) (opLen + 1) (sp - 1)
                else
                    loop (i + 1) opLen sp
            | _ ->
                loop (i + 1) opLen sp
    let finalLen = loop 0 0 0
    Array.init finalLen (fun k -> ops.[k])

let private execBf (code: BfInstr array) : int =
    let tape = Array.create 256 0
    let n = code.Length
    let rec run pc dp acc =
        if pc >= n then acc
        else
            match code.[pc] with
            | BfIncPtr -> run (pc + 1) (dp + 1) acc
            | BfDecPtr -> run (pc + 1) (dp - 1) acc
            | BfIncByte ->
                let v = tape.[dp]
                tape.[dp] <- eucMod (v + 1) 256
                run (pc + 1) dp acc
            | BfDecByte ->
                let v = tape.[dp]
                tape.[dp] <- eucMod (v + 255) 256
                run (pc + 1) dp acc
            | BfEmit ->
                let v = tape.[dp]
                run (pc + 1) dp (eucMod (acc * 31 + v) 1000003)
            | BfJmpZ target ->
                let v = tape.[dp]
                let nextPc = if v = 0 then target + 1 else pc + 1
                run nextPc dp acc
            | BfJmpNZ target ->
                let v = tape.[dp]
                let nextPc = if v <> 0 then target + 1 else pc + 1
                run nextPc dp acc
    run 0 0 0

let prepareVmBrainfuckInterp (_n: int) : (int -> int) =
    let src0 = "+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>."
    let action (count: int) : int =
        let rec repeat k last =
            if k <= 0 then last
            else repeat (k - 1) (execBf (parseBf src0))
        repeat count 0
    action

// ============================================================================
// 8. DslExprEval500 (n = 500, expected = 505692)
// ============================================================================

type private DslExpr =
    | ELit of int
    | EVar of string
    | EAdd of DslExpr * DslExpr
    | ESub of DslExpr * DslExpr
    | EMul of DslExpr * DslExpr
    | ELet of string * DslExpr * DslExpr
    | EIfPos of DslExpr * DslExpr * DslExpr

let rec private dslSkipWs (s: string) (i: int) : int =
    if i < s.Length && s.[i] = ' ' then dslSkipWs s (i + 1)
    else i

let private dslIsDigit (c: char) : bool = c >= '0' && c <= '9'
let private dslIsAlpha (c: char) : bool = c >= 'a' && c <= 'z'

let rec private dslParseNum (s: string) (i: int) (acc: int) : int * int =
    if i < s.Length && dslIsDigit s.[i] then
        dslParseNum s (i + 1) (acc * 10 + (int s.[i] - 48))
    else
        (acc, i)

let rec private dslParseIdent (s: string) (start: int) (i: int) : string * int =
    if i < s.Length && (dslIsAlpha s.[i] || dslIsDigit s.[i]) then
        dslParseIdent s start (i + 1)
    else
        (strSlice s start i, i)

let rec private dslParseExpr (s: string) (i0: int) : DslExpr * int =
    let i = dslSkipWs s i0
    if i < s.Length && s.[i] = 'l' && strSlice s i (i + 4) = "let " then
        let idStart = dslSkipWs s (i + 4)
        let (name, i1) = dslParseIdent s idStart idStart
        let iEq = dslSkipWs s i1
        let (rhs, i2) = dslParseExpr s (iEq + 1)
        let iIn = dslSkipWs s i2
        let (body, i3) = dslParseExpr s (iIn + 3)
        (ELet (name, rhs, body), i3)
    elif i < s.Length && s.[i] = 'i' && strSlice s i (i + 3) = "if " then
        let (cond, i1) = dslParseExpr s (i + 3)
        let iQ = dslSkipWs s i1
        let (tBr, i2) = dslParseExpr s (iQ + 1)
        let iC = dslSkipWs s i2
        let (fBr, i3) = dslParseExpr s (iC + 1)
        (EIfPos (cond, tBr, fBr), i3)
    else
        dslParseAdd s i

and private dslParseAdd (s: string) (i0: int) : DslExpr * int =
    let (lhs, i1) = dslParseMul s i0
    let rec go acc i =
        let j = dslSkipWs s i
        if j < s.Length && s.[j] = '+' then
            let (rhs, k) = dslParseMul s (j + 1)
            go (EAdd (acc, rhs)) k
        elif j < s.Length && s.[j] = '-' then
            let (rhs, k) = dslParseMul s (j + 1)
            go (ESub (acc, rhs)) k
        else
            (acc, j)
    go lhs i1

and private dslParseMul (s: string) (i0: int) : DslExpr * int =
    let (lhs, i1) = dslParseAtom s i0
    let rec go acc i =
        let j = dslSkipWs s i
        if j < s.Length && s.[j] = '*' then
            let (rhs, k) = dslParseAtom s (j + 1)
            go (EMul (acc, rhs)) k
        else
            (acc, j)
    go lhs i1

and private dslParseAtom (s: string) (i0: int) : DslExpr * int =
    let i = dslSkipWs s i0
    if i < s.Length then
        let c = s.[i]
        if c = '(' then
            let (e, i1) = dslParseExpr s (i + 1)
            let i2 = dslSkipWs s i1
            (e, i2 + 1)
        elif dslIsDigit c then
            let (n, i1) = dslParseNum s i 0
            (ELit n, i1)
        elif dslIsAlpha c then
            let (name, i1) = dslParseIdent s i i
            (EVar name, i1)
        else
            (ELit 0, i)
    else
        (ELit 0, i)

let rec private dslEval (env: Map<string, int>) (expr: DslExpr) : int =
    match expr with
    | ELit n -> n
    | EVar name ->
        match Map.tryFind name env with
        | Some v -> v
        | None -> 0
    | EAdd (a, b) -> eucMod (dslEval env a + dslEval env b) 1000003
    | ESub (a, b) -> eucMod (dslEval env a - dslEval env b + 1000003) 1000003
    | EMul (a, b) -> eucMod (dslEval env a * dslEval env b) 1000003
    | ELet (name, rhs, body) ->
        let v = dslEval env rhs
        dslEval (Map.add name v env) body
    | EIfPos (c, t, f) ->
        if dslEval env c > 0 then dslEval env t else dslEval env f

let private dslMkProgram (i: int) : string =
    let a = string (eucMod (i * 7 + 3) 41 + 1)
    let b = string (eucMod (i * 11 + 5) 29 + 1)
    let c = string (eucMod (i * 13 + 2) 19 + 1)
    "let x = " + a + " * " + b + " + " + c
    + " in let y = x - " + b + " * 3 in if y ? (x + y) * " + c + " : x * 2 + " + a

let prepareDslExprEval500 (n: int) : (int -> int) =
    let progs0 = Array.init n (fun i -> dslMkProgram i)
    let action (count: int) : int =
        let progs = if count = n then progs0 else Array.init count (fun i -> dslMkProgram i)
        Array.fold
            (fun acc src ->
                let (expr, _) = dslParseExpr src 0
                eucMod (acc * 31 + dslEval Map.empty expr) 1000003)
            0
            progs
    action

// ============================================================================
// 9. DslRegexDeriv500 (n = 500, expected = 438889)
// ============================================================================

type private Regex =
    | REmpty
    | REps
    | RLit of char
    | RAlt of Regex * Regex
    | RSeq of Regex * Regex
    | RStar of Regex

let rec private regexEq (a: Regex) (b: Regex) : bool =
    match a with
    | REmpty ->
        match b with
        | REmpty -> true
        | _ -> false
    | REps ->
        match b with
        | REps -> true
        | _ -> false
    | RLit c1 ->
        match b with
        | RLit c2 -> c1 = c2
        | _ -> false
    | RAlt (a1, a2) ->
        match b with
        | RAlt (b1, b2) -> regexEq a1 b1 && regexEq a2 b2
        | _ -> false
    | RSeq (a1, a2) ->
        match b with
        | RSeq (b1, b2) -> regexEq a1 b1 && regexEq a2 b2
        | _ -> false
    | RStar a1 ->
        match b with
        | RStar b1 -> regexEq a1 b1
        | _ -> false

let rec private regexNullable (r: Regex) : bool =
    match r with
    | REmpty -> false
    | REps -> true
    | RLit _ -> false
    | RAlt (a, b) -> regexNullable a || regexNullable b
    | RSeq (a, b) -> regexNullable a && regexNullable b
    | RStar _ -> true

let private regexMkAlt (a: Regex) (b: Regex) : Regex =
    match a with
    | REmpty -> b
    | _ ->
        match b with
        | REmpty -> a
        | _ -> if regexEq a b then a else RAlt (a, b)

let private regexMkSeq (a: Regex) (b: Regex) : Regex =
    match a with
    | REmpty -> REmpty
    | REps ->
        match b with
        | REmpty -> REmpty
        | _ -> b
    | _ ->
        match b with
        | REmpty -> REmpty
        | REps -> a
        | _ -> RSeq (a, b)

let rec private regexDeriv (c: char) (r: Regex) : Regex =
    match r with
    | REmpty -> REmpty
    | REps -> REmpty
    | RLit ch -> if ch = c then REps else REmpty
    | RAlt (a, b) -> regexMkAlt (regexDeriv c a) (regexDeriv c b)
    | RSeq (a, b) ->
        let da = regexMkSeq (regexDeriv c a) b
        if regexNullable a then regexMkAlt da (regexDeriv c b) else da
    | RStar a -> regexMkSeq (regexDeriv c a) (RStar a)

let private regexMatches (r0: Regex) (s: string) : bool =
    let len = s.Length
    let rec go r i =
        match r with
        | REmpty -> false
        | _ ->
            if i >= len then regexNullable r
            else go (regexDeriv s.[i] r) (i + 1)
    go r0 0

let private regexMkSample (i: int) : string =
    let body =
        match eucMod i 5 with
        | 0 -> "aababbaaba"
        | 1 -> "bbbaabaaab"
        | 2 -> "abababbbaa"
        | 3 -> "aaaaaaaaab"
        | _ -> "bababababb"
    if eucMod i 2 = 0 then body + "ab" else "ba" + body

let prepareDslRegexDeriv500 (n: int) : (int -> int) =
    let ab = RStar (RAlt (RLit 'a', RLit 'b'))
    let pat = RSeq (ab, RSeq (RLit 'a', RSeq (RLit 'b', RSeq (RLit 'b', ab))))
    let samples0 = Array.init n (fun i -> regexMkSample i)
    let action (count: int) : int =
        let samples = if count = n then samples0 else Array.init count (fun i -> regexMkSample i)
        Array.fold
            (fun acc s ->
                let next = if regexMatches pat s then acc * 3 + 1 else acc * 3
                eucMod next 1000003)
            0
            samples
    action

// ============================================================================
// 10. DslFreeRun2000 (n = 2000, expected = 208499)
// ============================================================================

type private Cmd<'a> =
    | GetState of (int -> 'a)
    | PutState of int * 'a
    | EmitVal of int * 'a

type private Free<'a> =
    | FPure of 'a
    | FImpure of Cmd<Free<'a>>
    | FBind of Free<int> * (int -> Free<'a>)

type private ContStack =
    | DoneK
    | PushK of (int -> Free<int>) * ContStack

let private bindFree (m: Free<int>) (k: int -> Free<int>) : Free<int> =
    FBind (m, k)

let private getState () : Free<int> =
    FImpure (GetState (fun x -> FPure x))

let private putState (s: int) : Free<int> =
    FImpure (PutState (s, FPure s))

let private emitVal (v: int) : Free<int> =
    FImpure (EmitVal (v, FPure v))

let private runFree (st0: int) (emitted0: int) (prog0: Free<int>) : int =
    let rec loop st em prog stk =
        match prog with
        | FPure a ->
            match stk with
            | DoneK -> eucMod (st * 7 + em) 1000003
            | PushK (k, rest) -> loop st em (k a) rest
        | FBind (m, k) ->
            loop st em m (PushK (k, stk))
        | FImpure cmd ->
            match cmd with
            | GetState k -> loop st em (k st) stk
            | PutState (s, next) -> loop s em next stk
            | EmitVal (v, next) -> loop st (eucMod (em * 31 + v) 1000003) next stk
    loop st0 emitted0 prog0 DoneK

let private freeStepProgram (x: int) : Free<int> =
    bindFree (getState ()) (fun s ->
        let s' = eucMod (s + x * 3 + 7) 1000003
        bindFree (putState s') (fun _ ->
            if eucMod x 4 = 0 then emitVal s' else FPure s'))

let rec private freeBuildChain (i: int) (n: int) (acc: Free<int>) : Free<int> =
    if i >= n then acc
    else freeBuildChain (i + 1) n (bindFree acc (fun _ -> freeStepProgram i))

let prepareDslFreeRun2000 (_n: int) : (int -> int) =
    let action (count: int) : int =
        let prog = freeBuildChain 0 count (FPure 0)
        runFree 17 0 prog
    action

// ============================================================================
// 11. DpEditDistance80 (n = 80, expected = 737373)
// ============================================================================

let private editDistance (a: int array) (b: int array) : int =
    let m = a.Length
    let n = b.Length
    let prev0 = Array.init (n + 1) (fun j -> j)
    let curr0 = Array.create (n + 1) 0
    let fillRow i ca (prev: int array) (curr: int array) =
        curr.[0] <- i
        let rec innerLoop j =
            if j <= n then
                let cb = b.[j - 1]
                let diag = prev.[j - 1]
                let up = prev.[j]
                let left = curr.[j - 1]
                let minUpLeft = if up < left then up else left
                let minAll = if diag < minUpLeft then diag else minUpLeft
                let cost = if ca = cb then diag else 1 + minAll
                curr.[j] <- cost
                innerLoop (j + 1)
        innerLoop 1
    let rec outerLoop i (prev: int array) (curr: int array) =
        if i > m then prev.[n]
        else
            let ca = a.[i - 1]
            fillRow i ca prev curr
            outerLoop (i + 1) curr prev
    outerLoop 1 prev0 curr0

let private editMkCodes (seed: int) (len: int) : int array =
    Array.init len (fun i -> 97 + eucMod (i * seed + 7) 13)

let prepareDpEditDistance80 (n: int) : (int -> int) =
    let a0 = editMkCodes 5 n
    let b0 = editMkCodes 9 n
    let c0 = editMkCodes 11 n
    let action (count: int) : int =
        let a = if count = n then a0 else editMkCodes 5 count
        let b = if count = n then b0 else editMkCodes 9 count
        let c = if count = n then c0 else editMkCodes 11 count
        let d1 = editDistance a b
        let d2 = editDistance b c
        let d3 = editDistance a c
        d1 * 10000 + d2 * 100 + d3
    action

// ============================================================================
// 12. DpMatrixChain40 (n = 40, expected = 120610)
// ============================================================================

let private matrixChain (dims: int array) : int =
    let n = dims.Length - 1
    let dp = Array.create (n * n) 0
    let rec kLoop i j k best =
        if k >= j then best
        else
            let leftCost = dp.[i * n + k]
            let rightCost = dp.[(k + 1) * n + j]
            let cost = leftCost + rightCost + dims.[i] * dims.[k + 1] * dims.[j + 1]
            let best' = if cost < best then cost else best
            kLoop i j (k + 1) best'
    let rec iLoop i maxI chainLen =
        if i <= maxI then
            let j = i + chainLen - 1
            let best = kLoop i j i 1000000000
            dp.[i * n + j] <- best
            iLoop (i + 1) maxI chainLen
    let rec lenLoop chainLen =
        if chainLen <= n then
            iLoop 0 (n - chainLen) chainLen
            lenLoop (chainLen + 1)
    lenLoop 2
    dp.[n - 1]

let private mcBuildDims (n: int) : int array =
    Array.init (n + 1) (fun i -> 5 + eucMod (i * 17 + 11) 43)

let prepareDpMatrixChain40 (n: int) : (int -> int) =
    let dims0 = mcBuildDims n
    let action (count: int) : int =
        let dims = if count = n then dims0 else mcBuildDims count
        eucMod (matrixChain dims) 1000003
    action

// ============================================================================
// 13. DpWildcardMatch100 (n = 100, expected = 438)
// ============================================================================

let private wildcardMatch (text: int array) (pat: int array) : bool =
    let n = text.Length
    let m = pat.Length
    let prev0 = Array.create (m + 1) false
    let curr0 = Array.create (m + 1) false
    prev0.[0] <- true
    let rec initStars j =
        if j <= m && pat.[j - 1] = 0 then
            prev0.[j] <- true
            initStars (j + 1)
    initStars 1
    let fillRow tc (prev: bool array) (curr: bool array) =
        curr.[0] <- false
        let rec colLoop j =
            if j <= m then
                let pc = pat.[j - 1]
                let ok =
                    if pc = 0 then prev.[j] || curr.[j - 1]
                    elif pc = 1 || pc = tc then prev.[j - 1]
                    else false
                curr.[j] <- ok
                colLoop (j + 1)
        colLoop 1
    let rec rowLoop i (prev: bool array) (curr: bool array) =
        if i > n then prev.[m]
        else
            let tc = text.[i - 1]
            fillRow tc prev curr
            rowLoop (i + 1) curr prev
    rowLoop 1 prev0 curr0

let private wcMkPair (textLen: int) (seed: int) : int array * int array =
    let txt = Array.init textLen (fun i -> 2 + eucMod (i * 3 + seed) 4)
    let pat =
        Array.init 66 (fun j ->
            if j = 65 || eucMod j 11 = 0 then 0
            elif eucMod j 7 = 0 then 1
            else
                let bump = if eucMod seed 3 = 0 && j = 50 then 1 else 0
                2 + eucMod (j * 3 + seed + bump) 4)
    (txt, pat)

let prepareDpWildcardMatch100 (n: int) : (int -> int) =
    let pairs0 = Array.init 10 (fun seed -> wcMkPair n seed)
    let action (count: int) : int =
        let pairs = if count = n then pairs0 else Array.init 10 (fun seed -> wcMkPair count seed)
        Array.fold
            (fun acc (t, p) -> acc * 2 + (if wildcardMatch t p then 1 else 0))
            0
            pairs
    action

// ============================================================================
// 14. SimGameOfLife32 (n = 32, expected = 82140)
// ============================================================================

let private lifeBuildGrid (size: int) : int array =
    Array.init (size * size) (fun i -> if eucMod (i * 17 + 3) 5 < 2 then 1 else 0)

let private lifeStepGen (size: int) (cur: int array) (nxt: int array) : unit =
    let mask = size - 1
    let rec colLoop x rowUp rowMid rowDn =
        if x < size then
            let xm = if x = 0 then mask else x - 1
            let xp = if x = mask then 0 else x + 1
            let nb =
                cur.[rowUp + xm] + cur.[rowUp + x] + cur.[rowUp + xp]
                + cur.[rowMid + xm] + cur.[rowMid + xp]
                + cur.[rowDn + xm] + cur.[rowDn + x] + cur.[rowDn + xp]
            let cell = cur.[rowMid + x]
            let alive = if nb = 3 || (cell = 1 && nb = 2) then 1 else 0
            nxt.[rowMid + x] <- alive
            colLoop (x + 1) rowUp rowMid rowDn
    let rec rowLoop y =
        if y < size then
            let ym = if y = 0 then mask else y - 1
            let yp = if y = mask then 0 else y + 1
            colLoop 0 (ym * size) (y * size) (yp * size)
            rowLoop (y + 1)
    rowLoop 0

let private lifeSimulate (size: int) (gens: int) (initial: int array) : int =
    let a = Array.copy initial
    let b = Array.create (size * size) 0
    let sumGrid (cur: int array) =
        let total = size * size
        let rec go i acc =
            if i >= total then acc
            else go (i + 1) (eucMod (acc + cur.[i] * (i + 1)) 1000003)
        go 0 0
    let rec genLoop g (cur: int array) (nxt: int array) =
        if g >= gens then sumGrid cur
        else
            lifeStepGen size cur nxt
            genLoop (g + 1) nxt cur
    genLoop 0 a b

let prepareSimGameOfLife32 (n: int) : (int -> int) =
    let grid0 = lifeBuildGrid n
    let action (count: int) : int =
        let grid = if count = n then grid0 else lifeBuildGrid count
        lifeSimulate count 25 grid
    action

// ============================================================================
// 15. GameSudokuSolver (n = 3, expected = 962760)
// ============================================================================

let private sudokuBoxOf (r: int) (c: int) : int = (r / 3) * 3 + (c / 3)

let rec private sudokuBacktrack (pos: int) (numEmpty: int) (board: int array) (rows: int array) (cols: int array) (boxes: int array) (empties: int array) : bool =
    if pos >= numEmpty then true
    else
        let cell = empties.[pos]
        let r = cell / 9
        let c = eucMod cell 9
        let b = sudokuBoxOf r c
        let used = rows.[r] ||| cols.[c] ||| boxes.[b]
        sudokuTryDigit 1 cell r c b used pos numEmpty board rows cols boxes empties

and private sudokuTryDigit (d0: int) (cell: int) (r: int) (c: int) (b: int) (used: int) (pos: int) (numEmpty: int) (board: int array) (rows: int array) (cols: int array) (boxes: int array) (empties: int array) : bool =
    let rec go d =
        if d > 9 then false
        else
            let bit = 1 <<< d
            if (used &&& bit) <> 0 then
                go (d + 1)
            else
                let rm = rows.[r]
                let cm = cols.[c]
                let bm = boxes.[b]
                board.[cell] <- d
                rows.[r] <- rm ||| bit
                cols.[c] <- cm ||| bit
                boxes.[b] <- bm ||| bit
                if sudokuBacktrack (pos + 1) numEmpty board rows cols boxes empties then true
                else
                    board.[cell] <- 0
                    rows.[r] <- rm ^^^ (rm &&& bit)
                    cols.[c] <- cm ^^^ (cm &&& bit)
                    boxes.[b] <- bm ^^^ (bm &&& bit)
                    go (d + 1)
    go d0

let private solveSudoku (puzzle: int array) : int =
    let board = Array.copy puzzle
    let rows = Array.create 9 0
    let cols = Array.create 9 0
    let boxes = Array.create 9 0
    let empties = Array.create 81 0
    let rec initLoop idx empCount =
        if idx >= 81 then empCount
        else
            let v = board.[idx]
            if v = 0 then
                empties.[empCount] <- idx
                initLoop (idx + 1) (empCount + 1)
            else
                let r = idx / 9
                let c = eucMod idx 9
                let b = sudokuBoxOf r c
                let bit = 1 <<< v
                rows.[r] <- rows.[r] ||| bit
                cols.[c] <- cols.[c] ||| bit
                boxes.[b] <- boxes.[b] ||| bit
                initLoop (idx + 1) empCount
    let numEmpty = initLoop 0 0
    let _ = sudokuBacktrack 0 numEmpty board rows cols boxes empties
    let rec score i acc =
        if i >= 81 then acc
        else score (i + 1) (eucMod (acc * 11 + board.[i]) 1000003)
    score 0 0

let private sudokuPuzzles () : int array array =
    [| [| 5;3;0; 0;7;0; 0;0;0
          6;0;0; 1;9;5; 0;0;0
          0;9;8; 0;0;0; 0;6;0
          8;0;0; 0;6;0; 0;0;3
          4;0;0; 8;0;3; 0;0;1
          7;0;0; 0;2;0; 0;0;6
          0;6;0; 0;0;0; 2;8;0
          0;0;0; 4;1;9; 0;0;5
          0;0;0; 0;8;0; 0;7;9 |]
       [| 0;0;0; 2;6;0; 7;0;1
          6;8;0; 0;7;0; 0;9;0
          1;9;0; 0;0;4; 5;0;0
          8;2;0; 1;0;0; 0;4;0
          0;0;4; 6;0;2; 9;0;0
          0;5;0; 0;0;3; 0;2;8
          0;0;9; 3;0;0; 0;7;4
          0;4;0; 0;5;0; 0;3;6
          7;0;3; 0;1;8; 0;0;0 |]
       [| 0;2;0; 6;0;8; 0;0;0
          5;8;0; 0;0;9; 7;0;0
          0;0;0; 0;4;0; 0;0;0
          3;7;0; 0;0;0; 5;0;0
          6;0;0; 0;0;0; 0;0;4
          0;0;8; 0;0;0; 0;1;3
          0;0;0; 0;2;0; 0;0;0
          0;0;9; 8;0;0; 0;3;6
          0;0;0; 3;0;6; 0;9;0 |] |]

let prepareGameSudokuSolver (_n: int) : (int -> int) =
    let ps = sudokuPuzzles ()
    let action (count: int) : int =
        let limit = if count < ps.Length then count else ps.Length
        let rec go i acc =
            if i >= limit then acc
            else go (i + 1) (eucMod (acc * 31 + solveSudoku ps.[i]) 1000003)
        go 0 0
    action

// ============================================================================
// 16. GraphGridDijkstra24 (n = 24, expected = 825829)
// ============================================================================

let private dijkSiftUp (idx0: int) (hDist: int array) (hNode: int array) : unit =
    let rec go idx =
        if idx > 0 then
            let parent = (idx - 1) / 2
            let dc = hDist.[idx]
            let dp = hDist.[parent]
            if dc < dp then
                let nc = hNode.[idx]
                let np = hNode.[parent]
                hDist.[idx] <- dp
                hNode.[idx] <- np
                hDist.[parent] <- dc
                hNode.[parent] <- nc
                go parent
    go idx0

let private dijkSiftDown (idx0: int) (sz: int) (hDist: int array) (hNode: int array) : unit =
    let rec go idx =
        let left = idx * 2 + 1
        if left < sz then
            let right = left + 1
            let dl = hDist.[left]
            let smallest =
                if right < sz && hDist.[right] < dl then right
                else left
            let ds = hDist.[smallest]
            let dc = hDist.[idx]
            if ds < dc then
                let ns = hNode.[smallest]
                let nc = hNode.[idx]
                hDist.[idx] <- ds
                hNode.[idx] <- ns
                hDist.[smallest] <- dc
                hNode.[smallest] <- nc
                go smallest
    go idx0

let private dijkstraGrid (size: int) (weights: int array) : int =
    let total = size * size
    let inf = 1000000000
    let dist = Array.create total inf
    let hDist = Array.create (total * 8) 0
    let hNode = Array.create (total * 8) 0
    let w0 = weights.[0]
    dist.[0] <- w0
    hDist.[0] <- w0
    hNode.[0] <- 0
    let pushHeap sz d u =
        hDist.[sz] <- d
        hNode.[sz] <- u
        dijkSiftUp sz hDist hNode
        sz + 1
    let relax sz d v =
        let nd = d + weights.[v]
        if nd < dist.[v] then
            dist.[v] <- nd
            pushHeap sz nd v
        else
            sz
    let rec step sz =
        if sz > 0 then
            let d = hDist.[0]
            let u = hNode.[0]
            let sz1 = sz - 1
            if sz1 > 0 then
                hDist.[0] <- hDist.[sz1]
                hNode.[0] <- hNode.[sz1]
                dijkSiftDown 0 sz1 hDist hNode
            if d > dist.[u] then
                step sz1
            else
                let r = u / size
                let c = eucMod u size
                let sz2 = if r > 0 then relax sz1 d (u - size) else sz1
                let sz3 = if r + 1 < size then relax sz2 d (u + size) else sz2
                let sz4 = if c > 0 then relax sz3 d (u - 1) else sz3
                let sz5 = if c + 1 < size then relax sz4 d (u + 1) else sz4
                step sz5
    step 1
    let rec sumDist i acc =
        if i >= total then acc
        else sumDist (i + 1) (eucMod (acc * 7 + dist.[i]) 1000003)
    sumDist 0 0

let private dijkBuildWeights (size: int) : int array =
    Array.init (size * size) (fun i -> 1 + eucMod (i * 29 + 13) 19)

let prepareGraphGridDijkstra24 (n: int) : (int -> int) =
    let w0 = dijkBuildWeights n
    let action (count: int) : int =
        let w = if count = n then w0 else dijkBuildWeights count
        dijkstraGrid count w
    action

// ============================================================================
// 17. GraphKruskalUf1000 (n = 1000, expected = 527868)
// ============================================================================

type private KEdge = { U: int; V: int; W: int }

let rec private ufFindRoot (x: int) (parent: int array) : int =
    let p = parent.[x]
    if p = x then x
    else
        let root = ufFindRoot p parent
        parent.[x] <- root
        root

let private kruskalBuildEdges (n: int) : KEdge array =
    Array.init (n * 3) (fun idx ->
        let u = idx / 3
        match eucMod idx 3 with
        | 0 -> { U = u; V = eucMod (u + 1) n; W = 1 + eucMod (u * 17 + 3) 997 }
        | 1 -> { U = u; V = eucMod (u * 7 + 13) n; W = 1 + eucMod (u * 31 + 11) 997 }
        | _ -> { U = u; V = eucMod (u * 13 + 29) n; W = 1 + eucMod (u * 47 + 5) 997 })

let private kruskal (n: int) (edges: KEdge array) : int =
    let sorted = Array.sortWith (fun (a: KEdge) (b: KEdge) -> compare a.W b.W) edges
    let m = sorted.Length
    let parent = Array.init n (fun i -> i)
    let rank = Array.create n 0
    let rec step i taken total =
        if i >= m || taken >= n - 1 then eucMod (total * 13 + taken) 1000003
        else
            let e = sorted.[i]
            let ru = ufFindRoot e.U parent
            let rv = ufFindRoot e.V parent
            if ru = rv then
                step (i + 1) taken total
            else
                let rku = rank.[ru]
                let rkv = rank.[rv]
                if rku < rkv then
                    parent.[ru] <- rv
                elif rku > rkv then
                    parent.[rv] <- ru
                else
                    parent.[rv] <- ru
                    rank.[ru] <- rku + 1
                step (i + 1) (taken + 1) (eucMod (total + e.W) 1000003)
    step 0 0 0

let prepareGraphKruskalUf1000 (n: int) : (int -> int) =
    let edges0 = kruskalBuildEdges n
    let action (count: int) : int =
        let edges = if count = n then edges0 else kruskalBuildEdges count
        kruskal count edges
    action

// ============================================================================
// 18. GraphHuffmanTree1000 (n = 1000, expected = 567187)
// ============================================================================

type private HTree =
    | HLeaf of int * int
    | HNode of int * HTree * HTree

let private hTreeWeight (t: HTree) : int =
    match t with
    | HLeaf (w, _) -> w
    | HNode (w, _, _) -> w

let private huffSiftUp (idx0: int) (heap: HTree array) : unit =
    let rec go idx =
        if idx > 0 then
            let p = (idx - 1) / 2
            let c = heap.[idx]
            let pv = heap.[p]
            if hTreeWeight c < hTreeWeight pv then
                heap.[idx] <- pv
                heap.[p] <- c
                go p
    go idx0

let private huffSiftDown (idx0: int) (sz: int) (heap: HTree array) : unit =
    let rec go idx =
        let l = idx * 2 + 1
        if l < sz then
            let r = l + 1
            let smallest =
                if r < sz && hTreeWeight heap.[r] < hTreeWeight heap.[l] then r
                else l
            let s = heap.[smallest]
            let c = heap.[idx]
            if hTreeWeight s < hTreeWeight c then
                heap.[idx] <- s
                heap.[smallest] <- c
                go smallest
    go idx0

let private buildHuffman (freqs: int array) : HTree =
    let n = freqs.Length
    let heap = Array.create n (HLeaf (0, 0))
    let rec fill i sz =
        if i >= n then sz
        else
            let w = freqs.[i]
            if w > 0 then
                heap.[sz] <- HLeaf (w, i)
                huffSiftUp sz heap
                fill (i + 1) (sz + 1)
            else
                fill (i + 1) sz
    let sz0 = fill 0 0
    let popMin sz =
        let top = heap.[0]
        let lastIdx = sz - 1
        if lastIdx > 0 then
            heap.[0] <- heap.[lastIdx]
            huffSiftDown 0 lastIdx heap
        top
    let rec merge sz =
        if sz > 1 then
            let a = popMin sz
            let b = popMin (sz - 1)
            let combined = HNode (hTreeWeight a + hTreeWeight b, a, b)
            let insPos = sz - 2
            heap.[insPos] <- combined
            huffSiftUp insPos heap
            merge (sz - 1)
    merge sz0
    if sz0 > 0 then heap.[0] else HLeaf (0, 0)

let rec private huffWeightedDepthSum (depth: int) (t: HTree) : int =
    match t with
    | HLeaf (w, sym) -> eucMod (w * depth + sym) 1000003
    | HNode (_, l, r) -> eucMod (huffWeightedDepthSum (depth + 1) l + huffWeightedDepthSum (depth + 1) r) 1000003

let private huffBuildSyms (n: int) : int array =
    Array.init n (fun i -> eucMod (i * 37 + 11) 256)

let prepareGraphHuffmanTree1000 (n: int) : (int -> int) =
    let syms0 = huffBuildSyms n
    let action (count: int) : int =
        let xs = if count = n then syms0 else huffBuildSyms count
        let freqs = Array.create 256 0
        let xsLen = xs.Length
        let rec countLoop i =
            if i < xsLen then
                let s = xs.[i]
                freqs.[s] <- freqs.[s] + 1
                countLoop (i + 1)
        countLoop 0
        let tree = buildHuffman freqs
        let bits = huffWeightedDepthSum 0 tree
        Array.fold (fun a f -> eucMod (a * 3 + f) 1000003) bits freqs
    action

// ============================================================================
// 19. GraphWordLadderBfs (n = 1, expected = 60785)
// ============================================================================

let private wlBuildVocab () : string array =
    let alpha = [| 'a'; 'b'; 'c'; 'd' |]
    Array.init 256 (fun i -> i)
    |> Array.choose (fun i ->
        if eucMod (i * 7 + 3) 10 < 7 || i = 0 || i = 255 then
            let c0 = string alpha.[eucMod (i / 64) 4]
            let c1 = string alpha.[eucMod (i / 16) 4]
            let c2 = string alpha.[eucMod (i / 4) 4]
            let c3 = string alpha.[eucMod i 4]
            Some (c0 + c1 + c2 + c3)
        else
            None)

let private wlNeighbors (alpha: char array) (dict: Set<string>) (word: string) : string array =
    [| 0; 1; 2; 3 |]
    |> Array.collect (fun pos ->
        let pre = strSlice word 0 pos
        let suf = strSlice word (pos + 1) word.Length
        let orig = word.[pos]
        alpha
        |> Array.choose (fun ch ->
            if ch = orig then None
            else
                let cand = pre + string ch + suf
                if Set.contains cand dict then Some cand else None))

let private wlBfs (alpha: char array) (dict: Set<string>) (start: string) : Map<string, int> =
    let rec go (frontier: FpList<string * int>) (dists: Map<string, int>) : Map<string, int> =
        match frontier with
        | FpNil -> dists
        | _ ->
            let step (dAcc, nextAcc) (w, d) =
                Array.fold
                    (fun (m, nxt) nb ->
                        if Map.containsKey nb m then (m, nxt)
                        else (Map.add nb (d + 1) m, FpCons ((nb, d + 1), nxt)))
                    (dAcc, nextAcc)
                    (wlNeighbors alpha dict w)
            let (dists', nextRev) = fpFold step (dists, FpNil) frontier
            go (fpReverse nextRev FpNil) dists'
    go (FpCons ((start, 0), FpNil)) (Map.add start 0 Map.empty)

let prepareGraphWordLadderBfs (_n: int) : (int -> int) =
    let vocab0 = wlBuildVocab ()
    let alpha = [| 'a'; 'b'; 'c'; 'd' |]
    let action (count: int) : int =
        let rec repeat k last =
            if k <= 0 then last
            else
                let dict = Set.ofArray vocab0
                let dists = wlBfs alpha dict "aaaa"
                let total = Map.fold (fun acc _k d -> eucMod (acc * 31 + d + 1) 1000003) 0 dists
                repeat (k - 1) total
        repeat count 0
    action

// ============================================================================
// 20. GeomRectSweep500 (n = 500, expected = 212436)
// ============================================================================

type private SweepEvent = { X: int; Y1: int; Y2: int; Delta: int }

let private sweepBuildEvents (count: int) : SweepEvent array =
    Array.init (count * 2) (fun idx ->
        let i = idx / 2
        let x1 = eucMod (i * 37 + 11) 420
        let y1 = eucMod (i * 53 + 7) 420
        let w = 10 + eucMod (i * 19 + 3) 70
        let h = 10 + eucMod (i * 23 + 5) 70
        if eucMod idx 2 = 0 then
            { X = x1; Y1 = y1; Y2 = y1 + h; Delta = 1 }
        else
            { X = x1 + w; Y1 = y1; Y2 = y1 + h; Delta = -1 })

let private sweepArea (maxY: int) (events: SweepEvent array) : int =
    let sorted = Array.sortWith (fun (a: SweepEvent) (b: SweepEvent) -> compare a.X b.X) events
    let n = sorted.Length
    let cover = Array.create maxY 0
    let rec updateRange y yEnd delta active =
        if y >= yEnd then active
        else
            let c = cover.[y]
            let c' = c + delta
            cover.[y] <- c'
            let active' =
                if c = 0 && c' > 0 then active + 1
                elif c > 0 && c' = 0 then active - 1
                else active
            updateRange (y + 1) yEnd delta active'
    let rec go i prevX active area =
        if i >= n then area
        else
            let ev = sorted.[i]
            let dx = ev.X - prevX
            let area' = eucMod (area + dx * active) 1000003
            let active' = updateRange ev.Y1 ev.Y2 ev.Delta active
            go (i + 1) ev.X active' area'
    go 0 0 0 0

let prepareGeomRectSweep500 (n: int) : (int -> int) =
    let ev0 = sweepBuildEvents n
    let action (count: int) : int =
        let ev = if count = n then ev0 else sweepBuildEvents count
        sweepArea 500 ev
    action
