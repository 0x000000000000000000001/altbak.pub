package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Lens_Prism_Maybe__Nothing gopurs_runtime.Value
var once_Data_Lens_Prism_Maybe__Nothing sync.Once
func Get_Data_Lens_Prism_Maybe__Nothing() gopurs_runtime.Value {
	once_Data_Lens_Prism_Maybe__Nothing.Do(func() {
		cache_Data_Lens_Prism_Maybe__Nothing = gopurs_runtime.Func(func(dictChoice_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Prism_Maybe__Nothing(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Choice_Choice[gopurs_runtime.Value]](dictChoice_0_box))
})
	})
	return cache_Data_Lens_Prism_Maybe__Nothing
}

var cache_Data_Lens_Prism_Maybe__Just gopurs_runtime.Value
var once_Data_Lens_Prism_Maybe__Just sync.Once
func Get_Data_Lens_Prism_Maybe__Just() gopurs_runtime.Value {
	once_Data_Lens_Prism_Maybe__Just.Do(func() {
		cache_Data_Lens_Prism_Maybe__Just = gopurs_runtime.Func(func(dictChoice_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Prism_Maybe__Just(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Choice_Choice[gopurs_runtime.Value]](dictChoice_0_box))
})
	})
	return cache_Data_Lens_Prism_Maybe__Just
}

func Call_Data_Lens_Prism_Maybe__Nothing(dictChoice_0 *Constructor_Data_Profunctor_Choice_Choice[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Profunctor0_1_0 shape=App(Other) bindingType=(ADT ["Data","Profunctor","Profunctor"] [(TypeVar p$scope37)])
Profunctor0_1_0 := gopurs_runtime.Apply(dictChoice_0.V0, gopurs_runtime.Value{})
_ = Profunctor0_1_0
return gopurs_runtime.Func(func(pab_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(Profunctor0_1_0, "dimap"), gopurs_runtime.Func(func(v2_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (v2_3.Type == 9 && v2_3.IntVal == 930809136 && v2_3.UnsafePtr == nil) {
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Data_Unit_unit()}))}
goto end_branch_1
} else {

}
}
{
if (v2_3.Type == 9 && v2_3.IntVal == 930809136 && v2_3.UnsafePtr != nil) {
__t1 = Call_Data_Function_go__const(func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}(), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v2_3.UnsafePtr).V0)
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}), gopurs_runtime.Func(func(v2_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t2 gopurs_runtime.Value
{
if (v2_3.Type == 9 && v2_3.IntVal == 3711209382) {
__t2 = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_3.UnsafePtr).V0
goto end_branch_2
} else {

}
}
{
if (v2_3.Type == 9 && v2_3.IntVal == 2465973597) {
__t2 = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_3.UnsafePtr).V0
goto end_branch_2
} else {

}
}
{
__t2 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}), gopurs_runtime.Apply(dictChoice_0.V2, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(Profunctor0_1_0, "dimap"), gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
return x_3
}), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}), pab_2)))
})
}

func Call_Data_Lens_Prism_Maybe__Just(dictChoice_0 *Constructor_Data_Profunctor_Choice_Choice[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Profunctor0_1_0 shape=App(Other) bindingType=(ADT ["Data","Profunctor","Profunctor"] [(TypeVar p$scope37)])
Profunctor0_1_0 := gopurs_runtime.Apply(dictChoice_0.V0, gopurs_runtime.Value{})
_ = Profunctor0_1_0
return gopurs_runtime.Func(func(pab_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(Profunctor0_1_0, "dimap"), gopurs_runtime.Func(func(v2_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (v2_3.Type == 9 && v2_3.IntVal == 930809136 && v2_3.UnsafePtr == nil) {
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}}))}
goto end_branch_1
} else {

}
}
{
if (v2_3.Type == 9 && v2_3.IntVal == 930809136 && v2_3.UnsafePtr != nil) {
__t1 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v2_3.UnsafePtr).V0, true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}), gopurs_runtime.Func(func(v2_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t2 gopurs_runtime.Value
{
if (v2_3.Type == 9 && v2_3.IntVal == 3711209382) {
__t2 = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_3.UnsafePtr).V0
goto end_branch_2
} else {

}
}
{
if (v2_3.Type == 9 && v2_3.IntVal == 2465973597) {
__t2 = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_3.UnsafePtr).V0
goto end_branch_2
} else {

}
}
{
__t2 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}), gopurs_runtime.Apply(dictChoice_0.V2, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(Profunctor0_1_0, "dimap"), gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
return x_3
}), Get_Data_Maybe_Just(), pab_2)))
})
}


