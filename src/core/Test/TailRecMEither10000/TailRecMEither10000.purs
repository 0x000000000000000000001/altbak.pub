module Test.TailRecMEither10000 (prepare) where

import Prelude

import Bench as Bench
import Control.Monad.Rec.Class (Step(..), tailRecM)
import Data.Either (Either(..))
import Effect (Effect)

type Machine = { i :: Int, a :: Int, b :: Int }

runMachine :: Int -> Either String Int
runMachine n = tailRecM go { i: 0, a: 1, b: 2 }
  where
  go :: Machine -> Either String (Step Machine Int)
  go st
    | st.i >= n = Right (Done (mod (st.a * 7 + st.b * 13) 1000003))
    | st.a < 0 = Left "neg"
    | otherwise =
        let nextA = mod (st.a + st.b + st.i) 1000003
            nextB = mod (st.b * 3 + st.a + 1) 1000003
        in Right (Loop { i: st.i + 1, a: nextA, b: nextB })

prepare :: Effect (Effect Int)
prepare = do
  n0 <- Bench.opaque 10000
  pure do
    n <- Bench.opaque n0
    pure case runMachine n of
      Right v -> v
      Left _ -> -1
