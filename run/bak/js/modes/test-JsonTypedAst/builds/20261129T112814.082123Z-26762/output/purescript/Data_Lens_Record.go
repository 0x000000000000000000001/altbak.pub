package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Lens_Record_prop gopurs_runtime.Value
var once_Data_Lens_Record_prop sync.Once
func Get_Data_Lens_Record_prop() gopurs_runtime.Value {
	once_Data_Lens_Record_prop.Do(func() {
		cache_Data_Lens_Record_prop = gopurs_runtime.Func6(func(dictIsSymbol_0_box gopurs_runtime.Value, _dollar___unused_1_box gopurs_runtime.Value, _dollar___unused_2_box gopurs_runtime.Value, l_3_box gopurs_runtime.Value, dictStrong_4_box gopurs_runtime.Value, pab_5_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Record_prop(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dictIsSymbol_0_box), _dollar___unused_1_box, _dollar___unused_2_box, uint32(l_3_box.IntVal), dictStrong_4_box, pab_5_box)
})
	})
	return cache_Data_Lens_Record_prop
}

func Call_Data_Lens_Record_prop(dictIsSymbol_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value], _dollar___unused_1 gopurs_runtime.Value, _dollar___unused_2 gopurs_runtime.Value, l_3 uint32, dictStrong_4 gopurs_runtime.Value, pab_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictStrong_4, "Profunctor0"), gopurs_runtime.Value{}), "dimap"), gopurs_runtime.Func(func(s_6 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Apply2(Get_Record_Unsafe_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(dictIsSymbol_0.V0, gopurs_runtime.Value{Type: 9, IntVal: int64(l_3), UnsafePtr: nil})), s_6), gopurs_runtime.Func(func(b_7 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Record_set(dictIsSymbol_0, gopurs_runtime.Value{}, gopurs_runtime.Value{}, l_3, b_7, s_6)
})}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}), gopurs_runtime.Func(func(v_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V0)
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictStrong_4, "first"), pab_5))
}


