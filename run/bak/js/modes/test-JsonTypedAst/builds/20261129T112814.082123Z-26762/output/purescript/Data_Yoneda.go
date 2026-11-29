package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Yoneda_identity gopurs_runtime.Value
var once_Data_Yoneda_identity sync.Once
func Get_Data_Yoneda_identity() gopurs_runtime.Value {
	once_Data_Yoneda_identity.Do(func() {
		cache_Data_Yoneda_identity = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_identity(x_0_box)
})
	})
	return cache_Data_Yoneda_identity
}

var cache_Data_Yoneda_go__map gopurs_runtime.Value
var once_Data_Yoneda_go__map sync.Once
func Get_Data_Yoneda_go__map() gopurs_runtime.Value {
	once_Data_Yoneda_go__map.Do(func() {
		cache_Data_Yoneda_go__map = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Data_Yoneda_go__map
}

var cache_Data_Yoneda_compose gopurs_runtime.Value
var once_Data_Yoneda_compose sync.Once
func Get_Data_Yoneda_compose() gopurs_runtime.Value {
	once_Data_Yoneda_compose.Do(func() {
		cache_Data_Yoneda_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Yoneda_compose
}

var cache_Data_Yoneda_compose1 gopurs_runtime.Value
var once_Data_Yoneda_compose1 sync.Once
func Get_Data_Yoneda_compose1() gopurs_runtime.Value {
	once_Data_Yoneda_compose1.Do(func() {
		cache_Data_Yoneda_compose1 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Yoneda_compose1
}

var cache_Data_Yoneda_compose2 gopurs_runtime.Value
var once_Data_Yoneda_compose2 sync.Once
func Get_Data_Yoneda_compose2() gopurs_runtime.Value {
	once_Data_Yoneda_compose2.Do(func() {
		cache_Data_Yoneda_compose2 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Yoneda_compose2
}

var cache_Data_Yoneda_identity1 gopurs_runtime.Value
var once_Data_Yoneda_identity1 sync.Once
func Get_Data_Yoneda_identity1() gopurs_runtime.Value {
	once_Data_Yoneda_identity1.Do(func() {
		cache_Data_Yoneda_identity1 = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_identity1(x_0_box)
})
	})
	return cache_Data_Yoneda_identity1
}

var cache_Data_Yoneda_compose3 gopurs_runtime.Value
var once_Data_Yoneda_compose3 sync.Once
func Get_Data_Yoneda_compose3() gopurs_runtime.Value {
	once_Data_Yoneda_compose3.Do(func() {
		cache_Data_Yoneda_compose3 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Yoneda_compose3
}

var cache_Data_Yoneda_compose4 gopurs_runtime.Value
var once_Data_Yoneda_compose4 sync.Once
func Get_Data_Yoneda_compose4() gopurs_runtime.Value {
	once_Data_Yoneda_compose4.Do(func() {
		cache_Data_Yoneda_compose4 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Yoneda_compose4
}

var cache_Data_Yoneda_identity2 gopurs_runtime.Value
var once_Data_Yoneda_identity2 sync.Once
func Get_Data_Yoneda_identity2() gopurs_runtime.Value {
	once_Data_Yoneda_identity2.Do(func() {
		cache_Data_Yoneda_identity2 = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_identity2(x_0_box)
})
	})
	return cache_Data_Yoneda_identity2
}

var cache_Data_Yoneda_identity3 gopurs_runtime.Value
var once_Data_Yoneda_identity3 sync.Once
func Get_Data_Yoneda_identity3() gopurs_runtime.Value {
	once_Data_Yoneda_identity3.Do(func() {
		cache_Data_Yoneda_identity3 = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_identity3(x_0_box)
})
	})
	return cache_Data_Yoneda_identity3
}

var cache_Data_Yoneda_compose5 gopurs_runtime.Value
var once_Data_Yoneda_compose5 sync.Once
func Get_Data_Yoneda_compose5() gopurs_runtime.Value {
	once_Data_Yoneda_compose5.Do(func() {
		cache_Data_Yoneda_compose5 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Yoneda_compose5
}

var cache_Data_Yoneda_Yoneda gopurs_runtime.Value
var once_Data_Yoneda_Yoneda sync.Once
func Get_Data_Yoneda_Yoneda() gopurs_runtime.Value {
	once_Data_Yoneda_Yoneda.Do(func() {
		cache_Data_Yoneda_Yoneda = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_Yoneda(x_0_box)
})
	})
	return cache_Data_Yoneda_Yoneda
}

var cache_Data_Yoneda_runYoneda gopurs_runtime.Value
var once_Data_Yoneda_runYoneda sync.Once
func Get_Data_Yoneda_runYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_runYoneda.Do(func() {
		cache_Data_Yoneda_runYoneda = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, k_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_runYoneda(v_0_box, k_1_box)
})
	})
	return cache_Data_Yoneda_runYoneda
}

var cache_Data_Yoneda_lowerYoneda gopurs_runtime.Value
var once_Data_Yoneda_lowerYoneda sync.Once
func Get_Data_Yoneda_lowerYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_lowerYoneda.Do(func() {
		cache_Data_Yoneda_lowerYoneda = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_lowerYoneda(v_0_box)
})
	})
	return cache_Data_Yoneda_lowerYoneda
}

var cache_Data_Yoneda_liftYoneda gopurs_runtime.Value
var once_Data_Yoneda_liftYoneda sync.Once
func Get_Data_Yoneda_liftYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_liftYoneda.Do(func() {
		cache_Data_Yoneda_liftYoneda = gopurs_runtime.Func3(func(dictFunctor_0_box gopurs_runtime.Value, m_1_box gopurs_runtime.Value, k_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_liftYoneda(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), m_1_box, k_2_box)
})
	})
	return cache_Data_Yoneda_liftYoneda
}

var cache_Data_Yoneda_monadTransYoneda gopurs_runtime.Value
var once_Data_Yoneda_monadTransYoneda sync.Once
func Get_Data_Yoneda_monadTransYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_monadTransYoneda.Do(func() {
		cache_Data_Yoneda_monadTransYoneda = gopurs_runtime.Value{Type: 9, IntVal: 2835982595, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Trans_Class_MonadTrans[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Yoneda_liftYoneda(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Bind1"), gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))
})}))}
	})
	return cache_Data_Yoneda_monadTransYoneda
}

var cache_Data_Yoneda_hoistYoneda gopurs_runtime.Value
var once_Data_Yoneda_hoistYoneda sync.Once
func Get_Data_Yoneda_hoistYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_hoistYoneda.Do(func() {
		cache_Data_Yoneda_hoistYoneda = gopurs_runtime.Func3(func(nat_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_hoistYoneda(nat_0_box, v_1_box, x_2_box)
})
	})
	return cache_Data_Yoneda_hoistYoneda
}

var cache_Data_Yoneda_functorYoneda gopurs_runtime.Value
var once_Data_Yoneda_functorYoneda sync.Once
func Get_Data_Yoneda_functorYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_functorYoneda.Do(func() {
		cache_Data_Yoneda_functorYoneda = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func3(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value, k_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(m_1, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), k_2, f_0))
})}))}
	})
	return cache_Data_Yoneda_functorYoneda
}

var cache_Data_Yoneda_extendYoneda gopurs_runtime.Value
var once_Data_Yoneda_extendYoneda sync.Once
func Get_Data_Yoneda_extendYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_extendYoneda.Do(func() {
		cache_Data_Yoneda_extendYoneda = gopurs_runtime.Func(func(dictExtend_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_extendYoneda(dictExtend_0_box)
})
	})
	return cache_Data_Yoneda_extendYoneda
}

var cache_Data_Yoneda_eqYoneda gopurs_runtime.Value
var once_Data_Yoneda_eqYoneda sync.Once
func Get_Data_Yoneda_eqYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_eqYoneda.Do(func() {
		cache_Data_Yoneda_eqYoneda = gopurs_runtime.Func2(func(dictEq1_0_box gopurs_runtime.Value, dictEq_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_eqYoneda(dictEq1_0_box, dictEq_1_box)
})
	})
	return cache_Data_Yoneda_eqYoneda
}

var cache_Data_Yoneda_ordYoneda gopurs_runtime.Value
var once_Data_Yoneda_ordYoneda sync.Once
func Get_Data_Yoneda_ordYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_ordYoneda.Do(func() {
		cache_Data_Yoneda_ordYoneda = gopurs_runtime.Func(func(dictOrd1_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_ordYoneda(dictOrd1_0_box)
})
	})
	return cache_Data_Yoneda_ordYoneda
}

var cache_Data_Yoneda_eq1Yoneda gopurs_runtime.Value
var once_Data_Yoneda_eq1Yoneda sync.Once
func Get_Data_Yoneda_eq1Yoneda() gopurs_runtime.Value {
	once_Data_Yoneda_eq1Yoneda.Do(func() {
		cache_Data_Yoneda_eq1Yoneda = gopurs_runtime.Func(func(dictEq1_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_eq1Yoneda(dictEq1_0_box)
})
	})
	return cache_Data_Yoneda_eq1Yoneda
}

var cache_Data_Yoneda_ord1Yoneda gopurs_runtime.Value
var once_Data_Yoneda_ord1Yoneda sync.Once
func Get_Data_Yoneda_ord1Yoneda() gopurs_runtime.Value {
	once_Data_Yoneda_ord1Yoneda.Do(func() {
		cache_Data_Yoneda_ord1Yoneda = gopurs_runtime.Func(func(dictOrd1_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_ord1Yoneda(dictOrd1_0_box)
})
	})
	return cache_Data_Yoneda_ord1Yoneda
}

var cache_Data_Yoneda_comonadYoneda gopurs_runtime.Value
var once_Data_Yoneda_comonadYoneda sync.Once
func Get_Data_Yoneda_comonadYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_comonadYoneda.Do(func() {
		cache_Data_Yoneda_comonadYoneda = gopurs_runtime.Func(func(dictComonad_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_comonadYoneda(dictComonad_0_box)
})
	})
	return cache_Data_Yoneda_comonadYoneda
}

var cache_Data_Yoneda_applyYoneda gopurs_runtime.Value
var once_Data_Yoneda_applyYoneda sync.Once
func Get_Data_Yoneda_applyYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_applyYoneda.Do(func() {
		cache_Data_Yoneda_applyYoneda = gopurs_runtime.Func(func(dictApply_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_applyYoneda(dictApply_0_box)
})
	})
	return cache_Data_Yoneda_applyYoneda
}

var cache_Data_Yoneda_bindYoneda gopurs_runtime.Value
var once_Data_Yoneda_bindYoneda sync.Once
func Get_Data_Yoneda_bindYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_bindYoneda.Do(func() {
		cache_Data_Yoneda_bindYoneda = gopurs_runtime.Func(func(dictBind_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_bindYoneda(dictBind_0_box)
})
	})
	return cache_Data_Yoneda_bindYoneda
}

var cache_Data_Yoneda_applicativeYoneda gopurs_runtime.Value
var once_Data_Yoneda_applicativeYoneda sync.Once
func Get_Data_Yoneda_applicativeYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_applicativeYoneda.Do(func() {
		cache_Data_Yoneda_applicativeYoneda = gopurs_runtime.Func(func(dictApplicative_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_applicativeYoneda(dictApplicative_0_box)
})
	})
	return cache_Data_Yoneda_applicativeYoneda
}

var cache_Data_Yoneda_monadYoneda gopurs_runtime.Value
var once_Data_Yoneda_monadYoneda sync.Once
func Get_Data_Yoneda_monadYoneda() gopurs_runtime.Value {
	once_Data_Yoneda_monadYoneda.Do(func() {
		cache_Data_Yoneda_monadYoneda = gopurs_runtime.Func(func(dictMonad_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Yoneda_monadYoneda(dictMonad_0_box)
})
	})
	return cache_Data_Yoneda_monadYoneda
}

func Call_Data_Yoneda_identity(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Yoneda_identity1(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Yoneda_identity2(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Yoneda_identity3(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Yoneda_Yoneda(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Yoneda_runYoneda(v_0 gopurs_runtime.Value, k_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(v_0, k_1)
}

func Call_Data_Yoneda_lowerYoneda(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(v_0, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_1
}))
}

func Call_Data_Yoneda_liftYoneda(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], m_1 gopurs_runtime.Value, k_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictFunctor_0.V0, k_2, m_1)
}

func Call_Data_Yoneda_hoistYoneda(nat_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(nat_0, gopurs_runtime.Apply(v_1, x_2))
}

func Call_Data_Yoneda_extendYoneda(dictExtend_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): liftYoneda1_1_0 shape=App(Var) bindingType=(Func [(TypeApp (TypeVar w$scope64) [(TypeVar a$scope69)])] (ForAll [b] (Func [(Func [(TypeVar a$scope69)] (TypeVar b))] (TypeApp (TypeVar w$scope64) [(TypeVar b)]))))
liftYoneda1_1_0 := gopurs_runtime.Apply(Get_Data_Yoneda_liftYoneda(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictExtend_0, "Functor0"), gopurs_runtime.Value{}))
_ = liftYoneda1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 3028639021, UnsafePtr: unsafe.Pointer((&Constructor_Control_Extend_Extend[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Yoneda_functorYoneda()
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Yoneda_functorYoneda()
}), gopurs_runtime.Func3(func(f_2 gopurs_runtime.Value, v_3 gopurs_runtime.Value, k_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictExtend_0, "extend"), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), k_4, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), f_2, liftYoneda1_1_0)), gopurs_runtime.Apply(v_3, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
return x_5
})))
})}))}
}

func Call_Data_Yoneda_eqYoneda(dictEq1_0 gopurs_runtime.Value, dictEq_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): eq11_2_0 shape=App(Other) bindingType=(Func [(TypeApp (TypeVar f$scope80) [(TypeVar a$scope81)]), (TypeApp (TypeVar f$scope80) [(TypeVar a$scope81)])] Boolean)
eq11_2_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), dictEq_1)
_ = eq11_2_0
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_3 gopurs_runtime.Value, y_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(eq11_2_0, gopurs_runtime.Apply(x_3, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
return x_5
})), gopurs_runtime.Apply(y_4, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
return x_5
})))
})}))}
}

func Call_Data_Yoneda_ordYoneda(dictOrd1_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): eqYoneda1_1_0 shape=App(Var) bindingType=Any
eqYoneda1_1_0 := gopurs_runtime.Apply(Get_Data_Yoneda_eqYoneda(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd1_0, "Eq10"), gopurs_runtime.Value{}))
_ = eqYoneda1_1_0
return gopurs_runtime.Func(func(dictOrd_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): compare11_3_1 shape=App(Other) bindingType=(Func [(TypeApp (TypeVar f$scope23) [(TypeVar a$scope24)]), (TypeApp (TypeVar f$scope23) [(TypeVar a$scope24)])] (ADT ["Data","Ordering","Ordering"] []))
compare11_3_1 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd1_0, "compare1"), dictOrd_2)
_ = compare11_3_1
// TAST (Let): eqYoneda2_4_2 shape=App(Other) bindingType=(ADT ["Data","Eq","Eq"] [(ForAll [b] (Func [(Func [(TypeVar a$scope24)] (TypeVar b))] (TypeApp (TypeVar f$scope23) [(TypeVar b)])))])
eqYoneda2_4_2 := gopurs_runtime.Apply(eqYoneda1_1_0, gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd_2, "Eq0"), gopurs_runtime.Value{}))
_ = eqYoneda2_4_2
return gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
return eqYoneda2_4_2
}), func(_dollar___unused_5 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return eqYoneda2_4_2
}), gopurs_runtime.Func2(func(x_5 gopurs_runtime.Value, y_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(compare11_3_1, gopurs_runtime.Apply(x_5, gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
return x_7
})), gopurs_runtime.Apply(y_6, gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
return x_7
})))
})}))}
})
}

func Call_Data_Yoneda_eq1Yoneda(dictEq1_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictEq_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Eq_eq(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Yoneda_eqYoneda(dictEq1_0, dictEq_1)))
})}))}
}

func Call_Data_Yoneda_ord1Yoneda(dictOrd1_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): ordYoneda1_1_0 shape=App(Var) bindingType=Any
ordYoneda1_1_0 := Call_Data_Yoneda_ordYoneda(dictOrd1_0)
_ = ordYoneda1_1_0
// TAST (Let): eq1Yoneda1_2_1 shape=App(Var) bindingType=(ADT ["Data","Eq","Eq1"] [(ForAll [b] (Func [(Func [(TypeVar a)] (TypeVar b))] (TypeApp (TypeVar f$scope8) [(TypeVar b)])))])
eq1Yoneda1_2_1 := Call_Data_Yoneda_eq1Yoneda(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd1_0, "Eq10"), gopurs_runtime.Value{}))
_ = eq1Yoneda1_2_1
return gopurs_runtime.Value{Type: 9, IntVal: 1632188299, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord1[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
return eq1Yoneda1_2_1
}), func(_dollar___unused_3 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return eq1Yoneda1_2_1
}), gopurs_runtime.Func(func(dictOrd_3 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Ord_compare(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](gopurs_runtime.Apply(ordYoneda1_1_0, dictOrd_3)))
})}))}
}

func Call_Data_Yoneda_comonadYoneda(dictComonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): extendYoneda1_1_0 shape=App(Var) bindingType=(ADT ["Control","Extend","Extend"] [(ForAll [b] (Func [(Func [(TypeVar a)] (TypeVar b))] (TypeApp (TypeVar w$scope89) [(TypeVar b)])))])
extendYoneda1_1_0 := Call_Data_Yoneda_extendYoneda(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictComonad_0, "Extend0"), gopurs_runtime.Value{}))
_ = extendYoneda1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 2886863693, UnsafePtr: unsafe.Pointer((&Constructor_Control_Comonad_Comonad[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return extendYoneda1_1_0
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return extendYoneda1_1_0
}), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Control_Comonad_extract(gopurs_runtime.CoerceToStruct[Constructor_Control_Comonad_Comonad[gopurs_runtime.Value]](dictComonad_0)), Get_Data_Yoneda_lowerYoneda())}))}
}

func Call_Data_Yoneda_applyYoneda(dictApply_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Yoneda_functorYoneda()
}), func(_dollar___unused_1 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Yoneda_functorYoneda()
}), gopurs_runtime.Func3(func(v_1 gopurs_runtime.Value, v1_2 gopurs_runtime.Value, k_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictApply_0, "apply"), gopurs_runtime.Apply(v_1, gopurs_runtime.Apply(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), k_3)), gopurs_runtime.Apply(v1_2, gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
return x_4
})))
})}))}
}

func Call_Data_Yoneda_bindYoneda(dictBind_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): applyYoneda1_1_0 shape=App(Var) bindingType=(ADT ["Control","Apply","Apply"] [(ForAll [b] (Func [(Func [(TypeVar a)] (TypeVar b))] (TypeApp (TypeVar f$scope95) [(TypeVar b)])))])
applyYoneda1_1_0 := Call_Data_Yoneda_applyYoneda(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictBind_0, "Apply0"), gopurs_runtime.Value{}))
_ = applyYoneda1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return applyYoneda1_1_0
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return applyYoneda1_1_0
}), gopurs_runtime.Func3(func(v_2 gopurs_runtime.Value, g_3 gopurs_runtime.Value, k_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictBind_0, "bind"), gopurs_runtime.Apply(v_2, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
return x_5
})), gopurs_runtime.Func(func(a_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(g_3, a_5, k_4)
}))
})}))}
}

func Call_Data_Yoneda_applicativeYoneda(dictApplicative_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): Apply0_1_0 shape=App(Other) bindingType=Any
Apply0_1_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{})
_ = Apply0_1_0
// TAST (Let): applyYoneda1_2_1 shape=App(Var) bindingType=(ADT ["Control","Apply","Apply"] [(ForAll [b] (Func [(Func [(TypeVar a)] (TypeVar b))] (TypeApp (TypeVar f$scope123) [(TypeVar b)])))])
applyYoneda1_2_1 := Call_Data_Yoneda_applyYoneda(Apply0_1_0)
_ = applyYoneda1_2_1
return gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
return applyYoneda1_2_1
}), func(_dollar___unused_3 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return applyYoneda1_2_1
}), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Yoneda_liftYoneda(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(Apply0_1_0, "Functor0"), gopurs_runtime.Value{})), Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0)))}))}
}

func Call_Data_Yoneda_monadYoneda(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): applicativeYoneda1_1_0 shape=App(Var) bindingType=(ADT ["Control","Applicative","Applicative"] [(ForAll [b] (Func [(Func [(TypeVar a)] (TypeVar b))] (TypeApp (TypeVar f$scope13) [(TypeVar b)])))])
applicativeYoneda1_1_0 := Call_Data_Yoneda_applicativeYoneda(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}))
_ = applicativeYoneda1_1_0
// TAST (Let): bindYoneda1_2_1 shape=App(Var) bindingType=(ADT ["Control","Bind","Bind"] [(ForAll [b] (Func [(Func [(TypeVar a)] (TypeVar b))] (TypeApp (TypeVar f$scope13) [(TypeVar b)])))])
bindYoneda1_2_1 := Call_Data_Yoneda_bindYoneda(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Bind1"), gopurs_runtime.Value{}))
_ = bindYoneda1_2_1
return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Monad[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
return applicativeYoneda1_1_0
}), func(_dollar___unused_3 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return applicativeYoneda1_1_0
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
return bindYoneda1_2_1
}), func(_dollar___unused_3 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return bindYoneda1_2_1
})}))}
}


