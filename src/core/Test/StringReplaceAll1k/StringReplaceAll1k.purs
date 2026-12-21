module Test.StringReplaceAll1k (prepare) where

import Prelude

import Bench as Bench
import Bench.StringFixtures (checksum)
import Data.Array as Array
import Data.String.Common as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 100
  fixture <- Bench.opaque (String.joinWith "" (Array.replicate count "abc_foo_12"))
  pure do
    input <- Bench.opaque fixture
    pat <- Bench.opaque (Pattern "foo")
    rep <- Bench.opaque (Replacement "barbaz")
    pure (checksum (String.replaceAll pat rep input))
