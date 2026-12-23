module Bench.FoldStream
  ( Fold(..)
  , mkFold
  , Stream(..)
  , rangeStream
  , mapStream
  , filterStream
  , mapMaybeStream
  , foldStream
  ) where

import Prelude

import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))

-- Rank-2 existential applicative Fold (mirrors purescript-folds) paired with
-- a CPS / Church left-fold Stream for single-pass fused pipelines.

newtype Fold a b = Fold (forall r. (forall s. (s -> a -> s) -> s -> (s -> b) -> r) -> r)

mkFold :: forall s a b. (s -> a -> s) -> s -> (s -> b) -> Fold a b
mkFold step initial extract = Fold \k -> k step initial extract

instance functorFold :: Functor (Fold a) where
  map f (Fold run) = run \step initial extract ->
    mkFold step initial (f <<< extract)

instance applyFold :: Apply (Fold a) where
  apply (Fold runF) (Fold runX) =
    runF \stepF initF extF ->
      runX \stepX initX extX ->
        mkFold
          (\(Tuple sf sx) a -> Tuple (stepF sf a) (stepX sx a))
          (Tuple initF initX)
          (\(Tuple sf sx) -> extF sf (extX sx))

instance applicativeFold :: Applicative (Fold a) where
  pure x = mkFold (\u _ -> u) unit (\_ -> x)

newtype Stream a = Stream (forall r. (r -> a -> r) -> r -> r)

rangeStream :: Int -> Int -> Stream Int
rangeStream start end = Stream \step init ->
  let
    go i acc
      | i >= end = acc
      | otherwise = go (i + 1) (step acc i)
  in
    go start init

mapStream :: forall a b. (a -> b) -> Stream a -> Stream b
mapStream f (Stream run) = Stream \step -> run (\acc a -> step acc (f a))

filterStream :: forall a. (a -> Boolean) -> Stream a -> Stream a
filterStream pred (Stream run) = Stream \step ->
  run (\acc a -> if pred a then step acc a else acc)

mapMaybeStream :: forall a b. (a -> Maybe b) -> Stream a -> Stream b
mapMaybeStream f (Stream run) = Stream \step ->
  run (\acc a -> case f a of
    Just b -> step acc b
    Nothing -> acc)

foldStream :: forall a b. Fold a b -> Stream a -> b
foldStream (Fold runFold) (Stream runStream) =
  runFold \step initial extract -> extract (runStream step initial)
