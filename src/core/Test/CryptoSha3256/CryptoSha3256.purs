module Test.CryptoSha3256 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as A
import Data.Array ((!!))
import Data.Int.Bits (complement, shl, xor, zshr, (.&.), (.|.))
import Data.Maybe (fromMaybe)
import Effect (Effect)

-- Pure zero-FFI NIST FIPS 202 SHA3-256 over an 8 KiB (8192-byte) input.
-- Uses a fixed 25-lane immutable record state (State25, two 32-bit halves per
-- 64-bit lane, zero ST / zero FFI). Oracle is the first 32-bit little-endian
-- signed word of the 32-byte digest.

type Bytes = Array Int
type Lane = { hi :: Int, lo :: Int }

type State25 =
  { l00 :: Lane, l10 :: Lane, l20 :: Lane, l30 :: Lane, l40 :: Lane
  , l01 :: Lane, l11 :: Lane, l21 :: Lane, l31 :: Lane, l41 :: Lane
  , l02 :: Lane, l12 :: Lane, l22 :: Lane, l32 :: Lane, l42 :: Lane
  , l03 :: Lane, l13 :: Lane, l23 :: Lane, l33 :: Lane, l43 :: Lane
  , l04 :: Lane, l14 :: Lane, l24 :: Lane, l34 :: Lane, l44 :: Lane
  }

zeroLane :: Lane
zeroLane = { hi: 0, lo: 0 }

zeroState :: State25
zeroState =
  { l00: zeroLane, l10: zeroLane, l20: zeroLane, l30: zeroLane, l40: zeroLane
  , l01: zeroLane, l11: zeroLane, l21: zeroLane, l31: zeroLane, l41: zeroLane
  , l02: zeroLane, l12: zeroLane, l22: zeroLane, l32: zeroLane, l42: zeroLane
  , l03: zeroLane, l13: zeroLane, l23: zeroLane, l33: zeroLane, l43: zeroLane
  , l04: zeroLane, l14: zeroLane, l24: zeroLane, l34: zeroLane, l44: zeroLane
  }

xorL :: Lane -> Lane -> Lane
xorL a b = { hi: xor a.hi b.hi, lo: xor a.lo b.lo }

xor5 :: Lane -> Lane -> Lane -> Lane -> Lane -> Lane
xor5 a b c d e =
  { hi: xor (xor (xor (xor a.hi b.hi) c.hi) d.hi) e.hi
  , lo: xor (xor (xor (xor a.lo b.lo) c.lo) d.lo) e.lo
  }

chiL :: Lane -> Lane -> Lane -> Lane
chiL a b c =
  { hi: xor a.hi (complement b.hi .&. c.hi)
  , lo: xor a.lo (complement b.lo .&. c.lo)
  }

rotLo :: Lane -> Int -> Lane
rotLo a n =
  let inv = 32 - n
  in { hi: (a.hi `shl` n) .|. (a.lo `zshr` inv)
     , lo: (a.lo `shl` n) .|. (a.hi `zshr` inv)
     }

rotHi :: Lane -> Int -> Lane
rotHi a m =
  let inv = 32 - m
  in { hi: (a.lo `shl` m) .|. (a.hi `zshr` inv)
     , lo: (a.hi `shl` m) .|. (a.lo `zshr` inv)
     }

b31 :: Int
b31 = 1 `shl` 31

rcLo :: Int -> Int
rcLo r = case r of
  0 -> 0x00000001
  1 -> 0x00008082
  2 -> 0x0000808A
  3 -> b31 .|. 0x8000
  4 -> 0x0000808B
  5 -> b31 .|. 0x0001
  6 -> b31 .|. 0x8081
  7 -> 0x00008009
  8 -> 0x0000008A
  9 -> 0x00000088
  10 -> b31 .|. 0x8009
  11 -> b31 .|. 0x000A
  12 -> b31 .|. 0x808B
  13 -> 0x0000008B
  14 -> 0x00008089
  15 -> 0x00008003
  16 -> 0x00008002
  17 -> 0x00000080
  18 -> 0x0000800A
  19 -> b31 .|. 0x000A
  20 -> b31 .|. 0x8081
  21 -> 0x00008080
  22 -> b31 .|. 0x0001
  _ -> b31 .|. 0x8008

rcHi :: Int -> Int
rcHi r = case r of
  2 -> b31
  3 -> b31
  6 -> b31
  7 -> b31
  13 -> b31
  14 -> b31
  15 -> b31
  16 -> b31
  17 -> b31
  19 -> b31
  20 -> b31
  21 -> b31
  23 -> b31
  _ -> 0

keccakRound :: Int -> State25 -> State25
keccakRound r s =
  let
    c0 = xor5 s.l00 s.l01 s.l02 s.l03 s.l04
    c1 = xor5 s.l10 s.l11 s.l12 s.l13 s.l14
    c2 = xor5 s.l20 s.l21 s.l22 s.l23 s.l24
    c3 = xor5 s.l30 s.l31 s.l32 s.l33 s.l34
    c4 = xor5 s.l40 s.l41 s.l42 s.l43 s.l44

    d0 = xorL c4 (rotLo c1 1)
    d1 = xorL c0 (rotLo c2 1)
    d2 = xorL c1 (rotLo c3 1)
    d3 = xorL c2 (rotLo c4 1)
    d4 = xorL c3 (rotLo c0 1)

    t00 = xorL s.l00 d0
    t10 = xorL s.l10 d1
    t20 = xorL s.l20 d2
    t30 = xorL s.l30 d3
    t40 = xorL s.l40 d4

    t01 = xorL s.l01 d0
    t11 = xorL s.l11 d1
    t21 = xorL s.l21 d2
    t31 = xorL s.l31 d3
    t41 = xorL s.l41 d4

    t02 = xorL s.l02 d0
    t12 = xorL s.l12 d1
    t22 = xorL s.l22 d2
    t32 = xorL s.l32 d3
    t42 = xorL s.l42 d4

    t03 = xorL s.l03 d0
    t13 = xorL s.l13 d1
    t23 = xorL s.l23 d2
    t33 = xorL s.l33 d3
    t43 = xorL s.l43 d4

    t04 = xorL s.l04 d0
    t14 = xorL s.l14 d1
    t24 = xorL s.l24 d2
    t34 = xorL s.l34 d3
    t44 = xorL s.l44 d4

    b00 = t00
    b10 = rotHi t11 12
    b20 = rotHi t22 11
    b30 = rotLo t33 21
    b40 = rotLo t44 14

    b01 = rotLo t30 28
    b11 = rotLo t41 20
    b21 = rotLo t02 3
    b31v = rotHi t13 13
    b41 = rotHi t24 29

    b02 = rotLo t10 1
    b12 = rotLo t21 6
    b22 = rotLo t32 25
    b32 = rotLo t43 8
    b42 = rotLo t04 18

    b03 = rotLo t40 27
    b13 = rotHi t01 4
    b23 = rotLo t12 10
    b33 = rotLo t23 15
    b43 = rotHi t34 24

    b04 = rotHi t20 30
    b14 = rotHi t31 23
    b24 = rotHi t42 7
    b34 = rotHi t03 9
    b44 = rotLo t14 2

    a00 = chiL b00 b10 b20
    i00 = { hi: xor a00.hi (rcHi r), lo: xor a00.lo (rcLo r) }
  in
    { l00: i00,             l10: chiL b10 b20 b30, l20: chiL b20 b30 b40, l30: chiL b30 b40 b00, l40: chiL b40 b00 b10
    , l01: chiL b01 b11 b21, l11: chiL b11 b21 b31v, l21: chiL b21 b31v b41, l31: chiL b31v b41 b01, l41: chiL b41 b01 b11
    , l02: chiL b02 b12 b22, l12: chiL b12 b22 b32, l22: chiL b22 b32 b42, l32: chiL b32 b42 b02, l42: chiL b42 b02 b12
    , l03: chiL b03 b13 b23, l13: chiL b13 b23 b33, l23: chiL b23 b33 b43, l33: chiL b33 b43 b03, l43: chiL b43 b03 b13
    , l04: chiL b04 b14 b24, l14: chiL b14 b24 b34, l24: chiL b24 b34 b44, l34: chiL b34 b44 b04, l44: chiL b44 b04 b14
    }

keccakF1600 :: State25 -> State25
keccakF1600 = go 0
  where
  go r s
    | r >= 24 = s
    | otherwise = go (r + 1) (keccakRound r s)

laneFromBytes :: Bytes -> Int -> Lane
laneFromBytes bs off =
  let
    b i = fromMaybe 0 (bs !! (off + i))
  in
    { lo: b 0 .|. (b 1 `shl` 8) .|. (b 2 `shl` 16) .|. (b 3 `shl` 24)
    , hi: b 4 .|. (b 5 `shl` 8) .|. (b 6 `shl` 16) .|. (b 7 `shl` 24)
    }

paddedByteAt :: Bytes -> Int -> Int -> Int -> Int
paddedByteAt bs msgLen blockOff j =
  let
    pos = blockOff + j
    raw =
      if pos < msgLen then fromMaybe 0 (bs !! pos)
      else if pos == msgLen then 0x06
      else 0
  in
    if j == 135 then raw .|. 0x80 else raw

paddedLane :: Bytes -> Int -> Int -> Int -> Lane
paddedLane bs msgLen blockOff laneIdx =
  let
    j0 = laneIdx * 8
    b k = paddedByteAt bs msgLen blockOff (j0 + k)
  in
    { lo: b 0 .|. (b 1 `shl` 8) .|. (b 2 `shl` 16) .|. (b 3 `shl` 24)
    , hi: b 4 .|. (b 5 `shl` 8) .|. (b 6 `shl` 16) .|. (b 7 `shl` 24)
    }

absorbFull136 :: Bytes -> Int -> State25 -> State25
absorbFull136 bs off s =
  let
    mix idx cur = xorL cur (laneFromBytes bs (off + idx * 8))
  in
    { l00: mix 0 s.l00,  l10: mix 1 s.l10,  l20: mix 2 s.l20,  l30: mix 3 s.l30,  l40: mix 4 s.l40
    , l01: mix 5 s.l01,  l11: mix 6 s.l11,  l21: mix 7 s.l21,  l31: mix 8 s.l31,  l41: mix 9 s.l41
    , l02: mix 10 s.l02, l12: mix 11 s.l12, l22: mix 12 s.l22, l32: mix 13 s.l32, l42: mix 14 s.l42
    , l03: mix 15 s.l03, l13: mix 16 s.l13, l23: s.l23,        l33: s.l33,        l43: s.l43
    , l04: s.l04,        l14: s.l14,        l24: s.l24,        l34: s.l34,        l44: s.l44
    }

absorbFinal136 :: Bytes -> Int -> Int -> State25 -> State25
absorbFinal136 bs msgLen off s =
  let
    mix idx cur = xorL cur (paddedLane bs msgLen off idx)
  in
    { l00: mix 0 s.l00,  l10: mix 1 s.l10,  l20: mix 2 s.l20,  l30: mix 3 s.l30,  l40: mix 4 s.l40
    , l01: mix 5 s.l01,  l11: mix 6 s.l11,  l21: mix 7 s.l21,  l31: mix 8 s.l31,  l41: mix 9 s.l41
    , l02: mix 10 s.l02, l12: mix 11 s.l12, l22: mix 12 s.l22, l32: mix 13 s.l32, l42: mix 14 s.l42
    , l03: mix 15 s.l03, l13: mix 16 s.l13, l23: s.l23,        l33: s.l33,        l43: s.l43
    , l04: s.l04,        l14: s.l14,        l24: s.l24,        l34: s.l34,        l44: s.l44
    }

byteFromDigestLanes :: State25 -> Int -> Int
byteFromDigestLanes s byteIdx =
  let
    lane = case byteIdx `zshr` 3 of
      0 -> s.l00
      1 -> s.l10
      2 -> s.l20
      _ -> s.l30
    inLane = byteIdx .&. 7
  in
    if inLane < 4 then (lane.lo `zshr` (inLane * 8)) .&. 0xFF
    else (lane.hi `zshr` ((inLane - 4) * 8)) .&. 0xFF

sha3_256 :: Bytes -> Bytes
sha3_256 bs =
  let
    msgLen = A.length bs
    absorbAll off st
      | off + 136 <= msgLen =
          absorbAll (off + 136) (keccakF1600 (absorbFull136 bs off st))
      | otherwise =
          keccakF1600 (absorbFinal136 bs msgLen off st)
    fin = absorbAll 0 zeroState
  in
    map (\j -> byteFromDigestLanes fin j) (A.range 0 31)

digestWord0 :: Bytes -> Int
digestWord0 bs =
  let b i = fromMaybe 0 (bs !! i)
  in b 0 .|. (b 1 `shl` 8) .|. (b 2 `shl` 16) .|. (b 3 `shl` 24)

genInput8KiB :: Bytes
genInput8KiB = map (\i -> (i * 31 + 17) .&. 0xFF) (A.range 0 8191)

prepare :: Effect (Effect Int)
prepare = do
  msg0 <- Bench.opaque genInput8KiB
  pure do
    msg <- Bench.opaque msg0
    pure (digestWord0 (sha3_256 msg))

