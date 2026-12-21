module Test.ClosuresComposeChain5000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int.Bits ((.&.), xor)
import Effect (Effect)

type Stage = { a :: Int, b :: Int, c :: Int }

makeStage :: Stage -> (Int -> Int)
makeStage cfg = \x -> ((x * cfg.a + cfg.b) `xor` cfg.c) .&. 1048575

runTen :: Int -> (Int -> Int) -> Int -> Int
runTen 0 _ acc = acc
runTen k f acc = runTen (k - 1) f (mod (acc + f (acc + k)) 1000003)

prepare :: Effect (Effect Int)
prepare = do
  let stages = Array.mapWithIndex
        (\i _ -> { a: mod (i * 7 + 3) 19 + 1, b: mod (i * 13 + 5) 97, c: mod (i * 29 + 11) 251 })
        (Array.replicate 500 0)
  s0 <- Bench.opaque stages
  pure do
    ss <- Bench.opaque s0
    let pipeline = foldl (\acc cfg -> acc >>> makeStage cfg) identity ss
    pure (runTen 10 pipeline 7)
