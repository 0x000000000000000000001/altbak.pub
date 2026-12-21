module Test.CacheLru2000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Effect (Effect)

-- Pure persistent LRU cache: key -> (value, tick) and tick -> key (for O(log C) eviction).
type LruState =
  { cap :: Int
  , tick :: Int
  , byKey :: Map Int (Tuple Int Int)
  , byTick :: Map Int Int
  , acc :: Int
  }

data Op = Get Int | Put Int Int

lruGet :: Int -> LruState -> LruState
lruGet k st = case Map.lookup k st.byKey of
  Nothing -> st { acc = mod (st.acc * 3 + 1) 1000003 }
  Just (Tuple val oldTick) ->
    let
      t = st.tick + 1
      byTick' = Map.insert t k (Map.delete oldTick st.byTick)
      byKey' = Map.insert k (Tuple val t) st.byKey
    in
      st { tick = t, byKey = byKey', byTick = byTick', acc = mod (st.acc * 3 + val) 1000003 }

lruPut :: Int -> Int -> LruState -> LruState
lruPut k val st =
  let t = st.tick + 1
  in case Map.lookup k st.byKey of
    Just (Tuple _ oldTick) ->
      let
        byTick' = Map.insert t k (Map.delete oldTick st.byTick)
        byKey' = Map.insert k (Tuple val t) st.byKey
      in
        st { tick = t, byKey = byKey', byTick = byTick' }
    Nothing ->
      let
        Tuple byKey1 byTick1 =
          if Map.size st.byKey >= st.cap then
            case Map.findMin st.byTick of
              Just { key: oldestTick, value: oldestKey } ->
                Tuple (Map.delete oldestKey st.byKey) (Map.delete oldestTick st.byTick)
              Nothing -> Tuple st.byKey st.byTick
          else
            Tuple st.byKey st.byTick
      in
        st
          { tick = t
          , byKey = Map.insert k (Tuple val t) byKey1
          , byTick = Map.insert t k byTick1
          }

stepOp :: LruState -> Op -> LruState
stepOp st = case _ of
  Get k -> lruGet k st
  Put k v -> lruPut k v st

buildOps :: Int -> Array Op
buildOps n =
  map
    (\i ->
      let k = mod (i * 37 + 13) 192
      in if mod i 3 == 0 then Put k (mod (i * 11 + 5) 997) else Get k
    )
    (Array.range 0 (n - 1))

prepare :: Effect (Effect Int)
prepare = do
  ops0 <- Bench.opaque (buildOps 2000)
  pure do
    ops <- Bench.opaque ops0
    let init = { cap: 128, tick: 0, byKey: Map.empty, byTick: Map.empty, acc: 0 }
    let final = foldl stepOp init ops
    pure final.acc
