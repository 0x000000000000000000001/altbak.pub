module Bench.RowCodec
  ( class HashField
  , hashField
  , class HashRecord
  , hashRecordRL
  , hashRecord
  , class EqRecord
  , eqRecordRL
  , eqRecord
  , class StepField
  , stepField
  , class StepRecord
  , stepRecordRL
  , stepRecord
  ) where

import Prelude

import Data.Maybe (Maybe(..))
import Data.String.CodeUnits as CU
import Data.Symbol (class IsSymbol, reflectSymbol)
import Prim.Row as Row
import Prim.RowList (class RowToList, Cons, Nil, RowList)
import Record as Record
import Record.Builder (Builder, build, insert)
import Type.Proxy (Proxy(..))

-- Generic record hashing, equality, and field-wise transformation driven by
-- RowToList + IsSymbol + Record.get + Record.Builder (no manual @inline).

class HashField a where
  hashField :: a -> Int

instance hashFieldInt :: HashField Int where
  hashField x = mod (x * 31 + 17) 1000003

instance hashFieldBoolean :: HashField Boolean where
  hashField b = if b then 1231 else 1237

instance hashFieldMaybe :: HashField a => HashField (Maybe a) where
  hashField Nothing = 7
  hashField (Just x) = mod (hashField x * 3 + 11) 1000003

instance hashFieldRecord :: (RowToList r rl, HashRecord rl r) => HashField (Record r) where
  hashField r = hashRecordRL (Proxy :: Proxy rl) r

class HashRecord (rl :: RowList Type) (r :: Row Type) where
  hashRecordRL :: Proxy rl -> Record r -> Int

instance hashRecordNil :: HashRecord Nil r where
  hashRecordRL _ _ = 17

instance hashRecordCons ::
  ( IsSymbol sym
  , Row.Cons sym ty tailRow r
  , HashField ty
  , HashRecord tail r
  ) =>
  HashRecord (Cons sym ty tail) r where
  hashRecordRL _ rec =
    let
      keyLen = CU.length (reflectSymbol (Proxy :: Proxy sym))
      val = Record.get (Proxy :: Proxy sym) rec
      hHead = mod (keyLen * 131 + hashField val) 1000003
      hTail = hashRecordRL (Proxy :: Proxy tail) rec
    in
      mod (hTail * 37 + hHead) 1000003

hashRecord :: forall r rl. RowToList r rl => HashRecord rl r => Record r -> Int
hashRecord r = hashRecordRL (Proxy :: Proxy rl) r

class EqRecord (rl :: RowList Type) (r :: Row Type) where
  eqRecordRL :: Proxy rl -> Record r -> Record r -> Boolean

instance eqRecordNil :: EqRecord Nil r where
  eqRecordRL _ _ _ = true

instance eqRecordCons ::
  ( IsSymbol sym
  , Row.Cons sym ty tailRow r
  , Eq ty
  , EqRecord tail r
  ) =>
  EqRecord (Cons sym ty tail) r where
  eqRecordRL _ a b =
    Record.get (Proxy :: Proxy sym) a == Record.get (Proxy :: Proxy sym) b
      && eqRecordRL (Proxy :: Proxy tail) a b

eqRecord :: forall r rl. RowToList r rl => EqRecord rl r => Record r -> Record r -> Boolean
eqRecord a b = eqRecordRL (Proxy :: Proxy rl) a b

class StepField a where
  stepField :: Int -> a -> a

instance stepFieldInt :: StepField Int where
  stepField d x = mod (x + d + 3) 1000003

instance stepFieldBoolean :: StepField Boolean where
  stepField d b = if mod d 2 == 1 then not b else b

instance stepFieldMaybeInt :: StepField (Maybe Int) where
  stepField d Nothing = Just (mod d 97)
  stepField d (Just v) =
    if mod (v + d) 7 == 0 then Nothing
    else Just (mod (v + d + 5) 251)

instance stepFieldRecord :: (RowToList r rl, StepRecord rl r r) => StepField (Record r) where
  stepField d r = build (stepRecordRL (Proxy :: Proxy rl) d r) {}

class StepRecord (rl :: RowList Type) (rin :: Row Type) (rout :: Row Type) | rl -> rout where
  stepRecordRL :: Proxy rl -> Int -> Record rin -> Builder (Record ()) (Record rout)

instance stepRecordNil :: StepRecord Nil rin () where
  stepRecordRL _ _ _ = identity

instance stepRecordCons ::
  ( IsSymbol sym
  , Row.Cons sym ty tailIn rin
  , Row.Cons sym ty tailOut rout
  , Row.Lacks sym tailOut
  , StepField ty
  , StepRecord tail rin tailOut
  ) =>
  StepRecord (Cons sym ty tail) rin rout where
  stepRecordRL _ d rec =
    let
      v = stepField d (Record.get (Proxy :: Proxy sym) rec)
    in
      insert (Proxy :: Proxy sym) v <<< stepRecordRL (Proxy :: Proxy tail) d rec

stepRecord :: forall r rl. RowToList r rl => StepRecord rl r r => Int -> Record r -> Record r
stepRecord d r = build (stepRecordRL (Proxy :: Proxy rl) d r) {}
