// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_RowToListCodec2000FFICheatcode

type rtlcc_payload struct {
	id       int
	active   bool
	priority int
	hasBonus bool
	bonus    int
	score    int
	delta    int
	cap      int
	tag      int
}

func MakeAction(_ int) func() func(int) int {
	p0 := rtlcc_payload{
		id: 11, active: true, priority: 5, hasBonus: true, bonus: 19,
		score: 42, delta: 9, cap: 500, tag: 3,
	}
	return func() func(int) int {
		return func(n int) int {
			cur := p0
			acc := 0
			for i := 0; i < n; i++ {
				d := (i*5 + 1) % 53
				prev := cur
				cur.id = (cur.id + d + 3) % 1000003
				cur.tag = (cur.tag + d + 3) % 1000003
				if d&1 == 1 {
					cur.active = !cur.active
				}
				cur.priority = (cur.priority + d + 3) % 1000003
				if !cur.hasBonus {
					cur.hasBonus = true
					cur.bonus = d % 97
				} else if (cur.bonus+d)%7 == 0 {
					cur.hasBonus = false
					cur.bonus = 0
				} else {
					cur.bonus = (cur.bonus + d + 5) % 251
				}
				cur.score = (cur.score + d + 3) % 1000003
				cur.delta = (cur.delta + d + 3) % 1000003
				cur.cap = (cur.cap + d + 3) % 1000003

				same := 0
				if prev == cur {
					same = 1
				}
				hBonus := 7
				if cur.hasBonus {
					hBonus = (((cur.bonus*31+17)%1000003)*3 + 11) % 1000003
				}
				hActive := 1237
				if cur.active {
					hActive = 1231
				}
				hf := (17*37 + (8*131+(cur.priority*31+17)%1000003)%1000003) % 1000003
				hf = (hf*37 + (5*131+hBonus)%1000003) % 1000003
				hf = (hf*37 + (6*131+hActive)%1000003) % 1000003

				hm := (17*37 + (5*131+(cur.score*31+17)%1000003)%1000003) % 1000003
				hm = (hm*37 + (5*131+(cur.delta*31+17)%1000003)%1000003) % 1000003
				hm = (hm*37 + (3*131+(cur.cap*31+17)%1000003)%1000003) % 1000003

				hp := (17*37 + (3*131+(cur.tag*31+17)%1000003)%1000003) % 1000003
				hp = (hp*37 + (7*131+hm)%1000003) % 1000003
				hp = (hp*37 + (2*131+(cur.id*31+17)%1000003)%1000003) % 1000003
				hp = (hp*37 + (5*131+hf)%1000003) % 1000003

				acc = (acc + hp + same) % 1000003
			}
			return acc
		}
	}
}
