// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_OpticsProfunctor2000FFICheatcode

type op2kcc_price struct {
	base    int
	tax     int
	discTag uint8
	discVal int
}

type op2kcc_item struct {
	sku   int
	qty   int
	price op2kcc_price
}

type op2kcc_order struct {
	id         int
	region     int
	priority   int
	hasPrimary bool
	primary    op2kcc_item
	itemCount  int
	items      [6]op2kcc_item
}

func op2kcc_mkItem(i int) op2kcc_item {
	tag := uint8(0)
	val := 0
	switch i % 3 {
	case 0:
		tag = 2
		val = 10 + i
	case 1:
		tag = 3
		val = 5 + i
	}
	return op2kcc_item{
		sku: 100 + i,
		qty: i%5 + 1,
		price: op2kcc_price{
			base:    50 + i*17,
			tax:     (i*7 + 3) % 41,
			discTag: tag,
			discVal: val,
		},
	}
}

func op2kcc_mkOrder() op2kcc_order {
	o := op2kcc_order{
		id:         42,
		region:     7,
		priority:   3,
		hasPrimary: true,
		primary:    op2kcc_mkItem(0),
		itemCount:  6,
	}
	for i := 0; i < 6; i++ {
		o.items[i] = op2kcc_mkItem(i + 1)
	}
	return o
}

func MakeAction(_ int) func() func(int) int {
	ord0 := op2kcc_mkOrder()
	return func() func(int) int {
		return func(n int) int {
			ord := ord0
			acc := 0
			var tmpTax [6]int
			for i := 0; i < n; i++ {
				ord.priority = (ord.priority + i*3 + 1) % 1009
				ord.region = (ord.priority + i) % 97
				if ord.hasPrimary {
					ord.primary.price.base = (ord.primary.price.base + ord.region + 7) % 1000003
					if ord.primary.price.discTag == 2 {
						ord.primary.price.discVal = (ord.primary.price.discVal + 5) % 251
					}
				}
				flatVal := 0
				if ord.hasPrimary && ord.primary.price.discTag == 2 {
					flatVal = ord.primary.price.discVal
				}
				for j := 0; j < ord.itemCount; j++ {
					ord.items[j].price.base = (ord.items[j].price.base + flatVal + 1) % 1000003
				}
				ok := true
				checkFail := (i & 15) == 15
				for j := 0; j < ord.itemCount; j++ {
					t := ord.items[j].price.tax
					if checkFail && t%5 == 0 {
						ok = false
						break
					}
					tmpTax[j] = (t + 1) % 503
				}
				if ok {
					for j := 0; j < ord.itemCount; j++ {
						ord.items[j].price.tax = tmpTax[j]
					}
				}
				baseSum := 0
				qtySum := 0
				for j := 0; j < ord.itemCount; j++ {
					baseSum += ord.items[j].price.base
					qtySum += ord.items[j].qty
				}
				pBase := 0
				if ord.hasPrimary {
					pBase = ord.primary.price.base
				}
				acc = (acc + baseSum + qtySum*3 + pBase + ord.priority + flatVal) % 1000003
			}
			return acc
		}
	}
}
