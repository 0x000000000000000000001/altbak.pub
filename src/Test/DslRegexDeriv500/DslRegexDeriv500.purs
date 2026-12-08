module Test.DslRegexDeriv500 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..))
import Data.String.CodeUnits as CU
import Effect (Effect)

data Regex
  = Empty
  | Eps
  | Lit Char
  | Alt Regex Regex
  | Seq Regex Regex
  | Star Regex

derive instance eqRegex :: Eq Regex

nullable :: Regex -> Boolean
nullable = case _ of
  Empty -> false
  Eps -> true
  Lit _ -> false
  Alt a b -> nullable a || nullable b
  Seq a b -> nullable a && nullable b
  Star _ -> true

mkAlt :: Regex -> Regex -> Regex
mkAlt a b = case a, b of
  Empty, r -> r
  r, Empty -> r
  r1, r2 -> if r1 == r2 then r1 else Alt r1 r2

mkSeq :: Regex -> Regex -> Regex
mkSeq a b = case a, b of
  Empty, _ -> Empty
  _, Empty -> Empty
  Eps, r -> r
  r, Eps -> r
  r1, r2 -> Seq r1 r2

deriv :: Char -> Regex -> Regex
deriv c = case _ of
  Empty -> Empty
  Eps -> Empty
  Lit ch -> if ch == c then Eps else Empty
  Alt a b -> mkAlt (deriv c a) (deriv c b)
  Seq a b ->
    let da = mkSeq (deriv c a) b
    in if nullable a then mkAlt da (deriv c b) else da
  Star a -> mkSeq (deriv c a) (Star a)

matches :: Regex -> String -> Boolean
matches r0 s = go r0 0 (CU.length s)
  where
  go r i n
    | r == Empty = false
    | i >= n = nullable r
    | otherwise = case CU.charAt i s of
        Just c -> go (deriv c r) (i + 1) n
        Nothing -> nullable r

-- Pattern: (a|b)*abb(a|b)*
pattern :: Regex
pattern =
  let ab = Star (Alt (Lit 'a') (Lit 'b'))
  in Seq ab (Seq (Lit 'a') (Seq (Lit 'b') (Seq (Lit 'b') ab)))

mkSample :: Int -> String
mkSample i =
  let
    body = case mod i 5 of
      0 -> "aababbaaba"
      1 -> "bbbaabaaab"
      2 -> "abababbbaa"
      3 -> "aaaaaaaaab"
      _ -> "bababababb"
  in
    if mod i 2 == 0 then body <> "ab" else "ba" <> body

prepare :: Effect (Effect Int)
prepare = do
  samples0 <- Bench.opaque (map mkSample (Array.range 0 499))
  pure do
    samples <- Bench.opaque samples0
    let
      res = foldl
        (\acc s ->
          mod (if matches pattern s then acc * 3 + 1 else acc * 3) 1000003
        )
        0
        samples
    pure res
