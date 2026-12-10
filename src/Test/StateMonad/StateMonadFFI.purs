module Test.StateMonadFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runStateMonadFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 60
  pure ( runStateMonadFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
