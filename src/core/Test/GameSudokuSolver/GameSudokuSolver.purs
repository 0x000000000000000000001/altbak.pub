module Test.GameSudokuSolver (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Foldable (foldl)
import Data.Int.Bits ((.&.), (.|.), shl, xor)
import Data.Maybe (fromMaybe)
import Effect (Effect)

peekOr :: forall r. Int -> STArray r Int -> ST r Int
peekOr idx arr = map (fromMaybe 0) (STArray.peek idx arr)

boxOf :: Int -> Int -> Int
boxOf r c = (r / 3) * 3 + (c / 3)

solveSudoku :: Array Int -> Int
solveSudoku puzzle = ST.run do
  board <- STArray.thaw puzzle
  rows <- STArray.thaw (Array.replicate 9 0)
  cols <- STArray.thaw (Array.replicate 9 0)
  boxes <- STArray.thaw (Array.replicate 9 0)
  empties <- STArray.new
  initLoop 0 board rows cols boxes empties
  numEmpty <- STArray.length empties
  _ <- backtrack 0 numEmpty board rows cols boxes empties
  score 0 0 board
  where
  initLoop :: forall r. Int -> STArray r Int -> STArray r Int -> STArray r Int -> STArray r Int -> STArray r Int -> ST r Unit
  initLoop idx board rows cols boxes empties
    | idx >= 81 = pure unit
    | otherwise = do
        v <- peekOr idx board
        if v == 0 then
          void (STArray.push idx empties)
        else do
          let r = idx / 9
          let c = mod idx 9
          let b = boxOf r c
          let bit = 1 `shl` v
          rm <- peekOr r rows
          cm <- peekOr c cols
          bm <- peekOr b boxes
          void (STArray.poke r (rm .|. bit) rows)
          void (STArray.poke c (cm .|. bit) cols)
          void (STArray.poke b (bm .|. bit) boxes)
        initLoop (idx + 1) board rows cols boxes empties

  backtrack :: forall r. Int -> Int -> STArray r Int -> STArray r Int -> STArray r Int -> STArray r Int -> STArray r Int -> ST r Boolean
  backtrack pos numEmpty board rows cols boxes empties
    | pos >= numEmpty = pure true
    | otherwise = do
        cell <- peekOr pos empties
        let r = cell / 9
        let c = mod cell 9
        let b = boxOf r c
        rm <- peekOr r rows
        cm <- peekOr c cols
        bm <- peekOr b boxes
        let used = rm .|. cm .|. bm
        tryDigit 1 cell r c b used pos numEmpty board rows cols boxes empties

  tryDigit :: forall r. Int -> Int -> Int -> Int -> Int -> Int -> Int -> Int -> STArray r Int -> STArray r Int -> STArray r Int -> STArray r Int -> STArray r Int -> ST r Boolean
  tryDigit d cell r c b used pos numEmpty board rows cols boxes empties
    | d > 9 = pure false
    | otherwise =
        let bit = 1 `shl` d
        in
          if (used .&. bit) /= 0 then
            tryDigit (d + 1) cell r c b used pos numEmpty board rows cols boxes empties
          else do
            rm <- peekOr r rows
            cm <- peekOr c cols
            bm <- peekOr b boxes
            void (STArray.poke cell d board)
            void (STArray.poke r (rm .|. bit) rows)
            void (STArray.poke c (cm .|. bit) cols)
            void (STArray.poke b (bm .|. bit) boxes)
            ok <- backtrack (pos + 1) numEmpty board rows cols boxes empties
            if ok then pure true
            else do
              void (STArray.poke cell 0 board)
              void (STArray.poke r (rm `xor` (rm .&. bit)) rows)
              void (STArray.poke c (cm `xor` (cm .&. bit)) cols)
              void (STArray.poke b (bm `xor` (bm .&. bit)) boxes)
              tryDigit (d + 1) cell r c b used pos numEmpty board rows cols boxes empties

  score :: forall r. Int -> Int -> STArray r Int -> ST r Int
  score i acc board
    | i >= 81 = pure acc
    | otherwise = do
        v <- peekOr i board
        score (i + 1) (mod (acc * 11 + v) 1000003) board

puzzles :: Array (Array Int)
puzzles =
  [ [ 5,3,0, 0,7,0, 0,0,0
    , 6,0,0, 1,9,5, 0,0,0
    , 0,9,8, 0,0,0, 0,6,0
    , 8,0,0, 0,6,0, 0,0,3
    , 4,0,0, 8,0,3, 0,0,1
    , 7,0,0, 0,2,0, 0,0,6
    , 0,6,0, 0,0,0, 2,8,0
    , 0,0,0, 4,1,9, 0,0,5
    , 0,0,0, 0,8,0, 0,7,9
    ]
  , [ 0,0,0, 2,6,0, 7,0,1
    , 6,8,0, 0,7,0, 0,9,0
    , 1,9,0, 0,0,4, 5,0,0
    , 8,2,0, 1,0,0, 0,4,0
    , 0,0,4, 6,0,2, 9,0,0
    , 0,5,0, 0,0,3, 0,2,8
    , 0,0,9, 3,0,0, 0,7,4
    , 0,4,0, 0,5,0, 0,3,6
    , 7,0,3, 0,1,8, 0,0,0
    ]
  , [ 0,2,0, 6,0,8, 0,0,0
    , 5,8,0, 0,0,9, 7,0,0
    , 0,0,0, 0,4,0, 0,0,0
    , 3,7,0, 0,0,0, 5,0,0
    , 6,0,0, 0,0,0, 0,0,4
    , 0,0,8, 0,0,0, 0,1,3
    , 0,0,0, 0,2,0, 0,0,0
    , 0,0,9, 8,0,0, 0,3,6
    , 0,0,0, 3,0,6, 0,9,0
    ]
  ]

prepare :: Effect (Effect Int)
prepare = do
  p0 <- Bench.opaque puzzles
  pure do
    ps <- Bench.opaque p0
    pure (foldl (\acc p -> mod (acc * 31 + solveSudoku p) 1000003) 0 ps)
