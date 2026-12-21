// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_OpticsProfunctor2000FFI

type op2kfp_discTag uint8

const (
	op2kfp_discNone op2kfp_discTag = iota
	op2kfp_discNoDiscount
	op2kfp_discFlat
	op2kfp_discPercent
)

type op2kfp_discount struct {
	tag op2kfp_discTag
	val int
}

type op2kfp_price struct {
	base     int
	tax      int
	discount op2kfp_discount
}

type op2kfp_item struct {
	sku   int
	qty   int
	price op2kfp_price
}

type op2kfp_meta struct {
	region   int
	priority int
}

type op2kfp_order struct {
	id         int
	meta       op2kfp_meta
	hasPrimary bool
	primaryErr int
	primary    op2kfp_item
	items      []op2kfp_item
}

type op2kfp_lens[S, A any] struct {
	get func(S) A
	set func(S, A) S
}

type op2kfp_affine[S, A any] struct {
	preview func(S) (A, bool)
	over    func(S, func(A) A) S
}

type op2kfp_traversal[S, A any] struct {
	over       func(S, func(A) A) S
	foldSum    func(S) int
	traverseOk func(S, func(A) (A, bool)) (S, bool)
}

func op2kfp_composeLens[S, M, A any](outer op2kfp_lens[S, M], inner op2kfp_lens[M, A]) op2kfp_lens[S, A] {
	return op2kfp_lens[S, A]{
		get: func(s S) A { return inner.get(outer.get(s)) },
		set: func(s S, a A) S { return outer.set(s, inner.set(outer.get(s), a)) },
	}
}

func op2kfp_overLens[S, A any](l op2kfp_lens[S, A], f func(A) A, s S) S {
	return l.set(s, f(l.get(s)))
}

func op2kfp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func op2kfp_mkItem(i int) op2kfp_item {
	disc := op2kfp_discount{tag: op2kfp_discNone}
	switch op2kfp_mod(i, 3) {
	case 0:
		disc = op2kfp_discount{tag: op2kfp_discFlat, val: 10 + i}
	case 1:
		disc = op2kfp_discount{tag: op2kfp_discPercent, val: 5 + i}
	}
	return op2kfp_item{
		sku: 100 + i,
		qty: op2kfp_mod(i, 5) + 1,
		price: op2kfp_price{
			base:     50 + i*17,
			tax:      op2kfp_mod(i*7+3, 41),
			discount: disc,
		},
	}
}

func op2kfp_mkOrder(count int) op2kfp_order {
	items := make([]op2kfp_item, count)
	for i := 0; i < count; i++ {
		items[i] = op2kfp_mkItem(i + 1)
	}
	return op2kfp_order{
		id:         42,
		meta:       op2kfp_meta{region: 7, priority: 3},
		hasPrimary: true,
		primary:    op2kfp_mkItem(0),
		items:      items,
	}
}

var (
	op2kfp_metaLens = op2kfp_lens[op2kfp_order, op2kfp_meta]{
		get: func(o op2kfp_order) op2kfp_meta { return o.meta },
		set: func(o op2kfp_order, m op2kfp_meta) op2kfp_order { o.meta = m; return o },
	}
	op2kfp_priorityLens = op2kfp_lens[op2kfp_meta, int]{
		get: func(m op2kfp_meta) int { return m.priority },
		set: func(m op2kfp_meta, v int) op2kfp_meta { m.priority = v; return m },
	}
	op2kfp_regionLens = op2kfp_lens[op2kfp_meta, int]{
		get: func(m op2kfp_meta) int { return m.region },
		set: func(m op2kfp_meta, v int) op2kfp_meta { m.region = v; return m },
	}
	op2kfp_orderPriority = op2kfp_composeLens(op2kfp_metaLens, op2kfp_priorityLens)
	op2kfp_orderRegion   = op2kfp_composeLens(op2kfp_metaLens, op2kfp_regionLens)

	op2kfp_primaryBase = op2kfp_affine[op2kfp_order, int]{
		preview: func(o op2kfp_order) (int, bool) {
			if !o.hasPrimary {
				return 0, false
			}
			return o.primary.price.base, true
		},
		over: func(o op2kfp_order, f func(int) int) op2kfp_order {
			if !o.hasPrimary {
				return o
			}
			o.primary.price.base = f(o.primary.price.base)
			return o
		},
	}

	op2kfp_primaryFlat = op2kfp_affine[op2kfp_order, int]{
		preview: func(o op2kfp_order) (int, bool) {
			if !o.hasPrimary || o.primary.price.discount.tag != op2kfp_discFlat {
				return 0, false
			}
			return o.primary.price.discount.val, true
		},
		over: func(o op2kfp_order, f func(int) int) op2kfp_order {
			if !o.hasPrimary || o.primary.price.discount.tag != op2kfp_discFlat {
				return o
			}
			o.primary.price.discount.val = f(o.primary.price.discount.val)
			return o
		},
	}

	op2kfp_allItemBases = op2kfp_traversal[op2kfp_order, int]{
		over: func(o op2kfp_order, f func(int) int) op2kfp_order {
			next := make([]op2kfp_item, len(o.items))
			for j, it := range o.items {
				it.price.base = f(it.price.base)
				next[j] = it
			}
			o.items = next
			return o
		},
		foldSum: func(o op2kfp_order) int {
			sum := 0
			for _, it := range o.items {
				sum += it.price.base
			}
			return sum
		},
	}

	op2kfp_allItemTaxes = op2kfp_traversal[op2kfp_order, int]{
		traverseOk: func(o op2kfp_order, f func(int) (int, bool)) (op2kfp_order, bool) {
			next := make([]op2kfp_item, len(o.items))
			for j, it := range o.items {
				v, ok := f(it.price.tax)
				if !ok {
					return o, false
				}
				it.price.tax = v
				next[j] = it
			}
			o.items = next
			return o, true
		},
	}

	op2kfp_allItemQtys = op2kfp_traversal[op2kfp_order, int]{
		foldSum: func(o op2kfp_order) int {
			sum := 0
			for _, it := range o.items {
				sum += it.qty
			}
			return sum
		},
	}
)

func op2kfp_run(n int, ord0 op2kfp_order) int {
	ord := ord0
	acc := 0
	for i := 0; i < n; i++ {
		idx := i
		o1 := op2kfp_overLens(op2kfp_orderPriority, func(p int) int {
			return op2kfp_mod(p+idx*3+1, 1009)
		}, ord)
		o2 := op2kfp_orderRegion.set(o1, op2kfp_mod(op2kfp_orderPriority.get(o1)+idx, 97))
		reg := op2kfp_orderRegion.get(o2)
		o3 := op2kfp_primaryBase.over(o2, func(b int) int {
			return op2kfp_mod(b+reg+7, 1000003)
		})
		o4 := op2kfp_primaryFlat.over(o3, func(d int) int {
			return op2kfp_mod(d+5, 251)
		})
		flatVal := 0
		if v, ok := op2kfp_primaryFlat.preview(o4); ok {
			flatVal = v
		}
		o5 := op2kfp_allItemBases.over(o4, func(b int) int {
			return op2kfp_mod(b+flatVal+1, 1000003)
		})
		o6 := o5
		if updated, ok := op2kfp_allItemTaxes.traverseOk(o5, func(t int) (int, bool) {
			if op2kfp_mod(idx, 16) == 15 && op2kfp_mod(t, 5) == 0 {
				return 0, false
			}
			return op2kfp_mod(t+1, 503), true
		}); ok {
			o6 = updated
		}
		baseSum := op2kfp_allItemBases.foldSum(o6)
		qtySum := op2kfp_allItemQtys.foldSum(o6)
		pBase := 0
		if v, ok := op2kfp_primaryBase.preview(o6); ok {
			pBase = v
		}
		prio := op2kfp_orderPriority.get(o6)
		acc = op2kfp_mod(acc+baseSum+qtySum*3+pBase+prio+flatVal, 1000003)
		ord = o6
	}
	return acc
}

func MakeAction(_ int) func() func(int) int {
	ord0 := op2kfp_mkOrder(6)
	return func() func(int) int {
		return func(n int) int {
			return op2kfp_run(n, ord0)
		}
	}
}
