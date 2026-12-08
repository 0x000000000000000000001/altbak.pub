module Test.GraphWordLadderBfs (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String.CodeUnits as CU
import Data.Tuple (Tuple(..))
import Effect (Effect)

-- Build 4-letter vocabulary over alphabet {a,b,c,d} (256 words, sparse subset ~180 words)
alphabet :: Array Char
alphabet = [ 'a', 'b', 'c', 'd' ]

buildVocab :: Array String
buildVocab =
  Array.mapMaybe
    (\i ->
      if mod (i * 7 + 3) 10 < 7 || i == 0 || i == 255 then
        let
          c0 = CU.singleton (alphaAt (mod (i / 64) 4))
          c1 = CU.singleton (alphaAt (mod (i / 16) 4))
          c2 = CU.singleton (alphaAt (mod (i / 4) 4))
          c3 = CU.singleton (alphaAt (mod i 4))
        in
          Just (c0 <> c1 <> c2 <> c3)
      else
        Nothing
    )
    (Array.range 0 255)
  where
  alphaAt idx = case Array.index alphabet idx of
    Just c -> c
    Nothing -> 'a'

neighbors :: Set String -> String -> Array String
neighbors dict word =
  Array.concatMap
    (\pos ->
      let
        pre = CU.take pos word
        suf = CU.drop (pos + 1) word
        orig = CU.charAt pos word
      in
        Array.mapMaybe
          (\ch ->
            if Just ch == orig then Nothing
            else
              let cand = pre <> CU.singleton ch <> suf
              in if Set.member cand dict then Just cand else Nothing
          )
          alphabet
    )
    [ 0, 1, 2, 3 ]

bfs :: Set String -> String -> Map String Int
bfs dict start = go [ Tuple start 0 ] (Map.singleton start 0)
  where
  go frontier dists
    | Array.null frontier = dists
    | otherwise =
        let
          step acc (Tuple w d) =
            foldl
              (\st nb ->
                if Map.member nb st.dists then st
                else
                  { dists: Map.insert nb (d + 1) st.dists
                  , next: Array.snoc st.next (Tuple nb (d + 1))
                  }
              )
              acc
              (neighbors dict w)
          res = foldl step { dists, next: [] } frontier
        in
          go res.next res.dists

prepare :: Effect (Effect Int)
prepare = do
  vocab0 <- Bench.opaque buildVocab
  pure do
    vocab <- Bench.opaque vocab0
    let dict = Set.fromFoldable vocab
    let dists = bfs dict "aaaa"
    let total = foldl (\acc d -> mod (acc * 31 + d + 1) 1000003) 0 dists
    pure total
