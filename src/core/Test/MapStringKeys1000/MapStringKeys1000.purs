module Test.MapStringKeys1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.FoldableWithIndex (foldlWithIndex)
import Data.Map as Map
import Data.Maybe (fromMaybe)
import Data.String.CodeUnits as CU
import Data.Tuple (Tuple(..))
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  let pairsA = Array.mapWithIndex (\i _ -> Tuple ("key_" <> show (mod (i * 37) 500)) (i + 1)) (Array.replicate 500 0)
  let pairsB = Array.mapWithIndex (\i _ -> Tuple ("key_" <> show (250 + mod (i * 41) 500)) (i * 2 + 3)) (Array.replicate 500 0)
  let queries = Array.mapWithIndex (\i _ -> "key_" <> show (mod (i * 53) 800)) (Array.replicate 1000 0)
  a0 <- Bench.opaque pairsA
  b0 <- Bench.opaque pairsB
  q0 <- Bench.opaque queries
  pure do
    pa <- Bench.opaque a0
    pb <- Bench.opaque b0
    qs <- Bench.opaque q0
    let ma = Map.fromFoldableWith (+) pa
    let mb = Map.fromFoldableWith (+) pb
    let merged = Map.unionWith (+) ma mb
    let filtered = Map.filterWithKey (\k v -> CU.length k >= 5 && mod v 2 == 1) merged
    let hitSum = foldl (\acc k -> acc + fromMaybe 0 (Map.lookup k filtered)) 0 qs
    let foldSum = foldlWithIndex (\k acc v -> mod (acc + CU.length k + v) 1000003) 0 filtered
    pure (mod (hitSum + foldSum) 1000003)
