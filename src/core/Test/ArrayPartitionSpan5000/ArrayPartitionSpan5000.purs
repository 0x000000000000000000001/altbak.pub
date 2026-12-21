module Test.ArrayPartitionSpan5000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  let xs = Array.mapWithIndex (\i _ -> mod (i * 41 + 7) 5000) (Array.replicate 5000 0)
  xs0 <- Bench.opaque xs
  pure do
    arr <- Bench.opaque xs0
    let part = Array.partition (\x -> mod x 3 == 0) arr
    let indexed = Array.mapWithIndex (\i x -> mod (x + i * 2) 1000003) part.yes
    let sp = Array.span (\x -> x < 4500) part.no
    let rev = Array.reverse sp.init
    let s1 = foldl (\a b -> mod (a + b) 1000003) 0 indexed
    let s2 = foldl (\a b -> mod (a + b) 1000003) 0 rev
    pure (mod (s1 + s2 + Array.length sp.rest) 1000003)
