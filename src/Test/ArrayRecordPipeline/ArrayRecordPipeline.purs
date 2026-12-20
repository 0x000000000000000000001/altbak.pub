module Test.ArrayRecordPipeline (prepare) where

import Prelude

import Bench as Bench
import Data.Array as A
import Data.Array ((!!))
import Data.Foldable (foldl)
import Data.Int (floor)
import Data.Int.Bits (xor, (.&.))
import Data.Maybe (fromMaybe)
import Effect (Effect)

-- Mixed-payload immutable Array Record pipeline:
-- Combines a 16-byte inline record (Cell: Boolean + exact dyadic Number + Int)
-- and a 32-byte record (Particle: 4 exact dyadic Numbers) across repeated
-- creation, neighbor indexing, monadic bind / mapWithIndex stencils, and
-- immutable updateAt over 400 rounds. Converts to a signed 32-bit Int only in
-- the final oracle fold.

type Cell = { active :: Boolean, energy :: Number, tag :: Int }
type Particle = { w :: Number, x :: Number, y :: Number, z :: Number }

zeroCell :: Cell
zeroCell = { active: false, energy: 0.0, tag: 0 }

zeroParticle :: Particle
zeroParticle = { w: 0.0, x: 0.0, y: 0.0, z: 0.0 }

-- Exact dyadic weights (multiples of 0.125 = 2^-3, zero IEEE-754 rounding).
stepWeights :: Array Number
stepWeights = [ 0.125, 0.25, 0.375, 0.5, 0.625, 0.75, 0.875, 1.0 ]

tagOffsets :: Array Int
tagOffsets = [ 3, 7, 11, 13, 17, 19, 23, 29 ]

-- Wrap any exact multiple of 0.125 into [-16.0, 16.0) without rounding.
wrap16 :: Number -> Number
wrap16 v
  | v >= 16.0 = wrap16 (v - 32.0)
  | v < -16.0 = wrap16 (v + 32.0)
  | otherwise = v

initCells :: Int -> Array Cell
initCells seed =
  A.range 0 23 <#> \i ->
    let
      k = (i * 5 + seed) .&. 7
      w = fromMaybe 0.125 (stepWeights !! k)
    in
      { active: ((i + seed) .&. 1) == 0
      , energy: wrap16 (w + if ((i + seed) .&. 2) == 0 then 1.0 else -0.5)
      , tag: (i * 13 + seed * 7) .&. 255
      }

initParticles :: Int -> Array Particle
initParticles seed =
  A.range 0 23 <#> \i ->
    let
      w0 = fromMaybe 0.125 (stepWeights !! ((i + seed) .&. 7))
      w1 = fromMaybe 0.25 (stepWeights !! ((i * 3 + seed) .&. 7))
    in
      { w: wrap16 (w0 + 0.5)
      , x: wrap16 (w1 - 0.75)
      , y: wrap16 (w0 - w1)
      , z: wrap16 (w0 + w1 - 0.25)
      }

stepCells :: Int -> Array Cell -> Array Cell
stepCells round cells =
  do
    i <- A.range 0 23
    let
      c = fromMaybe zeroCell (cells !! i)
      prev = fromMaybe zeroCell (cells !! ((i + 23) `mod` 24))
      next = fromMaybe zeroCell (cells !! ((i + 1) `mod` 24))
      w = fromMaybe 0.125 (stepWeights !! ((i + round) .&. 7))
      off = fromMaybe 3 (tagOffsets !! ((i * 3 + round) .&. 7))
      delta = if c.active then w + prev.energy - next.energy else next.energy - prev.energy - w
      e' = wrap16 (c.energy + delta)
      t' = (xor c.tag (prev.tag + next.tag + off)) .&. 1023
      act' = (t' .&. 1) == 0 || (c.active /= next.active)
    pure { active: act', energy: e', tag: t' }

stepParticles :: Int -> Array Cell -> Array Particle -> Array Particle
stepParticles round cells parts =
  A.mapWithIndex
    ( \i p ->
        let
          c = fromMaybe zeroCell (cells !! i)
          nbr = fromMaybe zeroParticle (parts !! ((i + 5) `mod` 24))
          bias = if c.active then 0.25 else -0.125
          s = fromMaybe 0.125 (stepWeights !! ((c.tag + round) .&. 7))
        in
          { w: wrap16 (p.w + c.energy - nbr.z + bias)
          , x: wrap16 (p.x + nbr.w - p.y + s)
          , y: wrap16 (p.y + nbr.x - p.z - bias)
          , z: wrap16 (p.z + nbr.y - p.w + c.energy)
          }
    )
    parts

runRound :: Int -> Array Cell -> Array Particle -> { cells :: Array Cell, parts :: Array Particle }
runRound r cells parts =
  let
    c1 = stepCells r cells
    pivot = (r * 7) `mod` 24
    pc = fromMaybe zeroCell (c1 !! pivot)
    c2 = fromMaybe c1
      ( A.updateAt pivot
          { active: not pc.active
          , energy: wrap16 (pc.energy + 0.375)
          , tag: xor pc.tag (r * 17)
          }
          c1
      )
    p1 = stepParticles r c2 parts
    pp = fromMaybe zeroParticle (p1 !! pivot)
    p2 = fromMaybe p1
      ( A.updateAt pivot
          { w: wrap16 (pp.w + 0.5)
          , x: wrap16 (pp.x - 0.25)
          , y: wrap16 (pp.y + 0.125)
          , z: wrap16 (pp.z - 0.375)
          }
          p1
      )
  in
    { cells: c2, parts: p2 }

checksum :: Array Cell -> Array Particle -> Int
checksum cells parts =
  let
    cHash = foldl
      ( \acc c ->
          let
            e8 = floor (c.energy * 8.0)
            b = if c.active then 1 else 0
          in
            xor (acc * 31 + c.tag * 17 + e8 * 7 + b) (c.tag * 131 + e8)
      )
      0
      cells
    pHash = foldl
      ( \acc p ->
          let
            q = floor (p.w * 8.0) * 3 + floor (p.x * 8.0) * 5 + floor (p.y * 8.0) * 7 + floor (p.z * 8.0) * 11
          in
            xor (acc * 37 + q) (q * 19 + 1)
      )
      cHash
      parts
  in
    pHash

runPipeline :: Int -> Int -> Int
runPipeline rounds seed = go 0 (initCells seed) (initParticles seed)
  where
  go r cells parts
    | r >= rounds = checksum cells parts
    | otherwise =
        let
          st = runRound r cells parts
        in
          go (r + 1) st.cells st.parts

prepare :: Effect (Effect Int)
prepare = do
  rounds0 <- Bench.opaque 400
  seed0 <- Bench.opaque 7
  pure do
    rounds <- Bench.opaque rounds0
    seed <- Bench.opaque seed0
    pure (runPipeline rounds seed)

