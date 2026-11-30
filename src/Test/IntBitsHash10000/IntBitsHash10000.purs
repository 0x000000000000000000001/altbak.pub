module Test.IntBitsHash10000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int.Bits ((.&.), (.|.), shl, xor, zshr)
import Effect (Effect)

mix32 :: Int -> Int -> Int
mix32 h x =
  let h1 = (h `xor` x) * 16777619
      h2 = (h1 `shl` 13) .|. (h1 `zshr` 19)
      h3 = (h2 * 5 + 386429219) `xor` (h2 `zshr` 16)
  in h3

prepare :: Effect (Effect Int)
prepare = do
  let xs = Array.mapWithIndex (\i _ -> (i * (-1640531535)) `xor` (i * 31 + 17)) (Array.replicate 10000 0)
  xs0 <- Bench.opaque xs
  seed0 <- Bench.opaque (-2128831035)
  pure do
    arr <- Bench.opaque xs0
    seed <- Bench.opaque seed0
    let h = foldl mix32 seed arr
    pure (h .&. 2147483647)
