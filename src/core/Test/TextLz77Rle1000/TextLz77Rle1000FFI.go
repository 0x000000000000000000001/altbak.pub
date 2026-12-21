// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TextLz77Rle1000FFI

type m35fp_Token interface{ m35fp_isToken() }
type m35fp_Literal struct{ b int }
type m35fp_Match struct {
	dist int
	len  int
}

func (*m35fp_Literal) m35fp_isToken() {}
func (*m35fp_Match) m35fp_isToken()   {}

func m35fp_matchLen(input []int, p1, p2, n int) int {
	acc := 0
	for acc < 18 && p2+acc < n && input[p1+acc] == input[p2+acc] {
		acc++
	}
	return acc
}

func m35fp_compress(input []int) []m35fp_Token {
	n := len(input)
	var out []m35fp_Token
	for pos := 0; pos < n; {
		winStart := pos - 64
		if winStart < 0 {
			winStart = 0
		}
		bestDist, bestLen := 0, 0
		for cur := winStart; cur < pos; cur++ {
			l := m35fp_matchLen(input, cur, pos, n)
			if l > bestLen {
				bestDist = pos - cur
				bestLen = l
			}
		}
		if bestLen >= 3 {
			out = append(out, &m35fp_Match{dist: bestDist, len: bestLen})
			pos += bestLen
		} else {
			out = append(out, &m35fp_Literal{b: input[pos]})
			pos++
		}
	}
	return out
}

func m35fp_decompress(tokens []m35fp_Token) []int {
	var out []int
	for _, tok := range tokens {
		switch t := tok.(type) {
		case *m35fp_Literal:
			out = append(out, t.b)
		case *m35fp_Match:
			for k := 0; k < t.len; k++ {
				out = append(out, out[len(out)-t.dist])
			}
		}
	}
	return out
}

func m35fp_checksum(xs []int) int {
	acc := 0
	for _, x := range xs {
		acc = (acc*31 + x) % 1000003
	}
	return acc
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, n)
		for i := 0; i < n; i++ {
			blk := i % 32
			if blk < 16 {
				input[i] = 65 + blk%6
			} else {
				input[i] = 65 + (i*7+blk)%12
			}
		}
		return func(count int) int {
			toks := m35fp_compress(input[:count])
			rt := m35fp_decompress(toks)
			return (len(toks)*17 + m35fp_checksum(rt)) % 1000003
		}
	}
}
