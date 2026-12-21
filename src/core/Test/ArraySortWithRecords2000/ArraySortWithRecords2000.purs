module Test.ArraySortWithRecords2000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.FoldableWithIndex (foldlWithIndex)
import Effect (Effect)

type Item = { id :: Int, score :: Int, tag :: String }

prepare :: Effect (Effect Int)
prepare = do
  let items = Array.mapWithIndex
        (\i _ -> { id: i, score: mod (i * 97 + 31) 503, tag: "item_" <> show (mod i 17) })
        (Array.replicate 2000 0)
  items0 <- Bench.opaque items
  pure do
    xs <- Bench.opaque items0
    let sorted = Array.sortWith _.score xs
    pure (foldlWithIndex (\i acc r -> mod (acc + (i + 1) * (r.score + 1) + r.id) 1000003) 0 sorted)
