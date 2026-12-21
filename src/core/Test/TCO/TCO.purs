module Test.TCO where

import Prelude
import Effect (Effect)
import Bench as Bench

-- A deeply recursive function (Tail Recursive)
-- In PureScript to JS, it will be transformed into a 'while' loop
-- In Erlang/Scheme, it relies on native VM optimization
deepTailRec :: Int -> Int -> Int
deepTailRec 0 acc = acc
deepTailRec n acc = deepTailRec (n - 1) (acc + (n `mod` 3))

act :: Effect Int
act = do
  dummy <- Bench.opaque 100000
  pure ( deepTailRec dummy 0)

prepare :: Effect (Effect Int)
prepare = pure act
