package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Data_Lens_Iso_Newtype_coerced gopurs_runtime.Value
var once_Data_Lens_Iso_Newtype_coerced sync.Once
func Get_Data_Lens_Iso_Newtype_coerced() gopurs_runtime.Value {
	once_Data_Lens_Iso_Newtype_coerced.Do(func() {
		cache_Data_Lens_Iso_Newtype_coerced = gopurs_runtime.Apply2(Get_Data_Lens_Iso_coerced(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Data_Lens_Iso_Newtype_coerced
}

var cache_Data_Lens_Iso_Newtype__Newtype gopurs_runtime.Value
var once_Data_Lens_Iso_Newtype__Newtype sync.Once
func Get_Data_Lens_Iso_Newtype__Newtype() gopurs_runtime.Value {
	once_Data_Lens_Iso_Newtype__Newtype.Do(func() {
		cache_Data_Lens_Iso_Newtype__Newtype = gopurs_runtime.Func3(func(_dollar___unused_0_box gopurs_runtime.Value, _dollar___unused_1_box gopurs_runtime.Value, dictProfunctor_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_Newtype__Newtype(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar___unused_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar___unused_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_2_box))
})
	})
	return cache_Data_Lens_Iso_Newtype__Newtype
}

var cache_Data_Lens_Iso_Newtype__Newtype1 gopurs_runtime.Value
var once_Data_Lens_Iso_Newtype__Newtype1 sync.Once
func Get_Data_Lens_Iso_Newtype__Newtype1() gopurs_runtime.Value {
	once_Data_Lens_Iso_Newtype__Newtype1.Do(func() {
		cache_Data_Lens_Iso_Newtype__Newtype1 = gopurs_runtime.Apply2(Get_Data_Lens_Iso_Newtype__Newtype(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Data_Lens_Iso_Newtype__Newtype1
}

var cache_Data_Lens_Iso_Newtype_unto gopurs_runtime.Value
var once_Data_Lens_Iso_Newtype_unto sync.Once
func Get_Data_Lens_Iso_Newtype_unto() gopurs_runtime.Value {
	once_Data_Lens_Iso_Newtype_unto.Do(func() {
		cache_Data_Lens_Iso_Newtype_unto = gopurs_runtime.Func3(func(_dollar___unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, dictProfunctor_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_Newtype_unto(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar___unused_0_box), v_1_box, dictProfunctor_2_box)
})
	})
	return cache_Data_Lens_Iso_Newtype_unto
}

func Call_Data_Lens_Iso_Newtype__Newtype(_dollar___unused_0 *Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value], _dollar___unused_1 *Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value], dictProfunctor_2 *Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]) gopurs_runtime.Value {
return Call_Data_Lens_Iso_coerced(gopurs_runtime.Value{}, gopurs_runtime.Value{}, dictProfunctor_2)
}

func Call_Data_Lens_Iso_Newtype_unto(_dollar___unused_0 *Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value], v_1 gopurs_runtime.Value, dictProfunctor_2 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_Newtype__Newtype(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}), gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}), gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_2))
}


