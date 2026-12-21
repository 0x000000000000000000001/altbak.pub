module Test.PerceusQuicksortST4000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Maybe (fromMaybe)
import Effect (Effect)

peekOr :: forall r. Int -> STArray r Int -> ST r Int
peekOr idx arr = map (fromMaybe 0) (STArray.peek idx arr)

swapAt :: forall r. Int -> Int -> STArray r Int -> ST r Unit
swapAt i j arr = do
  vi <- peekOr i arr
  vj <- peekOr j arr
  void (STArray.poke i vj arr)
  void (STArray.poke j vi arr)

partition :: forall r. STArray r Int -> Int -> Int -> ST r Int
partition arr lo hi = do
  let mid = (lo + hi) / 2
  swapAt mid hi arr
  pivot <- peekOr hi arr
  tailRecM (step pivot) { i: lo, j: lo }
  where
  step pivot { i, j }
    | j >= hi = do
        swapAt i hi arr
        pure (Done i)
    | otherwise = do
        vj <- peekOr j arr
        if vj <= pivot then do
          swapAt i j arr
          pure (Loop { i: i + 1, j: j + 1 })
        else
          pure (Loop { i, j: j + 1 })

qsort :: forall r. STArray r Int -> Int -> Int -> ST r Unit
qsort arr lo hi
  | lo >= hi = pure unit
  | otherwise = do
      p <- partition arr lo hi
      qsort arr lo (p - 1)
      qsort arr (p + 1) hi

checksum :: Array Int -> Int
checksum xs = go 0 (Array.length xs) 0
  where
  go i n acc
    | i >= n = acc
    | otherwise =
        let v = fromMaybe 0 (Array.index xs i)
        in go (i + 1) n (mod (acc * 31 + v + i) 1000003)

buildInput :: Int -> Array Int
buildInput n = ST.run do
  arr <- STArray.new
  tailRecM (fill arr) { i: 0, seed: 12345 }
  STArray.unsafeFreeze arr
  where
  fill :: forall r. STArray r Int -> { i :: Int, seed :: Int } -> ST r (Step { i :: Int, seed :: Int } Unit)
  fill arr { i, seed }
    | i >= n = pure (Done unit)
    | otherwise = do
        let next = mod (seed * 11035 + 12345) 65521
        void (STArray.push next arr)
        pure (Loop { i: i + 1, seed: next })

prepare :: Effect (Effect Int)
prepare = do
  input0 <- Bench.opaque (buildInput 4000)
  pure do
    xs <- Bench.opaque input0
    let
      sorted = ST.run do
        arr <- STArray.thaw xs
        let len = Array.length xs
        when (len > 1) (qsort arr 0 (len - 1))
        STArray.unsafeFreeze arr
    pure (checksum sorted)
