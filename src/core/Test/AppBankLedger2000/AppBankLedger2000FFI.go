// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AppBankLedger2000FFI

import (
	"strconv"
)

type m38fp_Tx interface{ m38fp_isTx() }
type m38fp_Deposit struct {
	acc string
	amt int
}
type m38fp_Withdraw struct {
	acc string
	amt int
}
type m38fp_Transfer struct {
	src string
	dst string
	amt int
}

func (*m38fp_Deposit) m38fp_isTx()  {}
func (*m38fp_Withdraw) m38fp_isTx() {}
func (*m38fp_Transfer) m38fp_isTx() {}

type m38fp_Node struct {
	k string
	v int
	h int
	l *m38fp_Node
	r *m38fp_Node
}

func m38fp_ht(t *m38fp_Node) int {
	if t == nil {
		return 0
	}
	return t.h
}

func m38fp_mk(k string, v int, l, r *m38fp_Node) *m38fp_Node {
	hl, hr := m38fp_ht(l), m38fp_ht(r)
	if hr > hl {
		hl = hr
	}
	return &m38fp_Node{k, v, hl + 1, l, r}
}

func m38fp_rotR(n *m38fp_Node) *m38fp_Node {
	l := n.l
	return m38fp_mk(l.k, l.v, l.l, m38fp_mk(n.k, n.v, l.r, n.r))
}

func m38fp_rotL(n *m38fp_Node) *m38fp_Node {
	r := n.r
	return m38fp_mk(r.k, r.v, m38fp_mk(n.k, n.v, n.l, r.l), r.r)
}

func m38fp_bal(k string, v int, l, r *m38fp_Node) *m38fp_Node {
	d := m38fp_ht(l) - m38fp_ht(r)
	if d > 1 {
		if m38fp_ht(l.l) >= m38fp_ht(l.r) {
			return m38fp_rotR(m38fp_mk(k, v, l, r))
		}
		return m38fp_rotR(m38fp_mk(k, v, m38fp_rotL(l), r))
	}
	if d < -1 {
		if m38fp_ht(r.r) >= m38fp_ht(r.l) {
			return m38fp_rotL(m38fp_mk(k, v, l, r))
		}
		return m38fp_rotL(m38fp_mk(k, v, l, m38fp_rotR(r)))
	}
	return m38fp_mk(k, v, l, r)
}

func m38fp_ins(t *m38fp_Node, k string, v int) *m38fp_Node {
	if t == nil {
		return m38fp_mk(k, v, nil, nil)
	}
	if k < t.k {
		return m38fp_bal(t.k, t.v, m38fp_ins(t.l, k, v), t.r)
	}
	if k > t.k {
		return m38fp_bal(t.k, t.v, t.l, m38fp_ins(t.r, k, v))
	}
	return m38fp_mk(k, v, t.l, t.r)
}

func m38fp_lookup(t *m38fp_Node, k string) int {
	for t != nil {
		if k < t.k {
			t = t.l
		} else if k > t.k {
			t = t.r
		} else {
			return t.v
		}
	}
	return 0
}

func m38fp_foldBalances(t *m38fp_Node, acc int) int {
	if t == nil {
		return acc
	}
	acc = m38fp_foldBalances(t.l, acc)
	acc = (acc*3 + t.v) % 1000003
	return m38fp_foldBalances(t.r, acc)
}

type m38fp_Ledger struct {
	balances *m38fp_Node
	rejected int
	fees     int
}

func m38fp_applyTx(st m38fp_Ledger, tx m38fp_Tx) m38fp_Ledger {
	switch t := tx.(type) {
	case *m38fp_Deposit:
		cur := m38fp_lookup(st.balances, t.acc)
		st.balances = m38fp_ins(st.balances, t.acc, cur+t.amt)
		return st
	case *m38fp_Withdraw:
		cur := m38fp_lookup(st.balances, t.acc)
		if cur < t.amt {
			st.rejected++
			return st
		}
		st.balances = m38fp_ins(st.balances, t.acc, cur-t.amt)
		return st
	case *m38fp_Transfer:
		fee := t.amt / 50
		if fee < 1 {
			fee = 1
		}
		curSrc := m38fp_lookup(st.balances, t.src)
		if t.src == t.dst || curSrc < t.amt+fee {
			st.rejected++
			return st
		}
		curDst := m38fp_lookup(st.balances, t.dst)
		b1 := m38fp_ins(st.balances, t.src, curSrc-t.amt-fee)
		b2 := m38fp_ins(b1, t.dst, curDst+t.amt)
		st.balances = b2
		st.fees = (st.fees + fee) % 1000003
		return st
	}
	return st
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		accts := make([]string, 64)
		for i := 0; i < 64; i++ {
			accts[i] = "acct_" + strconv.Itoa(i)
		}
		txs := make([]m38fp_Tx, n)
		for i := 0; i < n; i++ {
			if i < 64 {
				txs[i] = &m38fp_Deposit{acc: accts[i], amt: 500 + (i*37)%500}
			} else {
				switch i % 5 {
				case 0:
					txs[i] = &m38fp_Deposit{acc: accts[(i*7)%64], amt: 50 + (i*13)%200}
				case 1:
					txs[i] = &m38fp_Withdraw{acc: accts[(i*11)%64], amt: 30 + (i*17)%300}
				default:
					txs[i] = &m38fp_Transfer{
						src: accts[(i*13+3)%64],
						dst: accts[(i*29+7)%64],
						amt: 20 + (i*19)%180,
					}
				}
			}
		}
		return func(count int) int {
			st := m38fp_Ledger{}
			for i := 0; i < count; i++ {
				st = m38fp_applyTx(st, txs[i])
			}
			balSum := m38fp_foldBalances(st.balances, 0)
			return (balSum + st.fees*7 + st.rejected*19) % 1000003
		}
	}
}
