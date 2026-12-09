module NativeLibA

// Idiomatic typed FP F# translations of library benchmarks 0..44
// (src/Test/<X>/<X>.purs), compiled with stock Fable 5.17.2 -> Rust.
// Every prepare<X> builds immutable fixtures once and returns a closure
// (int -> int) that recomputes the full benchmark fresh on every call.

open System
open System.Text
open System.Text.RegularExpressions

let private eucMod (a: int) (b: int) : int =
    let r = a % b
    if r < 0 then r + b else r

let private sliceOrAll (count: int) (arr: 'a array) : 'a array =
    let k = max 0 (min count arr.Length)
    if k = arr.Length then arr else Array.sub arr 0 k

let private weightedChecksum (values: int array) : int =
    let (_, total) =
        Array.fold (fun (idx, acc) value -> (idx + 1, acc + (1 + (idx &&& 1)) * value)) (0, 0) values
    total

let private stringChecksum (s: string) : int =
    s.ToCharArray() |> Array.fold (fun total c -> total + int c) 0

let private replicateString (count: int) (unitStr: string) : string =
    if count <= 0 then "" else String.replicate count unitStr

let private range1To (n: int) : int array =
    Array.init (max 0 n) (fun i -> i + 1)

// ---------------------------------------------------------------------------
// 0..5: Array core operations
// ---------------------------------------------------------------------------

let prepareArrayMap10000 (n: int) : (int -> int) =
    let input = range1To n
    let action (count: int) : int =
        let values = sliceOrAll count input
        weightedChecksum (Array.map (fun x -> x + 1) values)
    action

let prepareArrayFilter10000 (n: int) : (int -> int) =
    let input = range1To n
    let action (count: int) : int =
        let values = sliceOrAll count input
        weightedChecksum (Array.filter (fun v -> eucMod v 2 = 0) values)
    action

let prepareArrayFoldlSum10000 (n: int) : (int -> int) =
    let input = range1To n
    let action (count: int) : int =
        let values = sliceOrAll count input
        Array.fold (+) 0 values
    action

let prepareArraySortDescending10000 (n: int) : (int -> int) =
    let k = max 0 n
    let input = Array.init k (fun i -> k - i)
    let action (count: int) : int =
        let values = sliceOrAll count input
        weightedChecksum (Array.sort values)
    action

let prepareArrayEqNeqLast10000 (n: int) : (int -> int) =
    let k = max 0 n
    let left = Array.init k (fun i -> i + 1)
    let right = Array.init k (fun i -> if i + 1 = k then k + 1 else i + 1)
    let action (count: int) : int =
        let xs = sliceOrAll count left
        let ys = sliceOrAll count right
        if xs = ys then 1 else 0
    action

let prepareArrayAppend1000 (n: int) : (int -> int) =
    let k = max 0 n
    let left = Array.init k (fun i -> i + 1)
    let right = Array.init k (fun i -> k + i + 1)
    let action (count: int) : int =
        let xs = sliceOrAll count left
        let ys = sliceOrAll count right
        weightedChecksum (Array.append xs ys)
    action

// ---------------------------------------------------------------------------
// 6..8: Traversable Maybe (Data.Traversable.traverseArrayImpl balanced tree)
// ---------------------------------------------------------------------------

let private mapOption (f: 'a -> 'b) (opt: 'a option) : 'b option =
    match opt with
    | None -> None
    | Some v -> Some (f v)

let private applyOption (fOpt: ('a -> 'b) option) (vOpt: 'a option) : 'b option =
    match fOpt with
    | None -> None
    | Some f ->
        match vOpt with
        | None -> None
        | Some v -> Some (f v)

let rec private traverseOptionRange (f: 'a -> 'b option) (values: 'a array) (bottom: int) (top: int) : ('b array) option =
    match top - bottom with
    | 0 -> Some [||]
    | 1 -> mapOption (fun a -> [| a |]) (f values.[bottom])
    | 2 ->
        applyOption
            (mapOption (fun a -> fun b -> [| a; b |]) (f values.[bottom]))
            (f values.[bottom + 1])
    | 3 ->
        applyOption
            (applyOption
                (mapOption (fun a -> fun b -> fun c -> [| a; b; c |]) (f values.[bottom]))
                (f values.[bottom + 1]))
            (f values.[bottom + 2])
    | len ->
        let pivot = bottom + (len / 4) * 2
        applyOption
            (mapOption (fun left -> fun right -> Array.append left right) (traverseOptionRange f values bottom pivot))
            (traverseOptionRange f values pivot top)

let private traverseOption (f: 'a -> 'b option) (values: 'a array) : ('b array) option =
    traverseOptionRange f values 0 values.Length

let private resultOptionChecksum (res: (int array) option) : int =
    match res with
    | None -> -1
    | Some values -> weightedChecksum values

let prepareTraverseMaybe1000 (n: int) : (int -> int) =
    let input = range1To n
    let action (count: int) : int =
        let values = sliceOrAll count input
        resultOptionChecksum (traverseOption (fun value -> Some (value + 1)) values)
    action

let prepareTraverseMaybeFailFirst1000 (n: int) : (int -> int) =
    let input = range1To n
    let action (count: int) : int =
        let values = sliceOrAll count input
        let rejected = 1
        resultOptionChecksum (traverseOption (fun value -> if value = rejected then None else Some (value + 1)) values)
    action

let prepareTraverseMaybeFailLast1000 (n: int) : (int -> int) =
    let input = range1To n
    let action (count: int) : int =
        let values = sliceOrAll count input
        let rejected = count
        resultOptionChecksum (traverseOption (fun value -> if value = rejected then None else Some (value + 1)) values)
    action

// ---------------------------------------------------------------------------
// 9..15: String core & Unicode operations
// ---------------------------------------------------------------------------

let private takeCodePoints (k: int) (s: string) : string =
    if k <= 0 then ""
    else s.[0 .. k - 1]

let private indexOfOption (pattern: string) (s: string) : int option =
    let idx = s.IndexOf(pattern)
    if idx < 0 then None else Some idx

let prepareStringCodeUnitsLengthUnicode1000 (n: int) : (int -> int) =
    let unitStr = "a😀é"
    let fixture = replicateString n unitStr
    let action (count: int) : int =
        let s = if count = n then fixture else takeCodePoints (max 0 count * 3) fixture
        Encoding.Unicode.GetByteCount(s) / 2
    action

let prepareStringCodePointsLengthUnicode1000 (n: int) : (int -> int) =
    let unitStr = "a😀é"
    let fixture = replicateString n unitStr
    let action (count: int) : int =
        let s = if count = n then fixture else takeCodePoints (max 0 count * 3) fixture
        String.length s
    action

let prepareStringIndexOfHit10000 (n: int) : (int -> int) =
    let fixture = replicateString n "a" + "needle"
    let action (count: int) : int =
        let s = if count = n then fixture else takeCodePoints (max 0 count + 6) fixture
        match indexOfOption "needle" s with
        | Some idx -> idx
        | None -> -1
    action

let prepareStringIndexOfMiss10000 (n: int) : (int -> int) =
    let fixture = replicateString n "a" + "needle"
    let action (count: int) : int =
        let s = if count = n then fixture else takeCodePoints (max 0 count + 6) fixture
        match indexOfOption "absent" s with
        | Some idx -> idx
        | None -> -1
    action

let prepareStringTakeCodePointsUnicode1500 (n: int) : (int -> int) =
    let unitStr = "a😀é"
    let fixture = replicateString n unitStr
    let action (count: int) : int =
        let k = max 0 count
        let s = if k = n then fixture else takeCodePoints (k * 3) fixture
        let takeCount = k + k / 2
        stringChecksum (takeCodePoints takeCount s)
    action

let prepareStringSplit1000 (n: int) : (int -> int) =
    let fixture = String.concat "," (Array.replicate (max 0 n) "abc")
    let action (count: int) : int =
        let s =
            if count = n then fixture
            else String.concat "," (Array.replicate (max 0 count) "abc")
        let parts = s.Split(',')
        Array.fold (fun total part -> total + stringChecksum part) parts.Length parts
    action

let prepareStringConcat1000 (n: int) : (int -> int) =
    let fixture = Array.replicate (max 0 n) "ab"
    let action (count: int) : int =
        let values = sliceOrAll count fixture
        stringChecksum (Array.fold (fun acc s -> acc + s) "" values)
    action

// ---------------------------------------------------------------------------
// 16..18: Immutable record updates (Small / Medium / Large)
// ---------------------------------------------------------------------------

type SmallRec = { sa: int; sb: int }

type MediumRec =
    { ma: int; mb: int; mc: int; md: int
      me: int; mf: int; mg: int; mh: int }

type LargeRec =
    { la: int; lb: int; lc: int; ld: int
      le: int; lf: int; lg: int; lh: int
      li: int; lj: int; lk: int; ll: int
      lm: int; ln: int; lo: int; lp: int }

let private sumSmall (r: SmallRec) : int = r.sa + r.sb

let rec private updateSmall (remaining: int) (r: SmallRec) : SmallRec =
    if remaining <= 0 then r
    else updateSmall (remaining - 1) { r with sb = r.sb + 1 }

let prepareRecordSetSmall1000 (_n: int) : (int -> int) =
    let fixture : SmallRec = { sa = 1; sb = 2 }
    let action (count: int) : int =
        let result = updateSmall count fixture
        sumSmall result + sumSmall fixture
    action

let private sumMedium (r: MediumRec) : int =
    r.ma + r.mb + r.mc + r.md + r.me + r.mf + r.mg + r.mh

let rec private updateMedium (remaining: int) (r: MediumRec) : MediumRec =
    if remaining <= 0 then r
    else updateMedium (remaining - 1) { r with mh = r.mh + 1 }

let prepareRecordSetMedium1000 (_n: int) : (int -> int) =
    let fixture : MediumRec =
        { ma = 1; mb = 2; mc = 3; md = 4
          me = 5; mf = 6; mg = 7; mh = 8 }
    let action (count: int) : int =
        let result = updateMedium count fixture
        sumMedium result + sumMedium fixture
    action

let private sumLarge (r: LargeRec) : int =
    r.la + r.lb + r.lc + r.ld + r.le + r.lf + r.lg + r.lh
    + r.li + r.lj + r.lk + r.ll + r.lm + r.ln + r.lo + r.lp

let rec private updateLarge (remaining: int) (r: LargeRec) : LargeRec =
    if remaining <= 0 then r
    else updateLarge (remaining - 1) { r with lp = r.lp + 1 }

let prepareRecordSetLarge1000 (_n: int) : (int -> int) =
    let fixture : LargeRec =
        { la = 1; lb = 2; lc = 3; ld = 4
          le = 5; lf = 6; lg = 7; lh = 8
          li = 9; lj = 10; lk = 11; ll = 12
          lm = 13; ln = 14; lo = 15; lp = 16 }
    let action (count: int) : int =
        let result = updateLarge count fixture
        sumLarge result + sumLarge fixture
    action

// ---------------------------------------------------------------------------
// 19..22: STRef & EffectRef cells (fresh ref allocation per invocation)
// ---------------------------------------------------------------------------

let private writeRef (value: 'a) (cell: 'a ref) : unit =
    cell.Value <- value

let private modifyRef (f: 'a -> 'a) (cell: 'a ref) : 'a =
    let next = f cell.Value
    cell.Value <- next
    next

let private modifyRefUnit (f: 'a -> 'a) (cell: 'a ref) : unit =
    cell.Value <- f cell.Value

let prepareSTRefWrite10000 (_n: int) : (int -> int) =
    let action (count: int) : int =
        let cell = ref 0
        let rec loop i =
            if i > count then ()
            else
                writeRef i cell
                loop (i + 1)
        loop 1
        cell.Value
    action

let prepareSTRefModify10000 (_n: int) : (int -> int) =
    let action (count: int) : int =
        let cell = ref 0
        let rec loop remaining =
            if remaining <= 0 then ()
            else
                modifyRefUnit (fun x -> x + 1) cell
                loop (remaining - 1)
        loop count
        cell.Value
    action

let prepareEffectRefWrite10000 (_n: int) : (int -> int) =
    let action (count: int) : int =
        let cell = ref 0
        let rec loop i =
            if i > count then ()
            else
                writeRef i cell
                loop (i + 1)
        loop 1
        cell.Value
    action

let prepareEffectRefModify10000 (_n: int) : (int -> int) =
    let action (count: int) : int =
        let cell = ref 0
        let rec loop remaining =
            if remaining <= 0 then ()
            else
                modifyRefUnit (fun x -> x + 1) cell
                loop (remaining - 1)
        loop count
        cell.Value
    action

// ---------------------------------------------------------------------------
// 23..26: Pure ADT pattern matching, mutual recursion, CPS Ackermann, list cons
// ---------------------------------------------------------------------------

type Op =
    | Lit of int
    | Neg of int
    | Add of int * int
    | Sub of int * int
    | Mul of int * int
    | Select of int * int * int

let private mkOp (i: int) : Op =
    match eucMod i 6 with
    | 0 -> Lit (eucMod i 97)
    | 1 -> Neg (eucMod i 53)
    | 2 -> Add (eucMod i 41, eucMod i 29)
    | 3 -> Sub (eucMod i 83, eucMod i 19)
    | 4 -> Mul (eucMod i 17, eucMod i 13 + 1)
    | _ -> Select (eucMod i 3, eucMod i 61, eucMod i 37)

let private evalOp (op: Op) : int =
    match op with
    | Lit x -> x
    | Neg x -> -x
    | Add (a, b) -> a + b
    | Sub (a, b) -> a - b
    | Mul (a, b) -> a * b
    | Select (c, t, f) -> if c = 0 then t else f

let preparePurePatternMatch10000 (n: int) : (int -> int) =
    let fixture = Array.init (max 0 n) mkOp
    let action (count: int) : int =
        let ops = sliceOrAll count fixture
        Array.fold (fun acc op -> acc + evalOp op) 0 ops
    action

let rec private stepA (n: int) (acc: int) : int =
    if n <= 0 then acc
    else stepB (n - 1) (eucMod (acc + n) 1000003)

and private stepB (n: int) (acc: int) : int =
    if n <= 0 then acc
    else stepC (n - 1) (eucMod (acc + n * 2 + 1) 1000003)

and private stepC (n: int) (acc: int) : int =
    if n <= 0 then acc
    else stepA (n - 1) (eucMod (acc + eucMod n 17 + 3) 1000003)

let rec private runRounds (r: int) (depth: int) (total: int) : int =
    if r <= 0 then total
    else runRounds (r - 1) depth (total + stepA depth r)

let preparePureMutualRec1000 (_n: int) : (int -> int) =
    let action (count: int) : int =
        runRounds 10 count 0
    action

let rec private ackCps (m: int) (n: int) (k: int -> int) : int =
    if m = 0 then k (n + 1)
    elif n = 0 then ackCps (m - 1) 1 k
    else ackCps m (n - 1) (fun v -> ackCps (m - 1) v k)

let preparePureAckermannCps33 (_n: int) : (int -> int) =
    let action (count: int) : int =
        ackCps count 3 (fun x -> x)
    action

let rec private buildIntList (n: int) (acc: int list) : int list =
    if n <= 0 then acc
    else buildIntList (n - 1) ((eucMod n 1000 + 1) :: acc)

let rec private checksumIntList (idx: int) (total: int) (xs: int list) : int =
    match xs with
    | [] -> total
    | x :: rest -> checksumIntList (idx + 1) (total + (1 + (idx &&& 1)) * x) rest

let preparePureListCons100000 (_n: int) : (int -> int) =
    let action (count: int) : int =
        checksumIntList 0 0 (buildIntList count [])
    action

// ---------------------------------------------------------------------------
// 27..31: Array mapMaybe, concat, zip/unzip, STArray push & peek/poke
// ---------------------------------------------------------------------------

let prepareArrayMapMaybe10000 (n: int) : (int -> int) =
    let input = range1To n
    let action (count: int) : int =
        let values = sliceOrAll count input
        let mapped = Array.choose (fun x -> if eucMod x 3 = 0 then None else Some (x * 2 + 1)) values
        weightedChecksum mapped
    action

let prepareArrayConcat100x100 (n: int) : (int -> int) =
    let outer = max 0 n
    let chunks = Array.init outer (fun i -> Array.init 100 (fun j -> i * 100 + j + 1))
    let action (count: int) : int =
        let xs = sliceOrAll count chunks
        weightedChecksum (Array.concat xs)
    action

let prepareArrayZipUnzip10000 (n: int) : (int -> int) =
    let xs0 = range1To n
    let ys0 = Array.map (fun x -> eucMod x 500 + 1) xs0
    let action (count: int) : int =
        let xs = sliceOrAll count xs0
        let ys = sliceOrAll count ys0
        let (left, right) = Array.unzip (Array.zip xs ys)
        weightedChecksum left + weightedChecksum right
    action

let prepareArraySTPush10000 (_n: int) : (int -> int) =
    let action (count: int) : int =
        let built =
            let arr = ResizeArray<int>()
            let rec pushLoop i =
                if i > count then ()
                else
                    arr.Add(i)
                    pushLoop (i + 1)
            pushLoop 1
            arr.ToArray()
        weightedChecksum built
    action

let private peekArray (i: int) (arr: 'a array) : 'a option =
    if i >= 0 && i < arr.Length then Some arr.[i] else None

let private pokeArray (i: int) (v: 'a) (arr: 'a array) : bool =
    if i >= 0 && i < arr.Length then
        arr.[i] <- v
        true
    else
        false

let prepareSTArrayPeekPoke10000 (n: int) : (int -> int) =
    let input = range1To n
    let action (count: int) : int =
        let values = sliceOrAll count input
        let len = values.Length
        let arr = Array.copy values
        let rec peekPokeLoop i =
            if i >= len then ()
            else
                match peekArray i arr with
                | Some v ->
                    if pokeArray i (v + 1) arr then
                        peekPokeLoop (i + 1)
                    else
                        ()
                | None -> ()
        peekPokeLoop 0
        weightedChecksum arr
    action

// ---------------------------------------------------------------------------
// 32..35: Foreign.Object operations (immutable Map<string, int>)
// ---------------------------------------------------------------------------

let prepareForeignObjectFromFoldable1000 (n: int) : (int -> int) =
    let pairs = Array.init (max 0 n) (fun i -> ("k" + string i, i + 1))
    let action (count: int) : int =
        let xs = sliceOrAll count pairs
        let obj = Map.ofArray xs
        Map.fold (fun acc _ v -> acc + v) obj.Count obj
    action

let prepareForeignObjectLookupLoop1000 (n: int) : (int -> int) =
    let k = max 0 n
    let obj = Array.init k (fun i -> ("k" + string i, i + 1)) |> Map.ofArray
    let queries = Array.init k (fun i -> if eucMod i 2 = 0 then "k" + string i else "m" + string i)
    let action (count: int) : int =
        let qs = sliceOrAll count queries
        Array.fold
            (fun acc key ->
                match Map.tryFind key obj with
                | Some v -> acc + v
                | None -> acc)
            0
            qs
    action

let prepareForeignObjectUnion1000 (n: int) : (int -> int) =
    let k = max 0 n
    let half = k / 2
    let left = Array.init k (fun i -> ("k" + string i, i + 1)) |> Map.ofArray
    let right = Array.init k (fun i -> ("k" + string (i + half), i + 10001)) |> Map.ofArray
    let action (count: int) : int =
        if count < 0 then 0
        else
            let merged = Map.fold (fun acc key v -> Map.add key v acc) right left
            Map.fold (fun acc _ v -> acc + v) merged.Count merged
    action

let prepareForeignObjectMapFilter1000 (n: int) : (int -> int) =
    let obj = Array.init (max 0 n) (fun i -> ("k" + string i, i + 1)) |> Map.ofArray
    let action (count: int) : int =
        if count < 0 then 0
        else
            let mapped = Map.map (fun _ v -> v * 3 + 1) obj
            let filtered = Map.filter (fun _ v -> eucMod v 2 = 0) mapped
            Map.fold (fun acc _ v -> acc + v) filtered.Count filtered
    action

// ---------------------------------------------------------------------------
// 36..40: String uncons/countPrefix, replaceAll, toLower, show escapes, regex
// ---------------------------------------------------------------------------

let private isIdentChar (c: char) : bool =
    let code = int c
    (code >= 97 && code <= 122)
    || (code >= 65 && code <= 90)
    || (code >= 48 && code <= 57)
    || code = 95

let private unconsString (s: string) : (char * string) option =
    if String.IsNullOrEmpty s then None
    else Some (s.[0], s.Substring(1))

let private countPrefixString (pred: char -> bool) (s: string) : int =
    let len = s.Length
    let rec go i =
        if i < len && pred s.[i] then go (i + 1)
        else i
    go 0

let rec private scanTokens (rem: string) (idx: int) (acc: int) : int =
    match unconsString rem with
    | None -> acc
    | Some (head, tail) ->
        if isIdentChar head then
            let restLen = countPrefixString isIdentChar tail
            let tokLen = 1 + restLen
            scanTokens (tail.Substring(restLen)) (idx + 1) (acc + tokLen * (1 + eucMod idx 3) + int head)
        else
            scanTokens tail (idx + 1) (acc + int head)

let prepareStringUnconsCountPrefix1k (n: int) : (int -> int) =
    let unitStr = "alpha123 + beta_45 = gamma9; "
    let fixture = replicateString n unitStr
    let action (count: int) : int =
        let s = if count = n then fixture else replicateString count unitStr
        scanTokens s 0 0
    action

let prepareStringReplaceAll1k (n: int) : (int -> int) =
    let unitStr = "abc_foo_12"
    let fixture = replicateString n unitStr
    let action (count: int) : int =
        let s = if count = n then fixture else replicateString count unitStr
        stringChecksum (s.Replace("foo", "barbaz"))
    action

let prepareStringToLower1k (n: int) : (int -> int) =
    let unitStr = "HelloWorld_PureScript2026 "
    let fixture = replicateString n unitStr
    let action (count: int) : int =
        let s = if count = n then fixture else replicateString count unitStr
        stringChecksum (s.ToLower())
    action

let private escapeChar (c: char) : string =
    match c with
    | '\\' -> "\\\\"
    | '"' -> "\\\""
    | '\n' -> "\\n"
    | '\r' -> "\\r"
    | '\t' -> "\\t"
    | _ -> string c

let private showEscapedString (s: string) : string =
    "\"" + String.collect escapeChar s + "\""

let prepareStringShowEscapes1k (n: int) : (int -> int) =
    let unitStr = "line\"a\\b\tc\n123456789"
    let fixture = replicateString n unitStr
    let action (count: int) : int =
        let s = if count = n then fixture else replicateString count unitStr
        stringChecksum (showEscapedString s)
    action

let rec private tokenizeWithMatcher (matchToken: string -> string option) (rem: string) (idx: int) (acc: int) : int =
    if String.IsNullOrEmpty rem then acc
    else
        match matchToken rem with
        | Some tok ->
            let len = tok.Length
            if len > 0 then
                tokenizeWithMatcher matchToken (rem.Substring(len)) (idx + 1) (acc + len * (1 + eucMod idx 3))
            else
                acc
        | None -> acc

let prepareStringRegexTokenize1k (n: int) : (int -> int) =
    let unitStr = "let value42 = (alpha + beta9) * 123 - gamma\n"
    let fixture = replicateString n unitStr
    let rx = Regex("^([a-zA-Z_][a-zA-Z0-9_]*|[0-9]+|[+*/=()-]+|[ \t\n]+)")
    let matchToken (rem: string) : string option =
        let m = rx.Match(rem)
        if m.Success then Some m.Value else None
    let action (count: int) : int =
        let s = if count = n then fixture else replicateString count unitStr
        tokenizeWithMatcher matchToken s 0 0
    action

// ---------------------------------------------------------------------------
// 41..44: Traversable Effect, Foldable foldMap String, Unfoldable, Exceptions
// ---------------------------------------------------------------------------

let private traverseEffect (f: 'a -> (unit -> 'b)) (values: 'a array) : unit -> 'b array =
    fun () -> Array.map (fun x -> (f x) ()) values

let prepareFoldableTraverseEffect1000 (n: int) : (int -> int) =
    let input = range1To n
    let action (count: int) : int =
        let values = sliceOrAll count input
        let cell = ref 0
        let prefixSums = traverseEffect (fun x -> fun () -> modifyRef (fun s -> s + x) cell) values ()
        weightedChecksum prefixSums
    action

let private foldMapString (f: 'a -> string) (values: 'a array) : string =
    Array.fold (fun acc x -> acc + f x) "" values

let prepareFoldableFoldMapString100 (n: int) : (int -> int) =
    let input = range1To n
    let action (count: int) : int =
        let values = sliceOrAll count input
        stringChecksum (foldMapString (fun x -> string x + ",") values)
    action

let prepareUnfoldableUnfoldrRange10000 (_n: int) : (int -> int) =
    let action (count: int) : int =
        let arr = Array.unfold (fun i -> if i > count then None else Some (i, i + 1)) 1
        weightedChecksum arr
    action

let private tryEffect (work: unit -> 'a) : Result<'a, string> =
    try
        Ok (work ())
    with ex ->
        Error ex.Message

let prepareExceptionsTryLoop100 (_n: int) : (int -> int) =
    let action (count: int) : int =
        let rec loop i acc =
            if i > count then acc
            else
                match tryEffect (fun () -> acc + i) with
                | Ok next -> loop (i + 1) next
                | Error _ -> loop (i + 1) acc
        loop 1 0
    action
