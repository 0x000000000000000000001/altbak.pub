module Test.PerceusRBTreeCk2000 (prepare) where

import Prelude

import Bench as Bench
import Data.Foldable (foldl)
import Data.List (List(..))
import Effect (Effect)

data Color = Red | Black

data Tree = Leaf | Node Color Tree Int Int Tree

balance1 :: Int -> Int -> Tree -> Tree -> Tree
balance1 kv vv t = case _ of
  Node _ (Node Red l kx vx r1) ky vy r2 ->
    Node Red (Node Black l kx vx r1) ky vy (Node Black r2 kv vv t)
  Node _ l1 ky vy (Node Red l2 kx vx r) ->
    Node Red (Node Black l1 ky vy l2) kx vx (Node Black r kv vv t)
  Node _ l ky vy r ->
    Node Black (Node Red l ky vy r) kv vv t
  Leaf -> Leaf

balance2 :: Tree -> Int -> Int -> Tree -> Tree
balance2 t kv vv = case _ of
  Node _ (Node Red l kx1 vx1 r1) ky vy r2 ->
    Node Red (Node Black t kv vv l) kx1 vx1 (Node Black r1 ky vy r2)
  Node _ l1 ky vy (Node Red l2 kx2 vx2 r2) ->
    Node Red (Node Black t kv vv l1) ky vy (Node Black l2 kx2 vx2 r2)
  Node _ l ky vy r ->
    Node Black t kv vv (Node Red l ky vy r)
  Leaf -> Leaf

isRed :: Tree -> Boolean
isRed = case _ of
  Node Red _ _ _ _ -> true
  _ -> false

ins :: Tree -> Int -> Int -> Tree
ins t kx vx = case t of
  Leaf -> Node Red Leaf kx vx Leaf
  Node Red a ky vy b ->
    if kx < ky then Node Red (ins a kx vx) ky vy b
    else if ky < kx then Node Red a ky vy (ins b kx vx)
    else Node Red a kx vx b
  Node Black a ky vy b ->
    if kx < ky then
      if isRed a then balance1 ky vy b (ins a kx vx)
      else Node Black (ins a kx vx) ky vy b
    else if ky < kx then
      if isRed b then balance2 a ky vy (ins b kx vx)
      else Node Black a ky vy (ins b kx vx)
    else Node Black a kx vx b

setBlack :: Tree -> Tree
setBlack = case _ of
  Node _ l k v r -> Node Black l k v r
  e -> e

insert :: Tree -> Int -> Int -> Tree
insert t k v =
  if isRed t then setBlack (ins t k v)
  else ins t k v

-- Build persistent tree keeping every 5th checkpoint so nodes are genuinely shared.
buildCheckpoints :: Int -> Int -> Tree -> List Tree -> List Tree
buildCheckpoints i n t acc
  | i >= n = Cons t acc
  | otherwise =
      let
        key = mod (i * 37 + 13) n
        t' = insert t key (mod (i * 7 + 1) 997)
        acc' = if mod i 5 == 0 then Cons t' acc else acc
      in
        buildCheckpoints (i + 1) n t' acc'

lookupSum :: Tree -> Int -> Int -> Int -> Int
lookupSum t i stride acc
  | i <= 0 = acc
  | otherwise =
      let v = findVal t (mod (i * stride) 2000)
      in lookupSum t (i - 1) stride (mod (acc + v) 1000003)

findVal :: Tree -> Int -> Int
findVal t k = case t of
  Leaf -> 0
  Node _ l ky vy r ->
    if k < ky then findVal l k
    else if ky < k then findVal r k
    else vy

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 2000
  pure do
    n <- Bench.opaque count
    let snapshots = buildCheckpoints 0 n Leaf Nil
    let total = foldl (\acc tr -> mod (acc * 3 + lookupSum tr 12 167 0) 1000003) 0 snapshots
    pure total
