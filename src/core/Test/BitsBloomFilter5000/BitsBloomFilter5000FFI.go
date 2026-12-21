// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_BitsBloomFilter5000FFI

type m24fp_qState struct {
	i, hits int
}

func m24fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m24fp_runST(f func() int) int { return f() }

func m24fp_peekOr(idx int, arr []int) int {
	if idx >= 0 && idx < len(arr) {
		return arr[idx]
	}
	return 0
}

func m24fp_poke(idx, val int, arr []int) {
	if idx >= 0 && idx < len(arr) {
		arr[idx] = val
	}
}

func m24fp_h1(x int) int {
	v := int(int32(x*26543+17) ^ int32(uint32(x)>>4))
	return m24fp_mod(v, 16384)
}

func m24fp_h2(x int) int {
	v := int(int32(x*15973+97) ^ int32(uint32(x)>>6))
	return m24fp_mod(v, 16384)
}

func m24fp_h3(x int) int {
	v := int(int32(x*31337+53) ^ int32(uint32(x)>>3))
	return m24fp_mod(v, 16384)
}

func m24fp_setBit(pos int, words []int) {
	wIdx := int(uint32(pos) >> 4)
	mask := 1 << (pos & 15)
	cur := m24fp_peekOr(wIdx, words)
	m24fp_poke(wIdx, cur|mask, words)
}

func m24fp_getBit(pos int, words []int) bool {
	wIdx := int(uint32(pos) >> 4)
	mask := 1 << (pos & 15)
	cur := m24fp_peekOr(wIdx, words)
	return (cur & mask) != 0
}

func m24fp_queryStep(limit int, words []int, st m24fp_qState) (m24fp_qState, int, bool) {
	if st.i >= limit {
		return st, st.hits, true
	}
	b1 := m24fp_getBit(m24fp_h1(st.i), words)
	b2 := false
	if b1 {
		b2 = m24fp_getBit(m24fp_h2(st.i), words)
	}
	b3 := false
	if b2 {
		b3 = m24fp_getBit(m24fp_h3(st.i), words)
	}
	hits := st.hits
	if b3 {
		hits++
	}
	return m24fp_qState{i: st.i + 1, hits: hits}, 0, false
}

func m24fp_runBloom(n int) int {
	return m24fp_runST(func() int {
		words := make([]int, 1024)
		for i := 0; i < n; i++ {
			key := i * 2
			m24fp_setBit(m24fp_h1(key), words)
			m24fp_setBit(m24fp_h2(key), words)
			m24fp_setBit(m24fp_h3(key), words)
		}
		limit := n * 2
		st := m24fp_qState{i: 0, hits: 0}
		for {
			next, doneVal, done := m24fp_queryStep(limit, words, st)
			if done {
				return doneVal
			}
			st = next
		}
	})
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			return m24fp_runBloom(count)
		}
	}
}
