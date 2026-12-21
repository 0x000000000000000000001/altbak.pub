// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AppSalesJoin1000FFI

import (
	"sort"
)

type m39fp_Product struct {
	prodId    int
	cat       int
	unitPrice int
	cost      int
}

type m39fp_Sale struct {
	prodId int
	region int
	qty    int
}

type m39fp_GroupAgg struct {
	revenue int
	profit  int
	units   int
}

type m39fp_Key struct {
	region int
	cat    int
}

func m39fp_cmpKey(a, b m39fp_Key) int {
	if a.region < b.region {
		return -1
	}
	if a.region > b.region {
		return 1
	}
	if a.cat < b.cat {
		return -1
	}
	if a.cat > b.cat {
		return 1
	}
	return 0
}

type m39fp_ProdNode struct {
	k int
	v m39fp_Product
	h int
	l *m39fp_ProdNode
	r *m39fp_ProdNode
}

func m39fp_pHt(t *m39fp_ProdNode) int {
	if t == nil {
		return 0
	}
	return t.h
}

func m39fp_pMk(k int, v m39fp_Product, l, r *m39fp_ProdNode) *m39fp_ProdNode {
	hl, hr := m39fp_pHt(l), m39fp_pHt(r)
	if hr > hl {
		hl = hr
	}
	return &m39fp_ProdNode{k, v, hl + 1, l, r}
}

func m39fp_pRotR(n *m39fp_ProdNode) *m39fp_ProdNode {
	l := n.l
	return m39fp_pMk(l.k, l.v, l.l, m39fp_pMk(n.k, n.v, l.r, n.r))
}

func m39fp_pRotL(n *m39fp_ProdNode) *m39fp_ProdNode {
	r := n.r
	return m39fp_pMk(r.k, r.v, m39fp_pMk(n.k, n.v, n.l, r.l), r.r)
}

func m39fp_pBal(k int, v m39fp_Product, l, r *m39fp_ProdNode) *m39fp_ProdNode {
	d := m39fp_pHt(l) - m39fp_pHt(r)
	if d > 1 {
		if m39fp_pHt(l.l) >= m39fp_pHt(l.r) {
			return m39fp_pRotR(m39fp_pMk(k, v, l, r))
		}
		return m39fp_pRotR(m39fp_pMk(k, v, m39fp_pRotL(l), r))
	}
	if d < -1 {
		if m39fp_pHt(r.r) >= m39fp_pHt(r.l) {
			return m39fp_pRotL(m39fp_pMk(k, v, l, r))
		}
		return m39fp_pRotL(m39fp_pMk(k, v, l, m39fp_pRotR(r)))
	}
	return m39fp_pMk(k, v, l, r)
}

func m39fp_pIns(t *m39fp_ProdNode, k int, v m39fp_Product) *m39fp_ProdNode {
	if t == nil {
		return m39fp_pMk(k, v, nil, nil)
	}
	if k < t.k {
		return m39fp_pBal(t.k, t.v, m39fp_pIns(t.l, k, v), t.r)
	}
	if k > t.k {
		return m39fp_pBal(t.k, t.v, t.l, m39fp_pIns(t.r, k, v))
	}
	return m39fp_pMk(k, v, t.l, t.r)
}

func m39fp_pLookup(t *m39fp_ProdNode, k int) (m39fp_Product, bool) {
	for t != nil {
		if k < t.k {
			t = t.l
		} else if k > t.k {
			t = t.r
		} else {
			return t.v, true
		}
	}
	return m39fp_Product{}, false
}

type m39fp_GrpNode struct {
	k m39fp_Key
	v m39fp_GroupAgg
	h int
	l *m39fp_GrpNode
	r *m39fp_GrpNode
}

func m39fp_gHt(t *m39fp_GrpNode) int {
	if t == nil {
		return 0
	}
	return t.h
}

func m39fp_gMk(k m39fp_Key, v m39fp_GroupAgg, l, r *m39fp_GrpNode) *m39fp_GrpNode {
	hl, hr := m39fp_gHt(l), m39fp_gHt(r)
	if hr > hl {
		hl = hr
	}
	return &m39fp_GrpNode{k, v, hl + 1, l, r}
}

func m39fp_gRotR(n *m39fp_GrpNode) *m39fp_GrpNode {
	l := n.l
	return m39fp_gMk(l.k, l.v, l.l, m39fp_gMk(n.k, n.v, l.r, n.r))
}

func m39fp_gRotL(n *m39fp_GrpNode) *m39fp_GrpNode {
	r := n.r
	return m39fp_gMk(r.k, r.v, m39fp_gMk(n.k, n.v, n.l, r.l), r.r)
}

func m39fp_gBal(k m39fp_Key, v m39fp_GroupAgg, l, r *m39fp_GrpNode) *m39fp_GrpNode {
	d := m39fp_gHt(l) - m39fp_gHt(r)
	if d > 1 {
		if m39fp_gHt(l.l) >= m39fp_gHt(l.r) {
			return m39fp_gRotR(m39fp_gMk(k, v, l, r))
		}
		return m39fp_gRotR(m39fp_gMk(k, v, m39fp_gRotL(l), r))
	}
	if d < -1 {
		if m39fp_gHt(r.r) >= m39fp_gHt(r.l) {
			return m39fp_gRotL(m39fp_gMk(k, v, l, r))
		}
		return m39fp_gRotL(m39fp_gMk(k, v, l, m39fp_gRotR(r)))
	}
	return m39fp_gMk(k, v, l, r)
}

func m39fp_gIns(t *m39fp_GrpNode, k m39fp_Key, v m39fp_GroupAgg) *m39fp_GrpNode {
	if t == nil {
		return m39fp_gMk(k, v, nil, nil)
	}
	c := m39fp_cmpKey(k, t.k)
	if c < 0 {
		return m39fp_gBal(t.k, t.v, m39fp_gIns(t.l, k, v), t.r)
	}
	if c > 0 {
		return m39fp_gBal(t.k, t.v, t.l, m39fp_gIns(t.r, k, v))
	}
	return m39fp_gMk(k, v, t.l, t.r)
}

func m39fp_gLookup(t *m39fp_GrpNode, k m39fp_Key) (m39fp_GroupAgg, bool) {
	for t != nil {
		c := m39fp_cmpKey(k, t.k)
		if c < 0 {
			t = t.l
		} else if c > 0 {
			t = t.r
		} else {
			return t.v, true
		}
	}
	return m39fp_GroupAgg{}, false
}

func m39fp_gValues(t *m39fp_GrpNode, dst []m39fp_GroupAgg) []m39fp_GroupAgg {
	if t == nil {
		return dst
	}
	dst = m39fp_gValues(t.l, dst)
	dst = append(dst, t.v)
	return m39fp_gValues(t.r, dst)
}

func m39fp_runJoin(prods []m39fp_Product, sales []m39fp_Sale) int {
	var prodMap *m39fp_ProdNode
	for _, p := range prods {
		prodMap = m39fp_pIns(prodMap, p.prodId, p)
	}
	var grouped *m39fp_GrpNode
	for _, s := range sales {
		p, ok := m39fp_pLookup(prodMap, s.prodId)
		if !ok {
			continue
		}
		key := m39fp_Key{region: s.region, cat: p.cat}
		rev := s.qty * p.unitPrice
		prof := s.qty * (p.unitPrice - p.cost)
		if g, exists := m39fp_gLookup(grouped, key); exists {
			grouped = m39fp_gIns(grouped, key, m39fp_GroupAgg{
				revenue: g.revenue + rev,
				profit:  g.profit + prof,
				units:   g.units + s.qty,
			})
		} else {
			grouped = m39fp_gIns(grouped, key, m39fp_GroupAgg{
				revenue: rev,
				profit:  prof,
				units:   s.qty,
			})
		}
	}
	sorted := m39fp_gValues(grouped, nil)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].profit > sorted[j].profit
	})
	acc := 0
	for _, g := range sorted {
		acc = (acc*31 + g.revenue + g.profit*3 + g.units) % 1000003
	}
	return acc
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		prods := make([]m39fp_Product, 100)
		for i := 0; i < 100; i++ {
			cost := 20 + (i*19+5)%180
			prods[i] = m39fp_Product{
				prodId:    i,
				cat:       i % 10,
				unitPrice: cost + 10 + (i*13)%90,
				cost:      cost,
			}
		}
		sales := make([]m39fp_Sale, n)
		for i := 0; i < n; i++ {
			sales[i] = m39fp_Sale{
				prodId: (i*37 + 11) % 120,
				region: (i*7 + 3) % 8,
				qty:    1 + (i*5)%12,
			}
		}
		return func(count int) int {
			return m39fp_runJoin(prods, sales[:count])
		}
	}
}
