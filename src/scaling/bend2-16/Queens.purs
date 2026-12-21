-- | Bend 2 benchmark 10: `queens` (4-row prefix decode + bitmask N-queens backtracking).
-- | small: depth=12, size=8,  limit=4096  -> 3689922158
-- | big:   depth=17, size=17, limit=11730 -> 2063750025
module Scaling.Bend2.Queens (runQueens, main) where

import Prelude

import Data.Array as Array
import Data.Int.Bits (and, complement, or, shl, xor, zshr)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imulHash)

type QStats = { sols :: Int, nodes :: Int }

zeroStats :: QStats
zeroStats = { sols: 0, nodes: 0 }

solve :: Int -> Int -> Int -> Int -> Int -> Int -> Int -> QStats
solve cand0 cols ld rd full sols0 nodes0 = go cand0 sols0 nodes0
  where
  go cand sols nodes
    | cand == 0 = { sols, nodes }
    | otherwise =
        let
          bit = and cand (0 - cand)
          nc = or cols bit
        in
          if nc == full then
            go (cand - bit) (sols + 1) (nodes + 1)
          else
            let
              nl = shl (or ld bit) 1
              nr = zshr (or rd bit) 1
              nextCand = and full (complement (or nc (or nl nr)))
              w = solve nextCand nc nl nr full sols (nodes + 1)
            in
              go (cand - bit) w.sols w.nodes

pfx :: Int -> Int -> Int -> Int -> Int -> QStats
pfx mask nn full bound j =
  let i = and (imulHash j) mask
  in
    if i >= bound then zeroStats
    else
      let
        nn2 = nn * nn
        b0 = shl 1 (i / (nn2 * nn))
        b1 = shl 1 (mod (i / nn2) nn)
      in
        if and b1 (or b0 (or (shl b0 1) (zshr b0 1))) /= 0 then zeroStats
        else
          let
            b2 = shl 1 (mod (i / nn) nn)
            c2 = or b0 b1
            l2 = shl (or (shl b0 1) b1) 1
            r2 = zshr (or (zshr b0 1) b1) 1
          in
            if and b2 (or c2 (or l2 r2)) /= 0 then zeroStats
            else
              let
                b3 = shl 1 (mod i nn)
                c3 = or c2 b2
                l3 = shl (or l2 b2) 1
                r3 = zshr (or r2 b2) 1
              in
                if and b3 (or c3 (or l3 r3)) /= 0 then zeroStats
                else
                  let
                    c4 = or c3 b3
                    l4 = shl (or l3 b3) 1
                    r4 = zshr (or r3 b3) 1
                  in
                    solve (and full (complement (or c4 (or l4 r4)))) c4 l4 r4 full 0 0

runQueens :: Int -> Int -> Int -> Int
runQueens depth nn lim =
  let
    full = shl 1 nn - 1
    nnnn = nn * nn * nn * nn
    bound = if lim < nnnn then lim else nnnn
    mask = shl 1 depth - 1
    tot = Array.foldl
      (\acc j ->
        let s = pfx mask nn full bound j
        in { sols: acc.sols + s.sols, nodes: acc.nodes + s.nodes })
      zeroStats
      (Array.range 0 mask)
  in
    xor (imulHash tot.sols) tot.nodes

main :: Effect Unit
main = do
  benchCase "queens/small" 50 (\_ -> runQueens 12 8 4096)
  benchCase "queens/big" 1 (\_ -> runQueens 17 17 11730)
