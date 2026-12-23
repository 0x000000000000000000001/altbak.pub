module Test.RecordsFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runRecordsFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 10000
  pure ( runRecordsFFICheatcode dummy)

prepare :: Effect (Effect Int)
prepare = pure act
