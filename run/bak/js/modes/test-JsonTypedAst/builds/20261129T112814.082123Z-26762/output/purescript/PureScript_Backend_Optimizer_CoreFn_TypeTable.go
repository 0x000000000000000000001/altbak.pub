package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_go__map gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_go__map sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_go__map() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_go__map.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_go__map = gopurs_runtime.RecordGet(Get_Data_Either_functorEither(), "map")
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_go__map
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map__323263676 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map__323263676 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_map__323263676() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map__323263676.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map__323263676 = gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_map__323263676(__eta_norm_1_unused_0_box, __eta_norm_0_1_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map__323263676
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind = Get_Control_Bind_bind__2617037578()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind1 = Get_Control_Bind_bind__1908117354()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind1
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_toEnum gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_toEnum sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_toEnum() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_toEnum.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_toEnum = Get_Data_Enum_toEnum__1787937256()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_toEnum
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse = func() gopurs_runtime.Value {
traverseEither_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_0
_ = traverseEither_arg_0
traverseEither_arg_1 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_1
_ = traverseEither_arg_1
return gopurs_runtime.Func2(func(traverseEither_callback_2 gopurs_runtime.Value, traverseEither_input_2 gopurs_runtime.Value) gopurs_runtime.Value {
traverseEither_values_2 := gopurs_runtime.ArrayValues(traverseEither_input_2)
_ = traverseEither_values_2
traverseEither_output_2 := make([]gopurs_runtime.Value, len(traverseEither_values_2))
_ = traverseEither_output_2
traverseEither_firstError_2 := gopurs_runtime.Value{}
_ = traverseEither_firstError_2
traverseEither_failed_2 := false
_ = traverseEither_failed_2
for traverseEither_index_2, traverseEither_value_2 := range traverseEither_values_2 {
traverseEither_result_2 := gopurs_runtime.Apply(traverseEither_callback_2, traverseEither_value_2)
_ = traverseEither_result_2
if (traverseEither_result_2.Type == 9 && traverseEither_result_2.IntVal == 2465973597) {
traverseEither_output_2[traverseEither_index_2] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_2.UnsafePtr).V0
} else {
if (traverseEither_result_2.Type == 9 && traverseEither_result_2.IntVal == 3711209382) {
if !(traverseEither_failed_2) {
traverseEither_firstError_2 = traverseEither_result_2
traverseEither_failed_2 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_2 {
return traverseEither_firstError_2
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_2), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
}()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(v_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeNumber gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeNumber sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeNumber() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeNumber.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeNumber = gopurs_runtime.Apply6(Get_Data_Argonaut_Core_caseJson(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeNumber
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt = gopurs_runtime.Func(func(json_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt(json_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeCodeUnit gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeCodeUnit sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeCodeUnit() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeCodeUnit.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeCodeUnit = gopurs_runtime.Func(func(json_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeCodeUnit(json_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeCodeUnit
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__3436573128 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__3436573128 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__3436573128() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__3436573128.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__3436573128 = gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__3436573128(__eta_norm_1_unused_0_box, gopurs_runtime.ArrayValues(__eta_norm_0_1_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__3436573128
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2703818512 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2703818512 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2703818512() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2703818512.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2703818512 = gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2703818512(__eta_norm_1_unused_0_box, gopurs_runtime.ArrayValues(__eta_norm_0_1_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2703818512
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind2 = Get_Control_Bind_bind__2537341578()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind2
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind3 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind3 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind3() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind3.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind3 = Get_Control_Bind_bind__3878886410()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind3
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind4 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind4 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind4() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind4.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind4 = Get_Control_Bind_bind__1618712874()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind4
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure = Get_Control_Applicative_pure__4126047938()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeJArray gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeJArray sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeJArray() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeJArray.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeJArray = gopurs_runtime.Apply6(Get_Data_Argonaut_Core_caseJson(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeJArray
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412 = gopurs_runtime.Func2(func(decoder_unused_0_box gopurs_runtime.Value, json_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412(decoder_unused_0_box, json_1_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__4155029336 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__4155029336 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__4155029336() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__4155029336.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__4155029336 = gopurs_runtime.Func3(func(decode_unused_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__4155029336(decode_unused_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__4155029336
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodePlainString gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodePlainString sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodePlainString() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodePlainString.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodePlainString = gopurs_runtime.Apply6(Get_Data_Argonaut_Core_caseJson(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodePlainString
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3230430798 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3230430798 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3230430798() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3230430798.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3230430798 = gopurs_runtime.Func2(func(decoder_unused_0_box gopurs_runtime.Value, json_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3230430798(decoder_unused_0_box, json_1_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3230430798
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString = gopurs_runtime.Func(func(json_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString(json_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__725412694 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__725412694 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__725412694() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__725412694.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__725412694 = gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__725412694(__eta_norm_1_unused_0_box, gopurs_runtime.ArrayValues(__eta_norm_0_1_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__725412694
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3242044514 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3242044514 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3242044514() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3242044514.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3242044514 = gopurs_runtime.Func2(func(decoder_unused_0_box gopurs_runtime.Value, json_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3242044514(decoder_unused_0_box, json_1_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3242044514
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2228705426 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2228705426 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2228705426() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2228705426.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2228705426 = gopurs_runtime.Func3(func(decode_unused_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2228705426(decode_unused_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2228705426
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeJObject gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeJObject sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeJObject() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeJObject.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeJObject = gopurs_runtime.Apply6(Get_Data_Argonaut_Core_caseJson(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeJObject
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeConstraintRef gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeConstraintRef sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeConstraintRef() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeConstraintRef.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeConstraintRef = gopurs_runtime.Func(func(j_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeConstraintRef(j_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f547970655461626c65_0, gopurs_runtime.IntArray(orig.args), func() gopurs_runtime.Value {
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
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeConstraintRef
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__96480791 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__96480791 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__96480791() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__96480791.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__96480791 = gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__96480791(__eta_norm_1_unused_0_box, gopurs_runtime.ArrayValues(__eta_norm_0_1_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__96480791
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind5 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind5 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind5() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind5.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind5 = Get_Control_Bind_bind__2845623466()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind5
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind6 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind6 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind6() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind6.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind6 = Get_Control_Bind_bind__3587677674()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind6
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind7 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind7 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind7() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind7.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind7 = Get_Control_Bind_bind__2846282314()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind7
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure1 = Get_Control_Applicative_pure__3862701346()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure1
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389 = gopurs_runtime.Func3(func(decode_unused_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389(decode_unused_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__118871843 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__118871843 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__118871843() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__118871843.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__118871843 = gopurs_runtime.Func3(func(decode_unused_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__118871843(decode_unused_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__118871843
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeFieldRef gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeFieldRef sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeFieldRef() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeFieldRef.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeFieldRef = gopurs_runtime.Func(func(j_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeFieldRef(j_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f547970655461626c65_1, gopurs_runtime.Str(orig.label), gopurs_runtime.Int(orig.typeId))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeFieldRef
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2552576272 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2552576272 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2552576272() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2552576272.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2552576272 = gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2552576272(__eta_norm_1_unused_0_box, gopurs_runtime.ArrayValues(__eta_norm_0_1_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2552576272
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_map1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map1 = Get_Data_Functor_map__3599989510()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map1
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind8 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind8 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind8() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind8.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind8 = Get_Control_Bind_bind__2234858314()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind8
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind9 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind9 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind9() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind9.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind9 = Get_Control_Bind_bind__2095487082()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind9
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure2 = Get_Control_Applicative_pure__3338797954()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure2
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_intercalate gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_intercalate sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_intercalate() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_intercalate.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_intercalate = Get_Data_Array_intercalate__3355434414()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_intercalate
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind10 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind10 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind10() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind10.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind10 = Get_Control_Bind_bind__1349560170()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind10
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_map2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map2 = Get_Data_Functor_map__2287258278()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map2
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose1 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose1
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind11 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind11 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind11() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind11.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind11 = Get_Control_Bind_bind__2103009354()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind11
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind12 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind12 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind12() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind12.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind12 = Get_Control_Bind_bind__3957630218()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind12
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose2 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose2
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind13 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind13 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind13() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind13.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind13 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind13
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind14 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind14 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind14() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind14.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind14 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind14
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure3 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure3 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure3() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure3.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure3 = Get_Control_Monad_ST_Internal_pure_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure3
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind15 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind15 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind15() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind15.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind15 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind15
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind16 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind16 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind16() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind16.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind16 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind16
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind17 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind17 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind17() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind17.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind17 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind17
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind18 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind18 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind18() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind18.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind18 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind18
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_unsafeIndex gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_unsafeIndex sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_unsafeIndex() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_unsafeIndex.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_unsafeIndex = Get_Data_Array_unsafeIndex__3430348688()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_unsafeIndex
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind19 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind19 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind19() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind19.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind19 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind19
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure4 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure4 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure4() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure4.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure4 = Get_Control_Monad_ST_Internal_pure_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure4
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind20 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind20 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind20() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind20.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind20 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind20
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind21 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind21 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind21() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind21.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind21 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind21
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind22 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind22 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind22() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind22.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind22 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind22
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure5 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure5 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure5() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure5.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure5 = Get_Control_Monad_ST_Internal_pure_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure5
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind23 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind23 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind23() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind23.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind23 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind23
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure6 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure6 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure6() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure6.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure6 = Get_Control_Monad_ST_Internal_pure_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure6
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind24 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind24 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind24() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind24.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind24 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind24
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure7 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure7 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure7() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure7.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure7 = Get_Control_Monad_ST_Internal_pure_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure7
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind25 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind25 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind25() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind25.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind25 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind25
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map3 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map3 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_map3() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map3.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map3 = Get_Data_Functor_map__1193821418()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map3
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map4 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map4 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_map4() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map4.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map4 = Get_Data_Functor_map__4166726918()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map4
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind26 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind26 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind26() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind26.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind26 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind26
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map5 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map5 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_map5() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map5.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map5 = Get_Data_Functor_map__2601206250()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map5
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map6 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map6 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_map6() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map6.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map6 = Get_Data_Functor_map__348657990()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map6
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind27 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind27 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind27() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind27.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind27 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind27
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map7 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map7 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_map7() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map7.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map7 = Get_Control_Monad_ST_Internal_map_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map7
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence = gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V2
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence1 = Call_Data_Traversable_sequenceDefault(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()), Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_649684152_1439734649(Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_1439734649_649684152(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe()))))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence1
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse1 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, Get_Control_Monad_ST_Internal_applicativeST())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse1
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind28 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind28 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind28() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind28.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind28 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind28
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure8 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure8 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure8() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure8.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure8 = Get_Control_Monad_ST_Internal_pure_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure8
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure9 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure9 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure9() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure9.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure9 = Get_Control_Monad_ST_Internal_pure_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure9
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence2 = Get_Data_Traversable_sequence__898204261()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence2
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind29 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind29 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind29() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind29.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind29 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind29
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map8 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map8 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_map8() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map8.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map8 = Get_Control_Monad_ST_Internal_map_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map8
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence3 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence3 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence3() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence3.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence3 = Call_Data_Traversable_sequenceDefault(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()), Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_649684152_1439734649(Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_1439734649_649684152(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe()))))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence3
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse2 = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, Get_Control_Monad_ST_Internal_applicativeST())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse2
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind30 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind30 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind30() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind30.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind30 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind30
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure10 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure10 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure10() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure10.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure10 = Get_Control_Monad_ST_Internal_pure_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure10
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure11 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure11 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure11() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure11.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure11 = Get_Control_Monad_ST_Internal_pure_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure11
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence4 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence4 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence4() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence4.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence4 = Get_Data_Traversable_sequence__84353509()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_sequence4
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map9 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map9 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_map9() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map9.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map9 = Get_Data_Functor_map__1230707860()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map9
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind31 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind31 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind31() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind31.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind31 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind31
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind32 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind32 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind32() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind32.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind32 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind32
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind33 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind33 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind33() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind33.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind33 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind33
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind34 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind34 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind34() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind34.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind34 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind34
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard1 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard1
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_unsafeIndex1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_unsafeIndex1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_unsafeIndex1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_unsafeIndex1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_unsafeIndex1 = Get_Data_Array_unsafeIndex__1580056848()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_unsafeIndex1
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_lessThan gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_lessThan sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_lessThan() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_lessThan.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_lessThan = Get_Data_Ord_lessThan__3348776441()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_lessThan
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard2 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_discard2
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map10 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map10 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_map10() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_map10.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map10 = Get_Control_Monad_ST_Internal_map_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_map10
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose3 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose3 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose3() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose3.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose3 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_compose3
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_not gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_not sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_not() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_not.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_not = Get_Data_HeytingAlgebra_boolNot()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_not
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind35 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind35 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind35() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind35.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind35 = Get_Control_Monad_ST_Internal_bind_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_bind35
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure12 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure12 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure12() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure12.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure12 = Get_Control_Monad_ST_Internal_pure_()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_pure12
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse3 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse3 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse3() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse3.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse3 = Get_Data_Traversable_traverse__1075322884()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse3
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, value0}))}
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_AdtRef gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_AdtRef sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_AdtRef() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_AdtRef.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_AdtRef = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2314778162, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_AdtRef{1, value0.StrVal(), gopurs_runtime.UnboxStringArray(value1), gopurs_runtime.UnboxIntArray(value2)}))}
})
})
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_AdtRef
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_TypeAppRef gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_TypeAppRef sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_TypeAppRef() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_TypeAppRef.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_TypeAppRef = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1683839834, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_TypeAppRef{1, value0.IntVal, value1}))}
})
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_TypeAppRef
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_FuncRef gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_FuncRef sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_FuncRef() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_FuncRef.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_FuncRef = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 768596413, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_FuncRef{1, gopurs_runtime.UnboxIntArray(value0), value1.IntVal}))}
})
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_FuncRef
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_ArrayRef gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_ArrayRef sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_ArrayRef() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_ArrayRef.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_ArrayRef = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4104234330, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ArrayRef{1, value0.IntVal}))}
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_ArrayRef
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_RecordRef gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_RecordRef sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_RecordRef() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_RecordRef.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_RecordRef = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2467716622, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_RecordRef{1, value0.IntVal}))}
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_RecordRef
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_RowRef gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_RowRef sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_RowRef() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_RowRef.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_RowRef = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 959242281, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_RowRef{1, func() []struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
} {
					arr := gopurs_runtime.ArrayValues(value0)
					unboxed := make([]struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
} {
					orig := v
					_ = orig
					clone := struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}{}
					clone.label = gopurs_runtime.RecordGet(orig, "label").StrVal()
					clone.typeId = gopurs_runtime.RecordGet(orig, "typeId").IntVal
					return clone
				}() }
					return unboxed
				}(), value1}))}
})
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_RowRef
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_ForAllRef gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_ForAllRef sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_ForAllRef() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_ForAllRef.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_ForAllRef = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3026403865, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ForAllRef{1, gopurs_runtime.UnboxStringArray(value0), value1.IntVal}))}
})
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_ForAllRef
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_ConstrainedRef gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_ConstrainedRef sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_ConstrainedRef() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_ConstrainedRef.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_ConstrainedRef = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3791636499, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ConstrainedRef{1, func() []struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
} {
					arr := gopurs_runtime.ArrayValues(value0)
					unboxed := make([]struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}{}
					clone.args = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "args"))
					clone.fqn = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "fqn"))
					return clone
				}() }
					return unboxed
				}(), value1}))}
})
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_ConstrainedRef
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime_ gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime_ sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime_() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime_.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime_ = gopurs_runtime.Func3(func(decode_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime_(decode_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime_
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime___4268872836 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime___4268872836 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime___4268872836() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime___4268872836.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime___4268872836 = gopurs_runtime.Func3(func(decode_unused_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime___4268872836(decode_unused_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime___4268872836
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField = gopurs_runtime.Func3(func(decode_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField(decode_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__3634138044 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__3634138044 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__3634138044() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__3634138044.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__3634138044 = gopurs_runtime.Func3(func(decode_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__3634138044(decode_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__3634138044
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3104689347 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3104689347 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3104689347() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3104689347.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3104689347 = gopurs_runtime.Func2(func(decoder_unused_0_box gopurs_runtime.Value, json_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3104689347(decoder_unused_0_box, json_1_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3104689347
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1416941877 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1416941877 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1416941877() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1416941877.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1416941877 = gopurs_runtime.Func3(func(decode_unused_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1416941877(decode_unused_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1416941877
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__708715196 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__708715196 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__708715196() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__708715196.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__708715196 = gopurs_runtime.Func3(func(decode_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__708715196(decode_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__708715196
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__2555555684 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__2555555684 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__2555555684() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__2555555684.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__2555555684 = gopurs_runtime.Func2(func(decoder_unused_0_box gopurs_runtime.Value, json_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__2555555684(decoder_unused_0_box, json_1_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__2555555684
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__893316155 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__893316155 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__893316155() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__893316155.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__893316155 = gopurs_runtime.Func3(func(decode_unused_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__893316155(decode_unused_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__893316155
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2416623100 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2416623100 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2416623100() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2416623100.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2416623100 = gopurs_runtime.Func3(func(decode_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2416623100(decode_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2416623100
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1124740732 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1124740732 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1124740732() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1124740732.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1124740732 = gopurs_runtime.Func3(func(decode_0_box gopurs_runtime.Value, obj_1_box gopurs_runtime.Value, prop_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1124740732(decode_0_box, obj_1_box, prop_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1124740732
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray = gopurs_runtime.Func2(func(decoder_0_box gopurs_runtime.Value, json_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray(decoder_0_box, json_1_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeRef gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeRef sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeRef() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeRef.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeRef = gopurs_runtime.Func(func(j_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeRef(j_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeRef
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTableST gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTableST sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTableST() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTableST.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTableST = gopurs_runtime.Func(func(typeTableJson_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTableST(gopurs_runtime.ArrayValues(typeTableJson_0_box))
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTableST
}

var cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTablePS gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTablePS sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTablePS() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTablePS.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTablePS = gopurs_runtime.Func(func(typeTableJson_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTablePS(gopurs_runtime.ArrayValues(typeTableJson_0_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTablePS
}

type Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef struct {
	Rc uint32
	V0 gopurs_runtime.Value
}


type Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_AdtRef struct {
	Rc uint32
	V0 string
	V1 []string
	V2 []int64
}


type Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_TypeAppRef struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
}


type Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_FuncRef struct {
	Rc uint32
	V0 []int64
	V1 int64
}


type Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ArrayRef struct {
	Rc uint32
	V0 int64
}


type Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_RecordRef struct {
	Rc uint32
	V0 int64
}


type Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_RowRef struct {
	Rc uint32
	V0 []struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}
	V1 gopurs_runtime.Value
}


type Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ForAllRef struct {
	Rc uint32
	V0 []string
	V1 int64
}


type Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ConstrainedRef struct {
	Rc uint32
	V0 []struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}
	V1 gopurs_runtime.Value
}


func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_map__323263676(__eta_norm_1_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
map__323263676:
for {
if false { continue map__323263676 }
var __eta_norm_1_unused_0 gopurs_runtime.Value = __eta_norm_1_unused_0_loop
_ = __eta_norm_1_unused_0
var __eta_norm_0_1 gopurs_runtime.Value = __eta_norm_0_1_loop
_ = __eta_norm_0_1
var __t0 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (__eta_norm_0_1.Type == 9 && __eta_norm_0_1.IntVal == 3711209382) {
__t0 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__eta_norm_0_1.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_0
} else {

}
}
{
if (__eta_norm_0_1.Type == 9 && __eta_norm_0_1.IntVal == 2465973597) {
__t0 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__eta_norm_0_1.UnsafePtr).V0}))}, true}
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(v_0 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "Failed decode"}))}, gopurs_runtime.Value{}, false}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt(json_0 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
// TAST (Let): __local_var_1_0 shape=App(Var) bindingType=Any
__local_var_1_0 := Call_Data_Argonaut_Core_caseJson(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), json_0)
_ = __local_var_1_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (__local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 3711209382) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if (__local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 2465973597) {
// TAST (Let): __local_var_2_1 shape=App(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [Int])
__local_var_2_1 := gopurs_runtime.Apply(Get_Data_Int_fromNumber(), gopurs_runtime.Float((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0.FloatVal()))
_ = __local_var_2_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (__local_var_2_1.Type == 9 && __local_var_2_1.IntVal == 930809136 && __local_var_2_1.UnsafePtr == nil) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "Int"}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
if (__local_var_2_1.Type == 9 && __local_var_2_1.IntVal == 930809136 && __local_var_2_1.UnsafePtr != nil) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_2_1.UnsafePtr).V0, true}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeCodeUnit(json_0 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
// TAST (Let): __local_var_1_0 shape=App(Var) bindingType=Any
__local_var_1_0 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt(json_0)
_ = __local_var_1_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_1_0.V2) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_1_0.V0, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if __local_var_1_0.V2 {
// TAST (Let): v_2_1 shape=App(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [Char])
v_2_1 := Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := Call_Data_Enum_charToEnum(__local_var_1_0.V1.IntVal)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
_ = v_2_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_2_1 != nil) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Str((v_2_1).V0), true}
goto end_branch_2
} else {

}
}
{
if (v_2_1 == nil) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "Failed decode"}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__3436573128(__eta_norm_1_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
traverse__3436573128:
for {
if false { continue traverse__3436573128 }
var __eta_norm_1_unused_0 gopurs_runtime.Value = __eta_norm_1_unused_0_loop
_ = __eta_norm_1_unused_0
var __eta_norm_0_1 []gopurs_runtime.Value = __eta_norm_0_1_loop
_ = __eta_norm_0_1
traverseEither_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_0
_ = traverseEither_arg_0
traverseEither_arg_1 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_1
_ = traverseEither_arg_1
traverseEither_arg_2 := Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeCodeUnit()
_ = traverseEither_arg_2
_ = traverseEither_arg_2
traverseEither_arg_3 := __eta_norm_0_1
_ = traverseEither_arg_3
_ = traverseEither_arg_3
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value {
traverseEither_values_4 := traverseEither_arg_3
_ = traverseEither_values_4
traverseEither_output_4 := make([]gopurs_runtime.Value, len(traverseEither_values_4))
_ = traverseEither_output_4
traverseEither_firstError_4 := gopurs_runtime.Value{}
_ = traverseEither_firstError_4
traverseEither_failed_4 := false
_ = traverseEither_failed_4
for traverseEither_index_4, traverseEither_value_4 := range traverseEither_values_4 {
traverseEither_result_4 := gopurs_runtime.Apply(traverseEither_arg_2, traverseEither_value_4)
_ = traverseEither_result_4
if (traverseEither_result_4.Type == 9 && traverseEither_result_4.IntVal == 2465973597) {
traverseEither_output_4[traverseEither_index_4] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_4.UnsafePtr).V0
} else {
if (traverseEither_result_4.Type == 9 && traverseEither_result_4.IntVal == 3711209382) {
if !(traverseEither_failed_4) {
traverseEither_firstError_4 = traverseEither_result_4
traverseEither_failed_4 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_4 {
return traverseEither_firstError_4
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_4), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2703818512(__eta_norm_1_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
traverse__2703818512:
for {
if false { continue traverse__2703818512 }
var __eta_norm_1_unused_0 gopurs_runtime.Value = __eta_norm_1_unused_0_loop
_ = __eta_norm_1_unused_0
var __eta_norm_0_1 []gopurs_runtime.Value = __eta_norm_0_1_loop
_ = __eta_norm_0_1
traverseEither_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_0
_ = traverseEither_arg_0
traverseEither_arg_1 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_1
_ = traverseEither_arg_1
traverseEither_arg_2 := Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt()
_ = traverseEither_arg_2
_ = traverseEither_arg_2
traverseEither_arg_3 := __eta_norm_0_1
_ = traverseEither_arg_3
_ = traverseEither_arg_3
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value {
traverseEither_values_4 := traverseEither_arg_3
_ = traverseEither_values_4
traverseEither_output_4 := make([]gopurs_runtime.Value, len(traverseEither_values_4))
_ = traverseEither_output_4
traverseEither_firstError_4 := gopurs_runtime.Value{}
_ = traverseEither_firstError_4
traverseEither_failed_4 := false
_ = traverseEither_failed_4
for traverseEither_index_4, traverseEither_value_4 := range traverseEither_values_4 {
traverseEither_result_4 := gopurs_runtime.Apply(traverseEither_arg_2, traverseEither_value_4)
_ = traverseEither_result_4
if (traverseEither_result_4.Type == 9 && traverseEither_result_4.IntVal == 2465973597) {
traverseEither_output_4[traverseEither_index_4] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_4.UnsafePtr).V0
} else {
if (traverseEither_result_4.Type == 9 && traverseEither_result_4.IntVal == 3711209382) {
if !(traverseEither_failed_4) {
traverseEither_firstError_4 = traverseEither_result_4
traverseEither_failed_4 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_4 {
return traverseEither_firstError_4
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_4), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412(decoder_unused_0_loop gopurs_runtime.Value, json_1_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
decodeArray__4087025412:
for {
if false { continue decodeArray__4087025412 }
var decoder_unused_0 gopurs_runtime.Value = decoder_unused_0_loop
_ = decoder_unused_0
var json_1 gopurs_runtime.Value = json_1_loop
_ = json_1
// TAST (Let): v_2_0 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (ADT ["Data","Argonaut","Core","Json"] []))])
v_2_0 := Call_Data_Argonaut_Core_caseJson(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), json_1)
_ = v_2_0
var __t6 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_2_0.Type == 9 && v_2_0.IntVal == 3711209382) {
__t6 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_6
} else {

}
}
{
if (v_2_0.Type == 9 && v_2_0.IntVal == 2465973597) {
traverseEither_arg_1 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_1
_ = traverseEither_arg_1
traverseEither_arg_2 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_2
_ = traverseEither_arg_2
traverseEither_arg_3 := Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt()
_ = traverseEither_arg_3
_ = traverseEither_arg_3
traverseEither_arg_4 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0
_ = traverseEither_arg_4
_ = traverseEither_arg_4
__t6 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value {
traverseEither_values_5 := gopurs_runtime.ArrayValues(traverseEither_arg_4)
_ = traverseEither_values_5
traverseEither_output_5 := make([]gopurs_runtime.Value, len(traverseEither_values_5))
_ = traverseEither_output_5
traverseEither_firstError_5 := gopurs_runtime.Value{}
_ = traverseEither_firstError_5
traverseEither_failed_5 := false
_ = traverseEither_failed_5
for traverseEither_index_5, traverseEither_value_5 := range traverseEither_values_5 {
traverseEither_result_5 := gopurs_runtime.Apply(traverseEither_arg_3, traverseEither_value_5)
_ = traverseEither_result_5
if (traverseEither_result_5.Type == 9 && traverseEither_result_5.IntVal == 2465973597) {
traverseEither_output_5[traverseEither_index_5] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_5.UnsafePtr).V0
} else {
if (traverseEither_result_5.Type == 9 && traverseEither_result_5.IntVal == 3711209382) {
if !(traverseEither_failed_5) {
traverseEither_firstError_5 = traverseEither_result_5
traverseEither_failed_5 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_5 {
return traverseEither_firstError_5
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_5), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
goto end_branch_6
} else {

}
}
{
__t6 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__4155029336(decode_unused_0_loop gopurs_runtime.Value, obj_1_loop gopurs_runtime.Value, prop_2_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
getField__4155029336:
for {
if false { continue getField__4155029336 }
var decode_unused_0 gopurs_runtime.Value = decode_unused_0_loop
_ = decode_unused_0
var obj_1 gopurs_runtime.Value = obj_1_loop
_ = obj_1
var prop_2 string = prop_2_loop
_ = prop_2
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
// TAST (Let): v1_4_1 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array Int)])
v1_4_1 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt(), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0)
_ = v1_4_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if v1_4_1.V2 {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, v1_4_1.V1, true}
goto end_branch_2
} else {

}
}
{
if (!v1_4_1.V2) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, v1_4_1.V0}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3230430798(decoder_unused_0_loop gopurs_runtime.Value, json_1_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
decodeArray__3230430798:
for {
if false { continue decodeArray__3230430798 }
var decoder_unused_0 gopurs_runtime.Value = decoder_unused_0_loop
_ = decoder_unused_0
var json_1 gopurs_runtime.Value = json_1_loop
_ = json_1
// TAST (Let): v_2_0 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (ADT ["Data","Argonaut","Core","Json"] []))])
v_2_0 := Call_Data_Argonaut_Core_caseJson(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), json_1)
_ = v_2_0
var __t6 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_2_0.Type == 9 && v_2_0.IntVal == 3711209382) {
__t6 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_6
} else {

}
}
{
if (v_2_0.Type == 9 && v_2_0.IntVal == 2465973597) {
traverseEither_arg_1 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_1
_ = traverseEither_arg_1
traverseEither_arg_2 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_2
_ = traverseEither_arg_2
traverseEither_arg_3 := Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeCodeUnit()
_ = traverseEither_arg_3
_ = traverseEither_arg_3
traverseEither_arg_4 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0
_ = traverseEither_arg_4
_ = traverseEither_arg_4
__t6 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value {
traverseEither_values_5 := gopurs_runtime.ArrayValues(traverseEither_arg_4)
_ = traverseEither_values_5
traverseEither_output_5 := make([]gopurs_runtime.Value, len(traverseEither_values_5))
_ = traverseEither_output_5
traverseEither_firstError_5 := gopurs_runtime.Value{}
_ = traverseEither_firstError_5
traverseEither_failed_5 := false
_ = traverseEither_failed_5
for traverseEither_index_5, traverseEither_value_5 := range traverseEither_values_5 {
traverseEither_result_5 := gopurs_runtime.Apply(traverseEither_arg_3, traverseEither_value_5)
_ = traverseEither_result_5
if (traverseEither_result_5.Type == 9 && traverseEither_result_5.IntVal == 2465973597) {
traverseEither_output_5[traverseEither_index_5] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_5.UnsafePtr).V0
} else {
if (traverseEither_result_5.Type == 9 && traverseEither_result_5.IntVal == 3711209382) {
if !(traverseEither_failed_5) {
traverseEither_firstError_5 = traverseEither_result_5
traverseEither_failed_5 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_5 {
return traverseEither_firstError_5
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_5), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
goto end_branch_6
} else {

}
}
{
__t6 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString(json_0 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
// TAST (Let): v_1_0 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), String])
v_1_0 := Call_Data_Argonaut_Core_caseJson(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), json_0)
_ = v_1_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 2465973597) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V0, true}
goto end_branch_3
} else {

}
}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 3711209382) {
// TAST (Let): v1_2_1 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array Char)])
v1_2_1 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3230430798(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeCodeUnit(), json_0)
_ = v1_2_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if v1_2_1.V2 {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Str(Data_String_CodeUnits_FromCharArray(gopurs_runtime.UnboxStringArray(v1_2_1.V1))), true}
goto end_branch_2
} else {

}
}
{
if (!v1_2_1.V2) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "Failed decode"}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__725412694(__eta_norm_1_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
traverse__725412694:
for {
if false { continue traverse__725412694 }
var __eta_norm_1_unused_0 gopurs_runtime.Value = __eta_norm_1_unused_0_loop
_ = __eta_norm_1_unused_0
var __eta_norm_0_1 []gopurs_runtime.Value = __eta_norm_0_1_loop
_ = __eta_norm_0_1
traverseEither_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_0
_ = traverseEither_arg_0
traverseEither_arg_1 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_1
_ = traverseEither_arg_1
traverseEither_arg_2 := Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString()
_ = traverseEither_arg_2
_ = traverseEither_arg_2
traverseEither_arg_3 := __eta_norm_0_1
_ = traverseEither_arg_3
_ = traverseEither_arg_3
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value {
traverseEither_values_4 := traverseEither_arg_3
_ = traverseEither_values_4
traverseEither_output_4 := make([]gopurs_runtime.Value, len(traverseEither_values_4))
_ = traverseEither_output_4
traverseEither_firstError_4 := gopurs_runtime.Value{}
_ = traverseEither_firstError_4
traverseEither_failed_4 := false
_ = traverseEither_failed_4
for traverseEither_index_4, traverseEither_value_4 := range traverseEither_values_4 {
traverseEither_result_4 := gopurs_runtime.Apply(traverseEither_arg_2, traverseEither_value_4)
_ = traverseEither_result_4
if (traverseEither_result_4.Type == 9 && traverseEither_result_4.IntVal == 2465973597) {
traverseEither_output_4[traverseEither_index_4] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_4.UnsafePtr).V0
} else {
if (traverseEither_result_4.Type == 9 && traverseEither_result_4.IntVal == 3711209382) {
if !(traverseEither_failed_4) {
traverseEither_firstError_4 = traverseEither_result_4
traverseEither_failed_4 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_4 {
return traverseEither_firstError_4
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_4), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3242044514(decoder_unused_0_loop gopurs_runtime.Value, json_1_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
decodeArray__3242044514:
for {
if false { continue decodeArray__3242044514 }
var decoder_unused_0 gopurs_runtime.Value = decoder_unused_0_loop
_ = decoder_unused_0
var json_1 gopurs_runtime.Value = json_1_loop
_ = json_1
// TAST (Let): v_2_0 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (ADT ["Data","Argonaut","Core","Json"] []))])
v_2_0 := Call_Data_Argonaut_Core_caseJson(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), json_1)
_ = v_2_0
var __t6 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_2_0.Type == 9 && v_2_0.IntVal == 3711209382) {
__t6 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_6
} else {

}
}
{
if (v_2_0.Type == 9 && v_2_0.IntVal == 2465973597) {
traverseEither_arg_1 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_1
_ = traverseEither_arg_1
traverseEither_arg_2 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_2
_ = traverseEither_arg_2
traverseEither_arg_3 := Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString()
_ = traverseEither_arg_3
_ = traverseEither_arg_3
traverseEither_arg_4 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0
_ = traverseEither_arg_4
_ = traverseEither_arg_4
__t6 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value {
traverseEither_values_5 := gopurs_runtime.ArrayValues(traverseEither_arg_4)
_ = traverseEither_values_5
traverseEither_output_5 := make([]gopurs_runtime.Value, len(traverseEither_values_5))
_ = traverseEither_output_5
traverseEither_firstError_5 := gopurs_runtime.Value{}
_ = traverseEither_firstError_5
traverseEither_failed_5 := false
_ = traverseEither_failed_5
for traverseEither_index_5, traverseEither_value_5 := range traverseEither_values_5 {
traverseEither_result_5 := gopurs_runtime.Apply(traverseEither_arg_3, traverseEither_value_5)
_ = traverseEither_result_5
if (traverseEither_result_5.Type == 9 && traverseEither_result_5.IntVal == 2465973597) {
traverseEither_output_5[traverseEither_index_5] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_5.UnsafePtr).V0
} else {
if (traverseEither_result_5.Type == 9 && traverseEither_result_5.IntVal == 3711209382) {
if !(traverseEither_failed_5) {
traverseEither_firstError_5 = traverseEither_result_5
traverseEither_failed_5 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_5 {
return traverseEither_firstError_5
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_5), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
goto end_branch_6
} else {

}
}
{
__t6 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2228705426(decode_unused_0_loop gopurs_runtime.Value, obj_1_loop gopurs_runtime.Value, prop_2_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
getField__2228705426:
for {
if false { continue getField__2228705426 }
var decode_unused_0 gopurs_runtime.Value = decode_unused_0_loop
_ = decode_unused_0
var obj_1 gopurs_runtime.Value = obj_1_loop
_ = obj_1
var prop_2 string = prop_2_loop
_ = prop_2
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
// TAST (Let): v1_4_1 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array String)])
v1_4_1 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3242044514(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString(), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0)
_ = v1_4_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if v1_4_1.V2 {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, v1_4_1.V1, true}
goto end_branch_2
} else {

}
}
{
if (!v1_4_1.V2) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, v1_4_1.V0}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeConstraintRef(j_0 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool} {
// TAST (Let): __local_var_1_0 shape=App(Var) bindingType=Any
__local_var_1_0 := Call_Data_Argonaut_Core_caseJson(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), j_0)
_ = __local_var_1_0
var __t5 struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool}
{
if (__local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 3711209382) {
__t5 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool} {
				_v := func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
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
goto end_branch_5
} else {

}
}
{
if (__local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 2465973597) {
// TAST (Let): __local_var_2_1 shape=App(Var) bindingType=Any
__local_var_2_1 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2228705426(gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3242044514(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString()), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0, "fqn")
_ = __local_var_2_1
var __t4 struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool}
{
if (!__local_var_2_1.V2) {
__t4 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool} {
				_v := func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_2_1.V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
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
goto end_branch_4
} else {

}
}
{
if __local_var_2_1.V2 {
// TAST (Let): __local_var_3_2 shape=App(Var) bindingType=Any
__local_var_3_2 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__4155029336(gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt()), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0, "args")
_ = __local_var_3_2
var __t3 struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool}
{
if (!__local_var_3_2.V2) {
__t3 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool} {
				_v := func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_3_2.V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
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
goto end_branch_3
} else {

}
}
{
if __local_var_3_2.V2 {
__t3 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool} {
				_v := func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f547970655461626c65_0, __local_var_3_2.V1, __local_var_2_1.V1), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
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
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
__t4 = __t3
goto end_branch_4
} else {

}
}
{
__t4 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool} { panic("Failed pattern match") }()
}
end_branch_4:
__t5 = __t4
goto end_branch_5
} else {

}
}
{
__t5 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}; V2 bool} { panic("Failed pattern match") }()
}
end_branch_5:
return __t5
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__96480791(__eta_norm_1_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
traverse__96480791:
for {
if false { continue traverse__96480791 }
var __eta_norm_1_unused_0 gopurs_runtime.Value = __eta_norm_1_unused_0_loop
_ = __eta_norm_1_unused_0
var __eta_norm_0_1 []gopurs_runtime.Value = __eta_norm_0_1_loop
_ = __eta_norm_0_1
traverseEither_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_0
_ = traverseEither_arg_0
traverseEither_arg_1 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_1
_ = traverseEither_arg_1
traverseEither_arg_2 := Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeConstraintRef()
_ = traverseEither_arg_2
_ = traverseEither_arg_2
traverseEither_arg_3 := __eta_norm_0_1
_ = traverseEither_arg_3
_ = traverseEither_arg_3
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value {
traverseEither_values_4 := traverseEither_arg_3
_ = traverseEither_values_4
traverseEither_output_4 := make([]gopurs_runtime.Value, len(traverseEither_values_4))
_ = traverseEither_output_4
traverseEither_firstError_4 := gopurs_runtime.Value{}
_ = traverseEither_firstError_4
traverseEither_failed_4 := false
_ = traverseEither_failed_4
for traverseEither_index_4, traverseEither_value_4 := range traverseEither_values_4 {
traverseEither_result_4 := gopurs_runtime.Apply(traverseEither_arg_2, traverseEither_value_4)
_ = traverseEither_result_4
if (traverseEither_result_4.Type == 9 && traverseEither_result_4.IntVal == 2465973597) {
traverseEither_output_4[traverseEither_index_4] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_4.UnsafePtr).V0
} else {
if (traverseEither_result_4.Type == 9 && traverseEither_result_4.IntVal == 3711209382) {
if !(traverseEither_failed_4) {
traverseEither_firstError_4 = traverseEither_result_4
traverseEither_failed_4 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_4 {
return traverseEither_firstError_4
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_4), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389(decode_unused_0_loop gopurs_runtime.Value, obj_1_loop gopurs_runtime.Value, prop_2_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
getField__574548389:
for {
if false { continue getField__574548389 }
var decode_unused_0 gopurs_runtime.Value = decode_unused_0_loop
_ = decode_unused_0
var obj_1 gopurs_runtime.Value = obj_1_loop
_ = obj_1
var prop_2 string = prop_2_loop
_ = prop_2
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
// TAST (Let): v1_4_1 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), Int])
v1_4_1 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0)
_ = v1_4_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if v1_4_1.V2 {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, v1_4_1.V1, true}
goto end_branch_2
} else {

}
}
{
if (!v1_4_1.V2) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, v1_4_1.V0}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__118871843(decode_unused_0_loop gopurs_runtime.Value, obj_1_loop gopurs_runtime.Value, prop_2_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
getField__118871843:
for {
if false { continue getField__118871843 }
var decode_unused_0 gopurs_runtime.Value = decode_unused_0_loop
_ = decode_unused_0
var obj_1 gopurs_runtime.Value = obj_1_loop
_ = obj_1
var prop_2 string = prop_2_loop
_ = prop_2
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
// TAST (Let): v1_4_1 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), String])
v1_4_1 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0)
_ = v1_4_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if v1_4_1.V2 {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, v1_4_1.V1, true}
goto end_branch_2
} else {

}
}
{
if (!v1_4_1.V2) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, v1_4_1.V0}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeFieldRef(j_0 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool} {
// TAST (Let): __local_var_1_0 shape=App(Var) bindingType=Any
__local_var_1_0 := Call_Data_Argonaut_Core_caseJson(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), j_0)
_ = __local_var_1_0
var __t5 struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool}
{
if (__local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 3711209382) {
__t5 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool} {
				_v := func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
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
goto end_branch_5
} else {

}
}
{
if (__local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 2465973597) {
// TAST (Let): __local_var_2_1 shape=App(Var) bindingType=Any
__local_var_2_1 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__118871843(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0, "label")
_ = __local_var_2_1
var __t4 struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool}
{
if (!__local_var_2_1.V2) {
__t4 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool} {
				_v := func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_2_1.V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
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
goto end_branch_4
} else {

}
}
{
if __local_var_2_1.V2 {
// TAST (Let): __local_var_3_2 shape=App(Var) bindingType=Any
__local_var_3_2 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0, "type")
_ = __local_var_3_2
var __t3 struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool}
{
if (!__local_var_3_2.V2) {
__t3 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool} {
				_v := func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_3_2.V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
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
goto end_branch_3
} else {

}
}
{
if __local_var_3_2.V2 {
__t3 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool} {
				_v := func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f547970655461626c65_1, __local_var_2_1.V1, __local_var_3_2.V1), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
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
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
__t4 = __t3
goto end_branch_4
} else {

}
}
{
__t4 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool} { panic("Failed pattern match") }()
}
end_branch_4:
__t5 = __t4
goto end_branch_5
} else {

}
}
{
__t5 = func() struct{V0 gopurs_runtime.Value; V1 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}; V2 bool} { panic("Failed pattern match") }()
}
end_branch_5:
return __t5
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_traverse__2552576272(__eta_norm_1_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
traverse__2552576272:
for {
if false { continue traverse__2552576272 }
var __eta_norm_1_unused_0 gopurs_runtime.Value = __eta_norm_1_unused_0_loop
_ = __eta_norm_1_unused_0
var __eta_norm_0_1 []gopurs_runtime.Value = __eta_norm_0_1_loop
_ = __eta_norm_0_1
traverseEither_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_0
_ = traverseEither_arg_0
traverseEither_arg_1 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_1
_ = traverseEither_arg_1
traverseEither_arg_2 := Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeFieldRef()
_ = traverseEither_arg_2
_ = traverseEither_arg_2
traverseEither_arg_3 := __eta_norm_0_1
_ = traverseEither_arg_3
_ = traverseEither_arg_3
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value {
traverseEither_values_4 := traverseEither_arg_3
_ = traverseEither_values_4
traverseEither_output_4 := make([]gopurs_runtime.Value, len(traverseEither_values_4))
_ = traverseEither_output_4
traverseEither_firstError_4 := gopurs_runtime.Value{}
_ = traverseEither_firstError_4
traverseEither_failed_4 := false
_ = traverseEither_failed_4
for traverseEither_index_4, traverseEither_value_4 := range traverseEither_values_4 {
traverseEither_result_4 := gopurs_runtime.Apply(traverseEither_arg_2, traverseEither_value_4)
_ = traverseEither_result_4
if (traverseEither_result_4.Type == 9 && traverseEither_result_4.IntVal == 2465973597) {
traverseEither_output_4[traverseEither_index_4] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_4.UnsafePtr).V0
} else {
if (traverseEither_result_4.Type == 9 && traverseEither_result_4.IntVal == 3711209382) {
if !(traverseEither_failed_4) {
traverseEither_firstError_4 = traverseEither_result_4
traverseEither_failed_4 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_4 {
return traverseEither_firstError_4
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_4), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}
}

//go:noinline
func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable___gopurs_cold_branch_0(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
// TAST (Let): __local_var_4_0 shape=App(Other) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (TypeVar a$scope1)])
__local_var_4_0 := gopurs_runtime.Apply(cold_arg_0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0)
_ = __local_var_4_0
var __t1 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (__local_var_4_0.Type == 9 && __local_var_4_0.IntVal == 3711209382) {
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_1
} else {

}
}
{
if (__local_var_4_0.Type == 9 && __local_var_4_0.IntVal == 2465973597) {
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_0.UnsafePtr).V0}))}, true}
goto end_branch_1
} else {

}
}
{
__t1 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime_(decode_0 gopurs_runtime.Value, obj_1 gopurs_runtime.Value, prop_2 string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t4 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t4 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, true}
goto end_branch_4
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (Call_Data_Argonaut_Core_caseJsonNull(gopurs_runtime.Bool(false), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(true)
}), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0).IntVal) != (0) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, true}
goto end_branch_3
} else {

}
}
__t3 = Call_PureScript_Backend_Optimizer_CoreFn_TypeTable___gopurs_cold_branch_0(decode_0, v_3_0)
end_branch_3:
__t4 = __t3
goto end_branch_4
} else {

}
}
{
__t4 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_4:
return __t4
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime___4268872836(decode_unused_0_loop gopurs_runtime.Value, obj_1_loop gopurs_runtime.Value, prop_2_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
getFieldOptional_prime___4268872836:
for {
if false { continue getFieldOptional_prime___4268872836 }
var decode_unused_0 gopurs_runtime.Value = decode_unused_0_loop
_ = decode_unused_0
var obj_1 gopurs_runtime.Value = obj_1_loop
_ = obj_1
var prop_2 string = prop_2_loop
_ = prop_2
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t4 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t4 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, true}
goto end_branch_4
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (Call_Data_Argonaut_Core_caseJsonNull(gopurs_runtime.Bool(false), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(true)
}), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0).IntVal) != (0) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, true}
goto end_branch_3
} else {

}
}
{
// TAST (Let): __local_var_4_1 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), Int])
__local_var_4_1 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0)
_ = __local_var_4_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_4_1.V2) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_4_1.V0, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
if __local_var_4_1.V2 {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, __local_var_4_1.V1}))}, true}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
}
end_branch_3:
__t4 = __t3
goto end_branch_4
} else {

}
}
{
__t4 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_4:
return __t4
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField(decode_0 gopurs_runtime.Value, obj_1 gopurs_runtime.Value, prop_2 string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
// TAST (Let): v1_4_1 shape=App(Other) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (TypeVar a$scope10)])
v1_4_1 := gopurs_runtime.Apply(decode_0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0)
_ = v1_4_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v1_4_1.Type == 9 && v1_4_1.IntVal == 2465973597) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4_1.UnsafePtr).V0, true}
goto end_branch_2
} else {

}
}
{
if (v1_4_1.Type == 9 && v1_4_1.IntVal == 3711209382) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4_1.UnsafePtr).V0}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__3634138044(decode_0_loop gopurs_runtime.Value, obj_1_loop gopurs_runtime.Value, prop_2_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
getField__3634138044:
for {
if false { continue getField__3634138044 }
var decode_0 gopurs_runtime.Value = decode_0_loop
_ = decode_0
var obj_1 gopurs_runtime.Value = obj_1_loop
_ = obj_1
var prop_2 string = prop_2_loop
_ = prop_2
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
// TAST (Let): v1_4_1 shape=App(Other) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array Int)])
v1_4_1 := gopurs_runtime.Apply(decode_0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0)
_ = v1_4_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v1_4_1.Type == 9 && v1_4_1.IntVal == 2465973597) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4_1.UnsafePtr).V0, true}
goto end_branch_2
} else {

}
}
{
if (v1_4_1.Type == 9 && v1_4_1.IntVal == 3711209382) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4_1.UnsafePtr).V0}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3104689347(decoder_unused_0_loop gopurs_runtime.Value, json_1_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
decodeArray__3104689347:
for {
if false { continue decodeArray__3104689347 }
var decoder_unused_0 gopurs_runtime.Value = decoder_unused_0_loop
_ = decoder_unused_0
var json_1 gopurs_runtime.Value = json_1_loop
_ = json_1
// TAST (Let): v_2_0 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (ADT ["Data","Argonaut","Core","Json"] []))])
v_2_0 := Call_Data_Argonaut_Core_caseJson(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), json_1)
_ = v_2_0
var __t6 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_2_0.Type == 9 && v_2_0.IntVal == 3711209382) {
__t6 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_6
} else {

}
}
{
if (v_2_0.Type == 9 && v_2_0.IntVal == 2465973597) {
traverseEither_arg_1 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_1
_ = traverseEither_arg_1
traverseEither_arg_2 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_2
_ = traverseEither_arg_2
traverseEither_arg_3 := Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeConstraintRef()
_ = traverseEither_arg_3
_ = traverseEither_arg_3
traverseEither_arg_4 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0
_ = traverseEither_arg_4
_ = traverseEither_arg_4
__t6 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value {
traverseEither_values_5 := gopurs_runtime.ArrayValues(traverseEither_arg_4)
_ = traverseEither_values_5
traverseEither_output_5 := make([]gopurs_runtime.Value, len(traverseEither_values_5))
_ = traverseEither_output_5
traverseEither_firstError_5 := gopurs_runtime.Value{}
_ = traverseEither_firstError_5
traverseEither_failed_5 := false
_ = traverseEither_failed_5
for traverseEither_index_5, traverseEither_value_5 := range traverseEither_values_5 {
traverseEither_result_5 := gopurs_runtime.Apply(traverseEither_arg_3, traverseEither_value_5)
_ = traverseEither_result_5
if (traverseEither_result_5.Type == 9 && traverseEither_result_5.IntVal == 2465973597) {
traverseEither_output_5[traverseEither_index_5] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_5.UnsafePtr).V0
} else {
if (traverseEither_result_5.Type == 9 && traverseEither_result_5.IntVal == 3711209382) {
if !(traverseEither_failed_5) {
traverseEither_firstError_5 = traverseEither_result_5
traverseEither_failed_5 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_5 {
return traverseEither_firstError_5
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_5), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
goto end_branch_6
} else {

}
}
{
__t6 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1416941877(decode_unused_0_loop gopurs_runtime.Value, obj_1_loop gopurs_runtime.Value, prop_2_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
getField__1416941877:
for {
if false { continue getField__1416941877 }
var decode_unused_0 gopurs_runtime.Value = decode_unused_0_loop
_ = decode_unused_0
var obj_1 gopurs_runtime.Value = obj_1_loop
_ = obj_1
var prop_2 string = prop_2_loop
_ = prop_2
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
// TAST (Let): v1_4_1 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (Record (Row [fqn: (Array String), args: (Array Int)] Empty)))])
v1_4_1 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3104689347(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeConstraintRef(), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0)
_ = v1_4_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if v1_4_1.V2 {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, v1_4_1.V1, true}
goto end_branch_2
} else {

}
}
{
if (!v1_4_1.V2) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, v1_4_1.V0}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__708715196(decode_0_loop gopurs_runtime.Value, obj_1_loop gopurs_runtime.Value, prop_2_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
getField__708715196:
for {
if false { continue getField__708715196 }
var decode_0 gopurs_runtime.Value = decode_0_loop
_ = decode_0
var obj_1 gopurs_runtime.Value = obj_1_loop
_ = obj_1
var prop_2 string = prop_2_loop
_ = prop_2
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
// TAST (Let): v1_4_1 shape=App(Other) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (Record (Row [fqn: (Array String), args: (Array Int)] Empty)))])
v1_4_1 := gopurs_runtime.Apply(decode_0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0)
_ = v1_4_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v1_4_1.Type == 9 && v1_4_1.IntVal == 2465973597) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4_1.UnsafePtr).V0, true}
goto end_branch_2
} else {

}
}
{
if (v1_4_1.Type == 9 && v1_4_1.IntVal == 3711209382) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4_1.UnsafePtr).V0}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__2555555684(decoder_unused_0_loop gopurs_runtime.Value, json_1_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
decodeArray__2555555684:
for {
if false { continue decodeArray__2555555684 }
var decoder_unused_0 gopurs_runtime.Value = decoder_unused_0_loop
_ = decoder_unused_0
var json_1 gopurs_runtime.Value = json_1_loop
_ = json_1
// TAST (Let): v_2_0 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (ADT ["Data","Argonaut","Core","Json"] []))])
v_2_0 := Call_Data_Argonaut_Core_caseJson(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), json_1)
_ = v_2_0
var __t6 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_2_0.Type == 9 && v_2_0.IntVal == 3711209382) {
__t6 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_6
} else {

}
}
{
if (v_2_0.Type == 9 && v_2_0.IntVal == 2465973597) {
traverseEither_arg_1 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_1
_ = traverseEither_arg_1
traverseEither_arg_2 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_2
_ = traverseEither_arg_2
traverseEither_arg_3 := Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeFieldRef()
_ = traverseEither_arg_3
_ = traverseEither_arg_3
traverseEither_arg_4 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0
_ = traverseEither_arg_4
_ = traverseEither_arg_4
__t6 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value {
traverseEither_values_5 := gopurs_runtime.ArrayValues(traverseEither_arg_4)
_ = traverseEither_values_5
traverseEither_output_5 := make([]gopurs_runtime.Value, len(traverseEither_values_5))
_ = traverseEither_output_5
traverseEither_firstError_5 := gopurs_runtime.Value{}
_ = traverseEither_firstError_5
traverseEither_failed_5 := false
_ = traverseEither_failed_5
for traverseEither_index_5, traverseEither_value_5 := range traverseEither_values_5 {
traverseEither_result_5 := gopurs_runtime.Apply(traverseEither_arg_3, traverseEither_value_5)
_ = traverseEither_result_5
if (traverseEither_result_5.Type == 9 && traverseEither_result_5.IntVal == 2465973597) {
traverseEither_output_5[traverseEither_index_5] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_5.UnsafePtr).V0
} else {
if (traverseEither_result_5.Type == 9 && traverseEither_result_5.IntVal == 3711209382) {
if !(traverseEither_failed_5) {
traverseEither_firstError_5 = traverseEither_result_5
traverseEither_failed_5 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_5 {
return traverseEither_firstError_5
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_5), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
goto end_branch_6
} else {

}
}
{
__t6 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__893316155(decode_unused_0_loop gopurs_runtime.Value, obj_1_loop gopurs_runtime.Value, prop_2_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
getField__893316155:
for {
if false { continue getField__893316155 }
var decode_unused_0 gopurs_runtime.Value = decode_unused_0_loop
_ = decode_unused_0
var obj_1 gopurs_runtime.Value = obj_1_loop
_ = obj_1
var prop_2 string = prop_2_loop
_ = prop_2
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
// TAST (Let): v1_4_1 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (Record (Row [label: String, typeId: Int] Empty)))])
v1_4_1 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__2555555684(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeFieldRef(), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0)
_ = v1_4_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if v1_4_1.V2 {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, v1_4_1.V1, true}
goto end_branch_2
} else {

}
}
{
if (!v1_4_1.V2) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, v1_4_1.V0}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2416623100(decode_0_loop gopurs_runtime.Value, obj_1_loop gopurs_runtime.Value, prop_2_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
getField__2416623100:
for {
if false { continue getField__2416623100 }
var decode_0 gopurs_runtime.Value = decode_0_loop
_ = decode_0
var obj_1 gopurs_runtime.Value = obj_1_loop
_ = obj_1
var prop_2 string = prop_2_loop
_ = prop_2
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
// TAST (Let): v1_4_1 shape=App(Other) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (Record (Row [label: String, typeId: Int] Empty)))])
v1_4_1 := gopurs_runtime.Apply(decode_0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0)
_ = v1_4_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v1_4_1.Type == 9 && v1_4_1.IntVal == 2465973597) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4_1.UnsafePtr).V0, true}
goto end_branch_2
} else {

}
}
{
if (v1_4_1.Type == 9 && v1_4_1.IntVal == 3711209382) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4_1.UnsafePtr).V0}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1124740732(decode_0_loop gopurs_runtime.Value, obj_1_loop gopurs_runtime.Value, prop_2_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
getField__1124740732:
for {
if false { continue getField__1124740732 }
var decode_0 gopurs_runtime.Value = decode_0_loop
_ = decode_0
var obj_1 gopurs_runtime.Value = obj_1_loop
_ = obj_1
var prop_2 string = prop_2_loop
_ = prop_2
// TAST (Let): v_3_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v_3_0 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(prop_2), obj_1)
_ = v_3_0
var __t3 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr == nil) {
__t3 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, gopurs_runtime.Value{}, false}
goto end_branch_3
} else {

}
}
{
if (v_3_0.Type == 9 && v_3_0.IntVal == 930809136 && v_3_0.UnsafePtr != nil) {
// TAST (Let): v1_4_1 shape=App(Other) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array String)])
v1_4_1 := gopurs_runtime.Apply(decode_0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_3_0.UnsafePtr).V0)
_ = v1_4_1
var __t2 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v1_4_1.Type == 9 && v1_4_1.IntVal == 2465973597) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4_1.UnsafePtr).V0, true}
goto end_branch_2
} else {

}
}
{
if (v1_4_1.Type == 9 && v1_4_1.IntVal == 3711209382) {
__t2 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, prop_2, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4_1.UnsafePtr).V0}))}, gopurs_runtime.Value{}, false}
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray(decoder_0 gopurs_runtime.Value, json_1 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
// TAST (Let): v_2_0 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (ADT ["Data","Argonaut","Core","Json"] []))])
v_2_0 := Call_Data_Argonaut_Core_caseJson(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), json_1)
_ = v_2_0
var __t6 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_2_0.Type == 9 && v_2_0.IntVal == 3711209382) {
__t6 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_6
} else {

}
}
{
if (v_2_0.Type == 9 && v_2_0.IntVal == 2465973597) {
traverseEither_arg_1 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_1
_ = traverseEither_arg_1
traverseEither_arg_2 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_2
_ = traverseEither_arg_2
traverseEither_arg_3 := decoder_0
_ = traverseEither_arg_3
_ = traverseEither_arg_3
traverseEither_arg_4 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0
_ = traverseEither_arg_4
_ = traverseEither_arg_4
__t6 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value {
traverseEither_values_5 := gopurs_runtime.ArrayValues(traverseEither_arg_4)
_ = traverseEither_values_5
traverseEither_output_5 := make([]gopurs_runtime.Value, len(traverseEither_values_5))
_ = traverseEither_output_5
traverseEither_firstError_5 := gopurs_runtime.Value{}
_ = traverseEither_firstError_5
traverseEither_failed_5 := false
_ = traverseEither_failed_5
for traverseEither_index_5, traverseEither_value_5 := range traverseEither_values_5 {
traverseEither_result_5 := gopurs_runtime.Apply(traverseEither_arg_3, traverseEither_value_5)
_ = traverseEither_result_5
if (traverseEither_result_5.Type == 9 && traverseEither_result_5.IntVal == 2465973597) {
traverseEither_output_5[traverseEither_index_5] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_5.UnsafePtr).V0
} else {
if (traverseEither_result_5.Type == 9 && traverseEither_result_5.IntVal == 3711209382) {
if !(traverseEither_failed_5) {
traverseEither_firstError_5 = traverseEither_result_5
traverseEither_failed_5 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_5 {
return traverseEither_firstError_5
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_5), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
goto end_branch_6
} else {

}
}
{
__t6 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeRef(j_0 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
// TAST (Let): v_1_0 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), String])
v_1_0 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString(j_0)
_ = v_1_0
var __t40 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if v_1_0.V2 {
var __t1 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_1_0.V1.StrVal()) == ("Int") {
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 2329251128, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_1
} else {

}
}
{
if (v_1_0.V1.StrVal()) == ("Number") {
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 3913280584, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_1
} else {

}
}
{
if (v_1_0.V1.StrVal()) == ("String") {
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 3888012862, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_1
} else {

}
}
{
if (v_1_0.V1.StrVal()) == ("Char") {
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 988402323, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_1
} else {

}
}
{
if (v_1_0.V1.StrVal()) == ("Boolean") {
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 1622340175, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_1
} else {

}
}
{
if (v_1_0.V1.StrVal()) == ("Unit") {
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 1184101581, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_1
} else {

}
}
{
if (v_1_0.V1.StrVal()) == ("Any") {
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 1114223517, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_1
} else {

}
}
{
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "ExprType"}))}, gopurs_runtime.Value{}, false}
}
end_branch_1:
__t40 = __t1
goto end_branch_40
} else {

}
}
{
if (!v_1_0.V2) {
// TAST (Let): v1_2_2 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Foreign","Object","Object"] [(ADT ["Data","Argonaut","Core","Json"] [])])])
v1_2_2 := Call_Data_Argonaut_Core_caseJson(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_fail(), Get_Data_Either_Right(), j_0)
_ = v1_2_2
var __t39 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v1_2_2.Type == 9 && v1_2_2.IntVal == 3711209382) {
__t39 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "ExprType"}))}, gopurs_runtime.Value{}, false}
goto end_branch_39
} else {

}
}
{
if (v1_2_2.Type == 9 && v1_2_2.IntVal == 2465973597) {
// TAST (Let): v2_3_3 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), String])
v2_3_3 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__118871843(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "type")
_ = v2_3_3
var __t38 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!v2_3_3.V2) {
// TAST (Let): v3_4_4 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
v3_4_4 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.StrWithCodeUnits("TypeVar", 7), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0)
_ = v3_4_4
var __t8 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v3_4_4.Type == 9 && v3_4_4.IntVal == 930809136 && v3_4_4.UnsafePtr != nil) {
// TAST (Let): __local_var_5_5 shape=App(Var) bindingType=Any
__local_var_5_5 := gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef(), Get_PureScript_Backend_Optimizer_CoreFn_TypeVar())
_ = __local_var_5_5
// TAST (Let): __local_var_6_6 shape=App(Var) bindingType=Any
__local_var_6_6 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v3_4_4.UnsafePtr).V0)
_ = __local_var_6_6
var __t7 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_6_6.V2) {
__t7 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_6_6.V0, gopurs_runtime.Value{}, false}
goto end_branch_7
} else {

}
}
{
if __local_var_6_6.V2 {
__t7 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply(__local_var_5_5, __local_var_6_6.V1), true}
goto end_branch_7
} else {

}
}
{
__t7 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_7:
__t8 = __t7
goto end_branch_8
} else {

}
}
{
if (v3_4_4.Type == 9 && v3_4_4.IntVal == 930809136 && v3_4_4.UnsafePtr == nil) {
__t8 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{v2_3_3.V0, gopurs_runtime.Value{}, false}
goto end_branch_8
} else {

}
}
{
__t8 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_8:
__t38 = __t8
goto end_branch_38
} else {

}
}
{
if v2_3_3.V2 {
var __t37 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v2_3_3.V1.StrVal()) == ("Adt") {
// TAST (Let): __local_var_4_9 shape=App(Var) bindingType=Any
__local_var_4_9 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2228705426(gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3242044514(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString()), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "fqn")
_ = __local_var_4_9
var __t12 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_4_9.V2) {
__t12 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_4_9.V0, gopurs_runtime.Value{}, false}
goto end_branch_12
} else {

}
}
{
if __local_var_4_9.V2 {
// TAST (Let): __local_var_5_10 shape=App(Var) bindingType=Any
__local_var_5_10 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__4155029336(gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt()), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "args")
_ = __local_var_5_10
var __t11 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_5_10.V2) {
__t11 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_5_10.V0, gopurs_runtime.Value{}, false}
goto end_branch_11
} else {

}
}
{
if __local_var_5_10.V2 {
__t11 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2314778162, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_AdtRef{1, gopurs_runtime.Apply2(Call_Data_Foldable_intercalate(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_1950344881_1201789390(Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_1201789390_1950344881(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString())))), gopurs_runtime.StrWithCodeUnits(".", 1), __local_var_4_9.V1).StrVal(), gopurs_runtime.UnboxStringArray(__local_var_4_9.V1), gopurs_runtime.UnboxIntArray(__local_var_5_10.V1)}))}, true}
goto end_branch_11
} else {

}
}
{
__t11 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_11:
__t12 = __t11
goto end_branch_12
} else {

}
}
{
__t12 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_12:
__t37 = __t12
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("TypeApp") {
// TAST (Let): __local_var_4_13 shape=App(Var) bindingType=Any
__local_var_4_13 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "constructor")
_ = __local_var_4_13
var __t14 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_4_13.V2) {
__t14 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_4_13.V0, gopurs_runtime.Value{}, false}
goto end_branch_14
} else {

}
}
{
if __local_var_4_13.V2 {
__t14 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 1683839834, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_TypeAppRef{1, __local_var_4_13.V1.IntVal, func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__4155029336(gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt()), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "args")
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}, true}
goto end_branch_14
} else {

}
}
{
__t14 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_14:
__t37 = __t14
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("Func") {
// TAST (Let): __local_var_4_15 shape=App(Var) bindingType=Any
__local_var_4_15 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__4155029336(gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__4087025412(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt()), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "args")
_ = __local_var_4_15
var __t18 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_4_15.V2) {
__t18 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_4_15.V0, gopurs_runtime.Value{}, false}
goto end_branch_18
} else {

}
}
{
if __local_var_4_15.V2 {
// TAST (Let): __local_var_5_16 shape=App(Var) bindingType=Any
__local_var_5_16 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "ret")
_ = __local_var_5_16
var __t17 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_5_16.V2) {
__t17 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_5_16.V0, gopurs_runtime.Value{}, false}
goto end_branch_17
} else {

}
}
{
if __local_var_5_16.V2 {
__t17 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 768596413, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_FuncRef{1, gopurs_runtime.UnboxIntArray(__local_var_4_15.V1), __local_var_5_16.V1.IntVal}))}, true}
goto end_branch_17
} else {

}
}
{
__t17 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_17:
__t18 = __t17
goto end_branch_18
} else {

}
}
{
__t18 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_18:
__t37 = __t18
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("Array") {
// TAST (Let): __local_var_4_19 shape=App(Var) bindingType=Any
__local_var_4_19 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "element")
_ = __local_var_4_19
var __t20 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_4_19.V2) {
__t20 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_4_19.V0, gopurs_runtime.Value{}, false}
goto end_branch_20
} else {

}
}
{
if __local_var_4_19.V2 {
__t20 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 4104234330, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ArrayRef{1, __local_var_4_19.V1.IntVal}))}, true}
goto end_branch_20
} else {

}
}
{
__t20 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_20:
__t37 = __t20
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("TypeVar") {
// TAST (Let): __local_var_4_21 shape=App(Var) bindingType=Any
__local_var_4_21 := gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef(), Get_PureScript_Backend_Optimizer_CoreFn_TypeVar())
_ = __local_var_4_21
// TAST (Let): __local_var_5_22 shape=App(Var) bindingType=Any
__local_var_5_22 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__118871843(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "name")
_ = __local_var_5_22
var __t23 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_5_22.V2) {
__t23 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_5_22.V0, gopurs_runtime.Value{}, false}
goto end_branch_23
} else {

}
}
{
if __local_var_5_22.V2 {
__t23 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply(__local_var_4_21, __local_var_5_22.V1), true}
goto end_branch_23
} else {

}
}
{
__t23 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_23:
__t37 = __t23
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("Record") {
// TAST (Let): __local_var_4_24 shape=App(Var) bindingType=Any
__local_var_4_24 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "row")
_ = __local_var_4_24
var __t25 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_4_24.V2) {
__t25 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_4_24.V0, gopurs_runtime.Value{}, false}
goto end_branch_25
} else {

}
}
{
if __local_var_4_24.V2 {
__t25 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2467716622, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_RecordRef{1, __local_var_4_24.V1.IntVal}))}, true}
goto end_branch_25
} else {

}
}
{
__t25 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_25:
__t37 = __t25
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("Row") {
// TAST (Let): __local_var_4_26 shape=App(Var) bindingType=Any
__local_var_4_26 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__893316155(gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__2555555684(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeFieldRef()), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "fields")
_ = __local_var_4_26
var __t27 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_4_26.V2) {
__t27 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_4_26.V0, gopurs_runtime.Value{}, false}
goto end_branch_27
} else {

}
}
{
if __local_var_4_26.V2 {
__t27 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 959242281, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_RowRef{1, func() []struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
} {
					arr := gopurs_runtime.ArrayValues(__local_var_4_26.V1)
					unboxed := make([]struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
} {
					orig := v
					_ = orig
					clone := struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}{}
					clone.label = gopurs_runtime.RecordGet(orig, "label").StrVal()
					clone.typeId = gopurs_runtime.RecordGet(orig, "typeId").IntVal
					return clone
				}() }
					return unboxed
				}(), gopurs_runtime.Apply3(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_getFieldOptional_prime___4268872836(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, gopurs_runtime.StrWithCodeUnits("tail", 4))}))}, true}
goto end_branch_27
} else {

}
}
{
__t27 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_27:
__t37 = __t27
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("ForAll") {
// TAST (Let): __local_var_4_28 shape=App(Var) bindingType=Any
__local_var_4_28 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__2228705426(gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3242044514(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString()), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "vars")
_ = __local_var_4_28
var __t31 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_4_28.V2) {
__t31 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_4_28.V0, gopurs_runtime.Value{}, false}
goto end_branch_31
} else {

}
}
{
if __local_var_4_28.V2 {
// TAST (Let): __local_var_5_29 shape=App(Var) bindingType=Any
__local_var_5_29 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "body")
_ = __local_var_5_29
var __t30 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_5_29.V2) {
__t30 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_5_29.V0, gopurs_runtime.Value{}, false}
goto end_branch_30
} else {

}
}
{
if __local_var_5_29.V2 {
__t30 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3026403865, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ForAllRef{1, gopurs_runtime.UnboxStringArray(__local_var_4_28.V1), __local_var_5_29.V1.IntVal}))}, true}
goto end_branch_30
} else {

}
}
{
__t30 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_30:
__t31 = __t30
goto end_branch_31
} else {

}
}
{
__t31 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_31:
__t37 = __t31
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("ConstrainedType") {
// TAST (Let): __local_var_4_32 shape=App(Var) bindingType=Any
__local_var_4_32 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__1416941877(gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeArray__3104689347(), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeConstraintRef()), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "constraints")
_ = __local_var_4_32
var __t33 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_4_32.V2) {
__t33 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_4_32.V0, gopurs_runtime.Value{}, false}
goto end_branch_33
} else {

}
}
{
if __local_var_4_32.V2 {
__t33 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3791636499, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ConstrainedRef{1, func() []struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
} {
					arr := gopurs_runtime.ArrayValues(__local_var_4_32.V1)
					unboxed := make([]struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}{}
					clone.args = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "args"))
					clone.fqn = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "fqn"))
					return clone
				}() }
					return unboxed
				}(), func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__574548389(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeInt(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "body")
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}, true}
goto end_branch_33
} else {

}
}
{
__t33 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_33:
__t37 = __t33
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("TypeLevelString") {
// TAST (Let): __local_var_4_34 shape=App(Var) bindingType=Any
__local_var_4_34 := gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef(), Get_PureScript_Backend_Optimizer_CoreFn_TypeLevelString())
_ = __local_var_4_34
// TAST (Let): __local_var_5_35 shape=App(Var) bindingType=Any
__local_var_5_35 := Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_getField__118871843(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeString(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_2.UnsafePtr).V0, "value")
_ = __local_var_5_35
var __t36 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (!__local_var_5_35.V2) {
__t36 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_5_35.V0, gopurs_runtime.Value{}, false}
goto end_branch_36
} else {

}
}
{
if __local_var_5_35.V2 {
__t36 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply(__local_var_4_34, __local_var_5_35.V1), true}
goto end_branch_36
} else {

}
}
{
__t36 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_36:
__t37 = __t36
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("Int") {
__t37 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 2329251128, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("Number") {
__t37 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 3913280584, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("String") {
__t37 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 3888012862, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("Char") {
__t37 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 988402323, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("Boolean") {
__t37 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 1622340175, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("Unit") {
__t37 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 1184101581, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_37
} else {

}
}
{
if (v2_3_3.V1.StrVal()) == ("Any") {
__t37 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3885761691, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef{1, gopurs_runtime.Value{Type: 9, IntVal: 1114223517, UnsafePtr: unsafe.Pointer(nil)}}))}, true}
goto end_branch_37
} else {

}
}
{
__t37 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "ExprType"}))}, gopurs_runtime.Value{}, false}
}
end_branch_37:
__t38 = __t37
goto end_branch_38
} else {

}
}
{
__t38 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "ExprType"}))}, gopurs_runtime.Value{}, false}
}
end_branch_38:
__t39 = __t38
goto end_branch_39
} else {

}
}
{
__t39 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_39:
__t40 = __t39
goto end_branch_40
} else {

}
}
{
__t40 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_40:
return __t40
}

//go:noinline
func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable___gopurs_cold_branch_1(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) gopurs_runtime.Value {
error_10_0 := gopurs_runtime.ReadSTRef(cold_arg_0)
_ = error_10_0
var __t2 gopurs_runtime.Value
{
if (error_10_0.Type == 9 && error_10_0.IntVal == 930809136 && error_10_0.UnsafePtr != nil) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(error_10_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_2
} else {

}
}
{
if (error_10_0.Type == 9 && error_10_0.IntVal == 930809136 && error_10_0.UnsafePtr == nil) {
result_11_1 := gopurs_runtime.UncurriedApp(Get_Data_Array_ST_unsafeFreezeImpl(), cold_arg_1)
_ = result_11_1
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, result_11_1, true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_2:
return __t2
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTableST(typeTableJson_0 []gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
resArray_1_0 := gopurs_runtime.UncurriedApp(Get_Data_Array_ST_thawImpl(), gopurs_runtime.UncurriedApp2(Get_Data_Array_replicateImpl(), gopurs_runtime.Int(gopurs_runtime.Int(int64(len(typeTableJson_0))).IntVal), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}))
_ = resArray_1_0
var Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveId__74836166_2_1 func(bool, int64) gopurs_runtime.Value = func(force_2_loop bool, id_3_loop int64) gopurs_runtime.Value {
var force_2 bool = force_2_loop
_ = force_2
var id_3 int64 = id_3_loop
_ = id_3
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
resolved_4_2 := gopurs_runtime.UncurriedApp4(Get_Data_Array_ST_peekImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, gopurs_runtime.Int(id_3), resArray_1_0)
_ = resolved_4_2
var __t6 gopurs_runtime.Value
{
var __t_and_5 bool = false
if (resolved_4_2.Type == 9 && resolved_4_2.IntVal == 930809136 && resolved_4_2.UnsafePtr != nil) {
var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(resolved_4_2.UnsafePtr).V0
_ = __t_tag_4
__t_and_5 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 930809136 && __t_tag_4.UnsafePtr != nil)
} else {

}
if __t_and_5 {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(resolved_4_2.UnsafePtr).V0.UnsafePtr).V0}))}
goto end_branch_6
} else {

}
}
{
var __t3 gopurs_runtime.Value
{
if force_2 {
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1114223517, UnsafePtr: unsafe.Pointer(nil)}}))}}))}
goto end_branch_3
} else {

}
}
{
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}
end_branch_3:
__t6 = __t3
}
end_branch_6:
return __t6
})
}
_ = Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveId__74836166_2_1
var Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveArgs__2167616646_3_7 func(bool, []int64) gopurs_runtime.Value = func(force_3_loop bool, args_4_loop []int64) gopurs_runtime.Value {
var force_3 bool = force_3_loop
_ = force_3
var args_4 []int64 = args_4_loop
_ = args_4
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
values_5_8 := gopurs_runtime.Apply(Get_Data_Array_ST_go__new(), gopurs_runtime.Value{})
_ = values_5_8
waiting_6_9 := gopurs_runtime.Apply2(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Bool(false), gopurs_runtime.Value{})
_ = waiting_6_9
firstError_7_10 := gopurs_runtime.Apply2(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, gopurs_runtime.Value{})
_ = firstError_7_10
_dollar___unused_8_11 := gopurs_runtime.Apply2(Get_Partial_Unsafe_unsafePartial(), gopurs_runtime.Func(func(_dollar___unused_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Get_Control_Monad_ST_Internal_forImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int(gopurs_runtime.Int(int64(len(args_4))).IntVal), gopurs_runtime.Func(func(ix_9 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
arrayUnsafe_value_13 := args_4
_ = arrayUnsafe_value_13
arrayUnsafe_source_13 := arrayUnsafe_value_13
_ = arrayUnsafe_source_13
arrayUnsafe_index_14 := ix_9.IntVal
_ = arrayUnsafe_index_14
// TAST (Let): __local_var_10_12 shape=App(Other) bindingType=Any
__local_var_10_12 := Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveId__74836166_2_1(force_3, ((arrayUnsafe_source_13))[arrayUnsafe_index_14])
_ = __local_var_10_12
resolved_11_15 := gopurs_runtime.Apply(__local_var_10_12, gopurs_runtime.Value{})
_ = resolved_11_15
var __t24 gopurs_runtime.Value
{
if (resolved_11_15.Type == 9 && resolved_11_15.IntVal == 930809136 && resolved_11_15.UnsafePtr == nil) {
_dollar___unused_12_16 := gopurs_runtime.WriteSTRef(waiting_6_9, gopurs_runtime.Bool(true))
_ = _dollar___unused_12_16
__t24 = Get_Data_Unit_unit()
goto end_branch_24
} else {

}
}
{
if (resolved_11_15.Type == 9 && resolved_11_15.IntVal == 930809136 && resolved_11_15.UnsafePtr != nil) {
var __t23 gopurs_runtime.Value
{
var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(resolved_11_15.UnsafePtr).V0
_ = __t_tag_17
if (__t_tag_17.Type == 9 && __t_tag_17.IntVal == 3711209382) {
previous_12_18 := gopurs_runtime.ReadSTRef(firstError_7_10)
_ = previous_12_18
var __t20 gopurs_runtime.Value
{
if (previous_12_18.Type == 9 && previous_12_18.IntVal == 930809136 && previous_12_18.UnsafePtr == nil) {
_dollar___unused_13_19 := gopurs_runtime.WriteSTRef(firstError_7_10, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(resolved_11_15.UnsafePtr).V0.UnsafePtr).V0}))})
_ = _dollar___unused_13_19
__t20 = Get_Data_Unit_unit()
goto end_branch_20
} else {

}
}
{
if (previous_12_18.Type == 9 && previous_12_18.IntVal == 930809136 && previous_12_18.UnsafePtr != nil) {
__t20 = Get_Data_Unit_unit()
goto end_branch_20
} else {

}
}
{
__t20 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_20:
__t23 = __t20
goto end_branch_23
} else {

}
}
{
var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(resolved_11_15.UnsafePtr).V0
_ = __t_tag_21
if (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 2465973597) {
_dollar___unused_12_22 := gopurs_runtime.UncurriedApp2(Get_Data_Array_ST_pushImpl(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(resolved_11_15.UnsafePtr).V0.UnsafePtr).V0, values_5_8)
_ = _dollar___unused_12_22
__t23 = Get_Data_Unit_unit()
goto end_branch_23
} else {

}
}
{
__t23 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_23:
__t24 = __t23
goto end_branch_24
} else {

}
}
{
__t24 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_24:
return __t24
})
}))
}), gopurs_runtime.Value{})
_ = _dollar___unused_8_11
pendingArgs_9_25 := gopurs_runtime.ReadSTRef(waiting_6_9)
_ = pendingArgs_9_25
var __t29 gopurs_runtime.Value
{
if (pendingArgs_9_25.IntVal) != (0) {
__t29 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
goto end_branch_29
} else {

}
}
__t29 = Call_PureScript_Backend_Optimizer_CoreFn_TypeTable___gopurs_cold_branch_1(firstError_7_10, values_5_8)
end_branch_29:
return __t29
})
}
_ = Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveArgs__2167616646_3_7
var Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveType__3867245703_4_30 func(bool, gopurs_runtime.Value) gopurs_runtime.Value = func(force_4_loop bool, ref_5_loop gopurs_runtime.Value) gopurs_runtime.Value {
var force_4 bool = force_4_loop
_ = force_4
var ref_5 gopurs_runtime.Value = ref_5_loop
_ = ref_5
var __t148 gopurs_runtime.Value
{
if (ref_5.Type == 9 && ref_5.IntVal == 3711209382) {
__t148 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_6_31 shape=Other bindingType=Any
__local_var_6_31 := (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0
_ = __local_var_6_31
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_6_31, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
})
goto end_branch_148
} else {

}
}
{
if (ref_5.Type == 9 && ref_5.IntVal == 2465973597) {
var __t147 gopurs_runtime.Value
{
var __t_tag_32 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0
_ = __t_tag_32
if (__t_tag_32.Type == 9 && __t_tag_32.IntVal == 3885761691) {
__t147 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_6_33 shape=Other bindingType=Any
__local_var_6_33 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V0
_ = __local_var_6_33
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __local_var_6_33, true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
})
goto end_branch_147
} else {

}
}
{
var __t_tag_34 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0
_ = __t_tag_34
if (__t_tag_34.Type == 9 && __t_tag_34.IntVal == 2314778162) {
__t147 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_6_35 shape=Other bindingType=Any
__local_var_6_35 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_AdtRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V1
_ = __local_var_6_35
// TAST (Let): __local_var_7_36 shape=Other bindingType=Any
__local_var_7_36 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_AdtRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V0
_ = __local_var_7_36
// TAST (Let): __local_var_8_37 shape=App(Other) bindingType=Any
__local_var_8_37 := Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveArgs__2167616646_3_7(force_4, (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_AdtRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V2)
_ = __local_var_8_37
mbArgs_9_38 := gopurs_runtime.Apply(__local_var_8_37, gopurs_runtime.Value{})
_ = mbArgs_9_38
// TAST (Let): __local_var_10_39 shape=App(Var) bindingType=Any
__local_var_10_39 := gopurs_runtime.Apply(Get_Data_Functor_map__4166726918(), gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_CoreFn_ADT(), gopurs_runtime.Str(__local_var_7_36), func() gopurs_runtime.Value {
					arr := __local_var_6_35
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()))
_ = __local_var_10_39
var __t40 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
if (mbArgs_9_38.Type == 9 && mbArgs_9_38.IntVal == 930809136 && mbArgs_9_38.UnsafePtr != nil) {
__t40 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Apply(__local_var_10_39, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_9_38.UnsafePtr).V0), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_40
} else {

}
}
{
__t40 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
}
end_branch_40:
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__t40)}
})
goto end_branch_147
} else {

}
}
{
var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0
_ = __t_tag_41
if (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 1683839834) {
__t147 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_6_42 shape=Other bindingType=Any
__local_var_6_42 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_TypeAppRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V1
_ = __local_var_6_42
// TAST (Let): __local_var_7_43 shape=App(Other) bindingType=Any
__local_var_7_43 := Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveId__74836166_2_1(force_4, (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_TypeAppRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V0)
_ = __local_var_7_43
mbC_8_44 := gopurs_runtime.Apply(__local_var_7_43, gopurs_runtime.Value{})
_ = mbC_8_44
var __t52 gopurs_runtime.Value
{
if (mbC_8_44.Type == 9 && mbC_8_44.IntVal == 930809136 && mbC_8_44.UnsafePtr == nil) {
__t52 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
goto end_branch_52
} else {

}
}
{
if (mbC_8_44.Type == 9 && mbC_8_44.IntVal == 930809136 && mbC_8_44.UnsafePtr != nil) {
var __t51 gopurs_runtime.Value
{
var __t_tag_45 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbC_8_44.UnsafePtr).V0
_ = __t_tag_45
if (__t_tag_45.Type == 9 && __t_tag_45.IntVal == 3711209382) {
__t51 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbC_8_44.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_51
} else {

}
}
{
var __t_tag_46 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbC_8_44.UnsafePtr).V0
_ = __t_tag_46
if (__t_tag_46.Type == 9 && __t_tag_46.IntVal == 2465973597) {
var __t50 gopurs_runtime.Value
{
if (__local_var_6_42.Type == 9 && __local_var_6_42.IntVal == 3711209382) {
__t50 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_42.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_50
} else {

}
}
{
if (__local_var_6_42.Type == 9 && __local_var_6_42.IntVal == 2465973597) {
mbArgs_9_47 := gopurs_runtime.Apply(Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveArgs__2167616646_3_7(force_4, gopurs_runtime.BorrowIntArray((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_42.UnsafePtr).V0)), gopurs_runtime.Value{})
_ = mbArgs_9_47
// TAST (Let): __local_var_10_48 shape=App(Var) bindingType=Any
__local_var_10_48 := gopurs_runtime.Apply(Get_Data_Functor_map__4166726918(), gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeApp(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbC_8_44.UnsafePtr).V0.UnsafePtr).V0))
_ = __local_var_10_48
var __t49 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
if (mbArgs_9_47.Type == 9 && mbArgs_9_47.IntVal == 930809136 && mbArgs_9_47.UnsafePtr != nil) {
__t49 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Apply(__local_var_10_48, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_9_47.UnsafePtr).V0), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_49
} else {

}
}
{
__t49 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
}
end_branch_49:
__t50 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__t49)}
goto end_branch_50
} else {

}
}
{
__t50 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_50:
__t51 = __t50
goto end_branch_51
} else {

}
}
{
__t51 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_51:
__t52 = __t51
goto end_branch_52
} else {

}
}
{
__t52 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_52:
return __t52
})
goto end_branch_147
} else {

}
}
{
var __t_tag_53 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0
_ = __t_tag_53
if (__t_tag_53.Type == 9 && __t_tag_53.IntVal == 768596413) {
__t147 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_6_54 shape=Other bindingType=Any
__local_var_6_54 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_FuncRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V1
_ = __local_var_6_54
// TAST (Let): __local_var_7_55 shape=App(Other) bindingType=Any
__local_var_7_55 := Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveArgs__2167616646_3_7(force_4, (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_FuncRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V0)
_ = __local_var_7_55
mbArgs_8_56 := gopurs_runtime.Apply(__local_var_7_55, gopurs_runtime.Value{})
_ = mbArgs_8_56
mbRet_9_57 := gopurs_runtime.Apply(Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveId__74836166_2_1(force_4, __local_var_6_54), gopurs_runtime.Value{})
_ = mbRet_9_57
var __t67 gopurs_runtime.Value
{
if (mbArgs_8_56.Type == 9 && mbArgs_8_56.IntVal == 930809136 && mbArgs_8_56.UnsafePtr != nil) {
var __t64 gopurs_runtime.Value
{
var __t_tag_58 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_8_56.UnsafePtr).V0
_ = __t_tag_58
if (__t_tag_58.Type == 9 && __t_tag_58.IntVal == 3711209382) {
__t64 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_8_56.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_64
} else {

}
}
{
if (mbRet_9_57.Type == 9 && mbRet_9_57.IntVal == 930809136 && mbRet_9_57.UnsafePtr != nil) {
var __t63 gopurs_runtime.Value
{
var __t_tag_59 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbRet_9_57.UnsafePtr).V0
_ = __t_tag_59
if (__t_tag_59.Type == 9 && __t_tag_59.IntVal == 3711209382) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbRet_9_57.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_63
} else {

}
}
{
var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_8_56.UnsafePtr).V0
_ = __t_tag_60
var __t_and_62 bool = false
if (__t_tag_60.Type == 9 && __t_tag_60.IntVal == 2465973597) {
var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbRet_9_57.UnsafePtr).V0
_ = __t_tag_61
__t_and_62 = (__t_tag_61.Type == 9 && __t_tag_61.IntVal == 2465973597)
} else {

}
if __t_and_62 {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 4071879509, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_Func{1, gopurs_runtime.ArrayValues((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_8_56.UnsafePtr).V0.UnsafePtr).V0), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbRet_9_57.UnsafePtr).V0.UnsafePtr).V0}))}, true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_63
} else {

}
}
{
__t63 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}
end_branch_63:
__t64 = __t63
goto end_branch_64
} else {

}
}
{
__t64 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}
end_branch_64:
__t67 = __t64
goto end_branch_67
} else {

}
}
{
var __t_and_66 bool = false
if (mbRet_9_57.Type == 9 && mbRet_9_57.IntVal == 930809136 && mbRet_9_57.UnsafePtr != nil) {
var __t_tag_65 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbRet_9_57.UnsafePtr).V0
_ = __t_tag_65
__t_and_66 = (__t_tag_65.Type == 9 && __t_tag_65.IntVal == 3711209382)
} else {

}
if __t_and_66 {
__t67 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbRet_9_57.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_67
} else {

}
}
{
__t67 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}
end_branch_67:
return __t67
})
goto end_branch_147
} else {

}
}
{
var __t_tag_68 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0
_ = __t_tag_68
if (__t_tag_68.Type == 9 && __t_tag_68.IntVal == 4104234330) {
__t147 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_6_69 shape=App(Other) bindingType=Any
__local_var_6_69 := Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveId__74836166_2_1(force_4, (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ArrayRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V0)
_ = __local_var_6_69
mbEl_7_70 := gopurs_runtime.Apply(__local_var_6_69, gopurs_runtime.Value{})
_ = mbEl_7_70
var __t74 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
if (mbEl_7_70.Type == 9 && mbEl_7_70.IntVal == 930809136 && mbEl_7_70.UnsafePtr != nil) {
var __t73 gopurs_runtime.Value
{
var __t_tag_71 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbEl_7_70.UnsafePtr).V0
_ = __t_tag_71
if (__t_tag_71.Type == 9 && __t_tag_71.IntVal == 3711209382) {
__t73 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbEl_7_70.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_73
} else {

}
}
{
var __t_tag_72 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbEl_7_70.UnsafePtr).V0
_ = __t_tag_72
if (__t_tag_72.Type == 9 && __t_tag_72.IntVal == 2465973597) {
__t73 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 3898516306, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_Array{1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbEl_7_70.UnsafePtr).V0.UnsafePtr).V0}))}, true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_73
} else {

}
}
{
__t73 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_73:
__t74 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{__t73, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_74
} else {

}
}
{
__t74 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
}
end_branch_74:
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__t74)}
})
goto end_branch_147
} else {

}
}
{
var __t_tag_75 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0
_ = __t_tag_75
if (__t_tag_75.Type == 9 && __t_tag_75.IntVal == 2467716622) {
__t147 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_6_76 shape=App(Other) bindingType=Any
__local_var_6_76 := Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveId__74836166_2_1(force_4, (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_RecordRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V0)
_ = __local_var_6_76
mbRow_7_77 := gopurs_runtime.Apply(__local_var_6_76, gopurs_runtime.Value{})
_ = mbRow_7_77
var __t81 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
if (mbRow_7_77.Type == 9 && mbRow_7_77.IntVal == 930809136 && mbRow_7_77.UnsafePtr != nil) {
var __t80 gopurs_runtime.Value
{
var __t_tag_78 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbRow_7_77.UnsafePtr).V0
_ = __t_tag_78
if (__t_tag_78.Type == 9 && __t_tag_78.IntVal == 3711209382) {
__t80 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbRow_7_77.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_80
} else {

}
}
{
var __t_tag_79 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbRow_7_77.UnsafePtr).V0
_ = __t_tag_79
if (__t_tag_79.Type == 9 && __t_tag_79.IntVal == 2465973597) {
__t80 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 286668774, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_Record{1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbRow_7_77.UnsafePtr).V0.UnsafePtr).V0}))}, true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_80
} else {

}
}
{
__t80 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_80:
__t81 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{__t80, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_81
} else {

}
}
{
__t81 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
}
end_branch_81:
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__t81)}
})
goto end_branch_147
} else {

}
}
{
var __t_tag_82 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0
_ = __t_tag_82
if (__t_tag_82.Type == 9 && __t_tag_82.IntVal == 959242281) {
__t147 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_6_83 shape=Other bindingType=Any
__local_var_6_83 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_RowRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V1
_ = __local_var_6_83
// TAST (Let): __local_var_7_84 shape=App(Var) bindingType=Any
__local_var_7_84 := Call_Data_Traversable_sequenceDefault(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()), Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_649684152_1439734649(Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_1439734649_649684152(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe()))))
_ = __local_var_7_84
// TAST (Let): __local_var_8_85 shape=App(Other) bindingType=(ADT ["Control","Monad","ST","Internal","ST"] [(TypeVar r$scope85), (Array (ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [String, (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])])])]))])
__local_var_8_85 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, Get_Control_Monad_ST_Internal_applicativeST(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_9_86 shape=Other bindingType=Any
__local_var_9_86 := gopurs_runtime.RecordGet(v_8, "label")
_ = __local_var_9_86
// TAST (Let): __local_var_10_87 shape=App(Other) bindingType=Any
__local_var_10_87 := Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveId__74836166_2_1(force_4, gopurs_runtime.RecordGet(v_8, "typeId").IntVal)
_ = __local_var_10_87
mbT_11_88 := gopurs_runtime.Apply(__local_var_10_87, gopurs_runtime.Value{})
_ = mbT_11_88
var __t92 gopurs_runtime.Value
{
if (mbT_11_88.Type == 9 && mbT_11_88.IntVal == 930809136 && mbT_11_88.UnsafePtr == nil) {
__t92 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
goto end_branch_92
} else {

}
}
{
if (mbT_11_88.Type == 9 && mbT_11_88.IntVal == 930809136 && mbT_11_88.UnsafePtr != nil) {
var __t91 gopurs_runtime.Value
{
var __t_tag_89 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbT_11_88.UnsafePtr).V0
_ = __t_tag_89
if (__t_tag_89.Type == 9 && __t_tag_89.IntVal == 3711209382) {
__t91 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbT_11_88.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_91
} else {

}
}
{
var __t_tag_90 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbT_11_88.UnsafePtr).V0
_ = __t_tag_90
if (__t_tag_90.Type == 9 && __t_tag_90.IntVal == 2465973597) {
__t91 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{__local_var_9_86, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbT_11_88.UnsafePtr).V0.UnsafePtr).V0}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}(), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}(), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))}
goto end_branch_91
} else {

}
}
{
__t91 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_91:
__t92 = __t91
goto end_branch_92
} else {

}
}
{
__t92 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_92:
return __t92
})
}), func(v_8 struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_9_93 shape=Other bindingType=Any
__local_var_9_93 := v_8.label
_ = __local_var_9_93
// TAST (Let): __local_var_10_94 shape=App(Other) bindingType=Any
__local_var_10_94 := Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveId__74836166_2_1(force_4, v_8.typeId)
_ = __local_var_10_94
mbT_11_95 := gopurs_runtime.Apply(__local_var_10_94, gopurs_runtime.Value{})
_ = mbT_11_95
var __t99 gopurs_runtime.Value
{
if (mbT_11_95.Type == 9 && mbT_11_95.IntVal == 930809136 && mbT_11_95.UnsafePtr == nil) {
__t99 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
goto end_branch_99
} else {

}
}
{
if (mbT_11_95.Type == 9 && mbT_11_95.IntVal == 930809136 && mbT_11_95.UnsafePtr != nil) {
var __t98 gopurs_runtime.Value
{
var __t_tag_96 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbT_11_95.UnsafePtr).V0
_ = __t_tag_96
if (__t_tag_96.Type == 9 && __t_tag_96.IntVal == 3711209382) {
__t98 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbT_11_95.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_98
} else {

}
}
{
var __t_tag_97 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbT_11_95.UnsafePtr).V0
_ = __t_tag_97
if (__t_tag_97.Type == 9 && __t_tag_97.IntVal == 2465973597) {
__t98 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Str(__local_var_9_93), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbT_11_95.UnsafePtr).V0.UnsafePtr).V0}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}(), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}(), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))}
goto end_branch_98
} else {

}
}
{
__t98 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_98:
__t99 = __t98
goto end_branch_99
} else {

}
}
{
__t99 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_99:
return __t99
})
}), func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_RowRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f547970655461626c65_1, gopurs_runtime.Str(orig.label), gopurs_runtime.Int(orig.typeId))
				}() }
					return gopurs_runtime.Array(boxed)
				}())
_ = __local_var_8_85
__local_var_9_101 := gopurs_runtime.Apply(__local_var_8_85, gopurs_runtime.Value{})
_ = __local_var_9_101
mbFields_9_100 := gopurs_runtime.Apply(__local_var_7_84, __local_var_9_101)
_ = mbFields_9_100
var __t113 gopurs_runtime.Value
{
if (mbFields_9_100.Type == 9 && mbFields_9_100.IntVal == 930809136 && mbFields_9_100.UnsafePtr == nil) {
__t113 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
goto end_branch_113
} else {

}
}
{
if (mbFields_9_100.Type == 9 && mbFields_9_100.IntVal == 930809136 && mbFields_9_100.UnsafePtr != nil) {
// TAST (Let): v_10_102 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (ADT ["Data","Tuple","Tuple"] [String, (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]))])
v_10_102 := gopurs_runtime.Apply(Call_Data_Traversable_sequenceDefault(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()), gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Either_applicativeEither())), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbFields_9_100.UnsafePtr).V0)
_ = v_10_102
var __t112 gopurs_runtime.Value
{
if (v_10_102.Type == 9 && v_10_102.IntVal == 3711209382) {
__t112 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_10_102.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
})
goto end_branch_112
} else {

}
}
{
if (v_10_102.Type == 9 && v_10_102.IntVal == 2465973597) {
var __t111 gopurs_runtime.Value
{
if (__local_var_6_83.Type == 9 && __local_var_6_83.IntVal == 3711209382) {
__t111 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_83.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
})
goto end_branch_111
} else {

}
}
{
if (__local_var_6_83.Type == 9 && __local_var_6_83.IntVal == 2465973597) {
var __t110 gopurs_runtime.Value
{
var __t_tag_103 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_83.UnsafePtr).V0
_ = __t_tag_103
if (__t_tag_103.Type == 9 && __t_tag_103.IntVal == 930809136 && __t_tag_103.UnsafePtr == nil) {
__t110 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2829620449, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_Row{1, func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_10_102.UnsafePtr).V0)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}(), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil)}))}, true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
})
goto end_branch_110
} else {

}
}
{
var __t_tag_104 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_83.UnsafePtr).V0
_ = __t_tag_104
if (__t_tag_104.Type == 9 && __t_tag_104.IntVal == 930809136 && __t_tag_104.UnsafePtr != nil) {
__t110 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
mbTail_11_105 := gopurs_runtime.Apply(Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveId__74836166_2_1(force_4, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_83.UnsafePtr).V0.UnsafePtr).V0.IntVal), gopurs_runtime.Value{})
_ = mbTail_11_105
var __t109 gopurs_runtime.Value
{
if (mbTail_11_105.Type == 9 && mbTail_11_105.IntVal == 930809136 && mbTail_11_105.UnsafePtr == nil) {
__t109 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
goto end_branch_109
} else {

}
}
{
if (mbTail_11_105.Type == 9 && mbTail_11_105.IntVal == 930809136 && mbTail_11_105.UnsafePtr != nil) {
var __t108 gopurs_runtime.Value
{
var __t_tag_106 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbTail_11_105.UnsafePtr).V0
_ = __t_tag_106
if (__t_tag_106.Type == 9 && __t_tag_106.IntVal == 3711209382) {
__t108 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbTail_11_105.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_108
} else {

}
}
{
var __t_tag_107 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbTail_11_105.UnsafePtr).V0
_ = __t_tag_107
if (__t_tag_107.Type == 9 && __t_tag_107.IntVal == 2465973597) {
__t108 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2829620449, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_Backend_Optimizer_CoreFn_Row{1, func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_10_102.UnsafePtr).V0)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}(), (&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbTail_11_105.UnsafePtr).V0.UnsafePtr).V0})}))}, true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_108
} else {

}
}
{
__t108 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_108:
__t109 = __t108
goto end_branch_109
} else {

}
}
{
__t109 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_109:
return __t109
})
goto end_branch_110
} else {

}
}
{
__t110 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_110:
__t111 = __t110
goto end_branch_111
} else {

}
}
{
__t111 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_111:
__t112 = __t111
goto end_branch_112
} else {

}
}
{
__t112 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_112:
__t113 = gopurs_runtime.Apply(__t112, gopurs_runtime.Value{})
goto end_branch_113
} else {

}
}
{
__t113 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_113:
return __t113
})
goto end_branch_147
} else {

}
}
{
var __t_tag_114 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0
_ = __t_tag_114
if (__t_tag_114.Type == 9 && __t_tag_114.IntVal == 3026403865) {
__t147 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_6_115 shape=Other bindingType=Any
__local_var_6_115 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ForAllRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V0
_ = __local_var_6_115
// TAST (Let): __local_var_7_116 shape=App(Other) bindingType=Any
__local_var_7_116 := Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveId__74836166_2_1(force_4, (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ForAllRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V1)
_ = __local_var_7_116
mbBody_8_117 := gopurs_runtime.Apply(__local_var_7_116, gopurs_runtime.Value{})
_ = mbBody_8_117
// TAST (Let): __local_var_9_118 shape=App(Var) bindingType=Any
__local_var_9_118 := gopurs_runtime.Apply(Get_Data_Functor_map__348657990(), gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_ForAll(), func() gopurs_runtime.Value {
					arr := __local_var_6_115
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()))
_ = __local_var_9_118
var __t119 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
if (mbBody_8_117.Type == 9 && mbBody_8_117.IntVal == 930809136 && mbBody_8_117.UnsafePtr != nil) {
__t119 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Apply(__local_var_9_118, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbBody_8_117.UnsafePtr).V0), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_119
} else {

}
}
{
__t119 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
}
end_branch_119:
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__t119)}
})
goto end_branch_147
} else {

}
}
{
var __t_tag_120 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0
_ = __t_tag_120
if (__t_tag_120.Type == 9 && __t_tag_120.IntVal == 3791636499) {
__t147 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_6_121 shape=Other bindingType=Any
__local_var_6_121 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ConstrainedRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V1
_ = __local_var_6_121
// TAST (Let): __local_var_7_122 shape=App(Var) bindingType=Any
__local_var_7_122 := Call_Data_Traversable_sequenceDefault(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()), Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_649684152_1439734649(Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_1439734649_649684152(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe()))))
_ = __local_var_7_122
// TAST (Let): __local_var_8_123 shape=App(Other) bindingType=(ADT ["Control","Monad","ST","Internal","ST"] [(TypeVar r$scope85), (Array (ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [(Array String), (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))])])]))])
__local_var_8_123 := gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, Get_Control_Monad_ST_Internal_applicativeST(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_9_124 shape=Other bindingType=Any
__local_var_9_124 := gopurs_runtime.RecordGet(v_8, "fqn")
_ = __local_var_9_124
// TAST (Let): __local_var_10_125 shape=App(Other) bindingType=Any
__local_var_10_125 := Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveArgs__2167616646_3_7(force_4, gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(v_8, "args")))
_ = __local_var_10_125
mbArgs_11_126 := gopurs_runtime.Apply(__local_var_10_125, gopurs_runtime.Value{})
_ = mbArgs_11_126
var __t130 gopurs_runtime.Value
{
if (mbArgs_11_126.Type == 9 && mbArgs_11_126.IntVal == 930809136 && mbArgs_11_126.UnsafePtr == nil) {
__t130 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
goto end_branch_130
} else {

}
}
{
if (mbArgs_11_126.Type == 9 && mbArgs_11_126.IntVal == 930809136 && mbArgs_11_126.UnsafePtr != nil) {
var __t129 gopurs_runtime.Value
{
var __t_tag_127 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_11_126.UnsafePtr).V0
_ = __t_tag_127
if (__t_tag_127.Type == 9 && __t_tag_127.IntVal == 3711209382) {
__t129 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_11_126.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_129
} else {

}
}
{
var __t_tag_128 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_11_126.UnsafePtr).V0
_ = __t_tag_128
if (__t_tag_128.Type == 9 && __t_tag_128.IntVal == 2465973597) {
__t129 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{__local_var_9_124, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_11_126.UnsafePtr).V0.UnsafePtr).V0}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}(), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}(), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))}
goto end_branch_129
} else {

}
}
{
__t129 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_129:
__t130 = __t129
goto end_branch_130
} else {

}
}
{
__t130 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_130:
return __t130
})
}), func(v_8 struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_9_131 shape=Other bindingType=Any
__local_var_9_131 := v_8.fqn
_ = __local_var_9_131
// TAST (Let): __local_var_10_132 shape=App(Other) bindingType=Any
__local_var_10_132 := Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveArgs__2167616646_3_7(force_4, v_8.args)
_ = __local_var_10_132
mbArgs_11_133 := gopurs_runtime.Apply(__local_var_10_132, gopurs_runtime.Value{})
_ = mbArgs_11_133
var __t137 gopurs_runtime.Value
{
if (mbArgs_11_133.Type == 9 && mbArgs_11_133.IntVal == 930809136 && mbArgs_11_133.UnsafePtr == nil) {
__t137 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
goto end_branch_137
} else {

}
}
{
if (mbArgs_11_133.Type == 9 && mbArgs_11_133.IntVal == 930809136 && mbArgs_11_133.UnsafePtr != nil) {
var __t136 gopurs_runtime.Value
{
var __t_tag_134 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_11_133.UnsafePtr).V0
_ = __t_tag_134
if (__t_tag_134.Type == 9 && __t_tag_134.IntVal == 3711209382) {
__t136 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_11_133.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
goto end_branch_136
} else {

}
}
{
var __t_tag_135 gopurs_runtime.Value = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_11_133.UnsafePtr).V0
_ = __t_tag_135
if (__t_tag_135.Type == 9 && __t_tag_135.IntVal == 2465973597) {
__t136 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{func() gopurs_runtime.Value {
					arr := __local_var_9_131
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbArgs_11_133.UnsafePtr).V0.UnsafePtr).V0}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}(), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}(), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))}
goto end_branch_136
} else {

}
}
{
__t136 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_136:
__t137 = __t136
goto end_branch_137
} else {

}
}
{
__t137 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_137:
return __t137
})
}), func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeTable_ConstrainedRef)((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(ref_5.UnsafePtr).V0.UnsafePtr).V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f547970655461626c65_0, gopurs_runtime.IntArray(orig.args), func() gopurs_runtime.Value {
					arr := orig.fqn
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}())
_ = __local_var_8_123
__local_var_9_139 := gopurs_runtime.Apply(__local_var_8_123, gopurs_runtime.Value{})
_ = __local_var_9_139
mbConsts_9_138 := gopurs_runtime.Apply(__local_var_7_122, __local_var_9_139)
_ = mbConsts_9_138
var __t146 gopurs_runtime.Value
{
if (mbConsts_9_138.Type == 9 && mbConsts_9_138.IntVal == 930809136 && mbConsts_9_138.UnsafePtr == nil) {
__t146 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
goto end_branch_146
} else {

}
}
{
if (mbConsts_9_138.Type == 9 && mbConsts_9_138.IntVal == 930809136 && mbConsts_9_138.UnsafePtr != nil) {
// TAST (Let): v_10_140 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (ADT ["Data","Tuple","Tuple"] [(Array String), (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))]))])
v_10_140 := gopurs_runtime.Apply(Call_Data_Traversable_sequenceDefault(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()), gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Either_applicativeEither())), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbConsts_9_138.UnsafePtr).V0)
_ = v_10_140
var __t145 gopurs_runtime.Value
{
if (v_10_140.Type == 9 && v_10_140.IntVal == 3711209382) {
__t145 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_10_140.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
})
goto end_branch_145
} else {

}
}
{
if (v_10_140.Type == 9 && v_10_140.IntVal == 2465973597) {
var __t144 gopurs_runtime.Value
{
if (__local_var_6_121.Type == 9 && __local_var_6_121.IntVal == 3711209382) {
__t144 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_121.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
})
goto end_branch_144
} else {

}
}
{
if (__local_var_6_121.Type == 9 && __local_var_6_121.IntVal == 2465973597) {
__t144 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
mbBody_11_141 := gopurs_runtime.Apply(Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveId__74836166_2_1(force_4, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_121.UnsafePtr).V0.IntVal), gopurs_runtime.Value{})
_ = mbBody_11_141
// TAST (Let): __local_var_12_142 shape=App(Var) bindingType=Any
__local_var_12_142 := gopurs_runtime.Apply(Get_Data_Functor_map__348657990(), gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_ConstrainedType(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_10_140.UnsafePtr).V0))
_ = __local_var_12_142
var __t143 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
if (mbBody_11_141.Type == 9 && mbBody_11_141.IntVal == 930809136 && mbBody_11_141.UnsafePtr != nil) {
__t143 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Apply(__local_var_12_142, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbBody_11_141.UnsafePtr).V0), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_143
} else {

}
}
{
__t143 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
}
end_branch_143:
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__t143)}
})
goto end_branch_144
} else {

}
}
{
__t144 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_144:
__t145 = __t144
goto end_branch_145
} else {

}
}
{
__t145 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_145:
__t146 = gopurs_runtime.Apply(__t145, gopurs_runtime.Value{})
goto end_branch_146
} else {

}
}
{
__t146 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_146:
return __t146
})
goto end_branch_147
} else {

}
}
{
__t147 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_147:
__t148 = __t147
goto end_branch_148
} else {

}
}
{
__t148 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_148:
return __t148
}
_ = Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveType__3867245703_4_30
arrayIntrinsic_arg_150 := Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeRef()
_ = arrayIntrinsic_arg_150
_ = arrayIntrinsic_arg_150
arrayIntrinsic_arg_151 := gopurs_runtime.Array(typeTableJson_0)
_ = arrayIntrinsic_arg_151
_ = arrayIntrinsic_arg_151
// TAST (Let): typeRefs_5_149 shape=App(Var) bindingType=(Array (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["PureScript","Backend","Optimizer","CoreFn","TypeTable","TypeRef"] [])]))
typeRefs_5_149 := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
					arr := func() []struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
arr_val_arrayMap5 := arrayIntrinsic_arg_151
_ = arr_val_arrayMap5
_ = arr_val_arrayMap5
arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
_ = arr_go_arrayMap5
res_go_arrayMap5 := make([]struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}, len(arr_go_arrayMap5))
_ = res_go_arrayMap5
for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
res_go_arrayMap5[i_arrayMap5] = Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeRef(v_arrayMap5)
}
return res_go_arrayMap5
}()
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				_v := v
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}() }
					return gopurs_runtime.Array(boxed)
				}())
_ = typeRefs_5_149
pending_6_152 := gopurs_runtime.Apply2(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Apply2(Get_Data_FunctorWithIndex_mapWithIndexArray(), gopurs_runtime.Func2(func(ix_6 gopurs_runtime.Value, v_7 gopurs_runtime.Value) gopurs_runtime.Value {
return ix_6
}), gopurs_runtime.Array(typeTableJson_0)), gopurs_runtime.Value{})
_ = pending_6_152
// TAST (Let): __local_var_7_153 shape=App(Var) bindingType=Any
__local_var_7_153 := gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Bool(true))
_ = __local_var_7_153
// TAST (Let): settle_8_154 shape=EffectBind(App(Var)) bindingType=(ADT ["Control","Monad","ST","Internal","ST"] [(TypeVar r$scope85), Unit])
settle_8_154 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
changed_8_155 := gopurs_runtime.Apply(__local_var_7_153, gopurs_runtime.Value{})
_ = changed_8_155
return gopurs_runtime.Apply3(Get_Control_Monad_ST_Internal_while(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.ReadSTRef(changed_8_155)
}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
indices_9_156 := gopurs_runtime.ReadSTRef(pending_6_152)
_ = indices_9_156
next_10_157 := gopurs_runtime.Apply(Get_Data_Array_ST_go__new(), gopurs_runtime.Value{})
_ = next_10_157
_dollar___unused_11_158 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Get_Control_Monad_ST_Internal_forImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int(gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(indices_9_156))).IntVal), gopurs_runtime.Func(func(pos_11 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
arrayUnsafe_value_160 := indices_9_156
_ = arrayUnsafe_value_160
arrayUnsafe_index_161 := pos_11.IntVal
_ = arrayUnsafe_index_161
// TAST (Let): ix_12_159 shape=Other bindingType=Int
ix_12_159 := gopurs_runtime.ArrayAccess(arrayUnsafe_value_160, int(arrayUnsafe_index_161)).IntVal
_ = ix_12_159
arrayUnsafe_value_163 := typeRefs_5_149
_ = arrayUnsafe_value_163
arrayUnsafe_source_163 := arrayUnsafe_value_163
_ = arrayUnsafe_source_163
arrayUnsafe_index_164 := ix_12_159
_ = arrayUnsafe_index_164
// TAST (Let): __local_var_13_162 shape=App(Other) bindingType=Any
__local_var_13_162 := Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveType__3867245703_4_30(false, ((arrayUnsafe_source_163))[arrayUnsafe_index_164])
_ = __local_var_13_162
mbVal_14_165 := gopurs_runtime.Apply(__local_var_13_162, gopurs_runtime.Value{})
_ = mbVal_14_165
var __t168 gopurs_runtime.Value
{
if (mbVal_14_165.Type == 9 && mbVal_14_165.IntVal == 930809136 && mbVal_14_165.UnsafePtr != nil) {
_dollar___unused_15_166 := gopurs_runtime.UncurriedApp3(Get_Data_Array_ST_pokeImpl(), gopurs_runtime.Int(ix_12_159), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mbVal_14_165.UnsafePtr).V0}))}, resArray_1_0)
_ = _dollar___unused_15_166
__t168 = Get_Data_Unit_unit()
goto end_branch_168
} else {

}
}
{
if (mbVal_14_165.Type == 9 && mbVal_14_165.IntVal == 930809136 && mbVal_14_165.UnsafePtr == nil) {
_dollar___unused_15_167 := gopurs_runtime.UncurriedApp2(Get_Data_Array_ST_pushImpl(), gopurs_runtime.Int(ix_12_159), next_10_157)
_ = _dollar___unused_15_167
__t168 = Get_Data_Unit_unit()
goto end_branch_168
} else {

}
}
{
__t168 = gopurs_runtime.Apply(func() gopurs_runtime.Value { panic("Failed pattern match") }(), gopurs_runtime.Value{})
}
end_branch_168:
return __t168
})
})), gopurs_runtime.Value{})
_ = _dollar___unused_11_158
remaining_12_169 := gopurs_runtime.UncurriedApp(Get_Data_Array_ST_unsafeFreezeImpl(), next_10_157)
_ = remaining_12_169
_dollar___unused_13_170 := gopurs_runtime.WriteSTRef(pending_6_152, remaining_12_169)
_ = _dollar___unused_13_170
_dollar___unused_14_171 := gopurs_runtime.WriteSTRef(changed_8_155, gopurs_runtime.Bool((gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(remaining_12_169))).IntVal) < (gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(indices_9_156))).IntVal)))
_ = _dollar___unused_14_171
return Get_Data_Unit_unit()
}), gopurs_runtime.Value{})
}
_ = settle_8_154
_dollar___unused_9_172 := settle_8_154(gopurs_runtime.Value{})
_ = _dollar___unused_9_172
_dollar___unused_10_173 := gopurs_runtime.Apply3(Get_Control_Monad_ST_Internal_while(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_10_174 shape=App(Var) bindingType=Any
__local_var_10_174 := gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_HeytingAlgebra_boolNot(), Get_Data_Array_null())
_ = __local_var_10_174
__local_var_11_175 := gopurs_runtime.ReadSTRef(pending_6_152)
_ = __local_var_11_175
return gopurs_runtime.Apply(__local_var_10_174, __local_var_11_175)
}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
indices_10_176 := gopurs_runtime.ReadSTRef(pending_6_152)
_ = indices_10_176
// TAST (Let): v_11_177 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(Record (Row [head: Int, tail: (Array Int)] Empty))])
v_11_177 := gopurs_runtime.UncurriedApp3(Get_Data_Array_unconsImpl(), gopurs_runtime.Func(func(v_11 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}), gopurs_runtime.Func2(func(x_11 gopurs_runtime.Value, xs_12 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f547970655461626c65_2, x_11, xs_12), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
}), indices_10_176)
_ = v_11_177
var __t184 gopurs_runtime.Value
{
if (v_11_177.Type == 9 && v_11_177.IntVal == 930809136 && v_11_177.UnsafePtr == nil) {
__t184 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Unit_unit()
})
goto end_branch_184
} else {

}
}
{
if (v_11_177.Type == 9 && v_11_177.IntVal == 930809136 && v_11_177.UnsafePtr != nil) {
__t184 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
arrayUnsafe_value_179 := typeRefs_5_149
_ = arrayUnsafe_value_179
arrayUnsafe_source_179 := arrayUnsafe_value_179
_ = arrayUnsafe_source_179
arrayUnsafe_index_180 := gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_11_177.UnsafePtr).V0, "head").IntVal
_ = arrayUnsafe_index_180
val_12_178 := gopurs_runtime.Apply(Call_local_PureScript_Backend_Optimizer_CoreFn_TypeTable_resolveType__3867245703_4_30(true, ((arrayUnsafe_source_179))[arrayUnsafe_index_180]), gopurs_runtime.Value{})
_ = val_12_178
var __t182 gopurs_runtime.Value
{
if (val_12_178.Type == 9 && val_12_178.IntVal == 930809136 && val_12_178.UnsafePtr == nil) {
__t182 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "Cycle"}))}, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_182
} else {

}
}
{
if (val_12_178.Type == 9 && val_12_178.IntVal == 930809136 && val_12_178.UnsafePtr != nil) {
__t182 = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(val_12_178.UnsafePtr).V0
goto end_branch_182
} else {

}
}
{
__t182 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_182:
_dollar___unused_13_181 := gopurs_runtime.UncurriedApp3(Get_Data_Array_ST_pokeImpl(), gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_11_177.UnsafePtr).V0, "head"), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{__t182, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))}, resArray_1_0)
_ = _dollar___unused_13_181
_dollar___unused_14_183 := gopurs_runtime.WriteSTRef(pending_6_152, gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_11_177.UnsafePtr).V0, "tail"))
_ = _dollar___unused_14_183
return settle_8_154(gopurs_runtime.Value{})
})
goto end_branch_184
} else {

}
}
{
__t184 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_184:
return gopurs_runtime.Apply(__t184, gopurs_runtime.Value{})
}), gopurs_runtime.Value{})
_ = _dollar___unused_10_173
finalRes_11_185 := gopurs_runtime.UncurriedApp(Get_Data_Array_ST_freezeImpl(), resArray_1_0)
_ = finalRes_11_185
traverseEither_arg_186 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
_ = traverseEither_arg_186
_ = traverseEither_arg_186
traverseEither_arg_187 := Get_Data_Either_applicativeEither()
_ = traverseEither_arg_187
_ = traverseEither_arg_187
traverseEither_arg_189 := func(v_12 gopurs_runtime.Value) gopurs_runtime.Value {
var __t188 gopurs_runtime.Value
{
if (v_12.Type == 9 && v_12.IntVal == 930809136 && v_12.UnsafePtr != nil) {
__t188 = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_12.UnsafePtr).V0
goto end_branch_188
} else {

}
}
{
if (v_12.Type == 9 && v_12.IntVal == 930809136 && v_12.UnsafePtr == nil) {
__t188 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "Unresolved Type (Cycle Deadlock)"}))}, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_188
} else {

}
}
{
__t188 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_188:
return __t188
}
_ = traverseEither_arg_189
_ = traverseEither_arg_189
traverseEither_arg_190 := finalRes_11_185
_ = traverseEither_arg_190
_ = traverseEither_arg_190
return func() gopurs_runtime.Value {
traverseEither_values_191 := gopurs_runtime.ArrayValues(traverseEither_arg_190)
_ = traverseEither_values_191
traverseEither_output_191 := make([]gopurs_runtime.Value, len(traverseEither_values_191))
_ = traverseEither_output_191
traverseEither_firstError_191 := gopurs_runtime.Value{}
_ = traverseEither_firstError_191
traverseEither_failed_191 := false
_ = traverseEither_failed_191
for traverseEither_index_191, traverseEither_value_191 := range traverseEither_values_191 {
traverseEither_result_191 := traverseEither_arg_189(traverseEither_value_191)
_ = traverseEither_result_191
if (traverseEither_result_191.Type == 9 && traverseEither_result_191.IntVal == 2465973597) {
traverseEither_output_191[traverseEither_index_191] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_191.UnsafePtr).V0
} else {
if (traverseEither_result_191.Type == 9 && traverseEither_result_191.IntVal == 3711209382) {
if !(traverseEither_failed_191) {
traverseEither_firstError_191 = traverseEither_result_191
traverseEither_failed_191 = true
} else {

}
} else {
panic("Failed pattern match")
}
}
}
if traverseEither_failed_191 {
return traverseEither_firstError_191
} else {

}
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(traverseEither_output_191), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}()
})
}

func Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTablePS(typeTableJson_0 []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
// TAST (Let): v_1_0 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))])
v_1_0 := gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_run(), Call_PureScript_Backend_Optimizer_CoreFn_TypeTable_decodeTypeTableST(typeTableJson_0))
_ = v_1_0
var __t1 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 3711209382) {
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_1
} else {

}
}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 2465973597) {
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V0, true}
goto end_branch_1
} else {

}
}
{
__t1 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_1201789390_1950344881(in *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]) *Constructor_Data_Monoid_Monoid[string] {
	if in == nil { return nil }
	out := &Constructor_Data_Monoid_Monoid[string]{}
		out.V0 = in.V0
		out.V1 = in.V1.StrVal()
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_138441832_3103076375(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{}
		out.V0 = in.V0.StrVal()
		out.V1 = in.V1
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_1439734649_649684152(in *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) *Constructor_Control_Applicative_Applicative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Control_Applicative_Applicative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_1950344881_1201789390(in *Constructor_Data_Monoid_Monoid[string]) *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]{}
		out.V0 = in.V0
		out.V1 = gopurs_runtime.Str(in.V1)
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_3094389156_742090555(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[string] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[string]{}
		out.V0 = in.V0.StrVal()
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_TypeTable_649684152_1439734649(in *Constructor_Control_Applicative_Applicative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Control_Applicative_Applicative[gopurs_runtime.Value])(unsafe.Pointer(in))
}



var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f547970655461626c65_0 = gopurs_runtime.InternRecordKeys2("args", "fqn")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f547970655461626c65_1 = gopurs_runtime.InternRecordKeys2("label", "typeId")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f547970655461626c65_2 = gopurs_runtime.InternRecordKeys2("head", "tail")
