-- | Phase 13.2 Real-world idiomatic linear algebra & vector showcase
-- | (style `purescript-vector` / `purescript-linear-algebra`).
-- | 100% standard PureScript (0 GPU imports, 0 custom FFI, 0 pragmas).
-- | Exercises polymorphic `dot` & `axpy`, Chebyshev vector transforms, and `matMul`
-- | across `Array Int`, `Array Number` (exact IEEE-754 f64), and opt-in `Array Float32`
-- | on 3 scales (`small`, `mid`, `big`).
module ShowcaseLinAlg where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Float32 (Float32)
import Data.Float32 as F32
import Data.Int (toNumber, trunc)
import Data.Maybe (fromMaybe)
import Effect (Effect)
import Effect.Console (error, log)

f32 :: Number -> Float32
f32 = F32.fromNumber

-- ============================================================================
-- Polymorphic vector algebra helpers (Semiring)
-- ============================================================================

dot :: forall a. Semiring a => Array a -> Array a -> a
dot xs ys = Array.foldl (+) zero (Array.zipWith (*) xs ys)

axpy :: forall a. Semiring a => a -> Array a -> Array a -> Array a
axpy alpha xs ys = Array.zipWith (\x y -> alpha * x + y) xs ys

-- ============================================================================
-- 1. Integer dot product (polymorphic `dot` at Int)
--    small: 256, mid: 65536, big: 4194304
-- ============================================================================

runDotInt :: Array Int -> Array Int -> Int
runDotInt = dot

-- ============================================================================
-- 2. IEEE-754 Number (f64) vector algebra: polymorphic `axpy` + Chebyshev T_16 + `dot`
--    small: 256, mid: 32768, big: 1048576
-- ============================================================================

cheb16F64 :: Number -> Number
cheb16F64 x = go 15 1.0 x
  where
  twoX = 2.0 * x
  go k tPrev tCur
    | k <= 0 = tCur
    | otherwise = go (k - 1) tCur (twoX * tCur - tPrev)

runVecF64 :: Array Number -> Array Number -> Int
runVecF64 xs ys =
  let
    z = axpy 0.5 xs ys
    w = map cheb16F64 z
    d = dot w xs
  in
    trunc (d * 1000.0)

-- ============================================================================
-- 3. Opt-in Float32 vector algebra: polymorphic `axpy` + Chebyshev T_16
--    small: 256, mid: 32768, big: 1048576
-- ============================================================================

cheb16F32 :: Float32 -> Float32
cheb16F32 x = go 15 (f32 1.0) x
  where
  twoX = F32.mul (f32 2.0) x
  go k tPrev tCur
    | k <= 0 = tCur
    | otherwise = go (k - 1) tCur (F32.sub (F32.mul twoX tCur) tPrev)

runVecF32 :: Array Float32 -> Array Float32 -> Int
runVecF32 xs ys =
  let
    z = axpy (f32 0.5) xs ys
    w = map cheb16F32 z
    s = Array.foldl (\acc v -> acc + F32.toNumber v) 0.0 w
  in
    trunc (s * 1000.0)

-- ============================================================================
-- 4. Matrix multiplication on Array Int
--    small: 16x16, mid: 128x128, big: 512x512
-- ============================================================================

matMulCellInt :: Array Int -> Array Int -> Int -> Int -> Int
matMulCellInt a b n idx = go 0 0
  where
  row = idx / n
  col = mod idx n
  rowOff = row * n
  go k acc
    | k >= n = acc
    | otherwise =
        let
          av = fromMaybe 0 (Array.index a (rowOff + k))
          bv = fromMaybe 0 (Array.index b (k * n + col))
        in
          go (k + 1) (acc + av * bv)

matMulInt :: Array Int -> Array Int -> Int -> Array Int
matMulInt a b n = map (\idx -> matMulCellInt a b n idx) (Array.range 0 (n * n - 1))

runMatMulInt :: Array Int -> Array Int -> Int -> Int
runMatMulInt a b n = Array.foldl (+) 0 (matMulInt a b n)

-- ============================================================================
-- 5. Matrix multiplication on Array Number (exact dyadic IEEE-754 f64)
--    small: 16x16, mid: 128x128, big: 512x512
-- ============================================================================

matMulCellF64 :: Array Number -> Array Number -> Int -> Int -> Number
matMulCellF64 a b n idx = go 0 0.0
  where
  row = idx / n
  col = mod idx n
  rowOff = row * n
  go k acc
    | k >= n = acc
    | otherwise =
        let
          av = fromMaybe 0.0 (Array.index a (rowOff + k))
          bv = fromMaybe 0.0 (Array.index b (k * n + col))
        in
          go (k + 1) (acc + av * bv)

matMulF64 :: Array Number -> Array Number -> Int -> Array Number
matMulF64 a b n = map (\idx -> matMulCellF64 a b n idx) (Array.range 0 (n * n - 1))

runMatMulF64 :: Array Number -> Array Number -> Int -> Int
runMatMulF64 a b n =
  let
    c = matMulF64 a b n
    s = Array.foldl (+) 0.0 c
  in
    trunc (s * 16.0)

-- ============================================================================
-- 6. Matrix multiplication on opt-in Array Float32 (exact dyadic FP32)
--    small: 16x16, mid: 128x128, big: 512x512
-- ============================================================================

matMulCellF32 :: Array Float32 -> Array Float32 -> Int -> Int -> Float32
matMulCellF32 a b n idx = go 0 (f32 0.0)
  where
  row = idx / n
  col = mod idx n
  rowOff = row * n
  go k acc
    | k >= n = acc
    | otherwise =
        let
          av = fromMaybe (f32 0.0) (Array.index a (rowOff + k))
          bv = fromMaybe (f32 0.0) (Array.index b (k * n + col))
        in
          go (k + 1) (F32.add acc (F32.mul av bv))

matMulF32 :: Array Float32 -> Array Float32 -> Int -> Array Float32
matMulF32 a b n = map (\idx -> matMulCellF32 a b n idx) (Array.range 0 (n * n - 1))

runMatMulF32 :: Array Float32 -> Array Float32 -> Int -> Int
runMatMulF32 a b n =
  let
    c = matMulF32 a b n
    s = Array.foldl (\acc x -> acc + F32.toNumber x) 0.0 c
  in
    trunc (s * 16.0)

-- ============================================================================
-- Deterministic input builders & timing harness
-- ============================================================================

mkIntVec :: Int -> Int -> Int -> Array Int
mkIntVec mul off n = map (\i -> mod (i * mul + off) 15 - 7) (Array.range 0 (n - 1))

mkF64Vec :: Int -> Int -> Int -> Array Number
mkF64Vec mul off n = map (\i -> toNumber (mod (i * mul + off) 21 - 10) * 0.0625) (Array.range 0 (n - 1))

mkF32Vec :: Int -> Int -> Int -> Array Float32
mkF32Vec mul off n = map (\i -> f32 (toNumber (mod (i * mul + off) 21 - 10) * 0.0625)) (Array.range 0 (n - 1))

mkMatInt :: Int -> Int -> Int -> Array Int
mkMatInt mul off n = map (\i -> mod (i * mul + off) 11 - 5) (Array.range 0 (n * n - 1))

mkMatF64 :: Int -> Int -> Int -> Array Number
mkMatF64 mul off n = map (\i -> toNumber (mod (i * mul + off) 11 - 5) * 0.25) (Array.range 0 (n * n - 1))

mkMatF32 :: Int -> Int -> Int -> Array Float32
mkMatF32 mul off n = map (\i -> f32 (toNumber (mod (i * mul + off) 11 - 5) * 0.25)) (Array.range 0 (n * n - 1))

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
  log (label <> "|" <> show first <> "|" <> Bench.formatNumber us)

main :: Effect Unit
main = do
  diAs <- Bench.opaque (mkIntVec 17 3 256)
  diBs <- Bench.opaque (mkIntVec 29 5 256)
  diAm <- Bench.opaque (mkIntVec 17 3 65536)
  diBm <- Bench.opaque (mkIntVec 29 5 65536)
  diAb <- Bench.opaque (mkIntVec 17 3 4194304)
  diBb <- Bench.opaque (mkIntVec 29 5 4194304)

  vf64As <- Bench.opaque (mkF64Vec 19 3 256)
  vf64Bs <- Bench.opaque (mkF64Vec 23 7 256)
  vf64Am <- Bench.opaque (mkF64Vec 19 3 32768)
  vf64Bm <- Bench.opaque (mkF64Vec 23 7 32768)
  vf64Ab <- Bench.opaque (mkF64Vec 19 3 1048576)
  vf64Bb <- Bench.opaque (mkF64Vec 23 7 1048576)

  vf32As <- Bench.opaque (mkF32Vec 19 3 256)
  vf32Bs <- Bench.opaque (mkF32Vec 23 7 256)
  vf32Am <- Bench.opaque (mkF32Vec 19 3 32768)
  vf32Bm <- Bench.opaque (mkF32Vec 23 7 32768)
  vf32Ab <- Bench.opaque (mkF32Vec 19 3 1048576)
  vf32Bb <- Bench.opaque (mkF32Vec 23 7 1048576)

  miAs <- Bench.opaque (mkMatInt 13 7 16)
  miBs <- Bench.opaque (mkMatInt 19 3 16)
  miAm <- Bench.opaque (mkMatInt 13 7 128)
  miBm <- Bench.opaque (mkMatInt 19 3 128)
  miAb <- Bench.opaque (mkMatInt 13 7 512)
  miBb <- Bench.opaque (mkMatInt 19 3 512)

  m64As <- Bench.opaque (mkMatF64 13 7 16)
  m64Bs <- Bench.opaque (mkMatF64 19 3 16)
  m64Am <- Bench.opaque (mkMatF64 13 7 128)
  m64Bm <- Bench.opaque (mkMatF64 19 3 128)
  m64Ab <- Bench.opaque (mkMatF64 13 7 512)
  m64Bb <- Bench.opaque (mkMatF64 19 3 512)

  m32As <- Bench.opaque (mkMatF32 13 7 16)
  m32Bs <- Bench.opaque (mkMatF32 19 3 16)
  m32Am <- Bench.opaque (mkMatF32 13 7 128)
  m32Bm <- Bench.opaque (mkMatF32 19 3 128)
  m32Ab <- Bench.opaque (mkMatF32 13 7 512)
  m32Bb <- Bench.opaque (mkMatF32 19 3 512)

  benchCase "dot-int/small" 50 (\_ -> runDotInt diAs diBs)
  benchCase "dot-int/mid" 10 (\_ -> runDotInt diAm diBm)
  benchCase "dot-int/big" 2 (\_ -> runDotInt diAb diBb)

  benchCase "vec-f64/small" 50 (\_ -> runVecF64 vf64As vf64Bs)
  benchCase "vec-f64/mid" 5 (\_ -> runVecF64 vf64Am vf64Bm)
  benchCase "vec-f64/big" 1 (\_ -> runVecF64 vf64Ab vf64Bb)

  benchCase "vec-f32/small" 50 (\_ -> runVecF32 vf32As vf32Bs)
  benchCase "vec-f32/mid" 5 (\_ -> runVecF32 vf32Am vf32Bm)
  benchCase "vec-f32/big" 1 (\_ -> runVecF32 vf32Ab vf32Bb)

  benchCase "matmul-int/small" 20 (\_ -> runMatMulInt miAs miBs 16)
  benchCase "matmul-int/mid" 2 (\_ -> runMatMulInt miAm miBm 128)
  benchCase "matmul-int/big" 1 (\_ -> runMatMulInt miAb miBb 512)

  benchCase "matmul-f64/small" 20 (\_ -> runMatMulF64 m64As m64Bs 16)
  benchCase "matmul-f64/mid" 2 (\_ -> runMatMulF64 m64Am m64Bm 128)
  benchCase "matmul-f64/big" 1 (\_ -> runMatMulF64 m64Ab m64Bb 512)

  benchCase "matmul-f32/small" 20 (\_ -> runMatMulF32 m32As m32Bs 16)
  benchCase "matmul-f32/mid" 2 (\_ -> runMatMulF32 m32Am m32Bm 128)
  benchCase "matmul-f32/big" 1 (\_ -> runMatMulF32 m32Ab m32Bb 512)
