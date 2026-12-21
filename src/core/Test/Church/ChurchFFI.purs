module Test.ChurchFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runChurchFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 10
  pure ( runChurchFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
