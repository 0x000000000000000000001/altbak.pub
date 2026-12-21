-- | Bend 2 benchmark 02: `editdist` (Levenshtein DP over 2^DEPTH pairs of 256 symbols).
-- | small: depth=2  -> 2065873279
-- | big:   depth=15 -> 2229810577 (32,768 pairs)
module Scaling.Bend2.EditDist (runEditDist, main) where

import Prelude

import Control.Monad.ST as ST
import Control.Monad.ST.Ref as STRef
import Data.Array as Array
import Data.Array.ST as STArray
import Data.Int.Bits (and, shl, xor)
import Data.Maybe (fromMaybe)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imulHash, imulSalt, wordPrng)

seqLen :: Int
seqLen = 256

min2 :: Int -> Int -> Int
min2 a b = if a < b then a else b

pairRun :: Int -> Int
pairRun p = ST.run do
  let s0 = imulHash (p + 1)
  a <- STArray.thaw (Array.replicate seqLen 0)
  b <- STArray.thaw (Array.replicate seqLen 0)
  saRef <- STRef.new s0
  ST.for 0 seqLen \k -> do
    s <- STRef.read saRef
    let s' = wordPrng s
    void (STRef.write s' saRef)
    void (STArray.poke k (and s' 3) a)
  sbRef <- STRef.new (imulSalt s0)
  ST.for 0 seqLen \k -> do
    s <- STRef.read sbRef
    let s' = wordPrng s
    void (STRef.write s' sbRef)
    void (STArray.poke k (and s' 3) b)
  row0 <- STArray.thaw (Array.replicate (seqLen + 1) 0)
  row1 <- STArray.thaw (Array.replicate (seqLen + 1) 0)
  ST.for 0 (seqLen + 1) \k ->
    void (STArray.poke k k row0)
  let
    stepRow i prev cur = do
      ai <- fromMaybe 0 <$> STArray.peek i a
      void (STArray.poke 0 (i + 1) cur)
      ST.for 0 seqLen \j -> do
        bj <- fromMaybe 0 <$> STArray.peek j b
        let cost = if ai /= bj then 1 else 0
        p1 <- fromMaybe 0 <$> STArray.peek (j + 1) prev
        c0 <- fromMaybe 0 <$> STArray.peek j cur
        p0 <- fromMaybe 0 <$> STArray.peek j prev
        let best = min2 (min2 (p1 + 1) (c0 + 1)) (p0 + cost)
        void (STArray.poke (j + 1) best cur)
  -- seqLen = 256 is even, so after 128 pairs of rows the final row is always in row0.
  ST.for 0 128 \half -> do
    let i = half * 2
    stepRow i row0 row1
    stepRow (i + 1) row1 row0
  dist <- fromMaybe 0 <$> STArray.peek seqLen row0
  pure (xor (imulHash dist) (p + 1))

runEditDist :: Int -> Int
runEditDist depth =
  Array.foldl (+) 0 (map pairRun (Array.range 0 (shl 1 depth - 1)))

main :: Effect Unit
main = do
  benchCase "editdist/small" 50 (\_ -> runEditDist 2)
  benchCase "editdist/big" 1 (\_ -> runEditDist 15)
