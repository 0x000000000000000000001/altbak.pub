// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ExceptionsThrowCatchLoop100FFI

import (
	"errors"
)

func etclFFI_catch(handler func(error) int, action func() int) (res int) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				res = handler(e)
			}
		}
	}()
	return action()
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			acc := 0
			for i := 1; i <= count; i++ {
				l := etclFFI_catch(
					func(e error) int { return len(e.Error()) },
					func() int { panic(errors.New("boom")) },
				)
				acc += i + l
			}
			return acc
		}
	}
}
