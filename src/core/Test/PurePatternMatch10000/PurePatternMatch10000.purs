module Test.PurePatternMatch10000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Effect (Effect)

data Op
  = Lit Int
  | Neg Int
  | Add Int Int
  | Sub Int Int
  | Mul Int Int
  | Select Int Int Int

mkOp :: Int -> Op
mkOp i = case i `mod` 6 of
  0 -> Lit (i `mod` 97)
  1 -> Neg (i `mod` 53)
  2 -> Add (i `mod` 41) (i `mod` 29)
  3 -> Sub (i `mod` 83) (i `mod` 19)
  4 -> Mul (i `mod` 17) ((i `mod` 13) + 1)
  _ -> Select (i `mod` 3) (i `mod` 61) (i `mod` 37)

evalOp :: Op -> Int
evalOp = case _ of
  Lit x -> x
  Neg x -> negate x
  Add a b -> a + b
  Sub a b -> a - b
  Mul a b -> a * b
  Select c t f -> if c == 0 then t else f

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 10000
  fixture <- Bench.opaque (map mkOp (Array.range 0 (count - 1)))
  pure do
    ops <- Bench.opaque fixture
    pure (Array.foldl (\acc op -> acc + evalOp op) 0 ops)
