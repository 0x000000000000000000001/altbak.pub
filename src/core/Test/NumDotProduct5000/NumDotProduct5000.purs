module Test.NumDotProduct5000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Int as Int
import Data.Maybe (fromMaybe)
import Data.Number as Number
import Effect (Effect)

dotAndNorm :: Array Number -> Array Number -> Number
dotAndNorm xs ys = go 0 (Array.length xs) 0.0 0.0 0.0
  where
  go i n dot sx sy
    | i >= n = dot / (Number.sqrt sx * Number.sqrt sy + 1.0) + dot * 0.001
    | otherwise =
        let
          a = fromMaybe 0.0 (Array.index xs i)
          b = fromMaybe 0.0 (Array.index ys i)
        in
          go (i + 1) n (dot + a * b) (sx + a * a) (sy + b * b)

taxedSum :: Number -> Array Number -> Number
taxedSum rate xs = go 0 (Array.length xs) 0.0
  where
  go i n acc
    | i >= n = acc
    | otherwise =
        let a = fromMaybe 0.0 (Array.index xs i)
        in go (i + 1) n (acc + a * rate + 0.25)

prepare :: Effect (Effect Int)
prepare = do
  let n = 5000
  let xs = map (\i -> Int.toNumber (mod (i * 17 + 3) 97) * 0.125 + 0.5) (Array.range 0 (n - 1))
  let ys = map (\i -> Int.toNumber (mod (i * 31 + 7) 89) * 0.125 + 0.25) (Array.range 0 (n - 1))
  xs0 <- Bench.opaque xs
  ys0 <- Bench.opaque ys
  pure do
    a <- Bench.opaque xs0
    b <- Bench.opaque ys0
    let r1 = dotAndNorm a b
    let r2 = dotAndNorm b a
    let r3 = taxedSum 1.07 a + taxedSum 1.13 b
    pure (mod (Int.floor ((r1 + r2 + r3 * 0.01) * 100.0)) 1000003)
