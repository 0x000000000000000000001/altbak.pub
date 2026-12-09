module Test.JsonTypedAstFFICheatcode (DocText, ModuleResult, decodeText, fingerprint, drive, main) where

import Prelude
import Effect (Effect)

foreign import data DocText :: Type
foreign import data ModuleResult :: Type

foreign import decodeText :: DocText -> ModuleResult
foreign import fingerprint :: ModuleResult -> String
foreign import drive :: (DocText -> ModuleResult) -> (ModuleResult -> String) -> Effect Unit

main :: Effect Unit
main = drive decodeText fingerprint
