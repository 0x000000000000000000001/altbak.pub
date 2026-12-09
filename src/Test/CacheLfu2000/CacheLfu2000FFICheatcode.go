// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_CacheLfu2000FFICheatcode

type m22imp_op struct {
	isPut bool
	k, v  int32
}

type m22imp_item struct {
	k, v, freq, tick int32
	slot             uint16
}

func m22imp_hash(k int32) uint32 {
	x := uint32(k)
	x = ((x >> 16) ^ x) * 0x45d9f3b
	return (x >> 16) ^ x
}

func m22imp_less(a, b m22imp_item) bool {
	return a.freq < b.freq || (a.freq == b.freq && a.tick < b.tick)
}

func m22imp_siftDown(items *[128]m22imp_item, htPos *[512]int16, sz, start int) {
	i := start
	for {
		l := i*2 + 1
		if l >= sz {
			break
		}
		s := l
		if l+1 < sz && m22imp_less(items[l+1], items[l]) {
			s = l + 1
		}
		if m22imp_less(items[s], items[i]) {
			items[i], items[s] = items[s], items[i]
			htPos[items[i].slot] = int16(i)
			htPos[items[s].slot] = int16(s)
			i = s
		} else {
			break
		}
	}
}

func m22imp_siftUp(items *[128]m22imp_item, htPos *[512]int16, start int) {
	i := start
	for i > 0 {
		p := (i - 1) >> 1
		if m22imp_less(items[i], items[p]) {
			items[i], items[p] = items[p], items[i]
			htPos[items[i].slot] = int16(i)
			htPos[items[p].slot] = int16(p)
			i = p
		} else {
			break
		}
	}
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		ops := make([]m22imp_op, n)
		for i := 0; i < n; i++ {
			ops[i] = m22imp_op{
				isPut: i%3 == 0,
				k:     int32((i*29 + 7) % 180),
				v:     int32((i*13 + 3) % 997),
			}
		}
		return func(count int) int {
			var items [128]m22imp_item
			var htKey [512]int32
			var htPos [512]int16
			for i := range htPos {
				htPos[i] = -1
			}
			sz := 0
			clk := int32(0)
			acc := int64(0)
			for i := 0; i < count; i++ {
				op := ops[i]
				s := m22imp_hash(op.k) & 511
				found := -1
				firstTomb := -1
				for htPos[s] != -1 {
					if htPos[s] == -2 {
						if firstTomb < 0 {
							firstTomb = int(s)
						}
					} else if htKey[s] == op.k {
						found = int(htPos[s])
						break
					}
					s = (s + 1) & 511
				}
				if !op.isPut {
					if found < 0 {
						acc = (acc*5 + 1) % 1000003
						continue
					}
					acc = (acc*5 + int64(items[found].v)) % 1000003
					clk++
					items[found].freq++
					items[found].tick = clk
					m22imp_siftDown(&items, &htPos, sz, found)
				} else {
					clk++
					if found >= 0 {
						items[found].v = op.v
						items[found].freq++
						items[found].tick = clk
						m22imp_siftDown(&items, &htPos, sz, found)
					} else {
						ins := s
						if firstTomb >= 0 {
							ins = uint32(firstTomb)
						}
						if sz >= 128 {
							htPos[items[0].slot] = -2
							items[0] = m22imp_item{k: op.k, v: op.v, freq: 1, tick: clk, slot: uint16(ins)}
							htKey[ins] = op.k
							htPos[ins] = 0
							m22imp_siftDown(&items, &htPos, sz, 0)
						} else {
							idx := sz
							sz++
							items[idx] = m22imp_item{k: op.k, v: op.v, freq: 1, tick: clk, slot: uint16(ins)}
							htKey[ins] = op.k
							htPos[ins] = int16(idx)
							m22imp_siftUp(&items, &htPos, idx)
						}
					}
				}
			}
			return int(acc)
		}
	}
}
