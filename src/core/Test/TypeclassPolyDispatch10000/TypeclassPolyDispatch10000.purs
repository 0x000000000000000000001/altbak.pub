module Test.TypeclassPolyDispatch10000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int (floor)
import Effect (Effect)

newtype WrapInt = WrapInt Int
derive newtype instance eqWrapInt :: Eq WrapInt
derive newtype instance ordWrapInt :: Ord WrapInt
derive newtype instance semiringWrapInt :: Semiring WrapInt

newtype PairSum = PairSum { x :: Int, y :: Int }

instance eqPairSum :: Eq PairSum where
  eq (PairSum a) (PairSum b) = a.x == b.x && a.y == b.y

instance ordPairSum :: Ord PairSum where
  compare (PairSum a) (PairSum b) = case compare a.x b.x of
    EQ -> compare a.y b.y
    o -> o

instance semiringPairSum :: Semiring PairSum where
  add (PairSum a) (PairSum b) = PairSum { x: mod (a.x + b.x) 1000003, y: mod (a.y + b.y) 1000003 }
  zero = PairSum { x: 0, y: 0 }
  mul (PairSum a) (PairSum b) = PairSum { x: mod (a.x * b.x) 1000003, y: mod (a.y * b.y) 1000003 }
  one = PairSum { x: 1, y: 1 }

polyStep :: forall a. Ord a => Semiring a => (a -> Int) -> a -> Array a -> Int
polyStep toInt threshold xs =
  let res = foldl (\acc x -> if x >= threshold then acc + x else acc * one + x) zero xs
  in mod (toInt res) 1000003

prepare :: Effect (Effect Int)
prepare = do
  let ints = Array.mapWithIndex (\i _ -> mod (i * 13 + 5) 97) (Array.replicate 2500 0)
  let nums = Array.mapWithIndex (\i _ -> (if mod i 2 == 0 then 1.5 else 0.5) + (if mod i 5 == 0 then 2.0 else 0.25)) (Array.replicate 2500 0)
  let wraps = map WrapInt ints
  let pairs = Array.mapWithIndex (\i _ -> PairSum { x: mod i 53, y: mod (i * 7) 41 }) (Array.replicate 2500 0)
  i0 <- Bench.opaque ints
  n0 <- Bench.opaque nums
  w0 <- Bench.opaque wraps
  p0 <- Bench.opaque pairs
  pure do
    ia <- Bench.opaque i0
    na <- Bench.opaque n0
    wa <- Bench.opaque w0
    pa <- Bench.opaque p0
    let s1 = polyStep identity 40 ia
    let s2 = polyStep floor 1.0 na
    let s3 = polyStep (\(WrapInt v) -> v) (WrapInt 40) wa
    let s4 = polyStep (\(PairSum r) -> r.x + r.y) (PairSum { x: 20, y: 10 }) pa
    pure (mod (s1 + s2 + s3 + s4) 1000003)
