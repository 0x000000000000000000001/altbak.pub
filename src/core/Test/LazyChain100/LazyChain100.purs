module Test.LazyChain100 (prepare) where

import Prelude

import Bench as Bench
import Data.Lazy (Lazy, defer, force)
import Effect (Effect)

buildChain :: Int -> Lazy Int -> Lazy Int
buildChain 0 l = l
buildChain k l =
  let mapped = map (\x -> (x + k) `mod` 1000003) l
      bound = mapped >>= \x -> defer \_ -> (x * 2 + 1) `mod` 1000003
      applied = (\a b -> (a + b) `mod` 1000003) <$> bound <*> defer \_ -> k
  in buildChain (k - 1) applied

runRounds :: Int -> Int -> Int -> Int
runRounds 0 _ acc = acc
runRounds r depth acc =
  let base = defer \_ -> r
  in runRounds (r - 1) depth (acc + force (buildChain depth base))

prepare :: Effect (Effect Int)
prepare = do
  depth <- Bench.opaque 100
  rounds <- Bench.opaque 10
  pure do
    d <- Bench.opaque depth
    r <- Bench.opaque rounds
    pure (runRounds r d 0)
