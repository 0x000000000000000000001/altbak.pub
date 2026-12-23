module Test.TextMarkdownRender200 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Char (toCharCode)
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.CodeUnits as CU
import Effect (Effect)

data Inline
  = Plain String
  | Code String
  | Bold String

data Block
  = Heading Int (Array Inline)
  | ListItem (Array Inline)
  | Paragraph (Array Inline)

parseInlines :: String -> Array Inline
parseInlines s = go 0 (CU.length s) "" []
  where
  flush txt acc = if CU.length txt == 0 then acc else Array.snoc acc (Plain txt)
  findChar ch i n
    | i >= n = n
    | CU.charAt i s == Just ch = i
    | otherwise = findChar ch (i + 1) n

  go i n buf acc
    | i >= n = flush buf acc
    | otherwise = case CU.charAt i s of
        Just '`' ->
          let end = findChar '`' (i + 1) n
          in go (end + 1) n "" (Array.snoc (flush buf acc) (Code (CU.slice (i + 1) end s)))
        Just '*' | CU.charAt (i + 1) s == Just '*' ->
          let end = findChar '*' (i + 2) n
          in go (end + 2) n "" (Array.snoc (flush buf acc) (Bold (CU.slice (i + 2) end s)))
        Just c -> go (i + 1) n (buf <> CU.singleton c) acc
        Nothing -> flush buf acc

parseLine :: String -> Block
parseLine line
  | CU.take 3 line == "###" = Heading 3 (parseInlines (CU.drop 4 line))
  | CU.take 2 line == "##" = Heading 2 (parseInlines (CU.drop 3 line))
  | CU.take 1 line == "#" = Heading 1 (parseInlines (CU.drop 2 line))
  | CU.take 2 line == "- " = ListItem (parseInlines (CU.drop 2 line))
  | otherwise = Paragraph (parseInlines line)

renderInline :: Inline -> String
renderInline = case _ of
  Plain s -> s
  Code s -> "<code>" <> s <> "</code>"
  Bold s -> "<strong>" <> s <> "</strong>"

renderBlock :: Block -> String
renderBlock = case _ of
  Heading lvl xs ->
    let tag = "h" <> show lvl
    in "<" <> tag <> ">" <> String.joinWith "" (map renderInline xs) <> "</" <> tag <> ">"
  ListItem xs -> "<li>" <> String.joinWith "" (map renderInline xs) <> "</li>"
  Paragraph xs -> "<p>" <> String.joinWith "" (map renderInline xs) <> "</p>"

hashStr :: String -> Int
hashStr s = go 0 (CU.length s) 0
  where
  go i n acc
    | i >= n = acc
    | otherwise = case CU.charAt i s of
        Just c -> go (i + 1) n (mod (acc * 31 + toCharCode c) 1000003)
        Nothing -> acc

mkDoc :: Int -> String
mkDoc n =
  String.joinWith "\n"
    ( map
        (\i -> case mod i 5 of
          0 -> "# Section " <> show i <> " with `code_" <> show i <> "`"
          1 -> "## Sub **bold" <> show i <> "** item"
          2 -> "- bullet `k" <> show i <> "` and **val" <> show i <> "**"
          3 -> "### Note " <> show i
          _ -> "Plain text line " <> show i <> " with `inline` and **emphasis** end."
        )
        (Array.range 0 (n - 1))
    )

prepare :: Effect (Effect Int)
prepare = do
  doc0 <- Bench.opaque (mkDoc 200)
  pure do
    doc <- Bench.opaque doc0
    let lines = String.split (String.Pattern "\n") doc
    let html = String.joinWith "\n" (map (renderBlock <<< parseLine) lines)
    pure (mod (CU.length html * 13 + hashStr html) 1000003)
