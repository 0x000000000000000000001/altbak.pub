module Test.TransformersReaderStateEffect1000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Reader.Trans (ReaderT, ask, runReaderT)
import Control.Monad.State.Trans (StateT, execStateT, gets, modify_)
import Data.Int.Bits ((.&.))
import Effect (Effect)
import Effect.Class (liftEffect)
import Effect.Ref as Ref

type Env = { mul :: Int, bias :: Int, mask :: Int, ref :: Ref.Ref Int }
type App a = ReaderT Env (StateT Int Effect) a

loop :: Int -> Int -> App Unit
loop i n
  | i >= n = pure unit
  | otherwise = do
      env <- ask
      cur <- gets \s -> (s * env.mul + env.bias + i) .&. env.mask
      modify_ \_ -> cur
      when (mod i 4 == 0) do
        liftEffect (Ref.modify_ (\v -> (v + cur) .&. env.mask) env.ref)
      loop (i + 1) n

prepare :: Effect (Effect Int)
prepare = do
  n0 <- Bench.opaque 1000
  mul0 <- Bench.opaque 1103515245
  bias0 <- Bench.opaque 12345
  pure do
    n <- Bench.opaque n0
    mul <- Bench.opaque mul0
    bias <- Bench.opaque bias0
    ref <- Ref.new 7
    let env = { mul, bias, mask: 1048575, ref }
    finalState <- execStateT (runReaderT (loop 0 n) env) 1
    refVal <- Ref.read ref
    pure ((finalState + refVal) .&. 1048575)
