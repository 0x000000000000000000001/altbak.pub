package purescript


import (
	"reflect"
	"gopurs/output/gopurs_runtime"
)

func PureScript_Backend_Optimizer_Monomorphize_EvaluateTracked(action gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(action, gopurs_runtime.Value{})
	})
}

// Private guard for immutable compiler inputs. The native FFI bridge passes
// opaque comparable values unchanged, including their pointer and numeric bits.
// Unsupported representations simply miss the cache. This is not a general
// equality operation for mutable objects or arbitrary native Go structures.
func PureScript_Backend_Optimizer_Monomorphize_SameIdentity(a, b any) bool {
	x, y := reflect.ValueOf(a), reflect.ValueOf(b)
	if !x.IsValid() || !y.IsValid() || x.Type() != y.Type() || !x.Comparable() || !y.Comparable() {
		return false
	}
	switch x.Kind() {
	case reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		return false
	}
	return x.Equal(y)
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_PureScript_Backend_Optimizer_Monomorphize_EvaluateTracked = // TAST: (ForAll [a] (Func [(Func [Unit] (TypeVar a))] (ADT ["Effect","Effect"] [(TypeVar a)])))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := PureScript_Backend_Optimizer_Monomorphize_EvaluateTracked(go_arg0)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_Monomorphize_SameIdentity = // TAST: (ForAll [a] (Func [(TypeVar a), (TypeVar a)] Boolean))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := PureScript_Backend_Optimizer_Monomorphize_SameIdentity(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})