module Test.RowToListCodec2000 (prepare) where

import Prelude

import Bench as Bench
import Bench.RowCodec (eqRecord, hashRecord, stepRecord)
import Data.Maybe (Maybe(..))
import Effect (Effect)

-- Real RowToList + IsSymbol generic record pipeline (no manual @inline):
-- transforms nested records via Record.Builder, checks generic equality,
-- and hashes fields + reflected symbol lengths across 2000 iterations.

type Flags =
  { active :: Boolean
  , priority :: Int
  , bonus :: Maybe Int
  }

type Metrics =
  { score :: Int
  , delta :: Int
  , cap :: Int
  }

type Payload =
  { id :: Int
  , flags :: Flags
  , metrics :: Metrics
  , tag :: Int
  }

initialPayload :: Payload
initialPayload =
  { id: 11
  , flags:
      { active: true
      , priority: 5
      , bonus: Just 19
      }
  , metrics:
      { score: 42
      , delta: 9
      , cap: 500
      }
  , tag: 3
  }

loop :: Int -> Int -> Payload -> Int -> Int
loop i n cur acc
  | i >= n = acc
  | otherwise =
      let
        d = mod (i * 5 + 1) 53
        next = stepRecord d cur
        same = if eqRecord cur next then 1 else 0
        h = hashRecord next
        acc' = mod (acc + h + same) 1000003
      in
        loop (i + 1) n next acc'

prepare :: Effect (Effect Int)
prepare = do
  n0 <- Bench.opaque 2000
  p0 <- Bench.opaque initialPayload
  pure do
    n <- Bench.opaque n0
    p <- Bench.opaque p0
    pure (loop 0 n p 0)
