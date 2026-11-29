package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Lens_AffineTraversal_identity gopurs_runtime.Value
var once_Data_Lens_AffineTraversal_identity sync.Once
func Get_Data_Lens_AffineTraversal_identity() gopurs_runtime.Value {
	once_Data_Lens_AffineTraversal_identity.Do(func() {
		cache_Data_Lens_AffineTraversal_identity = Call_Control_Category_identity(gopurs_runtime.Value{Type: 9, IntVal: 784524589, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Category_Category[gopurs_runtime.Value]](Get_Control_Category_categoryFn()))})
	})
	return cache_Data_Lens_AffineTraversal_identity
}

var cache_Data_Lens_AffineTraversal_identity1 gopurs_runtime.Value
var once_Data_Lens_AffineTraversal_identity1 sync.Once
func Get_Data_Lens_AffineTraversal_identity1() gopurs_runtime.Value {
	once_Data_Lens_AffineTraversal_identity1.Do(func() {
		cache_Data_Lens_AffineTraversal_identity1 = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_AffineTraversal_identity1(x_0_box)
})
	})
	return cache_Data_Lens_AffineTraversal_identity1
}

var cache_Data_Lens_AffineTraversal_fanout gopurs_runtime.Value
var once_Data_Lens_AffineTraversal_fanout sync.Once
func Get_Data_Lens_AffineTraversal_fanout() gopurs_runtime.Value {
	once_Data_Lens_AffineTraversal_fanout.Do(func() {
		cache_Data_Lens_AffineTraversal_fanout = gopurs_runtime.Apply(Call_Data_Profunctor_Strong_fanout(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Value{Type: 9, IntVal: 1323482783, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Strong_Strong[gopurs_runtime.Value]](Get_Data_Profunctor_Strong_strongFn()))})
	})
	return cache_Data_Lens_AffineTraversal_fanout
}

var cache_Data_Lens_AffineTraversal_withAffineTraversal gopurs_runtime.Value
var once_Data_Lens_AffineTraversal_withAffineTraversal sync.Once
func Get_Data_Lens_AffineTraversal_withAffineTraversal() gopurs_runtime.Value {
	once_Data_Lens_AffineTraversal_withAffineTraversal.Do(func() {
		cache_Data_Lens_AffineTraversal_withAffineTraversal = gopurs_runtime.Func2(func(l_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_AffineTraversal_withAffineTraversal(l_0_box, f_1_box)
})
	})
	return cache_Data_Lens_AffineTraversal_withAffineTraversal
}

var cache_Data_Lens_AffineTraversal_affineTraversal_prime_ gopurs_runtime.Value
var once_Data_Lens_AffineTraversal_affineTraversal_prime_ sync.Once
func Get_Data_Lens_AffineTraversal_affineTraversal_prime_() gopurs_runtime.Value {
	once_Data_Lens_AffineTraversal_affineTraversal_prime_.Do(func() {
		cache_Data_Lens_AffineTraversal_affineTraversal_prime_ = gopurs_runtime.Func4(func(to_0_box gopurs_runtime.Value, dictStrong_1_box gopurs_runtime.Value, dictChoice_2_box gopurs_runtime.Value, pab_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_AffineTraversal_affineTraversal_prime_(to_0_box, dictStrong_1_box, dictChoice_2_box, pab_3_box)
})
	})
	return cache_Data_Lens_AffineTraversal_affineTraversal_prime_
}

var cache_Data_Lens_AffineTraversal_affineTraversal gopurs_runtime.Value
var once_Data_Lens_AffineTraversal_affineTraversal sync.Once
func Get_Data_Lens_AffineTraversal_affineTraversal() gopurs_runtime.Value {
	once_Data_Lens_AffineTraversal_affineTraversal.Do(func() {
		cache_Data_Lens_AffineTraversal_affineTraversal = gopurs_runtime.Func4(func(set_0_box gopurs_runtime.Value, pre_1_box gopurs_runtime.Value, dictStrong_2_box gopurs_runtime.Value, dictChoice_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_AffineTraversal_affineTraversal(set_0_box, pre_1_box, dictStrong_2_box, dictChoice_3_box)
})
	})
	return cache_Data_Lens_AffineTraversal_affineTraversal
}

var cache_Data_Lens_AffineTraversal_cloneAffineTraversal gopurs_runtime.Value
var once_Data_Lens_AffineTraversal_cloneAffineTraversal sync.Once
func Get_Data_Lens_AffineTraversal_cloneAffineTraversal() gopurs_runtime.Value {
	once_Data_Lens_AffineTraversal_cloneAffineTraversal.Do(func() {
		cache_Data_Lens_AffineTraversal_cloneAffineTraversal = gopurs_runtime.Func3(func(l_0_box gopurs_runtime.Value, dictStrong_1_box gopurs_runtime.Value, dictChoice_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_AffineTraversal_cloneAffineTraversal(l_0_box, dictStrong_1_box, dictChoice_2_box)
})
	})
	return cache_Data_Lens_AffineTraversal_cloneAffineTraversal
}

func Call_Data_Lens_AffineTraversal_identity1(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Lens_AffineTraversal_withAffineTraversal(l_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_1 shape=App(Var) bindingType=Any
__local_var_2_1 := Call_Control_Category_identity(gopurs_runtime.Value{Type: 9, IntVal: 784524589, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Category_Category[gopurs_runtime.Value]](Get_Control_Category_categoryFn()))})
_ = __local_var_2_1
// TAST (Let): v_2_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Stall","Stall"] [(TypeVar a$scope7), (TypeVar b$scope8), (TypeVar s$scope5), (TypeVar t$scope6)])
v_2_0 := gopurs_runtime.Apply(l_0, gopurs_runtime.Value{Type: 9, IntVal: 2947225673, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Stall_Stall[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return __local_var_2_1
}), Get_Data_Either_Right()}))})
_ = v_2_0
return gopurs_runtime.Apply2(f_1, (*Constructor_Data_Lens_Internal_Stall_Stall[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0, (*Constructor_Data_Lens_Internal_Stall_Stall[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V1)
}

func Call_Data_Lens_AffineTraversal_affineTraversal_prime_(to_0 gopurs_runtime.Value, dictStrong_1 gopurs_runtime.Value, dictChoice_2 gopurs_runtime.Value, pab_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictChoice_2, "Profunctor0"), gopurs_runtime.Value{}), "dimap"), to_0, gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
var __t2 gopurs_runtime.Value
{
var __t_tag_0 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V1
_ = __t_tag_0
if (__t_tag_0.Type == 9 && __t_tag_0.IntVal == 3711209382) {
__t2 = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V1.UnsafePtr).V0
goto end_branch_2
} else {

}
}
{
var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V1
_ = __t_tag_1
if (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 2465973597) {
__t2 = gopurs_runtime.Apply((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V1.UnsafePtr).V0)
goto end_branch_2
} else {

}
}
{
__t2 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictStrong_1, "second"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictChoice_2, "right"), pab_3)))
}

func Call_Data_Lens_AffineTraversal_affineTraversal(set_0 gopurs_runtime.Value, pre_1 gopurs_runtime.Value, dictStrong_2 gopurs_runtime.Value, dictChoice_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_4_0 shape=App(Var) bindingType=Any
__local_var_4_0 := gopurs_runtime.Apply3(Call_Data_Profunctor_Strong_fanout(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Value{Type: 9, IntVal: 1323482783, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Strong_Strong[gopurs_runtime.Value]](Get_Data_Profunctor_Strong_strongFn()))}, set_0, pre_1)
_ = __local_var_4_0
return gopurs_runtime.Func(func(pab_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictChoice_3, "Profunctor0"), gopurs_runtime.Value{}), "dimap"), __local_var_4_0, gopurs_runtime.Func(func(v_6 gopurs_runtime.Value) gopurs_runtime.Value {
var __t3 gopurs_runtime.Value
{
var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V1
_ = __t_tag_1
if (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 3711209382) {
__t3 = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V1.UnsafePtr).V0
goto end_branch_3
} else {

}
}
{
var __t_tag_2 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V1
_ = __t_tag_2
if (__t_tag_2.Type == 9 && __t_tag_2.IntVal == 2465973597) {
__t3 = gopurs_runtime.Apply((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V1.UnsafePtr).V0)
goto end_branch_3
} else {

}
}
{
__t3 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictStrong_2, "second"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictChoice_3, "right"), pab_5)))
})
}

func Call_Data_Lens_AffineTraversal_cloneAffineTraversal(l_0 gopurs_runtime.Value, dictStrong_1 gopurs_runtime.Value, dictChoice_2 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_AffineTraversal_withAffineTraversal(l_0, gopurs_runtime.Func3(func(x_3 gopurs_runtime.Value, y_4 gopurs_runtime.Value, p_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_Data_Lens_AffineTraversal_affineTraversal(x_3, y_4, dictStrong_1, dictChoice_2), p_5)
}))
}


