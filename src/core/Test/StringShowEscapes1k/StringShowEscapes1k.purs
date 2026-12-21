module Test.StringShowEscapes1k (prepare) where

import Prelude

import Bench as Bench
import Bench.StringFixtures (checksum)
import Data.Array as Array
import Data.String.Common as String
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 50
  fixture <- Bench.opaque (String.joinWith "" (Array.replicate count "line\"a\\b\tc\n123456789"))
  pure do
    input <- Bench.opaque fixture
    pure (checksum (show input))
