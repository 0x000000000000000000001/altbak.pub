module Test.PolymorphismFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runPolymorphismFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 10000000
  pure ( runPolymorphismFFICheatcode dummy)

prepare :: Effect (Effect Int)
prepare = pure act
