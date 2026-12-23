module Test.DpMatrixChain40 (prepare) where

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

matrixChain :: Array Int -> Int
matrixChain dims = ST.run do
  let n = Array.length dims - 1
  dp <- STArray.thaw (Array.replicate (n * n) 0)
  lenLoop 2 n dp
  peekOr (n - 1) dp
  where
  dimAt k = fromMaybe 1 (Array.index dims k)

  lenLoop :: forall r. Int -> Int -> STArray r Int -> ST r Unit
  lenLoop chainLen n dp
    | chainLen > n = pure unit
    | otherwise = do
        iLoop 0 (n - chainLen) chainLen n dp
        lenLoop (chainLen + 1) n dp

  iLoop :: forall r. Int -> Int -> Int -> Int -> STArray r Int -> ST r Unit
  iLoop i maxI chainLen n dp
    | i > maxI = pure unit
    | otherwise = do
        let j = i + chainLen - 1
        best <- kLoop i j i 1000000000 n dp
        void (STArray.poke (i * n + j) best dp)
        iLoop (i + 1) maxI chainLen n dp

  kLoop :: forall r. Int -> Int -> Int -> Int -> Int -> STArray r Int -> ST r Int
  kLoop i j k best n dp
    | k >= j = pure best
    | otherwise = do
        leftCost <- peekOr (i * n + k) dp
        rightCost <- peekOr ((k + 1) * n + j) dp
        let cost = leftCost + rightCost + dimAt i * dimAt (k + 1) * dimAt (j + 1)
        kLoop i j (k + 1) (min best cost) n dp

prepare :: Effect (Effect Int)
prepare = do
  dims0 <- Bench.opaque (map (\i -> 5 + mod (i * 17 + 11) 43) (Array.range 0 40))
  pure do
    dims <- Bench.opaque dims0
    pure (mod (matrixChain dims) 1000003)
