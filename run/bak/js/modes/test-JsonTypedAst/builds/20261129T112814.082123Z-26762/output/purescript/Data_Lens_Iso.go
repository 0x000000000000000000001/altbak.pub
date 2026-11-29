package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Lens_Iso_identity gopurs_runtime.Value
var once_Data_Lens_Iso_identity sync.Once
func Get_Data_Lens_Iso_identity() gopurs_runtime.Value {
	once_Data_Lens_Iso_identity.Do(func() {
		cache_Data_Lens_Iso_identity = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_identity(x_0_box)
})
	})
	return cache_Data_Lens_Iso_identity
}

var cache_Data_Lens_Iso_identity1 gopurs_runtime.Value
var once_Data_Lens_Iso_identity1 sync.Once
func Get_Data_Lens_Iso_identity1() gopurs_runtime.Value {
	once_Data_Lens_Iso_identity1.Do(func() {
		cache_Data_Lens_Iso_identity1 = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_identity1(x_0_box)
})
	})
	return cache_Data_Lens_Iso_identity1
}

var cache_Data_Lens_Iso_compose gopurs_runtime.Value
var once_Data_Lens_Iso_compose sync.Once
func Get_Data_Lens_Iso_compose() gopurs_runtime.Value {
	once_Data_Lens_Iso_compose.Do(func() {
		cache_Data_Lens_Iso_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Iso_compose
}

var cache_Data_Lens_Iso_compose1 gopurs_runtime.Value
var once_Data_Lens_Iso_compose1 sync.Once
func Get_Data_Lens_Iso_compose1() gopurs_runtime.Value {
	once_Data_Lens_Iso_compose1.Do(func() {
		cache_Data_Lens_Iso_compose1 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Iso_compose1
}

var cache_Data_Lens_Iso_unwrap gopurs_runtime.Value
var once_Data_Lens_Iso_unwrap sync.Once
func Get_Data_Lens_Iso_unwrap() gopurs_runtime.Value {
	once_Data_Lens_Iso_unwrap.Do(func() {
		cache_Data_Lens_Iso_unwrap = Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
	})
	return cache_Data_Lens_Iso_unwrap
}

var cache_Data_Lens_Iso_identity2 gopurs_runtime.Value
var once_Data_Lens_Iso_identity2 sync.Once
func Get_Data_Lens_Iso_identity2() gopurs_runtime.Value {
	once_Data_Lens_Iso_identity2.Do(func() {
		cache_Data_Lens_Iso_identity2 = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_identity2(x_0_box)
})
	})
	return cache_Data_Lens_Iso_identity2
}

var cache_Data_Lens_Iso_coerce gopurs_runtime.Value
var once_Data_Lens_Iso_coerce sync.Once
func Get_Data_Lens_Iso_coerce() gopurs_runtime.Value {
	once_Data_Lens_Iso_coerce.Do(func() {
		cache_Data_Lens_Iso_coerce = Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
	})
	return cache_Data_Lens_Iso_coerce
}

var cache_Data_Lens_Iso_coerce1 gopurs_runtime.Value
var once_Data_Lens_Iso_coerce1 sync.Once
func Get_Data_Lens_Iso_coerce1() gopurs_runtime.Value {
	once_Data_Lens_Iso_coerce1.Do(func() {
		cache_Data_Lens_Iso_coerce1 = Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
	})
	return cache_Data_Lens_Iso_coerce1
}

var cache_Data_Lens_Iso_withIso gopurs_runtime.Value
var once_Data_Lens_Iso_withIso sync.Once
func Get_Data_Lens_Iso_withIso() gopurs_runtime.Value {
	once_Data_Lens_Iso_withIso.Do(func() {
		cache_Data_Lens_Iso_withIso = gopurs_runtime.Func2(func(l_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_withIso(l_0_box, f_1_box)
})
	})
	return cache_Data_Lens_Iso_withIso
}

var cache_Data_Lens_Iso_under gopurs_runtime.Value
var once_Data_Lens_Iso_under sync.Once
func Get_Data_Lens_Iso_under() gopurs_runtime.Value {
	once_Data_Lens_Iso_under.Do(func() {
		cache_Data_Lens_Iso_under = gopurs_runtime.Func(func(l_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_under(l_0_box)
})
	})
	return cache_Data_Lens_Iso_under
}

var cache_Data_Lens_Iso_re gopurs_runtime.Value
var once_Data_Lens_Iso_re sync.Once
func Get_Data_Lens_Iso_re() gopurs_runtime.Value {
	once_Data_Lens_Iso_re.Do(func() {
		cache_Data_Lens_Iso_re = gopurs_runtime.Func(func(t_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_re(t_0_box)
})
	})
	return cache_Data_Lens_Iso_re
}

var cache_Data_Lens_Iso_iso gopurs_runtime.Value
var once_Data_Lens_Iso_iso sync.Once
func Get_Data_Lens_Iso_iso() gopurs_runtime.Value {
	once_Data_Lens_Iso_iso.Do(func() {
		cache_Data_Lens_Iso_iso = gopurs_runtime.Func4(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, dictProfunctor_2_box gopurs_runtime.Value, pab_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_iso(f_0_box, g_1_box, dictProfunctor_2_box, pab_3_box)
})
	})
	return cache_Data_Lens_Iso_iso
}

var cache_Data_Lens_Iso_mapping gopurs_runtime.Value
var once_Data_Lens_Iso_mapping sync.Once
func Get_Data_Lens_Iso_mapping() gopurs_runtime.Value {
	once_Data_Lens_Iso_mapping.Do(func() {
		cache_Data_Lens_Iso_mapping = gopurs_runtime.Func4(func(dictFunctor_0_box gopurs_runtime.Value, dictFunctor1_1_box gopurs_runtime.Value, l_2_box gopurs_runtime.Value, dictProfunctor_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_mapping(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor1_1_box), l_2_box, dictProfunctor_3_box)
})
	})
	return cache_Data_Lens_Iso_mapping
}

var cache_Data_Lens_Iso_non gopurs_runtime.Value
var once_Data_Lens_Iso_non sync.Once
func Get_Data_Lens_Iso_non() gopurs_runtime.Value {
	once_Data_Lens_Iso_non.Do(func() {
		cache_Data_Lens_Iso_non = gopurs_runtime.Func4(func(dictEq_0_box gopurs_runtime.Value, def_1_box gopurs_runtime.Value, dictProfunctor_2_box gopurs_runtime.Value, pab_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_non(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box), def_1_box, dictProfunctor_2_box, pab_3_box)
})
	})
	return cache_Data_Lens_Iso_non
}

var cache_Data_Lens_Iso_uncurried gopurs_runtime.Value
var once_Data_Lens_Iso_uncurried sync.Once
func Get_Data_Lens_Iso_uncurried() gopurs_runtime.Value {
	once_Data_Lens_Iso_uncurried.Do(func() {
		cache_Data_Lens_Iso_uncurried = gopurs_runtime.Func2(func(dictProfunctor_0_box gopurs_runtime.Value, pab_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_uncurried(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0_box), pab_1_box)
})
	})
	return cache_Data_Lens_Iso_uncurried
}

var cache_Data_Lens_Iso_flipped gopurs_runtime.Value
var once_Data_Lens_Iso_flipped sync.Once
func Get_Data_Lens_Iso_flipped() gopurs_runtime.Value {
	once_Data_Lens_Iso_flipped.Do(func() {
		cache_Data_Lens_Iso_flipped = gopurs_runtime.Func2(func(dictProfunctor_0_box gopurs_runtime.Value, pab_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_flipped(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0_box), pab_1_box)
})
	})
	return cache_Data_Lens_Iso_flipped
}

var cache_Data_Lens_Iso_dimapping gopurs_runtime.Value
var once_Data_Lens_Iso_dimapping sync.Once
func Get_Data_Lens_Iso_dimapping() gopurs_runtime.Value {
	once_Data_Lens_Iso_dimapping.Do(func() {
		cache_Data_Lens_Iso_dimapping = gopurs_runtime.Func5(func(dictProfunctor_0_box gopurs_runtime.Value, dictProfunctor1_1_box gopurs_runtime.Value, f_2_box gopurs_runtime.Value, g_3_box gopurs_runtime.Value, dictProfunctor2_4_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_dimapping(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor1_1_box), f_2_box, g_3_box, dictProfunctor2_4_box)
})
	})
	return cache_Data_Lens_Iso_dimapping
}

var cache_Data_Lens_Iso_curried gopurs_runtime.Value
var once_Data_Lens_Iso_curried sync.Once
func Get_Data_Lens_Iso_curried() gopurs_runtime.Value {
	once_Data_Lens_Iso_curried.Do(func() {
		cache_Data_Lens_Iso_curried = gopurs_runtime.Func2(func(dictProfunctor_0_box gopurs_runtime.Value, pab_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_curried(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0_box), pab_1_box)
})
	})
	return cache_Data_Lens_Iso_curried
}

var cache_Data_Lens_Iso_coerced gopurs_runtime.Value
var once_Data_Lens_Iso_coerced sync.Once
func Get_Data_Lens_Iso_coerced() gopurs_runtime.Value {
	once_Data_Lens_Iso_coerced.Do(func() {
		cache_Data_Lens_Iso_coerced = gopurs_runtime.Func3(func(_dollar___unused_0_box gopurs_runtime.Value, _dollar___unused_1_box gopurs_runtime.Value, dictProfunctor_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_coerced(_dollar___unused_0_box, _dollar___unused_1_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_2_box))
})
	})
	return cache_Data_Lens_Iso_coerced
}

var cache_Data_Lens_Iso_cloneIso gopurs_runtime.Value
var once_Data_Lens_Iso_cloneIso sync.Once
func Get_Data_Lens_Iso_cloneIso() gopurs_runtime.Value {
	once_Data_Lens_Iso_cloneIso.Do(func() {
		cache_Data_Lens_Iso_cloneIso = gopurs_runtime.Func2(func(l_0_box gopurs_runtime.Value, dictProfunctor_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_cloneIso(l_0_box, dictProfunctor_1_box)
})
	})
	return cache_Data_Lens_Iso_cloneIso
}

var cache_Data_Lens_Iso_auf gopurs_runtime.Value
var once_Data_Lens_Iso_auf sync.Once
func Get_Data_Lens_Iso_auf() gopurs_runtime.Value {
	once_Data_Lens_Iso_auf.Do(func() {
		cache_Data_Lens_Iso_auf = gopurs_runtime.Func2(func(dictProfunctor_0_box gopurs_runtime.Value, l_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_auf(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0_box), l_1_box)
})
	})
	return cache_Data_Lens_Iso_auf
}

var cache_Data_Lens_Iso_au gopurs_runtime.Value
var once_Data_Lens_Iso_au sync.Once
func Get_Data_Lens_Iso_au() gopurs_runtime.Value {
	once_Data_Lens_Iso_au.Do(func() {
		cache_Data_Lens_Iso_au = gopurs_runtime.Func(func(l_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Iso_au(l_0_box)
})
	})
	return cache_Data_Lens_Iso_au
}

func Call_Data_Lens_Iso_identity(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Lens_Iso_identity1(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Lens_Iso_identity2(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Lens_Iso_withIso(l_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_2_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Exchange","Exchange"] [(TypeVar a$scope7), (TypeVar b$scope8), (TypeVar s$scope5), (TypeVar t$scope6)])
v_2_0 := gopurs_runtime.Apply(l_0, gopurs_runtime.Value{Type: 9, IntVal: 828039689, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
}), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
})}))})
_ = v_2_0
return gopurs_runtime.Apply2(f_1, (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0, (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V1)
}

func Call_Data_Lens_Iso_under(l_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_1_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Exchange","Exchange"] [(TypeVar a$scope7), (TypeVar b$scope8), (TypeVar s$scope20), (TypeVar t$scope6)])
v_1_0 := gopurs_runtime.Apply(l_0, gopurs_runtime.Value{Type: 9, IntVal: 828039689, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_1
}), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_1
})}))})
_ = v_1_0
// TAST (Let): __local_var_2_1 shape=Other bindingType=(Func [(TypeVar s$scope20)] (TypeVar a$scope7))
__local_var_2_1 := (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V0
_ = __local_var_2_1
// TAST (Let): __local_var_3_2 shape=Other bindingType=(Func [(TypeVar b$scope8)] (TypeVar t$scope6))
__local_var_3_2 := (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V1
_ = __local_var_3_2
return gopurs_runtime.Func(func(ts_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), __local_var_2_1, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), ts_4, __local_var_3_2))
})
}

func Call_Data_Lens_Iso_re(t_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_Safe_Coerce_coerce(gopurs_runtime.Value{}), gopurs_runtime.Apply(t_0, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_1
})))
}

func Call_Data_Lens_Iso_iso(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, dictProfunctor_2 gopurs_runtime.Value, pab_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictProfunctor_2, "dimap"), f_0, g_1, pab_3)
}

func Call_Data_Lens_Iso_mapping(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], dictFunctor1_1 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], l_2 gopurs_runtime.Value, dictProfunctor_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_4_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Exchange","Exchange"] [(TypeVar a$scope7), (TypeVar b$scope8), (TypeVar s$scope59), (TypeVar t$scope6)])
v_4_0 := gopurs_runtime.Apply(l_2, gopurs_runtime.Value{Type: 9, IntVal: 828039689, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
return x_4
}), gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
return x_4
})}))})
_ = v_4_0
// TAST (Let): __local_var_5_1 shape=App(Other) bindingType=(Func [(TypeApp (TypeVar f$scope63) [(TypeVar a)])] (TypeApp (TypeVar f$scope63) [(TypeVar b)]))
__local_var_5_1 := gopurs_runtime.Apply(dictFunctor_0.V0, (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_4_0.UnsafePtr).V0)
_ = __local_var_5_1
// TAST (Let): __local_var_6_2 shape=App(Other) bindingType=(Func [(TypeApp (TypeVar g$scope64) [(TypeVar b$scope62)])] (TypeApp (TypeVar g$scope64) [(TypeVar t$scope60)]))
__local_var_6_2 := gopurs_runtime.Apply(dictFunctor1_1.V0, (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_4_0.UnsafePtr).V1)
_ = __local_var_6_2
return gopurs_runtime.Func(func(pab_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictProfunctor_3, "dimap"), __local_var_5_1, __local_var_6_2, pab_8)
})
}

func Call_Data_Lens_Iso_non(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], def_1 gopurs_runtime.Value, dictProfunctor_2 gopurs_runtime.Value, pab_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictProfunctor_2, "dimap"), gopurs_runtime.Func(func(v2_4 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v2_4.Type == 9 && v2_4.IntVal == 930809136 && v2_4.UnsafePtr == nil) {
__t0 = def_1
goto end_branch_0
} else {

}
}
{
if (v2_4.Type == 9 && v2_4.IntVal == 930809136 && v2_4.UnsafePtr != nil) {
__t0 = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v2_4.UnsafePtr).V0
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}), gopurs_runtime.Func(func(a_4 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (gopurs_runtime.Apply2(dictEq_0.V0, a_4, def_1).IntVal) != (0) {
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{a_4, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
}
end_branch_1:
return __t1
}), pab_3)
}

func Call_Data_Lens_Iso_uncurried(dictProfunctor_0 *Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value], pab_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(dictProfunctor_0.V0, Get_Data_Tuple_uncurry(), Get_Data_Tuple_curry(), pab_1)
}

func Call_Data_Lens_Iso_flipped(dictProfunctor_0 *Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value], pab_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(dictProfunctor_0.V0, Get_Data_Function_flip(), Get_Data_Function_flip(), pab_1)
}

func Call_Data_Lens_Iso_dimapping(dictProfunctor_0 *Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value], dictProfunctor1_1 *Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value], f_2 gopurs_runtime.Value, g_3 gopurs_runtime.Value, dictProfunctor2_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_5_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Exchange","Exchange"] [(TypeVar a$scope7), (TypeVar b$scope8), (TypeVar s$scope111), (TypeVar t$scope6)])
v_5_0 := gopurs_runtime.Apply(f_2, gopurs_runtime.Value{Type: 9, IntVal: 828039689, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
return x_5
}), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
return x_5
})}))})
_ = v_5_0
// TAST (Let): v_6_1 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Exchange","Exchange"] [(TypeVar a$scope7), (TypeVar b$scope8), (TypeVar ss$scope112), (TypeVar t$scope6)])
v_6_1 := gopurs_runtime.Apply(g_3, gopurs_runtime.Value{Type: 9, IntVal: 828039689, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
return x_6
}), gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
return x_6
})}))})
_ = v_6_1
// TAST (Let): __local_var_7_2 shape=App(Other) bindingType=(Func [(TypeApp (TypeVar p$scope119) [(TypeVar b), (TypeVar c)])] (TypeApp (TypeVar p$scope119) [(TypeVar a), (TypeVar d)]))
__local_var_7_2 := gopurs_runtime.Apply2(dictProfunctor_0.V0, (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_0.UnsafePtr).V0, (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_6_1.UnsafePtr).V0)
_ = __local_var_7_2
// TAST (Let): __local_var_8_3 shape=App(Other) bindingType=(Func [(TypeApp (TypeVar q$scope120) [(TypeVar t$scope113), (TypeVar bb$scope118)])] (TypeApp (TypeVar q$scope120) [(TypeVar b$scope117), (TypeVar tt$scope114)]))
__local_var_8_3 := gopurs_runtime.Apply2(dictProfunctor1_1.V0, (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_0.UnsafePtr).V1, (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_6_1.UnsafePtr).V1)
_ = __local_var_8_3
return gopurs_runtime.Func(func(pab_10 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictProfunctor2_4, "dimap"), __local_var_7_2, __local_var_8_3, pab_10)
})
}

func Call_Data_Lens_Iso_curried(dictProfunctor_0 *Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value], pab_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(dictProfunctor_0.V0, Get_Data_Tuple_curry(), Get_Data_Tuple_uncurry(), pab_1)
}

func Call_Data_Lens_Iso_coerced(_dollar___unused_0 gopurs_runtime.Value, _dollar___unused_1 gopurs_runtime.Value, dictProfunctor_2 *Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): __local_var_3_0 shape=App(Var) bindingType=Any
__local_var_3_0 := Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
_ = __local_var_3_0
// TAST (Let): __local_var_4_1 shape=App(Var) bindingType=(Func [(TypeVar b$scope144)] (TypeVar t$scope142))
__local_var_4_1 := Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
_ = __local_var_4_1
return gopurs_runtime.Func(func(pab_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(dictProfunctor_2.V0, __local_var_3_0, __local_var_4_1, pab_5)
})
}

func Call_Data_Lens_Iso_cloneIso(l_0 gopurs_runtime.Value, dictProfunctor_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_2_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Exchange","Exchange"] [(TypeVar a$scope7), (TypeVar b$scope8), (TypeVar s$scope151), (TypeVar t$scope6)])
v_2_0 := gopurs_runtime.Apply(l_0, gopurs_runtime.Value{Type: 9, IntVal: 828039689, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
}), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
})}))})
_ = v_2_0
// TAST (Let): __local_var_3_1 shape=Other bindingType=(Func [(TypeVar s$scope151)] (TypeVar a$scope7))
__local_var_3_1 := (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0
_ = __local_var_3_1
// TAST (Let): __local_var_4_2 shape=Other bindingType=(Func [(TypeVar b$scope8)] (TypeVar t$scope6))
__local_var_4_2 := (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V1
_ = __local_var_4_2
return gopurs_runtime.Func(func(p_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.Func2(func(dictProfunctor_6 gopurs_runtime.Value, pab_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictProfunctor_6, "dimap"), __local_var_3_1, __local_var_4_2, pab_7)
}), dictProfunctor_1, p_5)
})
}

func Call_Data_Lens_Iso_auf(dictProfunctor_0 *Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value], l_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_2_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Exchange","Exchange"] [(TypeVar a$scope7), (TypeVar b$scope8), (TypeVar s$scope163), (TypeVar t$scope6)])
v_2_0 := gopurs_runtime.Apply(l_1, gopurs_runtime.Value{Type: 9, IntVal: 828039689, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
}), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
})}))})
_ = v_2_0
// TAST (Let): __local_var_3_1 shape=Other bindingType=(Func [(TypeVar s$scope163)] (TypeVar a$scope7))
__local_var_3_1 := (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0
_ = __local_var_3_1
return gopurs_runtime.Func3(func(f_4 gopurs_runtime.Value, g_5 gopurs_runtime.Value, e_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply((*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V1, gopurs_runtime.Apply2(f_4, gopurs_runtime.Apply3(dictProfunctor_0.V0, gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
return x_7
}), __local_var_3_1, g_5), e_6))
})
}

func Call_Data_Lens_Iso_au(l_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_1_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Exchange","Exchange"] [(TypeVar a$scope7), (TypeVar b$scope8), (TypeVar s$scope175), (TypeVar t$scope6)])
v_1_0 := gopurs_runtime.Apply(l_0, gopurs_runtime.Value{Type: 9, IntVal: 828039689, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_1
}), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_1
})}))})
_ = v_1_0
// TAST (Let): __local_var_2_1 shape=Other bindingType=(Func [(TypeVar b$scope8)] (TypeVar t$scope6))
__local_var_2_1 := (*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V1
_ = __local_var_2_1
return gopurs_runtime.Func2(func(f_3 gopurs_runtime.Value, e_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply((*Constructor_Data_Lens_Internal_Exchange_Exchange[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V0, gopurs_runtime.Apply2(f_3, __local_var_2_1, e_4))
})
}


