module Test.ArrayOps where

import Prelude
import Effect (Effect)
import Bench as Bench
import Data.Array as Array

range :: Int -> Int -> Array Int
range start end = Array.range start end

filterEvens :: Array Int -> Array Int
filterEvens arr = Array.filter (\x -> mod x 2 == 0) arr

sumEvens :: Int -> Int
sumEvens n = Array.foldl (+) 0 (filterEvens (range 1 n))

act :: Effect Int
act = do
  dummy <- Bench.opaque 900
  pure ( sumEvens dummy)

prepare :: Effect (Effect Int)
prepare = pure act
