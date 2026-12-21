// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TransformersReaderStateEffect1000FFI

type trseFFI_env struct {
	mul, bias, mask int
	ref             *int
}

func trseFFI_step(env trseFFI_env, s, i int) int {
	cur := (int(int32(s)*int32(env.mul)) + env.bias + i) & env.mask
	if i%4 == 0 {
		*env.ref = (*env.ref + cur) & env.mask
	}
	return cur
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			ref := 7
			env := trseFFI_env{mul: 1103515245, bias: 12345, mask: 1048575, ref: &ref}
			st := 1
			for i := 0; i < count; i++ {
				st = trseFFI_step(env, st, i)
			}
			return (st + ref) & env.mask
		}
	}
}
