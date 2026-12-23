module Test.TriePrefixScores1000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Maybe (fromMaybe)
import Effect (Effect)

-- Flat array-backed 8-ary Trie in ST (each node = 8 child pointers + count).
peekOr :: forall r. Int -> STArray r Int -> ST r Int
peekOr idx arr = map (fromMaybe 0) (STArray.peek idx arr)

trieScores :: Array (Array Int) -> Int
trieScores words = ST.run do
  let maxNodes = 6000
  children <- STArray.thaw (Array.replicate (maxNodes * 8) (-1))
  counts <- STArray.thaw (Array.replicate maxNodes 0)
  _ <- insertAll 0 (Array.length words) 1 children counts
  scoreAll 0 (Array.length words) 0 children counts
  where
  insertWord :: forall r. Int -> Int -> Array Int -> Int -> Int -> STArray r Int -> STArray r Int -> ST r Int
  insertWord pos wlen word node nextNode children counts
    | pos >= wlen = pure nextNode
    | otherwise = do
        let ch = fromMaybe 0 (Array.index word pos)
        let slot = node * 8 + ch
        nxt <- peekOr slot children
        if nxt == -1 then do
          let allocated = nextNode
          void (STArray.poke slot allocated children)
          void (STArray.poke allocated 1 counts)
          insertWord (pos + 1) wlen word allocated (nextNode + 1) children counts
        else do
          c <- peekOr nxt counts
          void (STArray.poke nxt (c + 1) counts)
          insertWord (pos + 1) wlen word nxt nextNode children counts

  insertAll :: forall r. Int -> Int -> Int -> STArray r Int -> STArray r Int -> ST r Int
  insertAll i n nextNode children counts
    | i >= n = pure nextNode
    | otherwise = do
        let w = fromMaybe [] (Array.index words i)
        nextNode' <- insertWord 0 (Array.length w) w 0 nextNode children counts
        insertAll (i + 1) n nextNode' children counts

  scoreWord :: forall r. Int -> Int -> Array Int -> Int -> Int -> STArray r Int -> STArray r Int -> ST r Int
  scoreWord pos wlen word node acc children counts
    | pos >= wlen = pure acc
    | otherwise = do
        let ch = fromMaybe 0 (Array.index word pos)
        nxt <- peekOr (node * 8 + ch) children
        if nxt == -1 then pure acc
        else do
          c <- peekOr nxt counts
          scoreWord (pos + 1) wlen word nxt (acc + c) children counts

  scoreAll :: forall r. Int -> Int -> Int -> STArray r Int -> STArray r Int -> ST r Int
  scoreAll i n acc children counts
    | i >= n = pure acc
    | otherwise = do
        let w = fromMaybe [] (Array.index words i)
        s <- scoreWord 0 (Array.length w) w 0 0 children counts
        scoreAll (i + 1) n (mod (acc * 7 + s) 1000003) children counts

mkWord :: Int -> Array Int
mkWord i =
  let len = 4 + mod i 5
  in map (\j -> mod (i * (j + 3) + j * 5 + 1) 8) (Array.range 0 (len - 1))

prepare :: Effect (Effect Int)
prepare = do
  words0 <- Bench.opaque (map mkWord (Array.range 0 999))
  pure do
    words <- Bench.opaque words0
    pure (trieScores words)
