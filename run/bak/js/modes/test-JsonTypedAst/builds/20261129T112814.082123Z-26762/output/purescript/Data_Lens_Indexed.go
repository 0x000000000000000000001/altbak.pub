package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Lens_Indexed_compose gopurs_runtime.Value
var once_Data_Lens_Indexed_compose sync.Once
func Get_Data_Lens_Indexed_compose() gopurs_runtime.Value {
	once_Data_Lens_Indexed_compose.Do(func() {
		cache_Data_Lens_Indexed_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Indexed_compose
}

var cache_Data_Lens_Indexed_compose1 gopurs_runtime.Value
var once_Data_Lens_Indexed_compose1 sync.Once
func Get_Data_Lens_Indexed_compose1() gopurs_runtime.Value {
	once_Data_Lens_Indexed_compose1.Do(func() {
		cache_Data_Lens_Indexed_compose1 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Indexed_compose1
}

var cache_Data_Lens_Indexed_identity gopurs_runtime.Value
var once_Data_Lens_Indexed_identity sync.Once
func Get_Data_Lens_Indexed_identity() gopurs_runtime.Value {
	once_Data_Lens_Indexed_identity.Do(func() {
		cache_Data_Lens_Indexed_identity = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Indexed_identity(x_0_box)
})
	})
	return cache_Data_Lens_Indexed_identity
}

var cache_Data_Lens_Indexed_compose2 gopurs_runtime.Value
var once_Data_Lens_Indexed_compose2 sync.Once
func Get_Data_Lens_Indexed_compose2() gopurs_runtime.Value {
	once_Data_Lens_Indexed_compose2.Do(func() {
		cache_Data_Lens_Indexed_compose2 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Indexed_compose2
}

var cache_Data_Lens_Indexed__Newtype gopurs_runtime.Value
var once_Data_Lens_Indexed__Newtype sync.Once
func Get_Data_Lens_Indexed__Newtype() gopurs_runtime.Value {
	once_Data_Lens_Indexed__Newtype.Do(func() {
		cache_Data_Lens_Indexed__Newtype = Call_Data_Lens_Iso_Newtype__Newtype(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}), gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}), gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()))
	})
	return cache_Data_Lens_Indexed__Newtype
}

var cache_Data_Lens_Indexed_first gopurs_runtime.Value
var once_Data_Lens_Indexed_first sync.Once
func Get_Data_Lens_Indexed_first() gopurs_runtime.Value {
	once_Data_Lens_Indexed_first.Do(func() {
		cache_Data_Lens_Indexed_first = gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Strong_Strong[gopurs_runtime.Value]](Get_Data_Profunctor_Strong_strongFn()).V1
	})
	return cache_Data_Lens_Indexed_first
}

var cache_Data_Lens_Indexed_compose3 gopurs_runtime.Value
var once_Data_Lens_Indexed_compose3 sync.Once
func Get_Data_Lens_Indexed_compose3() gopurs_runtime.Value {
	once_Data_Lens_Indexed_compose3.Do(func() {
		cache_Data_Lens_Indexed_compose3 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Indexed_compose3
}

var cache_Data_Lens_Indexed_unwrap gopurs_runtime.Value
var once_Data_Lens_Indexed_unwrap sync.Once
func Get_Data_Lens_Indexed_unwrap() gopurs_runtime.Value {
	once_Data_Lens_Indexed_unwrap.Do(func() {
		cache_Data_Lens_Indexed_unwrap = Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}))
	})
	return cache_Data_Lens_Indexed_unwrap
}

var cache_Data_Lens_Indexed_unwrap1 gopurs_runtime.Value
var once_Data_Lens_Indexed_unwrap1 sync.Once
func Get_Data_Lens_Indexed_unwrap1() gopurs_runtime.Value {
	once_Data_Lens_Indexed_unwrap1.Do(func() {
		cache_Data_Lens_Indexed_unwrap1 = Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}))
	})
	return cache_Data_Lens_Indexed_unwrap1
}

var cache_Data_Lens_Indexed_unwrap2 gopurs_runtime.Value
var once_Data_Lens_Indexed_unwrap2 sync.Once
func Get_Data_Lens_Indexed_unwrap2() gopurs_runtime.Value {
	once_Data_Lens_Indexed_unwrap2.Do(func() {
		cache_Data_Lens_Indexed_unwrap2 = Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}))
	})
	return cache_Data_Lens_Indexed_unwrap2
}

var cache_Data_Lens_Indexed_applicativeCompose gopurs_runtime.Value
var once_Data_Lens_Indexed_applicativeCompose sync.Once
func Get_Data_Lens_Indexed_applicativeCompose() gopurs_runtime.Value {
	once_Data_Lens_Indexed_applicativeCompose.Do(func() {
		cache_Data_Lens_Indexed_applicativeCompose = Call_Data_Functor_Compose_applicativeCompose(Call_Control_Monad_State_Trans_applicativeStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))}))
	})
	return cache_Data_Lens_Indexed_applicativeCompose
}

var cache_Data_Lens_Indexed_applyStateT gopurs_runtime.Value
var once_Data_Lens_Indexed_applyStateT sync.Once
func Get_Data_Lens_Indexed_applyStateT() gopurs_runtime.Value {
	once_Data_Lens_Indexed_applyStateT.Do(func() {
		cache_Data_Lens_Indexed_applyStateT = Call_Control_Monad_State_Trans_applyStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))})
	})
	return cache_Data_Lens_Indexed_applyStateT
}

var cache_Data_Lens_Indexed_applyFirst gopurs_runtime.Value
var once_Data_Lens_Indexed_applyFirst sync.Once
func Get_Data_Lens_Indexed_applyFirst() gopurs_runtime.Value {
	once_Data_Lens_Indexed_applyFirst.Do(func() {
		cache_Data_Lens_Indexed_applyFirst = func() gopurs_runtime.Value {
// TAST (Let): __local_var_0_0 shape=App(Var) bindingType=Any
__local_var_0_0 := Call_Control_Monad_State_Trans_applyStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))})
_ = __local_var_0_0
return gopurs_runtime.Func2(func(a_1 gopurs_runtime.Value, b_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_0, "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "Functor0"), gopurs_runtime.Value{}), "map"), Get_Data_Function_go__const(), a_1), b_2)
})
}()
	})
	return cache_Data_Lens_Indexed_applyFirst
}

var cache_Data_Lens_Indexed_apply gopurs_runtime.Value
var once_Data_Lens_Indexed_apply sync.Once
func Get_Data_Lens_Indexed_apply() gopurs_runtime.Value {
	once_Data_Lens_Indexed_apply.Do(func() {
		cache_Data_Lens_Indexed_apply = gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_applyStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))}), "apply")
	})
	return cache_Data_Lens_Indexed_apply
}

var cache_Data_Lens_Indexed_go__map gopurs_runtime.Value
var once_Data_Lens_Indexed_go__map sync.Once
func Get_Data_Lens_Indexed_go__map() gopurs_runtime.Value {
	once_Data_Lens_Indexed_go__map.Do(func() {
		cache_Data_Lens_Indexed_go__map = gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_functorStateT(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Identity_functorIdentity()))}), "map")
	})
	return cache_Data_Lens_Indexed_go__map
}

var cache_Data_Lens_Indexed_get gopurs_runtime.Value
var once_Data_Lens_Indexed_get sync.Once
func Get_Data_Lens_Indexed_get() gopurs_runtime.Value {
	once_Data_Lens_Indexed_get.Do(func() {
		cache_Data_Lens_Indexed_get = Call_Control_Monad_State_Class_get(Call_Control_Monad_State_Trans_monadStateStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))}))
	})
	return cache_Data_Lens_Indexed_get
}

var cache_Data_Lens_Indexed_pure gopurs_runtime.Value
var once_Data_Lens_Indexed_pure sync.Once
func Get_Data_Lens_Indexed_pure() gopurs_runtime.Value {
	once_Data_Lens_Indexed_pure.Do(func() {
		cache_Data_Lens_Indexed_pure = gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_applicativeStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))}), "pure")
	})
	return cache_Data_Lens_Indexed_pure
}

var cache_Data_Lens_Indexed_modify gopurs_runtime.Value
var once_Data_Lens_Indexed_modify sync.Once
func Get_Data_Lens_Indexed_modify() gopurs_runtime.Value {
	once_Data_Lens_Indexed_modify.Do(func() {
		cache_Data_Lens_Indexed_modify = func() gopurs_runtime.Value {
// TAST (Let): __local_var_0_0 shape=App(Var) bindingType=Any
__local_var_0_0 := Call_Control_Monad_State_Trans_monadStateStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))})
_ = __local_var_0_0
return gopurs_runtime.Func(func(f_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "state"), gopurs_runtime.Func(func(s_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): s_prime__3_1 shape=App(Other) bindingType=Int
s_prime__3_1 := gopurs_runtime.Apply(f_1, gopurs_runtime.Int(s_2.IntVal)).IntVal
_ = s_prime__3_1
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Int(s_prime__3_1), gopurs_runtime.Int(s_prime__3_1)}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
})
}()
	})
	return cache_Data_Lens_Indexed_modify
}

var cache_Data_Lens_Indexed_add gopurs_runtime.Value
var once_Data_Lens_Indexed_add sync.Once
func Get_Data_Lens_Indexed_add() gopurs_runtime.Value {
	once_Data_Lens_Indexed_add.Do(func() {
		cache_Data_Lens_Indexed_add = Get_Data_Semiring_add__4086903470()
	})
	return cache_Data_Lens_Indexed_add
}

var cache_Data_Lens_Indexed_compose4 gopurs_runtime.Value
var once_Data_Lens_Indexed_compose4 sync.Once
func Get_Data_Lens_Indexed_compose4() gopurs_runtime.Value {
	once_Data_Lens_Indexed_compose4.Do(func() {
		cache_Data_Lens_Indexed_compose4 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Indexed_compose4
}

var cache_Data_Lens_Indexed_compose5 gopurs_runtime.Value
var once_Data_Lens_Indexed_compose5 sync.Once
func Get_Data_Lens_Indexed_compose5() gopurs_runtime.Value {
	once_Data_Lens_Indexed_compose5.Do(func() {
		cache_Data_Lens_Indexed_compose5 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Indexed_compose5
}

var cache_Data_Lens_Indexed_identity1 gopurs_runtime.Value
var once_Data_Lens_Indexed_identity1 sync.Once
func Get_Data_Lens_Indexed_identity1() gopurs_runtime.Value {
	once_Data_Lens_Indexed_identity1.Do(func() {
		cache_Data_Lens_Indexed_identity1 = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Indexed_identity1(x_0_box)
})
	})
	return cache_Data_Lens_Indexed_identity1
}

var cache_Data_Lens_Indexed_unIndex gopurs_runtime.Value
var once_Data_Lens_Indexed_unIndex sync.Once
func Get_Data_Lens_Indexed_unIndex() gopurs_runtime.Value {
	once_Data_Lens_Indexed_unIndex.Do(func() {
		cache_Data_Lens_Indexed_unIndex = gopurs_runtime.Func2(func(dictProfunctor_0_box gopurs_runtime.Value, l_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Indexed_unIndex(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0_box), l_1_box)
})
	})
	return cache_Data_Lens_Indexed_unIndex
}

var cache_Data_Lens_Indexed_reindexed gopurs_runtime.Value
var once_Data_Lens_Indexed_reindexed sync.Once
func Get_Data_Lens_Indexed_reindexed() gopurs_runtime.Value {
	once_Data_Lens_Indexed_reindexed.Do(func() {
		cache_Data_Lens_Indexed_reindexed = gopurs_runtime.Func3(func(dictProfunctor_0_box gopurs_runtime.Value, ij_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Indexed_reindexed(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0_box), ij_1_box, v_2_box)
})
	})
	return cache_Data_Lens_Indexed_reindexed
}

var cache_Data_Lens_Indexed_iwander gopurs_runtime.Value
var once_Data_Lens_Indexed_iwander sync.Once
func Get_Data_Lens_Indexed_iwander() gopurs_runtime.Value {
	once_Data_Lens_Indexed_iwander.Do(func() {
		cache_Data_Lens_Indexed_iwander = gopurs_runtime.Func2(func(itr_0_box gopurs_runtime.Value, dictWander_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Indexed_iwander(itr_0_box, dictWander_1_box)
})
	})
	return cache_Data_Lens_Indexed_iwander
}

var cache_Data_Lens_Indexed_positions gopurs_runtime.Value
var once_Data_Lens_Indexed_positions sync.Once
func Get_Data_Lens_Indexed_positions() gopurs_runtime.Value {
	once_Data_Lens_Indexed_positions.Do(func() {
		cache_Data_Lens_Indexed_positions = gopurs_runtime.Func2(func(tr_0_box gopurs_runtime.Value, dictWander_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Indexed_positions(tr_0_box, dictWander_1_box)
})
	})
	return cache_Data_Lens_Indexed_positions
}

var cache_Data_Lens_Indexed_itraversed gopurs_runtime.Value
var once_Data_Lens_Indexed_itraversed sync.Once
func Get_Data_Lens_Indexed_itraversed() gopurs_runtime.Value {
	once_Data_Lens_Indexed_itraversed.Do(func() {
		cache_Data_Lens_Indexed_itraversed = gopurs_runtime.Func(func(dictTraversableWithIndex_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Indexed_itraversed(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](dictTraversableWithIndex_0_box))
})
	})
	return cache_Data_Lens_Indexed_itraversed
}

var cache_Data_Lens_Indexed_asIndex gopurs_runtime.Value
var once_Data_Lens_Indexed_asIndex sync.Once
func Get_Data_Lens_Indexed_asIndex() gopurs_runtime.Value {
	once_Data_Lens_Indexed_asIndex.Do(func() {
		cache_Data_Lens_Indexed_asIndex = gopurs_runtime.Func2(func(dictProfunctor_0_box gopurs_runtime.Value, l_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Indexed_asIndex(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0_box), l_1_box)
})
	})
	return cache_Data_Lens_Indexed_asIndex
}

func Call_Data_Lens_Indexed_identity(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Lens_Indexed_identity1(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Lens_Indexed_unIndex(dictProfunctor_0 *Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value], l_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), l_1, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Lens_Internal_Indexed_Indexed(), gopurs_runtime.Apply2(dictProfunctor_0.V0, Get_Data_Tuple_snd(), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
}))))
}

func Call_Data_Lens_Indexed_reindexed(dictProfunctor_0 *Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value], ij_1 gopurs_runtime.Value, v_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), v_2, gopurs_runtime.Apply(Call_Data_Lens_Iso_Newtype__Newtype(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}), gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}), gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn())), gopurs_runtime.Apply2(dictProfunctor_0.V0, gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Apply(ij_1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_3.UnsafePtr).V0), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_3.UnsafePtr).V1}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}), gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
return x_3
}))))
}

func Call_Data_Lens_Indexed_iwander(itr_0 gopurs_runtime.Value, dictWander_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictWander_1, "wander"), gopurs_runtime.Func(func(dictApplicative_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): itr1_3_0 shape=App(Other) bindingType=(Func [(Func [(TypeVar i$scope39), (TypeVar a$scope42)] (TypeApp (TypeVar f$scope46) [(TypeVar b$scope43)])), (TypeVar s$scope40)] (TypeApp (TypeVar f$scope46) [(TypeVar t$scope41)]))
itr1_3_0 := gopurs_runtime.Apply(itr_0, dictApplicative_2)
_ = itr1_3_0
return gopurs_runtime.Func2(func(f_4 gopurs_runtime.Value, s_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(itr1_3_0, gopurs_runtime.Func2(func(a_6 gopurs_runtime.Value, b_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_4, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, a_6, b_7}))})
}), s_5)
})
})), Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{})))
}

func Call_Data_Lens_Indexed_positions(tr_0 gopurs_runtime.Value, dictWander_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Indexed_iwander(gopurs_runtime.Func(func(dictApplicative_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): tr1_3_0 shape=App(Other) bindingType=(Func [(TypeApp (Func [(TypeVar a)] (TypeApp (TypeVar f) [(TypeVar b)])) [(TypeApp (TypeApp (TypeVar f) [(TypeApp (TypeVar g) [(TypeVar a)])]) [Any, (TypeVar f$scope58)]), (TypeVar a$scope55), (TypeVar b$scope56)])] (TypeApp (Func [(TypeVar a)] (TypeApp (TypeVar f) [(TypeVar b)])) [(TypeApp (TypeApp (TypeVar f) [(TypeApp (TypeVar g) [(TypeVar a)])]) [Any, (TypeVar f$scope58)]), (TypeVar s$scope53), (TypeVar t$scope54)]))
tr1_3_0 := gopurs_runtime.Apply(tr_0, Call_Data_Lens_Internal_Wander_wanderStar(gopurs_runtime.Apply(Get_Data_Lens_Indexed_applicativeCompose(), dictApplicative_2)))
_ = tr1_3_0
return gopurs_runtime.Func2(func(f_4 gopurs_runtime.Value, s_5 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_State_evalState(gopurs_runtime.Apply(Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{})), gopurs_runtime.Apply2(Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{})), gopurs_runtime.Apply(tr1_3_0, gopurs_runtime.Func(func(a_6 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_7_1 shape=App(Var) bindingType=Any
__local_var_7_1 := Call_Control_Monad_State_Trans_applyStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))})
_ = __local_var_7_1
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_7_1, "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_7_1, "Functor0"), gopurs_runtime.Value{}), "map"), Get_Data_Function_go__const(), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_applyStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))}), "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_functorStateT(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Identity_functorIdentity()))}), "map"), f_4, Call_Control_Monad_State_Class_get(Call_Control_Monad_State_Trans_monadStateStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))}))), gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_applicativeStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))}), "pure"), a_6))), gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_monadStateStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))}), "state"), gopurs_runtime.Func(func(s_8 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): s_prime__9_2 shape=Other bindingType=Int
s_prime__9_2 := gopurs_runtime.IntAdd(s_8.IntVal, int64(1))
_ = s_prime__9_2
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Int(s_prime__9_2), gopurs_runtime.Int(s_prime__9_2)}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
})))
})), s_5)), gopurs_runtime.Int(int64(0)))
})
}), dictWander_1)
}

func Call_Data_Lens_Indexed_itraversed(dictTraversableWithIndex_0 *Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): traverseWithIndex_1_0 shape=App(Var) bindingType=Any
traverseWithIndex_1_0 := Call_Data_TraversableWithIndex_traverseWithIndex(dictTraversableWithIndex_0)
_ = traverseWithIndex_1_0
return gopurs_runtime.Func(func(dictWander_2 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Indexed_iwander(gopurs_runtime.Func(func(dictApplicative_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(traverseWithIndex_1_0, dictApplicative_3)
}), dictWander_2)
})
}

func Call_Data_Lens_Indexed_asIndex(dictProfunctor_0 *Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value], l_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), l_1, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Lens_Internal_Indexed_Indexed(), gopurs_runtime.Apply2(dictProfunctor_0.V0, Get_Data_Tuple_fst(), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
}))))
}


