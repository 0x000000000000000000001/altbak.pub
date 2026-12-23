module Test.FoldableTraverseWithIndex10000 (prepare) where

import Prelude

import Bench as Bench
import Bench.ArrayFixtures (prepareRange, weightedChecksum)
import Data.Maybe (Maybe(..), maybe)
import Data.TraversableWithIndex (traverseWithIndex)
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  input <- prepareRange 10000
  pure do
    values <- Bench.opaque input
    let res = traverseWithIndex (\i x -> if x > 0 then Just (x + (i `mod` 7)) else Nothing) values
    pure (maybe (-1) weightedChecksum res)
