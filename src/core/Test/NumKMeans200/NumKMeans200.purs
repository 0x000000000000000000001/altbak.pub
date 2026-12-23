module Test.NumKMeans200 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Int as Int
import Data.Maybe (fromMaybe)
import Effect (Effect)

type Pt = { x :: Number, y :: Number }

zeroPt :: Pt
zeroPt = { x: 0.0, y: 0.0 }

peekNum :: forall r. Int -> STArray r Number -> ST r Number
peekNum i arr = map (fromMaybe 0.0) (STArray.peek i arr)

peekInt :: forall r. Int -> STArray r Int -> ST r Int
peekInt i arr = map (fromMaybe 0) (STArray.peek i arr)

kmeans :: Int -> Int -> Array Pt -> Number
kmeans k iters pts = ST.run do
  let n = Array.length pts
  cx <- STArray.thaw (map (\i -> (fromMaybe zeroPt (Array.index pts (i * 19))).x) (Array.range 0 (k - 1)))
  cy <- STArray.thaw (map (\i -> (fromMaybe zeroPt (Array.index pts (i * 19))).y) (Array.range 0 (k - 1)))
  sx <- STArray.thaw (Array.replicate k 0.0)
  sy <- STArray.thaw (Array.replicate k 0.0)
  cnt <- STArray.thaw (Array.replicate k 0)
  iterLoop 0 iters n cx cy sx sy cnt
  sumCentroids 0 0.0 cx cy
  where
  resetAcc :: forall r. Int -> STArray r Number -> STArray r Number -> STArray r Int -> ST r Unit
  resetAcc c sx sy cnt
    | c >= k = pure unit
    | otherwise = do
        void (STArray.poke c 0.0 sx)
        void (STArray.poke c 0.0 sy)
        void (STArray.poke c 0 cnt)
        resetAcc (c + 1) sx sy cnt

  findNearest :: forall r. Int -> Number -> Number -> Int -> Number -> STArray r Number -> STArray r Number -> ST r Int
  findNearest c px py bestC bestD cx cy
    | c >= k = pure bestC
    | otherwise = do
        mx <- peekNum c cx
        my <- peekNum c cy
        let dx = px - mx
        let dy = py - my
        let d = dx * dx + dy * dy
        if d < bestD then findNearest (c + 1) px py c d cx cy
        else findNearest (c + 1) px py bestC bestD cx cy

  assignAll :: forall r. Int -> Int -> STArray r Number -> STArray r Number -> STArray r Number -> STArray r Number -> STArray r Int -> ST r Unit
  assignAll i n cx cy sx sy cnt
    | i >= n = pure unit
    | otherwise = do
        let p = fromMaybe zeroPt (Array.index pts i)
        best <- findNearest 0 p.x p.y 0 1.0e18 cx cy
        oldX <- peekNum best sx
        oldY <- peekNum best sy
        oldC <- peekInt best cnt
        void (STArray.poke best (oldX + p.x) sx)
        void (STArray.poke best (oldY + p.y) sy)
        void (STArray.poke best (oldC + 1) cnt)
        assignAll (i + 1) n cx cy sx sy cnt

  updateCentroids :: forall r. Int -> STArray r Number -> STArray r Number -> STArray r Number -> STArray r Number -> STArray r Int -> ST r Unit
  updateCentroids c cx cy sx sy cnt
    | c >= k = pure unit
    | otherwise = do
        count <- peekInt c cnt
        when (count > 0) do
          ax <- peekNum c sx
          ay <- peekNum c sy
          let inv = 1.0 / Int.toNumber count
          void (STArray.poke c (ax * inv) cx)
          void (STArray.poke c (ay * inv) cy)
        updateCentroids (c + 1) cx cy sx sy cnt

  iterLoop :: forall r. Int -> Int -> Int -> STArray r Number -> STArray r Number -> STArray r Number -> STArray r Number -> STArray r Int -> ST r Unit
  iterLoop it maxIt n cx cy sx sy cnt
    | it >= maxIt = pure unit
    | otherwise = do
        resetAcc 0 sx sy cnt
        assignAll 0 n cx cy sx sy cnt
        updateCentroids 0 cx cy sx sy cnt
        iterLoop (it + 1) maxIt n cx cy sx sy cnt

  sumCentroids :: forall r. Int -> Number -> STArray r Number -> STArray r Number -> ST r Number
  sumCentroids c acc cx cy
    | c >= k = pure acc
    | otherwise = do
        mx <- peekNum c cx
        my <- peekNum c cy
        sumCentroids (c + 1) (acc + mx * Int.toNumber (c + 1) + my * 2.0) cx cy

mkPoints :: Int -> Array Pt
mkPoints n =
  map
    (\i ->
      let
        cluster = mod i 8
        bx = Int.toNumber (mod cluster 4) * 10.0
        by = Int.toNumber (cluster / 4) * 10.0
        jx = Int.toNumber (mod (i * 37 + 11) 29 - 14) * 0.25
        jy = Int.toNumber (mod (i * 53 + 7) 29 - 14) * 0.25
      in
        { x: bx + jx, y: by + jy }
    )
    (Array.range 0 (n - 1))

prepare :: Effect (Effect Int)
prepare = do
  pts0 <- Bench.opaque (mkPoints 200)
  pure do
    pts <- Bench.opaque pts0
    let s = kmeans 8 15 pts
    pure (mod (Int.floor (s * 100.0) + 1000003) 1000003)
