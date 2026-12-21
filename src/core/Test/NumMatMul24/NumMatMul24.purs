module Test.NumMatMul24 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Int as Int
import Data.Maybe (fromMaybe)
import Effect (Effect)

peekNum :: forall r. Int -> STArray r Number -> ST r Number
peekNum idx arr = map (fromMaybe 0.0) (STArray.peek idx arr)

matMul :: Int -> Array Number -> Array Number -> Number
matMul n a b = ST.run do
  c <- STArray.thaw (Array.replicate (n * n) 0.0)
  iLoop 0 c
  sumMat 0 (n * n) 0.0 c
  where
  aAt idx = fromMaybe 0.0 (Array.index a idx)
  bAt idx = fromMaybe 0.0 (Array.index b idx)

  iLoop :: forall r. Int -> STArray r Number -> ST r Unit
  iLoop i c
    | i >= n = pure unit
    | otherwise = do
        kLoop i 0 (i * n) c
        iLoop (i + 1) c

  kLoop :: forall r. Int -> Int -> Int -> STArray r Number -> ST r Unit
  kLoop i k rowI c
    | k >= n = pure unit
    | otherwise = do
        let aik = aAt (rowI + k)
        jLoop 0 rowI (k * n) aik c
        kLoop i (k + 1) rowI c

  jLoop :: forall r. Int -> Int -> Int -> Number -> STArray r Number -> ST r Unit
  jLoop j rowI rowK aik c
    | j >= n = pure unit
    | otherwise = do
        old <- peekNum (rowI + j) c
        void (STArray.poke (rowI + j) (old + aik * bAt (rowK + j)) c)
        jLoop (j + 1) rowI rowK aik c

  sumMat :: forall r. Int -> Int -> Number -> STArray r Number -> ST r Number
  sumMat idx total acc c
    | idx >= total = pure acc
    | otherwise = do
        v <- peekNum idx c
        sumMat (idx + 1) total (acc + v) c

prepare :: Effect (Effect Int)
prepare = do
  let n = 24
  let a = map (\i -> Int.toNumber (mod (i * 13 + 5) 23) * 0.25) (Array.range 0 (n * n - 1))
  let b = map (\i -> Int.toNumber (mod (i * 19 + 7) 29) * 0.25) (Array.range 0 (n * n - 1))
  a0 <- Bench.opaque a
  b0 <- Bench.opaque b
  pure do
    ma <- Bench.opaque a0
    mb <- Bench.opaque b0
    let s = matMul n ma mb
    pure (mod (Int.floor (s * 10.0)) 1000003)
