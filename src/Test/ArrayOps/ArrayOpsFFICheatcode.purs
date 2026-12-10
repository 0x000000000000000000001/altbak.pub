module Test.ArrayOpsFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runArrayOpsFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 900
  pure ( runArrayOpsFFICheatcode dummy)

prepare :: Effect (Effect Int)
prepare = pure act
