module Test.PureListCons100000 (prepare) where

import Prelude

import Bench as Bench
import Data.List (List(..))
import Effect (Effect)

buildList :: Int -> List Int -> List Int
buildList 0 acc = acc
buildList n acc = buildList (n - 1) (Cons ((n `mod` 1000) + 1) acc)

checksumList :: Int -> Int -> List Int -> Int
checksumList _ total Nil = total
checksumList idx total (Cons x xs) =
  checksumList (idx + 1) (total + (1 + idx `mod` 2) * x) xs

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 100000
  pure do
    n <- Bench.opaque count
    pure (checksumList 0 0 (buildList n Nil))
