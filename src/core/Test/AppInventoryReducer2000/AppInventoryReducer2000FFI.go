// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AppInventoryReducer2000FFI

import (
	"strconv"
)

type m36fp_ItemRec struct {
	sku        int
	name       string
	qty        int
	reserved   int
	priceCents int
	bin        int
	category   int
}

type m36fp_Action interface{ m36fp_isAction() }
type m36fp_AddItem struct {
	sku        int
	name       string
	priceCents int
	category   int
	bin        int
}
type m36fp_Restock struct{ sku, delta int }
type m36fp_Sell struct{ sku, delta int }
type m36fp_Reserve struct{ sku, delta int }
type m36fp_Release struct{ sku, delta int }
type m36fp_Reprice struct{ sku, newPrice int }
type m36fp_MoveBin struct{ sku, newBin int }
type m36fp_Rename struct {
	sku     int
	newName string
}
type m36fp_DiscountCat struct{ category, pct int }
type m36fp_Audit struct{ tag int }

func (*m36fp_AddItem) m36fp_isAction()     {}
func (*m36fp_Restock) m36fp_isAction()     {}
func (*m36fp_Sell) m36fp_isAction()        {}
func (*m36fp_Reserve) m36fp_isAction()     {}
func (*m36fp_Release) m36fp_isAction()     {}
func (*m36fp_Reprice) m36fp_isAction()     {}
func (*m36fp_MoveBin) m36fp_isAction()     {}
func (*m36fp_Rename) m36fp_isAction()      {}
func (*m36fp_DiscountCat) m36fp_isAction() {}
func (*m36fp_Audit) m36fp_isAction()       {}

type m36fp_Node struct {
	k  int
	v  m36fp_ItemRec
	h  int
	sz int
	l  *m36fp_Node
	r  *m36fp_Node
}

func m36fp_ht(t *m36fp_Node) int {
	if t == nil {
		return 0
	}
	return t.h
}

func m36fp_sz(t *m36fp_Node) int {
	if t == nil {
		return 0
	}
	return t.sz
}

func m36fp_mk(k int, v m36fp_ItemRec, l, r *m36fp_Node) *m36fp_Node {
	hl, hr := m36fp_ht(l), m36fp_ht(r)
	if hr > hl {
		hl = hr
	}
	return &m36fp_Node{k, v, hl + 1, 1 + m36fp_sz(l) + m36fp_sz(r), l, r}
}

func m36fp_rotR(n *m36fp_Node) *m36fp_Node {
	l := n.l
	return m36fp_mk(l.k, l.v, l.l, m36fp_mk(n.k, n.v, l.r, n.r))
}

func m36fp_rotL(n *m36fp_Node) *m36fp_Node {
	r := n.r
	return m36fp_mk(r.k, r.v, m36fp_mk(n.k, n.v, n.l, r.l), r.r)
}

func m36fp_bal(k int, v m36fp_ItemRec, l, r *m36fp_Node) *m36fp_Node {
	d := m36fp_ht(l) - m36fp_ht(r)
	if d > 1 {
		if m36fp_ht(l.l) >= m36fp_ht(l.r) {
			return m36fp_rotR(m36fp_mk(k, v, l, r))
		}
		return m36fp_rotR(m36fp_mk(k, v, m36fp_rotL(l), r))
	}
	if d < -1 {
		if m36fp_ht(r.r) >= m36fp_ht(r.l) {
			return m36fp_rotL(m36fp_mk(k, v, l, r))
		}
		return m36fp_rotL(m36fp_mk(k, v, l, m36fp_rotR(r)))
	}
	return m36fp_mk(k, v, l, r)
}

func m36fp_ins(t *m36fp_Node, k int, v m36fp_ItemRec) *m36fp_Node {
	if t == nil {
		return m36fp_mk(k, v, nil, nil)
	}
	if k < t.k {
		return m36fp_bal(t.k, t.v, m36fp_ins(t.l, k, v), t.r)
	}
	if k > t.k {
		return m36fp_bal(t.k, t.v, t.l, m36fp_ins(t.r, k, v))
	}
	return m36fp_mk(k, v, t.l, t.r)
}

func m36fp_lookup(t *m36fp_Node, k int) (m36fp_ItemRec, bool) {
	for t != nil {
		if k < t.k {
			t = t.l
		} else if k > t.k {
			t = t.r
		} else {
			return t.v, true
		}
	}
	return m36fp_ItemRec{}, false
}

func m36fp_mapTree(t *m36fp_Node, fn func(m36fp_ItemRec) m36fp_ItemRec) *m36fp_Node {
	if t == nil {
		return nil
	}
	return &m36fp_Node{
		k:  t.k,
		v:  fn(t.v),
		h:  t.h,
		sz: t.sz,
		l:  m36fp_mapTree(t.l, fn),
		r:  m36fp_mapTree(t.r, fn),
	}
}

func m36fp_foldStockHash(t *m36fp_Node, acc int) int {
	if t == nil {
		return acc
	}
	acc = m36fp_foldStockHash(t.l, acc)
	it := t.v
	acc = (acc*7 + it.qty*3 + it.reserved + it.priceCents + it.bin) % 1000003
	return m36fp_foldStockHash(t.r, acc)
}

type m36fp_InvState struct {
	items   *m36fp_Node
	revenue int
	audits  int
}

func m36fp_reduce(st m36fp_InvState, act m36fp_Action) m36fp_InvState {
	switch r := act.(type) {
	case *m36fp_AddItem:
		item := m36fp_ItemRec{
			sku:        r.sku,
			name:       r.name,
			qty:        10,
			reserved:   0,
			priceCents: r.priceCents,
			bin:        r.bin,
			category:   r.category,
		}
		st.items = m36fp_ins(st.items, r.sku, item)
		return st
	case *m36fp_Restock:
		if it, ok := m36fp_lookup(st.items, r.sku); ok {
			it.qty += r.delta
			st.items = m36fp_ins(st.items, r.sku, it)
		}
		return st
	case *m36fp_Sell:
		if it, ok := m36fp_lookup(st.items, r.sku); ok {
			avail := it.qty - it.reserved
			sold := r.delta
			if avail < sold {
				sold = avail
			}
			if sold > 0 {
				it.qty -= sold
				st.items = m36fp_ins(st.items, r.sku, it)
				st.revenue = (st.revenue + sold*it.priceCents) % 1000003
			}
		}
		return st
	case *m36fp_Reserve:
		if it, ok := m36fp_lookup(st.items, r.sku); ok {
			takeAmt := it.qty - it.reserved
			if r.delta < takeAmt {
				takeAmt = r.delta
			}
			it.reserved += takeAmt
			st.items = m36fp_ins(st.items, r.sku, it)
		}
		return st
	case *m36fp_Release:
		if it, ok := m36fp_lookup(st.items, r.sku); ok {
			rel := it.reserved
			if r.delta < rel {
				rel = r.delta
			}
			it.reserved -= rel
			st.items = m36fp_ins(st.items, r.sku, it)
		}
		return st
	case *m36fp_Reprice:
		if it, ok := m36fp_lookup(st.items, r.sku); ok {
			it.priceCents = r.newPrice
			st.items = m36fp_ins(st.items, r.sku, it)
		}
		return st
	case *m36fp_MoveBin:
		if it, ok := m36fp_lookup(st.items, r.sku); ok {
			it.bin = r.newBin
			st.items = m36fp_ins(st.items, r.sku, it)
		}
		return st
	case *m36fp_Rename:
		if it, ok := m36fp_lookup(st.items, r.sku); ok {
			it.name = r.newName
			st.items = m36fp_ins(st.items, r.sku, it)
		}
		return st
	case *m36fp_DiscountCat:
		st.items = m36fp_mapTree(st.items, func(it m36fp_ItemRec) m36fp_ItemRec {
			if it.category == r.category {
				np := (it.priceCents * (100 - r.pct)) / 100
				if np < 10 {
					np = 10
				}
				it.priceCents = np
			}
			return it
		})
		return st
	case *m36fp_Audit:
		st.audits = (st.audits + r.tag + m36fp_sz(st.items)) % 1000003
		return st
	}
	return st
}

func m36fp_buildActions(n int) []m36fp_Action {
	acts := make([]m36fp_Action, n)
	for i := 0; i < n; i++ {
		if i < 64 {
			acts[i] = &m36fp_AddItem{
				sku:        i,
				name:       "sku_" + strconv.Itoa(i),
				priceCents: 100 + (i*37)%900,
				category:   i % 6,
				bin:        i % 16,
			}
		} else {
			sku := (i*23 + 7) % 64
			switch i % 10 {
			case 0:
				acts[i] = &m36fp_Restock{sku: sku, delta: 1 + i%12}
			case 1:
				acts[i] = &m36fp_Sell{sku: sku, delta: 1 + i%7}
			case 2:
				acts[i] = &m36fp_Reserve{sku: sku, delta: 1 + i%5}
			case 3:
				acts[i] = &m36fp_Release{sku: sku, delta: 1 + i%4}
			case 4:
				acts[i] = &m36fp_Reprice{sku: sku, newPrice: 120 + (i*19)%800}
			case 5:
				acts[i] = &m36fp_MoveBin{sku: sku, newBin: (i * 5) % 16}
			case 6:
				acts[i] = &m36fp_Rename{sku: sku, newName: "rn_" + strconv.Itoa(i%31)}
			case 7:
				acts[i] = &m36fp_Sell{sku: sku, delta: 2}
			case 8:
				if i%40 == 8 {
					acts[i] = &m36fp_DiscountCat{category: i % 6, pct: 5}
				} else {
					acts[i] = &m36fp_Restock{sku: sku, delta: 3}
				}
			default:
				acts[i] = &m36fp_Audit{tag: i % 97}
			}
		}
	}
	return acts
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		acts := m36fp_buildActions(n)
		return func(count int) int {
			st := m36fp_InvState{}
			for i := 0; i < count; i++ {
				st = m36fp_reduce(st, acts[i])
			}
			stockHash := m36fp_foldStockHash(st.items, 0)
			return (st.revenue + st.audits*13 + stockHash) % 1000003
		}
	}
}
