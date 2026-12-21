module Test.ListOpsFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runListOpsFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 900
  pure ( runListOpsFFICheatcode dummy)

prepare :: Effect (Effect Int)
prepare = pure act
