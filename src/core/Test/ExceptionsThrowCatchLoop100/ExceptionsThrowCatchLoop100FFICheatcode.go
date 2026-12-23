// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ExceptionsThrowCatchLoop100FFICheatcode

import (
	"errors"
)

func etclCC_throwCatch() (res int) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				res = len(e.Error())
			}
		}
	}()
	panic(errors.New("boom"))
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			acc := 0
			for i := 1; i <= count; i++ {
				acc += i + etclCC_throwCatch()
			}
			return acc
		}
	}
}
