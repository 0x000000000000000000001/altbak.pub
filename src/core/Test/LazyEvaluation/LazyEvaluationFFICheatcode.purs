module Test.LazyEvaluationFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runLazyEvaluationFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 1000
  pure ( runLazyEvaluationFFICheatcode dummy)

prepare :: Effect (Effect Int)
prepare = pure act
