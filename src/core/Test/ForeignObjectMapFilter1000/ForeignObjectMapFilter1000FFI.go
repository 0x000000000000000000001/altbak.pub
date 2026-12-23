// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ForeignObjectMapFilter1000FFI

import (
	"strconv"
)

func fomfFFI_map(f func(int) int, m map[string]int) map[string]int {
	out := make(map[string]int, len(m))
	for k, v := range m {
		out[k] = f(v)
	}
	return out
}

func fomfFFI_filter(p func(int) bool, m map[string]int) map[string]int {
	out := make(map[string]int)
	for k, v := range m {
		if p(v) {
			out[k] = v
		}
	}
	return out
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		obj := make(map[string]int, n)
		for i := 0; i < n; i++ {
			obj["k"+strconv.Itoa(i)] = i + 1
		}
		return func(_ int) int {
			filtered := fomfFFI_filter(func(v int) bool { return v%2 == 0 }, fomfFFI_map(func(v int) int { return v*3 + 1 }, obj))
			total := len(filtered)
			for _, v := range filtered {
				total += v
			}
			return total
		}
	}
}
