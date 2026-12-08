module Test.NumNBody50 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Int as Int
import Data.Maybe (fromMaybe)
import Data.Number as Number
import Effect (Effect)

type Body =
  { x :: Number
  , y :: Number
  , z :: Number
  , vx :: Number
  , vy :: Number
  , vz :: Number
  , mass :: Number
  }

defaultBody :: Body
defaultBody = { x: 0.0, y: 0.0, z: 0.0, vx: 0.0, vy: 0.0, vz: 0.0, mass: 1.0 }

peekBody :: forall r. Int -> STArray r Body -> ST r Body
peekBody i arr = map (fromMaybe defaultBody) (STArray.peek i arr)

stepNBody :: Number -> Int -> Array Body -> Number
stepNBody dt steps initial = ST.run do
  let n = Array.length initial
  bodies <- STArray.thaw initial
  stepLoop 0 steps n bodies
  energy 0 n 0.0 bodies
  where
  stepLoop :: forall r. Int -> Int -> Int -> STArray r Body -> ST r Unit
  stepLoop s maxS n bodies
    | s >= maxS = pure unit
    | otherwise = do
        pairOuter 0 n bodies
        advance 0 n bodies
        stepLoop (s + 1) maxS n bodies

  pairOuter :: forall r. Int -> Int -> STArray r Body -> ST r Unit
  pairOuter i n bodies
    | i >= n = pure unit
    | otherwise = do
        bi <- peekBody i bodies
        bi' <- pairInner (i + 1) n bi bodies
        void (STArray.poke i bi' bodies)
        pairOuter (i + 1) n bodies

  pairInner :: forall r. Int -> Int -> Body -> STArray r Body -> ST r Body
  pairInner j n bi bodies
    | j >= n = pure bi
    | otherwise = do
        bj <- peekBody j bodies
        let dx = bi.x - bj.x
        let dy = bi.y - bj.y
        let dz = bi.z - bj.z
        let d2 = dx * dx + dy * dy + dz * dz + 0.01
        let invDist = 1.0 / Number.sqrt d2
        let mag = dt * invDist * invDist * invDist
        let bi' = bi
              { vx = bi.vx - dx * bj.mass * mag
              , vy = bi.vy - dy * bj.mass * mag
              , vz = bi.vz - dz * bj.mass * mag
              }
        let bj' = bj
              { vx = bj.vx + dx * bi.mass * mag
              , vy = bj.vy + dy * bi.mass * mag
              , vz = bj.vz + dz * bi.mass * mag
              }
        void (STArray.poke j bj' bodies)
        pairInner (j + 1) n bi' bodies

  advance :: forall r. Int -> Int -> STArray r Body -> ST r Unit
  advance i n bodies
    | i >= n = pure unit
    | otherwise = do
        b <- peekBody i bodies
        void (STArray.poke i (b { x = b.x + dt * b.vx, y = b.y + dt * b.vy, z = b.z + dt * b.vz }) bodies)
        advance (i + 1) n bodies

  energy :: forall r. Int -> Int -> Number -> STArray r Body -> ST r Number
  energy i n acc bodies
    | i >= n = pure acc
    | otherwise = do
        b <- peekBody i bodies
        let ke = 0.5 * b.mass * (b.vx * b.vx + b.vy * b.vy + b.vz * b.vz)
        let pos = Number.abs b.x + Number.abs b.y + Number.abs b.z
        energy (i + 1) n (acc + ke + pos * 0.01) bodies

mkBodies :: Int -> Array Body
mkBodies n =
  map
    (\i ->
      let fi = Int.toNumber (i + 1)
      in
        { x: Number.sin (fi * 0.7) * 2.5
        , y: Number.cos (fi * 1.1) * 2.5
        , z: Number.sin (fi * 1.7) * 1.2
        , vx: Number.cos (fi * 0.5) * 0.2
        , vy: Number.sin (fi * 0.9) * 0.2
        , vz: Number.cos (fi * 1.3) * 0.1
        , mass: 0.5 + Int.toNumber (mod i 5) * 0.25
        }
    )
    (Array.range 0 (n - 1))

prepare :: Effect (Effect Int)
prepare = do
  bodies0 <- Bench.opaque (mkBodies 24)
  steps0 <- Bench.opaque 25
  pure do
    bodies <- Bench.opaque bodies0
    steps <- Bench.opaque steps0
    let e = stepNBody 0.01 steps bodies
    pure (mod (Int.floor (e * 1000.0)) 1000003)
