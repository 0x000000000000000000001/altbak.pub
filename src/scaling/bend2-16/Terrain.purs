-- | Bend 2 benchmark 13: `terrain` (2^SIZE procedural 64x64 heightmap tiles,
-- | value noise + EPASS Gauss-Seidel relaxation sweeps + 64-bin histogram).
-- | small: size=2,  epass=2 -> 996862201
-- | big:   size=16, epass=5 -> 2572468224 (65,536 tiles x 4,096 cells x 5 sweeps)
module Scaling.Bend2.Terrain (runTerrain, main) where

import Prelude

import Control.Monad.ST as ST
import Control.Monad.ST.Ref as STRef
import Data.Array as Array
import Data.Array.ST as STArray
import Data.Int.Bits (and, shl, xor, zshr)
import Data.Maybe (fromMaybe)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imulHash, imulSalt, wordPrng)

latticeHash :: Int -> Int -> Int
latticeHash gx gz =
  and (wordPrng (xor (imulHash gx) (imulSalt gz))) 255

terrainGround :: Int -> Int -> Int
terrainGround x z =
  let
    gx = and (zshr x 8) 63
    gz = and (zshr z 8) 63
    fx = and x 255
    fz = and z 255
    gx1 = and (gx + 1) 63
    gz1 = and (gz + 1) 63
    h00 = latticeHash gx gz
    h10 = latticeHash gx1 gz
    h01 = latticeHash gx gz1
    h11 = latticeHash gx1 gz1
    t0 = zshr (h00 * (256 - fx) + h10 * fx) 8
    t1 = zshr (h01 * (256 - fx) + h11 * fx) 8
  in
    zshr (t0 * (256 - fz) + t1 * fz) 8

tileRun :: Int -> Int -> Int
tileRun t epass = ST.run do
  let ox = shl (and t 255) 6
  let oz = shl (zshr t 8) 6
  h <- STArray.thaw (Array.replicate 4096 0)
  ST.for 0 4096 \i -> do
    let gx = shl (ox + and i 63) 6
    let gz = shl (oz + zshr i 6) 6
    void (STArray.poke i (terrainGround gx gz) h)
  ST.for 0 epass \k -> do
    let p = epass - k
    let pSalt = imulHash p
    ST.for 0 4096 \i -> do
      let xc = and i 63
      let zc = zshr i 6
      hc <- fromMaybe 0 <$> STArray.peek i h
      hl <- fromMaybe 0 <$> STArray.peek (if xc > 0 then i - 1 else i) h
      hr <- fromMaybe 0 <$> STArray.peek (if xc < 63 then i + 1 else i) h
      hu <- fromMaybe 0 <$> STArray.peek (if zc > 0 then i - 64 else i) h
      hd <- fromMaybe 0 <$> STArray.peek (if zc < 63 then i + 64 else i) h
      let rough = and (wordPrng (xor i pSalt)) 1
      void (STArray.poke i (zshr (hc * 4 + hl + hr + hu + hd) 3 + rough) h)
  g <- STArray.thaw (Array.replicate 64 0)
  accRef <- STRef.new (t + 1)
  ST.for 0 4096 \i -> do
    v <- fromMaybe 0 <$> STArray.peek i h
    let b = and (zshr v 2) 63
    gb <- fromMaybe 0 <$> STArray.peek b g
    void (STArray.poke b (gb + 1) g)
    acc <- STRef.read accRef
    void (STRef.write (imulHash acc + v * (i + 1)) accRef)
  ST.for 0 64 \i -> do
    gi <- fromMaybe 0 <$> STArray.peek i g
    acc <- STRef.read accRef
    void (STRef.write (xor (imulHash acc) (gi * (i + 3))) accRef)
  STRef.read accRef

runTerrain :: Int -> Int -> Int
runTerrain size epass =
  Array.foldl (+) 0 (map (\t -> tileRun t epass) (Array.range 0 (shl 1 size - 1)))

main :: Effect Unit
main = do
  benchCase "terrain/small" 200 (\_ -> runTerrain 2 2)
  benchCase "terrain/big" 1 (\_ -> runTerrain 16 5)
