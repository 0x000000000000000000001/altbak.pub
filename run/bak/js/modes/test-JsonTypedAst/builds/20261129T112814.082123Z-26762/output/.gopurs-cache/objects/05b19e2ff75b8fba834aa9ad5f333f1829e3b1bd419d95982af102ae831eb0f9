package purescript


 

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"math"

	"gopurs/output/gopurs_runtime"
)

func nodeBuffer_getBytes(val gopurs_runtime.Value) []byte {
	return (*(*any)(val.UnsafePtr)).([]byte)
}

func nodeBuffer_boxBytes(b []byte) gopurs_runtime.Value {
	return gopurs_runtime.Any(b)
}

var Node_Buffer_AllocUnsafeImpl = gopurs_runtime.Func(func(size gopurs_runtime.Value) gopurs_runtime.Value {
	sz := int(size.IntVal)
	return nodeBuffer_boxBytes(make([]byte, sz))
})

var Node_Buffer_AllocUnsafeSlowImpl = gopurs_runtime.Func(func(size gopurs_runtime.Value) gopurs_runtime.Value {
	sz := int(size.IntVal)
	return nodeBuffer_boxBytes(make([]byte, sz))
})

var Node_Buffer_FreezeImpl = gopurs_runtime.Func(func(a gopurs_runtime.Value) gopurs_runtime.Value {
	return a
})

var Node_Buffer_ThawImpl = gopurs_runtime.Func(func(a gopurs_runtime.Value) gopurs_runtime.Value {
	return a
})

var Node_Buffer_WriteInternal = gopurs_runtime.Func(func(ty gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(offset gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(buf gopurs_runtime.Value) gopurs_runtime.Value {
				b := nodeBuffer_getBytes(buf)
				off := int(offset.IntVal)
				
				// Read strings from `*string`
				t := gopurs_runtime.StrValue(ty)
				
				// The value could be a Float or Int, handle carefully.
				// In PureScript, `value` parameter for `WriteInternal` is `Number`.
				// `Number` is `TypeFloat`, so `value.IntVal` holds math.Float64bits
				val := math.Float64frombits(uint64(value.IntVal))
				
				switch t {
				case "UInt8", "Int8":
					b[off] = byte(val)
				case "UInt16LE", "Int16LE":
					binary.LittleEndian.PutUint16(b[off:], uint16(val))
				case "UInt16BE", "Int16BE":
					binary.BigEndian.PutUint16(b[off:], uint16(val))
				case "UInt32LE", "Int32LE":
					binary.LittleEndian.PutUint32(b[off:], uint32(val))
				case "UInt32BE", "Int32BE":
					binary.BigEndian.PutUint32(b[off:], uint32(val))
				case "FloatLE":
					binary.LittleEndian.PutUint32(b[off:], math.Float32bits(float32(val)))
				case "FloatBE":
					binary.BigEndian.PutUint32(b[off:], math.Float32bits(float32(val)))
				case "DoubleLE":
					binary.LittleEndian.PutUint64(b[off:], math.Float64bits(val))
				case "DoubleBE":
					binary.BigEndian.PutUint64(b[off:], math.Float64bits(val))
				}
				
				return gopurs_runtime.Value{} // Effect Unit
			})
		})
	})
})

var Node_Buffer_WriteStringInternal = gopurs_runtime.Func(func(encoding gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(offset gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(length gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(value gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(buff gopurs_runtime.Value) gopurs_runtime.Value {
					enc := gopurs_runtime.StrValue(encoding)
					off := int(offset.IntVal)
					l := int(length.IntVal)
					val := gopurs_runtime.StrValue(value)
					b := nodeBuffer_getBytes(buff)
					
					var decoded []byte
					switch enc {
					case "hex":
						decoded, _ = hex.DecodeString(val)
					case "base64":
						decoded, _ = base64.StdEncoding.DecodeString(val)
					default:
						decoded = []byte(val)
					}
					
					if l > len(decoded) {
						l = len(decoded)
					}
					copy(b[off:], decoded[:l])
					return gopurs_runtime.Int(int64(l)) // returns Int (bytes written)
				})
			})
		})
	})
})

var Node_Buffer_SetAtOffsetImpl = gopurs_runtime.Func(func(value gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(offset gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(buff gopurs_runtime.Value) gopurs_runtime.Value {
			b := nodeBuffer_getBytes(buff)
			off := int(offset.IntVal)
			if off >= 0 && off < len(b) {
				b[off] = byte(value.IntVal)
			}
			return gopurs_runtime.Value{}
		})
	})
})

var Node_Buffer_CopyImpl = gopurs_runtime.Func(func(srcStart gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(srcEnd gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(src gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(targStart gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(targ gopurs_runtime.Value) gopurs_runtime.Value {
					ss := int(srcStart.IntVal)
					se := int(srcEnd.IntVal)
					ts := int(targStart.IntVal)
					s := nodeBuffer_getBytes(src)
					t := nodeBuffer_getBytes(targ)
					
					if ss < 0 { ss = 0 }
					if se > len(s) { se = len(s) }
					if ss > se { ss = se }
					
					n := copy(t[ts:], s[ss:se])
					return gopurs_runtime.Int(int64(n)) // returns Int
				})
			})
		})
	})
})

var Node_Buffer_FillImpl = gopurs_runtime.Func(func(octet gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(start gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(end gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(buf gopurs_runtime.Value) gopurs_runtime.Value {
				b := nodeBuffer_getBytes(buf)
				val := byte(octet.IntVal)
				s := int(start.IntVal)
				e := int(end.IntVal)
				
				if s < 0 { s = 0 }
				if e > len(b) { e = len(b) }
				if s > e { s = e }
				
				for i := s; i < e; i++ {
					b[i] = val
				}
				
				return gopurs_runtime.Value{}
			})
		})
	})
})

var Node_Buffer_PoolSize = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(8192)
})

var Node_Buffer_SetPoolSizeImpl = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{}
})

var Node_Buffer_Swap16Impl = gopurs_runtime.Func(func(buf gopurs_runtime.Value) gopurs_runtime.Value {
	b := nodeBuffer_getBytes(buf)
	for i := 0; i < len(b)-1; i += 2 {
		b[i], b[i+1] = b[i+1], b[i]
	}
	return buf
})

var Node_Buffer_Swap32Impl = gopurs_runtime.Func(func(buf gopurs_runtime.Value) gopurs_runtime.Value {
	b := nodeBuffer_getBytes(buf)
	for i := 0; i < len(b)-3; i += 4 {
		b[i], b[i+1], b[i+2], b[i+3] = b[i+3], b[i+2], b[i+1], b[i]
	}
	return buf
})

var Node_Buffer_Swap64Impl = gopurs_runtime.Func(func(buf gopurs_runtime.Value) gopurs_runtime.Value {
	b := nodeBuffer_getBytes(buf)
	for i := 0; i < len(b)-7; i += 8 {
		b[i], b[i+1], b[i+2], b[i+3], b[i+4], b[i+5], b[i+6], b[i+7] = b[i+7], b[i+6], b[i+5], b[i+4], b[i+3], b[i+2], b[i+1], b[i]
	}
	return buf
})

var Node_Buffer_TranscodeImpl = gopurs_runtime.Func(func(buf gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(from gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(to gopurs_runtime.Value) gopurs_runtime.Value {
			return buf
		})
	})
})


// --- Auto-generated FFI wrappers ---
var _Gopurs_Node_Buffer_AllocUnsafeImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [Int, (ADT ["Node","Buffer","Buffer"] [])])
gopurs_runtime.Box(Node_Buffer_AllocUnsafeImpl)
var _Gopurs_Node_Buffer_AllocUnsafeSlowImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [Int, (ADT ["Node","Buffer","Buffer"] [])])
gopurs_runtime.Box(Node_Buffer_AllocUnsafeSlowImpl)
var _Gopurs_Node_Buffer_CopyImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn5"] [Int, Int, (ADT ["Node","Buffer","Buffer"] []), Int, (ADT ["Node","Buffer","Buffer"] []), Int])
gopurs_runtime.Box(Node_Buffer_CopyImpl)
var _Gopurs_Node_Buffer_FillImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn4"] [Int, Int, Int, (ADT ["Node","Buffer","Buffer"] []), Unit])
gopurs_runtime.Box(Node_Buffer_FillImpl)
var _Gopurs_Node_Buffer_FreezeImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Buffer","Buffer"] []), (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] [])])
gopurs_runtime.Box(Node_Buffer_FreezeImpl)
var _Gopurs_Node_Buffer_PoolSize = // TAST: (ADT ["Effect","Effect"] [Int])
gopurs_runtime.Box(Node_Buffer_PoolSize)
var _Gopurs_Node_Buffer_SetAtOffsetImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [Int, Int, (ADT ["Node","Buffer","Buffer"] []), Unit])
gopurs_runtime.Box(Node_Buffer_SetAtOffsetImpl)
var _Gopurs_Node_Buffer_SetPoolSizeImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [Int, Unit])
gopurs_runtime.Box(Node_Buffer_SetPoolSizeImpl)
var _Gopurs_Node_Buffer_Swap16Impl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Buffer","Buffer"] []), (ADT ["Node","Buffer","Buffer"] [])])
gopurs_runtime.Box(Node_Buffer_Swap16Impl)
var _Gopurs_Node_Buffer_Swap32Impl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Buffer","Buffer"] []), (ADT ["Node","Buffer","Buffer"] [])])
gopurs_runtime.Box(Node_Buffer_Swap32Impl)
var _Gopurs_Node_Buffer_Swap64Impl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Buffer","Buffer"] []), (ADT ["Node","Buffer","Buffer"] [])])
gopurs_runtime.Box(Node_Buffer_Swap64Impl)
var _Gopurs_Node_Buffer_ThawImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), (ADT ["Node","Buffer","Buffer"] [])])
gopurs_runtime.Box(Node_Buffer_ThawImpl)
var _Gopurs_Node_Buffer_TranscodeImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [(ADT ["Node","Buffer","Buffer"] []), String, String, (ADT ["Node","Buffer","Buffer"] [])])
gopurs_runtime.Box(Node_Buffer_TranscodeImpl)
var _Gopurs_Node_Buffer_WriteInternal = // TAST: (ADT ["Effect","Uncurried","EffectFn4"] [String, Number, Int, (ADT ["Node","Buffer","Buffer"] []), Unit])
gopurs_runtime.Box(Node_Buffer_WriteInternal)
var _Gopurs_Node_Buffer_WriteStringInternal = // TAST: (ADT ["Effect","Uncurried","EffectFn5"] [String, Int, Int, String, (ADT ["Node","Buffer","Buffer"] []), Int])
gopurs_runtime.Box(Node_Buffer_WriteStringInternal)