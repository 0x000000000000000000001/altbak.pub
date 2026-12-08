module Test.SimGameOfLife32 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Maybe (fromMaybe)
import Effect (Effect)

peekOr :: forall r. Int -> STArray r Int -> ST r Int
peekOr idx arr = map (fromMaybe 0) (STArray.peek idx arr)

simulate :: Int -> Int -> Array Int -> Int
simulate size gens initial = ST.run do
  a <- STArray.thaw initial
  b <- STArray.thaw (Array.replicate (size * size) 0)
  genLoop 0 gens a b
  where
  mask = size - 1

  genLoop :: forall r. Int -> Int -> STArray r Int -> STArray r Int -> ST r Int
  genLoop g maxG cur nxt
    | g >= maxG = sumGrid 0 (size * size) 0 cur
    | otherwise = do
        rowLoop 0 cur nxt
        genLoop (g + 1) maxG nxt cur

  rowLoop :: forall r. Int -> STArray r Int -> STArray r Int -> ST r Unit
  rowLoop y cur nxt
    | y >= size = pure unit
    | otherwise = do
        let ym = if y == 0 then mask else y - 1
        let yp = if y == mask then 0 else y + 1
        colLoop 0 y (ym * size) (y * size) (yp * size) cur nxt
        rowLoop (y + 1) cur nxt

  colLoop :: forall r. Int -> Int -> Int -> Int -> Int -> STArray r Int -> STArray r Int -> ST r Unit
  colLoop x y rowUp rowMid rowDn cur nxt
    | x >= size = pure unit
    | otherwise = do
        let xm = if x == 0 then mask else x - 1
        let xp = if x == mask then 0 else x + 1
        n0 <- peekOr (rowUp + xm) cur
        n1 <- peekOr (rowUp + x) cur
        n2 <- peekOr (rowUp + xp) cur
        n3 <- peekOr (rowMid + xm) cur
        n4 <- peekOr (rowMid + xp) cur
        n5 <- peekOr (rowDn + xm) cur
        n6 <- peekOr (rowDn + x) cur
        n7 <- peekOr (rowDn + xp) cur
        self <- peekOr (rowMid + x) cur
        let nb = n0 + n1 + n2 + n3 + n4 + n5 + n6 + n7
        let alive = if nb == 3 || (self == 1 && nb == 2) then 1 else 0
        void (STArray.poke (rowMid + x) alive nxt)
        colLoop (x + 1) y rowUp rowMid rowDn cur nxt

  sumGrid :: forall r. Int -> Int -> Int -> STArray r Int -> ST r Int
  sumGrid i n acc cur
    | i >= n = pure acc
    | otherwise = do
        v <- peekOr i cur
        sumGrid (i + 1) n (mod (acc + v * (i + 1)) 1000003) cur

prepare :: Effect (Effect Int)
prepare = do
  let size = 32
  let initGrid = map (\i -> if mod (i * 17 + 3) 5 < 2 then 1 else 0) (Array.range 0 (size * size - 1))
  grid0 <- Bench.opaque initGrid
  gens0 <- Bench.opaque 25
  pure do
    grid <- Bench.opaque grid0
    gens <- Bench.opaque gens0
    pure (simulate size gens grid)
