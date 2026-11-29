module Test.PureMutualRec1000 (prepare) where

import Prelude

import Bench as Bench
import Effect (Effect)

stepA :: Int -> Int -> Int
stepA 0 acc = acc
stepA n acc = stepB (n - 1) ((acc + n) `mod` 1000003)

stepB :: Int -> Int -> Int
stepB 0 acc = acc
stepB n acc = stepC (n - 1) ((acc + n * 2 + 1) `mod` 1000003)

stepC :: Int -> Int -> Int
stepC 0 acc = acc
stepC n acc = stepA (n - 1) ((acc + (n `mod` 17) + 3) `mod` 1000003)

runRounds :: Int -> Int -> Int -> Int
runRounds 0 _ total = total
runRounds r depth total = runRounds (r - 1) depth (total + stepA depth r)

prepare :: Effect (Effect Int)
prepare = do
  depth <- Bench.opaque 1000
  rounds <- Bench.opaque 10
  pure do
    d <- Bench.opaque depth
    r <- Bench.opaque rounds
    pure (runRounds r d 0)
