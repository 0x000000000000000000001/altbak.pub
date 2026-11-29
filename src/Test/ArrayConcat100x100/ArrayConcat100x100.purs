module Test.ArrayConcat100x100 (prepare) where

import Prelude

import Bench as Bench
import Bench.ArrayFixtures (weightedChecksum)
import Data.Array as Array
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  outer <- Bench.opaque 100
  inner <- Bench.opaque 100
  let chunks = map (\i -> Array.range (i * inner + 1) ((i + 1) * inner)) (Array.range 0 (outer - 1))
  fixture <- Bench.opaque chunks
  pure do
    xs <- Bench.opaque fixture
    pure (weightedChecksum (Array.concat xs))
