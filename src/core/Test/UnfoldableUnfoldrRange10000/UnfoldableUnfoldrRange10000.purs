module Test.UnfoldableUnfoldrRange10000 (prepare) where

import Prelude

import Bench as Bench
import Bench.ArrayFixtures (weightedChecksum)
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Data.Unfoldable as Unfoldable
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 10000
  pure do
    n <- Bench.opaque count
    let arr :: Array Int
        arr = Unfoldable.unfoldr (\i -> if i > n then Nothing else Just (Tuple i (i + 1))) 1
    pure (weightedChecksum arr)
