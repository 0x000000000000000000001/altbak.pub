module Test.TailRecMEffect10000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Effect (Effect)
import Effect.Ref as Ref

prepare :: Effect (Effect Int)
prepare = do
  n0 <- Bench.opaque 10000
  pure do
    n <- Bench.opaque n0
    ref <- Ref.new 1
    tailRecM
      (\i ->
        if i >= n then
          Done <$> Ref.read ref
        else do
          Ref.modify_ (\v -> mod (v * 3 + i + 7) 1000003) ref
          pure (Loop (i + 1))
      )
      0
