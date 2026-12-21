module Test.AppBankLedger2000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (fromMaybe)
import Data.Tuple (Tuple(..))
import Effect (Effect)

data Tx
  = Deposit String Int
  | Withdraw String Int
  | Transfer String String Int

type Ledger =
  { balances :: Map String Int
  , rejected :: Int
  , fees :: Int
  }

applyTx :: Ledger -> Tx -> Ledger
applyTx st = case _ of
  Deposit acc amt ->
    let cur = fromMaybe 0 (Map.lookup acc st.balances)
    in st { balances = Map.insert acc (cur + amt) st.balances }
  Withdraw acc amt ->
    let cur = fromMaybe 0 (Map.lookup acc st.balances)
    in
      if cur < amt then st { rejected = st.rejected + 1 }
      else st { balances = Map.insert acc (cur - amt) st.balances }
  Transfer src dst amt ->
    let
      fee = max 1 (amt / 50)
      curSrc = fromMaybe 0 (Map.lookup src st.balances)
    in
      if src == dst || curSrc < amt + fee then
        st { rejected = st.rejected + 1 }
      else
        let
          curDst = fromMaybe 0 (Map.lookup dst st.balances)
          b1 = Map.insert src (curSrc - amt - fee) st.balances
          b2 = Map.insert dst (curDst + amt) b1
        in
          st { balances = b2, fees = mod (st.fees + fee) 1000003 }

buildTxs :: Int -> Array Tx
buildTxs n =
  let
    accts = map (\i -> "acct_" <> show i) (Array.range 0 63)
    acctAt k = fromMaybe "acct_0" (Array.index accts (mod k 64))
  in
    map
      (\i ->
        if i < 64 then Deposit (acctAt i) (500 + mod (i * 37) 500)
        else case mod i 5 of
          0 -> Deposit (acctAt (i * 7)) (50 + mod (i * 13) 200)
          1 -> Withdraw (acctAt (i * 11)) (30 + mod (i * 17) 300)
          _ -> Transfer (acctAt (i * 13 + 3)) (acctAt (i * 29 + 7)) (20 + mod (i * 19) 180)
      )
      (Array.range 0 (n - 1))

prepare :: Effect (Effect Int)
prepare = do
  txs0 <- Bench.opaque (buildTxs 2000)
  pure do
    txs <- Bench.opaque txs0
    let final = foldl applyTx { balances: Map.empty, rejected: 0, fees: 0 } txs
    let balSum = foldl (\a (Tuple _ b) -> mod (a * 3 + b) 1000003) 0 (Map.toUnfoldable final.balances :: Array (Tuple String Int))
    pure (mod (balSum + final.fees * 7 + final.rejected * 19) 1000003)
