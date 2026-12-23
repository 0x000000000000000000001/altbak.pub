module Test.VariantDispatch2000 (prepare) where

import Prelude

import Bench as Bench
import Bench.Variant (case_, inj, match, on)
import Data.Array as Array
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Type.Proxy (Proxy(..))

-- Extensible open-sum Variant benchmark (inj / on / case_ / match):
-- exercises IsSymbol + Row.Cons + Row.Lacks + Record.get + Record.Builder
-- across two distinct open-handler interpreters and 6 heterogeneous payloads.

type EventHandlers res =
  ( add :: { amount :: Int, weight :: Int } -> res
  , mul :: { factor :: Int, offset :: Int } -> res
  , clamp :: { lo :: Int, hi :: Int } -> res
  , shift :: Int -> res
  , pair :: Tuple Int Int -> res
  , maybeBoost :: Maybe Int -> res
  )

newtype OpenEvent = OpenEvent (forall res. Record (EventHandlers res) -> res)

type State =
  { total :: Int
  , energy :: Int
  , count :: Int
  }

evAdd :: { amount :: Int, weight :: Int } -> OpenEvent
evAdd x = OpenEvent (inj (Proxy :: Proxy "add") x)

evMul :: { factor :: Int, offset :: Int } -> OpenEvent
evMul x = OpenEvent (inj (Proxy :: Proxy "mul") x)

evClamp :: { lo :: Int, hi :: Int } -> OpenEvent
evClamp x = OpenEvent (inj (Proxy :: Proxy "clamp") x)

evShift :: Int -> OpenEvent
evShift x = OpenEvent (inj (Proxy :: Proxy "shift") x)

evPair :: Tuple Int Int -> OpenEvent
evPair x = OpenEvent (inj (Proxy :: Proxy "pair") x)

evMaybeBoost :: Maybe Int -> OpenEvent
evMaybeBoost x = OpenEvent (inj (Proxy :: Proxy "maybeBoost") x)

applyEvent :: State -> OpenEvent -> State
applyEvent st (OpenEvent run) =
  match
    ( case_
        # on (Proxy :: Proxy "add") (\r -> st
            { total = mod (st.total + r.amount * r.weight) 1000003
            , count = st.count + 1
            })
        # on (Proxy :: Proxy "mul") (\r -> st
            { total = mod (st.total * r.factor + r.offset) 1000003
            , energy = mod (st.energy + r.offset) 1009
            })
        # on (Proxy :: Proxy "clamp") (\r ->
            let
              clamped =
                if st.total < r.lo then r.lo
                else if st.total > r.hi then r.hi
                else st.total
            in
              st { total = clamped, count = st.count + 1 })
        # on (Proxy :: Proxy "shift") (\k -> st
            { total = mod (st.total + k * 7 + st.energy) 1000003
            , energy = mod (st.energy + k) 1009
            })
        # on (Proxy :: Proxy "pair") (\(Tuple a b) -> st
            { total = mod (st.total + a * 3 + b * 5) 1000003
            , energy = mod (st.energy + a + b) 1009
            , count = st.count + 1
            })
        # on (Proxy :: Proxy "maybeBoost") (\m -> case m of
            Just b -> st { total = mod (st.total + b * 11) 1000003, energy = mod (st.energy + b) 1009 }
            Nothing -> st { count = st.count + 1 })
    )
    run

scoreEvent :: OpenEvent -> Int
scoreEvent (OpenEvent run) =
  match
    ( case_
        # on (Proxy :: Proxy "add") (\r -> mod (r.amount + r.weight * 3) 997)
        # on (Proxy :: Proxy "mul") (\r -> mod (r.factor * 13 + r.offset) 997)
        # on (Proxy :: Proxy "clamp") (\r -> mod (r.hi - r.lo + 7) 997)
        # on (Proxy :: Proxy "shift") (\k -> mod (k * 19 + 5) 997)
        # on (Proxy :: Proxy "pair") (\(Tuple a b) -> mod (a * 7 + b * 11) 997)
        # on (Proxy :: Proxy "maybeBoost") (\m -> case m of
            Just b -> mod (b * 23 + 1) 997
            Nothing -> 13)
    )
    run

mkStepEvent :: Int -> Int -> OpenEvent
mkStepEvent i seed = case mod i 6 of
  0 -> evAdd { amount: mod (i * 7 + seed) 97 + 1, weight: mod i 5 + 1 }
  1 -> evMul { factor: mod i 7 + 2, offset: mod (i * 3 + 11) 89 }
  2 -> evClamp { lo: 100, hi: 500000 }
  3 -> evShift (mod (i * 11 + 3) 43)
  4 -> evPair (Tuple (mod (i * 5 + 2) 61) (mod (seed + i) 59))
  _ -> evMaybeBoost (if mod i 12 == 5 then Nothing else Just (mod (i * 3 + 7) 37))

mkTable :: Array OpenEvent
mkTable =
  [ evAdd { amount: 17, weight: 3 }
  , evMul { factor: 3, offset: 19 }
  , evShift 11
  , evPair (Tuple 23 29)
  , evMaybeBoost (Just 13)
  , evClamp { lo: 50, hi: 400000 }
  , evMaybeBoost Nothing
  , evAdd { amount: 31, weight: 2 }
  ]

fallbackEvent :: OpenEvent
fallbackEvent = evShift 1

loop :: Int -> Int -> Array OpenEvent -> State -> Int -> Int
loop i n table st acc
  | i >= n = mod (acc + st.total + st.energy * 3 + st.count * 7) 1000003
  | otherwise =
      let
        ev1 = mkStepEvent i st.total
        ev2 = fromMaybe fallbackEvent (Array.index table (mod i 8))
        st1 = applyEvent st ev1
        st2 = applyEvent st1 ev2
        s1 = scoreEvent ev1
        s2 = scoreEvent ev2
        acc' = mod (acc + s1 + s2 * 3) 1000003
      in
        loop (i + 1) n table st2 acc'

prepare :: Effect (Effect Int)
prepare = do
  n0 <- Bench.opaque 2000
  tbl0 <- Bench.opaque mkTable
  st0 <- Bench.opaque { total: 42, energy: 7, count: 0 }
  pure do
    n <- Bench.opaque n0
    tbl <- Bench.opaque tbl0
    st <- Bench.opaque st0
    pure (loop 0 n tbl st 0)
