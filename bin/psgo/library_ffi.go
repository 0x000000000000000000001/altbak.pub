package ffi_loader

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"

	_ "github.com/i-am-the-slime/go-ffi/purescript-foreign-object"
	_ "github.com/i-am-the-slime/go-ffi/purescript-numbers"
	_ "github.com/i-am-the-slime/go-ffi/purescript-record"
	_ "github.com/i-am-the-slime/go-ffi/purescript-show-generic"
	_ "github.com/i-am-the-slime/go-ffi/purescript-tuples"
	_ "github.com/i-am-the-slime/go-ffi/purescript-unsafe-coerce"
	. "github.com/purescript-native/go-runtime"
)

// The upstream go-ffi length counts code points. PureScript CodeUnits.length
// counts UTF-16 units, including both surrogates of supplementary characters.
func init() {
    Foreign("Data.String.CodeUnits")["length"] = func(value Any) Any {
        units := 0
        for _, char := range value.(string) {
            units++
            if char > 0xffff { units++ }
        }
        return units
    }
    Foreign("Data.String.CodePoints")["_fromCodePointArray"] = func(_ Any) Any {
        return func(cps_ Any) Any {
            cps := cps_.([]Any)
            var b strings.Builder
            b.Grow(len(cps))
            for _, cp := range cps {
                b.WriteRune(rune(cp.(int)))
            }
            return b.String()
        }
    }
    Foreign("Data.Unfoldable1")["unfoldr1ArrayImpl"] = func(isNothing_ Any) Any {
        return func(fromJust_ Any) Any {
            return func(fst_ Any) Any {
                return func(snd_ Any) Any {
                    return func(f_ Any) Any {
                        return func(b Any) Any {
                            isNothing := isNothing_.(Fn)
                            fromJust := fromJust_.(Fn)
                            fst := fst_.(Fn)
                            snd := snd_.(Fn)
                            f := f_.(Fn)
                            result := make([]Any, 0)
                            value := b
                            for {
                                tuple := f(value)
                                result = append(result, fst(tuple))
                                maybe := snd(tuple)
                                if isNothing(maybe).(bool) {
                                    return result
                                }
                                value = fromJust(maybe)
                            }
                        }
                    }
                }
            }
        }
    }
    // Upstream go-ffi showStringImpl fails to escape \, ", \n, \r, \t, control chars.
    Foreign("Data.Show")["showStringImpl"] = func(value Any) Any {
        s := value.(string)
        var b strings.Builder
        b.Grow(len(s) + 2)
        b.WriteByte('"')
        for _, r := range s {
            switch r {
            case '\\':
                b.WriteString(`\\`)
            case '"':
                b.WriteString(`\"`)
            case '\n':
                b.WriteString(`\n`)
            case '\r':
                b.WriteString(`\r`)
            case '\t':
                b.WriteString(`\t`)
            default:
                if r < 0x20 || r == 0x7f {
                    b.WriteString(`\x`)
                    h := strconv.FormatInt(int64(r), 16)
                    if len(h) == 1 {
                        b.WriteByte('0')
                    }
                    b.WriteString(h)
                } else {
                    b.WriteRune(r)
                }
            }
        }
        b.WriteByte('"')
        return b.String()
    }
    unionFn := func(left Any, right Any) Any {
        result := make(Dict)
        for k, v := range right.(Dict) {
            result[k] = v
        }
        for k, v := range left.(Dict) {
            result[k] = v
        }
        return result
    }
    Foreign("Record.Unsafe.Union")["unsafeUnionFn"] = unionFn
    Foreign("Record.Unsafe.Union")["_unsafeUnionFn"] = unionFn
    // Upstream go-ffi _foldM passes func() Any to bind instead of func(Any) Any.
    Foreign("Foreign.Object")["_foldM"] = func(bind Any) Any {
        return func(f Any) Any {
            return func(mz Any) Any {
                return func(m Any) Any {
                    acc := mz
                    for k, v := range m.(Dict) {
                        key, val := k, v
                        acc = Apply(bind, acc, func(z Any) Any {
                            return Apply(f, z, key, val)
                        })
                    }
                    return acc
                }
            }
        }
    }
    Foreign("Data.Array")["partitionImpl"] = Fn2(func(p Any, xs_ Any) Any {
        xs := xs_.([]Any)
        yes := make([]Any, 0)
        no := make([]Any, 0)
        for _, x := range xs {
            if Apply(p, x).(bool) {
                yes = append(yes, x)
            } else {
                no = append(no, x)
            }
        }
        return Dict{"yes": yes, "no": no}
    })
    Foreign("Data.Array.ST")["spliceImpl"] = Fn4(func(i_ Any, howMany_ Any, bs_ Any, xs_ Any) Any {
        xs := xs_.(*[]Any)
        bs := bs_.([]Any)
        n := len(*xs)
        start := i_.(int)
        if start < 0 {
            start += n
            if start < 0 {
                start = 0
            }
        } else if start > n {
            start = n
        }
        del := howMany_.(int)
        if del < 0 {
            del = 0
        } else if del > n-start {
            del = n - start
        }
        removed := make([]Any, del)
        copy(removed, (*xs)[start:start+del])
        tail := (*xs)[start+del:]
        out := make([]Any, 0, n-del+len(bs))
        out = append(out, (*xs)[:start]...)
        out = append(out, bs...)
        out = append(out, tail...)
        *xs = out
        return removed
    })
    Foreign("Data.Array.ST")["sortByImpl"] = Fn3(func(comp Any, fromOrd Any, xs_ Any) Any {
        xs := xs_.(*[]Any)
        sort.SliceStable(*xs, func(i, j int) bool {
            return Apply(fromOrd, Apply(comp, (*xs)[i], (*xs)[j])).(int) < 0
        })
        return xs
    })
    Foreign("Data.Array.ST")["freezeImpl"] = func(xs_ Any) Any {
        xs := *xs_.(*[]Any)
        out := make([]Any, len(xs))
        copy(out, xs)
        return out
    }
    Foreign("Data.Array.ST")["cloneImpl"] = func(xs_ Any) Any {
        xs := *xs_.(*[]Any)
        out := make([]Any, len(xs))
        copy(out, xs)
        return &out
    }
    Foreign("Data.Array.ST")["shiftImpl"] = Fn3(func(just Any, nothing Any, xs_ Any) Any {
        xs := xs_.(*[]Any)
        if len(*xs) == 0 {
            return nothing
        }
        first := (*xs)[0]
        *xs = (*xs)[1:]
        return Apply(just, first)
    })
    Foreign("Data.Array.ST")["unshiftAllImpl"] = Fn2(func(as_ Any, xs_ Any) Any {
        as := as_.([]Any)
        xs := xs_.(*[]Any)
        out := make([]Any, 0, len(as)+len(*xs))
        out = append(out, as...)
        out = append(out, *xs...)
        *xs = out
        return len(*xs)
    })
    Foreign("Record.Builder")["unsafeDelete"] = func(l_ Any) Any {
        return func(rec_ Any) Any {
            rec := rec_.(Dict)
            delete(rec, l_.(string))
            return rec
        }
    }
    Foreign("Record.Builder")["unsafeModify"] = func(l_ Any) Any {
        return func(f Any) Any {
            return func(rec_ Any) Any {
                rec := rec_.(Dict)
                l := l_.(string)
                rec[l] = Apply(f, rec[l])
                return rec
            }
        }
    }
    Foreign("Record.Builder")["unsafeRename"] = func(l1_ Any) Any {
        return func(l2_ Any) Any {
            return func(rec_ Any) Any {
                rec := rec_.(Dict)
                l1, l2 := l1_.(string), l2_.(string)
                rec[l2] = rec[l1]
                delete(rec, l1)
                return rec
            }
        }
    }
    Foreign("Data.Symbol")["unsafeCoerce"] = func(x Any) Any {
        return x
    }
    // Upstream go-ffi intMul / intAdd use 64-bit Go int without JS ToInt32 / IEEE-754 rounding.
    Foreign("Data.Semiring")["intMul"] = func(x_ Any) Any {
        return func(y_ Any) Any {
            a := int64(x_.(int))
            b := int64(y_.(int))
            if int64(int32(a)) == a && int64(int32(b)) == b {
                p := a * b
                if uint64(p+(1<<53)) <= (2 << 53) {
                    return int(int32(p))
                }
            }
            f := float64(a) * float64(b)
            bits := math.Float64bits(f)
            exp := int((bits>>52)&0x7ff) - 1023
            if exp < 0 || exp >= 84 {
                return 0
            }
            mant := (bits & ((1 << 52) - 1)) | (1 << 52)
            var mag uint32
            if exp <= 52 {
                mag = uint32(mant >> uint(52-exp))
            } else {
                mag = uint32(mant << uint(exp-52))
            }
            if (bits >> 63) != 0 {
                mag = -mag
            }
            return int(int32(mag))
        }
    }
    Foreign("Data.Semiring")["intAdd"] = func(x_ Any) Any {
        return func(y_ Any) Any {
            return int(int32(x_.(int) + y_.(int)))
        }
    }
    Foreign("Data.String.CodeUnits")["slice"] = func(b_ Any) Any {
        return func(e_ Any) Any {
            return func(s_ Any) Any {
                units := utf16.Encode([]rune(s_.(string)))
                n := len(units)
                b, e := b_.(int), e_.(int)
                if b < 0 {
                    b += n
                    if b < 0 {
                        b = 0
                    }
                } else if b > n {
                    b = n
                }
                if e < 0 {
                    e += n
                    if e < 0 {
                        e = 0
                    }
                } else if e > n {
                    e = n
                }
                if e <= b {
                    return ""
                }
                return string(utf16.Decode(units[b:e]))
            }
        }
    }
}
