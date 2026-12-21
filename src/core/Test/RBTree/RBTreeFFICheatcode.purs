module Test.RBTreeFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runRBTreeFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 100000
  pure ( runRBTreeFFICheatcode dummy)

prepare :: Effect (Effect Int)
prepare = pure act
