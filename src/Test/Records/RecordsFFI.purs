module Test.RecordsFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runRecordsFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 10000
  pure ( runRecordsFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
