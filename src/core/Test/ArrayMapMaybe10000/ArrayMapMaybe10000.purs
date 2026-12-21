module Test.ArrayMapMaybe10000 (prepare) where

import Prelude

import Bench as Bench
import Bench.ArrayFixtures (prepareRange, weightedChecksum)
import Data.Array as Array
import Data.Maybe (Maybe(..))
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  input <- prepareRange 10000
  pure do
    values <- Bench.opaque input
    let mapped = Array.mapMaybe (\x -> if x `mod` 3 == 0 then Nothing else Just (x * 2 + 1)) values
    pure (weightedChecksum mapped)
