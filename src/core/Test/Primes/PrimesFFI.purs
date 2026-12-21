module Test.PrimesFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runPrimesFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 500
  pure ( runPrimesFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
