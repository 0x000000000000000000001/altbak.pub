module Test.IntFromStringLoop1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Int as Int
import Data.Maybe (fromMaybe)
import Effect (Effect)

mkSample :: Int -> String
mkSample i = case i `mod` 4 of
  0 -> show (i * 13 + 7)
  1 -> show (negate (i * 7 + 3))
  2 -> "notanint" <> show i
  _ -> show (i * 5 + 11)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 1000
  fixture <- Bench.opaque (map mkSample (Array.range 0 (count - 1)))
  pure do
    samples <- Bench.opaque fixture
    pure (Array.foldl (\acc s -> acc + fromMaybe (-1) (Int.fromString s)) 0 samples)
