module NativeMacroB

// Idiomatic typed FP F# translations of macro benchmarks 109..128 from src/Test/<X>/<X>.purs.
// Each prepare<X> n constructs immutable input fixtures once and returns (int -> int)
// that recomputes the full workload fresh on every call using count.

let private eucMod (a: int) (b: int) : int =
    let r = a % b
    if r < 0 then r + b else r

let private eucMod64 (a: int64) (b: int64) : int64 =
    let r = a % b
    if r < 0L then r + b else r

let private zshr (x: int) (k: int) : int =
    int (uint32 x >>> k)

let private hashStrAndLen (s: string) : int * int =
    let chars = s.ToCharArray()
    let rec go i n acc =
        if i >= n then acc
        else go (i + 1) n (eucMod (acc * 31 + int chars.[i]) 1000003)
    chars.Length, go 0 chars.Length 0

let private charsRevToString (revChars: char list) : string =
    System.String(revChars |> List.rev |> Array.ofList)

// ============================================================================
// 1. CacheLru2000
// ============================================================================

type LruOp =
    | LruGet of int
    | LruPut of int * int

type LruState =
    { Cap: int
      Tick: int
      ByKey: Map<int, int * int>
      ByTick: Map<int, int>
      Acc: int }

let private lruGet (k: int) (st: LruState) : LruState =
    match Map.tryFind k st.ByKey with
    | None ->
        { st with Acc = eucMod (st.Acc * 3 + 1) 1000003 }
    | Some (value, oldTick) ->
        let t = st.Tick + 1
        let byTick' = st.ByTick |> Map.remove oldTick |> Map.add t k
        let byKey' = Map.add k (value, t) st.ByKey
        { st with
            Tick = t
            ByKey = byKey'
            ByTick = byTick'
            Acc = eucMod (st.Acc * 3 + value) 1000003 }

let private lruPut (k: int) (value: int) (st: LruState) : LruState =
    let t = st.Tick + 1
    match Map.tryFind k st.ByKey with
    | Some (_, oldTick) ->
        let byTick' = st.ByTick |> Map.remove oldTick |> Map.add t k
        let byKey' = Map.add k (value, t) st.ByKey
        { st with Tick = t; ByKey = byKey'; ByTick = byTick' }
    | None ->
        let byKey1, byTick1 =
            if Map.count st.ByKey >= st.Cap && not (Map.isEmpty st.ByTick) then
                let oldestTick, oldestKey = Map.minKeyValue st.ByTick
                Map.remove oldestKey st.ByKey, Map.remove oldestTick st.ByTick
            else
                st.ByKey, st.ByTick
        { st with
            Tick = t
            ByKey = Map.add k (value, t) byKey1
            ByTick = Map.add t k byTick1 }

let private stepLruOp (st: LruState) (op: LruOp) : LruState =
    match op with
    | LruGet k -> lruGet k st
    | LruPut (k, v) -> lruPut k v st

let private buildLruOps (n: int) : LruOp array =
    Array.init (max 0 n) (fun i ->
        let k = eucMod (i * 37 + 13) 192
        if eucMod i 3 = 0 then LruPut (k, eucMod (i * 11 + 5) 997)
        else LruGet k)

let prepareCacheLru2000 (n: int) : int -> int =
    let ops = buildLruOps n
    fun count ->
        let limit = min (max 0 count) ops.Length
        let rec go i st =
            if i >= limit then st.Acc
            else go (i + 1) (stepLruOp st ops.[i])
        let init =
            { Cap = 128
              Tick = 0
              ByKey = Map.empty
              ByTick = Map.empty
              Acc = 0 }
        go 0 init

// ============================================================================
// 2. CacheLfu2000
// ============================================================================

type LfuOp =
    | LfuGet of int
    | LfuPut of int * int

type LfuEntry =
    { Val: int
      Freq: int
      Tick: int }

type LfuState =
    { Cap: int
      Tick: int
      ByKey: Map<int, LfuEntry>
      ByRank: Map<int * int, int>
      Acc: int }

let private lfuGet (k: int) (st: LfuState) : LfuState =
    match Map.tryFind k st.ByKey with
    | None ->
        { st with Acc = eucMod (st.Acc * 5 + 1) 1000003 }
    | Some e ->
        let t = st.Tick + 1
        let f' = e.Freq + 1
        let byRank' = st.ByRank |> Map.remove (e.Freq, e.Tick) |> Map.add (f', t) k
        let byKey' = Map.add k { Val = e.Val; Freq = f'; Tick = t } st.ByKey
        { st with
            Tick = t
            ByKey = byKey'
            ByRank = byRank'
            Acc = eucMod (st.Acc * 5 + e.Val) 1000003 }

let private lfuPut (k: int) (value: int) (st: LfuState) : LfuState =
    let t = st.Tick + 1
    match Map.tryFind k st.ByKey with
    | Some e ->
        let f' = e.Freq + 1
        let byRank' = st.ByRank |> Map.remove (e.Freq, e.Tick) |> Map.add (f', t) k
        let byKey' = Map.add k { Val = value; Freq = f'; Tick = t } st.ByKey
        { st with Tick = t; ByKey = byKey'; ByRank = byRank' }
    | None ->
        let byKey1, byRank1 =
            if Map.count st.ByKey >= st.Cap && not (Map.isEmpty st.ByRank) then
                let minRank, victim = Map.minKeyValue st.ByRank
                Map.remove victim st.ByKey, Map.remove minRank st.ByRank
            else
                st.ByKey, st.ByRank
        { st with
            Tick = t
            ByKey = Map.add k { Val = value; Freq = 1; Tick = t } byKey1
            ByRank = Map.add (1, t) k byRank1 }

let private stepLfuOp (st: LfuState) (op: LfuOp) : LfuState =
    match op with
    | LfuGet k -> lfuGet k st
    | LfuPut (k, v) -> lfuPut k v st

let private buildLfuOps (n: int) : LfuOp array =
    Array.init (max 0 n) (fun i ->
        let k = eucMod (i * 29 + 7) 180
        if eucMod i 3 = 0 then LfuPut (k, eucMod (i * 13 + 3) 997)
        else LfuGet k)

let prepareCacheLfu2000 (n: int) : int -> int =
    let ops = buildLfuOps n
    fun count ->
        let limit = min (max 0 count) ops.Length
        let rec go i st =
            if i >= limit then st.Acc
            else go (i + 1) (stepLfuOp st ops.[i])
        let init =
            { Cap = 128
              Tick = 0
              ByKey = Map.empty
              ByRank = Map.empty
              Acc = 0 }
        go 0 init

// ============================================================================
// 3. TriePrefixScores1000
// ============================================================================

type Trie =
    | TrieEmpty
    | TrieNode of int * Trie array

let private emptyTrieChildren () : Trie array =
    Array.create 8 TrieEmpty

let rec private trieInsertWord (word: int array) (pos: int) (node: Trie) : Trie =
    if pos >= word.Length then
        node
    else
        let ch = word.[pos]
        let count, children =
            match node with
            | TrieEmpty -> 0, emptyTrieChildren ()
            | TrieNode (c, cs) -> c, cs
        let child = children.[ch]
        let nextChild =
            match child with
            | TrieEmpty ->
                trieInsertWord word (pos + 1) (TrieNode (1, emptyTrieChildren ()))
            | TrieNode (cc, ccs) ->
                trieInsertWord word (pos + 1) (TrieNode (cc + 1, ccs))
        let nextChildren = Array.init 8 (fun i -> if i = ch then nextChild else children.[i])
        TrieNode (count, nextChildren)

let rec private trieScoreWord (word: int array) (pos: int) (acc: int) (node: Trie) : int =
    if pos >= word.Length then
        acc
    else
        match node with
        | TrieEmpty -> acc
        | TrieNode (_, children) ->
            let ch = word.[pos]
            let nxt = children.[ch]
            match nxt with
            | TrieEmpty -> acc
            | TrieNode (cc, _) -> trieScoreWord word (pos + 1) (acc + cc) nxt

let private mkTrieWord (i: int) : int array =
    let len = 4 + eucMod i 5
    Array.init len (fun j -> eucMod (i * (j + 3) + j * 5 + 1) 8)

let prepareTriePrefixScores1000 (n: int) : int -> int =
    let words = Array.init (max 0 n) mkTrieWord
    fun count ->
        let limit = min (max 0 count) words.Length
        let rec build i trie =
            if i >= limit then trie
            else build (i + 1) (trieInsertWord words.[i] 0 trie)
        let root = build 0 (TrieNode (0, emptyTrieChildren ()))
        let rec score i acc =
            if i >= limit then acc
            else
                let s = trieScoreWord words.[i] 0 0 root
                score (i + 1) (eucMod (acc * 7 + s) 1000003)
        score 0 0

// ============================================================================
// 4. BitsBloomFilter5000
// ============================================================================

let private bloomH1 (x: int) : int = eucMod ((x * 26543 + 17) ^^^ (zshr x 4)) 16384
let private bloomH2 (x: int) : int = eucMod ((x * 15973 + 97) ^^^ (zshr x 6)) 16384
let private bloomH3 (x: int) : int = eucMod ((x * 31337 + 53) ^^^ (zshr x 3)) 16384

let private bloomSetBit (pos: int) (words: int array) : unit =
    let wIdx = zshr pos 4
    let mask = 1 <<< (pos &&& 15)
    words.[wIdx] <- words.[wIdx] ||| mask

let private bloomGetBit (pos: int) (words: int array) : bool =
    let wIdx = zshr pos 4
    let mask = 1 <<< (pos &&& 15)
    (words.[wIdx] &&& mask) <> 0

let private runBloom (n: int) : int =
    let words = Array.zeroCreate 1024
    let rec insertLoop i =
        if i < n then
            let key = i * 2
            bloomSetBit (bloomH1 key) words
            bloomSetBit (bloomH2 key) words
            bloomSetBit (bloomH3 key) words
            insertLoop (i + 1)
    insertLoop 0
    let limit = n * 2
    let rec queryLoop i hits =
        if i >= limit then hits
        else
            let hit =
                bloomGetBit (bloomH1 i) words
                && bloomGetBit (bloomH2 i) words
                && bloomGetBit (bloomH3 i) words
            queryLoop (i + 1) (if hit then hits + 1 else hits)
    queryLoop 0 0

let prepareBitsBloomFilter5000 (n: int) : int -> int =
    let cap = max 0 n
    fun count ->
        let k = if count >= 0 then count else cap
        runBloom k

// ============================================================================
// 5. AlgoSlidingWindow5000
// ============================================================================

let private slidingWindowMax (k: int) (xs: int array) (n: int) : int =
    let deq = Array.zeroCreate n
    let rec popBack hd tl v =
        if tl <= hd then tl
        else
            let idx = deq.[tl - 1]
            if xs.[idx] <= v then popBack hd (tl - 1) v
            else tl
    let rec step i hd tl acc =
        if i >= n then acc
        else
            let v = xs.[i]
            let hd1 =
                if hd < tl && deq.[hd] <= i - k then hd + 1
                else hd
            let tl1 = popBack hd1 tl v
            deq.[tl1] <- i
            let tl2 = tl1 + 1
            let acc' =
                if i >= k - 1 then
                    let bestIdx = deq.[hd1]
                    eucMod (acc + xs.[bestIdx]) 1000003
                else
                    acc
            step (i + 1) hd1 tl2 acc'
    step 0 0 0 0

let private largestRect (heights: int array) (n: int) : int =
    let stk = Array.zeroCreate (n + 1)
    let rec popLoop i h sp best =
        if sp <= 0 then sp, best
        else
            let topIdx = stk.[sp - 1]
            let topH = heights.[topIdx]
            if topH > h then
                let sp1 = sp - 1
                let width =
                    if sp1 = 0 then i
                    else i - stk.[sp1 - 1] - 1
                let area = topH * width
                popLoop i h sp1 (max best area)
            else
                sp, best
    let rec step i sp best =
        if i > n then best
        else
            let h = if i >= n then 0 else heights.[i]
            let sp1, best1 = popLoop i h sp best
            stk.[sp1] <- i
            step (i + 1) (sp1 + 1) best1
    step 0 0 0

let prepareAlgoSlidingWindow5000 (n: int) : int -> int =
    let xs = Array.init (max 0 n) (fun i -> 1 + eucMod (i * 73 + 19) 1000)
    fun count ->
        let len = min (max 0 count) xs.Length
        let s1 = slidingWindowMax 64 xs len
        let s2 = largestRect xs len
        eucMod (s1 + s2) 1000003

// ============================================================================
// 6. NumDotProduct5000
// ============================================================================

let private dotAndNorm (xs: float array) (ys: float array) (n: int) : float =
    let rec go i dot sx sy =
        if i >= n then
            dot / (sqrt sx * sqrt sy + 1.0) + dot * 0.001
        else
            let a = xs.[i]
            let b = ys.[i]
            go (i + 1) (dot + a * b) (sx + a * a) (sy + b * b)
    go 0 0.0 0.0 0.0

let private taxedSum (rate: float) (xs: float array) (n: int) : float =
    let rec go i acc =
        if i >= n then acc
        else go (i + 1) (acc + xs.[i] * rate + 0.25)
    go 0 0.0

let prepareNumDotProduct5000 (n: int) : int -> int =
    let len0 = max 0 n
    let xs = Array.init len0 (fun i -> float (eucMod (i * 17 + 3) 97) * 0.125 + 0.5)
    let ys = Array.init len0 (fun i -> float (eucMod (i * 31 + 7) 89) * 0.125 + 0.25)
    fun count ->
        let len = min (max 0 count) xs.Length
        let r1 = dotAndNorm xs ys len
        let r2 = dotAndNorm ys xs len
        let r3 = taxedSum 1.07 xs len + taxedSum 1.13 ys len
        eucMod (int (floor ((r1 + r2 + r3 * 0.01) * 100.0))) 1000003

// ============================================================================
// 7. NumNBody50
// ============================================================================

type Body =
    { X: float
      Y: float
      Z: float
      Vx: float
      Vy: float
      Vz: float
      Mass: float }

let private mkBodies (n: int) : Body array =
    Array.init (max 0 n) (fun i ->
        let fi = float (i + 1)
        { X = sin (fi * 0.7) * 2.5
          Y = cos (fi * 1.1) * 2.5
          Z = sin (fi * 1.7) * 1.2
          Vx = cos (fi * 0.5) * 0.2
          Vy = sin (fi * 0.9) * 0.2
          Vz = cos (fi * 1.3) * 0.1
          Mass = 0.5 + float (eucMod i 5) * 0.25 })

let private stepNBodyOnce (dt: float) (bodies: Body array) : Body array =
    let n = bodies.Length
    Array.init n (fun k ->
        let bk = bodies.[k]
        let rec foldBefore i vx vy vz =
            if i >= k then vx, vy, vz
            else
                let bi = bodies.[i]
                let dx = bi.X - bk.X
                let dy = bi.Y - bk.Y
                let dz = bi.Z - bk.Z
                let d2 = dx * dx + dy * dy + dz * dz + 0.01
                let invDist = 1.0 / sqrt d2
                let mag = dt * invDist * invDist * invDist
                foldBefore
                    (i + 1)
                    (vx + dx * bi.Mass * mag)
                    (vy + dy * bi.Mass * mag)
                    (vz + dz * bi.Mass * mag)
        let rec foldAfter j vx vy vz =
            if j >= n then vx, vy, vz
            else
                let bj = bodies.[j]
                let dx = bk.X - bj.X
                let dy = bk.Y - bj.Y
                let dz = bk.Z - bj.Z
                let d2 = dx * dx + dy * dy + dz * dz + 0.01
                let invDist = 1.0 / sqrt d2
                let mag = dt * invDist * invDist * invDist
                foldAfter
                    (j + 1)
                    (vx - dx * bj.Mass * mag)
                    (vy - dy * bj.Mass * mag)
                    (vz - dz * bj.Mass * mag)
        let vx1, vy1, vz1 = foldBefore 0 bk.Vx bk.Vy bk.Vz
        let vx2, vy2, vz2 = foldAfter (k + 1) vx1 vy1 vz1
        { X = bk.X + dt * vx2
          Y = bk.Y + dt * vy2
          Z = bk.Z + dt * vz2
          Vx = vx2
          Vy = vy2
          Vz = vz2
          Mass = bk.Mass })

let private nBodyEnergy (bodies: Body array) : float =
    Array.fold
        (fun acc (b: Body) ->
            let ke = 0.5 * b.Mass * (b.Vx * b.Vx + b.Vy * b.Vy + b.Vz * b.Vz)
            let pos = abs b.X + abs b.Y + abs b.Z
            acc + ke + pos * 0.01)
        0.0
        bodies

let prepareNumNBody50 (_n: int) : int -> int =
    let initialBodies = mkBodies 24
    fun count ->
        let steps = max 0 count
        let rec runSteps s cur =
            if s >= steps then cur
            else runSteps (s + 1) (stepNBodyOnce 0.01 cur)
        let finalBodies = runSteps 0 initialBodies
        let e = nBodyEnergy finalBodies
        eucMod (int (floor (e * 1000.0))) 1000003

// ============================================================================
// 8. NumKMeans200
// ============================================================================

type Pt =
    { Px: float
      Py: float }

let private mkPoints (n: int) : Pt array =
    Array.init (max 0 n) (fun i ->
        let cluster = eucMod i 8
        let bx = float (eucMod cluster 4) * 10.0
        let by = float (cluster / 4) * 10.0
        let jx = float (eucMod (i * 37 + 11) 29 - 14) * 0.25
        let jy = float (eucMod (i * 53 + 7) 29 - 14) * 0.25
        { Px = bx + jx; Py = by + jy })

let private runKMeans (k: int) (iters: int) (pts: Pt array) (n: int) : float =
    let cx = Array.init k (fun i -> let idx = i * 19 in if idx < n then pts.[idx].Px else 0.0)
    let cy = Array.init k (fun i -> let idx = i * 19 in if idx < n then pts.[idx].Py else 0.0)
    let sx = Array.zeroCreate k
    let sy = Array.zeroCreate k
    let cnt = Array.zeroCreate k
    let rec resetAcc c =
        if c < k then
            sx.[c] <- 0.0
            sy.[c] <- 0.0
            cnt.[c] <- 0
            resetAcc (c + 1)
    let rec findNearest c px py bestC bestD =
        if c >= k then bestC
        else
            let dx = px - cx.[c]
            let dy = py - cy.[c]
            let d = dx * dx + dy * dy
            if d < bestD then findNearest (c + 1) px py c d
            else findNearest (c + 1) px py bestC bestD
    let rec assignAll i =
        if i < n then
            let p = pts.[i]
            let best = findNearest 0 p.Px p.Py 0 1.0e18
            sx.[best] <- sx.[best] + p.Px
            sy.[best] <- sy.[best] + p.Py
            cnt.[best] <- cnt.[best] + 1
            assignAll (i + 1)
    let rec updateCentroids c =
        if c < k then
            let count = cnt.[c]
            if count > 0 then
                let inv = 1.0 / float count
                cx.[c] <- sx.[c] * inv
                cy.[c] <- sy.[c] * inv
            updateCentroids (c + 1)
    let rec iterLoop it =
        if it < iters then
            resetAcc 0
            assignAll 0
            updateCentroids 0
            iterLoop (it + 1)
    iterLoop 0
    let rec sumCentroids c acc =
        if c >= k then acc
        else sumCentroids (c + 1) (acc + cx.[c] * float (c + 1) + cy.[c] * 2.0)
    sumCentroids 0 0.0

let prepareNumKMeans200 (n: int) : int -> int =
    let pts = mkPoints n
    fun count ->
        let len = min (max 0 count) pts.Length
        let s = runKMeans 8 15 pts len
        eucMod (int (floor (s * 100.0)) + 1000003) 1000003

// ============================================================================
// 9. NumImageBlur32
// ============================================================================

let private filterImage (sz: int) (img: int array) : int =
    if sz < 3 || img.Length < sz * sz then
        0
    else
        let blur = Array.zeroCreate (sz * sz)
        let rec blurCols x xEnd r0 r1 r2 =
            if x < xEnd then
                let p00 = img.[r0 + x - 1]
                let p01 = img.[r0 + x]
                let p02 = img.[r0 + x + 1]
                let p10 = img.[r1 + x - 1]
                let p11 = img.[r1 + x]
                let p12 = img.[r1 + x + 1]
                let p20 = img.[r2 + x - 1]
                let p21 = img.[r2 + x]
                let p22 = img.[r2 + x + 1]
                blur.[r1 + x] <- (p00 + p01 * 2 + p02 + p10 * 2 + p11 * 4 + p12 * 2 + p20 + p21 * 2 + p22) / 16
                blurCols (x + 1) xEnd r0 r1 r2
        let rec blurRows y yEnd =
            if y < yEnd then
                blurCols 1 (sz - 1) ((y - 1) * sz) (y * sz) ((y + 1) * sz)
                blurRows (y + 1) yEnd
        blurRows 1 (sz - 1)
        let rec sobelCols x xEnd r0 r1 r2 acc =
            if x >= xEnd then acc
            else
                let p00 = blur.[r0 + x - 1]
                let p01 = blur.[r0 + x]
                let p02 = blur.[r0 + x + 1]
                let p10 = blur.[r1 + x - 1]
                let p12 = blur.[r1 + x + 1]
                let p20 = blur.[r2 + x - 1]
                let p21 = blur.[r2 + x]
                let p22 = blur.[r2 + x + 1]
                let gx = (p02 + p12 * 2 + p22) - (p00 + p10 * 2 + p20)
                let gy = (p20 + p21 * 2 + p22) - (p00 + p01 * 2 + p02)
                let mag = abs gx + abs gy
                sobelCols (x + 1) xEnd r0 r1 r2 (eucMod (acc * 3 + mag) 1000003)
        let rec sobelRows y yEnd acc =
            if y >= yEnd then acc
            else
                let acc' = sobelCols 1 (sz - 1) ((y - 1) * sz) (y * sz) ((y + 1) * sz) acc
                sobelRows (y + 1) yEnd acc'
        sobelRows 1 (sz - 1) 0

let prepareNumImageBlur32 (n: int) : int -> int =
    let sz0 = max 0 n
    let img = Array.init (sz0 * sz0) (fun i -> eucMod (i * 53 + 17) 256)
    fun count ->
        let sz = min (max 0 count) sz0
        filterImage sz img

// ============================================================================
// 10. NumMatMul24
// ============================================================================

let private matMul (n: int) (a: float array) (b: float array) : float =
    if a.Length < n * n || b.Length < n * n then
        0.0
    else
        let c = Array.zeroCreate (n * n)
        let rec jLoop j rowI rowK aik =
            if j < n then
                c.[rowI + j] <- c.[rowI + j] + aik * b.[rowK + j]
                jLoop (j + 1) rowI rowK aik
        let rec kLoop k rowI =
            if k < n then
                let aik = a.[rowI + k]
                jLoop 0 rowI (k * n) aik
                kLoop (k + 1) rowI
        let rec iLoop i =
            if i < n then
                kLoop 0 (i * n)
                iLoop (i + 1)
        iLoop 0
        let total = n * n
        let rec sumMat idx acc =
            if idx >= total then acc
            else sumMat (idx + 1) (acc + c.[idx])
        sumMat 0 0.0

let prepareNumMatMul24 (n: int) : int -> int =
    let n0 = max 0 n
    let total = n0 * n0
    let a = Array.init total (fun i -> float (eucMod (i * 13 + 5) 23) * 0.25)
    let b = Array.init total (fun i -> float (eucMod (i * 19 + 7) 29) * 0.25)
    fun count ->
        let sz = min (max 0 count) n0
        let s = matMul sz a b
        eucMod (int (floor (s * 10.0))) 1000003

// ============================================================================
// 11. TextJsonPrinter500
// ============================================================================

type Json =
    | JNull
    | JBool of bool
    | JInt of int
    | JStr of string
    | JArr of Json array
    | JObj of (string * Json) array

let private escapeJsonStr (s: string) : string =
    let body =
        String.collect
            (fun c ->
                match c with
                | '"' -> "\\\""
                | '\\' -> "\\\\"
                | '\n' -> "\\n"
                | _ -> string c)
            s
    "\"" + body + "\""

let rec private printJson (j: Json) : string =
    match j with
    | JNull -> "null"
    | JBool b -> if b then "true" else "false"
    | JInt n -> string n
    | JStr s -> escapeJsonStr s
    | JArr xs ->
        "[" + System.String.Join(",", Array.map printJson xs) + "]"
    | JObj kvs ->
        let parts = Array.map (fun (k, v) -> escapeJsonStr k + ":" + printJson v) kvs
        "{" + System.String.Join(",", parts) + "}"

let private mkJsonItem (i: int) : Json =
    let suffix = if eucMod i 7 = 0 then "\\\"ok" else ""
    let tag3 = if eucMod i 4 = 0 then JNull else JStr "std"
    JObj
        [| "id", JInt i
           "name", JStr ("item_" + string i + suffix)
           "active", JBool (eucMod i 2 = 0)
           "tags", JArr [| JInt (eucMod i 5); JInt (eucMod (i * 3) 11); tag3 |] |]

let prepareTextJsonPrinter500 (n: int) : int -> int =
    let items = Array.init (max 0 n) mkJsonItem
    fun count ->
        let k = min (max 0 count) items.Length
        let slice = if k = items.Length then items else Array.sub items 0 k
        let out = printJson (JArr slice)
        let len, h = hashStrAndLen out
        eucMod (len * 17 + h) 1000003

// ============================================================================
// 12. TextJsonDiff200
// ============================================================================

type JVal =
    | JVNull
    | JVBool of bool
    | JVInt of int
    | JVStr of string
    | JVArr of JVal array
    | JVObj of Map<string, JVal>

type Patch =
    | Added of string * JVal
    | Removed of string
    | Changed of string * JVal
    | Nested of string * Patch array

let rec private jvalEq (a: JVal) (b: JVal) : bool =
    match a with
    | JVNull ->
        match b with
        | JVNull -> true
        | _ -> false
    | JVBool x ->
        match b with
        | JVBool y -> x = y
        | _ -> false
    | JVInt x ->
        match b with
        | JVInt y -> x = y
        | _ -> false
    | JVStr x ->
        match b with
        | JVStr y -> x = y
        | _ -> false
    | JVArr xs ->
        match b with
        | JVArr ys ->
            if xs.Length <> ys.Length then false
            else
                let rec eqArr i =
                    if i >= xs.Length then true
                    elif jvalEq xs.[i] ys.[i] then eqArr (i + 1)
                    else false
                eqArr 0
        | _ -> false
    | JVObj ma ->
        match b with
        | JVObj mb ->
            let ea = Map.toArray ma
            let eb = Map.toArray mb
            if ea.Length <> eb.Length then false
            else
                let rec eqMap i =
                    if i >= ea.Length then true
                    else
                        let ka, va = ea.[i]
                        let kb, vb = eb.[i]
                        if ka = kb && jvalEq va vb then eqMap (i + 1)
                        else false
                eqMap 0
        | _ -> false

let rec private diffObj (a: Map<string, JVal>) (b: Map<string, JVal>) : Patch array =
    let onA =
        Map.fold
            (fun acc k va ->
                match Map.tryFind k b with
                | None -> Removed k :: acc
                | Some vb ->
                    if jvalEq va vb then
                        acc
                    else
                        match va with
                        | JVObj ma ->
                            match vb with
                            | JVObj mb ->
                                let sub = diffObj ma mb
                                if sub.Length = 0 then acc else Nested (k, sub) :: acc
                            | _ -> Changed (k, vb) :: acc
                        | _ -> Changed (k, vb) :: acc)
            []
            a
    let onB =
        Map.fold
            (fun acc k vb ->
                if Map.containsKey k a then acc else Added (k, vb) :: acc)
            onA
            b
    onB |> List.rev |> Array.ofList

let rec private scorePatch (p: Patch) : int =
    match p with
    | Added _ -> 3
    | Removed _ -> 5
    | Changed (_, v) ->
        match v with
        | JVInt n -> 7 + eucMod n 19
        | JVBool b -> if b then 11 else 13
        | _ -> 17
    | Nested (_, ps) ->
        Array.fold (fun a sub -> eucMod (a * 3 + scorePatch sub) 1000003) 1 ps

let private mkDiffNode (variant: int) (i: int) : Map<string, JVal> =
    let meta =
        Map.empty
        |> Map.add "ver" (JVInt (1 + (if variant = 1 && eucMod i 4 = 0 then 1 else 0)))
        |> Map.add "tag" (JVStr (if variant = 1 && eucMod i 6 = 0 then "new" else "old"))
    let baseMap =
        Map.empty
        |> Map.add "id" (JVInt i)
        |> Map.add "score" (JVInt (eucMod (i * 13 + variant * (if eucMod i 5 = 0 then 7 else 0)) 500))
        |> Map.add "flag" (JVBool (eucMod (i + variant * (if eucMod i 9 = 0 then 1 else 0)) 2 = 0))
        |> Map.add "meta" (JVObj meta)
    if variant = 0 && eucMod i 11 = 0 then Map.add "legacy" JVNull baseMap
    elif variant = 1 && eucMod i 13 = 0 then Map.add "extra" (JVInt (i + 1)) baseMap
    else baseMap

let prepareTextJsonDiff200 (n: int) : int -> int =
    let len0 = max 0 n
    let lefts = Array.init len0 (mkDiffNode 0)
    let rights = Array.init len0 (mkDiffNode 1)
    fun count ->
        let k = min (max 0 count) lefts.Length
        let rec go i acc =
            if i >= k then acc
            else
                let ps = diffObj lefts.[i] rights.[i]
                let acc' = Array.fold (fun s p -> eucMod (s * 7 + scorePatch p) 1000003) acc ps
                go (i + 1) acc'
        go 0 0

// ============================================================================
// 13. TextCsvReport500
// ============================================================================

type RowStats =
    { Count: int
      TotalCents: int
      MaxCents: int }

let private parseCsvFields (line: string) : string array =
    let chars = line.ToCharArray()
    let n = chars.Length
    let rec go i inQ (cur: char list) (acc: string list) =
        if i >= n then
            (charsRevToString cur :: acc) |> List.rev |> Array.ofList
        else
            let c = chars.[i]
            if c = '"' then
                if inQ && i + 1 < n && chars.[i + 1] = '"' then
                    go (i + 2) true ('"' :: cur) acc
                else
                    go (i + 1) (not inQ) cur acc
            elif c = ',' && not inQ then
                go (i + 1) false [] (charsRevToString cur :: acc)
            else
                go (i + 1) inQ (c :: cur) acc
    go 0 false [] []

let private parseIntSimple (s: string) : int =
    let chars = s.ToCharArray()
    let n = chars.Length
    let rec go i acc =
        if i >= n then acc
        else
            let c = chars.[i]
            if c >= '0' && c <= '9' then go (i + 1) (acc * 10 + (int c - 48))
            else acc
    go 0 0

let private updateRowStats (cat: string) (amt: int) (m: Map<string, RowStats>) : Map<string, RowStats> =
    if cat = "" then
        m
    else
        let existing = Map.tryFind cat m
        match existing with
        | None ->
            Map.add cat { Count = 1; TotalCents = amt; MaxCents = amt } m
        | Some st ->
            Map.add
                cat
                { Count = st.Count + 1
                  TotalCents = st.TotalCents + amt
                  MaxCents = max st.MaxCents amt }
                m

let private processCsv (text: string) (maxLines: int) : int =
    let lines = text.Split([| '\n' |])
    let limit = min (max 0 maxLines) lines.Length
    let rec foldLines i (m: Map<string, RowStats>) =
        if i >= limit then m
        else
            let cols = parseCsvFields lines.[i]
            let cat = if cols.Length > 1 then cols.[1] else ""
            let qty = parseIntSimple (if cols.Length > 2 then cols.[2] else "0")
            let price = parseIntSimple (if cols.Length > 3 then cols.[3] else "0")
            let amt = qty * price
            foldLines (i + 1) (updateRowStats cat amt m)
    let agg = foldLines 0 Map.empty
    Map.fold
        (fun acc _ st -> eucMod (acc * 31 + st.Count * 7 + st.TotalCents + st.MaxCents) 1000003)
        0
        agg

let private mkCsv (n: int) : string =
    let cats = [| "books"; "food"; "tech"; "home"; "music"; "games"; "tools"; "sport" |]
    let lines =
        Array.init (max 0 n) (fun i ->
            let cat = cats.[eucMod i 8]
            let qty = 1 + eucMod (i * 3) 9
            let price = 100 + eucMod (i * 47 + 19) 900
            let note =
                if eucMod i 5 = 0 then "\"item, " + string i + "\""
                else "item_" + string i
            string i + "," + cat + "," + string qty + "," + string price + "," + note)
    System.String.Join("\n", lines)

let prepareTextCsvReport500 (n: int) : int -> int =
    let csv = mkCsv n
    fun count -> processCsv csv count

// ============================================================================
// 14. TextMarkdownRender200
// ============================================================================

type MdInline =
    | Plain of string
    | Code of string
    | Bold of string

type MdBlock =
    | Heading of int * MdInline array
    | ListItem of MdInline array
    | Paragraph of MdInline array

let private parseInlines (s: string) : MdInline array =
    let chars = s.ToCharArray()
    let n = chars.Length
    let sliceStr startIdx endIdx =
        let e = min endIdx n
        let st = min startIdx e
        if e > st then System.String(chars, st, e - st) else ""
    let flush (buf: char list) (acc: MdInline list) =
        match buf with
        | [] -> acc
        | _ -> Plain (charsRevToString buf) :: acc
    let rec findChar ch i =
        if i >= n then n
        elif chars.[i] = ch then i
        else findChar ch (i + 1)
    let rec go i (buf: char list) (acc: MdInline list) =
        if i >= n then
            flush buf acc |> List.rev |> Array.ofList
        else
            let c = chars.[i]
            if c = '`' then
                let endIdx = findChar '`' (i + 1)
                let acc1 = Code (sliceStr (i + 1) endIdx) :: flush buf acc
                go (endIdx + 1) [] acc1
            elif c = '*' && i + 1 < n && chars.[i + 1] = '*' then
                let endIdx = findChar '*' (i + 2)
                let acc1 = Bold (sliceStr (i + 2) endIdx) :: flush buf acc
                go (endIdx + 2) [] acc1
            else
                go (i + 1) (c :: buf) acc
    go 0 [] []

let private dropChars (k: int) (s: string) : string =
    let chars = s.ToCharArray()
    if chars.Length > k then System.String(chars, k, chars.Length - k) else ""

let private parseMdLine (line: string) : MdBlock =
    if line.StartsWith("###") then Heading (3, parseInlines (dropChars 4 line))
    elif line.StartsWith("##") then Heading (2, parseInlines (dropChars 3 line))
    elif line.StartsWith("#") then Heading (1, parseInlines (dropChars 2 line))
    elif line.StartsWith("- ") then ListItem (parseInlines (dropChars 2 line))
    else Paragraph (parseInlines line)

let private renderMdInline (inl: MdInline) : string =
    match inl with
    | Plain s -> s
    | Code s -> "<code>" + s + "</code>"
    | Bold s -> "<strong>" + s + "</strong>"

let private renderMdBlock (blk: MdBlock) : string =
    match blk with
    | Heading (lvl, xs) ->
        let tag = "h" + string lvl
        "<" + tag + ">" + System.String.Join("", Array.map renderMdInline xs) + "</" + tag + ">"
    | ListItem xs ->
        "<li>" + System.String.Join("", Array.map renderMdInline xs) + "</li>"
    | Paragraph xs ->
        "<p>" + System.String.Join("", Array.map renderMdInline xs) + "</p>"

let private mkMdDoc (n: int) : string =
    let lines =
        Array.init (max 0 n) (fun i ->
            match eucMod i 5 with
            | 0 -> "# Section " + string i + " with `code_" + string i + "`"
            | 1 -> "## Sub **bold" + string i + "** item"
            | 2 -> "- bullet `k" + string i + "` and **val" + string i + "**"
            | 3 -> "### Note " + string i
            | _ -> "Plain text line " + string i + " with `inline` and **emphasis** end.")
    System.String.Join("\n", lines)

let prepareTextMarkdownRender200 (n: int) : int -> int =
    let doc = mkMdDoc n
    fun count ->
        let lines = doc.Split([| '\n' |])
        let limit = min (max 0 count) lines.Length
        let rendered = Array.init limit (fun i -> renderMdBlock (parseMdLine lines.[i]))
        let html = System.String.Join("\n", rendered)
        let len, h = hashStrAndLen html
        eucMod (len * 13 + h) 1000003

// ============================================================================
// 15. TextLz77Rle1000
// ============================================================================

type LzToken =
    | LzLiteral of int
    | LzMatch of int * int

let private lzCompress (input: int array) (n: int) : LzToken array =
    let rec matchLen p1 p2 acc =
        if acc >= 18 || p2 + acc >= n then acc
        elif input.[p1 + acc] = input.[p2 + acc] then matchLen p1 p2 (acc + 1)
        else acc
    let rec findBest pos bestDist bestLen cur =
        if cur >= pos then bestDist, bestLen
        else
            let l = matchLen cur pos 0
            if l > bestLen then findBest pos (pos - cur) l (cur + 1)
            else findBest pos bestDist bestLen (cur + 1)
    let rec go pos acc =
        if pos >= n then acc |> List.rev |> Array.ofList
        else
            let winStart = max 0 (pos - 64)
            let dist, len = findBest pos 0 0 winStart
            if len >= 3 then
                go (pos + len) (LzMatch (dist, len) :: acc)
            else
                go (pos + 1) (LzLiteral input.[pos] :: acc)
    go 0 []

let private lzDecompress (tokens: LzToken array) : int array =
    let out = ResizeArray<int>()
    let rec copyRun dist rem =
        if rem > 0 then
            let v = out.[out.Count - dist]
            out.Add(v)
            copyRun dist (rem - 1)
    let rec go i =
        if i < tokens.Length then
            match tokens.[i] with
            | LzLiteral b -> out.Add(b)
            | LzMatch (dist, len) -> copyRun dist len
            go (i + 1)
    go 0
    out.ToArray()

let private lzChecksum (xs: int array) : int =
    Array.fold (fun acc v -> eucMod (acc * 31 + v) 1000003) 0 xs

let private mkLzInput (n: int) : int array =
    Array.init (max 0 n) (fun i ->
        let blk = eucMod i 32
        if blk < 16 then 65 + eucMod blk 6
        else 65 + eucMod (i * 7 + blk) 12)

let prepareTextLz77Rle1000 (n: int) : int -> int =
    let input = mkLzInput n
    fun count ->
        let len = min (max 0 count) input.Length
        let toks = lzCompress input len
        let rt = lzDecompress toks
        eucMod (toks.Length * 17 + lzChecksum rt) 1000003

// ============================================================================
// 16. AppInventoryReducer2000
// ============================================================================

type ItemRec =
    { Sku: int
      Name: string
      Qty: int
      Reserved: int
      PriceCents: int
      Bin: int
      Category: int }

type AddItemRec =
    { Sku: int
      Name: string
      PriceCents: int
      Category: int
      Bin: int }

type SkuDeltaRec =
    { Sku: int
      Delta: int }

type RepriceRec =
    { Sku: int
      NewPrice: int }

type MoveBinRec =
    { Sku: int
      NewBin: int }

type RenameRec =
    { Sku: int
      NewName: string }

type DiscountCatRec =
    { Category: int
      Pct: int }

type AuditRec =
    { Tag: int }

type InvAction =
    | AddItem of AddItemRec
    | Restock of SkuDeltaRec
    | Sell of SkuDeltaRec
    | Reserve of SkuDeltaRec
    | Release of SkuDeltaRec
    | Reprice of RepriceRec
    | MoveBin of MoveBinRec
    | Rename of RenameRec
    | DiscountCat of DiscountCatRec
    | Audit of AuditRec

type InvState =
    { Items: Map<int, ItemRec>
      Revenue: int
      Audits: int }

let private reduceInv (st: InvState) (action: InvAction) : InvState =
    match action with
    | AddItem r ->
        let item =
            { Sku = r.Sku
              Name = r.Name
              Qty = 10
              Reserved = 0
              PriceCents = r.PriceCents
              Bin = r.Bin
              Category = r.Category }
        { st with Items = Map.add r.Sku item st.Items }
    | Restock r ->
        match Map.tryFind r.Sku st.Items with
        | None -> st
        | Some it -> { st with Items = Map.add r.Sku { it with Qty = it.Qty + r.Delta } st.Items }
    | Sell r ->
        match Map.tryFind r.Sku st.Items with
        | None -> st
        | Some it ->
            let avail = it.Qty - it.Reserved
            let sold = min avail r.Delta
            if sold <= 0 then st
            else
                { st with
                    Items = Map.add r.Sku { it with Qty = it.Qty - sold } st.Items
                    Revenue = eucMod (st.Revenue + sold * it.PriceCents) 1000003 }
    | Reserve r ->
        match Map.tryFind r.Sku st.Items with
        | None -> st
        | Some it ->
            let takeAmt = min (it.Qty - it.Reserved) r.Delta
            { st with Items = Map.add r.Sku { it with Reserved = it.Reserved + takeAmt } st.Items }
    | Release r ->
        match Map.tryFind r.Sku st.Items with
        | None -> st
        | Some it ->
            let rel = min it.Reserved r.Delta
            { st with Items = Map.add r.Sku { it with Reserved = it.Reserved - rel } st.Items }
    | Reprice r ->
        match Map.tryFind r.Sku st.Items with
        | None -> st
        | Some it -> { st with Items = Map.add r.Sku { it with PriceCents = r.NewPrice } st.Items }
    | MoveBin r ->
        match Map.tryFind r.Sku st.Items with
        | None -> st
        | Some it -> { st with Items = Map.add r.Sku { it with Bin = r.NewBin } st.Items }
    | Rename r ->
        match Map.tryFind r.Sku st.Items with
        | None -> st
        | Some it -> { st with Items = Map.add r.Sku { it with Name = r.NewName } st.Items }
    | DiscountCat r ->
        let items' =
            Map.map
                (fun _ (it: ItemRec) ->
                    if it.Category = r.Category then
                        { it with PriceCents = max 10 ((it.PriceCents * (100 - r.Pct)) / 100) }
                    else
                        it)
                st.Items
        { st with Items = items' }
    | Audit r ->
        { st with Audits = eucMod (st.Audits + r.Tag + Map.count st.Items) 1000003 }

let private buildInvActions (n: int) : InvAction array =
    Array.init (max 0 n) (fun i ->
        if i < 64 then
            AddItem
                { Sku = i
                  Name = "sku_" + string i
                  PriceCents = 100 + eucMod (i * 37) 900
                  Category = eucMod i 6
                  Bin = eucMod i 16 }
        else
            let sku = eucMod (i * 23 + 7) 64
            match eucMod i 10 with
            | 0 -> Restock { Sku = sku; Delta = 1 + eucMod i 12 }
            | 1 -> Sell { Sku = sku; Delta = 1 + eucMod i 7 }
            | 2 -> Reserve { Sku = sku; Delta = 1 + eucMod i 5 }
            | 3 -> Release { Sku = sku; Delta = 1 + eucMod i 4 }
            | 4 -> Reprice { Sku = sku; NewPrice = 120 + eucMod (i * 19) 800 }
            | 5 -> MoveBin { Sku = sku; NewBin = eucMod (i * 5) 16 }
            | 6 -> Rename { Sku = sku; NewName = "rn_" + string (eucMod i 31) }
            | 7 -> Sell { Sku = sku; Delta = 2 }
            | 8 ->
                if eucMod i 40 = 8 then DiscountCat { Category = eucMod i 6; Pct = 5 }
                else Restock { Sku = sku; Delta = 3 }
            | _ -> Audit { Tag = eucMod i 97 })

let prepareAppInventoryReducer2000 (n: int) : int -> int =
    let acts = buildInvActions n
    fun count ->
        let limit = min (max 0 count) acts.Length
        let rec go i st =
            if i >= limit then st
            else go (i + 1) (reduceInv st acts.[i])
        let final = go 0 { Items = Map.empty; Revenue = 0; Audits = 0 }
        let stockHash =
            Map.fold
                (fun acc _ (it: ItemRec) ->
                    eucMod (acc * 7 + it.Qty * 3 + it.Reserved + it.PriceCents + it.Bin) 1000003)
                0
                final.Items
        eucMod (final.Revenue + final.Audits * 13 + stockHash) 1000003

// ============================================================================
// 17. AppOrderBook1000
// ============================================================================

type Side =
    | Buy
    | Sell

type Order =
    { Id: int
      Side: Side
      Price: int
      Qty: int }

type Book =
    { Bids: Map<int, Order array>
      Asks: Map<int, Order array>
      Volume: int
      Turnover: int }

type MatchLevelResult =
    { Rem: int
      Rest: Order array
      Filled: int }

let private addLevel (price: int) (ord: Order) (m: Map<int, Order array>) : Map<int, Order array> =
    match Map.tryFind price m with
    | None -> Map.add price [| ord |] m
    | Some xs -> Map.add price (Array.append xs [| ord |]) m

let private matchLevel (qty0: int) (queue: Order array) : MatchLevelResult =
    let n = queue.Length
    let rec go i rem filled (kept: Order list) =
        if i >= n then
            { Rem = rem
              Rest = kept |> List.rev |> Array.ofList
              Filled = filled }
        else
            let o = queue.[i]
            if rem <= 0 then
                go (i + 1) 0 filled (o :: kept)
            elif o.Qty <= rem then
                go (i + 1) (rem - o.Qty) (filled + o.Qty) kept
            else
                go (i + 1) 0 (filled + rem) ({ o with Qty = o.Qty - rem } :: kept)
    go 0 qty0 0 []

let rec private matchBuy (ord: Order) (bk: Book) : Book =
    if ord.Qty <= 0 then
        bk
    elif not (Map.isEmpty bk.Asks) then
        let askPrice, queue = Map.minKeyValue bk.Asks
        if askPrice <= ord.Price then
            let res = matchLevel ord.Qty queue
            let asks' =
                if res.Rest.Length = 0 then Map.remove askPrice bk.Asks
                else Map.add askPrice res.Rest bk.Asks
            let bk' =
                { bk with
                    Asks = asks'
                    Volume = eucMod (bk.Volume + res.Filled) 1000003
                    Turnover = eucMod (bk.Turnover + res.Filled * askPrice) 1000003 }
            matchBuy { ord with Qty = res.Rem } bk'
        else
            { bk with Bids = addLevel ord.Price ord bk.Bids }
    else
        { bk with Bids = addLevel ord.Price ord bk.Bids }

let rec private matchSell (ord: Order) (bk: Book) : Book =
    if ord.Qty <= 0 then
        bk
    elif not (Map.isEmpty bk.Bids) then
        let bidPrice, queue = Map.maxKeyValue bk.Bids
        if bidPrice >= ord.Price then
            let res = matchLevel ord.Qty queue
            let bids' =
                if res.Rest.Length = 0 then Map.remove bidPrice bk.Bids
                else Map.add bidPrice res.Rest bk.Bids
            let bk' =
                { bk with
                    Bids = bids'
                    Volume = eucMod (bk.Volume + res.Filled) 1000003
                    Turnover = eucMod (bk.Turnover + res.Filled * bidPrice) 1000003 }
            matchSell { ord with Qty = res.Rem } bk'
        else
            { bk with Asks = addLevel ord.Price ord bk.Asks }
    else
        { bk with Asks = addLevel ord.Price ord bk.Asks }

let private processOrder (bk: Book) (ord: Order) : Book =
    match ord.Side with
    | Buy -> matchBuy ord bk
    | Sell -> matchSell ord bk

let private buildOrders (n: int) : Order array =
    Array.init (max 0 n) (fun i ->
        let side = if eucMod i 2 = 0 then Buy else Sell
        let price = 95 + eucMod (i * 17 + 3) 20
        let qty = 1 + eucMod (i * 7 + 2) 15
        { Id = i; Side = side; Price = price; Qty = qty })

let prepareAppOrderBook1000 (n: int) : int -> int =
    let ords = buildOrders n
    fun count ->
        let limit = min (max 0 count) ords.Length
        let rec go i bk =
            if i >= limit then bk
            else go (i + 1) (processOrder bk ords.[i])
        let final = go 0 { Bids = Map.empty; Asks = Map.empty; Volume = 0; Turnover = 0 }
        let bidCount = Map.fold (fun a _ (xs: Order array) -> a + xs.Length) 0 final.Bids
        let askCount = Map.fold (fun a _ (xs: Order array) -> a + xs.Length) 0 final.Asks
        eucMod (final.Turnover + final.Volume * 7 + bidCount * 13 + askCount * 19) 1000003

// ============================================================================
// 18. AppBankLedger2000
// ============================================================================

type Tx =
    | Deposit of string * int
    | Withdraw of string * int
    | Transfer of string * string * int

type Ledger =
    { Balances: Map<string, int>
      Rejected: int
      Fees: int }

let private applyTx (st: Ledger) (tx: Tx) : Ledger =
    match tx with
    | Deposit (acc, amt) ->
        let cur = match Map.tryFind acc st.Balances with Some v -> v | None -> 0
        { st with Balances = Map.add acc (cur + amt) st.Balances }
    | Withdraw (acc, amt) ->
        let cur = match Map.tryFind acc st.Balances with Some v -> v | None -> 0
        if cur < amt then
            { st with Rejected = st.Rejected + 1 }
        else
            { st with Balances = Map.add acc (cur - amt) st.Balances }
    | Transfer (src, dst, amt) ->
        let fee = max 1 (amt / 50)
        let curSrc = match Map.tryFind src st.Balances with Some v -> v | None -> 0
        if src = dst || curSrc < amt + fee then
            { st with Rejected = st.Rejected + 1 }
        else
            let curDst = match Map.tryFind dst st.Balances with Some v -> v | None -> 0
            let b1 = Map.add src (curSrc - amt - fee) st.Balances
            let b2 = Map.add dst (curDst + amt) b1
            { st with Balances = b2; Fees = eucMod (st.Fees + fee) 1000003 }

let private buildTxs (n: int) : Tx array =
    let accts = Array.init 64 (fun i -> "acct_" + string i)
    let acctAt k = accts.[eucMod k 64]
    Array.init (max 0 n) (fun i ->
        if i < 64 then
            Deposit (acctAt i, 500 + eucMod (i * 37) 500)
        else
            match eucMod i 5 with
            | 0 -> Deposit (acctAt (i * 7), 50 + eucMod (i * 13) 200)
            | 1 -> Withdraw (acctAt (i * 11), 30 + eucMod (i * 17) 300)
            | _ -> Transfer (acctAt (i * 13 + 3), acctAt (i * 29 + 7), 20 + eucMod (i * 19) 180))

let prepareAppBankLedger2000 (n: int) : int -> int =
    let txs = buildTxs n
    fun count ->
        let limit = min (max 0 count) txs.Length
        let rec go i st =
            if i >= limit then st
            else go (i + 1) (applyTx st txs.[i])
        let final = go 0 { Balances = Map.empty; Rejected = 0; Fees = 0 }
        let balSum = Map.fold (fun a _ b -> eucMod (a * 3 + b) 1000003) 0 final.Balances
        eucMod (balSum + final.Fees * 7 + final.Rejected * 19) 1000003

// ============================================================================
// 19. AppSalesJoin1000
// ============================================================================

type Product =
    { ProdId: int
      Cat: int
      UnitPrice: int
      Cost: int }

type Sale =
    { ProdId: int
      Region: int
      Qty: int }

type GroupAgg =
    { Revenue: int
      Profit: int
      Units: int }

let private runSalesJoin (prods: Product array) (sales: Sale array) (saleLimit: int) : int =
    let prodMap =
        Array.fold (fun m (p: Product) -> Map.add p.ProdId p m) Map.empty prods
    let rec foldSales i (m: Map<int * int, GroupAgg>) =
        if i >= saleLimit then m
        else
            let s = sales.[i]
            let m' =
                match Map.tryFind s.ProdId prodMap with
                | None -> m
                | Some p ->
                    let key = s.Region, p.Cat
                    let rev = s.Qty * p.UnitPrice
                    let prof = s.Qty * (p.UnitPrice - p.Cost)
                    match Map.tryFind key m with
                    | None ->
                        Map.add key { Revenue = rev; Profit = prof; Units = s.Qty } m
                    | Some g ->
                        Map.add
                            key
                            { Revenue = g.Revenue + rev
                              Profit = g.Profit + prof
                              Units = g.Units + s.Qty }
                            m
            foldSales (i + 1) m'
    let grouped = foldSales 0 Map.empty
    let values = grouped |> Map.toArray |> Array.map snd
    let sorted = Array.sortWith (fun (a: GroupAgg) (b: GroupAgg) -> compare b.Profit a.Profit) values
    Array.fold
        (fun acc (g: GroupAgg) -> eucMod (acc * 31 + g.Revenue + g.Profit * 3 + g.Units) 1000003)
        0
        sorted

let private buildProducts (n: int) : Product array =
    Array.init (max 0 n) (fun i ->
        let cost = 20 + eucMod (i * 19 + 5) 180
        { ProdId = i
          Cat = eucMod i 10
          UnitPrice = cost + 10 + eucMod (i * 13) 90
          Cost = cost })

let private buildSales (n: int) : Sale array =
    Array.init (max 0 n) (fun i ->
        { ProdId = eucMod (i * 37 + 11) 120
          Region = eucMod (i * 7 + 3) 8
          Qty = 1 + eucMod (i * 5) 12 })

let prepareAppSalesJoin1000 (n: int) : int -> int =
    let prods = buildProducts 100
    let sales = buildSales n
    fun count ->
        let limit = min (max 0 count) sales.Length
        runSalesJoin prods sales limit

// ============================================================================
// 20. AppSpreadsheetEval200
// ============================================================================

type Formula =
    | FConst of int
    | FRef of int
    | FAdd of Formula * Formula
    | FMul of Formula * Formula
    | FSumRange of int * int
    | FIfPos of Formula * Formula * Formula

let rec private evalCell (sheet: Formula array) (limit: int) (idx: int) (memo: Map<int, int>) : int * Map<int, int> =
    match Map.tryFind idx memo with
    | Some v -> v, memo
    | None ->
        if idx < 0 || idx >= limit then 0, memo
        else
            let v, memo1 = evalFormula sheet limit sheet.[idx] memo
            v, Map.add idx v memo1

and private evalRange (sheet: Formula array) (limit: int) (i: int) (hi: int) (acc: int) (memo: Map<int, int>) : int * Map<int, int> =
    if i > hi then acc, memo
    else
        let v, memo1 = evalCell sheet limit i memo
        evalRange sheet limit (i + 1) hi (eucMod (acc + v) 1000003) memo1

and private evalFormula (sheet: Formula array) (limit: int) (f: Formula) (memo: Map<int, int>) : int * Map<int, int> =
    match f with
    | FConst v -> v, memo
    | FRef idx -> evalCell sheet limit idx memo
    | FAdd (a, b) ->
        let va, m1 = evalFormula sheet limit a memo
        let vb, m2 = evalFormula sheet limit b m1
        eucMod (va + vb) 1000003, m2
    | FMul (a, b) ->
        let va, m1 = evalFormula sheet limit a memo
        let vb, m2 = evalFormula sheet limit b m1
        int (eucMod64 (int64 va * int64 vb) 1000003L), m2
    | FSumRange (lo, hi) ->
        evalRange sheet limit lo hi 0 memo
    | FIfPos (c, t, e) ->
        let vc, m1 = evalFormula sheet limit c memo
        if eucMod vc 2 = 0 then evalFormula sheet limit t m1
        else evalFormula sheet limit e m1

let private evalSheet (sheet: Formula array) (limit: int) : int =
    let rec evalAll i acc memo =
        if i >= limit then acc
        else
            let v, memo1 = evalCell sheet limit i memo
            evalAll (i + 1) (eucMod (acc * 7 + v) 1000003) memo1
    evalAll 0 0 Map.empty

let private buildSheet (n: int) : Formula array =
    Array.init (max 0 n) (fun i ->
        if i < 20 then
            FConst (3 + eucMod (i * 11 + 5) 47)
        else
            match eucMod i 5 with
            | 0 -> FAdd (FRef (i - 1), FMul (FRef (i - 7), FConst 3))
            | 1 -> FSumRange (max 0 (i - 8), i - 1)
            | 2 -> FIfPos (FRef (i - 3), FAdd (FRef (i - 2), FConst 11), FMul (FRef (i - 5), FConst 2))
            | 3 -> FMul (FRef (eucMod (i * 3) i), FAdd (FRef (i - 1), FConst 1))
            | _ -> FAdd (FSumRange (max 0 (i - 5), i - 1), FRef (i - 9)))

let prepareAppSpreadsheetEval200 (n: int) : int -> int =
    let sheet = buildSheet n
    fun count ->
        let limit = min (max 0 count) sheet.Length
        evalSheet sheet limit
