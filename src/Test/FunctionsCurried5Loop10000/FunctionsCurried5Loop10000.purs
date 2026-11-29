module Test.FunctionsCurried5Loop10000 (prepare) where

import Prelude

import Bench as Bench
import Effect (Effect)

calc5 :: Int -> Int -> Int -> Int -> Int -> Int
calc5 a b c d e = (a * 3 + b * 2 + c - d + e) `mod` 1000003

loop :: (Int -> Int -> Int -> Int -> Int -> Int) -> Int -> Int -> Int -> Int
loop f i n acc
  | i >= n = acc
  | otherwise =
      let next = f acc (i + 1) (i `mod` 17) (i `mod` 7) (i `mod` 13 + 1)
      in loop f (i + 1) n next

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 10000
  fn0 <- Bench.opaque calc5
  pure do
    n <- Bench.opaque count
    f <- Bench.opaque fn0
    pure (loop f 0 n 1)
