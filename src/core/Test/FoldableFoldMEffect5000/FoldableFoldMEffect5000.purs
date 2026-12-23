module Test.FoldableFoldMEffect5000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Either (Either(..))
import Data.Foldable (foldM)
import Effect (Effect, forE, foreachE)
import Effect.Ref as Ref

prepare :: Effect (Effect Int)
prepare = do
  let xs = Array.mapWithIndex (\i _ -> mod (i * 23 + 7) 997) (Array.replicate 2500 0)
  xs0 <- Bench.opaque xs
  n0 <- Bench.opaque 2500
  pure do
    arr <- Bench.opaque xs0
    n <- Bench.opaque n0
    ref <- Ref.new 0
    forE 0 n \i -> Ref.modify_ (\v -> mod (v + i * 3) 1000003) ref
    foreachE arr \x -> Ref.modify_ (\v -> mod (v + x) 1000003) ref
    let eRes = case foldM (\acc x -> if x < 0 then Left "neg" else Right (mod (acc + x * 5) 1000003)) 0 arr of
          Right v -> v
          Left _ -> -1
    effRes <- foldM (\acc x -> do
      cur <- Ref.read ref
      let nxt = mod (acc + x + mod cur 17) 1000003
      pure nxt
    ) 0 arr
    finalRef <- Ref.read ref
    pure (mod (eRes + effRes + finalRef) 1000003)
