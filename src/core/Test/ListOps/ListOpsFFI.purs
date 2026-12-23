module Test.ListOpsFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runListOpsFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 900
  pure ( runListOpsFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
