module Test.AlgoSlidingWindow5000 (prepare) where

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

-- Monotonic deque sliding-window maximum (k=64) + monotonic stack largest histogram area.
slidingWindowMax :: Int -> Array Int -> Int
slidingWindowMax k xs = ST.run do
  let n = Array.length xs
  deq <- STArray.thaw (Array.replicate n 0)
  tailRecM (step n deq) { i: 0, hd: 0, tl: 0, acc: 0 }
  where
  at i = fromMaybe 0 (Array.index xs i)

  popBack :: forall r. Int -> Int -> Int -> STArray r Int -> ST r Int
  popBack hd tl v deq
    | tl <= hd = pure tl
    | otherwise = do
        idx <- peekOr (tl - 1) deq
        if at idx <= v then popBack hd (tl - 1) v deq
        else pure tl

  step :: forall r. Int -> STArray r Int -> { i :: Int, hd :: Int, tl :: Int, acc :: Int } -> ST r (Step { i :: Int, hd :: Int, tl :: Int, acc :: Int } Int)
  step n deq { i, hd, tl, acc }
    | i >= n = pure (Done acc)
    | otherwise = do
        let v = at i
        hd1 <-
          if hd < tl then do
            front <- peekOr hd deq
            pure (if front <= i - k then hd + 1 else hd)
          else
            pure hd
        tl1 <- popBack hd1 tl v deq
        void (STArray.poke tl1 i deq)
        let tl2 = tl1 + 1
        acc' <-
          if i >= k - 1 then do
            bestIdx <- peekOr hd1 deq
            pure (mod (acc + at bestIdx) 1000003)
          else
            pure acc
        pure (Loop { i: i + 1, hd: hd1, tl: tl2, acc: acc' })

largestRect :: Array Int -> Int
largestRect heights = ST.run do
  let n = Array.length heights
  stk <- STArray.thaw (Array.replicate (n + 1) 0)
  tailRecM (step n stk) { i: 0, sp: 0, best: 0 }
  where
  hAt i n = if i >= n then 0 else fromMaybe 0 (Array.index heights i)

  popLoop :: forall r. Int -> Int -> Int -> Int -> STArray r Int -> ST r { sp :: Int, best :: Int }
  popLoop i h sp best stk
    | sp <= 0 = pure { sp, best }
    | otherwise = do
        topIdx <- peekOr (sp - 1) stk
        let topH = fromMaybe 0 (Array.index heights topIdx)
        if topH > h then do
          let sp1 = sp - 1
          width <-
            if sp1 == 0 then pure i
            else do
              prevIdx <- peekOr (sp1 - 1) stk
              pure (i - prevIdx - 1)
          let area = topH * width
          popLoop i h sp1 (max best area) stk
        else
          pure { sp, best }

  step :: forall r. Int -> STArray r Int -> { i :: Int, sp :: Int, best :: Int } -> ST r (Step { i :: Int, sp :: Int, best :: Int } Int)
  step n stk { i, sp, best }
    | i > n = pure (Done best)
    | otherwise = do
        let h = hAt i n
        res <- popLoop i h sp best stk
        void (STArray.poke res.sp i stk)
        pure (Loop { i: i + 1, sp: res.sp + 1, best: res.best })

prepare :: Effect (Effect Int)
prepare = do
  let xs = map (\i -> 1 + mod (i * 73 + 19) 1000) (Array.range 0 4999)
  xs0 <- Bench.opaque xs
  pure do
    arr <- Bench.opaque xs0
    let s1 = slidingWindowMax 64 arr
    let s2 = largestRect arr
    pure (mod (s1 + s2) 1000003)
