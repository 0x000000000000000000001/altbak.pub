package purescript

import "gopurs/output/gopurs_runtime"

import (
	"reflect"
	"sync"
)

// A curried result uses the existing native FFI callback return convention.
func PureScript_Backend_Optimizer_BoundedMemo_CreateBoundedMemo[A, B, R any](capacity int64, f func(A, B) R) func() func(A) func(B) R {
	create := createBoundedMemoCache(capacity, f)
	return func() func(A) func(B) R {
		lookup := create()
		return func(a A) func(B) R {
			return func(b B) R { return lookup(a, b) }
		}
	}
}

// Keep keys as native strings so equal names reuse results even when callers
// produce distinct boxed String values.
func PureScript_Backend_Optimizer_BoundedMemo_CreateStringMemo[R any](capacity int64, f func(string, string) R) func() func(string) func(string) R {
	create := createBoundedMemoCache[string, string, R](capacity, f)
	return func() func(string) func(string) R {
		lookup := create()
		return func(a string) func(string) R {
			return func(b string) R { return lookup(a, b) }
		}
	}
}

// Private memoization for immutable compiler trees. Comparable opaque native
// representations are keyed without traversing their contents. Unsupported
// representations deliberately miss. This is not a general mutable-object cache.
func createBoundedMemoCache[A, B, R any](capacity int64, f func(A, B) R) func() func(A, B) R {
	return func() func(A, B) R {
		if capacity <= 0 {
			return f
		}
		type key struct{ first, second any }
		var entries map[key]R
		var fifo []key
		next := 0
		var mutex sync.RWMutex
		return func(a A, b B) R {
			if !boundedMemoIdentitySupported(a) || !boundedMemoIdentitySupported(b) {
				return f(a, b)
			}
			k := key{a, b}
			mutex.RLock()
			result, found := entries[k]
			mutex.RUnlock()
			if found {
				return result
			}
			// Keep pure computation outside the lock: nested calls cannot deadlock.
			result = f(a, b)
			mutex.Lock()
			if existing, found := entries[k]; found {
				mutex.Unlock()
				return existing
			}
			if entries == nil {
				entries = make(map[key]R)
				fifo = make([]key, int(capacity))
			}
			if len(entries) == len(fifo) {
				delete(entries, fifo[next])
			}
			fifo[next] = k
			next = (next + 1) % len(fifo)
			entries[k] = result
			mutex.Unlock()
			return result
		}
	}
}

func boundedMemoIdentitySupported(value any) bool {
	v := reflect.ValueOf(value)
	if !v.IsValid() || !v.Comparable() {
		return false
	}
	switch v.Kind() {
	case reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		return false
	}
	return true
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_PureScript_Backend_Optimizer_BoundedMemo_CreateBoundedMemo = // TAST: (ForAll [a, b, c] (Func [Int, (ADT ["Data","Function","Uncurried","Fn2"] [(TypeVar a), (TypeVar b), (TypeVar c)])] (ADT ["Effect","Effect"] [(Func [(TypeVar a), (TypeVar b)] (TypeVar c))])))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[int64](arg0)
	go_arg1 := func(p0_0 gopurs_runtime.Value, p0_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(arg1, p0_0, p0_1)
		}
	go_res := PureScript_Backend_Optimizer_BoundedMemo_CreateBoundedMemo[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value](go_arg0, go_arg1)
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				inner_res := go_res()
				return gopurs_runtime.Func(func(arg gopurs_runtime.Value) gopurs_runtime.Value {
				inner_res := inner_res(arg)
				return gopurs_runtime.Func(inner_res)
			})
			})
})
var _Gopurs_PureScript_Backend_Optimizer_BoundedMemo_CreateStringMemo = // TAST: (ForAll [a] (Func [Int, (ADT ["Data","Function","Uncurried","Fn2"] [String, String, (TypeVar a)])] (ADT ["Effect","Effect"] [(Func [String, String] (TypeVar a))])))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[int64](arg0)
	go_arg1 := func(p0_0 string, p0_1 string) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(arg1, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := PureScript_Backend_Optimizer_BoundedMemo_CreateStringMemo[gopurs_runtime.Value](go_arg0, go_arg1)
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				inner_res := go_res()
				return gopurs_runtime.Func(func(arg gopurs_runtime.Value) gopurs_runtime.Value {
				inner_res := inner_res(gopurs_runtime.Unbox[string](arg))
				return gopurs_runtime.Func(func(arg gopurs_runtime.Value) gopurs_runtime.Value {
				inner_res := inner_res(gopurs_runtime.Unbox[string](arg))
				return inner_res
			})
			})
			})
})