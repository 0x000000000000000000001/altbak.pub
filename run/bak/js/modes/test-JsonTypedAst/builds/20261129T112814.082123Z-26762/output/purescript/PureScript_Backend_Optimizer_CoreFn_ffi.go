package purescript


 

import "gopurs/output/gopurs_runtime"

// The PureScript oracle stays authoritative on the Go host: this adapter only
// applies it to the two arguments, with the exact direct-call ABI.
func PureScript_Backend_Optimizer_CoreFn_CompareQualifiedIdentImpl(reference gopurs_runtime.Value, a gopurs_runtime.Value, b gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(reference, a, b)
}

// EqQualifiedIdentImpl is the Boolean counterpart; the runtime stores booleans
// in IntVal, so BoolVal preserves the oracle result exactly.
func PureScript_Backend_Optimizer_CoreFn_EqQualifiedIdentImpl(reference gopurs_runtime.Value, a gopurs_runtime.Value, b gopurs_runtime.Value) bool {
	return gopurs_runtime.Apply2(reference, a, b).BoolVal()
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_PureScript_Backend_Optimizer_CoreFn_CompareQualifiedIdentImpl = // TAST: (Func [(Func [(ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), (ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String])] (ADT ["Data","Ordering","Ordering"] [])), (ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), (ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String])] (ADT ["Data","Ordering","Ordering"] []))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := PureScript_Backend_Optimizer_CoreFn_CompareQualifiedIdentImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_CoreFn_EqQualifiedIdentImpl = // TAST: (Func [(Func [(ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), (ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String])] Boolean), (ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), (ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String])] Boolean)
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := PureScript_Backend_Optimizer_CoreFn_EqQualifiedIdentImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})