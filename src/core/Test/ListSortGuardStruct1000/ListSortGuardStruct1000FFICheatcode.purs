module Test.ListSortGuardStruct1000FFICheatcode (prepare) where

import Prelude

import Bench as Bench
import Effect (Effect)

foreign import makeAction :: Int -> Effect (Int -> Int)

prepare :: Effect (Effect Int)
prepare = do
  size <- Bench.opaque 1000
  action <- makeAction size
  pure do
    count <- Bench.opaque size
    pure (action count)
