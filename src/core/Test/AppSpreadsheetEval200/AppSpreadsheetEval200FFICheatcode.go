// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AppSpreadsheetEval200FFICheatcode

func m40imp_evalCell(idx int, vals []int32, done []bool) int32 {
	if done[idx] {
		return vals[idx]
	}
	var v int32
	if idx < 20 {
		v = int32(3 + (idx*11+5)%47)
	} else {
		switch idx % 5 {
		case 0:
			a := int64(m40imp_evalCell(idx-1, vals, done))
			b := (int64(m40imp_evalCell(idx-7, vals, done)) * 3) % 1000003
			v = int32((a + b) % 1000003)
		case 1:
			lo := 0
			if idx > 8 {
				lo = idx - 8
			}
			var s int64
			for k := lo; k < idx; k++ {
				s = (s + int64(m40imp_evalCell(k, vals, done))) % 1000003
			}
			v = int32(s)
		case 2:
			c := m40imp_evalCell(idx-3, vals, done)
			if (c & 1) == 0 {
				v = int32((int64(m40imp_evalCell(idx-2, vals, done)) + 11) % 1000003)
			} else {
				v = int32((int64(m40imp_evalCell(idx-5, vals, done)) * 2) % 1000003)
			}
		case 3:
			a := int64(m40imp_evalCell((idx*3)%idx, vals, done))
			b := (int64(m40imp_evalCell(idx-1, vals, done)) + 1) % 1000003
			v = int32((a * b) % 1000003)
		default:
			lo := 0
			if idx > 5 {
				lo = idx - 5
			}
			var s int64
			for k := lo; k < idx; k++ {
				s = (s + int64(m40imp_evalCell(k, vals, done))) % 1000003
			}
			v = int32((s + int64(m40imp_evalCell(idx-9, vals, done))) % 1000003)
		}
	}
	vals[idx] = v
	done[idx] = true
	return v
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			var valsBuf [200]int32
			var doneBuf [200]bool
			var vals []int32
			var done []bool
			if count <= len(valsBuf) {
				vals = valsBuf[:count]
				done = doneBuf[:count]
			} else {
				vals = make([]int32, count)
				done = make([]bool, count)
			}
			var acc int64
			for i := 0; i < count; i++ {
				acc = (acc*7 + int64(m40imp_evalCell(i, vals, done))) % 1000003
			}
			return int(acc)
		}
	}
}
