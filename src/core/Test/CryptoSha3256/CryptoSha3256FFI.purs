module Test.CryptoSha3256FFI (prepare) where

import Prelude

import Bench as Bench
import Effect (Effect)

foreign import makeAction :: Int -> Effect (Int -> Int)

-- Immutable 8 KiB fixture is prepared once; the native action hashes it each call.
prepare :: Effect (Effect Int)
prepare = do
  size <- Bench.opaque 8192
  action <- makeAction size
  pure do
    count <- Bench.opaque size
    pure (action count)
