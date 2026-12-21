module Test.StringSort100 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Enum (fromEnum)
import Data.FoldableWithIndex (foldlWithIndex)
import Data.Maybe (maybe)
import Data.String.CodeUnits as CU
import Effect (Effect)

mkWord :: Int -> String
mkWord i = "word_" <> show ((i * 73 + 19) `mod` 97) <> "_" <> show i

score :: Int -> Int -> String -> Int
score idx acc s =
  let firstCode = maybe 0 fromEnum (CU.charAt 5 s)
  in acc + (1 + idx `mod` 3) * (CU.length s * 17 + firstCode)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 100
  fixture <- Bench.opaque (map mkWord (Array.range 0 (count - 1)))
  pure do
    words <- Bench.opaque fixture
    pure (foldlWithIndex score 0 (Array.sort words))
