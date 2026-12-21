module Test.STArrayPeekPoke10000 (prepare) where

import Prelude

import Bench as Bench
import Bench.ArrayFixtures (prepareRange, weightedChecksum)
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST as STArray
import Data.Maybe (Maybe(..))
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  input <- prepareRange 10000
  pure do
    values <- Bench.opaque input
    let
      n = Array.length values
      updated = ST.run do
        arr <- STArray.thaw values
        peekPokeLoop 0 n arr
        STArray.unsafeFreeze arr
    pure (weightedChecksum updated)

peekPokeLoop :: forall r. Int -> Int -> STArray.STArray r Int -> ST r Unit
peekPokeLoop start n arr = tailRecM step start
  where
  step i
    | i >= n = pure (Done unit)
    | otherwise = do
        mb <- STArray.peek i arr
        case mb of
          Just v -> do
            _ <- STArray.poke i (v + 1) arr
            pure (Loop (i + 1))
          Nothing -> pure (Done unit)
