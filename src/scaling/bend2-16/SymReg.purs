-- | Bend 2 benchmark 12: `symreg` (symbolic regression: 2^SIZE depth-5 ASTs,
-- | recursive ADT interpreter, tournament reduction, 32-round hill-climbing).
-- | small: size=4,  pts=16,  rounds=4  -> 1329786389
-- | big:   size=18, pts=110, rounds=32 -> 2383953211 (262,144 candidate ASTs)
module Scaling.Bend2.SymReg (runSymReg, main) where

import Prelude

import Data.Int.Bits (and, xor, zshr)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imul32, imulHash, imulLcgA, imulLcgB, ult, wordPrng)

data Expr
  = Var
  | Lit Int
  | Add Expr Expr
  | Sub Expr Expr
  | Mul Expr Expr
  | Xor Expr Expr

type Sel = { fit :: Int, seed :: Int, sum :: Int }

hashConst :: Int
hashConst = -1640531535 -- 0x9E3779B1 = 2654435761u

saltConst :: Int
saltConst = 340573321

valueDiff :: Int -> Int -> Int
valueDiff a b = if ult a b then b - a else a - b

exprGen :: Int -> Int -> Expr
exprGen d h
  | d <= 0 =
      if and (zshr h 8) 1 == 0 then Var
      else Lit (and h 255)
  | otherwise =
      let
        a = exprGen (d - 1) (wordPrng (xor h hashConst))
        b = exprGen (d - 1) (wordPrng (h + saltConst))
      in
        case and h 3 of
          0 -> Add a b
          1 -> Sub a b
          2 -> Mul a b
          _ -> Xor a b

exprEval :: Expr -> Int -> Int
exprEval e x = case e of
  Var -> x
  Lit v -> v
  Add a b -> exprEval a x + exprEval b x
  Sub a b -> exprEval a x - exprEval b x
  Mul a b -> imul32 (exprEval a x) (exprEval b x)
  Xor a b -> xor (exprEval a x) (exprEval b x)

exprSize :: Expr -> Int
exprSize e = case e of
  Var -> 1
  Lit _ -> 1
  Add a b -> 1 + exprSize a + exprSize b
  Sub a b -> 1 + exprSize a + exprSize b
  Mul a b -> 1 + exprSize a + exprSize b
  Xor a b -> 1 + exprSize a + exprSize b

fitnessLoop :: Int -> Expr -> Int -> Int
fitnessLoop j e acc
  | j <= 0 = acc + exprSize e * 8
  | otherwise =
      let
        x = j - 1
        p = exprEval e x
        t = x * x + (3 * x + 7)
      in
        fitnessLoop x e (acc + valueDiff p t)

candidateEval :: Int -> Int -> Sel
candidateEval s pts =
  let
    t = exprGen 5 (wordPrng s)
    f = fitnessLoop pts t 0
  in
    { fit: f, seed: s, sum: xor f (imulHash s) }

winnerPick :: Sel -> Sel -> Sel
winnerPick a b =
  if ult a.fit b.fit then
    { fit: a.fit, seed: a.seed, sum: a.sum + b.sum }
  else
    { fit: b.fit, seed: b.seed, sum: a.sum + b.sum }

batchRun :: Int -> Int -> Int -> Sel
batchRun d s pts
  | d <= 0 = candidateEval (wordPrng s) pts
  | otherwise =
      let
        a = batchRun (d - 1) (imulLcgA s + 1) pts
        b = batchRun (d - 1) (imulLcgB s + 3) pts
      in
        winnerPick a b

seedClimb :: Int -> Int -> Int -> Int -> Int
seedClimb r bs bf pts
  | r <= 0 = xor bf (imulHash bs)
  | otherwise =
      let cn = candidateEval (wordPrng (xor bs (r * 40503))) pts
      in
        if ult cn.fit bf then seedClimb (r - 1) cn.seed cn.fit pts
        else seedClimb (r - 1) bs bf pts

runSymReg :: Int -> Int -> Int -> Int
runSymReg size pts rounds =
  let w = batchRun size 42 pts
  in seedClimb rounds w.seed w.fit pts + w.sum

main :: Effect Unit
main = do
  benchCase "symreg/small" 200 (\_ -> runSymReg 4 16 4)
  benchCase "symreg/big" 1 (\_ -> runSymReg 18 110 32)
