module Test.RecordBuilderRowOps1000 (prepare) where

import Prelude

import Bench as Bench
import Effect (Effect)
import Record as Record
import Record.Builder as Builder
import Type.Proxy (Proxy(..))

type BaseRec = { a :: Int, b :: String, c :: Int, d :: Boolean }

loop :: Int -> Int -> BaseRec -> Int -> Int
loop i n base acc
  | i >= n = acc
  | otherwise =
      let built = Builder.build
            ( Builder.insert (Proxy :: Proxy "extra") (i * 3 + 1)
                <<< Builder.modify (Proxy :: Proxy "a") (\x -> x + i)
                <<< Builder.rename (Proxy :: Proxy "c") (Proxy :: Proxy "count")
                <<< Builder.delete (Proxy :: Proxy "d")
                <<< Builder.merge { tag: "v1" }
            )
            base
          expected = { a: base.a + i, b: base.b, count: base.c, extra: i * 3 + 1, tag: "v1" }
          eqScore = if Record.equal built expected then 1 else 0
      in loop (i + 1) n base (mod (acc + built.a + built.extra + eqScore) 1000003)

prepare :: Effect (Effect Int)
prepare = do
  n0 <- Bench.opaque 1000
  base0 <- Bench.opaque { a: 10, b: "alpha", c: 99, d: true }
  pure do
    n <- Bench.opaque n0
    b <- Bench.opaque base0
    pure (loop 0 n b 0)
