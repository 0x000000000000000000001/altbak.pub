module Test.StringRegexTokenize1k (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Array.NonEmpty as NonEmptyArray
import Data.Either (Either(..))
import Data.Maybe (Maybe(..))
import Data.String.CodeUnits as CU
import Data.String.Common as String
import Data.String.Regex (Regex)
import Data.String.Regex as Regex
import Data.String.Regex.Flags as RegexFlags
import Effect (Effect)
import Partial.Unsafe (unsafeCrashWith)

tokenize :: Regex -> String -> Int -> Int -> Int
tokenize re rem idx acc =
  if CU.length rem == 0 then acc
  else case Regex.match re rem of
    Just groups ->
      case NonEmptyArray.head groups of
        Just tok ->
          let len = CU.length tok
          in if len > 0
            then tokenize re (CU.drop len rem) (idx + 1) (acc + len * (1 + idx `mod` 3))
            else acc
        Nothing -> acc
    Nothing -> acc

prepare :: Effect (Effect Int)
prepare = do
  count <- Bench.opaque 25
  fixture <- Bench.opaque (String.joinWith "" (Array.replicate count "let value42 = (alpha + beta9) * 123 - gamma\n"))
  re0 <- case Regex.regex "^([a-zA-Z_][a-zA-Z0-9_]*|[0-9]+|[+*/=()-]+|[ \t\n]+)" RegexFlags.noFlags of
    Right r -> Bench.opaque r
    Left err -> unsafeCrashWith err
  pure do
    re <- Bench.opaque re0
    input <- Bench.opaque fixture
    pure (tokenize re input 0 0)
