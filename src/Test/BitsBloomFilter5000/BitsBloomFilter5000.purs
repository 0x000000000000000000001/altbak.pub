module Test.BitsBloomFilter5000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Int.Bits ((.&.), (.|.), shl, xor, zshr)
import Data.Maybe (fromMaybe)
import Effect (Effect)

-- 16384-bit Bloom filter stored as 512 32-bit words (using low 30 bits safely -> 30-bit words?
-- Even better: 16 bits per Int word -> 1024 words = 16384 bits, 100% identical in Int32 and Int64!).
peekOr :: forall r. Int -> STArray r Int -> ST r Int
peekOr idx arr = map (fromMaybe 0) (STArray.peek idx arr)

h1 :: Int -> Int
h1 x = mod ((x * 26543 + 17) `xor` (x `zshr` 4)) 16384

h2 :: Int -> Int
h2 x = mod ((x * 15973 + 97) `xor` (x `zshr` 6)) 16384

h3 :: Int -> Int
h3 x = mod ((x * 31337 + 53) `xor` (x `zshr` 3)) 16384

setBit :: forall r. Int -> STArray r Int -> ST r Unit
setBit pos words = do
  let wIdx = pos `zshr` 4
  let mask = 1 `shl` (pos .&. 15)
  cur <- peekOr wIdx words
  void (STArray.poke wIdx (cur .|. mask) words)

getBit :: forall r. Int -> STArray r Int -> ST r Boolean
getBit pos words = do
  let wIdx = pos `zshr` 4
  let mask = 1 `shl` (pos .&. 15)
  cur <- peekOr wIdx words
  pure ((cur .&. mask) /= 0)

runBloom :: Int -> Int
runBloom n = ST.run do
  words <- STArray.thaw (Array.replicate 1024 0)
  ST.for 0 n \i -> do
    let key = i * 2
    setBit (h1 key) words
    setBit (h2 key) words
    setBit (h3 key) words
  let limit = n * 2
  tailRecM (queryStep limit words) { i: 0, hits: 0 }
  where
  queryStep :: forall r. Int -> STArray r Int -> { i :: Int, hits :: Int } -> ST r (Step { i :: Int, hits :: Int } Int)
  queryStep limit words { i, hits }
    | i >= limit = pure (Done hits)
    | otherwise = do
        b1 <- getBit (h1 i) words
        b2 <- if b1 then getBit (h2 i) words else pure false
        b3 <- if b2 then getBit (h3 i) words else pure false
        let hits' = if b3 then hits + 1 else hits
        pure (Loop { i: i + 1, hits: hits' })

prepare :: Effect (Effect Int)
prepare = do
  count0 <- Bench.opaque 2500
  pure do
    n <- Bench.opaque count0
    pure (runBloom n)
