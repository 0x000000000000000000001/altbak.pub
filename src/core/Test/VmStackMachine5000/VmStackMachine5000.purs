module Test.VmStackMachine5000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Maybe (Maybe(..), fromMaybe)
import Effect (Effect)

data Op
  = Push Int
  | Add
  | Sub
  | Mul
  | Mod Int
  | Dup
  | Swap
  | Load Int
  | Store Int
  | Jnz Int
  | Halt

peekOr :: forall r. Int -> STArray r Int -> ST r Int
peekOr idx arr = map (fromMaybe 0) (STArray.peek idx arr)

-- Program computing iterative modular Fibonacci + accumulator for `iters` rounds:
-- reg 0 = counter, reg 1 = a, reg 2 = b, reg 3 = sum
buildProgram :: Int -> Array Op
buildProgram iters =
  [ Push iters, Store 0
  , Push 1, Store 1
  , Push 2, Store 2
  , Push 0, Store 3
  -- loop @ 8:
  , Load 1, Load 2, Add, Mod 1000003, Dup
  , Load 3, Add, Mod 1000003, Store 3
  , Load 2, Store 1
  , Store 2
  , Load 1, Load 2, Swap, Sub, Push 1000003, Add, Mod 1000003
  , Load 3, Add, Mod 1000003, Store 3
  , Load 0, Push 1, Sub, Dup, Store 0
  , Jnz 8
  , Load 3, Halt
  ]

runVm :: Array Op -> Int
runVm prog = ST.run do
  stack <- STArray.thaw (Array.replicate 64 0)
  regs <- STArray.thaw (Array.replicate 8 0)
  tailRecM (step stack regs) { pc: 0, sp: 0 }
  where
  step :: forall r. STArray r Int -> STArray r Int -> { pc :: Int, sp :: Int } -> ST r (Step { pc :: Int, sp :: Int } Int)
  step stack regs { pc, sp } = case Array.index prog pc of
    Nothing -> Done <$> peekOr 3 regs
    Just op -> case op of
      Halt -> Done <$> if sp > 0 then peekOr (sp - 1) stack else peekOr 3 regs
      Push v -> do
        void (STArray.poke sp v stack)
        pure (Loop { pc: pc + 1, sp: sp + 1 })
      Add -> do
        b <- peekOr (sp - 1) stack
        a <- peekOr (sp - 2) stack
        void (STArray.poke (sp - 2) (a + b) stack)
        pure (Loop { pc: pc + 1, sp: sp - 1 })
      Sub -> do
        b <- peekOr (sp - 1) stack
        a <- peekOr (sp - 2) stack
        void (STArray.poke (sp - 2) (a - b) stack)
        pure (Loop { pc: pc + 1, sp: sp - 1 })
      Mul -> do
        b <- peekOr (sp - 1) stack
        a <- peekOr (sp - 2) stack
        void (STArray.poke (sp - 2) (a * b) stack)
        pure (Loop { pc: pc + 1, sp: sp - 1 })
      Mod m -> do
        a <- peekOr (sp - 1) stack
        void (STArray.poke (sp - 1) (mod a m) stack)
        pure (Loop { pc: pc + 1, sp })
      Dup -> do
        a <- peekOr (sp - 1) stack
        void (STArray.poke sp a stack)
        pure (Loop { pc: pc + 1, sp: sp + 1 })
      Swap -> do
        b <- peekOr (sp - 1) stack
        a <- peekOr (sp - 2) stack
        void (STArray.poke (sp - 2) b stack)
        void (STArray.poke (sp - 1) a stack)
        pure (Loop { pc: pc + 1, sp })
      Load r -> do
        v <- peekOr r regs
        void (STArray.poke sp v stack)
        pure (Loop { pc: pc + 1, sp: sp + 1 })
      Store r -> do
        v <- peekOr (sp - 1) stack
        void (STArray.poke r v regs)
        pure (Loop { pc: pc + 1, sp: sp - 1 })
      Jnz target -> do
        v <- peekOr (sp - 1) stack
        pure (Loop { pc: if v /= 0 then target else pc + 1, sp: sp - 1 })

prepare :: Effect (Effect Int)
prepare = do
  iters0 <- Bench.opaque 250
  prog0 <- Bench.opaque (buildProgram iters0)
  pure do
    prog <- Bench.opaque prog0
    pure (runVm prog)
