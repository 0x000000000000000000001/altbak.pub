package purescript


 

import "gopurs/output/gopurs_runtime"

// The authoritative CST parser stays on the PureScript side.
func PureScript_Backend_Optimizer_Directives_ParseDirectiveLineImpl(reference gopurs_runtime.Value, line string) gopurs_runtime.Value {
	return gopurs_runtime.Apply(reference, gopurs_runtime.Str(line))
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_PureScript_Backend_Optimizer_Directives_ParseDirectiveLineImpl = // TAST: (Func [(Func [String] (ADT ["Data","Either","Either"] [(Record (Row [position: (Record (Row [line: Int, column: Int] Empty)), error: (ADT ["PureScript","CST","Errors","ParseError"] [])] Empty)), (ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Tuple","Tuple"] [(ADT ["PureScript","Backend","Optimizer","Semantics","EvalRef"] []), (ADT ["Data","Tuple","Tuple"] [(ADT ["PureScript","Backend","Optimizer","Semantics","InlineAccessor"] []), (ADT ["PureScript","Backend","Optimizer","Semantics","InlineDirective"] [])])])])])), String] (ADT ["Data","Either","Either"] [(Record (Row [position: (Record (Row [line: Int, column: Int] Empty)), error: (ADT ["PureScript","CST","Errors","ParseError"] [])] Empty)), (ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Tuple","Tuple"] [(ADT ["PureScript","Backend","Optimizer","Semantics","EvalRef"] []), (ADT ["Data","Tuple","Tuple"] [(ADT ["PureScript","Backend","Optimizer","Semantics","InlineAccessor"] []), (ADT ["PureScript","Backend","Optimizer","Semantics","InlineDirective"] [])])])])]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_res := PureScript_Backend_Optimizer_Directives_ParseDirectiveLineImpl(go_arg0, go_arg1)
	return go_res
})