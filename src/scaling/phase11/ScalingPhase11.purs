-- | Phase 11 scaling benchmark: Honest GPU FP & Hardware Portability.
-- | 100% pure PureScript (0 GPU/backend imports, 0 foreign imports in benchmark).
-- | Exercises:
-- |   1. nbody    : O(N^2) FP32 3D softened gravity (dynamic LetRec trip count + Array Float32 caps)
-- |   2. raytrace : FP32 sphere raytracer (map range + Array Float32 spheres -> Array Int)
-- |   3. kmeans   : FP32 2D nearest-centroid assignment (map range + Array Float32 points & centroids)
-- |   4. matmul32 : FP32 matrix multiplication (64x64 register-tiled GPU MatMul)
-- |   5. f64-heavy: exact IEEE-754 Number (f64) loop (SHADER_F64 gated -> 0 GPU on Apple Silicon,
-- |                 14c CPU NEON + exact NaN/-0.0/+Inf/-Inf witness)
module ScalingPhase11 where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Float32 (Float32)
import Data.Float32 as F32
import Data.Int (toNumber, trunc)
import Data.Maybe (fromMaybe)
import Data.Number as Num
import Effect (Effect)
import Effect.Console (error, log)

f32 :: Number -> Float32
f32 = F32.fromNumber

f32i :: Int -> Float32
f32i = F32.fromInt

-- ============================================================================
-- 1. N-body 3D softened gravitational acceleration (Array Float32, O(N^2))
--    small: N = 512, mid: N = 2048, big: N = 16384
-- ============================================================================

nbodyForceX :: Array Float32 -> Array Float32 -> Array Float32 -> Int -> Float32
nbodyForceX px py pz i = go 0 (f32i 0)
  where
  xi = fromMaybe (f32i 0) (Array.index px i)
  yi = fromMaybe (f32i 0) (Array.index py i)
  zi = fromMaybe (f32i 0) (Array.index pz i)
  n = Array.length px
  eps = f32 0.0625
  go j acc
    | j >= n = acc
    | otherwise =
        let
          dx = F32.sub (fromMaybe (f32i 0) (Array.index px j)) xi
          dy = F32.sub (fromMaybe (f32i 0) (Array.index py j)) yi
          dz = F32.sub (fromMaybe (f32i 0) (Array.index pz j)) zi
          d2 = F32.add (F32.add (F32.add (F32.mul dx dx) (F32.mul dy dy)) (F32.mul dz dz)) eps
          invD = F32.div (f32 1.0) (F32.mul d2 (F32.sqrt d2))
        in
          go (j + 1) (F32.add acc (F32.mul dx invD))

runNbody :: Array Float32 -> Array Float32 -> Array Float32 -> Number
runNbody px py pz =
  let
    n = Array.length px
    fx = map (\i -> nbodyForceX px py pz i) (Array.range 0 (n - 1))
    total = Array.foldl (\acc v -> acc + F32.toNumber (F32.abs v)) 0.0 fx
  in
    total / toNumber n

-- ============================================================================
-- 2. FP32 Sphere Raytracer (map range + packed Array Float32 spheres -> Array Int)
--    small: 128x128, mid: 512x512, big: 1024x1024 (32 spheres)
-- ============================================================================

raytracePixel :: Array Float32 -> Int -> Int -> Int
raytracePixel spheres size idx =
  let
    px = mod idx size
    py = idx / size
    invS = F32.div (f32 2.0) (f32i size)
    dx0 = F32.sub (F32.mul (f32i px) invS) (f32 1.0)
    dy0 = F32.sub (F32.mul (f32i py) invS) (f32 1.0)
    dz0 = f32 (-1.5)
    invLen = F32.div (f32 1.0) (F32.sqrt (F32.add (F32.add (F32.mul dx0 dx0) (F32.mul dy0 dy0)) (F32.mul dz0 dz0)))
    dx = F32.mul dx0 invLen
    dy = F32.mul dy0 invLen
    dz = F32.mul dz0 invLen
    nSph = Array.length spheres / 4
  in
    go 0 (f32 10000.0) (f32i 0) dx dy dz nSph
  where
  go s bestT bestShade dx dy dz nSph
    | s >= nSph = F32.floorToInt (F32.mul bestShade (f32 255.0))
    | otherwise =
        let
          base = s * 4
          cx = fromMaybe (f32i 0) (Array.index spheres base)
          cy = fromMaybe (f32i 0) (Array.index spheres (base + 1))
          cz = fromMaybe (f32i 0) (Array.index spheres (base + 2))
          rad = fromMaybe (f32i 0) (Array.index spheres (base + 3))
          -- Ray origin at (0, 0, 2.0)
          ox = F32.negate cx
          oy = F32.negate cy
          oz = F32.sub (f32 2.0) cz
          b = F32.add (F32.add (F32.mul ox dx) (F32.mul oy dy)) (F32.mul oz dz)
          c = F32.sub (F32.add (F32.add (F32.mul ox ox) (F32.mul oy oy)) (F32.mul oz oz)) (F32.mul rad rad)
          disc = F32.sub (F32.mul b b) c
        in
          if F32.gt disc (f32i 0) then
            let t = F32.sub (F32.negate b) (F32.sqrt disc)
            in if F32.gt t (f32 0.01) && F32.lt t bestT then
                 let
                   hx = F32.mul dx t
                   hy = F32.mul dy t
                   hz = F32.add (f32 2.0) (F32.mul dz t)
                   nx = F32.div (F32.sub hx cx) rad
                   ny = F32.div (F32.sub hy cy) rad
                   nz = F32.div (F32.sub hz cz) rad
                   ndotl = F32.max (f32 0.05) (F32.add (F32.add (F32.mul nx (f32 0.577)) (F32.mul ny (f32 0.577))) (F32.mul nz (f32 0.577)))
                 in go (s + 1) t ndotl dx dy dz nSph
               else go (s + 1) bestT bestShade dx dy dz nSph
          else go (s + 1) bestT bestShade dx dy dz nSph

runRaytrace :: Array Float32 -> Int -> Int
runRaytrace spheres size =
  let
    nPix = size * size
    img = map (\idx -> raytracePixel spheres size idx) (Array.range 0 (nPix - 1))
  in
    Array.foldl (+) 0 img

-- ============================================================================
-- 3. FP32 K-means 2D assignment (exact binary fractions, bit-exact CPU === GPU)
--    small: 4096 x 64, mid: 65536 x 64, big: 262144 x 64
-- ============================================================================

kmeansAssign :: Array Float32 -> Array Float32 -> Array Float32 -> Array Float32 -> Int -> Int
kmeansAssign px py cx cy i =
  let
    xi = fromMaybe (f32i 0) (Array.index px i)
    yi = fromMaybe (f32i 0) (Array.index py i)
    k = Array.length cx
  in
    go 0 0 (f32 1000000.0) xi yi k
  where
  go c bestIdx bestDist xi yi k
    | c >= k = bestIdx
    | otherwise =
        let
          dx = F32.sub xi (fromMaybe (f32i 0) (Array.index cx c))
          dy = F32.sub yi (fromMaybe (f32i 0) (Array.index cy c))
          d2 = F32.add (F32.mul dx dx) (F32.mul dy dy)
        in
          if F32.lt d2 bestDist then go (c + 1) c d2 xi yi k
          else go (c + 1) bestIdx bestDist xi yi k

runKmeans :: Array Float32 -> Array Float32 -> Array Float32 -> Array Float32 -> Int
runKmeans px py cx cy =
  let
    n = Array.length px
    labels = map (\i -> kmeansAssign px py cx cy i) (Array.range 0 (n - 1))
  in
    Array.foldl (+) 0 labels + n

-- ============================================================================
-- 4. FP32 64x64 register-tiled MatMul (exact binary fractions, bit-exact)
--    small: 64x64, mid: 256x256, big: 1024x1024
-- ============================================================================

matMulCellF32 :: Array Float32 -> Array Float32 -> Int -> Int -> Float32
matMulCellF32 a b n idx = go 0 (f32i 0)
  where
  row = idx / n
  col = mod idx n
  go k acc
    | k >= n = acc
    | otherwise =
        let
          av = fromMaybe (f32i 0) (Array.index a (row * n + k))
          bv = fromMaybe (f32i 0) (Array.index b (k * n + col))
        in
          go (k + 1) (F32.add acc (F32.mul av bv))

matMulF32 :: Array Float32 -> Array Float32 -> Int -> Array Float32
matMulF32 a b n =
  map (\idx -> matMulCellF32 a b n idx) (Array.range 0 (n * n - 1))

runMatMul32 :: Array Float32 -> Array Float32 -> Int -> Int
runMatMul32 a b n =
  let
    c = matMulF32 a b n
    s = Array.foldl (\acc x -> acc + F32.toNumber x) 0.0 c
  in
    trunc (s * 16.0)

-- ============================================================================
-- 5. Heavy Number (f64) SHADER_F64-gated witness + IEEE-754 edge check
--    small: 100, mid: 10000, big: 500000
-- ============================================================================

f64HeavyStep :: Number -> Number
f64HeavyStep x0 = go 32 x0
  where
  go n x
    | n <= 0 = x
    | otherwise = go (n - 1) (x * 0.5 + (x0 + 0.5) / (x + 1.25))

runF64Heavy :: Array Number -> Int
runF64Heavy xs =
  let
    ys = map f64HeavyStep xs
    -- Verify IEEE-754 special values never degrade
    edgeIn = [ Num.nan, (-0.0), Num.infinity, (-Num.infinity) ]
    edgeOut = map f64HeavyStep edgeIn
    e0 = fromMaybe 0.0 (Array.index edgeOut 0)
    e1 = fromMaybe 1.0 (Array.index edgeOut 1)
    e2 = fromMaybe 0.0 (Array.index edgeOut 2)
    e3 = fromMaybe 0.0 (Array.index edgeOut 3)
    edgeFlag =
      (if Num.isNaN e0 then 1 else 0)
        + (if Num.isFinite e1 then 2 else 0)
        + (if Num.isNaN e2 then 4 else 0)
        + (if Num.isNaN e3 then 8 else 0)
    s = Array.foldl (+) 0.0 ys
    avg = s / toNumber (Array.length xs)
  in
    trunc (avg * 100000000.0) + edgeFlag

-- ============================================================================
-- Benchmark harness (matches altbak.pub protocol)
-- ============================================================================

benchCase :: forall a. String -> Int -> (Unit -> a) -> (a -> String) -> Effect Unit
benchCase label iters fn fmt = do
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
  log $ label <> "|" <> fmt first <> "|" <> show us

fmtNum4 :: Number -> String
fmtNum4 x = show (toNumber (trunc (x * 10000.0)) / 10000.0)

main :: Effect Unit
main = do
  -- Deterministic FP32 inputs
  let mkCoord scale off n = map (\i -> f32 ((toNumber (mod (i * 37 + off) 251) - 125.0) * scale)) (Array.range 0 (n - 1))
  let pxS = mkCoord 0.0625 11 512
  let pyS = mkCoord 0.0625 23 512
  let pzS = mkCoord 0.0625 41 512
  let pxM = mkCoord 0.0625 11 2048
  let pyM = mkCoord 0.0625 23 2048
  let pzM = mkCoord 0.0625 41 2048
  let pxB = mkCoord 0.0625 11 16384
  let pyB = mkCoord 0.0625 23 16384
  let pzB = mkCoord 0.0625 41 16384

  -- 32 spheres: [cx, cy, cz, radius] x 32
  let spheres = map (\i ->
        let s = i / 4
            c = mod i 4
        in case c of
          0 -> f32 ((toNumber (mod (s * 7 + 3) 13) - 6.0) * 0.25)
          1 -> f32 ((toNumber (mod (s * 5 + 1) 11) - 5.0) * 0.25)
          2 -> f32 ((-1.5) - toNumber (mod s 7) * 0.5)
          _ -> f32 (0.25 + toNumber (mod s 4) * 0.0625)
      ) (Array.range 0 (32 * 4 - 1))

  -- K-means points (exact binary fractions) & centroids (64 small/mid, 256 big)
  let mkPts off n = map (\i -> f32 (toNumber (mod (i * 19 + off) 64) * 0.25 - 8.0)) (Array.range 0 (n - 1))
  let kmPxS = mkPts 5 4096
  let kmPyS = mkPts 17 4096
  let kmPxM = mkPts 5 65536
  let kmPyM = mkPts 17 65536
  let kmPxB = mkPts 5 262144
  let kmPyB = mkPts 17 262144
  let mkCentroids k =
        { cx: map (\c -> f32 (toNumber (mod (c * 13 + 3) 64) * 0.25 - 8.0)) (Array.range 0 (k - 1))
        , cy: map (\c -> f32 (toNumber (mod (c * 29 + 7) 64) * 0.25 - 8.0)) (Array.range 0 (k - 1))
        }
  let kmC64 = mkCentroids 64
  let kmC256 = mkCentroids 256

  -- FP32 MatMul matrices (exact binary fractions)
  let mkMat off n = map (\i -> f32 (toNumber (mod (i + off) 9 - 4) * 0.25)) (Array.range 0 (n * n - 1))
  let maS = mkMat 1 64
  let mbS = mkMat 3 64
  let maM = mkMat 1 256
  let mbM = mkMat 3 256
  let maB = mkMat 1 1024
  let mbB = mkMat 3 1024

  -- Heavy f64 witness inputs
  let mkWave n = map (\i -> toNumber (mod i 997) / 997.0) (Array.range 0 (n - 1))
  let f100 = mkWave 100
  let f10k = mkWave 10000
  let f500k = mkWave 500000

  benchCase "nbody/small" 5 (\_ -> runNbody pxS pyS pzS) fmtNum4
  benchCase "nbody/mid" 2 (\_ -> runNbody pxM pyM pzM) fmtNum4
  benchCase "nbody/big" 1 (\_ -> runNbody pxB pyB pzB) fmtNum4

  benchCase "raytrace/small" 10 (\_ -> runRaytrace spheres 128) show
  benchCase "raytrace/mid" 3 (\_ -> runRaytrace spheres 512) show
  benchCase "raytrace/big" 1 (\_ -> runRaytrace spheres 1024) show

  benchCase "kmeans/small" 20 (\_ -> runKmeans kmPxS kmPyS kmC64.cx kmC64.cy) show
  benchCase "kmeans/mid" 5 (\_ -> runKmeans kmPxM kmPyM kmC64.cx kmC64.cy) show
  benchCase "kmeans/big" 2 (\_ -> runKmeans kmPxB kmPyB kmC256.cx kmC256.cy) show

  benchCase "matmul32/small" 20 (\_ -> runMatMul32 maS mbS 64) show
  benchCase "matmul32/mid" 3 (\_ -> runMatMul32 maM mbM 256) show
  benchCase "matmul32/big" 1 (\_ -> runMatMul32 maB mbB 1024) show

  benchCase "f64-heavy/small" 200 (\_ -> runF64Heavy f100) show
  benchCase "f64-heavy/mid" 20 (\_ -> runF64Heavy f10k) show
  benchCase "f64-heavy/big" 3 (\_ -> runF64Heavy f500k) show
