module Test.PolymorphismFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runPolymorphismFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 10000000
  pure ( runPolymorphismFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
