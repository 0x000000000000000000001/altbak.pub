package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Test_JsonTypedAst_compose gopurs_runtime.Value
var once_Test_JsonTypedAst_compose sync.Once
func Get_Test_JsonTypedAst_compose() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose.Do(func() {
		cache_Test_JsonTypedAst_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Test_JsonTypedAst_compose
}

var cache_Test_JsonTypedAst_tag gopurs_runtime.Value
var once_Test_JsonTypedAst_tag sync.Once
func Get_Test_JsonTypedAst_tag() gopurs_runtime.Value {
	once_Test_JsonTypedAst_tag.Do(func() {
		cache_Test_JsonTypedAst_tag = gopurs_runtime.Func2(func(name_0_box gopurs_runtime.Value, fields_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_tag(name_0_box.StrVal(), gopurs_runtime.ArrayValues(fields_1_box))
})
	})
	return cache_Test_JsonTypedAst_tag
}

var cache_Test_JsonTypedAst_map__2882421351 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__2882421351 sync.Once
func Get_Test_JsonTypedAst_map__2882421351() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__2882421351.Do(func() {
		cache_Test_JsonTypedAst_map__2882421351 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__2882421351(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__2882421351
}

var cache_Test_JsonTypedAst_compose__2596361574 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__2596361574 sync.Once
func Get_Test_JsonTypedAst_compose__2596361574() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__2596361574.Do(func() {
		cache_Test_JsonTypedAst_compose__2596361574 = gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__2596361574(__eta_norm_1_unused_0_box, __eta_norm_0_unused_1_box)
})
	})
	return cache_Test_JsonTypedAst_compose__2596361574
}

var cache_Test_JsonTypedAst_array__3697584097 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__3697584097 sync.Once
func Get_Test_JsonTypedAst_array__3697584097() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__3697584097.Do(func() {
		cache_Test_JsonTypedAst_array__3697584097 = gopurs_runtime.Func(func(encode_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__3697584097(encode_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_array__3697584097
}

var cache_Test_JsonTypedAst_strings gopurs_runtime.Value
var once_Test_JsonTypedAst_strings sync.Once
func Get_Test_JsonTypedAst_strings() gopurs_runtime.Value {
	once_Test_JsonTypedAst_strings.Do(func() {
		cache_Test_JsonTypedAst_strings = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Argonaut_Core_fromString()))
	})
	return cache_Test_JsonTypedAst_strings
}

var cache_Test_JsonTypedAst_compose__1960750271 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1960750271 sync.Once
func Get_Test_JsonTypedAst_compose__1960750271() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1960750271.Do(func() {
		cache_Test_JsonTypedAst_compose__1960750271 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1960750271(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__1960750271
}

var cache_Test_JsonTypedAst_compose__4167582645 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__4167582645 sync.Once
func Get_Test_JsonTypedAst_compose__4167582645() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__4167582645.Do(func() {
		cache_Test_JsonTypedAst_compose__4167582645 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__4167582645(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__4167582645
}

var cache_Test_JsonTypedAst_compose__2898691839 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__2898691839 sync.Once
func Get_Test_JsonTypedAst_compose__2898691839() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__2898691839.Do(func() {
		cache_Test_JsonTypedAst_compose__2898691839 = gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__2898691839(__eta_norm_1_unused_0_box, __eta_norm_0_unused_1_box)
})
	})
	return cache_Test_JsonTypedAst_compose__2898691839
}

var cache_Test_JsonTypedAst_compose__1809234095 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1809234095 sync.Once
func Get_Test_JsonTypedAst_compose__1809234095() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1809234095.Do(func() {
		cache_Test_JsonTypedAst_compose__1809234095 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1809234095(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, gopurs_runtime.ArrayValues(__eta_norm_0_2_box))
})
	})
	return cache_Test_JsonTypedAst_compose__1809234095
}

var cache_Test_JsonTypedAst_map__1153413029 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__1153413029 sync.Once
func Get_Test_JsonTypedAst_map__1153413029() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__1153413029.Do(func() {
		cache_Test_JsonTypedAst_map__1153413029 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__1153413029(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__1153413029
}

var cache_Test_JsonTypedAst_map__3612384104 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__3612384104 sync.Once
func Get_Test_JsonTypedAst_map__3612384104() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__3612384104.Do(func() {
		cache_Test_JsonTypedAst_map__3612384104 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__3612384104(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__3612384104
}

var cache_Test_JsonTypedAst_map__335219655 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__335219655 sync.Once
func Get_Test_JsonTypedAst_map__335219655() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__335219655.Do(func() {
		cache_Test_JsonTypedAst_map__335219655 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__335219655(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__335219655
}

var cache_Test_JsonTypedAst_pair__3933384062 gopurs_runtime.Value
var once_Test_JsonTypedAst_pair__3933384062 sync.Once
func Get_Test_JsonTypedAst_pair__3933384062() gopurs_runtime.Value {
	once_Test_JsonTypedAst_pair__3933384062.Do(func() {
		cache_Test_JsonTypedAst_pair__3933384062 = gopurs_runtime.Func3(func(encodeA_unused_0_box gopurs_runtime.Value, encodeB_unused_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_pair__3933384062(encodeA_unused_0_box, encodeB_unused_1_box, Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_2_box)))
})
	})
	return cache_Test_JsonTypedAst_pair__3933384062
}

var cache_Test_JsonTypedAst_pair__3901186305 gopurs_runtime.Value
var once_Test_JsonTypedAst_pair__3901186305 sync.Once
func Get_Test_JsonTypedAst_pair__3901186305() gopurs_runtime.Value {
	once_Test_JsonTypedAst_pair__3901186305.Do(func() {
		cache_Test_JsonTypedAst_pair__3901186305 = gopurs_runtime.Func3(func(encodeA_unused_0_box gopurs_runtime.Value, encodeB_unused_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_pair__3901186305(encodeA_unused_0_box, encodeB_unused_1_box, Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_2_box)))
})
	})
	return cache_Test_JsonTypedAst_pair__3901186305
}

var cache_Test_JsonTypedAst_optional__2930942292 gopurs_runtime.Value
var once_Test_JsonTypedAst_optional__2930942292 sync.Once
func Get_Test_JsonTypedAst_optional__2930942292() gopurs_runtime.Value {
	once_Test_JsonTypedAst_optional__2930942292.Do(func() {
		cache_Test_JsonTypedAst_optional__2930942292 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_optional__2930942292(encode_unused_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_1_box))
})
	})
	return cache_Test_JsonTypedAst_optional__2930942292
}

var cache_Test_JsonTypedAst_array__1328335825 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__1328335825 sync.Once
func Get_Test_JsonTypedAst_array__1328335825() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__1328335825.Do(func() {
		cache_Test_JsonTypedAst_array__1328335825 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__1328335825(encode_unused_0_box, func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__1328335825
}

var cache_Test_JsonTypedAst_array__2264925884 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__2264925884 sync.Once
func Get_Test_JsonTypedAst_array__2264925884() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__2264925884.Do(func() {
		cache_Test_JsonTypedAst_array__2264925884 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__2264925884(encode_unused_0_box, func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__2264925884
}

var cache_Test_JsonTypedAst_array__3037142081 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__3037142081 sync.Once
func Get_Test_JsonTypedAst_array__3037142081() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__3037142081.Do(func() {
		cache_Test_JsonTypedAst_array__3037142081 = gopurs_runtime.Func(func(encode_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__3037142081(encode_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_array__3037142081
}

var cache_Test_JsonTypedAst_array__1656577139 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__1656577139 sync.Once
func Get_Test_JsonTypedAst_array__1656577139() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__1656577139.Do(func() {
		cache_Test_JsonTypedAst_array__1656577139 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__1656577139(encode_unused_0_box, gopurs_runtime.ArrayValues(__eta_norm_0_1_box))
})
	})
	return cache_Test_JsonTypedAst_array__1656577139
}

var cache_Test_JsonTypedAst_exprType gopurs_runtime.Value
var once_Test_JsonTypedAst_exprType sync.Once
func Get_Test_JsonTypedAst_exprType() gopurs_runtime.Value {
	once_Test_JsonTypedAst_exprType.Do(func() {
		cache_Test_JsonTypedAst_exprType = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_exprType(v_0_box)
})
	})
	return cache_Test_JsonTypedAst_exprType
}

var cache_Test_JsonTypedAst_constraint gopurs_runtime.Value
var once_Test_JsonTypedAst_constraint sync.Once
func Get_Test_JsonTypedAst_constraint() gopurs_runtime.Value {
	once_Test_JsonTypedAst_constraint.Do(func() {
		cache_Test_JsonTypedAst_constraint = gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_constraint(Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](value_0_box)))
})
	})
	return cache_Test_JsonTypedAst_constraint
}

var cache_Test_JsonTypedAst_compose__530842612 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__530842612 sync.Once
func Get_Test_JsonTypedAst_compose__530842612() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__530842612.Do(func() {
		cache_Test_JsonTypedAst_compose__530842612 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__530842612(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__530842612
}

var cache_Test_JsonTypedAst_optional__1048834470 gopurs_runtime.Value
var once_Test_JsonTypedAst_optional__1048834470 sync.Once
func Get_Test_JsonTypedAst_optional__1048834470() gopurs_runtime.Value {
	once_Test_JsonTypedAst_optional__1048834470.Do(func() {
		cache_Test_JsonTypedAst_optional__1048834470 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_optional__1048834470(encode_unused_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_1_box))
})
	})
	return cache_Test_JsonTypedAst_optional__1048834470
}

var cache_Test_JsonTypedAst_ident gopurs_runtime.Value
var once_Test_JsonTypedAst_ident sync.Once
func Get_Test_JsonTypedAst_ident() gopurs_runtime.Value {
	once_Test_JsonTypedAst_ident.Do(func() {
		cache_Test_JsonTypedAst_ident = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_ident(v_0_box.StrVal())
})
	})
	return cache_Test_JsonTypedAst_ident
}

var cache_Test_JsonTypedAst_pair__489712517 gopurs_runtime.Value
var once_Test_JsonTypedAst_pair__489712517 sync.Once
func Get_Test_JsonTypedAst_pair__489712517() gopurs_runtime.Value {
	once_Test_JsonTypedAst_pair__489712517.Do(func() {
		cache_Test_JsonTypedAst_pair__489712517 = gopurs_runtime.Func3(func(encodeA_unused_0_box gopurs_runtime.Value, encodeB_unused_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_pair__489712517(encodeA_unused_0_box, encodeB_unused_1_box, Rebox_Test_JsonTypedAst_138441832_1183442294(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_2_box)))
})
	})
	return cache_Test_JsonTypedAst_pair__489712517
}

var cache_Test_JsonTypedAst_map__304243868 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__304243868 sync.Once
func Get_Test_JsonTypedAst_map__304243868() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__304243868.Do(func() {
		cache_Test_JsonTypedAst_map__304243868 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__304243868(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__304243868
}

var cache_Test_JsonTypedAst_compose__1418007309 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1418007309 sync.Once
func Get_Test_JsonTypedAst_compose__1418007309() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1418007309.Do(func() {
		cache_Test_JsonTypedAst_compose__1418007309 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1418007309(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_1183442294(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__1418007309
}

var cache_Test_JsonTypedAst_compose__4074062713 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__4074062713 sync.Once
func Get_Test_JsonTypedAst_compose__4074062713() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__4074062713.Do(func() {
		cache_Test_JsonTypedAst_compose__4074062713 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__4074062713(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_1183442294(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__4074062713
}

var cache_Test_JsonTypedAst_compose__1540100040 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1540100040 sync.Once
func Get_Test_JsonTypedAst_compose__1540100040() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1540100040.Do(func() {
		cache_Test_JsonTypedAst_compose__1540100040 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1540100040(__eta_norm_2_unused_0_box, __eta_norm_1_1_box, func() []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_1183442294(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__1540100040
}

var cache_Test_JsonTypedAst_compose__395289849 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__395289849 sync.Once
func Get_Test_JsonTypedAst_compose__395289849() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__395289849.Do(func() {
		cache_Test_JsonTypedAst_compose__395289849 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__395289849(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__395289849
}

var cache_Test_JsonTypedAst_compose__306816136 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__306816136 sync.Once
func Get_Test_JsonTypedAst_compose__306816136() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__306816136.Do(func() {
		cache_Test_JsonTypedAst_compose__306816136 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__306816136(__eta_norm_2_unused_0_box, __eta_norm_1_1_box, func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__306816136
}

var cache_Test_JsonTypedAst_properName gopurs_runtime.Value
var once_Test_JsonTypedAst_properName sync.Once
func Get_Test_JsonTypedAst_properName() gopurs_runtime.Value {
	once_Test_JsonTypedAst_properName.Do(func() {
		cache_Test_JsonTypedAst_properName = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_properName(v_0_box.StrVal())
})
	})
	return cache_Test_JsonTypedAst_properName
}

var cache_Test_JsonTypedAst_moduleName gopurs_runtime.Value
var once_Test_JsonTypedAst_moduleName sync.Once
func Get_Test_JsonTypedAst_moduleName() gopurs_runtime.Value {
	once_Test_JsonTypedAst_moduleName.Do(func() {
		cache_Test_JsonTypedAst_moduleName = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_moduleName(v_0_box.StrVal())
})
	})
	return cache_Test_JsonTypedAst_moduleName
}

var cache_Test_JsonTypedAst_optional__3921056430 gopurs_runtime.Value
var once_Test_JsonTypedAst_optional__3921056430 sync.Once
func Get_Test_JsonTypedAst_optional__3921056430() gopurs_runtime.Value {
	once_Test_JsonTypedAst_optional__3921056430.Do(func() {
		cache_Test_JsonTypedAst_optional__3921056430 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_optional__3921056430(encode_unused_0_box, Rebox_Test_JsonTypedAst_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_1_box)))
})
	})
	return cache_Test_JsonTypedAst_optional__3921056430
}

var cache_Test_JsonTypedAst_qualified__1639451710 gopurs_runtime.Value
var once_Test_JsonTypedAst_qualified__1639451710 sync.Once
func Get_Test_JsonTypedAst_qualified__1639451710() gopurs_runtime.Value {
	once_Test_JsonTypedAst_qualified__1639451710.Do(func() {
		cache_Test_JsonTypedAst_qualified__1639451710 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_qualified__1639451710(encode_unused_0_box, Rebox_Test_JsonTypedAst_1566812721_4010071022(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[gopurs_runtime.Value]](v_1_box)))
})
	})
	return cache_Test_JsonTypedAst_qualified__1639451710
}

var cache_Test_JsonTypedAst_qualified__3312900097 gopurs_runtime.Value
var once_Test_JsonTypedAst_qualified__3312900097 sync.Once
func Get_Test_JsonTypedAst_qualified__3312900097() gopurs_runtime.Value {
	once_Test_JsonTypedAst_qualified__3312900097.Do(func() {
		cache_Test_JsonTypedAst_qualified__3312900097 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_qualified__3312900097(encode_unused_0_box, Rebox_Test_JsonTypedAst_1566812721_4010071022(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[gopurs_runtime.Value]](v_1_box)))
})
	})
	return cache_Test_JsonTypedAst_qualified__3312900097
}

var cache_Test_JsonTypedAst_int gopurs_runtime.Value
var once_Test_JsonTypedAst_int sync.Once
func Get_Test_JsonTypedAst_int() gopurs_runtime.Value {
	once_Test_JsonTypedAst_int.Do(func() {
		cache_Test_JsonTypedAst_int = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromNumber(), Get_Data_Int_toNumber())
	})
	return cache_Test_JsonTypedAst_int
}

var cache_Test_JsonTypedAst_constructorType gopurs_runtime.Value
var once_Test_JsonTypedAst_constructorType sync.Once
func Get_Test_JsonTypedAst_constructorType() gopurs_runtime.Value {
	once_Test_JsonTypedAst_constructorType.Do(func() {
		cache_Test_JsonTypedAst_constructorType = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_constructorType(uint32(v_0_box.IntVal))
})
	})
	return cache_Test_JsonTypedAst_constructorType
}

var cache_Test_JsonTypedAst_map__1001816370 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__1001816370 sync.Once
func Get_Test_JsonTypedAst_map__1001816370() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__1001816370.Do(func() {
		cache_Test_JsonTypedAst_map__1001816370 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__1001816370(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__1001816370
}

var cache_Test_JsonTypedAst_compose__458495496 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__458495496 sync.Once
func Get_Test_JsonTypedAst_compose__458495496() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__458495496.Do(func() {
		cache_Test_JsonTypedAst_compose__458495496 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__458495496(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, gopurs_runtime.UnboxStringArray(__eta_norm_0_2_box))
})
	})
	return cache_Test_JsonTypedAst_compose__458495496
}

var cache_Test_JsonTypedAst_array__1501264486 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__1501264486 sync.Once
func Get_Test_JsonTypedAst_array__1501264486() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__1501264486.Do(func() {
		cache_Test_JsonTypedAst_array__1501264486 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__1501264486(encode_unused_0_box, gopurs_runtime.UnboxStringArray(__eta_norm_0_1_box))
})
	})
	return cache_Test_JsonTypedAst_array__1501264486
}

var cache_Test_JsonTypedAst_meta gopurs_runtime.Value
var once_Test_JsonTypedAst_meta sync.Once
func Get_Test_JsonTypedAst_meta() gopurs_runtime.Value {
	once_Test_JsonTypedAst_meta.Do(func() {
		cache_Test_JsonTypedAst_meta = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_meta(v_0_box)
})
	})
	return cache_Test_JsonTypedAst_meta
}

var cache_Test_JsonTypedAst_optional__2537329326 gopurs_runtime.Value
var once_Test_JsonTypedAst_optional__2537329326 sync.Once
func Get_Test_JsonTypedAst_optional__2537329326() gopurs_runtime.Value {
	once_Test_JsonTypedAst_optional__2537329326.Do(func() {
		cache_Test_JsonTypedAst_optional__2537329326 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_optional__2537329326(encode_unused_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_1_box))
})
	})
	return cache_Test_JsonTypedAst_optional__2537329326
}

var cache_Test_JsonTypedAst_optional__4248722341 gopurs_runtime.Value
var once_Test_JsonTypedAst_optional__4248722341 sync.Once
func Get_Test_JsonTypedAst_optional__4248722341() gopurs_runtime.Value {
	once_Test_JsonTypedAst_optional__4248722341.Do(func() {
		cache_Test_JsonTypedAst_optional__4248722341 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_optional__4248722341(encode_unused_0_box, Rebox_Test_JsonTypedAst_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_1_box)))
})
	})
	return cache_Test_JsonTypedAst_optional__4248722341
}

var cache_Test_JsonTypedAst_sourceBindingId gopurs_runtime.Value
var once_Test_JsonTypedAst_sourceBindingId sync.Once
func Get_Test_JsonTypedAst_sourceBindingId() gopurs_runtime.Value {
	once_Test_JsonTypedAst_sourceBindingId.Do(func() {
		cache_Test_JsonTypedAst_sourceBindingId = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_sourceBindingId(func() struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
} {
					orig := v_0_box
					_ = orig
					clone := struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}{}
					clone.bindingId = gopurs_runtime.RecordGet(orig, "bindingId").IntVal
					clone.moduleName = gopurs_runtime.RecordGet(orig, "moduleName").StrVal()
					return clone
				}())
})
	})
	return cache_Test_JsonTypedAst_sourceBindingId
}

var cache_Test_JsonTypedAst_variableUse gopurs_runtime.Value
var once_Test_JsonTypedAst_variableUse sync.Once
func Get_Test_JsonTypedAst_variableUse() gopurs_runtime.Value {
	once_Test_JsonTypedAst_variableUse.Do(func() {
		cache_Test_JsonTypedAst_variableUse = gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_variableUse(func() struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
} {
					orig := value_0_box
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
					clone.lastLocalUse = Rebox_Test_JsonTypedAst_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "lastLocalUse")))
					return clone
				}())
})
	})
	return cache_Test_JsonTypedAst_variableUse
}

var cache_Test_JsonTypedAst_optional__1608832726 gopurs_runtime.Value
var once_Test_JsonTypedAst_optional__1608832726 sync.Once
func Get_Test_JsonTypedAst_optional__1608832726() gopurs_runtime.Value {
	once_Test_JsonTypedAst_optional__1608832726.Do(func() {
		cache_Test_JsonTypedAst_optional__1608832726 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_optional__1608832726(encode_unused_0_box, Rebox_Test_JsonTypedAst_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_1_box)))
})
	})
	return cache_Test_JsonTypedAst_optional__1608832726
}

var cache_Test_JsonTypedAst_optional__107157024 gopurs_runtime.Value
var once_Test_JsonTypedAst_optional__107157024 sync.Once
func Get_Test_JsonTypedAst_optional__107157024() gopurs_runtime.Value {
	once_Test_JsonTypedAst_optional__107157024.Do(func() {
		cache_Test_JsonTypedAst_optional__107157024 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_optional__107157024(encode_unused_0_box, Rebox_Test_JsonTypedAst_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_1_box)))
})
	})
	return cache_Test_JsonTypedAst_optional__107157024
}

var cache_Test_JsonTypedAst_bindingUsage gopurs_runtime.Value
var once_Test_JsonTypedAst_bindingUsage sync.Once
func Get_Test_JsonTypedAst_bindingUsage() gopurs_runtime.Value {
	once_Test_JsonTypedAst_bindingUsage.Do(func() {
		cache_Test_JsonTypedAst_bindingUsage = gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_bindingUsage(func() struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
} {
					orig := value_0_box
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
					clone.hasEscapingUseContext = Rebox_Test_JsonTypedAst_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "hasEscapingUseContext")))
					clone.maxUses = Rebox_Test_JsonTypedAst_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "maxUses")))
					return clone
				}())
})
	})
	return cache_Test_JsonTypedAst_bindingUsage
}

var cache_Test_JsonTypedAst_optional__1049273335 gopurs_runtime.Value
var once_Test_JsonTypedAst_optional__1049273335 sync.Once
func Get_Test_JsonTypedAst_optional__1049273335() gopurs_runtime.Value {
	once_Test_JsonTypedAst_optional__1049273335.Do(func() {
		cache_Test_JsonTypedAst_optional__1049273335 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_optional__1049273335(encode_unused_0_box, Rebox_Test_JsonTypedAst_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_1_box)))
})
	})
	return cache_Test_JsonTypedAst_optional__1049273335
}

var cache_Test_JsonTypedAst_sourceUsage gopurs_runtime.Value
var once_Test_JsonTypedAst_sourceUsage sync.Once
func Get_Test_JsonTypedAst_sourceUsage() gopurs_runtime.Value {
	once_Test_JsonTypedAst_sourceUsage.Do(func() {
		cache_Test_JsonTypedAst_sourceUsage = gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_sourceUsage(func() struct{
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
					orig := value_0_box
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
					clone.bindingUsage = Rebox_Test_JsonTypedAst_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "bindingUsage")))
					clone.variableUse = Rebox_Test_JsonTypedAst_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "variableUse")))
					return clone
				}())
})
	})
	return cache_Test_JsonTypedAst_sourceUsage
}

var cache_Test_JsonTypedAst_optional__275679947 gopurs_runtime.Value
var once_Test_JsonTypedAst_optional__275679947 sync.Once
func Get_Test_JsonTypedAst_optional__275679947() gopurs_runtime.Value {
	once_Test_JsonTypedAst_optional__275679947.Do(func() {
		cache_Test_JsonTypedAst_optional__275679947 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_optional__275679947(encode_unused_0_box, Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_1_box)))
})
	})
	return cache_Test_JsonTypedAst_optional__275679947
}

var cache_Test_JsonTypedAst_sourcePos gopurs_runtime.Value
var once_Test_JsonTypedAst_sourcePos sync.Once
func Get_Test_JsonTypedAst_sourcePos() gopurs_runtime.Value {
	once_Test_JsonTypedAst_sourcePos.Do(func() {
		cache_Test_JsonTypedAst_sourcePos = gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_sourcePos(func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := value_0_box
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
	return cache_Test_JsonTypedAst_sourcePos
}

var cache_Test_JsonTypedAst_sourceSpan gopurs_runtime.Value
var once_Test_JsonTypedAst_sourceSpan sync.Once
func Get_Test_JsonTypedAst_sourceSpan() gopurs_runtime.Value {
	once_Test_JsonTypedAst_sourceSpan.Do(func() {
		cache_Test_JsonTypedAst_sourceSpan = gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_sourceSpan(func() struct{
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
					orig := value_0_box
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
})
	})
	return cache_Test_JsonTypedAst_sourceSpan
}

var cache_Test_JsonTypedAst_annotation gopurs_runtime.Value
var once_Test_JsonTypedAst_annotation sync.Once
func Get_Test_JsonTypedAst_annotation() gopurs_runtime.Value {
	once_Test_JsonTypedAst_annotation.Do(func() {
		cache_Test_JsonTypedAst_annotation = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := v_0_box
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}())
})
	})
	return cache_Test_JsonTypedAst_annotation
}

var cache_Test_JsonTypedAst_compose__789871576 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__789871576 sync.Once
func Get_Test_JsonTypedAst_compose__789871576() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__789871576.Do(func() {
		cache_Test_JsonTypedAst_compose__789871576 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__789871576(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, gopurs_runtime.ArrayValues(__eta_norm_0_2_box))
})
	})
	return cache_Test_JsonTypedAst_compose__789871576
}

var cache_Test_JsonTypedAst_compose__2074398257 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__2074398257 sync.Once
func Get_Test_JsonTypedAst_compose__2074398257() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__2074398257.Do(func() {
		cache_Test_JsonTypedAst_compose__2074398257 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__2074398257(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__2074398257
}

var cache_Test_JsonTypedAst_map__898808886 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__898808886 sync.Once
func Get_Test_JsonTypedAst_map__898808886() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__898808886.Do(func() {
		cache_Test_JsonTypedAst_map__898808886 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__898808886(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__898808886
}

var cache_Test_JsonTypedAst_map__2661427335 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__2661427335 sync.Once
func Get_Test_JsonTypedAst_map__2661427335() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__2661427335.Do(func() {
		cache_Test_JsonTypedAst_map__2661427335 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__2661427335(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__2661427335
}

var cache_Test_JsonTypedAst_prop__252955259 gopurs_runtime.Value
var once_Test_JsonTypedAst_prop__252955259 sync.Once
func Get_Test_JsonTypedAst_prop__252955259() gopurs_runtime.Value {
	once_Test_JsonTypedAst_prop__252955259.Do(func() {
		cache_Test_JsonTypedAst_prop__252955259 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_prop__252955259(encode_unused_0_box, gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v_1_box))
})
	})
	return cache_Test_JsonTypedAst_prop__252955259
}

var cache_Test_JsonTypedAst_array__931402498 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__931402498 sync.Once
func Get_Test_JsonTypedAst_array__931402498() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__931402498.Do(func() {
		cache_Test_JsonTypedAst_array__931402498 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__931402498(encode_unused_0_box, gopurs_runtime.ArrayValues(__eta_norm_0_1_box))
})
	})
	return cache_Test_JsonTypedAst_array__931402498
}

var cache_Test_JsonTypedAst_array__1643643443 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__1643643443 sync.Once
func Get_Test_JsonTypedAst_array__1643643443() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__1643643443.Do(func() {
		cache_Test_JsonTypedAst_array__1643643443 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__1643643443(encode_unused_0_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__1643643443
}

var cache_Test_JsonTypedAst_literal__2427265311 gopurs_runtime.Value
var once_Test_JsonTypedAst_literal__2427265311 sync.Once
func Get_Test_JsonTypedAst_literal__2427265311() gopurs_runtime.Value {
	once_Test_JsonTypedAst_literal__2427265311.Do(func() {
		cache_Test_JsonTypedAst_literal__2427265311 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_literal__2427265311(encode_unused_0_box, v_1_box)
})
	})
	return cache_Test_JsonTypedAst_literal__2427265311
}

var cache_Test_JsonTypedAst_binder gopurs_runtime.Value
var once_Test_JsonTypedAst_binder sync.Once
func Get_Test_JsonTypedAst_binder() gopurs_runtime.Value {
	once_Test_JsonTypedAst_binder.Do(func() {
		cache_Test_JsonTypedAst_binder = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_binder(v_0_box)
})
	})
	return cache_Test_JsonTypedAst_binder
}

var cache_Test_JsonTypedAst_compose__1138672149 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1138672149 sync.Once
func Get_Test_JsonTypedAst_compose__1138672149() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1138672149.Do(func() {
		cache_Test_JsonTypedAst_compose__1138672149 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1138672149(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, gopurs_runtime.ArrayValues(__eta_norm_0_2_box))
})
	})
	return cache_Test_JsonTypedAst_compose__1138672149
}

var cache_Test_JsonTypedAst_compose__1540689687 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1540689687 sync.Once
func Get_Test_JsonTypedAst_compose__1540689687() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1540689687.Do(func() {
		cache_Test_JsonTypedAst_compose__1540689687 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1540689687(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__1540689687
}

var cache_Test_JsonTypedAst_compose__3491543144 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__3491543144 sync.Once
func Get_Test_JsonTypedAst_compose__3491543144() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__3491543144.Do(func() {
		cache_Test_JsonTypedAst_compose__3491543144 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__3491543144(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_1854430756_3448941449(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__3491543144
}

var cache_Test_JsonTypedAst_compose__54030498 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__54030498 sync.Once
func Get_Test_JsonTypedAst_compose__54030498() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__54030498.Do(func() {
		cache_Test_JsonTypedAst_compose__54030498 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__54030498(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, gopurs_runtime.ArrayValues(__eta_norm_0_2_box))
})
	})
	return cache_Test_JsonTypedAst_compose__54030498
}

var cache_Test_JsonTypedAst_compose__1723454659 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1723454659 sync.Once
func Get_Test_JsonTypedAst_compose__1723454659() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1723454659.Do(func() {
		cache_Test_JsonTypedAst_compose__1723454659 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1723454659(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_2982481242_1698406903(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__1723454659
}

var cache_Test_JsonTypedAst_compose__3914204267 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__3914204267 sync.Once
func Get_Test_JsonTypedAst_compose__3914204267() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__3914204267.Do(func() {
		cache_Test_JsonTypedAst_compose__3914204267 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__3914204267(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__3914204267
}

var cache_Test_JsonTypedAst_map__3676555361 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__3676555361 sync.Once
func Get_Test_JsonTypedAst_map__3676555361() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__3676555361.Do(func() {
		cache_Test_JsonTypedAst_map__3676555361 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__3676555361(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__3676555361
}

var cache_Test_JsonTypedAst_map__1875816737 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__1875816737 sync.Once
func Get_Test_JsonTypedAst_map__1875816737() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__1875816737.Do(func() {
		cache_Test_JsonTypedAst_map__1875816737 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__1875816737(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__1875816737
}

var cache_Test_JsonTypedAst_map__3204437531 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__3204437531 sync.Once
func Get_Test_JsonTypedAst_map__3204437531() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__3204437531.Do(func() {
		cache_Test_JsonTypedAst_map__3204437531 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__3204437531(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__3204437531
}

var cache_Test_JsonTypedAst_map__1424494431 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__1424494431 sync.Once
func Get_Test_JsonTypedAst_map__1424494431() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__1424494431.Do(func() {
		cache_Test_JsonTypedAst_map__1424494431 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__1424494431(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__1424494431
}

var cache_Test_JsonTypedAst_map__753061221 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__753061221 sync.Once
func Get_Test_JsonTypedAst_map__753061221() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__753061221.Do(func() {
		cache_Test_JsonTypedAst_map__753061221 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__753061221(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__753061221
}

var cache_Test_JsonTypedAst_map__2280909335 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__2280909335 sync.Once
func Get_Test_JsonTypedAst_map__2280909335() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__2280909335.Do(func() {
		cache_Test_JsonTypedAst_map__2280909335 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__2280909335(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__2280909335
}

var cache_Test_JsonTypedAst_prop__2226822034 gopurs_runtime.Value
var once_Test_JsonTypedAst_prop__2226822034 sync.Once
func Get_Test_JsonTypedAst_prop__2226822034() gopurs_runtime.Value {
	once_Test_JsonTypedAst_prop__2226822034.Do(func() {
		cache_Test_JsonTypedAst_prop__2226822034 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_prop__2226822034(encode_unused_0_box, gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v_1_box))
})
	})
	return cache_Test_JsonTypedAst_prop__2226822034
}

var cache_Test_JsonTypedAst_array__3226626453 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__3226626453 sync.Once
func Get_Test_JsonTypedAst_array__3226626453() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__3226626453.Do(func() {
		cache_Test_JsonTypedAst_array__3226626453 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__3226626453(encode_unused_0_box, gopurs_runtime.ArrayValues(__eta_norm_0_1_box))
})
	})
	return cache_Test_JsonTypedAst_array__3226626453
}

var cache_Test_JsonTypedAst_array__3684217717 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__3684217717 sync.Once
func Get_Test_JsonTypedAst_array__3684217717() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__3684217717.Do(func() {
		cache_Test_JsonTypedAst_array__3684217717 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__3684217717(encode_unused_0_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__3684217717
}

var cache_Test_JsonTypedAst_array__2004103119 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__2004103119 sync.Once
func Get_Test_JsonTypedAst_array__2004103119() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__2004103119.Do(func() {
		cache_Test_JsonTypedAst_array__2004103119 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__2004103119(encode_unused_0_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_1854430756_3448941449(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__2004103119
}

var cache_Test_JsonTypedAst_array__2745312939 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__2745312939 sync.Once
func Get_Test_JsonTypedAst_array__2745312939() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__2745312939.Do(func() {
		cache_Test_JsonTypedAst_array__2745312939 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__2745312939(encode_unused_0_box, gopurs_runtime.ArrayValues(__eta_norm_0_1_box))
})
	})
	return cache_Test_JsonTypedAst_array__2745312939
}

var cache_Test_JsonTypedAst_array__2648804401 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__2648804401 sync.Once
func Get_Test_JsonTypedAst_array__2648804401() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__2648804401.Do(func() {
		cache_Test_JsonTypedAst_array__2648804401 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__2648804401(encode_unused_0_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_2982481242_1698406903(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__2648804401
}

var cache_Test_JsonTypedAst_array__624654531 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__624654531 sync.Once
func Get_Test_JsonTypedAst_array__624654531() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__624654531.Do(func() {
		cache_Test_JsonTypedAst_array__624654531 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__624654531(encode_unused_0_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__624654531
}

var cache_Test_JsonTypedAst_literal__3722844022 gopurs_runtime.Value
var once_Test_JsonTypedAst_literal__3722844022 sync.Once
func Get_Test_JsonTypedAst_literal__3722844022() gopurs_runtime.Value {
	once_Test_JsonTypedAst_literal__3722844022.Do(func() {
		cache_Test_JsonTypedAst_literal__3722844022 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_literal__3722844022(encode_unused_0_box, v_1_box)
})
	})
	return cache_Test_JsonTypedAst_literal__3722844022
}

var cache_Test_JsonTypedAst_guard gopurs_runtime.Value
var once_Test_JsonTypedAst_guard sync.Once
func Get_Test_JsonTypedAst_guard() gopurs_runtime.Value {
	once_Test_JsonTypedAst_guard.Do(func() {
		cache_Test_JsonTypedAst_guard = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_guard(Rebox_Test_JsonTypedAst_2982481242_1698406903(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value]](v_0_box)))
})
	})
	return cache_Test_JsonTypedAst_guard
}

var cache_Test_JsonTypedAst_expr gopurs_runtime.Value
var once_Test_JsonTypedAst_expr sync.Once
func Get_Test_JsonTypedAst_expr() gopurs_runtime.Value {
	once_Test_JsonTypedAst_expr.Do(func() {
		cache_Test_JsonTypedAst_expr = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_expr(v_0_box)
})
	})
	return cache_Test_JsonTypedAst_expr
}

var cache_Test_JsonTypedAst_caseGuard gopurs_runtime.Value
var once_Test_JsonTypedAst_caseGuard sync.Once
func Get_Test_JsonTypedAst_caseGuard() gopurs_runtime.Value {
	once_Test_JsonTypedAst_caseGuard.Do(func() {
		cache_Test_JsonTypedAst_caseGuard = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_caseGuard(v_0_box)
})
	})
	return cache_Test_JsonTypedAst_caseGuard
}

var cache_Test_JsonTypedAst_caseAlternative gopurs_runtime.Value
var once_Test_JsonTypedAst_caseAlternative sync.Once
func Get_Test_JsonTypedAst_caseAlternative() gopurs_runtime.Value {
	once_Test_JsonTypedAst_caseAlternative.Do(func() {
		cache_Test_JsonTypedAst_caseAlternative = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_caseAlternative(Rebox_Test_JsonTypedAst_1854430756_3448941449(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]](v_0_box)))
})
	})
	return cache_Test_JsonTypedAst_caseAlternative
}

var cache_Test_JsonTypedAst_binding gopurs_runtime.Value
var once_Test_JsonTypedAst_binding sync.Once
func Get_Test_JsonTypedAst_binding() gopurs_runtime.Value {
	once_Test_JsonTypedAst_binding.Do(func() {
		cache_Test_JsonTypedAst_binding = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_binding(Rebox_Test_JsonTypedAst_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](v_0_box)))
})
	})
	return cache_Test_JsonTypedAst_binding
}

var cache_Test_JsonTypedAst_bind gopurs_runtime.Value
var once_Test_JsonTypedAst_bind sync.Once
func Get_Test_JsonTypedAst_bind() gopurs_runtime.Value {
	once_Test_JsonTypedAst_bind.Do(func() {
		cache_Test_JsonTypedAst_bind = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_bind(v_0_box)
})
	})
	return cache_Test_JsonTypedAst_bind
}

var cache_Test_JsonTypedAst_compose__1986332976 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1986332976 sync.Once
func Get_Test_JsonTypedAst_compose__1986332976() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1986332976.Do(func() {
		cache_Test_JsonTypedAst_compose__1986332976 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1986332976(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, gopurs_runtime.ArrayValues(__eta_norm_0_2_box))
})
	})
	return cache_Test_JsonTypedAst_compose__1986332976
}

var cache_Test_JsonTypedAst_compose__1739428743 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1739428743 sync.Once
func Get_Test_JsonTypedAst_compose__1739428743() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1739428743.Do(func() {
		cache_Test_JsonTypedAst_compose__1739428743 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1739428743(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, gopurs_runtime.ArrayValues(__eta_norm_0_2_box))
})
	})
	return cache_Test_JsonTypedAst_compose__1739428743
}

var cache_Test_JsonTypedAst_compose__1389882768 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1389882768 sync.Once
func Get_Test_JsonTypedAst_compose__1389882768() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1389882768.Do(func() {
		cache_Test_JsonTypedAst_compose__1389882768 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1389882768(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__1389882768
}

var cache_Test_JsonTypedAst_compose__2774333034 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__2774333034 sync.Once
func Get_Test_JsonTypedAst_compose__2774333034() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__2774333034.Do(func() {
		cache_Test_JsonTypedAst_compose__2774333034 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__2774333034(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_1854430756_3448941449(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__2774333034
}

var cache_Test_JsonTypedAst_comment gopurs_runtime.Value
var once_Test_JsonTypedAst_comment sync.Once
func Get_Test_JsonTypedAst_comment() gopurs_runtime.Value {
	once_Test_JsonTypedAst_comment.Do(func() {
		cache_Test_JsonTypedAst_comment = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_comment(v_0_box)
})
	})
	return cache_Test_JsonTypedAst_comment
}

var cache_Test_JsonTypedAst_map__2972639763 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__2972639763 sync.Once
func Get_Test_JsonTypedAst_map__2972639763() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__2972639763.Do(func() {
		cache_Test_JsonTypedAst_map__2972639763 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__2972639763(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__2972639763
}

var cache_Test_JsonTypedAst_compose__3301443298 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__3301443298 sync.Once
func Get_Test_JsonTypedAst_compose__3301443298() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__3301443298.Do(func() {
		cache_Test_JsonTypedAst_compose__3301443298 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__3301443298(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, gopurs_runtime.ArrayValues(__eta_norm_0_2_box))
})
	})
	return cache_Test_JsonTypedAst_compose__3301443298
}

var cache_Test_JsonTypedAst_compose__2494505282 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__2494505282 sync.Once
func Get_Test_JsonTypedAst_compose__2494505282() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__2494505282.Do(func() {
		cache_Test_JsonTypedAst_compose__2494505282 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__2494505282(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, gopurs_runtime.ArrayValues(__eta_norm_0_2_box))
})
	})
	return cache_Test_JsonTypedAst_compose__2494505282
}

var cache_Test_JsonTypedAst_compose__1904867110 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1904867110 sync.Once
func Get_Test_JsonTypedAst_compose__1904867110() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1904867110.Do(func() {
		cache_Test_JsonTypedAst_compose__1904867110 = gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1904867110(__eta_norm_1_unused_0_box, __eta_norm_0_unused_1_box)
})
	})
	return cache_Test_JsonTypedAst_compose__1904867110
}

var cache_Test_JsonTypedAst_compose__165819350 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__165819350 sync.Once
func Get_Test_JsonTypedAst_compose__165819350() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__165819350.Do(func() {
		cache_Test_JsonTypedAst_compose__165819350 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__165819350(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, gopurs_runtime.ArrayValues(__eta_norm_0_2_box))
})
	})
	return cache_Test_JsonTypedAst_compose__165819350
}

var cache_Test_JsonTypedAst_compose__4190435022 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__4190435022 sync.Once
func Get_Test_JsonTypedAst_compose__4190435022() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__4190435022.Do(func() {
		cache_Test_JsonTypedAst_compose__4190435022 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__4190435022(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, gopurs_runtime.ArrayValues(__eta_norm_0_2_box))
})
	})
	return cache_Test_JsonTypedAst_compose__4190435022
}

var cache_Test_JsonTypedAst_compose__2212747220 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__2212747220 sync.Once
func Get_Test_JsonTypedAst_compose__2212747220() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__2212747220.Do(func() {
		cache_Test_JsonTypedAst_compose__2212747220 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__2212747220(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_2982481242_1698406903(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__2212747220
}

var cache_Test_JsonTypedAst_importJson gopurs_runtime.Value
var once_Test_JsonTypedAst_importJson sync.Once
func Get_Test_JsonTypedAst_importJson() gopurs_runtime.Value {
	once_Test_JsonTypedAst_importJson.Do(func() {
		cache_Test_JsonTypedAst_importJson = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_importJson(Rebox_Test_JsonTypedAst_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v_0_box)))
})
	})
	return cache_Test_JsonTypedAst_importJson
}

var cache_Test_JsonTypedAst_map__1455385349 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__1455385349 sync.Once
func Get_Test_JsonTypedAst_map__1455385349() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__1455385349.Do(func() {
		cache_Test_JsonTypedAst_map__1455385349 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__1455385349(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__1455385349
}

var cache_Test_JsonTypedAst_compose__4130008276 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__4130008276 sync.Once
func Get_Test_JsonTypedAst_compose__4130008276() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__4130008276.Do(func() {
		cache_Test_JsonTypedAst_compose__4130008276 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__4130008276(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__4130008276
}

var cache_Test_JsonTypedAst_compose__717292913 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__717292913 sync.Once
func Get_Test_JsonTypedAst_compose__717292913() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__717292913.Do(func() {
		cache_Test_JsonTypedAst_compose__717292913 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__717292913(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__717292913
}

var cache_Test_JsonTypedAst_compose__1298630038 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1298630038 sync.Once
func Get_Test_JsonTypedAst_compose__1298630038() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1298630038.Do(func() {
		cache_Test_JsonTypedAst_compose__1298630038 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1298630038(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__1298630038
}

var cache_Test_JsonTypedAst_compose__1639576264 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1639576264 sync.Once
func Get_Test_JsonTypedAst_compose__1639576264() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1639576264.Do(func() {
		cache_Test_JsonTypedAst_compose__1639576264 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1639576264(__eta_norm_2_unused_0_box, __eta_norm_1_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__1639576264
}

var cache_Test_JsonTypedAst_compose__263365030 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__263365030 sync.Once
func Get_Test_JsonTypedAst_compose__263365030() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__263365030.Do(func() {
		cache_Test_JsonTypedAst_compose__263365030 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__263365030(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__263365030
}

var cache_Test_JsonTypedAst_compose__1254819656 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1254819656 sync.Once
func Get_Test_JsonTypedAst_compose__1254819656() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1254819656.Do(func() {
		cache_Test_JsonTypedAst_compose__1254819656 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1254819656(__eta_norm_2_unused_0_box, __eta_norm_1_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__1254819656
}

var cache_Test_JsonTypedAst_reExport gopurs_runtime.Value
var once_Test_JsonTypedAst_reExport sync.Once
func Get_Test_JsonTypedAst_reExport() gopurs_runtime.Value {
	once_Test_JsonTypedAst_reExport.Do(func() {
		cache_Test_JsonTypedAst_reExport = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_reExport(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport](v_0_box))
})
	})
	return cache_Test_JsonTypedAst_reExport
}

var cache_Test_JsonTypedAst_map__1747607763 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__1747607763 sync.Once
func Get_Test_JsonTypedAst_map__1747607763() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__1747607763.Do(func() {
		cache_Test_JsonTypedAst_map__1747607763 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__1747607763(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__1747607763
}

var cache_Test_JsonTypedAst_compose__1890148418 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1890148418 sync.Once
func Get_Test_JsonTypedAst_compose__1890148418() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1890148418.Do(func() {
		cache_Test_JsonTypedAst_compose__1890148418 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1890148418(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport, len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__1890148418
}

var cache_Test_JsonTypedAst_compose__3304459044 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__3304459044 sync.Once
func Get_Test_JsonTypedAst_compose__3304459044() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__3304459044.Do(func() {
		cache_Test_JsonTypedAst_compose__3304459044 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__3304459044(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport, len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__3304459044
}

var cache_Test_JsonTypedAst_dataConstructor gopurs_runtime.Value
var once_Test_JsonTypedAst_dataConstructor sync.Once
func Get_Test_JsonTypedAst_dataConstructor() gopurs_runtime.Value {
	once_Test_JsonTypedAst_dataConstructor.Do(func() {
		cache_Test_JsonTypedAst_dataConstructor = gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_dataConstructor(func() struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					orig := value_0_box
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
})
	})
	return cache_Test_JsonTypedAst_dataConstructor
}

var cache_Test_JsonTypedAst_map__729106520 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__729106520 sync.Once
func Get_Test_JsonTypedAst_map__729106520() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__729106520.Do(func() {
		cache_Test_JsonTypedAst_map__729106520 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__729106520(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__729106520
}

var cache_Test_JsonTypedAst_compose__3896745865 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__3896745865 sync.Once
func Get_Test_JsonTypedAst_compose__3896745865() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__3896745865.Do(func() {
		cache_Test_JsonTypedAst_compose__3896745865 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__3896745865(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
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
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__3896745865
}

var cache_Test_JsonTypedAst_compose__3705457589 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__3705457589 sync.Once
func Get_Test_JsonTypedAst_compose__3705457589() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__3705457589.Do(func() {
		cache_Test_JsonTypedAst_compose__3705457589 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__3705457589(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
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
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__3705457589
}

var cache_Test_JsonTypedAst_array__2989753740 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__2989753740 sync.Once
func Get_Test_JsonTypedAst_array__2989753740() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__2989753740.Do(func() {
		cache_Test_JsonTypedAst_array__2989753740 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__2989753740(encode_unused_0_box, func() []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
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
				}())
})
	})
	return cache_Test_JsonTypedAst_array__2989753740
}

var cache_Test_JsonTypedAst_dataDecl gopurs_runtime.Value
var once_Test_JsonTypedAst_dataDecl sync.Once
func Get_Test_JsonTypedAst_dataDecl() gopurs_runtime.Value {
	once_Test_JsonTypedAst_dataDecl.Do(func() {
		cache_Test_JsonTypedAst_dataDecl = gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_dataDecl(func() struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					orig := value_0_box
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
})
	})
	return cache_Test_JsonTypedAst_dataDecl
}

var cache_Test_JsonTypedAst_map__2542709758 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__2542709758 sync.Once
func Get_Test_JsonTypedAst_map__2542709758() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__2542709758.Do(func() {
		cache_Test_JsonTypedAst_map__2542709758 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__2542709758(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__2542709758
}

var cache_Test_JsonTypedAst_compose__3600780111 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__3600780111 sync.Once
func Get_Test_JsonTypedAst_compose__3600780111() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__3600780111.Do(func() {
		cache_Test_JsonTypedAst_compose__3600780111 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__3600780111(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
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
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__3600780111
}

var cache_Test_JsonTypedAst_compose__1726703754 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__1726703754 sync.Once
func Get_Test_JsonTypedAst_compose__1726703754() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__1726703754.Do(func() {
		cache_Test_JsonTypedAst_compose__1726703754 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1726703754(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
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
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__1726703754
}

var cache_Test_JsonTypedAst_classDecl gopurs_runtime.Value
var once_Test_JsonTypedAst_classDecl sync.Once
func Get_Test_JsonTypedAst_classDecl() gopurs_runtime.Value {
	once_Test_JsonTypedAst_classDecl.Do(func() {
		cache_Test_JsonTypedAst_classDecl = gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_classDecl(func() struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					orig := value_0_box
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}())
})
	})
	return cache_Test_JsonTypedAst_classDecl
}

var cache_Test_JsonTypedAst_map__3559859200 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__3559859200 sync.Once
func Get_Test_JsonTypedAst_map__3559859200() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__3559859200.Do(func() {
		cache_Test_JsonTypedAst_map__3559859200 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__3559859200(__eta_norm_0_unused_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__3559859200
}

var cache_Test_JsonTypedAst_compose__2530641297 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__2530641297 sync.Once
func Get_Test_JsonTypedAst_compose__2530641297() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__2530641297.Do(func() {
		cache_Test_JsonTypedAst_compose__2530641297 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__2530641297(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__2530641297
}

var cache_Test_JsonTypedAst_compose__3335346205 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__3335346205 sync.Once
func Get_Test_JsonTypedAst_compose__3335346205() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__3335346205.Do(func() {
		cache_Test_JsonTypedAst_compose__3335346205 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__3335346205(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, func() []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_2_box)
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_compose__3335346205
}

var cache_Test_JsonTypedAst_compose__726400966 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__726400966 sync.Once
func Get_Test_JsonTypedAst_compose__726400966() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__726400966.Do(func() {
		cache_Test_JsonTypedAst_compose__726400966 = gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__726400966(__eta_norm_1_unused_0_box, __eta_norm_0_unused_1_box)
})
	})
	return cache_Test_JsonTypedAst_compose__726400966
}

var cache_Test_JsonTypedAst_compose__2867053923 gopurs_runtime.Value
var once_Test_JsonTypedAst_compose__2867053923 sync.Once
func Get_Test_JsonTypedAst_compose__2867053923() gopurs_runtime.Value {
	once_Test_JsonTypedAst_compose__2867053923.Do(func() {
		cache_Test_JsonTypedAst_compose__2867053923 = gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__2867053923(__eta_norm_2_unused_0_box, __eta_norm_1_unused_1_box, gopurs_runtime.UnboxStringArray(__eta_norm_0_2_box))
})
	})
	return cache_Test_JsonTypedAst_compose__2867053923
}

var cache_Test_JsonTypedAst_go__map gopurs_runtime.Value
var once_Test_JsonTypedAst_go__map sync.Once
func Get_Test_JsonTypedAst_go__map() gopurs_runtime.Value {
	once_Test_JsonTypedAst_go__map.Do(func() {
		cache_Test_JsonTypedAst_go__map = Get_Data_Functor_arrayMap()
	})
	return cache_Test_JsonTypedAst_go__map
}

var cache_Test_JsonTypedAst_map__409894267 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__409894267 sync.Once
func Get_Test_JsonTypedAst_map__409894267() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__409894267.Do(func() {
		cache_Test_JsonTypedAst_map__409894267 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__409894267(__eta_norm_0_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__409894267
}

var cache_Test_JsonTypedAst_map__2658570939 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__2658570939 sync.Once
func Get_Test_JsonTypedAst_map__2658570939() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__2658570939.Do(func() {
		cache_Test_JsonTypedAst_map__2658570939 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__2658570939(__eta_norm_0_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__2658570939
}

var cache_Test_JsonTypedAst_map__3920560059 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__3920560059 sync.Once
func Get_Test_JsonTypedAst_map__3920560059() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__3920560059.Do(func() {
		cache_Test_JsonTypedAst_map__3920560059 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__3920560059(__eta_norm_0_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__3920560059
}

var cache_Test_JsonTypedAst_map__874894331 gopurs_runtime.Value
var once_Test_JsonTypedAst_map__874894331 sync.Once
func Get_Test_JsonTypedAst_map__874894331() gopurs_runtime.Value {
	once_Test_JsonTypedAst_map__874894331.Do(func() {
		cache_Test_JsonTypedAst_map__874894331 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_map__874894331(__eta_norm_0_0_box)
})
	})
	return cache_Test_JsonTypedAst_map__874894331
}

var cache_Test_JsonTypedAst_toUnfoldable gopurs_runtime.Value
var once_Test_JsonTypedAst_toUnfoldable sync.Once
func Get_Test_JsonTypedAst_toUnfoldable() gopurs_runtime.Value {
	once_Test_JsonTypedAst_toUnfoldable.Do(func() {
		cache_Test_JsonTypedAst_toUnfoldable = Get_Data_Map_Internal_toUnfoldable__3538667036()
	})
	return cache_Test_JsonTypedAst_toUnfoldable
}

var cache_Test_JsonTypedAst_prop gopurs_runtime.Value
var once_Test_JsonTypedAst_prop sync.Once
func Get_Test_JsonTypedAst_prop() gopurs_runtime.Value {
	once_Test_JsonTypedAst_prop.Do(func() {
		cache_Test_JsonTypedAst_prop = gopurs_runtime.Func2(func(encode_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_prop(encode_0_box, gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v_1_box))
})
	})
	return cache_Test_JsonTypedAst_prop
}

var cache_Test_JsonTypedAst_parse gopurs_runtime.Value
var once_Test_JsonTypedAst_parse sync.Once
func Get_Test_JsonTypedAst_parse() gopurs_runtime.Value {
	once_Test_JsonTypedAst_parse.Do(func() {
		cache_Test_JsonTypedAst_parse = gopurs_runtime.Func(func(input_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_parse(input_0_box.StrVal())
})
	})
	return cache_Test_JsonTypedAst_parse
}

var cache_Test_JsonTypedAst_pair gopurs_runtime.Value
var once_Test_JsonTypedAst_pair sync.Once
func Get_Test_JsonTypedAst_pair() gopurs_runtime.Value {
	once_Test_JsonTypedAst_pair.Do(func() {
		cache_Test_JsonTypedAst_pair = gopurs_runtime.Func3(func(encodeA_0_box gopurs_runtime.Value, encodeB_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_pair(encodeA_0_box, encodeB_1_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_2_box))
})
	})
	return cache_Test_JsonTypedAst_pair
}

var cache_Test_JsonTypedAst_pair__2680909452 gopurs_runtime.Value
var once_Test_JsonTypedAst_pair__2680909452 sync.Once
func Get_Test_JsonTypedAst_pair__2680909452() gopurs_runtime.Value {
	once_Test_JsonTypedAst_pair__2680909452.Do(func() {
		cache_Test_JsonTypedAst_pair__2680909452 = gopurs_runtime.Func3(func(encodeA_unused_0_box gopurs_runtime.Value, encodeB_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_pair__2680909452(encodeA_unused_0_box, encodeB_1_box, Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_2_box)))
})
	})
	return cache_Test_JsonTypedAst_pair__2680909452
}

var cache_Test_JsonTypedAst_pair__1275497352 gopurs_runtime.Value
var once_Test_JsonTypedAst_pair__1275497352 sync.Once
func Get_Test_JsonTypedAst_pair__1275497352() gopurs_runtime.Value {
	once_Test_JsonTypedAst_pair__1275497352.Do(func() {
		cache_Test_JsonTypedAst_pair__1275497352 = gopurs_runtime.Func3(func(encodeA_unused_0_box gopurs_runtime.Value, encodeB_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_pair__1275497352(encodeA_unused_0_box, encodeB_1_box, Rebox_Test_JsonTypedAst_138441832_1183442294(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_2_box)))
})
	})
	return cache_Test_JsonTypedAst_pair__1275497352
}

var cache_Test_JsonTypedAst_optional gopurs_runtime.Value
var once_Test_JsonTypedAst_optional sync.Once
func Get_Test_JsonTypedAst_optional() gopurs_runtime.Value {
	once_Test_JsonTypedAst_optional.Do(func() {
		cache_Test_JsonTypedAst_optional = gopurs_runtime.Func2(func(encode_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_optional(encode_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_1_box))
})
	})
	return cache_Test_JsonTypedAst_optional
}

var cache_Test_JsonTypedAst_qualified gopurs_runtime.Value
var once_Test_JsonTypedAst_qualified sync.Once
func Get_Test_JsonTypedAst_qualified() gopurs_runtime.Value {
	once_Test_JsonTypedAst_qualified.Do(func() {
		cache_Test_JsonTypedAst_qualified = gopurs_runtime.Func2(func(encode_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_qualified(encode_0_box, gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[gopurs_runtime.Value]](v_1_box))
})
	})
	return cache_Test_JsonTypedAst_qualified
}

var cache_Test_JsonTypedAst_decodeText gopurs_runtime.Value
var once_Test_JsonTypedAst_decodeText sync.Once
func Get_Test_JsonTypedAst_decodeText() gopurs_runtime.Value {
	once_Test_JsonTypedAst_decodeText.Do(func() {
		cache_Test_JsonTypedAst_decodeText = gopurs_runtime.Func(func(input_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_Test_JsonTypedAst_decodeText(input_0_box.StrVal())
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
					arr := orig.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_546573745f4a736f6e5479706564417374_0, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_797369175_138441832(v))} }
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
				return gopurs_runtime.RecordShape3(GopursRecordKeys_546573745f4a736f6e5479706564417374_1, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_2, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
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
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_546573745f4a736f6e5479706564417374_3, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}()
})
	})
	return cache_Test_JsonTypedAst_decodeText
}

var cache_Test_JsonTypedAst_decode gopurs_runtime.Value
var once_Test_JsonTypedAst_decode sync.Once
func Get_Test_JsonTypedAst_decode() gopurs_runtime.Value {
	once_Test_JsonTypedAst_decode.Do(func() {
		cache_Test_JsonTypedAst_decode = gopurs_runtime.Func(func(input_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_Test_JsonTypedAst_decode(input_0_box)
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
					arr := orig.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_546573745f4a736f6e5479706564417374_0, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_797369175_138441832(v))} }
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
				return gopurs_runtime.RecordShape3(GopursRecordKeys_546573745f4a736f6e5479706564417374_1, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_2, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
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
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_546573745f4a736f6e5479706564417374_3, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}()
})
	})
	return cache_Test_JsonTypedAst_decode
}

var cache_Test_JsonTypedAst_array gopurs_runtime.Value
var once_Test_JsonTypedAst_array sync.Once
func Get_Test_JsonTypedAst_array() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array.Do(func() {
		cache_Test_JsonTypedAst_array = gopurs_runtime.Func(func(encode_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array(encode_0_box)
})
	})
	return cache_Test_JsonTypedAst_array
}

var cache_Test_JsonTypedAst_array__4057803400 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__4057803400 sync.Once
func Get_Test_JsonTypedAst_array__4057803400() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__4057803400.Do(func() {
		cache_Test_JsonTypedAst_array__4057803400 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__4057803400(encode_unused_0_box, func() []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_1183442294(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__4057803400
}

var cache_Test_JsonTypedAst_array__1299028303 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__1299028303 sync.Once
func Get_Test_JsonTypedAst_array__1299028303() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__1299028303.Do(func() {
		cache_Test_JsonTypedAst_array__1299028303 = gopurs_runtime.Func2(func(encode_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__1299028303(encode_0_box, func() []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_1183442294(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__1299028303
}

var cache_Test_JsonTypedAst_array__471512463 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__471512463 sync.Once
func Get_Test_JsonTypedAst_array__471512463() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__471512463.Do(func() {
		cache_Test_JsonTypedAst_array__471512463 = gopurs_runtime.Func2(func(encode_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__471512463(encode_0_box, func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__471512463
}

var cache_Test_JsonTypedAst_array__1127561991 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__1127561991 sync.Once
func Get_Test_JsonTypedAst_array__1127561991() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__1127561991.Do(func() {
		cache_Test_JsonTypedAst_array__1127561991 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__1127561991(encode_unused_0_box, gopurs_runtime.ArrayValues(__eta_norm_0_1_box))
})
	})
	return cache_Test_JsonTypedAst_array__1127561991
}

var cache_Test_JsonTypedAst_array__3336909169 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__3336909169 sync.Once
func Get_Test_JsonTypedAst_array__3336909169() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__3336909169.Do(func() {
		cache_Test_JsonTypedAst_array__3336909169 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__3336909169(encode_unused_0_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__3336909169
}

var cache_Test_JsonTypedAst_array__375486351 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__375486351 sync.Once
func Get_Test_JsonTypedAst_array__375486351() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__375486351.Do(func() {
		cache_Test_JsonTypedAst_array__375486351 = gopurs_runtime.Func2(func(encode_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__375486351(encode_0_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__375486351
}

var cache_Test_JsonTypedAst_array__1537368015 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__1537368015 sync.Once
func Get_Test_JsonTypedAst_array__1537368015() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__1537368015.Do(func() {
		cache_Test_JsonTypedAst_array__1537368015 = gopurs_runtime.Func2(func(encode_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__1537368015(encode_0_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__1537368015
}

var cache_Test_JsonTypedAst_array__1822814055 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__1822814055 sync.Once
func Get_Test_JsonTypedAst_array__1822814055() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__1822814055.Do(func() {
		cache_Test_JsonTypedAst_array__1822814055 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__1822814055(encode_unused_0_box, func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport, len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport](v) }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__1822814055
}

var cache_Test_JsonTypedAst_array__2186087306 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__2186087306 sync.Once
func Get_Test_JsonTypedAst_array__2186087306() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__2186087306.Do(func() {
		cache_Test_JsonTypedAst_array__2186087306 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__2186087306(encode_unused_0_box, func() []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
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
				}())
})
	})
	return cache_Test_JsonTypedAst_array__2186087306
}

var cache_Test_JsonTypedAst_array__2877181588 gopurs_runtime.Value
var once_Test_JsonTypedAst_array__2877181588 sync.Once
func Get_Test_JsonTypedAst_array__2877181588() gopurs_runtime.Value {
	once_Test_JsonTypedAst_array__2877181588.Do(func() {
		cache_Test_JsonTypedAst_array__2877181588 = gopurs_runtime.Func2(func(encode_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_array__2877181588(encode_unused_0_box, func() []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_1_box)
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}())
})
	})
	return cache_Test_JsonTypedAst_array__2877181588
}

var cache_Test_JsonTypedAst_literal gopurs_runtime.Value
var once_Test_JsonTypedAst_literal sync.Once
func Get_Test_JsonTypedAst_literal() gopurs_runtime.Value {
	once_Test_JsonTypedAst_literal.Do(func() {
		cache_Test_JsonTypedAst_literal = gopurs_runtime.Func2(func(encode_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_literal(encode_0_box, v_1_box)
})
	})
	return cache_Test_JsonTypedAst_literal
}

var cache_Test_JsonTypedAst_moduleJson gopurs_runtime.Value
var once_Test_JsonTypedAst_moduleJson sync.Once
func Get_Test_JsonTypedAst_moduleJson() gopurs_runtime.Value {
	once_Test_JsonTypedAst_moduleJson.Do(func() {
		cache_Test_JsonTypedAst_moduleJson = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_moduleJson(func() struct{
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
					orig := v_0_box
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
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
})
	})
	return cache_Test_JsonTypedAst_moduleJson
}

var cache_Test_JsonTypedAst_fingerprint gopurs_runtime.Value
var once_Test_JsonTypedAst_fingerprint sync.Once
func Get_Test_JsonTypedAst_fingerprint() gopurs_runtime.Value {
	once_Test_JsonTypedAst_fingerprint.Do(func() {
		cache_Test_JsonTypedAst_fingerprint = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_stringify(), Get_Test_JsonTypedAst_moduleJson())
	})
	return cache_Test_JsonTypedAst_fingerprint
}

var cache_Test_JsonTypedAst_main gopurs_runtime.Value
var once_Test_JsonTypedAst_main sync.Once
func Get_Test_JsonTypedAst_main() gopurs_runtime.Value {
	once_Test_JsonTypedAst_main.Do(func() {
		cache_Test_JsonTypedAst_main = gopurs_runtime.Apply5(Get_Test_JsonTypedAst_drive(), Get_Test_JsonTypedAst_parse(), Get_Test_JsonTypedAst_decode(), Get_Test_JsonTypedAst_decodeText(), Get_Data_Argonaut_Core_stringify(), Get_Test_JsonTypedAst_fingerprint())
	})
	return cache_Test_JsonTypedAst_main
}

func Call_Test_JsonTypedAst_tag(name_0 string, fields_1 []gopurs_runtime.Value) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(name_0))}), gopurs_runtime.Array(fields_1)))
}

func Call_Test_JsonTypedAst_map__2882421351(__eta_norm_0_unused_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__2882421351:
for {
if false { continue map__2882421351 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Argonaut_Core_fromString())
}
}

func Call_Test_JsonTypedAst_compose__2596361574(__eta_norm_1_unused_0_loop gopurs_runtime.Value, __eta_norm_0_unused_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
compose__2596361574:
for {
if false { continue compose__2596361574 }
var __eta_norm_1_unused_0 gopurs_runtime.Value = __eta_norm_1_unused_0_loop
_ = __eta_norm_1_unused_0
var __eta_norm_0_unused_1 gopurs_runtime.Value = __eta_norm_0_unused_1_loop
_ = __eta_norm_0_unused_1
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Argonaut_Core_fromString()))
}
}

func Call_Test_JsonTypedAst_array__3697584097(encode_unused_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
array__3697584097:
for {
if false { continue array__3697584097 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Argonaut_Core_fromString()))
}
}

func Call_Test_JsonTypedAst_compose__1960750271(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__1153413029(Get_Test_JsonTypedAst_constraint()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}

func Call_Test_JsonTypedAst_compose__4167582645(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__3612384104(gopurs_runtime.Apply2(Get_Test_JsonTypedAst_pair__3901186305(), Get_Data_Argonaut_Core_fromString(), Get_Test_JsonTypedAst_exprType())), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}

func Call_Test_JsonTypedAst_compose__2898691839(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__335219655(Get_Test_JsonTypedAst_exprType()))
}

func Call_Test_JsonTypedAst_compose__1809234095(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 []gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__335219655(Get_Test_JsonTypedAst_exprType()), gopurs_runtime.Array(__eta_norm_0_2))
}

func Call_Test_JsonTypedAst_map__1153413029(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_constraint())
}

func Call_Test_JsonTypedAst_map__3612384104(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply2(Get_Test_JsonTypedAst_pair__3901186305(), Get_Data_Argonaut_Core_fromString(), Get_Test_JsonTypedAst_exprType()))
}

func Call_Test_JsonTypedAst_map__335219655(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_exprType())
}

func Call_Test_JsonTypedAst_pair__3933384062(encodeA_unused_0 gopurs_runtime.Value, encodeB_unused_1 gopurs_runtime.Value, v_2 *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{gopurs_runtime.Apply(Get_Test_JsonTypedAst_strings(), func() gopurs_runtime.Value {
					arr := (v_2).V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()), gopurs_runtime.Apply(Call_Test_JsonTypedAst_array__3037142081(Get_Test_JsonTypedAst_exprType()), gopurs_runtime.Array((v_2).V1))}))
}

func Call_Test_JsonTypedAst_pair__3901186305(encodeA_unused_0 gopurs_runtime.Value, encodeB_unused_1 gopurs_runtime.Value, v_2 *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_2).V0)), Call_Test_JsonTypedAst_exprType((v_2).V1)}))
}

func Call_Test_JsonTypedAst_optional__2930942292(encode_unused_0 gopurs_runtime.Value, v_1 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_1 == nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Nothing", 7))}))
goto end_branch_0
} else {

}
}
{
if (v_1 != nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Just", 4)), Call_Test_JsonTypedAst_exprType((v_1).V0)}))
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

func Call_Test_JsonTypedAst_array__1328335825(encode_unused_0 gopurs_runtime.Value, __eta_norm_0_1 []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1960750271(Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__1153413029(Get_Test_JsonTypedAst_constraint()), __eta_norm_0_1)
}

func Call_Test_JsonTypedAst_array__2264925884(encode_unused_0 gopurs_runtime.Value, __eta_norm_0_1 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__4167582645(Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__3612384104(gopurs_runtime.Apply2(Get_Test_JsonTypedAst_pair__3901186305(), Get_Data_Argonaut_Core_fromString(), Get_Test_JsonTypedAst_exprType())), __eta_norm_0_1)
}

func Call_Test_JsonTypedAst_array__3037142081(encode_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__2898691839(Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__335219655(Get_Test_JsonTypedAst_exprType()))
}

func Call_Test_JsonTypedAst_array__1656577139(encode_unused_0 gopurs_runtime.Value, __eta_norm_0_1 []gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1809234095(Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__335219655(Get_Test_JsonTypedAst_exprType()), __eta_norm_0_1)
}

func Call_Test_JsonTypedAst_exprType(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 2329251128) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Int", 3))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3913280584) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Number", 6))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3888012862) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("String", 6))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 988402323) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Char", 4))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1622340175) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Boolean", 7))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1184101581) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Unit", 4))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1114223517) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Any", 3))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1716839120) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("TypeLevelString", 15)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeLevelString)(v_0.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3898516306) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Array", 5)), Call_Test_JsonTypedAst_exprType((*Constructor_PureScript_Backend_Optimizer_CoreFn_Array)(v_0.UnsafePtr).V0)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 2740186550) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("TypeVar", 7)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeVar)(v_0.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 2722479098) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ADT", 3)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_ADT)(v_0.UnsafePtr).V0)), gopurs_runtime.Apply(Get_Test_JsonTypedAst_strings(), func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ADT)(v_0.UnsafePtr).V1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()), Call_Test_JsonTypedAst_array__1656577139(Get_Test_JsonTypedAst_exprType(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_ADT)(v_0.UnsafePtr).V2)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 463633618) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("TypeApp", 7)), Call_Test_JsonTypedAst_exprType((*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeApp)(v_0.UnsafePtr).V0), Call_Test_JsonTypedAst_array__1656577139(Get_Test_JsonTypedAst_exprType(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_TypeApp)(v_0.UnsafePtr).V1)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 4071879509) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Func", 4)), Call_Test_JsonTypedAst_array__1656577139(Get_Test_JsonTypedAst_exprType(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_Func)(v_0.UnsafePtr).V0), Call_Test_JsonTypedAst_exprType((*Constructor_PureScript_Backend_Optimizer_CoreFn_Func)(v_0.UnsafePtr).V1)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 2829620449) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Row", 3)), Call_Test_JsonTypedAst_array__2264925884(gopurs_runtime.Apply2(Get_Test_JsonTypedAst_pair__3901186305(), Get_Data_Argonaut_Core_fromString(), Get_Test_JsonTypedAst_exprType()), (*Constructor_PureScript_Backend_Optimizer_CoreFn_Row)(v_0.UnsafePtr).V0), Call_Test_JsonTypedAst_optional__2930942292(Get_Test_JsonTypedAst_exprType(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_Row)(v_0.UnsafePtr).V1)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 286668774) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Record", 6)), Call_Test_JsonTypedAst_exprType((*Constructor_PureScript_Backend_Optimizer_CoreFn_Record)(v_0.UnsafePtr).V0)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1096143921) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ForAll", 6)), gopurs_runtime.Apply(Get_Test_JsonTypedAst_strings(), func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ForAll)(v_0.UnsafePtr).V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()), Call_Test_JsonTypedAst_exprType((*Constructor_PureScript_Backend_Optimizer_CoreFn_ForAll)(v_0.UnsafePtr).V1)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3148489123) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ConstrainedType", 15)), Call_Test_JsonTypedAst_array__1328335825(Get_Test_JsonTypedAst_constraint(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_ConstrainedType)(v_0.UnsafePtr).V0), Call_Test_JsonTypedAst_exprType((*Constructor_PureScript_Backend_Optimizer_CoreFn_ConstrainedType)(v_0.UnsafePtr).V1)}))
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

func Call_Test_JsonTypedAst_constraint(value_0 *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_pair__3933384062(Get_Test_JsonTypedAst_strings(), Call_Test_JsonTypedAst_array__3037142081(Get_Test_JsonTypedAst_exprType()), value_0)
}

func Call_Test_JsonTypedAst_compose__530842612(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) gopurs_runtime.Value {
compose__530842612:
for {
if false { continue compose__530842612 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_constraint()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_optional__1048834470(encode_unused_0_loop gopurs_runtime.Value, v_1_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
optional__1048834470:
for {
if false { continue optional__1048834470 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var v_1 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = v_1_loop
_ = v_1
var __t0 gopurs_runtime.Value
{
if (v_1 == nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Nothing", 7))}))
goto end_branch_0
} else {

}
}
{
if (v_1 != nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Just", 4)), Call_Test_JsonTypedAst_exprType((v_1).V0)}))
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

func Call_Test_JsonTypedAst_ident(v_0 string) gopurs_runtime.Value {
return Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(v_0))
}

func Call_Test_JsonTypedAst_pair__489712517(encodeA_unused_0_loop gopurs_runtime.Value, encodeB_unused_1_loop gopurs_runtime.Value, v_2_loop *Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) gopurs_runtime.Value {
pair__489712517:
for {
if false { continue pair__489712517 }
var encodeA_unused_0 gopurs_runtime.Value = encodeA_unused_0_loop
_ = encodeA_unused_0
var encodeB_unused_1 gopurs_runtime.Value = encodeB_unused_1_loop
_ = encodeB_unused_1
var v_2 *Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] = v_2_loop
_ = v_2
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_2).V0)), Call_Test_JsonTypedAst_optional__1048834470(Get_Test_JsonTypedAst_exprType(), (v_2).V1)}))
}
}

func Call_Test_JsonTypedAst_map__304243868(__eta_norm_0_unused_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__304243868:
for {
if false { continue map__304243868 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply2(Get_Test_JsonTypedAst_pair__489712517(), Get_Test_JsonTypedAst_ident(), gopurs_runtime.Apply(Get_Test_JsonTypedAst_optional__1048834470(), Get_Test_JsonTypedAst_exprType())))
}
}

func Call_Test_JsonTypedAst_compose__1418007309(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) gopurs_runtime.Value {
compose__1418007309:
for {
if false { continue compose__1418007309 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply2(Get_Test_JsonTypedAst_pair__489712517(), Get_Test_JsonTypedAst_ident(), gopurs_runtime.Apply(Get_Test_JsonTypedAst_optional__1048834470(), Get_Test_JsonTypedAst_exprType()))), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_1183442294_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__4074062713(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) gopurs_runtime.Value {
compose__4074062713:
for {
if false { continue compose__4074062713 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply2(Get_Test_JsonTypedAst_pair__489712517(), Get_Test_JsonTypedAst_ident(), gopurs_runtime.Apply(Get_Test_JsonTypedAst_optional__1048834470(), Get_Test_JsonTypedAst_exprType()))), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_1183442294_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__1540100040(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) gopurs_runtime.Value {
compose__1540100040:
for {
if false { continue compose__1540100040 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_1 gopurs_runtime.Value = __eta_norm_1_1_loop
_ = __eta_norm_1_1
var __eta_norm_0_2 []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), __eta_norm_1_1, func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_1183442294_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__395289849(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) gopurs_runtime.Value {
compose__395289849:
for {
if false { continue compose__395289849 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply2(Get_Test_JsonTypedAst_pair__3901186305(), Get_Data_Argonaut_Core_fromString(), Get_Test_JsonTypedAst_exprType())), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__306816136(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) gopurs_runtime.Value {
compose__306816136:
for {
if false { continue compose__306816136 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_1 gopurs_runtime.Value = __eta_norm_1_1_loop
_ = __eta_norm_1_1
var __eta_norm_0_2 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), __eta_norm_1_1, func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_properName(v_0 string) gopurs_runtime.Value {
return Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(v_0))
}

func Call_Test_JsonTypedAst_moduleName(v_0 string) gopurs_runtime.Value {
return Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(v_0))
}

func Call_Test_JsonTypedAst_optional__3921056430(encode_unused_0_loop gopurs_runtime.Value, v_1_loop *Constructor_Data_Maybe_Just[string]) gopurs_runtime.Value {
optional__3921056430:
for {
if false { continue optional__3921056430 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var v_1 *Constructor_Data_Maybe_Just[string] = v_1_loop
_ = v_1
var __t0 gopurs_runtime.Value
{
if (v_1 == nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Nothing", 7))}))
goto end_branch_0
} else {

}
}
{
if (v_1 != nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Just", 4)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_1).V0))}))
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

func Call_Test_JsonTypedAst_qualified__1639451710(encode_unused_0_loop gopurs_runtime.Value, v_1_loop *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string]) gopurs_runtime.Value {
qualified__1639451710:
for {
if false { continue qualified__1639451710 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var v_1 *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string] = v_1_loop
_ = v_1
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Qualified", 9)), Call_Test_JsonTypedAst_optional__3921056430(Get_Test_JsonTypedAst_moduleName(), (v_1).V0), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_1).V1))}))
}
}

func Call_Test_JsonTypedAst_qualified__3312900097(encode_unused_0_loop gopurs_runtime.Value, v_1_loop *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string]) gopurs_runtime.Value {
qualified__3312900097:
for {
if false { continue qualified__3312900097 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var v_1 *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string] = v_1_loop
_ = v_1
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Qualified", 9)), Call_Test_JsonTypedAst_optional__3921056430(Get_Test_JsonTypedAst_moduleName(), (v_1).V0), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_1).V1))}))
}
}

func Call_Test_JsonTypedAst_constructorType(v_0 uint32) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_0 == 331491576) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ProductType", 11))}))
goto end_branch_0
} else {

}
}
{
if (v_0 == 3677658296) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("SumType", 7))}))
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

func Call_Test_JsonTypedAst_map__1001816370(__eta_norm_0_unused_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__1001816370:
for {
if false { continue map__1001816370 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_ident())
}
}

func Call_Test_JsonTypedAst_compose__458495496(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []string) gopurs_runtime.Value {
compose__458495496:
for {
if false { continue compose__458495496 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []string = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_ident()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_array__1501264486(encode_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []string) gopurs_runtime.Value {
array__1501264486:
for {
if false { continue array__1501264486 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var __eta_norm_0_1 []string = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_ident()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_meta(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 1236880537) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("IsConstructor", 13)), Call_Test_JsonTypedAst_constructorType((*Constructor_PureScript_Backend_Optimizer_CoreFn_IsConstructor)(v_0.UnsafePtr).V0), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_ident()), func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_Backend_Optimizer_CoreFn_IsConstructor)(v_0.UnsafePtr).V1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3161528437) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("IsNewtype", 9))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1540863599) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("IsTypeClassConstructor", 22))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1924226543) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("IsForeign", 9))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1433852540) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("IsWhere", 7))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1233478451) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("IsSyntheticApp", 14))}))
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

func Call_Test_JsonTypedAst_optional__2537329326(encode_unused_0_loop gopurs_runtime.Value, v_1_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
optional__2537329326:
for {
if false { continue optional__2537329326 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var v_1 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = v_1_loop
_ = v_1
var __t0 gopurs_runtime.Value
{
if (v_1 == nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Nothing", 7))}))
goto end_branch_0
} else {

}
}
{
if (v_1 != nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Just", 4)), Call_Test_JsonTypedAst_meta((v_1).V0)}))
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

func Call_Test_JsonTypedAst_optional__4248722341(encode_unused_0_loop gopurs_runtime.Value, v_1_loop *Constructor_Data_Maybe_Just[bool]) gopurs_runtime.Value {
optional__4248722341:
for {
if false { continue optional__4248722341 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var v_1 *Constructor_Data_Maybe_Just[bool] = v_1_loop
_ = v_1
var __t0 gopurs_runtime.Value
{
if (v_1 == nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Nothing", 7))}))
goto end_branch_0
} else {

}
}
{
if (v_1 != nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Just", 4)), Data_Argonaut_Core_FromBoolean_nativeWorker(gopurs_runtime.Bool((v_1).V0))}))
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

func Call_Test_JsonTypedAst_sourceBindingId(v_0 struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("SourceBindingId", 15)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(v_0.moduleName)), gopurs_runtime.Apply(Get_Test_JsonTypedAst_int(), gopurs_runtime.Int(v_0.bindingId))}))
}

func Call_Test_JsonTypedAst_variableUse(value_0 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("VariableUse", 11)), Call_Test_JsonTypedAst_sourceBindingId(value_0.binding), Call_Test_JsonTypedAst_optional__4248722341(Get_Data_Argonaut_Core_fromBoolean(), value_0.lastLocalUse)}))
}

func Call_Test_JsonTypedAst_optional__1608832726(encode_unused_0_loop gopurs_runtime.Value, v_1_loop *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]) gopurs_runtime.Value {
optional__1608832726:
for {
if false { continue optional__1608832726 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var v_1 *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}] = v_1_loop
_ = v_1
var __t0 gopurs_runtime.Value
{
if (v_1 == nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Nothing", 7))}))
goto end_branch_0
} else {

}
}
{
if (v_1 != nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Just", 4)), Call_Test_JsonTypedAst_variableUse((v_1).V0)}))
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

func Call_Test_JsonTypedAst_optional__107157024(encode_unused_0_loop gopurs_runtime.Value, v_1_loop *Constructor_Data_Maybe_Just[int64]) gopurs_runtime.Value {
optional__107157024:
for {
if false { continue optional__107157024 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var v_1 *Constructor_Data_Maybe_Just[int64] = v_1_loop
_ = v_1
var __t0 gopurs_runtime.Value
{
if (v_1 == nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Nothing", 7))}))
goto end_branch_0
} else {

}
}
{
if (v_1 != nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Just", 4)), gopurs_runtime.Apply(Get_Test_JsonTypedAst_int(), gopurs_runtime.Int((v_1).V0))}))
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

func Call_Test_JsonTypedAst_bindingUsage(value_0 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("BindingUsage", 12)), Call_Test_JsonTypedAst_sourceBindingId(value_0.binding), Call_Test_JsonTypedAst_optional__107157024(Get_Test_JsonTypedAst_int(), value_0.maxUses), Call_Test_JsonTypedAst_optional__4248722341(Get_Data_Argonaut_Core_fromBoolean(), value_0.hasEscapingUseContext)}))
}

func Call_Test_JsonTypedAst_optional__1049273335(encode_unused_0_loop gopurs_runtime.Value, v_1_loop *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]) gopurs_runtime.Value {
optional__1049273335:
for {
if false { continue optional__1049273335 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var v_1 *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}] = v_1_loop
_ = v_1
var __t0 gopurs_runtime.Value
{
if (v_1 == nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Nothing", 7))}))
goto end_branch_0
} else {

}
}
{
if (v_1 != nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Just", 4)), Call_Test_JsonTypedAst_bindingUsage((v_1).V0)}))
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

func Call_Test_JsonTypedAst_sourceUsage(value_0 struct{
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
}) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("SourceUsage", 11)), Call_Test_JsonTypedAst_optional__1049273335(Get_Test_JsonTypedAst_bindingUsage(), value_0.bindingUsage), Call_Test_JsonTypedAst_optional__1608832726(Get_Test_JsonTypedAst_variableUse(), value_0.variableUse)}))
}

func Call_Test_JsonTypedAst_optional__275679947(encode_unused_0_loop gopurs_runtime.Value, v_1_loop *Constructor_Data_Maybe_Just[struct{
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
}]) gopurs_runtime.Value {
optional__275679947:
for {
if false { continue optional__275679947 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var v_1 *Constructor_Data_Maybe_Just[struct{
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
}] = v_1_loop
_ = v_1
var __t0 gopurs_runtime.Value
{
if (v_1 == nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Nothing", 7))}))
goto end_branch_0
} else {

}
}
{
if (v_1 != nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Just", 4)), Call_Test_JsonTypedAst_sourceUsage((v_1).V0)}))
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

func Call_Test_JsonTypedAst_sourcePos(value_0 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("SourcePos", 9)), gopurs_runtime.Apply(Get_Test_JsonTypedAst_int(), gopurs_runtime.Int(value_0.line)), gopurs_runtime.Apply(Get_Test_JsonTypedAst_int(), gopurs_runtime.Int(value_0.column))}))
}

func Call_Test_JsonTypedAst_sourceSpan(value_0 struct{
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
}) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("SourceSpan", 10)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(value_0.path)), Call_Test_JsonTypedAst_sourcePos(value_0.start), Call_Test_JsonTypedAst_sourcePos(value_0.end)}))
}

func Call_Test_JsonTypedAst_annotation(v_0 struct{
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
}) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Ann", 3)), Call_Test_JsonTypedAst_sourceSpan(v_0.span), Call_Test_JsonTypedAst_optional__2537329326(Get_Test_JsonTypedAst_meta(), v_0.meta), Call_Test_JsonTypedAst_optional__2930942292(Get_Test_JsonTypedAst_exprType(), v_0.go__type), Call_Test_JsonTypedAst_optional__275679947(Get_Test_JsonTypedAst_sourceUsage(), v_0.sourceUsage)}))
}

func Call_Test_JsonTypedAst_compose__789871576(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 []gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__898808886(Get_Test_JsonTypedAst_binder()), gopurs_runtime.Array(__eta_norm_0_2))
}

func Call_Test_JsonTypedAst_compose__2074398257(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__2661427335(gopurs_runtime.Apply(Get_Test_JsonTypedAst_prop__252955259(), Get_Test_JsonTypedAst_binder())), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1651896758, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
}

func Call_Test_JsonTypedAst_map__898808886(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_binder())
}

func Call_Test_JsonTypedAst_map__2661427335(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Test_JsonTypedAst_prop__252955259(), Get_Test_JsonTypedAst_binder()))
}

func Call_Test_JsonTypedAst_prop__252955259(encode_unused_0 gopurs_runtime.Value, v_1 *Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Prop", 4)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_1).V0)), Call_Test_JsonTypedAst_binder((v_1).V1)}))
}

func Call_Test_JsonTypedAst_array__931402498(encode_unused_0 gopurs_runtime.Value, __eta_norm_0_1 []gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__789871576(Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__898808886(Get_Test_JsonTypedAst_binder()), __eta_norm_0_1)
}

func Call_Test_JsonTypedAst_array__1643643443(encode_unused_0 gopurs_runtime.Value, __eta_norm_0_1 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__2074398257(Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__2661427335(gopurs_runtime.Apply(Get_Test_JsonTypedAst_prop__252955259(), Get_Test_JsonTypedAst_binder())), __eta_norm_0_1)
}

func Call_Test_JsonTypedAst_literal__2427265311(encode_unused_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_1.Type == 9 && v_1.IntVal == 2360006889) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitInt", 6)), gopurs_runtime.Apply(Get_Test_JsonTypedAst_int(), gopurs_runtime.Int((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitInt[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 2070212633) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitNumber", 9)), Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitNumber[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 4269186735) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitString", 9)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitString[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 4076406626) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitChar", 7)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(Data_String_CodeUnits_Singleton((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitChar[gopurs_runtime.Value])(v_1.UnsafePtr).V0)))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 3580262718) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitBoolean", 10)), Data_Argonaut_Core_FromBoolean_nativeWorker(gopurs_runtime.Bool((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitBoolean[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 2075623491) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitArray", 8)), Call_Test_JsonTypedAst_array__931402498(Get_Test_JsonTypedAst_binder(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_LitArray[gopurs_runtime.Value])(v_1.UnsafePtr).V0)}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 3197411319) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitRecord", 9)), Call_Test_JsonTypedAst_array__1643643443(gopurs_runtime.Apply(Get_Test_JsonTypedAst_prop__252955259(), Get_Test_JsonTypedAst_binder()), (*Constructor_PureScript_Backend_Optimizer_CoreFn_LitRecord[gopurs_runtime.Value])(v_1.UnsafePtr).V0)}))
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

func Call_Test_JsonTypedAst_binder(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 3395565766) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("BinderNull", 10)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNull[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}())}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1586641112) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("BinderVar", 9)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderVar[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderVar[gopurs_runtime.Value])(v_0.UnsafePtr).V1))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1365461886) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("BinderNamed", 11)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNamed[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNamed[gopurs_runtime.Value])(v_0.UnsafePtr).V1)), Call_Test_JsonTypedAst_binder((*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNamed[gopurs_runtime.Value])(v_0.UnsafePtr).V2)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1587391820) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("BinderLit", 9)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderLit[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Call_Test_JsonTypedAst_literal__2427265311(Get_Test_JsonTypedAst_binder(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderLit[gopurs_runtime.Value])(v_0.UnsafePtr).V1)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1517657301) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("BinderConstructor", 17)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderConstructor[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Call_Test_JsonTypedAst_qualified__3312900097(Get_Test_JsonTypedAst_properName(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderConstructor[gopurs_runtime.Value])(v_0.UnsafePtr).V1), Call_Test_JsonTypedAst_qualified__1639451710(Get_Test_JsonTypedAst_ident(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderConstructor[gopurs_runtime.Value])(v_0.UnsafePtr).V2), Call_Test_JsonTypedAst_array__931402498(Get_Test_JsonTypedAst_binder(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderConstructor[gopurs_runtime.Value])(v_0.UnsafePtr).V3)}))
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

func Call_Test_JsonTypedAst_compose__1138672149(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 []gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__3676555361(Get_Test_JsonTypedAst_bind()), gopurs_runtime.Array(__eta_norm_0_2))
}

func Call_Test_JsonTypedAst_compose__1540689687(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
}]) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__1875816737(Get_Test_JsonTypedAst_binding()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_883869363_572372382(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}

func Call_Test_JsonTypedAst_compose__3491543144(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
}]) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__3204437531(Get_Test_JsonTypedAst_caseAlternative()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 4007425008, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_3448941449_1854430756(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}

func Call_Test_JsonTypedAst_compose__54030498(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 []gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__1424494431(Get_Test_JsonTypedAst_expr()), gopurs_runtime.Array(__eta_norm_0_2))
}

func Call_Test_JsonTypedAst_compose__1723454659(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
}]) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__753061221(Get_Test_JsonTypedAst_guard()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1255105998, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_1698406903_2982481242(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}

func Call_Test_JsonTypedAst_compose__3914204267(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__2280909335(gopurs_runtime.Apply(Get_Test_JsonTypedAst_prop__2226822034(), Get_Test_JsonTypedAst_expr())), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1651896758, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
}

func Call_Test_JsonTypedAst_map__3676555361(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_bind())
}

func Call_Test_JsonTypedAst_map__1875816737(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_binding())
}

func Call_Test_JsonTypedAst_map__3204437531(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_caseAlternative())
}

func Call_Test_JsonTypedAst_map__1424494431(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_expr())
}

func Call_Test_JsonTypedAst_map__753061221(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_guard())
}

func Call_Test_JsonTypedAst_map__2280909335(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Test_JsonTypedAst_prop__2226822034(), Get_Test_JsonTypedAst_expr()))
}

func Call_Test_JsonTypedAst_prop__2226822034(encode_unused_0 gopurs_runtime.Value, v_1 *Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Prop", 4)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_1).V0)), Call_Test_JsonTypedAst_expr((v_1).V1)}))
}

func Call_Test_JsonTypedAst_array__3226626453(encode_unused_0 gopurs_runtime.Value, __eta_norm_0_1 []gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1138672149(Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__3676555361(Get_Test_JsonTypedAst_bind()), __eta_norm_0_1)
}

func Call_Test_JsonTypedAst_array__3684217717(encode_unused_0 gopurs_runtime.Value, __eta_norm_0_1 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
}]) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1540689687(Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__1875816737(Get_Test_JsonTypedAst_binding()), __eta_norm_0_1)
}

func Call_Test_JsonTypedAst_array__2004103119(encode_unused_0 gopurs_runtime.Value, __eta_norm_0_1 []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
}]) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__3491543144(Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__3204437531(Get_Test_JsonTypedAst_caseAlternative()), __eta_norm_0_1)
}

func Call_Test_JsonTypedAst_array__2745312939(encode_unused_0 gopurs_runtime.Value, __eta_norm_0_1 []gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__54030498(Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__1424494431(Get_Test_JsonTypedAst_expr()), __eta_norm_0_1)
}

func Call_Test_JsonTypedAst_array__2648804401(encode_unused_0 gopurs_runtime.Value, __eta_norm_0_1 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
}]) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__1723454659(Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__753061221(Get_Test_JsonTypedAst_guard()), __eta_norm_0_1)
}

func Call_Test_JsonTypedAst_array__624654531(encode_unused_0 gopurs_runtime.Value, __eta_norm_0_1 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
return Call_Test_JsonTypedAst_compose__3914204267(Get_Data_Argonaut_Core_fromArray(), Call_Test_JsonTypedAst_map__2280909335(gopurs_runtime.Apply(Get_Test_JsonTypedAst_prop__2226822034(), Get_Test_JsonTypedAst_expr())), __eta_norm_0_1)
}

func Call_Test_JsonTypedAst_literal__3722844022(encode_unused_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_1.Type == 9 && v_1.IntVal == 2360006889) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitInt", 6)), gopurs_runtime.Apply(Get_Test_JsonTypedAst_int(), gopurs_runtime.Int((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitInt[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 2070212633) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitNumber", 9)), Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitNumber[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 4269186735) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitString", 9)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitString[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 4076406626) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitChar", 7)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(Data_String_CodeUnits_Singleton((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitChar[gopurs_runtime.Value])(v_1.UnsafePtr).V0)))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 3580262718) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitBoolean", 10)), Data_Argonaut_Core_FromBoolean_nativeWorker(gopurs_runtime.Bool((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitBoolean[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 2075623491) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitArray", 8)), Call_Test_JsonTypedAst_array__2745312939(Get_Test_JsonTypedAst_expr(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_LitArray[gopurs_runtime.Value])(v_1.UnsafePtr).V0)}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 3197411319) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitRecord", 9)), Call_Test_JsonTypedAst_array__624654531(gopurs_runtime.Apply(Get_Test_JsonTypedAst_prop__2226822034(), Get_Test_JsonTypedAst_expr()), (*Constructor_PureScript_Backend_Optimizer_CoreFn_LitRecord[gopurs_runtime.Value])(v_1.UnsafePtr).V0)}))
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

func Call_Test_JsonTypedAst_guard(v_0 *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
}]) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Guard", 5)), Call_Test_JsonTypedAst_expr((v_0).V0), Call_Test_JsonTypedAst_expr((v_0).V1)}))
}

func Call_Test_JsonTypedAst_expr(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 2055675025) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ExprVar", 7)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprVar[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Call_Test_JsonTypedAst_qualified__1639451710(Get_Test_JsonTypedAst_ident(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprVar[gopurs_runtime.Value])(v_0.UnsafePtr).V1)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 232770309) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ExprLit", 7)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLit[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Call_Test_JsonTypedAst_literal__3722844022(Get_Test_JsonTypedAst_expr(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLit[gopurs_runtime.Value])(v_0.UnsafePtr).V1)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 697214492) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ExprConstructor", 15)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprConstructor[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprConstructor[gopurs_runtime.Value])(v_0.UnsafePtr).V1)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprConstructor[gopurs_runtime.Value])(v_0.UnsafePtr).V2)), gopurs_runtime.Apply(Get_Test_JsonTypedAst_strings(), func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprConstructor[gopurs_runtime.Value])(v_0.UnsafePtr).V3
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3638357773) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ExprAccessor", 12)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAccessor[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Call_Test_JsonTypedAst_expr((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAccessor[gopurs_runtime.Value])(v_0.UnsafePtr).V1), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAccessor[gopurs_runtime.Value])(v_0.UnsafePtr).V2))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 2514985317) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ExprUpdate", 10)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprUpdate[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Call_Test_JsonTypedAst_expr((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprUpdate[gopurs_runtime.Value])(v_0.UnsafePtr).V1), Call_Test_JsonTypedAst_array__624654531(gopurs_runtime.Apply(Get_Test_JsonTypedAst_prop__2226822034(), Get_Test_JsonTypedAst_expr()), (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprUpdate[gopurs_runtime.Value])(v_0.UnsafePtr).V2)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 2721098116) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ExprAbs", 7)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAbs[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAbs[gopurs_runtime.Value])(v_0.UnsafePtr).V1)), Call_Test_JsonTypedAst_expr((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAbs[gopurs_runtime.Value])(v_0.UnsafePtr).V2)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 519619125) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ExprApp", 7)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprApp[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Call_Test_JsonTypedAst_expr((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprApp[gopurs_runtime.Value])(v_0.UnsafePtr).V1), Call_Test_JsonTypedAst_expr((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprApp[gopurs_runtime.Value])(v_0.UnsafePtr).V2)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 2509734720) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ExprCase", 8)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprCase[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Call_Test_JsonTypedAst_array__2745312939(Get_Test_JsonTypedAst_expr(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprCase[gopurs_runtime.Value])(v_0.UnsafePtr).V1), Call_Test_JsonTypedAst_array__2004103119(Get_Test_JsonTypedAst_caseAlternative(), func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
					arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprCase[gopurs_runtime.Value])(v_0.UnsafePtr).V2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 4007425008, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_1854430756_3448941449(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]](v)) }
					return unboxed
				}())}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 2588226569) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ExprLet", 7)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLet[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Call_Test_JsonTypedAst_array__3226626453(Get_Test_JsonTypedAst_bind(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLet[gopurs_runtime.Value])(v_0.UnsafePtr).V1), Call_Test_JsonTypedAst_expr((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLet[gopurs_runtime.Value])(v_0.UnsafePtr).V2)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3654600589) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ExprTypeApp", 11)), Call_Test_JsonTypedAst_annotation(func() struct{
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
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprTypeApp[gopurs_runtime.Value])(v_0.UnsafePtr).V0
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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
				}()), Call_Test_JsonTypedAst_expr((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprTypeApp[gopurs_runtime.Value])(v_0.UnsafePtr).V1), Call_Test_JsonTypedAst_exprType((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprTypeApp[gopurs_runtime.Value])(v_0.UnsafePtr).V2)}))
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

func Call_Test_JsonTypedAst_caseGuard(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 2417754510) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Unconditional", 13)), Call_Test_JsonTypedAst_expr((*Constructor_PureScript_Backend_Optimizer_CoreFn_Unconditional[gopurs_runtime.Value])(v_0.UnsafePtr).V0)}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1315856655) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Guarded", 7)), Call_Test_JsonTypedAst_array__2648804401(Get_Test_JsonTypedAst_guard(), func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
					arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Guarded[gopurs_runtime.Value])(v_0.UnsafePtr).V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1255105998, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_2982481242_1698406903(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value]](v)) }
					return unboxed
				}())}))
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

func Call_Test_JsonTypedAst_caseAlternative(v_0 *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
}]) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("CaseAlternative", 15)), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_binder()), gopurs_runtime.Array((v_0).V0)), Call_Test_JsonTypedAst_caseGuard((v_0).V1)}))
}

func Call_Test_JsonTypedAst_binding(v_0 *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
}]) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Binding", 7)), Call_Test_JsonTypedAst_annotation((v_0).V0), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_0).V1)), Call_Test_JsonTypedAst_expr((v_0).V2)}))
}

func Call_Test_JsonTypedAst_bind(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 776125136) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("NonRec", 6)), Call_Test_JsonTypedAst_binding(Rebox_Test_JsonTypedAst_572372382_883869363((*Constructor_PureScript_Backend_Optimizer_CoreFn_NonRec[gopurs_runtime.Value])(v_0.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 2111926015) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Rec", 3)), Call_Test_JsonTypedAst_array__3684217717(Get_Test_JsonTypedAst_binding(), func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
					arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Rec[gopurs_runtime.Value])(v_0.UnsafePtr).V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](v)) }
					return unboxed
				}())}))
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

func Call_Test_JsonTypedAst_compose__1986332976(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []gopurs_runtime.Value) gopurs_runtime.Value {
compose__1986332976:
for {
if false { continue compose__1986332976 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []gopurs_runtime.Value = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_bind()), gopurs_runtime.Array(__eta_norm_0_2))
}
}

func Call_Test_JsonTypedAst_compose__1739428743(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []gopurs_runtime.Value) gopurs_runtime.Value {
compose__1739428743:
for {
if false { continue compose__1739428743 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []gopurs_runtime.Value = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_binder()), gopurs_runtime.Array(__eta_norm_0_2))
}
}

func Call_Test_JsonTypedAst_compose__1389882768(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
}]) gopurs_runtime.Value {
compose__1389882768:
for {
if false { continue compose__1389882768 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
}] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_binding()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_883869363_572372382(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__2774333034(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
}]) gopurs_runtime.Value {
compose__2774333034:
for {
if false { continue compose__2774333034 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
}] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_caseAlternative()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 4007425008, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_3448941449_1854430756(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_comment(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 3900658198) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LineComment", 11)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_LineComment)(v_0.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 4163130993) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("BlockComment", 12)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_BlockComment)(v_0.UnsafePtr).V0))}))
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

func Call_Test_JsonTypedAst_map__2972639763(__eta_norm_0_unused_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__2972639763:
for {
if false { continue map__2972639763 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_comment())
}
}

func Call_Test_JsonTypedAst_compose__3301443298(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []gopurs_runtime.Value) gopurs_runtime.Value {
compose__3301443298:
for {
if false { continue compose__3301443298 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []gopurs_runtime.Value = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_comment()), gopurs_runtime.Array(__eta_norm_0_2))
}
}

func Call_Test_JsonTypedAst_compose__2494505282(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []gopurs_runtime.Value) gopurs_runtime.Value {
compose__2494505282:
for {
if false { continue compose__2494505282 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []gopurs_runtime.Value = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_comment()), gopurs_runtime.Array(__eta_norm_0_2))
}
}

func Call_Test_JsonTypedAst_compose__1904867110(__eta_norm_1_unused_0_loop gopurs_runtime.Value, __eta_norm_0_unused_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
compose__1904867110:
for {
if false { continue compose__1904867110 }
var __eta_norm_1_unused_0 gopurs_runtime.Value = __eta_norm_1_unused_0_loop
_ = __eta_norm_1_unused_0
var __eta_norm_0_unused_1 gopurs_runtime.Value = __eta_norm_0_unused_1_loop
_ = __eta_norm_0_unused_1
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_exprType()))
}
}

func Call_Test_JsonTypedAst_compose__165819350(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []gopurs_runtime.Value) gopurs_runtime.Value {
compose__165819350:
for {
if false { continue compose__165819350 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []gopurs_runtime.Value = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_exprType()), gopurs_runtime.Array(__eta_norm_0_2))
}
}

func Call_Test_JsonTypedAst_compose__4190435022(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []gopurs_runtime.Value) gopurs_runtime.Value {
compose__4190435022:
for {
if false { continue compose__4190435022 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []gopurs_runtime.Value = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_expr()), gopurs_runtime.Array(__eta_norm_0_2))
}
}

func Call_Test_JsonTypedAst_compose__2212747220(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
}]) gopurs_runtime.Value {
compose__2212747220:
for {
if false { continue compose__2212747220 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
}] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_guard()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1255105998, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_1698406903_2982481242(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_importJson(v_0 *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
}]) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Import", 6)), Call_Test_JsonTypedAst_annotation((v_0).V0), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_0).V1))}))
}

func Call_Test_JsonTypedAst_map__1455385349(__eta_norm_0_unused_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__1455385349:
for {
if false { continue map__1455385349 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_importJson())
}
}

func Call_Test_JsonTypedAst_compose__4130008276(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
}]) gopurs_runtime.Value {
compose__4130008276:
for {
if false { continue compose__4130008276 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
}] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_importJson()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__717292913(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
}]) gopurs_runtime.Value {
compose__717292913:
for {
if false { continue compose__717292913 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
}] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_importJson()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__1298630038(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
compose__1298630038:
for {
if false { continue compose__1298630038 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Test_JsonTypedAst_prop__252955259(), Get_Test_JsonTypedAst_binder())), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1651896758, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__1639576264(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
compose__1639576264:
for {
if false { continue compose__1639576264 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_1 gopurs_runtime.Value = __eta_norm_1_1_loop
_ = __eta_norm_1_1
var __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), __eta_norm_1_1, func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1651896758, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__263365030(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
compose__263365030:
for {
if false { continue compose__263365030 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Test_JsonTypedAst_prop__2226822034(), Get_Test_JsonTypedAst_expr())), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1651896758, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__1254819656(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
compose__1254819656:
for {
if false { continue compose__1254819656 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_1 gopurs_runtime.Value = __eta_norm_1_1_loop
_ = __eta_norm_1_1
var __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), __eta_norm_1_1, func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1651896758, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_reExport(v_0 *Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ReExport", 8)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_0).V0)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_0).V1))}))
}

func Call_Test_JsonTypedAst_map__1747607763(__eta_norm_0_unused_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__1747607763:
for {
if false { continue map__1747607763 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_reExport())
}
}

func Call_Test_JsonTypedAst_compose__1890148418(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport) gopurs_runtime.Value {
compose__1890148418:
for {
if false { continue compose__1890148418 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_reExport()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__3304459044(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport) gopurs_runtime.Value {
compose__3304459044:
for {
if false { continue compose__3304459044 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_reExport()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_dataConstructor(value_0 struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("DataConstructor", 15)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(value_0.name)), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_exprType()), gopurs_runtime.Array(value_0.fields))}))
}

func Call_Test_JsonTypedAst_map__729106520(__eta_norm_0_unused_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__729106520:
for {
if false { continue map__729106520 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_dataConstructor())
}
}

func Call_Test_JsonTypedAst_compose__3896745865(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}) gopurs_runtime.Value {
compose__3896745865:
for {
if false { continue compose__3896745865 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_dataConstructor()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_2, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__3705457589(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}) gopurs_runtime.Value {
compose__3705457589:
for {
if false { continue compose__3705457589 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_dataConstructor()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_2, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_array__2989753740(encode_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}) gopurs_runtime.Value {
array__2989753740:
for {
if false { continue array__2989753740 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var __eta_norm_0_1 []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_dataConstructor()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_2, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_dataDecl(value_0 struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("DataDecl", 8)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(value_0.name)), gopurs_runtime.Apply(Get_Test_JsonTypedAst_strings(), func() gopurs_runtime.Value {
					arr := value_0.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_dataConstructor()), func() gopurs_runtime.Value {
					arr := value_0.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_2, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}())}))
}

func Call_Test_JsonTypedAst_map__2542709758(__eta_norm_0_unused_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__2542709758:
for {
if false { continue map__2542709758 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_dataDecl())
}
}

func Call_Test_JsonTypedAst_compose__3600780111(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}) gopurs_runtime.Value {
compose__3600780111:
for {
if false { continue compose__3600780111 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_dataDecl()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_546573745f4a736f6e5479706564417374_1, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_2, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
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
				}())
}
}

func Call_Test_JsonTypedAst_compose__1726703754(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}) gopurs_runtime.Value {
compose__1726703754:
for {
if false { continue compose__1726703754 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_dataDecl()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_546573745f4a736f6e5479706564417374_1, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_2, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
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
				}())
}
}

func Call_Test_JsonTypedAst_classDecl(value_0 struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("ClassDecl", 9)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(value_0.name)), gopurs_runtime.Apply(Get_Test_JsonTypedAst_strings(), func() gopurs_runtime.Value {
					arr := value_0.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_constraint()), func() gopurs_runtime.Value {
					arr := value_0.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}()), Call_Test_JsonTypedAst_compose__4167582645(Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply2(Get_Test_JsonTypedAst_pair__3901186305(), Get_Data_Argonaut_Core_fromString(), Get_Test_JsonTypedAst_exprType())), value_0.methods)}))
}

func Call_Test_JsonTypedAst_map__3559859200(__eta_norm_0_unused_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__3559859200:
for {
if false { continue map__3559859200 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_classDecl())
}
}

func Call_Test_JsonTypedAst_compose__2530641297(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}) gopurs_runtime.Value {
compose__2530641297:
for {
if false { continue compose__2530641297 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_classDecl()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_546573745f4a736f6e5479706564417374_0, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__3335346205(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}) gopurs_runtime.Value {
compose__3335346205:
for {
if false { continue compose__3335346205 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_classDecl()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_546573745f4a736f6e5479706564417374_0, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_compose__726400966(__eta_norm_1_unused_0_loop gopurs_runtime.Value, __eta_norm_0_unused_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
compose__726400966:
for {
if false { continue compose__726400966 }
var __eta_norm_1_unused_0 gopurs_runtime.Value = __eta_norm_1_unused_0_loop
_ = __eta_norm_1_unused_0
var __eta_norm_0_unused_1 gopurs_runtime.Value = __eta_norm_0_unused_1_loop
_ = __eta_norm_0_unused_1
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Data_Argonaut_Core_fromString()))
}
}

func Call_Test_JsonTypedAst_compose__2867053923(__eta_norm_2_unused_0_loop gopurs_runtime.Value, __eta_norm_1_unused_1_loop gopurs_runtime.Value, __eta_norm_0_2_loop []string) gopurs_runtime.Value {
compose__2867053923:
for {
if false { continue compose__2867053923 }
var __eta_norm_2_unused_0 gopurs_runtime.Value = __eta_norm_2_unused_0_loop
_ = __eta_norm_2_unused_0
var __eta_norm_1_unused_1 gopurs_runtime.Value = __eta_norm_1_unused_1_loop
_ = __eta_norm_1_unused_1
var __eta_norm_0_2 []string = __eta_norm_0_2_loop
_ = __eta_norm_0_2
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_ident()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_2
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_map__409894267(__eta_norm_0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__409894267:
for {
if false { continue map__409894267 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), __eta_norm_0_0)
}
}

func Call_Test_JsonTypedAst_map__2658570939(__eta_norm_0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__2658570939:
for {
if false { continue map__2658570939 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), __eta_norm_0_0)
}
}

func Call_Test_JsonTypedAst_map__3920560059(__eta_norm_0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__3920560059:
for {
if false { continue map__3920560059 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), __eta_norm_0_0)
}
}

func Call_Test_JsonTypedAst_map__874894331(__eta_norm_0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
map__874894331:
for {
if false { continue map__874894331 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), __eta_norm_0_0)
}
}

func Call_Test_JsonTypedAst_prop(encode_0 gopurs_runtime.Value, v_1 *Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Prop", 4)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_1).V0)), gopurs_runtime.Apply(encode_0, (v_1).V1)}))
}

func Call_Test_JsonTypedAst_parse(input_0 string) gopurs_runtime.Value {
// TAST (Let): v_1_0 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Either","Either"] [String, (ADT ["Data","Argonaut","Core","Json"] [])])
v_1_0 := gopurs_runtime.UncurriedApp3(Get_Data_Argonaut_Parser__jsonParser(), Get_Data_Either_Left(), Get_Data_Either_Right(), gopurs_runtime.Str(input_0))
_ = v_1_0
var __t1 gopurs_runtime.Value
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 3711209382) {
__t1 = gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.NormalizeStringValue((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V0))
goto end_branch_1
} else {

}
}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 2465973597) {
__t1 = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V0
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}

func Call_Test_JsonTypedAst_pair(encodeA_0 gopurs_runtime.Value, encodeB_1 gopurs_runtime.Value, v_2 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{gopurs_runtime.Apply(encodeA_0, (v_2).V0), gopurs_runtime.Apply(encodeB_1, (v_2).V1)}))
}

func Call_Test_JsonTypedAst_pair__2680909452(encodeA_unused_0_loop gopurs_runtime.Value, encodeB_1_loop gopurs_runtime.Value, v_2_loop *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) gopurs_runtime.Value {
pair__2680909452:
for {
if false { continue pair__2680909452 }
var encodeA_unused_0 gopurs_runtime.Value = encodeA_unused_0_loop
_ = encodeA_unused_0
var encodeB_1 gopurs_runtime.Value = encodeB_1_loop
_ = encodeB_1
var v_2 *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] = v_2_loop
_ = v_2
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{gopurs_runtime.Apply(Get_Test_JsonTypedAst_strings(), func() gopurs_runtime.Value {
					arr := (v_2).V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()), gopurs_runtime.Apply(encodeB_1, gopurs_runtime.Array((v_2).V1))}))
}
}

func Call_Test_JsonTypedAst_pair__1275497352(encodeA_unused_0_loop gopurs_runtime.Value, encodeB_1_loop gopurs_runtime.Value, v_2_loop *Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) gopurs_runtime.Value {
pair__1275497352:
for {
if false { continue pair__1275497352 }
var encodeA_unused_0 gopurs_runtime.Value = encodeA_unused_0_loop
_ = encodeA_unused_0
var encodeB_1 gopurs_runtime.Value = encodeB_1_loop
_ = encodeB_1
var v_2 *Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] = v_2_loop
_ = v_2
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((v_2).V0)), gopurs_runtime.Apply(encodeB_1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((v_2).V1)})}))
}
}

func Call_Test_JsonTypedAst_optional(encode_0 gopurs_runtime.Value, v_1 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_1 == nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Nothing", 7))}))
goto end_branch_0
} else {

}
}
{
if (v_1 != nil) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Just", 4)), gopurs_runtime.Apply(encode_0, (v_1).V0)}))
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

func Call_Test_JsonTypedAst_qualified(encode_0 gopurs_runtime.Value, v_1 *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[gopurs_runtime.Value]) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Qualified", 9)), Call_Test_JsonTypedAst_optional__3921056430(Get_Test_JsonTypedAst_moduleName(), (v_1).V0), gopurs_runtime.Apply(encode_0, (v_1).V1)}))
}

func Call_Test_JsonTypedAst_decodeText(input_0 string) struct{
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
// TAST (Let): v_1_0 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [String, (Record (Row [name: String, path: String, span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), imports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Import"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), exports: (Array String), reExports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ReExport"] [])), dataDecls: (Array (Record (Row [name: String, vars: (Array String), constructors: (Array (Record (Row [name: String, fields: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))] Empty)))] Empty))), classDecls: (Array (Record (Row [name: String, vars: (Array String), superclasses: (Array (ADT ["Data","Tuple","Tuple"] [(Array String), (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))])), methods: (Array (ADT ["Data","Tuple","Tuple"] [String, (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]))] Empty))), decls: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Bind"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), foreign: (ADT ["Data","Map","Internal","Map"] [String, (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])])]), comments: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Comment"] []))] Empty))])
v_1_0 := gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_Json_Text_parseModule(), gopurs_runtime.Str(input_0))
_ = v_1_0
var __t1 struct{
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
}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 3711209382) {
__t1 = func() struct{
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
					orig := gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.NormalizeStringValue((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V0))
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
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
goto end_branch_1
} else {

}
}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 2465973597) {
__t1 = func() struct{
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
					orig := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V0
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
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
goto end_branch_1
} else {

}
}
{
__t1 = func() struct{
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
} { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}

func Call_Test_JsonTypedAst_decode(input_0 gopurs_runtime.Value) struct{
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
// TAST (Let): v_1_0 shape=App(Var) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (Record (Row [name: String, path: String, span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), imports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Import"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), exports: (Array String), reExports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ReExport"] [])), dataDecls: (Array (Record (Row [name: String, vars: (Array String), constructors: (Array (Record (Row [name: String, fields: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))] Empty)))] Empty))), classDecls: (Array (Record (Row [name: String, vars: (Array String), superclasses: (Array (ADT ["Data","Tuple","Tuple"] [(Array String), (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))])), methods: (Array (ADT ["Data","Tuple","Tuple"] [String, (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]))] Empty))), decls: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Bind"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), foreign: (ADT ["Data","Map","Internal","Map"] [String, (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])])]), comments: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Comment"] []))] Empty))])
v_1_0 := PureScript_Backend_Optimizer_CoreFn_Json_DecodeModuleImpl(Get_PureScript_Backend_Optimizer_CoreFn_Json_decodeModulePS(), Get_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModule(), input_0)
_ = v_1_0
var __t1 struct{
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
}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 3711209382) {
__t1 = func() struct{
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
					orig := gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.Str(Call_Data_Argonaut_Decode_Error_printJsonDecodeError((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V0)))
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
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
goto end_branch_1
} else {

}
}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 2465973597) {
__t1 = func() struct{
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
					orig := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V0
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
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
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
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
goto end_branch_1
} else {

}
}
{
__t1 = func() struct{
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
} { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}

func Call_Test_JsonTypedAst_array(encode_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), encode_0))
}

func Call_Test_JsonTypedAst_array__4057803400(encode_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) gopurs_runtime.Value {
array__4057803400:
for {
if false { continue array__4057803400 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var __eta_norm_0_1 []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return Call_Test_JsonTypedAst_compose__4074062713(Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply2(Get_Test_JsonTypedAst_pair__489712517(), Get_Test_JsonTypedAst_ident(), gopurs_runtime.Apply(Get_Test_JsonTypedAst_optional__1048834470(), Get_Test_JsonTypedAst_exprType()))), __eta_norm_0_1)
}
}

func Call_Test_JsonTypedAst_array__1299028303(encode_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) gopurs_runtime.Value {
array__1299028303:
for {
if false { continue array__1299028303 }
var encode_0 gopurs_runtime.Value = encode_0_loop
_ = encode_0
var __eta_norm_0_1 []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), encode_0), func() gopurs_runtime.Value {
					arr := __eta_norm_0_1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_1183442294_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_array__471512463(encode_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) gopurs_runtime.Value {
array__471512463:
for {
if false { continue array__471512463 }
var encode_0 gopurs_runtime.Value = encode_0_loop
_ = encode_0
var __eta_norm_0_1 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), encode_0), func() gopurs_runtime.Value {
					arr := __eta_norm_0_1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_array__1127561991(encode_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []gopurs_runtime.Value) gopurs_runtime.Value {
array__1127561991:
for {
if false { continue array__1127561991 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var __eta_norm_0_1 []gopurs_runtime.Value = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_comment()), gopurs_runtime.Array(__eta_norm_0_1))
}
}

func Call_Test_JsonTypedAst_array__3336909169(encode_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
}]) gopurs_runtime.Value {
array__3336909169:
for {
if false { continue array__3336909169 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var __eta_norm_0_1 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
}] = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_importJson()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_array__375486351(encode_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
array__375486351:
for {
if false { continue array__375486351 }
var encode_0 gopurs_runtime.Value = encode_0_loop
_ = encode_0
var __eta_norm_0_1 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), encode_0), func() gopurs_runtime.Value {
					arr := __eta_norm_0_1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1651896758, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_array__1537368015(encode_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) gopurs_runtime.Value {
array__1537368015:
for {
if false { continue array__1537368015 }
var encode_0 gopurs_runtime.Value = encode_0_loop
_ = encode_0
var __eta_norm_0_1 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), encode_0), func() gopurs_runtime.Value {
					arr := __eta_norm_0_1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1651896758, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_array__1822814055(encode_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport) gopurs_runtime.Value {
array__1822814055:
for {
if false { continue array__1822814055 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var __eta_norm_0_1 []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_reExport()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_array__2186087306(encode_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}) gopurs_runtime.Value {
array__2186087306:
for {
if false { continue array__2186087306 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var __eta_norm_0_1 []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_dataDecl()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_546573745f4a736f6e5479706564417374_1, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_2, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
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
				}())
}
}

func Call_Test_JsonTypedAst_array__2877181588(encode_unused_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}) gopurs_runtime.Value {
array__2877181588:
for {
if false { continue array__2877181588 }
var encode_unused_0 gopurs_runtime.Value = encode_unused_0_loop
_ = encode_unused_0
var __eta_norm_0_1 []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_classDecl()), func() gopurs_runtime.Value {
					arr := __eta_norm_0_1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_546573745f4a736f6e5479706564417374_0, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}())
}
}

func Call_Test_JsonTypedAst_literal(encode_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_1.Type == 9 && v_1.IntVal == 2360006889) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitInt", 6)), gopurs_runtime.Apply(Get_Test_JsonTypedAst_int(), gopurs_runtime.Int((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitInt[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 2070212633) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitNumber", 9)), Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitNumber[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 4269186735) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitString", 9)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitString[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 4076406626) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitChar", 7)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(Data_String_CodeUnits_Singleton((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitChar[gopurs_runtime.Value])(v_1.UnsafePtr).V0)))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 3580262718) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitBoolean", 10)), Data_Argonaut_Core_FromBoolean_nativeWorker(gopurs_runtime.Bool((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitBoolean[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 2075623491) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitArray", 8)), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), encode_0), gopurs_runtime.Array((*Constructor_PureScript_Backend_Optimizer_CoreFn_LitArray[gopurs_runtime.Value])(v_1.UnsafePtr).V0))}))
goto end_branch_0
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 3197411319) {
__t0 = Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("LitRecord", 9)), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Apply(Get_Test_JsonTypedAst_prop(), encode_0)), func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_Backend_Optimizer_CoreFn_LitRecord[gopurs_runtime.Value])(v_1.UnsafePtr).V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1651896758, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())}))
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

func Call_Test_JsonTypedAst_moduleJson(v_0 struct{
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
}) gopurs_runtime.Value {
return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.StrWithCodeUnits("Module", 6)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(v_0.name)), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(v_0.path)), Call_Test_JsonTypedAst_sourceSpan(v_0.span), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_importJson()), func() gopurs_runtime.Value {
					arr := v_0.imports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}()), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_ident()), func() gopurs_runtime.Value {
					arr := v_0.exports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_reExport()), func() gopurs_runtime.Value {
					arr := v_0.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}()), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_dataDecl()), func() gopurs_runtime.Value {
					arr := v_0.dataDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_546573745f4a736f6e5479706564417374_1, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_2, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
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
				}()), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_classDecl()), func() gopurs_runtime.Value {
					arr := v_0.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_546573745f4a736f6e5479706564417374_0, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}()), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_bind()), gopurs_runtime.Array(v_0.decls)), Call_Test_JsonTypedAst_array__4057803400(gopurs_runtime.Apply2(Get_Test_JsonTypedAst_pair__489712517(), Get_Test_JsonTypedAst_ident(), gopurs_runtime.Apply(Get_Test_JsonTypedAst_optional__1048834470(), Get_Test_JsonTypedAst_exprType())), func() []*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
					arr := gopurs_runtime.ArrayValues(Call_Data_Map_Internal_toUnfoldable__3538667036(v_0.foreign))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Test_JsonTypedAst_138441832_1183442294(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()), gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromArray(), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Get_Test_JsonTypedAst_comment()), gopurs_runtime.Array(v_0.comments))}))
}

func Rebox_Test_JsonTypedAst_1044698560_3094389156(in *Constructor_Data_Maybe_Just[bool]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Bool(in.V0)
	return out
}

func Rebox_Test_JsonTypedAst_1170268447_3094389156(in *Constructor_Data_Maybe_Just[int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Int(in.V0)
	return out
}

func Rebox_Test_JsonTypedAst_1183442294_138441832(in *Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
		out.V1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(in.V1)}
	return out
}

func Rebox_Test_JsonTypedAst_138441832_1183442294(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, *Constructor_Data_Maybe_Just[gopurs_runtime.Value]]{}
		out.V0 = in.V0.StrVal()
		out.V1 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](in.V1)
	return out
}

func Rebox_Test_JsonTypedAst_138441832_3103076375(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{}
		out.V0 = in.V0.StrVal()
		out.V1 = in.V1
	return out
}

func Rebox_Test_JsonTypedAst_138441832_797369175(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.UnboxStringArray(in.V0)
		out.V1 = gopurs_runtime.ArrayValues(in.V1)
	return out
}

func Rebox_Test_JsonTypedAst_154567808_3094389156(in *Constructor_Data_Maybe_Just[struct{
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
				return gopurs_runtime.RecordShape3(GopursRecordKeys_546573745f4a736f6e5479706564417374_5, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_6, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_1044698560_3094389156(orig.hasEscapingUseContext))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_1170268447_3094389156(orig.maxUses))})
				}()
	return out
}

func Rebox_Test_JsonTypedAst_1566812721_4010071022(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string]{}
		out.V0 = in.V0
		out.V1 = in.V1.StrVal()
	return out
}

func Rebox_Test_JsonTypedAst_1698406903_2982481242(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
}]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Test_JsonTypedAst_1854430756_3448941449(in *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
	return (*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
}])(unsafe.Pointer(in))
}

func Rebox_Test_JsonTypedAst_2338568239_3072265762(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
				return gopurs_runtime.RecordShape4(GopursRecordKeys_546573745f4a736f6e5479706564417374_7, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_546573745f4a736f6e5479706564417374_3, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()
		out.V1 = in.V1
	return out
}

func Rebox_Test_JsonTypedAst_2458673413_3094389156(in *Constructor_Data_Maybe_Just[struct{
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
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_8, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_154567808_3094389156(orig.bindingUsage))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_4260533713_3094389156(orig.variableUse))})
				}()
	return out
}

func Rebox_Test_JsonTypedAst_2982481242_1698406903(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
	return (*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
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
}])(unsafe.Pointer(in))
}

func Rebox_Test_JsonTypedAst_3072265762_2338568239(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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

func Rebox_Test_JsonTypedAst_3094389156_1044698560(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[bool] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[bool]{}
		out.V0 = (in.V0.IntVal) != (0)
	return out
}

func Rebox_Test_JsonTypedAst_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[int64]{}
		out.V0 = in.V0.IntVal
	return out
}

func Rebox_Test_JsonTypedAst_3094389156_154567808(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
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
					clone.hasEscapingUseContext = Rebox_Test_JsonTypedAst_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "hasEscapingUseContext")))
					clone.maxUses = Rebox_Test_JsonTypedAst_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "maxUses")))
					return clone
				}()
	return out
}

func Rebox_Test_JsonTypedAst_3094389156_2458673413(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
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
					clone.bindingUsage = Rebox_Test_JsonTypedAst_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "bindingUsage")))
					clone.variableUse = Rebox_Test_JsonTypedAst_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "variableUse")))
					return clone
				}()
	return out
}

func Rebox_Test_JsonTypedAst_3094389156_4260533713(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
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
					clone.lastLocalUse = Rebox_Test_JsonTypedAst_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "lastLocalUse")))
					return clone
				}()
	return out
}

func Rebox_Test_JsonTypedAst_3094389156_742090555(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[string] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[string]{}
		out.V0 = in.V0.StrVal()
	return out
}

func Rebox_Test_JsonTypedAst_3103076375_138441832(in *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
		out.V1 = in.V1
	return out
}

func Rebox_Test_JsonTypedAst_3448941449_1854430756(in *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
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
}]) *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Test_JsonTypedAst_4260533713_3094389156(in *Constructor_Data_Maybe_Just[struct{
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
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_9, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_6, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_1044698560_3094389156(orig.lastLocalUse))})
				}()
	return out
}

func Rebox_Test_JsonTypedAst_572372382_883869363(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
					clone.sourceUsage = Rebox_Test_JsonTypedAst_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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

func Rebox_Test_JsonTypedAst_797369175_138441832(in *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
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

func Rebox_Test_JsonTypedAst_883869363_572372382(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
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
				return gopurs_runtime.RecordShape4(GopursRecordKeys_546573745f4a736f6e5479706564417374_7, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Test_JsonTypedAst_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_546573745f4a736f6e5479706564417374_3, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f4a736f6e5479706564417374_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()
		out.V1 = in.V1
		out.V2 = in.V2
	return out
}

func Get_Test_JsonTypedAst_drive() gopurs_runtime.Value {
	return _Gopurs_Test_JsonTypedAst_Drive
}

var GopursRecordKeys_546573745f4a736f6e5479706564417374_0 = gopurs_runtime.InternRecordKeys4("methods", "name", "superclasses", "vars")

var GopursRecordKeys_546573745f4a736f6e5479706564417374_1 = gopurs_runtime.InternRecordKeys3("constructors", "name", "vars")

var GopursRecordKeys_546573745f4a736f6e5479706564417374_2 = gopurs_runtime.InternRecordKeys2("fields", "name")

var GopursRecordKeys_546573745f4a736f6e5479706564417374_3 = gopurs_runtime.InternRecordKeys3("end", "path", "start")

var GopursRecordKeys_546573745f4a736f6e5479706564417374_4 = gopurs_runtime.InternRecordKeys2("column", "line")

var GopursRecordKeys_546573745f4a736f6e5479706564417374_5 = gopurs_runtime.InternRecordKeys3("binding", "hasEscapingUseContext", "maxUses")

var GopursRecordKeys_546573745f4a736f6e5479706564417374_6 = gopurs_runtime.InternRecordKeys2("bindingId", "moduleName")

var GopursRecordKeys_546573745f4a736f6e5479706564417374_7 = gopurs_runtime.InternRecordKeys4("meta", "sourceUsage", "span", "type")

var GopursRecordKeys_546573745f4a736f6e5479706564417374_8 = gopurs_runtime.InternRecordKeys2("bindingUsage", "variableUse")

var GopursRecordKeys_546573745f4a736f6e5479706564417374_9 = gopurs_runtime.InternRecordKeys2("binding", "lastLocalUse")
