package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Partial_Unsafe_unsafePartial gopurs_runtime.Value
var once_Partial_Unsafe_unsafePartial sync.Once
func Get_Partial_Unsafe_unsafePartial() gopurs_runtime.Value {
	once_Partial_Unsafe_unsafePartial.Do(func() {
		cache_Partial_Unsafe_unsafePartial = Get_Partial_Unsafe__unsafePartial()
	})
	return cache_Partial_Unsafe_unsafePartial
}

var cache_Partial_Unsafe_unsafePartial__570301863 gopurs_runtime.Value
var once_Partial_Unsafe_unsafePartial__570301863 sync.Once
func Get_Partial_Unsafe_unsafePartial__570301863() gopurs_runtime.Value {
	once_Partial_Unsafe_unsafePartial__570301863.Do(func() {
		cache_Partial_Unsafe_unsafePartial__570301863 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Int(Call_Partial_Unsafe_unsafePartial__570301863(__eta_norm_0_0_box))
})
	})
	return cache_Partial_Unsafe_unsafePartial__570301863
}

var cache_Partial_Unsafe_unsafeCrashWith gopurs_runtime.Value
var once_Partial_Unsafe_unsafeCrashWith sync.Once
func Get_Partial_Unsafe_unsafeCrashWith() gopurs_runtime.Value {
	once_Partial_Unsafe_unsafeCrashWith.Do(func() {
		cache_Partial_Unsafe_unsafeCrashWith = gopurs_runtime.Func(func(msg_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Partial_Unsafe_unsafeCrashWith(msg_0_box.StrVal())
})
	})
	return cache_Partial_Unsafe_unsafeCrashWith
}

func Call_Partial_Unsafe_unsafePartial__570301863(__eta_norm_0_0_loop gopurs_runtime.Value) int64 {
unsafePartial__570301863:
for {
if false { continue unsafePartial__570301863 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply(Get_Partial_Unsafe__unsafePartial(), __eta_norm_0_0).IntVal
}
}

func Call_Partial_Unsafe_unsafeCrashWith(msg_0 string) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.Str(msg_0))
}

func Get_Partial_Unsafe__unsafePartial() gopurs_runtime.Value {
	return _Gopurs_Partial_Unsafe__UnsafePartial
}
