module Test.StateMonadFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runStateMonadFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 60
  pure ( runStateMonadFFICheatcode dummy)

prepare :: Effect (Effect Int)
prepare = pure act
