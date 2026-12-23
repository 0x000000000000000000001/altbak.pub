module Test.AckermannFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runAckermannFFI :: Int -> Int

act :: Effect Int
act = do
  m <- Bench.opaque 3
  pure (runAckermannFFI m)

prepare :: Effect (Effect Int)
prepare = pure act
