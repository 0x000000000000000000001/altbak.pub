module Test.DslExprEval500 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Char (toCharCode)
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String.CodeUnits as CU
import Data.Tuple (Tuple(..))
import Effect (Effect)

data Expr
  = Lit Int
  | Var String
  | Add Expr Expr
  | Sub Expr Expr
  | Mul Expr Expr
  | Let String Expr Expr
  | IfPos Expr Expr Expr

skipWs :: String -> Int -> Int
skipWs s i = case CU.charAt i s of
  Just ' ' -> skipWs s (i + 1)
  _ -> i

isDigit :: Char -> Boolean
isDigit c = c >= '0' && c <= '9'

isAlpha :: Char -> Boolean
isAlpha c = c >= 'a' && c <= 'z'

parseNum :: String -> Int -> Int -> Tuple Int Int
parseNum s i acc = case CU.charAt i s of
  Just c | isDigit c ->
    parseNum s (i + 1) (acc * 10 + (toCharCode c - 48))
  _ -> Tuple acc i

parseIdent :: String -> Int -> Int -> Tuple String Int
parseIdent s start i = case CU.charAt i s of
  Just c | isAlpha c || isDigit c -> parseIdent s start (i + 1)
  _ -> Tuple (CU.slice start i s) i

parseExpr :: String -> Int -> Tuple Expr Int
parseExpr s i0 =
  let i = skipWs s i0
  in case CU.charAt i s of
    Just 'l' | CU.slice i (i + 4) s == "let " ->
      let
        Tuple name i1 = parseIdent s (skipWs s (i + 4)) (skipWs s (i + 4))
        iEq = skipWs s i1
        Tuple rhs i2 = parseExpr s (iEq + 1)
        iIn = skipWs s i2
        Tuple body i3 = parseExpr s (iIn + 3)
      in
        Tuple (Let name rhs body) i3
    Just 'i' | CU.slice i (i + 3) s == "if " ->
      let
        Tuple cond i1 = parseExpr s (i + 3)
        iQ = skipWs s i1
        Tuple tBr i2 = parseExpr s (iQ + 1)
        iC = skipWs s i2
        Tuple fBr i3 = parseExpr s (iC + 1)
      in
        Tuple (IfPos cond tBr fBr) i3
    _ -> parseAdd s i

parseAdd :: String -> Int -> Tuple Expr Int
parseAdd s i0 =
  let Tuple lhs i1 = parseMul s i0
  in go lhs i1
  where
  go acc i =
    let j = skipWs s i
    in case CU.charAt j s of
      Just '+' ->
        let Tuple rhs k = parseMul s (j + 1)
        in go (Add acc rhs) k
      Just '-' ->
        let Tuple rhs k = parseMul s (j + 1)
        in go (Sub acc rhs) k
      _ -> Tuple acc j

parseMul :: String -> Int -> Tuple Expr Int
parseMul s i0 =
  let Tuple lhs i1 = parseAtom s i0
  in go lhs i1
  where
  go acc i =
    let j = skipWs s i
    in case CU.charAt j s of
      Just '*' ->
        let Tuple rhs k = parseAtom s (j + 1)
        in go (Mul acc rhs) k
      _ -> Tuple acc j

parseAtom :: String -> Int -> Tuple Expr Int
parseAtom s i0 =
  let i = skipWs s i0
  in case CU.charAt i s of
    Just '(' ->
      let
        Tuple e i1 = parseExpr s (i + 1)
        i2 = skipWs s i1
      in
        Tuple e (i2 + 1)
    Just c | isDigit c ->
      let Tuple n i1 = parseNum s i 0
      in Tuple (Lit n) i1
    Just c | isAlpha c ->
      let Tuple name i1 = parseIdent s i i
      in Tuple (Var name) i1
    _ -> Tuple (Lit 0) i

eval :: Map String Int -> Expr -> Int
eval env = case _ of
  Lit n -> n
  Var name -> fromMaybe 0 (Map.lookup name env)
  Add a b -> mod (eval env a + eval env b) 1000003
  Sub a b -> mod (eval env a - eval env b + 1000003) 1000003
  Mul a b -> mod (eval env a * eval env b) 1000003
  Let name rhs body ->
    let v = eval env rhs
    in eval (Map.insert name v env) body
  IfPos c t f ->
    if eval env c > 0 then eval env t else eval env f

mkProgram :: Int -> String
mkProgram i =
  let
    a = show (mod (i * 7 + 3) 41 + 1)
    b = show (mod (i * 11 + 5) 29 + 1)
    c = show (mod (i * 13 + 2) 19 + 1)
  in
    "let x = " <> a <> " * " <> b <> " + " <> c
      <> " in let y = x - " <> b <> " * 3 in if y ? (x + y) * " <> c <> " : x * 2 + " <> a

prepare :: Effect (Effect Int)
prepare = do
  progs0 <- Bench.opaque (map mkProgram (Array.range 0 499))
  pure do
    progs <- Bench.opaque progs0
    let
      total = foldl
        (\acc src ->
          let Tuple expr _ = parseExpr src 0
          in mod (acc * 31 + eval Map.empty expr) 1000003
        )
        0
        progs
    pure total
