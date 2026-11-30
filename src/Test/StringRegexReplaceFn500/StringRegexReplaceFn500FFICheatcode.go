// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_StringRegexReplaceFn500FFICheatcode

import (
	"regexp"
	"strconv"
	"strings"
)

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		inputs := make([]string, size)
		for i := range inputs {
			inputs[i] = "user_" + strconv.Itoa(i) + " sent msg_" + strconv.Itoa((i*17)%99) + " with code_" + strconv.Itoa((i*31)%500)
		}
		rx := regexp.MustCompile(`([a-z]+)_([0-9]+)`)
		return func(count int) int {
			acc := 0
			var b strings.Builder
			for i := 0; i < count; i++ {
				s := inputs[i]
				b.Reset()
				matches := rx.FindAllStringSubmatchIndex(s, -1)
				last := 0
				for _, m := range matches {
					b.WriteString(s[last:m[0]])
					b.WriteByte('[')
					b.WriteString(s[m[2]:m[3]])
					b.WriteByte(':')
					b.WriteString(s[m[4]:m[5]])
					b.WriteByte(']')
					last = m[1]
				}
				b.WriteString(s[last:])
				acc = (acc + b.Len()) % 1000003
			}
			return acc
		}
	}
}
