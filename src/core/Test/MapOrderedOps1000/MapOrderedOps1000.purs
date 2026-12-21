module Test.MapOrderedOps1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (fromMaybe)
import Data.Tuple (Tuple(..))
import Effect (Effect)

mkKey :: Int -> Int
mkKey i = (i * 7919 + 104729) `mod` 100003

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 1000
  let pairs0 = map (\i -> Tuple (mkKey i) (i + 1)) (Array.range 0 (count - 1))
  let queries0 = map (\i -> if i `mod` 2 == 0 then mkKey i else mkKey (i + count)) (Array.range 0 (count - 1))
  let deletes0 = map (\i -> mkKey (i * 4)) (Array.range 0 (count / 4 - 1))
  pairsFix <- Bench.opaque pairs0
  queriesFix <- Bench.opaque queries0
  deletesFix <- Bench.opaque deletes0
  pure do
    pairs <- Bench.opaque pairsFix
    queries <- Bench.opaque queriesFix
    deletes <- Bench.opaque deletesFix
    let m0 = Map.fromFoldable pairs
    let lookupSum = Array.foldl (\acc k -> acc + fromMaybe 0 (Map.lookup k m0)) 0 queries
    let m1 = Array.foldl (\m k -> Map.delete k m) m0 deletes
    let remSum = foldl (\acc v -> acc + v) 0 m1
    pure (lookupSum + remSum + Map.size m1)
