// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TextJsonDiff200FFICheatcode

const (
	m32imp_jvNull = 0
	m32imp_jvBool = 1
	m32imp_jvInt  = 2
	m32imp_jvStr  = 3
	m32imp_jvObj  = 4

	m32imp_ptAdd  = 0
	m32imp_ptRem  = 1
	m32imp_ptChg  = 2
	m32imp_ptNest = 3
)

type m32imp_Field struct {
	key string
	val m32imp_JVal
}

type m32imp_JVal struct {
	tag    uint8
	iv     int32
	sv     string
	fields []m32imp_Field
}

type m32imp_Patch struct {
	tag  uint8
	key  string
	val  m32imp_JVal
	sub  int
	nsub int
}

func m32imp_makeObj(variant, i int) m32imp_JVal {
	tagStr := "old"
	if variant == 1 && i%6 == 0 {
		tagStr = "new"
	}
	ver := int32(1)
	if variant == 1 && i%4 == 0 {
		ver = 2
	}
	meta := []m32imp_Field{
		{key: "tag", val: m32imp_JVal{tag: m32imp_jvStr, sv: tagStr}},
		{key: "ver", val: m32imp_JVal{tag: m32imp_jvInt, iv: ver}},
	}
	top := make([]m32imp_Field, 0, 6)
	if variant == 1 && i%13 == 0 {
		top = append(top, m32imp_Field{key: "extra", val: m32imp_JVal{tag: m32imp_jvInt, iv: int32(i + 1)}})
	}
	flagAdd := 0
	if i%9 == 0 {
		flagAdd = 1
	}
	flagVal := int32(0)
	if (i+variant*flagAdd)%2 == 0 {
		flagVal = 1
	}
	top = append(top, m32imp_Field{key: "flag", val: m32imp_JVal{tag: m32imp_jvBool, iv: flagVal}})
	top = append(top, m32imp_Field{key: "id", val: m32imp_JVal{tag: m32imp_jvInt, iv: int32(i)}})
	if variant == 0 && i%11 == 0 {
		top = append(top, m32imp_Field{key: "legacy", val: m32imp_JVal{tag: m32imp_jvNull}})
	}
	top = append(top, m32imp_Field{key: "meta", val: m32imp_JVal{tag: m32imp_jvObj, fields: meta}})
	scoreAdd := 0
	if i%5 == 0 {
		scoreAdd = 7
	}
	top = append(top, m32imp_Field{key: "score", val: m32imp_JVal{tag: m32imp_jvInt, iv: int32((i*13 + variant*scoreAdd) % 500)}})
	return m32imp_JVal{tag: m32imp_jvObj, fields: top}
}

func m32imp_jvalEq(a, b *m32imp_JVal) bool {
	if a.tag != b.tag {
		return false
	}
	switch a.tag {
	case m32imp_jvNull:
		return true
	case m32imp_jvBool, m32imp_jvInt:
		return a.iv == b.iv
	case m32imp_jvStr:
		return a.sv == b.sv
	default:
		if len(a.fields) != len(b.fields) {
			return false
		}
		for i := range a.fields {
			if a.fields[i].key != b.fields[i].key || !m32imp_jvalEq(&a.fields[i].val, &b.fields[i].val) {
				return false
			}
		}
		return true
	}
}

func m32imp_lookup(o *m32imp_JVal, key string) *m32imp_JVal {
	lo, hi := 0, len(o.fields)-1
	for lo <= hi {
		mid := (lo + hi) >> 1
		mk := o.fields[mid].key
		if mk == key {
			return &o.fields[mid].val
		}
		if mk < key {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return nil
}

func m32imp_diffObj(a, b *m32imp_JVal, pool *[]m32imp_Patch) (int, int) {
	var tmp [16]m32imp_Patch
	nt := 0
	for i := range a.fields {
		k := a.fields[i].key
		vb := m32imp_lookup(b, k)
		if vb == nil {
			tmp[nt] = m32imp_Patch{tag: m32imp_ptRem, key: k}
			nt++
		} else if !m32imp_jvalEq(&a.fields[i].val, vb) {
			if a.fields[i].val.tag == m32imp_jvObj && vb.tag == m32imp_jvObj {
				subStart, nsub := m32imp_diffObj(&a.fields[i].val, vb, pool)
				if nsub > 0 {
					tmp[nt] = m32imp_Patch{tag: m32imp_ptNest, key: k, sub: subStart, nsub: nsub}
					nt++
				}
			} else {
				tmp[nt] = m32imp_Patch{tag: m32imp_ptChg, key: k, val: *vb}
				nt++
			}
		}
	}
	for i := range b.fields {
		if m32imp_lookup(a, b.fields[i].key) == nil {
			tmp[nt] = m32imp_Patch{tag: m32imp_ptAdd, key: b.fields[i].key, val: b.fields[i].val}
			nt++
		}
	}
	start := len(*pool)
	*pool = append(*pool, tmp[:nt]...)
	return start, nt
}

func m32imp_scorePatch(pool []m32imp_Patch, idx int) int {
	p := &pool[idx]
	switch p.tag {
	case m32imp_ptAdd:
		return 3
	case m32imp_ptRem:
		return 5
	case m32imp_ptChg:
		if p.val.tag == m32imp_jvInt {
			r := int(p.val.iv) % 19
			if r < 0 {
				r += 19
			}
			return 7 + r
		}
		if p.val.tag == m32imp_jvBool {
			if p.val.iv != 0 {
				return 11
			}
			return 13
		}
		return 17
	default:
		acc := 1
		for i := 0; i < p.nsub; i++ {
			acc = (acc*3 + m32imp_scorePatch(pool, p.sub+i)) % 1000003
		}
		return acc
	}
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		lefts := make([]m32imp_JVal, n)
		rights := make([]m32imp_JVal, n)
		for i := 0; i < n; i++ {
			lefts[i] = m32imp_makeObj(0, i)
			rights[i] = m32imp_makeObj(1, i)
		}
		return func(count int) int {
			var poolBuf [64]m32imp_Patch
			total := 0
			for i := 0; i < count; i++ {
				pool := poolBuf[:0]
				start, np := m32imp_diffObj(&lefts[i], &rights[i], &pool)
				for k := 0; k < np; k++ {
					total = (total*7 + m32imp_scorePatch(pool, start+k)) % 1000003
				}
			}
			return total
		}
	}
}
