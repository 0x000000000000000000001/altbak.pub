// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AppOrderBook1000FFI

const (
	m37fp_sideBuy  = 0
	m37fp_sideSell = 1
)

type m37fp_Order struct {
	id    int
	side  uint8
	price int
	qty   int
}

type m37fp_Node struct {
	k int
	v []m37fp_Order
	h int
	l *m37fp_Node
	r *m37fp_Node
}

func m37fp_ht(t *m37fp_Node) int {
	if t == nil {
		return 0
	}
	return t.h
}

func m37fp_mk(k int, v []m37fp_Order, l, r *m37fp_Node) *m37fp_Node {
	hl, hr := m37fp_ht(l), m37fp_ht(r)
	if hr > hl {
		hl = hr
	}
	return &m37fp_Node{k, v, hl + 1, l, r}
}

func m37fp_rotR(n *m37fp_Node) *m37fp_Node {
	l := n.l
	return m37fp_mk(l.k, l.v, l.l, m37fp_mk(n.k, n.v, l.r, n.r))
}

func m37fp_rotL(n *m37fp_Node) *m37fp_Node {
	r := n.r
	return m37fp_mk(r.k, r.v, m37fp_mk(n.k, n.v, n.l, r.l), r.r)
}

func m37fp_bal(k int, v []m37fp_Order, l, r *m37fp_Node) *m37fp_Node {
	d := m37fp_ht(l) - m37fp_ht(r)
	if d > 1 {
		if m37fp_ht(l.l) >= m37fp_ht(l.r) {
			return m37fp_rotR(m37fp_mk(k, v, l, r))
		}
		return m37fp_rotR(m37fp_mk(k, v, m37fp_rotL(l), r))
	}
	if d < -1 {
		if m37fp_ht(r.r) >= m37fp_ht(r.l) {
			return m37fp_rotL(m37fp_mk(k, v, l, r))
		}
		return m37fp_rotL(m37fp_mk(k, v, l, m37fp_rotR(r)))
	}
	return m37fp_mk(k, v, l, r)
}

func m37fp_ins(t *m37fp_Node, k int, v []m37fp_Order) *m37fp_Node {
	if t == nil {
		return m37fp_mk(k, v, nil, nil)
	}
	if k < t.k {
		return m37fp_bal(t.k, t.v, m37fp_ins(t.l, k, v), t.r)
	}
	if k > t.k {
		return m37fp_bal(t.k, t.v, t.l, m37fp_ins(t.r, k, v))
	}
	return m37fp_mk(k, v, t.l, t.r)
}

func m37fp_lookup(t *m37fp_Node, k int) ([]m37fp_Order, bool) {
	for t != nil {
		if k < t.k {
			t = t.l
		} else if k > t.k {
			t = t.r
		} else {
			return t.v, true
		}
	}
	return nil, false
}

func m37fp_popMin(t *m37fp_Node) (int, []m37fp_Order, *m37fp_Node) {
	if t.l == nil {
		return t.k, t.v, t.r
	}
	mk0, mv0, nl := m37fp_popMin(t.l)
	return mk0, mv0, m37fp_bal(t.k, t.v, nl, t.r)
}

func m37fp_del(t *m37fp_Node, k int) *m37fp_Node {
	if t == nil {
		return nil
	}
	if k < t.k {
		return m37fp_bal(t.k, t.v, m37fp_del(t.l, k), t.r)
	}
	if k > t.k {
		return m37fp_bal(t.k, t.v, t.l, m37fp_del(t.r, k))
	}
	if t.l == nil {
		return t.r
	}
	if t.r == nil {
		return t.l
	}
	mk0, mv0, nr := m37fp_popMin(t.r)
	return m37fp_bal(mk0, mv0, t.l, nr)
}

func m37fp_findMin(t *m37fp_Node) (int, []m37fp_Order, bool) {
	if t == nil {
		return 0, nil, false
	}
	for t.l != nil {
		t = t.l
	}
	return t.k, t.v, true
}

func m37fp_findMax(t *m37fp_Node) (int, []m37fp_Order, bool) {
	if t == nil {
		return 0, nil, false
	}
	for t.r != nil {
		t = t.r
	}
	return t.k, t.v, true
}

func m37fp_countOrders(t *m37fp_Node) int {
	if t == nil {
		return 0
	}
	return m37fp_countOrders(t.l) + len(t.v) + m37fp_countOrders(t.r)
}

type m37fp_Book struct {
	bids     *m37fp_Node
	asks     *m37fp_Node
	volume   int
	turnover int
}

func m37fp_addLevel(price int, ord m37fp_Order, m *m37fp_Node) *m37fp_Node {
	if xs, ok := m37fp_lookup(m, price); ok {
		nxt := make([]m37fp_Order, len(xs)+1)
		copy(nxt, xs)
		nxt[len(xs)] = ord
		return m37fp_ins(m, price, nxt)
	}
	return m37fp_ins(m, price, []m37fp_Order{ord})
}

func m37fp_matchLevel(qty0 int, queue []m37fp_Order) (int, []m37fp_Order, int) {
	rem := qty0
	filled := 0
	var kept []m37fp_Order
	for _, o := range queue {
		if rem <= 0 {
			kept = append(kept, o)
		} else if o.qty <= rem {
			rem -= o.qty
			filled += o.qty
		} else {
			filled += rem
			o2 := o
			o2.qty -= rem
			rem = 0
			kept = append(kept, o2)
		}
	}
	return rem, kept, filled
}

func m37fp_matchBuy(ord m37fp_Order, bk m37fp_Book) m37fp_Book {
	for ord.qty > 0 {
		askPrice, queue, ok := m37fp_findMin(bk.asks)
		if !ok || askPrice > ord.price {
			bk.bids = m37fp_addLevel(ord.price, ord, bk.bids)
			return bk
		}
		rem, rest, filled := m37fp_matchLevel(ord.qty, queue)
		if len(rest) == 0 {
			bk.asks = m37fp_del(bk.asks, askPrice)
		} else {
			bk.asks = m37fp_ins(bk.asks, askPrice, rest)
		}
		bk.volume = (bk.volume + filled) % 1000003
		bk.turnover = (bk.turnover + filled*askPrice) % 1000003
		ord.qty = rem
	}
	return bk
}

func m37fp_matchSell(ord m37fp_Order, bk m37fp_Book) m37fp_Book {
	for ord.qty > 0 {
		bidPrice, queue, ok := m37fp_findMax(bk.bids)
		if !ok || bidPrice < ord.price {
			bk.asks = m37fp_addLevel(ord.price, ord, bk.asks)
			return bk
		}
		rem, rest, filled := m37fp_matchLevel(ord.qty, queue)
		if len(rest) == 0 {
			bk.bids = m37fp_del(bk.bids, bidPrice)
		} else {
			bk.bids = m37fp_ins(bk.bids, bidPrice, rest)
		}
		bk.volume = (bk.volume + filled) % 1000003
		bk.turnover = (bk.turnover + filled*bidPrice) % 1000003
		ord.qty = rem
	}
	return bk
}

func m37fp_processOrder(bk m37fp_Book, ord m37fp_Order) m37fp_Book {
	if ord.side == m37fp_sideBuy {
		return m37fp_matchBuy(ord, bk)
	}
	return m37fp_matchSell(ord, bk)
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		orders := make([]m37fp_Order, n)
		for i := 0; i < n; i++ {
			side := uint8(m37fp_sideSell)
			if i%2 == 0 {
				side = m37fp_sideBuy
			}
			orders[i] = m37fp_Order{
				id:    i,
				side:  side,
				price: 95 + (i*17+3)%20,
				qty:   1 + (i*7+2)%15,
			}
		}
		return func(count int) int {
			bk := m37fp_Book{}
			for i := 0; i < count; i++ {
				bk = m37fp_processOrder(bk, orders[i])
			}
			bidCount := m37fp_countOrders(bk.bids)
			askCount := m37fp_countOrders(bk.asks)
			return (bk.turnover + bk.volume*7 + bidCount*13 + askCount*19) % 1000003
		}
	}
}
