// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ParserCombinatorExpr100FFICheatcode

import (
	"strconv"
)

type pceImp_parser struct {
	s   string
	pos int
}

func (p *pceImp_parser) atom() int {
	if p.s[p.pos] == '(' {
		p.pos++
		v := p.expr()
		p.pos++
		return v
	}
	v := 0
	for p.pos < len(p.s) && p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
		v = v*10 + int(p.s[p.pos]-'0')
		p.pos++
	}
	return v
}

func (p *pceImp_parser) term() int {
	v := p.atom()
	for p.pos < len(p.s) && p.s[p.pos] == '*' {
		p.pos++
		v *= p.atom()
	}
	return v
}

func (p *pceImp_parser) expr() int {
	v := p.term()
	for p.pos < len(p.s) {
		if p.s[p.pos] == '+' {
			p.pos++
			v += p.term()
		} else if p.s[p.pos] == '-' {
			p.pos++
			v -= p.term()
		} else {
			break
		}
	}
	return v
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		exprs := make([]string, size)
		for i := 0; i < size; i++ {
			a := (i*7+3)%40 + 1
			b := (i*11+5)%30 + 1
			c := (i*13+2)%15 + 1
			d := (i*5+1)%12 + 1
			exprs[i] = "(" + strconv.Itoa(a) + "+" + strconv.Itoa(b) + ")*" + strconv.Itoa(c) + "-(" + strconv.Itoa(d) + "*" + strconv.Itoa(c+1) + "+" + strconv.Itoa(a) + ")+(" + strconv.Itoa(b) + "+" + strconv.Itoa(d) + ")*3"
		}
		return func(count int) int {
			acc := 0
			for i := 0; i < count; i++ {
				p := pceImp_parser{s: exprs[i]}
				acc = ((acc+p.expr()+1000003)%1000003 + 1000003) % 1000003
			}
			return acc
		}
	}
}
