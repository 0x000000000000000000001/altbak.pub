module Test.StringToLower1k (prepare) where

import Prelude

import Bench as Bench
import Bench.StringFixtures (checksum)
import Data.Array as Array
import Data.String.Common as String
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 40
  fixture <- Bench.opaque (String.joinWith "" (Array.replicate count "HelloWorld_PureScript2026 "))
  pure do
    input <- Bench.opaque fixture
    pure (checksum (String.toLower input))
