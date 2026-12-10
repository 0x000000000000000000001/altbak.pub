module Test.ChurchFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runChurchFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 10
  pure ( runChurchFFICheatcode dummy)

prepare :: Effect (Effect Int)
prepare = pure act
