package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Data_Lens_Lens_Product_compose gopurs_runtime.Value
var once_Data_Lens_Lens_Product_compose sync.Once
func Get_Data_Lens_Lens_Product_compose() gopurs_runtime.Value {
	once_Data_Lens_Lens_Product_compose.Do(func() {
		cache_Data_Lens_Lens_Product_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Lens_Product_compose
}

var cache_Data_Lens_Lens_Product__Newtype gopurs_runtime.Value
var once_Data_Lens_Lens_Product__Newtype sync.Once
func Get_Data_Lens_Lens_Product__Newtype() gopurs_runtime.Value {
	once_Data_Lens_Lens_Product__Newtype.Do(func() {
		cache_Data_Lens_Lens_Product__Newtype = gopurs_runtime.Apply2(Get_Data_Lens_Iso_Newtype__Newtype(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Data_Lens_Lens_Product__Newtype
}

var cache_Data_Lens_Lens_Product_compose1 gopurs_runtime.Value
var once_Data_Lens_Lens_Product_compose1 sync.Once
func Get_Data_Lens_Lens_Product_compose1() gopurs_runtime.Value {
	once_Data_Lens_Lens_Product_compose1.Do(func() {
		cache_Data_Lens_Lens_Product_compose1 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Lens_Product_compose1
}

var cache_Data_Lens_Lens_Product__2 gopurs_runtime.Value
var once_Data_Lens_Lens_Product__2 sync.Once
func Get_Data_Lens_Lens_Product__2() gopurs_runtime.Value {
	once_Data_Lens_Lens_Product__2.Do(func() {
		cache_Data_Lens_Lens_Product__2 = gopurs_runtime.Func(func(dictStrong_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_Product__2(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Strong_Strong[gopurs_runtime.Value]](dictStrong_0_box))
})
	})
	return cache_Data_Lens_Lens_Product__2
}

var cache_Data_Lens_Lens_Product__1 gopurs_runtime.Value
var once_Data_Lens_Lens_Product__1 sync.Once
func Get_Data_Lens_Lens_Product__1() gopurs_runtime.Value {
	once_Data_Lens_Lens_Product__1.Do(func() {
		cache_Data_Lens_Lens_Product__1 = gopurs_runtime.Func(func(dictStrong_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_Product__1(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Strong_Strong[gopurs_runtime.Value]](dictStrong_0_box))
})
	})
	return cache_Data_Lens_Lens_Product__1
}

func Call_Data_Lens_Lens_Product__2(dictStrong_0 *Constructor_Data_Profunctor_Strong_Strong[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Data_Lens_Iso_Newtype__Newtype(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}), gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}), gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](gopurs_runtime.Apply(dictStrong_0.V0, gopurs_runtime.Value{}))), Call_Data_Lens_Lens_Tuple__2(dictStrong_0))
}

func Call_Data_Lens_Lens_Product__1(dictStrong_0 *Constructor_Data_Profunctor_Strong_Strong[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Data_Lens_Iso_Newtype__Newtype(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}), gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}), gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](gopurs_runtime.Apply(dictStrong_0.V0, gopurs_runtime.Value{}))), Call_Data_Lens_Lens_Tuple__1(dictStrong_0))
}


