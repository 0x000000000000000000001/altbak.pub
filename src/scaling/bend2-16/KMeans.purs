-- | Bend 2 benchmark 05: `kmeans` (2^B restarts x ROUNDS Lloyd iterations x 2^D 2D points, 8 centroids).
-- | small: b=1, r=2,  d=8  -> 4021637735
-- | big:   b=6, r=20, d=19 -> 1616398086 (64 restarts x 20 iters x 524,288 points)
module Scaling.Bend2.KMeans (runKMeans, main) where

import Prelude

import Data.Array as Array
import Data.Int.Bits (and, or, shl, zshr)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imulHash, ult, wordPrng)

type Centroids =
  { c0 :: Int, c1 :: Int, c2 :: Int, c3 :: Int
  , c4 :: Int, c5 :: Int, c6 :: Int, c7 :: Int
  }

type KmAcc =
  { s0x :: Int, s0y :: Int, s0n :: Int
  , s1x :: Int, s1y :: Int, s1n :: Int
  , s2x :: Int, s2y :: Int, s2n :: Int
  , s3x :: Int, s3y :: Int, s3n :: Int
  , s4x :: Int, s4y :: Int, s4n :: Int
  , s5x :: Int, s5y :: Int, s5n :: Int
  , s6x :: Int, s6y :: Int, s6n :: Int
  , s7x :: Int, s7y :: Int, s7n :: Int
  }

zeroKmAcc :: KmAcc
zeroKmAcc =
  { s0x: 0, s0y: 0, s0n: 0
  , s1x: 0, s1y: 0, s1n: 0
  , s2x: 0, s2y: 0, s2n: 0
  , s3x: 0, s3y: 0, s3n: 0
  , s4x: 0, s4y: 0, s4n: 0
  , s5x: 0, s5y: 0, s5n: 0
  , s6x: 0, s6y: 0, s6n: 0
  , s7x: 0, s7y: 0, s7n: 0
  }

minU32 :: Int -> Int -> Int
minU32 a b = if ult a b then a else b

distKey :: Int -> Int -> Int -> Int -> Int
distKey x y c k =
  let
    cx = and c 65535
    cy = zshr c 16
    dx = if x < cx then cx - x else x - cx
    dy = if y < cy then cy - y else y - cy
  in
    or (shl (dx * dx + dy * dy) 3) k

kmChunk :: Int -> Int -> Int -> Int -> Int -> Int -> Int -> Int -> Int -> KmAcc
kmChunk c0 c1 c2 c3 c4 c5 c6 c7 chunkIdx =
  go 64 (shl chunkIdx 6)
    0 0 0  0 0 0  0 0 0  0 0 0
    0 0 0  0 0 0  0 0 0  0 0 0
  where
  go j base
    s0x s0y s0n  s1x s1y s1n  s2x s2y s2n  s3x s3y s3n
    s4x s4y s4n  s5x s5y s5n  s6x s6y s6n  s7x s7y s7n
    | j <= 0 =
        { s0x, s0y, s0n, s1x, s1y, s1n, s2x, s2y, s2n, s3x, s3y, s3n
        , s4x, s4y, s4n, s5x, s5y, s5n, s6x, s6y, s6n, s7x, s7y, s7n
        }
    | otherwise =
        let
          hh = wordPrng (imulHash (base + j))
          xx = and hh 1023
          yy = and (zshr hh 16) 1023
          bk = and
            (minU32
              (minU32 (minU32 (distKey xx yy c0 0) (distKey xx yy c1 1))
                      (minU32 (distKey xx yy c2 2) (distKey xx yy c3 3)))
              (minU32 (minU32 (distKey xx yy c4 4) (distKey xx yy c5 5))
                      (minU32 (distKey xx yy c6 6) (distKey xx yy c7 7))))
            7
          m0 = if bk == 0 then 1 else 0
          m1 = if bk == 1 then 1 else 0
          m2 = if bk == 2 then 1 else 0
          m3 = if bk == 3 then 1 else 0
          m4 = if bk == 4 then 1 else 0
          m5 = if bk == 5 then 1 else 0
          m6 = if bk == 6 then 1 else 0
          m7 = if bk == 7 then 1 else 0
        in
          go (j - 1) base
            (s0x + m0 * xx) (s0y + m0 * yy) (s0n + m0)
            (s1x + m1 * xx) (s1y + m1 * yy) (s1n + m1)
            (s2x + m2 * xx) (s2y + m2 * yy) (s2n + m2)
            (s3x + m3 * xx) (s3y + m3 * yy) (s3n + m3)
            (s4x + m4 * xx) (s4y + m4 * yy) (s4n + m4)
            (s5x + m5 * xx) (s5y + m5 * yy) (s5n + m5)
            (s6x + m6 * xx) (s6y + m6 * yy) (s6n + m6)
            (s7x + m7 * xx) (s7y + m7 * yy) (s7n + m7)

addAcc :: KmAcc -> KmAcc -> KmAcc
addAcc a b =
  { s0x: a.s0x + b.s0x, s0y: a.s0y + b.s0y, s0n: a.s0n + b.s0n
  , s1x: a.s1x + b.s1x, s1y: a.s1y + b.s1y, s1n: a.s1n + b.s1n
  , s2x: a.s2x + b.s2x, s2y: a.s2y + b.s2y, s2n: a.s2n + b.s2n
  , s3x: a.s3x + b.s3x, s3y: a.s3y + b.s3y, s3n: a.s3n + b.s3n
  , s4x: a.s4x + b.s4x, s4y: a.s4y + b.s4y, s4n: a.s4n + b.s4n
  , s5x: a.s5x + b.s5x, s5y: a.s5y + b.s5y, s5n: a.s5n + b.s5n
  , s6x: a.s6x + b.s6x, s6y: a.s6y + b.s6y, s6n: a.s6n + b.s6n
  , s7x: a.s7x + b.s7x, s7y: a.s7y + b.s7y, s7n: a.s7n + b.s7n
  }

cnew :: Int -> Int -> Int -> Int -> Int
cnew sx sy sn old =
  if sn == 0 then old
  else or (sx / sn) (shl (sy / sn) 16)

kmStep :: Int -> Centroids -> Centroids
kmStep d cs =
  let
    nChunks = shl 1 (d - 6)
    c0 = cs.c0
    c1 = cs.c1
    c2 = cs.c2
    c3 = cs.c3
    c4 = cs.c4
    c5 = cs.c5
    c6 = cs.c6
    c7 = cs.c7
    tot = Array.foldl
      (\acc idx -> addAcc acc (kmChunk c0 c1 c2 c3 c4 c5 c6 c7 idx))
      zeroKmAcc
      (Array.range 0 (nChunks - 1))
  in
    { c0: cnew tot.s0x tot.s0y tot.s0n c0
    , c1: cnew tot.s1x tot.s1y tot.s1n c1
    , c2: cnew tot.s2x tot.s2y tot.s2n c2
    , c3: cnew tot.s3x tot.s3y tot.s3n c3
    , c4: cnew tot.s4x tot.s4y tot.s4n c4
    , c5: cnew tot.s5x tot.s5y tot.s5n c5
    , c6: cnew tot.s6x tot.s6y tot.s6n c6
    , c7: cnew tot.s7x tot.s7y tot.s7n c7
    }

cini :: Int -> Int
cini k =
  let hh = wordPrng (12345 + k)
  in or (and hh 1023) (shl (and (zshr hh 16) 1023) 16)

kmLoop :: Int -> Int -> Centroids -> Int
kmLoop rounds d cs
  | rounds <= 0 =
      let
        m1 = imulHash cs.c0 + cs.c1
        m2 = imulHash m1 + cs.c2
        m3 = imulHash m2 + cs.c3
        m4 = imulHash m3 + cs.c4
        m5 = imulHash m4 + cs.c5
        m6 = imulHash m5 + cs.c6
      in
        imulHash m6 + cs.c7
  | otherwise = kmLoop (rounds - 1) d (kmStep d cs)

kmRestart :: Int -> Int -> Int -> Int
kmRestart rounds d r =
  let rr = r * 8
  in kmLoop rounds d
      { c0: cini (rr + 1), c1: cini (rr + 2), c2: cini (rr + 3), c3: cini (rr + 4)
      , c4: cini (rr + 5), c5: cini (rr + 6), c6: cini (rr + 7), c7: cini (rr + 8)
      }

runKMeans :: Int -> Int -> Int -> Int
runKMeans b rounds d =
  Array.foldl (+) 0 (map (\r -> kmRestart rounds d r) (Array.range 0 (shl 1 b - 1)))

main :: Effect Unit
main = do
  benchCase "kmeans/small" 200 (\_ -> runKMeans 1 2 8)
  benchCase "kmeans/big" 1 (\_ -> runKMeans 6 20 19)
