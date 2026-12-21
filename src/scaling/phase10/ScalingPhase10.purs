-- | Phase 10 irregular parallelism, trees, and Control.Parallel scaling suite:
-- | N-Queens, asymmetric binary AST fold & map, Record+String mergeSort,
-- | and Control.Parallel (4-way Applicative fork-join + List/Map parTraverse).
-- | 100% standard PureScript, zero FFI, 0 GPU (pure CPU 1c -> P-cores / all-cores).
module ScalingPhase10 (main) where

import Prelude

import Bench as Bench
import Control.Parallel (parTraverse, parallel, sequential)
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int (toNumber)
import Data.Int.Bits ((.&.), (.^.), (.|.), shl, zshr)
import Data.List as List
import Data.Map as Map
import Data.Maybe (fromMaybe)
import Data.String.CodeUnits as SCU
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Aff (Aff, launchAff_)
import Effect.Class (liftEffect)
import Effect.Console (error, log)

bitMix :: Int -> Int -> Int
bitMix rounds x = go rounds x
  where
  go r acc
    | r <= 0 = acc
    | otherwise =
        let a = (shl acc 5) .^. (zshr acc 3) + (acc * 13) + 17
        in go (r - 1) (a .^. (zshr a 7))

-- 1. N-Queens (irregular combinatorial divide-and-conquer search tree)
queensRange :: Int -> Int -> Int -> Int -> Int -> Int -> Int -> Int
queensRange n row cols d1 d2 lo hi
  | row == n = 1
  | lo > hi = 0
  | lo == hi =
      let bit = shl 1 lo
      in if ((cols .|. d1 .|. d2) .&. bit) /= 0 then 0
         else queensRange n (row + 1) (cols .|. bit) (shl (d1 .|. bit) 1) (zshr (d2 .|. bit) 1) 0 (n - 1)
  | otherwise =
      let mid = (lo + hi) / 2
      in queensRange n row cols d1 d2 lo mid + queensRange n row cols d1 d2 (mid + 1) hi

runQueens :: Int -> Int
runQueens n = queensRange n 0 0 0 0 0 (n - 1)

-- 2. Asymmetric binary AST tree fold & map (recursive ADT)
data ExprTree
  = Leaf Int
  | Node ExprTree ExprTree Int

buildAsymTree :: Int -> Int -> ExprTree
buildAsymTree depth seed
  | depth <= 0 = Leaf seed
  | otherwise =
      let dl = depth - 1
          dr = if depth >= 3 && (seed .&. 3) == 0 then depth - 2 else depth - 1
      in Node (buildAsymTree dl (seed * 3 + 1)) (buildAsymTree dr (seed * 5 + 7)) seed

treeFold :: ExprTree -> Int
treeFold (Leaf v) = bitMix 24 v
treeFold (Node l r v) = (treeFold l + treeFold r) .^. v

treeMap :: ExprTree -> ExprTree
treeMap (Leaf v) = Leaf (bitMix 24 v)
treeMap (Node l r v) = Node (treeMap l) (treeMap r) (v + 1)

treeChecksum :: ExprTree -> Int
treeChecksum (Leaf v) = v
treeChecksum (Node l r v) = (treeChecksum l * 31 + treeChecksum r) .^. v

-- 3. Pure divide-and-conquer mergeSort on Record with String payload
type Item = { key :: Int, tag :: String }

mergeItems :: Array Item -> Array Item -> Array Item
mergeItems xs ys = go 0 0 []
  where
  nx = Array.length xs
  ny = Array.length ys
  go i j acc
    | i >= nx && j >= ny = acc
    | i >= nx = acc <> Array.drop j ys
    | j >= ny = acc <> Array.drop i xs
    | otherwise =
        let a = fromMaybe { key: 0, tag: "" } (Array.index xs i)
            b = fromMaybe { key: 0, tag: "" } (Array.index ys j)
        in if a.key < b.key || (a.key == b.key && a.tag <= b.tag)
           then go (i + 1) j (Array.snoc acc a)
           else go i (j + 1) (Array.snoc acc b)

mergeSortItems :: Array Item -> Array Item
mergeSortItems xs =
  let n = Array.length xs
  in if n <= 32 then Array.sortBy (\a b -> compare a.key b.key <> compare a.tag b.tag) xs
     else
       let mid = n / 2
           left = mergeSortItems (Array.take mid xs)
           right = mergeSortItems (Array.drop mid xs)
       in mergeItems left right

mkItems :: Int -> Array Item
mkItems n = map (\i ->
  let h = bitMix 4 (i * 1664525 + 1013904223)
      k = h .&. 65535
      t = case h .&. 3 of
        0 -> "alpha-" <> show (k .&. 15)
        1 -> "beta-" <> show (k .&. 15)
        2 -> "gamma-" <> show (k .&. 15)
        _ -> "delta-" <> show (k .&. 15)
  in { key: k, tag: t }
) (Array.range 0 (n - 1))

hashItems :: Array Item -> Int
hashItems xs = foldl (+) 0 (Array.mapWithIndex (\i it -> (i + 1) * (it.key + SCU.length it.tag)) xs)

-- 4. Control.Parallel: 4-way Applicative fork-join + List & Map parTraverse
heavyChunkSum :: Int -> Int -> Int
heavyChunkSum start count = go count start 0
  where
  go rem i acc
    | rem <= 0 = acc
    | otherwise = go (rem - 1) (i + 1) (acc + bitMix 28 (i * 19 + 7))

combine4 :: Int -> Int -> Int -> Int -> Int
combine4 a b c d = ((a + b) .^. c) + d

runParCtrl :: Int -> List.List Int -> Map.Map Int Int -> Aff Int
runParCtrl n xsList mp = do
  let q = max 1 (n / 4)
  apRes <- sequential $
    combine4
      <$> parallel (pure (heavyChunkSum 0 q))
      <*> parallel (pure (heavyChunkSum q q))
      <*> parallel (pure (heavyChunkSum (q * 2) q))
      <*> parallel (pure (heavyChunkSum (q * 3) q))
  ysList <- parTraverse (\x -> pure (bitMix 24 (x * 13 + 3))) xsList
  let listSum = foldl (+) 0 ysList
  mp2 <- parTraverse (\v -> pure (bitMix 24 v)) mp
  let mapSum = foldl (+) 0 mp2
  pure ((apRes .^. listSum) + mapSum)

benchSync :: String -> Int -> (Unit -> Int) -> Effect Unit
benchSync label iters fn = do
  error ("@@ROW " <> label)
  first <- Bench.opaque (fn unit)
  t0 <- Bench.benchNow
  let
    go n acc
      | n <= 0 = pure acc
      | otherwise = do
          v <- Bench.opaque (fn unit)
          go (n - 1) v
  _ <- go iters first
  t1 <- Bench.benchNow
  let us = (t1 - t0) / toNumber iters
  log $ label <> "|" <> show first <> "|" <> show us

benchAff :: String -> Int -> (Unit -> Aff Int) -> Aff Unit
benchAff label iters fn = do
  liftEffect $ error ("@@ROW " <> label)
  first <- fn unit
  t0 <- liftEffect Bench.benchNow
  let
    go n acc
      | n <= 0 = pure acc
      | otherwise = do
          v <- fn unit
          go (n - 1) v
  _ <- go iters first
  t1 <- liftEffect Bench.benchNow
  let us = (t1 - t0) / toNumber iters
  liftEffect $ log $ label <> "|" <> show first <> "|" <> show us

main :: Effect Unit
main = launchAff_ do
  let tSmall = buildAsymTree 4 42
  let tMid = buildAsymTree 14 42
  let tBig = buildAsymTree 19 42
  let mMid = buildAsymTree 13 99
  let mBig = buildAsymTree 18 99
  let arrSmall = mkItems 128
  let arrMid = mkItems 8000
  let arrBig = mkItems 100000

  liftEffect do
    benchSync "queens/small" 30 (\_ -> runQueens 8)
    benchSync "queens/mid" 3 (\_ -> runQueens 12)
    benchSync "queens/big" 1 (\_ -> runQueens 14)

    benchSync "tree-fold/small" 500 (\_ -> treeFold tSmall)
    benchSync "tree-fold/mid" 20 (\_ -> treeFold tMid)
    benchSync "tree-fold/big" 3 (\_ -> treeFold tBig)

    benchSync "tree-map/small" 200 (\_ -> treeChecksum (treeMap tSmall))
    benchSync "tree-map/mid" 10 (\_ -> treeChecksum (treeMap mMid))
    benchSync "tree-map/big" 2 (\_ -> treeChecksum (treeMap mBig))

    benchSync "mergesort/small" 100 (\_ -> hashItems (mergeSortItems arrSmall))
    benchSync "mergesort/mid" 3 (\_ -> hashItems (mergeSortItems arrMid))
    benchSync "mergesort/big" 1 (\_ -> hashItems (mergeSortItems arrBig))

  let listSmall = List.fromFoldable (Array.range 0 31)
  let mapSmall = Map.fromFoldable (map (\i -> Tuple i (i * 7 + 1)) (Array.range 0 31))
  let listMid = List.fromFoldable (Array.range 0 1999)
  let mapMid = Map.fromFoldable (map (\i -> Tuple i (i * 7 + 1)) (Array.range 0 1999))
  let listBig = List.fromFoldable (Array.range 0 39999)
  let mapBig = Map.fromFoldable (map (\i -> Tuple i (i * 7 + 1)) (Array.range 0 7999))

  benchAff "par-ctrl/small" 20 (\_ -> runParCtrl 32 listSmall mapSmall)
  benchAff "par-ctrl/mid" 3 (\_ -> runParCtrl 2000 listMid mapMid)
  benchAff "par-ctrl/big" 2 (\_ -> runParCtrl 40000 listBig mapBig)
