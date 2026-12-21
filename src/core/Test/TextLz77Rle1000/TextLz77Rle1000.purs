module Test.TextLz77Rle1000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Maybe (Maybe(..), fromMaybe)
import Effect (Effect)

data Token
  = Literal Int
  | Match Int Int

-- LZ77 compressor (window=64, maxMatch=18) + decompressor round-trip on 1000-byte structured input.
compress :: Array Int -> Array Token
compress input = ST.run do
  out <- STArray.new
  go 0 (Array.length input) out
  STArray.unsafeFreeze out
  where
  at i = fromMaybe (-1) (Array.index input i)

  matchLen p1 p2 n acc
    | acc >= 18 || p2 + acc >= n = acc
    | at (p1 + acc) == at (p2 + acc) = matchLen p1 p2 n (acc + 1)
    | otherwise = acc

  findBest pos n start bestDist bestLen cur
    | cur >= pos = { dist: bestDist, len: bestLen }
    | otherwise =
        let l = matchLen cur pos n 0
        in
          if l > bestLen then findBest pos n start (pos - cur) l (cur + 1)
          else findBest pos n start bestDist bestLen (cur + 1)

  go :: forall r. Int -> Int -> STArray r Token -> ST r Unit
  go pos n out
    | pos >= n = pure unit
    | otherwise = do
        let winStart = max 0 (pos - 64)
        let best = findBest pos n winStart 0 0 winStart
        if best.len >= 3 then do
          void (STArray.push (Match best.dist best.len) out)
          go (pos + best.len) n out
        else do
          void (STArray.push (Literal (at pos)) out)
          go (pos + 1) n out

decompress :: Array Token -> Array Int
decompress tokens = ST.run do
  out <- STArray.new
  go 0 (Array.length tokens) out
  STArray.unsafeFreeze out
  where
  copyRun :: forall r. Int -> Int -> STArray r Int -> ST r Unit
  copyRun dist rem out
    | rem <= 0 = pure unit
    | otherwise = do
        curLen <- STArray.length out
        v <- map (fromMaybe 0) (STArray.peek (curLen - dist) out)
        void (STArray.push v out)
        copyRun dist (rem - 1) out

  go :: forall r. Int -> Int -> STArray r Int -> ST r Unit
  go i n out
    | i >= n = pure unit
    | otherwise = case Array.index tokens i of
        Nothing -> pure unit
        Just (Literal b) -> do
          void (STArray.push b out)
          go (i + 1) n out
        Just (Match dist len) -> do
          copyRun dist len out
          go (i + 1) n out

checksum :: Array Int -> Int
checksum xs = go 0 (Array.length xs) 0
  where
  go i n acc
    | i >= n = acc
    | otherwise = go (i + 1) n (mod (acc * 31 + fromMaybe 0 (Array.index xs i)) 1000003)

mkInput :: Int -> Array Int
mkInput n =
  map
    (\i ->
      let blk = mod i 32
      in if blk < 16 then 65 + mod blk 6 else 65 + mod (i * 7 + blk) 12
    )
    (Array.range 0 (n - 1))

prepare :: Effect (Effect Int)
prepare = do
  in0 <- Bench.opaque (mkInput 1000)
  pure do
    xs <- Bench.opaque in0
    let toks = compress xs
    let rt = decompress toks
    pure (mod (Array.length toks * 17 + checksum rt) 1000003)
