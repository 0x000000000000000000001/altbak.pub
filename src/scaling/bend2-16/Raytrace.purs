-- | Bend 2 benchmark 11: `raytrace` (9-sphere mirror+shadow scene, 2x2 SSAA, opt-in Float32).
-- | small: rows=4,  width=32   -> 38950
-- | big:   rows=12, width=6000 -> 1924309504 (24,576,000 pixels = 98.3M primary rays)
module Scaling.Bend2.Raytrace (runRaytrace, main) where

import Prelude

import Data.Array as Array
import Data.Float32 (Float32)
import Data.Float32 as F32
import Data.Int.Bits (shl)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase)

type Sph = { x :: Float32, y :: Float32, z :: Float32, r :: Float32, kr :: Float32 }
type Hit = { t :: Float32, i :: Int }

f32 :: Number -> Float32
f32 = F32.fromNumber

sphereOf :: Int -> Sph
sphereOf i = case i of
  0 -> { x: f32 0.0,    y: f32 (-10001.0), z: f32 5.0, r: f32 10000.0, kr: f32 0.3 }
  1 -> { x: f32 0.0,    y: f32 0.0,        z: f32 5.0, r: f32 1.0,     kr: f32 0.7 }
  2 -> { x: f32 2.0,    y: f32 0.5,        z: f32 6.0, r: f32 1.0,     kr: f32 0.4 }
  3 -> { x: f32 (-2.0), y: f32 0.5,        z: f32 6.0, r: f32 1.0,     kr: f32 0.4 }
  4 -> { x: f32 1.0,    y: f32 (-0.6),     z: f32 3.5, r: f32 0.4,     kr: f32 0.9 }
  5 -> { x: f32 (-1.0), y: f32 (-0.6),     z: f32 3.5, r: f32 0.4,     kr: f32 0.9 }
  6 -> { x: f32 0.0,    y: f32 1.6,        z: f32 7.0, r: f32 1.2,     kr: f32 0.1 }
  7 -> { x: f32 3.5,    y: f32 0.2,        z: f32 8.0, r: f32 1.0,     kr: f32 0.6 }
  _ -> { x: f32 (-3.5), y: f32 0.2,        z: f32 8.0, r: f32 1.0,     kr: f32 0.6 }

sphereIsect :: Int -> Float32 -> Float32 -> Float32 -> Float32 -> Float32 -> Float32 -> Float32
sphereIsect i ox oy oz dx dy dz =
  let
    s = sphereOf i
    px = F32.sub ox s.x
    py = F32.sub oy s.y
    pz = F32.sub oz s.z
    b = F32.add (F32.add (F32.mul px dx) (F32.mul py dy)) (F32.mul pz dz)
    c = F32.sub (F32.add (F32.add (F32.mul px px) (F32.mul py py)) (F32.mul pz pz)) (F32.mul s.r s.r)
    disc = F32.sub (F32.mul b b) c
    miss = f32 1000000000.0
  in
    if F32.lt disc (f32 0.0) then miss
    else
      let t = F32.sub (F32.sub (f32 0.0) b) (F32.sqrt disc)
      in if F32.lt t (f32 0.001) then miss else t

sceneNearest :: Float32 -> Float32 -> Float32 -> Float32 -> Float32 -> Float32 -> Hit
sceneNearest ox oy oz dx dy dz = go 9 (f32 1000000000.0) 9
  where
  go i bt bi
    | i <= 0 = { t: bt, i: bi }
    | otherwise =
        let
          k = i - 1
          t = sphereIsect k ox oy oz dx dy dz
        in
          if F32.lt t bt then go k t k else go k bt bi

sceneNearestT :: Float32 -> Float32 -> Float32 -> Float32 -> Float32 -> Float32 -> Float32
sceneNearestT ox oy oz dx dy dz = go 9 (f32 1000000000.0)
  where
  go i bt
    | i <= 0 = bt
    | otherwise =
        let
          k = i - 1
          t = sphereIsect k ox oy oz dx dy dz
        in
          if F32.lt t bt then go k t else go k bt

rayTrace :: Int -> Float32 -> Float32 -> Float32 -> Float32 -> Float32 -> Float32 -> Float32 -> Float32 -> Float32
rayTrace dep ox oy oz dx dy dz acc w =
  let h = sceneNearest ox oy oz dx dy dz
  in
    if h.i == 9 then acc
    else
      let
        t = h.t
        s = sphereOf h.i
        hx = F32.add ox (F32.mul t dx)
        hy = F32.add oy (F32.mul t dy)
        hz = F32.add oz (F32.mul t dz)
        nx = F32.div (F32.sub hx s.x) s.r
        ny = F32.div (F32.sub hy s.y) s.r
        nz = F32.div (F32.sub hz s.z) s.r
        lvx = F32.sub (f32 (-3.0)) hx
        lvy = F32.sub (f32 8.0) hy
        lvz = F32.sub (f32 1.0) hz
        ll = F32.sqrt (F32.add (F32.add (F32.mul lvx lvx) (F32.mul lvy lvy)) (F32.mul lvz lvz))
        lx = F32.div lvx ll
        ly = F32.div lvy ll
        lz = F32.div lvz ll
        dotNL = F32.add (F32.add (F32.mul nx lx) (F32.mul ny ly)) (F32.mul nz lz)
        df = if F32.lt dotNL (f32 0.0) then f32 0.0 else dotNL
        eps = f32 0.001
        sox = F32.add hx (F32.mul eps nx)
        soy = F32.add hy (F32.mul eps ny)
        soz = F32.add hz (F32.mul eps nz)
        st = sceneNearestT sox soy soz lx ly lz
        shade = if F32.lt st ll then f32 0.0 else df
        lum = F32.add (f32 0.1) (F32.mul (f32 0.85) shade)
      in
        if dep <= 0 then F32.add acc (F32.mul w lum)
        else
          let
            k2 = F32.mul (f32 2.0) (F32.add (F32.add (F32.mul dx nx) (F32.mul dy ny)) (F32.mul dz nz))
          in
            rayTrace (dep - 1) sox soy soz
              (F32.sub dx (F32.mul k2 nx)) (F32.sub dy (F32.mul k2 ny)) (F32.sub dz (F32.mul k2 nz))
              (F32.add acc (F32.mul (F32.mul w lum) (F32.sub (f32 1.0) s.kr)))
              (F32.mul w s.kr)

raySub :: Float32 -> Float32 -> Float32
raySub fx fy =
  let
    zeroF = f32 0.0
    one = f32 1.0
    dl = F32.sqrt (F32.add (F32.add (F32.mul fx fx) (F32.mul fy fy)) one)
  in
    rayTrace 4 zeroF zeroF zeroF (F32.div fx dl) (F32.div fy dl) (F32.div one dl) zeroF one

pixelRender :: Int -> Int -> Float32 -> Float32 -> Int
pixelRender x y hw hh =
  let
    xf = F32.fromInt x
    yf = F32.fromInt y
    q1 = f32 0.25
    q3 = f32 0.75
    l1 = raySub (F32.div (F32.sub (F32.add xf q1) hw) hw) (F32.div (F32.sub hh (F32.add yf q1)) hw)
    l2 = raySub (F32.div (F32.sub (F32.add xf q3) hw) hw) (F32.div (F32.sub hh (F32.add yf q1)) hw)
    l3 = raySub (F32.div (F32.sub (F32.add xf q1) hw) hw) (F32.div (F32.sub hh (F32.add yf q3)) hw)
    l4 = raySub (F32.div (F32.sub (F32.add xf q3) hw) hw) (F32.div (F32.sub hh (F32.add yf q3)) hw)
    avg = F32.mul (F32.add (F32.add l1 l2) (F32.add l3 l4)) q1
    cl = if F32.lt avg (f32 0.0) then f32 0.0 else if F32.gt avg (f32 1.0) then f32 1.0 else avg
  in
    F32.floorToInt (F32.mul (f32 255.0) cl)

stripRender :: Int -> Int -> Float32 -> Float32 -> Int -> Int
stripRender width stripsPerRow hw hh stripIdx = go x0 0
  where
  y = stripIdx / stripsPerRow
  x0 = (mod stripIdx stripsPerRow) * 64
  xEnd = let e = x0 + 64 in if e < width then e else width
  go x acc
    | x >= xEnd = acc
    | otherwise = go (x + 1) (acc + pixelRender x y hw hh)

runRaytrace :: Int -> Int -> Int
runRaytrace rows width =
  let
    h = shl 1 rows
    hw = F32.fromInt (width / 2)
    hh = F32.fromInt (h / 2)
    stripsPerRow = (width + 63) / 64
    totalStrips = h * stripsPerRow
  in
    Array.foldl (+) 0
      (map (\idx -> stripRender width stripsPerRow hw hh idx) (Array.range 0 (totalStrips - 1)))

main :: Effect Unit
main = do
  benchCase "raytrace/small" 200 (\_ -> runRaytrace 4 32)
  benchCase "raytrace/big" 1 (\_ -> runRaytrace 12 6000)
