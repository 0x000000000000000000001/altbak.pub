module Test.TextJsonDiff200 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Effect (Effect)

data JVal
  = JNull
  | JBool Boolean
  | JInt Int
  | JStr String
  | JArr (Array JVal)
  | JObj (Map String JVal)

data Patch
  = Added String JVal
  | Removed String
  | Changed String JVal
  | Nested String (Array Patch)

derive instance eqJVal :: Eq JVal

diffObj :: Map String JVal -> Map String JVal -> Array Patch
diffObj a b =
  let
    onA = foldl
      (\acc (Tuple k va) -> case Map.lookup k b of
        Nothing -> Array.snoc acc (Removed k)
        Just vb ->
          if va == vb then acc
          else case va, vb of
            JObj ma, JObj mb ->
              let sub = diffObj ma mb
              in if Array.null sub then acc else Array.snoc acc (Nested k sub)
            _, _ -> Array.snoc acc (Changed k vb)
      )
      []
      (Map.toUnfoldable a :: Array (Tuple String JVal))
    onB = foldl
      (\acc (Tuple k vb) ->
        if Map.member k a then acc else Array.snoc acc (Added k vb)
      )
      onA
      (Map.toUnfoldable b :: Array (Tuple String JVal))
  in
    onB

scorePatch :: Patch -> Int
scorePatch = case _ of
  Added _ _ -> 3
  Removed _ -> 5
  Changed _ v -> case v of
    JInt n -> 7 + mod n 19
    JBool b -> if b then 11 else 13
    _ -> 17
  Nested _ ps -> foldl (\a p -> mod (a * 3 + scorePatch p) 1000003) 1 ps

mkNode :: Int -> Int -> Map String JVal
mkNode variant i =
  let
    base =
      Map.fromFoldable
        [ Tuple "id" (JInt i)
        , Tuple "score" (JInt (mod (i * 13 + variant * (if mod i 5 == 0 then 7 else 0)) 500))
        , Tuple "flag" (JBool (mod (i + variant * (if mod i 9 == 0 then 1 else 0)) 2 == 0))
        , Tuple "meta" (JObj (Map.fromFoldable
            [ Tuple "ver" (JInt (1 + (if variant == 1 && mod i 4 == 0 then 1 else 0)))
            , Tuple "tag" (JStr (if variant == 1 && mod i 6 == 0 then "new" else "old"))
            ]))
        ]
  in
    if variant == 0 && mod i 11 == 0 then Map.insert "legacy" JNull base
    else if variant == 1 && mod i 13 == 0 then Map.insert "extra" (JInt (i + 1)) base
    else base

prepare :: Effect (Effect Int)
prepare = do
  let lefts = map (mkNode 0) (Array.range 0 199)
  let rights = map (mkNode 1) (Array.range 0 199)
  l0 <- Bench.opaque lefts
  r0 <- Bench.opaque rights
  pure do
    ls <- Bench.opaque l0
    rs <- Bench.opaque r0
    let
      total = foldl
        (\acc (Tuple a b) ->
          let ps = diffObj a b
          in foldl (\s p -> mod (s * 7 + scorePatch p) 1000003) acc ps
        )
        0
        (Array.zip ls rs)
    pure total
