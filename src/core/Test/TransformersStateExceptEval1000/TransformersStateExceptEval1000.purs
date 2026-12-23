module Test.TransformersStateExceptEval1000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Error.Class (catchError, throwError)
import Control.Monad.Except.Trans (ExceptT, runExceptT)
import Control.Monad.State.Trans (StateT, evalStateT, get, modify_, put)
import Data.Array as Array
import Data.Either (Either(..))
import Data.Identity (Identity)
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Effect (Effect)

type VmState = { r0 :: Int, r1 :: Int, acc :: Int }
type Vm a = StateT VmState (ExceptT String Identity) a

stepVm :: Int -> Vm Unit
stepVm op = do
  st <- get
  let kind = mod op 5
  if kind == 0 then
    put (st { r0 = mod (st.r0 + op * 3 + 7) 1000003, acc = mod (st.acc + st.r0) 1000003 })
  else if kind == 1 then
    modify_ \s -> s { r1 = mod (s.r1 + s.r0 + 11) 1000003, acc = mod (s.acc + s.r1) 1000003 }
  else if kind == 2 then
    modify_ \s -> s { r0 = mod (s.r0 * 3 + s.r1 + 1) 1000003 }
  else if kind == 3 then
    catchError
      (if mod op 15 == 3 then throwError "trap" else modify_ \s -> s { acc = mod (s.acc + op) 1000003 })
      (\_ -> modify_ \s -> s { acc = mod (s.acc + 17) 1000003 })
  else
    modify_ \s -> s { r0 = s.r1, r1 = s.r0, acc = mod (s.acc + s.r0 + s.r1) 1000003 }

runProgram :: Int -> Int -> Array Int -> Vm Int
runProgram i n ops
  | i >= n = do
      st <- get
      pure (mod (st.acc + st.r0 * 7 + st.r1 * 13) 1000003)
  | otherwise = case Array.index ops i of
      Just op -> do
        stepVm op
        runProgram (i + 1) n ops
      Nothing -> do
        st <- get
        pure st.acc

prepare :: Effect (Effect Int)
prepare = do
  let ops = Array.mapWithIndex (\i _ -> mod (i * 37 + 13) 997) (Array.replicate 1000 0)
  ops0 <- Bench.opaque ops
  seed0 <- Bench.opaque 42
  pure do
    p <- Bench.opaque ops0
    s <- Bench.opaque seed0
    let init = { r0: s, r1: s + 1, acc: 0 }
    let res = unwrap (runExceptT (evalStateT (runProgram 0 (Array.length p) p) init))
    pure case res of
      Right v -> v
      Left _ -> -1
