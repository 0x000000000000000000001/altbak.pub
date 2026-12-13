module NativeAdv

// Idiomatic typed FP F# implementations of the 5 advanced abstraction benchmarks:
//   1. OpticsProfunctor2000  (profunctor lenses, prisms, affine traversals, traversals)
//   2. MtlTaglessAppM2000    (ReaderT / StateT / ExceptT monad transformer stack)
//   3. RowToListCodec2000    (composable generic record codecs: hash, eq, step)
//   4. VariantDispatch2000   (open-handler variant dispatch over 6 heterogeneous payloads)
//   5. FoldStream2000        (applicative Fold composition + CPS Stream fusion)

let private eucMod (a: int) (b: int) : int =
    let r = a % b
    if r < 0 then r + b else r

// ============================================================================
// 1. OpticsProfunctor2000
// ============================================================================

type Discount =
    | Flat of int
    | Percent of int
    | NoDiscount

type Price =
    { Base: int
      Tax: int
      Discount: Discount option }

type LineItem =
    { Sku: int
      Qty: int
      Price: Price }

type OrderMeta =
    { Region: int
      Priority: int }

type Order =
    { Id: int
      Meta: OrderMeta
      Primary: Result<LineItem, int>
      Items: LineItem array }

type Lens<'s, 'a> =
    { View: 's -> 'a
      Over: ('a -> 'a) -> 's -> 's }

type Affine<'s, 'a> =
    { Preview: 's -> 'a option
      OverAffine: ('a -> 'a) -> 's -> 's }

let private composeLens (outer: Lens<'s, 'a>) (inner: Lens<'a, 'b>) : Lens<'s, 'b> =
    { View = fun s -> inner.View (outer.View s)
      Over = fun f s -> outer.Over (inner.Over f) s }

let private lensToAffine (l: Lens<'s, 'a>) : Affine<'s, 'a> =
    { Preview = fun s -> Some (l.View s)
      OverAffine = l.Over }

let private composeAffine (outer: Affine<'s, 'a>) (inner: Affine<'a, 'b>) : Affine<'s, 'b> =
    { Preview = fun s -> outer.Preview s |> Option.bind inner.Preview
      OverAffine = fun f s -> outer.OverAffine (inner.OverAffine f) s }

let private setLens (l: Lens<'s, 'a>) (v: 'a) (s: 's) : 's =
    l.Over (fun _ -> v) s

let private lMeta: Lens<Order, OrderMeta> =
    { View = fun o -> o.Meta
      Over = fun f o -> { o with Meta = f o.Meta } }

let private lPriority: Lens<OrderMeta, int> =
    { View = fun m -> m.Priority
      Over = fun f m -> { m with Priority = f m.Priority } }

let private lRegion: Lens<OrderMeta, int> =
    { View = fun m -> m.Region
      Over = fun f m -> { m with Region = f m.Region } }

let private lPrimary: Lens<Order, Result<LineItem, int>> =
    { View = fun o -> o.Primary
      Over = fun f o -> { o with Primary = f o.Primary } }

let private lPrice: Lens<LineItem, Price> =
    { View = fun it -> it.Price
      Over = fun f it -> { it with Price = f it.Price } }

let private lBase: Lens<Price, int> =
    { View = fun p -> p.Base
      Over = fun f p -> { p with Base = f p.Base } }

let private lTax: Lens<Price, int> =
    { View = fun p -> p.Tax
      Over = fun f p -> { p with Tax = f p.Tax } }

let private lDiscount: Lens<Price, Discount option> =
    { View = fun p -> p.Discount
      Over = fun f p -> { p with Discount = f p.Discount } }

let private pRight: Affine<Result<'a, 'e>, 'a> =
    { Preview = fun r -> match r with Ok v -> Some v | Error _ -> None
      OverAffine = fun f r -> match r with Ok v -> Ok (f v) | Error e -> Error e }

let private pSome: Affine<'a option, 'a> =
    { Preview = id
      OverAffine = fun f o -> match o with Some v -> Some (f v) | None -> None }

let private pFlat: Affine<Discount, int> =
    { Preview = fun d -> match d with Flat v -> Some v | _ -> None
      OverAffine = fun f d -> match d with Flat v -> Flat (f v) | other -> other }

let private orderPriority = composeLens lMeta lPriority
let private orderRegion = composeLens lMeta lRegion

let private primaryBase =
    composeAffine
        (composeAffine (lensToAffine lPrimary) pRight)
        (lensToAffine (composeLens lPrice lBase))

let private primaryFlatDiscount =
    composeAffine
        (composeAffine
            (composeAffine (lensToAffine lPrimary) pRight)
            (lensToAffine (composeLens lPrice lDiscount)))
        (composeAffine pSome pFlat)

let private traverseArrayMaybe (f: 'a -> 'b option) (xs: 'a array) : 'b array option =
    let n = xs.Length
    let rec go i (acc: 'b list) =
        if i >= n then Some (acc |> List.rev |> Array.ofList)
        else
            match f xs.[i] with
            | None -> None
            | Some y -> go (i + 1) (y :: acc)
    go 0 []

let private overAllItemBases (f: int -> int) (order: Order) : Order =
    let lens = composeLens lPrice lBase
    { order with Items = Array.map (lens.Over f) order.Items }

let private traverseAllItemTaxes (f: int -> int option) (order: Order) : Order option =
    traverseArrayMaybe (fun it ->
        match f it.Price.Tax with
        | None -> None
        | Some t' -> Some { it with Price = { it.Price with Tax = t' } }) order.Items
    |> Option.map (fun items' -> { order with Items = items' })

let private mkInitialOrder (count: int) : Order =
    let mkItem i =
        { Sku = 100 + i
          Qty = eucMod i 5 + 1
          Price =
            { Base = 50 + i * 17
              Tax = eucMod (i * 7 + 3) 41
              Discount =
                if eucMod i 3 = 0 then Some (Flat (10 + i))
                elif eucMod i 3 = 1 then Some (Percent (5 + i))
                else None } }
    { Id = 42
      Meta = { Region = 7; Priority = 3 }
      Primary = Ok (mkItem 0)
      Items = Array.init count (fun i -> mkItem (i + 1)) }

let prepareOpticsProfunctor2000 (_n: int) : int -> int =
    let initOrd = mkInitialOrder 6
    fun limit ->
        let rec go i order acc =
            if i >= limit then acc
            else
                let o1 = orderPriority.Over (fun p -> eucMod (p + i * 3 + 1) 1009) order
                let o2 = setLens orderRegion (eucMod (orderPriority.View o1 + i) 97) o1
                let o3 = primaryBase.OverAffine (fun b -> eucMod (b + orderRegion.View o2 + 7) 1000003) o2
                let o4 = primaryFlatDiscount.OverAffine (fun d -> eucMod (d + 5) 251) o3
                let flatVal =
                    match primaryFlatDiscount.Preview o4 with
                    | Some v -> v
                    | None -> 0
                let o5 = overAllItemBases (fun b -> eucMod (b + flatVal + 1) 1000003) o4
                let o6 =
                    match traverseAllItemTaxes (fun t ->
                        if eucMod i 16 = 15 && eucMod t 5 = 0 then None
                        else Some (eucMod (t + 1) 503)) o5 with
                    | Some updated -> updated
                    | None -> o5
                let baseSum = Array.fold (fun s it -> s + it.Price.Base) 0 o6.Items
                let qtySum = Array.fold (fun s it -> s + it.Qty) 0 o6.Items
                let pBase =
                    match primaryBase.Preview o6 with
                    | Some v -> v
                    | None -> 0
                let prio = orderPriority.View o6
                let acc' = eucMod (acc + baseSum + qtySum * 3 + pBase + prio + flatVal) 1000003
                go (i + 1) o6 acc'
        go 0 initOrd 0

// ============================================================================
// 2. MtlTaglessAppM2000
// ============================================================================

type MtlConfig =
    { Mul: int
      Bias: int
      Limit: int }

type AccountState =
    { Balance: int
      FeeAcc: int
      TxCount: int
      Streak: int }

type AppUnit = | AppUnit

type AppM<'a> = AppM of (MtlConfig -> AccountState -> Result<'a * AccountState, int>)

let private runAppM (cfg: MtlConfig) (st: AccountState) (AppM f) = f cfg st

let private appPure (x: 'a) : AppM<'a> =
    AppM (fun _ st -> Ok (x, st))

let private appBind (AppM m: AppM<'a>) (k: 'a -> AppM<'b>) : AppM<'b> =
    AppM (fun cfg st ->
        match m cfg st with
        | Error e -> Error e
        | Ok (a, st') -> runAppM cfg st' (k a))

let private getConfig: AppM<MtlConfig> = AppM (fun cfg st -> Ok (cfg, st))
let private getState: AppM<AccountState> = AppM (fun _ st -> Ok (st, st))
let private putState (s: AccountState) : AppM<AppUnit> = AppM (fun _ _ -> Ok (AppUnit, s))
let private modifyState (f: AccountState -> AccountState) : AppM<AppUnit> = AppM (fun _ st -> Ok (AppUnit, f st))
let private failWith (e: int) : AppM<'a> = AppM (fun _ _ -> Error e)

let private catchFail (AppM act: AppM<'a>) (handler: int -> AppM<'a>) : AppM<'a> =
    AppM (fun cfg st ->
        match act cfg st with
        | Ok res -> Ok res
        | Error err -> runAppM cfg st (handler err))

let private applyBonus (delta: int) : AppM<AppUnit> =
    appBind getConfig (fun cfg ->
        appBind getState (fun st ->
            let bonus = eucMod (st.Streak * cfg.Mul + delta + cfg.Bias) 97
            putState
                { st with
                    Balance = eucMod (st.Balance + bonus) 1000003
                    Streak = st.Streak + 1 }))

let private stepTx (i: int) : AppM<AppUnit> =
    appBind getConfig (fun cfg ->
        appBind getState (fun st ->
            let amount = eucMod (i * cfg.Mul + cfg.Bias + st.TxCount * 7) 1009
            let fee = eucMod (amount + st.Streak * 3) 41
            appBind
                (modifyState (fun s ->
                    { s with
                        Balance = eucMod (s.Balance + amount) 1000003
                        FeeAcc = eucMod (s.FeeAcc + fee) 1000003
                        TxCount = s.TxCount + 1 }))
                (fun (_: AppUnit) ->
                    if amount > cfg.Limit && eucMod i 5 = 0 then
                        failWith (eucMod (amount - cfg.Limit) 251)
                    elif eucMod i 3 = 0 then
                        applyBonus fee
                    else
                        appPure AppUnit)))

let prepareMtlTaglessAppM2000 (_n: int) : int -> int =
    let cfg0 = { Mul = 17; Bias = 31; Limit = 650 }
    let st0 = { Balance = 100; FeeAcc = 0; TxCount = 0; Streak = 1 }
    fun limit ->
        let rec runLedger i st =
            if i >= limit then
                eucMod (st.Balance + st.FeeAcc * 3 + st.TxCount * 7 + st.Streak * 13) 1000003
            else
                let step =
                    catchFail (stepTx i) (fun code ->
                        modifyState (fun s ->
                            { s with
                                FeeAcc = eucMod (s.FeeAcc + code + 1) 1000003
                                Streak = 0 }))
                match runAppM cfg0 st step with
                | Ok (AppUnit, st') -> runLedger (i + 1) st'
                | Error err -> err
        runLedger 0 st0

// ============================================================================
// 3. RowToListCodec2000
// ============================================================================

type CodecFlags =
    { Active: bool
      Priority: int
      Bonus: int option }

type CodecMetrics =
    { Score: int
      Delta: int
      Cap: int }

type CodecPayload =
    { Id: int
      Flags: CodecFlags
      Metrics: CodecMetrics
      Tag: int }

type FieldCodec<'a> =
    { Hash: 'a -> int
      Eq: 'a -> 'a -> bool
      Step: int -> 'a -> 'a }

let private intCodec: FieldCodec<int> =
    { Hash = fun x -> eucMod (x * 31 + 17) 1000003
      Eq = fun a b -> a = b
      Step = fun d x -> eucMod (x + d + 3) 1000003 }

let private boolCodec: FieldCodec<bool> =
    { Hash = fun b -> if b then 1231 else 1237
      Eq = fun a b -> a = b
      Step = fun d b -> if eucMod d 2 = 1 then not b else b }

let private maybeIntCodec: FieldCodec<int option> =
    { Hash = fun m ->
        match m with
        | None -> 7
        | Some x -> eucMod (intCodec.Hash x * 3 + 11) 1000003
      Eq = fun a b -> a = b
      Step = fun d m ->
        match m with
        | None -> Some (eucMod d 97)
        | Some v ->
            if eucMod (v + d) 7 = 0 then None
            else Some (eucMod (v + d + 5) 251) }

let private hashLabeled (label: string) (hVal: int) (hTail: int) : int =
    let hHead = eucMod (label.Length * 131 + hVal) 1000003
    eucMod (hTail * 37 + hHead) 1000003

let private flagsCodec: FieldCodec<CodecFlags> =
    // RowToList alphabetical order: active, bonus, priority
    { Hash = fun f ->
        let hTail0 = 17
        let hTail1 = hashLabeled "priority" (intCodec.Hash f.Priority) hTail0
        let hTail2 = hashLabeled "bonus" (maybeIntCodec.Hash f.Bonus) hTail1
        hashLabeled "active" (boolCodec.Hash f.Active) hTail2
      Eq = fun a b ->
        boolCodec.Eq a.Active b.Active
        && maybeIntCodec.Eq a.Bonus b.Bonus
        && intCodec.Eq a.Priority b.Priority
      Step = fun d f ->
        { Active = boolCodec.Step d f.Active
          Priority = intCodec.Step d f.Priority
          Bonus = maybeIntCodec.Step d f.Bonus } }

let private metricsCodec: FieldCodec<CodecMetrics> =
    // RowToList alphabetical order: cap, delta, score
    { Hash = fun m ->
        let hTail0 = 17
        let hTail1 = hashLabeled "score" (intCodec.Hash m.Score) hTail0
        let hTail2 = hashLabeled "delta" (intCodec.Hash m.Delta) hTail1
        hashLabeled "cap" (intCodec.Hash m.Cap) hTail2
      Eq = fun a b ->
        intCodec.Eq a.Cap b.Cap
        && intCodec.Eq a.Delta b.Delta
        && intCodec.Eq a.Score b.Score
      Step = fun d m ->
        { Score = intCodec.Step d m.Score
          Delta = intCodec.Step d m.Delta
          Cap = intCodec.Step d m.Cap } }

let private payloadCodec: FieldCodec<CodecPayload> =
    // RowToList alphabetical order: flags, id, metrics, tag
    { Hash = fun p ->
        let hTail0 = 17
        let hTail1 = hashLabeled "tag" (intCodec.Hash p.Tag) hTail0
        let hTail2 = hashLabeled "metrics" (metricsCodec.Hash p.Metrics) hTail1
        let hTail3 = hashLabeled "id" (intCodec.Hash p.Id) hTail2
        hashLabeled "flags" (flagsCodec.Hash p.Flags) hTail3
      Eq = fun a b ->
        flagsCodec.Eq a.Flags b.Flags
        && intCodec.Eq a.Id b.Id
        && metricsCodec.Eq a.Metrics b.Metrics
        && intCodec.Eq a.Tag b.Tag
      Step = fun d p ->
        { Id = intCodec.Step d p.Id
          Flags = flagsCodec.Step d p.Flags
          Metrics = metricsCodec.Step d p.Metrics
          Tag = intCodec.Step d p.Tag } }

let prepareRowToListCodec2000 (_n: int) : int -> int =
    let p0 =
        { Id = 11
          Flags = { Active = true; Priority = 5; Bonus = Some 19 }
          Metrics = { Score = 42; Delta = 9; Cap = 500 }
          Tag = 3 }
    fun limit ->
        let rec go i cur acc =
            if i >= limit then acc
            else
                let d = eucMod (i * 5 + 1) 53
                let next = payloadCodec.Step d cur
                let same = if payloadCodec.Eq cur next then 1 else 0
                let h = payloadCodec.Hash next
                let acc' = eucMod (acc + h + same) 1000003
                go (i + 1) next acc'
        go 0 p0 0

// ============================================================================
// 4. VariantDispatch2000
// ============================================================================

type AddPayload = { Amount: int; Weight: int }
type MulPayload = { Factor: int; Offset: int }
type ClampPayload = { Lo: int; Hi: int }

type OpenEvent =
    | EvAdd of AddPayload
    | EvMul of MulPayload
    | EvClamp of ClampPayload
    | EvShift of int
    | EvPair of int * int
    | EvMaybeBoost of int option

type EventHandlers<'r> =
    { OnAdd: AddPayload -> 'r
      OnMul: MulPayload -> 'r
      OnClamp: ClampPayload -> 'r
      OnShift: int -> 'r
      OnPair: int * int -> 'r
      OnMaybeBoost: int option -> 'r }

type VariantState =
    { Total: int
      Energy: int
      Count: int }

let private matchEvent (h: EventHandlers<'r>) (ev: OpenEvent) : 'r =
    match ev with
    | EvAdd r -> h.OnAdd r
    | EvMul r -> h.OnMul r
    | EvClamp r -> h.OnClamp r
    | EvShift k -> h.OnShift k
    | EvPair (a, b) -> h.OnPair (a, b)
    | EvMaybeBoost m -> h.OnMaybeBoost m

let private applyEvent (st: VariantState) (ev: OpenEvent) : VariantState =
    matchEvent
        { OnAdd = fun r ->
            { st with
                Total = eucMod (st.Total + r.Amount * r.Weight) 1000003
                Count = st.Count + 1 }
          OnMul = fun r ->
            { st with
                Total = eucMod (st.Total * r.Factor + r.Offset) 1000003
                Energy = eucMod (st.Energy + r.Offset) 1009 }
          OnClamp = fun r ->
            let clamped =
                if st.Total < r.Lo then r.Lo
                elif st.Total > r.Hi then r.Hi
                else st.Total
            { st with Total = clamped; Count = st.Count + 1 }
          OnShift = fun k ->
            { st with
                Total = eucMod (st.Total + k * 7 + st.Energy) 1000003
                Energy = eucMod (st.Energy + k) 1009 }
          OnPair = fun (a, b) ->
            { st with
                Total = eucMod (st.Total + a * 3 + b * 5) 1000003
                Energy = eucMod (st.Energy + a + b) 1009
                Count = st.Count + 1 }
          OnMaybeBoost = fun m ->
            match m with
            | Some b ->
                { st with
                    Total = eucMod (st.Total + b * 11) 1000003
                    Energy = eucMod (st.Energy + b) 1009 }
            | None -> { st with Count = st.Count + 1 } }
        ev

let private scoreHandlers: EventHandlers<int> =
    { OnAdd = fun r -> eucMod (r.Amount + r.Weight * 3) 997
      OnMul = fun r -> eucMod (r.Factor * 13 + r.Offset) 997
      OnClamp = fun r -> eucMod (r.Hi - r.Lo + 7) 997
      OnShift = fun k -> eucMod (k * 19 + 5) 997
      OnPair = fun (a, b) -> eucMod (a * 7 + b * 11) 997
      OnMaybeBoost = fun m ->
        match m with
        | Some b -> eucMod (b * 23 + 1) 997
        | None -> 13 }

let private mkStepEvent (i: int) (seed: int) : OpenEvent =
    match eucMod i 6 with
    | 0 -> EvAdd { Amount = eucMod (i * 7 + seed) 97 + 1; Weight = eucMod i 5 + 1 }
    | 1 -> EvMul { Factor = eucMod i 7 + 2; Offset = eucMod (i * 3 + 11) 89 }
    | 2 -> EvClamp { Lo = 100; Hi = 500000 }
    | 3 -> EvShift (eucMod (i * 11 + 3) 43)
    | 4 -> EvPair (eucMod (i * 5 + 2) 61, eucMod (seed + i) 59)
    | _ -> EvMaybeBoost (if eucMod i 12 = 5 then None else Some (eucMod (i * 3 + 7) 37))

let prepareVariantDispatch2000 (_n: int) : int -> int =
    let table =
        [| EvAdd { Amount = 17; Weight = 3 }
           EvMul { Factor = 3; Offset = 19 }
           EvShift 11
           EvPair (23, 29)
           EvMaybeBoost (Some 13)
           EvClamp { Lo = 50; Hi = 400000 }
           EvMaybeBoost None
           EvAdd { Amount = 31; Weight = 2 } |]
    let st0 = { Total = 42; Energy = 7; Count = 0 }
    fun limit ->
        let rec go i st acc =
            if i >= limit then
                eucMod (acc + st.Total + st.Energy * 3 + st.Count * 7) 1000003
            else
                let ev1 = mkStepEvent i st.Total
                let ev2 = table.[eucMod i 8]
                let st1 = applyEvent st ev1
                let st2 = applyEvent st1 ev2
                let s1 = matchEvent scoreHandlers ev1
                let s2 = matchEvent scoreHandlers ev2
                let acc' = eucMod (acc + s1 + s2 * 3) 1000003
                go (i + 1) st2 acc'
        go 0 st0 0

// ============================================================================
// 5. FoldStream2000
// ============================================================================

type Fold<'s, 'a, 'b> =
    { Step: 's -> 'a -> 's
      Initial: 's
      Extract: 's -> 'b }

let private mapFold (f: 'b -> 'c) (fld: Fold<'s, 'a, 'b>) : Fold<'s, 'a, 'c> =
    { Step = fld.Step
      Initial = fld.Initial
      Extract = fun s -> f (fld.Extract s) }

let private applyFold (ff: Fold<'sf, 'a, 'b -> 'c>) (fx: Fold<'sx, 'a, 'b>) : Fold<'sf * 'sx, 'a, 'c> =
    { Step = fun (sf, sx) a -> (ff.Step sf a, fx.Step sx a)
      Initial = (ff.Initial, fx.Initial)
      Extract = fun (sf, sx) -> (ff.Extract sf) (fx.Extract sx) }

type WeightedState = { Idx: int; Acc: int }
type MinMaxState = { Empty: bool; Lo: int; Hi: int }

type Stream<'a, 's> = ('s -> 'a -> 's) -> 's -> 's

let private rangeStream (startIdx: int) (endIdx: int) : Stream<int, 's> =
    fun step init ->
        let rec go i acc =
            if i >= endIdx then acc
            else go (i + 1) (step acc i)
        go startIdx init

let private mapStream (f: 'a -> 'b) (run: Stream<'a, 's>) : Stream<'b, 's> =
    fun step init -> run (fun acc a -> step acc (f a)) init

let private filterStream (pred: 'a -> bool) (run: Stream<'a, 's>) : Stream<'a, 's> =
    fun step init -> run (fun acc a -> if pred a then step acc a else acc) init

let private mapMaybeStream (f: 'a -> 'b option) (run: Stream<'a, 's>) : Stream<'b, 's> =
    fun step init ->
        run (fun acc a ->
            match f a with
            | Some b -> step acc b
            | None -> acc) init

let private foldStream (fld: Fold<'s, 'a, 'b>) (run: Stream<'a, 's>) : 'b =
    fld.Extract (run fld.Step fld.Initial)

let prepareFoldStream2000 (_n: int) : int -> int =
    let sumFold: Fold<int, int, int> =
        { Step = fun s a -> eucMod (s + a) 1000003
          Initial = 0
          Extract = id }
    let countFold: Fold<int, int, int> =
        { Step = fun c _ -> c + 1
          Initial = 0
          Extract = id }
    let weightedFold: Fold<WeightedState, int, int> =
        { Step = fun st a ->
            { Idx = st.Idx + 1
              Acc = eucMod (st.Acc + a * (eucMod st.Idx 17 + 1)) 1000003 }
          Initial = { Idx = 0; Acc = 0 }
          Extract = fun st -> st.Acc }
    let minMaxSpanFold: Fold<MinMaxState, int, int> =
        { Step = fun st a ->
            if st.Empty then { Empty = false; Lo = a; Hi = a }
            else
                { Empty = false
                  Lo = if a < st.Lo then a else st.Lo
                  Hi = if a > st.Hi then a else st.Hi }
          Initial = { Empty = true; Lo = 0; Hi = 0 }
          Extract = fun st -> st.Hi - st.Lo }
    let combinedFold =
        sumFold
        |> mapFold (fun s c w span -> eucMod (s + c * 17 + w * 3 + span) 1000003)
        |> fun f -> applyFold f countFold
        |> fun f -> applyFold f weightedFold
        |> fun f -> applyFold f minMaxSpanFold
    let rounds = 40
    fun len ->
        let rec go r acc =
            if r >= rounds then acc
            else
                let stream =
                    rangeStream 0 len
                    |> mapStream (fun k -> eucMod (k * 13 + acc + 7) 1009)
                    |> filterStream (fun v -> eucMod v 3 <> 0)
                    |> mapMaybeStream (fun v ->
                        if eucMod v 7 = 0 then None
                        else Some (eucMod (v * 5 + 11) 10007))
                let res = foldStream combinedFold stream
                go (r + 1) (eucMod (acc + res) 1000003)
        go 0 0
