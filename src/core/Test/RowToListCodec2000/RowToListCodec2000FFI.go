// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_RowToListCodec2000FFI

type rtlfp_flags struct {
	active   bool
	priority int
	hasBonus bool
	bonus    int
}

type rtlfp_metrics struct {
	score int
	delta int
	cap   int
}

type rtlfp_payload struct {
	id      int
	flags   rtlfp_flags
	metrics rtlfp_metrics
	tag     int
}

func rtlfp_hashInt(x int) int {
	return (x*31 + 17) % 1000003
}

func rtlfp_hashBool(b bool) int {
	if b {
		return 1231
	}
	return 1237
}

func rtlfp_hashMaybe(has bool, v int) int {
	if !has {
		return 7
	}
	return (rtlfp_hashInt(v)*3 + 11) % 1000003
}

func rtlfp_combine(hTail int, keyLen int, fieldHash int) int {
	hHead := (keyLen*131 + fieldHash) % 1000003
	return (hTail*37 + hHead) % 1000003
}

func rtlfp_hashFlags(f rtlfp_flags) int {
	h := 17
	h = rtlfp_combine(h, len("priority"), rtlfp_hashInt(f.priority))
	h = rtlfp_combine(h, len("bonus"), rtlfp_hashMaybe(f.hasBonus, f.bonus))
	h = rtlfp_combine(h, len("active"), rtlfp_hashBool(f.active))
	return h
}

func rtlfp_hashMetrics(m rtlfp_metrics) int {
	h := 17
	h = rtlfp_combine(h, len("score"), rtlfp_hashInt(m.score))
	h = rtlfp_combine(h, len("delta"), rtlfp_hashInt(m.delta))
	h = rtlfp_combine(h, len("cap"), rtlfp_hashInt(m.cap))
	return h
}

func rtlfp_hashPayload(p rtlfp_payload) int {
	h := 17
	h = rtlfp_combine(h, len("tag"), rtlfp_hashInt(p.tag))
	h = rtlfp_combine(h, len("metrics"), rtlfp_hashMetrics(p.metrics))
	h = rtlfp_combine(h, len("id"), rtlfp_hashInt(p.id))
	h = rtlfp_combine(h, len("flags"), rtlfp_hashFlags(p.flags))
	return h
}

func rtlfp_stepInt(d int, x int) int {
	return (x + d + 3) % 1000003
}

func rtlfp_stepBool(d int, b bool) bool {
	if d%2 == 1 {
		return !b
	}
	return b
}

func rtlfp_stepMaybe(d int, has bool, v int) (bool, int) {
	if !has {
		return true, d % 97
	}
	if (v+d)%7 == 0 {
		return false, 0
	}
	return true, (v + d + 5) % 251
}

func rtlfp_stepPayload(d int, cur rtlfp_payload) rtlfp_payload {
	hasB, bVal := rtlfp_stepMaybe(d, cur.flags.hasBonus, cur.flags.bonus)
	return rtlfp_payload{
		id: rtlfp_stepInt(d, cur.id),
		flags: rtlfp_flags{
			active:   rtlfp_stepBool(d, cur.flags.active),
			priority: rtlfp_stepInt(d, cur.flags.priority),
			hasBonus: hasB,
			bonus:    bVal,
		},
		metrics: rtlfp_metrics{
			score: rtlfp_stepInt(d, cur.metrics.score),
			delta: rtlfp_stepInt(d, cur.metrics.delta),
			cap:   rtlfp_stepInt(d, cur.metrics.cap),
		},
		tag: rtlfp_stepInt(d, cur.tag),
	}
}

func MakeAction(_ int) func() func(int) int {
	p0 := rtlfp_payload{
		id:      11,
		flags:   rtlfp_flags{active: true, priority: 5, hasBonus: true, bonus: 19},
		metrics: rtlfp_metrics{score: 42, delta: 9, cap: 500},
		tag:     3,
	}
	return func() func(int) int {
		return func(n int) int {
			cur := p0
			acc := 0
			for i := 0; i < n; i++ {
				d := (i*5 + 1) % 53
				next := rtlfp_stepPayload(d, cur)
				same := 0
				if cur == next {
					same = 1
				}
				h := rtlfp_hashPayload(next)
				acc = (acc + h + same) % 1000003
				cur = next
			}
			return acc
		}
	}
}
