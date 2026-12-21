module Test.FibFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runFibFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 10
  pure ( runFibFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
