module Test.TypeclassGeneric2000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Eq.Generic (genericEq)
import Data.Maybe (Maybe(..))
import Data.Generic.Rep (class Generic)
import Data.Ord.Generic (genericCompare)
import Data.Show.Generic (genericShow)
import Data.String.CodeUnits as CU
import Effect (Effect)

data GVal
  = GNull
  | GBool Boolean
  | GInt Int
  | GStr String
  | GPair Int String
  | GNode Int String Int

derive instance genericGVal :: Generic GVal _

instance eqGVal :: Eq GVal where
  eq = genericEq

instance ordGVal :: Ord GVal where
  compare = genericCompare

instance showGVal :: Show GVal where
  show = genericShow

mkVal :: Int -> GVal
mkVal i = case mod i 6 of
  0 -> GNull
  1 -> GBool (mod i 2 == 0)
  2 -> GInt (i * 7)
  3 -> GStr ("str_" <> show (mod i 31))
  4 -> GPair i ("p_" <> show (mod i 19))
  _ -> GNode i ("n_" <> show (mod i 23)) (i * 3)

loop :: Int -> Int -> Array GVal -> Int -> Int
loop i n xs acc
  | i + 1 >= n = acc
  | otherwise = case Array.index xs i, Array.index xs (i + 1) of
      Just a, Just b ->
        let eqBit = if a == b then 1 else 0
            cmpBit = case compare a b of
              LT -> 2
              EQ -> 3
              GT -> 5
            showLen = if mod i 4 == 0 then CU.length (show a) else 0
        in loop (i + 1) n xs (mod (acc + eqBit + cmpBit + showLen) 1000003)
      _, _ -> acc

prepare :: Effect (Effect Int)
prepare = do
  let xs = Array.mapWithIndex (\i _ -> mkVal i) (Array.replicate 2000 0)
  xs0 <- Bench.opaque xs
  pure do
    arr <- Bench.opaque xs0
    pure (loop 0 (Array.length arr) arr 0)
