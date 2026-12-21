-- | Bend 2 benchmark 01: `bfs` (breadth-first search over 2^DEPTH 32x32 grid mazes).
-- | small: depth=3  -> 14600210
-- | big:   depth=19 -> 651176970 (524,288 mazes)
module Scaling.Bend2.Bfs (runBfs, main) where

import Prelude

import Control.Monad.ST as ST
import Control.Monad.ST.Ref as STRef
import Data.Array as Array
import Data.Array.ST as STArray
import Data.Int.Bits (and, shl, xor, zshr)
import Data.Maybe (fromMaybe)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imulHash, imulMix, imulSalt, umodSmall, wordPrng)

cells :: Int
cells = 1024

unseen :: Int
unseen = -1

cellOpen :: Int -> Int -> Int
cellOpen s c =
  if c == 0 then 1
  else
    let h = wordPrng (xor s (imulSalt (c + 1)))
    in if umodSmall h 100 >= 30 then 1 else 0

mazeRun :: Int -> Int
mazeRun m = ST.run do
  let s = imulHash (m + 1)
  g <- STArray.thaw (Array.replicate cells 0)
  d <- STArray.thaw (Array.replicate cells unseen)
  q <- STArray.thaw (Array.replicate cells 0)
  ST.for 0 cells \c ->
    void (STArray.poke c (cellOpen s c) g)
  void (STArray.poke 0 0 d)
  headRef <- STRef.new 0
  tailRef <- STRef.new 1
  let
    look n v inb =
      if inb then do
        gv <- fromMaybe 0 <$> STArray.peek n g
        if gv /= 0 then do
          dv <- fromMaybe unseen <$> STArray.peek n d
          if dv == unseen then do
            void (STArray.poke n v d)
            tl <- STRef.read tailRef
            void (STArray.poke tl n q)
            void (STRef.write (tl + 1) tailRef)
          else pure unit
        else pure unit
      else pure unit
  ST.while (do
      h <- STRef.read headRef
      t <- STRef.read tailRef
      pure (h < t)) do
    h <- STRef.read headRef
    void (STRef.write (h + 1) headRef)
    c <- fromMaybe 0 <$> STArray.peek h q
    dc <- fromMaybe 0 <$> STArray.peek c d
    let v = dc + 1
    let x = and c 31
    let y = zshr c 5
    look (c - 1) v (x > 0)
    look (c + 1) v (x < 31)
    look (c - 32) v (y > 0)
    look (c + 32) v (y < 31)
  accRef <- STRef.new 0
  cntRef <- STRef.new 0
  ST.for 0 cells \c -> do
    v <- fromMaybe unseen <$> STArray.peek c d
    acc <- STRef.read accRef
    if v /= unseen then do
      void (STRef.write (xor (imulHash acc) (v * (c + 1))) accRef)
      cnt <- STRef.read cntRef
      void (STRef.write (cnt + 1) cntRef)
    else
      void (STRef.write (imulHash acc) accRef)
  acc <- STRef.read accRef
  cnt <- STRef.read cntRef
  pure (xor acc (imulMix cnt))

runBfs :: Int -> Int
runBfs depth =
  Array.foldl (+) 0 (map mazeRun (Array.range 0 (shl 1 depth - 1)))

main :: Effect Unit
main = do
  benchCase "bfs/small" 200 (\_ -> runBfs 3)
  benchCase "bfs/big" 1 (\_ -> runBfs 19)
