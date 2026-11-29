package purescript


 

// Native Go implementation of the CoreFn type-table decode + resolve path. Same algorithm and same output representation as
// PureScript.Backend.Optimizer.CoreFn.TypeTable.decodeTypeTableST, but with
// direct control flow and native intermediate values instead of ST monad
// plumbing, Maybe/Either layers and per-step closures.
//
// Json.purs calls DecodeTypeTableImpl from the Go backend; the JavaScript
// backend keeps the validated PureScript implementation in TypeTable.purs.

import (
	"math"
	"sort"
	"strings"
	"sync"
	"unicode/utf16"
	"unsafe"

	"gopurs/output/gopurs_runtime"
)

// Value tags used by the constructors below. They mirror the generated
// accessors byte for byte.
const (
	ntTagLeft  = 3711209382
	ntTagRight = 2465973597
	ntTagJust  = 930809136
	ntTagAny   = 1114223517

	ntTagTypeMismatch = 2887704423
	ntTagAtKey        = 1896025177
	ntTagMissingValue = 3199441748
)

// ExprType constructor tags.
const (
	ntTagInt             = 2329251128
	ntTagNumber          = 3913280584
	ntTagString          = 3888012862
	ntTagChar            = 988402323
	ntTagBoolean         = 1622340175
	ntTagUnit            = 1184101581
	ntTagTypeLevelString = 1716839120
	ntTagArrayType       = 3898516306
	ntTagTypeVar         = 2740186550
	ntTagADT             = 2722479098
	ntTagTypeApp         = 463633618
	ntTagFunc            = 4071879509
	ntTagRow             = 2829620449
	ntTagRecord          = 286668774
	ntTagForAll          = 1096143921
	ntTagConstrainedType = 3148489123
)

func ntStaticValue(tag int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: tag}
}

func ntJust(value gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagJust, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, value})}
}

func ntLeft(err gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagLeft, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, err})}
}

func ntRight(value gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagRight, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, value})}
}

func ntTypeMismatch(msg string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagTypeMismatch, UnsafePtr: unsafe.Pointer(&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, msg})}
}

func ntMissingValue() gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagMissingValue}
}

func ntAtKey(key string, err gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagAtKey, UnsafePtr: unsafe.Pointer(&Constructor_Data_Argonaut_Decode_Error_AtKey{1, key, err})}
}

func ntTypeVar(name string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagTypeVar, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeVar{1, name})}
}

func ntTypeLevelString(value string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagTypeLevelString, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeLevelString{1, value})}
}

func ntADT(name string, fqn []string, args []gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagADT, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_ADT{1, name, fqn, args})}
}

func ntTypeApp(base gopurs_runtime.Value, args []gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagTypeApp, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeApp{1, base, args})}
}

func ntFunc(args []gopurs_runtime.Value, ret gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagFunc, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_Func{1, args, ret})}
}

func ntArrayType(element gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagArrayType, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_Array{1, element})}
}

func ntRecordType(row gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagRecord, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_Record{1, row})}
}

func ntRowType(fields []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], tail *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagRow, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_Row{1, fields, tail})}
}

func ntForAll(vars []string, body gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagForAll, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_ForAll{1, vars, body})}
}

func ntConstrainedType(constraints []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], body gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagConstrainedType, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_ConstrainedType{1, constraints, body})}
}

// ntNative converts a parsed-JSON value into its native Go form. Parsed JSON
// lives as plain Go values behind TypeAny boxes, so the object and array cases
// usually return the existing map/slice without copying.
func ntNative(input any) any {
	switch v := input.(type) {
	case gopurs_runtime.Value:
		switch v.Type {
		case gopurs_runtime.TypeAny:
			if v.UnsafePtr == nil {
				return nil
			}
			return ntNative(*(*any)(v.UnsafePtr))
		case gopurs_runtime.TypeString:
			return v.StrVal()
		case gopurs_runtime.TypeFloat:
			return v.FloatVal()
		case gopurs_runtime.TypeInt:
			return float64(v.IntVal)
		case gopurs_runtime.TypeBool:
			return v.IntVal != 0
		case gopurs_runtime.TypeArray:
			if v.UnsafePtr == nil {
				return []any{}
			}
			arr := *(*[]gopurs_runtime.Value)(v.UnsafePtr)
			out := make([]any, len(arr))
			for i := range arr {
				out[i] = ntNative(arr[i])
			}
			return out
		default:
			return nil
		}
	default:
		return input
	}
}

func ntIsNull(input any) (bool, bool) {
	switch ntNative(input).(type) {
	case nil:
		return true, true
	case bool:
		return false, true
	case string:
		return false, true
	case float64:
		return false, true
	case []any:
		return false, true
	case map[string]any, gopurs_runtime.JSONObject:
		return false, true
	}
	return false, false
}

// Int.fromNumber: (n | 0) === n, i.e. an exact integer within Int range.
func ntInt(input any) (int64, gopurs_runtime.Value, bool) {
	f, ok := ntNative(input).(float64)
	if !ok {
		return 0, ntTypeMismatch("Failed decode"), false
	}
	if f != float64(int64(f)) {
		return 0, ntTypeMismatch("Int"), false
	}
	n := int64(f)
	if n < -2147483648 || n > 2147483647 {
		return 0, ntTypeMismatch("Int"), false
	}
	return n, gopurs_runtime.Value{}, true
}

// Borrow compact parsed objects and ordinary Foreign.Object maps uniformly.
type ntObject = gopurs_runtime.JSONObjectView

func ntObjectOf(raw any) (ntObject, bool) { return gopurs_runtime.ReadJSONObject(raw) }

// TypeTable.decodeString accepts PSString's JSON encoding: ordinary strings,
// or arrays of UTF-16 code units when the frontend cannot encode a scalar
// string. Unlike the expression literal decoder, units must fit in 16 bits.
// Combine pairs, preserving isolated surrogates in the native WTF-8 form.
func ntPSString(raw any) (string, bool) {
	if value, ok := ntNative(raw).(string); ok {
		return value, true
	}
	elements, ok := ntNative(raw).([]any)
	if !ok {
		return "", false
	}
	var builder strings.Builder
	var high int64 = -1
	for _, element := range elements {
		unit, _, ok := ntInt(element)
		if !ok || unit < 0 || unit > 0xFFFF {
			return "", false
		}
		if high != -1 {
			if unit >= 0xDC00 && unit <= 0xDFFF {
				builder.WriteRune(utf16.DecodeRune(rune(high), rune(unit)))
				high = -1
				continue
			}
			appendWTF8Json(&builder, high)
			high = -1
		}
		if unit >= 0xD800 && unit <= 0xDBFF {
			high = unit
		} else {
			appendWTF8Json(&builder, unit)
		}
	}
	if high != -1 {
		appendWTF8Json(&builder, high)
	}
	return builder.String(), true
}

func ntStringField(obj ntObject, key string) (string, gopurs_runtime.Value, bool) {
	raw, ok := obj.Lookup(key)
	if !ok {
		return "", ntAtKey(key, ntMissingValue()), false
	}
	value, ok := ntPSString(raw)
	if !ok {
		return "", ntAtKey(key, ntTypeMismatch("Failed decode")), false
	}
	return value, gopurs_runtime.Value{}, true
}

func ntIntField(obj ntObject, key string) (int64, gopurs_runtime.Value, bool) {
	raw, ok := obj.Lookup(key)
	if !ok {
		return 0, ntAtKey(key, ntMissingValue()), false
	}
	value, err, ok := ntInt(raw)
	if !ok {
		return 0, ntAtKey(key, err), false
	}
	return value, gopurs_runtime.Value{}, true
}

func (t *ntTable) ntStringArrayField(obj ntObject, key string) ([]string, gopurs_runtime.Value, bool) {
	raw, ok := obj.Lookup(key)
	if !ok {
		return nil, ntAtKey(key, ntMissingValue()), false
	}
	arr, ok := ntNative(raw).([]any)
	if !ok {
		return nil, ntAtKey(key, ntTypeMismatch("Failed decode")), false
	}
	n := len(arr)
	if n == 0 {
		return nil, gopurs_runtime.Value{}, true
	}
	var out []string
	if n <= 32 {
		if len(t.strSlab) < n {
			t.strSlab = make([]string, 64)
		}
		out = t.strSlab[:n:n]
		t.strSlab = t.strSlab[n:]
	} else {
		out = make([]string, n)
	}
	for i, element := range arr {
		value, ok := ntNative(element).(string)
		if !ok {
			return nil, ntAtKey(key, ntTypeMismatch("Failed decode")), false
		}
		out[i] = value
	}
	return out, gopurs_runtime.Value{}, true
}

func (t *ntTable) ntIntArrayField(obj ntObject, key string) ([]int64, gopurs_runtime.Value, bool) {
	raw, ok := obj.Lookup(key)
	if !ok {
		return nil, ntAtKey(key, ntMissingValue()), false
	}
	arr, ok := ntNative(raw).([]any)
	if !ok {
		return nil, ntAtKey(key, ntTypeMismatch("Failed decode")), false
	}
	n := len(arr)
	if n == 0 {
		return nil, gopurs_runtime.Value{}, true
	}
	start := len(t.argsSlab)
	if start+n <= cap(t.argsSlab) {
		t.argsSlab = t.argsSlab[:start+n]
	} else {
		newCap := cap(t.argsSlab) * 2
		if newCap < start+n {
			newCap = start + n
		}
		grown := make([]int64, start+n, newCap)
		copy(grown, t.argsSlab)
		t.argsSlab = grown
	}
	out := t.argsSlab[start : start+n : start+n]
	for i, element := range arr {
		value, err, ok := ntInt(element)
		if !ok {
			return nil, ntAtKey(key, err), false
		}
		out[i] = value
	}
	return out, gopurs_runtime.Value{}, true
}

type ntFieldRef struct {
	label  string
	typeId int64
}

type ntConstraintRef struct {
	fqn  []string
	args []int64
}

const (
	ntRefStatic uint8 = iota
	ntRefADT
	ntRefTypeApp
	ntRefFunc
	ntRefArray
	ntRefRecord
	ntRefRow
	ntRefForAll
	ntRefConstrained
)

const (
	ntTailNone uint8 = iota
	ntTailJust
	ntTailError
)

const (
	ntBodyOK uint8 = iota
	ntBodyError
)

type ntRef struct {
	kind     uint8
	ok       bool
	tailKind uint8
	bodyKind uint8
	argsOK   bool

	// Variant-exclusive payloads share storage. value holds a static type,
	// a decode failure (!ok), or the deferred args/tail/body failure selected
	// by the flags above. Their resolution/error precedence remains distinct.
	value gopurs_runtime.Value
	name  string
	names []string // ADT qualified name or ForAll variables
	args  []int64  // ADT, TypeApp or Func arguments
	link  int64    // constructor, return, element, row, tail or body reference

	fields      []ntFieldRef
	constraints []ntConstraintRef
}

func (t *ntTable) decodeRef(raw any) ntRef {
	if s, ok := raw.(string); ok {
		switch s {
		case "Int":
			return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagInt)}
		case "Number":
			return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagNumber)}
		case "String":
			return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagString)}
		case "Char":
			return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagChar)}
		case "Boolean":
			return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagBoolean)}
		case "Unit":
			return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagUnit)}
		case "Any":
			return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagAny)}
		default:
			return ntRef{value: ntTypeMismatch("ExprType")}
		}
	}
	obj, ok := ntObjectOf(raw)
	if !ok {
		return ntRef{value: ntTypeMismatch("ExprType")}
	}
	typRaw, hasType := obj.Lookup("type")
	typ, typOK := ntNative(typRaw).(string)
	if !hasType || !typOK {
		if tvRaw, ok := obj.Lookup("TypeVar"); ok {
			if name, ok := ntNative(tvRaw).(string); ok {
				return ntRef{ok: true, kind: ntRefStatic, value: t.mkTypeVar(name)}
			}
		}
		return ntRef{value: ntAtKey("type", ntMissingValue())}
	}
	switch typ {
	case "Adt":
		fqn, err, ok := t.ntStringArrayField(obj, "fqn")
		if !ok {
			return ntRef{value: err}
		}
		args, err, ok := t.ntIntArrayField(obj, "args")
		if !ok {
			return ntRef{value: err}
		}
		return ntRef{ok: true, kind: ntRefADT, name: t.joinDot(fqn), names: fqn, args: args}
	case "TypeApp":
		ctor, err, ok := ntIntField(obj, "constructor")
		if !ok {
			return ntRef{value: err}
		}
		args, argsErr, argsOK := t.ntIntArrayField(obj, "args")
		return ntRef{ok: true, kind: ntRefTypeApp, link: ctor, args: args, argsOK: argsOK, value: argsErr}
	case "Func":
		args, err, ok := t.ntIntArrayField(obj, "args")
		if !ok {
			return ntRef{value: err}
		}
		ret, err, ok := ntIntField(obj, "ret")
		if !ok {
			return ntRef{value: err}
		}
		return ntRef{ok: true, kind: ntRefFunc, args: args, link: ret}
	case "Array":
		el, err, ok := ntIntField(obj, "element")
		if !ok {
			return ntRef{value: err}
		}
		return ntRef{ok: true, kind: ntRefArray, link: el}
	case "TypeVar":
		name, err, ok := ntStringField(obj, "name")
		if !ok {
			return ntRef{value: err}
		}
		return ntRef{ok: true, kind: ntRefStatic, value: t.mkTypeVar(name)}
	case "Record":
		row, err, ok := ntIntField(obj, "row")
		if !ok {
			return ntRef{value: err}
		}
		return ntRef{ok: true, kind: ntRefRecord, link: row}
	case "Row":
		fields, err, ok := t.ntDecodeFields(obj)
		if !ok {
			return ntRef{value: err}
		}
		ref := ntRef{ok: true, kind: ntRefRow, fields: fields, tailKind: ntTailNone}
		if tailRaw, present := obj.Lookup("tail"); present {
			if isNull, known := ntIsNull(tailRaw); !known {
				return ntRef{value: ntAtKey("tail", ntTypeMismatch("Failed decode"))}
			} else if !isNull {
				tail, tailErr, ok := ntInt(tailRaw)
				if !ok {
					ref.tailKind = ntTailError
					ref.value = tailErr
				} else {
					ref.tailKind = ntTailJust
					ref.link = tail
				}
			}
		}
		return ref
	case "ForAll":
		vars, err, ok := t.ntStringArrayField(obj, "vars")
		if !ok {
			return ntRef{value: err}
		}
		body, err, ok := ntIntField(obj, "body")
		if !ok {
			return ntRef{value: err}
		}
		return ntRef{ok: true, kind: ntRefForAll, names: vars, link: body}
	case "ConstrainedType":
		constraints, err, ok := t.ntDecodeConstraints(obj)
		if !ok {
			return ntRef{value: err}
		}
		ref := ntRef{ok: true, kind: ntRefConstrained, constraints: constraints}
		bodyRaw, present := obj.Lookup("body")
		if !present {
			ref.bodyKind = ntBodyError
			ref.value = ntAtKey("body", ntMissingValue())
			return ref
		}
		body, bodyErr, ok := ntInt(bodyRaw)
		if !ok {
			ref.bodyKind = ntBodyError
			ref.value = ntAtKey("body", bodyErr)
			return ref
		}
		ref.link = body
		return ref
	case "TypeLevelString":
		value, err, ok := ntStringField(obj, "value")
		if !ok {
			return ntRef{value: err}
		}
		return ntRef{ok: true, kind: ntRefStatic, value: ntTypeLevelString(value)}
	case "Int":
		return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagInt)}
	case "Number":
		return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagNumber)}
	case "String":
		return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagString)}
	case "Char":
		return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagChar)}
	case "Boolean":
		return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagBoolean)}
	case "Unit":
		return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagUnit)}
	case "Any":
		return ntRef{ok: true, kind: ntRefStatic, value: ntStaticValue(ntTagAny)}
	default:
		return ntRef{value: ntTypeMismatch("ExprType")}
	}
}

func (t *ntTable) ntDecodeFields(obj ntObject) ([]ntFieldRef, gopurs_runtime.Value, bool) {
	raw, ok := obj.Lookup("fields")
	if !ok {
		return nil, ntAtKey("fields", ntMissingValue()), false
	}
	arr, ok := ntNative(raw).([]any)
	if !ok {
		return nil, ntAtKey("fields", ntTypeMismatch("Failed decode")), false
	}
	n := len(arr)
	if n == 0 {
		return nil, gopurs_runtime.Value{}, true
	}
	start := len(t.fieldRefSlab)
	if start+n <= cap(t.fieldRefSlab) {
		t.fieldRefSlab = t.fieldRefSlab[:start+n]
	} else {
		newCap := cap(t.fieldRefSlab) * 2
		if newCap < start+n {
			newCap = start + n
		}
		grown := make([]ntFieldRef, start+n, newCap)
		copy(grown, t.fieldRefSlab)
		t.fieldRefSlab = grown
	}
	out := t.fieldRefSlab[start : start+n : start+n]
	for i, element := range arr {
		field, ok := ntObjectOf(ntNative(element))
		if !ok {
			return nil, ntAtKey("fields", ntTypeMismatch("Failed decode")), false
		}
		label, err, ok := ntStringField(field, "label")
		if !ok {
			return nil, ntAtKey("fields", err), false
		}
		typeId, err, ok := ntIntField(field, "type")
		if !ok {
			return nil, ntAtKey("fields", err), false
		}
		out[i] = ntFieldRef{label: label, typeId: typeId}
	}
	return out, gopurs_runtime.Value{}, true
}

func (t *ntTable) ntDecodeConstraints(obj ntObject) ([]ntConstraintRef, gopurs_runtime.Value, bool) {
	raw, ok := obj.Lookup("constraints")
	if !ok {
		return nil, ntAtKey("constraints", ntMissingValue()), false
	}
	arr, ok := ntNative(raw).([]any)
	if !ok {
		return nil, ntAtKey("constraints", ntTypeMismatch("Failed decode")), false
	}
	n := len(arr)
	if n == 0 {
		return nil, gopurs_runtime.Value{}, true
	}
	start := len(t.conRefSlab)
	if start+n <= cap(t.conRefSlab) {
		t.conRefSlab = t.conRefSlab[:start+n]
	} else {
		newCap := cap(t.conRefSlab) * 2
		if newCap < start+n {
			newCap = start + n
		}
		grown := make([]ntConstraintRef, start+n, newCap)
		copy(grown, t.conRefSlab)
		t.conRefSlab = grown
	}
	out := t.conRefSlab[start : start+n : start+n]
	for i, element := range arr {
		constraint, ok := ntObjectOf(ntNative(element))
		if !ok {
			return nil, ntAtKey("constraints", ntTypeMismatch("Failed decode")), false
		}
		fqn, err, ok := t.ntStringArrayField(constraint, "fqn")
		if !ok {
			return nil, ntAtKey("constraints", err), false
		}
		args, err, ok := t.ntIntArrayField(constraint, "args")
		if !ok {
			return nil, ntAtKey("constraints", err), false
		}
		out[i] = ntConstraintRef{fqn: fqn, args: args}
	}
	return out, gopurs_runtime.Value{}, true
}

// ntResult is the native shape of Maybe (Either err a). ok=false is Nothing.
type ntResult struct {
	ok    bool
	right bool
	value gopurs_runtime.Value
	slice []gopurs_runtime.Value
}

type ntTableScratch struct {
	refs         []ntRef
	pending      []int64
	state        []uint8
	argsSlab     []int64
	fieldRefSlab []ntFieldRef
	conRefSlab   []ntConstraintRef
}

var ntTableScratchPool = sync.Pool{}

type ntTable struct {
	refs         []ntRef
	pending      []int64
	state        []uint8
	argsSlab     []int64
	fieldRefSlab []ntFieldRef
	conRefSlab   []ntConstraintRef
	// state distinguishes a stored error (1) from a resolved type (2).
	values []gopurs_runtime.Value

	// Per-table call-local output slabs (small chunks, never pooled across calls).
	valSlab      []gopurs_runtime.Value
	strSlab      []string
	joinChunk    []byte
	funcChunk    []Constructor_PureScript_Backend_Optimizer_CoreFn_Func
	forAllChunk  []Constructor_PureScript_Backend_Optimizer_CoreFn_ForAll
	conChunk     []Constructor_PureScript_Backend_Optimizer_CoreFn_ConstrainedType
	adtChunk     []Constructor_PureScript_Backend_Optimizer_CoreFn_ADT
	tvarChunk    []Constructor_PureScript_Backend_Optimizer_CoreFn_TypeVar
	tappChunk    []Constructor_PureScript_Backend_Optimizer_CoreFn_TypeApp
	arrChunk     []Constructor_PureScript_Backend_Optimizer_CoreFn_Array
	recChunk     []Constructor_PureScript_Backend_Optimizer_CoreFn_Record
	rowChunk     []Constructor_PureScript_Backend_Optimizer_CoreFn_Row
	justChunk    []Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	tupFieldCh   []Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tupConCh     []Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	fieldPtrSlab []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	conPtrSlab   []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
}

func (t *ntTable) joinDot(parts []string) string {
	n := len(parts)
	if n == 0 {
		return ""
	}
	if n == 1 {
		return parts[0]
	}
	total := n - 1
	for _, p := range parts {
		total += len(p)
	}
	var dst []byte
	if total <= 512 {
		if cap(t.joinChunk)-len(t.joinChunk) < total {
			t.joinChunk = make([]byte, 0, 1024)
		}
		off := len(t.joinChunk)
		t.joinChunk = t.joinChunk[:off+total]
		dst = t.joinChunk[off : off+total]
	} else {
		dst = make([]byte, total)
	}
	pos := 0
	for i, p := range parts {
		if i > 0 {
			dst[pos] = '.'
			pos++
		}
		pos += copy(dst[pos:], p)
	}
	return unsafe.String(&dst[0], total)
}

func (t *ntTable) mkTypeVar(name string) gopurs_runtime.Value {
	if len(t.tvarChunk) == 0 {
		t.tvarChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_TypeVar, 32)
	}
	slot := &t.tvarChunk[0]
	t.tvarChunk = t.tvarChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_TypeVar{1, name}
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagTypeVar, UnsafePtr: unsafe.Pointer(slot)}
}

func (t *ntTable) mkADT(name string, fqn []string, args []gopurs_runtime.Value) gopurs_runtime.Value {
	if len(t.adtChunk) == 0 {
		t.adtChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_ADT, 32)
	}
	slot := &t.adtChunk[0]
	t.adtChunk = t.adtChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_ADT{1, name, fqn, args}
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagADT, UnsafePtr: unsafe.Pointer(slot)}
}

func (t *ntTable) mkTypeApp(base gopurs_runtime.Value, args []gopurs_runtime.Value) gopurs_runtime.Value {
	if len(t.tappChunk) == 0 {
		t.tappChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_TypeApp, 32)
	}
	slot := &t.tappChunk[0]
	t.tappChunk = t.tappChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_TypeApp{1, base, args}
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagTypeApp, UnsafePtr: unsafe.Pointer(slot)}
}

func (t *ntTable) mkFunc(args []gopurs_runtime.Value, ret gopurs_runtime.Value) gopurs_runtime.Value {
	if len(t.funcChunk) == 0 {
		t.funcChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_Func, 32)
	}
	slot := &t.funcChunk[0]
	t.funcChunk = t.funcChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_Func{1, args, ret}
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagFunc, UnsafePtr: unsafe.Pointer(slot)}
}

func (t *ntTable) mkArrayType(element gopurs_runtime.Value) gopurs_runtime.Value {
	if len(t.arrChunk) == 0 {
		t.arrChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_Array, 16)
	}
	slot := &t.arrChunk[0]
	t.arrChunk = t.arrChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_Array{1, element}
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagArrayType, UnsafePtr: unsafe.Pointer(slot)}
}

func (t *ntTable) mkRecordType(row gopurs_runtime.Value) gopurs_runtime.Value {
	if len(t.recChunk) == 0 {
		t.recChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_Record, 16)
	}
	slot := &t.recChunk[0]
	t.recChunk = t.recChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_Record{1, row}
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagRecord, UnsafePtr: unsafe.Pointer(slot)}
}

func (t *ntTable) mkRowType(fields []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], tail *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
	if len(t.rowChunk) == 0 {
		t.rowChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_Row, 16)
	}
	slot := &t.rowChunk[0]
	t.rowChunk = t.rowChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_Row{1, fields, tail}
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagRow, UnsafePtr: unsafe.Pointer(slot)}
}

func (t *ntTable) mkForAll(vars []string, body gopurs_runtime.Value) gopurs_runtime.Value {
	if len(t.forAllChunk) == 0 {
		t.forAllChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_ForAll, 32)
	}
	slot := &t.forAllChunk[0]
	t.forAllChunk = t.forAllChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_ForAll{1, vars, body}
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagForAll, UnsafePtr: unsafe.Pointer(slot)}
}

func (t *ntTable) mkConstrainedType(constraints []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], body gopurs_runtime.Value) gopurs_runtime.Value {
	if len(t.conChunk) == 0 {
		t.conChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_ConstrainedType, 32)
	}
	slot := &t.conChunk[0]
	t.conChunk = t.conChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_ConstrainedType{1, constraints, body}
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagConstrainedType, UnsafePtr: unsafe.Pointer(slot)}
}

func (t *ntTable) mkJustPtr(val gopurs_runtime.Value) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if len(t.justChunk) == 0 {
		t.justChunk = make([]Constructor_Data_Maybe_Just[gopurs_runtime.Value], 16)
	}
	slot := &t.justChunk[0]
	t.justChunk = t.justChunk[1:]
	*slot = Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, val}
	return slot
}

func (t *ntTable) mkFieldTuple(label string, val gopurs_runtime.Value) *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
	if len(t.tupFieldCh) == 0 {
		t.tupFieldCh = make([]Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], 32)
	}
	slot := &t.tupFieldCh[0]
	t.tupFieldCh = t.tupFieldCh[1:]
	*slot = Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, label, val}
	return slot
}

func (t *ntTable) mkConstraintTuple(fqn []string, args []gopurs_runtime.Value) *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
	if len(t.tupConCh) == 0 {
		t.tupConCh = make([]Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], 32)
	}
	slot := &t.tupConCh[0]
	t.tupConCh = t.tupConCh[1:]
	*slot = Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]{1, fqn, args}
	return slot
}

func (t *ntTable) allocFieldPtrs(n int) []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
	if n == 0 {
		return nil
	}
	if n <= 16 {
		if len(t.fieldPtrSlab) < n {
			t.fieldPtrSlab = make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], 64)
		}
		out := t.fieldPtrSlab[:n:n]
		t.fieldPtrSlab = t.fieldPtrSlab[n:]
		return out
	}
	return make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], n)
}

func (t *ntTable) allocConPtrs(n int) []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
	if n == 0 {
		return nil
	}
	if n <= 16 {
		if len(t.conPtrSlab) < n {
			t.conPtrSlab = make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], 64)
		}
		out := t.conPtrSlab[:n:n]
		t.conPtrSlab = t.conPtrSlab[n:]
		return out
	}
	return make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], n)
}

func (t *ntTable) set(id int64, result ntResult) {
	t.values[id] = result.value
	if result.right {
		t.state[id] = 2
	} else {
		t.state[id] = 1
	}
}

func (t *ntTable) resolveId(id int64, force bool) ntResult {
	// Peek semantics: an out-of-range index reads as an unresolved entry.
	if id < 0 || id >= int64(len(t.state)) {
		if force {
			return ntResult{ok: true, right: true, value: ntStaticValue(ntTagAny)}
		}
		return ntResult{}
	}
	switch t.state[id] {
	case 2:
		return ntResult{ok: true, right: true, value: t.values[id]}
	case 1:
		return ntResult{ok: true, right: false, value: t.values[id]}
	}
	if force {
		return ntResult{ok: true, right: true, value: ntStaticValue(ntTagAny)}
	}
	return ntResult{}
}

// Resolution only reads settled states. An unresolved argument dominates every
// argument error; otherwise the first error in argument order wins.
func (t *ntTable) checkArgs(args []int64, force bool) ntResult {
	firstErr := gopurs_runtime.Value{}
	hasErr := false
	for _, id := range args {
		resolved := t.resolveId(id, force)
		if !resolved.ok {
			return ntResult{}
		}
		if !resolved.right {
			if !hasErr {
				firstErr = resolved.value
				hasErr = true
			}
			continue
		}
	}
	if hasErr {
		return ntResult{ok: true, right: false, value: firstErr}
	}
	return ntResult{ok: true, right: true}
}

// Materialize only after all dependencies needed by the constructor are ready.
func (t *ntTable) argumentValues(args []int64, force bool) []gopurs_runtime.Value {
	n := len(args)
	if n == 0 {
		return nil
	}
	var values []gopurs_runtime.Value
	if n <= 32 {
		if len(t.valSlab) < n {
			t.valSlab = make([]gopurs_runtime.Value, 128)
		}
		values = t.valSlab[:n:n]
		t.valSlab = t.valSlab[n:]
	} else {
		values = make([]gopurs_runtime.Value, n)
	}
	for i, id := range args {
		values[i] = t.resolveId(id, force).value
	}
	return values
}

func (t *ntTable) resolveArgs(args []int64, force bool) ntResult {
	result := t.checkArgs(args, force)
	if result.ok && result.right {
		result.slice = t.argumentValues(args, force)
	}
	return result
}

func (t *ntTable) resolveType(ref *ntRef, force bool) ntResult {
	if !ref.ok {
		return ntResult{ok: true, right: false, value: ref.value}
	}
	switch ref.kind {
	case ntRefStatic:
		return ntResult{ok: true, right: true, value: ref.value}
	case ntRefADT:
		args := t.resolveArgs(ref.args, force)
		if !args.ok {
			return ntResult{}
		}
		if !args.right {
			return args
		}
		return ntResult{ok: true, right: true, value: t.mkADT(ref.name, ref.names, args.slice)}
	case ntRefTypeApp:
		ctor := t.resolveId(ref.link, force)
		if !ctor.ok {
			return ntResult{}
		}
		if !ctor.right {
			return ctor
		}
		if !ref.argsOK {
			return ntResult{ok: true, right: false, value: ref.value}
		}
		args := t.resolveArgs(ref.args, force)
		if !args.ok {
			return ntResult{}
		}
		if !args.right {
			return args
		}
		return ntResult{ok: true, right: true, value: t.mkTypeApp(ctor.value, args.slice)}
	case ntRefFunc:
		args := t.checkArgs(ref.args, force)
		ret := t.resolveId(ref.link, force)
		if args.ok && !args.right {
			return args
		}
		if ret.ok && !ret.right {
			return ret
		}
		if args.ok && ret.ok {
			return ntResult{ok: true, right: true, value: t.mkFunc(t.argumentValues(ref.args, force), ret.value)}
		}
		return ntResult{}
	case ntRefArray:
		element := t.resolveId(ref.link, force)
		if !element.ok {
			return ntResult{}
		}
		if !element.right {
			return element
		}
		return ntResult{ok: true, right: true, value: t.mkArrayType(element.value)}
	case ntRefRecord:
		row := t.resolveId(ref.link, force)
		if !row.ok {
			return ntResult{}
		}
		if !row.right {
			return row
		}
		return ntResult{ok: true, right: true, value: t.mkRecordType(row.value)}
	case ntRefRow:
		firstErr := ntResult{ok: true, right: true}
		for _, refField := range ref.fields {
			field := t.resolveId(refField.typeId, force)
			if !field.ok {
				return ntResult{}
			}
			if !field.right && firstErr.right {
				firstErr = field
			}
		}
		if !firstErr.right {
			return firstErr
		}
		var tailValue *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
		switch ref.tailKind {
		case ntTailError:
			return ntResult{ok: true, right: false, value: ref.value}
		case ntTailNone:
		default:
			tail := t.resolveId(ref.link, force)
			if !tail.ok {
				return ntResult{}
			}
			if !tail.right {
				return tail
			}
			tailValue = t.mkJustPtr(tail.value)
		}
		fields := t.allocFieldPtrs(len(ref.fields))
		for i, field := range ref.fields {
			fields[i] = t.mkFieldTuple(field.label, t.resolveId(field.typeId, force).value)
		}
		return ntResult{ok: true, right: true, value: t.mkRowType(fields, tailValue)}
	case ntRefForAll:
		body := t.resolveId(ref.link, force)
		if !body.ok {
			return ntResult{}
		}
		if !body.right {
			return body
		}
		return ntResult{ok: true, right: true, value: t.mkForAll(ref.names, body.value)}
	case ntRefConstrained:
		firstErr := ntResult{ok: true, right: true}
		for _, refConstraint := range ref.constraints {
			constraint := t.checkArgs(refConstraint.args, force)
			if !constraint.ok {
				return ntResult{}
			}
			if !constraint.right && firstErr.right {
				firstErr = constraint
			}
		}
		if !firstErr.right {
			return firstErr
		}
		if ref.bodyKind == ntBodyError {
			return ntResult{ok: true, right: false, value: ref.value}
		}
		body := t.resolveId(ref.link, force)
		if !body.ok {
			return ntResult{}
		}
		if !body.right {
			return body
		}
		constraints := t.allocConPtrs(len(ref.constraints))
		for i, constraint := range ref.constraints {
			constraints[i] = t.mkConstraintTuple(constraint.fqn, t.argumentValues(constraint.args, force))
		}
		return ntResult{ok: true, right: true, value: t.mkConstrainedType(constraints, body.value)}
	}
	return ntResult{}
}

func (t *ntTable) settle() {
	for {
		indices := t.pending
		if len(indices) == 0 {
			return
		}
		// Stable in-place compaction only overwrites indices already visited.
		next := indices[:0]
		for _, id := range indices {
			resolved := t.resolveType(&t.refs[id], false)
			if resolved.ok {
				t.set(id, resolved)
			} else {
				next = append(next, id)
			}
		}
		t.pending = next
		if len(next) >= len(indices) {
			return
		}
	}
}

// DecodeTypeTableImpl has the same observable behaviour as the generated
// CoreFn.Json.decodeTypeTable: a JsonDecode (Array ExprType) Either value.
func PureScript_Backend_Optimizer_CoreFn_Json_DecodeTypeTableImpl(json gopurs_runtime.Value) gopurs_runtime.Value {
	if json.Type == gopurs_runtime.TypeAny && json.UnsafePtr != nil {
		if arr, ok := (*(*any)(json.UnsafePtr)).([]any); ok {
			return decodeTypeTableNative(arr)
		}
	}
	if json.Type != gopurs_runtime.TypeArray || json.UnsafePtr == nil {
		return ntLeft(ntTypeMismatch("Array"))
	}
	values := *(*[]gopurs_runtime.Value)(json.UnsafePtr)
	entries := make([]any, len(values))
	for i := range values {
		entries[i] = ntNative(values[i])
	}
	return decodeTypeTableNative(entries)
}

// decodeTypeTableNative resolves an already-unwrapped table: native JSON
// entries from the module decoder are used directly, without boxing them.
func decodeTypeTableNative(raw any) gopurs_runtime.Value {
	entries, ok := raw.([]any)
	if !ok {
		return ntLeft(ntTypeMismatch("Array"))
	}
	count := len(entries)
	var scratch *ntTableScratch
	if v := ntTableScratchPool.Get(); v != nil {
		scratch = v.(*ntTableScratch)
	} else {
		scratch = &ntTableScratch{}
	}
	if cap(scratch.refs) < count {
		scratch.refs = make([]ntRef, count)
	} else {
		scratch.refs = scratch.refs[:count]
	}
	if cap(scratch.pending) < count {
		scratch.pending = make([]int64, count)
	} else {
		scratch.pending = scratch.pending[:count]
	}
	if cap(scratch.state) < count {
		scratch.state = make([]uint8, count)
	} else {
		scratch.state = scratch.state[:count]
		clear(scratch.state)
	}
	wantArgs := count * 2
	if wantArgs < 64 {
		wantArgs = 64
	}
	if cap(scratch.argsSlab) < wantArgs {
		scratch.argsSlab = make([]int64, 0, wantArgs)
	} else {
		scratch.argsSlab = scratch.argsSlab[:0]
	}
	if cap(scratch.fieldRefSlab) < 32 {
		scratch.fieldRefSlab = make([]ntFieldRef, 0, 32)
	} else {
		scratch.fieldRefSlab = scratch.fieldRefSlab[:0]
	}
	if cap(scratch.conRefSlab) < 32 {
		scratch.conRefSlab = make([]ntConstraintRef, 0, 32)
	} else {
		scratch.conRefSlab = scratch.conRefSlab[:0]
	}
	table := &ntTable{
		refs:         scratch.refs,
		pending:      scratch.pending,
		state:        scratch.state,
		argsSlab:     scratch.argsSlab,
		fieldRefSlab: scratch.fieldRefSlab,
		conRefSlab:   scratch.conRefSlab,
		values:       make([]gopurs_runtime.Value, count),
	}
	defer func() {
		clear(scratch.refs)
		clear(table.fieldRefSlab)
		clear(table.conRefSlab)
		scratch.argsSlab = table.argsSlab[:0]
		scratch.fieldRefSlab = table.fieldRefSlab[:0]
		scratch.conRefSlab = table.conRefSlab[:0]
		if cap(scratch.refs) <= 1<<18 && cap(scratch.pending) <= 1<<18 && cap(scratch.state) <= 1<<18 && cap(scratch.argsSlab) <= 1<<19 && cap(scratch.fieldRefSlab) <= 1<<17 && cap(scratch.conRefSlab) <= 1<<17 {
			ntTableScratchPool.Put(scratch)
		}
	}()
	for i := range entries {
		table.refs[i] = table.decodeRef(entries[i])
		table.pending[i] = int64(i)
	}
	table.settle()
	for len(table.pending) > 0 {
		id := table.pending[0]
		table.pending = table.pending[1:]
		resolved := table.resolveType(&table.refs[id], true)
		if !resolved.ok {
			resolved = ntResult{ok: true, right: false, value: ntTypeMismatch("Cycle")}
		}
		table.set(id, resolved)
		table.settle()
	}
	out := table.values
	for i := range out {
		switch table.state[i] {
		case 2:
		case 1:
			return ntLeft(out[i])
		default:
			return ntLeft(ntTypeMismatch("Unresolved Type (Cycle Deadlock)"))
		}
	}
	return ntRight(gopurs_runtime.Array(out))
}

func PureScript_Backend_Optimizer_CoreFn_Json_IsNonNegativeInteger(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0 && math.Trunc(value) == value
}

// DecodeArrayImpl runs the element loop of decodeArray directly and builds the
// result array natively, preserving the first-error AtIndex behaviour. The
// PureScript fallback argument is only used by the JavaScript backend.
func PureScript_Backend_Optimizer_CoreFn_Json_DecodeArrayImpl(fallback gopurs_runtime.Value, decoder gopurs_runtime.Value, arrValue gopurs_runtime.Value) gopurs_runtime.Value {
	_ = fallback
	var src []gopurs_runtime.Value
	if arrValue.Type == gopurs_runtime.TypeArray && arrValue.UnsafePtr != nil {
		src = *(*[]gopurs_runtime.Value)(arrValue.UnsafePtr)
	}
	out := make([]gopurs_runtime.Value, 0, len(src))
	for ix := range src {
		resolved := gopurs_runtime.Apply(decoder, src[ix])
		if resolved.Type == 9 && resolved.IntVal == ntTagLeft && resolved.UnsafePtr != nil {
			return ntLeft(ntAtIndex(int64(ix), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(resolved.UnsafePtr).V0))
		}
		out = append(out, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(resolved.UnsafePtr).V0)
	}
	return ntRight(gopurs_runtime.Array(out))
}

func ntAtIndex(ix int64, inner gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1044667600, UnsafePtr: unsafe.Pointer(&Constructor_Data_Argonaut_Decode_Error_AtIndex{1, ix, inner})}
}

// ---------------------------------------------------------------------------
// Native annotation path (decodeAnnWithUsage and its helpers).
// ---------------------------------------------------------------------------

const (
	ndTagMetaIsConstructor  = 1236880537
	ndTagMetaIsNewtype      = 3161528437
	ndTagMetaIsTypeClass    = 1540863599
	ndTagMetaIsForeign      = 1924226543
	ndTagMetaIsWhere        = 1433852540
	ndTagMetaIsSyntheticApp = 1233478451
	ndTagProductType        = 331491576
	ndTagSumType            = 3677658296
)

type ndFailure struct {
	err gopurs_runtime.Value
}

func ndPublic(message string) *ndFailure {
	return &ndFailure{err: ntTypeMismatch(message)}
}

func ndAtKey(key string, failure *ndFailure) *ndFailure {
	return &ndFailure{err: ntAtKey(key, failure.err)}
}

func ndNothing() gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: ntTagJust}
}

func ndNullable(raw any) bool {
	return raw == nil
}

// ndNumber mirrors decodeNumber.
func ndNumber(raw any) (float64, *ndFailure) {
	switch value := raw.(type) {
	case float64:
		return value, nil
	case int64:
		return float64(value), nil
	}
	return 0, ndPublic("Number")
}

// ndInt mirrors decodeInt: decodeNumber followed by Int.fromNumber.
func ndInt(raw any) (int64, *ndFailure) {
	number, failure := ndNumber(raw)
	if failure != nil {
		return 0, failure
	}
	value := int64(number)
	if float64(value) != number || value < -2147483648 || value > 2147483647 {
		return 0, ndPublic("Int")
	}
	return value, nil
}

// ndNonNegativeBound mirrors isNonNegativeInteger.
func ndNonNegativeBound(number float64) bool {
	return number == number && !math.IsInf(number, 0) && number >= 0 && math.Trunc(number) == number
}

func ndString(raw any) (string, *ndFailure) {
	if value, ok := raw.(string); ok {
		return value, nil
	}
	return "", ndPublic("String")
}

func ndBoolean(raw any) (bool, *ndFailure) {
	if value, ok := raw.(bool); ok {
		return value, nil
	}
	return false, ndPublic("Boolean")
}

func ndObject(raw any) (ntObject, *ndFailure) {
	if value, ok := ntObjectOf(raw); ok {
		return value, nil
	}
	return ntObject{}, ndPublic("Object")
}

func ndReify(value any) any {
	return ntNative(value)
}

// ndElementDecoder decodes one JSON value.
type ndElementDecoder func(raw any) (gopurs_runtime.Value, *ndFailure)

// ndArray mirrors decodeArray: first error wins and is wrapped in AtIndex.
func ndArray(raw any) ([]any, *ndFailure) {
	switch value := ndReify(raw).(type) {
	case []any:
		return value, nil
	case []gopurs_runtime.Value:
		out := make([]any, len(value))
		for i := range value {
			out[i] = ntNative(value[i])
		}
		return out, nil
	}
	return nil, ndPublic("Array")
}

func ndArrayOf(raw any, decode ndElementDecoder) ([]gopurs_runtime.Value, *ndFailure) {
	elements, failure := ndArray(raw)
	if failure != nil {
		return nil, failure
	}
	out := make([]gopurs_runtime.Value, 0, len(elements))
	for index, element := range elements {
		value, failure := decode(element)
		if failure != nil {
			return nil, &ndFailure{err: ntAtIndex(int64(index), failure.err)}
		}
		out = append(out, value)
	}
	return out, nil
}

// ndField mirrors getField: an absent key is MissingValue, a failure is wrapped
// in AtKey.
func ndField(obj ntObject, key string, decode ndElementDecoder) (gopurs_runtime.Value, *ndFailure) {
	raw, present := obj.Lookup(key)
	if !present {
		return gopurs_runtime.Value{}, &ndFailure{err: ntAtKey(key, ntMissingValue())}
	}
	value, failure := decode(raw)
	if failure != nil {
		return gopurs_runtime.Value{}, ndAtKey(key, failure)
	}
	return value, nil
}

// ndOptionalField mirrors getFieldOptional': absent or null is Nothing and
// decoding failures are not wrapped.
func ndOptionalField(obj ntObject, key string, decode ndElementDecoder) (gopurs_runtime.Value, *ndFailure) {
	raw, present := obj.Lookup(key)
	if !present || ndNullable(ndReify(raw)) {
		return ndNothing(), nil
	}
	value, failure := decode(raw)
	if failure != nil {
		return gopurs_runtime.Value{}, ndAtKey(key, failure)
	}
	return ntJust(value), nil
}

// ndConstructorType mirrors decodeConstructorType.
func ndConstructorType(raw any) (gopurs_runtime.Value, *ndFailure) {
	name, failure := ndString(ndReify(raw))
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	switch name {
	case "ProductType":
		return gopurs_runtime.Value{Type: 9, IntVal: ndTagProductType}, nil
	case "SumType":
		return gopurs_runtime.Value{Type: 9, IntVal: ndTagSumType}, nil
	}
	return gopurs_runtime.Value{}, ndPublic("ConstructorType")
}

// ndMeta mirrors decodeMeta.
func ndMeta(raw any) (gopurs_runtime.Value, *ndFailure) {
	obj, failure := ndObject(ndReify(raw))
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	kind, failure := ndField(obj, "metaType", func(value any) (gopurs_runtime.Value, *ndFailure) {
		name, failure := ndString(ndReify(value))
		if failure != nil {
			return gopurs_runtime.Value{}, failure
		}
		return gopurs_runtime.Str(name), nil
	})
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	switch kind.StrVal() {
	case "IsConstructor":
		constructorType, failure := ndField(obj, "constructorType", ndConstructorType)
		if failure != nil {
			return gopurs_runtime.Value{}, failure
		}
		rawIdentifiers, present := obj.Lookup("identifiers")
		if !present {
			return gopurs_runtime.Value{}, &ndFailure{err: ntAtKey("identifiers", ntMissingValue())}
		}
		names, failure := ndArrayOf(rawIdentifiers, func(element any) (gopurs_runtime.Value, *ndFailure) {
			name, failure := ndString(ndReify(element))
			if failure != nil {
				return gopurs_runtime.Value{}, failure
			}
			return gopurs_runtime.Str(name), nil
		})
		if failure != nil {
			return gopurs_runtime.Value{}, ndAtKey("identifiers", failure)
		}
		identifiers := make([]string, len(names))
		for i, name := range names {
			identifiers[i] = name.StrVal()
		}
		return gopurs_runtime.Value{Type: 9, IntVal: ndTagMetaIsConstructor, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_IsConstructor{1, uint32(constructorType.IntVal), identifiers})}, nil
	case "IsNewtype":
		return gopurs_runtime.Value{Type: 9, IntVal: ndTagMetaIsNewtype}, nil
	case "IsTypeClassConstructor":
		return gopurs_runtime.Value{Type: 9, IntVal: ndTagMetaIsTypeClass}, nil
	case "IsForeign":
		return gopurs_runtime.Value{Type: 9, IntVal: ndTagMetaIsForeign}, nil
	case "IsWhere":
		return gopurs_runtime.Value{Type: 9, IntVal: ndTagMetaIsWhere}, nil
	case "IsSyntheticApp":
		return gopurs_runtime.Value{Type: 9, IntVal: ndTagMetaIsSyntheticApp}, nil
	}
	return gopurs_runtime.Value{}, ndPublic("Meta")
}

var (
	cndKeysAnn             = gopurs_runtime.InternRecordKeys4("meta", "sourceUsage", "span", "type")
	cndKeysSourceBindingId = gopurs_runtime.InternRecordKeys2("bindingId", "moduleName")
	cndKeysBindingUsage    = gopurs_runtime.InternRecordKeys3("binding", "hasEscapingUseContext", "maxUses")
	cndKeysVariableUse     = gopurs_runtime.InternRecordKeys2("binding", "lastLocalUse")
	cndKeysSourceUsage     = gopurs_runtime.InternRecordKeys2("bindingUsage", "variableUse")
	cndKeysPos             = gopurs_runtime.InternRecordKeys2("column", "line")
	cndKeysSpan            = gopurs_runtime.InternRecordKeys3("end", "path", "start")
	cndKeysDataCtor        = gopurs_runtime.InternRecordKeys2("fields", "name")
	cndKeysDataDecl        = gopurs_runtime.InternRecordKeys3("constructors", "name", "vars")
	cndKeysClassDecl       = gopurs_runtime.InternRecordKeys4("methods", "name", "superclasses", "vars")
)

// ndSourceBindingId mirrors decodeSourceBindingId.
func ndSourceBindingId(moduleName string, raw any) (gopurs_runtime.Value, *ndFailure) {
	number, failure := ndNumber(ndReify(raw))
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	bindingID := int64(number)
	if float64(bindingID) != number || bindingID < -2147483648 || bindingID > 2147483647 || bindingID < 0 {
		return gopurs_runtime.Value{}, ndPublic("nonnegative source bindingId within Int range")
	}
	return gopurs_runtime.RecordShape2(cndKeysSourceBindingId, gopurs_runtime.Int(bindingID), gopurs_runtime.Str(moduleName)), nil
}

// ndUsageBound mirrors decodeUsageBound: a non-negative integral number is
// accepted, Int.fromNumber may still yield Nothing.
func ndUsageBound(raw any) (gopurs_runtime.Value, *ndFailure) {
	number, failure := ndNumber(ndReify(raw))
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	if !ndNonNegativeBound(number) {
		return gopurs_runtime.Value{}, ndPublic("nonnegative integral maxUses")
	}
	value := int64(number)
	if float64(value) != number || value > 2147483647 {
		return ndNothing(), nil
	}
	return ntJust(gopurs_runtime.Int(value)), nil
}

// ndBindingUsage mirrors decodeBindingUsage.
func ndBindingUsage(moduleName string, raw any) (gopurs_runtime.Value, *ndFailure) {
	obj, failure := ndObject(ndReify(raw))
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	binding, failure := ndField(obj, "bindingId", func(value any) (gopurs_runtime.Value, *ndFailure) {
		return ndSourceBindingId(moduleName, value)
	})
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	nested, failure := ndOptionalField(obj, "maxUses", ndUsageBound)
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	// join: Maybe (Maybe Int) -> Maybe Int
	maxUses := nested
	if nested.Type == 9 && nested.IntVal == ntTagJust && nested.UnsafePtr != nil {
		maxUses = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nested.UnsafePtr).V0
	} else {
		maxUses = ndNothing()
	}
	escaping, failure := ndOptionalField(obj, "hasEscapingUseContext", func(value any) (gopurs_runtime.Value, *ndFailure) {
		flag, failure := ndBoolean(ndReify(value))
		if failure != nil {
			return gopurs_runtime.Value{}, failure
		}
		return gopurs_runtime.Bool(flag), nil
	})
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	return gopurs_runtime.RecordShape3(cndKeysBindingUsage, binding, escaping, maxUses), nil
}

// ndVariableUse mirrors decodeVariableUse.
func ndVariableUse(moduleName string, raw any) (gopurs_runtime.Value, *ndFailure) {
	obj, failure := ndObject(ndReify(raw))
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	binding, failure := ndField(obj, "bindingId", func(value any) (gopurs_runtime.Value, *ndFailure) {
		return ndSourceBindingId(moduleName, value)
	})
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	lastLocalUse, failure := ndOptionalField(obj, "lastLocalUse", func(value any) (gopurs_runtime.Value, *ndFailure) {
		flag, failure := ndBoolean(ndReify(value))
		if failure != nil {
			return gopurs_runtime.Value{}, failure
		}
		if !flag {
			return gopurs_runtime.Value{}, ndPublic("lastLocalUse true or null")
		}
		return gopurs_runtime.Bool(true), nil
	})
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	return gopurs_runtime.RecordShape2(cndKeysVariableUse, binding, lastLocalUse), nil
}

// ndSourceUsage mirrors decodeSourceUsage.
func ndSourceUsage(moduleName string, obj ntObject) (gopurs_runtime.Value, *ndFailure) {
	bindingUsage, failure := ndOptionalField(obj, "bindingUsage", func(value any) (gopurs_runtime.Value, *ndFailure) {
		return ndBindingUsage(moduleName, value)
	})
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	variableUse, failure := ndOptionalField(obj, "variableUse", func(value any) (gopurs_runtime.Value, *ndFailure) {
		return ndVariableUse(moduleName, value)
	})
	if failure != nil {
		return gopurs_runtime.Value{}, failure
	}
	if bindingUsage.UnsafePtr == nil && variableUse.UnsafePtr == nil {
		return ndNothing(), nil
	}
	return ntJust(gopurs_runtime.RecordShape2(cndKeysSourceUsage, bindingUsage, variableUse)), nil
}

// DecodeAnnWithUsageImpl mirrors decodeAnnWithUsage. The PureScript fallback
// argument is only used by the JavaScript backend.
func PureScript_Backend_Optimizer_CoreFn_Json_DecodeAnnWithUsageImpl(fallback gopurs_runtime.Value, moduleName gopurs_runtime.Value, typeTable gopurs_runtime.Value, path gopurs_runtime.Value, json gopurs_runtime.Value) gopurs_runtime.Value {
	_ = fallback
	_ = path
	obj, failure := ndObject(ntNative(json))
	if failure != nil {
		return ntLeft(failure.err)
	}
	name := moduleName.StrVal()
	meta, failure := ndOptionalField(obj, "meta", ndMeta)
	if failure != nil {
		return ntLeft(failure.err)
	}
	typeValue := ndNothing()
	rawType, present := obj.Lookup("type")
	if present && !ndNullable(ndReify(rawType)) {
		typeID, failure := ndInt(ndReify(rawType))
		if failure != nil {
			return ntLeft(failure.err)
		}
		if typeTable.Type == gopurs_runtime.TypeArray && typeTable.UnsafePtr != nil {
			types := *(*[]gopurs_runtime.Value)(typeTable.UnsafePtr)
			if typeID >= 0 && typeID < int64(len(types)) {
				typeValue = ntJust(types[typeID])
			}
		}
	}
	sourceUsage, failure := ndSourceUsage(name, obj)
	if failure != nil {
		return ntLeft(failure.err)
	}
	ann := gopurs_runtime.RecordShape4(cndKeysAnn,
		meta, sourceUsage, Get_PureScript_Backend_Optimizer_CoreFn_emptySpan(), typeValue)
	return ntRight(ann)
}

// ---------------------------------------------------------------------------
// Native CoreFn module decoder (decodeModule and all its helpers).
//
// The PureScript decoder stays the JavaScript implementation (through the
// fallback argument) and the reference for the canonical representation. Cold
// helpers whose generated specialisation is intricate (source spans, the
// foreign Map) are called through their generated functions.
// ---------------------------------------------------------------------------

const (
	cndTagJust              = 930809136
	cndTagLeft              = 3711209382
	cndTagRight             = 2465973597
	cndTagTuple             = 2339352186
	cndTagQualified         = 2183844549
	cndTagReExport          = 243426072
	cndTagNonRec            = 776125136
	cndTagRec               = 2111926015
	cndTagBinding           = 74370570
	cndTagExprVar           = 2055675025
	cndTagExprLit           = 232770309
	cndTagExprConstructor   = 697214492
	cndTagExprAccessor      = 3638357773
	cndTagExprUpdate        = 2514985317
	cndTagExprAbs           = 2721098116
	cndTagExprApp           = 519619125
	cndTagExprCase          = 2509734720
	cndTagExprLet           = 2588226569
	cndTagExprTypeApp       = 3654600589
	cndTagCaseAlternative   = 4007425008
	cndTagUnconditional     = 2417754510
	cndTagGuarded           = 1315856655
	cndTagGuard             = 1255105998
	cndTagBinderNull        = 3395565766
	cndTagBinderVar         = 1586641112
	cndTagBinderNamed       = 1365461886
	cndTagBinderConstructor = 1517657301
	cndTagBinderLit         = 1587391820
	cndTagLitInt            = 2360006889
	cndTagLitNumber         = 2070212633
	cndTagLitString         = 4269186735
	cndTagLitChar           = 4076406626
	cndTagLitBoolean        = 3580262718
	cndTagLitArray          = 2075623491
	cndTagLitRecord         = 3197411319
	cndTagProp              = 1651896758
	cndTagLineComment       = 3900658198
	cndTagBlockComment      = 4163130993
	cndTagTypeMismatch      = 2887704423
	cndTagAtIndex           = 1044667600
)

type cndFailure struct {
	err gopurs_runtime.Value
}

func cndFail(message string) {
	panic(cndFailure{err: ntTypeMismatch(message)})
}

func cndFailValue(err gopurs_runtime.Value) {
	panic(cndFailure{err: err})
}

func cndTry(run func() gopurs_runtime.Value) (result gopurs_runtime.Value, failure *cndFailure) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if captured, ok := recovered.(cndFailure); ok {
				failure = &captured
				return
			}
			panic(recovered)
		}
	}()
	return run(), nil
}

func cndTryString(run func() string) (result string, failure *cndFailure) {
	if value, captured := cndTry(func() gopurs_runtime.Value { return gopurs_runtime.Str(run()) }); captured != nil {
		return "", captured
	} else {
		return value.StrVal(), nil
	}
}

func cndNothing() gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagJust}
}

func cndJust(value gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagJust, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, value})}
}

func cndIsJust(value gopurs_runtime.Value) bool {
	return value.Type == 9 && value.IntVal == cndTagJust && value.UnsafePtr != nil
}

func cndFromJust(value gopurs_runtime.Value) gopurs_runtime.Value {
	return (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(value.UnsafePtr).V0
}

func cndLeftPayload(value gopurs_runtime.Value) gopurs_runtime.Value {
	return (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(value.UnsafePtr).V0
}

func cndIsLeft(value gopurs_runtime.Value) bool {
	return value.Type == 9 && value.IntVal == cndTagLeft && value.UnsafePtr != nil
}

func cndLeft(err gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagLeft, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, err})}
}

func cndRight(value gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagRight, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, value})}
}

func cndArray(values []gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Array(values)
}

func cndValues(value gopurs_runtime.Value) []gopurs_runtime.Value {
	if value.Type == gopurs_runtime.TypeArray && value.UnsafePtr != nil {
		return *(*[]gopurs_runtime.Value)(value.UnsafePtr)
	}
	return nil
}

func cndTuple(first, second gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagTuple, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, first, second})}
}

func cndStringArray(values []string) gopurs_runtime.Value {
	out := make([]gopurs_runtime.Value, len(values))
	for i, value := range values {
		out[i] = gopurs_runtime.Str(value)
	}
	return gopurs_runtime.Array(out)
}

func cndStrings(value gopurs_runtime.Value) []string {
	items := cndValues(value)
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = item.StrVal()
	}
	return out
}

// ---- JSON accessors with the PureScript error messages ----

func cndString(raw any) string {
	if value, ok := ntNative(raw).(string); ok {
		return value
	}
	cndFail("String")
	return ""
}

func cndNumber(raw any) float64 {
	switch value := ntNative(raw).(type) {
	case float64:
		return value
	case int64:
		return float64(value)
	}
	cndFail("Number")
	return 0
}

func cndBoolean(raw any) bool {
	if value, ok := ntNative(raw).(bool); ok {
		return value
	}
	cndFail("Boolean")
	return false
}

func cndInt(raw any) int64 {
	number := cndNumber(raw)
	value := int64(number)
	if float64(value) != number || value < -2147483648 || value > 2147483647 {
		cndFail("Int")
	}
	return value
}

func cndObject(raw any) ntObject {
	if value, ok := ntObjectOf(ntNative(raw)); ok {
		return value
	}
	cndFail("Object")
	return ntObject{}
}

func cndElements(raw any) []any {
	switch value := ntNative(raw).(type) {
	case []any:
		return value
	case []gopurs_runtime.Value:
		out := make([]any, len(value))
		for i := range value {
			out[i] = ntNative(value[i])
		}
		return out
	}
	cndFail("Array")
	return nil
}

func cndIsNull(raw any) bool {
	return ntNative(raw) == nil
}

type cndPathFrame struct {
	isIndex bool
	key     string
	index   int64
}

var (
	cndJustMetaIsNewtype      = gopurs_runtime.Value{Type: 9, IntVal: cndTagJust, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: ndTagMetaIsNewtype}})}
	cndJustMetaIsTypeClass    = gopurs_runtime.Value{Type: 9, IntVal: cndTagJust, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: ndTagMetaIsTypeClass}})}
	cndJustMetaIsForeign      = gopurs_runtime.Value{Type: 9, IntVal: cndTagJust, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: ndTagMetaIsForeign}})}
	cndJustMetaIsWhere        = gopurs_runtime.Value{Type: 9, IntVal: cndTagJust, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: ndTagMetaIsWhere}})}
	cndJustMetaIsSyntheticApp = gopurs_runtime.Value{Type: 9, IntVal: cndTagJust, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: ndTagMetaIsSyntheticApp}})}
	cndJustBoolTrue           = gopurs_runtime.Value{Type: 9, IntVal: cndTagJust, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Bool(true)})}
	cndJustBoolFalse          = gopurs_runtime.Value{Type: 9, IntVal: cndTagJust, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Bool(false)})}
	cndJustSmallIntSlots      = [16]Constructor_Data_Maybe_Just[gopurs_runtime.Value]{
		{1, gopurs_runtime.Int(0)}, {1, gopurs_runtime.Int(1)}, {1, gopurs_runtime.Int(2)}, {1, gopurs_runtime.Int(3)},
		{1, gopurs_runtime.Int(4)}, {1, gopurs_runtime.Int(5)}, {1, gopurs_runtime.Int(6)}, {1, gopurs_runtime.Int(7)},
		{1, gopurs_runtime.Int(8)}, {1, gopurs_runtime.Int(9)}, {1, gopurs_runtime.Int(10)}, {1, gopurs_runtime.Int(11)},
		{1, gopurs_runtime.Int(12)}, {1, gopurs_runtime.Int(13)}, {1, gopurs_runtime.Int(14)}, {1, gopurs_runtime.Int(15)},
	}
)

// cndCtx holds per-decode path frames (so the happy path uses zero defer/recover
// and zero closures) plus call-local slab chunks for high-frequency AST nodes.
type cndCtx struct {
	moduleName string
	typeTable  []gopurs_runtime.Value
	typeJusts  []Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	emptySpan  gopurs_runtime.Value
	path       [64]cndPathFrame
	depth      int
	overflow   []cndPathFrame

	justChunk  []Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	justStrCh  []Constructor_Data_Maybe_Just[string]
	qualChunk  []Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string]
	rec2Chunk  []gopurs_runtime.RecordData2
	rec3Chunk  []gopurs_runtime.RecordData3
	rec4Chunk  []gopurs_runtime.RecordData4
	varChunk   []Constructor_PureScript_Backend_Optimizer_CoreFn_ExprVar[gopurs_runtime.Value]
	appChunk   []Constructor_PureScript_Backend_Optimizer_CoreFn_ExprApp[gopurs_runtime.Value]
	absChunk   []Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAbs[gopurs_runtime.Value]
	litChunk   []Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLit[gopurs_runtime.Value]
	tappChunk  []Constructor_PureScript_Backend_Optimizer_CoreFn_ExprTypeApp[gopurs_runtime.Value]
	accChunk   []Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAccessor[gopurs_runtime.Value]
	caseChunk  []Constructor_PureScript_Backend_Optimizer_CoreFn_ExprCase[gopurs_runtime.Value]
	letChunk   []Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLet[gopurs_runtime.Value]
	bindChunk  []Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]
	nonRecCh   []Constructor_PureScript_Backend_Optimizer_CoreFn_NonRec[gopurs_runtime.Value]
	altChunk   []Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]
	uncChunk   []Constructor_PureScript_Backend_Optimizer_CoreFn_Unconditional[gopurs_runtime.Value]
	bvarChunk  []Constructor_PureScript_Backend_Optimizer_CoreFn_BinderVar[gopurs_runtime.Value]
	bnullChunk []Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNull[gopurs_runtime.Value]
	bctorChunk []Constructor_PureScript_Backend_Optimizer_CoreFn_BinderConstructor[gopurs_runtime.Value]
	valHdrs    [][]gopurs_runtime.Value
	valSlab    []gopurs_runtime.Value
}

func (c *cndCtx) pushKey(key string) {
	if c.depth < len(c.path) {
		c.path[c.depth] = cndPathFrame{key: key}
	} else {
		c.overflow = append(c.overflow, cndPathFrame{key: key})
	}
	c.depth++
}

func (c *cndCtx) pushIndex(index int64) {
	if c.depth < len(c.path) {
		c.path[c.depth] = cndPathFrame{isIndex: true, index: index}
	} else {
		c.overflow = append(c.overflow, cndPathFrame{isIndex: true, index: index})
	}
	c.depth++
}

func (c *cndCtx) pop() {
	c.depth--
	if c.depth >= len(c.path) {
		c.overflow = c.overflow[:c.depth-len(c.path)]
	}
}

func (c *cndCtx) wrapFrom(saved int, err gopurs_runtime.Value) gopurs_runtime.Value {
	for i := c.depth - 1; i >= saved; i-- {
		var f cndPathFrame
		if i < len(c.path) {
			f = c.path[i]
		} else {
			f = c.overflow[i-len(c.path)]
		}
		if f.isIndex {
			err = ntAtIndex(f.index, err)
		} else {
			err = ntAtKey(f.key, err)
		}
	}
	c.depth = saved
	if saved < len(c.path) {
		c.overflow = c.overflow[:0]
	} else {
		c.overflow = c.overflow[:saved-len(c.path)]
	}
	return err
}

func (c *cndCtx) try(run func() gopurs_runtime.Value) (result gopurs_runtime.Value, failure *cndFailure) {
	saved := c.depth
	defer func() {
		if recovered := recover(); recovered != nil {
			if captured, ok := recovered.(cndFailure); ok {
				failure = &cndFailure{err: c.wrapFrom(saved, captured.err)}
				return
			}
			panic(recovered)
		}
	}()
	return run(), nil
}

func (c *cndCtx) alt(first func() gopurs_runtime.Value, second func() gopurs_runtime.Value) gopurs_runtime.Value {
	if value, failure := c.try(first); failure == nil {
		return value
	}
	return second()
}

func (c *cndCtx) just(value gopurs_runtime.Value) gopurs_runtime.Value {
	if len(c.justChunk) == 0 {
		c.justChunk = make([]Constructor_Data_Maybe_Just[gopurs_runtime.Value], 32)
	}
	slot := &c.justChunk[0]
	c.justChunk = c.justChunk[1:]
	*slot = Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, value}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagJust, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) justBool(b bool) gopurs_runtime.Value {
	if b {
		return cndJustBoolTrue
	}
	return cndJustBoolFalse
}

func (c *cndCtx) justInt(v int64) gopurs_runtime.Value {
	if uint64(v) < uint64(len(cndJustSmallIntSlots)) {
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagJust, UnsafePtr: unsafe.Pointer(&cndJustSmallIntSlots[v])}
	}
	return c.just(gopurs_runtime.Int(v))
}

func (c *cndCtx) justString(value string) *Constructor_Data_Maybe_Just[string] {
	if len(c.justStrCh) == 0 {
		c.justStrCh = make([]Constructor_Data_Maybe_Just[string], 32)
	}
	slot := &c.justStrCh[0]
	c.justStrCh = c.justStrCh[1:]
	*slot = Constructor_Data_Maybe_Just[string]{1, value}
	return slot
}

func (c *cndCtx) mkQualified(mod *Constructor_Data_Maybe_Just[string], ident string) *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string] {
	if len(c.qualChunk) == 0 {
		c.qualChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string], 64)
	}
	slot := &c.qualChunk[0]
	c.qualChunk = c.qualChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string]{1, mod, ident}
	return slot
}

func (c *cndCtx) rec2(keys *gopurs_runtime.RecordKeys2, v0, v1 gopurs_runtime.Value) gopurs_runtime.Value {
	if len(c.rec2Chunk) == 0 {
		c.rec2Chunk = make([]gopurs_runtime.RecordData2, 32)
	}
	slot := &c.rec2Chunk[0]
	c.rec2Chunk = c.rec2Chunk[1:]
	*slot = gopurs_runtime.RecordData2{RecordKeys2: keys, V0: v0, V1: v1}
	return gopurs_runtime.Value{Type: gopurs_runtime.TypeRecord2, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) rec3(keys *gopurs_runtime.RecordKeys3, v0, v1, v2 gopurs_runtime.Value) gopurs_runtime.Value {
	if len(c.rec3Chunk) == 0 {
		c.rec3Chunk = make([]gopurs_runtime.RecordData3, 16)
	}
	slot := &c.rec3Chunk[0]
	c.rec3Chunk = c.rec3Chunk[1:]
	*slot = gopurs_runtime.RecordData3{RecordKeys3: keys, V0: v0, V1: v1, V2: v2}
	return gopurs_runtime.Value{Type: gopurs_runtime.TypeRecord3, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) rec4(keys *gopurs_runtime.RecordKeys4, v0, v1, v2, v3 gopurs_runtime.Value) gopurs_runtime.Value {
	if len(c.rec4Chunk) == 0 {
		c.rec4Chunk = make([]gopurs_runtime.RecordData4, 64)
	}
	slot := &c.rec4Chunk[0]
	c.rec4Chunk = c.rec4Chunk[1:]
	*slot = gopurs_runtime.RecordData4{RecordKeys4: keys, V0: v0, V1: v1, V2: v2, V3: v3}
	return gopurs_runtime.Value{Type: gopurs_runtime.TypeRecord4, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) allocValues(n int) []gopurs_runtime.Value {
	if n == 0 {
		return nil
	}
	if n <= 16 {
		if len(c.valSlab) < n {
			c.valSlab = make([]gopurs_runtime.Value, 64)
		}
		out := c.valSlab[:n:n]
		c.valSlab = c.valSlab[n:]
		return out
	}
	return make([]gopurs_runtime.Value, n)
}

func (c *cndCtx) arrayValue(items []gopurs_runtime.Value) gopurs_runtime.Value {
	if len(items) == 0 {
		return gopurs_runtime.Array(nil)
	}
	if len(c.valHdrs) == 0 {
		c.valHdrs = make([][]gopurs_runtime.Value, 32)
	}
	hdr := &c.valHdrs[0]
	c.valHdrs = c.valHdrs[1:]
	*hdr = items
	return gopurs_runtime.Value{Type: gopurs_runtime.TypeArray, UnsafePtr: unsafe.Pointer(hdr)}
}

func (c *cndCtx) mkExprVar(ann gopurs_runtime.Value, qual *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string]) gopurs_runtime.Value {
	if len(c.varChunk) == 0 {
		c.varChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_ExprVar[gopurs_runtime.Value], 64)
	}
	slot := &c.varChunk[0]
	c.varChunk = c.varChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_ExprVar[gopurs_runtime.Value]{1, ann, qual}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagExprVar, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) mkExprApp(ann, fn, arg gopurs_runtime.Value) gopurs_runtime.Value {
	if len(c.appChunk) == 0 {
		c.appChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_ExprApp[gopurs_runtime.Value], 64)
	}
	slot := &c.appChunk[0]
	c.appChunk = c.appChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_ExprApp[gopurs_runtime.Value]{1, ann, fn, arg}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagExprApp, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) mkExprAbs(ann gopurs_runtime.Value, arg string, body gopurs_runtime.Value) gopurs_runtime.Value {
	if len(c.absChunk) == 0 {
		c.absChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAbs[gopurs_runtime.Value], 32)
	}
	slot := &c.absChunk[0]
	c.absChunk = c.absChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAbs[gopurs_runtime.Value]{1, ann, arg, body}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagExprAbs, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) mkExprLit(ann, lit gopurs_runtime.Value) gopurs_runtime.Value {
	if len(c.litChunk) == 0 {
		c.litChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLit[gopurs_runtime.Value], 32)
	}
	slot := &c.litChunk[0]
	c.litChunk = c.litChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLit[gopurs_runtime.Value]{1, ann, lit}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagExprLit, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) mkExprTypeApp(ann, inner, typ gopurs_runtime.Value) gopurs_runtime.Value {
	if len(c.tappChunk) == 0 {
		c.tappChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_ExprTypeApp[gopurs_runtime.Value], 32)
	}
	slot := &c.tappChunk[0]
	c.tappChunk = c.tappChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_ExprTypeApp[gopurs_runtime.Value]{1, ann, inner, typ}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagExprTypeApp, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) mkExprAccessor(ann, inner gopurs_runtime.Value, field string) gopurs_runtime.Value {
	if len(c.accChunk) == 0 {
		c.accChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAccessor[gopurs_runtime.Value], 16)
	}
	slot := &c.accChunk[0]
	c.accChunk = c.accChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAccessor[gopurs_runtime.Value]{1, ann, inner, field}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagExprAccessor, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) mkExprCase(ann gopurs_runtime.Value, values []gopurs_runtime.Value, alts []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]) gopurs_runtime.Value {
	if len(c.caseChunk) == 0 {
		c.caseChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_ExprCase[gopurs_runtime.Value], 16)
	}
	slot := &c.caseChunk[0]
	c.caseChunk = c.caseChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_ExprCase[gopurs_runtime.Value]{1, ann, values, alts}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagExprCase, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) mkExprLet(ann gopurs_runtime.Value, binds []gopurs_runtime.Value, body gopurs_runtime.Value) gopurs_runtime.Value {
	if len(c.letChunk) == 0 {
		c.letChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLet[gopurs_runtime.Value], 16)
	}
	slot := &c.letChunk[0]
	c.letChunk = c.letChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLet[gopurs_runtime.Value]{1, ann, binds, body}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagExprLet, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) mkBinding(ann gopurs_runtime.Value, ident string, expr gopurs_runtime.Value) *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value] {
	if len(c.bindChunk) == 0 {
		c.bindChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value], 32)
	}
	slot := &c.bindChunk[0]
	c.bindChunk = c.bindChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]{1, ann, ident, expr}
	return slot
}

func (c *cndCtx) mkNonRec(b *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]) gopurs_runtime.Value {
	if len(c.nonRecCh) == 0 {
		c.nonRecCh = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_NonRec[gopurs_runtime.Value], 32)
	}
	slot := &c.nonRecCh[0]
	c.nonRecCh = c.nonRecCh[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_NonRec[gopurs_runtime.Value]{1, b}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagNonRec, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) mkCaseAlt(binders []gopurs_runtime.Value, result gopurs_runtime.Value) *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value] {
	if len(c.altChunk) == 0 {
		c.altChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value], 16)
	}
	slot := &c.altChunk[0]
	c.altChunk = c.altChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]{1, binders, result}
	return slot
}

func (c *cndCtx) mkUnconditional(expr gopurs_runtime.Value) gopurs_runtime.Value {
	if len(c.uncChunk) == 0 {
		c.uncChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_Unconditional[gopurs_runtime.Value], 16)
	}
	slot := &c.uncChunk[0]
	c.uncChunk = c.uncChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_Unconditional[gopurs_runtime.Value]{1, expr}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagUnconditional, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) mkBinderVar(ann gopurs_runtime.Value, ident string) gopurs_runtime.Value {
	if len(c.bvarChunk) == 0 {
		c.bvarChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_BinderVar[gopurs_runtime.Value], 32)
	}
	slot := &c.bvarChunk[0]
	c.bvarChunk = c.bvarChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_BinderVar[gopurs_runtime.Value]{1, ann, ident}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagBinderVar, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) mkBinderNull(ann gopurs_runtime.Value) gopurs_runtime.Value {
	if len(c.bnullChunk) == 0 {
		c.bnullChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNull[gopurs_runtime.Value], 16)
	}
	slot := &c.bnullChunk[0]
	c.bnullChunk = c.bnullChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNull[gopurs_runtime.Value]{1, ann}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagBinderNull, UnsafePtr: unsafe.Pointer(slot)}
}

func (c *cndCtx) mkBinderConstructor(ann gopurs_runtime.Value, tyn, con *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string], binders []gopurs_runtime.Value) gopurs_runtime.Value {
	if len(c.bctorChunk) == 0 {
		c.bctorChunk = make([]Constructor_PureScript_Backend_Optimizer_CoreFn_BinderConstructor[gopurs_runtime.Value], 16)
	}
	slot := &c.bctorChunk[0]
	c.bctorChunk = c.bctorChunk[1:]
	*slot = Constructor_PureScript_Backend_Optimizer_CoreFn_BinderConstructor[gopurs_runtime.Value]{1, ann, tyn, con, binders}
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagBinderConstructor, UnsafePtr: unsafe.Pointer(slot)}
}

func cndTagField(obj ntObject, key string) (string, bool) {
	raw, present := obj.Lookup(key)
	if !present {
		return "", false
	}
	return cndString(raw), true
}

func (c *cndCtx) tagField(obj ntObject, key string) string {
	c.pushKey(key)
	s, ok := cndTagField(obj, key)
	if !ok {
		cndFailValue(ntMissingValue())
	}
	c.pop()
	return s
}

func (c *cndCtx) stringField(obj ntObject, key string) string {
	raw, present := obj.Lookup(key)
	if !present {
		c.pushKey(key)
		cndFailValue(ntMissingValue())
	}
	c.pushKey(key)
	s := cndString(raw)
	c.pop()
	return s
}

func (c *cndCtx) intField(obj ntObject, key string) int64 {
	raw, present := obj.Lookup(key)
	if !present {
		c.pushKey(key)
		cndFailValue(ntMissingValue())
	}
	c.pushKey(key)
	v := cndInt(raw)
	c.pop()
	return v
}

func (c *cndCtx) boolField(obj ntObject, key string) bool {
	raw, present := obj.Lookup(key)
	if !present {
		c.pushKey(key)
		cndFailValue(ntMissingValue())
	}
	c.pushKey(key)
	v := cndBoolean(raw)
	c.pop()
	return v
}

func (c *cndCtx) reqField(obj ntObject, key string) any {
	raw, present := obj.Lookup(key)
	if !present {
		c.pushKey(key)
		cndFailValue(ntMissingValue())
	}
	return raw
}

func (c *cndCtx) fieldOf(obj ntObject, key string, decode func(any) gopurs_runtime.Value) gopurs_runtime.Value {
	raw := c.reqField(obj, key)
	c.pushKey(key)
	value := decode(raw)
	c.pop()
	return value
}

func (c *cndCtx) optionalFieldOf(obj ntObject, key string, decode func(any) gopurs_runtime.Value) gopurs_runtime.Value {
	raw, present := obj.Lookup(key)
	if !present || cndIsNull(raw) {
		return cndNothing()
	}
	c.pushKey(key)
	value := decode(raw)
	c.pop()
	return c.just(value)
}

func (c *cndCtx) arrayDecode(raw any, decode func(any) gopurs_runtime.Value) []gopurs_runtime.Value {
	elements := cndElements(raw)
	n := len(elements)
	if n == 0 {
		return nil
	}
	out := c.allocValues(n)
	for index, element := range elements {
		c.pushIndex(int64(index))
		out[index] = decode(element)
		c.pop()
	}
	return out
}

func (c *cndCtx) stringArrayDecode(raw any) []string {
	elements := cndElements(raw)
	n := len(elements)
	if n == 0 {
		return nil
	}
	out := make([]string, n)
	for index, element := range elements {
		c.pushIndex(int64(index))
		out[index] = cndString(element)
		c.pop()
	}
	return out
}

func (c *cndCtx) stringLitArrayDecode(raw any) []string {
	elements := cndElements(raw)
	n := len(elements)
	if n == 0 {
		return nil
	}
	out := make([]string, n)
	for index, element := range elements {
		c.pushIndex(int64(index))
		out[index] = cndStringLiteralValue(c, element).StrVal()
		c.pop()
	}
	return out
}

func (c *cndCtx) intArrayDecode(raw any) []int64 {
	elements := cndElements(raw)
	n := len(elements)
	if n == 0 {
		return nil
	}
	out := make([]int64, n)
	for index, element := range elements {
		c.pushIndex(int64(index))
		out[index] = cndInt(element)
		c.pop()
	}
	return out
}

// ---- leaf decoders ----

func cndModuleName(raw any) string {
	elements := cndElements(raw)
	n := len(elements)
	if n == 0 {
		return ""
	}
	if n == 1 {
		s, ok := ntNative(elements[0]).(string)
		if !ok {
			cndFailValue(gopurs_runtime.Value{Type: 9, IntVal: cndTagAtIndex, UnsafePtr: unsafe.Pointer(&Constructor_Data_Argonaut_Decode_Error_AtIndex{1, 0, ntTypeMismatch("String")})})
		}
		return s
	}
	var stackBuf [128]byte
	buf := stackBuf[:0]
	for i, element := range elements {
		s, ok := ntNative(element).(string)
		if !ok {
			cndFailValue(gopurs_runtime.Value{Type: 9, IntVal: cndTagAtIndex, UnsafePtr: unsafe.Pointer(&Constructor_Data_Argonaut_Decode_Error_AtIndex{1, int64(i), ntTypeMismatch("String")})})
		}
		if i > 0 {
			buf = append(buf, '.')
		}
		buf = append(buf, s...)
	}
	return string(buf)
}

func cndModuleNameValue(raw any) gopurs_runtime.Value {
	return gopurs_runtime.Str(cndModuleName(raw))
}

func cndIdent(raw any) gopurs_runtime.Value {
	return gopurs_runtime.Str(cndString(raw))
}

func (c *cndCtx) qualified(raw any) *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string] {
	obj := cndObject(raw)
	var maybe *Constructor_Data_Maybe_Just[string]
	if rawModule, present := obj.Lookup("moduleName"); present && !cndIsNull(rawModule) {
		name := cndModuleName(rawModule)
		maybe = c.justString(name)
	}
	identifier := c.stringField(obj, "identifier")
	return c.mkQualified(maybe, identifier)
}

func cndStringLiteralValue(ctx *cndCtx, raw any) gopurs_runtime.Value {
	if value, ok := ntNative(raw).(string); ok {
		return gopurs_runtime.Str(value)
	}
	// map fromCodePointArray (decodeCodePointArray json), otherwise StringLiteral.
	if value, failure := ctx.try(func() gopurs_runtime.Value {
		var builder strings.Builder
		elements := cndElements(raw)
		for index := 0; index < len(elements); index++ {
			if _, failure := ctx.try(func() gopurs_runtime.Value {
				codePoint := cndInt(elements[index])
				if codePoint < 0 || codePoint > 0x10FFFF {
					cndFail("CodePoint")
				}
				// The typed corefn stores strings that are not valid UTF-8 as a
				// list of UTF-16 code units: combine surrogate pairs and keep
				// isolated surrogates as WTF-8 (see appendWTF8Json).
				if codePoint >= 0xD800 && codePoint <= 0xDBFF && index+1 < len(elements) {
					next := int64(0)
					if _, nextFailure := ctx.try(func() gopurs_runtime.Value {
						next = cndInt(elements[index+1])
						return gopurs_runtime.Value{}
					}); nextFailure == nil && next >= 0xDC00 && next <= 0xDFFF {
						builder.WriteRune(rune(0x10000 + ((codePoint-0xD800)<<10 + (next - 0xDC00))))
						index++
						return gopurs_runtime.Value{}
					}
				}
				appendWTF8Json(&builder, codePoint)
				return gopurs_runtime.Value{}
			}); failure != nil {
				cndFailValue(gopurs_runtime.Value{Type: 9, IntVal: cndTagAtIndex, UnsafePtr: unsafe.Pointer(&Constructor_Data_Argonaut_Decode_Error_AtIndex{1, int64(index), failure.err})})
			}
		}
		return gopurs_runtime.Str(builder.String())
	}); failure == nil {
		return value
	}
	cndFail("StringLiteral")
	return gopurs_runtime.Value{}
}

// appendWTF8Json writes one decoded code unit, preserving isolated surrogates
// as WTF-8 (the native string representation). Go's WriteRune would replace
// them with U+FFFD, breaking strings that are not valid UTF-8.
func appendWTF8Json(builder *strings.Builder, codePoint int64) {
	if codePoint >= 0xD800 && codePoint <= 0xDFFF {
		builder.WriteByte(0xED)
		builder.WriteByte(byte(0xA0 | ((codePoint >> 6) & 0x3F)))
		builder.WriteByte(byte(0x80 | (codePoint & 0x3F)))
		return
	}
	builder.WriteRune(rune(codePoint))
}

func cndStringValue(raw any) gopurs_runtime.Value {
	return gopurs_runtime.Str(cndString(raw))
}

func cndCharValue(raw any) gopurs_runtime.Value {
	text := cndString(raw)
	codeUnits := utf16.Encode([]rune(text))
	if len(codeUnits) != 1 {
		cndFail("Char")
	}
	return gopurs_runtime.Str(text)
}

// ---- annotations ----

func (c *cndCtx) justMetaValue(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	kind := c.tagField(obj, "metaType")
	switch kind {
	case "IsConstructor":
		rawCT := c.reqField(obj, "constructorType")
		c.pushKey("constructorType")
		ctName := cndString(rawCT)
		var ctTag uint32
		switch ctName {
		case "ProductType":
			ctTag = ndTagProductType
		case "SumType":
			ctTag = ndTagSumType
		default:
			cndFail("ConstructorType")
		}
		c.pop()
		rawIdents := c.reqField(obj, "identifiers")
		c.pushKey("identifiers")
		identifiers := c.stringArrayDecode(rawIdents)
		c.pop()
		return c.just(gopurs_runtime.Value{Type: 9, IntVal: ndTagMetaIsConstructor, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_IsConstructor{1, ctTag, identifiers})})
	case "IsNewtype":
		return cndJustMetaIsNewtype
	case "IsTypeClassConstructor":
		return cndJustMetaIsTypeClass
	case "IsForeign":
		return cndJustMetaIsForeign
	case "IsWhere":
		return cndJustMetaIsWhere
	case "IsSyntheticApp":
		return cndJustMetaIsSyntheticApp
	}
	cndFail("Meta")
	return gopurs_runtime.Value{}
}

func (c *cndCtx) sourceBindingIdField(obj ntObject, key string) gopurs_runtime.Value {
	raw := c.reqField(obj, key)
	c.pushKey(key)
	number := cndNumber(raw)
	bindingID := int64(number)
	if float64(bindingID) != number || bindingID < 0 || bindingID > 2147483647 {
		cndFail("nonnegative source bindingId within Int range")
	}
	c.pop()
	return c.rec2(cndKeysSourceBindingId, gopurs_runtime.Int(bindingID), gopurs_runtime.Str(c.moduleName))
}

func (c *cndCtx) bindingUsage(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	binding := c.sourceBindingIdField(obj, "bindingId")
	maxUses := cndNothing()
	if rawMax, present := obj.Lookup("maxUses"); present && !cndIsNull(rawMax) {
		c.pushKey("maxUses")
		number := cndNumber(rawMax)
		if !ndNonNegativeBound(number) {
			cndFail("nonnegative integral maxUses")
		}
		v := int64(number)
		if float64(v) == number && v <= 2147483647 {
			maxUses = c.justInt(v)
		}
		c.pop()
	}
	escaping := cndNothing()
	if rawEsc, present := obj.Lookup("hasEscapingUseContext"); present && !cndIsNull(rawEsc) {
		c.pushKey("hasEscapingUseContext")
		escaping = c.justBool(cndBoolean(rawEsc))
		c.pop()
	}
	return c.rec3(cndKeysBindingUsage, binding, escaping, maxUses)
}

func (c *cndCtx) variableUse(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	binding := c.sourceBindingIdField(obj, "bindingId")
	lastLocalUse := cndNothing()
	if rawLast, present := obj.Lookup("lastLocalUse"); present && !cndIsNull(rawLast) {
		c.pushKey("lastLocalUse")
		if !cndBoolean(rawLast) {
			cndFail("lastLocalUse true or null")
		}
		lastLocalUse = cndJustBoolTrue
		c.pop()
	}
	return c.rec2(cndKeysVariableUse, binding, lastLocalUse)
}

func (c *cndCtx) sourceUsage(obj ntObject) gopurs_runtime.Value {
	bindingUsage := cndNothing()
	if rawBU, present := obj.Lookup("bindingUsage"); present && !cndIsNull(rawBU) {
		c.pushKey("bindingUsage")
		bindingUsage = c.just(c.bindingUsage(rawBU))
		c.pop()
	}
	variableUse := cndNothing()
	if rawVU, present := obj.Lookup("variableUse"); present && !cndIsNull(rawVU) {
		c.pushKey("variableUse")
		variableUse = c.just(c.variableUse(rawVU))
		c.pop()
	}
	if bindingUsage.UnsafePtr == nil && variableUse.UnsafePtr == nil {
		return cndNothing()
	}
	return c.just(c.rec2(cndKeysSourceUsage, bindingUsage, variableUse))
}

func (c *cndCtx) typeField(obj ntObject) gopurs_runtime.Value {
	rawType, present := obj.Lookup("type")
	if !present || cndIsNull(rawType) {
		return cndNothing()
	}
	typeID := cndInt(rawType)
	if typeID >= 0 && typeID < int64(len(c.typeJusts)) {
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagJust, UnsafePtr: unsafe.Pointer(&c.typeJusts[typeID])}
	}
	return cndNothing()
}

func (c *cndCtx) ann(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	meta := cndNothing()
	if rawMeta, present := obj.Lookup("meta"); present && !cndIsNull(rawMeta) {
		c.pushKey("meta")
		meta = c.justMetaValue(rawMeta)
		c.pop()
	}
	typeValue := c.typeField(obj)
	return c.rec4(cndKeysAnn, meta, cndNothing(), c.emptySpan, typeValue)
}

func (c *cndCtx) annWithUsage(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	meta := cndNothing()
	if rawMeta, present := obj.Lookup("meta"); present && !cndIsNull(rawMeta) {
		c.pushKey("meta")
		meta = c.justMetaValue(rawMeta)
		c.pop()
	}
	typeValue := c.typeField(obj)
	usage := c.sourceUsage(obj)
	return c.rec4(cndKeysAnn, meta, usage, c.emptySpan, typeValue)
}

// Coupling: this calls the generated PureScript decodeSourceSpan and converts
// its specialised result into the canonical records. The source position JSON
// is decoded through the Argonaut DecodeJson (Tuple Int Int) instance, and
// reproducing that instance natively is possible but not worth the risk for a
// cold path (two positions per module). The generated name is stable for a
// given PBO version; a rename fails the build loudly, never silently.
func cndSourceSpan(path string, raw any) gopurs_runtime.Value {
	jsonValue := gopurs_runtime.Box(ntNative(raw))
	result := Call_PureScript_Backend_Optimizer_CoreFn_Json_decodeSourceSpan(path, jsonValue)
	if !result.V2 {
		cndFailValue(result.V0)
	}
	start := gopurs_runtime.RecordShape2(cndKeysPos, gopurs_runtime.Int(result.V1.start.column), gopurs_runtime.Int(result.V1.start.line))
	end := gopurs_runtime.RecordShape2(cndKeysPos, gopurs_runtime.Int(result.V1.end.column), gopurs_runtime.Int(result.V1.end.line))
	return gopurs_runtime.RecordShape3(cndKeysSpan, end, gopurs_runtime.Str(result.V1.path), start)
}

// ---- expressions ----

func (c *cndCtx) expr(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	rawAnn := c.reqField(obj, "annotation")
	c.pushKey("annotation")
	ann := c.annWithUsage(rawAnn)
	c.pop()
	kind := c.tagField(obj, "type")
	switch kind {
	case "Var":
		rawVal := c.reqField(obj, "value")
		c.pushKey("value")
		qual := c.qualified(rawVal)
		c.pop()
		return c.mkExprVar(ann, qual)
	case "Literal":
		rawVal := c.reqField(obj, "value")
		c.pushKey("value")
		literal := c.exprLiteral(rawVal)
		c.pop()
		return c.mkExprLit(ann, literal)
	case "Constructor":
		tyn := c.stringField(obj, "typeName")
		con := c.alt(
			func() gopurs_runtime.Value { return gopurs_runtime.Str(c.stringField(obj, "name")) },
			func() gopurs_runtime.Value { return gopurs_runtime.Str(c.stringField(obj, "constructorName")) },
		)
		fieldsVal := c.alt(
			func() gopurs_runtime.Value {
				rawF := c.reqField(obj, "fields")
				c.pushKey("fields")
				out := c.arrayDecode(rawF, func(v any) gopurs_runtime.Value { return cndStringLiteralValue(c, v) })
				c.pop()
				return c.arrayValue(out)
			},
			func() gopurs_runtime.Value {
				rawF := c.reqField(obj, "fieldNames")
				c.pushKey("fieldNames")
				out := c.arrayDecode(rawF, func(v any) gopurs_runtime.Value { return cndStringLiteralValue(c, v) })
				c.pop()
				return c.arrayValue(out)
			},
		)
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagExprConstructor, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_ExprConstructor[gopurs_runtime.Value]{1, ann, tyn, con.StrVal(), cndStrings(fieldsVal)})}
	case "Accessor":
		rawExpr := c.reqField(obj, "expression")
		c.pushKey("expression")
		inner := c.expr(rawExpr)
		c.pop()
		rawField := c.reqField(obj, "fieldName")
		c.pushKey("fieldName")
		field := cndStringLiteralValue(c, rawField)
		c.pop()
		return c.mkExprAccessor(ann, inner, field.StrVal())
	case "ObjectUpdate":
		rawExpr := c.reqField(obj, "expression")
		c.pushKey("expression")
		inner := c.expr(rawExpr)
		c.pop()
		rawUpd := c.reqField(obj, "updates")
		c.pushKey("updates")
		updates := c.exprProps(rawUpd)
		c.pop()
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagExprUpdate, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_ExprUpdate[gopurs_runtime.Value]{1, ann, inner, updates})}
	case "Abs":
		argument := c.stringField(obj, "argument")
		rawBody := c.reqField(obj, "body")
		c.pushKey("body")
		body := c.expr(rawBody)
		c.pop()
		return c.mkExprAbs(ann, argument, body)
	case "App":
		rawFn := c.reqField(obj, "abstraction")
		c.pushKey("abstraction")
		fn := c.expr(rawFn)
		c.pop()
		rawArg := c.reqField(obj, "argument")
		c.pushKey("argument")
		arg := c.expr(rawArg)
		c.pop()
		return c.mkExprApp(ann, fn, arg)
	case "TypeApp":
		rawExpr := c.reqField(obj, "expression")
		c.pushKey("expression")
		inner := c.expr(rawExpr)
		c.pop()
		id := c.intField(obj, "typeArgument")
		if id < 0 || id >= int64(len(c.typeTable)) {
			cndFail("ExprTypeApp")
		}
		return c.mkExprTypeApp(ann, inner, c.typeTable[id])
	case "Case":
		rawVals := c.reqField(obj, "caseExpressions")
		c.pushKey("caseExpressions")
		values := c.exprArray(rawVals)
		c.pop()
		rawAlts := c.reqField(obj, "caseAlternatives")
		c.pushKey("caseAlternatives")
		alts := c.caseAlternativeArray(rawAlts)
		c.pop()
		return c.mkExprCase(ann, values, alts)
	case "Let":
		rawBinds := c.reqField(obj, "binds")
		c.pushKey("binds")
		binds := c.bindArray(rawBinds)
		c.pop()
		rawBody := c.reqField(obj, "expression")
		c.pushKey("expression")
		body := c.expr(rawBody)
		c.pop()
		return c.mkExprLet(ann, binds, body)
	}
	cndFail("Expr")
	return gopurs_runtime.Value{}
}

func (c *cndCtx) exprArray(raw any) []gopurs_runtime.Value {
	elements := cndElements(raw)
	n := len(elements)
	if n == 0 {
		return nil
	}
	out := c.allocValues(n)
	for index, element := range elements {
		c.pushIndex(int64(index))
		out[index] = c.expr(element)
		c.pop()
	}
	return out
}

func (c *cndCtx) binderArray(raw any) []gopurs_runtime.Value {
	elements := cndElements(raw)
	n := len(elements)
	if n == 0 {
		return nil
	}
	out := c.allocValues(n)
	for index, element := range elements {
		c.pushIndex(int64(index))
		out[index] = c.binder(element)
		c.pop()
	}
	return out
}

func (c *cndCtx) bindArray(raw any) []gopurs_runtime.Value {
	elements := cndElements(raw)
	n := len(elements)
	if n == 0 {
		return nil
	}
	out := c.allocValues(n)
	for index, element := range elements {
		c.pushIndex(int64(index))
		out[index] = c.bind(element)
		c.pop()
	}
	return out
}

func (c *cndCtx) caseAlternativeArray(raw any) []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value] {
	elements := cndElements(raw)
	n := len(elements)
	if n == 0 {
		return nil
	}
	out := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value], n)
	for index, element := range elements {
		c.pushIndex(int64(index))
		out[index] = c.caseAlternative(element)
		c.pop()
	}
	return out
}

func (c *cndCtx) exprProps(raw any) []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
	elements := cndElements(raw)
	n := len(elements)
	if n == 0 {
		return nil
	}
	out := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], n)
	for index, element := range elements {
		c.pushIndex(int64(index))
		pair := cndElements(element)
		if len(pair) != 2 {
			cndFail("Tuple")
		}
		key := cndStringLiteralValue(c, pair[0])
		value := c.expr(pair[1])
		out[index] = &Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]{1, key.StrVal(), value}
		c.pop()
	}
	return out
}

func (c *cndCtx) binderProps(raw any) []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
	elements := cndElements(raw)
	n := len(elements)
	if n == 0 {
		return nil
	}
	out := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], n)
	for index, element := range elements {
		c.pushIndex(int64(index))
		pair := cndElements(element)
		if len(pair) != 2 {
			cndFail("Tuple")
		}
		key := cndStringLiteralValue(c, pair[0])
		value := c.binder(pair[1])
		out[index] = &Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]{1, key.StrVal(), value}
		c.pop()
	}
	return out
}

func (c *cndCtx) caseAlternative(raw any) *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value] {
	obj := cndObject(raw)
	rawBinders := c.reqField(obj, "binders")
	c.pushKey("binders")
	binders := c.binderArray(rawBinders)
	c.pop()
	guarded := c.boolField(obj, "isGuarded")
	var result gopurs_runtime.Value
	if guarded {
		rawExprs := c.reqField(obj, "expressions")
		c.pushKey("expressions")
		guards := c.guardArray(rawExprs)
		c.pop()
		result = gopurs_runtime.Value{Type: 9, IntVal: cndTagGuarded, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_Guarded[gopurs_runtime.Value]{1, guards})}
	} else {
		rawExpr := c.reqField(obj, "expression")
		c.pushKey("expression")
		expression := c.expr(rawExpr)
		c.pop()
		result = c.mkUnconditional(expression)
	}
	return c.mkCaseAlt(binders, result)
}

func (c *cndCtx) guardArray(raw any) []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value] {
	elements := cndElements(raw)
	n := len(elements)
	if n == 0 {
		return nil
	}
	out := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value], n)
	for index, element := range elements {
		c.pushIndex(int64(index))
		obj := cndObject(element)
		rawGuard := c.reqField(obj, "guard")
		c.pushKey("guard")
		guard := c.expr(rawGuard)
		c.pop()
		rawExpr := c.reqField(obj, "expression")
		c.pushKey("expression")
		expression := c.expr(rawExpr)
		c.pop()
		out[index] = &Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value]{1, guard, expression}
		c.pop()
	}
	return out
}

// ---- binders and literals ----

func (c *cndCtx) binder(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	rawAnn := c.reqField(obj, "annotation")
	c.pushKey("annotation")
	ann := c.annWithUsage(rawAnn)
	c.pop()
	kind := c.tagField(obj, "binderType")
	switch kind {
	case "NullBinder":
		return c.mkBinderNull(ann)
	case "VarBinder":
		identifier := c.stringField(obj, "identifier")
		return c.mkBinderVar(ann, identifier)
	case "LiteralBinder":
		rawLit := c.reqField(obj, "literal")
		c.pushKey("literal")
		literal := c.binderLiteral(rawLit)
		c.pop()
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagBinderLit, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_BinderLit[gopurs_runtime.Value]{1, ann, literal})}
	case "ConstructorBinder":
		rawTyn := c.reqField(obj, "typeName")
		c.pushKey("typeName")
		tyn := c.qualified(rawTyn)
		c.pop()
		conVal := c.alt(
			func() gopurs_runtime.Value {
				rawCon := c.reqField(obj, "name")
				c.pushKey("name")
				q := c.qualified(rawCon)
				c.pop()
				return gopurs_runtime.Value{Type: 9, IntVal: cndTagQualified, UnsafePtr: unsafe.Pointer(q)}
			},
			func() gopurs_runtime.Value {
				rawCon := c.reqField(obj, "constructorName")
				c.pushKey("constructorName")
				q := c.qualified(rawCon)
				c.pop()
				return gopurs_runtime.Value{Type: 9, IntVal: cndTagQualified, UnsafePtr: unsafe.Pointer(q)}
			})
		rawBinders := c.reqField(obj, "binders")
		c.pushKey("binders")
		binders := c.binderArray(rawBinders)
		c.pop()
		return c.mkBinderConstructor(ann, tyn, (*Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string])(conVal.UnsafePtr), binders)
	case "NamedBinder":
		identifier := c.stringField(obj, "identifier")
		rawInner := c.reqField(obj, "binder")
		c.pushKey("binder")
		inner := c.binder(rawInner)
		c.pop()
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagBinderNamed, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNamed[gopurs_runtime.Value]{1, ann, identifier, inner})}
	}
	cndFail("Binder")
	return gopurs_runtime.Value{}
}

func (c *cndCtx) scalarLiteral(obj ntObject, kind string) (gopurs_runtime.Value, bool) {
	switch kind {
	case "IntLiteral":
		value := c.intField(obj, "value")
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagLitInt, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_LitInt[gopurs_runtime.Value]{1, value})}, true
	case "NumberLiteral":
		rawVal := c.reqField(obj, "value")
		c.pushKey("value")
		value := cndNumber(rawVal)
		c.pop()
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagLitNumber, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_LitNumber[gopurs_runtime.Value]{1, value})}, true
	case "StringLiteral":
		rawVal := c.reqField(obj, "value")
		c.pushKey("value")
		value := cndStringLiteralValue(c, rawVal)
		c.pop()
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagLitString, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_LitString[gopurs_runtime.Value]{1, value.StrVal()})}, true
	case "CharLiteral":
		rawVal := c.reqField(obj, "value")
		c.pushKey("value")
		value := cndCharValue(rawVal)
		c.pop()
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagLitChar, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_LitChar[gopurs_runtime.Value]{1, value.StrVal()})}, true
	case "BooleanLiteral":
		value := c.boolField(obj, "value")
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagLitBoolean, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_LitBoolean[gopurs_runtime.Value]{1, value})}, true
	}
	return gopurs_runtime.Value{}, false
}

func (c *cndCtx) exprLiteral(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	kind := c.tagField(obj, "literalType")
	if value, ok := c.scalarLiteral(obj, kind); ok {
		return value
	}
	switch kind {
	case "ArrayLiteral":
		rawVal := c.reqField(obj, "value")
		c.pushKey("value")
		items := c.exprArray(rawVal)
		c.pop()
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagLitArray, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_LitArray[gopurs_runtime.Value]{1, items})}
	case "ObjectLiteral":
		rawVal := c.reqField(obj, "value")
		c.pushKey("value")
		props := c.exprProps(rawVal)
		c.pop()
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagLitRecord, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_LitRecord[gopurs_runtime.Value]{1, props})}
	}
	cndFail("Literal")
	return gopurs_runtime.Value{}
}

func (c *cndCtx) binderLiteral(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	kind := c.tagField(obj, "literalType")
	if value, ok := c.scalarLiteral(obj, kind); ok {
		return value
	}
	switch kind {
	case "ArrayLiteral":
		rawVal := c.reqField(obj, "value")
		c.pushKey("value")
		items := c.binderArray(rawVal)
		c.pop()
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagLitArray, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_LitArray[gopurs_runtime.Value]{1, items})}
	case "ObjectLiteral":
		rawVal := c.reqField(obj, "value")
		c.pushKey("value")
		props := c.binderProps(rawVal)
		c.pop()
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagLitRecord, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_LitRecord[gopurs_runtime.Value]{1, props})}
	}
	cndFail("Literal")
	return gopurs_runtime.Value{}
}

func (c *cndCtx) comment(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	if value, failure := c.try(func() gopurs_runtime.Value { return gopurs_runtime.Str(c.stringField(obj, "LineComment")) }); failure == nil {
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagLineComment, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_LineComment{1, value.StrVal()})}
	}
	value := c.stringField(obj, "BlockComment")
	return gopurs_runtime.Value{Type: 9, IntVal: cndTagBlockComment, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_BlockComment{1, value})}
}

// ---- binds and module parts ----

func (c *cndCtx) bind(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	kind := c.tagField(obj, "bindType")
	switch kind {
	case "NonRec":
		binding := c.binding(obj)
		return c.mkNonRec(binding)
	case "Rec":
		rawBinds := c.reqField(obj, "binds")
		c.pushKey("binds")
		elements := cndElements(rawBinds)
		bindings := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value], len(elements))
		for index, element := range elements {
			c.pushIndex(int64(index))
			bindings[index] = c.binding(cndObject(element))
			c.pop()
		}
		c.pop()
		return gopurs_runtime.Value{Type: 9, IntVal: cndTagRec, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_Rec[gopurs_runtime.Value]{1, bindings})}
	}
	cndFail("Bind")
	return gopurs_runtime.Value{}
}

func (c *cndCtx) binding(obj ntObject) *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value] {
	rawAnn := c.reqField(obj, "annotation")
	c.pushKey("annotation")
	ann := c.annWithUsage(rawAnn)
	c.pop()
	identifier := c.stringField(obj, "identifier")
	rawExpr := c.reqField(obj, "expression")
	c.pushKey("expression")
	expression := c.expr(rawExpr)
	c.pop()
	return c.mkBinding(ann, identifier, expression)
}

func (c *cndCtx) importDecl(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	rawAnn := c.reqField(obj, "annotation")
	c.pushKey("annotation")
	ann := c.annWithUsage(rawAnn)
	c.pop()
	rawMod := c.reqField(obj, "moduleName")
	c.pushKey("moduleName")
	name := cndModuleName(rawMod)
	c.pop()
	return gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]{1, ann, name})}
}

func (c *cndCtx) reExports(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	keys := obj.Keys()
	sort.Strings(keys)
	out := make([]gopurs_runtime.Value, 0)
	for _, moduleName := range keys {
		// decodeReExports decodes each value directly with decodeArray; there is
		// no getField wrapper, so failures are not tagged with the key.
		rawIdents, _ := obj.Lookup(moduleName)
		idents := c.arrayDecode(ntNative(rawIdents), cndIdent)
		for _, ident := range idents {
			out = append(out, gopurs_runtime.Value{Type: 9, IntVal: cndTagReExport, UnsafePtr: unsafe.Pointer(&Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport{1, moduleName, ident.StrVal()})})
		}
	}
	return c.arrayValue(out)
}

func (c *cndCtx) dataConstructor(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	name := c.alt(
		func() gopurs_runtime.Value { return gopurs_runtime.Str(c.stringField(obj, "name")) },
		func() gopurs_runtime.Value { return gopurs_runtime.Str(c.stringField(obj, "constructorName")) })
	fieldIDs := c.alt(
		func() gopurs_runtime.Value {
			rawF := c.reqField(obj, "fields")
			c.pushKey("fields")
			out := c.arrayDecode(rawF, func(v any) gopurs_runtime.Value { return gopurs_runtime.Int(cndInt(v)) })
			c.pop()
			return c.arrayValue(out)
		},
		func() gopurs_runtime.Value {
			rawF := c.reqField(obj, "fieldTypes")
			c.pushKey("fieldTypes")
			out := c.arrayDecode(rawF, func(v any) gopurs_runtime.Value { return gopurs_runtime.Int(cndInt(v)) })
			c.pop()
			return c.arrayValue(out)
		})
	ids := cndValues(fieldIDs)
	fields := c.allocValues(len(ids))
	for i, fieldID := range ids {
		id := fieldID.IntVal
		if id < 0 || id >= int64(len(c.typeTable)) {
			cndFail("ConstructorField")
		}
		fields[i] = c.typeTable[id]
	}
	return c.rec2(cndKeysDataCtor, c.arrayValue(fields), name)
}

func (c *cndCtx) dataDecl(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	name := c.alt(
		func() gopurs_runtime.Value { return gopurs_runtime.Str(c.stringField(obj, "name")) },
		func() gopurs_runtime.Value { return gopurs_runtime.Str(c.stringField(obj, "typeName")) })
	mbVars := c.alt(
		func() gopurs_runtime.Value {
			return c.optionalFieldOf(obj, "vars", func(value any) gopurs_runtime.Value { return c.arrayValue(c.arrayDecode(value, cndStringValue)) })
		},
		func() gopurs_runtime.Value {
			return c.optionalFieldOf(obj, "typeVars", func(value any) gopurs_runtime.Value { return c.arrayValue(c.arrayDecode(value, cndStringValue)) })
		})
	rawCtors := c.reqField(obj, "constructors")
	c.pushKey("constructors")
	constructors := c.arrayValue(c.arrayDecode(rawCtors, c.dataConstructor))
	c.pop()
	vars := gopurs_runtime.Array(nil)
	if cndIsJust(mbVars) {
		vars = cndFromJust(mbVars)
	}
	return c.rec3(cndKeysDataDecl, constructors, name, vars)
}

func (c *cndCtx) classDecl(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	name := c.stringField(obj, "name")
	mbVars := c.optionalFieldOf(obj, "vars", func(value any) gopurs_runtime.Value { return c.arrayValue(c.arrayDecode(value, cndStringValue)) })
	var vars gopurs_runtime.Value
	if cndIsJust(mbVars) {
		vars = cndFromJust(mbVars)
	} else {
		vars = gopurs_runtime.Array(nil)
	}
	rawSup := c.reqField(obj, "superclasses")
	c.pushKey("superclasses")
	superclasses := c.arrayValue(c.arrayDecode(rawSup, c.constraint))
	c.pop()
	rawMeth := c.reqField(obj, "methods")
	c.pushKey("methods")
	methods := c.arrayValue(c.arrayDecode(rawMeth, c.method))
	c.pop()
	return c.rec4(cndKeysClassDecl, methods, gopurs_runtime.Str(name), superclasses, vars)
}

func (c *cndCtx) method(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	name := c.stringField(obj, "name")
	id := c.intField(obj, "type")
	if id < 0 || id >= int64(len(c.typeTable)) {
		cndFail("MethodType")
	}
	return cndTuple(gopurs_runtime.Str(name), c.typeTable[id])
}

func (c *cndCtx) constraint(raw any) gopurs_runtime.Value {
	obj := cndObject(raw)
	rawFqn := c.reqField(obj, "fqn")
	c.pushKey("fqn")
	fqn := c.arrayValue(c.arrayDecode(rawFqn, cndStringValue))
	c.pop()
	rawArgs := c.reqField(obj, "args")
	c.pushKey("args")
	argIDs := c.intArrayDecode(rawArgs)
	c.pop()
	args := c.allocValues(len(argIDs))
	for i, id := range argIDs {
		if id < 0 || id >= int64(len(c.typeTable)) {
			cndFail("ConstraintArg")
		}
		args[i] = c.typeTable[id]
	}
	return cndTuple(fqn, c.arrayValue(args))
}

// ---- module ----

func (c *cndCtx) modulePrime(moduleName string, obj ntObject, path string) gopurs_runtime.Value {
	c.moduleName = moduleName
	c.emptySpan = Get_PureScript_Backend_Optimizer_CoreFn_emptySpan()
	c.typeTable = nil
	c.typeJusts = nil
	if rawTypeTable, present := obj.Lookup("typeTable"); present && !cndIsNull(rawTypeTable) {
		decoded := decodeTypeTableNative(ntNative(rawTypeTable))
		if cndIsLeft(decoded) {
			cndFailValue(ntAtKey("typeTable", cndLeftPayload(decoded)))
		}
		c.typeTable = cndValues((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(decoded.UnsafePtr).V0)
		if len(c.typeTable) > 0 {
			c.typeJusts = make([]Constructor_Data_Maybe_Just[gopurs_runtime.Value], len(c.typeTable))
			for i, tv := range c.typeTable {
				c.typeJusts[i] = Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, tv}
			}
		}
	}
	rawSpan := c.reqField(obj, "sourceSpan")
	c.pushKey("sourceSpan")
	span := cndSourceSpan(path, rawSpan)
	c.pop()
	rawImports := c.reqField(obj, "imports")
	c.pushKey("imports")
	imports := c.arrayValue(c.arrayDecode(rawImports, c.importDecl))
	c.pop()
	rawExports := c.reqField(obj, "exports")
	c.pushKey("exports")
	exports := c.arrayValue(c.arrayDecode(rawExports, cndIdent))
	c.pop()
	rawReExports := c.reqField(obj, "reExports")
	c.pushKey("reExports")
	reExports := c.reExports(rawReExports)
	c.pop()
	var dataDecls []gopurs_runtime.Value
	if rawDD, present := obj.Lookup("dataDecls"); present && !cndIsNull(rawDD) {
		c.pushKey("dataDecls")
		dataDecls = c.arrayDecode(rawDD, c.dataDecl)
		c.pop()
	}
	var classDecls []gopurs_runtime.Value
	if rawCD, present := obj.Lookup("classDecls"); present && !cndIsNull(rawCD) {
		c.pushKey("classDecls")
		classDecls = c.arrayDecode(rawCD, c.classDecl)
		c.pop()
	}
	rawDecls := c.reqField(obj, "decls")
	c.pushKey("decls")
	decls := c.arrayValue(c.bindArray(rawDecls))
	c.pop()
	rawForeign := c.reqField(obj, "foreign")
	c.pushKey("foreign")
	foreignArr := c.arrayDecode(rawForeign, cndIdent)
	c.pop()
	var foreignAnnotations ntObject
	if rawAnnotations, present := obj.Lookup("foreignAnnotations"); present && !cndIsNull(rawAnnotations) {
		c.pushKey("foreignAnnotations")
		foreignAnnotations = cndObject(rawAnnotations)
		c.pop()
	}
	foreignList := make([]gopurs_runtime.Value, 0, len(foreignArr))
	for _, ident := range foreignArr {
		typeValue := cndNothing()
		if rawAnn, ok := foreignAnnotations.Lookup(ident.StrVal()); ok {
			ann := c.ann(rawAnn)
			typeValue = gopurs_runtime.RecordGet(ann, "type")
		}
		foreignList = append(foreignList, cndTuple(gopurs_runtime.Str(ident.StrVal()), typeValue))
	}
	// Use the public generic function: specialization names depend on the
	// optimizer and must not be embedded in this native decoder.
	foreignMap := gopurs_runtime.Apply3(Get_Data_Map_Internal_fromFoldable(), Get_Data_Ord_ordString(), Get_Data_Foldable_foldableArray(), gopurs_runtime.Array(foreignList))
	rawComments := c.reqField(obj, "comments")
	c.pushKey("comments")
	comments := c.arrayValue(c.arrayDecode(rawComments, c.comment))
	c.pop()
	return gopurs_runtime.RecordDict(
		[]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"},
		[]gopurs_runtime.Value{
			c.arrayValue(classDecls),
			comments,
			c.arrayValue(dataDecls),
			decls,
			exports,
			foreignMap,
			imports,
			gopurs_runtime.Str(moduleName),
			gopurs_runtime.Str(path),
			reExports,
			span,
		})
}

// cndModulePrime preserves the package-level entry point exercised by native tests.
func cndModulePrime(moduleName string, obj ntObject, path string) gopurs_runtime.Value {
	var ctx cndCtx
	return ctx.modulePrime(moduleName, obj, path)
}

// DecodeModuleImpl mirrors CoreFn.Json.decodeModule. The PureScript fallback
// argument is only used by the JavaScript backend.
func PureScript_Backend_Optimizer_CoreFn_Json_DecodeModuleImpl(fallback gopurs_runtime.Value, validate gopurs_runtime.Value, json gopurs_runtime.Value) (result gopurs_runtime.Value) {
	_ = fallback
	var ctx cndCtx
	defer func() {
		if recovered := recover(); recovered != nil {
			if failure, ok := recovered.(cndFailure); ok {
				result = cndLeft(ctx.wrapFrom(0, failure.err))
				return
			}
			panic(recovered)
		}
	}()
	obj := cndObject(json)
	rawName := ctx.reqField(obj, "moduleName")
	ctx.pushKey("moduleName")
	name := cndModuleName(rawName)
	ctx.pop()
	path := ctx.stringField(obj, "modulePath")
	module := ctx.modulePrime(name, obj, path)
	validation := gopurs_runtime.Apply(validate, module)
	if cndIsLeft(validation) {
		cndFailValue(cndLeftPayload(validation))
	}
	return cndRight(module)
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_PureScript_Backend_Optimizer_CoreFn_Json_DecodeAnnWithUsageImpl = // TAST: (Func [(Func [String, (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])), String, (ADT ["Data","Argonaut","Core","Json"] [])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), String, (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])), String, (ADT ["Data","Argonaut","Core","Json"] [])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))]))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_res := PureScript_Backend_Optimizer_CoreFn_Json_DecodeAnnWithUsageImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_CoreFn_Json_DecodeArrayImpl = // TAST: (ForAll [a] (Func [(Func [(Func [(ADT ["Data","Argonaut","Core","Json"] [])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (TypeVar a)])), (Array (ADT ["Data","Argonaut","Core","Json"] []))] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (TypeVar a))])), (Func [(ADT ["Data","Argonaut","Core","Json"] [])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (TypeVar a)])), (Array (ADT ["Data","Argonaut","Core","Json"] []))] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (TypeVar a))])))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := PureScript_Backend_Optimizer_CoreFn_Json_DecodeArrayImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_CoreFn_Json_DecodeModuleImpl = // TAST: (Func [(Func [(ADT ["Data","Argonaut","Core","Json"] [])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Record (Row [name: String, path: String, span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), imports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Import"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), exports: (Array String), reExports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ReExport"] [])), dataDecls: (Array (Record (Row [name: String, vars: (Array String), constructors: (Array (Record (Row [name: String, fields: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))] Empty)))] Empty))), classDecls: (Array (Record (Row [name: String, vars: (Array String), superclasses: (Array (ADT ["Data","Tuple","Tuple"] [(Array String), (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))])), methods: (Array (ADT ["Data","Tuple","Tuple"] [String, (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]))] Empty))), decls: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Bind"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), foreign: (ADT ["Data","Map","Internal","Map"] [String, (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])])]), comments: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Comment"] []))] Empty))])), (Func [(Record (Row [name: String, path: String, span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), imports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Import"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), exports: (Array String), reExports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ReExport"] [])), dataDecls: (Array (Record (Row [name: String, vars: (Array String), constructors: (Array (Record (Row [name: String, fields: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))] Empty)))] Empty))), classDecls: (Array (Record (Row [name: String, vars: (Array String), superclasses: (Array (ADT ["Data","Tuple","Tuple"] [(Array String), (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))])), methods: (Array (ADT ["Data","Tuple","Tuple"] [String, (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]))] Empty))), decls: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Bind"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), foreign: (ADT ["Data","Map","Internal","Map"] [String, (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])])]), comments: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Comment"] []))] Empty))] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), Unit])), (ADT ["Data","Argonaut","Core","Json"] [])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Record (Row [name: String, path: String, span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), imports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Import"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), exports: (Array String), reExports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ReExport"] [])), dataDecls: (Array (Record (Row [name: String, vars: (Array String), constructors: (Array (Record (Row [name: String, fields: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))] Empty)))] Empty))), classDecls: (Array (Record (Row [name: String, vars: (Array String), superclasses: (Array (ADT ["Data","Tuple","Tuple"] [(Array String), (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))])), methods: (Array (ADT ["Data","Tuple","Tuple"] [String, (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]))] Empty))), decls: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Bind"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), foreign: (ADT ["Data","Map","Internal","Map"] [String, (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])])]), comments: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Comment"] []))] Empty))]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := PureScript_Backend_Optimizer_CoreFn_Json_DecodeModuleImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_CoreFn_Json_DecodeTypeTableImpl = // TAST: (Func [(Array (ADT ["Data","Argonaut","Core","Json"] []))] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := PureScript_Backend_Optimizer_CoreFn_Json_DecodeTypeTableImpl(go_arg0)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_CoreFn_Json_IsNonNegativeInteger = // TAST: (Func [Number] Boolean)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[float64](arg0)
	go_res := PureScript_Backend_Optimizer_CoreFn_Json_IsNonNegativeInteger(go_arg0)
	return gopurs_runtime.Box(go_res)
})