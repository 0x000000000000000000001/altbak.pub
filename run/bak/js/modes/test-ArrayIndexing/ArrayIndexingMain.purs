module ArrayIndexingMain (main) where

import Prelude (pure)
import Effect (Effect)
import Test.ArrayIndexing (BoxedArray, nativeReads, boxedReads)

-- Retain both diagnostic roots through a valid Effect entrypoint. The timing
-- drivers call the kernels directly and never execute this wrapper.
main :: Effect
  { nativeReads :: Array Int -> Int -> Int -> Int -> Int
  , boxedReads :: BoxedArray -> Int -> Int -> Int -> Int
  }
main = pure { nativeReads, boxedReads }
