module Test.TCOFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runTCOFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 100000
  pure ( runTCOFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
