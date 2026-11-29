package purescript

import "gopurs/output/gopurs_runtime"

 

func PureScript_Backend_Optimizer_Semantics_NegateNumber(value float64) float64 {
	return -value
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_PureScript_Backend_Optimizer_Semantics_NegateNumber = // TAST: (Func [Number] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[float64](arg0)
	go_res := PureScript_Backend_Optimizer_Semantics_NegateNumber(go_arg0)
	return gopurs_runtime.Box(go_res)
})