module Test.RowToListFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runRowToListFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 0
  pure ( runRowToListFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
