// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TextLz77Rle1000FFICheatcode

type m35imp_Tok struct {
	isMatch uint8
	a       int16
	b       int16
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int32, n)
		for i := 0; i < n; i++ {
			blk := i % 32
			if blk < 16 {
				input[i] = int32(65 + blk%6)
			} else {
				input[i] = int32(65 + (i*7+blk)%12)
			}
		}
		return func(count int) int {
			var toksBuf [1000]m35imp_Tok
			var toks []m35imp_Tok
			if count <= len(toksBuf) {
				toks = toksBuf[:0]
			} else {
				toks = make([]m35imp_Tok, 0, count)
			}
			for pos := 0; pos < count; {
				start := 0
				if pos > 64 {
					start = pos - 64
				}
				bestDist, bestLen := 0, 0
				for cur := start; cur < pos; cur++ {
					l := 0
					for l < 18 && pos+l < count && input[cur+l] == input[pos+l] {
						l++
					}
					if l > bestLen {
						bestLen = l
						bestDist = pos - cur
					}
				}
				if bestLen >= 3 {
					toks = append(toks, m35imp_Tok{isMatch: 1, a: int16(bestDist), b: int16(bestLen)})
					pos += bestLen
				} else {
					toks = append(toks, m35imp_Tok{isMatch: 0, a: int16(input[pos])})
					pos++
				}
			}
			var outBuf [1000]int32
			var out []int32
			if count <= len(outBuf) {
				out = outBuf[:0]
			} else {
				out = make([]int32, 0, count)
			}
			for i := range toks {
				t := toks[i]
				if t.isMatch == 0 {
					out = append(out, int32(t.a))
				} else {
					dist := int(t.a)
					ln := int(t.b)
					for k := 0; k < ln; k++ {
						out = append(out, out[len(out)-dist])
					}
				}
			}
			ck := 0
			for i := range out {
				ck = (ck*31 + int(out[i])) % 1000003
			}
			return (len(toks)*17 + ck) % 1000003
		}
	}
}
