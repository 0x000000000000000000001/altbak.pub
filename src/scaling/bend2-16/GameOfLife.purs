-- | Bend 2 benchmark 03: `gameoflife` (4x4 toroidal bit-packed Conway soup census).
-- | small: size=1,  gens=2  -> 2601177279
-- | big:   size=18, gens=32 -> 2016151040 (16,777,216 soups)
module Scaling.Bend2.GameOfLife (runGameOfLife, main) where

import Prelude

import Data.Array as Array
import Data.Int.Bits (and, or, shl, xor, zshr)
import Data.Maybe (fromMaybe)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imulHash)

type Census =
  { pop :: Int
  , still :: Int
  , osc :: Int
  , mix :: Int
  }

cellGet :: Int -> Int -> Int -> Int
cellGet board r c =
  and (zshr board (and (shl (and r 3) 2 + and c 3) 31)) 1

neighborCount :: Int -> Int -> Int -> Int
neighborCount board r c =
  cellGet board (r - 1) (c - 1)
    + cellGet board (r - 1) c
    + cellGet board (r - 1) (c + 1)
    + cellGet board r (c - 1)
    + cellGet board r (c + 1)
    + cellGet board (r + 1) (c - 1)
    + cellGet board (r + 1) c
    + cellGet board (r + 1) (c + 1)

stepCell :: Int -> Int -> Int
stepCell board pos =
  let
    r = zshr pos 2
    c = and pos 3
    alive = cellGet board r c
    n = neighborCount board r c
    next =
      if alive == 0 then
        if n == 3 then 1 else 0
      else
        if n == 2 || n == 3 then 1 else 0
  in
    shl next (and pos 31)

boardStep :: Int -> Int
boardStep b =
  or (stepCell b 0)
    (or (stepCell b 1)
      (or (stepCell b 2)
        (or (stepCell b 3)
          (or (stepCell b 4)
            (or (stepCell b 5)
              (or (stepCell b 6)
                (or (stepCell b 7)
                  (or (stepCell b 8)
                    (or (stepCell b 9)
                      (or (stepCell b 10)
                        (or (stepCell b 11)
                          (or (stepCell b 12)
                            (or (stepCell b 13)
                              (or (stepCell b 14) (stepCell b 15)))))))))))))))

boardRun :: Int -> Int -> Int
boardRun n0 b0 = go n0 b0
  where
  go n b
    | n <= 0 = b
    | otherwise = go (n - 1) (boardStep b)

boardPopcount :: Int -> Int
boardPopcount b =
  let
    a = b - and (zshr b 1) 21845
    c = and a 13107 + and (zshr a 2) 13107
    d = and (c + zshr c 4) 3855
  in
    and (zshr (d * 257) 8) 31

classifyCode :: Int -> Int
classifyCode b =
  let n1 = boardStep b
  in if n1 == b then 0
     else if boardStep n1 == b then 1
     else 2

chunkSim :: Int -> Int -> Census
chunkSim gens chunkIdx = go 64 (shl chunkIdx 6) 0 0 0 0
  where
  go j base pa sa oa mx
    | j <= 0 = { pop: pa, still: sa, osc: oa, mix: mx }
    | otherwise =
        let
          p = j - 1
          bd = boardRun gens (and (imulHash (base + p)) 65535)
          cd = classifyCode bd
          sa' = sa + (if cd == 0 then 1 else 0)
          oa' = oa + (if cd == 1 then 1 else 0)
          mx' = xor (imulHash mx) bd
        in
          go p base (pa + boardPopcount bd) sa' oa' mx'

censusZip :: Census -> Census -> Census
censusZip a b =
  { pop: a.pop + b.pop
  , still: a.still + b.still
  , osc: a.osc + b.osc
  , mix: imulHash a.mix + b.mix
  }

zeroCensus :: Census
zeroCensus = { pop: 0, still: 0, osc: 0, mix: 0 }

mergeCensusTree :: Int -> Int -> Array Census -> Census
mergeCensusTree d idx arr
  | d <= 0 = fromMaybe zeroCensus (Array.index arr idx)
  | otherwise =
      let
        p = d - 1
        a = mergeCensusTree p idx arr
        b = mergeCensusTree p (idx + shl 1 p) arr
      in
        censusZip a b

runGameOfLife :: Int -> Int -> Int
runGameOfLife size gens =
  let
    nChunks = shl 1 size
    chunks = map (\idx -> chunkSim gens idx) (Array.range 0 (nChunks - 1))
    c = mergeCensusTree size 0 chunks
  in
    imulHash (imulHash (imulHash c.pop + c.still) + c.osc) + c.mix

main :: Effect Unit
main = do
  benchCase "gameoflife/small" 500 (\_ -> runGameOfLife 1 2)
  benchCase "gameoflife/big" 1 (\_ -> runGameOfLife 18 32)
