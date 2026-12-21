-- | Bend 2 benchmark 07: `mandelbrot` (4096x4096 Q8.8 branchless + histeq LUT).
-- | small: hd=2,  its=7  -> 887240761
-- | big:   hd=18, its=51 -> 3101455856 (16,777,216 pixels)
module Scaling.Bend2.Mandelbrot (runMandelbrot, main) where

import Prelude

import Data.Array as Array
import Data.Int (toNumber, trunc)
import Data.Int.Bits (and, or, shl, shr, zshr)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imulConst, imulHash, ugt)

type Hist8 =
  { h0 :: Int, h1 :: Int, h2 :: Int, h3 :: Int
  , h4 :: Int, h5 :: Int, h6 :: Int, h7 :: Int
  }

zeroHist8 :: Hist8
zeroHist8 = { h0: 0, h1: 0, h2: 0, h3: 0, h4: 0, h5: 0, h6: 0, h7: 0 }

mandelPix :: Int -> Int -> Int
mandelPix tn id =
  let
    cr = zshr (and id 4095 * 768) 12 - 512
    ci = zshr (zshr id 12 * 768) 12 - 384
  in
    go tn cr ci 0 0 0 0
  where
  go n cr ci zr zi esc it
    | n <= 0 = it
    | otherwise =
        let
          r2 = shr (zr * zr) 8
          i2 = shr (zi * zi) 8
          e2 = or esc (if ugt (r2 + i2) 1024 then 1 else 0)
          nzr = r2 - i2 + cr
          nzi = shr (shl (zr * zi) 1) 8 + ci
          sr = if e2 == 0 then nzr else zr
          si = if e2 == 0 then nzi else zi
          it' = it + (if e2 == 0 then 1 else 0)
        in
          go (n - 1) cr ci sr si e2 it'

mandelBkt :: Int -> Int -> Int
mandelBkt tn it =
  let bq = (it * 8) / tn
  in if ugt bq 7 then 7 else bq

mandelHistChunk :: Int -> Int -> Hist8
mandelHistChunk tn chunkIdx = go 64 (shl chunkIdx 6) 0 0 0 0 0 0 0 0
  where
  go j base h0 h1 h2 h3 h4 h5 h6 h7
    | j <= 0 = { h0, h1, h2, h3, h4, h5, h6, h7 }
    | otherwise =
        let
          p = j - 1
          bk = mandelBkt tn (mandelPix tn (base + p))
        in
          go p base
            (h0 + if bk == 0 then 1 else 0)
            (h1 + if bk == 1 then 1 else 0)
            (h2 + if bk == 2 then 1 else 0)
            (h3 + if bk == 3 then 1 else 0)
            (h4 + if bk == 4 then 1 else 0)
            (h5 + if bk == 5 then 1 else 0)
            (h6 + if bk == 6 then 1 else 0)
            (h7 + if bk == 7 then 1 else 0)

mandelRecolorChunk :: Int -> Int -> Int -> Int -> Int -> Int -> Int -> Int -> Int -> Int -> Int
mandelRecolorChunk tn k0 k1 k2 k3 k4 k5 k6 k7 chunkIdx = go 0 (shl chunkIdx 6) 0
  where
  go p base acc
    | p >= 64 = acc
    | otherwise =
        let
          idx = base + p
          it = mandelPix tn idx
          bk = mandelBkt tn it
          col =
            (if bk == 0 then k0 else 0)
              + (if bk == 1 then k1 else 0)
              + (if bk == 2 then k2 else 0)
              + (if bk == 3 then k3 else 0)
              + (if bk == 4 then k4 else 0)
              + (if bk == 5 then k5 else 0)
              + (if bk == 6 then k6 else 0)
              + (if bk == 7 then k7 else 0)
          w = imulHash idx + 1
          contrib = imulConst col (and w 65535) (zshr w 16) + it
        in
          go (p + 1) base (acc + contrib)

scale255 :: Int -> Int -> Int
scale255 c total = trunc (toNumber c * 255.0 / toNumber total)

runMandelbrot :: Int -> Int -> Int
runMandelbrot hd tn =
  let
    nChunks = shl 1 hd
    h = Array.foldl
      (\acc c ->
        let x = mandelHistChunk tn c
        in
          { h0: acc.h0 + x.h0, h1: acc.h1 + x.h1, h2: acc.h2 + x.h2, h3: acc.h3 + x.h3
          , h4: acc.h4 + x.h4, h5: acc.h5 + x.h5, h6: acc.h6 + x.h6, h7: acc.h7 + x.h7
          })
      zeroHist8
      (Array.range 0 (nChunks - 1))
    c0 = h.h0
    c1 = c0 + h.h1
    c2 = c1 + h.h2
    c3 = c2 + h.h3
    c4 = c3 + h.h4
    c5 = c4 + h.h5
    c6 = c5 + h.h6
    c7 = c6 + h.h7
    k0 = scale255 c0 c7
    k1 = scale255 c1 c7
    k2 = scale255 c2 c7
    k3 = scale255 c3 c7
    k4 = scale255 c4 c7
    k5 = scale255 c5 c7
    k6 = scale255 c6 c7
    k7 = scale255 c7 c7
    m1 = imulHash k0 + k1
    m2 = imulHash m1 + k2
    m3 = imulHash m2 + k3
    m4 = imulHash m3 + k4
    m5 = imulHash m4 + k5
    m6 = imulHash m5 + k6
    m7 = imulHash m6 + k7
    r = Array.foldl (+) 0
      (map (\c -> mandelRecolorChunk tn k0 k1 k2 k3 k4 k5 k6 k7 c) (Array.range 0 (nChunks - 1)))
  in
    imulHash m7 + r

main :: Effect Unit
main = do
  benchCase "mandelbrot/small" 500 (\_ -> runMandelbrot 2 7)
  benchCase "mandelbrot/big" 1 (\_ -> runMandelbrot 18 51)
