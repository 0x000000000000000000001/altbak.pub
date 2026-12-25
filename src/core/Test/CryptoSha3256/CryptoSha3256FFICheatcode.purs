module Test.CryptoSha3256FFICheatcode (prepare) where

import Prelude

import Bench as Bench
import Effect (Effect)

foreign import makeAction :: Int -> Effect (Int -> Int)

-- Fixture bytes are prepared once; the native action hashes them each call.
prepare :: Effect (Effect Int)
prepare = do
  size <- Bench.opaque 8192
  action <- makeAction size
  pure do
    count <- Bench.opaque size
    pure (action count)
