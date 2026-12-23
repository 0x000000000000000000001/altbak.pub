// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TextCsvReport500FFICheatcode

import (
	"strconv"
)

type m33imp_CatStats struct {
	cat   string
	count int32
	total int32
	max   int32
}

func m33imp_mkCsv(n int) string {
	cats := [8]string{"books", "food", "tech", "home", "music", "games", "tools", "sport"}
	buf := make([]byte, 0, n*48)
	for i := 0; i < n; i++ {
		if i > 0 {
			buf = append(buf, '\n')
		}
		qty := 1 + (i*3)%9
		price := 100 + (i*47+19)%900
		buf = strconv.AppendInt(buf, int64(i), 10)
		buf = append(buf, ',')
		buf = append(buf, cats[i%8]...)
		buf = append(buf, ',')
		buf = strconv.AppendInt(buf, int64(qty), 10)
		buf = append(buf, ',')
		buf = strconv.AppendInt(buf, int64(price), 10)
		buf = append(buf, ',')
		if i%5 == 0 {
			buf = append(buf, `"item, `...)
			buf = strconv.AppendInt(buf, int64(i), 10)
			buf = append(buf, '"')
		} else {
			buf = append(buf, "item_"...)
			buf = strconv.AppendInt(buf, int64(i), 10)
		}
	}
	return string(buf)
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		csv := m33imp_mkCsv(n)
		return func(_ int) int {
			var statsBuf [16]m33imp_CatStats
			stats := statsBuf[:0]
			p := 0
			slen := len(csv)
			for p < slen {
				// field 0: id
				for p < slen && csv[p] != ',' && csv[p] != '\n' {
					p++
				}
				if p < slen && csv[p] == ',' {
					p++
				}
				// field 1: cat
				cs := p
				for p < slen && csv[p] != ',' && csv[p] != '\n' {
					p++
				}
				cat := csv[cs:p]
				if p < slen && csv[p] == ',' {
					p++
				}
				// field 2: qty
				var qty int32
				for p < slen && csv[p] >= '0' && csv[p] <= '9' {
					qty = qty*10 + int32(csv[p]-'0')
					p++
				}
				for p < slen && csv[p] != ',' && csv[p] != '\n' {
					p++
				}
				if p < slen && csv[p] == ',' {
					p++
				}
				// field 3: price
				var price int32
				for p < slen && csv[p] >= '0' && csv[p] <= '9' {
					price = price*10 + int32(csv[p]-'0')
					p++
				}
				for p < slen && csv[p] != '\n' {
					p++
				}
				if p < slen && csv[p] == '\n' {
					p++
				}
				if len(cat) == 0 {
					continue
				}
				amt := qty * price
				found := -1
				for k := range stats {
					if stats[k].cat == cat {
						found = k
						break
					}
				}
				if found >= 0 {
					stats[found].count++
					stats[found].total += amt
					if amt > stats[found].max {
						stats[found].max = amt
					}
				} else {
					stats = append(stats, m33imp_CatStats{cat: cat, count: 1, total: amt, max: amt})
				}
			}
			// Insertion sort by category name ascending
			for i := 1; i < len(stats); i++ {
				cur := stats[i]
				j := i - 1
				for j >= 0 && stats[j].cat > cur.cat {
					stats[j+1] = stats[j]
					j--
				}
				stats[j+1] = cur
			}
			acc := 0
			for k := range stats {
				acc = (acc*31 + int(stats[k].count)*7 + int(stats[k].total) + int(stats[k].max)) % 1000003
			}
			return acc
		}
	}
}
