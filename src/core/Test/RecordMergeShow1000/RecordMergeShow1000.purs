module Test.RecordMergeShow1000 (prepare) where

import Prelude

import Bench as Bench
import Data.String.CodeUnits as CU
import Effect (Effect)
import Record as Record

type LeftRec = { a :: Int, b :: String, c :: Boolean }
type RightRec = { d :: Int, e :: String, f :: Int }

loop :: Int -> Int -> LeftRec -> RightRec -> Int -> Int
loop i n l r acc
  | i >= n = acc
  | otherwise =
      let merged = Record.merge (l { a = l.a + i }) (r { f = r.f + i })
      in loop (i + 1) n l r (acc + CU.length (show merged))

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 1000
  l0 <- Bench.opaque { a: 1, b: "hello", c: true }
  r0 <- Bench.opaque { d: 42, e: "world", f: 7 }
  pure do
    n <- Bench.opaque count
    l <- Bench.opaque l0
    r <- Bench.opaque r0
    pure (loop 0 n l r 0)
