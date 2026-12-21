-- | Phase 5 comparative showcase aligned 1-to-1 with Bend 2's 32-bit champions
-- | (`gameoflife`, `mandelbrot`, `merkle`) + 1 CPU-favorable `Number` (`f64`) witness.
-- | 100% standard PureScript (`Data.Array`, `Data.Int.Bits`, zero GPU APIs).
module ScalingBend2 (main) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Int (toNumber, trunc)
import Data.Int.Bits (and, or, shl, shr, xor, zshr)
import Data.Maybe (fromMaybe)
import Effect (Effect)
import Effect.Console (error, log)

-- | Unsigned 32-bit multiply by constant `(bHi << 16) | bLo` via 16-bit split.
-- | All intermediate products stay < 2^32 << 2^53, ensuring 100% bit-exact parity
-- | across JS (V8 f64), C (uint32_t), Rust (i32), Go (int32), and Metal WGSL (i32).
imulConst :: Int -> Int -> Int -> Int
imulConst a bLo bHi =
  let
    aLo = and a 65535
    aHi = zshr a 16
  in
    (aLo * bLo) + shl ((aHi * bLo) + (aLo * bHi)) 16

-- | Exact u32 multiply by 2654435761u (0x9E3779B1 = (40503 << 16) | 31153).
imulHash :: Int -> Int
imulHash a = imulConst a 31153 40503

-- | Exact u32 multiply by 2246822519u (0x85EBCA77 = (34283 << 16) | 51831).
imulMix :: Int -> Int
imulMix a = imulConst a 51831 34283

-- | Bit-exact unsigned 32-bit `a > b`.
ugt :: Int -> Int -> Boolean
ugt a b = xor a (shl 1 31) > xor b (shl 1 31)

-- | Format a 32-bit signed `Int` as unsigned decimal matching Bend 2's `%u`.
showU32 :: Int -> String
showU32 x =
  if x >= 0 then show x
  else
    let
      q = zshr x 1 / 5
      r = x - q * 10
      q' = if r < 0 then q - 1 else q
      r' = if r < 0 then r + 10 else r
    in
      show q' <> show r'

-- ============================================================================
-- 1. Bend 2 Champion: `gameoflife` (4x4 toroidal bit-packed Conway soup census)
--    small: (size=1, gens=2)   -> 2601177279
--    mid:   (size=11, gens=32) -> 2236024620
--    big:   (size=18, gens=32) -> 2016151040 (16,777,216 soups)
-- ============================================================================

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

censusFin :: Census -> Int
censusFin c =
  imulHash (imulHash (imulHash c.pop + c.still) + c.osc) + c.mix

gameOfLife :: Int -> Int -> Int
gameOfLife size gens =
  let
    nChunks = shl 1 size
    chunks = map (\c -> chunkSim gens c) (Array.range 0 (nChunks - 1))
  in
    censusFin (mergeCensusTree size 0 chunks)

-- ============================================================================
-- 2. Bend 2 Champion: `mandelbrot` (4096x4096 Q8.8 branchless + histeq LUT)
--    small: (hd=2, its=7)   -> 887240761
--    mid:   (hd=11, its=51) -> 1375298936
--    big:   (hd=18, its=51) -> 3101455856 (16,777,216 pixels)
-- ============================================================================

type Hist8 =
  { h0 :: Int
  , h1 :: Int
  , h2 :: Int
  , h3 :: Int
  , h4 :: Int
  , h5 :: Int
  , h6 :: Int
  , h7 :: Int
  }

zeroHist8 :: Hist8
zeroHist8 = { h0: 0, h1: 0, h2: 0, h3: 0, h4: 0, h5: 0, h6: 0, h7: 0 }

mandelPix :: Int -> Int -> Int
mandelPix tn id =
  let
    cr = zshr (and id 4095 * 768) 12 - 512
    ci = zshr (zshr id 12 * 768) 12 - 384
  in
    go tn cr ci 0 0 0 0
  where
  go n cr ci zr zi esc it
    | n <= 0 = it
    | otherwise =
        let
          r2 = shr (zr * zr) 8
          i2 = shr (zi * zi) 8
          e2 = or esc (if ugt (r2 + i2) 1024 then 1 else 0)
          nzr = r2 - i2 + cr
          nzi = shr (shl (zr * zi) 1) 8 + ci
          sr = if e2 == 0 then nzr else zr
          si = if e2 == 0 then nzi else zi
          it' = it + (if e2 == 0 then 1 else 0)
        in
          go (n - 1) cr ci sr si e2 it'

mandelBkt :: Int -> Int -> Int
mandelBkt tn it =
  let bq = (it * 8) / tn
  in if ugt bq 7 then 7 else bq

mandelHistChunk :: Int -> Int -> Hist8
mandelHistChunk tn chunkIdx = go 64 (shl chunkIdx 6) 0 0 0 0 0 0 0 0
  where
  go j base h0 h1 h2 h3 h4 h5 h6 h7
    | j <= 0 = { h0, h1, h2, h3, h4, h5, h6, h7 }
    | otherwise =
        let
          p = j - 1
          bk = mandelBkt tn (mandelPix tn (base + p))
        in
          go p base
            (h0 + if bk == 0 then 1 else 0)
            (h1 + if bk == 1 then 1 else 0)
            (h2 + if bk == 2 then 1 else 0)
            (h3 + if bk == 3 then 1 else 0)
            (h4 + if bk == 4 then 1 else 0)
            (h5 + if bk == 5 then 1 else 0)
            (h6 + if bk == 6 then 1 else 0)
            (h7 + if bk == 7 then 1 else 0)

mandelRecolorChunk :: Int -> Int -> Int -> Int -> Int -> Int -> Int -> Int -> Int -> Int -> Int
mandelRecolorChunk tn k0 k1 k2 k3 k4 k5 k6 k7 chunkIdx = go 0 (shl chunkIdx 6) 0
  where
  go p base acc
    | p >= 64 = acc
    | otherwise =
        let
          idx = base + p
          it = mandelPix tn idx
          bk = mandelBkt tn it
          col =
            (if bk == 0 then k0 else 0)
              + (if bk == 1 then k1 else 0)
              + (if bk == 2 then k2 else 0)
              + (if bk == 3 then k3 else 0)
              + (if bk == 4 then k4 else 0)
              + (if bk == 5 then k5 else 0)
              + (if bk == 6 then k6 else 0)
              + (if bk == 7 then k7 else 0)
          w = imulHash idx + 1
          contrib = imulConst col (and w 65535) (zshr w 16) + it
        in
          go (p + 1) base (acc + contrib)

scale255 :: Int -> Int -> Int
scale255 c total = trunc (toNumber c * 255.0 / toNumber total)

mandelbrot :: Int -> Int -> Int
mandelbrot hd tn =
  let
    nChunks = shl 1 hd
    h = Array.foldl
      (\acc c ->
        let x = mandelHistChunk tn c
        in
          { h0: acc.h0 + x.h0
          , h1: acc.h1 + x.h1
          , h2: acc.h2 + x.h2
          , h3: acc.h3 + x.h3
          , h4: acc.h4 + x.h4
          , h5: acc.h5 + x.h5
          , h6: acc.h6 + x.h6
          , h7: acc.h7 + x.h7
          })
      zeroHist8
      (Array.range 0 (nChunks - 1))
    c0 = h.h0
    c1 = c0 + h.h1
    c2 = c1 + h.h2
    c3 = c2 + h.h3
    c4 = c3 + h.h4
    c5 = c4 + h.h5
    c6 = c5 + h.h6
    c7 = c6 + h.h7
    k0 = scale255 c0 c7
    k1 = scale255 c1 c7
    k2 = scale255 c2 c7
    k3 = scale255 c3 c7
    k4 = scale255 c4 c7
    k5 = scale255 c5 c7
    k6 = scale255 c6 c7
    k7 = scale255 c7 c7
    m1 = imulHash k0 + k1
    m2 = imulHash m1 + k2
    m3 = imulHash m2 + k3
    m4 = imulHash m3 + k4
    m5 = imulHash m4 + k5
    m6 = imulHash m5 + k6
    m7 = imulHash m6 + k7
    r = Array.foldl (+) 0
      (map (\c -> mandelRecolorChunk tn k0 k1 k2 k3 k4 k5 k6 k7 c) (Array.range 0 (nChunks - 1)))
  in
    imulHash m7 + r

-- ============================================================================
-- 3. Bend 2 Champion: `merkle` (Speck32/64 encrypted stream + Merkle audit + proof)
--    small: (d=4, probe=13)    -> 524568222
--    mid:   (d=12, probe=1337) -> 22253269
--    big:   (d=22, probe=1337) -> 3104235417 (4,194,304 leaves + prover)
-- ============================================================================

roundKey :: Int -> Int
roundKey idx = case idx of
  0 -> 256
  1 -> 5394
  2 -> 24957
  3 -> 5208
  4 -> 26905
  5 -> 30690
  6 -> 3209
  7 -> 52443
  8 -> 61418
  9 -> 20019
  10 -> 30452
  11 -> 22902
  12 -> 61067
  13 -> 56068
  14 -> 17943
  15 -> 62334
  16 -> 34740
  17 -> 36554
  18 -> 60827
  19 -> 14930
  20 -> 33321
  _ -> 60772

speckRun :: Int -> Int -> Int
speckRun x0 y0 = go 22 0 x0 y0
  where
  go rounds idx x y
    | rounds <= 0 = or x (shl y 16)
    | otherwise =
        let
          rx = and (or (zshr x 7) (shl x 9)) 65535
          nx = and (xor (and (rx + y) 65535) (roundKey idx)) 65535
          ry = and (or (shl y 2) (zshr y 14)) 65535
          ny = and (xor ry nx) 65535
        in
          go (rounds - 1) (idx + 1) nx ny

leafHash :: Int -> Int
leafHash b = go 30 (b * 30) (b + 1)
  where
  go cnt blk acc
    | cnt <= 0 = acc
    | otherwise =
        let
          ct = speckRun (and blk 65535) (and (zshr blk 16) 65535)
        in
          go (cnt - 1) (blk + 1) (imulHash acc + ct)

hashJoin :: Int -> Int -> Int
hashJoin l r =
  let
    h = xor (imulHash l) r
    h2 = xor (imulMix (h + (-2048144777))) (zshr h 13)
  in
    xor h2 (zshr h2 16)

buildNextLevel :: Array Int -> Array Int
buildNextLevel prev =
  let half = zshr (Array.length prev) 1
  in map (\i -> hashJoin (fromMaybe 0 (Array.index prev (shl i 1))) (fromMaybe 0 (Array.index prev (shl i 1 + 1)))) (Array.range 0 (half - 1))

reduceMerkleLevels :: Array Int -> Int
reduceMerkleLevels cur
  | Array.length cur <= 1 = fromMaybe 0 (Array.index cur 0)
  | otherwise = reduceMerkleLevels (buildNextLevel cur)

-- | Build all `d` levels of the Merkle tree (materializing every internal hash)
-- | and audit every stored internal hash `m + (m ^ stored)` bottom-up across all levels.
buildAndAudit :: Int -> Array Int -> Int
buildAndAudit d leaves =
  let
    levels = buildLevels d leaves []
    audited = Array.foldl auditOneLevel leaves levels
  in
    fromMaybe 0 (Array.index audited 0)
  where
  buildLevels rem cur acc
    | rem <= 0 = acc
    | otherwise =
        let next = buildNextLevel cur
        in buildLevels (rem - 1) next (Array.snoc acc next)

  auditOneLevel prev storedRow =
    Array.mapWithIndex
      (\i stored ->
        let
          l = fromMaybe 0 (Array.index prev (shl i 1))
          r = fromMaybe 0 (Array.index prev (shl i 1 + 1))
          m = hashJoin l r
        in
          m + xor m stored
      )
      storedRow

-- | Scalar prover subtree hash (auto-routes large subtrees to Metal GPU,
-- | medium subtrees to 14-core CPU, tiny subtrees to 1-core CPU).
hashTree :: Int -> Int -> Int
hashTree d start
  | d <= 0 = leafHash start
  | d <= 4 =
      let
        p = d - 1
        l = hashTree p start
        r = hashTree p (start + shl 1 p)
      in
        hashJoin l r
  | otherwise =
      let
        n = shl 1 d
        sub = map (\off -> leafHash (start + off)) (Array.range 0 (n - 1))
      in
        reduceMerkleLevels sub

data Path
  = Pn
  | Pc Int Int Path

pathGen :: Int -> Int -> Int -> Path
pathGen d k b
  | d <= 0 = Pn
  | otherwise =
      let
        p = d - 1
        bit = and (zshr k p) 1
        half = shl 1 p
        sib = hashTree p (if bit == 0 then b + half else b)
        rest = pathGen p k (if bit == 0 then b else b + half)
      in
        Pc bit sib rest

pathVerify :: Path -> Int -> Int
pathVerify Pn lh = lh
pathVerify (Pc side sib rest) lh =
  let hh = pathVerify rest lh
  in if side == 0 then hashJoin hh sib else hashJoin sib hh

merkle :: Int -> Int -> Int
merkle d probe =
  let
    nLeaves = shl 1 d
    leaves = map leafHash (Array.range 0 (nLeaves - 1))
    root = buildAndAudit d leaves
    prf = pathGen d probe 0
    verified = pathVerify prf (leafHash probe)
  in
    hashJoin root verified

-- ============================================================================
-- 4. CPU-favorable witness: exact IEEE-754 `Number` (`f64`) wave
--    Stays 100% on CPU (1c small -> 14c mid/big), zero GPU degradation,
--    zero silent `f64 -> f32` downgrade.
-- ============================================================================

f64WaveStep :: Number -> Number
f64WaveStep x0 = go 32 x0
  where
  go n x
    | n <= 0 = x
    | otherwise = go (n - 1) (x * 0.5 + (x0 + 0.5) / (x + 1.25))

f64Wave :: Array Number -> Int
f64Wave xs =
  let
    s = Array.foldl (+) 0.0 (map f64WaveStep xs)
    avg = s / toNumber (Array.length xs)
  in
    trunc (avg * 100000000.0)

-- ============================================================================
-- Benchmark harness (matches altbak.pub `Bench.purs` protocol)
-- ============================================================================

benchCase :: String -> Int -> (Unit -> Int) -> (Int -> String) -> Effect Unit
benchCase label iters fn fmt = do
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
  log $ label <> "|" <> fmt first <> "|" <> show us

main :: Effect Unit
main = do
  let mkWave n = map (\i -> toNumber (mod i 997) / 997.0) (Array.range 0 (n - 1))
  let f100 = mkWave 100
  let f10k = mkWave 10000
  let f500k = mkWave 500000

  benchCase "gameoflife/small" 500 (\_ -> gameOfLife 1 2) showU32
  benchCase "gameoflife/mid" 5 (\_ -> gameOfLife 11 32) showU32
  benchCase "gameoflife/big" 1 (\_ -> gameOfLife 18 32) showU32

  benchCase "mandelbrot/small" 500 (\_ -> mandelbrot 2 7) showU32
  benchCase "mandelbrot/mid" 5 (\_ -> mandelbrot 11 51) showU32
  benchCase "mandelbrot/big" 1 (\_ -> mandelbrot 18 51) showU32

  benchCase "merkle/small" 500 (\_ -> merkle 4 13) showU32
  benchCase "merkle/mid" 10 (\_ -> merkle 12 1337) showU32
  benchCase "merkle/big" 1 (\_ -> merkle 22 1337) showU32

  benchCase "f64-wave/small" 500 (\_ -> f64Wave f100) show
  benchCase "f64-wave/mid" 30 (\_ -> f64Wave f10k) show
  benchCase "f64-wave/big" 3 (\_ -> f64Wave f500k) show
