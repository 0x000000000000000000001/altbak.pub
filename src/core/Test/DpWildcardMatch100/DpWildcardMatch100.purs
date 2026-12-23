module Test.DpWildcardMatch100 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Foldable (foldl)
import Data.Maybe (fromMaybe)
import Data.Tuple (Tuple(..))
import Effect (Effect)

peekBool :: forall r. Int -> STArray r Boolean -> ST r Boolean
peekBool idx arr = map (fromMaybe false) (STArray.peek idx arr)

-- Codes: 0 = '*', 1 = '?', 2..27 = letters
wildcardMatch :: Array Int -> Array Int -> Boolean
wildcardMatch text pat = ST.run do
  let n = Array.length text
  let m = Array.length pat
  prev <- STArray.thaw (Array.replicate (m + 1) false)
  curr <- STArray.thaw (Array.replicate (m + 1) false)
  void (STArray.poke 0 true prev)
  initStars 1 m prev
  rowLoop 1 n m prev curr
  where
  initStars :: forall r. Int -> Int -> STArray r Boolean -> ST r Unit
  initStars j m prev
    | j > m = pure unit
    | otherwise =
        if fromMaybe (-1) (Array.index pat (j - 1)) == 0 then do
          void (STArray.poke j true prev)
          initStars (j + 1) m prev
        else
          pure unit

  rowLoop :: forall r. Int -> Int -> Int -> STArray r Boolean -> STArray r Boolean -> ST r Boolean
  rowLoop i n m prev curr
    | i > n = peekBool m prev
    | otherwise = do
        let tc = fromMaybe (-1) (Array.index text (i - 1))
        void (STArray.poke 0 false curr)
        colLoop 1 m tc prev curr
        rowLoop (i + 1) n m curr prev

  colLoop :: forall r. Int -> Int -> Int -> STArray r Boolean -> STArray r Boolean -> ST r Unit
  colLoop j m tc prev curr
    | j > m = pure unit
    | otherwise = do
        let pc = fromMaybe (-1) (Array.index pat (j - 1))
        ok <-
          if pc == 0 then do
            up <- peekBool j prev
            left <- peekBool (j - 1) curr
            pure (up || left)
          else if pc == 1 || pc == tc then
            peekBool (j - 1) prev
          else
            pure false
        void (STArray.poke j ok curr)
        colLoop (j + 1) m tc prev curr

mkPair :: Int -> Tuple (Array Int) (Array Int)
mkPair seed =
  let
    txt = map (\i -> 2 + mod (i * 3 + seed) 4) (Array.range 0 99)
    -- Every 11th position in pattern is '*' (matches arbitrary run), so slice 0..64 + trailing '*' matches unless mutated.
    pat = map
      (\j ->
        if j == 65 || mod j 11 == 0 then 0
        else if mod j 7 == 0 then 1
        else 2 + mod (j * 3 + seed + (if mod seed 3 == 0 && j == 50 then 1 else 0)) 4
      )
      (Array.range 0 65)
  in
    Tuple txt pat

prepare :: Effect (Effect Int)
prepare = do
  pairs0 <- Bench.opaque (map mkPair (Array.range 0 9))
  pure do
    pairs <- Bench.opaque pairs0
    pure
      ( foldl
          (\acc (Tuple t p) -> acc * 2 + if wildcardMatch t p then 1 else 0)
          0
          pairs
      )
