package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_PureScript_Backend_Optimizer_Utils_lessThan gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_lessThan sync.Once
func Get_PureScript_Backend_Optimizer_Utils_lessThan() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_lessThan.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_lessThan = Get_Data_Ord_lessThan__3348776441()
	})
	return cache_PureScript_Backend_Optimizer_Utils_lessThan
}

var cache_PureScript_Backend_Optimizer_Utils_sub gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_sub sync.Once
func Get_PureScript_Backend_Optimizer_Utils_sub() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_sub.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_sub = Get_Data_Ring_sub__4157804846()
	})
	return cache_PureScript_Backend_Optimizer_Utils_sub
}

var cache_PureScript_Backend_Optimizer_Utils_unsafeIndex gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_unsafeIndex sync.Once
func Get_PureScript_Backend_Optimizer_Utils_unsafeIndex() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_unsafeIndex.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_unsafeIndex = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Array_unsafeIndex(), gopurs_runtime.Value{}), Get_Data_Array_NonEmpty_toArray())
	})
	return cache_PureScript_Backend_Optimizer_Utils_unsafeIndex
}

var cache_PureScript_Backend_Optimizer_Utils_unsafeIndex__1574720130 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_unsafeIndex__1574720130 sync.Once
func Get_PureScript_Backend_Optimizer_Utils_unsafeIndex__1574720130() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_unsafeIndex__1574720130.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_unsafeIndex__1574720130 = gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_Utils_2453108749_138441832(Call_PureScript_Backend_Optimizer_Utils_unsafeIndex__1574720130(func() []*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[string], int64] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_1_0_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[string], int64], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_Utils_138441832_2453108749(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}(), __eta_norm_0_1_box.IntVal)))}
})
	})
	return cache_PureScript_Backend_Optimizer_Utils_unsafeIndex__1574720130
}

var cache_PureScript_Backend_Optimizer_Utils_eq gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_eq sync.Once
func Get_PureScript_Backend_Optimizer_Utils_eq() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_eq.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_eq = Get_Data_Eq_eq__3020190905()
	})
	return cache_PureScript_Backend_Optimizer_Utils_eq
}

var cache_PureScript_Backend_Optimizer_Utils_add gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_add sync.Once
func Get_PureScript_Backend_Optimizer_Utils_add() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_add.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_add = Get_Data_Semiring_add__4086903470()
	})
	return cache_PureScript_Backend_Optimizer_Utils_add
}

var cache_PureScript_Backend_Optimizer_Utils_unsafeIndex1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_unsafeIndex1 sync.Once
func Get_PureScript_Backend_Optimizer_Utils_unsafeIndex1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_unsafeIndex1.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_unsafeIndex1 = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Array_unsafeIndex(), gopurs_runtime.Value{}), Get_Data_Array_NonEmpty_toArray())
	})
	return cache_PureScript_Backend_Optimizer_Utils_unsafeIndex1
}

var cache_PureScript_Backend_Optimizer_Utils_unsafeIndex1__447750082 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_unsafeIndex1__447750082 sync.Once
func Get_PureScript_Backend_Optimizer_Utils_unsafeIndex1__447750082() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_unsafeIndex1__447750082.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_unsafeIndex1__447750082 = gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_Utils_unsafeIndex1__447750082(gopurs_runtime.ArrayValues(__eta_norm_1_0_box), __eta_norm_0_1_box.IntVal)
})
	})
	return cache_PureScript_Backend_Optimizer_Utils_unsafeIndex1__447750082
}

var cache_PureScript_Backend_Optimizer_Utils_unsafeIndex1__1982717282 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_unsafeIndex1__1982717282 sync.Once
func Get_PureScript_Backend_Optimizer_Utils_unsafeIndex1__1982717282() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_unsafeIndex1__1982717282.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_unsafeIndex1__1982717282 = gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_PureScript_Backend_Optimizer_Utils_unsafeIndex1__1982717282(func() []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_1_0_box)
					unboxed := make([]struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}{}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.pattern = func() struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "pattern")
					_ = orig
					clone := struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}{}
					clone.patternCase = gopurs_runtime.RecordGet(orig, "patternCase")
					clone.subterms = func() []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "subterms"))
					unboxed := make([]struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}{}
					clone.accessor = gopurs_runtime.RecordGet(orig, "accessor")
					clone.pattern = gopurs_runtime.RecordGet(orig, "pattern")
					return clone
				}() }
					return unboxed
				}()
					clone.vars = gopurs_runtime.RecordGet(orig, "vars")
					return clone
				}()
					return clone
				}() }
					return unboxed
				}(), __eta_norm_0_1_box.IntVal)
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_0, gopurs_runtime.Int(orig.column), func() gopurs_runtime.Value {
				orig := orig.pattern
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_1, orig.patternCase, func() gopurs_runtime.Value {
					arr := orig.subterms
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_2, orig.accessor, orig.pattern)
				}() }
					return gopurs_runtime.Array(boxed)
				}(), orig.vars)
				}())
				}()
})
	})
	return cache_PureScript_Backend_Optimizer_Utils_unsafeIndex1__1982717282
}

var cache_PureScript_Backend_Optimizer_Utils_foldr1Array gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_foldr1Array sync.Once
func Get_PureScript_Backend_Optimizer_Utils_foldr1Array() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_foldr1Array.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_foldr1Array = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, arr_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_Utils_foldr1Array(f_0_box, g_1_box, gopurs_runtime.ArrayValues(arr_2_box))
})
	})
	return cache_PureScript_Backend_Optimizer_Utils_foldr1Array
}

var cache_PureScript_Backend_Optimizer_Utils_foldr1Array__2886373006 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_foldr1Array__2886373006 sync.Once
func Get_PureScript_Backend_Optimizer_Utils_foldr1Array__2886373006() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_foldr1Array__2886373006.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_foldr1Array__2886373006 = gopurs_runtime.Func4(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, arr_2_box gopurs_runtime.Value, __eta_norm_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_Utils_foldr1Array__2886373006(f_0_box, g_1_box, func() []*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[string], int64] {
					arr := gopurs_runtime.ArrayValues(arr_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[string], int64], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_Utils_138441832_2453108749(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}(), __eta_norm_0_3_box)
})
	})
	return cache_PureScript_Backend_Optimizer_Utils_foldr1Array__2886373006
}

var cache_PureScript_Backend_Optimizer_Utils_foldl1Array gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_foldl1Array sync.Once
func Get_PureScript_Backend_Optimizer_Utils_foldl1Array() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_foldl1Array.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_foldl1Array = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, arr_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_Utils_foldl1Array(f_0_box, g_1_box, gopurs_runtime.ArrayValues(arr_2_box))
})
	})
	return cache_PureScript_Backend_Optimizer_Utils_foldl1Array
}

var cache_PureScript_Backend_Optimizer_Utils_foldl1Array__2268280537 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_foldl1Array__2268280537 sync.Once
func Get_PureScript_Backend_Optimizer_Utils_foldl1Array__2268280537() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_foldl1Array__2268280537.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_foldl1Array__2268280537 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, arr_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_Utils_foldl1Array__2268280537(f_0_box, g_1_box, gopurs_runtime.ArrayValues(arr_2_box))
})
	})
	return cache_PureScript_Backend_Optimizer_Utils_foldl1Array__2268280537
}

var cache_PureScript_Backend_Optimizer_Utils_foldl1Array__4121944787 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_Utils_foldl1Array__4121944787 sync.Once
func Get_PureScript_Backend_Optimizer_Utils_foldl1Array__4121944787() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_Utils_foldl1Array__4121944787.Do(func() {
		cache_PureScript_Backend_Optimizer_Utils_foldl1Array__4121944787 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, arr_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_PureScript_Backend_Optimizer_Utils_foldl1Array__4121944787(f_0_box, g_1_box, func() []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
					arr := gopurs_runtime.ArrayValues(arr_2_box)
					unboxed := make([]struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}{}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.pattern = func() struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "pattern")
					_ = orig
					clone := struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}{}
					clone.patternCase = gopurs_runtime.RecordGet(orig, "patternCase")
					clone.subterms = func() []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "subterms"))
					unboxed := make([]struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}{}
					clone.accessor = gopurs_runtime.RecordGet(orig, "accessor")
					clone.pattern = gopurs_runtime.RecordGet(orig, "pattern")
					return clone
				}() }
					return unboxed
				}()
					clone.vars = gopurs_runtime.RecordGet(orig, "vars")
					return clone
				}()
					return clone
				}() }
					return unboxed
				}())
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_3, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_Utils_2981552654_3094389156(orig.match))}, func() gopurs_runtime.Value {
					arr := orig.nonMatchesBefore
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_0, gopurs_runtime.Int(orig.column), func() gopurs_runtime.Value {
				orig := orig.pattern
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_1, orig.patternCase, func() gopurs_runtime.Value {
					arr := orig.subterms
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_2, orig.accessor, orig.pattern)
				}() }
					return gopurs_runtime.Array(boxed)
				}(), orig.vars)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}())
				}()
})
	})
	return cache_PureScript_Backend_Optimizer_Utils_foldl1Array__4121944787
}

func Call_PureScript_Backend_Optimizer_Utils_unsafeIndex__1574720130(__eta_norm_1_0_loop []*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[string], int64], __eta_norm_0_1_loop int64) *Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[string], int64] {
unsafeIndex__1574720130:
for {
if false { continue unsafeIndex__1574720130 }
var __eta_norm_1_0 []*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[string], int64] = __eta_norm_1_0_loop
_ = __eta_norm_1_0
var __eta_norm_0_1 int64 = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return Rebox_PureScript_Backend_Optimizer_Utils_138441832_2453108749(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply4(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Array_unsafeIndex(), gopurs_runtime.Value{}), Get_Data_Array_NonEmpty_toArray(), func() gopurs_runtime.Value {
					arr := __eta_norm_1_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_Utils_2453108749_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Int(__eta_norm_0_1))))
}
}

func Call_PureScript_Backend_Optimizer_Utils_unsafeIndex1__447750082(__eta_norm_1_0_loop []gopurs_runtime.Value, __eta_norm_0_1_loop int64) gopurs_runtime.Value {
unsafeIndex1__447750082:
for {
if false { continue unsafeIndex1__447750082 }
var __eta_norm_1_0 []gopurs_runtime.Value = __eta_norm_1_0_loop
_ = __eta_norm_1_0
var __eta_norm_0_1 int64 = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply4(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Array_unsafeIndex(), gopurs_runtime.Value{}), Get_Data_Array_NonEmpty_toArray(), gopurs_runtime.Array(__eta_norm_1_0), gopurs_runtime.Int(__eta_norm_0_1))
}
}

func Call_PureScript_Backend_Optimizer_Utils_unsafeIndex1__1982717282(__eta_norm_1_0_loop []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}, __eta_norm_0_1_loop int64) struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
unsafeIndex1__1982717282:
for {
if false { continue unsafeIndex1__1982717282 }
var __eta_norm_1_0 []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} = __eta_norm_1_0_loop
_ = __eta_norm_1_0
var __eta_norm_0_1 int64 = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return func() struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
					orig := gopurs_runtime.Apply4(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Array_unsafeIndex(), gopurs_runtime.Value{}), Get_Data_Array_NonEmpty_toArray(), func() gopurs_runtime.Value {
					arr := __eta_norm_1_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_0, gopurs_runtime.Int(orig.column), func() gopurs_runtime.Value {
				orig := orig.pattern
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_1, orig.patternCase, func() gopurs_runtime.Value {
					arr := orig.subterms
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_2, orig.accessor, orig.pattern)
				}() }
					return gopurs_runtime.Array(boxed)
				}(), orig.vars)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Int(__eta_norm_0_1))
					_ = orig
					clone := struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}{}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.pattern = func() struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "pattern")
					_ = orig
					clone := struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}{}
					clone.patternCase = gopurs_runtime.RecordGet(orig, "patternCase")
					clone.subterms = func() []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "subterms"))
					unboxed := make([]struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}{}
					clone.accessor = gopurs_runtime.RecordGet(orig, "accessor")
					clone.pattern = gopurs_runtime.RecordGet(orig, "pattern")
					return clone
				}() }
					return unboxed
				}()
					clone.vars = gopurs_runtime.RecordGet(orig, "vars")
					return clone
				}()
					return clone
				}()
}
}

func Call_PureScript_Backend_Optimizer_Utils_foldr1Array(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, arr_2 []gopurs_runtime.Value) gopurs_runtime.Value {
var Call_local_PureScript_Backend_Optimizer_Utils_go__go_3_0_0 func(int64, gopurs_runtime.Value) gopurs_runtime.Value = func(ix_4_loop int64, acc_5_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_3_0_0:
for {
if false { continue go__go_3_0_0 }
var ix_4 int64 = ix_4_loop
_ = ix_4
var acc_5 gopurs_runtime.Value = acc_5_loop
_ = acc_5
var __t1 gopurs_runtime.Value
{
if (ix_4) < (int64(0)) {
__t1 = acc_5
goto end_branch_1
} else {

}
}
{
ix_4_loop = gopurs_runtime.IntSub(ix_4, int64(1))
acc_5_loop = gopurs_runtime.Apply2(f_0, gopurs_runtime.Apply4(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Array_unsafeIndex(), gopurs_runtime.Value{}), Get_Data_Array_NonEmpty_toArray(), gopurs_runtime.Array(arr_2), gopurs_runtime.Int(ix_4)), acc_5)
continue go__go_3_0_0
__t1 = func() gopurs_runtime.Value { panic("unreachable") }()
}
end_branch_1:
return __t1
}
}
_ = Call_local_PureScript_Backend_Optimizer_Utils_go__go_3_0_0
return Call_local_PureScript_Backend_Optimizer_Utils_go__go_3_0_0(gopurs_runtime.IntSub(gopurs_runtime.Apply(Get_Data_Array_NonEmpty_length(), gopurs_runtime.Array(arr_2)).IntVal, int64(2)), gopurs_runtime.Apply(g_1, gopurs_runtime.Apply(Get_Data_Array_NonEmpty_last(), gopurs_runtime.Array(arr_2))))
}

func Call_PureScript_Backend_Optimizer_Utils_foldr1Array__2886373006(f_0_loop gopurs_runtime.Value, g_1_loop gopurs_runtime.Value, arr_2_loop []*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[string], int64], __eta_norm_0_3_loop gopurs_runtime.Value) gopurs_runtime.Value {
foldr1Array__2886373006:
for {
if false { continue foldr1Array__2886373006 }
var f_0 gopurs_runtime.Value = f_0_loop
_ = f_0
var g_1 gopurs_runtime.Value = g_1_loop
_ = g_1
var arr_2 []*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[string], int64] = arr_2_loop
_ = arr_2
var __eta_norm_0_3 gopurs_runtime.Value = __eta_norm_0_3_loop
_ = __eta_norm_0_3
var Call_local_PureScript_Backend_Optimizer_Utils_go__70299031_4_0_1 func(int64, gopurs_runtime.Value) gopurs_runtime.Value = func(ix_5_loop int64, acc_6_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__70299031_4_0_1:
for {
if false { continue go__70299031_4_0_1 }
var ix_5 int64 = ix_5_loop
_ = ix_5
var acc_6 gopurs_runtime.Value = acc_6_loop
_ = acc_6
var __t2 gopurs_runtime.Value
{
if (ix_5) < (int64(0)) {
__t2 = acc_6
goto end_branch_2
} else {

}
}
{
ix_5_loop = gopurs_runtime.IntSub(ix_5, int64(1))
acc_6_loop = gopurs_runtime.Apply2(f_0, gopurs_runtime.Apply4(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Array_unsafeIndex(), gopurs_runtime.Value{}), Get_Data_Array_NonEmpty_toArray(), func() gopurs_runtime.Value {
					arr := arr_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_Utils_2453108749_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Int(ix_5)), acc_6)
continue go__70299031_4_0_1
__t2 = func() gopurs_runtime.Value { panic("unreachable") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_PureScript_Backend_Optimizer_Utils_go__70299031_4_0_1
return gopurs_runtime.Apply(Call_local_PureScript_Backend_Optimizer_Utils_go__70299031_4_0_1(gopurs_runtime.IntSub(gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Array_length(), Get_Data_Array_NonEmpty_toArray(), func() gopurs_runtime.Value {
					arr := arr_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_Utils_2453108749_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}()).IntVal, int64(2)), gopurs_runtime.Apply(g_1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_Utils_2453108749_138441832(Call_Data_Array_NonEmpty_adaptMaybe__2000690724(Get_Data_Array_last(), arr_2)))})), __eta_norm_0_3)
}
}

func Call_PureScript_Backend_Optimizer_Utils_foldl1Array(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, arr_2 []gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): len_3_0 shape=App(Var) bindingType=Int
len_3_0 := gopurs_runtime.Apply(Get_Data_Array_NonEmpty_length(), gopurs_runtime.Array(arr_2)).IntVal
_ = len_3_0
var Call_local_PureScript_Backend_Optimizer_Utils_go__go_4_1_3 func(int64, gopurs_runtime.Value) gopurs_runtime.Value = func(ix_5_loop int64, acc_6_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_4_1_3:
for {
if false { continue go__go_4_1_3 }
var ix_5 int64 = ix_5_loop
_ = ix_5
var acc_6 gopurs_runtime.Value = acc_6_loop
_ = acc_6
var __t2 gopurs_runtime.Value
{
if (ix_5) == (len_3_0) {
__t2 = acc_6
goto end_branch_2
} else {

}
}
{
ix_5_loop = gopurs_runtime.IntAdd(ix_5, int64(1))
acc_6_loop = gopurs_runtime.Apply2(f_0, acc_6, gopurs_runtime.Apply4(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Array_unsafeIndex(), gopurs_runtime.Value{}), Get_Data_Array_NonEmpty_toArray(), gopurs_runtime.Array(arr_2), gopurs_runtime.Int(ix_5)))
continue go__go_4_1_3
__t2 = func() gopurs_runtime.Value { panic("unreachable") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_PureScript_Backend_Optimizer_Utils_go__go_4_1_3
return Call_local_PureScript_Backend_Optimizer_Utils_go__go_4_1_3(int64(1), gopurs_runtime.Apply(g_1, gopurs_runtime.Apply(Get_Data_Array_NonEmpty_head(), gopurs_runtime.Array(arr_2))))
}

func Call_PureScript_Backend_Optimizer_Utils_foldl1Array__2268280537(f_0_loop gopurs_runtime.Value, g_1_loop gopurs_runtime.Value, arr_2_loop []gopurs_runtime.Value) gopurs_runtime.Value {
foldl1Array__2268280537:
for {
if false { continue foldl1Array__2268280537 }
var f_0 gopurs_runtime.Value = f_0_loop
_ = f_0
var g_1 gopurs_runtime.Value = g_1_loop
_ = g_1
var arr_2 []gopurs_runtime.Value = arr_2_loop
_ = arr_2
// TAST (Let): len_3_0 shape=App(Var) bindingType=Int
len_3_0 := gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Array_length(), Get_Data_Array_NonEmpty_toArray(), gopurs_runtime.Array(arr_2)).IntVal
_ = len_3_0
var Call_local_PureScript_Backend_Optimizer_Utils_go__2277229239_4_1_4 func(int64, gopurs_runtime.Value) gopurs_runtime.Value = func(ix_5_loop int64, acc_6_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__2277229239_4_1_4:
for {
if false { continue go__2277229239_4_1_4 }
var ix_5 int64 = ix_5_loop
_ = ix_5
var acc_6 gopurs_runtime.Value = acc_6_loop
_ = acc_6
var __t3 gopurs_runtime.Value
{
if (ix_5) == (len_3_0) {
__t3 = acc_6
goto end_branch_3
} else {

}
}
{
ix_5_loop = gopurs_runtime.IntAdd(ix_5, int64(1))
acc_6_loop = gopurs_runtime.Apply2(f_0, acc_6, gopurs_runtime.Apply4(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Array_unsafeIndex(), gopurs_runtime.Value{}), Get_Data_Array_NonEmpty_toArray(), gopurs_runtime.Array(arr_2), gopurs_runtime.Int(ix_5)))
continue go__2277229239_4_1_4
__t3 = func() gopurs_runtime.Value { panic("unreachable") }()
}
end_branch_3:
return __t3
}
}
_ = Call_local_PureScript_Backend_Optimizer_Utils_go__2277229239_4_1_4
return Call_local_PureScript_Backend_Optimizer_Utils_go__2277229239_4_1_4(int64(1), gopurs_runtime.Apply(g_1, Call_Data_Array_NonEmpty_adaptMaybe__2963500902(Get_Data_Array_head(), arr_2)))
}
}

func Call_PureScript_Backend_Optimizer_Utils_foldl1Array__4121944787(f_0_loop gopurs_runtime.Value, g_1_loop gopurs_runtime.Value, arr_2_loop []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}) struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
} {
foldl1Array__4121944787:
for {
if false { continue foldl1Array__4121944787 }
var f_0 gopurs_runtime.Value = f_0_loop
_ = f_0
var g_1 gopurs_runtime.Value = g_1_loop
_ = g_1
var arr_2 []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} = arr_2_loop
_ = arr_2
// TAST (Let): len_3_0 shape=App(Var) bindingType=Int
len_3_0 := gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Array_length(), Get_Data_Array_NonEmpty_toArray(), func() gopurs_runtime.Value {
					arr := arr_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_0, gopurs_runtime.Int(orig.column), func() gopurs_runtime.Value {
				orig := orig.pattern
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_1, orig.patternCase, func() gopurs_runtime.Value {
					arr := orig.subterms
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_2, orig.accessor, orig.pattern)
				}() }
					return gopurs_runtime.Array(boxed)
				}(), orig.vars)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}()).IntVal
_ = len_3_0
var Call_local_PureScript_Backend_Optimizer_Utils_go__386517239_4_1_6 func(int64, struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
}) struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
} = func(ix_5_loop int64, acc_6_loop struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
}) struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
} {
go__386517239_4_1_6:
for {
if false { continue go__386517239_4_1_6 }
var ix_5 int64 = ix_5_loop
_ = ix_5
var acc_6 struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
} = acc_6_loop
_ = acc_6
var __t6 struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
}
{
if (ix_5) == (len_3_0) {
__t6 = acc_6
goto end_branch_6
} else {

}
}
{
__callback_fn_3 := f_0
_ = __callback_fn_3
__callback_arg_4 := acc_6
_ = __callback_arg_4
__callback_arg_5 := gopurs_runtime.Apply4(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Array_unsafeIndex(), gopurs_runtime.Value{}), Get_Data_Array_NonEmpty_toArray(), func() gopurs_runtime.Value {
					arr := arr_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_0, gopurs_runtime.Int(orig.column), func() gopurs_runtime.Value {
				orig := orig.pattern
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_1, orig.patternCase, func() gopurs_runtime.Value {
					arr := orig.subterms
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_2, orig.accessor, orig.pattern)
				}() }
					return gopurs_runtime.Array(boxed)
				}(), orig.vars)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Int(ix_5))
_ = __callback_arg_5
ix_5_loop = gopurs_runtime.IntAdd(ix_5, int64(1))
acc_6_loop = func() struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
} {
					orig := func(__native_callback func(struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
}, gopurs_runtime.Value) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_4, __callback_arg_5)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_3, func() gopurs_runtime.Value {
				orig := __callback_arg_4
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_3, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_Utils_2981552654_3094389156(orig.match))}, func() gopurs_runtime.Value {
					arr := orig.nonMatchesBefore
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_0, gopurs_runtime.Int(orig.column), func() gopurs_runtime.Value {
				orig := orig.pattern
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_1, orig.patternCase, func() gopurs_runtime.Value {
					arr := orig.subterms
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_2, orig.accessor, orig.pattern)
				}() }
					return gopurs_runtime.Array(boxed)
				}(), orig.vars)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}())
				}(), __callback_arg_5)
}(gopurs_runtime.FunctionData[func(struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
}, gopurs_runtime.Value) gopurs_runtime.Value](__callback_fn_3))
					_ = orig
					clone := struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
}{}
					clone.match = Rebox_PureScript_Backend_Optimizer_Utils_3094389156_2981552654(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "match")))
					clone.nonMatchesBefore = func() []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "nonMatchesBefore"))
					unboxed := make([]struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}{}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.pattern = func() struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "pattern")
					_ = orig
					clone := struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}{}
					clone.patternCase = gopurs_runtime.RecordGet(orig, "patternCase")
					clone.subterms = func() []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "subterms"))
					unboxed := make([]struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}{}
					clone.accessor = gopurs_runtime.RecordGet(orig, "accessor")
					clone.pattern = gopurs_runtime.RecordGet(orig, "pattern")
					return clone
				}() }
					return unboxed
				}()
					clone.vars = gopurs_runtime.RecordGet(orig, "vars")
					return clone
				}()
					return clone
				}() }
					return unboxed
				}()
					return clone
				}()
continue go__386517239_4_1_6
__t6 = func() struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
} { panic("unreachable") }()
}
end_branch_6:
return __t6
}
}
_ = Call_local_PureScript_Backend_Optimizer_Utils_go__386517239_4_1_6
__callback_fn_7 := g_1
_ = __callback_fn_7
__callback_arg_8 := Call_Data_Array_NonEmpty_adaptMaybe__1100005702(Get_Data_Array_head(), arr_2)
_ = __callback_arg_8
return Call_local_PureScript_Backend_Optimizer_Utils_go__386517239_4_1_6(int64(1), func() struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
} {
					orig := func(__native_callback func(struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_8)
} else {

}
return gopurs_runtime.Apply(__callback_fn_7, func() gopurs_runtime.Value {
				orig := __callback_arg_8
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_0, gopurs_runtime.Int(orig.column), func() gopurs_runtime.Value {
				orig := orig.pattern
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_1, orig.patternCase, func() gopurs_runtime.Value {
					arr := orig.subterms
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_2, orig.accessor, orig.pattern)
				}() }
					return gopurs_runtime.Array(boxed)
				}(), orig.vars)
				}())
				}())
}(gopurs_runtime.FunctionData[func(struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}) gopurs_runtime.Value](__callback_fn_7))
					_ = orig
					clone := struct{
	match *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]
	nonMatchesBefore []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d006100740063006800650073004200650066006f00720065*/
}{}
					clone.match = Rebox_PureScript_Backend_Optimizer_Utils_3094389156_2981552654(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "match")))
					clone.nonMatchesBefore = func() []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "nonMatchesBefore"))
					unboxed := make([]struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}{}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.pattern = func() struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "pattern")
					_ = orig
					clone := struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}{}
					clone.patternCase = gopurs_runtime.RecordGet(orig, "patternCase")
					clone.subterms = func() []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "subterms"))
					unboxed := make([]struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}{}
					clone.accessor = gopurs_runtime.RecordGet(orig, "accessor")
					clone.pattern = gopurs_runtime.RecordGet(orig, "pattern")
					return clone
				}() }
					return unboxed
				}()
					clone.vars = gopurs_runtime.RecordGet(orig, "vars")
					return clone
				}()
					return clone
				}() }
					return unboxed
				}()
					return clone
				}())
}
}

func Rebox_PureScript_Backend_Optimizer_Utils_138441832_2453108749(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[string], int64] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[string], int64]{}
		out.V0 = Rebox_PureScript_Backend_Optimizer_Utils_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](in.V0))
		out.V1 = in.V1.IntVal
	return out
}

func Rebox_PureScript_Backend_Optimizer_Utils_2453108749_138441832(in *Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[string], int64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_Utils_742090555_3094389156(in.V0))}
		out.V1 = gopurs_runtime.Int(in.V1)
	return out
}

func Rebox_PureScript_Backend_Optimizer_Utils_2981552654_3094389156(in *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_4, func() gopurs_runtime.Value {
				orig := orig.match
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_0, gopurs_runtime.Int(orig.column), func() gopurs_runtime.Value {
				orig := orig.pattern
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_1, orig.patternCase, func() gopurs_runtime.Value {
					arr := orig.subterms
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_2, orig.accessor, orig.pattern)
				}() }
					return gopurs_runtime.Array(boxed)
				}(), orig.vars)
				}())
				}(), func() gopurs_runtime.Value {
					arr := orig.nonMatchesAfter
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_0, gopurs_runtime.Int(orig.column), func() gopurs_runtime.Value {
				orig := orig.pattern
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_1, orig.patternCase, func() gopurs_runtime.Value {
					arr := orig.subterms
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_2, orig.accessor, orig.pattern)
				}() }
					return gopurs_runtime.Array(boxed)
				}(), orig.vars)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}())
				}()
	return out
}

func Rebox_PureScript_Backend_Optimizer_Utils_3094389156_2981552654(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}]{}
		out.V0 = func() struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	match struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
	nonMatchesAfter []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}
/*gopurs:record-v1:2:006d0061007400630068,006e006f006e004d00610074006300680065007300410066007400650072*/
}{}
					clone.match = func() struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
					orig := gopurs_runtime.RecordGet(orig, "match")
					_ = orig
					clone := struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}{}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.pattern = func() struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "pattern")
					_ = orig
					clone := struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}{}
					clone.patternCase = gopurs_runtime.RecordGet(orig, "patternCase")
					clone.subterms = func() []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "subterms"))
					unboxed := make([]struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}{}
					clone.accessor = gopurs_runtime.RecordGet(orig, "accessor")
					clone.pattern = gopurs_runtime.RecordGet(orig, "pattern")
					return clone
				}() }
					return unboxed
				}()
					clone.vars = gopurs_runtime.RecordGet(orig, "vars")
					return clone
				}()
					return clone
				}()
					clone.nonMatchesAfter = func() []struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "nonMatchesAfter"))
					unboxed := make([]struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	column int64
	pattern struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}
/*gopurs:record-v1:2:0063006f006c0075006d006e,007000610074007400650072006e*/
}{}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.pattern = func() struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "pattern")
					_ = orig
					clone := struct{
	patternCase gopurs_runtime.Value
	subterms []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}
	vars gopurs_runtime.Value
/*gopurs:record-v1:3:007000610074007400650072006e0043006100730065,007300750062007400650072006d0073,0076006100720073*/
}{}
					clone.patternCase = gopurs_runtime.RecordGet(orig, "patternCase")
					clone.subterms = func() []struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "subterms"))
					unboxed := make([]struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	accessor gopurs_runtime.Value
	pattern gopurs_runtime.Value
/*gopurs:record-v1:2:006100630063006500730073006f0072,007000610074007400650072006e*/
}{}
					clone.accessor = gopurs_runtime.RecordGet(orig, "accessor")
					clone.pattern = gopurs_runtime.RecordGet(orig, "pattern")
					return clone
				}() }
					return unboxed
				}()
					clone.vars = gopurs_runtime.RecordGet(orig, "vars")
					return clone
				}()
					return clone
				}() }
					return unboxed
				}()
					return clone
				}()
	return out
}

func Rebox_PureScript_Backend_Optimizer_Utils_3094389156_742090555(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[string] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[string]{}
		out.V0 = in.V0.StrVal()
	return out
}

func Rebox_PureScript_Backend_Optimizer_Utils_742090555_3094389156(in *Constructor_Data_Maybe_Just[string]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
	return out
}



var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_0 = gopurs_runtime.InternRecordKeys2("column", "pattern")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_1 = gopurs_runtime.InternRecordKeys3("patternCase", "subterms", "vars")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_2 = gopurs_runtime.InternRecordKeys2("accessor", "pattern")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_3 = gopurs_runtime.InternRecordKeys2("match", "nonMatchesBefore")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f5574696c73_4 = gopurs_runtime.InternRecordKeys2("match", "nonMatchesAfter")
