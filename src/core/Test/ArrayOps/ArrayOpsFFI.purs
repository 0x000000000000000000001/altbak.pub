module Test.ArrayOpsFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runArrayOpsFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 900
  pure ( runArrayOpsFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
