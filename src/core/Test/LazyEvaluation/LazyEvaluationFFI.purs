module Test.LazyEvaluationFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runLazyEvaluationFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 1000
  pure ( runLazyEvaluationFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
