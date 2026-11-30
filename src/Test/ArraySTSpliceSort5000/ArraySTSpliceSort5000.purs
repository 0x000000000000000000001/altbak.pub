module Test.ArraySTSpliceSort5000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST as STArray
import Data.Foldable (foldl)
import Effect (Effect)

runSTWork :: Array Int -> Int
runSTWork xs = ST.run do
  st <- STArray.thaw xs
  ST.for 0 50 \i -> do
    let idx = i * 50
    _ <- STArray.splice idx 2 [idx + 1, idx + 2, idx + 3] st
    pure unit
  _ <- STArray.splice (-5) 2 [999, 998] st
  _ <- STArray.splice 999999 5 [777] st
  ST.for 0 500 \i -> do
    _ <- STArray.poke (i * 7) (mod (i * 53 + 11) 1000) st
    pure unit
  _ <- STArray.push 42 st
  _ <- STArray.sort st
  frozen <- STArray.unsafeFreeze st
  pure (foldl (\acc x -> mod (acc * 3 + x) 1000003) 0 frozen)

prepare :: Effect (Effect Int)
prepare = do
  let xs = Array.mapWithIndex (\i _ -> mod (i * 79 + 17) 5000) (Array.replicate 5000 0)
  xs0 <- Bench.opaque xs
  pure do
    arr <- Bench.opaque xs0
    pure (runSTWork arr)
