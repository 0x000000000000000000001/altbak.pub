// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_DslExprEval500FFICheatcode

import (
	"strconv"
)

type m08imp_envEntry struct {
	name string
	val  int
}

type m08imp_parser struct {
	s    string
	pos  int
	env  [8]m08imp_envEntry
	nenv int
}

func m08imp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func (p *m08imp_parser) skipWs() {
	for p.pos < len(p.s) && p.s[p.pos] == ' ' {
		p.pos++
	}
}

func (p *m08imp_parser) atom() int {
	p.skipWs()
	if p.pos >= len(p.s) {
		return 0
	}
	c := p.s[p.pos]
	if c == '(' {
		p.pos++
		v := p.expr()
		p.skipWs()
		p.pos++
		return v
	}
	if c >= '0' && c <= '9' {
		v := 0
		for p.pos < len(p.s) && p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
			v = v*10 + int(p.s[p.pos]-'0')
			p.pos++
		}
		return v
	}
	start := p.pos
	for p.pos < len(p.s) {
		ch := p.s[p.pos]
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
			p.pos++
		} else {
			break
		}
	}
	nm := p.s[start:p.pos]
	for i := p.nenv - 1; i >= 0; i-- {
		if p.env[i].name == nm {
			return p.env[i].val
		}
	}
	return 0
}

func (p *m08imp_parser) mul() int {
	lhs := p.atom()
	for {
		p.skipWs()
		if p.pos < len(p.s) && p.s[p.pos] == '*' {
			p.pos++
			lhs = (lhs * p.atom()) % 1000003
		} else {
			break
		}
	}
	return lhs
}

func (p *m08imp_parser) add() int {
	lhs := p.mul()
	for {
		p.skipWs()
		if p.pos < len(p.s) && p.s[p.pos] == '+' {
			p.pos++
			lhs = (lhs + p.mul()) % 1000003
		} else if p.pos < len(p.s) && p.s[p.pos] == '-' {
			p.pos++
			lhs = m08imp_mod(lhs-p.mul()+1000003, 1000003)
		} else {
			break
		}
	}
	return lhs
}

func (p *m08imp_parser) expr() int {
	p.skipWs()
	if p.pos+4 <= len(p.s) && p.s[p.pos:p.pos+4] == "let " {
		p.pos += 4
		p.skipWs()
		start := p.pos
		for p.pos < len(p.s) {
			ch := p.s[p.pos]
			if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
				p.pos++
			} else {
				break
			}
		}
		nm := p.s[start:p.pos]
		p.skipWs()
		p.pos++ // '='
		rhs := p.expr()
		p.skipWs()
		p.pos += 3 // "in "
		saved := p.nenv
		p.env[p.nenv] = m08imp_envEntry{name: nm, val: rhs}
		p.nenv++
		body := p.expr()
		p.nenv = saved
		return body
	}
	if p.pos+3 <= len(p.s) && p.s[p.pos:p.pos+3] == "if " {
		p.pos += 3
		cond := p.expr()
		p.skipWs()
		p.pos++ // '?'
		tbr := p.expr()
		p.skipWs()
		p.pos++ // ':'
		fbr := p.expr()
		if cond > 0 {
			return tbr
		}
		return fbr
	}
	return p.add()
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		progs := make([]string, size)
		for i := 0; i < size; i++ {
			a := (i*7+3)%41 + 1
			b := (i*11+5)%29 + 1
			c := (i*13+2)%19 + 1
			progs[i] = "let x = " + strconv.Itoa(a) + " * " + strconv.Itoa(b) + " + " + strconv.Itoa(c) +
				" in let y = x - " + strconv.Itoa(b) + " * 3 in if y ? (x + y) * " + strconv.Itoa(c) + " : x * 2 + " + strconv.Itoa(a)
		}
		return func(count int) int {
			total := 0
			var p m08imp_parser
			for i := 0; i < count; i++ {
				p.s = progs[i]
				p.pos = 0
				p.nenv = 0
				total = (total*31 + p.expr()) % 1000003
			}
			return total
		}
	}
}
