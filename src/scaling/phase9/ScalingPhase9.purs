-- | Phase 9 general Data.Array scaling suite (compaction + scanl + VRAM structural ops,
-- | fused map/zipWith/foldl, multi-pass Record automaton, 64x64 tiled MatMul,
-- | and shared-memory atomic histograms). 100% standard PureScript, zero FFI.
module ScalingPhase9 (main) where

import Prelude

import Bench as Bench
import Control.Monad.ST as ST
import Data.Array as Array
import Data.Array.ST as STArray
import Data.Foldable (foldl)
import Data.Int (toNumber)
import Data.Int.Bits ((.&.), (.^.), shl, zshr)
import Data.Maybe (Maybe(..), fromMaybe)
import Effect (Effect)
import Effect.Console (error, log)

bitMix :: Int -> Int -> Int
bitMix rounds x = go rounds x
  where
  go r acc
    | r <= 0 = acc
    | otherwise =
        let a = (shl acc 5) .^. (zshr acc 3) + (acc * 13) + 17
        in go (r - 1) (a .^. (zshr a 7))

-- 1. Stream compaction (mapMaybe) + VRAM reverse/slice + Blelloch scanl (+)
runCompactScan :: Int -> Int
runCompactScan n =
  let
    xs = map (\i -> bitMix 6 (i * 19 + 7)) (Array.range 0 (n - 1))
    kept = Array.mapMaybe (\x ->
      let h = bitMix 8 x
      in if (h .&. 3) /= 0 then Just (h .^. x) else Nothing
    ) xs
    rev = Array.reverse kept
    sl = Array.slice 1 (Array.length rev - 1) rev
    ps = Array.scanl (+) 0 sl
  in
    foldl (.^.) 0 ps

-- 2. Adjacent map fusion (map >>> map >>> map) + fused foldl (+) (zipWith)
runZipFold :: Int -> Int
runZipFold n =
  let
    s1 = map (\x -> x + 7)
      (map (\x -> (shl x 3) .^. (zshr x 2))
        (map (\i -> bitMix 8 (i * 17 + 3)) (Array.range 0 (n - 1))))
    s2 = map (\i -> bitMix 8 (i * 31 + 11)) (Array.range 0 (n - 1))
  in
    foldl (+) 0 (Array.zipWith (\a b -> bitMix 8 (a .^. b) + (a .&. 255)) s1 s2)

-- 3. Multi-pass Record automaton (Int + Boolean fields, iterateN k (map stepCell))
type Cell = { val :: Int, energy :: Int, active :: Boolean }

initCell :: Int -> Cell
initCell i =
  let h = bitMix 8 (i * 23 + 5)
  in { val: h, energy: h .&. 1023, active: (h .&. 1) == 0 }

stepCell :: Cell -> Cell
stepCell c =
  let
    h = bitMix 10 (c.val + c.energy)
    e2 = if c.active then (c.energy + (h .&. 31)) .&. 4095 else (c.energy + 3) .&. 4095
  in
    { val: h .^. c.val, energy: e2, active: (h .&. 3) /= 0 }

iterateN :: forall a. Int -> (a -> a) -> a -> a
iterateN k f x = go k x
  where
  go n acc
    | n <= 0 = acc
    | otherwise = go (n - 1) (f acc)

runRecAuto :: Int -> Int -> Int
runRecAuto n passes =
  let
    init = map initCell (Array.range 0 (n - 1))
    final = iterateN passes (map stepCell) init
    scores = map (\c -> c.val + c.energy + (if c.active then 1 else 0)) final
  in
    foldl (.^.) 0 scores

-- 4. Idiomatic row-major integer MatMul: A (m x k) * B (k x n)
matMul :: Int -> Int -> Int -> Array Int -> Array Int -> Array Int
matMul m k n a b = map cell (Array.range 0 (m * n - 1))
  where
  cell idx =
    let r = idx / n
        c = idx `mod` n
        go j acc
          | j >= k = acc
          | otherwise =
              let av = fromMaybe 0 (Array.index a (r * k + j))
                  bv = fromMaybe 0 (Array.index b (j * n + c))
              in go (j + 1) (acc + av * bv)
    in go 0 0

runMatMul :: Int -> Int
runMatMul dim =
  let
    a = map (\i -> ((i * 17) .^. 123) .&. 255) (Array.range 0 (dim * dim - 1))
    b = map (\i -> ((i * 31) .^. 77) .&. 255) (Array.range 0 (dim * dim - 1))
    c = matMul dim dim dim a b
  in
    foldl (+) 0 c

-- 5. Shared-memory atomic histograms (functional foldl + imperative ST.run)
histFoldWeighted :: Int -> Array Int -> Array Int
histFoldWeighted nb xs =
  foldl (\acc x ->
    let h = bitMix 12 x
        b = h .&. 127
        w = if (h .&. 1) == 0 then 3 else -2
    in fromMaybe acc (Array.modifyAt b (_ + w) acc)) (Array.replicate nb 0) xs

histST :: Int -> Array Int -> Array Int
histST nb xs = ST.run do
  counts <- STArray.unsafeThaw (Array.replicate nb 0)
  ST.foreach xs \x -> do
    let h = bitMix 12 x
        b = if (h .&. 63) == 0 then -1 else h .&. 63
    void (STArray.modify b (_ + 1) counts)
  STArray.unsafeFreeze counts

hashBins :: Array Int -> Int
hashBins bs = foldl (+) 0 (Array.mapWithIndex (\i v -> (i + 1) * (v .^. 0x5A5A)) bs)

runHistogram :: Int -> Int
runHistogram n =
  let
    xs = map (\i -> bitMix 6 (i * 29 + 13)) (Array.range 0 (n - 1))
    h1 = histFoldWeighted 128 xs
    h2 = histST 64 xs
  in
    hashBins h1 .^. hashBins h2

benchCase :: String -> Int -> (Unit -> Int) -> Effect Unit
benchCase label iters fn = do
  error ("@@ROW " <> label)
  first <- Bench.opaque (fn unit)
  t0 <- Bench.benchNow
  let
    go n acc
      | n <= 0 = pure acc
      | otherwise = do
          v <- Bench.opaque (fn unit)
          go (n - 1) v
  _ <- go iters first
  t1 <- Bench.benchNow
  let us = (t1 - t0) / toNumber iters
  log $ label <> "|" <> show first <> "|" <> show us

main :: Effect Unit
main = do
  benchCase "compact/small" 50 (\_ -> runCompactScan 1000)
  benchCase "compact/mid" 5 (\_ -> runCompactScan 50000)
  benchCase "compact/big" 2 (\_ -> runCompactScan 1000000)

  benchCase "zipfold/small" 50 (\_ -> runZipFold 1000)
  benchCase "zipfold/mid" 5 (\_ -> runZipFold 50000)
  benchCase "zipfold/big" 2 (\_ -> runZipFold 1000000)

  benchCase "rec-auto/small" 20 (\_ -> runRecAuto 500 8)
  benchCase "rec-auto/mid" 3 (\_ -> runRecAuto 20000 12)
  benchCase "rec-auto/big" 1 (\_ -> runRecAuto 524288 16)

  benchCase "matmul/small" 20 (\_ -> runMatMul 32)
  benchCase "matmul/mid" 2 (\_ -> runMatMul 192)
  benchCase "matmul/big" 1 (\_ -> runMatMul 1024)

  benchCase "histogram/small" 20 (\_ -> runHistogram 2000)
  benchCase "histogram/mid" 3 (\_ -> runHistogram 80000)
  benchCase "histogram/big" 2 (\_ -> runHistogram 2000000)
