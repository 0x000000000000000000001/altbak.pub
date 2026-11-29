// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_LazyChain100FFI

type lcFFI_Lazy[A any] struct {
	done bool
	val  A
	fn   func() A
}

func lcFFI_defer[A any](fn func() A) *lcFFI_Lazy[A] { return &lcFFI_Lazy[A]{fn: fn} }
func lcFFI_force[A any](l *lcFFI_Lazy[A]) A {
	if !l.done {
		l.val = l.fn()
		l.done = true
	}
	return l.val
}
func lcFFI_map[A, B any](f func(A) B, l *lcFFI_Lazy[A]) *lcFFI_Lazy[B] {
	return lcFFI_defer(func() B { return f(lcFFI_force(l)) })
}
func lcFFI_bind[A, B any](l *lcFFI_Lazy[A], f func(A) *lcFFI_Lazy[B]) *lcFFI_Lazy[B] {
	return lcFFI_defer(func() B { return lcFFI_force(f(lcFFI_force(l))) })
}
func lcFFI_ap[A, B any](lf *lcFFI_Lazy[func(A) B], lx *lcFFI_Lazy[A]) *lcFFI_Lazy[B] {
	return lcFFI_defer(func() B { return lcFFI_force(lf)(lcFFI_force(lx)) })
}

func lcFFI_build(k int, l *lcFFI_Lazy[int]) *lcFFI_Lazy[int] {
	if k == 0 {
		return l
	}
	kk := k
	mapped := lcFFI_map(func(x int) int { return (x + kk) % 1000003 }, l)
	bound := lcFFI_bind(mapped, func(x int) *lcFFI_Lazy[int] {
		return lcFFI_defer(func() int { return (x*2 + 1) % 1000003 })
	})
	applied := lcFFI_ap(
		lcFFI_map(func(a int) func(int) int {
			return func(b int) int { return (a + b) % 1000003 }
		}, bound),
		lcFFI_defer(func() int { return kk }),
	)
	return lcFFI_build(k-1, applied)
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			total := 0
			for r := 10; r > 0; r-- {
				rr := r
				total += lcFFI_force(lcFFI_build(count, lcFFI_defer(func() int { return rr })))
			}
			return total
		}
	}
}
