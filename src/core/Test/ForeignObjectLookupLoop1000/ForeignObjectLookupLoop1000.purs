module Test.ForeignObjectLookupLoop1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Maybe (fromMaybe)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Foreign.Object as Object

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 1000
  let obj0 = Object.fromFoldable (map (\i -> Tuple ("k" <> show i) (i + 1)) (Array.range 0 (count - 1)))
  let queries0 = map (\i -> if i `mod` 2 == 0 then "k" <> show i else "m" <> show i) (Array.range 0 (count - 1))
  objFixture <- Bench.opaque obj0
  queriesFixture <- Bench.opaque queries0
  pure do
    obj <- Bench.opaque objFixture
    queries <- Bench.opaque queriesFixture
    pure (Array.foldl (\acc k -> acc + fromMaybe 0 (Object.lookup k obj)) 0 queries)
