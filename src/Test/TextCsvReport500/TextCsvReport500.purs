module Test.TextCsvReport500 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Char (toCharCode)
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.CodeUnits as CU
import Data.Tuple (Tuple(..))
import Effect (Effect)

type RowStats = { count :: Int, totalCents :: Int, maxCents :: Int }

parseCsvFields :: String -> Array String
parseCsvFields line = go 0 (CU.length line) false "" []
  where
  go i n inQ cur acc
    | i >= n = Array.snoc acc cur
    | otherwise = case CU.charAt i line of
        Just '"' ->
          if inQ && CU.charAt (i + 1) line == Just '"' then
            go (i + 2) n true (cur <> "\"") acc
          else
            go (i + 1) n (not inQ) cur acc
        Just ',' | not inQ ->
          go (i + 1) n false "" (Array.snoc acc cur)
        Just c ->
          go (i + 1) n inQ (cur <> CU.singleton c) acc
        Nothing -> Array.snoc acc cur

parseIntSimple :: String -> Int
parseIntSimple s = go 0 (CU.length s) 0
  where
  go i n acc
    | i >= n = acc
    | otherwise = case CU.charAt i s of
        Just c | c >= '0' && c <= '9' -> go (i + 1) n (acc * 10 + (toCharCode c - 48))
        _ -> acc

processCsv :: String -> Int
processCsv text =
  let
    lines = String.split (String.Pattern "\n") text
    agg :: Map String RowStats
    agg = foldl
      (\m line ->
        let
          cols = parseCsvFields line
          cat = fromMaybe "" (Array.index cols 1)
          qty = parseIntSimple (fromMaybe "0" (Array.index cols 2))
          price = parseIntSimple (fromMaybe "0" (Array.index cols 3))
          amt = qty * price
        in
          if CU.length cat == 0 then m
          else case Map.lookup cat m of
            Nothing -> Map.insert cat { count: 1, totalCents: amt, maxCents: amt } m
            Just st -> Map.insert cat
              { count: st.count + 1
              , totalCents: st.totalCents + amt
              , maxCents: max st.maxCents amt
              }
              m
      )
      Map.empty
      lines
  in
    foldl
      (\acc (Tuple _ st) -> mod (acc * 31 + st.count * 7 + st.totalCents + st.maxCents) 1000003)
      0
      (Map.toUnfoldable agg :: Array (Tuple String RowStats))

mkCsv :: Int -> String
mkCsv n =
  let
    cats = [ "books", "food", "tech", "home", "music", "games", "tools", "sport" ]
    mkLine i =
      let
        cat = fromMaybe "misc" (Array.index cats (mod i 8))
        qty = 1 + mod (i * 3) 9
        price = 100 + mod (i * 47 + 19) 900
        note = if mod i 5 == 0 then "\"item, " <> show i <> "\"" else "item_" <> show i
      in
        show i <> "," <> cat <> "," <> show qty <> "," <> show price <> "," <> note
  in
    String.joinWith "\n" (map mkLine (Array.range 0 (n - 1)))

prepare :: Effect (Effect Int)
prepare = do
  csv0 <- Bench.opaque (mkCsv 500)
  pure do
    csv <- Bench.opaque csv0
    pure (processCsv csv)
