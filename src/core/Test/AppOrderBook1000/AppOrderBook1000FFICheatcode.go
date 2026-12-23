// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AppOrderBook1000FFICheatcode

type m37imp_Order struct {
	isBuy bool
	price int32
	qty   int32
}

type m37imp_PriceLvl struct {
	price int32
	q     []int32
	h     int
}

func m37imp_findOrInsert(arr []m37imp_PriceLvl, price int32) ([]m37imp_PriceLvl, int) {
	lo, hi := 0, len(arr)
	for lo < hi {
		m := (lo + hi) >> 1
		if arr[m].price < price {
			lo = m + 1
		} else {
			hi = m
		}
	}
	if lo < len(arr) && arr[lo].price == price {
		return arr, lo
	}
	arr = append(arr, m37imp_PriceLvl{})
	copy(arr[lo+1:], arr[lo:])
	arr[lo] = m37imp_PriceLvl{price: price, q: make([]int32, 0, 16), h: 0}
	return arr, lo
}

func m37imp_remove(arr []m37imp_PriceLvl, idx int) []m37imp_PriceLvl {
	copy(arr[idx:], arr[idx+1:])
	arr[len(arr)-1] = m37imp_PriceLvl{}
	return arr[:len(arr)-1]
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		orders := make([]m37imp_Order, n)
		for i := 0; i < n; i++ {
			orders[i] = m37imp_Order{
				isBuy: i%2 == 0,
				price: int32(95 + (i*17+3)%20),
				qty:   int32(1 + (i*7+2)%15),
			}
		}
		return func(count int) int {
			var bidsBuf [64]m37imp_PriceLvl
			var asksBuf [64]m37imp_PriceLvl
			bids := bidsBuf[:0]
			asks := asksBuf[:0]
			vol, turn := 0, 0
			for i := 0; i < count; i++ {
				o := orders[i]
				rem := o.qty
				if o.isBuy {
					for rem > 0 && len(asks) > 0 && asks[0].price <= o.price {
						ap := int(asks[0].price)
						filled := int32(0)
						lv := &asks[0]
						for rem > 0 && lv.h < len(lv.q) {
							q := lv.q[lv.h]
							if q <= rem {
								rem -= q
								filled += q
								lv.h++
							} else {
								lv.q[lv.h] -= rem
								filled += rem
								rem = 0
							}
						}
						if lv.h >= len(lv.q) {
							asks = m37imp_remove(asks, 0)
						}
						vol = (vol + int(filled)) % 1000003
						turn = (turn + int(filled)*ap) % 1000003
					}
					if rem > 0 {
						var idx int
						bids, idx = m37imp_findOrInsert(bids, o.price)
						bids[idx].q = append(bids[idx].q, rem)
					}
				} else {
					for rem > 0 && len(bids) > 0 && bids[len(bids)-1].price >= o.price {
						top := len(bids) - 1
						bp := int(bids[top].price)
						filled := int32(0)
						lv := &bids[top]
						for rem > 0 && lv.h < len(lv.q) {
							q := lv.q[lv.h]
							if q <= rem {
								rem -= q
								filled += q
								lv.h++
							} else {
								lv.q[lv.h] -= rem
								filled += rem
								rem = 0
							}
						}
						if lv.h >= len(lv.q) {
							bids = m37imp_remove(bids, top)
						}
						vol = (vol + int(filled)) % 1000003
						turn = (turn + int(filled)*bp) % 1000003
					}
					if rem > 0 {
						var idx int
						asks, idx = m37imp_findOrInsert(asks, o.price)
						asks[idx].q = append(asks[idx].q, rem)
					}
				}
			}
			bc, ac := 0, 0
			for k := range bids {
				bc += len(bids[k].q) - bids[k].h
			}
			for k := range asks {
				ac += len(asks[k].q) - asks[k].h
			}
			return (turn + vol*7 + bc*13 + ac*19) % 1000003
		}
	}
}
