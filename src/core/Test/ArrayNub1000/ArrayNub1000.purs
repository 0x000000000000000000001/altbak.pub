module Test.ArrayNub1000 (prepare) where

import Prelude

import Bench as Bench
import Bench.ArrayFixtures (weightedChecksum)
import Data.Array as Array
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 1000
  let xs0 = map (\i -> (i * 37 + 13) `mod` 251) (Array.range 0 (count - 1))
  fixture <- Bench.opaque xs0
  pure do
    xs <- Bench.opaque fixture
    pure (weightedChecksum (Array.nub xs))
