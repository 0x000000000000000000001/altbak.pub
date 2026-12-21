// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AppSalesJoin1000FFICheatcode

type m39imp_Prod struct {
	id    int32
	cat   int32
	price int32
	cost  int32
}

type m39imp_Sale struct {
	prodId int32
	region int32
	qty    int32
}

type m39imp_Grp struct {
	used   bool
	region int32
	cat    int32
	rev    int32
	prof   int32
	units  int32
}

func m39imp_hashI32(k int32) uint32 {
	x := uint32(k)
	x = ((x >> 16) ^ x) * 0x45d9f3b
	return (x >> 16) ^ x
}

func m39imp_lessGrp(a, b m39imp_Grp) bool {
	if a.prof != b.prof {
		return a.prof > b.prof
	}
	if a.region != b.region {
		return a.region < b.region
	}
	return a.cat < b.cat
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		prods := make([]m39imp_Prod, 100)
		for i := 0; i < 100; i++ {
			c := 20 + (i*19+5)%180
			prods[i] = m39imp_Prod{
				id:    int32(i),
				cat:   int32(i % 10),
				price: int32(c + 10 + (i*13)%90),
				cost:  int32(c),
			}
		}
		sales := make([]m39imp_Sale, n)
		for i := 0; i < n; i++ {
			sales[i] = m39imp_Sale{
				prodId: int32((i*37 + 11) % 120),
				region: int32((i*7 + 3) % 8),
				qty:    int32(1 + (i*5)%12),
			}
		}
		return func(count int) int {
			var pht [256]int
			for i := range pht {
				pht[i] = -1
			}
			for i := range prods {
				s := m39imp_hashI32(prods[i].id) & 255
				for pht[s] != -1 {
					s = (s + 1) & 255
				}
				pht[s] = i
			}
			var ght [256]m39imp_Grp
			for i := 0; i < count; i++ {
				sa := sales[i]
				ps := m39imp_hashI32(sa.prodId) & 255
				pi := -1
				for pht[ps] != -1 {
					if prods[pht[ps]].id == sa.prodId {
						pi = pht[ps]
						break
					}
					ps = (ps + 1) & 255
				}
				if pi < 0 {
					continue
				}
				p := prods[pi]
				gs := m39imp_hashI32(sa.region*1000+p.cat) & 255
				for ght[gs].used && (ght[gs].region != sa.region || ght[gs].cat != p.cat) {
					gs = (gs + 1) & 255
				}
				if !ght[gs].used {
					ght[gs] = m39imp_Grp{used: true, region: sa.region, cat: p.cat}
				}
				ght[gs].rev += sa.qty * p.price
				ght[gs].prof += sa.qty * (p.price - p.cost)
				ght[gs].units += sa.qty
			}
			var listBuf [128]m39imp_Grp
			list := listBuf[:0]
			for i := 0; i < 256; i++ {
				if ght[i].used {
					list = append(list, ght[i])
				}
			}
			for i := 1; i < len(list); i++ {
				cur := list[i]
				j := i - 1
				for j >= 0 && m39imp_lessGrp(cur, list[j]) {
					list[j+1] = list[j]
					j--
				}
				list[j+1] = cur
			}
			acc := 0
			for i := range list {
				g := &list[i]
				acc = (acc*31 + int(g.rev) + int(g.prof)*3 + int(g.units)) % 1000003
			}
			return acc
		}
	}
}
