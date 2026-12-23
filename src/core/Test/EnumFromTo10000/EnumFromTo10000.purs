module Test.EnumFromTo10000 (prepare) where

import Prelude

import Bench as Bench
import Bench.ArrayFixtures (weightedChecksum)
import Data.Enum as Enum
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 10000
  pure do
    n <- Bench.opaque count
    let arr :: Array Int
        arr = Enum.enumFromTo 1 n
    pure (weightedChecksum arr)
