module Test.AstTreeFFICheatcode where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runAstTreeFFICheatcode :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 3
  pure ( runAstTreeFFICheatcode dummy)

prepare :: Effect (Effect Int)
prepare = pure act
