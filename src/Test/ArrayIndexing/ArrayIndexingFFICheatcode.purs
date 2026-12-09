module Test.ArrayIndexingFFICheatcode (ReadTask, readKernel, drive, main) where

import Prelude
import Effect (Effect)

foreign import data ReadTask :: Type

foreign import readKernel :: ReadTask -> Int
foreign import drive :: (ReadTask -> Int) -> Effect Unit

main :: Effect Unit
main = drive readKernel
