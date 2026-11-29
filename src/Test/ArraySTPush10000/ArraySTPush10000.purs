module Test.ArraySTPush10000 (prepare) where

import Prelude

import Bench as Bench
import Bench.ArrayFixtures (weightedChecksum)
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array.ST as STArray
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 10000
  pure do
    n <- Bench.opaque count
    let
      built = ST.run do
        arr <- STArray.new
        pushLoop 1 n arr
        STArray.unsafeFreeze arr
    pure (weightedChecksum built)

pushLoop :: forall r. Int -> Int -> STArray.STArray r Int -> ST r Unit
pushLoop start n arr = tailRecM step start
  where
  step i
    | i > n = pure (Done unit)
    | otherwise = do
        _ <- STArray.push i arr
        pure (Loop (i + 1))
