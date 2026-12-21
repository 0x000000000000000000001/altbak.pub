module Test.StringCharEnumFold2000 (prepare) where

import Prelude

import Bench as Bench
import Data.Array as Array
import Data.Enum (fromEnum, toEnum)
import Data.Foldable (foldl)
import Data.Maybe (fromMaybe)
import Data.String.CodeUnits as CU
import Effect (Effect)

transformChar :: Char -> Char
transformChar c =
  let code = fromEnum c
      nextCode
        | code >= 97 && code <= 122 = code - 32
        | code >= 65 && code <= 90 = code + 32
        | code >= 224 && code <= 246 = code - 32
        | otherwise = code
  in fromMaybe c (toEnum nextCode)

prepare :: Effect (Effect Int)
prepare = do
  let chunk = "Hello_World_0123_éàü_PureScript_"
  let big = foldl (<>) "" (Array.replicate 63 chunk)
  s0 <- Bench.opaque big
  pure do
    s <- Bench.opaque s0
    let chars = CU.toCharArray s
    let mapped = map transformChar chars
    let rebuilt = CU.fromCharArray mapped
    let hash = foldl (\acc c -> mod (acc * 31 + fromEnum c) 1000003) 0 (CU.toCharArray rebuilt)
    pure (mod (hash + CU.length rebuilt) 1000003)
