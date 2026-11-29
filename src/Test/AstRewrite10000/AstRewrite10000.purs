module Test.AstRewrite10000 (prepare) where

import Prelude

import Bench as Bench
import Effect (Effect)

data Expr
  = ELit Int
  | EVar Int
  | ENeg Expr
  | EAdd Expr Expr
  | EMul Expr Expr
  | EIf Expr Expr Expr

buildExpr :: Int -> Int -> Expr
buildExpr n seed
  | n <= 1 =
      if seed `mod` 3 == 0 then EVar (seed `mod` 31)
      else ELit (seed `mod` 7)
  | n == 2 = ENeg (buildExpr 1 ((seed + 1) `mod` 100003))
  | otherwise =
      case seed `mod` 4 of
        0 ->
          let leftN = (n - 1) / 2
              rightN = n - 1 - leftN
          in EAdd (buildExpr leftN ((seed * 3 + 1) `mod` 100003)) (buildExpr rightN ((seed * 5 + 2) `mod` 100003))
        1 ->
          let leftN = (n - 1) / 2
              rightN = n - 1 - leftN
          in EMul (buildExpr leftN ((seed * 7 + 3) `mod` 100003)) (buildExpr rightN ((seed * 11 + 4) `mod` 100003))
        2 -> ENeg (buildExpr (n - 1) ((seed + 13) `mod` 100003))
        _ ->
          let aN = (n - 1) / 3
              bN = (n - 1 - aN) / 2
              cN = n - 1 - aN - bN
          in EIf (buildExpr aN ((seed + 1) `mod` 100003)) (buildExpr bN ((seed + 2) `mod` 100003)) (buildExpr cN ((seed + 3) `mod` 100003))

rewrite :: Expr -> Expr
rewrite = case _ of
  ELit x -> ELit x
  EVar v -> EVar (v + 1)
  ENeg e -> case rewrite e of
    ENeg inner -> inner
    ELit a -> ELit ((10007 - a) `mod` 10007)
    other -> ENeg other
  EAdd l r -> case rewrite l, rewrite r of
    ELit a, ELit b -> ELit ((a + b) `mod` 10007)
    e, ELit 0 -> e
    ELit 0, e -> e
    l', r' -> EAdd l' r'
  EMul l r -> case rewrite l, rewrite r of
    ELit a, ELit b -> ELit ((a * b) `mod` 10007)
    _, ELit 0 -> ELit 0
    ELit 0, _ -> ELit 0
    e, ELit 1 -> e
    ELit 1, e -> e
    l', r' -> EMul l' r'
  EIf c t f -> case rewrite c of
    ELit 0 -> rewrite f
    ELit _ -> rewrite t
    c' -> EIf c' (rewrite t) (rewrite f)

hashExpr :: Expr -> Int
hashExpr = case _ of
  ELit x -> (x * 3 + 1) `mod` 1000003
  EVar v -> (v * 5 + 2) `mod` 1000003
  ENeg e -> (hashExpr e * 7 + 3) `mod` 1000003
  EAdd l r -> (hashExpr l * 11 + hashExpr r * 13 + 5) `mod` 1000003
  EMul l r -> (hashExpr l * 17 + hashExpr r * 19 + 7) `mod` 1000003
  EIf c t f -> (hashExpr c * 23 + hashExpr t * 29 + hashExpr f * 31 + 11) `mod` 1000003

prepare :: Effect (Effect Int)
prepare = do
  size <- Bench.opaque 10000
  fixture <- Bench.opaque (buildExpr size 17)
  pure do
    ast <- Bench.opaque fixture
    pure (hashExpr (rewrite ast))
