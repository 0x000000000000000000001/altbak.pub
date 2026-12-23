module Test.GeomRectSweep500 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Maybe (Maybe(..), fromMaybe)
import Effect (Effect)

type Event = { x :: Int, y1 :: Int, y2 :: Int, delta :: Int }

peekOr :: forall r. Int -> STArray r Int -> ST r Int
peekOr idx arr = map (fromMaybe 0) (STArray.peek idx arr)

-- Coordinate-compressed sweep line over 500 rectangles in [0..500] x [0..500].
sweepArea :: Int -> Array Event -> Int
sweepArea maxY events =
  let sorted = Array.sortBy (\a b -> compare a.x b.x) events
  in ST.run do
    cover <- STArray.thaw (Array.replicate maxY 0)
    go 0 (Array.length sorted) 0 0 0 sorted cover
  where
  updateRange :: forall r. Int -> Int -> Int -> Int -> STArray r Int -> ST r Int
  updateRange y yEnd delta active cover
    | y >= yEnd = pure active
    | otherwise = do
        c <- peekOr y cover
        let c' = c + delta
        void (STArray.poke y c' cover)
        let
          active' =
            if c == 0 && c' > 0 then active + 1
            else if c > 0 && c' == 0 then active - 1
            else active
        updateRange (y + 1) yEnd delta active' cover

  go :: forall r. Int -> Int -> Int -> Int -> Int -> Array Event -> STArray r Int -> ST r Int
  go i n prevX active area sorted cover
    | i >= n = pure area
    | otherwise = case Array.index sorted i of
        Nothing -> pure area
        Just ev -> do
          let dx = ev.x - prevX
          let area' = mod (area + dx * active) 1000003
          active' <- updateRange ev.y1 ev.y2 ev.delta active cover
          go (i + 1) n ev.x active' area' sorted cover

buildEvents :: Int -> Array Event
buildEvents count =
  Array.concatMap
    (\i ->
      let
        x1 = mod (i * 37 + 11) 420
        y1 = mod (i * 53 + 7) 420
        w = 10 + mod (i * 19 + 3) 70
        h = 10 + mod (i * 23 + 5) 70
      in
        [ { x: x1, y1, y2: y1 + h, delta: 1 }
        , { x: x1 + w, y1, y2: y1 + h, delta: -1 }
        ]
    )
    (Array.range 0 (count - 1))

prepare :: Effect (Effect Int)
prepare = do
  ev0 <- Bench.opaque (buildEvents 500)
  pure do
    ev <- Bench.opaque ev0
    pure (sweepArea 500 ev)
