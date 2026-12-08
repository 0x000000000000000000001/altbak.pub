module Test.AppOrderBook1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Effect (Effect)

data Side = Buy | Sell

type Order = { id :: Int, side :: Side, price :: Int, qty :: Int }

type Book =
  { bids :: Map Int (Array Order)
  , asks :: Map Int (Array Order)
  , volume :: Int
  , turnover :: Int
  }

addLevel :: Int -> Order -> Map Int (Array Order) -> Map Int (Array Order)
addLevel price ord m = case Map.lookup price m of
  Nothing -> Map.insert price [ ord ] m
  Just xs -> Map.insert price (Array.snoc xs ord) m

matchLevel :: Int -> Int -> Array Order -> { rem :: Int, rest :: Array Order, filled :: Int }
matchLevel qty0 _ queue = go 0 (Array.length queue) qty0 0 []
  where
  go i n rem filled kept
    | i >= n = { rem, rest: kept, filled }
    | otherwise = case Array.index queue i of
        Nothing -> { rem, rest: kept, filled }
        Just o ->
          if rem <= 0 then
            go (i + 1) n 0 filled (Array.snoc kept o)
          else if o.qty <= rem then
            go (i + 1) n (rem - o.qty) (filled + o.qty) kept
          else
            go (i + 1) n 0 (filled + rem) (Array.snoc kept (o { qty = o.qty - rem }))

matchBuy :: Order -> Book -> Book
matchBuy ord bk
  | ord.qty <= 0 = bk
  | otherwise = case Map.findMin bk.asks of
      Just { key: askPrice, value: queue } | askPrice <= ord.price ->
        let
          res = matchLevel ord.qty askPrice queue
          asks' = if Array.null res.rest then Map.delete askPrice bk.asks else Map.insert askPrice res.rest bk.asks
          bk' = bk
            { asks = asks'
            , volume = mod (bk.volume + res.filled) 1000003
            , turnover = mod (bk.turnover + res.filled * askPrice) 1000003
            }
        in
          matchBuy (ord { qty = res.rem }) bk'
      _ ->
        bk { bids = addLevel ord.price ord bk.bids }

matchSell :: Order -> Book -> Book
matchSell ord bk
  | ord.qty <= 0 = bk
  | otherwise = case Map.findMax bk.bids of
      Just { key: bidPrice, value: queue } | bidPrice >= ord.price ->
        let
          res = matchLevel ord.qty bidPrice queue
          bids' = if Array.null res.rest then Map.delete bidPrice bk.bids else Map.insert bidPrice res.rest bk.bids
          bk' = bk
            { bids = bids'
            , volume = mod (bk.volume + res.filled) 1000003
            , turnover = mod (bk.turnover + res.filled * bidPrice) 1000003
            }
        in
          matchSell (ord { qty = res.rem }) bk'
      _ ->
        bk { asks = addLevel ord.price ord bk.asks }

processOrder :: Book -> Order -> Book
processOrder bk ord = case ord.side of
  Buy -> matchBuy ord bk
  Sell -> matchSell ord bk

buildOrders :: Int -> Array Order
buildOrders n =
  map
    (\i ->
      let
        side = if mod i 2 == 0 then Buy else Sell
        price = 95 + mod (i * 17 + 3) 20
        qty = 1 + mod (i * 7 + 2) 15
      in
        { id: i, side, price, qty }
    )
    (Array.range 0 (n - 1))

prepare :: Effect (Effect Int)
prepare = do
  ords0 <- Bench.opaque (buildOrders 1000)
  pure do
    ords <- Bench.opaque ords0
    let final = foldl processOrder { bids: Map.empty, asks: Map.empty, volume: 0, turnover: 0 } ords
    let bidCount = foldl (\a (Tuple _ xs) -> a + Array.length xs) 0 (Map.toUnfoldable final.bids :: Array (Tuple Int (Array Order)))
    let askCount = foldl (\a (Tuple _ xs) -> a + Array.length xs) 0 (Map.toUnfoldable final.asks :: Array (Tuple Int (Array Order)))
    pure (mod (final.turnover + final.volume * 7 + bidCount * 13 + askCount * 19) 1000003)
