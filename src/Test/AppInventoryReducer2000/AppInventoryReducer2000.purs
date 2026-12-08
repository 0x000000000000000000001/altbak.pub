module Test.AppInventoryReducer2000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Effect (Effect)

type ItemRec =
  { sku :: Int
  , name :: String
  , qty :: Int
  , reserved :: Int
  , priceCents :: Int
  , bin :: Int
  , category :: Int
  }

-- Rich business ADT with embedded records across 10 constructors (mirrors InventoryReducer).
data Action
  = AddItem { sku :: Int, name :: String, priceCents :: Int, category :: Int, bin :: Int }
  | Restock { sku :: Int, delta :: Int }
  | Sell { sku :: Int, delta :: Int }
  | Reserve { sku :: Int, delta :: Int }
  | Release { sku :: Int, delta :: Int }
  | Reprice { sku :: Int, newPrice :: Int }
  | MoveBin { sku :: Int, newBin :: Int }
  | Rename { sku :: Int, newName :: String }
  | DiscountCat { category :: Int, pct :: Int }
  | Audit { tag :: Int }

type InvState =
  { items :: Map Int ItemRec
  , revenue :: Int
  , audits :: Int
  }

reduce :: InvState -> Action -> InvState
reduce st = case _ of
  AddItem r ->
    let
      item = { sku: r.sku, name: r.name, qty: 10, reserved: 0, priceCents: r.priceCents, bin: r.bin, category: r.category }
    in
      st { items = Map.insert r.sku item st.items }
  Restock r -> case Map.lookup r.sku st.items of
    Nothing -> st
    Just it -> st { items = Map.insert r.sku (it { qty = it.qty + r.delta }) st.items }
  Sell r -> case Map.lookup r.sku st.items of
    Nothing -> st
    Just it ->
      let
        avail = it.qty - it.reserved
        sold = min avail r.delta
      in
        if sold <= 0 then st
        else
          st
            { items = Map.insert r.sku (it { qty = it.qty - sold }) st.items
            , revenue = mod (st.revenue + sold * it.priceCents) 1000003
            }
  Reserve r -> case Map.lookup r.sku st.items of
    Nothing -> st
    Just it ->
      let takeAmt = min (it.qty - it.reserved) r.delta
      in st { items = Map.insert r.sku (it { reserved = it.reserved + takeAmt }) st.items }
  Release r -> case Map.lookup r.sku st.items of
    Nothing -> st
    Just it ->
      let rel = min it.reserved r.delta
      in st { items = Map.insert r.sku (it { reserved = it.reserved - rel }) st.items }
  Reprice r -> case Map.lookup r.sku st.items of
    Nothing -> st
    Just it -> st { items = Map.insert r.sku (it { priceCents = r.newPrice }) st.items }
  MoveBin r -> case Map.lookup r.sku st.items of
    Nothing -> st
    Just it -> st { items = Map.insert r.sku (it { bin = r.newBin }) st.items }
  Rename r -> case Map.lookup r.sku st.items of
    Nothing -> st
    Just it -> st { items = Map.insert r.sku (it { name = r.newName }) st.items }
  DiscountCat r ->
    st
      { items = map
          (\it ->
            if it.category == r.category then
              it { priceCents = max 10 ((it.priceCents * (100 - r.pct)) / 100) }
            else
              it
          )
          st.items
      }
  Audit r ->
    st { audits = mod (st.audits + r.tag + Map.size st.items) 1000003 }

buildActions :: Int -> Array Action
buildActions n =
  map
    (\i ->
      if i < 64 then
        AddItem { sku: i, name: "sku_" <> show i, priceCents: 100 + mod (i * 37) 900, category: mod i 6, bin: mod i 16 }
      else
        let sku = mod (i * 23 + 7) 64
        in case mod i 10 of
          0 -> Restock { sku, delta: 1 + mod i 12 }
          1 -> Sell { sku, delta: 1 + mod i 7 }
          2 -> Reserve { sku, delta: 1 + mod i 5 }
          3 -> Release { sku, delta: 1 + mod i 4 }
          4 -> Reprice { sku, newPrice: 120 + mod (i * 19) 800 }
          5 -> MoveBin { sku, newBin: mod (i * 5) 16 }
          6 -> Rename { sku, newName: "rn_" <> show (mod i 31) }
          7 -> Sell { sku, delta: 2 }
          8 -> if mod i 40 == 8 then DiscountCat { category: mod i 6, pct: 5 } else Restock { sku, delta: 3 }
          _ -> Audit { tag: mod i 97 }
    )
    (Array.range 0 (n - 1))

prepare :: Effect (Effect Int)
prepare = do
  acts0 <- Bench.opaque (buildActions 2000)
  pure do
    acts <- Bench.opaque acts0
    let final = foldl reduce { items: Map.empty, revenue: 0, audits: 0 } acts
    let
      stockHash = foldl
        (\acc (Tuple _ it) -> mod (acc * 7 + it.qty * 3 + it.reserved + it.priceCents + it.bin) 1000003)
        0
        (Map.toUnfoldable final.items :: Array (Tuple Int ItemRec))
    pure (mod (final.revenue + final.audits * 13 + stockHash) 1000003)
