package ffi_loader

import (
	"strconv"
	"strings"

	_ "github.com/i-am-the-slime/go-ffi/purescript-foreign-object"
	_ "github.com/i-am-the-slime/go-ffi/purescript-numbers"
	_ "github.com/i-am-the-slime/go-ffi/purescript-record"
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
}
