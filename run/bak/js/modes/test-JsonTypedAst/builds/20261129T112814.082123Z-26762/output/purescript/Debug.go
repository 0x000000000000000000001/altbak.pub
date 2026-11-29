package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Debug_discard gopurs_runtime.Value
var once_Debug_discard sync.Once
func Get_Debug_discard() gopurs_runtime.Value {
	once_Debug_discard.Do(func() {
		cache_Debug_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Discard[gopurs_runtime.Value]](Get_Control_Bind_discardUnit()).V0
	})
	return cache_Debug_discard
}

var cache_Debug_DebugWarning_dollar_Dict gopurs_runtime.Value
var once_Debug_DebugWarning_dollar_Dict sync.Once
func Get_Debug_DebugWarning_dollar_Dict() gopurs_runtime.Value {
	once_Debug_DebugWarning_dollar_Dict.Do(func() {
		cache_Debug_DebugWarning_dollar_Dict = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Debug_DebugWarning_dollar_Dict(func() struct{

/*gopurs:record-v1:0:*/
} {
					orig := x_0_box
					_ = orig
					clone := struct{

/*gopurs:record-v1:0:*/
}{}

					return clone
				}())
})
	})
	return cache_Debug_DebugWarning_dollar_Dict
}

var cache_Debug_DebugWarning_dollar_Dict1 gopurs_runtime.Value
var once_Debug_DebugWarning_dollar_Dict1 sync.Once
func Get_Debug_DebugWarning_dollar_Dict1() gopurs_runtime.Value {
	once_Debug_DebugWarning_dollar_Dict1.Do(func() {
		cache_Debug_DebugWarning_dollar_Dict1 = func() gopurs_runtime.Value {
				orig := struct{

/*gopurs:record-v1:0:*/
}{}
				_ = orig
				return gopurs_runtime.RecordDict0()
				}()
	})
	return cache_Debug_DebugWarning_dollar_Dict1
}

var cache_Debug_warn gopurs_runtime.Value
var once_Debug_warn sync.Once
func Get_Debug_warn() gopurs_runtime.Value {
	once_Debug_warn.Do(func() {
		cache_Debug_warn = gopurs_runtime.Func(func(_dollar___unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Debug_warn(_dollar___unused_0_box)
})
	})
	return cache_Debug_warn
}

var cache_Debug_traceTime gopurs_runtime.Value
var once_Debug_traceTime sync.Once
func Get_Debug_traceTime() gopurs_runtime.Value {
	once_Debug_traceTime.Do(func() {
		cache_Debug_traceTime = gopurs_runtime.Func3(func(_dollar___unused_0_box gopurs_runtime.Value, __local_var_1_box gopurs_runtime.Value, __local_var_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Debug_traceTime(_dollar___unused_0_box, __local_var_1_box.StrVal(), __local_var_2_box)
})
	})
	return cache_Debug_traceTime
}

var cache_Debug_trace gopurs_runtime.Value
var once_Debug_trace sync.Once
func Get_Debug_trace() gopurs_runtime.Value {
	once_Debug_trace.Do(func() {
		cache_Debug_trace = gopurs_runtime.Func3(func(_dollar___unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, k_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Debug_trace(_dollar___unused_0_box, a_1_box, k_2_box)
})
	})
	return cache_Debug_trace
}

var cache_Debug_trace1 gopurs_runtime.Value
var once_Debug_trace1 sync.Once
func Get_Debug_trace1() gopurs_runtime.Value {
	once_Debug_trace1.Do(func() {
		cache_Debug_trace1 = gopurs_runtime.Apply(Get_Debug_trace(), gopurs_runtime.Value{})
	})
	return cache_Debug_trace1
}

var cache_Debug_traceM gopurs_runtime.Value
var once_Debug_traceM sync.Once
func Get_Debug_traceM() gopurs_runtime.Value {
	once_Debug_traceM.Do(func() {
		cache_Debug_traceM = gopurs_runtime.Func2(func(_dollar___unused_0_box gopurs_runtime.Value, dictMonad_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Debug_traceM(_dollar___unused_0_box, gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_1_box))
})
	})
	return cache_Debug_traceM
}

var cache_Debug_spy gopurs_runtime.Value
var once_Debug_spy sync.Once
func Get_Debug_spy() gopurs_runtime.Value {
	once_Debug_spy.Do(func() {
		cache_Debug_spy = gopurs_runtime.Func3(func(_dollar___unused_0_box gopurs_runtime.Value, tag_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Debug_spy(_dollar___unused_0_box, tag_1_box.StrVal(), a_2_box)
})
	})
	return cache_Debug_spy
}

var cache_Debug_spy1 gopurs_runtime.Value
var once_Debug_spy1 sync.Once
func Get_Debug_spy1() gopurs_runtime.Value {
	once_Debug_spy1.Do(func() {
		cache_Debug_spy1 = gopurs_runtime.Apply(Get_Debug_spy(), gopurs_runtime.Value{})
	})
	return cache_Debug_spy1
}

var cache_Debug_spyWith gopurs_runtime.Value
var once_Debug_spyWith sync.Once
func Get_Debug_spyWith() gopurs_runtime.Value {
	once_Debug_spyWith.Do(func() {
		cache_Debug_spyWith = gopurs_runtime.Func4(func(_dollar___unused_0_box gopurs_runtime.Value, msg_1_box gopurs_runtime.Value, f_2_box gopurs_runtime.Value, a_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Debug_spyWith(_dollar___unused_0_box, msg_1_box.StrVal(), f_2_box, a_3_box)
})
	})
	return cache_Debug_spyWith
}

var cache_Debug_debugger gopurs_runtime.Value
var once_Debug_debugger sync.Once
func Get_Debug_debugger() gopurs_runtime.Value {
	once_Debug_debugger.Do(func() {
		cache_Debug_debugger = gopurs_runtime.Func2(func(_dollar___unused_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Debug_debugger(_dollar___unused_0_box, f_1_box)
})
	})
	return cache_Debug_debugger
}

type Constructor_Debug_DebugWarning struct {
	Rc uint32
}


//gopurs:init-v1:00670065006e006500720061007400650064002f00440065006200750067:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f00440065006200750067005f00440065006200750067005700610072006e0069006e0067
func init() {
	gopurs_runtime.StructGetters[716221759] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Debug_DebugWarning)(ptr)
		_ = c
		switch key {

		default: panic("Key not found in dictionary Constructor_Debug_DebugWarning: " + key)
		}
	}
}


func Call_Debug_DebugWarning_dollar_Dict(x_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := x_0
				_ = orig
				return gopurs_runtime.RecordDict0()
				}()
}

func Call_Debug_warn(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Debug_DebugWarning_dollar_Dict1()
}

func Call_Debug_traceTime(_dollar___unused_0 gopurs_runtime.Value, __local_var_1 string, __local_var_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Debug__traceTime(), gopurs_runtime.Str(__local_var_1), __local_var_2)
}

func Call_Debug_trace(_dollar___unused_0 gopurs_runtime.Value, a_1 gopurs_runtime.Value, k_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Debug__trace(), a_1, k_2)
}

func Call_Debug_traceM(_dollar___unused_0 gopurs_runtime.Value, dictMonad_1 *Constructor_Control_Monad_Monad[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): discard1_2_0 shape=App(Var) bindingType=(Func [(TypeApp (TypeVar m$scope17) [Unit]), (Func [Unit] (TypeApp (TypeVar m$scope17) [Unit]))] (TypeApp (TypeVar m$scope17) [Unit]))
discard1_2_0 := Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](gopurs_runtime.Apply(dictMonad_1.V1, gopurs_runtime.Value{})))
_ = discard1_2_0
// TAST (Let): __local_var_3_1 shape=App(Other) bindingType=Any
__local_var_3_1 := gopurs_runtime.Apply(dictMonad_1.V0, gopurs_runtime.Value{})
_ = __local_var_3_1
return gopurs_runtime.Func(func(s_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(discard1_2_0, gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_3_1, "pure"), Get_Data_Unit_unit()), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Debug__trace(), s_4, gopurs_runtime.Func(func(v_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_3_1, "pure"), Get_Data_Unit_unit())
}))
}))
})
}

func Call_Debug_spy(_dollar___unused_0 gopurs_runtime.Value, tag_1 string, a_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(Get_Debug__spy(), gopurs_runtime.Str(tag_1), a_2)
}

func Call_Debug_spyWith(_dollar___unused_0 gopurs_runtime.Value, msg_1 string, f_2 gopurs_runtime.Value, a_3 gopurs_runtime.Value) gopurs_runtime.Value {
return a_3
}

func Call_Debug_debugger(_dollar___unused_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp(Get_Debug__debugger(), f_1)
}

func Get_Debug__debugger() gopurs_runtime.Value {
	return _Gopurs_Debug__Debugger
}

func Get_Debug__spy() gopurs_runtime.Value {
	return _Gopurs_Debug__Spy
}

func Get_Debug__trace() gopurs_runtime.Value {
	return _Gopurs_Debug__Trace
}

func Get_Debug__traceTime() gopurs_runtime.Value {
	return _Gopurs_Debug__TraceTime
}
