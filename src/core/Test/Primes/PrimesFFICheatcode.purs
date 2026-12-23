module Test.PrimesFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runPrimesFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 500
  pure ( runPrimesFFICheatcode dummy)

prepare :: Effect (Effect Int)
prepare = pure act
