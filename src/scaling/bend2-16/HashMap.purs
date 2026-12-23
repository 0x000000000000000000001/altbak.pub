-- | Bend 2 benchmark 04: `hashmap` (2^TABLES separate-chaining hash tables of 4096 buckets).
-- | small: tables=1,  keys=64    -> 2131256960
-- | big:   tables=11, keys=16384 -> 1307803744 (2,048 tables x 16,384 inserts + 16,384 lookups)
module Scaling.Bend2.HashMap (runHashMap, main) where

import Prelude

import Control.Monad.ST as ST
import Control.Monad.ST.Ref as STRef
import Data.Array as Array
import Data.Array.ST as STArray
import Data.Int.Bits (and, shl, xor)
import Data.Maybe (fromMaybe)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imulHash, imulSalt, wordPrng)

buckets :: Int
buckets = 4096

nilNode :: Int
nilNode = -1

drawKey :: Int -> Int -> Int
drawKey s j =
  and (wordPrng (xor (imulHash (j + 1)) (imulSalt s))) 1048575

tableRun :: Int -> Int -> Int
tableRun ti d = ST.run do
  headArr <- STArray.thaw (Array.replicate buckets nilNode)
  keyArr <- STArray.thaw (Array.replicate d 0)
  nextArr <- STArray.thaw (Array.replicate d nilNode)
  usedRef <- STRef.new 0
  let
    hasKey b k = do
      h <- fromMaybe nilNode <$> STArray.peek b headArr
      go h
      where
      go n
        | n == nilNode = pure false
        | otherwise = do
            kn <- fromMaybe 0 <$> STArray.peek n keyArr
            if kn == k then pure true
            else do
              nx <- fromMaybe nilNode <$> STArray.peek n nextArr
              go nx

    chainLen b = do
      h <- fromMaybe nilNode <$> STArray.peek b headArr
      go h 0
      where
      go n acc
        | n == nilNode = pure acc
        | otherwise = do
            nx <- fromMaybe nilNode <$> STArray.peek n nextArr
            go nx (acc + 1)

  let s = imulHash (ti + 1)
  ST.for 0 d \j -> do
    let k = drawKey s j
    let b = and k 4095
    found <- hasKey b k
    if not found then do
      n <- STRef.read usedRef
      void (STRef.write (n + 1) usedRef)
      oldHead <- fromMaybe nilNode <$> STArray.peek b headArr
      void (STArray.poke n k keyArr)
      void (STArray.poke n oldHead nextArr)
      void (STArray.poke b n headArr)
    else pure unit

  let s2 = wordPrng s
  hitsRef <- STRef.new 0
  ST.for 0 d \j -> do
    let k = drawKey s2 j
    let b = and k 4095
    found <- hasKey b k
    if found then do
      h <- STRef.read hitsRef
      void (STRef.write (h + 1) hitsRef)
    else pure unit

  cntRef <- STRef.new 0
  accRef <- STRef.new 0
  ST.for 0 buckets \i -> do
    l <- chainLen i
    c <- STRef.read cntRef
    void (STRef.write (c + l) cntRef)
    a <- STRef.read accRef
    void (STRef.write (xor (imulHash a) (l * (i + 3))) accRef)

  acc <- STRef.read accRef
  hits <- STRef.read hitsRef
  cnt <- STRef.read cntRef
  pure (xor acc (imulHash hits) + imulSalt cnt)

runHashMap :: Int -> Int -> Int
runHashMap tables keys =
  Array.foldl (+) 0 (map (\ti -> tableRun ti keys) (Array.range 0 (shl 1 tables - 1)))

main :: Effect Unit
main = do
  benchCase "hashmap/small" 200 (\_ -> runHashMap 1 64)
  benchCase "hashmap/big" 1 (\_ -> runHashMap 11 16384)
