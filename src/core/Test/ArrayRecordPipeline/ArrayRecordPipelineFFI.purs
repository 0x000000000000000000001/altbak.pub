module Test.ArrayRecordPipelineFFI (prepare) where

import Prelude

import Bench as Bench
import Effect (Effect)

foreign import makeAction :: Int -> Effect (Int -> Int)

-- Immutable fixtures are prepared once; the native action recomputes each call.
prepare :: Effect (Effect Int)
prepare = do
  rounds0 <- Bench.opaque 400
  seed0 <- Bench.opaque 7
  action <- makeAction seed0
  pure do
    rounds <- Bench.opaque rounds0
    pure (action rounds)
