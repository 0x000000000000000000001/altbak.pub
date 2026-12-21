module ShowcaseSha3 where

import Prelude

import Bench (benchNow, formatNumber, opaque)
import Crypto.SHA3 (Bytes, fromUtf8, sha3_256, toHex)
import Data.Array as A
import Data.Foldable (foldl)
import Data.Int.Bits (xor, zshr, (.&.))
import Effect (Effect)
import Effect.Console (error, log)

genStreamBytes :: Int -> Bytes
genStreamBytes n =
  map (\i -> (i * 31 + 17) .&. 0xFF) (A.range 0 (n - 1))

genMsg64 :: Int -> Bytes
genMsg64 m =
  map
    ( \i ->
        let
          shift = (i .&. 3) * 8
        in
          ((m `zshr` shift) + m * 31 + i * 17 + 7) .&. 0xFF
    )
    (A.range 0 63)

genBatchMsgs :: Int -> Array Bytes
genBatchMsgs n = map genMsg64 (A.range 0 (n - 1))

digestWord :: Bytes -> Int
digestWord bs = foldl (\h b -> h * 31 + b) 0 bs

batchChecksum :: Array Bytes -> Int
batchChecksum msgs =
  let
    digests = map sha3_256 msgs
  in
    foldl (\acc d -> xor acc (digestWord d)) 0 digests

checkVector :: String -> Bytes -> String -> Effect Boolean
checkVector label input expected = do
  let actual = toHex (sha3_256 input)
  if actual == expected then
    pure true
  else do
    error ("NIST FAIL " <> label <> ": got " <> actual <> " expected " <> expected)
    pure false

verifyNistVectors :: Effect Boolean
verifyNistVectors = do
  ok1 <- checkVector "empty" (fromUtf8 "") "a7ffc6f8bf1ed76651c14756a061d662f580ff4de43b49fa82d80a4b80f8434a"
  ok2 <- checkVector "abc" (fromUtf8 "abc") "3a985da74fe225b2045c172d6bd390bd855f086e3e9d525b46bfe24511431532"
  ok3 <- checkVector "200xA3" (A.replicate 200 0xA3) "79f38adec5c20307a98ef76e8324afbfd46cfd81b22e3973c65fa1bd9de31787"
  ok4 <- checkVector "cavp" (fromUtf8 "abcdbcdecdefdefgefghfghighijhijkijkljklmklmnlmnomnopnopq") "41c0dba2a9d6240849100376a8235e2c82e1b9998a999e21db32dd97496d3376"
  pure (ok1 && ok2 && ok3 && ok4)

measureHex :: String -> Int -> (Unit -> Effect Bytes) -> Effect Unit
measureHex label iters work = do
  error ("@@ROW " <> label)
  t0 <- benchNow
  out <- runLast iters work
  t1 <- benchNow
  let avgUs = (t1 - t0) / toNum iters
  log (label <> "|" <> toHex out <> "|" <> formatNumber avgUs)

measureInt :: String -> Int -> (Unit -> Effect Int) -> Effect Unit
measureInt label iters work = do
  error ("@@ROW " <> label)
  t0 <- benchNow
  out <- runLastInt iters work
  t1 <- benchNow
  let avgUs = (t1 - t0) / toNum iters
  log (label <> "|" <> show out <> "|" <> formatNumber avgUs)

runLast :: Int -> (Unit -> Effect Bytes) -> Effect Bytes
runLast n act = do
  r <- act unit
  if n <= 1 then pure r else runLast (n - 1) act

runLastInt :: Int -> (Unit -> Effect Int) -> Effect Int
runLastInt n act = do
  r <- act unit
  if n <= 1 then pure r else runLastInt (n - 1) act

toNum :: Int -> Number
toNum n = case n of
  1 -> 1.0
  2 -> 2.0
  4 -> 4.0
  8 -> 8.0
  _ -> 1.0

main :: Effect Unit
main = do
  nistOk <- verifyNistVectors
  log ("nist|" <> (if nistOk then "PASS" else "FAIL") <> "|0")
  if not nistOk then
    pure unit
  else do
    s64 <- opaque (genStreamBytes 65536)
    s1m <- opaque (genStreamBytes 1048576)
    bSmall <- opaque (genBatchMsgs 16)
    bMid <- opaque (genBatchMsgs 512)
    bBig <- opaque (genBatchMsgs 8192)

    measureHex "stream/64k" 1 (\_ -> opaque (sha3_256 s64))
    measureHex "stream/1m" 1 (\_ -> opaque (sha3_256 s1m))
    measureInt "batch/small" 4 (\_ -> opaque (batchChecksum bSmall))
    measureInt "batch/mid" 1 (\_ -> opaque (batchChecksum bMid))
    measureInt "batch/big" 1 (\_ -> opaque (batchChecksum bBig))
