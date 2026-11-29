module Test.ForeignObjectUnion1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Foreign.Object as Object

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 1000
  let half = count / 2
  let left0 = Object.fromFoldable (map (\i -> Tuple ("k" <> show i) (i + 1)) (Array.range 0 (count - 1)))
  let right0 = Object.fromFoldable (map (\i -> Tuple ("k" <> show (i + half)) (i + 10001)) (Array.range 0 (count - 1)))
  leftFixture <- Bench.opaque left0
  rightFixture <- Bench.opaque right0
  pure do
    left <- Bench.opaque leftFixture
    right <- Bench.opaque rightFixture
    let merged = Object.union left right
    pure (Object.fold (\acc _ v -> acc + v) (Object.size merged) merged)
