module Test.PureAckermannCps33 (prepare) where

import Prelude

import Bench as Bench
import Effect (Effect)

ackCps :: forall r. Int -> Int -> (Int -> r) -> r
ackCps 0 n k = k (n + 1)
ackCps m 0 k = ackCps (m - 1) 1 k
ackCps m n k = ackCps m (n - 1) (\v -> ackCps (m - 1) v k)

prepare :: Effect (Effect Int)
prepare = do
  m0 <- Bench.opaque 3
  n0 <- Bench.opaque 3
  pure do
    m <- Bench.opaque m0
    n <- Bench.opaque n0
    pure (ackCps m n identity)
