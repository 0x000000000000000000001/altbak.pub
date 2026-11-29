package purescript


 

import (
	"os"
	"strconv"
	"strings"

	"gopurs/output/gopurs_runtime"
)

func PureScript_Backend_Optimizer_App_ModuleReadConcurrency() int {
	configured := os.Getenv("GOPURS_JOBS")
	if configured != "" && strings.Trim(configured, "0123456789") == "" {
		if jobs, err := strconv.Atoi(configured); err == nil && jobs >= 1 && jobs <= 64 {
			return jobs
		}
	}
	return 8
}

// The legacy JSON BackendModule cache is not used by gopurs. Native ADTs cannot
// use the JavaScript object encoding without an explicit portable codec.
func PureScript_Backend_Optimizer_App_Stringify(version string, value gopurs_runtime.Value) string {
	panic("Native PBO does not support the legacy JSON BackendModule cache")
}

func PureScript_Backend_Optimizer_App_ParseImpl(just gopurs_runtime.Value, nothing gopurs_runtime.Value, expectedVersion string, contents string) gopurs_runtime.Value {
	// Decline incompatible cache entries rather than constructing invalid ADTs.
	return nothing
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_PureScript_Backend_Optimizer_App_ModuleReadConcurrency = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {

go_res := PureScript_Backend_Optimizer_App_ModuleReadConcurrency()
return gopurs_runtime.Int(int64(go_res))
})
var _Gopurs_PureScript_Backend_Optimizer_App_ParseImpl = // TAST: (ForAll [a] (Func [(Func [(TypeVar a)] (ADT ["Data","Maybe","Maybe"] [(TypeVar a)])), (ADT ["Data","Maybe","Maybe"] [(TypeVar a)]), String, String] (ADT ["Data","Maybe","Maybe"] [(TypeVar a)])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := gopurs_runtime.Unbox[string](arg2)
	go_arg3 := gopurs_runtime.Unbox[string](arg3)
	go_res := PureScript_Backend_Optimizer_App_ParseImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_App_Stringify = // TAST: (ForAll [a] (Func [String, (TypeVar a)] String))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_res := PureScript_Backend_Optimizer_App_Stringify(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})