module Test.ExceptionsThrowCatchLoop100 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Data.String.CodeUnits as CU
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
      len <- Exception.catchException
        (\err -> pure (CU.length (Exception.message err)))
        (Exception.throw "boom")
      pure (Loop { i: i + 1, acc: acc + i + len })
