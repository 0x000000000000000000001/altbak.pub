module Test.ListSortGuardStruct1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Either (Either(..))
import Data.Foldable (foldl, foldr)
import Data.List (List(..))
import Data.List as List
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Effect (Effect)

type Item =
  { id :: Int
  , name :: String
  , weight :: Int
  , tag :: Int
  , deps :: Array Int
  }

mkItem :: Int -> Item
mkItem i =
  { id: i
  , name: "mod_" <> show i
  , weight: mod (i * 17 + 3) 97
  , tag: mod i 7
  , deps:
      if i == 0 then []
      else if i == 1 then [ 0 ]
      else if i < 5 then [ i - 1, i - 2 ]
      else [ i - 1, i - 2, mod (i * 7) i, mod (i * 13 + 1) i ]
  }

-- Deliberately mirrors PureScript.Backend.Optimizer.CoreFn.Sort.runSort:
-- a tail-recursive loop with a pattern-guard fallback building a List of records.
topoSort :: Map Int (Tuple Boolean Item) -> List (Either Item Int) -> List Item
topoSort = go Nil
  where
  go :: List Item -> Map Int (Tuple Boolean Item) -> List (Either Item Int) -> List Item
  go acc idx = case _ of
    Cons (Left item) stk ->
      go (Cons item acc) idx stk
    Cons (Right key) stk
      | Just (Tuple visited item) <- Map.lookup key idx
      , not visited ->
          let
            idx' = Map.insert key (Tuple true item) idx
            stk' = foldr (Cons <<< Right) (Cons (Left item) stk) item.deps
          in
            go acc idx' stk'
    Cons _ stk ->
      go acc idx stk
    Nil ->
      List.reverse acc

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 1000
  let items0 = map mkItem (Array.range 0 (count - 1))
  let idx0 = Map.fromFoldable (map (\it -> Tuple it.id (Tuple false it)) items0)
  let roots0 = List.fromFoldable (map (\it -> Right it.id) items0)
  idxFix <- Bench.opaque idx0
  rootsFix <- Bench.opaque roots0
  pure do
    idx <- Bench.opaque idxFix
    roots <- Bench.opaque rootsFix
    let sorted = topoSort idx roots
    pure (foldl (\acc it -> mod (acc * 31 + it.id * 7 + it.weight + it.tag) 1000003) 0 sorted)
