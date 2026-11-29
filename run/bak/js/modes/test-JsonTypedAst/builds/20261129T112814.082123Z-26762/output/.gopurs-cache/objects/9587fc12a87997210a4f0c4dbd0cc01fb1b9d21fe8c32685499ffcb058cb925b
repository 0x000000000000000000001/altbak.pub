package purescript


 

import (
	"strings"

	"gopurs/output/gopurs_runtime"
)

// QualifiedIdentCompare orders `Qualified Ident` keys exactly like
// `ordQualified (ordIdent)`: the optional module first (Nothing < Just), then
// the identifier as native strings. Keys received from the native B-tree are
// boxed values whose payload is either `Qualified[string]` (decoded CoreFn) or
// `Qualified[Value]` (values built by the optimizer); the first word of V1
// tells the two representations apart.
var PureScript_Backend_Optimizer_NativeMaps_QualifiedIdentCompare = func(a, b interface{}) int {
	leftModule, leftHasModule, leftIdent := qualifiedIdentStrings(a)
	rightModule, rightHasModule, rightIdent := qualifiedIdentStrings(b)
	switch {
	case !leftHasModule && rightHasModule:
		return -1
	case leftHasModule && !rightHasModule:
		return 1
	case leftHasModule:
		if c := strings.Compare(leftModule, rightModule); c != 0 {
			return c
		}
	}
	return strings.Compare(leftIdent, rightIdent)
}

// qualifiedIdentStringKey mirrors the `Qualified[string]` instantiation of the
// constructor (same header, identifier stored as a native Go string). It lets
// the comparator read decoded CoreFn keys without importing `unsafe`.
type qualifiedIdentStringKey struct {
	Rc         uint32
	V0         *Constructor_Data_Maybe_Just[string]
	Identifier string
}

func qualifiedIdentStrings(v interface{}) (string, bool, string) {
	boxed, ok := v.(gopurs_runtime.Value)
	if !ok {
		panic("Expected a boxed Qualified Ident key")
	}
	valueView := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[gopurs_runtime.Value])(boxed.UnsafePtr)
	module := ""
	hasModule := false
	if valueView.V0 != nil {
		module = valueView.V0.V0
		hasModule = true
	}
	// Valid Value tags are the small runtime constants; a string header starts
	// with its data pointer (nil when empty). Only the first word of V1 is
	// inspected before choosing how to read the identifier, so both
	// instantiations stay in bounds.
	typeTag := valueView.V1.Type
	if typeTag >= gopurs_runtime.TypeFunc && typeTag <= gopurs_runtime.TypeFunctionData {
		return module, hasModule, valueView.V1.StrVal()
	}
	return module, hasModule, (*qualifiedIdentStringKey)(boxed.UnsafePtr).Identifier
}

// StringCompare orders plain `String` keys (and their newtypes `Ident`,
// `ModuleName`, `ProperName`…) with `strings.Compare` on the unboxed string.
var PureScript_Backend_Optimizer_NativeMaps_StringCompare = func(a, b interface{}) int {
	return strings.Compare(unboxStringKey(a), unboxStringKey(b))
}

func unboxStringKey(v interface{}) string {
	if boxed, ok := v.(gopurs_runtime.Value); ok {
		return boxed.StrVal()
	}
	return v.(string)
}

func nativeCompare(compare gopurs_runtime.Value) CompareFn {
	return CompareFn(compare.AnyVal().(func(interface{}, interface{}) int))
}

func nativeLookupValue(compare gopurs_runtime.Value, k gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	if val, ok := Data_Map_Internal_LookupNative(nativeCompare(compare), k, m); ok {
		return gopurs_runtime.Apply(Get_Data_Maybe_Just(), val.(gopurs_runtime.Value))
	}
	return Get_Data_Maybe_Nothing()
}

// LookupQualifiedIdentImpl routes a `Map (Qualified Ident)` lookup to the
// native-comparator B-tree entry: no `Ord` dictionary dispatch and no boxing
// per comparison. The `Maybe` lives in the backend, the comparator in Go.
func PureScript_Backend_Optimizer_NativeMaps_LookupQualifiedIdentImpl(compare gopurs_runtime.Value, k gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	return nativeLookupValue(compare, k, m)
}

// InsertQualifiedIdentImpl is the insertion counterpart.
func PureScript_Backend_Optimizer_NativeMaps_InsertQualifiedIdentImpl(compare gopurs_runtime.Value, k gopurs_runtime.Value, v gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Box(Data_Map_Internal_InsertNative(nativeCompare(compare), k, v, m))
}

// LookupStringImpl/InsertStringImpl are the same for String-keyed maps.
func PureScript_Backend_Optimizer_NativeMaps_LookupStringImpl(compare gopurs_runtime.Value, k gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	return nativeLookupValue(compare, k, m)
}

func PureScript_Backend_Optimizer_NativeMaps_InsertStringImpl(compare gopurs_runtime.Value, k gopurs_runtime.Value, v gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Box(Data_Map_Internal_InsertNative(nativeCompare(compare), k, v, m))
}

func PureScript_Backend_Optimizer_NativeMaps_InsertWithStringImpl(compare gopurs_runtime.Value, f func(interface{}) func(interface{}) interface{}, k gopurs_runtime.Value, v gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Box(Data_Map_Internal_InsertWithImpl(nativeCompare(compare), f, k, v, m))
}

// UnionStringImpl/UnionWithStringImpl rebuild a String-keyed map with the
// native comparator; only the combine callback (overlapping keys) stays PS.
func PureScript_Backend_Optimizer_NativeMaps_UnionStringImpl(compare gopurs_runtime.Value, m1 gopurs_runtime.Value, m2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Box(Data_Map_Internal_UnionWithNative(nativeCompare(compare), keepLeftValue, m1, m2))
}

func PureScript_Backend_Optimizer_NativeMaps_UnionWithStringImpl(compare gopurs_runtime.Value, f func(interface{}) func(interface{}) interface{}, m1 gopurs_runtime.Value, m2 gopurs_runtime.Value) gopurs_runtime.Value {
	return nativeUnionValue(compare, f, m1, m2)
}

// IntCompare orders `Int` keys (and newtypes such as `Level`) numerically.
var PureScript_Backend_Optimizer_NativeMaps_IntCompare = func(a, b interface{}) int {
	left := unboxIntKey(a)
	right := unboxIntKey(b)
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	default:
		return 0
	}
}

func unboxIntKey(v interface{}) int64 {
	if boxed, ok := v.(gopurs_runtime.Value); ok {
		return boxed.IntVal
	}
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	}
	panic("Expected a boxed Int key")
}

func PureScript_Backend_Optimizer_NativeMaps_LookupIntImpl(compare gopurs_runtime.Value, k gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	return nativeLookupValue(compare, k, m)
}

func PureScript_Backend_Optimizer_NativeMaps_InsertIntImpl(compare gopurs_runtime.Value, k gopurs_runtime.Value, v gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Box(Data_Map_Internal_InsertNative(nativeCompare(compare), k, v, m))
}

func PureScript_Backend_Optimizer_NativeMaps_UnionWithIntImpl(compare gopurs_runtime.Value, f func(interface{}) func(interface{}) interface{}, m1 gopurs_runtime.Value, m2 gopurs_runtime.Value) gopurs_runtime.Value {
	return nativeUnionValue(compare, f, m1, m2)
}

// Generated constructor tags (hashString) for the reference-like key types
// below. They are compiled into the same binary as these comparators; any
// drift breaks parity, which the corpus comparison checks exhaustively.
const (
	evalExternTag  = int64(4213482863)
	evalLocalTag   = int64(3190081234)
	tcoTopLevelTag = int64(2834237787)
	tcoLocalTag    = int64(3812431755)
)

type refLikeKey struct {
	externOrTop bool
	module      string
	hasModule   bool
	ident       string
	hasIdent    bool
	level       int64
}

// EvalRefCompare orders `EvalRef` keys like `ordEvalRef`: `EvalExtern` first,
// then `EvalLocal` (Maybe Ident then Level). The boxed payloads are
// `Qualified[string]` / `Maybe[string]` + native level.
var PureScript_Backend_Optimizer_NativeMaps_EvalRefCompare = func(a, b interface{}) int {
	return compareRefLikeKeys(evalRefKeyOf(a), evalRefKeyOf(b))
}

func evalRefKeyOf(v interface{}) refLikeKey {
	boxed := v.(gopurs_runtime.Value)
	switch boxed.IntVal {
	case evalExternTag:
		e := (*Constructor_PureScript_Backend_Optimizer_Semantics_EvalExtern)(boxed.UnsafePtr)
		key := refLikeKey{externOrTop: true}
		if e.V0 != nil {
			key.ident, key.hasIdent = e.V0.V1, true
			if e.V0.V0 != nil {
				key.module, key.hasModule = e.V0.V0.V0, true
			}
		}
		return key
	case evalLocalTag:
		e := (*Constructor_PureScript_Backend_Optimizer_Semantics_EvalLocal)(boxed.UnsafePtr)
		key := refLikeKey{level: e.V1}
		if e.V0 != nil {
			key.ident, key.hasIdent = e.V0.V0, true
		}
		return key
	}
	panic("Expected a boxed EvalRef key")
}

// TcoRefCompare is the same ordering for `TcoRef` (`TcoTopLevel` first).
var PureScript_Backend_Optimizer_NativeMaps_TcoRefCompare = func(a, b interface{}) int {
	return compareRefLikeKeys(tcoRefKeyOf(a), tcoRefKeyOf(b))
}

func tcoRefKeyOf(v interface{}) refLikeKey {
	boxed := v.(gopurs_runtime.Value)
	switch boxed.IntVal {
	case tcoTopLevelTag:
		e := (*Constructor_PureScript_Backend_Optimizer_Codegen_Tco_TcoTopLevel)(boxed.UnsafePtr)
		key := refLikeKey{externOrTop: true}
		if e.V0 != nil {
			key.ident, key.hasIdent = e.V0.V1, true
			if e.V0.V0 != nil {
				key.module, key.hasModule = e.V0.V0.V0, true
			}
		}
		return key
	case tcoLocalTag:
		e := (*Constructor_PureScript_Backend_Optimizer_Codegen_Tco_TcoLocal)(boxed.UnsafePtr)
		key := refLikeKey{level: e.V1}
		if e.V0 != nil {
			key.ident, key.hasIdent = e.V0.V0, true
		}
		return key
	}
	panic("Expected a boxed TcoRef key")
}

func compareRefLikeKeys(a, b refLikeKey) int {
	switch {
	case a.externOrTop && !b.externOrTop:
		return -1
	case !a.externOrTop && b.externOrTop:
		return 1
	case a.externOrTop:
		switch {
		case !a.hasModule && b.hasModule:
			return -1
		case a.hasModule && !b.hasModule:
			return 1
		case a.hasModule:
			if c := strings.Compare(a.module, b.module); c != 0 {
				return c
			}
		}
		return strings.Compare(a.ident, b.ident)
	default:
		switch {
		case !a.hasIdent && b.hasIdent:
			return -1
		case a.hasIdent && !b.hasIdent:
			return 1
		case a.hasIdent:
			if c := strings.Compare(a.ident, b.ident); c != 0 {
				return c
			}
		}
		switch {
		case a.level < b.level:
			return -1
		case a.level > b.level:
			return 1
		default:
			return 0
		}
	}
}

func PureScript_Backend_Optimizer_NativeMaps_LookupEvalRefImpl(compare gopurs_runtime.Value, _ gopurs_runtime.Value, k gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	return nativeLookupValue(compare, k, m)
}

func PureScript_Backend_Optimizer_NativeMaps_InsertEvalRefImpl(compare gopurs_runtime.Value, _ gopurs_runtime.Value, k gopurs_runtime.Value, v gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Box(Data_Map_Internal_InsertNative(nativeCompare(compare), k, v, m))
}

func PureScript_Backend_Optimizer_NativeMaps_MemberEvalRefImpl(compare gopurs_runtime.Value, _ gopurs_runtime.Value, k gopurs_runtime.Value, m gopurs_runtime.Value) bool {
	_, ok := Data_Map_Internal_LookupNative(nativeCompare(compare), k, m)
	return ok
}

func PureScript_Backend_Optimizer_NativeMaps_UnionWithTcoRefImpl(compare gopurs_runtime.Value, _ gopurs_runtime.Value, f func(interface{}) func(interface{}) interface{}, m1 gopurs_runtime.Value, m2 gopurs_runtime.Value) gopurs_runtime.Value {
	return nativeUnionValue(compare, f, m1, m2)
}

func nativeUnionValue(compare gopurs_runtime.Value, f func(interface{}) func(interface{}) interface{}, m1 gopurs_runtime.Value, m2 gopurs_runtime.Value) gopurs_runtime.Value {
	combine := func(v1, v2 interface{}) interface{} { return f(v1)(v2) }
	return gopurs_runtime.Box(Data_Map_Internal_UnionWithNative(nativeCompare(compare), combine, m1, m2))
}

func keepLeftValue(v1 interface{}, _ interface{}) interface{} {
	return v1
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_EvalRefCompare = // TAST: (ADT ["PureScript","Backend","Optimizer","NativeMaps","EvalRefCompare"] [])
gopurs_runtime.Box(PureScript_Backend_Optimizer_NativeMaps_EvalRefCompare)
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_InsertEvalRefImpl = // TAST: (ForAll [k, a] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","EvalRefCompare"] []), (Func [(TypeVar k), (TypeVar k)] (ADT ["Data","Ordering","Ordering"] [])), (TypeVar k), (TypeVar a), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_res := PureScript_Backend_Optimizer_NativeMaps_InsertEvalRefImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_InsertIntImpl = // TAST: (ForAll [k, a] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","IntCompare"] []), (TypeVar k), (TypeVar a), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := PureScript_Backend_Optimizer_NativeMaps_InsertIntImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_InsertQualifiedIdentImpl = // TAST: (ForAll [k, a] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","QualifiedIdentCompare"] []), (TypeVar k), (TypeVar a), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := PureScript_Backend_Optimizer_NativeMaps_InsertQualifiedIdentImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_InsertStringImpl = // TAST: (ForAll [k, a] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","StringCompare"] []), (TypeVar k), (TypeVar a), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := PureScript_Backend_Optimizer_NativeMaps_InsertStringImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_InsertWithStringImpl = // TAST: (ForAll [k, a] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","StringCompare"] []), (Func [(TypeVar a), (TypeVar a)] (TypeVar a)), (TypeVar k), (TypeVar a), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := func(p0_0 any) func(any) any {
			inner_res0 := gopurs_runtime.Apply(arg1, gopurs_runtime.Box(p0_0))
			return func(p1_0 any) any {
			return gopurs_runtime.Apply(inner_res0, gopurs_runtime.Box(p1_0))
		}
		}
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_res := PureScript_Backend_Optimizer_NativeMaps_InsertWithStringImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_IntCompare = // TAST: (ADT ["PureScript","Backend","Optimizer","NativeMaps","IntCompare"] [])
gopurs_runtime.Box(PureScript_Backend_Optimizer_NativeMaps_IntCompare)
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_LookupEvalRefImpl = // TAST: (ForAll [k, a] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","EvalRefCompare"] []), (Func [(TypeVar k), (TypeVar k)] (ADT ["Data","Ordering","Ordering"] [])), (TypeVar k), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])] (ADT ["Data","Maybe","Maybe"] [(TypeVar a)])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := PureScript_Backend_Optimizer_NativeMaps_LookupEvalRefImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_LookupIntImpl = // TAST: (ForAll [k, a] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","IntCompare"] []), (TypeVar k), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])] (ADT ["Data","Maybe","Maybe"] [(TypeVar a)])))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := PureScript_Backend_Optimizer_NativeMaps_LookupIntImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_LookupQualifiedIdentImpl = // TAST: (ForAll [k, a] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","QualifiedIdentCompare"] []), (TypeVar k), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])] (ADT ["Data","Maybe","Maybe"] [(TypeVar a)])))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := PureScript_Backend_Optimizer_NativeMaps_LookupQualifiedIdentImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_LookupStringImpl = // TAST: (ForAll [k, a] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","StringCompare"] []), (TypeVar k), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])] (ADT ["Data","Maybe","Maybe"] [(TypeVar a)])))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := PureScript_Backend_Optimizer_NativeMaps_LookupStringImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_MemberEvalRefImpl = // TAST: (ForAll [k, a] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","EvalRefCompare"] []), (Func [(TypeVar k), (TypeVar k)] (ADT ["Data","Ordering","Ordering"] [])), (TypeVar k), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])] Boolean))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := PureScript_Backend_Optimizer_NativeMaps_MemberEvalRefImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_QualifiedIdentCompare = // TAST: (ADT ["PureScript","Backend","Optimizer","NativeMaps","QualifiedIdentCompare"] [])
gopurs_runtime.Box(PureScript_Backend_Optimizer_NativeMaps_QualifiedIdentCompare)
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_StringCompare = // TAST: (ADT ["PureScript","Backend","Optimizer","NativeMaps","StringCompare"] [])
gopurs_runtime.Box(PureScript_Backend_Optimizer_NativeMaps_StringCompare)
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_TcoRefCompare = // TAST: (ADT ["PureScript","Backend","Optimizer","NativeMaps","TcoRefCompare"] [])
gopurs_runtime.Box(PureScript_Backend_Optimizer_NativeMaps_TcoRefCompare)
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_UnionStringImpl = // TAST: (ForAll [k, v] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","StringCompare"] []), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)]), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := PureScript_Backend_Optimizer_NativeMaps_UnionStringImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_UnionWithIntImpl = // TAST: (ForAll [k, v] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","IntCompare"] []), (Func [(TypeVar v), (TypeVar v)] (TypeVar v)), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)]), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := func(p0_0 any) func(any) any {
			inner_res0 := gopurs_runtime.Apply(arg1, gopurs_runtime.Box(p0_0))
			return func(p1_0 any) any {
			return gopurs_runtime.Apply(inner_res0, gopurs_runtime.Box(p1_0))
		}
		}
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := PureScript_Backend_Optimizer_NativeMaps_UnionWithIntImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_UnionWithStringImpl = // TAST: (ForAll [k, v] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","StringCompare"] []), (Func [(TypeVar v), (TypeVar v)] (TypeVar v)), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)]), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := func(p0_0 any) func(any) any {
			inner_res0 := gopurs_runtime.Apply(arg1, gopurs_runtime.Box(p0_0))
			return func(p1_0 any) any {
			return gopurs_runtime.Apply(inner_res0, gopurs_runtime.Box(p1_0))
		}
		}
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := PureScript_Backend_Optimizer_NativeMaps_UnionWithStringImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_NativeMaps_UnionWithTcoRefImpl = // TAST: (ForAll [k, v] (Func [(ADT ["PureScript","Backend","Optimizer","NativeMaps","TcoRefCompare"] []), (Func [(TypeVar k), (TypeVar k)] (ADT ["Data","Ordering","Ordering"] [])), (Func [(TypeVar v), (TypeVar v)] (TypeVar v)), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)]), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := func(p0_0 any) func(any) any {
			inner_res0 := gopurs_runtime.Apply(arg2, gopurs_runtime.Box(p0_0))
			return func(p1_0 any) any {
			return gopurs_runtime.Apply(inner_res0, gopurs_runtime.Box(p1_0))
		}
		}
	go_arg3 := arg3
	go_arg4 := arg4
	go_res := PureScript_Backend_Optimizer_NativeMaps_UnionWithTcoRefImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return go_res
})