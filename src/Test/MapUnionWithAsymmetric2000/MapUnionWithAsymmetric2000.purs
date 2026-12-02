module Test.MapUnionWithAsymmetric2000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map as Map
import Effect (Effect)

mkKey :: Int -> String
mkKey n = "sym_" <> show (mod n 503)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 2000
  let
    deltas0 = map
      (\i ->
        Map.insert (mkKey (i * 7 + 1)) (mod i 13 + 1)
          (Map.singleton (mkKey (i * 11 + 3)) (mod i 17 + 1)))
      (Array.range 0 (count - 1))
  deltasFix <- Bench.opaque deltas0
  pure do
    deltas <- Bench.opaque deltasFix
    let merged = Array.foldl (\acc small -> Map.unionWith (+) acc small) Map.empty deltas
    let total = foldl (\acc v -> mod (acc + v) 1000000007) 0 merged
    pure (total + Map.size merged)
