module Test.EitherTraverse1000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Either (Either(..))
import Data.Foldable (foldl)
import Data.Traversable (traverse)
import Effect (Effect)

validate :: Int -> Int -> Either String Int
validate limit x
  | x > limit = Left "overflow"
  | otherwise = Right (x * 3 + 1)

prepare :: Effect (Effect Int)
prepare = do
  let xs = Array.mapWithIndex (\i _ -> i + 1) (Array.replicate 1000 0)
  xs0 <- Bench.opaque xs
  okLim0 <- Bench.opaque 2000
  failLim0 <- Bench.opaque 950
  pure do
    arr <- Bench.opaque xs0
    okLim <- Bench.opaque okLim0
    failLim <- Bench.opaque failLim0
    let r1 = case traverse (validate okLim) arr of
          Right ys -> foldl (\a b -> mod (a + b) 1000003) 0 ys
          Left _ -> -1
    let r2 = case traverse (validate failLim) arr of
          Right ys -> Array.length ys
          Left _ -> 77
    pure (r1 + r2)
