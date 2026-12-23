module Test.PerceusCFold12 (prepare) where

import Prelude

import Bench as Bench
import Effect (Effect)

data Expr
  = Var Int
  | Val Int
  | Add Expr Expr
  | Mul Expr Expr

mkExpr :: Int -> Int -> Expr
mkExpr n v
  | n == 0 = if v == 0 then Var 1 else Val v
  | otherwise = Add (mkExpr (n - 1) (v + 1)) (mkExpr (n - 1) (max (v - 1) 0))

appendAdd :: Expr -> Expr -> Expr
appendAdd e1 e2 = case e1 of
  Add a b -> Add a (appendAdd b e2)
  _ -> Add e1 e2

appendMul :: Expr -> Expr -> Expr
appendMul e1 e2 = case e1 of
  Mul a b -> Mul a (appendMul b e2)
  _ -> Mul e1 e2

reassoc :: Expr -> Expr
reassoc = case _ of
  Add e1 e2 -> appendAdd (reassoc e1) (reassoc e2)
  Mul e1 e2 -> appendMul (reassoc e1) (reassoc e2)
  e -> e

constFolding :: Expr -> Expr
constFolding = case _ of
  Add e1 e2 ->
    case constFolding e1, constFolding e2 of
      Val a, Val b -> Val (mod (a + b) 1000003)
      Val a, Add e (Val b) -> Add (Val (mod (a + b) 1000003)) e
      Val a, Add (Val b) e -> Add (Val (mod (a + b) 1000003)) e
      a, b -> Add a b
  Mul e1 e2 ->
    case constFolding e1, constFolding e2 of
      Val a, Val b -> Val (mod (a * b) 1000003)
      Val a, Mul e (Val b) -> Mul (Val (mod (a * b) 1000003)) e
      Val a, Mul (Val b) e -> Mul (Val (mod (a * b) 1000003)) e
      a, b -> Mul a b
  e -> e

eval :: Expr -> Int
eval = case _ of
  Var _ -> 0
  Val v -> v
  Add l r -> mod (eval l + eval r) 1000003
  Mul l r -> mod (eval l * eval r) 1000003

prepare :: Effect (Effect Int)
prepare = do
  depth <- Bench.opaque 12
  pure do
    n <- Bench.opaque depth
    let e = mkExpr n 1
    let v1 = eval e
    let v2 = eval (constFolding (reassoc e))
    pure (mod (v1 * 3 + v2) 1000003)
