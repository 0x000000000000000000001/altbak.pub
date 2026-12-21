module Test.RBTreeFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runRBTreeFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 100000
  pure ( runRBTreeFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
