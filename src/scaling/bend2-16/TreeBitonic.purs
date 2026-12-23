-- | Bend 2 benchmark 14: `tree-bitonic` (tree-shaped bitonic sorting network over 2^SIZE leaves).
-- | small: size=6  -> 2456042130 (64 leaves)
-- | big:   size=23 -> 3787129428 (8,388,608 leaves)
module Scaling.Bend2.TreeBitonic (runTreeBitonic, main) where

import Prelude

import Data.Int.Bits (and, xor)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imulHash, imulMix, imulSalt, ugt, ulte, wordPrng)

data BTree
  = BLeaf Int
  | BNode BTree BTree

type Stat = { lo :: Int, hi :: Int, ok :: Int, mx :: Int }

wordKey :: Int -> Int
wordKey i = wordPrng (imulHash (i + 1))

warpLeaf :: Int -> Int -> Int -> BTree
warpLeaf x y s =
  if xor s (if ugt x y then 1 else 0) /= 0 then
    BNode (BLeaf y) (BLeaf x)
  else
    BNode (BLeaf x) (BLeaf y)

warpZip :: BTree -> BTree -> BTree
warpZip wa wb = case wa, wb of
  BNode a0 a1, BNode b0 b1 -> BNode (BNode a0 b0) (BNode a1 b1)
  _, _ -> BLeaf 0

treeWarp :: BTree -> BTree -> Int -> BTree
treeWarp x y s = case x, y of
  BLeaf xv, BLeaf yv -> warpLeaf xv yv s
  BNode a b, BNode c d ->
    let
      wa = treeWarp a c s
      wb = treeWarp b d s
    in
      warpZip wa wb
  _, _ -> BLeaf 0

warpNode :: BTree -> Int -> BTree
warpNode t s = case t of
  BLeaf _ -> t
  BNode a b -> treeWarp a b s

treeFlow :: Int -> Int -> BTree -> BTree
treeFlow d s w
  | d <= 0 = w
  | otherwise = case w of
      BLeaf _ -> w
      BNode a b ->
        let
          fa = treeFlow (d - 1) s (warpNode a s)
          fb = treeFlow (d - 1) s (warpNode b s)
        in
          BNode fa fb

treeBsort :: Int -> Int -> Int -> BTree
treeBsort d s x
  | d <= 0 = BLeaf (wordKey x)
  | otherwise =
      let
        sa = treeBsort (d - 1) 0 (x * 2 + 1)
        sb = treeBsort (d - 1) 1 (x * 2)
      in
        treeFlow (d - 1) s (treeWarp sa sb s)

statJoin :: Stat -> Stat -> Stat
statJoin a b =
  { lo: a.lo
  , hi: b.hi
  , ok: if ulte a.hi b.lo then and a.ok b.ok else 0
  , mx: imulHash a.mx + b.mx
  }

treeScan :: BTree -> Stat
treeScan t = case t of
  BLeaf v -> { lo: v, hi: v, ok: 1, mx: v }
  BNode l r -> statJoin (treeScan l) (treeScan r)

statOut :: Stat -> Int
statOut s =
  xor (imulHash s.mx) (s.hi + imulSalt s.lo) + imulMix s.ok

runTreeBitonic :: Int -> Int
runTreeBitonic size = statOut (treeScan (treeBsort size 0 0))

main :: Effect Unit
main = do
  benchCase "tree-bitonic/small" 500 (\_ -> runTreeBitonic 6)
  benchCase "tree-bitonic/big" 1 (\_ -> runTreeBitonic 23)
