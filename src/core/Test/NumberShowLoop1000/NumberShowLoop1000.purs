module Test.NumberShowLoop1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Int as Int
import Data.String.CodeUnits as CU
import Effect (Effect)

mkNum :: Int -> Number
mkNum i = case i `mod` 4 of
  0 -> Int.toNumber (i `mod` 97) + 0.25
  1 -> negate (Int.toNumber ((i `mod` 53) + 1) + 0.5)
  2 -> Int.toNumber ((i `mod` 89) + 1)
  _ -> Int.toNumber (i `mod` 41) + 0.75

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 1000
  fixture <- Bench.opaque (map mkNum (Array.range 0 (count - 1)))
  pure do
    nums <- Bench.opaque fixture
    pure (Array.foldl (\acc x -> acc + CU.length (show x)) 0 nums)
