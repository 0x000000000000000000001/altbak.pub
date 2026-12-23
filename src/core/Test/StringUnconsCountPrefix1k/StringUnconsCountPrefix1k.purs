module Test.StringUnconsCountPrefix1k (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Enum (fromEnum)
import Data.Maybe (Maybe(..))
import Data.String.CodeUnits as CU
import Data.String.Common as String
import Effect (Effect)

isIdentChar :: Char -> Boolean
isIdentChar c =
  let code = fromEnum c
  in (code >= 97 && code <= 122) || (code >= 65 && code <= 90) || (code >= 48 && code <= 57) || code == 95

scanTokens :: String -> Int -> Int -> Int
scanTokens rem idx acc =
  case CU.uncons rem of
    Nothing -> acc
    Just { head, tail } ->
      if isIdentChar head then
        let restLen = CU.countPrefix isIdentChar tail
            tokLen = 1 + restLen
        in scanTokens (CU.drop restLen tail) (idx + 1) (acc + tokLen * (1 + idx `mod` 3) + fromEnum head)
      else
        scanTokens tail (idx + 1) (acc + fromEnum head)

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 40
  fixture <- Bench.opaque (String.joinWith "" (Array.replicate count "alpha123 + beta_45 = gamma9; "))
  pure do
    input <- Bench.opaque fixture
    pure (scanTokens input 0 0)
