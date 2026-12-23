module Test.RowToListFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runRowToListFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 0
  pure ( runRowToListFFICheatcode dummy)

prepare :: Effect (Effect Int)
prepare = pure act
