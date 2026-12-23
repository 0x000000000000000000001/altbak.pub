module Test.AckermannFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runAckermannFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  m <- Bench.opaque 3
  pure (runAckermannFFICheatcode m)

prepare :: Effect (Effect Int)
prepare = pure act
