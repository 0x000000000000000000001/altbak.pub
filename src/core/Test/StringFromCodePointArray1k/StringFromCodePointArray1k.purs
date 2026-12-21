module Test.StringFromCodePointArray1k (prepare) where

import Prelude

import Bench as Bench
import Bench.StringFixtures (checksum)
import Data.Array as Array
import Data.String.CodePoints as CP
import Data.String.Common as String
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 333
  let sample = String.joinWith "" (Array.replicate count "a😀é") <> "z"
  fixture <- Bench.opaque (CP.toCodePointArray sample)
  pure do
    cps <- Bench.opaque fixture
    pure (checksum (CP.fromCodePointArray cps))
