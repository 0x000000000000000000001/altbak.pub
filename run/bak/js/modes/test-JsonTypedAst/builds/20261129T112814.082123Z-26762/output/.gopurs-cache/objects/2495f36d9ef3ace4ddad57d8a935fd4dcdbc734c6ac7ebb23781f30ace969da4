//gopurs:missing-ffi-v1:{"binding":"_Gopurs_PureScript_Backend_Optimizer_Cache_ReadPurmetaStatsJson","module":"PureScript.Backend.Optimizer.Cache","path":"/Users/0x1/Documents/htdocs/purescript-backend-optimizer-gopurs/src/PureScript/Backend/Optimizer/Cache.go","symbol":"readPurmetaStatsJson"}
//gopurs:missing-ffi-v1:{"binding":"_Gopurs_PureScript_Backend_Optimizer_Cache_SetPurmetaCacheBudgetBytes","module":"PureScript.Backend.Optimizer.Cache","path":"/Users/0x1/Documents/htdocs/purescript-backend-optimizer-gopurs/src/PureScript/Backend/Optimizer/Cache.go","symbol":"setPurmetaCacheBudgetBytes"}
//gopurs:missing-ffi-v1:{"binding":"_Gopurs_PureScript_Backend_Optimizer_Cache_SetPurmetaStatsEnabled","module":"PureScript.Backend.Optimizer.Cache","path":"/Users/0x1/Documents/htdocs/purescript-backend-optimizer-gopurs/src/PureScript/Backend/Optimizer/Cache.go","symbol":"setPurmetaStatsEnabled"}
package purescript


 

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"sync"
	"time"

	"gopurs/output/gopurs_runtime"
)

var processEpoch = time.Now()

// NowMillis reports monotonic elapsed milliseconds for instrumentation.
func PureScript_Backend_Optimizer_Cache_NowMillis() float64 {
	return float64(time.Since(processEpoch).Nanoseconds()) / 1e6
}

// Native bootstrap keeps immutable implementations in memory for one build.
// V8's .purmeta encoding is not portable to Go. There is no disk fallback, so
// clear/trim cannot evict this authoritative store. BeginPurmetaBuild releases
// the previous build's implementations and prevents stale specialization reuse.
// Unlike the JavaScript LRU, this first native implementation has no byte budget.
var purmetaMu sync.RWMutex
var purmetaModules = make(map[string]gopurs_runtime.Value)

func PureScript_Backend_Optimizer_Cache_BeginPurmetaBuild(_ gopurs_runtime.Value) gopurs_runtime.Value {
	purmetaMu.Lock()
	purmetaModules = make(map[string]gopurs_runtime.Value)
	purmetaMu.Unlock()
	return gopurs_runtime.Value{}
}

func PureScript_Backend_Optimizer_Cache_WritePurmetaSyncImpl(moduleName string, data gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	purmetaMu.Lock()
	purmetaModules[moduleName] = data
	purmetaMu.Unlock()
	return gopurs_runtime.Value{}
}

func PureScript_Backend_Optimizer_Cache_ReadPurmetaSyncImpl(moduleName string, just gopurs_runtime.Value, nothing gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	purmetaMu.RLock()
	data, found := purmetaModules[moduleName]
	purmetaMu.RUnlock()
	if !found {
		return nothing
	}
	return gopurs_runtime.Apply(just, data)
}

// WriteAllocProfileImpl writes the cumulative allocation profile (pprof
// "allocs") to the given path. Used by allocation campaigns; errors are
// reported on stderr and never fail the build.
func PureScript_Backend_Optimizer_Cache_WriteAllocProfileImpl(path string, _ gopurs_runtime.Value) gopurs_runtime.Value {
	f, err := os.Create(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[Cache] cannot create allocation profile %s: %v\n", path, err)
		return gopurs_runtime.Value{}
	}
	if err := pprof.Lookup("allocs").WriteTo(f, 0); err != nil {
		fmt.Fprintf(os.Stderr, "[Cache] cannot write allocation profile %s: %v\n", path, err)
	}
	if err := f.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "[Cache] cannot close allocation profile %s: %v\n", path, err)
	}
	return gopurs_runtime.Value{}
}

func PureScript_Backend_Optimizer_Cache_ClearPurmetaCacheImpl(_ gopurs_runtime.Value) gopurs_runtime.Value {
	// There is no secondary decoded cache in the native implementation.
	return gopurs_runtime.Value{}
}

func PureScript_Backend_Optimizer_Cache_TrimPurmetaCacheImpl(_ gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{}
}

func PureScript_Backend_Optimizer_Cache_LogMemoryImpl(label string, _ gopurs_runtime.Value) gopurs_runtime.Value {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	fmt.Printf("[Memory - %s] HeapAlloc: %d MB | HeapSys: %d MB\n", label, stats.HeapAlloc/(1024*1024), stats.HeapSys/(1024*1024))
	return gopurs_runtime.Value{}
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_PureScript_Backend_Optimizer_Cache_BeginPurmetaBuild = // TAST: (ADT ["Effect","Effect"] [Unit])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := PureScript_Backend_Optimizer_Cache_BeginPurmetaBuild(go_arg0)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_Cache_ClearPurmetaCacheImpl = // TAST: (ADT ["Effect","Effect"] [Unit])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := PureScript_Backend_Optimizer_Cache_ClearPurmetaCacheImpl(go_arg0)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_Cache_LogMemoryImpl = // TAST: (Func [String] (ADT ["Effect","Effect"] [Unit]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_res := PureScript_Backend_Optimizer_Cache_LogMemoryImpl(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_Cache_NowMillis = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {

go_res := PureScript_Backend_Optimizer_Cache_NowMillis()
return gopurs_runtime.Box(go_res)
})
var _Gopurs_PureScript_Backend_Optimizer_Cache_ReadPurmetaStatsJson = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value { panic("FFI not implemented: readPurmetaStatsJson"); return gopurs_runtime.Value{} })
var _Gopurs_PureScript_Backend_Optimizer_Cache_ReadPurmetaSyncImpl = // TAST: (Func [String, (Func [(ADT ["Data","Map","Internal","Map"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), (ADT ["Data","Tuple","Tuple"] [(Record (Row [usages: (ADT ["Data","Map","Internal","Map"] [Int, (Record (Row [total: Int, captured: (ADT ["PureScript","Backend","Optimizer","Analysis","Capture"] []), arities: (ADT ["Data","Map","Internal","Map"] [Int, Unit]), call: Int, access: Int, case: Int, update: Int] Empty))]), size: Int, complexity: (ADT ["PureScript","Backend","Optimizer","Analysis","Complexity"] []), args: (Array (Record (Row [total: Int, captured: (ADT ["PureScript","Backend","Optimizer","Analysis","Capture"] []), arities: (ADT ["Data","Map","Internal","Map"] [Int, Unit]), call: Int, access: Int, case: Int, update: Int] Empty))), rewrite: Boolean, deps: (ADT ["Data","Map","Internal","Map"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), Unit]), result: (ADT ["PureScript","Backend","Optimizer","Analysis","ResultTerm"] []), externs: Boolean] Empty)), (ADT ["PureScript","Backend","Optimizer","Semantics","ExternImpl"] [])])])] (ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Map","Internal","Map"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), (ADT ["Data","Tuple","Tuple"] [(Record (Row [usages: (ADT ["Data","Map","Internal","Map"] [Int, (Record (Row [total: Int, captured: (ADT ["PureScript","Backend","Optimizer","Analysis","Capture"] []), arities: (ADT ["Data","Map","Internal","Map"] [Int, Unit]), call: Int, access: Int, case: Int, update: Int] Empty))]), size: Int, complexity: (ADT ["PureScript","Backend","Optimizer","Analysis","Complexity"] []), args: (Array (Record (Row [total: Int, captured: (ADT ["PureScript","Backend","Optimizer","Analysis","Capture"] []), arities: (ADT ["Data","Map","Internal","Map"] [Int, Unit]), call: Int, access: Int, case: Int, update: Int] Empty))), rewrite: Boolean, deps: (ADT ["Data","Map","Internal","Map"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), Unit]), result: (ADT ["PureScript","Backend","Optimizer","Analysis","ResultTerm"] []), externs: Boolean] Empty)), (ADT ["PureScript","Backend","Optimizer","Semantics","ExternImpl"] [])])])])), (ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Map","Internal","Map"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), (ADT ["Data","Tuple","Tuple"] [(Record (Row [usages: (ADT ["Data","Map","Internal","Map"] [Int, (Record (Row [total: Int, captured: (ADT ["PureScript","Backend","Optimizer","Analysis","Capture"] []), arities: (ADT ["Data","Map","Internal","Map"] [Int, Unit]), call: Int, access: Int, case: Int, update: Int] Empty))]), size: Int, complexity: (ADT ["PureScript","Backend","Optimizer","Analysis","Complexity"] []), args: (Array (Record (Row [total: Int, captured: (ADT ["PureScript","Backend","Optimizer","Analysis","Capture"] []), arities: (ADT ["Data","Map","Internal","Map"] [Int, Unit]), call: Int, access: Int, case: Int, update: Int] Empty))), rewrite: Boolean, deps: (ADT ["Data","Map","Internal","Map"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), Unit]), result: (ADT ["PureScript","Backend","Optimizer","Analysis","ResultTerm"] []), externs: Boolean] Empty)), (ADT ["PureScript","Backend","Optimizer","Semantics","ExternImpl"] [])])])])] (ADT ["Effect","Effect"] [(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Map","Internal","Map"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), (ADT ["Data","Tuple","Tuple"] [(Record (Row [usages: (ADT ["Data","Map","Internal","Map"] [Int, (Record (Row [total: Int, captured: (ADT ["PureScript","Backend","Optimizer","Analysis","Capture"] []), arities: (ADT ["Data","Map","Internal","Map"] [Int, Unit]), call: Int, access: Int, case: Int, update: Int] Empty))]), size: Int, complexity: (ADT ["PureScript","Backend","Optimizer","Analysis","Complexity"] []), args: (Array (Record (Row [total: Int, captured: (ADT ["PureScript","Backend","Optimizer","Analysis","Capture"] []), arities: (ADT ["Data","Map","Internal","Map"] [Int, Unit]), call: Int, access: Int, case: Int, update: Int] Empty))), rewrite: Boolean, deps: (ADT ["Data","Map","Internal","Map"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), Unit]), result: (ADT ["PureScript","Backend","Optimizer","Analysis","ResultTerm"] []), externs: Boolean] Empty)), (ADT ["PureScript","Backend","Optimizer","Semantics","ExternImpl"] [])])])])]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := PureScript_Backend_Optimizer_Cache_ReadPurmetaSyncImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_Cache_SetPurmetaCacheBudgetBytes = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value { panic("FFI not implemented: setPurmetaCacheBudgetBytes"); return gopurs_runtime.Value{} })
var _Gopurs_PureScript_Backend_Optimizer_Cache_SetPurmetaStatsEnabled = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value { panic("FFI not implemented: setPurmetaStatsEnabled"); return gopurs_runtime.Value{} })
var _Gopurs_PureScript_Backend_Optimizer_Cache_TrimPurmetaCacheImpl = // TAST: (ADT ["Effect","Effect"] [Unit])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := PureScript_Backend_Optimizer_Cache_TrimPurmetaCacheImpl(go_arg0)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_Cache_WriteAllocProfileImpl = // TAST: (Func [String] (ADT ["Effect","Effect"] [Unit]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_res := PureScript_Backend_Optimizer_Cache_WriteAllocProfileImpl(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_PureScript_Backend_Optimizer_Cache_WritePurmetaSyncImpl = // TAST: (Func [String, (ADT ["Data","Map","Internal","Map"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), (ADT ["Data","Tuple","Tuple"] [(Record (Row [usages: (ADT ["Data","Map","Internal","Map"] [Int, (Record (Row [total: Int, captured: (ADT ["PureScript","Backend","Optimizer","Analysis","Capture"] []), arities: (ADT ["Data","Map","Internal","Map"] [Int, Unit]), call: Int, access: Int, case: Int, update: Int] Empty))]), size: Int, complexity: (ADT ["PureScript","Backend","Optimizer","Analysis","Complexity"] []), args: (Array (Record (Row [total: Int, captured: (ADT ["PureScript","Backend","Optimizer","Analysis","Capture"] []), arities: (ADT ["Data","Map","Internal","Map"] [Int, Unit]), call: Int, access: Int, case: Int, update: Int] Empty))), rewrite: Boolean, deps: (ADT ["Data","Map","Internal","Map"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Qualified"] [String]), Unit]), result: (ADT ["PureScript","Backend","Optimizer","Analysis","ResultTerm"] []), externs: Boolean] Empty)), (ADT ["PureScript","Backend","Optimizer","Semantics","ExternImpl"] [])])])] (ADT ["Effect","Effect"] [Unit]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := PureScript_Backend_Optimizer_Cache_WritePurmetaSyncImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})