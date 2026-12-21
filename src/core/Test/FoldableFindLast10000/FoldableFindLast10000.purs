module Test.FoldableFindLast10000 (prepare) where

import Prelude

import Bench as Bench
import Bench.ArrayFixtures (prepareRange)
import Data.Foldable as Foldable
import Data.Maybe (fromMaybe)
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  input <- prepareRange 10000
  hitTarget <- Bench.opaque 9999
  missTarget <- Bench.opaque (-1)
  pure do
    values <- Bench.opaque input
    t1 <- Bench.opaque hitTarget
    t2 <- Bench.opaque missTarget
    let a = fromMaybe 0 (Foldable.find (\x -> x == t1) values)
    let b = fromMaybe (-1) (Foldable.find (\x -> x == t2) values)
    pure (a + b)
