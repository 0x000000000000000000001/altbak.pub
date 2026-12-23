// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TextCsvReport500FFI

import (
	"strconv"
	"strings"
)

type m33fp_RowStats struct {
	count      int
	totalCents int
	maxCents   int
}

type m33fp_Node struct {
	k string
	v m33fp_RowStats
	h int
	l *m33fp_Node
	r *m33fp_Node
}

func m33fp_ht(t *m33fp_Node) int {
	if t == nil {
		return 0
	}
	return t.h
}

func m33fp_mk(k string, v m33fp_RowStats, l, r *m33fp_Node) *m33fp_Node {
	hl, hr := m33fp_ht(l), m33fp_ht(r)
	if hr > hl {
		hl = hr
	}
	return &m33fp_Node{k, v, hl + 1, l, r}
}

func m33fp_rotR(n *m33fp_Node) *m33fp_Node {
	l := n.l
	return m33fp_mk(l.k, l.v, l.l, m33fp_mk(n.k, n.v, l.r, n.r))
}

func m33fp_rotL(n *m33fp_Node) *m33fp_Node {
	r := n.r
	return m33fp_mk(r.k, r.v, m33fp_mk(n.k, n.v, n.l, r.l), r.r)
}

func m33fp_bal(k string, v m33fp_RowStats, l, r *m33fp_Node) *m33fp_Node {
	d := m33fp_ht(l) - m33fp_ht(r)
	if d > 1 {
		if m33fp_ht(l.l) >= m33fp_ht(l.r) {
			return m33fp_rotR(m33fp_mk(k, v, l, r))
		}
		return m33fp_rotR(m33fp_mk(k, v, m33fp_rotL(l), r))
	}
	if d < -1 {
		if m33fp_ht(r.r) >= m33fp_ht(r.l) {
			return m33fp_rotL(m33fp_mk(k, v, l, r))
		}
		return m33fp_rotL(m33fp_mk(k, v, l, m33fp_rotR(r)))
	}
	return m33fp_mk(k, v, l, r)
}

func m33fp_ins(t *m33fp_Node, k string, v m33fp_RowStats) *m33fp_Node {
	if t == nil {
		return m33fp_mk(k, v, nil, nil)
	}
	if k < t.k {
		return m33fp_bal(t.k, t.v, m33fp_ins(t.l, k, v), t.r)
	}
	if k > t.k {
		return m33fp_bal(t.k, t.v, t.l, m33fp_ins(t.r, k, v))
	}
	return m33fp_mk(k, v, t.l, t.r)
}

func m33fp_lookup(t *m33fp_Node, k string) (m33fp_RowStats, bool) {
	for t != nil {
		if k < t.k {
			t = t.l
		} else if k > t.k {
			t = t.r
		} else {
			return t.v, true
		}
	}
	return m33fp_RowStats{}, false
}

func m33fp_foldInOrder(t *m33fp_Node, acc int) int {
	if t == nil {
		return acc
	}
	acc = m33fp_foldInOrder(t.l, acc)
	acc = (acc*31 + t.v.count*7 + t.v.totalCents + t.v.maxCents) % 1000003
	return m33fp_foldInOrder(t.r, acc)
}

func m33fp_parseCsvFields(line string) []string {
	var acc []string
	var cur strings.Builder
	inQ := false
	n := len(line)
	for i := 0; i < n; {
		c := line[i]
		if c == '"' {
			if inQ && i+1 < n && line[i+1] == '"' {
				cur.WriteByte('"')
				i += 2
			} else {
				inQ = !inQ
				i++
			}
		} else if c == ',' && !inQ {
			acc = append(acc, cur.String())
			cur.Reset()
			i++
		} else {
			cur.WriteByte(c)
			i++
		}
	}
	acc = append(acc, cur.String())
	return acc
}

func m33fp_parseIntSimple(s string) int {
	acc := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			acc = acc*10 + int(c-'0')
		} else {
			break
		}
	}
	return acc
}

func m33fp_processCsv(text string) int {
	lines := strings.Split(text, "\n")
	var agg *m33fp_Node
	for _, line := range lines {
		cols := m33fp_parseCsvFields(line)
		cat := ""
		if len(cols) > 1 {
			cat = cols[1]
		}
		if len(cat) == 0 {
			continue
		}
		qtyStr := "0"
		if len(cols) > 2 {
			qtyStr = cols[2]
		}
		priceStr := "0"
		if len(cols) > 3 {
			priceStr = cols[3]
		}
		amt := m33fp_parseIntSimple(qtyStr) * m33fp_parseIntSimple(priceStr)
		if st, ok := m33fp_lookup(agg, cat); ok {
			mx := st.maxCents
			if amt > mx {
				mx = amt
			}
			agg = m33fp_ins(agg, cat, m33fp_RowStats{
				count:      st.count + 1,
				totalCents: st.totalCents + amt,
				maxCents:   mx,
			})
		} else {
			agg = m33fp_ins(agg, cat, m33fp_RowStats{
				count:      1,
				totalCents: amt,
				maxCents:   amt,
			})
		}
	}
	return m33fp_foldInOrder(agg, 0)
}

func m33fp_mkCsv(n int) string {
	cats := [8]string{"books", "food", "tech", "home", "music", "games", "tools", "sport"}
	lines := make([]string, n)
	for i := 0; i < n; i++ {
		cat := cats[i%8]
		qty := 1 + (i*3)%9
		price := 100 + (i*47+19)%900
		var note string
		if i%5 == 0 {
			note = `"item, ` + strconv.Itoa(i) + `"`
		} else {
			note = "item_" + strconv.Itoa(i)
		}
		lines[i] = strconv.Itoa(i) + "," + cat + "," + strconv.Itoa(qty) + "," + strconv.Itoa(price) + "," + note
	}
	return strings.Join(lines, "\n")
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		csv := m33fp_mkCsv(n)
		return func(_ int) int {
			return m33fp_processCsv(csv)
		}
	}
}
