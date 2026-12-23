// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_RecordBuilderRowOps1000FFICheatcode

type rbroImp_base struct {
	a int
	b string
	c int
	d bool
}
type rbroImp_built struct {
	a     int
	b     string
	count int
	extra int
	tag   string
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		base := rbroImp_base{a: 10, b: "alpha", c: 99, d: true}
		return func(count int) int {
			acc := 0
			for i := 0; i < count; i++ {
				built := rbroImp_built{base.a + i, base.b, base.c, i*3 + 1, "v1"}
				exp := rbroImp_built{base.a + i, base.b, base.c, i*3 + 1, "v1"}
				eq := 0
				if built == exp {
					eq = 1
				}
				acc = (acc + built.a + built.extra + eq) % 1000003
			}
			return acc
		}
	}
}
