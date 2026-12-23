module Test.JsonDecodingFFICheatcode (DocText, PayloadResult, decodeText, fingerprint, drive, main) where

import Prelude
import Effect (Effect)

foreign import data DocText :: Type
foreign import data PayloadResult :: Type

foreign import decodeText :: DocText -> PayloadResult
foreign import fingerprint :: PayloadResult -> String
foreign import drive :: (DocText -> PayloadResult) -> (PayloadResult -> String) -> Effect Unit

main :: Effect Unit
main = drive decodeText fingerprint
