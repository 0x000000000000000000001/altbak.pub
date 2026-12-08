module Test.DpEditDistance80 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Maybe (fromMaybe)
import Effect (Effect)

peekOr :: forall r. Int -> STArray r Int -> ST r Int
peekOr idx arr = map (fromMaybe 0) (STArray.peek idx arr)

editDistance :: Array Int -> Array Int -> Int
editDistance a b = ST.run do
  let m = Array.length a
  let n = Array.length b
  prev <- STArray.thaw (Array.range 0 n)
  curr <- STArray.thaw (Array.replicate (n + 1) 0)
  outerLoop 1 m n prev curr
  where
  outerLoop :: forall r. Int -> Int -> Int -> STArray r Int -> STArray r Int -> ST r Int
  outerLoop i m n prev curr
    | i > m = peekOr n prev
    | otherwise = do
        let ca = fromMaybe 0 (Array.index a (i - 1))
        void (STArray.poke 0 i curr)
        innerLoop 1 n ca prev curr
        outerLoop (i + 1) m n curr prev

  innerLoop :: forall r. Int -> Int -> Int -> STArray r Int -> STArray r Int -> ST r Unit
  innerLoop j n ca prev curr
    | j > n = pure unit
    | otherwise = do
        let cb = fromMaybe 0 (Array.index b (j - 1))
        diag <- peekOr (j - 1) prev
        up <- peekOr j prev
        left <- peekOr (j - 1) curr
        let cost = if ca == cb then diag else 1 + min diag (min up left)
        void (STArray.poke j cost curr)
        innerLoop (j + 1) n ca prev curr

mkCodes :: Int -> Int -> Array Int
mkCodes seed len =
  map (\i -> 97 + mod (i * seed + 7) 13) (Array.range 0 (len - 1))

prepare :: Effect (Effect Int)
prepare = do
  a0 <- Bench.opaque (mkCodes 5 80)
  b0 <- Bench.opaque (mkCodes 9 80)
  c0 <- Bench.opaque (mkCodes 11 80)
  pure do
    a <- Bench.opaque a0
    b <- Bench.opaque b0
    c <- Bench.opaque c0
    let d1 = editDistance a b
    let d2 = editDistance b c
    let d3 = editDistance a c
    pure (d1 * 10000 + d2 * 100 + d3)
