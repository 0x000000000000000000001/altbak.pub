package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Lens_Fold_Partial_unwrap gopurs_runtime.Value
var once_Data_Lens_Fold_Partial_unwrap sync.Once
func Get_Data_Lens_Fold_Partial_unwrap() gopurs_runtime.Value {
	once_Data_Lens_Fold_Partial_unwrap.Do(func() {
		cache_Data_Lens_Fold_Partial_unwrap = Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}))
	})
	return cache_Data_Lens_Fold_Partial_unwrap
}

var cache_Data_Lens_Fold_Partial_unsafeView gopurs_runtime.Value
var once_Data_Lens_Fold_Partial_unsafeView sync.Once
func Get_Data_Lens_Fold_Partial_unsafeView() gopurs_runtime.Value {
	once_Data_Lens_Fold_Partial_unsafeView.Do(func() {
		cache_Data_Lens_Fold_Partial_unsafeView = gopurs_runtime.Func3(func(_dollar___unused_0_box gopurs_runtime.Value, s_1_box gopurs_runtime.Value, l_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Fold_Partial_unsafeView(_dollar___unused_0_box, s_1_box, l_2_box)
})
	})
	return cache_Data_Lens_Fold_Partial_unsafeView
}

var cache_Data_Lens_Fold_Partial_unsafeIndexedFold gopurs_runtime.Value
var once_Data_Lens_Fold_Partial_unsafeIndexedFold sync.Once
func Get_Data_Lens_Fold_Partial_unsafeIndexedFold() gopurs_runtime.Value {
	once_Data_Lens_Fold_Partial_unsafeIndexedFold.Do(func() {
		cache_Data_Lens_Fold_Partial_unsafeIndexedFold = gopurs_runtime.Func3(func(_dollar___unused_0_box gopurs_runtime.Value, s_1_box gopurs_runtime.Value, l_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Lens_Fold_Partial_unsafeIndexedFold(_dollar___unused_0_box, s_1_box, l_2_box)
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
})
	})
	return cache_Data_Lens_Fold_Partial_unsafeIndexedFold
}

func Call_Data_Lens_Fold_Partial_unsafeView(_dollar___unused_0 gopurs_runtime.Value, s_1 gopurs_runtime.Value, l_2 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Maybe_maybe_prime_(gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("unsafeView: Empty fold", 22))
}), gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
return x_3
}), gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(Call_Data_Lens_Fold_preview(l_2), s_1)))
}

func Call_Data_Lens_Fold_Partial_unsafeIndexedFold(_dollar___unused_0 gopurs_runtime.Value, s_1 gopurs_runtime.Value, l_2 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value} {
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value} {
				_v := Call_Data_Maybe_maybe_prime_(gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("unsafeIndexedFold: empty Fold", 29))
}), gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
return x_3
}), gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{})), gopurs_runtime.Apply(Call_Data_Lens_Fold_ifoldMapOf(l_2, gopurs_runtime.Func2(func(i_3 gopurs_runtime.Value, a_4 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, i_3, a_4}))}, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})), s_1))))
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{V0: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1}
			}()
}


