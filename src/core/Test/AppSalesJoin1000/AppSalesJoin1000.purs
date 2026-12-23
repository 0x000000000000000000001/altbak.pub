module Test.AppSalesJoin1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Effect (Effect)

type Product = { prodId :: Int, cat :: Int, unitPrice :: Int, cost :: Int }
type Sale = { prodId :: Int, region :: Int, qty :: Int }
type GroupAgg = { revenue :: Int, profit :: Int, units :: Int }

runJoin :: Array Product -> Array Sale -> Int
runJoin prods sales =
  let
    prodMap :: Map Int Product
    prodMap = foldl (\m p -> Map.insert p.prodId p m) Map.empty prods

    grouped :: Map (Tuple Int Int) GroupAgg
    grouped = foldl
      (\m s -> case Map.lookup s.prodId prodMap of
        Nothing -> m
        Just p ->
          let
            key = Tuple s.region p.cat
            rev = s.qty * p.unitPrice
            prof = s.qty * (p.unitPrice - p.cost)
          in
            case Map.lookup key m of
              Nothing -> Map.insert key { revenue: rev, profit: prof, units: s.qty } m
              Just g -> Map.insert key
                { revenue: g.revenue + rev
                , profit: g.profit + prof
                , units: g.units + s.qty
                }
                m
      )
      Map.empty
      sales

    sorted = Array.sortBy (\a b -> compare b.profit a.profit) (Array.fromFoldable grouped)
  in
    foldl (\acc g -> mod (acc * 31 + g.revenue + g.profit * 3 + g.units) 1000003) 0 sorted

buildProducts :: Int -> Array Product
buildProducts n =
  map
    (\i ->
      let cost = 20 + mod (i * 19 + 5) 180
      in { prodId: i, cat: mod i 10, unitPrice: cost + 10 + mod (i * 13) 90, cost }
    )
    (Array.range 0 (n - 1))

buildSales :: Int -> Array Sale
buildSales n =
  map
    (\i -> { prodId: mod (i * 37 + 11) 120, region: mod (i * 7 + 3) 8, qty: 1 + mod (i * 5) 12 })
    (Array.range 0 (n - 1))

prepare :: Effect (Effect Int)
prepare = do
  prods0 <- Bench.opaque (buildProducts 100)
  sales0 <- Bench.opaque (buildSales 1000)
  pure do
    prods <- Bench.opaque prods0
    sales <- Bench.opaque sales0
    pure (runJoin prods sales)
