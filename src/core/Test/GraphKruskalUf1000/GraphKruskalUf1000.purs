module Test.GraphKruskalUf1000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Maybe (Maybe(..), fromMaybe)
import Effect (Effect)

type Edge = { u :: Int, v :: Int, w :: Int }

peekOr :: forall r. Int -> STArray r Int -> ST r Int
peekOr idx arr = map (fromMaybe 0) (STArray.peek idx arr)

findRoot :: forall r. Int -> STArray r Int -> ST r Int
findRoot x parent = do
  p <- peekOr x parent
  if p == x then pure x
  else do
    root <- findRoot p parent
    void (STArray.poke x root parent)
    pure root

kruskal :: Int -> Array Edge -> Int
kruskal n edges =
  let sorted = Array.sortBy (\a b -> compare a.w b.w) edges
  in ST.run do
    parent <- STArray.thaw (Array.range 0 (n - 1))
    rank <- STArray.thaw (Array.replicate n 0)
    tailRecM (step (Array.length sorted) sorted parent rank) { i: 0, taken: 0, total: 0 }
  where
  step :: forall r. Int -> Array Edge -> STArray r Int -> STArray r Int -> { i :: Int, taken :: Int, total :: Int } -> ST r (Step { i :: Int, taken :: Int, total :: Int } Int)
  step m sorted parent rank { i, taken, total }
    | i >= m || taken >= n - 1 = pure (Done (mod (total * 13 + taken) 1000003))
    | otherwise = case Array.index sorted i of
        Nothing -> pure (Done (mod (total * 13 + taken) 1000003))
        Just e -> do
          ru <- findRoot e.u parent
          rv <- findRoot e.v parent
          if ru == rv then
            pure (Loop { i: i + 1, taken, total })
          else do
            rku <- peekOr ru rank
            rkv <- peekOr rv rank
            if rku < rkv then
              void (STArray.poke ru rv parent)
            else if rku > rkv then
              void (STArray.poke rv ru parent)
            else do
              void (STArray.poke rv ru parent)
              void (STArray.poke ru (rku + 1) rank)
            pure (Loop { i: i + 1, taken: taken + 1, total: mod (total + e.w) 1000003 })

buildEdges :: Int -> Array Edge
buildEdges n =
  Array.concatMap
    (\u ->
      [ { u, v: mod (u + 1) n, w: 1 + mod (u * 17 + 3) 997 }
      , { u, v: mod (u * 7 + 13) n, w: 1 + mod (u * 31 + 11) 997 }
      , { u, v: mod (u * 13 + 29) n, w: 1 + mod (u * 47 + 5) 997 }
      ]
    )
    (Array.range 0 (n - 1))

prepare :: Effect (Effect Int)
prepare = do
  let n = 1000
  edges0 <- Bench.opaque (buildEdges n)
  pure do
    edges <- Bench.opaque edges0
    pure (kruskal n edges)
