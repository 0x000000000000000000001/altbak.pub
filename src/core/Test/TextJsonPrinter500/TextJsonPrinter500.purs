module Test.TextJsonPrinter500 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Char (toCharCode)
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.CodeUnits as CU
import Data.Tuple (Tuple(..))
import Effect (Effect)

data Json
  = JNull
  | JBool Boolean
  | JInt Int
  | JStr String
  | JArr (Array Json)
  | JObj (Array (Tuple String Json))

escapeStr :: String -> String
escapeStr s = "\"" <> go 0 (CU.length s) "" <> "\""
  where
  go i n acc
    | i >= n = acc
    | otherwise = case CU.charAt i s of
        Just '"' -> go (i + 1) n (acc <> "\\\"")
        Just '\\' -> go (i + 1) n (acc <> "\\\\")
        Just '\n' -> go (i + 1) n (acc <> "\\n")
        Just c -> go (i + 1) n (acc <> CU.singleton c)
        Nothing -> acc

printJson :: Json -> String
printJson = case _ of
  JNull -> "null"
  JBool b -> if b then "true" else "false"
  JInt n -> show n
  JStr s -> escapeStr s
  JArr xs -> "[" <> String.joinWith "," (map printJson xs) <> "]"
  JObj kvs ->
    "{"
      <> String.joinWith "," (map (\(Tuple k v) -> escapeStr k <> ":" <> printJson v) kvs)
      <> "}"

mkItem :: Int -> Json
mkItem i =
  JObj
    [ Tuple "id" (JInt i)
    , Tuple "name" (JStr ("item_" <> show i <> (if mod i 7 == 0 then "\\\"ok" else "")))
    , Tuple "active" (JBool (mod i 2 == 0))
    , Tuple "tags" (JArr [ JInt (mod i 5), JInt (mod (i * 3) 11), if mod i 4 == 0 then JNull else JStr "std" ])
    ]

hashStr :: String -> Int
hashStr s = go 0 (CU.length s) 0
  where
  go i n acc
    | i >= n = acc
    | otherwise = case CU.charAt i s of
        Just c -> go (i + 1) n (mod (acc * 31 + toCharCode c) 1000003)
        Nothing -> acc

prepare :: Effect (Effect Int)
prepare = do
  let doc = JArr (map mkItem (Array.range 0 99))
  doc0 <- Bench.opaque doc
  pure do
    d <- Bench.opaque doc0
    let out = printJson d
    pure (mod (CU.length out * 17 + hashStr out) 1000003)
