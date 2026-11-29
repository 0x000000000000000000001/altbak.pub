package purescript


 

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"

	"gopurs/output/gopurs_runtime"
)

func nodeBufferImmutable_getBytes(val interface{}) []byte {
    v := val.(gopurs_runtime.Value)
	return (*(*any)(v.UnsafePtr)).([]byte)
}

func nodeBufferImmutable_boxBytes(b []byte) gopurs_runtime.Value {
	return gopurs_runtime.Any(b)
}

var Node_Buffer_Immutable_ShowImpl = gopurs_runtime.Func(func(a gopurs_runtime.Value) gopurs_runtime.Value {
	b := nodeBufferImmutable_getBytes(a)
	if len(b) > 50 {
		return gopurs_runtime.Str(fmt.Sprintf("<Buffer % x ...>", b[:50]))
	}
	return gopurs_runtime.Str(fmt.Sprintf("<Buffer % x>", b))
})

func Node_Buffer_Immutable_EqImpl(a interface{}, b interface{}) interface{} {
	b1 := nodeBufferImmutable_getBytes(a)
	b2 := nodeBufferImmutable_getBytes(b)
	return bytes.Equal(b1, b2)
}

func Node_Buffer_Immutable_CompareImpl(a interface{}, b interface{}) interface{} {
	cmp := bytes.Compare(nodeBufferImmutable_getBytes(a), nodeBufferImmutable_getBytes(b))
	if cmp < 0 {
		return -1
	} else if cmp > 0 {
		return 1
	}
	return 0
}

func Node_Buffer_Immutable_ComparePartsImpl(src interface{}, target interface{}, targetStart interface{}, targetEnd interface{}, sourceStart interface{}, sourceEnd interface{}) interface{} {
	s := nodeBufferImmutable_getBytes(src)
	t := nodeBufferImmutable_getBytes(target)
	ts := int(targetStart.(gopurs_runtime.Value).IntVal)
	te := int(targetEnd.(gopurs_runtime.Value).IntVal)
	ss := int(sourceStart.(gopurs_runtime.Value).IntVal)
	se := int(sourceEnd.(gopurs_runtime.Value).IntVal)
	if ts < 0 { ts = 0 }
	if te > len(t) { te = len(t) }
	if ss < 0 { ss = 0 }
	if se > len(s) { se = len(s) }
	if ts > te { ts = te }
	if ss > se { ss = se }
	
	cmp := bytes.Compare(s[ss:se], t[ts:te])
	if cmp < 0 { return -1 }
	if cmp > 0 { return 1 }
	return 0
}

var Node_Buffer_Immutable_Alloc = gopurs_runtime.Func(func(size gopurs_runtime.Value) gopurs_runtime.Value {
	sz := int(size.IntVal)
	return nodeBufferImmutable_boxBytes(make([]byte, sz))
})

var Node_Buffer_Immutable_FromArray = gopurs_runtime.Func(func(octets gopurs_runtime.Value) gopurs_runtime.Value {
	if octets.Type == gopurs_runtime.TypeInt32Array {
		arr := *(*[]int32)(octets.UnsafePtr)
		b := make([]byte, len(arr))
		for i, v := range arr {
			b[i] = byte(v)
		}
		return nodeBufferImmutable_boxBytes(b)
	}
	if octets.Type == gopurs_runtime.TypeIntArray {
		arr := *(*[]int64)(octets.UnsafePtr)
		b := make([]byte, len(arr))
		for i, v := range arr {
			b[i] = byte(v)
		}
		return nodeBufferImmutable_boxBytes(b)
	}
	arr := gopurs_runtime.ArrayValues(octets)
	b := make([]byte, len(arr))
	for i, v := range arr {
		b[i] = byte(v.IntVal)
	}
	return nodeBufferImmutable_boxBytes(b)
})

var Node_Buffer_Immutable_Size = gopurs_runtime.Func(func(buff gopurs_runtime.Value) gopurs_runtime.Value {
	b := nodeBufferImmutable_getBytes(buff)
	return gopurs_runtime.Int(int64(len(b)))
})

var Node_Buffer_Immutable_ToArray = gopurs_runtime.Func(func(buff gopurs_runtime.Value) gopurs_runtime.Value {
	b := nodeBufferImmutable_getBytes(buff)
	arr := make([]gopurs_runtime.Value, len(b))
	for i, v := range b {
		arr[i] = gopurs_runtime.Int(int64(v))
	}
	return gopurs_runtime.Array(arr)
})

var Node_Buffer_Immutable_ToArrayBuffer = gopurs_runtime.Func(func(buff gopurs_runtime.Value) gopurs_runtime.Value {
	return buff
})

var Node_Buffer_Immutable_FromArrayBuffer = gopurs_runtime.Func(func(ab gopurs_runtime.Value) gopurs_runtime.Value {
	return ab
})

func Node_Buffer_Immutable_FromStringImpl(str interface{}, encoding interface{}) interface{} {
	s := gopurs_runtime.StrValue(str.(gopurs_runtime.Value))
	enc := gopurs_runtime.StrValue(encoding.(gopurs_runtime.Value))
	var b []byte
	switch enc {
	case "hex":
		b, _ = hex.DecodeString(s)
	case "base64":
		b, _ = base64.StdEncoding.DecodeString(s)
	default:
		b = []byte(s)
	}
	return nodeBufferImmutable_boxBytes(b)
}

func Node_Buffer_Immutable_ReadImpl(ty interface{}, offset interface{}, buf interface{}) interface{} {
	b := nodeBufferImmutable_getBytes(buf)
	off := int(offset.(gopurs_runtime.Value).IntVal)
	t := gopurs_runtime.StrValue(ty.(gopurs_runtime.Value))
	var n float64
	switch t {
	case "UInt8":
		n = float64(b[off])
	case "UInt16LE":
		n = float64(binary.LittleEndian.Uint16(b[off:]))
	case "UInt16BE":
		n = float64(binary.BigEndian.Uint16(b[off:]))
	case "UInt32LE":
		n = float64(binary.LittleEndian.Uint32(b[off:]))
	case "UInt32BE":
		n = float64(binary.BigEndian.Uint32(b[off:]))
	case "Int8":
		n = float64(int8(b[off]))
	case "Int16LE":
		n = float64(int16(binary.LittleEndian.Uint16(b[off:])))
	case "Int16BE":
		n = float64(int16(binary.BigEndian.Uint16(b[off:])))
	case "Int32LE":
		n = float64(int32(binary.LittleEndian.Uint32(b[off:])))
	case "Int32BE":
		n = float64(int32(binary.BigEndian.Uint32(b[off:])))
	case "FloatLE":
		n = float64(math.Float32frombits(binary.LittleEndian.Uint32(b[off:])))
	case "FloatBE":
		n = float64(math.Float32frombits(binary.BigEndian.Uint32(b[off:])))
	case "DoubleLE":
		n = math.Float64frombits(binary.LittleEndian.Uint64(b[off:]))
	case "DoubleBE":
		n = math.Float64frombits(binary.BigEndian.Uint64(b[off:]))
	}
	return n
}

func Node_Buffer_Immutable_ReadStringImpl(enc interface{}, start interface{}, end interface{}, buff interface{}) interface{} {
	b := nodeBufferImmutable_getBytes(buff)
	s := int(start.(gopurs_runtime.Value).IntVal)
	e := int(end.(gopurs_runtime.Value).IntVal)
	if s < 0 { s = 0 }
	if e > len(b) { e = len(b) }
	if s > e { s = e }
	sub := b[s:e]
	encoding := gopurs_runtime.StrValue(enc.(gopurs_runtime.Value))
	switch encoding {
	case "hex":
		return hex.EncodeToString(sub)
	case "base64":
		return base64.StdEncoding.EncodeToString(sub)
	default:
		return string(sub)
	}
}

func Node_Buffer_Immutable_GetAtOffsetImpl(offset interface{}, buff interface{}) interface{} {
	b := nodeBufferImmutable_getBytes(buff)
	off := int(offset.(gopurs_runtime.Value).IntVal)
	if off < 0 || off >= len(b) {
		return gopurs_runtime.Box(any(nil))
	}
	return gopurs_runtime.Box(gopurs_runtime.Int(int64(b[off])))
}

func Node_Buffer_Immutable_ToStringImpl(enc interface{}, buff interface{}) interface{} {
	b := nodeBufferImmutable_getBytes(buff)
	encoding := gopurs_runtime.StrValue(enc.(gopurs_runtime.Value))
	switch encoding {
	case "hex":
		return hex.EncodeToString(b)
	case "base64":
		return base64.StdEncoding.EncodeToString(b)
	default:
		return string(b)
	}
}

func Node_Buffer_Immutable_ToStringSubImpl(enc interface{}, start interface{}, end interface{}, buff interface{}) interface{} {
	b := nodeBufferImmutable_getBytes(buff)
	s := int(start.(gopurs_runtime.Value).IntVal)
	e := int(end.(gopurs_runtime.Value).IntVal)
	if s < 0 { s = 0 }
	if e > len(b) { e = len(b) }
	if s > e { s = e }
	sub := b[s:e]
	encoding := gopurs_runtime.StrValue(enc.(gopurs_runtime.Value))
	switch encoding {
	case "hex":
		return hex.EncodeToString(sub)
	case "base64":
		return base64.StdEncoding.EncodeToString(sub)
	default:
		return string(sub)
	}
}

func Node_Buffer_Immutable_SliceImpl(start interface{}, end interface{}, buff interface{}) interface{} {
	b := nodeBufferImmutable_getBytes(buff)
	s := int(start.(gopurs_runtime.Value).IntVal)
	e := int(end.(gopurs_runtime.Value).IntVal)
	if s < 0 { s = 0 }
	if e > len(b) { e = len(b) }
	if s > e { s = e }
	return nodeBufferImmutable_boxBytes(b[s:e])
}

var Node_Buffer_Immutable_Concat = gopurs_runtime.Func(func(buffs gopurs_runtime.Value) gopurs_runtime.Value {
	arr := *(*[]gopurs_runtime.Value)(buffs.UnsafePtr)
	var bs [][]byte
	for _, v := range arr {
		bs = append(bs, nodeBufferImmutable_getBytes(v))
	}
	return nodeBufferImmutable_boxBytes(bytes.Join(bs, nil))
})

func Node_Buffer_Immutable_ConcatToLength(buffs interface{}, totalLength interface{}) interface{} {
	arr := *(*[]gopurs_runtime.Value)(buffs.(gopurs_runtime.Value).UnsafePtr)
	total := int(totalLength.(gopurs_runtime.Value).IntVal)
	b := make([]byte, 0, total)
	for _, v := range arr {
		b = append(b, nodeBufferImmutable_getBytes(v)...)
		if len(b) >= total {
			break
		}
	}
	if len(b) > total {
		b = b[:total]
	}
	return nodeBufferImmutable_boxBytes(b)
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_Node_Buffer_Immutable_Alloc = // TAST: (Func [Int] (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []))
gopurs_runtime.Box(Node_Buffer_Immutable_Alloc)
var _Gopurs_Node_Buffer_Immutable_CompareImpl = // TAST: (ADT ["Data","Function","Uncurried","Fn2"] [(ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), Int])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Buffer_Immutable_CompareImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Buffer_Immutable_ComparePartsImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn6"] [(ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), Int, Int, Int, Int, Int])
gopurs_runtime.Func6(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value, arg5 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_arg5 := arg5
	go_res := Node_Buffer_Immutable_ComparePartsImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4, go_arg5)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Buffer_Immutable_Concat = // TAST: (Func [(Array (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []))] (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []))
gopurs_runtime.Box(Node_Buffer_Immutable_Concat)
var _Gopurs_Node_Buffer_Immutable_ConcatToLength = // TAST: (ADT ["Data","Function","Uncurried","Fn2"] [(Array (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] [])), Int, (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] [])])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Buffer_Immutable_ConcatToLength(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Buffer_Immutable_EqImpl = // TAST: (ADT ["Data","Function","Uncurried","Fn2"] [(ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), Boolean])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Buffer_Immutable_EqImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Buffer_Immutable_FromArray = // TAST: (Func [(Array Int)] (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []))
gopurs_runtime.Box(Node_Buffer_Immutable_FromArray)
var _Gopurs_Node_Buffer_Immutable_FromArrayBuffer = // TAST: (Func [(ADT ["Data","ArrayBuffer","Types","ArrayBuffer"] [])] (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []))
gopurs_runtime.Box(Node_Buffer_Immutable_FromArrayBuffer)
var _Gopurs_Node_Buffer_Immutable_FromStringImpl = // TAST: (ADT ["Data","Function","Uncurried","Fn2"] [String, String, (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] [])])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Buffer_Immutable_FromStringImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Buffer_Immutable_GetAtOffsetImpl = // TAST: (ADT ["Data","Function","Uncurried","Fn2"] [Int, (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), (ADT ["Data","Nullable","Nullable"] [Int])])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Buffer_Immutable_GetAtOffsetImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Buffer_Immutable_ReadImpl = // TAST: (ADT ["Data","Function","Uncurried","Fn3"] [String, Int, (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), Number])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Node_Buffer_Immutable_ReadImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Buffer_Immutable_ReadStringImpl = // TAST: (ADT ["Data","Function","Uncurried","Fn4"] [String, Int, Int, (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), String])
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Node_Buffer_Immutable_ReadStringImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Buffer_Immutable_ShowImpl = // TAST: (Func [(ADT ["Node","Buffer","Immutable","ImmutableBuffer"] [])] String)
gopurs_runtime.Box(Node_Buffer_Immutable_ShowImpl)
var _Gopurs_Node_Buffer_Immutable_Size = // TAST: (Func [(ADT ["Node","Buffer","Immutable","ImmutableBuffer"] [])] Int)
gopurs_runtime.Box(Node_Buffer_Immutable_Size)
var _Gopurs_Node_Buffer_Immutable_SliceImpl = // TAST: (ADT ["Data","Function","Uncurried","Fn3"] [Int, Int, (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] [])])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Node_Buffer_Immutable_SliceImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Buffer_Immutable_ToArray = // TAST: (Func [(ADT ["Node","Buffer","Immutable","ImmutableBuffer"] [])] (Array Int))
gopurs_runtime.Box(Node_Buffer_Immutable_ToArray)
var _Gopurs_Node_Buffer_Immutable_ToArrayBuffer = // TAST: (Func [(ADT ["Node","Buffer","Immutable","ImmutableBuffer"] [])] (ADT ["Data","ArrayBuffer","Types","ArrayBuffer"] []))
gopurs_runtime.Box(Node_Buffer_Immutable_ToArrayBuffer)
var _Gopurs_Node_Buffer_Immutable_ToStringImpl = // TAST: (ADT ["Data","Function","Uncurried","Fn2"] [String, (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), String])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Buffer_Immutable_ToStringImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Buffer_Immutable_ToStringSubImpl = // TAST: (ADT ["Data","Function","Uncurried","Fn4"] [(ADT ["Node","Encoding","Encoding"] []), Int, Int, (ADT ["Node","Buffer","Immutable","ImmutableBuffer"] []), String])
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Node_Buffer_Immutable_ToStringSubImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})

// --- Boxed-result FFI workers ---
func Node_Buffer_Immutable_CompareImpl_nativeWorker(arg0 any, arg1 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Buffer_Immutable_CompareImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
}

func Node_Buffer_Immutable_ConcatToLength_nativeWorker(arg0 any, arg1 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Buffer_Immutable_ConcatToLength(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
}

func Node_Buffer_Immutable_EqImpl_nativeWorker(arg0 any, arg1 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Buffer_Immutable_EqImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
}

func Node_Buffer_Immutable_FromStringImpl_nativeWorker(arg0 any, arg1 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Buffer_Immutable_FromStringImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
}

func Node_Buffer_Immutable_GetAtOffsetImpl_nativeWorker(arg0 any, arg1 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Buffer_Immutable_GetAtOffsetImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
}

func Node_Buffer_Immutable_ReadImpl_nativeWorker(arg0 any, arg1 any, arg2 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Node_Buffer_Immutable_ReadImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
}

func Node_Buffer_Immutable_ReadStringImpl_nativeWorker(arg0 any, arg1 any, arg2 any, arg3 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Node_Buffer_Immutable_ReadStringImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
}

func Node_Buffer_Immutable_SliceImpl_nativeWorker(arg0 any, arg1 any, arg2 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Node_Buffer_Immutable_SliceImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
}

func Node_Buffer_Immutable_ToStringImpl_nativeWorker(arg0 any, arg1 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Buffer_Immutable_ToStringImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
}

func Node_Buffer_Immutable_ToStringSubImpl_nativeWorker(arg0 any, arg1 any, arg2 any, arg3 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Node_Buffer_Immutable_ToStringSubImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
}
