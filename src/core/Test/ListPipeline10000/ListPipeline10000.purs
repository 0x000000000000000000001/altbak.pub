module Test.ListPipeline10000 (prepare) where

import Prelude

import Bench as Bench
import Data.Foldable (foldl)
import Data.List (List(..))
import Data.List as List
import Effect (Effect)

buildList :: Int -> List Int -> List Int
buildList 0 acc = acc
buildList k acc = buildList (k - 1) (Cons k acc)

prepare :: Effect (Effect Int)
prepare = do
  n0 <- Bench.opaque 10000
  pure do
    n <- Bench.opaque n0
    let xs = buildList n Nil
    let evens = List.filter (\x -> mod x 2 == 0) xs
    let mapped = map (\x -> mod (x * 3 + 1) 1000003) evens
    let rev = List.reverse mapped
    let zipped = List.zipWith (\a b -> mod (a + b) 1000003) mapped rev
    pure (foldl (\acc x -> mod (acc + x) 1000003) 0 zipped)
