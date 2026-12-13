module Bench.Variant
  ( inj
  , case_
  , on
  , match
  ) where

import Prelude

import Data.Symbol (class IsSymbol)
import Prim.Row as Row
import Record as Record
import Record.Builder (Builder, build, insert)
import Type.Proxy (Proxy)

-- Type-safe extensible open sum dispatch (inj / on / case_ / match) using
-- IsSymbol + Row.Cons + Row.Lacks + Record.get + Record.Builder (no unsafeCoerce).

inj
  :: forall l a r' r res
   . IsSymbol l
  => Row.Cons l (a -> res) r' r
  => Proxy l
  -> a
  -> Record r
  -> res
inj p a handlers = Record.get p handlers a

case_ :: Builder (Record ()) (Record ())
case_ = identity

on
  :: forall l a r' r res
   . IsSymbol l
  => Row.Cons l (a -> res) r' r
  => Row.Lacks l r'
  => Proxy l
  -> (a -> res)
  -> Builder (Record ()) (Record r')
  -> Builder (Record ()) (Record r)
on p f prev = insert p f <<< prev

match :: forall r res. Builder (Record ()) (Record r) -> (Record r -> res) -> res
match builder openVal = openVal (build builder {})
