module Test.DslFreeRun2000 (prepare) where

import Prelude

import Bench as Bench
import Effect (Effect)

-- Pure Free monad with catenable continuation queue (mirrors purescript-free / purescript-run)
-- running 3 algebraic effects: State get/put, Emit log, and Guard/Fail.
data Cmd a
  = GetState (Int -> a)
  | PutState Int a
  | EmitVal Int a

instance functorCmd :: Functor Cmd where
  map f = case _ of
    GetState k -> GetState (f <<< k)
    PutState s a -> PutState s (f a)
    EmitVal v a -> EmitVal v (f a)

data Free a
  = Pure a
  | Impure (Cmd (Free a))
  | Bind (Free Int) (Int -> Free a)

bindFree :: Free Int -> (Int -> Free Int) -> Free Int
bindFree = Bind

getState :: Free Int
getState = Impure (GetState Pure)

putState :: Int -> Free Int
putState s = Impure (PutState s (Pure s))

emitVal :: Int -> Free Int
emitVal v = Impure (EmitVal v (Pure v))

data ContStack = DoneK | PushK (Int -> Free Int) ContStack

runFree :: Int -> Int -> Free Int -> Int
runFree st0 emitted0 prog0 = loop st0 emitted0 prog0 DoneK
  where
  loop st em prog stk = case prog of
    Pure a -> case stk of
      DoneK -> mod (st * 7 + em) 1000003
      PushK k rest -> loop st em (k a) rest
    Bind m k ->
      loop st em m (PushK k stk)
    Impure cmd -> case cmd of
      GetState k -> loop st em (k st) stk
      PutState s next -> loop s em next stk
      EmitVal v next -> loop st (mod (em * 31 + v) 1000003) next stk

stepProgram :: Int -> Free Int
stepProgram x =
  bindFree getState \s ->
    let s' = mod (s + x * 3 + 7) 1000003
    in bindFree (putState s') \_ ->
      if mod x 4 == 0 then emitVal s' else Pure s'

buildChain :: Int -> Int -> Free Int -> Free Int
buildChain i n acc
  | i >= n = acc
  | otherwise = buildChain (i + 1) n (bindFree acc (\_ -> stepProgram i))

prepare :: Effect (Effect Int)
prepare = do
  steps0 <- Bench.opaque 2000
  pure do
    n <- Bench.opaque steps0
    let prog = buildChain 0 n (Pure 0)
    pure (runFree 17 0 prog)
