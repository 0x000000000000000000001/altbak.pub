module Test.FibFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runFibFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 10
  pure ( runFibFFICheatcode dummy)

prepare :: Effect (Effect Int)
prepare = pure act
