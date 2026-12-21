-- | Shared bit-exact unsigned 32-bit and Float32 helpers for the 16 official
-- | Bend 2 runtime benchmarks. 100% standard PureScript (zero FFI, zero GPU APIs).
module Scaling.Bend2.Common
  ( imulConst
  , imul32
  , imulHash
  , imulMix
  , imulSalt
  , imulFnv
  , imulLcgA
  , imulLcgB
  , imulLcgC
  , imulLcgD
  , wordPrng
  , ugt
  , ult
  , ulte
  , umodSmall
  , f32ToU32
  , showU32
  , benchCase
  ) where

import Prelude

import Bench as Bench
import Data.Float32 (Float32)
import Data.Float32 as F32
import Data.Int (toNumber)
import Data.Int.Bits (and, shl, xor, zshr)
import Effect (Effect)
import Effect.Console (error, log)

-- | Unsigned 32-bit multiply by constant `(bHi << 16) | bLo` via 16-bit split.
-- | All intermediate products stay < 2^32 << 2^53 (exact in JS f64, C, Go, Rust, WGSL).
imulConst :: Int -> Int -> Int -> Int
imulConst a bLo bHi =
  let
    aLo = and a 65535
    aHi = zshr a 16
  in
    (aLo * bLo) + shl ((aHi * bLo) + (aLo * bHi)) 16

-- | General bit-exact 32-bit wrapping multiply `a * b` across JS, Go, Rust, and WGSL.
imul32 :: Int -> Int -> Int
imul32 a b =
  let
    aLo = and a 65535
    aHi = zshr a 16
    bLo = and b 65535
    bHi = zshr b 16
  in
    (aLo * bLo) + shl ((aHi * bLo) + (aLo * bHi)) 16

-- | Exact u32 multiply by 2654435761u (0x9E3779B1).
imulHash :: Int -> Int
imulHash a = imulConst a 31153 40503

-- | Exact u32 multiply by 2246822519u (0x85EBCA77).
imulMix :: Int -> Int
imulMix a = imulConst a 51831 34283

-- | Exact u32 multiply by 340573321u (0x144CBC89).
imulSalt :: Int -> Int
imulSalt a = imulConst a 48265 5196

-- | Exact u32 multiply by 16777619u (0x01000193, FNV-1a prime).
imulFnv :: Int -> Int
imulFnv a = imulConst a 403 256

-- | Exact u32 multiply by 1664525u (0x0019660D).
imulLcgA :: Int -> Int
imulLcgA a = imulConst a 26125 25

-- | Exact u32 multiply by 214013u (0x000343FD).
imulLcgB :: Int -> Int
imulLcgB a = imulConst a 17405 3

-- | Exact u32 multiply by 16843009u (0x01010101).
imulLcgC :: Int -> Int
imulLcgC a = imulConst a 257 257

-- | Exact u32 multiply by 48271u (0x0000BC8F).
imulLcgD :: Int -> Int
imulLcgD a = imulConst a 48271 0

-- | Bend 2 xorshift32 word PRNG.
wordPrng :: Int -> Int
wordPrng x =
  let
    b = xor x (shl x 13)
    d = xor b (zshr b 17)
  in
    xor d (shl d 5)

-- | Bit-exact unsigned 32-bit comparisons.
ugt :: Int -> Int -> Boolean
ugt a b = xor a (shl 1 31) > xor b (shl 1 31)

ult :: Int -> Int -> Boolean
ult a b = xor a (shl 1 31) < xor b (shl 1 31)

ulte :: Int -> Int -> Boolean
ulte a b = xor a (shl 1 31) <= xor b (shl 1 31)

-- | Bit-exact unsigned 32-bit modulo `u32(x) % m` for positive `m < 2^30`.
umodSmall :: Int -> Int -> Int
umodSmall x m =
  let
    r = (mod (zshr x 1) m) * 2 + and x 1
  in
    if r >= m then r - m else r

-- | Exact Bend 2 `F32.to_u32`: truncate toward zero; NaN, negative, or >= 2^32 -> 0.
f32ToU32 :: Float32 -> Int
f32ToU32 f =
  if not (F32.gt f (F32.fromNumber 0.0)) then 0
  else if F32.lt f (F32.fromNumber 2147483648.0) then F32.floorToInt f
  else if F32.lt f (F32.fromNumber 4294967296.0) then
    F32.floorToInt (F32.sub f (F32.fromNumber 2147483648.0)) + shl 1 31
  else 0

-- | Format a 32-bit signed `Int` as unsigned decimal matching Bend 2's `%u`.
showU32 :: Int -> String
showU32 x =
  if x >= 0 then show x
  else
    let
      q = zshr x 1 / 5
      r = x - q * 10
      q' = if r < 0 then q - 1 else q
      r' = if r < 0 then r + 10 else r
    in
      show q' <> show r'

-- | Standard timing wrapper matching ScalingBend2 (`@@ROW <label>` + `label|u32|us`).
benchCase :: String -> Int -> (Unit -> Int) -> Effect Unit
benchCase label iters fn = do
  error ("@@ROW " <> label)
  first <- Bench.opaque (fn unit)
  t0 <- Bench.benchNow
  let
    go n acc
      | n <= 0 = pure acc
      | otherwise = do
          v <- Bench.opaque (fn unit)
          go (n - 1) v
  _ <- go iters first
  t1 <- Bench.benchNow
  let us = (t1 - t0) / toNumber iters
  log $ label <> "|" <> showU32 first <> "|" <> show us
