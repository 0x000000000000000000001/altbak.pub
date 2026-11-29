package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Node_EventEmitter_discard gopurs_runtime.Value
var once_Node_EventEmitter_discard sync.Once
func Get_Node_EventEmitter_discard() gopurs_runtime.Value {
	once_Node_EventEmitter_discard.Do(func() {
		cache_Node_EventEmitter_discard = Get_Control_Bind_discard__1714184905()
	})
	return cache_Node_EventEmitter_discard
}

var cache_Node_EventEmitter_pure gopurs_runtime.Value
var once_Node_EventEmitter_pure sync.Once
func Get_Node_EventEmitter_pure() gopurs_runtime.Value {
	once_Node_EventEmitter_pure.Do(func() {
		cache_Node_EventEmitter_pure = Get_Effect_pureE()
	})
	return cache_Node_EventEmitter_pure
}

var cache_Node_EventEmitter_go__map gopurs_runtime.Value
var once_Node_EventEmitter_go__map sync.Once
func Get_Node_EventEmitter_go__map() gopurs_runtime.Value {
	once_Node_EventEmitter_go__map.Do(func() {
		cache_Node_EventEmitter_go__map = Get_Data_Functor_map__4008632948()
	})
	return cache_Node_EventEmitter_go__map
}

var cache_Node_EventEmitter_EventHandle gopurs_runtime.Value
var once_Node_EventEmitter_EventHandle sync.Once
func Get_Node_EventEmitter_EventHandle() gopurs_runtime.Value {
	once_Node_EventEmitter_EventHandle.Do(func() {
		cache_Node_EventEmitter_EventHandle = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4152640982, UnsafePtr: unsafe.Pointer((&Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.StrVal(), value1}))}
})
})
	})
	return cache_Node_EventEmitter_EventHandle
}

var cache_Node_EventEmitter_EventHandle__999803615 gopurs_runtime.Value
var once_Node_EventEmitter_EventHandle__999803615 sync.Once
func Get_Node_EventEmitter_EventHandle__999803615() gopurs_runtime.Value {
	once_Node_EventEmitter_EventHandle__999803615.Do(func() {
		cache_Node_EventEmitter_EventHandle__999803615 = gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4152640982, UnsafePtr: unsafe.Pointer(Call_Node_EventEmitter_EventHandle__999803615(__eta_norm_1_0_box.StrVal(), __eta_norm_0_1_box))}
})
	})
	return cache_Node_EventEmitter_EventHandle__999803615
}

var cache_Node_EventEmitter_unsafePrependOnceListener gopurs_runtime.Value
var once_Node_EventEmitter_unsafePrependOnceListener sync.Once
func Get_Node_EventEmitter_unsafePrependOnceListener() gopurs_runtime.Value {
	once_Node_EventEmitter_unsafePrependOnceListener.Do(func() {
		cache_Node_EventEmitter_unsafePrependOnceListener = gopurs_runtime.Func3(func(a_0 gopurs_runtime.Value, __local_var_1 gopurs_runtime.Value, __local_var_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.Apply3(Get_Node_EventEmitter_gopursUnsafePrependOnceListener(), a_0, gopurs_runtime.NormalizeStringValue(__local_var_1), __local_var_2), gopurs_runtime.Value{})
})
	})
	return cache_Node_EventEmitter_unsafePrependOnceListener
}

var cache_Node_EventEmitter_unsafePrependListener gopurs_runtime.Value
var once_Node_EventEmitter_unsafePrependListener sync.Once
func Get_Node_EventEmitter_unsafePrependListener() gopurs_runtime.Value {
	once_Node_EventEmitter_unsafePrependListener.Do(func() {
		cache_Node_EventEmitter_unsafePrependListener = gopurs_runtime.Func3(func(a_0 gopurs_runtime.Value, __local_var_1 gopurs_runtime.Value, __local_var_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.Apply3(Get_Node_EventEmitter_gopursUnsafePrependListener(), a_0, gopurs_runtime.NormalizeStringValue(__local_var_1), __local_var_2), gopurs_runtime.Value{})
})
	})
	return cache_Node_EventEmitter_unsafePrependListener
}

var cache_Node_EventEmitter_unsafeOnce gopurs_runtime.Value
var once_Node_EventEmitter_unsafeOnce sync.Once
func Get_Node_EventEmitter_unsafeOnce() gopurs_runtime.Value {
	once_Node_EventEmitter_unsafeOnce.Do(func() {
		cache_Node_EventEmitter_unsafeOnce = gopurs_runtime.Func3(func(a_0 gopurs_runtime.Value, __local_var_1 gopurs_runtime.Value, __local_var_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.Apply3(Get_Node_EventEmitter_gopursUnsafeOnce(), a_0, gopurs_runtime.NormalizeStringValue(__local_var_1), __local_var_2), gopurs_runtime.Value{})
})
	})
	return cache_Node_EventEmitter_unsafeOnce
}

var cache_Node_EventEmitter_unsafeOn gopurs_runtime.Value
var once_Node_EventEmitter_unsafeOn sync.Once
func Get_Node_EventEmitter_unsafeOn() gopurs_runtime.Value {
	once_Node_EventEmitter_unsafeOn.Do(func() {
		cache_Node_EventEmitter_unsafeOn = gopurs_runtime.Func3(func(a_0 gopurs_runtime.Value, __local_var_1 gopurs_runtime.Value, __local_var_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.Apply3(Get_Node_EventEmitter_gopursUnsafeOn(), a_0, gopurs_runtime.NormalizeStringValue(__local_var_1), __local_var_2), gopurs_runtime.Value{})
})
	})
	return cache_Node_EventEmitter_unsafeOn
}

var cache_Node_EventEmitter_unsafeOff gopurs_runtime.Value
var once_Node_EventEmitter_unsafeOff sync.Once
func Get_Node_EventEmitter_unsafeOff() gopurs_runtime.Value {
	once_Node_EventEmitter_unsafeOff.Do(func() {
		cache_Node_EventEmitter_unsafeOff = gopurs_runtime.Func3(func(a_0 gopurs_runtime.Value, __local_var_1 gopurs_runtime.Value, __local_var_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.Apply3(Get_Node_EventEmitter_gopursUnsafeOff(), a_0, gopurs_runtime.NormalizeStringValue(__local_var_1), __local_var_2), gopurs_runtime.Value{})
})
	})
	return cache_Node_EventEmitter_unsafeOff
}

var cache_Node_EventEmitter_unsafeEmitFn3 gopurs_runtime.Value
var once_Node_EventEmitter_unsafeEmitFn3 sync.Once
func Get_Node_EventEmitter_unsafeEmitFn3() gopurs_runtime.Value {
	once_Node_EventEmitter_unsafeEmitFn3.Do(func() {
		cache_Node_EventEmitter_unsafeEmitFn3 = gopurs_runtime.Func4(func(a_0 gopurs_runtime.Value, __local_var_1 gopurs_runtime.Value, __local_var_2 gopurs_runtime.Value, __local_var_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.Apply4(Get_Node_EventEmitter_gopursUnsafeEmitFn3(), a_0, gopurs_runtime.NormalizeStringValue(__local_var_1), __local_var_2, __local_var_3), gopurs_runtime.Value{})
})
	})
	return cache_Node_EventEmitter_unsafeEmitFn3
}

var cache_Node_EventEmitter_unsafeEmitFn2 gopurs_runtime.Value
var once_Node_EventEmitter_unsafeEmitFn2 sync.Once
func Get_Node_EventEmitter_unsafeEmitFn2() gopurs_runtime.Value {
	once_Node_EventEmitter_unsafeEmitFn2.Do(func() {
		cache_Node_EventEmitter_unsafeEmitFn2 = gopurs_runtime.Func3(func(a_0 gopurs_runtime.Value, __local_var_1 gopurs_runtime.Value, __local_var_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.Apply3(Get_Node_EventEmitter_gopursUnsafeEmitFn2(), a_0, gopurs_runtime.NormalizeStringValue(__local_var_1), __local_var_2), gopurs_runtime.Value{})
})
	})
	return cache_Node_EventEmitter_unsafeEmitFn2
}

var cache_Node_EventEmitter_unsafeEmitFn1 gopurs_runtime.Value
var once_Node_EventEmitter_unsafeEmitFn1 sync.Once
func Get_Node_EventEmitter_unsafeEmitFn1() gopurs_runtime.Value {
	once_Node_EventEmitter_unsafeEmitFn1.Do(func() {
		cache_Node_EventEmitter_unsafeEmitFn1 = gopurs_runtime.Func2(func(a_0 gopurs_runtime.Value, __local_var_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Node_EventEmitter_gopursUnsafeEmitFn1(), a_0, gopurs_runtime.NormalizeStringValue(__local_var_1)), gopurs_runtime.Value{})
})
	})
	return cache_Node_EventEmitter_unsafeEmitFn1
}

var cache_Node_EventEmitter_setMaxListeners gopurs_runtime.Value
var once_Node_EventEmitter_setMaxListeners sync.Once
func Get_Node_EventEmitter_setMaxListeners() gopurs_runtime.Value {
	once_Node_EventEmitter_setMaxListeners.Do(func() {
		cache_Node_EventEmitter_setMaxListeners = gopurs_runtime.Func2(func(max_0_box gopurs_runtime.Value, emitter_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_EventEmitter_setMaxListeners(max_0_box.IntVal, emitter_1_box)
})
	})
	return cache_Node_EventEmitter_setMaxListeners
}

var cache_Node_EventEmitter_setUnlimitedListeners gopurs_runtime.Value
var once_Node_EventEmitter_setUnlimitedListeners sync.Once
func Get_Node_EventEmitter_setUnlimitedListeners() gopurs_runtime.Value {
	once_Node_EventEmitter_setUnlimitedListeners.Do(func() {
		cache_Node_EventEmitter_setUnlimitedListeners = gopurs_runtime.Apply(Get_Node_EventEmitter_setMaxListeners(), gopurs_runtime.Int(int64(0)))
	})
	return cache_Node_EventEmitter_setUnlimitedListeners
}

var cache_Node_EventEmitter_removeListenerH gopurs_runtime.Value
var once_Node_EventEmitter_removeListenerH sync.Once
func Get_Node_EventEmitter_removeListenerH() gopurs_runtime.Value {
	once_Node_EventEmitter_removeListenerH.Do(func() {
		cache_Node_EventEmitter_removeListenerH = gopurs_runtime.Value{Type: 9, IntVal: 4152640982, UnsafePtr: unsafe.Pointer((&Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, "removeListener", gopurs_runtime.Func(func(cb_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(jsSymbol_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.Apply(cb_0, gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_symbolOrStr(), Get_Data_Either_Left(), Get_Data_Either_Right(), jsSymbol_1)), gopurs_runtime.Value{})
})
})}))}
	})
	return cache_Node_EventEmitter_removeListenerH
}

var cache_Node_EventEmitter_prependOnceListener_ gopurs_runtime.Value
var once_Node_EventEmitter_prependOnceListener_ sync.Once
func Get_Node_EventEmitter_prependOnceListener_() gopurs_runtime.Value {
	once_Node_EventEmitter_prependOnceListener_.Do(func() {
		cache_Node_EventEmitter_prependOnceListener_ = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, psCb_1_box gopurs_runtime.Value, eventEmitter_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_EventEmitter_prependOnceListener_(gopurs_runtime.CoerceToStruct[Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]](v_0_box), psCb_1_box, eventEmitter_2_box)
})
	})
	return cache_Node_EventEmitter_prependOnceListener_
}

var cache_Node_EventEmitter_prependOnceListener gopurs_runtime.Value
var once_Node_EventEmitter_prependOnceListener sync.Once
func Get_Node_EventEmitter_prependOnceListener() gopurs_runtime.Value {
	once_Node_EventEmitter_prependOnceListener.Do(func() {
		cache_Node_EventEmitter_prependOnceListener = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, psCb_1_box gopurs_runtime.Value, eventEmitter_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_EventEmitter_prependOnceListener(gopurs_runtime.CoerceToStruct[Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]](v_0_box), psCb_1_box, eventEmitter_2_box)
})
	})
	return cache_Node_EventEmitter_prependOnceListener
}

var cache_Node_EventEmitter_prependListener_ gopurs_runtime.Value
var once_Node_EventEmitter_prependListener_ sync.Once
func Get_Node_EventEmitter_prependListener_() gopurs_runtime.Value {
	once_Node_EventEmitter_prependListener_.Do(func() {
		cache_Node_EventEmitter_prependListener_ = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, psCb_1_box gopurs_runtime.Value, eventEmitter_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_EventEmitter_prependListener_(gopurs_runtime.CoerceToStruct[Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]](v_0_box), psCb_1_box, eventEmitter_2_box)
})
	})
	return cache_Node_EventEmitter_prependListener_
}

var cache_Node_EventEmitter_prependListener gopurs_runtime.Value
var once_Node_EventEmitter_prependListener sync.Once
func Get_Node_EventEmitter_prependListener() gopurs_runtime.Value {
	once_Node_EventEmitter_prependListener.Do(func() {
		cache_Node_EventEmitter_prependListener = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, psCb_1_box gopurs_runtime.Value, eventEmitter_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_EventEmitter_prependListener(gopurs_runtime.CoerceToStruct[Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]](v_0_box), psCb_1_box, eventEmitter_2_box)
})
	})
	return cache_Node_EventEmitter_prependListener
}

var cache_Node_EventEmitter_once_ gopurs_runtime.Value
var once_Node_EventEmitter_once_ sync.Once
func Get_Node_EventEmitter_once_() gopurs_runtime.Value {
	once_Node_EventEmitter_once_.Do(func() {
		cache_Node_EventEmitter_once_ = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, psCb_1_box gopurs_runtime.Value, eventEmitter_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_EventEmitter_once_(gopurs_runtime.CoerceToStruct[Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]](v_0_box), psCb_1_box, eventEmitter_2_box)
})
	})
	return cache_Node_EventEmitter_once_
}

var cache_Node_EventEmitter_once gopurs_runtime.Value
var once_Node_EventEmitter_once sync.Once
func Get_Node_EventEmitter_once() gopurs_runtime.Value {
	once_Node_EventEmitter_once.Do(func() {
		cache_Node_EventEmitter_once = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, psCb_1_box gopurs_runtime.Value, eventEmitter_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_EventEmitter_once(gopurs_runtime.CoerceToStruct[Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]](v_0_box), psCb_1_box, eventEmitter_2_box)
})
	})
	return cache_Node_EventEmitter_once
}

var cache_Node_EventEmitter_on_ gopurs_runtime.Value
var once_Node_EventEmitter_on_ sync.Once
func Get_Node_EventEmitter_on_() gopurs_runtime.Value {
	once_Node_EventEmitter_on_.Do(func() {
		cache_Node_EventEmitter_on_ = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, psCb_1_box gopurs_runtime.Value, eventEmitter_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_EventEmitter_on_(gopurs_runtime.CoerceToStruct[Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]](v_0_box), psCb_1_box, eventEmitter_2_box)
})
	})
	return cache_Node_EventEmitter_on_
}

var cache_Node_EventEmitter_on gopurs_runtime.Value
var once_Node_EventEmitter_on sync.Once
func Get_Node_EventEmitter_on() gopurs_runtime.Value {
	once_Node_EventEmitter_on.Do(func() {
		cache_Node_EventEmitter_on = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, psCb_1_box gopurs_runtime.Value, eventEmitter_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_EventEmitter_on(gopurs_runtime.CoerceToStruct[Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]](v_0_box), psCb_1_box, eventEmitter_2_box)
})
	})
	return cache_Node_EventEmitter_on
}

var cache_Node_EventEmitter_newListenerH gopurs_runtime.Value
var once_Node_EventEmitter_newListenerH sync.Once
func Get_Node_EventEmitter_newListenerH() gopurs_runtime.Value {
	once_Node_EventEmitter_newListenerH.Do(func() {
		cache_Node_EventEmitter_newListenerH = gopurs_runtime.Value{Type: 9, IntVal: 4152640982, UnsafePtr: unsafe.Pointer((&Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, "newListener", gopurs_runtime.Func(func(cb_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(jsSymbol_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.Apply(cb_0, gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_symbolOrStr(), Get_Data_Either_Left(), Get_Data_Either_Right(), jsSymbol_1)), gopurs_runtime.Value{})
})
})}))}
	})
	return cache_Node_EventEmitter_newListenerH
}

var cache_Node_EventEmitter_go__new gopurs_runtime.Value
var once_Node_EventEmitter_go__new sync.Once
func Get_Node_EventEmitter_go__new() gopurs_runtime.Value {
	once_Node_EventEmitter_go__new.Do(func() {
		cache_Node_EventEmitter_go__new = Get_Node_EventEmitter_newImpl()
	})
	return cache_Node_EventEmitter_go__new
}

var cache_Node_EventEmitter_listenerCount gopurs_runtime.Value
var once_Node_EventEmitter_listenerCount sync.Once
func Get_Node_EventEmitter_listenerCount() gopurs_runtime.Value {
	once_Node_EventEmitter_listenerCount.Do(func() {
		cache_Node_EventEmitter_listenerCount = gopurs_runtime.Func2(func(emitter_0_box gopurs_runtime.Value, eventName_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_EventEmitter_listenerCount(emitter_0_box, eventName_1_box.StrVal())
})
	})
	return cache_Node_EventEmitter_listenerCount
}

var cache_Node_EventEmitter_getMaxListeners gopurs_runtime.Value
var once_Node_EventEmitter_getMaxListeners sync.Once
func Get_Node_EventEmitter_getMaxListeners() gopurs_runtime.Value {
	once_Node_EventEmitter_getMaxListeners.Do(func() {
		cache_Node_EventEmitter_getMaxListeners = gopurs_runtime.Apply(Get_Effect_Uncurried_runEffectFn1(), Get_Node_EventEmitter_getMaxListenersImpl())
	})
	return cache_Node_EventEmitter_getMaxListeners
}

var cache_Node_EventEmitter_eventNames gopurs_runtime.Value
var once_Node_EventEmitter_eventNames sync.Once
func Get_Node_EventEmitter_eventNames() gopurs_runtime.Value {
	once_Node_EventEmitter_eventNames.Do(func() {
		cache_Node_EventEmitter_eventNames = gopurs_runtime.Func(func(ee_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array(Call_Node_EventEmitter_eventNames(ee_0_box))
})
	})
	return cache_Node_EventEmitter_eventNames
}

type Constructor_Node_EventEmitter_EventHandle[T_emitterType any, T_pureScriptCallback any, T_javaScriptCallback any] struct {
	Rc uint32
	V0 string
	V1 gopurs_runtime.Value
}


func Call_Node_EventEmitter_EventHandle__999803615(__eta_norm_1_0_loop string, __eta_norm_0_1_loop gopurs_runtime.Value) *Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value] {
EventHandle__999803615:
for {
if false { continue EventHandle__999803615 }
var __eta_norm_1_0 string = __eta_norm_1_0_loop
_ = __eta_norm_1_0
var __eta_norm_0_1 gopurs_runtime.Value = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return (&Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_1_0, __eta_norm_0_1})
}
}

func Call_Node_EventEmitter_setMaxListeners(max_0 int64, emitter_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_EventEmitter_setMaxListenersImpl(), emitter_1, gopurs_runtime.Int(max_0))
})
}

func Call_Node_EventEmitter_prependOnceListener_(v_0 *Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value], psCb_1 gopurs_runtime.Value, eventEmitter_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_0 shape=Other bindingType=Any
__local_var_3_0 := (v_0).V0
_ = __local_var_3_0
// TAST (Let): __local_var_4_1 shape=App(Other) bindingType=Any
__local_var_4_1 := gopurs_runtime.Apply((v_0).V1, psCb_1)
_ = __local_var_4_1
return gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_unsafePrependOnceListener(), eventEmitter_2, gopurs_runtime.Str(__local_var_3_0), __local_var_4_1)
})
}

func Call_Node_EventEmitter_prependOnceListener(v_0 *Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value], psCb_1 gopurs_runtime.Value, eventEmitter_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_0 shape=Other bindingType=Any
__local_var_3_0 := (v_0).V0
_ = __local_var_3_0
// TAST (Let): jsCb_4_1 shape=App(Other) bindingType=(TypeVar event$scope91)
jsCb_4_1 := gopurs_runtime.Apply((v_0).V1, psCb_1)
_ = jsCb_4_1
__local_var_5_2 := gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_unsafePrependOnceListener(), eventEmitter_2, gopurs_runtime.Str(__local_var_3_0), jsCb_4_1)
_ = __local_var_5_2
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_unsafeOff(), eventEmitter_2, gopurs_runtime.Str(__local_var_3_0), jsCb_4_1)
})
})
}

func Call_Node_EventEmitter_prependListener_(v_0 *Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value], psCb_1 gopurs_runtime.Value, eventEmitter_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_0 shape=Other bindingType=Any
__local_var_3_0 := (v_0).V0
_ = __local_var_3_0
// TAST (Let): __local_var_4_1 shape=App(Other) bindingType=Any
__local_var_4_1 := gopurs_runtime.Apply((v_0).V1, psCb_1)
_ = __local_var_4_1
return gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_unsafePrependListener(), eventEmitter_2, gopurs_runtime.Str(__local_var_3_0), __local_var_4_1)
})
}

func Call_Node_EventEmitter_prependListener(v_0 *Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value], psCb_1 gopurs_runtime.Value, eventEmitter_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_0 shape=Other bindingType=Any
__local_var_3_0 := (v_0).V0
_ = __local_var_3_0
// TAST (Let): jsCb_4_1 shape=App(Other) bindingType=(TypeVar event$scope121)
jsCb_4_1 := gopurs_runtime.Apply((v_0).V1, psCb_1)
_ = jsCb_4_1
__local_var_5_2 := gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_unsafePrependListener(), eventEmitter_2, gopurs_runtime.Str(__local_var_3_0), jsCb_4_1)
_ = __local_var_5_2
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_unsafeOff(), eventEmitter_2, gopurs_runtime.Str(__local_var_3_0), jsCb_4_1)
})
})
}

func Call_Node_EventEmitter_once_(v_0 *Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value], psCb_1 gopurs_runtime.Value, eventEmitter_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_0 shape=Other bindingType=Any
__local_var_3_0 := (v_0).V0
_ = __local_var_3_0
// TAST (Let): __local_var_4_1 shape=App(Other) bindingType=Any
__local_var_4_1 := gopurs_runtime.Apply((v_0).V1, psCb_1)
_ = __local_var_4_1
return gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_unsafeOnce(), eventEmitter_2, gopurs_runtime.Str(__local_var_3_0), __local_var_4_1)
})
}

func Call_Node_EventEmitter_once(v_0 *Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value], psCb_1 gopurs_runtime.Value, eventEmitter_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_0 shape=Other bindingType=Any
__local_var_3_0 := (v_0).V0
_ = __local_var_3_0
// TAST (Let): jsCb_4_1 shape=App(Other) bindingType=(TypeVar event$scope151)
jsCb_4_1 := gopurs_runtime.Apply((v_0).V1, psCb_1)
_ = jsCb_4_1
__local_var_5_2 := gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_unsafeOnce(), eventEmitter_2, gopurs_runtime.Str(__local_var_3_0), jsCb_4_1)
_ = __local_var_5_2
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_unsafeOff(), eventEmitter_2, gopurs_runtime.Str(__local_var_3_0), jsCb_4_1)
})
})
}

func Call_Node_EventEmitter_on_(v_0 *Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value], psCb_1 gopurs_runtime.Value, eventEmitter_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_0 shape=Other bindingType=Any
__local_var_3_0 := (v_0).V0
_ = __local_var_3_0
// TAST (Let): __local_var_4_1 shape=App(Other) bindingType=Any
__local_var_4_1 := gopurs_runtime.Apply((v_0).V1, psCb_1)
_ = __local_var_4_1
return gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_unsafeOn(), eventEmitter_2, gopurs_runtime.Str(__local_var_3_0), __local_var_4_1)
})
}

func Call_Node_EventEmitter_on(v_0 *Constructor_Node_EventEmitter_EventHandle[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value], psCb_1 gopurs_runtime.Value, eventEmitter_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_0 shape=Other bindingType=Any
__local_var_3_0 := (v_0).V0
_ = __local_var_3_0
// TAST (Let): jsCb_4_1 shape=App(Other) bindingType=(TypeVar event$scope181)
jsCb_4_1 := gopurs_runtime.Apply((v_0).V1, psCb_1)
_ = jsCb_4_1
__local_var_5_2 := gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_unsafeOn(), eventEmitter_2, gopurs_runtime.Str(__local_var_3_0), jsCb_4_1)
_ = __local_var_5_2
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_unsafeOff(), eventEmitter_2, gopurs_runtime.Str(__local_var_3_0), jsCb_4_1)
})
})
}

func Call_Node_EventEmitter_listenerCount(emitter_0 gopurs_runtime.Value, eventName_1 string) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Node_EventEmitter_listenerCountImpl(), emitter_0, gopurs_runtime.Str(eventName_1))
})
}

func Call_Node_EventEmitter_eventNames(ee_0 gopurs_runtime.Value) []gopurs_runtime.Value {
arrayIntrinsic_arg_0 := func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp3(Get_Node_EventEmitter_symbolOrStr(), Get_Data_Either_Left(), Get_Data_Either_Right(), x_1)
}
_ = arrayIntrinsic_arg_0
_ = arrayIntrinsic_arg_0
arrayIntrinsic_arg_1 := gopurs_runtime.Apply(Get_Node_EventEmitter_eventNamesImpl(), ee_0)
_ = arrayIntrinsic_arg_1
_ = arrayIntrinsic_arg_1
return func() []gopurs_runtime.Value {
arr_val_arrayMap0 := arrayIntrinsic_arg_1
_ = arr_val_arrayMap0
_ = arr_val_arrayMap0
arr_go_arrayMap0 := gopurs_runtime.ArrayValues(arr_val_arrayMap0)
_ = arr_go_arrayMap0
res_go_arrayMap0 := make([]gopurs_runtime.Value, len(arr_go_arrayMap0))
_ = res_go_arrayMap0
for i_arrayMap0, v_arrayMap0 := range arr_go_arrayMap0 {
res_go_arrayMap0[i_arrayMap0] = arrayIntrinsic_arg_0(v_arrayMap0)
}
return res_go_arrayMap0
}()
}

func Get_Node_EventEmitter_eventNamesImpl() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_EventNamesImpl
}

func Get_Node_EventEmitter_getMaxListenersImpl() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GetMaxListenersImpl
}

func Get_Node_EventEmitter_gopursUnsafeEmitFn1() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn1
}

func Get_Node_EventEmitter_gopursUnsafeEmitFn2() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn2
}

func Get_Node_EventEmitter_gopursUnsafeEmitFn3() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn3
}

func Get_Node_EventEmitter_gopursUnsafeEmitFn4() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn4
}

func Get_Node_EventEmitter_gopursUnsafeEmitFn5() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn5
}

func Get_Node_EventEmitter_gopursUnsafeEmitFn6() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn6
}

func Get_Node_EventEmitter_gopursUnsafeEmitFn7() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn7
}

func Get_Node_EventEmitter_gopursUnsafeEmitFn8() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn8
}

func Get_Node_EventEmitter_gopursUnsafeEmitFn9() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn9
}

func Get_Node_EventEmitter_gopursUnsafeOff() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafeOff
}

func Get_Node_EventEmitter_gopursUnsafeOn() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafeOn
}

func Get_Node_EventEmitter_gopursUnsafeOnce() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafeOnce
}

func Get_Node_EventEmitter_gopursUnsafePrependListener() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafePrependListener
}

func Get_Node_EventEmitter_gopursUnsafePrependOnceListener() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GopursUnsafePrependOnceListener
}

func Get_Node_EventEmitter_listenerCountImpl() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_ListenerCountImpl
}

func Get_Node_EventEmitter_newImpl() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_NewImpl
}

func Get_Node_EventEmitter_setMaxListenersImpl() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_SetMaxListenersImpl
}

func Get_Node_EventEmitter_symbolOrStr() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_SymbolOrStr
}
