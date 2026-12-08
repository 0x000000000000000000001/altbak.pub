module Test.PerceusDeriv6 (prepare) where

import Prelude

import Bench as Bench
import Effect (Effect)

data Expr
  = Val Int
  | Var Int
  | Add Expr Expr
  | Mul Expr Expr
  | Pow Expr Expr
  | Ln Expr

pown :: Int -> Int -> Int
pown a n = go n 1
  where
  go k acc
    | k <= 0 = acc
    | otherwise = go (k - 1) (mod (acc * a) 1000003)

addE :: Expr -> Expr -> Expr
addE a b = case a, b of
  Val n, Val m -> Val (mod (n + m) 1000003)
  Val 0, f -> f
  f, Val 0 -> f
  f, Val n -> addE (Val n) f
  Val n, Add (Val m) f -> addE (Val (mod (n + m) 1000003)) f
  f, Add (Val n) g -> addE (Val n) (addE f g)
  Add f g, h -> addE f (addE g h)
  f, g -> Add f g

mulE :: Expr -> Expr -> Expr
mulE a b = case a, b of
  Val n, Val m -> Val (mod (n * m) 1000003)
  Val 0, _ -> Val 0
  _, Val 0 -> Val 0
  Val 1, f -> f
  f, Val 1 -> f
  f, Val n -> mulE (Val n) f
  Val n, Mul (Val m) f -> mulE (Val (mod (n * m) 1000003)) f
  f, Mul (Val n) g -> mulE (Val n) (mulE f g)
  Mul f g, h -> mulE f (mulE g h)
  f, g -> Mul f g

powE :: Expr -> Expr -> Expr
powE a b = case a, b of
  Val m, Val n -> Val (pown m n)
  _, Val 0 -> Val 1
  f, Val 1 -> f
  Val 0, _ -> Val 0
  f, g -> Pow f g

lnE :: Expr -> Expr
lnE = case _ of
  Val 1 -> Val 0
  f -> Ln f

d :: Int -> Expr -> Expr
d x = case _ of
  Val _ -> Val 0
  Var y -> if x == y then Val 1 else Val 0
  Add f g -> addE (d x f) (d x g)
  Mul f g -> addE (mulE f (d x g)) (mulE g (d x f))
  Pow f g -> mulE (powE f g) (addE (mulE (mulE g (d x f)) (powE f (Val (-1)))) (mulE (lnE f) (d x g)))
  Ln f -> mulE (d x f) (powE f (Val (-1)))

countNodes :: Expr -> Int
countNodes = case _ of
  Val _ -> 1
  Var _ -> 1
  Add f g -> 1 + countNodes f + countNodes g
  Mul f g -> 1 + countNodes f + countNodes g
  Pow f g -> 1 + countNodes f + countNodes g
  Ln f -> 1 + countNodes f

nest :: Int -> Expr -> Int -> Int
nest i e acc
  | i <= 0 = acc
  | otherwise =
      let
        e' = d 1 e
        c = countNodes e'
      in
        nest (i - 1) e' (mod (acc * 31 + c) 1000003)

prepare :: Effect (Effect Int)
prepare = do
  steps <- Bench.opaque 6
  pure do
    n <- Bench.opaque steps
    pure (nest n (Pow (Var 1) (Var 1)) 0)
