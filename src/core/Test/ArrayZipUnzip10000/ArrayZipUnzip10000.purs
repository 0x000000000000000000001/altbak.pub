module Test.ArrayZipUnzip10000 (prepare) where

import Prelude

import Bench as Bench
import Bench.ArrayFixtures (prepareRange, weightedChecksum)
import Data.Array as Array
import Data.Tuple (Tuple(..))
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  xs0 <- prepareRange 10000
  ys0 <- Bench.opaque (map (\x -> (x `mod` 500) + 1) xs0)
  pure do
    xs <- Bench.opaque xs0
    ys <- Bench.opaque ys0
    let Tuple left right = Array.unzip (Array.zip xs ys)
    pure (weightedChecksum left + weightedChecksum right)
