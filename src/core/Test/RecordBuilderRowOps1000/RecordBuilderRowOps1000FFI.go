// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_RecordBuilderRowOps1000FFI

type rbroFFI_base struct {
	a int
	b string
	c int
	d bool
}
type rbroFFI_built struct {
	a     int
	b     string
	count int
	extra int
	tag   string
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		base := rbroFFI_base{a: 10, b: "alpha", c: 99, d: true}
		return func(count int) int {
			acc := 0
			for i := 0; i < count; i++ {
				m := map[string]any{"a": base.a, "b": base.b, "c": base.c, "d": base.d}
				m["tag"] = "v1"
				delete(m, "d")
				m["count"] = m["c"]
				delete(m, "c")
				m["a"] = m["a"].(int) + i
				m["extra"] = i*3 + 1
				built := rbroFFI_built{m["a"].(int), m["b"].(string), m["count"].(int), m["extra"].(int), m["tag"].(string)}
				exp := rbroFFI_built{base.a + i, base.b, base.c, i*3 + 1, "v1"}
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
