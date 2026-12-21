module Test.PerceusNQueens9 (prepare) where

import Prelude

import Bench as Bench
import Data.List (List(..))
import Effect (Effect)

safe :: Int -> Int -> List Int -> Boolean
safe queen diag = case _ of
  Nil -> true
  Cons q qs ->
    queen /= q
      && queen /= q + diag
      && queen /= q - diag
      && safe queen (diag + 1) qs

appendSafe :: Int -> List Int -> List (List Int) -> List (List Int)
appendSafe k soln solns
  | k <= 0 = solns
  | otherwise =
      if safe k 1 soln then appendSafe (k - 1) soln (Cons (Cons k soln) solns)
      else appendSafe (k - 1) soln solns

extend :: Int -> List (List Int) -> List (List Int) -> List (List Int)
extend n acc = case _ of
  Nil -> acc
  Cons soln rest -> extend n (appendSafe n soln acc) rest

findSolutions :: Int -> Int -> List (List Int)
findSolutions n k
  | k == 0 = Cons Nil Nil
  | otherwise = extend n Nil (findSolutions n (k - 1))

countList :: forall a. Int -> List a -> Int
countList acc = case _ of
  Nil -> acc
  Cons _ xs -> countList (acc + 1) xs

prepare :: Effect (Effect Int)
prepare = do
  boardSize <- Bench.opaque 9
  pure do
    n <- Bench.opaque boardSize
    pure (countList 0 (findSolutions n n))
