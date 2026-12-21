module Test.TransformersWriterTell1000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Writer.Trans (WriterT, execWriterT, tell)
import Data.Foldable (foldl)
import Data.Identity (Identity)
import Data.List (List(..))
import Data.Monoid.Endo (Endo(..))
import Data.Newtype (unwrap)
import Effect (Effect)

data BTree = Leaf Int | Branch Int BTree BTree

buildTree :: Int -> Int -> BTree
buildTree d seed
  | d <= 0 = Leaf (mod (seed * 17 + 3) 997)
  | otherwise = Branch (mod (seed * 31 + d) 997) (buildTree (d - 1) (seed * 2 + 1)) (buildTree (d - 1) (seed * 2 + 2))

collect :: BTree -> WriterT (Endo Function (List Int)) Identity Unit
collect (Leaf v) = tell (Endo (Cons v))
collect (Branch v l r) = do
  tell (Endo (Cons v))
  collect l
  collect r

prepare :: Effect (Effect Int)
prepare = do
  tree0 <- Bench.opaque (buildTree 9 5)
  pure do
    t <- Bench.opaque tree0
    let Endo f = unwrap (execWriterT (collect t))
    let xs = f Nil
    pure (foldl (\acc x -> mod (acc * 31 + x) 1000003) 0 xs)
