module Test.GraphBfsTopo500 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.List (List(..))
import Data.List as List
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.Tuple (Tuple(..))
import Effect (Effect)

type Queue a = { front :: List a, back :: List a }

emptyQ :: forall a. Queue a
emptyQ = { front: Nil, back: Nil }

pushQ :: forall a. a -> Queue a -> Queue a
pushQ x q = q { back = Cons x q.back }

popQ :: forall a. Queue a -> Maybe (Tuple a (Queue a))
popQ q = case q.front of
  Cons x xs -> Just (Tuple x (q { front = xs }))
  Nil -> case List.reverse q.back of
    Cons x xs -> Just (Tuple x { front: xs, back: Nil })
    Nil -> Nothing

bfs :: Map.Map Int (Array Int) -> Int -> Int
bfs adj start = go (Set.singleton start) (pushQ (Tuple start 0) emptyQ) 0
  where
  go visited q acc = case popQ q of
    Nothing -> acc
    Just (Tuple (Tuple node depth) q1) ->
      let nbrs = fromMaybe [] (Map.lookup node adj)
          step state next =
            if Set.member next state.vis then state
            else { vis: Set.insert next state.vis, q: pushQ (Tuple next (depth + 1)) state.q }
          res = foldl step { vis: visited, q: q1 } nbrs
      in go res.vis res.q (mod (acc + node * 17 + depth * 31) 1000003)

prepare :: Effect (Effect Int)
prepare = do
  let n = 500
  let entries = Array.mapWithIndex
        (\u _ ->
          let e1 = mod (u * 3 + 1) n
              e2 = mod (u * 7 + 5) n
              e3 = mod (u + 13) n
          in Tuple u [e1, e2, e3]
        )
        (Array.replicate n 0)
  let graph = Map.fromFoldable entries
  g0 <- Bench.opaque graph
  s0 <- Bench.opaque 0
  pure do
    g <- Bench.opaque g0
    s <- Bench.opaque s0
    pure (bfs g s)
