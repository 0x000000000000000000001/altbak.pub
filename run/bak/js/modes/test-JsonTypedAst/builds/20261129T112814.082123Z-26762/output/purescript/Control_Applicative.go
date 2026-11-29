package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Control_Applicative_Applicative_dollar_Dict gopurs_runtime.Value
var once_Control_Applicative_Applicative_dollar_Dict sync.Once
func Get_Control_Applicative_Applicative_dollar_Dict() gopurs_runtime.Value {
	once_Control_Applicative_Applicative_dollar_Dict.Do(func() {
		cache_Control_Applicative_Applicative_dollar_Dict = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(Call_Control_Applicative_Applicative_dollar_Dict(func() struct{
	Apply0 gopurs_runtime.Value
	pure gopurs_runtime.Value
/*gopurs:record-v1:2:004100700070006c00790030,0070007500720065*/
} {
					orig := x_0_box
					_ = orig
					clone := struct{
	Apply0 gopurs_runtime.Value
	pure gopurs_runtime.Value
/*gopurs:record-v1:2:004100700070006c00790030,0070007500720065*/
}{}
					clone.Apply0 = gopurs_runtime.RecordGet(orig, "Apply0")
					clone.pure = gopurs_runtime.RecordGet(orig, "pure")
					return clone
				}()))}
})
	})
	return cache_Control_Applicative_Applicative_dollar_Dict
}

var cache_Control_Applicative_pure gopurs_runtime.Value
var once_Control_Applicative_pure sync.Once
func Get_Control_Applicative_pure() gopurs_runtime.Value {
	once_Control_Applicative_pure.Do(func() {
		cache_Control_Applicative_pure = gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dict_0_box))
})
	})
	return cache_Control_Applicative_pure
}

var cache_Control_Applicative_pure__2571743298 gopurs_runtime.Value
var once_Control_Applicative_pure__2571743298 sync.Once
func Get_Control_Applicative_pure__2571743298() gopurs_runtime.Value {
	once_Control_Applicative_pure__2571743298.Do(func() {
		cache_Control_Applicative_pure__2571743298 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__2571743298(Rebox_Control_Applicative_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__2571743298
}

var cache_Control_Applicative_pure__3918900866 gopurs_runtime.Value
var once_Control_Applicative_pure__3918900866 sync.Once
func Get_Control_Applicative_pure__3918900866() gopurs_runtime.Value {
	once_Control_Applicative_pure__3918900866.Do(func() {
		cache_Control_Applicative_pure__3918900866 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__3918900866(Rebox_Control_Applicative_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__3918900866
}

var cache_Control_Applicative_pure__3593384866 gopurs_runtime.Value
var once_Control_Applicative_pure__3593384866 sync.Once
func Get_Control_Applicative_pure__3593384866() gopurs_runtime.Value {
	once_Control_Applicative_pure__3593384866.Do(func() {
		cache_Control_Applicative_pure__3593384866 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__3593384866(Rebox_Control_Applicative_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__3593384866
}

var cache_Control_Applicative_pure__3089817154 gopurs_runtime.Value
var once_Control_Applicative_pure__3089817154 sync.Once
func Get_Control_Applicative_pure__3089817154() gopurs_runtime.Value {
	once_Control_Applicative_pure__3089817154.Do(func() {
		cache_Control_Applicative_pure__3089817154 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__3089817154(Rebox_Control_Applicative_138441832_1183442294(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__3089817154
}

var cache_Control_Applicative_pure__695703970 gopurs_runtime.Value
var once_Control_Applicative_pure__695703970 sync.Once
func Get_Control_Applicative_pure__695703970() gopurs_runtime.Value {
	once_Control_Applicative_pure__695703970.Do(func() {
		cache_Control_Applicative_pure__695703970 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__695703970(Rebox_Control_Applicative_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__695703970
}

var cache_Control_Applicative_pure__70612546 gopurs_runtime.Value
var once_Control_Applicative_pure__70612546 sync.Once
func Get_Control_Applicative_pure__70612546() gopurs_runtime.Value {
	once_Control_Applicative_pure__70612546.Do(func() {
		cache_Control_Applicative_pure__70612546 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__70612546(uint32(__eta0_0_box.IntVal))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__70612546
}

var cache_Control_Applicative_pure__1375989314 gopurs_runtime.Value
var once_Control_Applicative_pure__1375989314 sync.Once
func Get_Control_Applicative_pure__1375989314() gopurs_runtime.Value {
	once_Control_Applicative_pure__1375989314.Do(func() {
		cache_Control_Applicative_pure__1375989314 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__1375989314(__eta0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__1375989314
}

var cache_Control_Applicative_pure__3338797954 gopurs_runtime.Value
var once_Control_Applicative_pure__3338797954 sync.Once
func Get_Control_Applicative_pure__3338797954() gopurs_runtime.Value {
	once_Control_Applicative_pure__3338797954.Do(func() {
		cache_Control_Applicative_pure__3338797954 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__3338797954(__eta0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__3338797954
}

var cache_Control_Applicative_pure__4233447106 gopurs_runtime.Value
var once_Control_Applicative_pure__4233447106 sync.Once
func Get_Control_Applicative_pure__4233447106() gopurs_runtime.Value {
	once_Control_Applicative_pure__4233447106.Do(func() {
		cache_Control_Applicative_pure__4233447106 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__4233447106((__eta0_0_box.IntVal) != (0))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__4233447106
}

var cache_Control_Applicative_pure__2051486210 gopurs_runtime.Value
var once_Control_Applicative_pure__2051486210 sync.Once
func Get_Control_Applicative_pure__2051486210() gopurs_runtime.Value {
	once_Control_Applicative_pure__2051486210.Do(func() {
		cache_Control_Applicative_pure__2051486210 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__2051486210(func() struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
} {
					orig := __eta0_0_box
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
					clone.lastLocalUse = Rebox_Control_Applicative_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "lastLocalUse")))
					return clone
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_0, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_1, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1044698560_3094389156(orig.lastLocalUse))})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__2051486210
}

var cache_Control_Applicative_pure__3743521986 gopurs_runtime.Value
var once_Control_Applicative_pure__3743521986 sync.Once
func Get_Control_Applicative_pure__3743521986() gopurs_runtime.Value {
	once_Control_Applicative_pure__3743521986.Do(func() {
		cache_Control_Applicative_pure__3743521986 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__3743521986(func() struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
} {
					orig := __eta0_0_box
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
					clone.hasEscapingUseContext = Rebox_Control_Applicative_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "hasEscapingUseContext")))
					clone.maxUses = Rebox_Control_Applicative_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "maxUses")))
					return clone
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_2, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_1, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1044698560_3094389156(orig.hasEscapingUseContext))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1170268447_3094389156(orig.maxUses))})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__3743521986
}

var cache_Control_Applicative_pure__4126047938 gopurs_runtime.Value
var once_Control_Applicative_pure__4126047938 sync.Once
func Get_Control_Applicative_pure__4126047938() gopurs_runtime.Value {
	once_Control_Applicative_pure__4126047938.Do(func() {
		cache_Control_Applicative_pure__4126047938 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__4126047938(func() struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
} {
					orig := __eta0_0_box
					_ = orig
					clone := struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}{}
					clone.args = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "args"))
					clone.fqn = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "fqn"))
					return clone
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_3, gopurs_runtime.IntArray(orig.args), func() gopurs_runtime.Value {
					arr := orig.fqn
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__4126047938
}

var cache_Control_Applicative_pure__3862701346 gopurs_runtime.Value
var once_Control_Applicative_pure__3862701346 sync.Once
func Get_Control_Applicative_pure__3862701346() gopurs_runtime.Value {
	once_Control_Applicative_pure__3862701346.Do(func() {
		cache_Control_Applicative_pure__3862701346 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__3862701346(func() struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
} {
					orig := __eta0_0_box
					_ = orig
					clone := struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}{}
					clone.label = gopurs_runtime.RecordGet(orig, "label").StrVal()
					clone.typeId = gopurs_runtime.RecordGet(orig, "typeId").IntVal
					return clone
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_4, gopurs_runtime.Str(orig.label), gopurs_runtime.Int(orig.typeId))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__3862701346
}

var cache_Control_Applicative_pure__2892680514 gopurs_runtime.Value
var once_Control_Applicative_pure__2892680514 sync.Once
func Get_Control_Applicative_pure__2892680514() gopurs_runtime.Value {
	once_Control_Applicative_pure__2892680514.Do(func() {
		cache_Control_Applicative_pure__2892680514 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__2892680514(func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := __eta0_0_box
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
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__2892680514
}

var cache_Control_Applicative_pure__3601564770 gopurs_runtime.Value
var once_Control_Applicative_pure__3601564770 sync.Once
func Get_Control_Applicative_pure__3601564770() gopurs_runtime.Value {
	once_Control_Applicative_pure__3601564770.Do(func() {
		cache_Control_Applicative_pure__3601564770 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__3601564770(func() struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					orig := __eta0_0_box
					_ = orig
					clone := struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}{}
					clone.fields = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "fields"))
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					return clone
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_6, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__3601564770
}

var cache_Control_Applicative_pure__1051082914 gopurs_runtime.Value
var once_Control_Applicative_pure__1051082914 sync.Once
func Get_Control_Applicative_pure__1051082914() gopurs_runtime.Value {
	once_Control_Applicative_pure__1051082914.Do(func() {
		cache_Control_Applicative_pure__1051082914 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__1051082914(func() struct{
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
					orig := __eta0_0_box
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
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
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
					arr := orig.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_7, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_797369175_138441832(v))} }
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
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_8, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_6, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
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
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_9, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__1051082914
}

var cache_Control_Applicative_pure__2113024610 gopurs_runtime.Value
var once_Control_Applicative_pure__2113024610 sync.Once
func Get_Control_Applicative_pure__2113024610() gopurs_runtime.Value {
	once_Control_Applicative_pure__2113024610.Do(func() {
		cache_Control_Applicative_pure__2113024610 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__2113024610(func() struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					orig := __eta0_0_box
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
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_8, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_6, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__2113024610
}

var cache_Control_Applicative_pure__1520826690 gopurs_runtime.Value
var once_Control_Applicative_pure__1520826690 sync.Once
func Get_Control_Applicative_pure__1520826690() gopurs_runtime.Value {
	once_Control_Applicative_pure__1520826690.Do(func() {
		cache_Control_Applicative_pure__1520826690 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__1520826690(func() struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					orig := __eta0_0_box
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_7, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__1520826690
}

var cache_Control_Applicative_pure__3068850850 gopurs_runtime.Value
var once_Control_Applicative_pure__3068850850 sync.Once
func Get_Control_Applicative_pure__3068850850() gopurs_runtime.Value {
	once_Control_Applicative_pure__3068850850.Do(func() {
		cache_Control_Applicative_pure__3068850850 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__3068850850(func() struct{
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
					orig := __eta0_0_box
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
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_9, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__3068850850
}

var cache_Control_Applicative_pure__2387439490 gopurs_runtime.Value
var once_Control_Applicative_pure__2387439490 sync.Once
func Get_Control_Applicative_pure__2387439490() gopurs_runtime.Value {
	once_Control_Applicative_pure__2387439490.Do(func() {
		cache_Control_Applicative_pure__2387439490 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__2387439490(__eta0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Control_Applicative_pure__2387439490
}

var cache_Control_Applicative_pure__3632964551 gopurs_runtime.Value
var once_Control_Applicative_pure__3632964551 sync.Once
func Get_Control_Applicative_pure__3632964551() gopurs_runtime.Value {
	once_Control_Applicative_pure__3632964551.Do(func() {
		cache_Control_Applicative_pure__3632964551 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Control_Applicative_pure__3632964551(__eta0_0_box))}
})
	})
	return cache_Control_Applicative_pure__3632964551
}

var cache_Control_Applicative_pure__1207371655 gopurs_runtime.Value
var once_Control_Applicative_pure__1207371655 sync.Once
func Get_Control_Applicative_pure__1207371655() gopurs_runtime.Value {
	once_Control_Applicative_pure__1207371655.Do(func() {
		cache_Control_Applicative_pure__1207371655 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Control_Applicative_pure__1207371655(__eta0_0_box))}
})
	})
	return cache_Control_Applicative_pure__1207371655
}

var cache_Control_Applicative_pure__1137267138 gopurs_runtime.Value
var once_Control_Applicative_pure__1137267138 sync.Once
func Get_Control_Applicative_pure__1137267138() gopurs_runtime.Value {
	once_Control_Applicative_pure__1137267138.Do(func() {
		cache_Control_Applicative_pure__1137267138 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__1137267138(uint32(__eta0_0_box.IntVal))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Control_Applicative_pure__1137267138
}

var cache_Control_Applicative_pure__26270882 gopurs_runtime.Value
var once_Control_Applicative_pure__26270882 sync.Once
func Get_Control_Applicative_pure__26270882() gopurs_runtime.Value {
	once_Control_Applicative_pure__26270882.Do(func() {
		cache_Control_Applicative_pure__26270882 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__26270882(__eta0_0_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Control_Applicative_pure__26270882
}

var cache_Control_Applicative_pure__4260911778 gopurs_runtime.Value
var once_Control_Applicative_pure__4260911778 sync.Once
func Get_Control_Applicative_pure__4260911778() gopurs_runtime.Value {
	once_Control_Applicative_pure__4260911778.Do(func() {
		cache_Control_Applicative_pure__4260911778 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__4260911778(__eta0_0_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Control_Applicative_pure__4260911778
}

var cache_Control_Applicative_pure__2822020226 gopurs_runtime.Value
var once_Control_Applicative_pure__2822020226 sync.Once
func Get_Control_Applicative_pure__2822020226() gopurs_runtime.Value {
	once_Control_Applicative_pure__2822020226.Do(func() {
		cache_Control_Applicative_pure__2822020226 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__2822020226(Rebox_Control_Applicative_138441832_1856409213(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta0_0_box)))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Control_Applicative_pure__2822020226
}

var cache_Control_Applicative_pure__3917743074 gopurs_runtime.Value
var once_Control_Applicative_pure__3917743074 sync.Once
func Get_Control_Applicative_pure__3917743074() gopurs_runtime.Value {
	once_Control_Applicative_pure__3917743074.Do(func() {
		cache_Control_Applicative_pure__3917743074 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__3917743074(__eta0_0_box.IntVal)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Control_Applicative_pure__3917743074
}

var cache_Control_Applicative_pure__1963495204 gopurs_runtime.Value
var once_Control_Applicative_pure__1963495204 sync.Once
func Get_Control_Applicative_pure__1963495204() gopurs_runtime.Value {
	once_Control_Applicative_pure__1963495204.Do(func() {
		cache_Control_Applicative_pure__1963495204 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Applicative_pure__1963495204(__eta0_0_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Control_Applicative_pure__1963495204
}

var cache_Control_Applicative_pure__1556572517 gopurs_runtime.Value
var once_Control_Applicative_pure__1556572517 sync.Once
func Get_Control_Applicative_pure__1556572517() gopurs_runtime.Value {
	once_Control_Applicative_pure__1556572517.Do(func() {
		cache_Control_Applicative_pure__1556572517 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__1556572517(Rebox_Control_Applicative_849153993_2957010232(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta0_0_box)))
})
	})
	return cache_Control_Applicative_pure__1556572517
}

var cache_Control_Applicative_pure__1144323781 gopurs_runtime.Value
var once_Control_Applicative_pure__1144323781 sync.Once
func Get_Control_Applicative_pure__1144323781() gopurs_runtime.Value {
	once_Control_Applicative_pure__1144323781.Do(func() {
		cache_Control_Applicative_pure__1144323781 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__1144323781(Rebox_Control_Applicative_849153993_3120380191(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta0_0_box)))
})
	})
	return cache_Control_Applicative_pure__1144323781
}

var cache_Control_Applicative_pure__417681477 gopurs_runtime.Value
var once_Control_Applicative_pure__417681477 sync.Once
func Get_Control_Applicative_pure__417681477() gopurs_runtime.Value {
	once_Control_Applicative_pure__417681477.Do(func() {
		cache_Control_Applicative_pure__417681477 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__417681477(__eta0_0_box)
})
	})
	return cache_Control_Applicative_pure__417681477
}

var cache_Control_Applicative_pure__3001339397 gopurs_runtime.Value
var once_Control_Applicative_pure__3001339397 sync.Once
func Get_Control_Applicative_pure__3001339397() gopurs_runtime.Value {
	once_Control_Applicative_pure__3001339397.Do(func() {
		cache_Control_Applicative_pure__3001339397 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__3001339397(Rebox_Control_Applicative_3094389156_1015660594(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta0_0_box)))
})
	})
	return cache_Control_Applicative_pure__3001339397
}

var cache_Control_Applicative_pure__2964015333 gopurs_runtime.Value
var once_Control_Applicative_pure__2964015333 sync.Once
func Get_Control_Applicative_pure__2964015333() gopurs_runtime.Value {
	once_Control_Applicative_pure__2964015333.Do(func() {
		cache_Control_Applicative_pure__2964015333 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__2964015333(__eta0_0_box)
})
	})
	return cache_Control_Applicative_pure__2964015333
}

var cache_Control_Applicative_pure__738246428 gopurs_runtime.Value
var once_Control_Applicative_pure__738246428 sync.Once
func Get_Control_Applicative_pure__738246428() gopurs_runtime.Value {
	once_Control_Applicative_pure__738246428.Do(func() {
		cache_Control_Applicative_pure__738246428 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__738246428(__eta0_0_box)
})
	})
	return cache_Control_Applicative_pure__738246428
}

var cache_Control_Applicative_pure__3252509724 gopurs_runtime.Value
var once_Control_Applicative_pure__3252509724 sync.Once
func Get_Control_Applicative_pure__3252509724() gopurs_runtime.Value {
	once_Control_Applicative_pure__3252509724.Do(func() {
		cache_Control_Applicative_pure__3252509724 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__3252509724(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta0_0_box))
})
	})
	return cache_Control_Applicative_pure__3252509724
}

var cache_Control_Applicative_pure__2873134748 gopurs_runtime.Value
var once_Control_Applicative_pure__2873134748 sync.Once
func Get_Control_Applicative_pure__2873134748() gopurs_runtime.Value {
	once_Control_Applicative_pure__2873134748.Do(func() {
		cache_Control_Applicative_pure__2873134748 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__2873134748(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta0_0_box))
})
	})
	return cache_Control_Applicative_pure__2873134748
}

var cache_Control_Applicative_pure__1238803548 gopurs_runtime.Value
var once_Control_Applicative_pure__1238803548 sync.Once
func Get_Control_Applicative_pure__1238803548() gopurs_runtime.Value {
	once_Control_Applicative_pure__1238803548.Do(func() {
		cache_Control_Applicative_pure__1238803548 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__1238803548(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta0_0_box))
})
	})
	return cache_Control_Applicative_pure__1238803548
}

var cache_Control_Applicative_pure__2779008252 gopurs_runtime.Value
var once_Control_Applicative_pure__2779008252 sync.Once
func Get_Control_Applicative_pure__2779008252() gopurs_runtime.Value {
	once_Control_Applicative_pure__2779008252.Do(func() {
		cache_Control_Applicative_pure__2779008252 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__2779008252(Rebox_Control_Applicative_3094389156_760483154(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta0_0_box)))
})
	})
	return cache_Control_Applicative_pure__2779008252
}

var cache_Control_Applicative_pure__2768125500 gopurs_runtime.Value
var once_Control_Applicative_pure__2768125500 sync.Once
func Get_Control_Applicative_pure__2768125500() gopurs_runtime.Value {
	once_Control_Applicative_pure__2768125500.Do(func() {
		cache_Control_Applicative_pure__2768125500 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__2768125500(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta0_0_box))
})
	})
	return cache_Control_Applicative_pure__2768125500
}

var cache_Control_Applicative_pure__1139843612 gopurs_runtime.Value
var once_Control_Applicative_pure__1139843612 sync.Once
func Get_Control_Applicative_pure__1139843612() gopurs_runtime.Value {
	once_Control_Applicative_pure__1139843612.Do(func() {
		cache_Control_Applicative_pure__1139843612 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__1139843612(Rebox_Control_Applicative_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta0_0_box)))
})
	})
	return cache_Control_Applicative_pure__1139843612
}

var cache_Control_Applicative_pure__2049216156 gopurs_runtime.Value
var once_Control_Applicative_pure__2049216156 sync.Once
func Get_Control_Applicative_pure__2049216156() gopurs_runtime.Value {
	once_Control_Applicative_pure__2049216156.Do(func() {
		cache_Control_Applicative_pure__2049216156 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__2049216156(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta0_0_box))
})
	})
	return cache_Control_Applicative_pure__2049216156
}

var cache_Control_Applicative_pure__3089689216 gopurs_runtime.Value
var once_Control_Applicative_pure__3089689216 sync.Once
func Get_Control_Applicative_pure__3089689216() gopurs_runtime.Value {
	once_Control_Applicative_pure__3089689216.Do(func() {
		cache_Control_Applicative_pure__3089689216 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__3089689216(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_0_0_box))
})
	})
	return cache_Control_Applicative_pure__3089689216
}

var cache_Control_Applicative_pure__1257624896 gopurs_runtime.Value
var once_Control_Applicative_pure__1257624896 sync.Once
func Get_Control_Applicative_pure__1257624896() gopurs_runtime.Value {
	once_Control_Applicative_pure__1257624896.Do(func() {
		cache_Control_Applicative_pure__1257624896 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__1257624896(Rebox_Control_Applicative_138441832_713281150(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_0_0_box)))
})
	})
	return cache_Control_Applicative_pure__1257624896
}

var cache_Control_Applicative_pure__985443996 gopurs_runtime.Value
var once_Control_Applicative_pure__985443996 sync.Once
func Get_Control_Applicative_pure__985443996() gopurs_runtime.Value {
	once_Control_Applicative_pure__985443996.Do(func() {
		cache_Control_Applicative_pure__985443996 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__985443996(__eta0_0_box)
})
	})
	return cache_Control_Applicative_pure__985443996
}

var cache_Control_Applicative_pure__1379658716 gopurs_runtime.Value
var once_Control_Applicative_pure__1379658716 sync.Once
func Get_Control_Applicative_pure__1379658716() gopurs_runtime.Value {
	once_Control_Applicative_pure__1379658716.Do(func() {
		cache_Control_Applicative_pure__1379658716 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__1379658716((__eta0_0_box.IntVal) != (0))
})
	})
	return cache_Control_Applicative_pure__1379658716
}

var cache_Control_Applicative_pure__3156000668 gopurs_runtime.Value
var once_Control_Applicative_pure__3156000668 sync.Once
func Get_Control_Applicative_pure__3156000668() gopurs_runtime.Value {
	once_Control_Applicative_pure__3156000668.Do(func() {
		cache_Control_Applicative_pure__3156000668 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__3156000668(__eta0_0_box)
})
	})
	return cache_Control_Applicative_pure__3156000668
}

var cache_Control_Applicative_pure__3258610304 gopurs_runtime.Value
var once_Control_Applicative_pure__3258610304 sync.Once
func Get_Control_Applicative_pure__3258610304() gopurs_runtime.Value {
	once_Control_Applicative_pure__3258610304.Do(func() {
		cache_Control_Applicative_pure__3258610304 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__3258610304(func() struct{
	isSuspended gopurs_runtime.Value
	join gopurs_runtime.Value
	kill gopurs_runtime.Value
	onComplete gopurs_runtime.Value
	run gopurs_runtime.Value
/*gopurs:record-v1:5:0069007300530075007300700065006e006400650064,006a006f0069006e,006b0069006c006c,006f006e0043006f006d0070006c006500740065,00720075006e*/
} {
					orig := __eta_norm_0_0_box
					_ = orig
					clone := struct{
	isSuspended gopurs_runtime.Value
	join gopurs_runtime.Value
	kill gopurs_runtime.Value
	onComplete gopurs_runtime.Value
	run gopurs_runtime.Value
/*gopurs:record-v1:5:0069007300530075007300700065006e006400650064,006a006f0069006e,006b0069006c006c,006f006e0043006f006d0070006c006500740065,00720075006e*/
}{}
					clone.isSuspended = gopurs_runtime.RecordGet(orig, "isSuspended")
					clone.join = gopurs_runtime.RecordGet(orig, "join")
					clone.kill = gopurs_runtime.RecordGet(orig, "kill")
					clone.onComplete = gopurs_runtime.RecordGet(orig, "onComplete")
					clone.run = gopurs_runtime.RecordGet(orig, "run")
					return clone
				}())
})
	})
	return cache_Control_Applicative_pure__3258610304
}

var cache_Control_Applicative_pure__2492778972 gopurs_runtime.Value
var once_Control_Applicative_pure__2492778972 sync.Once
func Get_Control_Applicative_pure__2492778972() gopurs_runtime.Value {
	once_Control_Applicative_pure__2492778972.Do(func() {
		cache_Control_Applicative_pure__2492778972 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__2492778972(func() struct{
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	read gopurs_runtime.Value
	view struct{
	availableOwner gopurs_runtime.Value
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	pending gopurs_runtime.Value
/*gopurs:record-v1:4:0061007600610069006c00610062006c0065004f0077006e00650072,006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,00700065006e00640069006e0067*/
}
/*gopurs:record-v1:4:006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,0072006500610064,0076006900650077*/
} {
					orig := __eta0_0_box
					_ = orig
					clone := struct{
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	read gopurs_runtime.Value
	view struct{
	availableOwner gopurs_runtime.Value
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	pending gopurs_runtime.Value
/*gopurs:record-v1:4:0061007600610069006c00610062006c0065004f0077006e00650072,006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,00700065006e00640069006e0067*/
}
/*gopurs:record-v1:4:006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,0072006500610064,0076006900650077*/
}{}
					clone.directive = gopurs_runtime.RecordGet(orig, "directive")
					clone.implementation = gopurs_runtime.RecordGet(orig, "implementation")
					clone.read = gopurs_runtime.RecordGet(orig, "read")
					clone.view = func() struct{
	availableOwner gopurs_runtime.Value
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	pending gopurs_runtime.Value
/*gopurs:record-v1:4:0061007600610069006c00610062006c0065004f0077006e00650072,006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,00700065006e00640069006e0067*/
} {
					orig := gopurs_runtime.RecordGet(orig, "view")
					_ = orig
					clone := struct{
	availableOwner gopurs_runtime.Value
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	pending gopurs_runtime.Value
/*gopurs:record-v1:4:0061007600610069006c00610062006c0065004f0077006e00650072,006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,00700065006e00640069006e0067*/
}{}
					clone.availableOwner = gopurs_runtime.RecordGet(orig, "availableOwner")
					clone.directive = gopurs_runtime.RecordGet(orig, "directive")
					clone.implementation = gopurs_runtime.RecordGet(orig, "implementation")
					clone.pending = gopurs_runtime.RecordGet(orig, "pending")
					return clone
				}()
					return clone
				}())
})
	})
	return cache_Control_Applicative_pure__2492778972
}

var cache_Control_Applicative_pure__2088919292 gopurs_runtime.Value
var once_Control_Applicative_pure__2088919292 sync.Once
func Get_Control_Applicative_pure__2088919292() gopurs_runtime.Value {
	once_Control_Applicative_pure__2088919292.Do(func() {
		cache_Control_Applicative_pure__2088919292 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__2088919292(__eta0_0_box)
})
	})
	return cache_Control_Applicative_pure__2088919292
}

var cache_Control_Applicative_pure__3641479109 gopurs_runtime.Value
var once_Control_Applicative_pure__3641479109 sync.Once
func Get_Control_Applicative_pure__3641479109() gopurs_runtime.Value {
	once_Control_Applicative_pure__3641479109.Do(func() {
		cache_Control_Applicative_pure__3641479109 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__3641479109(__eta0_0_box)
})
	})
	return cache_Control_Applicative_pure__3641479109
}

var cache_Control_Applicative_applicativeFn gopurs_runtime.Value
var once_Control_Applicative_applicativeFn sync.Once
func Get_Control_Applicative_applicativeFn() gopurs_runtime.Value {
	once_Control_Applicative_applicativeFn.Do(func() {
		cache_Control_Applicative_applicativeFn = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Control_Apply_applyFn()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Control_Apply_applyFn()
}), gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
})}))}
	})
	return cache_Control_Applicative_applicativeFn
}

var cache_Control_Applicative_pure__2056060789 gopurs_runtime.Value
var once_Control_Applicative_pure__2056060789 sync.Once
func Get_Control_Applicative_pure__2056060789() gopurs_runtime.Value {
	once_Control_Applicative_pure__2056060789.Do(func() {
		cache_Control_Applicative_pure__2056060789 = gopurs_runtime.Func2(func(__eta0_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__2056060789(__eta0_0_box, v_1_box)
})
	})
	return cache_Control_Applicative_pure__2056060789
}

var cache_Control_Applicative_unless gopurs_runtime.Value
var once_Control_Applicative_unless sync.Once
func Get_Control_Applicative_unless() gopurs_runtime.Value {
	once_Control_Applicative_unless.Do(func() {
		cache_Control_Applicative_unless = gopurs_runtime.Func3(func(dictApplicative_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, v1_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_unless(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0_box), (v_1_box.IntVal) != (0), v1_2_box)
})
	})
	return cache_Control_Applicative_unless
}

var cache_Control_Applicative_unless__3989841225 gopurs_runtime.Value
var once_Control_Applicative_unless__3989841225 sync.Once
func Get_Control_Applicative_unless__3989841225() gopurs_runtime.Value {
	once_Control_Applicative_unless__3989841225.Do(func() {
		cache_Control_Applicative_unless__3989841225 = gopurs_runtime.Func2(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_unless__3989841225((__eta0_0_box.IntVal) != (0), __eta1_1_box)
})
	})
	return cache_Control_Applicative_unless__3989841225
}

var cache_Control_Applicative_when gopurs_runtime.Value
var once_Control_Applicative_when sync.Once
func Get_Control_Applicative_when() gopurs_runtime.Value {
	once_Control_Applicative_when.Do(func() {
		cache_Control_Applicative_when = gopurs_runtime.Func3(func(dictApplicative_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, v1_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_when(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0_box), (v_1_box.IntVal) != (0), v1_2_box)
})
	})
	return cache_Control_Applicative_when
}

var cache_Control_Applicative_when__2320982390 gopurs_runtime.Value
var once_Control_Applicative_when__2320982390 sync.Once
func Get_Control_Applicative_when__2320982390() gopurs_runtime.Value {
	once_Control_Applicative_when__2320982390.Do(func() {
		cache_Control_Applicative_when__2320982390 = gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_when__2320982390((__eta_norm_1_0_box.IntVal) != (0), __eta_norm_0_1_box)
})
	})
	return cache_Control_Applicative_when__2320982390
}

var cache_Control_Applicative_when__3989841225 gopurs_runtime.Value
var once_Control_Applicative_when__3989841225 sync.Once
func Get_Control_Applicative_when__3989841225() gopurs_runtime.Value {
	once_Control_Applicative_when__3989841225.Do(func() {
		cache_Control_Applicative_when__3989841225 = gopurs_runtime.Func2(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_when__3989841225((__eta0_0_box.IntVal) != (0), __eta1_1_box)
})
	})
	return cache_Control_Applicative_when__3989841225
}

var cache_Control_Applicative_liftA1 gopurs_runtime.Value
var once_Control_Applicative_liftA1 sync.Once
func Get_Control_Applicative_liftA1() gopurs_runtime.Value {
	once_Control_Applicative_liftA1.Do(func() {
		cache_Control_Applicative_liftA1 = gopurs_runtime.Func3(func(dictApplicative_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0_box), f_1_box, a_2_box)
})
	})
	return cache_Control_Applicative_liftA1
}

var cache_Control_Applicative_applicativeProxy gopurs_runtime.Value
var once_Control_Applicative_applicativeProxy sync.Once
func Get_Control_Applicative_applicativeProxy() gopurs_runtime.Value {
	once_Control_Applicative_applicativeProxy.Do(func() {
		cache_Control_Applicative_applicativeProxy = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_3924528404_1439734649((&Constructor_Control_Applicative_Applicative[uint32]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1303115796_3741347833(Rebox_Control_Applicative_3741347833_1303115796(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Control_Apply_applyProxy()))))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1303115796_3741347833(Rebox_Control_Applicative_3741347833_1303115796(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Control_Apply_applyProxy()))))}
}), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: int64(513803634), UnsafePtr: nil}
})})))}
	})
	return cache_Control_Applicative_applicativeProxy
}

var cache_Control_Applicative_applicativeArray gopurs_runtime.Value
var once_Control_Applicative_applicativeArray sync.Once
func Get_Control_Applicative_applicativeArray() gopurs_runtime.Value {
	once_Control_Applicative_applicativeArray.Do(func() {
		cache_Control_Applicative_applicativeArray = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Control_Apply_applyArray()))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Control_Apply_applyArray()))}
}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array([]gopurs_runtime.Value{x_0})
})}))}
	})
	return cache_Control_Applicative_applicativeArray
}

type Constructor_Control_Applicative_Applicative[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}


//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f004100700070006c0069006300610074006900760065:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f004100700070006c0069006300610074006900760065005f004100700070006c0069006300610074006900760065
func init() {
	gopurs_runtime.StructGetters[1459134221] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Control_Applicative_Applicative[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "Apply0": return gopurs_runtime.Box(c.V0)
		case "pure": return gopurs_runtime.Box(c.V1)
		default: panic("Key not found in dictionary Constructor_Control_Applicative_Applicative: " + key)
		}
	}
}


func Call_Control_Applicative_Applicative_dollar_Dict(x_0 struct{
	Apply0 gopurs_runtime.Value
	pure gopurs_runtime.Value
/*gopurs:record-v1:2:004100700070006c00790030,0070007500720065*/
}) *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] {
return gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				orig := x_0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_10, orig.Apply0, orig.pure)
				}())
}

func Call_Control_Applicative_pure(dict_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) gopurs_runtime.Value {
return dict_0.V1
}

func Call_Control_Applicative_pure__2571743298(__eta0_0_loop *Constructor_Data_Maybe_Just[int64]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
pure__2571743298:
for {
if false { continue pure__2571743298 }
var __eta0_0 *Constructor_Data_Maybe_Just[int64] = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1170268447_3094389156(__eta0_0))})
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__3918900866(__eta0_0_loop *Constructor_Data_Maybe_Just[struct{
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
}]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
pure__3918900866:
for {
if false { continue pure__3918900866 }
var __eta0_0 *Constructor_Data_Maybe_Just[struct{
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
}] = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_2458673413_3094389156(__eta0_0))})
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__3593384866(__eta0_0_loop *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
pure__3593384866:
for {
if false { continue pure__3593384866 }
var __eta0_0 *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_797369175_138441832(__eta0_0))})
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__3089817154(__eta0_0_loop *Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
pure__3089817154:
for {
if false { continue pure__3089817154 }
var __eta0_0 *Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1183442294_138441832(__eta0_0))})
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__695703970(__eta0_0_loop *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
pure__695703970:
for {
if false { continue pure__695703970 }
var __eta0_0 *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_3103076375_138441832(__eta0_0))})
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__70612546(__eta0_0_loop uint32) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
pure__70612546:
for {
if false { continue pure__70612546 }
var __eta0_0 uint32 = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure"), gopurs_runtime.Value{Type: 9, IntVal: int64(__eta0_0), UnsafePtr: nil})
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__1375989314(__eta0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
pure__1375989314:
for {
if false { continue pure__1375989314 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure"), __eta0_0)
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__3338797954(__eta0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
pure__3338797954:
for {
if false { continue pure__3338797954 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure"), __eta0_0)
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__4233447106(__eta0_0_loop bool) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
pure__4233447106:
for {
if false { continue pure__4233447106 }
var __eta0_0 bool = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure"), gopurs_runtime.Bool(__eta0_0))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__2051486210(__eta0_0_loop struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}; V2 bool} {
pure__2051486210:
for {
if false { continue pure__2051486210 }
var __eta0_0 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
} = __eta0_0_loop
_ = __eta0_0
__callback_fn_0 := gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure")
_ = __callback_fn_0
__callback_arg_1 := __eta0_0
_ = __callback_arg_1
return func() struct{V0 gopurs_runtime.Value; V1 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}; V2 bool} {
				_v := func(__native_callback func(struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_0, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_1, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1044698560_3094389156(orig.lastLocalUse))})
				}())
}(gopurs_runtime.FunctionData[func(struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}) gopurs_runtime.Value](__callback_fn_0))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}; V2 bool}{V0: gopurs_runtime.Value{}, V1: func() struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
} {
					orig := (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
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
					clone.lastLocalUse = Rebox_Control_Applicative_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "lastLocalUse")))
					return clone
				}(), V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__3743521986(__eta0_0_loop struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}; V2 bool} {
pure__3743521986:
for {
if false { continue pure__3743521986 }
var __eta0_0 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
} = __eta0_0_loop
_ = __eta0_0
__callback_fn_0 := gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure")
_ = __callback_fn_0
__callback_arg_1 := __eta0_0
_ = __callback_arg_1
return func() struct{V0 gopurs_runtime.Value; V1 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}; V2 bool} {
				_v := func(__native_callback func(struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_2, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_1, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1044698560_3094389156(orig.hasEscapingUseContext))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1170268447_3094389156(orig.maxUses))})
				}())
}(gopurs_runtime.FunctionData[func(struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}) gopurs_runtime.Value](__callback_fn_0))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}; V2 bool}{V0: gopurs_runtime.Value{}, V1: func() struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
} {
					orig := (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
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
					clone.hasEscapingUseContext = Rebox_Control_Applicative_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "hasEscapingUseContext")))
					clone.maxUses = Rebox_Control_Applicative_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "maxUses")))
					return clone
				}(), V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__4126047938(__eta0_0_loop struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool} {
pure__4126047938:
for {
if false { continue pure__4126047938 }
var __eta0_0 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
} = __eta0_0_loop
_ = __eta0_0
__callback_fn_0 := gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure")
_ = __callback_fn_0
__callback_arg_1 := __eta0_0
_ = __callback_arg_1
return func() struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool} {
				_v := func(__native_callback func(struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_3, gopurs_runtime.IntArray(orig.args), func() gopurs_runtime.Value {
					arr := orig.fqn
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}())
}(gopurs_runtime.FunctionData[func(struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}) gopurs_runtime.Value](__callback_fn_0))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool}{V0: gopurs_runtime.Value{}, V1: func() struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
} {
					orig := (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}{}
					clone.args = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "args"))
					clone.fqn = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "fqn"))
					return clone
				}(), V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__3862701346(__eta0_0_loop struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool} {
pure__3862701346:
for {
if false { continue pure__3862701346 }
var __eta0_0 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
} = __eta0_0_loop
_ = __eta0_0
__callback_fn_0 := gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure")
_ = __callback_fn_0
__callback_arg_1 := __eta0_0
_ = __callback_arg_1
return func() struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool} {
				_v := func(__native_callback func(struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_4, gopurs_runtime.Str(orig.label), gopurs_runtime.Int(orig.typeId))
				}())
}(gopurs_runtime.FunctionData[func(struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}) gopurs_runtime.Value](__callback_fn_0))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool}{V0: gopurs_runtime.Value{}, V1: func() struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
} {
					orig := (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}{}
					clone.label = gopurs_runtime.RecordGet(orig, "label").StrVal()
					clone.typeId = gopurs_runtime.RecordGet(orig, "typeId").IntVal
					return clone
				}(), V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__2892680514(__eta0_0_loop struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V2 bool} {
pure__2892680514:
for {
if false { continue pure__2892680514 }
var __eta0_0 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} = __eta0_0_loop
_ = __eta0_0
__callback_fn_0 := gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure")
_ = __callback_fn_0
__callback_arg_1 := __eta0_0
_ = __callback_arg_1
return func() struct{V0 gopurs_runtime.Value; V1 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V2 bool} {
				_v := func(__native_callback func(struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
}(gopurs_runtime.FunctionData[func(struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}) gopurs_runtime.Value](__callback_fn_0))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V2 bool}{V0: gopurs_runtime.Value{}, V1: func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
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
				}(), V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__3601564770(__eta0_0_loop struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}; V2 bool} {
pure__3601564770:
for {
if false { continue pure__3601564770 }
var __eta0_0 struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} = __eta0_0_loop
_ = __eta0_0
__callback_fn_0 := gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure")
_ = __callback_fn_0
__callback_arg_1 := __eta0_0
_ = __callback_arg_1
return func() struct{V0 gopurs_runtime.Value; V1 struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}; V2 bool} {
				_v := func(__native_callback func(struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_6, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}())
}(gopurs_runtime.FunctionData[func(struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}) gopurs_runtime.Value](__callback_fn_0))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}; V2 bool}{V0: gopurs_runtime.Value{}, V1: func() struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					orig := (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}{}
					clone.fields = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "fields"))
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					return clone
				}(), V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__1051082914(__eta0_0_loop struct{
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
}) struct{V0 gopurs_runtime.Value; V1 struct{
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
}; V2 bool} {
pure__1051082914:
for {
if false { continue pure__1051082914 }
var __eta0_0 struct{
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
} = __eta0_0_loop
_ = __eta0_0
__callback_fn_0 := gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure")
_ = __callback_fn_0
__callback_arg_1 := __eta0_0
_ = __callback_arg_1
return func() struct{V0 gopurs_runtime.Value; V1 struct{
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
}; V2 bool} {
				_v := func(__native_callback func(struct{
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
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
					arr := orig.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_7, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_797369175_138441832(v))} }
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
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_8, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_6, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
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
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_9, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}())
}(gopurs_runtime.FunctionData[func(struct{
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
}) gopurs_runtime.Value](__callback_fn_0))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 struct{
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
}; V2 bool}{V0: gopurs_runtime.Value{}, V1: func() struct{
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
					orig := (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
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
				}(), V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 struct{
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
}; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct{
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
}{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__2113024610(__eta0_0_loop struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}; V2 bool} {
pure__2113024610:
for {
if false { continue pure__2113024610 }
var __eta0_0 struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} = __eta0_0_loop
_ = __eta0_0
__callback_fn_0 := gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure")
_ = __callback_fn_0
__callback_arg_1 := __eta0_0
_ = __callback_arg_1
return func() struct{V0 gopurs_runtime.Value; V1 struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}; V2 bool} {
				_v := func(__native_callback func(struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_8, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_6, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}())
}(gopurs_runtime.FunctionData[func(struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}) gopurs_runtime.Value](__callback_fn_0))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}; V2 bool}{V0: gopurs_runtime.Value{}, V1: func() struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					orig := (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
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
				}(), V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__1520826690(__eta0_0_loop struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}; V2 bool} {
pure__1520826690:
for {
if false { continue pure__1520826690 }
var __eta0_0 struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} = __eta0_0_loop
_ = __eta0_0
__callback_fn_0 := gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure")
_ = __callback_fn_0
__callback_arg_1 := __eta0_0
_ = __callback_arg_1
return func() struct{V0 gopurs_runtime.Value; V1 struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}; V2 bool} {
				_v := func(__native_callback func(struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_7, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}())
}(gopurs_runtime.FunctionData[func(struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}) gopurs_runtime.Value](__callback_fn_0))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}; V2 bool}{V0: gopurs_runtime.Value{}, V1: func() struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					orig := (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}(), V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__3068850850(__eta0_0_loop struct{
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
}) struct{V0 gopurs_runtime.Value; V1 struct{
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
}; V2 bool} {
pure__3068850850:
for {
if false { continue pure__3068850850 }
var __eta0_0 struct{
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
} = __eta0_0_loop
_ = __eta0_0
__callback_fn_0 := gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure")
_ = __callback_fn_0
__callback_arg_1 := __eta0_0
_ = __callback_arg_1
return func() struct{V0 gopurs_runtime.Value; V1 struct{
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
}; V2 bool} {
				_v := func(__native_callback func(struct{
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
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_9, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}())
}(gopurs_runtime.FunctionData[func(struct{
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
}) gopurs_runtime.Value](__callback_fn_0))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 struct{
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
}; V2 bool}{V0: gopurs_runtime.Value{}, V1: func() struct{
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
					orig := (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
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
				}(), V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 struct{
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
}; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct{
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
}{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__2387439490(__eta0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
pure__2387439490:
for {
if false { continue pure__2387439490 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Data_Either_applicativeEither(), "pure"), __eta0_0)
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_Control_Applicative_pure__3632964551(__eta0_0_loop gopurs_runtime.Value) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
pure__3632964551:
for {
if false { continue pure__3632964551 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply(Rebox_Control_Applicative_1439734649_2870828117(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeList())).V1, __eta0_0))
}
}

func Call_Control_Applicative_pure__1207371655(__eta0_0_loop gopurs_runtime.Value) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
pure__1207371655:
for {
if false { continue pure__1207371655 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply(Rebox_Control_Applicative_1439734649_2870828117(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeList())).V1, __eta0_0))
}
}

func Call_Control_Applicative_pure__1137267138(__eta0_0_loop uint32) struct{V0 gopurs_runtime.Value; V1 bool} {
pure__1137267138:
for {
if false { continue pure__1137267138 }
var __eta0_0 uint32 = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply(Rebox_Control_Applicative_1439734649_649684152(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe())).V1, gopurs_runtime.Value{Type: 9, IntVal: int64(__eta0_0), UnsafePtr: nil})
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Control_Applicative_pure__26270882(__eta0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 bool} {
pure__26270882:
for {
if false { continue pure__26270882 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply(Rebox_Control_Applicative_1439734649_649684152(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe())).V1, __eta0_0)
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Control_Applicative_pure__4260911778(__eta0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 bool} {
pure__4260911778:
for {
if false { continue pure__4260911778 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply(Rebox_Control_Applicative_1439734649_649684152(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe())).V1, __eta0_0)
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Control_Applicative_pure__2822020226(__eta0_0_loop *Constructor_Data_Tuple_Tuple[struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}, []gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
pure__2822020226:
for {
if false { continue pure__2822020226 }
var __eta0_0 *Constructor_Data_Tuple_Tuple[struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}, []gopurs_runtime.Value] = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply(Rebox_Control_Applicative_1439734649_649684152(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe())).V1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1856409213_138441832(__eta0_0))})
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Control_Applicative_pure__3917743074(__eta0_0_loop int64) struct{V0 gopurs_runtime.Value; V1 bool} {
pure__3917743074:
for {
if false { continue pure__3917743074 }
var __eta0_0 int64 = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply(Rebox_Control_Applicative_1439734649_649684152(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe())).V1, gopurs_runtime.Int(__eta0_0))
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Control_Applicative_pure__1963495204(__eta0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 bool} {
pure__1963495204:
for {
if false { continue pure__1963495204 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Rebox_Control_Applicative_2307501113_673668088(gopurs_runtime.CoerceToStruct[Constructor_Control_Alternative_Alternative[gopurs_runtime.Value]](Get_Data_Maybe_alternativeMaybe())).V0, gopurs_runtime.Value{}), "pure"), __eta0_0)
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Control_Applicative_pure__1556572517(__eta0_0_loop *Constructor_Data_List_Types_Cons[[]*Constructor_Data_Maybe_Just[struct{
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
}]]) gopurs_runtime.Value {
pure__1556572517:
for {
if false { continue pure__1556572517 }
var __eta0_0 *Constructor_Data_List_Types_Cons[[]*Constructor_Data_Maybe_Just[struct{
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
}]] = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_Aff_applicativeAff()).V1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_2957010232_849153993(__eta0_0))})
}
}

func Call_Control_Applicative_pure__1144323781(__eta0_0_loop *Constructor_Data_List_Types_Cons[struct{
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
}]) gopurs_runtime.Value {
pure__1144323781:
for {
if false { continue pure__1144323781 }
var __eta0_0 *Constructor_Data_List_Types_Cons[struct{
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
}] = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_Aff_applicativeAff()).V1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_3120380191_849153993(__eta0_0))})
}
}

func Call_Control_Applicative_pure__417681477(__eta0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
pure__417681477:
for {
if false { continue pure__417681477 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_Aff_applicativeAff()).V1, __eta0_0)
}
}

func Call_Control_Applicative_pure__3001339397(__eta0_0_loop *Constructor_Data_Maybe_Just[struct{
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
}]) gopurs_runtime.Value {
pure__3001339397:
for {
if false { continue pure__3001339397 }
var __eta0_0 *Constructor_Data_Maybe_Just[struct{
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
}] = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_Aff_applicativeAff()).V1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1015660594_3094389156(__eta0_0))})
}
}

func Call_Control_Applicative_pure__2964015333(__eta0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
pure__2964015333:
for {
if false { continue pure__2964015333 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_Aff_applicativeAff()).V1, __eta0_0)
}
}

func Call_Control_Applicative_pure__738246428(__eta0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
pure__738246428:
for {
if false { continue pure__738246428 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, __eta0_0)
}
}

func Call_Control_Applicative_pure__3252509724(__eta0_0_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
pure__3252509724:
for {
if false { continue pure__3252509724 }
var __eta0_0 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__eta0_0)})
}
}

func Call_Control_Applicative_pure__2873134748(__eta0_0_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
pure__2873134748:
for {
if false { continue pure__2873134748 }
var __eta0_0 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__eta0_0)})
}
}

func Call_Control_Applicative_pure__1238803548(__eta0_0_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
pure__1238803548:
for {
if false { continue pure__1238803548 }
var __eta0_0 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__eta0_0)})
}
}

func Call_Control_Applicative_pure__2779008252(__eta0_0_loop *Constructor_Data_Maybe_Just[*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
}]]) gopurs_runtime.Value {
pure__2779008252:
for {
if false { continue pure__2779008252 }
var __eta0_0 *Constructor_Data_Maybe_Just[*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
}]] = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_760483154_3094389156(__eta0_0))})
}
}

func Call_Control_Applicative_pure__2768125500(__eta0_0_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
pure__2768125500:
for {
if false { continue pure__2768125500 }
var __eta0_0 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__eta0_0)})
}
}

func Call_Control_Applicative_pure__1139843612(__eta0_0_loop *Constructor_Data_Maybe_Just[string]) gopurs_runtime.Value {
pure__1139843612:
for {
if false { continue pure__1139843612 }
var __eta0_0 *Constructor_Data_Maybe_Just[string] = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_742090555_3094389156(__eta0_0))})
}
}

func Call_Control_Applicative_pure__2049216156(__eta0_0_loop *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
pure__2049216156:
for {
if false { continue pure__2049216156 }
var __eta0_0 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(__eta0_0)})
}
}

func Call_Control_Applicative_pure__3089689216(__eta_norm_0_0_loop *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
pure__3089689216:
for {
if false { continue pure__3089689216 }
var __eta_norm_0_0 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(__eta_norm_0_0)})
}
}

func Call_Control_Applicative_pure__1257624896(__eta_norm_0_0_loop *Constructor_Data_Tuple_Tuple[struct{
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
}, gopurs_runtime.Value]) gopurs_runtime.Value {
pure__1257624896:
for {
if false { continue pure__1257624896 }
var __eta_norm_0_0 *Constructor_Data_Tuple_Tuple[struct{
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
}, gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_713281150_138441832(__eta_norm_0_0))})
}
}

func Call_Control_Applicative_pure__985443996(__eta0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
pure__985443996:
for {
if false { continue pure__985443996 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, __eta0_0)
}
}

func Call_Control_Applicative_pure__1379658716(__eta0_0_loop bool) gopurs_runtime.Value {
pure__1379658716:
for {
if false { continue pure__1379658716 }
var __eta0_0 bool = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, gopurs_runtime.Bool(__eta0_0))
}
}

func Call_Control_Applicative_pure__3156000668(__eta0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
pure__3156000668:
for {
if false { continue pure__3156000668 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, __eta0_0)
}
}

func Call_Control_Applicative_pure__3258610304(__eta_norm_0_0_loop struct{
	isSuspended gopurs_runtime.Value
	join gopurs_runtime.Value
	kill gopurs_runtime.Value
	onComplete gopurs_runtime.Value
	run gopurs_runtime.Value
/*gopurs:record-v1:5:0069007300530075007300700065006e006400650064,006a006f0069006e,006b0069006c006c,006f006e0043006f006d0070006c006500740065,00720075006e*/
}) gopurs_runtime.Value {
pure__3258610304:
for {
if false { continue pure__3258610304 }
var __eta_norm_0_0 struct{
	isSuspended gopurs_runtime.Value
	join gopurs_runtime.Value
	kill gopurs_runtime.Value
	onComplete gopurs_runtime.Value
	run gopurs_runtime.Value
/*gopurs:record-v1:5:0069007300530075007300700065006e006400650064,006a006f0069006e,006b0069006c006c,006f006e0043006f006d0070006c006500740065,00720075006e*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, func() gopurs_runtime.Value {
				orig := __eta_norm_0_0
				_ = orig
				return gopurs_runtime.RecordShape5(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_11, orig.isSuspended, orig.join, orig.kill, orig.onComplete, orig.run)
				}())
}
}

func Call_Control_Applicative_pure__2492778972(__eta0_0_loop struct{
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	read gopurs_runtime.Value
	view struct{
	availableOwner gopurs_runtime.Value
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	pending gopurs_runtime.Value
/*gopurs:record-v1:4:0061007600610069006c00610062006c0065004f0077006e00650072,006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,00700065006e00640069006e0067*/
}
/*gopurs:record-v1:4:006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,0072006500610064,0076006900650077*/
}) gopurs_runtime.Value {
pure__2492778972:
for {
if false { continue pure__2492778972 }
var __eta0_0 struct{
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	read gopurs_runtime.Value
	view struct{
	availableOwner gopurs_runtime.Value
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	pending gopurs_runtime.Value
/*gopurs:record-v1:4:0061007600610069006c00610062006c0065004f0077006e00650072,006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,00700065006e00640069006e0067*/
}
/*gopurs:record-v1:4:006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,0072006500610064,0076006900650077*/
} = __eta0_0_loop
_ = __eta0_0
__callback_fn_0 := gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
_ = __callback_fn_0
__callback_arg_1 := __eta0_0
_ = __callback_arg_1
return func(__native_callback func(struct{
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	read gopurs_runtime.Value
	view struct{
	availableOwner gopurs_runtime.Value
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	pending gopurs_runtime.Value
/*gopurs:record-v1:4:0061007600610069006c00610062006c0065004f0077006e00650072,006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,00700065006e00640069006e0067*/
}
/*gopurs:record-v1:4:006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,0072006500610064,0076006900650077*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_12, orig.directive, orig.implementation, orig.read, func() gopurs_runtime.Value {
				orig := orig.view
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_13, orig.availableOwner, orig.directive, orig.implementation, orig.pending)
				}())
				}())
}(gopurs_runtime.FunctionData[func(struct{
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	read gopurs_runtime.Value
	view struct{
	availableOwner gopurs_runtime.Value
	directive gopurs_runtime.Value
	implementation gopurs_runtime.Value
	pending gopurs_runtime.Value
/*gopurs:record-v1:4:0061007600610069006c00610062006c0065004f0077006e00650072,006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,00700065006e00640069006e0067*/
}
/*gopurs:record-v1:4:006400690072006500630074006900760065,0069006d0070006c0065006d0065006e0074006100740069006f006e,0072006500610064,0076006900650077*/
}) gopurs_runtime.Value](__callback_fn_0))
}
}

func Call_Control_Applicative_pure__2088919292(__eta0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
pure__2088919292:
for {
if false { continue pure__2088919292 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, __eta0_0)
}
}

func Call_Control_Applicative_pure__3641479109(__eta0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
pure__3641479109:
for {
if false { continue pure__3641479109 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Alternative_Alternative[gopurs_runtime.Value]](Get_Control_Alternative_alternativeArray()).V0, gopurs_runtime.Value{}), "pure"), __eta0_0)
}
}

func Call_Control_Applicative_pure__2056060789(__eta0_0_loop gopurs_runtime.Value, v_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
pure__2056060789:
for {
if false { continue pure__2056060789 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
return __eta0_0
}
}

func Call_Control_Applicative_unless(dictApplicative_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value], v_1 bool, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_1) != (true) {
__t0 = v1_2
goto end_branch_0
} else {

}
}
{
if v_1 {
__t0 = gopurs_runtime.Apply(dictApplicative_0.V1, Get_Data_Unit_unit())
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Control_Applicative_unless__3989841225(__eta0_0_loop bool, __eta1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
unless__3989841225:
for {
if false { continue unless__3989841225 }
var __eta0_0 bool = __eta0_0_loop
_ = __eta0_0
var __eta1_1 gopurs_runtime.Value = __eta1_1_loop
_ = __eta1_1
var __t0 gopurs_runtime.Value
{
if (__eta0_0) != (true) {
__t0 = __eta1_1
goto end_branch_0
} else {

}
}
{
if __eta0_0 {
__t0 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, Get_Data_Unit_unit())
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_Control_Applicative_when(dictApplicative_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value], v_1 bool, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if v_1 {
__t0 = v1_2
goto end_branch_0
} else {

}
}
{
__t0 = gopurs_runtime.Apply(dictApplicative_0.V1, Get_Data_Unit_unit())
}
end_branch_0:
return __t0
}

func Call_Control_Applicative_when__2320982390(__eta_norm_1_0_loop bool, __eta_norm_0_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
when__2320982390:
for {
if false { continue when__2320982390 }
var __eta_norm_1_0 bool = __eta_norm_1_0_loop
_ = __eta_norm_1_0
var __eta_norm_0_1 gopurs_runtime.Value = __eta_norm_0_1_loop
_ = __eta_norm_0_1
var __t0 gopurs_runtime.Value
{
if __eta_norm_1_0 {
__t0 = __eta_norm_0_1
goto end_branch_0
} else {

}
}
{
if (__eta_norm_1_0) != (true) {
__t0 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_Aff_applicativeAff()).V1, Get_Data_Unit_unit())
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_Control_Applicative_when__3989841225(__eta0_0_loop bool, __eta1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
when__3989841225:
for {
if false { continue when__3989841225 }
var __eta0_0 bool = __eta0_0_loop
_ = __eta0_0
var __eta1_1 gopurs_runtime.Value = __eta1_1_loop
_ = __eta1_1
var __t0 gopurs_runtime.Value
{
if __eta0_0 {
__t0 = __eta1_1
goto end_branch_0
} else {

}
}
{
if (__eta0_0) != (true) {
__t0 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, Get_Data_Unit_unit())
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_Control_Applicative_liftA1(dictApplicative_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value], f_1 gopurs_runtime.Value, a_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictApplicative_0.V0, gopurs_runtime.Value{}), "apply"), gopurs_runtime.Apply(dictApplicative_0.V1, f_1), a_2)
}

func Rebox_Control_Applicative_1015660594_3094389156(in *Constructor_Data_Maybe_Just[struct{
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
				return gopurs_runtime.RecordShape4(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_7, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_797369175_138441832(v))} }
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
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_8, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_6, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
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
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_9, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}()
	return out
}

func Rebox_Control_Applicative_1044698560_3094389156(in *Constructor_Data_Maybe_Just[bool]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Bool(in.V0)
	return out
}

func Rebox_Control_Applicative_1170268447_3094389156(in *Constructor_Data_Maybe_Just[int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Int(in.V0)
	return out
}

func Rebox_Control_Applicative_1183442294_138441832(in *Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
		out.V1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(in.V1)}
	return out
}

func Rebox_Control_Applicative_1303115796_3741347833(in *Constructor_Control_Apply_Apply[uint32]) *Constructor_Control_Apply_Apply[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Control_Apply_Apply[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Control_Applicative_138441832_1183442294(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]]{}
		out.V0 = in.V0.StrVal()
		out.V1 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](in.V1)
	return out
}

func Rebox_Control_Applicative_138441832_1856409213(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}, []gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}, []gopurs_runtime.Value]{}
		out.V0 = func() struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					orig := in.V0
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}()
		out.V1 = gopurs_runtime.ArrayValues(in.V1)
	return out
}

func Rebox_Control_Applicative_138441832_3103076375(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{}
		out.V0 = in.V0.StrVal()
		out.V1 = in.V1
	return out
}

func Rebox_Control_Applicative_138441832_713281150(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[struct{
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
}, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[struct{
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
}, gopurs_runtime.Value]{}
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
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
		out.V1 = in.V1
	return out
}

func Rebox_Control_Applicative_138441832_797369175(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.UnboxStringArray(in.V0)
		out.V1 = gopurs_runtime.ArrayValues(in.V1)
	return out
}

func Rebox_Control_Applicative_1439734649_2870828117(in *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) *Constructor_Control_Applicative_Applicative[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Control_Applicative_Applicative[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Control_Applicative_1439734649_649684152(in *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) *Constructor_Control_Applicative_Applicative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Control_Applicative_Applicative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Control_Applicative_154567808_3094389156(in *Constructor_Data_Maybe_Just[struct{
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
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_2, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_1, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1044698560_3094389156(orig.hasEscapingUseContext))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1170268447_3094389156(orig.maxUses))})
				}()
	return out
}

func Rebox_Control_Applicative_1856409213_138441832(in *Constructor_Data_Tuple_Tuple[struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_7, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}()
		out.V1 = gopurs_runtime.Array(in.V1)
	return out
}

func Rebox_Control_Applicative_2307501113_673668088(in *Constructor_Control_Alternative_Alternative[gopurs_runtime.Value]) *Constructor_Control_Alternative_Alternative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Control_Alternative_Alternative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Control_Applicative_2338568239_3072265762(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
				return gopurs_runtime.RecordShape4(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_14, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_9, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()
		out.V1 = in.V1
	return out
}

func Rebox_Control_Applicative_2458673413_3094389156(in *Constructor_Data_Maybe_Just[struct{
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
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_15, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_154567808_3094389156(orig.bindingUsage))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_4260533713_3094389156(orig.variableUse))})
				}()
	return out
}

func Rebox_Control_Applicative_2957010232_849153993(in *Constructor_Data_List_Types_Cons[[]*Constructor_Data_Maybe_Just[struct{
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
}]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
					arr := in.V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1015660594_3094389156(v))} }
					return gopurs_runtime.Array(boxed)
				}()
		out.V1 = Rebox_Control_Applicative_2957010232_849153993(in.V1)
	return out
}

func Rebox_Control_Applicative_3072265762_2338568239(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
					clone.sourceUsage = Rebox_Control_Applicative_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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

func Rebox_Control_Applicative_3094389156_1015660594(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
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

func Rebox_Control_Applicative_3094389156_1044698560(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[bool] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[bool]{}
		out.V0 = (in.V0.IntVal) != (0)
	return out
}

func Rebox_Control_Applicative_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[int64]{}
		out.V0 = in.V0.IntVal
	return out
}

func Rebox_Control_Applicative_3094389156_154567808(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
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
					clone.hasEscapingUseContext = Rebox_Control_Applicative_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "hasEscapingUseContext")))
					clone.maxUses = Rebox_Control_Applicative_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "maxUses")))
					return clone
				}()
	return out
}

func Rebox_Control_Applicative_3094389156_2458673413(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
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
					clone.bindingUsage = Rebox_Control_Applicative_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "bindingUsage")))
					clone.variableUse = Rebox_Control_Applicative_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "variableUse")))
					return clone
				}()
	return out
}

func Rebox_Control_Applicative_3094389156_4260533713(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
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
					clone.lastLocalUse = Rebox_Control_Applicative_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "lastLocalUse")))
					return clone
				}()
	return out
}

func Rebox_Control_Applicative_3094389156_742090555(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[string] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[string]{}
		out.V0 = in.V0.StrVal()
	return out
}

func Rebox_Control_Applicative_3094389156_760483154(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
}]] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
}]]{}
		out.V0 = Rebox_Control_Applicative_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](in.V0))
	return out
}

func Rebox_Control_Applicative_3103076375_138441832(in *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
		out.V1 = in.V1
	return out
}

func Rebox_Control_Applicative_3120380191_849153993(in *Constructor_Data_List_Types_Cons[struct{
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
}]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
					arr := orig.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_7, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_797369175_138441832(v))} }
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
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_8, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_6, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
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
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_9, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}()
		out.V1 = Rebox_Control_Applicative_3120380191_849153993(in.V1)
	return out
}

func Rebox_Control_Applicative_3741347833_1303115796(in *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) *Constructor_Control_Apply_Apply[uint32] {
	if in == nil { return nil }
	return (*Constructor_Control_Apply_Apply[uint32])(unsafe.Pointer(in))
}

func Rebox_Control_Applicative_3924528404_1439734649(in *Constructor_Control_Applicative_Applicative[uint32]) *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Control_Applicative_Applicative[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Control_Applicative_4260533713_3094389156(in *Constructor_Data_Maybe_Just[struct{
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
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_0, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_1, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1044698560_3094389156(orig.lastLocalUse))})
				}()
	return out
}

func Rebox_Control_Applicative_572372382_883869363(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
					clone.sourceUsage = Rebox_Control_Applicative_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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

func Rebox_Control_Applicative_713281150_138441832(in *Constructor_Data_Tuple_Tuple[struct{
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
}, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
					arr := orig.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_7, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_797369175_138441832(v))} }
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
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_8, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_6, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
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
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_9, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}()
		out.V1 = in.V1
	return out
}

func Rebox_Control_Applicative_742090555_3094389156(in *Constructor_Data_Maybe_Just[string]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
	return out
}

func Rebox_Control_Applicative_760483154_3094389156(in *Constructor_Data_Maybe_Just[*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
}]]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_883869363_572372382(in.V0))}
	return out
}

func Rebox_Control_Applicative_797369175_138441832(in *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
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

func Rebox_Control_Applicative_849153993_2957010232(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[[]*Constructor_Data_Maybe_Just[struct{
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
}]] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[[]*Constructor_Data_Maybe_Just[struct{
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
}]]{}
		out.V0 = func() []*Constructor_Data_Maybe_Just[struct{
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
					arr := gopurs_runtime.ArrayValues(in.V0)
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_3094389156_1015660594(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
		out.V1 = Rebox_Control_Applicative_849153993_2957010232(in.V1)
	return out
}

func Rebox_Control_Applicative_849153993_3120380191(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[struct{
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
	out := &Constructor_Data_List_Types_Cons[struct{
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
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
					for i, v := range arr { unboxed[i] = Rebox_Control_Applicative_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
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
		out.V1 = Rebox_Control_Applicative_849153993_3120380191(in.V1)
	return out
}

func Rebox_Control_Applicative_883869363_572372382(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
				return gopurs_runtime.RecordShape4(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_14, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_9, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()
		out.V1 = in.V1
		out.V2 = in.V2
	return out
}



var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_0 = gopurs_runtime.InternRecordKeys2("binding", "lastLocalUse")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_1 = gopurs_runtime.InternRecordKeys2("bindingId", "moduleName")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_2 = gopurs_runtime.InternRecordKeys3("binding", "hasEscapingUseContext", "maxUses")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_3 = gopurs_runtime.InternRecordKeys2("args", "fqn")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_4 = gopurs_runtime.InternRecordKeys2("label", "typeId")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_5 = gopurs_runtime.InternRecordKeys2("column", "line")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_6 = gopurs_runtime.InternRecordKeys2("fields", "name")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_7 = gopurs_runtime.InternRecordKeys4("methods", "name", "superclasses", "vars")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_8 = gopurs_runtime.InternRecordKeys3("constructors", "name", "vars")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_9 = gopurs_runtime.InternRecordKeys3("end", "path", "start")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_10 = gopurs_runtime.InternRecordKeys2("Apply0", "pure")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_11 = gopurs_runtime.InternRecordKeys5("isSuspended", "join", "kill", "onComplete", "run")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_12 = gopurs_runtime.InternRecordKeys4("directive", "implementation", "read", "view")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_13 = gopurs_runtime.InternRecordKeys4("availableOwner", "directive", "implementation", "pending")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_14 = gopurs_runtime.InternRecordKeys4("meta", "sourceUsage", "span", "type")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_15 = gopurs_runtime.InternRecordKeys2("bindingUsage", "variableUse")
