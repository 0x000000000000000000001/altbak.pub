-- | Bend 2 benchmark 09: `nbody` (chaotic 3-body ensemble, opt-in IEEE-754 Float32,
-- | Plummer-softened symplectic Euler, 2^(SY+3) seeded systems x ST steps).
-- | small: sy=1,  st=10  -> 53437610
-- | big:   sy=17, st=300 -> 3516450380 (1,048,576 systems x 300 steps)
module Scaling.Bend2.NBody (runNBody, main) where

import Prelude

import Data.Array as Array
import Data.Float32 (Float32)
import Data.Float32 as F32
import Data.Int.Bits (and, shl)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, f32ToU32, imul32, imulHash, ugt, wordPrng)

type NbV2 = { cs :: Int, eb :: Int }

type NbHs =
  { h0 :: Int, h1 :: Int, h2 :: Int, h3 :: Int
  , h4 :: Int, h5 :: Int, h6 :: Int, h7 :: Int
  , cs :: Int
  }

zeroNbHs :: NbHs
zeroNbHs = { h0: 0, h1: 0, h2: 0, h3: 0, h4: 0, h5: 0, h6: 0, h7: 0, cs: 0 }

f32 :: Number -> Float32
f32 = F32.fromNumber

loop3
  :: Int
  -> Float32 -> Float32 -> Float32
  -> Float32 -> Float32 -> Float32
  -> Float32 -> Float32 -> Float32
  -> Float32 -> Float32 -> Float32
  -> Float32 -> Float32 -> Float32
  -> Float32 -> Float32 -> Float32
  -> Float32 -> Float32 -> Float32
  -> NbV2
loop3 s0 x00 y00 z00 x10 y10 z10 x20 y20 z20 vx00 vy00 vz00 vx10 vy10 vz10 vx20 vy20 vz20 m0 m1 m2 =
  go s0 x00 y00 z00 x10 y10 z10 x20 y20 z20 vx00 vy00 vz00 vx10 vy10 vz10 vx20 vy20 vz20
  where
  dt = f32 0.001
  soft = f32 0.05
  one = f32 1.0
  half = f32 0.5
  zeroF = f32 0.0
  eight = f32 8.0
  scale64k = f32 65536.0

  go s x0 y0 z0 x1 y1 z1 x2 y2 z2 vx0 vy0 vz0 vx1 vy1 vz1 vx2 vy2 vz2
    | s <= 0 =
        let
          s0' = F32.add (F32.mul vx0 vx0) (F32.add (F32.mul vy0 vy0) (F32.mul vz0 vz0))
          s1' = F32.add (F32.mul vx1 vx1) (F32.add (F32.mul vy1 vy1) (F32.mul vz1 vz1))
          s2' = F32.add (F32.mul vx2 vx2) (F32.add (F32.mul vy2 vy2) (F32.mul vz2 vz2))
          k0 = F32.mul (F32.mul half m0) s0'
          k1 = F32.mul (F32.mul half m1) s1'
          k2 = F32.mul (F32.mul half m2) s2'
          ke = F32.add k0 (F32.add k1 k2)
          ax = F32.sub x1 x0
          ay = F32.sub y1 y0
          az = F32.sub z1 z0
          da = F32.add (F32.add (F32.mul ax ax) (F32.add (F32.mul ay ay) (F32.mul az az))) soft
          bx = F32.sub x2 x0
          by = F32.sub y2 y0
          bz = F32.sub z2 z0
          db = F32.add (F32.add (F32.mul bx bx) (F32.add (F32.mul by by) (F32.mul bz bz))) soft
          cx = F32.sub x2 x1
          cy = F32.sub y2 y1
          cz = F32.sub z2 z1
          dc = F32.add (F32.add (F32.mul cx cx) (F32.add (F32.mul cy cy) (F32.mul cz cz))) soft
          pa = F32.div (F32.mul m0 m1) (F32.sqrt da)
          pb = F32.div (F32.mul m0 m2) (F32.sqrt db)
          pc = F32.div (F32.mul m1 m2) (F32.sqrt dc)
          pe = F32.add pa (F32.add pb pc)
          e = F32.sub ke pe
          nb = f32ToU32 (F32.sub zeroF e)
          eb = if ugt nb 7 then 7 else nb
          w0 = f32ToU32 (F32.mul (F32.add x0 eight) scale64k) * 31 + f32ToU32 (F32.mul (F32.add y0 eight) scale64k)
          w1 = f32ToU32 (F32.mul (F32.add x1 eight) scale64k) * 31 + f32ToU32 (F32.mul (F32.add y1 eight) scale64k)
          w2 = f32ToU32 (F32.mul (F32.add x2 eight) scale64k) * 31 + f32ToU32 (F32.mul (F32.add y2 eight) scale64k)
          w3 = f32ToU32 (F32.mul (F32.add z0 eight) scale64k) * 31 + f32ToU32 (F32.mul (F32.add z1 eight) scale64k)
          w4 = imulHash w0 + w1
          w5 = imulHash w4 + w2
          w6 = imulHash w5 + w3
          cs = imulHash w6 + f32ToU32 (F32.mul (F32.add z2 eight) scale64k)
        in
          { cs, eb }
    | otherwise =
        let
          ax = F32.sub x1 x0
          ay = F32.sub y1 y0
          az = F32.sub z1 z0
          da = F32.add (F32.add (F32.mul ax ax) (F32.add (F32.mul ay ay) (F32.mul az az))) soft
          ia = F32.div one (F32.sqrt da)
          i3a = F32.mul (F32.mul ia ia) ia
          qax = F32.mul ax i3a
          qay = F32.mul ay i3a
          qaz = F32.mul az i3a
          bx = F32.sub x2 x0
          by = F32.sub y2 y0
          bz = F32.sub z2 z0
          db = F32.add (F32.add (F32.mul bx bx) (F32.add (F32.mul by by) (F32.mul bz bz))) soft
          ib = F32.div one (F32.sqrt db)
          i3b = F32.mul (F32.mul ib ib) ib
          qbx = F32.mul bx i3b
          qby = F32.mul by i3b
          qbz = F32.mul bz i3b
          cx = F32.sub x2 x1
          cy = F32.sub y2 y1
          cz = F32.sub z2 z1
          dc = F32.add (F32.add (F32.mul cx cx) (F32.add (F32.mul cy cy) (F32.mul cz cz))) soft
          ic = F32.div one (F32.sqrt dc)
          i3c = F32.mul (F32.mul ic ic) ic
          qcx = F32.mul cx i3c
          qcy = F32.mul cy i3c
          qcz = F32.mul cz i3c
          nvx0 = F32.add vx0 (F32.mul (F32.add (F32.mul qax m1) (F32.mul qbx m2)) dt)
          nvy0 = F32.add vy0 (F32.mul (F32.add (F32.mul qay m1) (F32.mul qby m2)) dt)
          nvz0 = F32.add vz0 (F32.mul (F32.add (F32.mul qaz m1) (F32.mul qbz m2)) dt)
          nvx1 = F32.add vx1 (F32.mul (F32.sub (F32.mul qcx m2) (F32.mul qax m0)) dt)
          nvy1 = F32.add vy1 (F32.mul (F32.sub (F32.mul qcy m2) (F32.mul qay m0)) dt)
          nvz1 = F32.add vz1 (F32.mul (F32.sub (F32.mul qcz m2) (F32.mul qaz m0)) dt)
          nvx2 = F32.sub vx2 (F32.mul (F32.add (F32.mul qbx m0) (F32.mul qcx m1)) dt)
          nvy2 = F32.sub vy2 (F32.mul (F32.add (F32.mul qby m0) (F32.mul qcy m1)) dt)
          nvz2 = F32.sub vz2 (F32.mul (F32.add (F32.mul qbz m0) (F32.mul qcz m1)) dt)
        in
          go (s - 1)
            (F32.add x0 (F32.mul nvx0 dt)) (F32.add y0 (F32.mul nvy0 dt)) (F32.add z0 (F32.mul nvz0 dt))
            (F32.add x1 (F32.mul nvx1 dt)) (F32.add y1 (F32.mul nvy1 dt)) (F32.add z1 (F32.mul nvz1 dt))
            (F32.add x2 (F32.mul nvx2 dt)) (F32.add y2 (F32.mul nvy2 dt)) (F32.add z2 (F32.mul nvz2 dt))
            nvx0 nvy0 nvz0 nvx1 nvy1 nvz1 nvx2 nvy2 nvz2

simSystem :: Int -> Int -> NbV2
simSystem sd st =
  let
    base = sd * 12
    a1 = wordPrng (imulHash (base + 1))
    a2 = wordPrng (imulHash (base + 2))
    a3 = wordPrng (imulHash (base + 3))
    a4 = wordPrng (imulHash (base + 4))
    b1 = wordPrng (imulHash (base + 5))
    b2 = wordPrng (imulHash (base + 6))
    b3 = wordPrng (imulHash (base + 7))
    b4 = wordPrng (imulHash (base + 8))
    c1 = wordPrng (imulHash (base + 9))
    c2 = wordPrng (imulHash (base + 10))
    c3 = wordPrng (imulHash (base + 11))
    c4 = wordPrng (imulHash (base + 12))
    s32k = f32 32768.0
    s64k = f32 65536.0
    one = f32 1.0
    half = f32 0.5
    p1 = f32 0.1
    zeroF = f32 0.0
    x0 = F32.sub (F32.div (F32.fromInt (and a1 65535)) s32k) one
    y0 = F32.sub (F32.div (F32.fromInt (and a2 65535)) s32k) one
    z0 = F32.sub (F32.div (F32.fromInt (and a3 65535)) s32k) one
    m0 = F32.add (F32.div (F32.fromInt (and a4 65535)) s64k) half
    x1 = F32.sub (F32.div (F32.fromInt (and b1 65535)) s32k) one
    y1 = F32.sub (F32.div (F32.fromInt (and b2 65535)) s32k) one
    z1 = F32.sub (F32.div (F32.fromInt (and b3 65535)) s32k) one
    m1 = F32.add (F32.div (F32.fromInt (and b4 65535)) s64k) half
    x2 = F32.sub (F32.div (F32.fromInt (and c1 65535)) s32k) one
    y2 = F32.sub (F32.div (F32.fromInt (and c2 65535)) s32k) one
    z2 = F32.sub (F32.div (F32.fromInt (and c3 65535)) s32k) one
    m2 = F32.add (F32.div (F32.fromInt (and c4 65535)) s64k) half
    vx0 = F32.mul y0 p1
    vy0 = F32.sub zeroF (F32.mul x0 p1)
    vx1 = F32.mul y1 p1
    vy1 = F32.sub zeroF (F32.mul x1 p1)
    vx2 = F32.mul y2 p1
    vy2 = F32.sub zeroF (F32.mul x2 p1)
  in
    loop3 st x0 y0 z0 x1 y1 z1 x2 y2 z2 vx0 vy0 zeroF vx1 vy1 zeroF vx2 vy2 zeroF m0 m1 m2

nbChunk :: Int -> Int -> NbHs
nbChunk st chunkIdx = go 8 (shl chunkIdx 3) 0 0 0 0 0 0 0 0 0
  where
  go j base h0 h1 h2 h3 h4 h5 h6 h7 cs
    | j <= 0 = { h0, h1, h2, h3, h4, h5, h6, h7, cs }
    | otherwise =
        let
          p = j - 1
          sy = base + p
          w = simSystem sy st
          bb = w.eb
        in
          go p base
            (h0 + if bb == 0 then 1 else 0)
            (h1 + if bb == 1 then 1 else 0)
            (h2 + if bb == 2 then 1 else 0)
            (h3 + if bb == 3 then 1 else 0)
            (h4 + if bb == 4 then 1 else 0)
            (h5 + if bb == 5 then 1 else 0)
            (h6 + if bb == 6 then 1 else 0)
            (h7 + if bb == 7 then 1 else 0)
            (cs + imul32 w.cs (imulHash sy + 1))

runNBody :: Int -> Int -> Int
runNBody sy st =
  let
    nChunks = shl 1 sy
    t = Array.foldl
      (\acc c ->
        let x = nbChunk st c
        in
          { h0: acc.h0 + x.h0, h1: acc.h1 + x.h1, h2: acc.h2 + x.h2, h3: acc.h3 + x.h3
          , h4: acc.h4 + x.h4, h5: acc.h5 + x.h5, h6: acc.h6 + x.h6, h7: acc.h7 + x.h7
          , cs: acc.cs + x.cs
          })
      zeroNbHs
      (Array.range 0 (nChunks - 1))
    g1 = imulHash t.h0 + t.h1
    g2 = imulHash g1 + t.h2
    g3 = imulHash g2 + t.h3
    g4 = imulHash g3 + t.h4
    g5 = imulHash g4 + t.h5
    g6 = imulHash g5 + t.h6
    g7 = imulHash g6 + t.h7
  in
    imulHash g7 + t.cs

main :: Effect Unit
main = do
  benchCase "nbody/small" 500 (\_ -> runNBody 1 10)
  benchCase "nbody/big" 1 (\_ -> runNBody 17 300)
