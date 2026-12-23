module Test.NumberFromStringLoop1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Int as Int
import Data.Maybe (fromMaybe)
import Data.Number as Number
import Effect (Effect)

mkSample :: Int -> String
mkSample i = case i `mod` 4 of
  0 -> show (i `mod` 97) <> ".25"
  1 -> "-" <> show ((i `mod` 53) + 1) <> ".5"
  2 -> show ((i `mod` 9) + 1) <> ".5e2"
  _ -> "badnum" <> show i

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 1000
  fixture <- Bench.opaque (map mkSample (Array.range 0 (count - 1)))
  pure do
    samples <- Bench.opaque fixture
    let total = Array.foldl (\acc s -> acc + fromMaybe (-1.0) (Number.fromString s)) 0.0 samples
    pure (Int.floor (total * 100.0))
