-- | Bend 2 benchmark 15: `tree-matmul` (quad-tree recursive block matrix multiply
-- | + Freivalds C*r == A*(B*r) verification over NCHAIN rounds).
-- | small: size=3, blog=2, nchain=3   -> 4292995302
-- | big:   size=7, blog=9, nchain=384 -> 3797651056 (384 rounds of 128x128 quad-tree matmul)
module Scaling.Bend2.TreeMatMul (runTreeMatMul, main) where

import Prelude

import Data.Array as Array
import Data.Int.Bits (and, or, shl, xor)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imul32, imulHash, imulLcgA, imulLcgB, imulLcgC, imulLcgD, umodSmall)

data QMat
  = MLf Int
  | MQd QMat QMat QMat QMat

data QVec
  = VLf Int
  | VBr QVec QVec

matGen :: Int -> Int -> QMat
matGen d s
  | d <= 0 = MLf (umodSmall s 100)
  | otherwise =
      let
        a = matGen (d - 1) (imulLcgA s + 1)
        b = matGen (d - 1) (imulLcgB s + 3)
        c = matGen (d - 1) (imulLcgC s + 5)
        e = matGen (d - 1) (imulLcgD s + 7)
      in
        MQd a b c e

vecGen :: Int -> Int -> QVec
vecGen d s
  | d <= 0 = VLf (umodSmall (imulHash s) 100 + 1)
  | otherwise =
      let
        l = vecGen (d - 1) (imulLcgA s + 1)
        r = vecGen (d - 1) (imulLcgB s + 3)
      in
        VBr l r

matAdd :: QMat -> QMat -> QMat
matAdd a b = case a, b of
  MLf x, MLf y -> MLf (x + y)
  MQd a0 a1 a2 a3, MQd b0 b1 b2 b3 ->
    MQd (matAdd a0 b0) (matAdd a1 b1) (matAdd a2 b2) (matAdd a3 b3)
  _, _ -> MLf 0

matMul :: QMat -> QMat -> QMat
matMul a b = case a, b of
  MLf x, MLf y -> MLf (imul32 x y)
  MQd a0 a1 a2 a3, MQd b0 b1 b2 b3 ->
    MQd
      (matAdd (matMul a0 b0) (matMul a1 b2))
      (matAdd (matMul a0 b1) (matMul a1 b3))
      (matAdd (matMul a2 b0) (matMul a3 b2))
      (matAdd (matMul a2 b1) (matMul a3 b3))
  _, _ -> MLf 0

vecAdd :: QVec -> QVec -> QVec
vecAdd x y = case x, y of
  VLf a, VLf b -> VLf (a + b)
  VBr l0 r0, VBr l1 r1 -> VBr (vecAdd l0 l1) (vecAdd r0 r1)
  _, _ -> VLf 0

matVecMul :: QMat -> QVec -> QVec
matVecMul m v = case m, v of
  MLf x, VLf y -> VLf (imul32 x y)
  MQd a b c d, VBr l h ->
    VBr (vecAdd (matVecMul a l) (matVecMul b h))
        (vecAdd (matVecMul c l) (matVecMul d h))
  _, _ -> VLf 0

matCksum :: QMat -> Int
matCksum m = case m of
  MLf v -> v
  MQd a b c d -> matCksum a + matCksum b + matCksum c + matCksum d

vecDif :: QVec -> QVec -> Int
vecDif x y = case x, y of
  VLf a, VLf b -> xor a b
  VBr l0 r0, VBr l1 r1 -> or (vecDif l0 l1) (vecDif r0 r1)
  _, _ -> 1

roundRun :: Int -> Int -> Int
roundRun d s =
  let
    a = matGen d (s + 1)
    b = matGen d (s + 2)
    r = vecGen d (s + 3)
    c = matMul a b
    k = matCksum c
    t1 = matVecMul c r
    u = matVecMul b r
    t2 = matVecMul a u
    v = vecDif t1 t2
  in
    xor k (imulHash s) + (if v == 0 then 1 else 0)

runTreeMatMul :: Int -> Int -> Int -> Int
runTreeMatMul size blog nchain =
  let
    mm = shl 1 blog - 1
  in
    Array.foldl (+) 0
      (map
        (\i ->
          let pp = and (imulHash i) mm
          in if pp < nchain then roundRun size (imulHash pp) else 0)
        (Array.range 0 mm))

main :: Effect Unit
main = do
  benchCase "tree-matmul/small" 200 (\_ -> runTreeMatMul 3 2 3)
  benchCase "tree-matmul/big" 1 (\_ -> runTreeMatMul 7 9 384)
