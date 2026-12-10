module Test.Fib where

import Prelude
import Effect (Effect)
import Bench as Bench

fib :: Int -> Int
fib 0 = 0
fib 1 = 1
fib n = fib (n - 1) + fib (n - 2)

act :: Effect Int
act = do
  dummy <- Bench.opaque 10
  pure ( fib dummy)

prepare :: Effect (Effect Int)
prepare = pure act
