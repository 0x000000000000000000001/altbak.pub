module Test.AstTreeFFI where

import Prelude
import Effect (Effect)
import Bench as Bench

foreign import runAstTreeFFI :: Int -> Int

act :: Effect Int
act = do
  dummy <- Bench.opaque 3
  pure ( runAstTreeFFI dummy)

prepare :: Effect (Effect Int)
prepare = pure act
