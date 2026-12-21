module Test.ForeignObjectMapFilter1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Foreign.Object as Object

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 1000
  let obj0 = Object.fromFoldable (map (\i -> Tuple ("k" <> show i) (i + 1)) (Array.range 0 (count - 1)))
  fixture <- Bench.opaque obj0
  pure do
    obj <- Bench.opaque fixture
    let filtered = Object.filter (\v -> v `mod` 2 == 0) (map (\v -> v * 3 + 1) obj)
    pure (Object.fold (\acc _ v -> acc + v) (Object.size filtered) filtered)
