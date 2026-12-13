module Test.FoldStream2000 (prepare) where

import Prelude

import Bench as Bench
import Bench.FoldStream
  ( Fold
  , Stream
  , filterStream
  , foldStream
  , mapMaybeStream
  , mapStream
  , mkFold
  , rangeStream
  )
import Data.Maybe (Maybe(..))
import Effect (Effect)

-- Existential applicative Fold + CPS Stream fusion benchmark:
-- composes 4 independent existential Folds with <$> / <*> in a single pass
-- over a range -> map -> filter -> mapMaybe Church stream across 40 rounds.

sumFold :: Fold Int Int
sumFold = mkFold (\s a -> mod (s + a) 1000003) 0 identity

countFold :: Fold Int Int
countFold = mkFold (\c _ -> c + 1) 0 identity

weightedFold :: Fold Int Int
weightedFold =
  mkFold
    (\st a -> { idx: st.idx + 1, acc: mod (st.acc + a * (mod st.idx 17 + 1)) 1000003 })
    { idx: 0, acc: 0 }
    _.acc

minMaxSpanFold :: Fold Int Int
minMaxSpanFold =
  mkFold
    (\st a ->
      if st.empty then
        { empty: false, lo: a, hi: a }
      else
        { empty: false
        , lo: if a < st.lo then a else st.lo
        , hi: if a > st.hi then a else st.hi
        })
    { empty: true, lo: 0, hi: 0 }
    (\st -> st.hi - st.lo)

combinedFold :: Fold Int Int
combinedFold =
  (\s c w span -> mod (s + c * 17 + w * 3 + span) 1000003)
    <$> sumFold
    <*> countFold
    <*> weightedFold
    <*> minMaxSpanFold

mkStream :: Int -> Int -> Stream Int
mkStream len seed =
  rangeStream 0 len
    # mapStream (\k -> mod (k * 13 + seed + 7) 1009)
    # filterStream (\v -> mod v 3 /= 0)
    # mapMaybeStream (\v -> if mod v 7 == 0 then Nothing else Just (mod (v * 5 + 11) 10007))

loop :: Int -> Int -> Int -> Int -> Int
loop r rounds len acc
  | r >= rounds = acc
  | otherwise =
      let
        res = foldStream combinedFold (mkStream len acc)
        acc' = mod (acc + res) 1000003
      in
        loop (r + 1) rounds len acc'

prepare :: Effect (Effect Int)
prepare = do
  rounds0 <- Bench.opaque 40
  len0 <- Bench.opaque 2000
  pure do
    rounds <- Bench.opaque rounds0
    len <- Bench.opaque len0
    pure (loop 0 rounds len 0)
