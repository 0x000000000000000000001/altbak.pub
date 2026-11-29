package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Lens_Internal_Grating_compose gopurs_runtime.Value
var once_Data_Lens_Internal_Grating_compose sync.Once
func Get_Data_Lens_Internal_Grating_compose() gopurs_runtime.Value {
	once_Data_Lens_Internal_Grating_compose.Do(func() {
		cache_Data_Lens_Internal_Grating_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Internal_Grating_compose
}

var cache_Data_Lens_Internal_Grating_Grating gopurs_runtime.Value
var once_Data_Lens_Internal_Grating_Grating sync.Once
func Get_Data_Lens_Internal_Grating_Grating() gopurs_runtime.Value {
	once_Data_Lens_Internal_Grating_Grating.Do(func() {
		cache_Data_Lens_Internal_Grating_Grating = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Internal_Grating_Grating(x_0_box)
})
	})
	return cache_Data_Lens_Internal_Grating_Grating
}

var cache_Data_Lens_Internal_Grating_profunctorGrating gopurs_runtime.Value
var once_Data_Lens_Internal_Grating_profunctorGrating sync.Once
func Get_Data_Lens_Internal_Grating_profunctorGrating() gopurs_runtime.Value {
	once_Data_Lens_Internal_Grating_profunctorGrating.Do(func() {
		cache_Data_Lens_Internal_Grating_profunctorGrating = gopurs_runtime.Value{Type: 9, IntVal: 2367018778, UnsafePtr: unsafe.Pointer((&Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]{1, gopurs_runtime.Func4(func(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, v_2 gopurs_runtime.Value, d_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(g_1, gopurs_runtime.Apply(v_2, gopurs_runtime.Func(func(k_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(d_3, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), k_4, f_0))
})))
})}))}
	})
	return cache_Data_Lens_Internal_Grating_profunctorGrating
}

var cache_Data_Lens_Internal_Grating_newtypeGrating gopurs_runtime.Value
var once_Data_Lens_Internal_Grating_newtypeGrating sync.Once
func Get_Data_Lens_Internal_Grating_newtypeGrating() gopurs_runtime.Value {
	once_Data_Lens_Internal_Grating_newtypeGrating.Do(func() {
		cache_Data_Lens_Internal_Grating_newtypeGrating = gopurs_runtime.Value{Type: 9, IntVal: 3322196858, UnsafePtr: unsafe.Pointer((&Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{}
})}))}
	})
	return cache_Data_Lens_Internal_Grating_newtypeGrating
}

var cache_Data_Lens_Internal_Grating_closedGrating gopurs_runtime.Value
var once_Data_Lens_Internal_Grating_closedGrating sync.Once
func Get_Data_Lens_Internal_Grating_closedGrating() gopurs_runtime.Value {
	once_Data_Lens_Internal_Grating_closedGrating.Do(func() {
		cache_Data_Lens_Internal_Grating_closedGrating = gopurs_runtime.Value{Type: 9, IntVal: 768764671, UnsafePtr: unsafe.Pointer((&Constructor_Data_Profunctor_Closed_Closed[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Lens_Internal_Grating_profunctorGrating()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Lens_Internal_Grating_profunctorGrating()
}), gopurs_runtime.Func3(func(v_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(v_0, gopurs_runtime.Func(func(k_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_1, gopurs_runtime.Func(func(g_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(k_3, gopurs_runtime.Apply(g_4, x_2))
}))
}))
})}))}
	})
	return cache_Data_Lens_Internal_Grating_closedGrating
}

func Call_Data_Lens_Internal_Grating_Grating(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}


