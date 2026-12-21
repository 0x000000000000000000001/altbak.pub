module Test.StringRegexReplaceFn500 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Either (Either(..))
import Data.Foldable (foldl)
import Data.Maybe (fromMaybe)
import Data.String.CodeUnits as CU
import Data.String.Regex as Regex
import Data.String.Regex.Unsafe as RegexUnsafe
import Data.String.Regex.Flags as Flags
import Effect (Effect)

prepare :: Effect (Effect Int)
prepare = do
  let inputs = Array.mapWithIndex
        (\i _ -> "user_" <> show i <> " sent msg_" <> show (mod (i * 17) 99) <> " with code_" <> show (mod (i * 31) 500))
        (Array.replicate 500 0)
  let re = case Regex.regex "([a-z]+)_([0-9]+)" Flags.global of
        Right r -> r
        Left _ -> case Regex.regex "x" Flags.noFlags of
          Right r -> r
          Left _ -> RegexUnsafe.unsafeRegex "x" Flags.noFlags
  in0 <- Bench.opaque inputs
  re0 <- Bench.opaque re
  pure do
    xs <- Bench.opaque in0
    rx <- Bench.opaque re0
    let step acc s =
          let out = Regex.replace' rx (\_ gs ->
                let k = fromMaybe "" (join (Array.index gs 0))
                    v = fromMaybe "" (join (Array.index gs 1))
                in "[" <> k <> ":" <> v <> "]"
              ) s
          in mod (acc + CU.length out) 1000003
    pure (foldl step 0 xs)
