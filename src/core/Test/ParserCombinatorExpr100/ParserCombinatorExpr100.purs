module Test.ParserCombinatorExpr100 (prepare) where

import Prelude

import Bench as Bench
import Control.Alt (class Alt, (<|>))
import Data.Array as Array
import Data.Char (toCharCode)
import Data.Either (Either(..))
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..))
import Data.String.CodeUnits as CU
import Data.Tuple (Tuple(..))
import Effect (Effect)

newtype Parser a = Parser (String -> Int -> Either Int (Tuple Int a))

runParser :: forall a. Parser a -> String -> Either Int a
runParser (Parser p) s = case p s 0 of
  Right (Tuple _ a) -> Right a
  Left pos -> Left pos

instance functorParser :: Functor Parser where
  map f (Parser p) = Parser \s i -> case p s i of
    Right (Tuple j a) -> Right (Tuple j (f a))
    Left pos -> Left pos

instance applyParser :: Apply Parser where
  apply (Parser pf) (Parser pa) = Parser \s i -> case pf s i of
    Left pos -> Left pos
    Right (Tuple j f) -> case pa s j of
      Left pos -> Left pos
      Right (Tuple k a) -> Right (Tuple k (f a))

instance applicativeParser :: Applicative Parser where
  pure a = Parser \_ i -> Right (Tuple i a)

instance bindParser :: Bind Parser where
  bind (Parser pa) f = Parser \s i -> case pa s i of
    Left pos -> Left pos
    Right (Tuple j a) -> case f a of
      Parser pb -> pb s j

instance altParser :: Alt Parser where
  alt (Parser p1) (Parser p2) = Parser \s i -> case p1 s i of
    Right r -> Right r
    Left _ -> p2 s i

charP :: Char -> Parser Char
charP target = Parser \s i -> case CU.charAt i s of
  Just c | c == target -> Right (Tuple (i + 1) c)
  _ -> Left i

digitP :: Parser Int
digitP = Parser \s i -> case CU.charAt i s of
  Just c ->
    let code = toCharCode c
    in if code >= 48 && code <= 57 then Right (Tuple (i + 1) (code - 48)) else Left i
  Nothing -> Left i

natP :: Parser Int
natP = do
  d <- digitP
  go d
  where
  go acc = (digitP >>= \d -> go (acc * 10 + d)) <|> pure acc

data Expr = Lit Int | Add Expr Expr | Sub Expr Expr | Mul Expr Expr

evalExpr :: Expr -> Int
evalExpr = case _ of
  Lit n -> n
  Add l r -> evalExpr l + evalExpr r
  Sub l r -> evalExpr l - evalExpr r
  Mul l r -> evalExpr l * evalExpr r

exprP :: Unit -> Parser Expr
exprP _ = termP unit >>= rest
  where
  rest lhs =
    ((charP '+' *> termP unit) >>= \rhs -> rest (Add lhs rhs))
      <|> ((charP '-' *> termP unit) >>= \rhs -> rest (Sub lhs rhs))
      <|> pure lhs

termP :: Unit -> Parser Expr
termP _ = atomP unit >>= rest
  where
  rest lhs = ((charP '*' *> atomP unit) >>= \rhs -> rest (Mul lhs rhs)) <|> pure lhs

atomP :: Unit -> Parser Expr
atomP _ =
  (charP '(' *> (Parser (\s i -> case exprP unit of Parser p -> p s i) <* charP ')'))
    <|> (Lit <$> natP)

prepare :: Effect (Effect Int)
prepare = do
  let exprs = Array.mapWithIndex
        (\i _ ->
          let a = mod (i * 7 + 3) 40 + 1
              b = mod (i * 11 + 5) 30 + 1
              c = mod (i * 13 + 2) 15 + 1
              d = mod (i * 5 + 1) 12 + 1
          in "(" <> show a <> "+" <> show b <> ")*" <> show c <> "-(" <> show d <> "*" <> show (c + 1) <> "+" <> show a <> ")+(" <> show b <> "+" <> show d <> ")*3"
        )
        (Array.replicate 100 0)
  e0 <- Bench.opaque exprs
  pure do
    es <- Bench.opaque e0
    pure (foldl (\acc s -> case runParser (exprP unit) s of
      Right ast -> mod (acc + evalExpr ast + 1000003) 1000003
      Left _ -> acc - 1
    ) 0 es)
