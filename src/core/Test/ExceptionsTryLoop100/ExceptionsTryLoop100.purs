module Test.ExceptionsTryLoop100 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Data.Either (Either(..))
import Effect (Effect)
import Effect.Exception as Exception

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 100
  pure do
    n <- Bench.opaque count
    tailRecM (step n) { i: 1, acc: 0 }

step :: Int -> { i :: Int, acc :: Int } -> Effect (Step { i :: Int, acc :: Int } Int)
step n { i, acc }
  | i > n = pure (Done acc)
  | otherwise = do
      res <- Exception.try (pure (acc + i))
      case res of
        Right next -> pure (Loop { i: i + 1, acc: next })
        Left _ -> pure (Loop { i: i + 1, acc })
