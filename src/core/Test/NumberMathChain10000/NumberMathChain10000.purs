module Test.NumberMathChain10000 (prepare) where

import Prelude

import Bench as Bench
import Data.Int as Int
import Data.Number as Number
import Effect (Effect)

loop :: Int -> Int -> Number -> Number
loop i n acc
  | i >= n = acc
  | otherwise =
      let x = Int.toNumber i * 0.001 + 1.0
          v = Number.sqrt (Number.abs (Number.sin x) + Number.abs (Number.cos x) + 1.0)
      in loop (i + 1) n (acc + v)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 10000
  pure do
    n <- Bench.opaque count
    pure (Int.floor (loop 0 n 0.0 * 100.0))
