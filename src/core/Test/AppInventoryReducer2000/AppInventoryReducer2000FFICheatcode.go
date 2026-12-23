// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AppInventoryReducer2000FFICheatcode

import (
	"strconv"
)

const (
	m36imp_actAdd     = 0
	m36imp_actRestock = 1
	m36imp_actSell    = 2
	m36imp_actReserve = 3
	m36imp_actRelease = 4
	m36imp_actReprice = 5
	m36imp_actMove    = 6
	m36imp_actRename  = 7
	m36imp_actDisc    = 8
	m36imp_actAudit   = 9
)

type m36imp_Act struct {
	tag uint8
	a   int32
	b   int32
	c   int32
	d   int32
	s   string
}

type m36imp_Item struct {
	used     bool
	sku      int32
	qty      int32
	reserved int32
	price    int32
	bin      int32
	cat      int32
	name     string
}

func m36imp_hashI32(k int32) uint32 {
	x := uint32(k)
	x = ((x >> 16) ^ x) * 0x45d9f3b
	return (x >> 16) ^ x
}

func m36imp_find(ht *[256]m36imp_Item, sku int32) uint32 {
	s := m36imp_hashI32(sku) & 255
	for ht[s].used && ht[s].sku != sku {
		s = (s + 1) & 255
	}
	return s
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		acts := make([]m36imp_Act, n)
		for i := 0; i < n; i++ {
			if i < 64 {
				acts[i] = m36imp_Act{
					tag: m36imp_actAdd,
					a:   int32(i),
					b:   int32(100 + (i*37)%900),
					c:   int32(i % 6),
					d:   int32(i % 16),
					s:   "sku_" + strconv.Itoa(i),
				}
			} else {
				sku := int32((i*23 + 7) % 64)
				switch i % 10 {
				case 0:
					acts[i] = m36imp_Act{tag: m36imp_actRestock, a: sku, b: int32(1 + i%12)}
				case 1:
					acts[i] = m36imp_Act{tag: m36imp_actSell, a: sku, b: int32(1 + i%7)}
				case 2:
					acts[i] = m36imp_Act{tag: m36imp_actReserve, a: sku, b: int32(1 + i%5)}
				case 3:
					acts[i] = m36imp_Act{tag: m36imp_actRelease, a: sku, b: int32(1 + i%4)}
				case 4:
					acts[i] = m36imp_Act{tag: m36imp_actReprice, a: sku, b: int32(120 + (i*19)%800)}
				case 5:
					acts[i] = m36imp_Act{tag: m36imp_actMove, a: sku, b: int32((i * 5) % 16)}
				case 6:
					acts[i] = m36imp_Act{tag: m36imp_actRename, a: sku, s: "rn_" + strconv.Itoa(i%31)}
				case 7:
					acts[i] = m36imp_Act{tag: m36imp_actSell, a: sku, b: 2}
				case 8:
					if i%40 == 8 {
						acts[i] = m36imp_Act{tag: m36imp_actDisc, a: int32(i % 6), b: 5}
					} else {
						acts[i] = m36imp_Act{tag: m36imp_actRestock, a: sku, b: 3}
					}
				default:
					acts[i] = m36imp_Act{tag: m36imp_actAudit, a: int32(i % 97)}
				}
			}
		}
		return func(count int) int {
			var ht [256]m36imp_Item
			itemCount := 0
			rev, aud := 0, 0
			for i := 0; i < count; i++ {
				act := acts[i]
				switch act.tag {
				case m36imp_actAdd:
					slot := m36imp_find(&ht, act.a)
					if !ht[slot].used {
						itemCount++
					}
					ht[slot] = m36imp_Item{
						used:     true,
						sku:      act.a,
						qty:      10,
						reserved: 0,
						price:    act.b,
						bin:      act.d,
						cat:      act.c,
						name:     act.s,
					}
				case m36imp_actRestock:
					slot := m36imp_find(&ht, act.a)
					if ht[slot].used {
						ht[slot].qty += act.b
					}
				case m36imp_actSell:
					slot := m36imp_find(&ht, act.a)
					if ht[slot].used {
						avail := ht[slot].qty - ht[slot].reserved
						sold := act.b
						if avail < sold {
							sold = avail
						}
						if sold > 0 {
							ht[slot].qty -= sold
							rev = (rev + int(sold)*int(ht[slot].price)) % 1000003
						}
					}
				case m36imp_actReserve:
					slot := m36imp_find(&ht, act.a)
					if ht[slot].used {
						av := ht[slot].qty - ht[slot].reserved
						if act.b < av {
							av = act.b
						}
						ht[slot].reserved += av
					}
				case m36imp_actRelease:
					slot := m36imp_find(&ht, act.a)
					if ht[slot].used {
						r := ht[slot].reserved
						if act.b < r {
							r = act.b
						}
						ht[slot].reserved -= r
					}
				case m36imp_actReprice:
					slot := m36imp_find(&ht, act.a)
					if ht[slot].used {
						ht[slot].price = act.b
					}
				case m36imp_actMove:
					slot := m36imp_find(&ht, act.a)
					if ht[slot].used {
						ht[slot].bin = act.b
					}
				case m36imp_actRename:
					slot := m36imp_find(&ht, act.a)
					if ht[slot].used {
						ht[slot].name = act.s
					}
				case m36imp_actDisc:
					for k := 0; k < 256; k++ {
						if ht[k].used && ht[k].cat == act.a {
							np := (ht[k].price * (100 - act.b)) / 100
							if np < 10 {
								np = 10
							}
							ht[k].price = np
						}
					}
				case m36imp_actAudit:
					aud = (aud + int(act.a) + itemCount) % 1000003
				}
			}
			var listBuf [128]m36imp_Item
			list := listBuf[:0]
			for k := 0; k < 256; k++ {
				if ht[k].used {
					list = append(list, ht[k])
				}
			}
			for i := 1; i < len(list); i++ {
				cur := list[i]
				j := i - 1
				for j >= 0 && list[j].sku > cur.sku {
					list[j+1] = list[j]
					j--
				}
				list[j+1] = cur
			}
			sh := 0
			for k := range list {
				it := &list[k]
				sh = (sh*7 + int(it.qty)*3 + int(it.reserved) + int(it.price) + int(it.bin)) % 1000003
			}
			return (rev + aud*13 + sh) % 1000003
		}
	}
}
