package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Function_lessThanOrEq gopurs_runtime.Value
var once_Data_Function_lessThanOrEq sync.Once
func Get_Data_Function_lessThanOrEq() gopurs_runtime.Value {
	once_Data_Function_lessThanOrEq.Do(func() {
		cache_Data_Function_lessThanOrEq = Get_Data_Ord_lessThanOrEq__3348776441()
	})
	return cache_Data_Function_lessThanOrEq
}

var cache_Data_Function_sub gopurs_runtime.Value
var once_Data_Function_sub sync.Once
func Get_Data_Function_sub() gopurs_runtime.Value {
	once_Data_Function_sub.Do(func() {
		cache_Data_Function_sub = Get_Data_Ring_sub__4157804846()
	})
	return cache_Data_Function_sub
}

var cache_Data_Function_on gopurs_runtime.Value
var once_Data_Function_on sync.Once
func Get_Data_Function_on() gopurs_runtime.Value {
	once_Data_Function_on.Do(func() {
		cache_Data_Function_on = gopurs_runtime.Func4(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value, y_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_on(f_0_box, g_1_box, x_2_box, y_3_box)
})
	})
	return cache_Data_Function_on
}

var cache_Data_Function_on__8567874 gopurs_runtime.Value
var once_Data_Function_on__8567874 sync.Once
func Get_Data_Function_on__8567874() gopurs_runtime.Value {
	once_Data_Function_on__8567874.Do(func() {
		cache_Data_Function_on__8567874 = gopurs_runtime.Func4(func(f_unused_0_box gopurs_runtime.Value, g_unused_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value, y_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_on__8567874(f_unused_0_box, g_unused_1_box, func() struct{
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
					orig := x_2_box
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
				}(), func() struct{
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
					orig := y_3_box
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
				}()))
})
	})
	return cache_Data_Function_on__8567874
}

var cache_Data_Function_on__1478238961 gopurs_runtime.Value
var once_Data_Function_on__1478238961 sync.Once
func Get_Data_Function_on__1478238961() gopurs_runtime.Value {
	once_Data_Function_on__1478238961.Do(func() {
		cache_Data_Function_on__1478238961 = gopurs_runtime.Func4(func(f_unused_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value, y_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_on__1478238961(f_unused_0_box, g_1_box, func() struct{
	bindings []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]
	recursive bool
/*gopurs:record-v1:2:00620069006e00640069006e00670073,007200650063007500720073006900760065*/
} {
					orig := x_2_box
					_ = orig
					clone := struct{
	bindings []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]
	recursive bool
/*gopurs:record-v1:2:00620069006e00640069006e00670073,007200650063007500720073006900760065*/
}{}
					clone.bindings = func() []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "bindings"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_1444617818(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.recursive = (gopurs_runtime.RecordGet(orig, "recursive").IntVal) != (0)
					return clone
				}(), func() struct{
	bindings []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]
	recursive bool
/*gopurs:record-v1:2:00620069006e00640069006e00670073,007200650063007500720073006900760065*/
} {
					orig := y_3_box
					_ = orig
					clone := struct{
	bindings []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]
	recursive bool
/*gopurs:record-v1:2:00620069006e00640069006e00670073,007200650063007500720073006900760065*/
}{}
					clone.bindings = func() []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "bindings"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_1444617818(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.recursive = (gopurs_runtime.RecordGet(orig, "recursive").IntVal) != (0)
					return clone
				}()))
})
	})
	return cache_Data_Function_on__1478238961
}

var cache_Data_Function_flip gopurs_runtime.Value
var once_Data_Function_flip sync.Once
func Get_Data_Function_flip() gopurs_runtime.Value {
	once_Data_Function_flip.Do(func() {
		cache_Data_Function_flip = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip(f_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip
}

var cache_Data_Function_flip__3074212425 gopurs_runtime.Value
var once_Data_Function_flip__3074212425 sync.Once
func Get_Data_Function_flip__3074212425() gopurs_runtime.Value {
	once_Data_Function_flip__3074212425.Do(func() {
		cache_Data_Function_flip__3074212425 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__3074212425(f_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip__3074212425
}

var cache_Data_Function_flip__1488717417 gopurs_runtime.Value
var once_Data_Function_flip__1488717417 sync.Once
func Get_Data_Function_flip__1488717417() gopurs_runtime.Value {
	once_Data_Function_flip__1488717417.Do(func() {
		cache_Data_Function_flip__1488717417 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__1488717417(f_0_box, gopurs_runtime.ArrayValues(b_1_box), a_2_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_flip__1488717417
}

var cache_Data_Function_flip__1501157206 gopurs_runtime.Value
var once_Data_Function_flip__1501157206 sync.Once
func Get_Data_Function_flip__1501157206() gopurs_runtime.Value {
	once_Data_Function_flip__1501157206.Do(func() {
		cache_Data_Function_flip__1501157206 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1665554298, UnsafePtr: unsafe.Pointer(Call_Data_Function_flip__1501157206(f_unused_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Time_Time](b_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Date_Date](a_2_box)))}
})
	})
	return cache_Data_Function_flip__1501157206
}

var cache_Data_Function_flip__2508043272 gopurs_runtime.Value
var once_Data_Function_flip__2508043272 sync.Once
func Get_Data_Function_flip__2508043272() gopurs_runtime.Value {
	once_Data_Function_flip__2508043272.Do(func() {
		cache_Data_Function_flip__2508043272 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__2508043272(f_unused_0_box, b_1_box, a_2_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Function_flip__2508043272
}

var cache_Data_Function_flip__4080147240 gopurs_runtime.Value
var once_Data_Function_flip__4080147240 sync.Once
func Get_Data_Function_flip__4080147240() gopurs_runtime.Value {
	once_Data_Function_flip__4080147240.Do(func() {
		cache_Data_Function_flip__4080147240 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__4080147240(f_unused_0_box, b_1_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_2_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_flip__4080147240
}

var cache_Data_Function_flip__1360816168 gopurs_runtime.Value
var once_Data_Function_flip__1360816168 sync.Once
func Get_Data_Function_flip__1360816168() gopurs_runtime.Value {
	once_Data_Function_flip__1360816168.Do(func() {
		cache_Data_Function_flip__1360816168 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__1360816168(f_unused_0_box, b_1_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_2_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_flip__1360816168
}

var cache_Data_Function_flip__95728040 gopurs_runtime.Value
var once_Data_Function_flip__95728040 sync.Once
func Get_Data_Function_flip__95728040() gopurs_runtime.Value {
	once_Data_Function_flip__95728040.Do(func() {
		cache_Data_Function_flip__95728040 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__95728040(f_unused_0_box, b_1_box, Rebox_Data_Function_3094389156_2280409795(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_2_box)))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_flip__95728040
}

var cache_Data_Function_flip__973023976 gopurs_runtime.Value
var once_Data_Function_flip__973023976 sync.Once
func Get_Data_Function_flip__973023976() gopurs_runtime.Value {
	once_Data_Function_flip__973023976.Do(func() {
		cache_Data_Function_flip__973023976 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__973023976(f_unused_0_box, b_1_box, Rebox_Data_Function_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_2_box)))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_flip__973023976
}

var cache_Data_Function_flip__2569488616 gopurs_runtime.Value
var once_Data_Function_flip__2569488616 sync.Once
func Get_Data_Function_flip__2569488616() gopurs_runtime.Value {
	once_Data_Function_flip__2569488616.Do(func() {
		cache_Data_Function_flip__2569488616 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__2569488616(f_unused_0_box, b_1_box, Rebox_Data_Function_3094389156_3240988860(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_2_box)))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_flip__2569488616
}

var cache_Data_Function_flip__3531347624 gopurs_runtime.Value
var once_Data_Function_flip__3531347624 sync.Once
func Get_Data_Function_flip__3531347624() gopurs_runtime.Value {
	once_Data_Function_flip__3531347624.Do(func() {
		cache_Data_Function_flip__3531347624 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__3531347624(f_unused_0_box, b_1_box, Rebox_Data_Function_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_2_box)))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_flip__3531347624
}

var cache_Data_Function_flip__1515853032 gopurs_runtime.Value
var once_Data_Function_flip__1515853032 sync.Once
func Get_Data_Function_flip__1515853032() gopurs_runtime.Value {
	once_Data_Function_flip__1515853032.Do(func() {
		cache_Data_Function_flip__1515853032 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__1515853032(f_unused_0_box, b_1_box, Rebox_Data_Function_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_2_box)))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_flip__1515853032
}

var cache_Data_Function_flip__597192061 gopurs_runtime.Value
var once_Data_Function_flip__597192061 sync.Once
func Get_Data_Function_flip__597192061() gopurs_runtime.Value {
	once_Data_Function_flip__597192061.Do(func() {
		cache_Data_Function_flip__597192061 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__597192061(f_unused_0_box, b_1_box.StrVal(), Rebox_Data_Function_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_2_box)))
})
	})
	return cache_Data_Function_flip__597192061
}

var cache_Data_Function_flip__4110773179 gopurs_runtime.Value
var once_Data_Function_flip__4110773179 sync.Once
func Get_Data_Function_flip__4110773179() gopurs_runtime.Value {
	once_Data_Function_flip__4110773179.Do(func() {
		cache_Data_Function_flip__4110773179 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__4110773179(f_0_box, b_1_box, Rebox_Data_Function_138441832_354384673(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_2_box)))
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), V1: _v.V1})}
			}()
})
	})
	return cache_Data_Function_flip__4110773179
}

var cache_Data_Function_flip__1753236854 gopurs_runtime.Value
var once_Data_Function_flip__1753236854 sync.Once
func Get_Data_Function_flip__1753236854() gopurs_runtime.Value {
	once_Data_Function_flip__1753236854.Do(func() {
		cache_Data_Function_flip__1753236854 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__1753236854(f_unused_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip__1753236854
}

var cache_Data_Function_flip__3955654806 gopurs_runtime.Value
var once_Data_Function_flip__3955654806 sync.Once
func Get_Data_Function_flip__3955654806() gopurs_runtime.Value {
	once_Data_Function_flip__3955654806.Do(func() {
		cache_Data_Function_flip__3955654806 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__3955654806(f_unused_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip__3955654806
}

var cache_Data_Function_flip__507881383 gopurs_runtime.Value
var once_Data_Function_flip__507881383 sync.Once
func Get_Data_Function_flip__507881383() gopurs_runtime.Value {
	once_Data_Function_flip__507881383.Do(func() {
		cache_Data_Function_flip__507881383 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__507881383(f_unused_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip__507881383
}

var cache_Data_Function_flip__1613761972 gopurs_runtime.Value
var once_Data_Function_flip__1613761972 sync.Once
func Get_Data_Function_flip__1613761972() gopurs_runtime.Value {
	once_Data_Function_flip__1613761972.Do(func() {
		cache_Data_Function_flip__1613761972 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__1613761972(f_unused_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip__1613761972
}

var cache_Data_Function_flip__2589296950 gopurs_runtime.Value
var once_Data_Function_flip__2589296950 sync.Once
func Get_Data_Function_flip__2589296950() gopurs_runtime.Value {
	once_Data_Function_flip__2589296950.Do(func() {
		cache_Data_Function_flip__2589296950 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__2589296950(f_unused_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip__2589296950
}

var cache_Data_Function_flip__1379728007 gopurs_runtime.Value
var once_Data_Function_flip__1379728007 sync.Once
func Get_Data_Function_flip__1379728007() gopurs_runtime.Value {
	once_Data_Function_flip__1379728007.Do(func() {
		cache_Data_Function_flip__1379728007 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__1379728007(f_unused_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip__1379728007
}

var cache_Data_Function_flip__1682144932 gopurs_runtime.Value
var once_Data_Function_flip__1682144932 sync.Once
func Get_Data_Function_flip__1682144932() gopurs_runtime.Value {
	once_Data_Function_flip__1682144932.Do(func() {
		cache_Data_Function_flip__1682144932 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__1682144932(f_unused_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip__1682144932
}

var cache_Data_Function_flip__1196634249 gopurs_runtime.Value
var once_Data_Function_flip__1196634249 sync.Once
func Get_Data_Function_flip__1196634249() gopurs_runtime.Value {
	once_Data_Function_flip__1196634249.Do(func() {
		cache_Data_Function_flip__1196634249 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__1196634249(f_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip__1196634249
}

var cache_Data_Function_flip__3146631817 gopurs_runtime.Value
var once_Data_Function_flip__3146631817 sync.Once
func Get_Data_Function_flip__3146631817() gopurs_runtime.Value {
	once_Data_Function_flip__3146631817.Do(func() {
		cache_Data_Function_flip__3146631817 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__3146631817(f_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip__3146631817
}

var cache_Data_Function_flip__3094129929 gopurs_runtime.Value
var once_Data_Function_flip__3094129929 sync.Once
func Get_Data_Function_flip__3094129929() gopurs_runtime.Value {
	once_Data_Function_flip__3094129929.Do(func() {
		cache_Data_Function_flip__3094129929 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__3094129929(f_0_box, gopurs_runtime.ArrayValues(b_1_box), a_2_box)
})
	})
	return cache_Data_Function_flip__3094129929
}

var cache_Data_Function_flip__982304069 gopurs_runtime.Value
var once_Data_Function_flip__982304069 sync.Once
func Get_Data_Function_flip__982304069() gopurs_runtime.Value {
	once_Data_Function_flip__982304069.Do(func() {
		cache_Data_Function_flip__982304069 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
					arr := Call_Data_Function_flip__982304069(f_unused_0_box, b_1_box, gopurs_runtime.ArrayValues(a_2_box))
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_1, gopurs_runtime.Str(orig.mangledId), gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_883869363_572372382(orig.newBind))}, gopurs_runtime.Str(orig.specKey))
				}() }
					return gopurs_runtime.Array(boxed)
				}()
})
	})
	return cache_Data_Function_flip__982304069
}

var cache_Data_Function_flip__4199581189 gopurs_runtime.Value
var once_Data_Function_flip__4199581189 sync.Once
func Get_Data_Function_flip__4199581189() gopurs_runtime.Value {
	once_Data_Function_flip__4199581189.Do(func() {
		cache_Data_Function_flip__4199581189 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
					arr := Call_Data_Function_flip__4199581189(f_unused_0_box, b_1_box, func() []*Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]] {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([]*Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_3094389156_157836118(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}()
})
	})
	return cache_Data_Function_flip__4199581189
}

var cache_Data_Function_flip__1691241029 gopurs_runtime.Value
var once_Data_Function_flip__1691241029 sync.Once
func Get_Data_Function_flip__1691241029() gopurs_runtime.Value {
	once_Data_Function_flip__1691241029.Do(func() {
		cache_Data_Function_flip__1691241029 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
					arr := Call_Data_Function_flip__1691241029(f_unused_0_box, b_1_box, func() []*Constructor_Data_Maybe_Just[struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}] {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([]*Constructor_Data_Maybe_Just[struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_3094389156_1015660594(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
					arr := orig.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_2, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Array(orig.comments), func() gopurs_runtime.Value {
					arr := orig.dataDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_3, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_4, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Array(orig.decls), func() gopurs_runtime.Value {
					arr := orig.exports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}(), orig.foreign, func() gopurs_runtime.Value {
					arr := orig.imports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_5, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}() }
					return gopurs_runtime.Array(boxed)
				}()
})
	})
	return cache_Data_Function_flip__1691241029
}

var cache_Data_Function_flip__2348616581 gopurs_runtime.Value
var once_Data_Function_flip__2348616581 sync.Once
func Get_Data_Function_flip__2348616581() gopurs_runtime.Value {
	once_Data_Function_flip__2348616581.Do(func() {
		cache_Data_Function_flip__2348616581 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array(Call_Data_Function_flip__2348616581(f_unused_0_box, b_1_box, func() []*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64] {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()))
})
	})
	return cache_Data_Function_flip__2348616581
}

var cache_Data_Function_flip__4077085157 gopurs_runtime.Value
var once_Data_Function_flip__4077085157 sync.Once
func Get_Data_Function_flip__4077085157() gopurs_runtime.Value {
	once_Data_Function_flip__4077085157.Do(func() {
		cache_Data_Function_flip__4077085157 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
					arr := Call_Data_Function_flip__4077085157(f_unused_0_box, b_1_box, func() []*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]] {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_1775844954(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}()
})
	})
	return cache_Data_Function_flip__4077085157
}

var cache_Data_Function_flip__1958825093 gopurs_runtime.Value
var once_Data_Function_flip__1958825093 sync.Once
func Get_Data_Function_flip__1958825093() gopurs_runtime.Value {
	once_Data_Function_flip__1958825093.Do(func() {
		cache_Data_Function_flip__1958825093 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.IntArray(Call_Data_Function_flip__1958825093(f_unused_0_box, b_1_box, func() []*Constructor_Data_Tuple_Tuple[int64, int64] {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[int64, int64], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_3363075976(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()))
})
	})
	return cache_Data_Function_flip__1958825093
}

var cache_Data_Function_flip__2676110245 gopurs_runtime.Value
var once_Data_Function_flip__2676110245 sync.Once
func Get_Data_Function_flip__2676110245() gopurs_runtime.Value {
	once_Data_Function_flip__2676110245.Do(func() {
		cache_Data_Function_flip__2676110245 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array(Call_Data_Function_flip__2676110245(f_unused_0_box, b_1_box, func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()))
})
	})
	return cache_Data_Function_flip__2676110245
}

var cache_Data_Function_flip__4157103909 gopurs_runtime.Value
var once_Data_Function_flip__4157103909 sync.Once
func Get_Data_Function_flip__4157103909() gopurs_runtime.Value {
	once_Data_Function_flip__4157103909.Do(func() {
		cache_Data_Function_flip__4157103909 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
					arr := Call_Data_Function_flip__4157103909(f_unused_0_box, b_1_box, func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}()
})
	})
	return cache_Data_Function_flip__4157103909
}

var cache_Data_Function_flip__792740165 gopurs_runtime.Value
var once_Data_Function_flip__792740165 sync.Once
func Get_Data_Function_flip__792740165() gopurs_runtime.Value {
	once_Data_Function_flip__792740165.Do(func() {
		cache_Data_Function_flip__792740165 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array(Call_Data_Function_flip__792740165(f_unused_0_box, b_1_box, func() []*Constructor_Data_Tuple_Tuple[string, struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
}] {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_2547512315(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()))
})
	})
	return cache_Data_Function_flip__792740165
}

var cache_Data_Function_flip__823522533 gopurs_runtime.Value
var once_Data_Function_flip__823522533 sync.Once
func Get_Data_Function_flip__823522533() gopurs_runtime.Value {
	once_Data_Function_flip__823522533.Do(func() {
		cache_Data_Function_flip__823522533 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array(Call_Data_Function_flip__823522533(f_unused_0_box, b_1_box, func() []*Constructor_Data_Tuple_Tuple[string, struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
}] {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_2547512315(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()))
})
	})
	return cache_Data_Function_flip__823522533
}

var cache_Data_Function_flip__1756591397 gopurs_runtime.Value
var once_Data_Function_flip__1756591397 sync.Once
func Get_Data_Function_flip__1756591397() gopurs_runtime.Value {
	once_Data_Function_flip__1756591397.Do(func() {
		cache_Data_Function_flip__1756591397 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array(Call_Data_Function_flip__1756591397(f_unused_0_box, b_1_box, gopurs_runtime.ArrayValues(a_2_box)))
})
	})
	return cache_Data_Function_flip__1756591397
}

var cache_Data_Function_flip__1520962778 gopurs_runtime.Value
var once_Data_Function_flip__1520962778 sync.Once
func Get_Data_Function_flip__1520962778() gopurs_runtime.Value {
	once_Data_Function_flip__1520962778.Do(func() {
		cache_Data_Function_flip__1520962778 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_unused_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
					arr := Call_Data_Function_flip__1520962778(f_unused_0_box, b_unused_1_box, gopurs_runtime.ArrayValues(a_2_box))
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_883869363_572372382(v))} }
					return gopurs_runtime.Array(boxed)
				}()
})
	})
	return cache_Data_Function_flip__1520962778
}

var cache_Data_Function_flip__2516094437 gopurs_runtime.Value
var once_Data_Function_flip__2516094437 sync.Once
func Get_Data_Function_flip__2516094437() gopurs_runtime.Value {
	once_Data_Function_flip__2516094437.Do(func() {
		cache_Data_Function_flip__2516094437 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
					arr := Call_Data_Function_flip__2516094437(f_unused_0_box, b_1_box, gopurs_runtime.ArrayValues(a_2_box))
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_883869363_572372382(v))} }
					return gopurs_runtime.Array(boxed)
				}()
})
	})
	return cache_Data_Function_flip__2516094437
}

var cache_Data_Function_flip__480690133 gopurs_runtime.Value
var once_Data_Function_flip__480690133 sync.Once
func Get_Data_Function_flip__480690133() gopurs_runtime.Value {
	once_Data_Function_flip__480690133.Do(func() {
		cache_Data_Function_flip__480690133 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
					arr := Call_Data_Function_flip__480690133(f_unused_0_box, b_1_box, gopurs_runtime.ArrayValues(a_2_box))
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()
})
	})
	return cache_Data_Function_flip__480690133
}

var cache_Data_Function_flip__1047780357 gopurs_runtime.Value
var once_Data_Function_flip__1047780357 sync.Once
func Get_Data_Function_flip__1047780357() gopurs_runtime.Value {
	once_Data_Function_flip__1047780357.Do(func() {
		cache_Data_Function_flip__1047780357 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array(Call_Data_Function_flip__1047780357(f_unused_0_box, b_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](v)) }
					return unboxed
				}()))
})
	})
	return cache_Data_Function_flip__1047780357
}

var cache_Data_Function_flip__3376467493 gopurs_runtime.Value
var once_Data_Function_flip__3376467493 sync.Once
func Get_Data_Function_flip__3376467493() gopurs_runtime.Value {
	once_Data_Function_flip__3376467493.Do(func() {
		cache_Data_Function_flip__3376467493 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.IntArray(Call_Data_Function_flip__3376467493(f_unused_0_box, b_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
					return unboxed
				}()))
})
	})
	return cache_Data_Function_flip__3376467493
}

var cache_Data_Function_flip__3823980661 gopurs_runtime.Value
var once_Data_Function_flip__3823980661 sync.Once
func Get_Data_Function_flip__3823980661() gopurs_runtime.Value {
	once_Data_Function_flip__3823980661.Do(func() {
		cache_Data_Function_flip__3823980661 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array(Call_Data_Function_flip__3823980661(f_unused_0_box, b_1_box, gopurs_runtime.ArrayValues(a_2_box)))
})
	})
	return cache_Data_Function_flip__3823980661
}

var cache_Data_Function_flip__1753531605 gopurs_runtime.Value
var once_Data_Function_flip__1753531605 sync.Once
func Get_Data_Function_flip__1753531605() gopurs_runtime.Value {
	once_Data_Function_flip__1753531605.Do(func() {
		cache_Data_Function_flip__1753531605 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array(Call_Data_Function_flip__1753531605(f_unused_0_box, b_1_box, gopurs_runtime.ArrayValues(a_2_box)))
})
	})
	return cache_Data_Function_flip__1753531605
}

var cache_Data_Function_flip__2601273630 gopurs_runtime.Value
var once_Data_Function_flip__2601273630 sync.Once
func Get_Data_Function_flip__2601273630() gopurs_runtime.Value {
	once_Data_Function_flip__2601273630.Do(func() {
		cache_Data_Function_flip__2601273630 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_unused_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
					arr := Call_Data_Function_flip__2601273630(f_unused_0_box, b_unused_1_box, func() [][]*Constructor_Data_Tuple_Tuple[string, int64] {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([][]*Constructor_Data_Tuple_Tuple[string, int64], len(arr))
					for i, v := range arr { unboxed[i] = func() []*Constructor_Data_Tuple_Tuple[string, int64] {
					arr := gopurs_runtime.ArrayValues(v)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, int64], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_1830029836(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}() }
					return unboxed
				}())
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_1830029836_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}()
})
	})
	return cache_Data_Function_flip__2601273630
}

var cache_Data_Function_flip__3874786885 gopurs_runtime.Value
var once_Data_Function_flip__3874786885 sync.Once
func Get_Data_Function_flip__3874786885() gopurs_runtime.Value {
	once_Data_Function_flip__3874786885.Do(func() {
		cache_Data_Function_flip__3874786885 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array(Call_Data_Function_flip__3874786885(f_unused_0_box, b_1_box, gopurs_runtime.UnboxIntArray(a_2_box)))
})
	})
	return cache_Data_Function_flip__3874786885
}

var cache_Data_Function_flip__4227093013 gopurs_runtime.Value
var once_Data_Function_flip__4227093013 sync.Once
func Get_Data_Function_flip__4227093013() gopurs_runtime.Value {
	once_Data_Function_flip__4227093013.Do(func() {
		cache_Data_Function_flip__4227093013 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
					arr := Call_Data_Function_flip__4227093013(f_unused_0_box, b_1_box, func() []struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
} {
					arr := gopurs_runtime.ArrayValues(a_2_box)
					unboxed := make([]struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
} {
					orig := v
					_ = orig
					clone := struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
}{}
					clone.analysis = func() struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "analysis")
					_ = orig
					clone := struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}{}
					clone.role = func() struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "role")
					_ = orig
					clone := struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}{}
					clone.isLoop = (gopurs_runtime.RecordGet(orig, "isLoop").IntVal) != (0)
					clone.joins = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "joins"))
					return clone
				}()
					clone.tailCalls = gopurs_runtime.RecordGet(orig, "tailCalls")
					clone.usages = gopurs_runtime.RecordGet(orig, "usages")
					return clone
				}()
					clone.arity = gopurs_runtime.RecordGet(orig, "arity").IntVal
					clone.ref = gopurs_runtime.RecordGet(orig, "ref")
					return clone
				}() }
					return unboxed
				}())
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Bool(v) }
					return gopurs_runtime.Array(boxed)
				}()
})
	})
	return cache_Data_Function_flip__4227093013
}

var cache_Data_Function_flip__129016805 gopurs_runtime.Value
var once_Data_Function_flip__129016805 sync.Once
func Get_Data_Function_flip__129016805() gopurs_runtime.Value {
	once_Data_Function_flip__129016805.Do(func() {
		cache_Data_Function_flip__129016805 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.IntArray(Call_Data_Function_flip__129016805(f_unused_0_box, b_1_box, gopurs_runtime.UnboxStringArray(a_2_box)))
})
	})
	return cache_Data_Function_flip__129016805
}

var cache_Data_Function_flip__3281631333 gopurs_runtime.Value
var once_Data_Function_flip__3281631333 sync.Once
func Get_Data_Function_flip__3281631333() gopurs_runtime.Value {
	once_Data_Function_flip__3281631333.Do(func() {
		cache_Data_Function_flip__3281631333 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
					arr := Call_Data_Function_flip__3281631333(f_unused_0_box, b_1_box, gopurs_runtime.UnboxStringArray(a_2_box))
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()
})
	})
	return cache_Data_Function_flip__3281631333
}

var cache_Data_Function_flip__2578968033 gopurs_runtime.Value
var once_Data_Function_flip__2578968033 sync.Once
func Get_Data_Function_flip__2578968033() gopurs_runtime.Value {
	once_Data_Function_flip__2578968033.Do(func() {
		cache_Data_Function_flip__2578968033 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__2578968033(f_unused_0_box, b_1_box, a_2_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Function_flip__2578968033
}

var cache_Data_Function_flip__1804053480 gopurs_runtime.Value
var once_Data_Function_flip__1804053480 sync.Once
func Get_Data_Function_flip__1804053480() gopurs_runtime.Value {
	once_Data_Function_flip__1804053480.Do(func() {
		cache_Data_Function_flip__1804053480 = gopurs_runtime.Func4(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value, __eta_norm_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__1804053480(f_unused_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](b_1_box), a_2_box, __eta_norm_0_3_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_flip__1804053480
}

var cache_Data_Function_flip__379318895 gopurs_runtime.Value
var once_Data_Function_flip__379318895 sync.Once
func Get_Data_Function_flip__379318895() gopurs_runtime.Value {
	once_Data_Function_flip__379318895.Do(func() {
		cache_Data_Function_flip__379318895 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_Function_flip__379318895(f_unused_0_box, Rebox_Data_Function_849153993_2442833393(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](b_1_box)), a_2_box))}
})
	})
	return cache_Data_Function_flip__379318895
}

var cache_Data_Function_flip__4225404111 gopurs_runtime.Value
var once_Data_Function_flip__4225404111 sync.Once
func Get_Data_Function_flip__4225404111() gopurs_runtime.Value {
	once_Data_Function_flip__4225404111.Do(func() {
		cache_Data_Function_flip__4225404111 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__4225404111(f_unused_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip__4225404111
}

var cache_Data_Function_flip__545066671 gopurs_runtime.Value
var once_Data_Function_flip__545066671 sync.Once
func Get_Data_Function_flip__545066671() gopurs_runtime.Value {
	once_Data_Function_flip__545066671.Do(func() {
		cache_Data_Function_flip__545066671 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__545066671(f_unused_0_box, b_1_box, a_2_box)
})
	})
	return cache_Data_Function_flip__545066671
}

var cache_Data_Function_flip__650029772 gopurs_runtime.Value
var once_Data_Function_flip__650029772 sync.Once
func Get_Data_Function_flip__650029772() gopurs_runtime.Value {
	once_Data_Function_flip__650029772.Do(func() {
		cache_Data_Function_flip__650029772 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__650029772(f_unused_0_box, b_1_box.IntVal, a_2_box)
})
	})
	return cache_Data_Function_flip__650029772
}

var cache_Data_Function_flip__4076254937 gopurs_runtime.Value
var once_Data_Function_flip__4076254937 sync.Once
func Get_Data_Function_flip__4076254937() gopurs_runtime.Value {
	once_Data_Function_flip__4076254937.Do(func() {
		cache_Data_Function_flip__4076254937 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__4076254937(f_unused_0_box, b_1_box, a_2_box.IntVal)
})
	})
	return cache_Data_Function_flip__4076254937
}

var cache_Data_Function_flip__1483642665 gopurs_runtime.Value
var once_Data_Function_flip__1483642665 sync.Once
func Get_Data_Function_flip__1483642665() gopurs_runtime.Value {
	once_Data_Function_flip__1483642665.Do(func() {
		cache_Data_Function_flip__1483642665 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__1483642665(f_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Date_Date](b_1_box), a_2_box.IntVal)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_flip__1483642665
}

var cache_Data_Function_flip__995893989 gopurs_runtime.Value
var once_Data_Function_flip__995893989 sync.Once
func Get_Data_Function_flip__995893989() gopurs_runtime.Value {
	once_Data_Function_flip__995893989.Do(func() {
		cache_Data_Function_flip__995893989 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__995893989(f_unused_0_box, b_1_box, a_2_box.IntVal)
})
	})
	return cache_Data_Function_flip__995893989
}

var cache_Data_Function_flip__3697843899 gopurs_runtime.Value
var once_Data_Function_flip__3697843899 sync.Once
func Get_Data_Function_flip__3697843899() gopurs_runtime.Value {
	once_Data_Function_flip__3697843899.Do(func() {
		cache_Data_Function_flip__3697843899 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Int(Call_Data_Function_flip__3697843899(f_0_box, b_1_box.IntVal, a_2_box.IntVal))
})
	})
	return cache_Data_Function_flip__3697843899
}

var cache_Data_Function_flip__2725910007 gopurs_runtime.Value
var once_Data_Function_flip__2725910007 sync.Once
func Get_Data_Function_flip__2725910007() gopurs_runtime.Value {
	once_Data_Function_flip__2725910007.Do(func() {
		cache_Data_Function_flip__2725910007 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__2725910007(f_unused_0_box, b_1_box, func() struct{
	currentModule string
	directives gopurs_runtime.Value
	evalExternRef gopurs_runtime.Value
	evalExternSpine gopurs_runtime.Value
	instantiateNeutral gopurs_runtime.Value
	locals gopurs_runtime.Value
	localsSize int64
	lookupDirective gopurs_runtime.Value
/*gopurs:record-v1:8:00630075007200720065006e0074004d006f00640075006c0065,0064006900720065006300740069007600650073,006500760061006c00450078007400650072006e005200650066,006500760061006c00450078007400650072006e005300700069006e0065,0069006e007300740061006e00740069006100740065004e00650075007400720061006c,006c006f00630061006c0073,006c006f00630061006c007300530069007a0065,006c006f006f006b00750070004400690072006500630074006900760065*/
} {
					orig := a_2_box
					_ = orig
					clone := struct{
	currentModule string
	directives gopurs_runtime.Value
	evalExternRef gopurs_runtime.Value
	evalExternSpine gopurs_runtime.Value
	instantiateNeutral gopurs_runtime.Value
	locals gopurs_runtime.Value
	localsSize int64
	lookupDirective gopurs_runtime.Value
/*gopurs:record-v1:8:00630075007200720065006e0074004d006f00640075006c0065,0064006900720065006300740069007600650073,006500760061006c00450078007400650072006e005200650066,006500760061006c00450078007400650072006e005300700069006e0065,0069006e007300740061006e00740069006100740065004e00650075007400720061006c,006c006f00630061006c0073,006c006f00630061006c007300530069007a0065,006c006f006f006b00750070004400690072006500630074006900760065*/
}{}
					clone.currentModule = gopurs_runtime.RecordGet(orig, "currentModule").StrVal()
					clone.directives = gopurs_runtime.RecordGet(orig, "directives")
					clone.evalExternRef = gopurs_runtime.RecordGet(orig, "evalExternRef")
					clone.evalExternSpine = gopurs_runtime.RecordGet(orig, "evalExternSpine")
					clone.instantiateNeutral = gopurs_runtime.RecordGet(orig, "instantiateNeutral")
					clone.locals = gopurs_runtime.RecordGet(orig, "locals")
					clone.localsSize = gopurs_runtime.RecordGet(orig, "localsSize").IntVal
					clone.lookupDirective = gopurs_runtime.RecordGet(orig, "lookupDirective")
					return clone
				}())
})
	})
	return cache_Data_Function_flip__2725910007
}

var cache_Data_Function_flip__1467985397 gopurs_runtime.Value
var once_Data_Function_flip__1467985397 sync.Once
func Get_Data_Function_flip__1467985397() gopurs_runtime.Value {
	once_Data_Function_flip__1467985397.Do(func() {
		cache_Data_Function_flip__1467985397 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_unused_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__1467985397(f_unused_0_box, uint32(b_unused_1_box.IntVal), func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := a_2_box
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}())
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), V1: _v.V1})}
			}()
})
	})
	return cache_Data_Function_flip__1467985397
}

var cache_Data_Function_flip__4084059897 gopurs_runtime.Value
var once_Data_Function_flip__4084059897 sync.Once
func Get_Data_Function_flip__4084059897() gopurs_runtime.Value {
	once_Data_Function_flip__4084059897.Do(func() {
		cache_Data_Function_flip__4084059897 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_unused_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__4084059897(f_unused_0_box, uint32(b_unused_1_box.IntVal), func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := a_2_box
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}())
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), V1: _v.V1})}
			}()
})
	})
	return cache_Data_Function_flip__4084059897
}

var cache_Data_Function_flip__3775698215 gopurs_runtime.Value
var once_Data_Function_flip__3775698215 sync.Once
func Get_Data_Function_flip__3775698215() gopurs_runtime.Value {
	once_Data_Function_flip__3775698215.Do(func() {
		cache_Data_Function_flip__3775698215 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_unused_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__3775698215(f_unused_0_box, uint32(b_unused_1_box.IntVal), func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := a_2_box
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}())
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), V1: _v.V1})}
			}()
})
	})
	return cache_Data_Function_flip__3775698215
}

var cache_Data_Function_flip__1160857475 gopurs_runtime.Value
var once_Data_Function_flip__1160857475 sync.Once
func Get_Data_Function_flip__1160857475() gopurs_runtime.Value {
	once_Data_Function_flip__1160857475.Do(func() {
		cache_Data_Function_flip__1160857475 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_unused_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__1160857475(f_unused_0_box, uint32(b_unused_1_box.IntVal), func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := a_2_box
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}())
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), V1: _v.V1})}
			}()
})
	})
	return cache_Data_Function_flip__1160857475
}

var cache_Data_Function_flip__1059491460 gopurs_runtime.Value
var once_Data_Function_flip__1059491460 sync.Once
func Get_Data_Function_flip__1059491460() gopurs_runtime.Value {
	once_Data_Function_flip__1059491460.Do(func() {
		cache_Data_Function_flip__1059491460 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_unused_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__1059491460(f_unused_0_box, uint32(b_unused_1_box.IntVal), func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := a_2_box
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}())
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), V1: _v.V1})}
			}()
})
	})
	return cache_Data_Function_flip__1059491460
}

var cache_Data_Function_flip__3686563369 gopurs_runtime.Value
var once_Data_Function_flip__3686563369 sync.Once
func Get_Data_Function_flip__3686563369() gopurs_runtime.Value {
	once_Data_Function_flip__3686563369.Do(func() {
		cache_Data_Function_flip__3686563369 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_unused_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__3686563369(f_unused_0_box, uint32(b_unused_1_box.IntVal), func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := a_2_box
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}())
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), V1: _v.V1})}
			}()
})
	})
	return cache_Data_Function_flip__3686563369
}

var cache_Data_Function_flip__959059364 gopurs_runtime.Value
var once_Data_Function_flip__959059364 sync.Once
func Get_Data_Function_flip__959059364() gopurs_runtime.Value {
	once_Data_Function_flip__959059364.Do(func() {
		cache_Data_Function_flip__959059364 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__959059364(f_unused_0_box, gopurs_runtime.ArrayValues(b_1_box), func() struct{
	module *Constructor_Data_Maybe_Just[string]
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:3:006d006f00640075006c0065,006e0061006d0065,0074006f006b0065006e*/
} {
					orig := a_2_box
					_ = orig
					clone := struct{
	module *Constructor_Data_Maybe_Just[string]
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:3:006d006f00640075006c0065,006e0061006d0065,0074006f006b0065006e*/
}{}
					clone.module = Rebox_Data_Function_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "module")))
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.token = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "token")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					return clone
				}())
})
	})
	return cache_Data_Function_flip__959059364
}

var cache_Data_Function_flip__1049000557 gopurs_runtime.Value
var once_Data_Function_flip__1049000557 sync.Once
func Get_Data_Function_flip__1049000557() gopurs_runtime.Value {
	once_Data_Function_flip__1049000557.Do(func() {
		cache_Data_Function_flip__1049000557 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_flip__1049000557(f_unused_0_box, func() []struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
} {
					arr := gopurs_runtime.ArrayValues(b_1_box)
					unboxed := make([]struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
} {
					orig := v
					_ = orig
					clone := struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
}{}
					clone.analysis = func() struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "analysis")
					_ = orig
					clone := struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}{}
					clone.role = func() struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "role")
					_ = orig
					clone := struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}{}
					clone.isLoop = (gopurs_runtime.RecordGet(orig, "isLoop").IntVal) != (0)
					clone.joins = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "joins"))
					return clone
				}()
					clone.tailCalls = gopurs_runtime.RecordGet(orig, "tailCalls")
					clone.usages = gopurs_runtime.RecordGet(orig, "usages")
					return clone
				}()
					clone.arity = gopurs_runtime.RecordGet(orig, "arity").IntVal
					clone.ref = gopurs_runtime.RecordGet(orig, "ref")
					return clone
				}() }
					return unboxed
				}(), func() struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
} {
					orig := a_2_box
					_ = orig
					clone := struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}{}
					clone.role = func() struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "role")
					_ = orig
					clone := struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}{}
					clone.isLoop = (gopurs_runtime.RecordGet(orig, "isLoop").IntVal) != (0)
					clone.joins = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "joins"))
					return clone
				}()
					clone.tailCalls = gopurs_runtime.RecordGet(orig, "tailCalls")
					clone.usages = gopurs_runtime.RecordGet(orig, "usages")
					return clone
				}()))
})
	})
	return cache_Data_Function_flip__1049000557
}

var cache_Data_Function_flip__1084851493 gopurs_runtime.Value
var once_Data_Function_flip__1084851493 sync.Once
func Get_Data_Function_flip__1084851493() gopurs_runtime.Value {
	once_Data_Function_flip__1084851493.Do(func() {
		cache_Data_Function_flip__1084851493 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__1084851493(f_unused_0_box, b_1_box, a_2_box.StrVal())
})
	})
	return cache_Data_Function_flip__1084851493
}

var cache_Data_Function_flip__3579249968 gopurs_runtime.Value
var once_Data_Function_flip__3579249968 sync.Once
func Get_Data_Function_flip__3579249968() gopurs_runtime.Value {
	once_Data_Function_flip__3579249968.Do(func() {
		cache_Data_Function_flip__3579249968 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__3579249968(f_unused_0_box, b_1_box, a_2_box.StrVal())
})
	})
	return cache_Data_Function_flip__3579249968
}

var cache_Data_Function_flip__263938071 gopurs_runtime.Value
var once_Data_Function_flip__263938071 sync.Once
func Get_Data_Function_flip__263938071() gopurs_runtime.Value {
	once_Data_Function_flip__263938071.Do(func() {
		cache_Data_Function_flip__263938071 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__263938071(f_unused_0_box, b_1_box, a_2_box.StrVal())
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_flip__263938071
}

var cache_Data_Function_flip__3738481553 gopurs_runtime.Value
var once_Data_Function_flip__3738481553 sync.Once
func Get_Data_Function_flip__3738481553() gopurs_runtime.Value {
	once_Data_Function_flip__3738481553.Do(func() {
		cache_Data_Function_flip__3738481553 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__3738481553(f_unused_0_box, b_1_box, a_2_box.StrVal())
})
	})
	return cache_Data_Function_flip__3738481553
}

var cache_Data_Function_flip__2155295993 gopurs_runtime.Value
var once_Data_Function_flip__2155295993 sync.Once
func Get_Data_Function_flip__2155295993() gopurs_runtime.Value {
	once_Data_Function_flip__2155295993.Do(func() {
		cache_Data_Function_flip__2155295993 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_flip__2155295993(f_unused_0_box, b_1_box, a_2_box.StrVal()))
})
	})
	return cache_Data_Function_flip__2155295993
}

var cache_Data_Function_flip__245216652 gopurs_runtime.Value
var once_Data_Function_flip__245216652 sync.Once
func Get_Data_Function_flip__245216652() gopurs_runtime.Value {
	once_Data_Function_flip__245216652.Do(func() {
		cache_Data_Function_flip__245216652 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_unused_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__245216652(f_unused_0_box, b_unused_1_box, a_2_box.StrVal())
})
	})
	return cache_Data_Function_flip__245216652
}

var cache_Data_Function_flip__3235449853 gopurs_runtime.Value
var once_Data_Function_flip__3235449853 sync.Once
func Get_Data_Function_flip__3235449853() gopurs_runtime.Value {
	once_Data_Function_flip__3235449853.Do(func() {
		cache_Data_Function_flip__3235449853 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__3235449853(f_unused_0_box, func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(b_1_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}(), a_2_box.StrVal())
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_flip__3235449853
}

var cache_Data_Function_flip__172104012 gopurs_runtime.Value
var once_Data_Function_flip__172104012 sync.Once
func Get_Data_Function_flip__172104012() gopurs_runtime.Value {
	once_Data_Function_flip__172104012.Do(func() {
		cache_Data_Function_flip__172104012 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_flip__172104012(f_unused_0_box, b_1_box.IntVal, a_2_box.StrVal())
})
	})
	return cache_Data_Function_flip__172104012
}

var cache_Data_Function_flip__2118734422 gopurs_runtime.Value
var once_Data_Function_flip__2118734422 sync.Once
func Get_Data_Function_flip__2118734422() gopurs_runtime.Value {
	once_Data_Function_flip__2118734422.Do(func() {
		cache_Data_Function_flip__2118734422 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_flip__2118734422(f_unused_0_box, b_1_box.IntVal, a_2_box.StrVal())
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
})
	})
	return cache_Data_Function_flip__2118734422
}

var cache_Data_Function_go__const gopurs_runtime.Value
var once_Data_Function_go__const sync.Once
func Get_Data_Function_go__const() gopurs_runtime.Value {
	once_Data_Function_go__const.Do(func() {
		cache_Data_Function_go__const = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_go__const(a_0_box, v_1_box)
})
	})
	return cache_Data_Function_go__const
}

var cache_Data_Function_const__263954162 gopurs_runtime.Value
var once_Data_Function_const__263954162 sync.Once
func Get_Data_Function_const__263954162() gopurs_runtime.Value {
	once_Data_Function_const__263954162.Do(func() {
		cache_Data_Function_const__263954162 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__263954162(a_0_box, v_1_box)
})
	})
	return cache_Data_Function_const__263954162
}

var cache_Data_Function_const__1740749855 gopurs_runtime.Value
var once_Data_Function_const__1740749855 sync.Once
func Get_Data_Function_const__1740749855() gopurs_runtime.Value {
	once_Data_Function_const__1740749855.Do(func() {
		cache_Data_Function_const__1740749855 = gopurs_runtime.Func2(func(a_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__1740749855(a_unused_0_box, v_1_box)
})
	})
	return cache_Data_Function_const__1740749855
}

var cache_Data_Function_const__2980133949 gopurs_runtime.Value
var once_Data_Function_const__2980133949 sync.Once
func Get_Data_Function_const__2980133949() gopurs_runtime.Value {
	once_Data_Function_const__2980133949.Do(func() {
		cache_Data_Function_const__2980133949 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__2980133949(a_0_box, v_1_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Function_const__2980133949
}

var cache_Data_Function_const__3035341940 gopurs_runtime.Value
var once_Data_Function_const__3035341940 sync.Once
func Get_Data_Function_const__3035341940() gopurs_runtime.Value {
	once_Data_Function_const__3035341940.Do(func() {
		cache_Data_Function_const__3035341940 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__3035341940(a_0_box, gopurs_runtime.ArrayValues(v_1_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Function_const__3035341940
}

var cache_Data_Function_const__1150166977 gopurs_runtime.Value
var once_Data_Function_const__1150166977 sync.Once
func Get_Data_Function_const__1150166977() gopurs_runtime.Value {
	once_Data_Function_const__1150166977.Do(func() {
		cache_Data_Function_const__1150166977 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__1150166977(a_0_box, (v_1_box.IntVal) != (0))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Function_const__1150166977
}

var cache_Data_Function_const__492517155 gopurs_runtime.Value
var once_Data_Function_const__492517155 sync.Once
func Get_Data_Function_const__492517155() gopurs_runtime.Value {
	once_Data_Function_const__492517155.Do(func() {
		cache_Data_Function_const__492517155 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__492517155(a_0_box, v_1_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Function_const__492517155
}

var cache_Data_Function_const__3605917656 gopurs_runtime.Value
var once_Data_Function_const__3605917656 sync.Once
func Get_Data_Function_const__3605917656() gopurs_runtime.Value {
	once_Data_Function_const__3605917656.Do(func() {
		cache_Data_Function_const__3605917656 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__3605917656(a_0_box, Rebox_Data_Function_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](v_1_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Function_const__3605917656
}

var cache_Data_Function_const__1229331832 gopurs_runtime.Value
var once_Data_Function_const__1229331832 sync.Once
func Get_Data_Function_const__1229331832() gopurs_runtime.Value {
	once_Data_Function_const__1229331832.Do(func() {
		cache_Data_Function_const__1229331832 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__1229331832(a_0_box, Rebox_Data_Function_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](v_1_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Function_const__1229331832
}

var cache_Data_Function_const__3509848643 gopurs_runtime.Value
var once_Data_Function_const__3509848643 sync.Once
func Get_Data_Function_const__3509848643() gopurs_runtime.Value {
	once_Data_Function_const__3509848643.Do(func() {
		cache_Data_Function_const__3509848643 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__3509848643(a_0_box, v_1_box)
})
	})
	return cache_Data_Function_const__3509848643
}

var cache_Data_Function_const__2474166906 gopurs_runtime.Value
var once_Data_Function_const__2474166906 sync.Once
func Get_Data_Function_const__2474166906() gopurs_runtime.Value {
	once_Data_Function_const__2474166906.Do(func() {
		cache_Data_Function_const__2474166906 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__2474166906(Rebox_Data_Function_3094389156_2668473732(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_0_box)), func() struct{
	consumed bool
	errors []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}
	stream gopurs_runtime.Value
/*gopurs:record-v1:3:0063006f006e00730075006d00650064,006500720072006f00720073,00730074007200650061006d*/
} {
					orig := v_1_box
					_ = orig
					clone := struct{
	consumed bool
	errors []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}
	stream gopurs_runtime.Value
/*gopurs:record-v1:3:0063006f006e00730075006d00650064,006500720072006f00720073,00730074007200650061006d*/
}{}
					clone.consumed = (gopurs_runtime.RecordGet(orig, "consumed").IntVal) != (0)
					clone.errors = func() []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "errors"))
					unboxed := make([]struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}
					clone.error = gopurs_runtime.RecordGet(orig, "error")
					clone.position = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "position")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}() }
					return unboxed
				}()
					clone.stream = gopurs_runtime.RecordGet(orig, "stream")
					return clone
				}())
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_const__2474166906
}

var cache_Data_Function_const__1064523907 gopurs_runtime.Value
var once_Data_Function_const__1064523907 sync.Once
func Get_Data_Function_const__1064523907() gopurs_runtime.Value {
	once_Data_Function_const__1064523907.Do(func() {
		cache_Data_Function_const__1064523907 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__1064523907(Rebox_Data_Function_3094389156_2807397954(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_0_box)), v_1_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_const__1064523907
}

var cache_Data_Function_const__3474095139 gopurs_runtime.Value
var once_Data_Function_const__3474095139 sync.Once
func Get_Data_Function_const__3474095139() gopurs_runtime.Value {
	once_Data_Function_const__3474095139.Do(func() {
		cache_Data_Function_const__3474095139 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__3474095139(Rebox_Data_Function_3094389156_992964267(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_0_box)), v_1_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_797369175_138441832(orig.head))}, func() gopurs_runtime.Value {
					arr := orig.tail
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_const__3474095139
}

var cache_Data_Function_const__4085369635 gopurs_runtime.Value
var once_Data_Function_const__4085369635 sync.Once
func Get_Data_Function_const__4085369635() gopurs_runtime.Value {
	once_Data_Function_const__4085369635.Do(func() {
		cache_Data_Function_const__4085369635 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__4085369635(Rebox_Data_Function_3094389156_3947242411(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_0_box)), v_1_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3103076375_138441832(orig.head))}, func() gopurs_runtime.Value {
					arr := orig.tail
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_const__4085369635
}

var cache_Data_Function_const__4015798691 gopurs_runtime.Value
var once_Data_Function_const__4015798691 sync.Once
func Get_Data_Function_const__4015798691() gopurs_runtime.Value {
	once_Data_Function_const__4015798691.Do(func() {
		cache_Data_Function_const__4015798691 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__4015798691(Rebox_Data_Function_3094389156_2762242827(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_0_box)), v_1_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, orig.head, gopurs_runtime.Array(orig.tail))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_const__4015798691
}

var cache_Data_Function_const__57345507 gopurs_runtime.Value
var once_Data_Function_const__57345507 sync.Once
func Get_Data_Function_const__57345507() gopurs_runtime.Value {
	once_Data_Function_const__57345507.Do(func() {
		cache_Data_Function_const__57345507 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__57345507(Rebox_Data_Function_3094389156_2762242827(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_0_box)), v_1_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, orig.head, gopurs_runtime.Array(orig.tail))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_const__57345507
}

var cache_Data_Function_const__2269065251 gopurs_runtime.Value
var once_Data_Function_const__2269065251 sync.Once
func Get_Data_Function_const__2269065251() gopurs_runtime.Value {
	once_Data_Function_const__2269065251.Do(func() {
		cache_Data_Function_const__2269065251 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__2269065251(Rebox_Data_Function_3094389156_2762242827(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_0_box)), v_1_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, orig.head, gopurs_runtime.Array(orig.tail))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_const__2269065251
}

var cache_Data_Function_const__2604396323 gopurs_runtime.Value
var once_Data_Function_const__2604396323 sync.Once
func Get_Data_Function_const__2604396323() gopurs_runtime.Value {
	once_Data_Function_const__2604396323.Do(func() {
		cache_Data_Function_const__2604396323 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__2604396323(Rebox_Data_Function_3094389156_534916587(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_0_box)), v_1_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, gopurs_runtime.Value{Type: 9, IntVal: 3242384708, UnsafePtr: unsafe.Pointer(orig.head)}, func() gopurs_runtime.Value {
					arr := orig.tail
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 3242384708, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_const__2604396323
}

var cache_Data_Function_const__93284643 gopurs_runtime.Value
var once_Data_Function_const__93284643 sync.Once
func Get_Data_Function_const__93284643() gopurs_runtime.Value {
	once_Data_Function_const__93284643.Do(func() {
		cache_Data_Function_const__93284643 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__93284643(Rebox_Data_Function_3094389156_3671040491(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_0_box)), v_1_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, gopurs_runtime.Int(orig.head), gopurs_runtime.IntArray(orig.tail))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_const__93284643
}

var cache_Data_Function_const__3164757283 gopurs_runtime.Value
var once_Data_Function_const__3164757283 sync.Once
func Get_Data_Function_const__3164757283() gopurs_runtime.Value {
	once_Data_Function_const__3164757283.Do(func() {
		cache_Data_Function_const__3164757283 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__3164757283(Rebox_Data_Function_3094389156_607393131(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_0_box)), v_1_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, gopurs_runtime.Str(orig.head), func() gopurs_runtime.Value {
					arr := orig.tail
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_const__3164757283
}

var cache_Data_Function_const__3126182883 gopurs_runtime.Value
var once_Data_Function_const__3126182883 sync.Once
func Get_Data_Function_const__3126182883() gopurs_runtime.Value {
	once_Data_Function_const__3126182883.Do(func() {
		cache_Data_Function_const__3126182883 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Function_const__3126182883(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](a_0_box), v_1_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Function_const__3126182883
}

var cache_Data_Function_const__4207166068 gopurs_runtime.Value
var once_Data_Function_const__4207166068 sync.Once
func Get_Data_Function_const__4207166068() gopurs_runtime.Value {
	once_Data_Function_const__4207166068.Do(func() {
		cache_Data_Function_const__4207166068 = gopurs_runtime.Func2(func(a_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__4207166068(a_unused_0_box, v_1_box)
})
	})
	return cache_Data_Function_const__4207166068
}

var cache_Data_Function_const__320519811 gopurs_runtime.Value
var once_Data_Function_const__320519811 sync.Once
func Get_Data_Function_const__320519811() gopurs_runtime.Value {
	once_Data_Function_const__320519811.Do(func() {
		cache_Data_Function_const__320519811 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__320519811(a_0_box, v_1_box)
})
	})
	return cache_Data_Function_const__320519811
}

var cache_Data_Function_const__2941505456 gopurs_runtime.Value
var once_Data_Function_const__2941505456 sync.Once
func Get_Data_Function_const__2941505456() gopurs_runtime.Value {
	once_Data_Function_const__2941505456.Do(func() {
		cache_Data_Function_const__2941505456 = gopurs_runtime.Func2(func(a_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__2941505456(a_unused_0_box, v_1_box)
})
	})
	return cache_Data_Function_const__2941505456
}

var cache_Data_Function_const__2476124256 gopurs_runtime.Value
var once_Data_Function_const__2476124256 sync.Once
func Get_Data_Function_const__2476124256() gopurs_runtime.Value {
	once_Data_Function_const__2476124256.Do(func() {
		cache_Data_Function_const__2476124256 = gopurs_runtime.Func2(func(a_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__2476124256(a_unused_0_box, v_1_box)
})
	})
	return cache_Data_Function_const__2476124256
}

var cache_Data_Function_const__964817315 gopurs_runtime.Value
var once_Data_Function_const__964817315 sync.Once
func Get_Data_Function_const__964817315() gopurs_runtime.Value {
	once_Data_Function_const__964817315.Do(func() {
		cache_Data_Function_const__964817315 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__964817315(a_0_box, v_1_box)
})
	})
	return cache_Data_Function_const__964817315
}

var cache_Data_Function_const__2979473155 gopurs_runtime.Value
var once_Data_Function_const__2979473155 sync.Once
func Get_Data_Function_const__2979473155() gopurs_runtime.Value {
	once_Data_Function_const__2979473155.Do(func() {
		cache_Data_Function_const__2979473155 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__2979473155(a_0_box, v_1_box)
})
	})
	return cache_Data_Function_const__2979473155
}

var cache_Data_Function_const__3225710767 gopurs_runtime.Value
var once_Data_Function_const__3225710767 sync.Once
func Get_Data_Function_const__3225710767() gopurs_runtime.Value {
	once_Data_Function_const__3225710767.Do(func() {
		cache_Data_Function_const__3225710767 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_const__3225710767((a_0_box.IntVal) != (0), uint32(v_1_box.IntVal)))
})
	})
	return cache_Data_Function_const__3225710767
}

var cache_Data_Function_const__346794117 gopurs_runtime.Value
var once_Data_Function_const__346794117 sync.Once
func Get_Data_Function_const__346794117() gopurs_runtime.Value {
	once_Data_Function_const__346794117.Do(func() {
		cache_Data_Function_const__346794117 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_const__346794117((a_0_box.IntVal) != (0), Rebox_Data_Function_849153993_128126966(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_1_box))))
})
	})
	return cache_Data_Function_const__346794117
}

var cache_Data_Function_const__2492290382 gopurs_runtime.Value
var once_Data_Function_const__2492290382 sync.Once
func Get_Data_Function_const__2492290382() gopurs_runtime.Value {
	once_Data_Function_const__2492290382.Do(func() {
		cache_Data_Function_const__2492290382 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_const__2492290382((a_0_box.IntVal) != (0), Rebox_Data_Function_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](v_1_box))))
})
	})
	return cache_Data_Function_const__2492290382
}

var cache_Data_Function_const__3435219389 gopurs_runtime.Value
var once_Data_Function_const__3435219389 sync.Once
func Get_Data_Function_const__3435219389() gopurs_runtime.Value {
	once_Data_Function_const__3435219389.Do(func() {
		cache_Data_Function_const__3435219389 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_const__3435219389((a_0_box.IntVal) != (0), v_1_box))
})
	})
	return cache_Data_Function_const__3435219389
}

var cache_Data_Function_const__2561705780 gopurs_runtime.Value
var once_Data_Function_const__2561705780 sync.Once
func Get_Data_Function_const__2561705780() gopurs_runtime.Value {
	once_Data_Function_const__2561705780.Do(func() {
		cache_Data_Function_const__2561705780 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_const__2561705780((a_0_box.IntVal) != (0), gopurs_runtime.ArrayValues(v_1_box)))
})
	})
	return cache_Data_Function_const__2561705780
}

var cache_Data_Function_const__2007806465 gopurs_runtime.Value
var once_Data_Function_const__2007806465 sync.Once
func Get_Data_Function_const__2007806465() gopurs_runtime.Value {
	once_Data_Function_const__2007806465.Do(func() {
		cache_Data_Function_const__2007806465 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_const__2007806465((a_0_box.IntVal) != (0), (v_1_box.IntVal) != (0)))
})
	})
	return cache_Data_Function_const__2007806465
}

var cache_Data_Function_const__2505637341 gopurs_runtime.Value
var once_Data_Function_const__2505637341 sync.Once
func Get_Data_Function_const__2505637341() gopurs_runtime.Value {
	once_Data_Function_const__2505637341.Do(func() {
		cache_Data_Function_const__2505637341 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_const__2505637341((a_0_box.IntVal) != (0), v_1_box.StrVal()))
})
	})
	return cache_Data_Function_const__2505637341
}

var cache_Data_Function_const__318080054 gopurs_runtime.Value
var once_Data_Function_const__318080054 sync.Once
func Get_Data_Function_const__318080054() gopurs_runtime.Value {
	once_Data_Function_const__318080054.Do(func() {
		cache_Data_Function_const__318080054 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_const__318080054((a_0_box.IntVal) != (0), v_1_box.IntVal))
})
	})
	return cache_Data_Function_const__318080054
}

var cache_Data_Function_const__2630302150 gopurs_runtime.Value
var once_Data_Function_const__2630302150 sync.Once
func Get_Data_Function_const__2630302150() gopurs_runtime.Value {
	once_Data_Function_const__2630302150.Do(func() {
		cache_Data_Function_const__2630302150 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_const__2630302150((a_0_box.IntVal) != (0), v_1_box.FloatVal()))
})
	})
	return cache_Data_Function_const__2630302150
}

var cache_Data_Function_const__339567286 gopurs_runtime.Value
var once_Data_Function_const__339567286 sync.Once
func Get_Data_Function_const__339567286() gopurs_runtime.Value {
	once_Data_Function_const__339567286.Do(func() {
		cache_Data_Function_const__339567286 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_const__339567286((a_0_box.IntVal) != (0), func() struct{
	exponent string
	sign *Constructor_Data_Maybe_Just[string]
/*gopurs:record-v1:2:006500780070006f006e0065006e0074,007300690067006e*/
} {
					orig := v_1_box
					_ = orig
					clone := struct{
	exponent string
	sign *Constructor_Data_Maybe_Just[string]
/*gopurs:record-v1:2:006500780070006f006e0065006e0074,007300690067006e*/
}{}
					clone.exponent = gopurs_runtime.RecordGet(orig, "exponent").StrVal()
					clone.sign = Rebox_Data_Function_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sign")))
					return clone
				}()))
})
	})
	return cache_Data_Function_const__339567286
}

var cache_Data_Function_const__1410765104 gopurs_runtime.Value
var once_Data_Function_const__1410765104 sync.Once
func Get_Data_Function_const__1410765104() gopurs_runtime.Value {
	once_Data_Function_const__1410765104.Do(func() {
		cache_Data_Function_const__1410765104 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_const__1410765104((a_0_box.IntVal) != (0), v_1_box.StrVal()))
})
	})
	return cache_Data_Function_const__1410765104
}

var cache_Data_Function_const__1399880067 gopurs_runtime.Value
var once_Data_Function_const__1399880067 sync.Once
func Get_Data_Function_const__1399880067() gopurs_runtime.Value {
	once_Data_Function_const__1399880067.Do(func() {
		cache_Data_Function_const__1399880067 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Function_const__1399880067((a_0_box.IntVal) != (0), v_1_box))
})
	})
	return cache_Data_Function_const__1399880067
}

var cache_Data_Function_const__993997571 gopurs_runtime.Value
var once_Data_Function_const__993997571 sync.Once
func Get_Data_Function_const__993997571() gopurs_runtime.Value {
	once_Data_Function_const__993997571.Do(func() {
		cache_Data_Function_const__993997571 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__993997571(a_0_box, v_1_box)
})
	})
	return cache_Data_Function_const__993997571
}

var cache_Data_Function_const__3748115473 gopurs_runtime.Value
var once_Data_Function_const__3748115473 sync.Once
func Get_Data_Function_const__3748115473() gopurs_runtime.Value {
	once_Data_Function_const__3748115473.Do(func() {
		cache_Data_Function_const__3748115473 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__3748115473(a_0_box, Rebox_Data_Function_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_1_box)))
})
	})
	return cache_Data_Function_const__3748115473
}

var cache_Data_Function_const__2603841066 gopurs_runtime.Value
var once_Data_Function_const__2603841066 sync.Once
func Get_Data_Function_const__2603841066() gopurs_runtime.Value {
	once_Data_Function_const__2603841066.Do(func() {
		cache_Data_Function_const__2603841066 = gopurs_runtime.Func2(func(a_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__2603841066(a_unused_0_box, func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := v_1_box
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}())
})
	})
	return cache_Data_Function_const__2603841066
}

var cache_Data_Function_const__2389296201 gopurs_runtime.Value
var once_Data_Function_const__2389296201 sync.Once
func Get_Data_Function_const__2389296201() gopurs_runtime.Value {
	once_Data_Function_const__2389296201.Do(func() {
		cache_Data_Function_const__2389296201 = gopurs_runtime.Func2(func(a_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__2389296201(a_unused_0_box, v_1_box)
})
	})
	return cache_Data_Function_const__2389296201
}

var cache_Data_Function_const__3831591952 gopurs_runtime.Value
var once_Data_Function_const__3831591952 sync.Once
func Get_Data_Function_const__3831591952() gopurs_runtime.Value {
	once_Data_Function_const__3831591952.Do(func() {
		cache_Data_Function_const__3831591952 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__3831591952(a_0_box, v_1_box.StrVal())
})
	})
	return cache_Data_Function_const__3831591952
}

var cache_Data_Function_const__1729754064 gopurs_runtime.Value
var once_Data_Function_const__1729754064 sync.Once
func Get_Data_Function_const__1729754064() gopurs_runtime.Value {
	once_Data_Function_const__1729754064.Do(func() {
		cache_Data_Function_const__1729754064 = gopurs_runtime.Func2(func(a_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__1729754064(a_unused_0_box, func() struct{
	consumed bool
	errors []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}
	stream gopurs_runtime.Value
/*gopurs:record-v1:3:0063006f006e00730075006d00650064,006500720072006f00720073,00730074007200650061006d*/
} {
					orig := v_1_box
					_ = orig
					clone := struct{
	consumed bool
	errors []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}
	stream gopurs_runtime.Value
/*gopurs:record-v1:3:0063006f006e00730075006d00650064,006500720072006f00720073,00730074007200650061006d*/
}{}
					clone.consumed = (gopurs_runtime.RecordGet(orig, "consumed").IntVal) != (0)
					clone.errors = func() []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "errors"))
					unboxed := make([]struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}
					clone.error = gopurs_runtime.RecordGet(orig, "error")
					clone.position = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "position")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}() }
					return unboxed
				}()
					clone.stream = gopurs_runtime.RecordGet(orig, "stream")
					return clone
				}())
})
	})
	return cache_Data_Function_const__1729754064
}

var cache_Data_Function_const__1638250638 gopurs_runtime.Value
var once_Data_Function_const__1638250638 sync.Once
func Get_Data_Function_const__1638250638() gopurs_runtime.Value {
	once_Data_Function_const__1638250638.Do(func() {
		cache_Data_Function_const__1638250638 = gopurs_runtime.Func2(func(a_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_const__1638250638(a_unused_0_box, v_1_box)
})
	})
	return cache_Data_Function_const__1638250638
}

var cache_Data_Function_const__3916468150 gopurs_runtime.Value
var once_Data_Function_const__3916468150 sync.Once
func Get_Data_Function_const__3916468150() gopurs_runtime.Value {
	once_Data_Function_const__3916468150.Do(func() {
		cache_Data_Function_const__3916468150 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Int(Call_Data_Function_const__3916468150(a_0_box.IntVal, v_1_box.IntVal))
})
	})
	return cache_Data_Function_const__3916468150
}

var cache_Data_Function_const__3422218083 gopurs_runtime.Value
var once_Data_Function_const__3422218083 sync.Once
func Get_Data_Function_const__3422218083() gopurs_runtime.Value {
	once_Data_Function_const__3422218083.Do(func() {
		cache_Data_Function_const__3422218083 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Int(Call_Data_Function_const__3422218083(a_0_box.IntVal, v_1_box))
})
	})
	return cache_Data_Function_const__3422218083
}

var cache_Data_Function_const__657731907 gopurs_runtime.Value
var once_Data_Function_const__657731907 sync.Once
func Get_Data_Function_const__657731907() gopurs_runtime.Value {
	once_Data_Function_const__657731907.Do(func() {
		cache_Data_Function_const__657731907 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(Call_Data_Function_const__657731907(a_0_box.StrVal(), v_1_box))
})
	})
	return cache_Data_Function_const__657731907
}

var cache_Data_Function_applyN gopurs_runtime.Value
var once_Data_Function_applyN sync.Once
func Get_Data_Function_applyN() gopurs_runtime.Value {
	once_Data_Function_applyN.Do(func() {
		cache_Data_Function_applyN = gopurs_runtime.Func(func(f_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_applyN(f_0_box)
})
	})
	return cache_Data_Function_applyN
}

var cache_Data_Function_applyFlipped gopurs_runtime.Value
var once_Data_Function_applyFlipped sync.Once
func Get_Data_Function_applyFlipped() gopurs_runtime.Value {
	once_Data_Function_applyFlipped.Do(func() {
		cache_Data_Function_applyFlipped = gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_applyFlipped(x_0_box, f_1_box)
})
	})
	return cache_Data_Function_applyFlipped
}

var cache_Data_Function_apply gopurs_runtime.Value
var once_Data_Function_apply sync.Once
func Get_Data_Function_apply() gopurs_runtime.Value {
	once_Data_Function_apply.Do(func() {
		cache_Data_Function_apply = gopurs_runtime.Func2(func(f_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_apply(f_0_box, x_1_box)
})
	})
	return cache_Data_Function_apply
}

func Call_Data_Function_on(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(f_0, gopurs_runtime.Apply(g_1, x_2), gopurs_runtime.Apply(g_1, y_3))
}

func Call_Data_Function_on__8567874(f_unused_0_loop gopurs_runtime.Value, g_unused_1_loop gopurs_runtime.Value, x_2_loop struct{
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
}, y_3_loop struct{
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
}) bool {
on__8567874:
for {
if false { continue on__8567874 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var g_unused_1 gopurs_runtime.Value = g_unused_1_loop
_ = g_unused_1
var x_2 struct{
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
} = x_2_loop
_ = x_2
var y_3 struct{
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
} = y_3_loop
_ = y_3
__callback_fn_0 := Get_PureScript_Backend_Optimizer_Convert_patternPatCase()
_ = __callback_fn_0
__callback_arg_1 := x_2
_ = __callback_arg_1
__callback_fn_2 := Get_PureScript_Backend_Optimizer_Convert_patternPatCase()
_ = __callback_fn_2
__callback_arg_3 := y_3
_ = __callback_arg_3
return (gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_Convert_eq15(), func(__native_callback func(struct{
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
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_9, gopurs_runtime.Int(orig.column), func() gopurs_runtime.Value {
				orig := orig.pattern
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_10, orig.patternCase, func() gopurs_runtime.Value {
					arr := orig.subterms
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_11, orig.accessor, orig.pattern)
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
}) gopurs_runtime.Value](__callback_fn_0)), func(__native_callback func(struct{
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
return __native_callback(__callback_arg_3)
} else {

}
return gopurs_runtime.Apply(__callback_fn_2, func() gopurs_runtime.Value {
				orig := __callback_arg_3
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_9, gopurs_runtime.Int(orig.column), func() gopurs_runtime.Value {
				orig := orig.pattern
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_10, orig.patternCase, func() gopurs_runtime.Value {
					arr := orig.subterms
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_11, orig.accessor, orig.pattern)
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
}) gopurs_runtime.Value](__callback_fn_2))).IntVal) != (0)
}
}

func Call_Data_Function_on__1478238961(f_unused_0_loop gopurs_runtime.Value, g_1_loop gopurs_runtime.Value, x_2_loop struct{
	bindings []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]
	recursive bool
/*gopurs:record-v1:2:00620069006e00640069006e00670073,007200650063007500720073006900760065*/
}, y_3_loop struct{
	bindings []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]
	recursive bool
/*gopurs:record-v1:2:00620069006e00640069006e00670073,007200650063007500720073006900760065*/
}) bool {
on__1478238961:
for {
if false { continue on__1478238961 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var g_1 gopurs_runtime.Value = g_1_loop
_ = g_1
var x_2 struct{
	bindings []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]
	recursive bool
/*gopurs:record-v1:2:00620069006e00640069006e00670073,007200650063007500720073006900760065*/
} = x_2_loop
_ = x_2
var y_3 struct{
	bindings []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]
	recursive bool
/*gopurs:record-v1:2:00620069006e00640069006e00670073,007200650063007500720073006900760065*/
} = y_3_loop
_ = y_3
__callback_fn_0 := g_1
_ = __callback_fn_0
__callback_arg_1 := x_2
_ = __callback_arg_1
__callback_fn_2 := g_1
_ = __callback_fn_2
__callback_arg_3 := y_3
_ = __callback_arg_3
return (gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_Convert_conj1(), gopurs_runtime.Bool((func(__native_callback func(struct{
	bindings []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]
	recursive bool
/*gopurs:record-v1:2:00620069006e00640069006e00670073,007200650063007500720073006900760065*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_12, func() gopurs_runtime.Value {
					arr := orig.bindings
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_1444617818_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Bool(orig.recursive))
				}())
}(gopurs_runtime.FunctionData[func(struct{
	bindings []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]
	recursive bool
/*gopurs:record-v1:2:00620069006e00640069006e00670073,007200650063007500720073006900760065*/
}) gopurs_runtime.Value](__callback_fn_0)).IntVal) != (0)), gopurs_runtime.Bool((func(__native_callback func(struct{
	bindings []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]
	recursive bool
/*gopurs:record-v1:2:00620069006e00640069006e00670073,007200650063007500720073006900760065*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_3)
} else {

}
return gopurs_runtime.Apply(__callback_fn_2, func() gopurs_runtime.Value {
				orig := __callback_arg_3
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_12, func() gopurs_runtime.Value {
					arr := orig.bindings
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_1444617818_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Bool(orig.recursive))
				}())
}(gopurs_runtime.FunctionData[func(struct{
	bindings []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]
	recursive bool
/*gopurs:record-v1:2:00620069006e00640069006e00670073,007200650063007500720073006900760065*/
}) gopurs_runtime.Value](__callback_fn_2)).IntVal) != (0))).IntVal) != (0)
}
}

func Call_Data_Function_flip(f_0 gopurs_runtime.Value, b_1 gopurs_runtime.Value, a_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(f_0, a_2, b_1)
}

func Call_Data_Function_flip__3074212425(f_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__3074212425:
for {
if false { continue flip__3074212425 }
var f_0 gopurs_runtime.Value = f_0_loop
_ = f_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(f_0, a_2, b_1)
}
}

func Call_Data_Function_flip__1488717417(f_0_loop gopurs_runtime.Value, b_1_loop []gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 bool} {
flip__1488717417:
for {
if false { continue flip__1488717417 }
var f_0 gopurs_runtime.Value = f_0_loop
_ = f_0
var b_1 []gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply2(f_0, a_2, gopurs_runtime.Array(b_1))
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_flip__1501157206(f_unused_0_loop gopurs_runtime.Value, b_1_loop *Constructor_Data_Time_Time, a_2_loop *Constructor_Data_Date_Date) *Constructor_Data_DateTime_DateTime {
flip__1501157206:
for {
if false { continue flip__1501157206 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 *Constructor_Data_Time_Time = b_1_loop
_ = b_1
var a_2 *Constructor_Data_Date_Date = a_2_loop
_ = a_2
return gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](gopurs_runtime.Apply2(Get_Data_DateTime_DateTime(), gopurs_runtime.Value{Type: 9, IntVal: 745776346, UnsafePtr: unsafe.Pointer(a_2)}, gopurs_runtime.Value{Type: 9, IntVal: 922918650, UnsafePtr: unsafe.Pointer(b_1)}))
}
}

func Call_Data_Function_flip__2508043272(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
flip__2508043272:
for {
if false { continue flip__2508043272 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply3(Get_Control_Bind_bind(), Get_Data_Either_bindEither(), a_2, b_1)
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Data_Function_flip__4080147240(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
flip__4080147240:
for {
if false { continue flip__4080147240 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3887487416_2748095225(Rebox_Data_Function_2748095225_3887487416(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_Maybe_bindMaybe()))))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(a_2)}, b_1)
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_flip__1360816168(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
flip__1360816168:
for {
if false { continue flip__1360816168 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3887487416_2748095225(Rebox_Data_Function_2748095225_3887487416(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_Maybe_bindMaybe()))))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(a_2)}, b_1)
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_flip__95728040(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop *Constructor_Data_Maybe_Just[*Constructor_Data_Date_Date]) struct{V0 gopurs_runtime.Value; V1 bool} {
flip__95728040:
for {
if false { continue flip__95728040 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 *Constructor_Data_Maybe_Just[*Constructor_Data_Date_Date] = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3887487416_2748095225(Rebox_Data_Function_2748095225_3887487416(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_Maybe_bindMaybe()))))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2280409795_3094389156(a_2))}, b_1)
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_flip__973023976(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop *Constructor_Data_Maybe_Just[bool]) struct{V0 gopurs_runtime.Value; V1 bool} {
flip__973023976:
for {
if false { continue flip__973023976 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 *Constructor_Data_Maybe_Just[bool] = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3887487416_2748095225(Rebox_Data_Function_2748095225_3887487416(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_Maybe_bindMaybe()))))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_1044698560_3094389156(a_2))}, b_1)
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_flip__2569488616(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop *Constructor_Data_Maybe_Just[float64]) struct{V0 gopurs_runtime.Value; V1 bool} {
flip__2569488616:
for {
if false { continue flip__2569488616 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 *Constructor_Data_Maybe_Just[float64] = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3887487416_2748095225(Rebox_Data_Function_2748095225_3887487416(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_Maybe_bindMaybe()))))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3240988860_3094389156(a_2))}, b_1)
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_flip__3531347624(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop *Constructor_Data_Maybe_Just[string]) struct{V0 gopurs_runtime.Value; V1 bool} {
flip__3531347624:
for {
if false { continue flip__3531347624 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 *Constructor_Data_Maybe_Just[string] = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3887487416_2748095225(Rebox_Data_Function_2748095225_3887487416(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_Maybe_bindMaybe()))))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_742090555_3094389156(a_2))}, b_1)
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_flip__1515853032(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop *Constructor_Data_Maybe_Just[string]) struct{V0 gopurs_runtime.Value; V1 bool} {
flip__1515853032:
for {
if false { continue flip__1515853032 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 *Constructor_Data_Maybe_Just[string] = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3887487416_2748095225(Rebox_Data_Function_2748095225_3887487416(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_Maybe_bindMaybe()))))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_742090555_3094389156(a_2))}, b_1)
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_flip__597192061(f_unused_0_loop gopurs_runtime.Value, b_1_loop string, a_2_loop *Constructor_Data_Maybe_Just[string]) gopurs_runtime.Value {
flip__597192061:
for {
if false { continue flip__597192061 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 string = b_1_loop
_ = b_1
var a_2 *Constructor_Data_Maybe_Just[string] = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(Get_PureScript_CST_Types_TokUpperName(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_742090555_3094389156(a_2))}, gopurs_runtime.Str(b_1))
}
}

func Call_Data_Function_flip__4110773179(f_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop *Constructor_Data_Tuple_Tuple[struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}, gopurs_runtime.Value]) struct{V0 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V1 gopurs_runtime.Value} {
flip__4110773179:
for {
if false { continue flip__4110773179 }
var f_0 gopurs_runtime.Value = f_0_loop
_ = f_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 *Constructor_Data_Tuple_Tuple[struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}, gopurs_runtime.Value] = a_2_loop
_ = a_2
return func() struct{V0 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V1 gopurs_runtime.Value} {
				_v := gopurs_runtime.Apply2(f_0, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_354384673_138441832(a_2))}, b_1)
				return struct{V0 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V1 gopurs_runtime.Value}{V0: func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}(), V1: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1}
			}()
}
}

func Call_Data_Function_flip__1753236854(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__1753236854:
for {
if false { continue flip__1753236854 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()))}, a_2, b_1)
}
}

func Call_Data_Function_flip__3955654806(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__3955654806:
for {
if false { continue flip__3955654806 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()))}, a_2, b_1)
}
}

func Call_Data_Function_flip__507881383(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__507881383:
for {
if false { continue flip__507881383 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, a_2, b_1)
}
}

func Call_Data_Function_flip__1613761972(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__1613761972:
for {
if false { continue flip__1613761972 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply3(Get_Control_Bind_bind(), Get_Control_Bind_bindFn(), a_2, b_1)
}
}

func Call_Data_Function_flip__2589296950(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__2589296950:
for {
if false { continue flip__2589296950 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply3(Get_Control_Bind_bind(), Get_Control_Bind_bindFn(), a_2, b_1)
}
}

func Call_Data_Function_flip__1379728007(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__1379728007:
for {
if false { continue flip__1379728007 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_Monomorphize_collectTypesFromExpr(), a_2, b_1)
}
}

func Call_Data_Function_flip__1682144932(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__1682144932:
for {
if false { continue flip__1682144932 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_Syntax_Accessor__537248792(), a_2, b_1)
}
}

func Call_Data_Function_flip__1196634249(f_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__1196634249:
for {
if false { continue flip__1196634249 }
var f_0 gopurs_runtime.Value = f_0_loop
_ = f_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(f_0, a_2, b_1)
}
}

func Call_Data_Function_flip__3146631817(f_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__3146631817:
for {
if false { continue flip__3146631817 }
var f_0 gopurs_runtime.Value = f_0_loop
_ = f_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(f_0, a_2, b_1)
}
}

func Call_Data_Function_flip__3094129929(f_0_loop gopurs_runtime.Value, b_1_loop []gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__3094129929:
for {
if false { continue flip__3094129929 }
var f_0 gopurs_runtime.Value = f_0_loop
_ = f_0
var b_1 []gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(f_0, a_2, gopurs_runtime.Array(b_1))
}
}

func Call_Data_Function_flip__982304069(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []gopurs_runtime.Value) []struct{
	mangledId string
	newBind *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	specKey string
/*gopurs:record-v1:3:006d0061006e0067006c0065006400490064,006e0065007700420069006e0064,0073007000650063004b00650079*/
} {
flip__982304069:
for {
if false { continue flip__982304069 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []gopurs_runtime.Value = a_2_loop
_ = a_2
return func() []struct{
	mangledId string
	newBind *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	specKey string
/*gopurs:record-v1:3:006d0061006e0067006c0065006400490064,006e0065007700420069006e0064,0073007000650063004b00650079*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, gopurs_runtime.Array(a_2), b_1))
					unboxed := make([]struct{
	mangledId string
	newBind *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	specKey string
/*gopurs:record-v1:3:006d0061006e0067006c0065006400490064,006e0065007700420069006e0064,0073007000650063004b00650079*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	mangledId string
	newBind *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	specKey string
/*gopurs:record-v1:3:006d0061006e0067006c0065006400490064,006e0065007700420069006e0064,0073007000650063004b00650079*/
} {
					orig := v
					_ = orig
					clone := struct{
	mangledId string
	newBind *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	specKey string
/*gopurs:record-v1:3:006d0061006e0067006c0065006400490064,006e0065007700420069006e0064,0073007000650063004b00650079*/
}{}
					clone.mangledId = gopurs_runtime.RecordGet(orig, "mangledId").StrVal()
					clone.newBind = Rebox_Data_Function_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "newBind")))
					clone.specKey = gopurs_runtime.RecordGet(orig, "specKey").StrVal()
					return clone
				}() }
					return unboxed
				}()
}
}

func Call_Data_Function_flip__4199581189(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []*Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]]) []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
flip__4199581189:
for {
if false { continue flip__4199581189 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []*Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]] = a_2_loop
_ = a_2
return func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_157836118_3094389156(v))} }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
}
}

func Call_Data_Function_flip__1691241029(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []*Constructor_Data_Maybe_Just[struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}]) []struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
} {
flip__1691241029:
for {
if false { continue flip__1691241029 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []*Constructor_Data_Maybe_Just[struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}] = a_2_loop
_ = a_2
return func() []struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_1015660594_3094389156(v))} }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
					unboxed := make([]struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}{}
					clone.classDecls = func() []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "classDecls"))
					unboxed := make([]struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					orig := v
					_ = orig
					clone := struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}{}
					clone.methods = func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "methods"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}()
					clone.comments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "comments"))
					clone.dataDecls = func() []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "dataDecls"))
					unboxed := make([]struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					orig := v
					_ = orig
					clone := struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}{}
					clone.constructors = func() []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "constructors"))
					unboxed := make([]struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					orig := v
					_ = orig
					clone := struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}{}
					clone.fields = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "fields"))
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					return clone
				}() }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}()
					clone.decls = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "decls"))
					clone.exports = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "exports"))
					clone.foreign = gopurs_runtime.RecordGet(orig, "foreign")
					clone.imports = func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "imports"))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.reExports = func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "reExports"))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport, len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport](v) }
					return unboxed
				}()
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					return clone
				}() }
					return unboxed
				}()
}
}

func Call_Data_Function_flip__2348616581(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]) []gopurs_runtime.Value {
flip__2348616581:
for {
if false { continue flip__2348616581 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64] = a_2_loop
_ = a_2
return gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3415943795_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
}
}

func Call_Data_Function_flip__4077085157(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]]) []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
flip__4077085157:
for {
if false { continue flip__4077085157 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]] = a_2_loop
_ = a_2
return func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_1775844954_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
}
}

func Call_Data_Function_flip__1958825093(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []*Constructor_Data_Tuple_Tuple[int64, int64]) []int64 {
flip__1958825093:
for {
if false { continue flip__1958825093 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []*Constructor_Data_Tuple_Tuple[int64, int64] = a_2_loop
_ = a_2
return gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3363075976_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
}
}

func Call_Data_Function_flip__2676110245(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) []gopurs_runtime.Value {
flip__2676110245:
for {
if false { continue flip__2676110245 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] = a_2_loop
_ = a_2
return gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
}
}

func Call_Data_Function_flip__4157103909(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
flip__4157103909:
for {
if false { continue flip__4157103909 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] = a_2_loop
_ = a_2
return func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
}
}

func Call_Data_Function_flip__792740165(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []*Constructor_Data_Tuple_Tuple[string, struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
}]) []gopurs_runtime.Value {
flip__792740165:
for {
if false { continue flip__792740165 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []*Constructor_Data_Tuple_Tuple[string, struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
}] = a_2_loop
_ = a_2
return gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2547512315_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
}
}

func Call_Data_Function_flip__823522533(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []*Constructor_Data_Tuple_Tuple[string, struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
}]) []gopurs_runtime.Value {
flip__823522533:
for {
if false { continue flip__823522533 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []*Constructor_Data_Tuple_Tuple[string, struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
}] = a_2_loop
_ = a_2
return gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2547512315_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
}
}

func Call_Data_Function_flip__1756591397(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []gopurs_runtime.Value) []gopurs_runtime.Value {
flip__1756591397:
for {
if false { continue flip__1756591397 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, gopurs_runtime.Array(a_2), b_1))
}
}

func Call_Data_Function_flip__1520962778(f_unused_0_loop gopurs_runtime.Value, b_unused_1_loop gopurs_runtime.Value, a_2_loop []gopurs_runtime.Value) []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
flip__1520962778:
for {
if false { continue flip__1520962778 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_unused_1 gopurs_runtime.Value = b_unused_1_loop
_ = b_unused_1
var a_2 []gopurs_runtime.Value = a_2_loop
_ = a_2
return func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, gopurs_runtime.Array(a_2), Get_PureScript_Backend_Optimizer_CoreFn_BindingGroups_bindings()))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
}
}

func Call_Data_Function_flip__2516094437(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []gopurs_runtime.Value) []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
flip__2516094437:
for {
if false { continue flip__2516094437 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []gopurs_runtime.Value = a_2_loop
_ = a_2
return func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, gopurs_runtime.Array(a_2), b_1))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
}
}

func Call_Data_Function_flip__480690133(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []gopurs_runtime.Value) []string {
flip__480690133:
for {
if false { continue flip__480690133 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.UnboxStringArray(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, gopurs_runtime.Array(a_2), b_1))
}
}

func Call_Data_Function_flip__1047780357(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) []gopurs_runtime.Value {
flip__1047780357:
for {
if false { continue flip__1047780357 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] = a_2_loop
_ = a_2
return gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_883869363_572372382(v))} }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
}
}

func Call_Data_Function_flip__3376467493(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) []int64 {
flip__3376467493:
for {
if false { continue flip__3376467493 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] = a_2_loop
_ = a_2
return gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
}
}

func Call_Data_Function_flip__3823980661(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []gopurs_runtime.Value) []gopurs_runtime.Value {
flip__3823980661:
for {
if false { continue flip__3823980661 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, gopurs_runtime.Array(a_2), b_1))
}
}

func Call_Data_Function_flip__1753531605(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []gopurs_runtime.Value) []gopurs_runtime.Value {
flip__1753531605:
for {
if false { continue flip__1753531605 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, gopurs_runtime.Array(a_2), b_1))
}
}

func Call_Data_Function_flip__2601273630(f_unused_0_loop gopurs_runtime.Value, b_unused_1_loop gopurs_runtime.Value, a_2_loop [][]*Constructor_Data_Tuple_Tuple[string, int64]) []*Constructor_Data_Tuple_Tuple[string, int64] {
flip__2601273630:
for {
if false { continue flip__2601273630 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_unused_1 gopurs_runtime.Value = b_unused_1_loop
_ = b_unused_1
var a_2 [][]*Constructor_Data_Tuple_Tuple[string, int64] = a_2_loop
_ = a_2
return func() []*Constructor_Data_Tuple_Tuple[string, int64] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
					arr := v
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_1830029836_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}() }
					return gopurs_runtime.Array(boxed)
				}(), Get_PureScript_Backend_Optimizer_CoreFn_BindingGroups_identity()))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, int64], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_1830029836(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
}
}

func Call_Data_Function_flip__3874786885(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []int64) []gopurs_runtime.Value {
flip__3874786885:
for {
if false { continue flip__3874786885 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []int64 = a_2_loop
_ = a_2
return gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, gopurs_runtime.IntArray(a_2), b_1))
}
}

func Call_Data_Function_flip__4227093013(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
}) []bool {
flip__4227093013:
for {
if false { continue flip__4227093013 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
} = a_2_loop
_ = a_2
return func() []bool {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_13, func() gopurs_runtime.Value {
				orig := orig.analysis
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_14, func() gopurs_runtime.Value {
				orig := orig.role
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_15, gopurs_runtime.Bool(orig.isLoop), gopurs_runtime.Array(orig.joins))
				}(), orig.tailCalls, orig.usages)
				}(), gopurs_runtime.Int(orig.arity), orig.ref)
				}() }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
					unboxed := make([]bool, len(arr))
					for i, v := range arr { unboxed[i] = (v.IntVal) != (0) }
					return unboxed
				}()
}
}

func Call_Data_Function_flip__129016805(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []string) []int64 {
flip__129016805:
for {
if false { continue flip__129016805 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []string = a_2_loop
_ = a_2
return gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
}
}

func Call_Data_Function_flip__3281631333(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop []string) []string {
flip__3281631333:
for {
if false { continue flip__3281631333 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 []string = a_2_loop
_ = a_2
return gopurs_runtime.UnboxStringArray(gopurs_runtime.Apply3(Get_Control_Bind_bind(), gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Control_Bind_bindArray()))}, func() gopurs_runtime.Value {
					arr := a_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}(), b_1))
}
}

func Call_Data_Function_flip__2578968033(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
flip__2578968033:
for {
if false { continue flip__2578968033 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_CoreFn_Usage_evalStateT(), a_2, b_1)
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Data_Function_flip__1804053480(f_unused_0_loop gopurs_runtime.Value, b_1_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value], a_2_loop gopurs_runtime.Value, __eta_norm_0_3_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 bool} {
flip__1804053480:
for {
if false { continue flip__1804053480 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
var __eta_norm_0_3 gopurs_runtime.Value = __eta_norm_0_3_loop
_ = __eta_norm_0_3
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply3(Get_PureScript_Backend_Optimizer_Convert_foldl(), a_2, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(b_1)}, __eta_norm_0_3)
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_flip__379318895(f_unused_0_loop gopurs_runtime.Value, b_1_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]], a_2_loop gopurs_runtime.Value) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
flip__379318895:
for {
if false { continue flip__379318895 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply2(Get_Data_Interval_Duration_Iso_foldMap(), a_2, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2442833393_849153993(b_1))}))
}
}

func Call_Data_Function_flip__4225404111(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__4225404111:
for {
if false { continue flip__4225404111 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply4(Get_Data_TraversableWithIndex_traverseWithIndex(), gopurs_runtime.Value{Type: 9, IntVal: 2078610234, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2955889203_1812164904(Rebox_Data_Function_1812164904_2955889203(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_TraversableWithIndex_traversableWithIndexArray()))))}, Get_Control_Applicative_applicativeFn(), a_2, b_1)
}
}

func Call_Data_Function_flip__545066671(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__545066671:
for {
if false { continue flip__545066671 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply4(Get_Data_TraversableWithIndex_traverseWithIndex(), gopurs_runtime.Value{Type: 9, IntVal: 2078610234, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2955889203_1812164904(Rebox_Data_Function_1812164904_2955889203(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_TraversableWithIndex_traversableWithIndexArray()))))}, Get_Control_Applicative_applicativeFn(), a_2, b_1)
}
}

func Call_Data_Function_flip__650029772(f_unused_0_loop gopurs_runtime.Value, b_1_loop int64, a_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
flip__650029772:
for {
if false { continue flip__650029772 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 int64 = b_1_loop
_ = b_1
var a_2 gopurs_runtime.Value = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(Get_Node_Stream_Aff_tailRecM(), a_2, gopurs_runtime.Int(b_1))
}
}

func Call_Data_Function_flip__4076254937(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop int64) gopurs_runtime.Value {
flip__4076254937:
for {
if false { continue flip__4076254937 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 int64 = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(Get_Data_Argonaut_JCursor_JIndex(), gopurs_runtime.Int(a_2), b_1)
}
}

func Call_Data_Function_flip__1483642665(f_0_loop gopurs_runtime.Value, b_1_loop *Constructor_Data_Date_Date, a_2_loop int64) struct{V0 gopurs_runtime.Value; V1 bool} {
flip__1483642665:
for {
if false { continue flip__1483642665 }
var f_0 gopurs_runtime.Value = f_0_loop
_ = f_0
var b_1 *Constructor_Data_Date_Date = b_1_loop
_ = b_1
var a_2 int64 = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply2(f_0, gopurs_runtime.Int(a_2), gopurs_runtime.Value{Type: 9, IntVal: 745776346, UnsafePtr: unsafe.Pointer(b_1)})
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_flip__995893989(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop int64) gopurs_runtime.Value {
flip__995893989:
for {
if false { continue flip__995893989 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 int64 = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_Builder_insert5(), gopurs_runtime.Int(a_2), b_1)
}
}

func Call_Data_Function_flip__3697843899(f_0_loop gopurs_runtime.Value, b_1_loop int64, a_2_loop int64) int64 {
flip__3697843899:
for {
if false { continue flip__3697843899 }
var f_0 gopurs_runtime.Value = f_0_loop
_ = f_0
var b_1 int64 = b_1_loop
_ = b_1
var a_2 int64 = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(f_0, gopurs_runtime.Int(a_2), gopurs_runtime.Int(b_1)).IntVal
}
}

func Call_Data_Function_flip__2725910007(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop struct{
	currentModule string
	directives gopurs_runtime.Value
	evalExternRef gopurs_runtime.Value
	evalExternSpine gopurs_runtime.Value
	instantiateNeutral gopurs_runtime.Value
	locals gopurs_runtime.Value
	localsSize int64
	lookupDirective gopurs_runtime.Value
/*gopurs:record-v1:8:00630075007200720065006e0074004d006f00640075006c0065,0064006900720065006300740069007600650073,006500760061006c00450078007400650072006e005200650066,006500760061006c00450078007400650072006e005300700069006e0065,0069006e007300740061006e00740069006100740065004e00650075007400720061006c,006c006f00630061006c0073,006c006f00630061006c007300530069007a0065,006c006f006f006b00750070004400690072006500630074006900760065*/
}) gopurs_runtime.Value {
flip__2725910007:
for {
if false { continue flip__2725910007 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 struct{
	currentModule string
	directives gopurs_runtime.Value
	evalExternRef gopurs_runtime.Value
	evalExternSpine gopurs_runtime.Value
	instantiateNeutral gopurs_runtime.Value
	locals gopurs_runtime.Value
	localsSize int64
	lookupDirective gopurs_runtime.Value
/*gopurs:record-v1:8:00630075007200720065006e0074004d006f00640075006c0065,0064006900720065006300740069007600650073,006500760061006c00450078007400650072006e005200650066,006500760061006c00450078007400650072006e005300700069006e0065,0069006e007300740061006e00740069006100740065004e00650075007400720061006c,006c006f00630061006c0073,006c006f00630061006c007300530069007a0065,006c006f006f006b00750070004400690072006500630074006900760065*/
} = a_2_loop
_ = a_2
__callback_fn_0 := Get_PureScript_Backend_Optimizer_Semantics_eval()
_ = __callback_fn_0
__callback_arg_1 := gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_Semantics_Eval[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_Semantics_evalBackendExpr())
_ = __callback_arg_1
__callback_arg_2 := a_2
_ = __callback_arg_2
__callback_arg_3 := b_1
_ = __callback_arg_3
return func(__native_callback func(*Constructor_PureScript_Backend_Optimizer_Semantics_Eval[gopurs_runtime.Value], struct{
	currentModule string
	directives gopurs_runtime.Value
	evalExternRef gopurs_runtime.Value
	evalExternSpine gopurs_runtime.Value
	instantiateNeutral gopurs_runtime.Value
	locals gopurs_runtime.Value
	localsSize int64
	lookupDirective gopurs_runtime.Value
/*gopurs:record-v1:8:00630075007200720065006e0074004d006f00640075006c0065,0064006900720065006300740069007600650073,006500760061006c00450078007400650072006e005200650066,006500760061006c00450078007400650072006e005300700069006e0065,0069006e007300740061006e00740069006100740065004e00650075007400720061006c,006c006f00630061006c0073,006c006f00630061006c007300530069007a0065,006c006f006f006b00750070004400690072006500630074006900760065*/
}, gopurs_runtime.Value) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2, __callback_arg_3)
} else {

}
return gopurs_runtime.Apply3(__callback_fn_0, gopurs_runtime.Value{Type: 9, IntVal: 3025767615, UnsafePtr: unsafe.Pointer(__callback_arg_1)}, func() gopurs_runtime.Value {
				orig := __callback_arg_2
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"currentModule", "directives", "evalExternRef", "evalExternSpine", "instantiateNeutral", "locals", "localsSize", "lookupDirective"}, []gopurs_runtime.Value{gopurs_runtime.Str(orig.currentModule), orig.directives, orig.evalExternRef, orig.evalExternSpine, orig.instantiateNeutral, orig.locals, gopurs_runtime.Int(orig.localsSize), orig.lookupDirective})
				}(), __callback_arg_3)
}(gopurs_runtime.FunctionData[func(*Constructor_PureScript_Backend_Optimizer_Semantics_Eval[gopurs_runtime.Value], struct{
	currentModule string
	directives gopurs_runtime.Value
	evalExternRef gopurs_runtime.Value
	evalExternSpine gopurs_runtime.Value
	instantiateNeutral gopurs_runtime.Value
	locals gopurs_runtime.Value
	localsSize int64
	lookupDirective gopurs_runtime.Value
/*gopurs:record-v1:8:00630075007200720065006e0074004d006f00640075006c0065,0064006900720065006300740069007600650073,006500760061006c00450078007400650072006e005200650066,006500760061006c00450078007400650072006e005300700069006e0065,0069006e007300740061006e00740069006100740065004e00650075007400720061006c,006c006f00630061006c0073,006c006f00630061006c007300530069007a0065,006c006f006f006b00750070004400690072006500630074006900760065*/
}, gopurs_runtime.Value) gopurs_runtime.Value](__callback_fn_0))
}
}

func Call_Data_Function_flip__1467985397(f_unused_0_loop gopurs_runtime.Value, b_unused_1_loop uint32, a_2_loop struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}) struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value} {
flip__1467985397:
for {
if false { continue flip__1467985397 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_unused_1 uint32 = b_unused_1_loop
_ = b_unused_1
var a_2 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} = a_2_loop
_ = a_2
__callback_fn_0 := Get_Data_Tuple_Tuple__290851722()
_ = __callback_fn_0
__callback_arg_1 := a_2
_ = __callback_arg_1
__callback_arg_2 := uint32(uint32(Get_PureScript_CST_Types_Infix().IntVal))
_ = __callback_arg_2
return func() struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value} {
				_v := func(__native_callback func(struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, uint32) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), gopurs_runtime.Value{Type: 9, IntVal: int64(__callback_arg_2), UnsafePtr: nil})
}(gopurs_runtime.FunctionData[func(struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, uint32) gopurs_runtime.Value](__callback_fn_0))
				return struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value}{V0: func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}(), V1: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1}
			}()
}
}

func Call_Data_Function_flip__4084059897(f_unused_0_loop gopurs_runtime.Value, b_unused_1_loop uint32, a_2_loop struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}) struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value} {
flip__4084059897:
for {
if false { continue flip__4084059897 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_unused_1 uint32 = b_unused_1_loop
_ = b_unused_1
var a_2 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} = a_2_loop
_ = a_2
__callback_fn_0 := Get_Data_Tuple_Tuple__3880795782()
_ = __callback_fn_0
__callback_arg_1 := a_2
_ = __callback_arg_1
__callback_arg_2 := uint32(uint32(Get_PureScript_CST_Types_Infixl().IntVal))
_ = __callback_arg_2
return func() struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value} {
				_v := func(__native_callback func(struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, uint32) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), gopurs_runtime.Value{Type: 9, IntVal: int64(__callback_arg_2), UnsafePtr: nil})
}(gopurs_runtime.FunctionData[func(struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, uint32) gopurs_runtime.Value](__callback_fn_0))
				return struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value}{V0: func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}(), V1: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1}
			}()
}
}

func Call_Data_Function_flip__3775698215(f_unused_0_loop gopurs_runtime.Value, b_unused_1_loop uint32, a_2_loop struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}) struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value} {
flip__3775698215:
for {
if false { continue flip__3775698215 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_unused_1 uint32 = b_unused_1_loop
_ = b_unused_1
var a_2 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} = a_2_loop
_ = a_2
__callback_fn_0 := Get_Data_Tuple_Tuple__1902220376()
_ = __callback_fn_0
__callback_arg_1 := a_2
_ = __callback_arg_1
__callback_arg_2 := uint32(uint32(Get_PureScript_CST_Types_Infixr().IntVal))
_ = __callback_arg_2
return func() struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value} {
				_v := func(__native_callback func(struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, uint32) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), gopurs_runtime.Value{Type: 9, IntVal: int64(__callback_arg_2), UnsafePtr: nil})
}(gopurs_runtime.FunctionData[func(struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, uint32) gopurs_runtime.Value](__callback_fn_0))
				return struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value}{V0: func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}(), V1: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1}
			}()
}
}

func Call_Data_Function_flip__1160857475(f_unused_0_loop gopurs_runtime.Value, b_unused_1_loop uint32, a_2_loop struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}) struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value} {
flip__1160857475:
for {
if false { continue flip__1160857475 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_unused_1 uint32 = b_unused_1_loop
_ = b_unused_1
var a_2 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} = a_2_loop
_ = a_2
__callback_fn_0 := Get_Data_Tuple_Tuple__3779842396()
_ = __callback_fn_0
__callback_arg_1 := a_2
_ = __callback_arg_1
__callback_arg_2 := uint32(uint32(Get_PureScript_CST_Types_Nominal().IntVal))
_ = __callback_arg_2
return func() struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value} {
				_v := func(__native_callback func(struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, uint32) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), gopurs_runtime.Value{Type: 9, IntVal: int64(__callback_arg_2), UnsafePtr: nil})
}(gopurs_runtime.FunctionData[func(struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, uint32) gopurs_runtime.Value](__callback_fn_0))
				return struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value}{V0: func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}(), V1: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1}
			}()
}
}

func Call_Data_Function_flip__1059491460(f_unused_0_loop gopurs_runtime.Value, b_unused_1_loop uint32, a_2_loop struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}) struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value} {
flip__1059491460:
for {
if false { continue flip__1059491460 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_unused_1 uint32 = b_unused_1_loop
_ = b_unused_1
var a_2 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} = a_2_loop
_ = a_2
__callback_fn_0 := Get_Data_Tuple_Tuple__3009903515()
_ = __callback_fn_0
__callback_arg_1 := a_2
_ = __callback_arg_1
__callback_arg_2 := uint32(uint32(Get_PureScript_CST_Types_Phantom().IntVal))
_ = __callback_arg_2
return func() struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value} {
				_v := func(__native_callback func(struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, uint32) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), gopurs_runtime.Value{Type: 9, IntVal: int64(__callback_arg_2), UnsafePtr: nil})
}(gopurs_runtime.FunctionData[func(struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, uint32) gopurs_runtime.Value](__callback_fn_0))
				return struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value}{V0: func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}(), V1: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1}
			}()
}
}

func Call_Data_Function_flip__3686563369(f_unused_0_loop gopurs_runtime.Value, b_unused_1_loop uint32, a_2_loop struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}) struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value} {
flip__3686563369:
for {
if false { continue flip__3686563369 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_unused_1 uint32 = b_unused_1_loop
_ = b_unused_1
var a_2 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} = a_2_loop
_ = a_2
__callback_fn_0 := Get_Data_Tuple_Tuple__1837398774()
_ = __callback_fn_0
__callback_arg_1 := a_2
_ = __callback_arg_1
__callback_arg_2 := uint32(uint32(Get_PureScript_CST_Types_Representational().IntVal))
_ = __callback_arg_2
return func() struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value} {
				_v := func(__native_callback func(struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, uint32) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), gopurs_runtime.Value{Type: 9, IntVal: int64(__callback_arg_2), UnsafePtr: nil})
}(gopurs_runtime.FunctionData[func(struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, uint32) gopurs_runtime.Value](__callback_fn_0))
				return struct{V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}; V1 gopurs_runtime.Value}{V0: func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}(), V1: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1}
			}()
}
}

func Call_Data_Function_flip__959059364(f_unused_0_loop gopurs_runtime.Value, b_1_loop []gopurs_runtime.Value, a_2_loop struct{
	module *Constructor_Data_Maybe_Just[string]
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:3:006d006f00640075006c0065,006e0061006d0065,0074006f006b0065006e*/
}) gopurs_runtime.Value {
flip__959059364:
for {
if false { continue flip__959059364 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 []gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 struct{
	module *Constructor_Data_Maybe_Just[string]
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:3:006d006f00640075006c0065,006e0061006d0065,0074006f006b0065006e*/
} = a_2_loop
_ = a_2
__callback_fn_0 := Get_PureScript_CST_Types_BinderConstructor__1932930488()
_ = __callback_fn_0
__callback_arg_1 := a_2
_ = __callback_arg_1
__callback_arg_2 := b_1
_ = __callback_arg_2
return func(__native_callback func(struct{
	module *Constructor_Data_Maybe_Just[string]
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:3:006d006f00640075006c0065,006e0061006d0065,0074006f006b0065006e*/
}, []gopurs_runtime.Value) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_16, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_742090555_3094389156(orig.module))}, gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
				orig := orig.token
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_6, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_7, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}(), gopurs_runtime.Array(__callback_arg_2))
}(gopurs_runtime.FunctionData[func(struct{
	module *Constructor_Data_Maybe_Just[string]
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:3:006d006f00640075006c0065,006e0061006d0065,0074006f006b0065006e*/
}, []gopurs_runtime.Value) gopurs_runtime.Value](__callback_fn_0))
}
}

func Call_Data_Function_flip__1049000557(f_unused_0_loop gopurs_runtime.Value, b_1_loop []struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
}, a_2_loop struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}) bool {
flip__1049000557:
for {
if false { continue flip__1049000557 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 []struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
} = b_1_loop
_ = b_1
var a_2 struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
} = a_2_loop
_ = a_2
__callback_fn_0 := Get_PureScript_Backend_Optimizer_Codegen_Tco_isTailCalledIn()
_ = __callback_fn_0
__callback_arg_1 := a_2
_ = __callback_arg_1
__callback_arg_2 := b_1
_ = __callback_arg_2
return (func(__native_callback func(struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}, []struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_14, func() gopurs_runtime.Value {
				orig := orig.role
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_15, gopurs_runtime.Bool(orig.isLoop), gopurs_runtime.Array(orig.joins))
				}(), orig.tailCalls, orig.usages)
				}(), func() gopurs_runtime.Value {
					arr := __callback_arg_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_13, func() gopurs_runtime.Value {
				orig := orig.analysis
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_14, func() gopurs_runtime.Value {
				orig := orig.role
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_15, gopurs_runtime.Bool(orig.isLoop), gopurs_runtime.Array(orig.joins))
				}(), orig.tailCalls, orig.usages)
				}(), gopurs_runtime.Int(orig.arity), orig.ref)
				}() }
					return gopurs_runtime.Array(boxed)
				}())
}(gopurs_runtime.FunctionData[func(struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}, []struct{
	analysis struct{
	role struct{
	isLoop bool
	joins []gopurs_runtime.Value
/*gopurs:record-v1:2:00690073004c006f006f0070,006a006f0069006e0073*/
}
	tailCalls gopurs_runtime.Value
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006c0065,007400610069006c00430061006c006c0073,007500730061006700650073*/
}
	arity int64
	ref gopurs_runtime.Value
/*gopurs:record-v1:3:0061006e0061006c0079007300690073,00610072006900740079,007200650066*/
}) gopurs_runtime.Value](__callback_fn_0)).IntVal) != (0)
}
}

func Call_Data_Function_flip__1084851493(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop string) gopurs_runtime.Value {
flip__1084851493:
for {
if false { continue flip__1084851493 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 string = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(Get_Data_Argonaut_JCursor_JField(), gopurs_runtime.Str(a_2), b_1)
}
}

func Call_Data_Function_flip__3579249968(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop string) gopurs_runtime.Value {
flip__3579249968:
for {
if false { continue flip__3579249968 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 string = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_TypeSubstitution_go__delete(), gopurs_runtime.Str(a_2), b_1)
}
}

func Call_Data_Function_flip__263938071(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop string) struct{V0 gopurs_runtime.Value; V1 bool} {
flip__263938071:
for {
if false { continue flip__263938071 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 string = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_CoreFn_BindingGroups_lookup1(), gopurs_runtime.Str(a_2), b_1)
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_flip__3738481553(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop string) gopurs_runtime.Value {
flip__3738481553:
for {
if false { continue flip__3738481553 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 string = a_2_loop
_ = a_2
return gopurs_runtime.Apply3(Get_Data_Set_insert(), gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2406510097_4177771502(Rebox_Data_Function_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_PureScript_CST_Types_ordModuleName()))))}, gopurs_runtime.Str(a_2), b_1)
}
}

func Call_Data_Function_flip__2155295993(f_unused_0_loop gopurs_runtime.Value, b_1_loop gopurs_runtime.Value, a_2_loop string) bool {
flip__2155295993:
for {
if false { continue flip__2155295993 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var a_2 string = a_2_loop
_ = a_2
return (gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_TypeSubstitution_member2(), gopurs_runtime.Str(a_2), b_1).IntVal) != (0)
}
}

func Call_Data_Function_flip__245216652(f_unused_0_loop gopurs_runtime.Value, b_unused_1_loop gopurs_runtime.Value, a_2_loop string) gopurs_runtime.Value {
flip__245216652:
for {
if false { continue flip__245216652 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_unused_1 gopurs_runtime.Value = b_unused_1_loop
_ = b_unused_1
var a_2 string = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(Get_Node_FS_Sync_access_prime_(), gopurs_runtime.Str(a_2), Get_Node_FS_Constants_defaultAccessMode())
}
}

func Call_Data_Function_flip__3235449853(f_unused_0_loop gopurs_runtime.Value, b_1_loop []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], a_2_loop string) struct{V0 gopurs_runtime.Value; V1 bool} {
flip__3235449853:
for {
if false { continue flip__3235449853 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] = b_1_loop
_ = b_1
var a_2 string = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_Semantics_lookup2(), gopurs_runtime.Str(a_2), func() gopurs_runtime.Value {
					arr := b_1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_flip__172104012(f_unused_0_loop gopurs_runtime.Value, b_1_loop int64, a_2_loop string) gopurs_runtime.Value {
flip__172104012:
for {
if false { continue flip__172104012 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 int64 = b_1_loop
_ = b_1
var a_2 string = a_2_loop
_ = a_2
return gopurs_runtime.Apply2(Get_Data_Map_Internal_singleton(), gopurs_runtime.Str(a_2), gopurs_runtime.Int(b_1))
}
}

func Call_Data_Function_flip__2118734422(f_unused_0_loop gopurs_runtime.Value, b_1_loop int64, a_2_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value} {
flip__2118734422:
for {
if false { continue flip__2118734422 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var b_1 int64 = b_1_loop
_ = b_1
var a_2 string = a_2_loop
_ = a_2
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value} {
				_v := gopurs_runtime.Apply2(Get_Data_Tuple_Tuple__1140471689(), gopurs_runtime.Str(a_2), gopurs_runtime.Int(b_1))
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{V0: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1}
			}()
}
}

func Call_Data_Function_go__const(a_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
return a_0
}

func Call_Data_Function_const__263954162(a_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
const__263954162:
for {
if false { continue const__263954162 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__1740749855(a_unused_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
const__1740749855:
for {
if false { continue const__1740749855 }
var a_unused_0 gopurs_runtime.Value = a_unused_0_loop
_ = a_unused_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return Get_Data_Argonaut_Core_jsonNull()
}
}

func Call_Data_Function_const__2980133949(a_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
const__2980133949:
for {
if false { continue const__2980133949 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := a_0
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Data_Function_const__3035341940(a_0_loop gopurs_runtime.Value, v_1_loop []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
const__3035341940:
for {
if false { continue const__3035341940 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 []gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := a_0
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Data_Function_const__1150166977(a_0_loop gopurs_runtime.Value, v_1_loop bool) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
const__1150166977:
for {
if false { continue const__1150166977 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 bool = v_1_loop
_ = v_1
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := a_0
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Data_Function_const__492517155(a_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
const__492517155:
for {
if false { continue const__492517155 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := a_0
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Data_Function_const__3605917656(a_0_loop gopurs_runtime.Value, v_1_loop *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
const__3605917656:
for {
if false { continue const__3605917656 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] = v_1_loop
_ = v_1
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := a_0
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Data_Function_const__1229331832(a_0_loop gopurs_runtime.Value, v_1_loop *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
const__1229331832:
for {
if false { continue const__1229331832 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] = v_1_loop
_ = v_1
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := a_0
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Data_Function_const__3509848643(a_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
const__3509848643:
for {
if false { continue const__3509848643 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__2474166906(a_0_loop *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]], v_1_loop struct{
	consumed bool
	errors []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}
	stream gopurs_runtime.Value
/*gopurs:record-v1:3:0063006f006e00730075006d00650064,006500720072006f00720073,00730074007200650061006d*/
}) struct{V0 gopurs_runtime.Value; V1 bool} {
const__2474166906:
for {
if false { continue const__2474166906 }
var a_0 *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]] = a_0_loop
_ = a_0
var v_1 struct{
	consumed bool
	errors []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}
	stream gopurs_runtime.Value
/*gopurs:record-v1:3:0063006f006e00730075006d00650064,006500720072006f00720073,00730074007200650061006d*/
} = v_1_loop
_ = v_1
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2668473732_3094389156(a_0))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_const__1064523907(a_0_loop *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value], v_1_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 bool} {
const__1064523907:
for {
if false { continue const__1064523907 }
var a_0 *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value] = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2807397954_3094389156(a_0))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_const__3474095139(a_0_loop *Constructor_Data_Maybe_Just[struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}], v_1_loop gopurs_runtime.Value) struct{V0 struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
const__3474095139:
for {
if false { continue const__3474095139 }
var a_0 *Constructor_Data_Maybe_Just[struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_992964267_3094389156(a_0))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: func() struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = Rebox_Data_Function_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "head")))
					clone.tail = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "tail"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					return clone
				}(), V1: true}
				}
				return struct{V0 struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, V1: false}
			}()
}
}

func Call_Data_Function_const__4085369635(a_0_loop *Constructor_Data_Maybe_Just[struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}], v_1_loop gopurs_runtime.Value) struct{V0 struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
const__4085369635:
for {
if false { continue const__4085369635 }
var a_0 *Constructor_Data_Maybe_Just[struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3947242411_3094389156(a_0))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: func() struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = Rebox_Data_Function_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "head")))
					clone.tail = func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "tail"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					return clone
				}(), V1: true}
				}
				return struct{V0 struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, V1: false}
			}()
}
}

func Call_Data_Function_const__4015798691(a_0_loop *Constructor_Data_Maybe_Just[struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}], v_1_loop gopurs_runtime.Value) struct{V0 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
const__4015798691:
for {
if false { continue const__4015798691 }
var a_0 *Constructor_Data_Maybe_Just[struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2762242827_3094389156(a_0))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: func() struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = gopurs_runtime.RecordGet(orig, "head")
					clone.tail = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "tail"))
					return clone
				}(), V1: true}
				}
				return struct{V0 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, V1: false}
			}()
}
}

func Call_Data_Function_const__57345507(a_0_loop *Constructor_Data_Maybe_Just[struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}], v_1_loop gopurs_runtime.Value) struct{V0 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
const__57345507:
for {
if false { continue const__57345507 }
var a_0 *Constructor_Data_Maybe_Just[struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2762242827_3094389156(a_0))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: func() struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = gopurs_runtime.RecordGet(orig, "head")
					clone.tail = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "tail"))
					return clone
				}(), V1: true}
				}
				return struct{V0 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, V1: false}
			}()
}
}

func Call_Data_Function_const__2269065251(a_0_loop *Constructor_Data_Maybe_Just[struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}], v_1_loop gopurs_runtime.Value) struct{V0 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
const__2269065251:
for {
if false { continue const__2269065251 }
var a_0 *Constructor_Data_Maybe_Just[struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2762242827_3094389156(a_0))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: func() struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = gopurs_runtime.RecordGet(orig, "head")
					clone.tail = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "tail"))
					return clone
				}(), V1: true}
				}
				return struct{V0 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, V1: false}
			}()
}
}

func Call_Data_Function_const__2604396323(a_0_loop *Constructor_Data_Maybe_Just[struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}], v_1_loop gopurs_runtime.Value) struct{V0 struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
const__2604396323:
for {
if false { continue const__2604396323 }
var a_0 *Constructor_Data_Maybe_Just[struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_534916587_3094389156(a_0))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: func() struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "head"))
					clone.tail = func() []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "tail"))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]](v) }
					return unboxed
				}()
					return clone
				}(), V1: true}
				}
				return struct{V0 struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, V1: false}
			}()
}
}

func Call_Data_Function_const__93284643(a_0_loop *Constructor_Data_Maybe_Just[struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}], v_1_loop gopurs_runtime.Value) struct{V0 struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
const__93284643:
for {
if false { continue const__93284643 }
var a_0 *Constructor_Data_Maybe_Just[struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3671040491_3094389156(a_0))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: func() struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = gopurs_runtime.RecordGet(orig, "head").IntVal
					clone.tail = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "tail"))
					return clone
				}(), V1: true}
				}
				return struct{V0 struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, V1: false}
			}()
}
}

func Call_Data_Function_const__3164757283(a_0_loop *Constructor_Data_Maybe_Just[struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}], v_1_loop gopurs_runtime.Value) struct{V0 struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
const__3164757283:
for {
if false { continue const__3164757283 }
var a_0 *Constructor_Data_Maybe_Just[struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_607393131_3094389156(a_0))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: func() struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = gopurs_runtime.RecordGet(orig, "head").StrVal()
					clone.tail = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "tail"))
					return clone
				}(), V1: true}
				}
				return struct{V0 struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{V0: struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, V1: false}
			}()
}
}

func Call_Data_Function_const__3126182883(a_0_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value], v_1_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 bool} {
const__3126182883:
for {
if false { continue const__3126182883 }
var a_0 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(a_0)}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Data_Function_const__4207166068(a_unused_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
const__4207166068:
for {
if false { continue const__4207166068 }
var a_unused_0 gopurs_runtime.Value = a_unused_0_loop
_ = a_unused_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return gopurs_runtime.Apply(Get_Effect_Aff_pure6(), Get_Data_Unit_unit())
}
}

func Call_Data_Function_const__320519811(a_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
const__320519811:
for {
if false { continue const__320519811 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__2941505456(a_unused_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
const__2941505456:
for {
if false { continue const__2941505456 }
var a_unused_0 gopurs_runtime.Value = a_unused_0_loop
_ = a_unused_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return gopurs_runtime.Apply(Get_Effect_Aff_pure2(), Get_Data_Unit_unit())
}
}

func Call_Data_Function_const__2476124256(a_unused_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
const__2476124256:
for {
if false { continue const__2476124256 }
var a_unused_0 gopurs_runtime.Value = a_unused_0_loop
_ = a_unused_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return gopurs_runtime.Apply(Get_Effect_Aff_pure2(), Get_Data_Unit_unit())
}
}

func Call_Data_Function_const__964817315(a_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
const__964817315:
for {
if false { continue const__964817315 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__2979473155(a_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
const__2979473155:
for {
if false { continue const__2979473155 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__3225710767(a_0_loop bool, v_1_loop uint32) bool {
const__3225710767:
for {
if false { continue const__3225710767 }
var a_0 bool = a_0_loop
_ = a_0
var v_1 uint32 = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__346794117(a_0_loop bool, v_1_loop *Constructor_Data_List_Types_Cons[string]) bool {
const__346794117:
for {
if false { continue const__346794117 }
var a_0 bool = a_0_loop
_ = a_0
var v_1 *Constructor_Data_List_Types_Cons[string] = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__2492290382(a_0_loop bool, v_1_loop *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]) bool {
const__2492290382:
for {
if false { continue const__2492290382 }
var a_0 bool = a_0_loop
_ = a_0
var v_1 *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__3435219389(a_0_loop bool, v_1_loop gopurs_runtime.Value) bool {
const__3435219389:
for {
if false { continue const__3435219389 }
var a_0 bool = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__2561705780(a_0_loop bool, v_1_loop []gopurs_runtime.Value) bool {
const__2561705780:
for {
if false { continue const__2561705780 }
var a_0 bool = a_0_loop
_ = a_0
var v_1 []gopurs_runtime.Value = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__2007806465(a_0_loop bool, v_1_loop bool) bool {
const__2007806465:
for {
if false { continue const__2007806465 }
var a_0 bool = a_0_loop
_ = a_0
var v_1 bool = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__2505637341(a_0_loop bool, v_1_loop string) bool {
const__2505637341:
for {
if false { continue const__2505637341 }
var a_0 bool = a_0_loop
_ = a_0
var v_1 string = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__318080054(a_0_loop bool, v_1_loop int64) bool {
const__318080054:
for {
if false { continue const__318080054 }
var a_0 bool = a_0_loop
_ = a_0
var v_1 int64 = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__2630302150(a_0_loop bool, v_1_loop float64) bool {
const__2630302150:
for {
if false { continue const__2630302150 }
var a_0 bool = a_0_loop
_ = a_0
var v_1 float64 = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__339567286(a_0_loop bool, v_1_loop struct{
	exponent string
	sign *Constructor_Data_Maybe_Just[string]
/*gopurs:record-v1:2:006500780070006f006e0065006e0074,007300690067006e*/
}) bool {
const__339567286:
for {
if false { continue const__339567286 }
var a_0 bool = a_0_loop
_ = a_0
var v_1 struct{
	exponent string
	sign *Constructor_Data_Maybe_Just[string]
/*gopurs:record-v1:2:006500780070006f006e0065006e0074,007300690067006e*/
} = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__1410765104(a_0_loop bool, v_1_loop string) bool {
const__1410765104:
for {
if false { continue const__1410765104 }
var a_0 bool = a_0_loop
_ = a_0
var v_1 string = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__1399880067(a_0_loop bool, v_1_loop gopurs_runtime.Value) bool {
const__1399880067:
for {
if false { continue const__1399880067 }
var a_0 bool = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__993997571(a_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
const__993997571:
for {
if false { continue const__993997571 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__3748115473(a_0_loop gopurs_runtime.Value, v_1_loop *Constructor_Data_Maybe_Just[string]) gopurs_runtime.Value {
const__3748115473:
for {
if false { continue const__3748115473 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 *Constructor_Data_Maybe_Just[string] = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__2603841066(a_unused_0_loop gopurs_runtime.Value, v_1_loop struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}) gopurs_runtime.Value {
const__2603841066:
for {
if false { continue const__2603841066 }
var a_unused_0 gopurs_runtime.Value = a_unused_0_loop
_ = a_unused_0
var v_1 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} = v_1_loop
_ = v_1
return Get_PureScript_CST_Layout_isIndented()
}
}

func Call_Data_Function_const__2389296201(a_unused_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
const__2389296201:
for {
if false { continue const__2389296201 }
var a_unused_0 gopurs_runtime.Value = a_unused_0_loop
_ = a_unused_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return Get_Control_Apply_identity()
}
}

func Call_Data_Function_const__3831591952(a_0_loop gopurs_runtime.Value, v_1_loop string) gopurs_runtime.Value {
const__3831591952:
for {
if false { continue const__3831591952 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var v_1 string = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__1729754064(a_unused_0_loop gopurs_runtime.Value, v_1_loop struct{
	consumed bool
	errors []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}
	stream gopurs_runtime.Value
/*gopurs:record-v1:3:0063006f006e00730075006d00650064,006500720072006f00720073,00730074007200650061006d*/
}) gopurs_runtime.Value {
const__1729754064:
for {
if false { continue const__1729754064 }
var a_unused_0 gopurs_runtime.Value = a_unused_0_loop
_ = a_unused_0
var v_1 struct{
	consumed bool
	errors []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}
	stream gopurs_runtime.Value
/*gopurs:record-v1:3:0063006f006e00730075006d00650064,006500720072006f00720073,00730074007200650061006d*/
} = v_1_loop
_ = v_1
return Get_Control_Apply_identity()
}
}

func Call_Data_Function_const__1638250638(a_unused_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
const__1638250638:
for {
if false { continue const__1638250638 }
var a_unused_0 gopurs_runtime.Value = a_unused_0_loop
_ = a_unused_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return Get_Effect_Aff_pure6()
}
}

func Call_Data_Function_const__3916468150(a_0_loop int64, v_1_loop int64) int64 {
const__3916468150:
for {
if false { continue const__3916468150 }
var a_0 int64 = a_0_loop
_ = a_0
var v_1 int64 = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__3422218083(a_0_loop int64, v_1_loop gopurs_runtime.Value) int64 {
const__3422218083:
for {
if false { continue const__3422218083 }
var a_0 int64 = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_const__657731907(a_0_loop string, v_1_loop gopurs_runtime.Value) string {
const__657731907:
for {
if false { continue const__657731907 }
var a_0 string = a_0_loop
_ = a_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return a_0
}
}

func Call_Data_Function_applyN(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
var Call_local_Data_Function_go__go_1_0_0 func(int64, gopurs_runtime.Value) gopurs_runtime.Value = func(n_2_loop int64, acc_3_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_1_0_0:
for {
if false { continue go__go_1_0_0 }
var n_2 int64 = n_2_loop
_ = n_2
var acc_3 gopurs_runtime.Value = acc_3_loop
_ = acc_3
var __t1 gopurs_runtime.Value
{
if (n_2) <= (int64(0)) {
__t1 = acc_3
goto end_branch_1
} else {

}
}
{
n_2_loop = gopurs_runtime.IntSub(n_2, int64(1))
acc_3_loop = gopurs_runtime.Apply(f_0, acc_3)
continue go__go_1_0_0
__t1 = func() gopurs_runtime.Value { panic("unreachable") }()
}
end_branch_1:
return __t1
}
}
_ = Call_local_Data_Function_go__go_1_0_0
var go__go_1_0_0 gopurs_runtime.Value
_ = go__go_1_0_0
go__go_1_0_0 = gopurs_runtime.Func(func(n_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(acc_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return Call_local_Data_Function_go__go_1_0_0(n_2_loop_val.IntVal, acc_3_loop_val)
})
})
return go__go_1_0_0
}

func Call_Data_Function_applyFlipped(x_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_1, x_0)
}

func Call_Data_Function_apply(f_0 gopurs_runtime.Value, x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_0, x_1)
}

func Rebox_Data_Function_1015660594_3094389156(in *Constructor_Data_Maybe_Just[struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
					arr := orig.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_2, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Array(orig.comments), func() gopurs_runtime.Value {
					arr := orig.dataDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_3, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_4, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Array(orig.decls), func() gopurs_runtime.Value {
					arr := orig.exports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}(), orig.foreign, func() gopurs_runtime.Value {
					arr := orig.imports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_5, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}()
	return out
}

func Rebox_Data_Function_1044698560_3094389156(in *Constructor_Data_Maybe_Just[bool]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Bool(in.V0)
	return out
}

func Rebox_Data_Function_1170268447_3094389156(in *Constructor_Data_Maybe_Just[int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Int(in.V0)
	return out
}

func Rebox_Data_Function_1293498952_3123684004(in *Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Function_138441832_1444617818(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{}
		out.V0 = in.V0.StrVal()
		out.V1 = gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V1)
	return out
}

func Rebox_Data_Function_138441832_1721956901(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{}
		out.V0 = in.V0
		out.V1 = gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V1)
	return out
}

func Rebox_Data_Function_138441832_1775844954(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]]{}
		out.V0 = in.V0
		out.V1 = Rebox_Data_Function_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V1))
	return out
}

func Rebox_Data_Function_138441832_1830029836(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, int64] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, int64]{}
		out.V0 = in.V0.StrVal()
		out.V1 = in.V1.IntVal
	return out
}

func Rebox_Data_Function_138441832_2547512315(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
}]{}
		out.V0 = in.V0.StrVal()
		out.V1 = func() struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
} {
					orig := in.V1
					_ = orig
					clone := struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
}{}
					clone.callers = gopurs_runtime.RecordGet(orig, "callers")
					clone.dictArgs = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "dictArgs"))
					clone.instType = gopurs_runtime.RecordGet(orig, "instType")
					clone.normalArgs = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "normalArgs"))
					clone.subst = gopurs_runtime.RecordGet(orig, "subst")
					return clone
				}()
	return out
}

func Rebox_Data_Function_138441832_3103076375(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{}
		out.V0 = in.V0.StrVal()
		out.V1 = in.V1
	return out
}

func Rebox_Data_Function_138441832_3132786365(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[uint32, float64] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[uint32, float64]{}
		out.V0 = uint32(in.V0.IntVal)
		out.V1 = in.V1.FloatVal()
	return out
}

func Rebox_Data_Function_138441832_3363075976(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, int64] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[int64, int64]{}
		out.V0 = in.V0.IntVal
		out.V1 = in.V1.IntVal
	return out
}

func Rebox_Data_Function_138441832_3415943795(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{}
		out.V0 = in.V0
		out.V1 = in.V1.IntVal
	return out
}

func Rebox_Data_Function_138441832_354384673(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}, gopurs_runtime.Value]{}
		out.V0 = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
		out.V1 = in.V1
	return out
}

func Rebox_Data_Function_138441832_797369175(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.UnboxStringArray(in.V0)
		out.V1 = gopurs_runtime.ArrayValues(in.V1)
	return out
}

func Rebox_Data_Function_1444617818_138441832(in *Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
		out.V1 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(in.V1)}
	return out
}

func Rebox_Data_Function_154567808_3094389156(in *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_17, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_18, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_1044698560_3094389156(orig.hasEscapingUseContext))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_1170268447_3094389156(orig.maxUses))})
				}()
	return out
}

func Rebox_Data_Function_157836118_3094389156(in *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3103076375_138441832(in.V0))}
	return out
}

func Rebox_Data_Function_1721956901_138441832(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = in.V0
		out.V1 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(in.V1)}
	return out
}

func Rebox_Data_Function_1775844954_138441832(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = in.V0
		out.V1 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_797369175_138441832(in.V1))}
	return out
}

func Rebox_Data_Function_1812164904_2955889203(in *Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_TraversableWithIndex_TraversableWithIndex[int64, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_TraversableWithIndex_TraversableWithIndex[int64, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Function_1830029836_138441832(in *Constructor_Data_Tuple_Tuple[string, int64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
		out.V1 = gopurs_runtime.Int(in.V1)
	return out
}

func Rebox_Data_Function_2280409795_3094389156(in *Constructor_Data_Maybe_Just[*Constructor_Data_Date_Date]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 745776346, UnsafePtr: unsafe.Pointer(in.V0)}
	return out
}

func Rebox_Data_Function_2338568239_3072265762(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_19, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_5, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()
		out.V1 = in.V1
	return out
}

func Rebox_Data_Function_2406510097_4177771502(in *Constructor_Data_Ord_Ord[string]) *Constructor_Data_Ord_Ord[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Ord_Ord[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Function_2442833393_849153993(in *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3132786365_138441832(in.V0))}
		out.V1 = Rebox_Data_Function_2442833393_849153993(in.V1)
	return out
}

func Rebox_Data_Function_2458673413_3094389156(in *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_20, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_154567808_3094389156(orig.bindingUsage))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_4260533713_3094389156(orig.variableUse))})
				}()
	return out
}

func Rebox_Data_Function_2547512315_138441832(in *Constructor_Data_Tuple_Tuple[string, struct{
	callers gopurs_runtime.Value
	dictArgs []gopurs_runtime.Value
	instType gopurs_runtime.Value
	normalArgs []gopurs_runtime.Value
	subst gopurs_runtime.Value
/*gopurs:record-v1:5:00630061006c006c006500720073,00640069006300740041007200670073,0069006e007300740054007900700065,006e006f0072006d0061006c0041007200670073,00730075006200730074*/
}]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
		out.V1 = func() gopurs_runtime.Value {
				orig := in.V1
				_ = orig
				return gopurs_runtime.RecordShape5(GopursRecordKeys_446174615f46756e6374696f6e_21, orig.callers, gopurs_runtime.Array(orig.dictArgs), orig.instType, gopurs_runtime.Array(orig.normalArgs), orig.subst)
				}()
	return out
}

func Rebox_Data_Function_2668473732_3094389156(in *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_1721956901_138441832(in.V0))}
	return out
}

func Rebox_Data_Function_2748095225_3887487416(in *Constructor_Control_Bind_Bind[gopurs_runtime.Value]) *Constructor_Control_Bind_Bind[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Control_Bind_Bind[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_Function_2762242827_3094389156(in *Constructor_Data_Maybe_Just[struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, orig.head, gopurs_runtime.Array(orig.tail))
				}()
	return out
}

func Rebox_Data_Function_2807397954_3094389156(in *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Array(in.V0)
	return out
}

func Rebox_Data_Function_2955889203_1812164904(in *Constructor_Data_TraversableWithIndex_TraversableWithIndex[int64, gopurs_runtime.Value]) *Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Function_3072265762_2338568239(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]{}
		out.V0 = func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_Data_Function_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()
		out.V1 = in.V1
	return out
}

func Rebox_Data_Function_3094389156_1015660594(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}]{}
		out.V0 = func() struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}{}
					clone.classDecls = func() []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "classDecls"))
					unboxed := make([]struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					orig := v
					_ = orig
					clone := struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}{}
					clone.methods = func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "methods"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}()
					clone.comments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "comments"))
					clone.dataDecls = func() []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "dataDecls"))
					unboxed := make([]struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					orig := v
					_ = orig
					clone := struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}{}
					clone.constructors = func() []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "constructors"))
					unboxed := make([]struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					orig := v
					_ = orig
					clone := struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}{}
					clone.fields = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "fields"))
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					return clone
				}() }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}()
					clone.decls = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "decls"))
					clone.exports = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "exports"))
					clone.foreign = gopurs_runtime.RecordGet(orig, "foreign")
					clone.imports = func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "imports"))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.reExports = func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "reExports"))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport, len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport](v) }
					return unboxed
				}()
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					return clone
				}()
	return out
}

func Rebox_Data_Function_3094389156_1044698560(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[bool] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[bool]{}
		out.V0 = (in.V0.IntVal) != (0)
	return out
}

func Rebox_Data_Function_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[int64]{}
		out.V0 = in.V0.IntVal
	return out
}

func Rebox_Data_Function_3094389156_154567808(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]{}
		out.V0 = func() struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}{}
					clone.binding = func() struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "binding")
					_ = orig
					clone := struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}{}
					clone.bindingId = gopurs_runtime.RecordGet(orig, "bindingId").IntVal
					clone.moduleName = gopurs_runtime.RecordGet(orig, "moduleName").StrVal()
					return clone
				}()
					clone.hasEscapingUseContext = Rebox_Data_Function_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "hasEscapingUseContext")))
					clone.maxUses = Rebox_Data_Function_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "maxUses")))
					return clone
				}()
	return out
}

func Rebox_Data_Function_3094389156_157836118(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]]{}
		out.V0 = Rebox_Data_Function_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
	return out
}

func Rebox_Data_Function_3094389156_2280409795(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[*Constructor_Data_Date_Date] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[*Constructor_Data_Date_Date]{}
		out.V0 = gopurs_runtime.CoerceToStruct[Constructor_Data_Date_Date](in.V0)
	return out
}

func Rebox_Data_Function_3094389156_2458673413(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]{}
		out.V0 = func() struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}{}
					clone.bindingUsage = Rebox_Data_Function_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "bindingUsage")))
					clone.variableUse = Rebox_Data_Function_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "variableUse")))
					return clone
				}()
	return out
}

func Rebox_Data_Function_3094389156_2668473732(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]]{}
		out.V0 = Rebox_Data_Function_138441832_1721956901(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
	return out
}

func Rebox_Data_Function_3094389156_2762242827(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}]{}
		out.V0 = func() struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = gopurs_runtime.RecordGet(orig, "head")
					clone.tail = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "tail"))
					return clone
				}()
	return out
}

func Rebox_Data_Function_3094389156_2807397954(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[[]gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.ArrayValues(in.V0)
	return out
}

func Rebox_Data_Function_3094389156_3240988860(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[float64] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[float64]{}
		out.V0 = in.V0.FloatVal()
	return out
}

func Rebox_Data_Function_3094389156_3671040491(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}]{}
		out.V0 = func() struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = gopurs_runtime.RecordGet(orig, "head").IntVal
					clone.tail = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "tail"))
					return clone
				}()
	return out
}

func Rebox_Data_Function_3094389156_3947242411(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}]{}
		out.V0 = func() struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = Rebox_Data_Function_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "head")))
					clone.tail = func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "tail"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					return clone
				}()
	return out
}

func Rebox_Data_Function_3094389156_4260533713(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]{}
		out.V0 = func() struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}{}
					clone.binding = func() struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "binding")
					_ = orig
					clone := struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}{}
					clone.bindingId = gopurs_runtime.RecordGet(orig, "bindingId").IntVal
					clone.moduleName = gopurs_runtime.RecordGet(orig, "moduleName").StrVal()
					return clone
				}()
					clone.lastLocalUse = Rebox_Data_Function_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "lastLocalUse")))
					return clone
				}()
	return out
}

func Rebox_Data_Function_3094389156_534916587(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}]{}
		out.V0 = func() struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "head"))
					clone.tail = func() []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "tail"))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]](v) }
					return unboxed
				}()
					return clone
				}()
	return out
}

func Rebox_Data_Function_3094389156_607393131(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}]{}
		out.V0 = func() struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = gopurs_runtime.RecordGet(orig, "head").StrVal()
					clone.tail = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "tail"))
					return clone
				}()
	return out
}

func Rebox_Data_Function_3094389156_742090555(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[string] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[string]{}
		out.V0 = in.V0.StrVal()
	return out
}

func Rebox_Data_Function_3094389156_992964267(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}]{}
		out.V0 = func() struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = Rebox_Data_Function_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "head")))
					clone.tail = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "tail"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Function_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					return clone
				}()
	return out
}

func Rebox_Data_Function_3103076375_138441832(in *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
		out.V1 = in.V1
	return out
}

func Rebox_Data_Function_3132786365_138441832(in *Constructor_Data_Tuple_Tuple[uint32, float64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: int64(in.V0), UnsafePtr: nil}
		out.V1 = gopurs_runtime.Float(in.V1)
	return out
}

func Rebox_Data_Function_3240988860_3094389156(in *Constructor_Data_Maybe_Just[float64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Float(in.V0)
	return out
}

func Rebox_Data_Function_3363075976_138441832(in *Constructor_Data_Tuple_Tuple[int64, int64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Int(in.V0)
		out.V1 = gopurs_runtime.Int(in.V1)
	return out
}

func Rebox_Data_Function_3415943795_138441832(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = in.V0
		out.V1 = gopurs_runtime.Int(in.V1)
	return out
}

func Rebox_Data_Function_354384673_138441832(in *Constructor_Data_Tuple_Tuple[struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}()
		out.V1 = in.V1
	return out
}

func Rebox_Data_Function_3671040491_3094389156(in *Constructor_Data_Maybe_Just[struct{
	head int64
	tail []int64
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, gopurs_runtime.Int(orig.head), gopurs_runtime.IntArray(orig.tail))
				}()
	return out
}

func Rebox_Data_Function_3887487416_2748095225(in *Constructor_Control_Bind_Bind[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) *Constructor_Control_Bind_Bind[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Control_Bind_Bind[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Function_3947242411_3094389156(in *Constructor_Data_Maybe_Just[struct{
	head *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3103076375_138441832(orig.head))}, func() gopurs_runtime.Value {
					arr := orig.tail
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
				}()
	return out
}

func Rebox_Data_Function_4177771502_2406510097(in *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) *Constructor_Data_Ord_Ord[string] {
	if in == nil { return nil }
	return (*Constructor_Data_Ord_Ord[string])(unsafe.Pointer(in))
}

func Rebox_Data_Function_4260533713_3094389156(in *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_22, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_18, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_1044698560_3094389156(orig.lastLocalUse))})
				}()
	return out
}

func Rebox_Data_Function_534916587_3094389156(in *Constructor_Data_Maybe_Just[struct{
	head *Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
	tail []*Constructor_PureScript_Backend_Optimizer_Semantics_SemConditional[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, gopurs_runtime.Value{Type: 9, IntVal: 3242384708, UnsafePtr: unsafe.Pointer(orig.head)}, func() gopurs_runtime.Value {
					arr := orig.tail
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 3242384708, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
				}()
	return out
}

func Rebox_Data_Function_572372382_883869363(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]{}
		out.V0 = func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_Data_Function_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()
		out.V1 = in.V1
		out.V2 = in.V2
	return out
}

func Rebox_Data_Function_607393131_3094389156(in *Constructor_Data_Maybe_Just[struct{
	head string
	tail []string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, gopurs_runtime.Str(orig.head), func() gopurs_runtime.Value {
					arr := orig.tail
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}()
	return out
}

func Rebox_Data_Function_742090555_3094389156(in *Constructor_Data_Maybe_Just[string]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
	return out
}

func Rebox_Data_Function_797369175_138441832(in *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
					arr := in.V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()
		out.V1 = gopurs_runtime.Array(in.V1)
	return out
}

func Rebox_Data_Function_849153993_128126966(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[string] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[string]{}
		out.V0 = in.V0.StrVal()
		out.V1 = Rebox_Data_Function_849153993_128126966(in.V1)
	return out
}

func Rebox_Data_Function_849153993_2442833393(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]{}
		out.V0 = Rebox_Data_Function_138441832_3132786365(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
		out.V1 = Rebox_Data_Function_849153993_2442833393(in.V1)
	return out
}

func Rebox_Data_Function_883869363_572372382(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f46756e6374696f6e_19, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f46756e6374696f6e_5, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()
		out.V1 = in.V1
		out.V2 = in.V2
	return out
}

func Rebox_Data_Function_992964267_3094389156(in *Constructor_Data_Maybe_Just[struct{
	head *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	tail []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f46756e6374696f6e_8, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_797369175_138441832(orig.head))}, func() gopurs_runtime.Value {
					arr := orig.tail
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Function_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
				}()
	return out
}



var GopursRecordKeys_446174615f46756e6374696f6e_0 = gopurs_runtime.InternRecordKeys2("column", "line")

var GopursRecordKeys_446174615f46756e6374696f6e_1 = gopurs_runtime.InternRecordKeys3("mangledId", "newBind", "specKey")

var GopursRecordKeys_446174615f46756e6374696f6e_2 = gopurs_runtime.InternRecordKeys4("methods", "name", "superclasses", "vars")

var GopursRecordKeys_446174615f46756e6374696f6e_3 = gopurs_runtime.InternRecordKeys3("constructors", "name", "vars")

var GopursRecordKeys_446174615f46756e6374696f6e_4 = gopurs_runtime.InternRecordKeys2("fields", "name")

var GopursRecordKeys_446174615f46756e6374696f6e_5 = gopurs_runtime.InternRecordKeys3("end", "path", "start")

var GopursRecordKeys_446174615f46756e6374696f6e_6 = gopurs_runtime.InternRecordKeys4("leadingComments", "range", "trailingComments", "value")

var GopursRecordKeys_446174615f46756e6374696f6e_7 = gopurs_runtime.InternRecordKeys2("end", "start")

var GopursRecordKeys_446174615f46756e6374696f6e_8 = gopurs_runtime.InternRecordKeys2("head", "tail")

var GopursRecordKeys_446174615f46756e6374696f6e_9 = gopurs_runtime.InternRecordKeys2("column", "pattern")

var GopursRecordKeys_446174615f46756e6374696f6e_10 = gopurs_runtime.InternRecordKeys3("patternCase", "subterms", "vars")

var GopursRecordKeys_446174615f46756e6374696f6e_11 = gopurs_runtime.InternRecordKeys2("accessor", "pattern")

var GopursRecordKeys_446174615f46756e6374696f6e_12 = gopurs_runtime.InternRecordKeys2("bindings", "recursive")

var GopursRecordKeys_446174615f46756e6374696f6e_13 = gopurs_runtime.InternRecordKeys3("analysis", "arity", "ref")

var GopursRecordKeys_446174615f46756e6374696f6e_14 = gopurs_runtime.InternRecordKeys3("role", "tailCalls", "usages")

var GopursRecordKeys_446174615f46756e6374696f6e_15 = gopurs_runtime.InternRecordKeys2("isLoop", "joins")

var GopursRecordKeys_446174615f46756e6374696f6e_16 = gopurs_runtime.InternRecordKeys3("module", "name", "token")

var GopursRecordKeys_446174615f46756e6374696f6e_17 = gopurs_runtime.InternRecordKeys3("binding", "hasEscapingUseContext", "maxUses")

var GopursRecordKeys_446174615f46756e6374696f6e_18 = gopurs_runtime.InternRecordKeys2("bindingId", "moduleName")

var GopursRecordKeys_446174615f46756e6374696f6e_19 = gopurs_runtime.InternRecordKeys4("meta", "sourceUsage", "span", "type")

var GopursRecordKeys_446174615f46756e6374696f6e_20 = gopurs_runtime.InternRecordKeys2("bindingUsage", "variableUse")

var GopursRecordKeys_446174615f46756e6374696f6e_21 = gopurs_runtime.InternRecordKeys5("callers", "dictArgs", "instType", "normalArgs", "subst")

var GopursRecordKeys_446174615f46756e6374696f6e_22 = gopurs_runtime.InternRecordKeys2("binding", "lastLocalUse")
