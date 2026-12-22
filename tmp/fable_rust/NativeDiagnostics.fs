module NativeDiagnostics

// Idiomatic typed F# implementations of the three polypurs diagnostic suites:
//   1. Array Indexing (nativeReads & boxedReads)
//   2. JSON Decoding  (parseJson, decodePayload, decodePayloadText, fingerprintPayload)
//   3. JSON to Typed AST (decodeTypedAst, decodeTypedAstText, fingerprintModule)
//
// Compiled with unmodified stock Fable 5.17.2 -> Rust. All parsing, decoding,
// type-table resolution, lexical source-usage validation, and canonical JSON
// fingerprint serialization execute in F#-compiled Rust.

open System
open System.Collections.Generic
open System.Text

// ============================================================================
// 1. Array Indexing
// ============================================================================

type BoxedVal =
    | BoxedInt of int
    | BoxedFloat of float
    | BoxedBool of bool
    | BoxedStr of string
    | BoxedNull

let makeNativeArray (size: int) (seed: int) : int[] =
    Array.init size (fun i -> (i * 17 + seed * 31) % 251 + 1)

let makeBoxedArray (size: int) (seed: int) : BoxedVal[] =
    Array.init size (fun i -> BoxedInt ((i * 17 + seed * 31) % 251 + 1))

let nativeReads (source: int[]) (size: int) (count: int) (start: int) : int64 =
    let rec go remaining index (checksum: int64) =
        if remaining = 0 then
            checksum
        else
            let value = source.[index]
            let next = if index + 1 = size then 0 else index + 1
            go (remaining - 1) next (checksum + int64 value)
    go count start 0L

let boxedReads (source: BoxedVal[]) (size: int) (count: int) (start: int) : int64 =
    let rec go remaining index (checksum: int64) =
        if remaining = 0 then
            checksum
        else
            let value =
                match source.[index] with
                | BoxedInt v -> v
                | _ -> failwith "Expected BoxedInt"
            let next = if index + 1 = size then 0 else index + 1
            go (remaining - 1) next (checksum + int64 value)
    go count start 0L

// ============================================================================
// Shared JSON AST, UTF-8 Recursive-Descent Parser, and Canonical JSON Writer
// ============================================================================

type Json =
    | JNull
    | JBool of bool
    | JNum of float
    | JStr of string
    | JArr of Json[]
    | JObj of (string * Json)[]

type private ParserState =
    { Bytes: byte[]
      Len: int
      mutable Pos: int }

let private appendUtf8CodePoint (buf: ResizeArray<byte>) (cp: int) : unit =
    if cp < 0x80 then
        buf.Add(byte cp)
    elif cp < 0x800 then
        buf.Add(byte (0xC0 ||| (cp >>> 6)))
        buf.Add(byte (0x80 ||| (cp &&& 0x3F)))
    elif cp < 0x10000 then
        buf.Add(byte (0xE0 ||| (cp >>> 12)))
        buf.Add(byte (0x80 ||| ((cp >>> 6) &&& 0x3F)))
        buf.Add(byte (0x80 ||| (cp &&& 0x3F)))
    else
        buf.Add(byte (0xF0 ||| (cp >>> 18)))
        buf.Add(byte (0x80 ||| ((cp >>> 12) &&& 0x3F)))
        buf.Add(byte (0x80 ||| ((cp >>> 6) &&& 0x3F)))
        buf.Add(byte (0x80 ||| (cp &&& 0x3F)))

let private hexVal (b: byte) : int =
    if b >= 48uy && b <= 57uy then int b - 48
    elif b >= 65uy && b <= 70uy then int b - 55
    elif b >= 97uy && b <= 102uy then int b - 87
    else -1

let private skipWs (p: ParserState) : unit =
    let bs = p.Bytes
    let len = p.Len
    let mutable i = p.Pos
    let mutable cont = true
    while cont && i < len do
        let b = bs.[i]
        if b = 32uy || b = 9uy || b = 10uy || b = 13uy then
            i <- i + 1
        else
            cont <- false
    p.Pos <- i

let private parseHex4 (p: ParserState) : Result<int, string> =
    if p.Pos + 4 > p.Len then
        Error "Unexpected end of input in unicode escape"
    else
        let h0 = hexVal p.Bytes.[p.Pos]
        let h1 = hexVal p.Bytes.[p.Pos + 1]
        let h2 = hexVal p.Bytes.[p.Pos + 2]
        let h3 = hexVal p.Bytes.[p.Pos + 3]
        if h0 < 0 || h1 < 0 || h2 < 0 || h3 < 0 then
            Error "Invalid hex digit in unicode escape"
        else
            p.Pos <- p.Pos + 4
            Ok ((h0 <<< 12) ||| (h1 <<< 8) ||| (h2 <<< 4) ||| h3)

let private parseStringRaw (p: ParserState) : Result<string, string> =
    let bs = p.Bytes
    let len = p.Len
    if p.Pos >= len || bs.[p.Pos] <> 34uy then
        Error "Expected '\"'"
    else
        p.Pos <- p.Pos + 1
        let start = p.Pos
        let mutable i = start
        let mutable scanning = true
        let mutable hasEscape = false
        let mutable badCtrl = false
        while scanning && i < len do
            let b = bs.[i]
            if b = 34uy then
                scanning <- false
            elif b = 92uy then
                hasEscape <- true
                scanning <- false
            elif b < 32uy then
                badCtrl <- true
                scanning <- false
            else
                i <- i + 1
        if badCtrl then
            Error "Unescaped control character in string"
        elif not hasEscape then
            if i >= len then
                Error "Unterminated string"
            else
                let result = Encoding.UTF8.GetString(bs, start, i - start)
                p.Pos <- i + 1
                Ok result
        else
            let buf = ResizeArray<byte>((i - start) + 16)
            for k = start to i - 1 do
                buf.Add(bs.[k])
            p.Pos <- i
            let mutable errMsg: string option = None
            let mutable doneStr = false
            while not doneStr && errMsg.IsNone do
                if p.Pos >= len then
                    errMsg <- Some "Unterminated string"
                else
                    let b = bs.[p.Pos]
                    if b = 34uy then
                        p.Pos <- p.Pos + 1
                        doneStr <- true
                    elif b < 32uy then
                        errMsg <- Some "Unescaped control character in string"
                    elif b <> 92uy then
                        buf.Add(b)
                        p.Pos <- p.Pos + 1
                    else
                        p.Pos <- p.Pos + 1
                        if p.Pos >= len then
                            errMsg <- Some "Unterminated escape sequence"
                        else
                            let esc = bs.[p.Pos]
                            p.Pos <- p.Pos + 1
                            if esc = 34uy then buf.Add(34uy)
                            elif esc = 92uy then buf.Add(92uy)
                            elif esc = 47uy then buf.Add(47uy)
                            elif esc = 98uy then buf.Add(8uy)
                            elif esc = 102uy then buf.Add(12uy)
                            elif esc = 110uy then buf.Add(10uy)
                            elif esc = 114uy then buf.Add(13uy)
                            elif esc = 116uy then buf.Add(9uy)
                            elif esc = 117uy then
                                match parseHex4 p with
                                | Error e -> errMsg <- Some e
                                | Ok cu ->
                                    if cu >= 0xD800 && cu <= 0xDBFF then
                                        if p.Pos + 2 <= len && bs.[p.Pos] = 92uy && bs.[p.Pos + 1] = 117uy then
                                            p.Pos <- p.Pos + 2
                                            match parseHex4 p with
                                            | Error e -> errMsg <- Some e
                                            | Ok low ->
                                                if low >= 0xDC00 && low <= 0xDFFF then
                                                    let cp = 0x10000 + ((cu - 0xD800) <<< 10) + (low - 0xDC00)
                                                    appendUtf8CodePoint buf cp
                                                else
                                                    errMsg <- Some "Invalid low surrogate"
                                        else
                                            errMsg <- Some "Missing low surrogate"
                                    elif cu >= 0xDC00 && cu <= 0xDFFF then
                                        errMsg <- Some "Unexpected low surrogate"
                                    else
                                        appendUtf8CodePoint buf cu
                            else
                                errMsg <- Some "Invalid escape character"
            match errMsg with
            | Some e -> Error e
            | None -> Ok (Encoding.UTF8.GetString(buf.ToArray()))

let private parseNumber (p: ParserState) : Result<Json, string> =
    let bs = p.Bytes
    let len = p.Len
    let start = p.Pos
    let mutable i = start
    let mutable neg = false
    if i < len && bs.[i] = 45uy then
        neg <- true
        i <- i + 1
    if i >= len then
        Error "Unexpected end of number"
    else
        let digitStart = i
        let mutable intAcc = 0L
        let mutable okInt = true
        if bs.[i] = 48uy then
            i <- i + 1
            if i < len && bs.[i] >= 48uy && bs.[i] <= 57uy then
                okInt <- false
        elif bs.[i] >= 49uy && bs.[i] <= 57uy then
            while i < len && bs.[i] >= 48uy && bs.[i] <= 57uy do
                intAcc <- intAcc * 10L + int64 (bs.[i] - 48uy)
                i <- i + 1
        else
            okInt <- false

        if not okInt then
            Error "Invalid number"
        else
            let intDigits = i - digitStart
            let mutable isFloat = false
            let mutable fracOk = true
            if i < len && bs.[i] = 46uy then
                isFloat <- true
                i <- i + 1
                let fracStart = i
                while i < len && bs.[i] >= 48uy && bs.[i] <= 57uy do
                    i <- i + 1
                if i = fracStart then
                    fracOk <- false
            if not fracOk then
                Error "Invalid fractional part in number"
            else
                let mutable expOk = true
                if i < len && (bs.[i] = 101uy || bs.[i] = 69uy) then
                    isFloat <- true
                    i <- i + 1
                    if i < len && (bs.[i] = 43uy || bs.[i] = 45uy) then
                        i <- i + 1
                    let expStart = i
                    while i < len && bs.[i] >= 48uy && bs.[i] <= 57uy do
                        i <- i + 1
                    if i = expStart then
                        expOk <- false
                if not expOk then
                    Error "Invalid exponent in number"
                else
                    p.Pos <- i
                    if not isFloat && intDigits <= 15 then
                        let signedVal = if neg then -intAcc else intAcc
                        Ok (JNum (float signedVal))
                    else
                        let numStr = Encoding.UTF8.GetString(bs, start, i - start)
                        let mutable parsed = 0.0
                        if Double.TryParse(numStr, &parsed) && not (Double.IsNaN parsed) && not (Double.IsInfinity parsed) then
                            Ok (JNum parsed)
                        else
                            Error "Failed to parse float number"

let rec private parseValue (p: ParserState) : Result<Json, string> =
    skipWs p
    if p.Pos >= p.Len then
        Error "Unexpected end of JSON input"
    else
        let b = p.Bytes.[p.Pos]
        if b = 123uy then parseObject p
        elif b = 91uy then parseArray p
        elif b = 34uy then
            match parseStringRaw p with
            | Ok s -> Ok (JStr s)
            | Error e -> Error e
        elif b = 116uy then
            if p.Pos + 4 <= p.Len && p.Bytes.[p.Pos + 1] = 114uy && p.Bytes.[p.Pos + 2] = 117uy && p.Bytes.[p.Pos + 3] = 101uy then
                p.Pos <- p.Pos + 4
                Ok (JBool true)
            else
                Error "Invalid literal (expected true)"
        elif b = 102uy then
            if p.Pos + 5 <= p.Len && p.Bytes.[p.Pos + 1] = 97uy && p.Bytes.[p.Pos + 2] = 108uy && p.Bytes.[p.Pos + 3] = 115uy && p.Bytes.[p.Pos + 4] = 101uy then
                p.Pos <- p.Pos + 5
                Ok (JBool false)
            else
                Error "Invalid literal (expected false)"
        elif b = 110uy then
            if p.Pos + 4 <= p.Len && p.Bytes.[p.Pos + 1] = 117uy && p.Bytes.[p.Pos + 2] = 108uy && p.Bytes.[p.Pos + 3] = 108uy then
                p.Pos <- p.Pos + 4
                Ok JNull
            else
                Error "Invalid literal (expected null)"
        elif b = 45uy || (b >= 48uy && b <= 57uy) then
            parseNumber p
        else
            Error "Unexpected token in JSON"

and private parseArray (p: ParserState) : Result<Json, string> =
    p.Pos <- p.Pos + 1
    skipWs p
    if p.Pos < p.Len && p.Bytes.[p.Pos] = 93uy then
        p.Pos <- p.Pos + 1
        Ok (JArr [||])
    else
        let items = ResizeArray<Json>()
        let mutable cont = true
        let mutable errMsg: string option = None
        while cont && errMsg.IsNone do
            match parseValue p with
            | Error e -> errMsg <- Some e
            | Ok v ->
                items.Add(v)
                skipWs p
                if p.Pos >= p.Len then
                    errMsg <- Some "Unterminated array"
                elif p.Bytes.[p.Pos] = 44uy then
                    p.Pos <- p.Pos + 1
                elif p.Bytes.[p.Pos] = 93uy then
                    p.Pos <- p.Pos + 1
                    cont <- false
                else
                    errMsg <- Some "Expected ',' or ']' in array"
        match errMsg with
        | Some e -> Error e
        | None -> Ok (JArr (items.ToArray()))

and private parseObject (p: ParserState) : Result<Json, string> =
    p.Pos <- p.Pos + 1
    skipWs p
    if p.Pos < p.Len && p.Bytes.[p.Pos] = 125uy then
        p.Pos <- p.Pos + 1
        Ok (JObj [||])
    else
        let fields = ResizeArray<string * Json>()
        let mutable cont = true
        let mutable errMsg: string option = None
        while cont && errMsg.IsNone do
            skipWs p
            match parseStringRaw p with
            | Error e -> errMsg <- Some e
            | Ok key ->
                skipWs p
                if p.Pos >= p.Len || p.Bytes.[p.Pos] <> 58uy then
                    errMsg <- Some "Expected ':' after object key"
                else
                    p.Pos <- p.Pos + 1
                    match parseValue p with
                    | Error e -> errMsg <- Some e
                    | Ok v ->
                        fields.Add((key, v))
                        skipWs p
                        if p.Pos >= p.Len then
                            errMsg <- Some "Unterminated object"
                        elif p.Bytes.[p.Pos] = 44uy then
                            p.Pos <- p.Pos + 1
                        elif p.Bytes.[p.Pos] = 125uy then
                            p.Pos <- p.Pos + 1
                            cont <- false
                        else
                            errMsg <- Some "Expected ',' or '}' in object"
        match errMsg with
        | Some e -> Error e
        | None -> Ok (JObj (fields.ToArray()))

let parseJson (text: string) : Result<Json, string> =
    let bs = Encoding.UTF8.GetBytes(text)
    let p = { Bytes = bs; Len = bs.Length; Pos = 0 }
    match parseValue p with
    | Error e -> Error e
    | Ok v ->
        skipWs p
        if p.Pos <> p.Len then
            Error "Trailing characters after JSON value"
        else
            Ok v

// ----------------------------------------------------------------------------
// Canonical JSON Writer (matches decoding.cc & typed-ast.cc bit-for-bit)
// ----------------------------------------------------------------------------

let private appendRaw (out: ResizeArray<byte>) (s: string) : unit =
    let bs = Encoding.UTF8.GetBytes(s)
    for i = 0 to bs.Length - 1 do
        out.Add(bs.[i])

let private hexDigitByte (n: int) : byte =
    if n < 10 then byte (48 + n) else byte (87 + n)

let private appendEscaped (out: ResizeArray<byte>) (text: string) : unit =
    out.Add(34uy)
    let bs = Encoding.UTF8.GetBytes(text)
    let len = bs.Length
    let mutable i = 0
    while i < len do
        let b = bs.[i]
        if b = 0xE2uy && i + 2 < len && bs.[i + 1] = 0x80uy && (bs.[i + 2] = 0xA8uy || bs.[i + 2] = 0xA9uy) then
            if bs.[i + 2] = 0xA8uy then appendRaw out "\\u2028"
            else appendRaw out "\\u2029"
            i <- i + 3
        else
            i <- i + 1
            if b = 34uy then
                out.Add(92uy); out.Add(34uy)
            elif b = 92uy then
                out.Add(92uy); out.Add(92uy)
            elif b = 10uy then
                out.Add(92uy); out.Add(110uy)
            elif b = 13uy then
                out.Add(92uy); out.Add(114uy)
            elif b = 9uy then
                out.Add(92uy); out.Add(116uy)
            elif b = 60uy then
                appendRaw out "\\u003c"
            elif b = 62uy then
                appendRaw out "\\u003e"
            elif b = 38uy then
                appendRaw out "\\u0026"
            elif b < 32uy then
                out.Add(92uy); out.Add(117uy); out.Add(48uy); out.Add(48uy)
                out.Add(hexDigitByte ((int b >>> 4) &&& 0xF))
                out.Add(hexDigitByte (int b &&& 0xF))
            else
                out.Add(b)
    out.Add(34uy)

let private appendInt (out: ResizeArray<byte>) (v: int) : unit =
    appendRaw out (string v)

let private appendInt64 (out: ResizeArray<byte>) (v: int64) : unit =
    appendRaw out (string v)

let private appendBool (out: ResizeArray<byte>) (b: bool) : unit =
    if b then appendRaw out "true" else appendRaw out "false"

let private isIntegralFloat (v: float) : bool =
    not (Double.IsNaN v) && not (Double.IsInfinity v) && v = Math.Floor(v) && Math.Abs(v) < 9.0e15

let private appendNumber (out: ResizeArray<byte>) (v: float) : unit =
    if v = 0.0 then
        out.Add(48uy)
    elif isIntegralFloat v then
        appendInt64 out (int64 v)
    else
        appendRaw out (string v)

let rec private appendCanonicalJson (out: ResizeArray<byte>) (value: Json) : unit =
    match value with
    | JNull -> appendRaw out "null"
    | JBool b -> appendBool out b
    | JNum n -> appendNumber out n
    | JStr s -> appendEscaped out s
    | JArr items ->
        out.Add(91uy)
        for i = 0 to items.Length - 1 do
            if i > 0 then out.Add(44uy)
            appendCanonicalJson out items.[i]
        out.Add(93uy)
    | JObj fields ->
        let sorted = Array.copy fields
        Array.sortInPlaceWith (fun (k1: string, _) (k2: string, _) -> String.CompareOrdinal(k1, k2)) sorted
        out.Add(123uy)
        for i = 0 to sorted.Length - 1 do
            if i > 0 then out.Add(44uy)
            let (k, v) = sorted.[i]
            appendEscaped out k
            out.Add(58uy)
            appendCanonicalJson out v
        out.Add(125uy)

let fingerprintJson (value: Json) : string =
    let out = ResizeArray<byte>(256)
    appendCanonicalJson out value
    Encoding.UTF8.GetString(out.ToArray())

// ----------------------------------------------------------------------------
// Shared JSON Accessor Helpers
// ----------------------------------------------------------------------------

let private tryGetField (fields: (string * Json)[]) (key: string) : Json option =
    let mutable found: Json option = None
    let mutable i = fields.Length - 1
    while i >= 0 && found.IsNone do
        let (k, v) = fields.[i]
        if k = key then found <- Some v
        i <- i - 1
    found

let private asObject (value: Json) : Result<(string * Json)[], string> =
    match value with
    | JObj fields -> Ok fields
    | _ -> Error "Expected JSON object"

let private asArray (value: Json) : Result<Json[], string> =
    match value with
    | JArr items -> Ok items
    | _ -> Error "Expected JSON array"

let private asString (value: Json) : Result<string, string> =
    match value with
    | JStr s -> Ok s
    | _ -> Error "Expected JSON string"

let private asBool (value: Json) : Result<bool, string> =
    match value with
    | JBool b -> Ok b
    | _ -> Error "Expected JSON boolean"

let private asFloat (value: Json) : Result<float, string> =
    match value with
    | JNum n -> Ok n
    | _ -> Error "Expected JSON number"

let private asInt (value: Json) : Result<int, string> =
    match value with
    | JNum n ->
        if not (Double.IsNaN n) && not (Double.IsInfinity n) && n = Math.Floor(n) && n >= -2147483648.0 && n <= 2147483647.0 then
            Ok (int n)
        else
            Error "Expected 32-bit integer"
    | _ -> Error "Expected JSON number for int"

let private reqField (fields: (string * Json)[]) (key: string) : Result<Json, string> =
    match tryGetField fields key with
    | Some v -> Ok v
    | None -> Error ("Missing required field: " + key)

let private reqString (fields: (string * Json)[]) (key: string) : Result<string, string> =
    match reqField fields key with
    | Error e -> Error e
    | Ok v -> asString v

let private reqInt (fields: (string * Json)[]) (key: string) : Result<int, string> =
    match reqField fields key with
    | Error e -> Error e
    | Ok v -> asInt v

let private reqFloat (fields: (string * Json)[]) (key: string) : Result<float, string> =
    match reqField fields key with
    | Error e -> Error e
    | Ok v -> asFloat v

let private reqBool (fields: (string * Json)[]) (key: string) : Result<bool, string> =
    match reqField fields key with
    | Error e -> Error e
    | Ok v -> asBool v

let private reqArray (fields: (string * Json)[]) (key: string) : Result<Json[], string> =
    match reqField fields key with
    | Error e -> Error e
    | Ok v -> asArray v

let private reqObject (fields: (string * Json)[]) (key: string) : Result<(string * Json)[], string> =
    match reqField fields key with
    | Error e -> Error e
    | Ok v -> asObject v

let private optString (fields: (string * Json)[]) (key: string) : Result<string option, string> =
    match tryGetField fields key with
    | None -> Ok None
    | Some JNull -> Ok None
    | Some v ->
        match asString v with
        | Ok s -> Ok (Some s)
        | Error e -> Error e

let private optInt (fields: (string * Json)[]) (key: string) : Result<int option, string> =
    match tryGetField fields key with
    | None -> Ok None
    | Some JNull -> Ok None
    | Some v ->
        match asInt v with
        | Ok n -> Ok (Some n)
        | Error e -> Error e

let private decodeStringArray (items: Json[]) : Result<string[], string> =
    let result = Array.zeroCreate<string> items.Length
    let mutable errMsg: string option = None
    let mutable i = 0
    while i < items.Length && errMsg.IsNone do
        match asString items.[i] with
        | Ok s -> result.[i] <- s
        | Error e -> errMsg <- Some e
        i <- i + 1
    match errMsg with
    | Some e -> Error e
    | None -> Ok result

let private decodeIntArray (items: Json[]) : Result<int[], string> =
    let result = Array.zeroCreate<int> items.Length
    let mutable errMsg: string option = None
    let mutable i = 0
    while i < items.Length && errMsg.IsNone do
        match asInt items.[i] with
        | Ok n -> result.[i] <- n
        | Error e -> errMsg <- Some e
        i <- i + 1
    match errMsg with
    | Some e -> Error e
    | None -> Ok result

// ============================================================================
// 2. JSON Decoding (src/Test/JsonDecoding/JsonDecoding.purs)
// ============================================================================

type Profile =
    { City: string
      Note: string option
      Scores: float[] }

type User =
    { Id: int
      Name: string
      Active: bool
      Profile: Profile option
      Tags: string[] }

type Item =
    { Sku: string
      Quantity: int
      Price: float }

type Event =
    | View of string * int option
    | Purchase of int * Item[]

type Payload =
    { Version: int
      Next: string option
      Users: User[]
      Events: Event[] }

let private decodeProfile (raw: Json) : Result<Profile, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqString obj "city" with
        | Error e -> Error e
        | Ok city ->
            match reqArray obj "scores" with
            | Error e -> Error e
            | Ok scoreItems ->
                let scores = Array.zeroCreate<float> scoreItems.Length
                let mutable errMsg: string option = None
                let mutable i = 0
                while i < scoreItems.Length && errMsg.IsNone do
                    match asFloat scoreItems.[i] with
                    | Ok v -> scores.[i] <- v
                    | Error e -> errMsg <- Some e
                    i <- i + 1
                match errMsg with
                | Some e -> Error e
                | None ->
                    match optString obj "note" with
                    | Error e -> Error e
                    | Ok note -> Ok { City = city; Note = note; Scores = scores }

let private decodeUser (raw: Json) : Result<User, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqInt obj "id" with
        | Error e -> Error e
        | Ok id ->
            match reqString obj "name" with
            | Error e -> Error e
            | Ok name ->
                match reqBool obj "active" with
                | Error e -> Error e
                | Ok active ->
                    match reqArray obj "tags" with
                    | Error e -> Error e
                    | Ok tagItems ->
                        match decodeStringArray tagItems with
                        | Error e -> Error e
                        | Ok tags ->
                            let profileRes =
                                match tryGetField obj "profile" with
                                | None -> Ok None
                                | Some JNull -> Ok None
                                | Some pJson ->
                                    match decodeProfile pJson with
                                    | Ok p -> Ok (Some p)
                                    | Error e -> Error e
                            match profileRes with
                            | Error e -> Error e
                            | Ok profile ->
                                Ok { Id = id; Name = name; Active = active; Profile = profile; Tags = tags }

let private decodeItem (raw: Json) : Result<Item, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqString obj "sku" with
        | Error e -> Error e
        | Ok sku ->
            match reqInt obj "quantity" with
            | Error e -> Error e
            | Ok quantity ->
                match reqFloat obj "price" with
                | Error e -> Error e
                | Ok price -> Ok { Sku = sku; Quantity = quantity; Price = price }

let private decodeEvent (raw: Json) : Result<Event, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqString obj "tag" with
        | Error e -> Error e
        | Ok tag ->
            if tag = "view" then
                match reqString obj "path" with
                | Error e -> Error e
                | Ok path ->
                    match optInt obj "duration" with
                    | Error e -> Error e
                    | Ok duration -> Ok (View (path, duration))
            elif tag = "purchase" then
                match reqInt obj "orderId" with
                | Error e -> Error e
                | Ok orderId ->
                    match reqArray obj "items" with
                    | Error e -> Error e
                    | Ok rawItems ->
                        let items = ResizeArray<Item>(rawItems.Length)
                        let mutable errMsg: string option = None
                        let mutable i = 0
                        while i < rawItems.Length && errMsg.IsNone do
                            match decodeItem rawItems.[i] with
                            | Ok item -> items.Add(item)
                            | Error e -> errMsg <- Some e
                            i <- i + 1
                        match errMsg with
                        | Some e -> Error e
                        | None -> Ok (Purchase (orderId, items.ToArray()))
            else
                Error "TypeMismatch: Event tag"

let decodePayload (root: Json) : Result<Payload, string> =
    match asObject root with
    | Error e -> Error e
    | Ok obj ->
        match reqInt obj "version" with
        | Error e -> Error e
        | Ok version ->
            match reqArray obj "users" with
            | Error e -> Error e
            | Ok rawUsers ->
                let users = ResizeArray<User>(rawUsers.Length)
                let mutable errMsg: string option = None
                let mutable i = 0
                while i < rawUsers.Length && errMsg.IsNone do
                    match decodeUser rawUsers.[i] with
                    | Ok u -> users.Add(u)
                    | Error e -> errMsg <- Some e
                    i <- i + 1
                match errMsg with
                | Some e -> Error e
                | None ->
                    match reqArray obj "events" with
                    | Error e -> Error e
                    | Ok rawEvents ->
                        let events = ResizeArray<Event>(rawEvents.Length)
                        let mutable j = 0
                        while j < rawEvents.Length && errMsg.IsNone do
                            match decodeEvent rawEvents.[j] with
                            | Ok ev -> events.Add(ev)
                            | Error e -> errMsg <- Some e
                            j <- j + 1
                        match errMsg with
                        | Some e -> Error e
                        | None ->
                            match optString obj "next" with
                            | Error e -> Error e
                            | Ok nextVal ->
                                Ok
                                    { Version = version
                                      Next = nextVal
                                      Users = users.ToArray()
                                      Events = events.ToArray() }

let decodePayloadText (text: string) : Result<Payload, string> =
    match parseJson text with
    | Error e -> Error e
    | Ok j -> decodePayload j

// Canonical Payload serializer (matches decoding.cc bit-for-bit)

let private appendProfile (out: ResizeArray<byte>) (profile: Profile) : unit =
    appendRaw out "{\"city\":"
    appendEscaped out profile.City
    appendRaw out ",\"note\":"
    match profile.Note with
    | Some n -> appendEscaped out n
    | None -> appendRaw out "null"
    appendRaw out ",\"scores\":["
    for i = 0 to profile.Scores.Length - 1 do
        if i > 0 then out.Add(44uy)
        appendNumber out profile.Scores.[i]
    appendRaw out "]}"

let private appendUser (out: ResizeArray<byte>) (user: User) : unit =
    appendRaw out "{\"active\":"
    appendBool out user.Active
    appendRaw out ",\"id\":"
    appendInt out user.Id
    appendRaw out ",\"name\":"
    appendEscaped out user.Name
    appendRaw out ",\"profile\":"
    match user.Profile with
    | Some p -> appendProfile out p
    | None -> appendRaw out "null"
    appendRaw out ",\"tags\":["
    for i = 0 to user.Tags.Length - 1 do
        if i > 0 then out.Add(44uy)
        appendEscaped out user.Tags.[i]
    appendRaw out "]}"

let private appendItem (out: ResizeArray<byte>) (item: Item) : unit =
    appendRaw out "{\"price\":"
    appendNumber out item.Price
    appendRaw out ",\"quantity\":"
    appendInt out item.Quantity
    appendRaw out ",\"sku\":"
    appendEscaped out item.Sku
    out.Add(125uy)

let private appendEvent (out: ResizeArray<byte>) (ev: Event) : unit =
    match ev with
    | View (path, duration) ->
        appendRaw out "{\"duration\":"
        match duration with
        | Some d -> appendInt out d
        | None -> appendRaw out "null"
        appendRaw out ",\"path\":"
        appendEscaped out path
        appendRaw out ",\"tag\":\"view\"}"
    | Purchase (orderId, items) ->
        appendRaw out "{\"items\":["
        for i = 0 to items.Length - 1 do
            if i > 0 then out.Add(44uy)
            appendItem out items.[i]
        appendRaw out "],\"orderId\":"
        appendInt out orderId
        appendRaw out ",\"tag\":\"purchase\"}"

let fingerprintPayload (res: Result<Payload, string>) : string =
    let out = ResizeArray<byte>(512)
    match res with
    | Error msg ->
        appendRaw out "{\"error\":"
        appendEscaped out msg
        out.Add(125uy)
    | Ok payload ->
        appendRaw out "{\"value\":{\"events\":["
        for i = 0 to payload.Events.Length - 1 do
            if i > 0 then out.Add(44uy)
            appendEvent out payload.Events.[i]
        appendRaw out "],\"next\":"
        match payload.Next with
        | Some n -> appendEscaped out n
        | None -> appendRaw out "null"
        appendRaw out ",\"users\":["
        for i = 0 to payload.Users.Length - 1 do
            if i > 0 then out.Add(44uy)
            appendUser out payload.Users.[i]
        appendRaw out "],\"version\":"
        appendInt out payload.Version
        appendRaw out "}}"
    Encoding.UTF8.GetString(out.ToArray())

// ============================================================================
// 3. JSON to Typed AST (src/Test/JsonTypedAst/JsonTypedAst.purs)
// ============================================================================

type SourcePos =
    { Line: int
      Column: int }

type SourceSpan =
    { Path: string
      Start: SourcePos
      End: SourcePos }

type Qualified =
    { Module: string option
      Name: string }

type TypeConstraint =
    { Parts: string[]
      Args: ExprType[] }

and RowField =
    { Label: string
      Type: ExprType }

and ExprType =
    | TInt
    | TNumber
    | TString
    | TChar
    | TBoolean
    | TUnit
    | TAny
    | TTypeLevelString of string
    | TArray of ExprType
    | TTypeVar of string
    | TAdt of string * string[] * ExprType[]
    | TTypeApp of ExprType * ExprType[]
    | TFunc of ExprType[] * ExprType
    | TRow of RowField[] * ExprType option
    | TRecord of ExprType
    | TForAll of string[] * ExprType
    | TConstrainedType of TypeConstraint[] * ExprType

type ConstructorType =
    | ProductType
    | SumType

type Meta =
    | IsConstructor of ConstructorType * string[]
    | IsNewtype
    | IsTypeClassConstructor
    | IsForeign
    | IsWhere
    | IsSyntheticApp

type BindingUsage =
    { BindingId: int
      MaxUses: int option
      HasEscapingUseContext: bool option }

type VariableUse =
    { BindingId: int
      LastLocalUse: bool option }

type SourceUsage =
    { BindingUsage: BindingUsage option
      VariableUse: VariableUse option }

type Ann =
    { Span: SourceSpan
      Meta: Meta option
      Type: ExprType option
      SourceUsage: SourceUsage option }

type BinderProp =
    { Key: string
      Value: Binder }

and BinderLiteral =
    | BLitInt of int
    | BLitNumber of float
    | BLitString of string
    | BLitChar of string
    | BLitBoolean of bool
    | BLitArray of Binder[]
    | BLitRecord of BinderProp[]

and Binder =
    | BinderNull of Ann
    | BinderVar of Ann * string
    | BinderNamed of Ann * string * Binder
    | BinderLit of Ann * BinderLiteral
    | BinderConstructor of Ann * Qualified * Qualified * Binder[]

type ExprProp =
    { Key: string
      Value: Expr }

and ExprLiteral =
    | ELitInt of int
    | ELitNumber of float
    | ELitString of string
    | ELitChar of string
    | ELitBoolean of bool
    | ELitArray of Expr[]
    | ELitRecord of ExprProp[]

and Guard =
    { Condition: Expr
      Value: Expr }

and CaseGuard =
    | Unconditional of Expr
    | Guarded of Guard[]

and CaseAlternative =
    { Binders: Binder[]
      Result: CaseGuard }

and Binding =
    { Ann: Ann
      Name: string
      Expr: Expr }

and Bind =
    | NonRec of Binding
    | Rec of Binding[]

and Expr =
    | ExprVar of Ann * Qualified
    | ExprLit of Ann * ExprLiteral
    | ExprConstructor of Ann * string * string * string[]
    | ExprAccessor of Ann * Expr * string
    | ExprUpdate of Ann * Expr * ExprProp[]
    | ExprAbs of Ann * string * Expr
    | ExprApp of Ann * Expr * Expr
    | ExprCase of Ann * Expr[] * CaseAlternative[]
    | ExprLet of Ann * Bind[] * Expr
    | ExprTypeApp of Ann * Expr * ExprType

type CoreFnImport =
    { Ann: Ann
      Module: string }

type ReExport =
    { Module: string
      Ident: string }

type DataConstructor =
    { Name: string
      Fields: ExprType[] }

type DataDecl =
    { Name: string
      Vars: string[]
      Constructors: DataConstructor[] }

type ClassMethod =
    { Name: string
      Type: ExprType }

type ClassDecl =
    { Name: string
      Vars: string[]
      Superclasses: TypeConstraint[]
      Methods: ClassMethod[] }

type CoreFnComment =
    | LineComment of string
    | BlockComment of string

type ForeignEntry =
    { Ident: string
      Type: ExprType option }

type CoreFnModule =
    { Name: string
      Path: string
      Span: SourceSpan
      Imports: CoreFnImport[]
      Exports: string[]
      ReExports: ReExport[]
      DataDecls: DataDecl[]
      ClassDecls: ClassDecl[]
      Decls: Bind[]
      Foreign: ForeignEntry[]
      Comments: CoreFnComment[] }

// ----------------------------------------------------------------------------
// Type Table Parsing & Eager Fixed-Point Resolution (with ordered cycle fallback)
// ----------------------------------------------------------------------------

type private RawRowField =
    { Label: string
      TypeId: int }

type private RawConstraint =
    { Parts: string[]
      ArgIds: int[] }

type private RawType =
    | RInt
    | RNumber
    | RString
    | RChar
    | RBoolean
    | RUnit
    | RAny
    | RTypeLevelString of string
    | RArray of int
    | RTypeVar of string
    | RAdt of string[] * int[]
    | RTypeApp of int * int[]
    | RFunc of int[] * int
    | RRow of RawRowField[] * int option
    | RRecord of int
    | RForAll of string[] * int
    | RConstrainedType of RawConstraint[] * int

let private joinParts (parts: string[]) : string =
    if parts.Length = 0 then ""
    elif parts.Length = 1 then parts.[0]
    else String.Join(".", parts)

let private parseRawPrimitive (name: string) : Result<RawType, string> =
    if name = "Int" then Ok RInt
    elif name = "Number" then Ok RNumber
    elif name = "String" then Ok RString
    elif name = "Char" then Ok RChar
    elif name = "Boolean" then Ok RBoolean
    elif name = "Unit" then Ok RUnit
    elif name = "Any" then Ok RAny
    else Error ("Unknown primitive type: " + name)

let private parseRawType (raw: Json) : Result<RawType, string> =
    match raw with
    | JStr name -> parseRawPrimitive name
    | JObj obj ->
        let typeTagOpt =
            match tryGetField obj "type" with
            | Some (JStr s) -> Some s
            | _ -> None
        match typeTagOpt with
        | None ->
            match tryGetField obj "TypeVar" with
            | Some (JStr v) -> Ok (RTypeVar v)
            | _ -> Error "Missing type tag in typeTable entry"
        | Some kind ->
            if kind = "Adt" then
                match reqArray obj "fqn" with
                | Error e -> Error e
                | Ok fqnRaw ->
                    match decodeStringArray fqnRaw with
                    | Error e -> Error e
                    | Ok parts ->
                        match reqArray obj "args" with
                        | Error e -> Error e
                        | Ok argsRaw ->
                            match decodeIntArray argsRaw with
                            | Error e -> Error e
                            | Ok argIds -> Ok (RAdt (parts, argIds))
            elif kind = "TypeApp" then
                match reqInt obj "constructor" with
                | Error e -> Error e
                | Ok ctorId ->
                    match reqArray obj "args" with
                    | Error e -> Error e
                    | Ok argsRaw ->
                        match decodeIntArray argsRaw with
                        | Error e -> Error e
                        | Ok argIds -> Ok (RTypeApp (ctorId, argIds))
            elif kind = "Func" then
                match reqArray obj "args" with
                | Error e -> Error e
                | Ok argsRaw ->
                    match decodeIntArray argsRaw with
                    | Error e -> Error e
                    | Ok argIds ->
                        match reqInt obj "ret" with
                        | Error e -> Error e
                        | Ok retId -> Ok (RFunc (argIds, retId))
            elif kind = "Array" then
                match reqInt obj "element" with
                | Error e -> Error e
                | Ok elemId -> Ok (RArray elemId)
            elif kind = "TypeVar" then
                match reqString obj "name" with
                | Error e -> Error e
                | Ok name -> Ok (RTypeVar name)
            elif kind = "Record" then
                match reqInt obj "row" with
                | Error e -> Error e
                | Ok rowId -> Ok (RRecord rowId)
            elif kind = "Row" then
                match reqArray obj "fields" with
                | Error e -> Error e
                | Ok fieldItems ->
                    let fields = ResizeArray<RawRowField>(fieldItems.Length)
                    let mutable errMsg: string option = None
                    let mutable i = 0
                    while i < fieldItems.Length && errMsg.IsNone do
                        match asObject fieldItems.[i] with
                        | Error e -> errMsg <- Some e
                        | Ok fObj ->
                            match reqString fObj "label" with
                            | Error e -> errMsg <- Some e
                            | Ok lbl ->
                                match reqInt fObj "type" with
                                | Error e -> errMsg <- Some e
                                | Ok tid -> fields.Add({ Label = lbl; TypeId = tid })
                        i <- i + 1
                    match errMsg with
                    | Some e -> Error e
                    | None ->
                        match optInt obj "tail" with
                        | Error e -> Error e
                        | Ok tailOpt -> Ok (RRow (fields.ToArray(), tailOpt))
            elif kind = "ForAll" then
                match reqArray obj "vars" with
                | Error e -> Error e
                | Ok varsRaw ->
                    match decodeStringArray varsRaw with
                    | Error e -> Error e
                    | Ok vars ->
                        match reqInt obj "body" with
                        | Error e -> Error e
                        | Ok bodyId -> Ok (RForAll (vars, bodyId))
            elif kind = "ConstrainedType" then
                match reqArray obj "constraints" with
                | Error e -> Error e
                | Ok rawCs ->
                    let cs = ResizeArray<RawConstraint>(rawCs.Length)
                    let mutable errMsg: string option = None
                    let mutable i = 0
                    while i < rawCs.Length && errMsg.IsNone do
                        match asObject rawCs.[i] with
                        | Error e -> errMsg <- Some e
                        | Ok cObj ->
                            match reqArray cObj "fqn" with
                            | Error e -> errMsg <- Some e
                            | Ok fqnRaw ->
                                match decodeStringArray fqnRaw with
                                | Error e -> errMsg <- Some e
                                | Ok parts ->
                                    match reqArray cObj "args" with
                                    | Error e -> errMsg <- Some e
                                    | Ok argsRaw ->
                                        match decodeIntArray argsRaw with
                                        | Error e -> errMsg <- Some e
                                        | Ok argIds -> cs.Add({ Parts = parts; ArgIds = argIds })
                        i <- i + 1
                    match errMsg with
                    | Some e -> Error e
                    | None ->
                        match reqInt obj "body" with
                        | Error e -> Error e
                        | Ok bodyId -> Ok (RConstrainedType (cs.ToArray(), bodyId))
            elif kind = "TypeLevelString" then
                match reqString obj "value" with
                | Error e -> Error e
                | Ok v -> Ok (RTypeLevelString v)
            else
                parseRawPrimitive kind
    | _ -> Error "Invalid typeTable entry"

let private isSettled (memo: ExprType option[]) (id: int) : bool =
    id >= 0 && id < memo.Length && memo.[id].IsSome

let private allSettled (memo: ExprType option[]) (ids: int[]) : bool =
    let mutable ok = true
    let mutable i = 0
    while ok && i < ids.Length do
        if not (isSettled memo ids.[i]) then ok <- false
        i <- i + 1
    ok

let private isRawReady (memo: ExprType option[]) (raw: RawType) : bool =
    match raw with
    | RAdt (_, args) -> allSettled memo args
    | RTypeApp (ctorId, args) -> isSettled memo ctorId && allSettled memo args
    | RFunc (args, retId) -> allSettled memo args && isSettled memo retId
    | RArray elemId -> isSettled memo elemId
    | RRecord rowId -> isSettled memo rowId
    | RRow (fields, tailOpt) ->
        let mutable ok = true
        let mutable i = 0
        while ok && i < fields.Length do
            if not (isSettled memo fields.[i].TypeId) then ok <- false
            i <- i + 1
        if ok then
            match tailOpt with
            | Some tid -> isSettled memo tid
            | None -> true
        else
            false
    | RForAll (_, bodyId) -> isSettled memo bodyId
    | RConstrainedType (cs, bodyId) ->
        let mutable ok = isSettled memo bodyId
        let mutable i = 0
        while ok && i < cs.Length do
            if not (allSettled memo cs.[i].ArgIds) then ok <- false
            i <- i + 1
        ok
    | _ -> true

let private resolveMemo (memo: ExprType option[]) (id: int) : ExprType =
    if id >= 0 && id < memo.Length then
        match memo.[id] with
        | Some t -> t
        | None -> TAny
    else
        TAny

let private resolveMemoArgs (memo: ExprType option[]) (ids: int[]) : ExprType[] =
    Array.init ids.Length (fun i -> resolveMemo memo ids.[i])

let private buildExprType (memo: ExprType option[]) (raw: RawType) : ExprType =
    match raw with
    | RInt -> TInt
    | RNumber -> TNumber
    | RString -> TString
    | RChar -> TChar
    | RBoolean -> TBoolean
    | RUnit -> TUnit
    | RAny -> TAny
    | RTypeLevelString s -> TTypeLevelString s
    | RArray elemId -> TArray (resolveMemo memo elemId)
    | RTypeVar name -> TTypeVar name
    | RAdt (parts, argIds) -> TAdt (joinParts parts, parts, resolveMemoArgs memo argIds)
    | RTypeApp (ctorId, argIds) -> TTypeApp (resolveMemo memo ctorId, resolveMemoArgs memo argIds)
    | RFunc (argIds, retId) -> TFunc (resolveMemoArgs memo argIds, resolveMemo memo retId)
    | RRow (rawFields, tailOpt) ->
        let fields =
            Array.init rawFields.Length (fun i ->
                { Label = rawFields.[i].Label
                  Type = resolveMemo memo rawFields.[i].TypeId })
        let tail =
            match tailOpt with
            | Some tid -> Some (resolveMemo memo tid)
            | None -> None
        TRow (fields, tail)
    | RRecord rowId -> TRecord (resolveMemo memo rowId)
    | RForAll (vars, bodyId) -> TForAll (vars, resolveMemo memo bodyId)
    | RConstrainedType (rawCs, bodyId) ->
        let cs =
            Array.init rawCs.Length (fun i ->
                { Parts = rawCs.[i].Parts
                  Args = resolveMemoArgs memo rawCs.[i].ArgIds })
        TConstrainedType (cs, resolveMemo memo bodyId)

let private resolveTypeTable (rawEntries: RawType[]) : ExprType[] =
    let count = rawEntries.Length
    let memo = Array.create<ExprType option> count None
    let mutable pending = ResizeArray<int>(count)
    for i = 0 to count - 1 do
        pending.Add(i)
    while pending.Count > 0 do
        let prevCount = pending.Count
        let nextPending = ResizeArray<int>()
        for i = 0 to prevCount - 1 do
            let idx = pending.[i]
            if isRawReady memo rawEntries.[idx] then
                memo.[idx] <- Some (buildExprType memo rawEntries.[idx])
            else
                nextPending.Add(idx)
        if nextPending.Count = prevCount then
            let first = nextPending.[0]
            memo.[first] <- Some (buildExprType memo rawEntries.[first])
            let trimmed = ResizeArray<int>(nextPending.Count - 1)
            for k = 1 to nextPending.Count - 1 do
                trimmed.Add(nextPending.[k])
            pending <- trimmed
        else
            pending <- nextPending
    Array.init count (fun i ->
        match memo.[i] with
        | Some t -> t
        | None -> TAny)

let private resolveChecked (table: ExprType[]) (id: int) : Result<ExprType, string> =
    if id >= 0 && id < table.Length then Ok table.[id]
    else Error "TypeTable index out of bounds"

// ----------------------------------------------------------------------------
// CoreFn + TAST Decoders
// ----------------------------------------------------------------------------

let private emptySpan () : SourceSpan =
    { Path = "<internal>"
      Start = { Line = 0; Column = 0 }
      End = { Line = 0; Column = 0 } }

let private decodeModuleName (raw: Json) : Result<string, string> =
    match asArray raw with
    | Error e -> Error e
    | Ok items ->
        match decodeStringArray items with
        | Error e -> Error e
        | Ok parts -> Ok (joinParts parts)

let private decodeSourcePos (raw: Json) : Result<SourcePos, string> =
    match asArray raw with
    | Error e -> Error e
    | Ok items ->
        match decodeIntArray items with
        | Error e -> Error e
        | Ok vals ->
            if vals.Length <> 2 then Error "SourcePos must have 2 elements"
            else Ok { Line = vals.[0]; Column = vals.[1] }

let private decodeSourceSpan (path: string) (raw: Json) : Result<SourceSpan, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqField obj "start" with
        | Error e -> Error e
        | Ok startRaw ->
            match decodeSourcePos startRaw with
            | Error e -> Error e
            | Ok startPos ->
                match reqField obj "end" with
                | Error e -> Error e
                | Ok endRaw ->
                    match decodeSourcePos endRaw with
                    | Error e -> Error e
                    | Ok endPos -> Ok { Path = path; Start = startPos; End = endPos }

let private decodeStringLiteral (raw: Json) : Result<string, string> =
    match raw with
    | JStr s -> Ok s
    | JArr items ->
        let buf = ResizeArray<byte>(items.Length)
        let mutable errMsg: string option = None
        let mutable i = 0
        while i < items.Length && errMsg.IsNone do
            match asInt items.[i] with
            | Error e -> errMsg <- Some e
            | Ok cp ->
                if cp < 0 || cp > 0x10FFFF then
                    errMsg <- Some "Code point out of range"
                else
                    appendUtf8CodePoint buf cp
            i <- i + 1
        match errMsg with
        | Some e -> Error e
        | None -> Ok (Encoding.UTF8.GetString(buf.ToArray()))
    | _ -> Error "Expected string or code-point array"

let private decodeMeta (raw: Json) : Result<Meta, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqString obj "metaType" with
        | Error e -> Error e
        | Ok kind ->
            if kind = "IsConstructor" then
                match reqString obj "constructorType" with
                | Error e -> Error e
                | Ok ctStr ->
                    let ct = if ctStr = "SumType" then SumType else ProductType
                    match reqArray obj "identifiers" with
                    | Error e -> Error e
                    | Ok rawIds ->
                        match decodeStringArray rawIds with
                        | Error e -> Error e
                        | Ok idents -> Ok (IsConstructor (ct, idents))
            elif kind = "IsNewtype" then Ok IsNewtype
            elif kind = "IsTypeClassConstructor" then Ok IsTypeClassConstructor
            elif kind = "IsForeign" then Ok IsForeign
            elif kind = "IsWhere" then Ok IsWhere
            elif kind = "IsSyntheticApp" then Ok IsSyntheticApp
            else Error ("Unknown metaType: " + kind)

let private decodeSourceBindingId (raw: Json) : Result<int, string> =
    match asFloat raw with
    | Error e -> Error e
    | Ok v ->
        if not (Double.IsNaN v) && not (Double.IsInfinity v) && v >= 0.0 && v <= 2147483647.0 && Math.Floor(v) = v then
            Ok (int v)
        else
            Error "Invalid source bindingId"

let private decodeSourceUsage (obj: (string * Json)[]) : Result<SourceUsage option, string> =
    let bindingRes =
        match tryGetField obj "bindingUsage" with
        | None -> Ok None
        | Some JNull -> Ok None
        | Some rawBinding ->
            match asObject rawBinding with
            | Error e -> Error e
            | Ok bObj ->
                match reqField bObj "bindingId" with
                | Error e -> Error e
                | Ok bidRaw ->
                    match decodeSourceBindingId bidRaw with
                    | Error e -> Error e
                    | Ok bid ->
                        let maxUsesRes =
                            match tryGetField bObj "maxUses" with
                            | None -> Ok None
                            | Some JNull -> Ok None
                            | Some rawMax ->
                                match asFloat rawMax with
                                | Error e -> Error e
                                | Ok count ->
                                    if not (Double.IsNaN count) && not (Double.IsInfinity count) && count >= 0.0 && Math.Floor(count) = count then
                                        if count <= 2147483647.0 then Ok (Some (int count))
                                        else Ok None
                                    else
                                        Error "Invalid maxUses"
                        match maxUsesRes with
                        | Error e -> Error e
                        | Ok maxUses ->
                            let escRes =
                                match tryGetField bObj "hasEscapingUseContext" with
                                | None -> Ok None
                                | Some JNull -> Ok None
                                | Some rawEsc ->
                                    match asBool rawEsc with
                                    | Ok b -> Ok (Some b)
                                    | Error e -> Error e
                            match escRes with
                            | Error e -> Error e
                            | Ok esc ->
                                Ok (Some { BindingId = bid; MaxUses = maxUses; HasEscapingUseContext = esc })
    match bindingRes with
    | Error e -> Error e
    | Ok bUsage ->
        let varRes =
            match tryGetField obj "variableUse" with
            | None -> Ok None
            | Some JNull -> Ok None
            | Some rawVar ->
                match asObject rawVar with
                | Error e -> Error e
                | Ok vObj ->
                    match reqField vObj "bindingId" with
                    | Error e -> Error e
                    | Ok bidRaw ->
                        match decodeSourceBindingId bidRaw with
                        | Error e -> Error e
                        | Ok bid ->
                            let lastRes =
                                match tryGetField vObj "lastLocalUse" with
                                | None -> Ok None
                                | Some JNull -> Ok None
                                | Some rawLast ->
                                    match asBool rawLast with
                                    | Error e -> Error e
                                    | Ok b ->
                                        if not b then Error "lastLocalUse cannot be false"
                                        else Ok (Some true)
                            match lastRes with
                            | Error e -> Error e
                            | Ok lastLocal -> Ok (Some { BindingId = bid; LastLocalUse = lastLocal })
        match varRes with
        | Error e -> Error e
        | Ok vUsage ->
            if bUsage.IsSome || vUsage.IsSome then
                Ok (Some { BindingUsage = bUsage; VariableUse = vUsage })
            else
                Ok None

let private decodeAnn (table: ExprType[]) (raw: Json) (withUsage: bool) : Result<Ann, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        let metaRes =
            match tryGetField obj "meta" with
            | None -> Ok None
            | Some JNull -> Ok None
            | Some mRaw ->
                match decodeMeta mRaw with
                | Ok m -> Ok (Some m)
                | Error e -> Error e
        match metaRes with
        | Error e -> Error e
        | Ok metaOpt ->
            let typeRes =
                match tryGetField obj "type" with
                | None -> Ok None
                | Some JNull -> Ok None
                | Some tRaw ->
                    match asInt tRaw with
                    | Error e -> Error e
                    | Ok tid ->
                        if tid >= 0 && tid < table.Length then Ok (Some table.[tid])
                        else Ok None
            match typeRes with
            | Error e -> Error e
            | Ok typeOpt ->
                let usageRes =
                    if withUsage then decodeSourceUsage obj
                    else Ok None
                match usageRes with
                | Error e -> Error e
                | Ok usageOpt ->
                    Ok
                        { Span = emptySpan ()
                          Meta = metaOpt
                          Type = typeOpt
                          SourceUsage = usageOpt }

let private decodeQualified (raw: Json) : Result<Qualified, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        let modRes =
            match tryGetField obj "moduleName" with
            | None -> Ok None
            | Some JNull -> Ok None
            | Some mRaw ->
                match decodeModuleName mRaw with
                | Ok m -> Ok (Some m)
                | Error e -> Error e
        match modRes with
        | Error e -> Error e
        | Ok modOpt ->
            match reqString obj "identifier" with
            | Error e -> Error e
            | Ok name -> Ok { Module = modOpt; Name = name }

let rec private decodeBinderLiteral (table: ExprType[]) (raw: Json) : Result<BinderLiteral, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqString obj "literalType" with
        | Error e -> Error e
        | Ok kind ->
            if kind = "IntLiteral" then
                match reqInt obj "value" with
                | Ok v -> Ok (BLitInt v)
                | Error e -> Error e
            elif kind = "NumberLiteral" then
                match reqFloat obj "value" with
                | Ok v -> Ok (BLitNumber v)
                | Error e -> Error e
            elif kind = "StringLiteral" then
                match reqField obj "value" with
                | Error e -> Error e
                | Ok v ->
                    match decodeStringLiteral v with
                    | Ok s -> Ok (BLitString s)
                    | Error e -> Error e
            elif kind = "CharLiteral" then
                match reqField obj "value" with
                | Error e -> Error e
                | Ok v ->
                    match decodeStringLiteral v with
                    | Ok s -> Ok (BLitChar s)
                    | Error e -> Error e
            elif kind = "BooleanLiteral" then
                match reqBool obj "value" with
                | Ok b -> Ok (BLitBoolean b)
                | Error e -> Error e
            elif kind = "ArrayLiteral" then
                match reqArray obj "value" with
                | Error e -> Error e
                | Ok rawItems ->
                    let items = ResizeArray<Binder>(rawItems.Length)
                    let mutable errMsg: string option = None
                    let mutable i = 0
                    while i < rawItems.Length && errMsg.IsNone do
                        match decodeBinder table rawItems.[i] with
                        | Ok b -> items.Add(b)
                        | Error e -> errMsg <- Some e
                        i <- i + 1
                    match errMsg with
                    | Some e -> Error e
                    | None -> Ok (BLitArray (items.ToArray()))
            elif kind = "ObjectLiteral" then
                match reqArray obj "value" with
                | Error e -> Error e
                | Ok rawPairs ->
                    let props = ResizeArray<BinderProp>(rawPairs.Length)
                    let mutable errMsg: string option = None
                    let mutable i = 0
                    while i < rawPairs.Length && errMsg.IsNone do
                        match asArray rawPairs.[i] with
                        | Error e -> errMsg <- Some e
                        | Ok pair ->
                            if pair.Length <> 2 then
                                errMsg <- Some "ObjectLiteral entry must be a pair"
                            else
                                match decodeStringLiteral pair.[0] with
                                | Error e -> errMsg <- Some e
                                | Ok k ->
                                    match decodeBinder table pair.[1] with
                                    | Error e -> errMsg <- Some e
                                    | Ok v -> props.Add({ Key = k; Value = v })
                        i <- i + 1
                    match errMsg with
                    | Some e -> Error e
                    | None -> Ok (BLitRecord (props.ToArray()))
            else
                Error ("Unknown literalType: " + kind)

and private decodeBinder (table: ExprType[]) (raw: Json) : Result<Binder, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqField obj "annotation" with
        | Error e -> Error e
        | Ok annRaw ->
            match decodeAnn table annRaw true with
            | Error e -> Error e
            | Ok ann ->
                match reqString obj "binderType" with
                | Error e -> Error e
                | Ok kind ->
                    if kind = "NullBinder" then
                        Ok (BinderNull ann)
                    elif kind = "VarBinder" then
                        match reqString obj "identifier" with
                        | Ok name -> Ok (BinderVar (ann, name))
                        | Error e -> Error e
                    elif kind = "NamedBinder" then
                        match reqString obj "identifier" with
                        | Error e -> Error e
                        | Ok name ->
                            match reqField obj "binder" with
                            | Error e -> Error e
                            | Ok innerRaw ->
                                match decodeBinder table innerRaw with
                                | Ok inner -> Ok (BinderNamed (ann, name, inner))
                                | Error e -> Error e
                    elif kind = "LiteralBinder" then
                        match reqField obj "literal" with
                        | Error e -> Error e
                        | Ok litRaw ->
                            match decodeBinderLiteral table litRaw with
                            | Ok lit -> Ok (BinderLit (ann, lit))
                            | Error e -> Error e
                    elif kind = "ConstructorBinder" then
                        match reqField obj "typeName" with
                        | Error e -> Error e
                        | Ok tnRaw ->
                            match decodeQualified tnRaw with
                            | Error e -> Error e
                            | Ok proper ->
                                let ctorRawRes =
                                    match tryGetField obj "name" with
                                    | Some v ->
                                        match v with
                                        | JNull -> reqField obj "constructorName"
                                        | _ -> Ok v
                                    | None -> reqField obj "constructorName"
                                match ctorRawRes with
                                | Error e -> Error e
                                | Ok ctorRaw ->
                                    match decodeQualified ctorRaw with
                                    | Error e -> Error e
                                    | Ok ctor ->
                                        match reqArray obj "binders" with
                                        | Error e -> Error e
                                        | Ok rawBinders ->
                                            let fields = ResizeArray<Binder>(rawBinders.Length)
                                            let mutable errMsg: string option = None
                                            let mutable i = 0
                                            while i < rawBinders.Length && errMsg.IsNone do
                                                match decodeBinder table rawBinders.[i] with
                                                | Ok b -> fields.Add(b)
                                                | Error e -> errMsg <- Some e
                                                i <- i + 1
                                            match errMsg with
                                            | Some e -> Error e
                                            | None -> Ok (BinderConstructor (ann, proper, ctor, fields.ToArray()))
                    else
                        Error ("Unknown binderType: " + kind)

let rec private decodeExprLiteral (table: ExprType[]) (raw: Json) : Result<ExprLiteral, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqString obj "literalType" with
        | Error e -> Error e
        | Ok kind ->
            if kind = "IntLiteral" then
                match reqInt obj "value" with
                | Ok v -> Ok (ELitInt v)
                | Error e -> Error e
            elif kind = "NumberLiteral" then
                match reqFloat obj "value" with
                | Ok v -> Ok (ELitNumber v)
                | Error e -> Error e
            elif kind = "StringLiteral" then
                match reqField obj "value" with
                | Error e -> Error e
                | Ok v ->
                    match decodeStringLiteral v with
                    | Ok s -> Ok (ELitString s)
                    | Error e -> Error e
            elif kind = "CharLiteral" then
                match reqField obj "value" with
                | Error e -> Error e
                | Ok v ->
                    match decodeStringLiteral v with
                    | Ok s -> Ok (ELitChar s)
                    | Error e -> Error e
            elif kind = "BooleanLiteral" then
                match reqBool obj "value" with
                | Ok b -> Ok (ELitBoolean b)
                | Error e -> Error e
            elif kind = "ArrayLiteral" then
                match reqArray obj "value" with
                | Error e -> Error e
                | Ok rawItems ->
                    let items = ResizeArray<Expr>(rawItems.Length)
                    let mutable errMsg: string option = None
                    let mutable i = 0
                    while i < rawItems.Length && errMsg.IsNone do
                        match decodeExpr table rawItems.[i] with
                        | Ok expr -> items.Add(expr)
                        | Error e -> errMsg <- Some e
                        i <- i + 1
                    match errMsg with
                    | Some e -> Error e
                    | None -> Ok (ELitArray (items.ToArray()))
            elif kind = "ObjectLiteral" then
                match reqArray obj "value" with
                | Error e -> Error e
                | Ok rawPairs ->
                    let props = ResizeArray<ExprProp>(rawPairs.Length)
                    let mutable errMsg: string option = None
                    let mutable i = 0
                    while i < rawPairs.Length && errMsg.IsNone do
                        match asArray rawPairs.[i] with
                        | Error e -> errMsg <- Some e
                        | Ok pair ->
                            if pair.Length <> 2 then
                                errMsg <- Some "ObjectLiteral entry must be a pair"
                            else
                                match decodeStringLiteral pair.[0] with
                                | Error e -> errMsg <- Some e
                                | Ok k ->
                                    match decodeExpr table pair.[1] with
                                    | Error e -> errMsg <- Some e
                                    | Ok v -> props.Add({ Key = k; Value = v })
                        i <- i + 1
                    match errMsg with
                    | Some e -> Error e
                    | None -> Ok (ELitRecord (props.ToArray()))
            else
                Error ("Unknown literalType: " + kind)

and private decodeBinding (table: ExprType[]) (obj: (string * Json)[]) : Result<Binding, string> =
    match reqField obj "annotation" with
    | Error e -> Error e
    | Ok annRaw ->
        match decodeAnn table annRaw true with
        | Error e -> Error e
        | Ok ann ->
            match reqString obj "identifier" with
            | Error e -> Error e
            | Ok name ->
                match reqField obj "expression" with
                | Error e -> Error e
                | Ok exprRaw ->
                    match decodeExpr table exprRaw with
                    | Ok expr -> Ok { Ann = ann; Name = name; Expr = expr }
                    | Error e -> Error e

and private decodeBind (table: ExprType[]) (raw: Json) : Result<Bind, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqString obj "bindType" with
        | Error e -> Error e
        | Ok kind ->
            if kind = "NonRec" then
                match decodeBinding table obj with
                | Ok b -> Ok (NonRec b)
                | Error e -> Error e
            elif kind = "Rec" then
                match reqArray obj "binds" with
                | Error e -> Error e
                | Ok rawBinds ->
                    let group = ResizeArray<Binding>(rawBinds.Length)
                    let mutable errMsg: string option = None
                    let mutable i = 0
                    while i < rawBinds.Length && errMsg.IsNone do
                        match asObject rawBinds.[i] with
                        | Error e -> errMsg <- Some e
                        | Ok bObj ->
                            match decodeBinding table bObj with
                            | Ok b -> group.Add(b)
                            | Error e -> errMsg <- Some e
                        i <- i + 1
                    match errMsg with
                    | Some e -> Error e
                    | None -> Ok (Rec (group.ToArray()))
            else
                Error ("Unknown bindType: " + kind)

and private decodeGuard (table: ExprType[]) (raw: Json) : Result<Guard, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqField obj "guard" with
        | Error e -> Error e
        | Ok condRaw ->
            match decodeExpr table condRaw with
            | Error e -> Error e
            | Ok cond ->
                match reqField obj "expression" with
                | Error e -> Error e
                | Ok valRaw ->
                    match decodeExpr table valRaw with
                    | Ok v -> Ok { Condition = cond; Value = v }
                    | Error e -> Error e

and private decodeCaseAlternative (table: ExprType[]) (raw: Json) : Result<CaseAlternative, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqArray obj "binders" with
        | Error e -> Error e
        | Ok rawBinders ->
            let binders = ResizeArray<Binder>(rawBinders.Length)
            let mutable errMsg: string option = None
            let mutable i = 0
            while i < rawBinders.Length && errMsg.IsNone do
                match decodeBinder table rawBinders.[i] with
                | Ok b -> binders.Add(b)
                | Error e -> errMsg <- Some e
                i <- i + 1
            match errMsg with
            | Some e -> Error e
            | None ->
                match reqBool obj "isGuarded" with
                | Error e -> Error e
                | Ok isGuarded ->
                    if isGuarded then
                        match reqArray obj "expressions" with
                        | Error e -> Error e
                        | Ok rawGuards ->
                            let guards = ResizeArray<Guard>(rawGuards.Length)
                            let mutable g = 0
                            while g < rawGuards.Length && errMsg.IsNone do
                                match decodeGuard table rawGuards.[g] with
                                | Ok gd -> guards.Add(gd)
                                | Error e -> errMsg <- Some e
                                g <- g + 1
                            match errMsg with
                            | Some e -> Error e
                            | None -> Ok { Binders = binders.ToArray(); Result = Guarded (guards.ToArray()) }
                    else
                        match reqField obj "expression" with
                        | Error e -> Error e
                        | Ok exprRaw ->
                            match decodeExpr table exprRaw with
                            | Ok expr -> Ok { Binders = binders.ToArray(); Result = Unconditional expr }
                            | Error e -> Error e

and private decodeExpr (table: ExprType[]) (raw: Json) : Result<Expr, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqField obj "annotation" with
        | Error e -> Error e
        | Ok annRaw ->
            match decodeAnn table annRaw true with
            | Error e -> Error e
            | Ok ann ->
                match reqString obj "type" with
                | Error e -> Error e
                | Ok kind ->
                    if kind = "Var" then
                        match reqField obj "value" with
                        | Error e -> Error e
                        | Ok valRaw ->
                            match decodeQualified valRaw with
                            | Ok q -> Ok (ExprVar (ann, q))
                            | Error e -> Error e
                    elif kind = "Literal" then
                        match reqField obj "value" with
                        | Error e -> Error e
                        | Ok litRaw ->
                            match decodeExprLiteral table litRaw with
                            | Ok lit -> Ok (ExprLit (ann, lit))
                            | Error e -> Error e
                    elif kind = "Constructor" then
                        match reqString obj "typeName" with
                        | Error e -> Error e
                        | Ok typeName ->
                            let ctorRawRes =
                                match tryGetField obj "name" with
                                | Some v ->
                                    match v with
                                    | JNull -> reqField obj "constructorName"
                                    | _ -> Ok v
                                | None -> reqField obj "constructorName"
                            match ctorRawRes with
                            | Error e -> Error e
                            | Ok ctorRaw ->
                                match asString ctorRaw with
                                | Error e -> Error e
                                | Ok ctorName ->
                                    let fieldsRawRes =
                                        match tryGetField obj "fields" with
                                        | Some v ->
                                            match v with
                                            | JNull -> reqField obj "fieldNames"
                                            | _ -> Ok v
                                        | None -> reqField obj "fieldNames"
                                    match fieldsRawRes with
                                    | Error e -> Error e
                                    | Ok fieldsVal ->
                                        match asArray fieldsVal with
                                        | Error e -> Error e
                                        | Ok rawFields ->
                                            let fieldNames = Array.zeroCreate<string> rawFields.Length
                                            let mutable errMsg: string option = None
                                            let mutable i = 0
                                            while i < rawFields.Length && errMsg.IsNone do
                                                match decodeStringLiteral rawFields.[i] with
                                                | Ok s -> fieldNames.[i] <- s
                                                | Error e -> errMsg <- Some e
                                                i <- i + 1
                                            match errMsg with
                                            | Some e -> Error e
                                            | None -> Ok (ExprConstructor (ann, typeName, ctorName, fieldNames))
                    elif kind = "Accessor" then
                        match reqField obj "expression" with
                        | Error e -> Error e
                        | Ok innerRaw ->
                            match decodeExpr table innerRaw with
                            | Error e -> Error e
                            | Ok inner ->
                                match reqField obj "fieldName" with
                                | Error e -> Error e
                                | Ok fnRaw ->
                                    match decodeStringLiteral fnRaw with
                                    | Ok key -> Ok (ExprAccessor (ann, inner, key))
                                    | Error e -> Error e
                    elif kind = "ObjectUpdate" then
                        match reqField obj "expression" with
                        | Error e -> Error e
                        | Ok innerRaw ->
                            match decodeExpr table innerRaw with
                            | Error e -> Error e
                            | Ok inner ->
                                match reqArray obj "updates" with
                                | Error e -> Error e
                                | Ok rawPairs ->
                                    let props = ResizeArray<ExprProp>(rawPairs.Length)
                                    let mutable errMsg: string option = None
                                    let mutable i = 0
                                    while i < rawPairs.Length && errMsg.IsNone do
                                        match asArray rawPairs.[i] with
                                        | Error e -> errMsg <- Some e
                                        | Ok pair ->
                                            if pair.Length <> 2 then
                                                errMsg <- Some "ObjectUpdate entry must be a pair"
                                            else
                                                match decodeStringLiteral pair.[0] with
                                                | Error e -> errMsg <- Some e
                                                | Ok k ->
                                                    match decodeExpr table pair.[1] with
                                                    | Error e -> errMsg <- Some e
                                                    | Ok v -> props.Add({ Key = k; Value = v })
                                        i <- i + 1
                                    match errMsg with
                                    | Some e -> Error e
                                    | None -> Ok (ExprUpdate (ann, inner, props.ToArray()))
                    elif kind = "Abs" then
                        match reqString obj "argument" with
                        | Error e -> Error e
                        | Ok argName ->
                            match reqField obj "body" with
                            | Error e -> Error e
                            | Ok bodyRaw ->
                                match decodeExpr table bodyRaw with
                                | Ok body -> Ok (ExprAbs (ann, argName, body))
                                | Error e -> Error e
                    elif kind = "App" then
                        match reqField obj "abstraction" with
                        | Error e -> Error e
                        | Ok fnRaw ->
                            match decodeExpr table fnRaw with
                            | Error e -> Error e
                            | Ok fnExpr ->
                                match reqField obj "argument" with
                                | Error e -> Error e
                                | Ok argRaw ->
                                    match decodeExpr table argRaw with
                                    | Ok argExpr -> Ok (ExprApp (ann, fnExpr, argExpr))
                                    | Error e -> Error e
                    elif kind = "Case" then
                        match reqArray obj "caseExpressions" with
                        | Error e -> Error e
                        | Ok rawValues ->
                            let values = ResizeArray<Expr>(rawValues.Length)
                            let mutable errMsg: string option = None
                            let mutable i = 0
                            while i < rawValues.Length && errMsg.IsNone do
                                match decodeExpr table rawValues.[i] with
                                | Ok v -> values.Add(v)
                                | Error e -> errMsg <- Some e
                                i <- i + 1
                            match errMsg with
                            | Some e -> Error e
                            | None ->
                                match reqArray obj "caseAlternatives" with
                                | Error e -> Error e
                                | Ok rawAlts ->
                                    let alts = ResizeArray<CaseAlternative>(rawAlts.Length)
                                    let mutable j = 0
                                    while j < rawAlts.Length && errMsg.IsNone do
                                        match decodeCaseAlternative table rawAlts.[j] with
                                        | Ok alt -> alts.Add(alt)
                                        | Error e -> errMsg <- Some e
                                        j <- j + 1
                                    match errMsg with
                                    | Some e -> Error e
                                    | None -> Ok (ExprCase (ann, values.ToArray(), alts.ToArray()))
                    elif kind = "Let" then
                        match reqArray obj "binds" with
                        | Error e -> Error e
                        | Ok rawBinds ->
                            let binds = ResizeArray<Bind>(rawBinds.Length)
                            let mutable errMsg: string option = None
                            let mutable i = 0
                            while i < rawBinds.Length && errMsg.IsNone do
                                match decodeBind table rawBinds.[i] with
                                | Ok b -> binds.Add(b)
                                | Error e -> errMsg <- Some e
                                i <- i + 1
                            match errMsg with
                            | Some e -> Error e
                            | None ->
                                match reqField obj "expression" with
                                | Error e -> Error e
                                | Ok bodyRaw ->
                                    match decodeExpr table bodyRaw with
                                    | Ok body -> Ok (ExprLet (ann, binds.ToArray(), body))
                                    | Error e -> Error e
                    elif kind = "TypeApp" then
                        match reqField obj "expression" with
                        | Error e -> Error e
                        | Ok innerRaw ->
                            match decodeExpr table innerRaw with
                            | Error e -> Error e
                            | Ok inner ->
                                match reqInt obj "typeArgument" with
                                | Error e -> Error e
                                | Ok tid ->
                                    match resolveChecked table tid with
                                    | Ok tArg -> Ok (ExprTypeApp (ann, inner, tArg))
                                    | Error e -> Error e
                    else
                        Error ("Unknown expression type: " + kind)

let private decodeImport (table: ExprType[]) (raw: Json) : Result<CoreFnImport, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqField obj "annotation" with
        | Error e -> Error e
        | Ok annRaw ->
            match decodeAnn table annRaw true with
            | Error e -> Error e
            | Ok ann ->
                match reqField obj "moduleName" with
                | Error e -> Error e
                | Ok mnRaw ->
                    match decodeModuleName mnRaw with
                    | Ok mn -> Ok { Ann = ann; Module = mn }
                    | Error e -> Error e

let private decodeDataConstructor (table: ExprType[]) (raw: Json) : Result<DataConstructor, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        let nameRawRes =
            match tryGetField obj "name" with
            | Some v ->
                match v with
                | JNull -> reqField obj "constructorName"
                | _ -> Ok v
            | None -> reqField obj "constructorName"
        match nameRawRes with
        | Error e -> Error e
        | Ok nameRaw ->
            match asString nameRaw with
            | Error e -> Error e
            | Ok name ->
                let fieldsRawRes =
                    match tryGetField obj "fields" with
                    | Some v ->
                        match v with
                        | JNull -> reqField obj "fieldTypes"
                        | _ -> Ok v
                    | None -> reqField obj "fieldTypes"
                match fieldsRawRes with
                | Error e -> Error e
                | Ok fieldsVal ->
                    match asArray fieldsVal with
                    | Error e -> Error e
                    | Ok rawIds ->
                        match decodeIntArray rawIds with
                        | Error e -> Error e
                        | Ok ids ->
                            let fields = ResizeArray<ExprType>(ids.Length)
                            let mutable errMsg: string option = None
                            let mutable i = 0
                            while i < ids.Length && errMsg.IsNone do
                                match resolveChecked table ids.[i] with
                                | Ok t -> fields.Add(t)
                                | Error e -> errMsg <- Some e
                                i <- i + 1
                            match errMsg with
                            | Some e -> Error e
                            | None -> Ok { Name = name; Fields = fields.ToArray() }

let private decodeDataDecl (table: ExprType[]) (raw: Json) : Result<DataDecl, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        let nameRawRes =
            match tryGetField obj "name" with
            | Some v ->
                match v with
                | JNull -> reqField obj "typeName"
                | _ -> Ok v
            | None -> reqField obj "typeName"
        match nameRawRes with
        | Error e -> Error e
        | Ok nameRaw ->
            match asString nameRaw with
            | Error e -> Error e
            | Ok name ->
                let varsRawOpt =
                    match tryGetField obj "vars" with
                    | Some v ->
                        match v with
                        | JNull -> tryGetField obj "typeVars"
                        | _ -> Some v
                    | None -> tryGetField obj "typeVars"
                let varsRes =
                    match varsRawOpt with
                    | None -> Ok [||]
                    | Some JNull -> Ok [||]
                    | Some v ->
                        match asArray v with
                        | Error e -> Error e
                        | Ok arr -> decodeStringArray arr
                match varsRes with
                | Error e -> Error e
                | Ok vars ->
                    match reqArray obj "constructors" with
                    | Error e -> Error e
                    | Ok rawCtors ->
                        let ctors = ResizeArray<DataConstructor>(rawCtors.Length)
                        let mutable errMsg: string option = None
                        let mutable i = 0
                        while i < rawCtors.Length && errMsg.IsNone do
                            match decodeDataConstructor table rawCtors.[i] with
                            | Ok c -> ctors.Add(c)
                            | Error e -> errMsg <- Some e
                            i <- i + 1
                        match errMsg with
                        | Some e -> Error e
                        | None -> Ok { Name = name; Vars = vars; Constructors = ctors.ToArray() }

let private decodeConstraint (table: ExprType[]) (raw: Json) : Result<TypeConstraint, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqArray obj "fqn" with
        | Error e -> Error e
        | Ok fqnRaw ->
            match decodeStringArray fqnRaw with
            | Error e -> Error e
            | Ok parts ->
                match reqArray obj "args" with
                | Error e -> Error e
                | Ok argsRaw ->
                    match decodeIntArray argsRaw with
                    | Error e -> Error e
                    | Ok ids ->
                        let args = ResizeArray<ExprType>(ids.Length)
                        let mutable errMsg: string option = None
                        let mutable i = 0
                        while i < ids.Length && errMsg.IsNone do
                            match resolveChecked table ids.[i] with
                            | Ok t -> args.Add(t)
                            | Error e -> errMsg <- Some e
                            i <- i + 1
                        match errMsg with
                        | Some e -> Error e
                        | None -> Ok { Parts = parts; Args = args.ToArray() }

let private decodeClassDecl (table: ExprType[]) (raw: Json) : Result<ClassDecl, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match reqString obj "name" with
        | Error e -> Error e
        | Ok name ->
            let varsRes =
                match tryGetField obj "vars" with
                | None -> Ok [||]
                | Some JNull -> Ok [||]
                | Some v ->
                    match asArray v with
                    | Error e -> Error e
                    | Ok arr -> decodeStringArray arr
            match varsRes with
            | Error e -> Error e
            | Ok vars ->
                match reqArray obj "superclasses" with
                | Error e -> Error e
                | Ok rawSupers ->
                    let supers = ResizeArray<TypeConstraint>(rawSupers.Length)
                    let mutable errMsg: string option = None
                    let mutable i = 0
                    while i < rawSupers.Length && errMsg.IsNone do
                        match decodeConstraint table rawSupers.[i] with
                        | Ok c -> supers.Add(c)
                        | Error e -> errMsg <- Some e
                        i <- i + 1
                    match errMsg with
                    | Some e -> Error e
                    | None ->
                        match reqArray obj "methods" with
                        | Error e -> Error e
                        | Ok rawMethods ->
                            let methods = ResizeArray<ClassMethod>(rawMethods.Length)
                            let mutable m = 0
                            while m < rawMethods.Length && errMsg.IsNone do
                                match asObject rawMethods.[m] with
                                | Error e -> errMsg <- Some e
                                | Ok mObj ->
                                    match reqString mObj "name" with
                                    | Error e -> errMsg <- Some e
                                    | Ok mName ->
                                        match reqInt mObj "type" with
                                        | Error e -> errMsg <- Some e
                                        | Ok tid ->
                                            match resolveChecked table tid with
                                            | Ok t -> methods.Add({ Name = mName; Type = t })
                                            | Error e -> errMsg <- Some e
                                m <- m + 1
                            match errMsg with
                            | Some e -> Error e
                            | None ->
                                Ok
                                    { Name = name
                                      Vars = vars
                                      Superclasses = supers.ToArray()
                                      Methods = methods.ToArray() }

let private decodeComment (raw: Json) : Result<CoreFnComment, string> =
    match asObject raw with
    | Error e -> Error e
    | Ok obj ->
        match tryGetField obj "LineComment" with
        | Some v ->
            match v with
            | JNull ->
                match reqString obj "BlockComment" with
                | Ok s -> Ok (BlockComment s)
                | Error e -> Error e
            | _ ->
                match asString v with
                | Ok s -> Ok (LineComment s)
                | Error e -> Error e
        | None ->
            match reqString obj "BlockComment" with
            | Ok s -> Ok (BlockComment s)
            | Error e -> Error e

// ----------------------------------------------------------------------------
// Lexical Source-Usage Validation (CoreFn.Usage.validateSourceUsageModule)
// ----------------------------------------------------------------------------

let private checkPlain (ann: Ann) : Result<unit, string> =
    match ann.SourceUsage with
    | None -> Ok ()
    | Some u ->
        if u.BindingUsage.IsSome || u.VariableUse.IsSome then
            Error "Unexpected sourceUsage on non-binding/non-var annotation"
        else
            Ok ()

let private registerLocal (scope: ResizeArray<string * int option>) (seen: HashSet<int>) (ann: Ann) (name: string) : Result<unit, string> =
    match ann.SourceUsage with
    | None ->
        scope.Add((name, None))
        Ok ()
    | Some u ->
        if u.VariableUse.IsSome then
            Error "Unexpected variableUse on binder/binding annotation"
        else
            match u.BindingUsage with
            | None ->
                scope.Add((name, None))
                Ok ()
            | Some bu ->
                if not (seen.Add(bu.BindingId)) then
                    Error "Duplicate bindingId in module"
                else
                    scope.Add((name, Some bu.BindingId))
                    Ok ()

let private truncateScope (scope: ResizeArray<string * int option>) (outer: int) : unit =
    if scope.Count > outer then
        scope.RemoveRange(outer, scope.Count - outer)

let rec private validateBinder (scope: ResizeArray<string * int option>) (seen: HashSet<int>) (pattern: Binder) : Result<unit, string> =
    match pattern with
    | BinderNull ann -> checkPlain ann
    | BinderVar (ann, name) -> registerLocal scope seen ann name
    | BinderNamed (ann, name, inner) ->
        match registerLocal scope seen ann name with
        | Error e -> Error e
        | Ok () -> validateBinder scope seen inner
    | BinderLit (ann, lit) ->
        match checkPlain ann with
        | Error e -> Error e
        | Ok () ->
            match lit with
            | BLitArray items ->
                let mutable errMsg: string option = None
                let mutable i = 0
                while i < items.Length && errMsg.IsNone do
                    match validateBinder scope seen items.[i] with
                    | Ok () -> ()
                    | Error e -> errMsg <- Some e
                    i <- i + 1
                match errMsg with
                | Some e -> Error e
                | None -> Ok ()
            | BLitRecord props ->
                let mutable errMsg: string option = None
                let mutable i = 0
                while i < props.Length && errMsg.IsNone do
                    match validateBinder scope seen props.[i].Value with
                    | Ok () -> ()
                    | Error e -> errMsg <- Some e
                    i <- i + 1
                match errMsg with
                | Some e -> Error e
                | None -> Ok ()
            | _ -> Ok ()
    | BinderConstructor (ann, _, _, fields) ->
        match checkPlain ann with
        | Error e -> Error e
        | Ok () ->
            let mutable errMsg: string option = None
            let mutable i = 0
            while i < fields.Length && errMsg.IsNone do
                match validateBinder scope seen fields.[i] with
                | Ok () -> ()
                | Error e -> errMsg <- Some e
                i <- i + 1
            match errMsg with
            | Some e -> Error e
            | None -> Ok ()

let rec private validateExpr (scope: ResizeArray<string * int option>) (seen: HashSet<int>) (expr: Expr) : Result<unit, string> =
    let outer = scope.Count
    let res =
        match expr with
        | ExprVar (ann, qual) ->
            match ann.SourceUsage with
            | None -> Ok ()
            | Some u ->
                if u.BindingUsage.IsSome then
                    Error "Unexpected bindingUsage on ExprVar"
                else
                    match u.VariableUse with
                    | None -> Ok ()
                    | Some vu ->
                        if qual.Module.IsSome then
                            Error "Qualified ExprVar cannot carry local variableUse"
                        else
                            let mutable target: int option = None
                            let mutable found = false
                            let mutable i = scope.Count - 1
                            while i >= 0 && not found do
                                let (localName, localId) = scope.[i]
                                if localName = qual.Name then
                                    target <- localId
                                    found <- true
                                i <- i - 1
                            match target with
                            | Some tid when tid = vu.BindingId -> Ok ()
                            | _ -> Error "variableUse bindingId does not match lexical binding"
        | ExprLit (ann, lit) ->
            match checkPlain ann with
            | Error e -> Error e
            | Ok () ->
                match lit with
                | ELitArray items ->
                    let mutable errMsg: string option = None
                    let mutable i = 0
                    while i < items.Length && errMsg.IsNone do
                        match validateExpr scope seen items.[i] with
                        | Ok () -> ()
                        | Error e -> errMsg <- Some e
                        i <- i + 1
                    match errMsg with
                    | Some e -> Error e
                    | None -> Ok ()
                | ELitRecord props ->
                    let mutable errMsg: string option = None
                    let mutable i = 0
                    while i < props.Length && errMsg.IsNone do
                        match validateExpr scope seen props.[i].Value with
                        | Ok () -> ()
                        | Error e -> errMsg <- Some e
                        i <- i + 1
                    match errMsg with
                    | Some e -> Error e
                    | None -> Ok ()
                | _ -> Ok ()
        | ExprConstructor (ann, _, _, _) -> checkPlain ann
        | ExprAccessor (ann, inner, _) ->
            match checkPlain ann with
            | Error e -> Error e
            | Ok () -> validateExpr scope seen inner
        | ExprTypeApp (ann, inner, _) ->
            match checkPlain ann with
            | Error e -> Error e
            | Ok () -> validateExpr scope seen inner
        | ExprUpdate (ann, inner, props) ->
            match checkPlain ann with
            | Error e -> Error e
            | Ok () ->
                match validateExpr scope seen inner with
                | Error e -> Error e
                | Ok () ->
                    let mutable errMsg: string option = None
                    let mutable i = 0
                    while i < props.Length && errMsg.IsNone do
                        match validateExpr scope seen props.[i].Value with
                        | Ok () -> ()
                        | Error e -> errMsg <- Some e
                        i <- i + 1
                    match errMsg with
                    | Some e -> Error e
                    | None -> Ok ()
        | ExprAbs (ann, name, body) ->
            match registerLocal scope seen ann name with
            | Error e -> Error e
            | Ok () -> validateExpr scope seen body
        | ExprApp (ann, fnExpr, argExpr) ->
            match checkPlain ann with
            | Error e -> Error e
            | Ok () ->
                match validateExpr scope seen fnExpr with
                | Error e -> Error e
                | Ok () -> validateExpr scope seen argExpr
        | ExprCase (ann, values, alts) ->
            match checkPlain ann with
            | Error e -> Error e
            | Ok () ->
                let mutable errMsg: string option = None
                let mutable i = 0
                while i < values.Length && errMsg.IsNone do
                    match validateExpr scope seen values.[i] with
                    | Ok () -> ()
                    | Error e -> errMsg <- Some e
                    i <- i + 1
                let mutable a = 0
                while a < alts.Length && errMsg.IsNone do
                    let alt = alts.[a]
                    let mutable b = 0
                    while b < alt.Binders.Length && errMsg.IsNone do
                        match validateBinder scope seen alt.Binders.[b] with
                        | Ok () -> ()
                        | Error e -> errMsg <- Some e
                        b <- b + 1
                    if errMsg.IsNone then
                        match alt.Result with
                        | Unconditional body ->
                            match validateExpr scope seen body with
                            | Ok () -> ()
                            | Error e -> errMsg <- Some e
                        | Guarded guards ->
                            let mutable g = 0
                            while g < guards.Length && errMsg.IsNone do
                                match validateExpr scope seen guards.[g].Condition with
                                | Error e -> errMsg <- Some e
                                | Ok () ->
                                    match validateExpr scope seen guards.[g].Value with
                                    | Ok () -> ()
                                    | Error e -> errMsg <- Some e
                                g <- g + 1
                    truncateScope scope outer
                    a <- a + 1
                match errMsg with
                | Some e -> Error e
                | None -> Ok ()
        | ExprLet (ann, binds, body) ->
            match checkPlain ann with
            | Error e -> Error e
            | Ok () ->
                let mutable errMsg: string option = None
                let mutable i = 0
                while i < binds.Length && errMsg.IsNone do
                    match binds.[i] with
                    | NonRec b ->
                        match validateExpr scope seen b.Expr with
                        | Error e -> errMsg <- Some e
                        | Ok () ->
                            match registerLocal scope seen b.Ann b.Name with
                            | Ok () -> ()
                            | Error e -> errMsg <- Some e
                    | Rec group ->
                        let mutable k = 0
                        while k < group.Length && errMsg.IsNone do
                            match registerLocal scope seen group.[k].Ann group.[k].Name with
                            | Ok () -> ()
                            | Error e -> errMsg <- Some e
                            k <- k + 1
                        let mutable m = 0
                        while m < group.Length && errMsg.IsNone do
                            match validateExpr scope seen group.[m].Expr with
                            | Ok () -> ()
                            | Error e -> errMsg <- Some e
                            m <- m + 1
                    i <- i + 1
                match errMsg with
                | Some e -> Error e
                | None -> validateExpr scope seen body
    truncateScope scope outer
    res

let private validateModuleUsage (m: CoreFnModule) : Result<unit, string> =
    let seen = HashSet<int>()
    let mutable errMsg: string option = None
    let mutable i = 0
    while i < m.Imports.Length && errMsg.IsNone do
        match checkPlain m.Imports.[i].Ann with
        | Ok () -> ()
        | Error e -> errMsg <- Some e
        i <- i + 1
    let validateTop (b: Binding) : Result<unit, string> =
        match checkPlain b.Ann with
        | Error e -> Error e
        | Ok () ->
            let scope = ResizeArray<string * int option>()
            validateExpr scope seen b.Expr
    let mutable d = 0
    while d < m.Decls.Length && errMsg.IsNone do
        match m.Decls.[d] with
        | NonRec b ->
            match validateTop b with
            | Ok () -> ()
            | Error e -> errMsg <- Some e
        | Rec group ->
            let mutable k = 0
            while k < group.Length && errMsg.IsNone do
                match validateTop group.[k] with
                | Ok () -> ()
                | Error e -> errMsg <- Some e
                k <- k + 1
        d <- d + 1
    match errMsg with
    | Some e -> Error e
    | None -> Ok ()

// ----------------------------------------------------------------------------
// Module Decoder
// ----------------------------------------------------------------------------

let decodeTypedAst (root: Json) : Result<CoreFnModule, string> =
    match asObject root with
    | Error e -> Error e
    | Ok obj ->
        match reqField obj "moduleName" with
        | Error e -> Error e
        | Ok mnRaw ->
            match decodeModuleName mnRaw with
            | Error e -> Error e
            | Ok modName ->
                match reqString obj "modulePath" with
                | Error e -> Error e
                | Ok modPath ->
                    match reqField obj "sourceSpan" with
                    | Error e -> Error e
                    | Ok spanRaw ->
                        match decodeSourceSpan modPath spanRaw with
                        | Error e -> Error e
                        | Ok modSpan ->
                            // 1. Type table first
                            let rawTableRes =
                                match tryGetField obj "typeTable" with
                                | None -> Ok [||]
                                | Some JNull -> Ok [||]
                                | Some rawTbl ->
                                    match asArray rawTbl with
                                    | Error e -> Error e
                                    | Ok entries ->
                                        let list = ResizeArray<RawType>(entries.Length)
                                        let mutable errMsg: string option = None
                                        let mutable i = 0
                                        while i < entries.Length && errMsg.IsNone do
                                            match parseRawType entries.[i] with
                                            | Ok rt -> list.Add(rt)
                                            | Error e -> errMsg <- Some e
                                            i <- i + 1
                                        match errMsg with
                                        | Some e -> Error e
                                        | None -> Ok (list.ToArray())
                            match rawTableRes with
                            | Error e -> Error e
                            | Ok rawEntries ->
                                let table = resolveTypeTable rawEntries
                                // 2. Imports
                                let importsRes =
                                    match reqArray obj "imports" with
                                    | Error e -> Error e
                                    | Ok rawImports ->
                                        let imps = ResizeArray<CoreFnImport>(rawImports.Length)
                                        let mutable errMsg: string option = None
                                        let mutable i = 0
                                        while i < rawImports.Length && errMsg.IsNone do
                                            match decodeImport table rawImports.[i] with
                                            | Ok imp -> imps.Add(imp)
                                            | Error e -> errMsg <- Some e
                                            i <- i + 1
                                        match errMsg with
                                        | Some e -> Error e
                                        | None -> Ok (imps.ToArray())
                                // 3. Exports
                                let exportsRes =
                                    match reqArray obj "exports" with
                                    | Error e -> Error e
                                    | Ok rawExports -> decodeStringArray rawExports
                                // 4. ReExports (sorted by module name)
                                let reExportsRes =
                                    match reqObject obj "reExports" with
                                    | Error e -> Error e
                                    | Ok reFields ->
                                        let sorted = Array.copy reFields
                                        Array.sortInPlaceWith (fun (k1: string, _) (k2: string, _) -> String.CompareOrdinal(k1, k2)) sorted
                                        let list = ResizeArray<ReExport>()
                                        let mutable errMsg: string option = None
                                        let mutable i = 0
                                        while i < sorted.Length && errMsg.IsNone do
                                            let (mName, v) = sorted.[i]
                                            match asArray v with
                                            | Error e -> errMsg <- Some e
                                            | Ok idsRaw ->
                                                match decodeStringArray idsRaw with
                                                | Error e -> errMsg <- Some e
                                                | Ok ids ->
                                                    for k = 0 to ids.Length - 1 do
                                                        list.Add({ Module = mName; Ident = ids.[k] })
                                            i <- i + 1
                                        match errMsg with
                                        | Some e -> Error e
                                        | None -> Ok (list.ToArray())
                                // 5. DataDecls
                                let dataDeclsRes =
                                    match tryGetField obj "dataDecls" with
                                    | None -> Ok [||]
                                    | Some JNull -> Ok [||]
                                    | Some raw ->
                                        match asArray raw with
                                        | Error e -> Error e
                                        | Ok rawDecls ->
                                            let decls = ResizeArray<DataDecl>(rawDecls.Length)
                                            let mutable errMsg: string option = None
                                            let mutable i = 0
                                            while i < rawDecls.Length && errMsg.IsNone do
                                                match decodeDataDecl table rawDecls.[i] with
                                                | Ok d -> decls.Add(d)
                                                | Error e -> errMsg <- Some e
                                                i <- i + 1
                                            match errMsg with
                                            | Some e -> Error e
                                            | None -> Ok (decls.ToArray())
                                // 6. ClassDecls
                                let classDeclsRes =
                                    match tryGetField obj "classDecls" with
                                    | None -> Ok [||]
                                    | Some JNull -> Ok [||]
                                    | Some raw ->
                                        match asArray raw with
                                        | Error e -> Error e
                                        | Ok rawDecls ->
                                            let decls = ResizeArray<ClassDecl>(rawDecls.Length)
                                            let mutable errMsg: string option = None
                                            let mutable i = 0
                                            while i < rawDecls.Length && errMsg.IsNone do
                                                match decodeClassDecl table rawDecls.[i] with
                                                | Ok d -> decls.Add(d)
                                                | Error e -> errMsg <- Some e
                                                i <- i + 1
                                            match errMsg with
                                            | Some e -> Error e
                                            | None -> Ok (decls.ToArray())
                                // 7. Decls
                                let declsRes =
                                    match reqArray obj "decls" with
                                    | Error e -> Error e
                                    | Ok rawDecls ->
                                        let decls = ResizeArray<Bind>(rawDecls.Length)
                                        let mutable errMsg: string option = None
                                        let mutable i = 0
                                        while i < rawDecls.Length && errMsg.IsNone do
                                            match decodeBind table rawDecls.[i] with
                                            | Ok b -> decls.Add(b)
                                            | Error e -> errMsg <- Some e
                                            i <- i + 1
                                        match errMsg with
                                        | Some e -> Error e
                                        | None -> Ok (decls.ToArray())
                                // 8. Foreign (sorted by ident)
                                let foreignRes =
                                    match reqArray obj "foreign" with
                                    | Error e -> Error e
                                    | Ok rawForeign ->
                                        match decodeStringArray rawForeign with
                                        | Error e -> Error e
                                        | Ok foreignIdents ->
                                            let annMapRes =
                                                match tryGetField obj "foreignAnnotations" with
                                                | None -> Ok None
                                                | Some JNull -> Ok None
                                                | Some rawAnns ->
                                                    match asObject rawAnns with
                                                    | Error e -> Error e
                                                    | Ok annFields ->
                                                        let dict = Dictionary<string, Json>(annFields.Length)
                                                        for k = 0 to annFields.Length - 1 do
                                                            let (key, value) = annFields.[k]
                                                            dict.[key] <- value
                                                        Ok (Some dict)
                                            match annMapRes with
                                            | Error e -> Error e
                                            | Ok annDictOpt ->
                                                let entries = ResizeArray<ForeignEntry>(foreignIdents.Length)
                                                let mutable errMsg: string option = None
                                                let mutable i = 0
                                                while i < foreignIdents.Length && errMsg.IsNone do
                                                    let ident = foreignIdents.[i]
                                                    match annDictOpt with
                                                    | None -> entries.Add({ Ident = ident; Type = None })
                                                    | Some dict ->
                                                        let mutable annJson = JNull
                                                        if dict.TryGetValue(ident, &annJson) then
                                                            match decodeAnn table annJson false with
                                                            | Ok a -> entries.Add({ Ident = ident; Type = a.Type })
                                                            | Error e -> errMsg <- Some e
                                                        else
                                                            entries.Add({ Ident = ident; Type = None })
                                                    i <- i + 1
                                                match errMsg with
                                                | Some e -> Error e
                                                | None ->
                                                    let arr = entries.ToArray()
                                                    Array.sortInPlaceWith (fun (a: ForeignEntry) (b: ForeignEntry) -> String.CompareOrdinal(a.Ident, b.Ident)) arr
                                                    Ok arr
                                // 9. Comments
                                let commentsRes =
                                    match reqArray obj "comments" with
                                    | Error e -> Error e
                                    | Ok rawComments ->
                                        let comments = ResizeArray<CoreFnComment>(rawComments.Length)
                                        let mutable errMsg: string option = None
                                        let mutable i = 0
                                        while i < rawComments.Length && errMsg.IsNone do
                                            match decodeComment rawComments.[i] with
                                            | Ok c -> comments.Add(c)
                                            | Error e -> errMsg <- Some e
                                            i <- i + 1
                                        match errMsg with
                                        | Some e -> Error e
                                        | None -> Ok (comments.ToArray())

                                match importsRes, exportsRes, reExportsRes, dataDeclsRes, classDeclsRes, declsRes, foreignRes, commentsRes with
                                | Ok imports, Ok exports, Ok reExports, Ok dataDecls, Ok classDecls, Ok decls, Ok foreign, Ok comments ->
                                    let m =
                                        { Name = modName
                                          Path = modPath
                                          Span = modSpan
                                          Imports = imports
                                          Exports = exports
                                          ReExports = reExports
                                          DataDecls = dataDecls
                                          ClassDecls = classDecls
                                          Decls = decls
                                          Foreign = foreign
                                          Comments = comments }
                                    match validateModuleUsage m with
                                    | Ok () -> Ok m
                                    | Error e -> Error e
                                | Error e, _, _, _, _, _, _, _ -> Error e
                                | _, Error e, _, _, _, _, _, _ -> Error e
                                | _, _, Error e, _, _, _, _, _ -> Error e
                                | _, _, _, Error e, _, _, _, _ -> Error e
                                | _, _, _, _, Error e, _, _, _ -> Error e
                                | _, _, _, _, _, Error e, _, _ -> Error e
                                | _, _, _, _, _, _, Error e, _ -> Error e
                                | _, _, _, _, _, _, _, Error e -> Error e

let decodeTypedAstText (text: string) : Result<CoreFnModule, string> =
    match parseJson text with
    | Error e -> Error e
    | Ok j -> decodeTypedAst j

// ----------------------------------------------------------------------------
// Canonical Module Fingerprint Writer (exact mirror of Test.JsonTypedAst.moduleJson)
// ----------------------------------------------------------------------------

let private openTag (out: ResizeArray<byte>) (name: string) : unit =
    out.Add(91uy)
    out.Add(34uy)
    appendRaw out name
    out.Add(34uy)

let private closeTag (out: ResizeArray<byte>) : unit =
    out.Add(93uy)

let private writeOptInt (out: ResizeArray<byte>) (opt: int option) : unit =
    match opt with
    | Some v ->
        openTag out "Just"
        out.Add(44uy)
        appendInt out v
        closeTag out
    | None ->
        openTag out "Nothing"
        closeTag out

let private writeOptBool (out: ResizeArray<byte>) (opt: bool option) : unit =
    match opt with
    | Some v ->
        openTag out "Just"
        out.Add(44uy)
        appendBool out v
        closeTag out
    | None ->
        openTag out "Nothing"
        closeTag out

let private writeSourcePos (out: ResizeArray<byte>) (pos: SourcePos) : unit =
    openTag out "SourcePos"
    out.Add(44uy)
    appendInt out pos.Line
    out.Add(44uy)
    appendInt out pos.Column
    closeTag out

let private writeSourceSpan (out: ResizeArray<byte>) (span: SourceSpan) : unit =
    openTag out "SourceSpan"
    out.Add(44uy)
    appendEscaped out span.Path
    out.Add(44uy)
    writeSourcePos out span.Start
    out.Add(44uy)
    writeSourcePos out span.End
    closeTag out

let rec private writeConstraint (out: ResizeArray<byte>) (c: TypeConstraint) : unit =
    out.Add(91uy)
    out.Add(91uy)
    for i = 0 to c.Parts.Length - 1 do
        if i > 0 then out.Add(44uy)
        appendEscaped out c.Parts.[i]
    out.Add(93uy)
    out.Add(44uy)
    out.Add(91uy)
    for i = 0 to c.Args.Length - 1 do
        if i > 0 then out.Add(44uy)
        writeExprType out c.Args.[i]
    out.Add(93uy)
    out.Add(93uy)

and private writeOptType (out: ResizeArray<byte>) (opt: ExprType option) : unit =
    match opt with
    | Some t ->
        openTag out "Just"
        out.Add(44uy)
        writeExprType out t
        closeTag out
    | None ->
        openTag out "Nothing"
        closeTag out

and private writeExprType (out: ResizeArray<byte>) (t: ExprType) : unit =
    match t with
    | TInt -> openTag out "Int"; closeTag out
    | TNumber -> openTag out "Number"; closeTag out
    | TString -> openTag out "String"; closeTag out
    | TChar -> openTag out "Char"; closeTag out
    | TBoolean -> openTag out "Boolean"; closeTag out
    | TUnit -> openTag out "Unit"; closeTag out
    | TAny -> openTag out "Any"; closeTag out
    | TTypeLevelString s ->
        openTag out "TypeLevelString"
        out.Add(44uy)
        appendEscaped out s
        closeTag out
    | TArray elem ->
        openTag out "Array"
        out.Add(44uy)
        writeExprType out elem
        closeTag out
    | TTypeVar v ->
        openTag out "TypeVar"
        out.Add(44uy)
        appendEscaped out v
        closeTag out
    | TAdt (name, parts, args) ->
        openTag out "ADT"
        out.Add(44uy)
        appendEscaped out name
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to parts.Length - 1 do
            if i > 0 then out.Add(44uy)
            appendEscaped out parts.[i]
        out.Add(93uy)
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to args.Length - 1 do
            if i > 0 then out.Add(44uy)
            writeExprType out args.[i]
        out.Add(93uy)
        closeTag out
    | TTypeApp (baseType, args) ->
        openTag out "TypeApp"
        out.Add(44uy)
        writeExprType out baseType
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to args.Length - 1 do
            if i > 0 then out.Add(44uy)
            writeExprType out args.[i]
        out.Add(93uy)
        closeTag out
    | TFunc (args, res) ->
        openTag out "Func"
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to args.Length - 1 do
            if i > 0 then out.Add(44uy)
            writeExprType out args.[i]
        out.Add(93uy)
        out.Add(44uy)
        writeExprType out res
        closeTag out
    | TRow (fields, tailOpt) ->
        openTag out "Row"
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to fields.Length - 1 do
            if i > 0 then out.Add(44uy)
            out.Add(91uy)
            appendEscaped out fields.[i].Label
            out.Add(44uy)
            writeExprType out fields.[i].Type
            out.Add(93uy)
        out.Add(93uy)
        out.Add(44uy)
        writeOptType out tailOpt
        closeTag out
    | TRecord row ->
        openTag out "Record"
        out.Add(44uy)
        writeExprType out row
        closeTag out
    | TForAll (vars, body) ->
        openTag out "ForAll"
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to vars.Length - 1 do
            if i > 0 then out.Add(44uy)
            appendEscaped out vars.[i]
        out.Add(93uy)
        out.Add(44uy)
        writeExprType out body
        closeTag out
    | TConstrainedType (cs, body) ->
        openTag out "ConstrainedType"
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to cs.Length - 1 do
            if i > 0 then out.Add(44uy)
            writeConstraint out cs.[i]
        out.Add(93uy)
        out.Add(44uy)
        writeExprType out body
        closeTag out

let private writeConstructorType (out: ResizeArray<byte>) (ct: ConstructorType) : unit =
    match ct with
    | ProductType -> openTag out "ProductType"; closeTag out
    | SumType -> openTag out "SumType"; closeTag out

let private writeMeta (out: ResizeArray<byte>) (meta: Meta) : unit =
    match meta with
    | IsConstructor (ct, idents) ->
        openTag out "IsConstructor"
        out.Add(44uy)
        writeConstructorType out ct
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to idents.Length - 1 do
            if i > 0 then out.Add(44uy)
            appendEscaped out idents.[i]
        out.Add(93uy)
        closeTag out
    | IsNewtype -> openTag out "IsNewtype"; closeTag out
    | IsTypeClassConstructor -> openTag out "IsTypeClassConstructor"; closeTag out
    | IsForeign -> openTag out "IsForeign"; closeTag out
    | IsWhere -> openTag out "IsWhere"; closeTag out
    | IsSyntheticApp -> openTag out "IsSyntheticApp"; closeTag out

let private writeSourceBindingId (out: ResizeArray<byte>) (modName: string) (bid: int) : unit =
    openTag out "SourceBindingId"
    out.Add(44uy)
    appendEscaped out modName
    out.Add(44uy)
    appendInt out bid
    closeTag out

let private writeOptSourceUsage (out: ResizeArray<byte>) (opt: SourceUsage option) (modName: string) : unit =
    match opt with
    | None ->
        openTag out "Nothing"
        closeTag out
    | Some u ->
        openTag out "Just"
        out.Add(44uy)
        openTag out "SourceUsage"
        out.Add(44uy)
        match u.BindingUsage with
        | Some bu ->
            openTag out "Just"
            out.Add(44uy)
            openTag out "BindingUsage"
            out.Add(44uy)
            writeSourceBindingId out modName bu.BindingId
            out.Add(44uy)
            writeOptInt out bu.MaxUses
            out.Add(44uy)
            writeOptBool out bu.HasEscapingUseContext
            closeTag out
            closeTag out
        | None ->
            openTag out "Nothing"
            closeTag out
        out.Add(44uy)
        match u.VariableUse with
        | Some vu ->
            openTag out "Just"
            out.Add(44uy)
            openTag out "VariableUse"
            out.Add(44uy)
            writeSourceBindingId out modName vu.BindingId
            out.Add(44uy)
            writeOptBool out vu.LastLocalUse
            closeTag out
            closeTag out
        | None ->
            openTag out "Nothing"
            closeTag out
        closeTag out
        closeTag out

let private writeAnn (out: ResizeArray<byte>) (ann: Ann) (modName: string) : unit =
    openTag out "Ann"
    out.Add(44uy)
    writeSourceSpan out ann.Span
    out.Add(44uy)
    match ann.Meta with
    | Some m ->
        openTag out "Just"
        out.Add(44uy)
        writeMeta out m
        closeTag out
    | None ->
        openTag out "Nothing"
        closeTag out
    out.Add(44uy)
    writeOptType out ann.Type
    out.Add(44uy)
    writeOptSourceUsage out ann.SourceUsage modName
    closeTag out

let private writeQualified (out: ResizeArray<byte>) (q: Qualified) : unit =
    openTag out "Qualified"
    out.Add(44uy)
    match q.Module with
    | Some m ->
        openTag out "Just"
        out.Add(44uy)
        appendEscaped out m
        closeTag out
    | None ->
        openTag out "Nothing"
        closeTag out
    out.Add(44uy)
    appendEscaped out q.Name
    closeTag out

let rec private writeBinderLiteral (out: ResizeArray<byte>) (lit: BinderLiteral) (modName: string) : unit =
    match lit with
    | BLitInt v -> openTag out "LitInt"; out.Add(44uy); appendInt out v; closeTag out
    | BLitNumber v -> openTag out "LitNumber"; out.Add(44uy); appendNumber out v; closeTag out
    | BLitString s -> openTag out "LitString"; out.Add(44uy); appendEscaped out s; closeTag out
    | BLitChar s -> openTag out "LitChar"; out.Add(44uy); appendEscaped out s; closeTag out
    | BLitBoolean b -> openTag out "LitBoolean"; out.Add(44uy); appendBool out b; closeTag out
    | BLitArray items ->
        openTag out "LitArray"
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to items.Length - 1 do
            if i > 0 then out.Add(44uy)
            writeBinder out items.[i] modName
        out.Add(93uy)
        closeTag out
    | BLitRecord props ->
        openTag out "LitRecord"
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to props.Length - 1 do
            if i > 0 then out.Add(44uy)
            openTag out "Prop"
            out.Add(44uy)
            appendEscaped out props.[i].Key
            out.Add(44uy)
            writeBinder out props.[i].Value modName
            closeTag out
        out.Add(93uy)
        closeTag out

and private writeBinder (out: ResizeArray<byte>) (b: Binder) (modName: string) : unit =
    match b with
    | BinderNull ann ->
        openTag out "BinderNull"
        out.Add(44uy)
        writeAnn out ann modName
        closeTag out
    | BinderVar (ann, name) ->
        openTag out "BinderVar"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        appendEscaped out name
        closeTag out
    | BinderNamed (ann, name, inner) ->
        openTag out "BinderNamed"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        appendEscaped out name
        out.Add(44uy)
        writeBinder out inner modName
        closeTag out
    | BinderLit (ann, lit) ->
        openTag out "BinderLit"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        writeBinderLiteral out lit modName
        closeTag out
    | BinderConstructor (ann, proper, ctor, fields) ->
        openTag out "BinderConstructor"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        writeQualified out proper
        out.Add(44uy)
        writeQualified out ctor
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to fields.Length - 1 do
            if i > 0 then out.Add(44uy)
            writeBinder out fields.[i] modName
        out.Add(93uy)
        closeTag out

let rec private writeExprLiteral (out: ResizeArray<byte>) (lit: ExprLiteral) (modName: string) : unit =
    match lit with
    | ELitInt v -> openTag out "LitInt"; out.Add(44uy); appendInt out v; closeTag out
    | ELitNumber v -> openTag out "LitNumber"; out.Add(44uy); appendNumber out v; closeTag out
    | ELitString s -> openTag out "LitString"; out.Add(44uy); appendEscaped out s; closeTag out
    | ELitChar s -> openTag out "LitChar"; out.Add(44uy); appendEscaped out s; closeTag out
    | ELitBoolean b -> openTag out "LitBoolean"; out.Add(44uy); appendBool out b; closeTag out
    | ELitArray items ->
        openTag out "LitArray"
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to items.Length - 1 do
            if i > 0 then out.Add(44uy)
            writeExpr out items.[i] modName
        out.Add(93uy)
        closeTag out
    | ELitRecord props ->
        openTag out "LitRecord"
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to props.Length - 1 do
            if i > 0 then out.Add(44uy)
            openTag out "Prop"
            out.Add(44uy)
            appendEscaped out props.[i].Key
            out.Add(44uy)
            writeExpr out props.[i].Value modName
            closeTag out
        out.Add(93uy)
        closeTag out

and private writeBinding (out: ResizeArray<byte>) (b: Binding) (modName: string) : unit =
    openTag out "Binding"
    out.Add(44uy)
    writeAnn out b.Ann modName
    out.Add(44uy)
    appendEscaped out b.Name
    out.Add(44uy)
    writeExpr out b.Expr modName
    closeTag out

and private writeBind (out: ResizeArray<byte>) (bind: Bind) (modName: string) : unit =
    match bind with
    | NonRec b ->
        openTag out "NonRec"
        out.Add(44uy)
        writeBinding out b modName
        closeTag out
    | Rec group ->
        openTag out "Rec"
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to group.Length - 1 do
            if i > 0 then out.Add(44uy)
            writeBinding out group.[i] modName
        out.Add(93uy)
        closeTag out

and private writeExpr (out: ResizeArray<byte>) (expr: Expr) (modName: string) : unit =
    match expr with
    | ExprVar (ann, q) ->
        openTag out "ExprVar"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        writeQualified out q
        closeTag out
    | ExprLit (ann, lit) ->
        openTag out "ExprLit"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        writeExprLiteral out lit modName
        closeTag out
    | ExprConstructor (ann, typeName, ctorName, fields) ->
        openTag out "ExprConstructor"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        appendEscaped out typeName
        out.Add(44uy)
        appendEscaped out ctorName
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to fields.Length - 1 do
            if i > 0 then out.Add(44uy)
            appendEscaped out fields.[i]
        out.Add(93uy)
        closeTag out
    | ExprAccessor (ann, inner, key) ->
        openTag out "ExprAccessor"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        writeExpr out inner modName
        out.Add(44uy)
        appendEscaped out key
        closeTag out
    | ExprUpdate (ann, inner, props) ->
        openTag out "ExprUpdate"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        writeExpr out inner modName
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to props.Length - 1 do
            if i > 0 then out.Add(44uy)
            openTag out "Prop"
            out.Add(44uy)
            appendEscaped out props.[i].Key
            out.Add(44uy)
            writeExpr out props.[i].Value modName
            closeTag out
        out.Add(93uy)
        closeTag out
    | ExprAbs (ann, name, body) ->
        openTag out "ExprAbs"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        appendEscaped out name
        out.Add(44uy)
        writeExpr out body modName
        closeTag out
    | ExprApp (ann, fnExpr, argExpr) ->
        openTag out "ExprApp"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        writeExpr out fnExpr modName
        out.Add(44uy)
        writeExpr out argExpr modName
        closeTag out
    | ExprCase (ann, values, alts) ->
        openTag out "ExprCase"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to values.Length - 1 do
            if i > 0 then out.Add(44uy)
            writeExpr out values.[i] modName
        out.Add(93uy)
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to alts.Length - 1 do
            if i > 0 then out.Add(44uy)
            let alt = alts.[i]
            openTag out "CaseAlternative"
            out.Add(44uy)
            out.Add(91uy)
            for b = 0 to alt.Binders.Length - 1 do
                if b > 0 then out.Add(44uy)
                writeBinder out alt.Binders.[b] modName
            out.Add(93uy)
            out.Add(44uy)
            match alt.Result with
            | Unconditional body ->
                openTag out "Unconditional"
                out.Add(44uy)
                writeExpr out body modName
                closeTag out
            | Guarded guards ->
                openTag out "Guarded"
                out.Add(44uy)
                out.Add(91uy)
                for g = 0 to guards.Length - 1 do
                    if g > 0 then out.Add(44uy)
                    openTag out "Guard"
                    out.Add(44uy)
                    writeExpr out guards.[g].Condition modName
                    out.Add(44uy)
                    writeExpr out guards.[g].Value modName
                    closeTag out
                out.Add(93uy)
                closeTag out
            closeTag out
        out.Add(93uy)
        closeTag out
    | ExprLet (ann, binds, body) ->
        openTag out "ExprLet"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        out.Add(91uy)
        for i = 0 to binds.Length - 1 do
            if i > 0 then out.Add(44uy)
            writeBind out binds.[i] modName
        out.Add(93uy)
        out.Add(44uy)
        writeExpr out body modName
        closeTag out
    | ExprTypeApp (ann, inner, tArg) ->
        openTag out "ExprTypeApp"
        out.Add(44uy)
        writeAnn out ann modName
        out.Add(44uy)
        writeExpr out inner modName
        out.Add(44uy)
        writeExprType out tArg
        closeTag out

let fingerprintModule (m: CoreFnModule) : string =
    let out = ResizeArray<byte>(4096)
    openTag out "Module"
    out.Add(44uy)
    appendEscaped out m.Name
    out.Add(44uy)
    appendEscaped out m.Path
    out.Add(44uy)
    writeSourceSpan out m.Span
    out.Add(44uy)
    out.Add(91uy)
    for i = 0 to m.Imports.Length - 1 do
        if i > 0 then out.Add(44uy)
        openTag out "Import"
        out.Add(44uy)
        writeAnn out m.Imports.[i].Ann m.Name
        out.Add(44uy)
        appendEscaped out m.Imports.[i].Module
        closeTag out
    out.Add(93uy)
    out.Add(44uy)
    out.Add(91uy)
    for i = 0 to m.Exports.Length - 1 do
        if i > 0 then out.Add(44uy)
        appendEscaped out m.Exports.[i]
    out.Add(93uy)
    out.Add(44uy)
    out.Add(91uy)
    for i = 0 to m.ReExports.Length - 1 do
        if i > 0 then out.Add(44uy)
        openTag out "ReExport"
        out.Add(44uy)
        appendEscaped out m.ReExports.[i].Module
        out.Add(44uy)
        appendEscaped out m.ReExports.[i].Ident
        closeTag out
    out.Add(93uy)
    out.Add(44uy)
    out.Add(91uy)
    for i = 0 to m.DataDecls.Length - 1 do
        if i > 0 then out.Add(44uy)
        let d = m.DataDecls.[i]
        openTag out "DataDecl"
        out.Add(44uy)
        appendEscaped out d.Name
        out.Add(44uy)
        out.Add(91uy)
        for v = 0 to d.Vars.Length - 1 do
            if v > 0 then out.Add(44uy)
            appendEscaped out d.Vars.[v]
        out.Add(93uy)
        out.Add(44uy)
        out.Add(91uy)
        for c = 0 to d.Constructors.Length - 1 do
            if c > 0 then out.Add(44uy)
            let ctor = d.Constructors.[c]
            openTag out "DataConstructor"
            out.Add(44uy)
            appendEscaped out ctor.Name
            out.Add(44uy)
            out.Add(91uy)
            for f = 0 to ctor.Fields.Length - 1 do
                if f > 0 then out.Add(44uy)
                writeExprType out ctor.Fields.[f]
            out.Add(93uy)
            closeTag out
        out.Add(93uy)
        closeTag out
    out.Add(93uy)
    out.Add(44uy)
    out.Add(91uy)
    for i = 0 to m.ClassDecls.Length - 1 do
        if i > 0 then out.Add(44uy)
        let d = m.ClassDecls.[i]
        openTag out "ClassDecl"
        out.Add(44uy)
        appendEscaped out d.Name
        out.Add(44uy)
        out.Add(91uy)
        for v = 0 to d.Vars.Length - 1 do
            if v > 0 then out.Add(44uy)
            appendEscaped out d.Vars.[v]
        out.Add(93uy)
        out.Add(44uy)
        out.Add(91uy)
        for s = 0 to d.Superclasses.Length - 1 do
            if s > 0 then out.Add(44uy)
            writeConstraint out d.Superclasses.[s]
        out.Add(93uy)
        out.Add(44uy)
        out.Add(91uy)
        for k = 0 to d.Methods.Length - 1 do
            if k > 0 then out.Add(44uy)
            out.Add(91uy)
            appendEscaped out d.Methods.[k].Name
            out.Add(44uy)
            writeExprType out d.Methods.[k].Type
            out.Add(93uy)
        out.Add(93uy)
        closeTag out
    out.Add(93uy)
    out.Add(44uy)
    out.Add(91uy)
    for i = 0 to m.Decls.Length - 1 do
        if i > 0 then out.Add(44uy)
        writeBind out m.Decls.[i] m.Name
    out.Add(93uy)
    out.Add(44uy)
    out.Add(91uy)
    for i = 0 to m.Foreign.Length - 1 do
        if i > 0 then out.Add(44uy)
        out.Add(91uy)
        appendEscaped out m.Foreign.[i].Ident
        out.Add(44uy)
        writeOptType out m.Foreign.[i].Type
        out.Add(93uy)
    out.Add(93uy)
    out.Add(44uy)
    out.Add(91uy)
    for i = 0 to m.Comments.Length - 1 do
        if i > 0 then out.Add(44uy)
        match m.Comments.[i] with
        | LineComment s -> openTag out "LineComment"; out.Add(44uy); appendEscaped out s; closeTag out
        | BlockComment s -> openTag out "BlockComment"; out.Add(44uy); appendEscaped out s; closeTag out
    out.Add(93uy)
    closeTag out
    Encoding.UTF8.GetString(out.ToArray())
