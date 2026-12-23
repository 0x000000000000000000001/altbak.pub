// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_CacheLru2000FFICheatcode

type m21imp_op struct {
	isPut bool
	k, v  int32
}

type m21imp_node struct {
	k, v       int32
	prev, next int16
}

func m21imp_hash(k int32) uint32 {
	x := uint32(k)
	x = ((x >> 16) ^ x) * 0x45d9f3b
	return (x >> 16) ^ x
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		ops := make([]m21imp_op, n)
		for i := 0; i < n; i++ {
			ops[i] = m21imp_op{
				isPut: i%3 == 0,
				k:     int32((i*37 + 13) % 192),
				v:     int32((i*11 + 5) % 997),
			}
		}
		return func(count int) int {
			var nodes [128]m21imp_node
			var htKey [512]int32
			var htNode [512]int16
			for i := range htNode {
				htNode[i] = -1
			}
			head, tail, sz := int16(-1), int16(-1), int16(0)
			acc := int64(0)
			for i := 0; i < count; i++ {
				op := ops[i]
				s := m21imp_hash(op.k) & 511
				found := int16(-1)
				firstTomb := -1
				for htNode[s] != -1 {
					if htNode[s] == -2 {
						if firstTomb < 0 {
							firstTomb = int(s)
						}
					} else if htKey[s] == op.k {
						found = htNode[s]
						break
					}
					s = (s + 1) & 511
				}
				if !op.isPut {
					if found < 0 {
						acc = (acc*3 + 1) % 1000003
						continue
					}
					acc = (acc*3 + int64(nodes[found].v)) % 1000003
					if found != head {
						p, nx := nodes[found].prev, nodes[found].next
						if p >= 0 {
							nodes[p].next = nx
						}
						if nx >= 0 {
							nodes[nx].prev = p
						}
						if found == tail {
							tail = p
						}
						nodes[found].prev = -1
						nodes[found].next = head
						if head >= 0 {
							nodes[head].prev = found
						}
						head = found
					}
				} else {
					if found >= 0 {
						nodes[found].v = op.v
						if found != head {
							p, nx := nodes[found].prev, nodes[found].next
							if p >= 0 {
								nodes[p].next = nx
							}
							if nx >= 0 {
								nodes[nx].prev = p
							}
							if found == tail {
								tail = p
							}
							nodes[found].prev = -1
							nodes[found].next = head
							if head >= 0 {
								nodes[head].prev = found
							}
							head = found
						}
					} else {
						var idx int16
						if sz < 128 {
							idx = sz
							sz++
						} else {
							idx = tail
							es := m21imp_hash(nodes[idx].k) & 511
							for htNode[es] != -1 {
								if htNode[es] == idx {
									htNode[es] = -2
									break
								}
								es = (es + 1) & 511
							}
							tail = nodes[idx].prev
							if tail >= 0 {
								nodes[tail].next = -1
							} else {
								head = -1
							}
						}
						nodes[idx] = m21imp_node{k: op.k, v: op.v, prev: -1, next: head}
						if head >= 0 {
							nodes[head].prev = idx
						} else {
							tail = idx
						}
						head = idx
						ins := s
						if firstTomb >= 0 {
							ins = uint32(firstTomb)
						}
						htKey[ins] = op.k
						htNode[ins] = idx
					}
				}
			}
			return int(acc)
		}
	}
}
