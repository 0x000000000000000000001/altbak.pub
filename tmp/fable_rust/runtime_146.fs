[<AutoOpen>]
module Sharpurs_Prelude
open System
open System.Collections.Generic

type SharpursRef = { mutable contents: obj }

let (|LitBool|_|) (expected: bool) (value: obj) =
    match value with
    | :? bool as n -> if n = expected then Some() else None
    | _ -> None

let (|LitInt|_|) (expected: int) (value: obj) =
    match value with
    | :? int as n -> if n = expected then Some() else None
    | _ -> None

let (|LitNumber|_|) (expected: float) (value: obj) =
    match value with
    | :? float as n -> if n = expected then Some() else None
    | _ -> None

let private isString (x: obj) : bool = x :? string
let private isRecordMap (x: obj) : bool = x :? Map<string, obj>

let (|LitString|_|) (expected: string) (value: obj) =
    if isString value then
        if unbox<string> value = expected then Some() else None
    else None

let (|LitChar|_|) (expected: char) (value: obj) =
    match value with
    | :? char as n -> if n = expected then Some() else None
    | _ -> None

let (|HasProp|_|) (key: string) (value: obj) =
    if isRecordMap value then Map.tryFind key (unbox<Map<string, obj>> value) else None

let private stringFromUtf16 (encoded: string) =
    let count = encoded.Length / 4
    let chars = Array.zeroCreate<char> count
    for i = 0 to count - 1 do
        chars.[i] <- char (System.Convert.ToInt32(encoded.Substring(i * 4, 4), 16))
    new System.String(chars)

let (|LitStringUtf16|_|) (expected: string) (value: obj) =
    (|LitString|_|) (stringFromUtf16 expected) value

let (|HasPropUtf16|_|) (key: string) (value: obj) =
    (|HasProp|_|) (stringFromUtf16 key) value

let inline (|Unbox|) (x: obj) = Operators.unbox x

let objMap = Map.empty<string, obj>
let undefined = Unchecked.defaultof<obj>
let Prim_undefined = undefined
let unitObj : obj = box 0
let intMod (a: obj) (b: obj) = unbox<int> a % unbox<int> b
let semiringInt = 0

// PureScript's Euclidean Int modulo, including zero and Int32.MinValue / -1.
let sharpurs_int_mod (left: int) (right: int) : int =
    if right = 0 || right = -1 then 0
    else
        let remainder = left % right
        if remainder < 0 then
            if right > 0 then remainder + right else remainder - right
        else remainder

let sharpurs_apply (func: obj) (arg: obj) : obj =
    match func with
    | :? (obj -> obj) as invoke -> invoke arg
    | :? (unit -> obj) as invoke -> invoke ()
    | :? (obj -> obj -> obj) as invoke ->
        box (fun (a2: obj) -> invoke arg a2)
    | :? (obj -> obj -> obj -> obj) as invoke ->
        box (fun (a2: obj) -> box (fun (a3: obj) -> invoke arg a2 a3))
    | :? (obj -> obj -> obj -> obj -> obj) as invoke ->
        box (fun (a2: obj) -> box (fun (a3: obj) -> box (fun (a4: obj) -> invoke arg a2 a3 a4)))
    | :? (obj -> obj -> obj -> obj -> obj -> obj) as invoke ->
        box (fun (a2: obj) -> box (fun (a3: obj) -> box (fun (a4: obj) -> box (fun (a5: obj) -> invoke arg a2 a3 a4 a5))))
    | :? (obj -> obj -> obj -> obj -> obj -> obj -> obj) as invoke ->
        box (fun (a2: obj) -> box (fun (a3: obj) -> box (fun (a4: obj) -> box (fun (a5: obj) -> box (fun (a6: obj) -> invoke arg a2 a3 a4 a5 a6)))))
    | :? (obj -> obj -> obj -> obj -> obj -> obj -> obj -> obj) as invoke ->
        box (fun (a2: obj) -> box (fun (a3: obj) -> box (fun (a4: obj) -> box (fun (a5: obj) -> box (fun (a6: obj) -> box (fun (a7: obj) -> invoke arg a2 a3 a4 a5 a6 a7))))))
    | _ -> failwith "Unsupported function shape in sharpurs Fable-Rust runtime"
