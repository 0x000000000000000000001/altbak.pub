module Test.ForeignObjectFromFoldable1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Foreign.Object as Object

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 1000
  let pairs = map (\i -> Tuple ("k" <> show i) (i + 1)) (Array.range 0 (count - 1))
  fixture <- Bench.opaque pairs
  pure do
    xs <- Bench.opaque fixture
    let obj = Object.fromFoldable xs
    pure (Object.fold (\acc _ v -> acc + v) (Object.size obj) obj)
