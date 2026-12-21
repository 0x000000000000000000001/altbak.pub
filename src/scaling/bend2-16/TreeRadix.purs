-- | Bend 2 benchmark 16: `tree-radix` (binary trie radix sort over 2^DEPTH 24-bit keys).
-- | small: depth=6  -> 708564684  (64 keys)
-- | big:   depth=22 -> 1998173798 (4,194,304 keys)
module Scaling.Bend2.TreeRadix (runTreeRadix, main) where

import Prelude

import Data.Int.Bits (and, xor)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imulHash, imulMix, imulSalt, wordPrng)

data RArr
  = REmp
  | RSingle Int
  | RConcat RArr RArr

data RTrie
  = TFree
  | TBusy
  | TNode RTrie RTrie

type Chk =
  { nil :: Boolean
  , lo :: Int
  , hi :: Int
  , ok :: Int
  , cnt :: Int
  , sum :: Int
  }

key24 :: Int -> Int
key24 i = and (wordPrng (imulHash (i + 1))) 16777215

genArr :: Int -> Int -> RArr
genArr n x
  | n <= 0 = RSingle (key24 x)
  | otherwise =
      let
        l = genArr (n - 1) (x * 2)
        r = genArr (n - 1) (x * 2 + 1)
      in
        RConcat l r

radixInsert :: Int -> Int -> Int -> RTrie -> RTrie
radixInsert i n k r
  | i <= 0 = r
  | otherwise =
      let next = if and n k == 0 then TNode r TFree else TNode TFree r
      in radixInsert (i - 1) n (k * 2) next

mergeTrie :: RTrie -> RTrie -> RTrie
mergeTrie a b = case a, b of
  TFree, y -> y
  TBusy, _ -> TBusy
  x, TFree -> x
  _, TBusy -> TBusy
  TNode al ar, TNode bl br ->
    let
      l = mergeTrie al bl
      r = mergeTrie ar br
    in
      TNode l r

toMap :: RArr -> RTrie
toMap a = case a of
  REmp -> TFree
  RSingle v -> radixInsert 24 v 1 TBusy
  RConcat l r ->
    let
      ml = toMap l
      mr = toMap r
    in
      mergeTrie ml mr

toArr :: RTrie -> Int -> RArr
toArr m k = case m of
  TFree -> REmp
  TBusy -> RSingle k
  TNode l r ->
    let
      al = toArr l (k * 2)
      ar = toArr r (k * 2 + 1)
    in
      RConcat al ar

chkJoin :: Chk -> Chk -> Chk
chkJoin a b
  | a.nil = b
  | b.nil = a
  | otherwise =
      { nil: false
      , lo: a.lo
      , hi: b.hi
      , ok: and (and a.ok b.ok) (if a.hi < b.lo then 1 else 0)
      , cnt: a.cnt + b.cnt
      , sum: a.sum + b.sum
      }

chkArr :: RArr -> Chk
chkArr a = case a of
  REmp -> { nil: true, lo: 0, hi: 0, ok: 0, cnt: 0, sum: 0 }
  RSingle w -> { nil: false, lo: w, hi: w, ok: 1, cnt: 1, sum: w }
  RConcat l r -> chkJoin (chkArr l) (chkArr r)

chkOut :: Chk -> Int
chkOut c
  | c.nil = 0
  | otherwise =
      xor (c.sum + imulHash c.cnt) (c.hi + imulSalt c.lo) + imulMix c.ok

runTreeRadix :: Int -> Int
runTreeRadix depth =
  chkOut (chkArr (toArr (toMap (genArr depth 0)) 0))

main :: Effect Unit
main = do
  benchCase "tree-radix/small" 500 (\_ -> runTreeRadix 6)
  benchCase "tree-radix/big" 1 (\_ -> runTreeRadix 22)
