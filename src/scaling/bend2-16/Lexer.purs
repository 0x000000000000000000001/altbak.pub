-- | Bend 2 benchmark 06: `lexer` (2^DEPTH template-generated source lines tokenized via FNV-1a).
-- | small: depth=5  -> 575312375
-- | big:   depth=23 -> 2401049475 (8,388,608 lines)
module Scaling.Bend2.Lexer (runLexer, main) where

import Prelude

import Control.Monad.ST as ST
import Control.Monad.ST.Ref as STRef
import Data.Array as Array
import Data.Array.ST as STArray
import Data.Int.Bits (and, shl, xor)
import Data.Maybe (fromMaybe)
import Effect (Effect)
import Scaling.Bend2.Common (benchCase, imulFnv, imulHash, umodSmall, wordPrng)

-- | ASCII bytes of "i = ( n o i ) o ( n o i ) o ( n o i ) ;" (length 39).
tpl :: Array Int
tpl =
  [ 105, 32, 61, 32, 40, 32, 110, 32, 111, 32, 105, 32, 41, 32
  , 111, 32, 40, 32, 110, 32, 111, 32, 105, 32, 41, 32
  , 111, 32, 40, 32, 110, 32, 111, 32, 105, 32, 41, 32, 59
  ]

opByte :: Int -> Int
opByte k = case k of
  0 -> 43 -- '+'
  1 -> 45 -- '-'
  2 -> 42 -- '*'
  _ -> 47 -- '/'

mixTok :: Int -> Int -> Int -> Int
mixTok acc kind x = xor (imulHash acc) (kind * 40503 + x)

isLetter :: Int -> Boolean
isLetter c = c >= 97 && c <= 122

isDigit :: Int -> Boolean
isDigit c = c >= 48 && c <= 57

-- | Generate one line into an STArray buffer and tokenize it with the exact
-- | 3-mode state machine (0 = gap, 1 = ident FNV-1a, 2 = decimal number).
lineRun :: Int -> Int
lineRun idx = ST.run do
  let s = wordPrng (imulHash (idx + 1))
  buf <- STArray.new
  ST.for 0 39 \k -> do
    let ch = fromMaybe 32 (Array.index tpl k)
    let t0 = wordPrng (xor s (imulHash k))
    if ch == 105 then do -- 'i'
      tRef <- STRef.new t0
      ST.for 0 (1 + and t0 7) \_ -> do
        t <- STRef.read tRef
        let t' = wordPrng t
        void (STRef.write t' tRef)
        void (STArray.push (97 + umodSmall t' 26) buf)
    else if ch == 110 then do -- 'n'
      tRef <- STRef.new t0
      ST.for 0 (1 + umodSmall t0 6) \_ -> do
        t <- STRef.read tRef
        let t' = wordPrng t
        void (STRef.write t' tRef)
        void (STArray.push (48 + umodSmall t' 10) buf)
    else if ch == 111 then -- 'o'
      void (STArray.push (opByte (and t0 3)) buf)
    else
      void (STArray.push ch buf)
  n <- STArray.length buf
  modeRef <- STRef.new 0
  valRef <- STRef.new 0
  accRef <- STRef.new 0
  let
    startChar c acc =
      if isLetter c then do
        void (STRef.write 1 modeRef)
        void (STRef.write (imulFnv (xor (-2128831035) c)) valRef)
        void (STRef.write acc accRef)
      else if isDigit c then do
        void (STRef.write 2 modeRef)
        void (STRef.write (c - 48) valRef)
        void (STRef.write acc accRef)
      else if c == 32 then do
        void (STRef.write 0 modeRef)
        void (STRef.write acc accRef)
      else do
        void (STRef.write 0 modeRef)
        void (STRef.write (mixTok acc 3 c) accRef)
  ST.for 0 n \i -> do
    c <- fromMaybe 32 <$> STArray.peek i buf
    m <- STRef.read modeRef
    acc <- STRef.read accRef
    if m == 0 then
      startChar c acc
    else if m == 1 then do
      h <- STRef.read valRef
      if isLetter c then
        void (STRef.write (imulFnv (xor h c)) valRef)
      else
        startChar c (mixTok acc 1 h)
    else do
      v <- STRef.read valRef
      if isDigit c then
        void (STRef.write (v * 10 + (c - 48)) valRef)
      else
        startChar c (mixTok acc 2 v)
  m <- STRef.read modeRef
  acc <- STRef.read accRef
  v <- STRef.read valRef
  pure (if m == 1 then mixTok acc 1 v else if m == 2 then mixTok acc 2 v else acc)

lineChunk16 :: Int -> Int
lineChunk16 chunkIdx = go 0 (shl chunkIdx 4) 0
  where
  go j base acc
    | j >= 16 = acc
    | otherwise = go (j + 1) base (acc + lineRun (base + j))

runLexer :: Int -> Int
runLexer depth
  | depth <= 4 = Array.foldl (+) 0 (map lineRun (Array.range 0 (shl 1 depth - 1)))
  | otherwise = Array.foldl (+) 0 (map lineChunk16 (Array.range 0 (shl 1 (depth - 4) - 1)))

main :: Effect Unit
main = do
  benchCase "lexer/small" 500 (\_ -> runLexer 5)
  benchCase "lexer/big" 1 (\_ -> runLexer 23)
