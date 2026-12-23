module Test.FoldableTraverseEffect1000 (prepare) where

import Prelude

import Bench as Bench
import Bench.ArrayFixtures (prepareRange, weightedChecksum)
import Data.Traversable (traverse)
import Effect (Effect)
import Effect.Ref as Ref

prepare :: Effect (Effect Int)
prepare = do
  input <- prepareRange 1000
  pure do
    values <- Bench.opaque input
    ref <- Ref.new 0
    prefixSums <- traverse (\x -> Ref.modify (_ + x) ref) values
    pure (weightedChecksum prefixSums)
