module Test.NumImageBlur32 (prepare) where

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

-- 3x3 Gaussian blur (kernel [1,2,1;2,4,2;1,2,1]/16) + Sobel edge magnitude on 32x32 grayscale image.
filterImage :: Int -> Array Int -> Int
filterImage sz img = ST.run do
  src <- STArray.thaw img
  blur <- STArray.thaw (Array.replicate (sz * sz) 0)
  blurRows 1 (sz - 1) src blur
  sobelRows 1 (sz - 1) 0 blur
  where
  blurRows :: forall r. Int -> Int -> STArray r Int -> STArray r Int -> ST r Unit
  blurRows y yEnd src dst
    | y >= yEnd = pure unit
    | otherwise = do
        blurCols 1 (sz - 1) ((y - 1) * sz) (y * sz) ((y + 1) * sz) src dst
        blurRows (y + 1) yEnd src dst

  blurCols :: forall r. Int -> Int -> Int -> Int -> Int -> STArray r Int -> STArray r Int -> ST r Unit
  blurCols x xEnd r0 r1 r2 src dst
    | x >= xEnd = pure unit
    | otherwise = do
        p00 <- peekOr (r0 + x - 1) src
        p01 <- peekOr (r0 + x) src
        p02 <- peekOr (r0 + x + 1) src
        p10 <- peekOr (r1 + x - 1) src
        p11 <- peekOr (r1 + x) src
        p12 <- peekOr (r1 + x + 1) src
        p20 <- peekOr (r2 + x - 1) src
        p21 <- peekOr (r2 + x) src
        p22 <- peekOr (r2 + x + 1) src
        let v = (p00 + p01 * 2 + p02 + p10 * 2 + p11 * 4 + p12 * 2 + p20 + p21 * 2 + p22) / 16
        void (STArray.poke (r1 + x) v dst)
        blurCols (x + 1) xEnd r0 r1 r2 src dst

  absInt :: Int -> Int
  absInt v = if v < 0 then 0 - v else v

  sobelRows :: forall r. Int -> Int -> Int -> STArray r Int -> ST r Int
  sobelRows y yEnd acc imgA
    | y >= yEnd = pure acc
    | otherwise = do
        acc' <- sobelCols 1 (sz - 1) ((y - 1) * sz) (y * sz) ((y + 1) * sz) acc imgA
        sobelRows (y + 1) yEnd acc' imgA

  sobelCols :: forall r. Int -> Int -> Int -> Int -> Int -> Int -> STArray r Int -> ST r Int
  sobelCols x xEnd r0 r1 r2 acc imgA
    | x >= xEnd = pure acc
    | otherwise = do
        p00 <- peekOr (r0 + x - 1) imgA
        p01 <- peekOr (r0 + x) imgA
        p02 <- peekOr (r0 + x + 1) imgA
        p10 <- peekOr (r1 + x - 1) imgA
        p12 <- peekOr (r1 + x + 1) imgA
        p20 <- peekOr (r2 + x - 1) imgA
        p21 <- peekOr (r2 + x) imgA
        p22 <- peekOr (r2 + x + 1) imgA
        let gx = (p02 + p12 * 2 + p22) - (p00 + p10 * 2 + p20)
        let gy = (p20 + p21 * 2 + p22) - (p00 + p01 * 2 + p02)
        let mag = absInt gx + absInt gy
        sobelCols (x + 1) xEnd r0 r1 r2 (mod (acc * 3 + mag) 1000003) imgA

prepare :: Effect (Effect Int)
prepare = do
  let sz = 32
  let img = map (\i -> mod (i * 53 + 17) 256) (Array.range 0 (sz * sz - 1))
  img0 <- Bench.opaque img
  pure do
    pixels <- Bench.opaque img0
    pure (filterImage sz pixels)
