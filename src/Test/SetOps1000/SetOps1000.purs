module Test.SetOps1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Set as Set
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  let arrA = Array.mapWithIndex (\i _ -> mod (i * 37 + 11) 1500) (Array.replicate 1000 0)
  let arrB = Array.mapWithIndex (\i _ -> 500 + mod (i * 43 + 7) 1500) (Array.replicate 1000 0)
  let queries = Array.mapWithIndex (\i _ -> mod (i * 29) 2200) (Array.replicate 1000 0)
  a0 <- Bench.opaque arrA
  b0 <- Bench.opaque arrB
  q0 <- Bench.opaque queries
  pure do
    as <- Bench.opaque a0
    bs <- Bench.opaque b0
    qs <- Bench.opaque q0
    let sa = Set.fromFoldable as
    let sb = Set.fromFoldable bs
    let su = Set.union sa sb
    let si = Set.intersection sa sb
    let sd = Set.difference sa sb
    let hits = foldl (\acc x -> if Set.member x su then acc + 1 else acc) 0 qs
    let sSum = foldl (\acc x -> mod (acc + x) 1000003) 0 si + foldl (\acc x -> mod (acc + x) 1000003) 0 sd
    pure (mod (hits * 13 + sSum + Set.size su) 1000003)
