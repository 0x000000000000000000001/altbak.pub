package purescript

import "gopurs/output/gopurs_runtime"

 

func Test_Assert_AssertImpl(message string, success bool, _ interface{}) interface{} {
	if !success {
		panic(message)
	}
	return nil
}

func Test_Assert_CheckThrows(fn func(interface{}) interface{}, _ interface{}) bool {
	var success bool
	func() {
		defer func() {
			if r := recover(); r != nil {
				success = true
			}
		}()
		fn(nil)
		success = false
	}()
	return success
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_Test_Assert_AssertImpl = // TAST: (Func [String, Boolean] (ADT ["Effect","Effect"] [Unit]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[bool](arg1)
	go_arg2 := arg2
	go_res := Test_Assert_AssertImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Test_Assert_CheckThrows = // TAST: (ForAll [a] (Func [(Func [Unit] (TypeVar a))] (ADT ["Effect","Effect"] [Boolean])))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 any) any {
			return gopurs_runtime.Apply(arg0, gopurs_runtime.Box(p0_0))
		}
	go_arg1 := arg1
	go_res := Test_Assert_CheckThrows(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})