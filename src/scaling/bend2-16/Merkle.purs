-- | Bend 2 benchmark 08: `merkle` (Speck32/64 encrypted stream + Merkle audit + proof).
-- | small: d=4,  probe=13   -> 524568222
-- | big:   d=22, probe=1337 -> 3104235417 (4,194,304 leaves + prover)
module Scaling.Bend2.Merkle (runMerkle, main) where

import Prelude

import Data.Array as Array
import Data.Int.Bits (and, or, shl, xor, zshr)
import Data.Maybe (fromMaybe)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imulHash, imulMix)

roundKey :: Int -> Int
roundKey idx = case idx of
  0 -> 256
  1 -> 5394
  2 -> 24957
  3 -> 5208
  4 -> 26905
  5 -> 30690
  6 -> 3209
  7 -> 52443
  8 -> 61418
  9 -> 20019
  10 -> 30452
  11 -> 22902
  12 -> 61067
  13 -> 56068
  14 -> 17943
  15 -> 62334
  16 -> 34740
  17 -> 36554
  18 -> 60827
  19 -> 14930
  20 -> 33321
  _ -> 60772

speckRun :: Int -> Int -> Int
speckRun x0 y0 = go 22 0 x0 y0
  where
  go rounds idx x y
    | rounds <= 0 = or x (shl y 16)
    | otherwise =
        let
          rx = and (or (zshr x 7) (shl x 9)) 65535
          nx = and (xor (and (rx + y) 65535) (roundKey idx)) 65535
          ry = and (or (shl y 2) (zshr y 14)) 65535
          ny = and (xor ry nx) 65535
        in
          go (rounds - 1) (idx + 1) nx ny

leafHash :: Int -> Int
leafHash b = go 30 (b * 30) (b + 1)
  where
  go cnt blk acc
    | cnt <= 0 = acc
    | otherwise =
        let ct = speckRun (and blk 65535) (and (zshr blk 16) 65535)
        in go (cnt - 1) (blk + 1) (imulHash acc + ct)

hashJoin :: Int -> Int -> Int
hashJoin l r =
  let
    h = xor (imulHash l) r
    h2 = xor (imulMix (h + (-2048144777))) (zshr h 13)
  in
    xor h2 (zshr h2 16)

buildNextLevel :: Array Int -> Array Int
buildNextLevel prev =
  let half = zshr (Array.length prev) 1
  in map
      (\i -> hashJoin (fromMaybe 0 (Array.index prev (shl i 1))) (fromMaybe 0 (Array.index prev (shl i 1 + 1))))
      (Array.range 0 (half - 1))

reduceMerkleLevels :: Array Int -> Int
reduceMerkleLevels cur
  | Array.length cur <= 1 = fromMaybe 0 (Array.index cur 0)
  | otherwise = reduceMerkleLevels (buildNextLevel cur)

buildAndAudit :: Int -> Array Int -> Int
buildAndAudit d leaves =
  let
    levels = buildLevels d leaves []
    audited = Array.foldl auditOneLevel leaves levels
  in
    fromMaybe 0 (Array.index audited 0)
  where
  buildLevels rem cur acc
    | rem <= 0 = acc
    | otherwise =
        let next = buildNextLevel cur
        in buildLevels (rem - 1) next (Array.snoc acc next)

  auditOneLevel prev storedRow =
    Array.mapWithIndex
      (\i stored ->
        let
          l = fromMaybe 0 (Array.index prev (shl i 1))
          r = fromMaybe 0 (Array.index prev (shl i 1 + 1))
          m = hashJoin l r
        in
          m + xor m stored
      )
      storedRow

hashTree :: Int -> Int -> Int
hashTree d start
  | d <= 0 = leafHash start
  | d <= 4 =
      let
        p = d - 1
        l = hashTree p start
        r = hashTree p (start + shl 1 p)
      in
        hashJoin l r
  | otherwise =
      let
        n = shl 1 d
        sub = map (\off -> leafHash (start + off)) (Array.range 0 (n - 1))
      in
        reduceMerkleLevels sub

data Path
  = Pn
  | Pc Int Int Path

pathGen :: Int -> Int -> Int -> Path
pathGen d k b
  | d <= 0 = Pn
  | otherwise =
      let
        p = d - 1
        bit = and (zshr k p) 1
        half = shl 1 p
        sib = hashTree p (if bit == 0 then b + half else b)
        rest = pathGen p k (if bit == 0 then b else b + half)
      in
        Pc bit sib rest

pathVerify :: Path -> Int -> Int
pathVerify Pn lh = lh
pathVerify (Pc side sib rest) lh =
  let hh = pathVerify rest lh
  in if side == 0 then hashJoin hh sib else hashJoin sib hh

runMerkle :: Int -> Int -> Int
runMerkle d probe =
  let
    nLeaves = shl 1 d
    leaves = map leafHash (Array.range 0 (nLeaves - 1))
    root = buildAndAudit d leaves
    prf = pathGen d probe 0
    verified = pathVerify prf (leafHash probe)
  in
    hashJoin root verified

main :: Effect Unit
main = do
  benchCase "merkle/small" 500 (\_ -> runMerkle 4 13)
  benchCase "merkle/big" 1 (\_ -> runMerkle 22 1337)
