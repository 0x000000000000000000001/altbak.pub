module Test.VmBrainfuckInterp (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String.CodeUnits as CU
import Effect (Effect)

data Instr
  = IncPtr
  | DecPtr
  | IncByte
  | DecByte
  | Emit
  | JmpZ Int
  | JmpNZ Int

parseBf :: String -> Array Instr
parseBf src = ST.run do
  ops <- STArray.new
  stk <- STArray.new
  let len = CU.length src
  parseLoop 0 len ops stk
  STArray.unsafeFreeze ops
  where
  parseLoop :: forall r. Int -> Int -> STArray r Instr -> STArray r Int -> ST r Unit
  parseLoop i len ops stk
    | i >= len = pure unit
    | otherwise = do
        case CU.charAt i src of
          Just '>' -> void (STArray.push IncPtr ops)
          Just '<' -> void (STArray.push DecPtr ops)
          Just '+' -> void (STArray.push IncByte ops)
          Just '-' -> void (STArray.push DecByte ops)
          Just '.' -> void (STArray.push Emit ops)
          Just '[' -> do
            pos <- STArray.length ops
            void (STArray.push pos stk)
            void (STArray.push (JmpZ 0) ops)
          Just ']' -> do
            mbOpen <- STArray.pop stk
            pos <- STArray.length ops
            case mbOpen of
              Just openPos -> do
                void (STArray.poke openPos (JmpZ pos) ops)
                void (STArray.push (JmpNZ openPos) ops)
              Nothing -> pure unit
          _ -> pure unit
        parseLoop (i + 1) len ops stk

peekOr :: forall r. Int -> STArray r Int -> ST r Int
peekOr idx arr = map (fromMaybe 0) (STArray.peek idx arr)

execBf :: Array Instr -> Int
execBf code = ST.run do
  tape <- STArray.thaw (Array.replicate 256 0)
  tailRecM (run tape) { pc: 0, dp: 0, acc: 0 }
  where
  n = Array.length code
  run :: forall r. STArray r Int -> { pc :: Int, dp :: Int, acc :: Int } -> ST r (Step { pc :: Int, dp :: Int, acc :: Int } Int)
  run tape { pc, dp, acc }
    | pc >= n = pure (Done acc)
    | otherwise = case Array.index code pc of
        Nothing -> pure (Done acc)
        Just instr -> case instr of
          IncPtr -> pure (Loop { pc: pc + 1, dp: dp + 1, acc })
          DecPtr -> pure (Loop { pc: pc + 1, dp: dp - 1, acc })
          IncByte -> do
            v <- peekOr dp tape
            void (STArray.poke dp (mod (v + 1) 256) tape)
            pure (Loop { pc: pc + 1, dp, acc })
          DecByte -> do
            v <- peekOr dp tape
            void (STArray.poke dp (mod (v + 255) 256) tape)
            pure (Loop { pc: pc + 1, dp, acc })
          Emit -> do
            v <- peekOr dp tape
            pure (Loop { pc: pc + 1, dp, acc: mod (acc * 31 + v) 1000003 })
          JmpZ target -> do
            v <- peekOr dp tape
            pure (Loop { pc: if v == 0 then target + 1 else pc + 1, dp, acc })
          JmpNZ target -> do
            v <- peekOr dp tape
            pure (Loop { pc: if v /= 0 then target + 1 else pc + 1, dp, acc })

-- Nested loops: 25 * 40 = 1000 inner increments, emitting tape cells along the way.
bfSource :: String
bfSource =
  "+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>."

prepare :: Effect (Effect Int)
prepare = do
  src0 <- Bench.opaque bfSource
  pure do
    src <- Bench.opaque src0
    pure (execBf (parseBf src))
