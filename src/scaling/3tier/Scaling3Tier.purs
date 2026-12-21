-- | 3-tier adaptive routing scaling benchmark (100% standard PureScript, zero GPU APIs).
-- | Measures 3 compute-heavy 32-bit bit-exact workloads at 3 scales (100, 10k, 1M)
-- | using only standard `Data.Array` (`map`, `mapWithIndex`, `foldl`) and `Data.Int.Bits`.
module Scaling3Tier (main) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Int.Bits (and, or, shl, shr, xor, zshr)
import Effect (Effect)
import Effect.Console (log)

-- | 1. Massive 64-round 32-bit integer bit-mixing kernel.
bitmix64 :: Int -> Int
bitmix64 x0 = go 0 x0
  where
  go i x
    | i >= 64 = x
    | otherwise =
        let
          x1 = xor x (zshr x 16)
          x2 = (x1 + shl x1 3) + 1664525
          x3 = xor x2 (zshr x2 13)
          x4 = (x3 + shl x3 5) + i
        in
          go (i + 1) x4

-- | Exact Q16.16 fixed-point multiplication via 8-bit limb split.
-- | All intermediate products stay below 2^22, ensuring 100% bit-exact parity
-- | across JS (f64), C (int32_t), Rust (i32), and WGSL (i32).
mulQ16 :: Int -> Int -> Int
mulQ16 a b =
  let
    ah = shr a 8
    al = and a 255
    bh = shr b 8
    bl = and b 255
  in
    (ah * bh) + shr ((ah * bl) + (al * bh)) 8 + shr (al * bl) 16

-- | 2. Fixed-point Q16.16 Mandelbrot iteration count (max 256 iterations).
mandelbrotQ16Pixel :: Int -> Int -> Int -> Int
mandelbrotQ16Pixel side idx _ =
  let
    px = idx `mod` side
    py = idx / side
    cr = ((px * 196608) / side) - 131072
    ci = ((py * 196608) / side) - 98304
    go iter zr zi
      | iter >= 256 = iter
      | otherwise =
          let
            zr2 = mulQ16 zr zr
            zi2 = mulQ16 zi zi
          in
            if zr2 + zi2 > 262144 then
              iter
            else
              let
                zri = mulQ16 zr zi
                nzr = (zr2 - zi2) + cr
                nzi = (zri + zri) + ci
              in
                go (iter + 1) nzr nzi
  in
    go 0 0 0

-- | 3. Integer PCG32-style Monte Carlo quarter-circle simulation (100 steps per seed).
-- | Uses 32-bit LCG multiplier 1664525 (< 2^21, exact in JS f64 without rounding)
-- | plus XSH-RR output permutation for bit-exact parity across JS, C, Rust, and WGSL.
pcg32MonteCarlo100 :: Int -> Int
pcg32MonteCarlo100 seed0 = go 0 (seed0 + 1013904223) 0
  where
  go step state hits
    | step >= 100 = hits
    | otherwise =
        let
          st1 = (state * 1664525) + 1013904223
          xsh = xor (zshr st1 15) st1
          rot = zshr st1 27
          rrot = and (32 - rot) 31
          out = or (zshr xsh rot) (shl xsh rrot)
          ux = and out 4095
          uy = and (zshr out 12) 4095
          hit = if (ux * ux) + (uy * uy) < 16777216 then 1 else 0
        in
          go (step + 1) st1 (hits + hit)

prepareBitmix :: Int -> Effect (Effect Int)
prepareBitmix n = do
  count <- Bench.opaque n
  xs <- Bench.opaque (Array.range 1 count)
  pure do
    arr <- Bench.opaque xs
    pure (Array.foldl xor 0 (map bitmix64 arr))

prepareMandelbrot :: Int -> Effect (Effect Int)
prepareMandelbrot side = do
  s <- Bench.opaque side
  xs <- Bench.opaque (Array.range 0 (s * s - 1))
  pure do
    arr <- Bench.opaque xs
    pure (Array.foldl (+) 0 (Array.mapWithIndex (mandelbrotQ16Pixel s) arr))

prepareMonteCarlo :: Int -> Effect (Effect Int)
prepareMonteCarlo n = do
  count <- Bench.opaque n
  xs <- Bench.opaque (Array.range 1 count)
  pure do
    arr <- Bench.opaque xs
    pure (Array.foldl (+) 0 (map pcg32MonteCarlo100 arr))

main :: Effect Unit
main = do
  bm100 <- prepareBitmix 100
  bm10k <- prepareBitmix 10000
  bm1m <- prepareBitmix 1000000

  mb10 <- prepareMandelbrot 10
  mb100 <- prepareMandelbrot 100
  mb1024 <- prepareMandelbrot 1024

  mc100 <- prepareMonteCarlo 100
  mc10k <- prepareMonteCarlo 10000
  mc1m <- prepareMonteCarlo 1000000

  void $ Bench.runBench (log "bitmix64/N=100") bm100
  void $ Bench.runBench (log "bitmix64/N=10k") bm10k
  void $ Bench.runBench (log "bitmix64/N=1M") bm1m

  void $ Bench.runBench (log "mandelbrot-q16/10x10") mb10
  void $ Bench.runBench (log "mandelbrot-q16/100x100") mb100
  void $ Bench.runBench (log "mandelbrot-q16/1024x1024") mb1024

  void $ Bench.runBench (log "mc-pcg32/N=100") mc100
  void $ Bench.runBench (log "mc-pcg32/N=10k") mc10k
  void $ Bench.runBench (log "mc-pcg32/N=1M") mc1m
