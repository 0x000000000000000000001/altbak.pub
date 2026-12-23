module Test.GraphGridDijkstra24 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Maybe (fromMaybe)
import Effect (Effect)

peekOr :: forall r. Int -> STArray r Int -> ST r Int
peekOr idx arr = map (fromMaybe 0) (STArray.peek idx arr)

-- Binary min-heap stored as parallel (dist, node) STArrays with explicit size.
siftUp :: forall r. Int -> STArray r Int -> STArray r Int -> ST r Unit
siftUp idx hDist hNode
  | idx <= 0 = pure unit
  | otherwise = do
      let parent = (idx - 1) / 2
      dc <- peekOr idx hDist
      dp <- peekOr parent hDist
      if dc < dp then do
        nc <- peekOr idx hNode
        np <- peekOr parent hNode
        void (STArray.poke idx dp hDist)
        void (STArray.poke idx np hNode)
        void (STArray.poke parent dc hDist)
        void (STArray.poke parent nc hNode)
        siftUp parent hDist hNode
      else
        pure unit

siftDown :: forall r. Int -> Int -> STArray r Int -> STArray r Int -> ST r Unit
siftDown idx sz hDist hNode = do
  let left = idx * 2 + 1
  if left >= sz then pure unit
  else do
    let right = left + 1
    dl <- peekOr left hDist
    smallest <-
      if right < sz then do
        dr <- peekOr right hDist
        pure (if dr < dl then right else left)
      else
        pure left
    ds <- peekOr smallest hDist
    dc <- peekOr idx hDist
    if ds < dc then do
      ns <- peekOr smallest hNode
      nc <- peekOr idx hNode
      void (STArray.poke idx ds hDist)
      void (STArray.poke idx ns hNode)
      void (STArray.poke smallest dc hDist)
      void (STArray.poke smallest nc hNode)
      siftDown smallest sz hDist hNode
    else
      pure unit

dijkstraGrid :: Int -> Array Int -> Int
dijkstraGrid size weights = ST.run do
  let total = size * size
  let inf = 1000000000
  dist <- STArray.thaw (Array.replicate total inf)
  hDist <- STArray.thaw (Array.replicate (total * 8) 0)
  hNode <- STArray.thaw (Array.replicate (total * 8) 0)
  let w0 = fromMaybe 1 (Array.index weights 0)
  void (STArray.poke 0 w0 dist)
  void (STArray.poke 0 w0 hDist)
  void (STArray.poke 0 0 hNode)
  tailRecM (step dist hDist hNode) 1
  sumDist 0 total 0 dist
  where
  pushHeap :: forall r. Int -> Int -> Int -> STArray r Int -> STArray r Int -> ST r Int
  pushHeap sz d u hDist hNode = do
    void (STArray.poke sz d hDist)
    void (STArray.poke sz u hNode)
    siftUp sz hDist hNode
    pure (sz + 1)

  relax :: forall r. Int -> Int -> Int -> Int -> STArray r Int -> STArray r Int -> STArray r Int -> ST r Int
  relax sz d _ v dist hDist hNode = do
    let nd = d + fromMaybe 1 (Array.index weights v)
    cur <- peekOr v dist
    if nd < cur then do
      void (STArray.poke v nd dist)
      pushHeap sz nd v hDist hNode
    else
      pure sz

  step :: forall r. STArray r Int -> STArray r Int -> STArray r Int -> Int -> ST r (Step Int Unit)
  step dist hDist hNode sz
    | sz <= 0 = pure (Done unit)
    | otherwise = do
        d <- peekOr 0 hDist
        u <- peekOr 0 hNode
        let sz1 = sz - 1
        when (sz1 > 0) do
          ld <- peekOr sz1 hDist
          ln <- peekOr sz1 hNode
          void (STArray.poke 0 ld hDist)
          void (STArray.poke 0 ln hNode)
          siftDown 0 sz1 hDist hNode
        best <- peekOr u dist
        if d > best then
          pure (Loop sz1)
        else do
          let r = u / size
          let c = mod u size
          sz2 <- if r > 0 then relax sz1 d u (u - size) dist hDist hNode else pure sz1
          sz3 <- if r + 1 < size then relax sz2 d u (u + size) dist hDist hNode else pure sz2
          sz4 <- if c > 0 then relax sz3 d u (u - 1) dist hDist hNode else pure sz3
          sz5 <- if c + 1 < size then relax sz4 d u (u + 1) dist hDist hNode else pure sz4
          pure (Loop sz5)

  sumDist :: forall r. Int -> Int -> Int -> STArray r Int -> ST r Int
  sumDist i n acc dist
    | i >= n = pure acc
    | otherwise = do
        d <- peekOr i dist
        sumDist (i + 1) n (mod (acc * 7 + d) 1000003) dist

prepare :: Effect (Effect Int)
prepare = do
  let size = 24
  let weights = map (\i -> 1 + mod (i * 29 + 13) 19) (Array.range 0 (size * size - 1))
  w0 <- Bench.opaque weights
  pure do
    w <- Bench.opaque w0
    pure (dijkstraGrid size w)
