module Test.GraphHuffmanTree1000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.ST (ST)
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..), fromMaybe)
import Effect (Effect)

data HTree
  = HLeaf Int Int
  | HNode Int HTree HTree

treeWeight :: HTree -> Int
treeWeight = case _ of
  HLeaf w _ -> w
  HNode w _ _ -> w

siftUp :: forall r. Int -> STArray r HTree -> ST r Unit
siftUp idx heap
  | idx <= 0 = pure unit
  | otherwise = do
      let p = (idx - 1) / 2
      mbC <- STArray.peek idx heap
      mbP <- STArray.peek p heap
      case mbC, mbP of
        Just c, Just pv | treeWeight c < treeWeight pv -> do
          void (STArray.poke idx pv heap)
          void (STArray.poke p c heap)
          siftUp p heap
        _, _ -> pure unit

siftDown :: forall r. Int -> Int -> STArray r HTree -> ST r Unit
siftDown idx sz heap = do
  let l = idx * 2 + 1
  if l >= sz then pure unit
  else do
    let r = l + 1
    mbL <- STArray.peek l heap
    mbR <- if r < sz then STArray.peek r heap else pure Nothing
    let
      smallest = case mbL, mbR of
        Just lv, Just rv | treeWeight rv < treeWeight lv -> r
        _, _ -> l
    mbS <- STArray.peek smallest heap
    mbC <- STArray.peek idx heap
    case mbS, mbC of
      Just s, Just c | treeWeight s < treeWeight c -> do
        void (STArray.poke idx s heap)
        void (STArray.poke smallest c heap)
        siftDown smallest sz heap
      _, _ -> pure unit

buildHuffman :: Array Int -> HTree
buildHuffman freqs = ST.run do
  heap <- STArray.new
  fill 0 (Array.length freqs) heap
  sz0 <- STArray.length heap
  merge sz0 heap
  mbRoot <- STArray.peek 0 heap
  pure (fromMaybe (HLeaf 0 0) mbRoot)
  where
  fill :: forall r. Int -> Int -> STArray r HTree -> ST r Unit
  fill i n heap
    | i >= n = pure unit
    | otherwise = do
        let w = fromMaybe 0 (Array.index freqs i)
        when (w > 0) do
          pos <- STArray.length heap
          void (STArray.push (HLeaf w i) heap)
          siftUp pos heap
        fill (i + 1) n heap

  popMin :: forall r. Int -> STArray r HTree -> ST r (Maybe HTree)
  popMin sz heap = do
    top <- STArray.peek 0 heap
    let lastIdx = sz - 1
    when (lastIdx > 0) do
      mbLast <- STArray.peek lastIdx heap
      case mbLast of
        Just lv -> do
          void (STArray.poke 0 lv heap)
          siftDown 0 lastIdx heap
        Nothing -> pure unit
    pure top

  merge :: forall r. Int -> STArray r HTree -> ST r Unit
  merge sz heap
    | sz <= 1 = pure unit
    | otherwise = do
        mbA <- popMin sz heap
        mbB <- popMin (sz - 1) heap
        case mbA, mbB of
          Just a, Just b -> do
            let combined = HNode (treeWeight a + treeWeight b) a b
            let insPos = sz - 2
            void (STArray.poke insPos combined heap)
            siftUp insPos heap
            merge (sz - 1) heap
          _, _ -> pure unit

weightedDepthSum :: Int -> HTree -> Int
weightedDepthSum depth = case _ of
  HLeaf w sym -> mod (w * depth + sym) 1000003
  HNode _ l r -> mod (weightedDepthSum (depth + 1) l + weightedDepthSum (depth + 1) r) 1000003

prepare :: Effect (Effect Int)
prepare = do
  let syms = map (\i -> mod (i * 37 + 11) 256) (Array.range 0 999)
  syms0 <- Bench.opaque syms
  pure do
    xs <- Bench.opaque syms0
    let
      freqs = ST.run do
        arr <- STArray.thaw (Array.replicate 256 0)
        countLoop 0 (Array.length xs) xs arr
        STArray.unsafeFreeze arr
      tree = buildHuffman freqs
      bits = weightedDepthSum 0 tree
      check = foldl (\a f -> mod (a * 3 + f) 1000003) bits freqs
    pure check
  where
  countLoop :: forall r. Int -> Int -> Array Int -> STArray r Int -> ST r Unit
  countLoop i n xs arr
    | i >= n = pure unit
    | otherwise = do
        let s = fromMaybe 0 (Array.index xs i)
        cur <- map (fromMaybe 0) (STArray.peek s arr)
        void (STArray.poke s (cur + 1) arr)
        countLoop (i + 1) n xs arr
