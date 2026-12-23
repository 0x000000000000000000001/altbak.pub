module Test.MapCompositeKey1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.FoldableWithIndex (foldlWithIndex)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Tuple (Tuple(..))
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  let keys = Array.mapWithIndex (\i _ -> Tuple (mod (i * 19) 97) ("tag_" <> show (mod i 29))) (Array.replicate 1000 0)
  k0 <- Bench.opaque keys
  pure do
    ks <- Bench.opaque k0
    let m1 = foldl (\m k -> Map.alter (\cur -> Just (fromMaybe 0 cur + 1)) k m) Map.empty ks
    let m2 = foldl (\m k -> if mod (fromMaybe 0 (Map.lookup k m)) 3 == 0 then Map.delete k m else m) m1 (Array.take 200 ks)
    let hitSum = foldl (\acc k -> acc + fromMaybe 0 (Map.lookup k m2)) 0 ks
    let foldSum = foldlWithIndex (\(Tuple a _) acc v -> mod (acc + a * 7 + v) 1000003) 0 m2
    pure (mod (hitSum + foldSum) 1000003)
