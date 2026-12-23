module Test.FoldableFoldMapString100 (prepare) where

import Prelude

import Bench as Bench
import Bench.ArrayFixtures (prepareRange)
import Bench.StringFixtures (checksum)
import Data.Foldable (foldMap)
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  input <- prepareRange 100
  pure do
    values <- Bench.opaque input
    pure (checksum (foldMap (\x -> show x <> ",") values))
