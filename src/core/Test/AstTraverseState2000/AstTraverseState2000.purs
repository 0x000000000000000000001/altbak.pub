module Test.AstTraverseState2000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.State (State, evalState, get, put)
import Data.Foldable (class Foldable, foldMapDefaultL, foldl, foldr)
import Data.Traversable (class Traversable, sequenceDefault, traverse)
import Data.Tuple (Tuple(..))
import Effect (Effect)

data Syntax a
  = SLit Int
  | SVar Int
  | SApp a (Array a)
  | SLet Int a a
  | SBranch (Array (Tuple a a)) a

derive instance functorSyntax :: Functor Syntax

instance foldableSyntax :: Foldable Syntax where
  foldl f z = case _ of
    SLit _ -> z
    SVar _ -> z
    SApp fn args -> foldl f (f z fn) args
    SLet _ rhs body -> f (f z rhs) body
    SBranch pairs fb -> f (foldl (\acc (Tuple c b) -> f (f acc c) b) z pairs) fb
  foldr f z = case _ of
    SLit _ -> z
    SVar _ -> z
    SApp fn args -> f fn (foldr f z args)
    SLet _ rhs body -> f rhs (f body z)
    SBranch pairs fb -> foldr (\(Tuple c b) acc -> f c (f b acc)) (f fb z) pairs
  foldMap f = foldMapDefaultL f

instance traversableSyntax :: Traversable Syntax where
  traverse f = case _ of
    SLit n -> pure (SLit n)
    SVar v -> pure (SVar v)
    SApp fn args -> SApp <$> f fn <*> traverse f args
    SLet v rhs body -> SLet v <$> f rhs <*> f body
    SBranch pairs fb -> SBranch <$> traverse (\(Tuple c b) -> Tuple <$> f c <*> f b) pairs <*> f fb
  sequence = sequenceDefault

newtype Node = Node (Syntax Node)

buildNode :: Int -> Int -> Node
buildNode n seed
  | n <= 1 =
      if mod seed 2 == 0 then Node (SLit (mod seed 19))
      else Node (SVar (mod seed 31))
  | otherwise = case mod seed 3 of
      0 ->
        let
          k = n - 1
          a = k / 3
          b = (k - a) / 2
          c = k - a - b
        in
          Node (SApp (buildNode a (mod (seed * 3 + 1) 1000003)) [ buildNode b (mod (seed * 5 + 2) 1000003), buildNode c (mod (seed * 7 + 3) 1000003) ])
      1 ->
        let
          leftN = (n - 1) / 2
          rightN = n - 1 - leftN
        in
          Node (SLet (mod seed 97) (buildNode leftN (mod (seed * 11 + 5) 1000003)) (buildNode rightN (mod (seed * 13 + 7) 1000003)))
      _ ->
        let
          k = n - 1
          a = k / 3
          b = (k - a) / 2
          c = k - a - b
        in
          Node (SBranch [ Tuple (buildNode a (mod (seed * 17 + 1) 1000003)) (buildNode b (mod (seed * 19 + 2) 1000003)) ] (buildNode c (mod (seed * 23 + 3) 1000003)))

rewrite :: Node -> State Int Node
rewrite (Node syn) = case syn of
  SLet v rhs body -> do
    rhs' <- rewrite rhs
    body' <- rewrite body
    n <- get
    put (n + 1)
    pure (Node (SLet (v + n) rhs' body'))
  _ -> Node <$> traverse rewrite syn

hashNode :: Node -> Int
hashNode (Node syn) = case syn of
  SLit x -> mod (x * 3 + 1) 1000003
  SVar v -> mod (v * 5 + 2) 1000003
  SApp fn args -> foldl (\acc a -> mod (acc * 31 + hashNode a) 1000003) (hashNode fn * 7 + 3) args
  SLet v rhs body -> mod ((v * 11 + hashNode rhs * 13 + hashNode body * 17) + 5) 1000003
  SBranch pairs fb -> foldl (\acc (Tuple c b) -> mod (acc * 29 + hashNode c * 19 + hashNode b * 23) 1000003) (hashNode fb + 7) pairs

prepare :: Effect (Effect Int)
prepare = do
  size <- Bench.opaque 2000
  tree0 <- Bench.opaque (buildNode size 17)
  pure do
    tree <- Bench.opaque tree0
    pure (hashNode (evalState (rewrite tree) 1))
