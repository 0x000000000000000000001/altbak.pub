// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GraphWordLadderBfsFFICheatcode

func m19imp_hash4(s [4]byte) uint32 {
	h := uint32(2166136261)
	h ^= uint32(s[0])
	h *= 16777619
	h ^= uint32(s[1])
	h *= 16777619
	h ^= uint32(s[2])
	h *= 16777619
	h ^= uint32(s[3])
	h *= 16777619
	return h
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		alpha := [4]byte{'a', 'b', 'c', 'd'}
		words := make([][4]byte, 0, n)
		for i := 0; i < n; i++ {
			if (i*7+3)%10 < 7 || i == 0 || i == n-1 {
				words = append(words, [4]byte{
					alpha[(i/64)&3],
					alpha[(i/16)&3],
					alpha[(i/4)&3],
					alpha[i&3],
				})
			}
		}
		return func(count int) int {
			nw := len(words)
			if count > 0 && count < nw {
				nw = count
			}
			var htIdx [512]int
			for i := 0; i < 512; i++ {
				htIdx[i] = -1
			}
			var dist [256]int
			for i := 0; i < nw; i++ {
				dist[i] = -1
				slot := m19imp_hash4(words[i]) & 511
				for htIdx[slot] != -1 {
					slot = (slot + 1) & 511
				}
				htIdx[slot] = i
			}
			var q [256]int
			qh, qt := 0, 0
			dist[0] = 0
			q[qt] = 0
			qt++
			for qh < qt {
				u := q[qh]
				qh++
				cand := words[u]
				du := dist[u]
				for pos := 0; pos < 4; pos++ {
					orig := cand[pos]
					for c := 0; c < 4; c++ {
						if alpha[c] == orig {
							continue
						}
						cand[pos] = alpha[c]
						slot := m19imp_hash4(cand) & 511
						for htIdx[slot] != -1 {
							v := htIdx[slot]
							if words[v] == cand {
								if dist[v] < 0 {
									dist[v] = du + 1
									q[qt] = v
									qt++
								}
								break
							}
							slot = (slot + 1) & 511
						}
					}
					cand[pos] = orig
				}
			}
			total := 0
			for i := 0; i < nw; i++ {
				if dist[i] >= 0 {
					total = (total*31 + dist[i] + 1) % 1000003
				}
			}
			return total
		}
	}
}
