module Test.AppSpreadsheetEval200 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Maybe (Maybe(..), fromMaybe)
import Effect (Effect)

data Formula
  = FConst Int
  | FRef Int
  | FAdd Formula Formula
  | FMul Formula Formula
  | FSumRange Int Int
  | FIfPos Formula Formula Formula

-- Memoized DAG evaluator over 200 spreadsheet cells.
evalSheet :: Array Formula -> Int
evalSheet sheet = ST.run do
  let n = Array.length sheet
  vals <- STArray.thaw (Array.replicate n 0)
  done <- STArray.thaw (Array.replicate n false)
  evalAll 0 n 0 vals done
  where
  evalCell :: forall r. Int -> STArray r Int -> STArray r Boolean -> ST r Int
  evalCell idx vals done = do
    isDone <- map (fromMaybe false) (STArray.peek idx done)
    if isDone then
      map (fromMaybe 0) (STArray.peek idx vals)
    else case Array.index sheet idx of
      Nothing -> pure 0
      Just f -> do
        v <- evalFormula f vals done
        void (STArray.poke idx v vals)
        void (STArray.poke idx true done)
        pure v

  evalRange :: forall r. Int -> Int -> Int -> STArray r Int -> STArray r Boolean -> ST r Int
  evalRange i hi acc vals done
    | i > hi = pure acc
    | otherwise = do
        v <- evalCell i vals done
        evalRange (i + 1) hi (mod (acc + v) 1000003) vals done

  evalFormula :: forall r. Formula -> STArray r Int -> STArray r Boolean -> ST r Int
  evalFormula f vals done = case f of
    FConst v -> pure v
    FRef idx -> evalCell idx vals done
    FAdd a b -> do
      va <- evalFormula a vals done
      vb <- evalFormula b vals done
      pure (mod (va + vb) 1000003)
    FMul a b -> do
      va <- evalFormula a vals done
      vb <- evalFormula b vals done
      pure (mod (va * vb) 1000003)
    FSumRange lo hi -> evalRange lo hi 0 vals done
    FIfPos c t e -> do
      vc <- evalFormula c vals done
      if mod vc 2 == 0 then evalFormula t vals done else evalFormula e vals done

  evalAll :: forall r. Int -> Int -> Int -> STArray r Int -> STArray r Boolean -> ST r Int
  evalAll i n acc vals done
    | i >= n = pure acc
    | otherwise = do
        v <- evalCell i vals done
        evalAll (i + 1) n (mod (acc * 7 + v) 1000003) vals done

buildSheet :: Int -> Array Formula
buildSheet n =
  map
    (\i ->
      if i < 20 then FConst (3 + mod (i * 11 + 5) 47)
      else case mod i 5 of
        0 -> FAdd (FRef (i - 1)) (FMul (FRef (i - 7)) (FConst 3))
        1 -> FSumRange (max 0 (i - 8)) (i - 1)
        2 -> FIfPos (FRef (i - 3)) (FAdd (FRef (i - 2)) (FConst 11)) (FMul (FRef (i - 5)) (FConst 2))
        3 -> FMul (FRef (mod (i * 3) i)) (FAdd (FRef (i - 1)) (FConst 1))
        _ -> FAdd (FSumRange (max 0 (i - 5)) (i - 1)) (FRef (i - 9))
    )
    (Array.range 0 (n - 1))

prepare :: Effect (Effect Int)
prepare = do
  sheet0 <- Bench.opaque (buildSheet 200)
  pure do
    sheet <- Bench.opaque sheet0
    pure (evalSheet sheet)
