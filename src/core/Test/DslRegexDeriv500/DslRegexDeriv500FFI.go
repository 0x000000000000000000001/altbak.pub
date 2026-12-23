// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_DslRegexDeriv500FFI

type m09fp_tag uint8

const (
	m09fp_empty m09fp_tag = iota
	m09fp_eps
	m09fp_lit
	m09fp_alt
	m09fp_seq
	m09fp_star
)

type m09fp_regex struct {
	tag m09fp_tag
	ch  byte
	a   *m09fp_regex
	b   *m09fp_regex
}

func m09fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m09fp_eq(x, y *m09fp_regex) bool {
	if x.tag != y.tag {
		return false
	}
	switch x.tag {
	case m09fp_empty, m09fp_eps:
		return true
	case m09fp_lit:
		return x.ch == y.ch
	case m09fp_star:
		return m09fp_eq(x.a, y.a)
	default:
		return m09fp_eq(x.a, y.a) && m09fp_eq(x.b, y.b)
	}
}

func m09fp_nullable(r *m09fp_regex) bool {
	switch r.tag {
	case m09fp_empty, m09fp_lit:
		return false
	case m09fp_eps, m09fp_star:
		return true
	case m09fp_alt:
		return m09fp_nullable(r.a) || m09fp_nullable(r.b)
	default:
		return m09fp_nullable(r.a) && m09fp_nullable(r.b)
	}
}

func m09fp_mkAlt(a, b *m09fp_regex) *m09fp_regex {
	if a.tag == m09fp_empty {
		return b
	}
	if b.tag == m09fp_empty {
		return a
	}
	if m09fp_eq(a, b) {
		return a
	}
	return &m09fp_regex{tag: m09fp_alt, a: a, b: b}
}

func m09fp_mkSeq(a, b *m09fp_regex) *m09fp_regex {
	if a.tag == m09fp_empty || b.tag == m09fp_empty {
		return &m09fp_regex{tag: m09fp_empty}
	}
	if a.tag == m09fp_eps {
		return b
	}
	if b.tag == m09fp_eps {
		return a
	}
	return &m09fp_regex{tag: m09fp_seq, a: a, b: b}
}

func m09fp_deriv(c byte, r *m09fp_regex) *m09fp_regex {
	switch r.tag {
	case m09fp_empty, m09fp_eps:
		return &m09fp_regex{tag: m09fp_empty}
	case m09fp_lit:
		if r.ch == c {
			return &m09fp_regex{tag: m09fp_eps}
		}
		return &m09fp_regex{tag: m09fp_empty}
	case m09fp_alt:
		return m09fp_mkAlt(m09fp_deriv(c, r.a), m09fp_deriv(c, r.b))
	case m09fp_seq:
		da := m09fp_mkSeq(m09fp_deriv(c, r.a), r.b)
		if m09fp_nullable(r.a) {
			return m09fp_mkAlt(da, m09fp_deriv(c, r.b))
		}
		return da
	default:
		return m09fp_mkSeq(m09fp_deriv(c, r.a), &m09fp_regex{tag: m09fp_star, a: r.a})
	}
}

func m09fp_matchesGo(r *m09fp_regex, s string, i, n int) bool {
	if r.tag == m09fp_empty {
		return false
	}
	if i >= n {
		return m09fp_nullable(r)
	}
	return m09fp_matchesGo(m09fp_deriv(s[i], r), s, i+1, n)
}

func m09fp_matches(r *m09fp_regex, s string) bool {
	return m09fp_matchesGo(r, s, 0, len(s))
}

func m09fp_pattern() *m09fp_regex {
	ab := &m09fp_regex{
		tag: m09fp_star,
		a: &m09fp_regex{
			tag: m09fp_alt,
			a:   &m09fp_regex{tag: m09fp_lit, ch: 'a'},
			b:   &m09fp_regex{tag: m09fp_lit, ch: 'b'},
		},
	}
	return &m09fp_regex{
		tag: m09fp_seq,
		a:   ab,
		b: &m09fp_regex{
			tag: m09fp_seq,
			a:   &m09fp_regex{tag: m09fp_lit, ch: 'a'},
			b: &m09fp_regex{
				tag: m09fp_seq,
				a:   &m09fp_regex{tag: m09fp_lit, ch: 'b'},
				b: &m09fp_regex{
					tag: m09fp_seq,
					a:   &m09fp_regex{tag: m09fp_lit, ch: 'b'},
					b:   ab,
				},
			},
		},
	}
}

func m09fp_mkSample(i int) string {
	var body string
	switch m09fp_mod(i, 5) {
	case 0:
		body = "aababbaaba"
	case 1:
		body = "bbbaabaaab"
	case 2:
		body = "abababbbaa"
	case 3:
		body = "aaaaaaaaab"
	default:
		body = "bababababb"
	}
	if m09fp_mod(i, 2) == 0 {
		return body + "ab"
	}
	return "ba" + body
}

func m09fp_foldl(f func(int, string) int, acc int, xs []string) int {
	for _, s := range xs {
		acc = f(acc, s)
	}
	return acc
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		pat := m09fp_pattern()
		samples := make([]string, size)
		for i := 0; i < size; i++ {
			samples[i] = m09fp_mkSample(i)
		}
		return func(count int) int {
			return m09fp_foldl(func(acc int, s string) int {
				if m09fp_matches(pat, s) {
					return m09fp_mod(acc*3+1, 1000003)
				}
				return m09fp_mod(acc*3, 1000003)
			}, 0, samples[:count])
		}
	}
}
