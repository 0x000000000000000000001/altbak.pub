module Test.ListSortGroupBy2000 (prepare) where

import Prelude

import Bench as Bench
import Data.Foldable (foldl)
import Data.List (List(..))
import Data.List as List
import Data.List.NonEmpty as NEL
import Effect (Effect)

buildRandom :: Int -> List Int -> List Int
buildRandom 0 acc = acc
buildRandom k acc = buildRandom (k - 1) (Cons (mod (k * 73 + 19) 199) acc)

prepare :: Effect (Effect Int)
prepare = do
  xs0 <- Bench.opaque (buildRandom 2000 Nil)
  pure do
    xs <- Bench.opaque xs0
    let sorted = List.sort xs
    let groups = List.group sorted
    pure (foldl (\acc g -> mod (acc * 31 + NEL.head g * NEL.length g) 1000003) 0 groups)
