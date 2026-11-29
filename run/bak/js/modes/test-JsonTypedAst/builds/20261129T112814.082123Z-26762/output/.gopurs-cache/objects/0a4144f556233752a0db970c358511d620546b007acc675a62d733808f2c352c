package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Lens_Lens_Void_devoid gopurs_runtime.Value
var once_Data_Lens_Lens_Void_devoid sync.Once
func Get_Data_Lens_Lens_Void_devoid() gopurs_runtime.Value {
	once_Data_Lens_Lens_Void_devoid.Do(func() {
		cache_Data_Lens_Lens_Void_devoid = gopurs_runtime.Func2(func(dictStrong_0_box gopurs_runtime.Value, pab_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_Void_devoid(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Strong_Strong[gopurs_runtime.Value]](dictStrong_0_box), pab_1_box)
})
	})
	return cache_Data_Lens_Lens_Void_devoid
}

func Call_Data_Lens_Lens_Void_devoid(dictStrong_0 *Constructor_Data_Profunctor_Strong_Strong[gopurs_runtime.Value], pab_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictStrong_0.V0, gopurs_runtime.Value{}), "dimap"), gopurs_runtime.Func(func(s_2 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{Call_Data_Void_absurd(s_2), gopurs_runtime.Func(func(b_3 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Function_go__const(s_2, b_3)
})}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}), gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V0)
}), gopurs_runtime.Apply(dictStrong_0.V1, pab_1))
}


