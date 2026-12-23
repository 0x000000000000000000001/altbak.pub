module Test.CacheLfu2000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Effect (Effect)

-- Composite ordering key (freq, tick) for exact LFU + LRU tie-breaking via Data.Map.
type RankKey = Tuple Int Int
type Entry = { val :: Int, freq :: Int, tick :: Int }

type LfuState =
  { cap :: Int
  , tick :: Int
  , byKey :: Map Int Entry
  , byRank :: Map RankKey Int
  , acc :: Int
  }

data Op = Get Int | Put Int Int

lfuGet :: Int -> LfuState -> LfuState
lfuGet k st = case Map.lookup k st.byKey of
  Nothing -> st { acc = mod (st.acc * 5 + 1) 1000003 }
  Just e ->
    let
      t = st.tick + 1
      f' = e.freq + 1
      byRank' = Map.insert (Tuple f' t) k (Map.delete (Tuple e.freq e.tick) st.byRank)
      byKey' = Map.insert k { val: e.val, freq: f', tick: t } st.byKey
    in
      st { tick = t, byKey = byKey', byRank = byRank', acc = mod (st.acc * 5 + e.val) 1000003 }

lfuPut :: Int -> Int -> LfuState -> LfuState
lfuPut k val st =
  let t = st.tick + 1
  in case Map.lookup k st.byKey of
    Just e ->
      let
        f' = e.freq + 1
        byRank' = Map.insert (Tuple f' t) k (Map.delete (Tuple e.freq e.tick) st.byRank)
        byKey' = Map.insert k { val, freq: f', tick: t } st.byKey
      in
        st { tick = t, byKey = byKey', byRank = byRank' }
    Nothing ->
      let
        Tuple byKey1 byRank1 =
          if Map.size st.byKey >= st.cap then
            case Map.findMin st.byRank of
              Just { key: minRank, value: victim } ->
                Tuple (Map.delete victim st.byKey) (Map.delete minRank st.byRank)
              Nothing -> Tuple st.byKey st.byRank
          else
            Tuple st.byKey st.byRank
      in
        st
          { tick = t
          , byKey = Map.insert k { val, freq: 1, tick: t } byKey1
          , byRank = Map.insert (Tuple 1 t) k byRank1
          }

stepOp :: LfuState -> Op -> LfuState
stepOp st = case _ of
  Get k -> lfuGet k st
  Put k v -> lfuPut k v st

buildOps :: Int -> Array Op
buildOps n =
  map
    (\i ->
      let k = mod (i * 29 + 7) 180
      in if mod i 3 == 0 then Put k (mod (i * 13 + 3) 997) else Get k
    )
    (Array.range 0 (n - 1))

prepare :: Effect (Effect Int)
prepare = do
  ops0 <- Bench.opaque (buildOps 2000)
  pure do
    ops <- Bench.opaque ops0
    let init = { cap: 128, tick: 0, byKey: Map.empty, byRank: Map.empty, acc: 0 }
    let final = foldl stepOp init ops
    pure final.acc
