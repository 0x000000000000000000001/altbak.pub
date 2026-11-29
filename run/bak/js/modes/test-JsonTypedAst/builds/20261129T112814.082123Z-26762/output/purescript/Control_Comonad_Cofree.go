package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Control_Comonad_Cofree_go__map gopurs_runtime.Value
var once_Control_Comonad_Cofree_go__map sync.Once
func Get_Control_Comonad_Cofree_go__map() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_go__map.Do(func() {
		cache_Control_Comonad_Cofree_go__map = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Lazy_functorLazy()).V0
	})
	return cache_Control_Comonad_Cofree_go__map
}

var cache_Control_Comonad_Cofree_map1 gopurs_runtime.Value
var once_Control_Comonad_Cofree_map1 sync.Once
func Get_Control_Comonad_Cofree_map1() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_map1.Do(func() {
		cache_Control_Comonad_Cofree_map1 = gopurs_runtime.RecordGet(Get_Data_Tuple_functorTuple(), "map")
	})
	return cache_Control_Comonad_Cofree_map1
}

var cache_Control_Comonad_Cofree_compose gopurs_runtime.Value
var once_Control_Comonad_Cofree_compose sync.Once
func Get_Control_Comonad_Cofree_compose() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_compose.Do(func() {
		cache_Control_Comonad_Cofree_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Control_Comonad_Cofree_compose
}

var cache_Control_Comonad_Cofree_map2 gopurs_runtime.Value
var once_Control_Comonad_Cofree_map2 sync.Once
func Get_Control_Comonad_Cofree_map2() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_map2.Do(func() {
		cache_Control_Comonad_Cofree_map2 = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Lazy_functorLazy()).V0
	})
	return cache_Control_Comonad_Cofree_map2
}

var cache_Control_Comonad_Cofree_map3 gopurs_runtime.Value
var once_Control_Comonad_Cofree_map3 sync.Once
func Get_Control_Comonad_Cofree_map3() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_map3.Do(func() {
		cache_Control_Comonad_Cofree_map3 = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Lazy_functorLazy()).V0
	})
	return cache_Control_Comonad_Cofree_map3
}

var cache_Control_Comonad_Cofree_add gopurs_runtime.Value
var once_Control_Comonad_Cofree_add sync.Once
func Get_Control_Comonad_Cofree_add() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_add.Do(func() {
		cache_Control_Comonad_Cofree_add = Get_Data_Semiring_add__4086903470()
	})
	return cache_Control_Comonad_Cofree_add
}

var cache_Control_Comonad_Cofree_identity gopurs_runtime.Value
var once_Control_Comonad_Cofree_identity sync.Once
func Get_Control_Comonad_Cofree_identity() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_identity.Do(func() {
		cache_Control_Comonad_Cofree_identity = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_identity(x_0_box)
})
	})
	return cache_Control_Comonad_Cofree_identity
}

var cache_Control_Comonad_Cofree_map4 gopurs_runtime.Value
var once_Control_Comonad_Cofree_map4 sync.Once
func Get_Control_Comonad_Cofree_map4() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_map4.Do(func() {
		cache_Control_Comonad_Cofree_map4 = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Lazy_functorLazy()).V0
	})
	return cache_Control_Comonad_Cofree_map4
}

var cache_Control_Comonad_Cofree_conj gopurs_runtime.Value
var once_Control_Comonad_Cofree_conj sync.Once
func Get_Control_Comonad_Cofree_conj() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_conj.Do(func() {
		cache_Control_Comonad_Cofree_conj = Get_Data_HeytingAlgebra_conj__2421783737()
	})
	return cache_Control_Comonad_Cofree_conj
}

var cache_Control_Comonad_Cofree_state gopurs_runtime.Value
var once_Control_Comonad_Cofree_state sync.Once
func Get_Control_Comonad_Cofree_state() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_state.Do(func() {
		cache_Control_Comonad_Cofree_state = gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_monadStateStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))}), "state")
	})
	return cache_Control_Comonad_Cofree_state
}

var cache_Control_Comonad_Cofree_monadRecStateT gopurs_runtime.Value
var once_Control_Comonad_Cofree_monadRecStateT sync.Once
func Get_Control_Comonad_Cofree_monadRecStateT() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_monadRecStateT.Do(func() {
		cache_Control_Comonad_Cofree_monadRecStateT = Call_Control_Monad_State_Trans_monadRecStateT(gopurs_runtime.Value{Type: 9, IntVal: 3709389635, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]](Get_Control_Monad_Rec_Class_monadRecIdentity()))})
	})
	return cache_Control_Comonad_Cofree_monadRecStateT
}

var cache_Control_Comonad_Cofree_map5 gopurs_runtime.Value
var once_Control_Comonad_Cofree_map5 sync.Once
func Get_Control_Comonad_Cofree_map5() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_map5.Do(func() {
		cache_Control_Comonad_Cofree_map5 = gopurs_runtime.RecordGet(Get_Data_Tuple_functorTuple(), "map")
	})
	return cache_Control_Comonad_Cofree_map5
}

var cache_Control_Comonad_Cofree_Cofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_Cofree sync.Once
func Get_Control_Comonad_Cofree_Cofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_Cofree.Do(func() {
		cache_Control_Comonad_Cofree_Cofree = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_Cofree(x_0_box)
})
	})
	return cache_Control_Comonad_Cofree_Cofree
}

var cache_Control_Comonad_Cofree_tail gopurs_runtime.Value
var once_Control_Comonad_Cofree_tail sync.Once
func Get_Control_Comonad_Cofree_tail() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_tail.Do(func() {
		cache_Control_Comonad_Cofree_tail = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_tail(v_0_box)
})
	})
	return cache_Control_Comonad_Cofree_tail
}

var cache_Control_Comonad_Cofree_mkCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_mkCofree sync.Once
func Get_Control_Comonad_Cofree_mkCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_mkCofree.Do(func() {
		cache_Control_Comonad_Cofree_mkCofree = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, t_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_mkCofree(a_0_box, t_1_box)
})
	})
	return cache_Control_Comonad_Cofree_mkCofree
}

var cache_Control_Comonad_Cofree_lazyCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_lazyCofree sync.Once
func Get_Control_Comonad_Cofree_lazyCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_lazyCofree.Do(func() {
		cache_Control_Comonad_Cofree_lazyCofree = gopurs_runtime.Value{Type: 9, IntVal: 1860244333, UnsafePtr: unsafe.Pointer((&Constructor_Control_Lazy_Lazy[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(k_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Lazy_force(), gopurs_runtime.Apply(k_0, Get_Data_Unit_unit()))
}))
})}))}
	})
	return cache_Control_Comonad_Cofree_lazyCofree
}

var cache_Control_Comonad_Cofree_hoistCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_hoistCofree sync.Once
func Get_Control_Comonad_Cofree_hoistCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_hoistCofree.Do(func() {
		cache_Control_Comonad_Cofree_hoistCofree = gopurs_runtime.Func3(func(dictFunctor_0_box gopurs_runtime.Value, nat_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_hoistCofree(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), nat_1_box, v_2_box)
})
	})
	return cache_Control_Comonad_Cofree_hoistCofree
}

var cache_Control_Comonad_Cofree_head gopurs_runtime.Value
var once_Control_Comonad_Cofree_head sync.Once
func Get_Control_Comonad_Cofree_head() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_head.Do(func() {
		cache_Control_Comonad_Cofree_head = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_head(v_0_box)
})
	})
	return cache_Control_Comonad_Cofree_head
}

var cache_Control_Comonad_Cofree_functorCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_functorCofree sync.Once
func Get_Control_Comonad_Cofree_functorCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_functorCofree.Do(func() {
		cache_Control_Comonad_Cofree_functorCofree = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_functorCofree(dictFunctor_0_box)
})
	})
	return cache_Control_Comonad_Cofree_functorCofree
}

var cache_Control_Comonad_Cofree_functorWithIndexCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_functorWithIndexCofree sync.Once
func Get_Control_Comonad_Cofree_functorWithIndexCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_functorWithIndexCofree.Do(func() {
		cache_Control_Comonad_Cofree_functorWithIndexCofree = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_functorWithIndexCofree(dictFunctor_0_box)
})
	})
	return cache_Control_Comonad_Cofree_functorWithIndexCofree
}

var cache_Control_Comonad_Cofree_foldableCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_foldableCofree sync.Once
func Get_Control_Comonad_Cofree_foldableCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_foldableCofree.Do(func() {
		cache_Control_Comonad_Cofree_foldableCofree = gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_foldableCofree(dictFoldable_0_box)
})
	})
	return cache_Control_Comonad_Cofree_foldableCofree
}

var cache_Control_Comonad_Cofree_foldableWithIndexCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_foldableWithIndexCofree sync.Once
func Get_Control_Comonad_Cofree_foldableWithIndexCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_foldableWithIndexCofree.Do(func() {
		cache_Control_Comonad_Cofree_foldableWithIndexCofree = gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_foldableWithIndexCofree(dictFoldable_0_box)
})
	})
	return cache_Control_Comonad_Cofree_foldableWithIndexCofree
}

var cache_Control_Comonad_Cofree_traversableCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_traversableCofree sync.Once
func Get_Control_Comonad_Cofree_traversableCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_traversableCofree.Do(func() {
		cache_Control_Comonad_Cofree_traversableCofree = gopurs_runtime.Func(func(dictTraversable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_traversableCofree(dictTraversable_0_box)
})
	})
	return cache_Control_Comonad_Cofree_traversableCofree
}

var cache_Control_Comonad_Cofree_traversableWithIndexCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_traversableWithIndexCofree sync.Once
func Get_Control_Comonad_Cofree_traversableWithIndexCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_traversableWithIndexCofree.Do(func() {
		cache_Control_Comonad_Cofree_traversableWithIndexCofree = gopurs_runtime.Func(func(dictTraversable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_traversableWithIndexCofree(dictTraversable_0_box)
})
	})
	return cache_Control_Comonad_Cofree_traversableWithIndexCofree
}

var cache_Control_Comonad_Cofree_extendCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_extendCofree sync.Once
func Get_Control_Comonad_Cofree_extendCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_extendCofree.Do(func() {
		cache_Control_Comonad_Cofree_extendCofree = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_extendCofree(dictFunctor_0_box)
})
	})
	return cache_Control_Comonad_Cofree_extendCofree
}

var cache_Control_Comonad_Cofree_eqCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_eqCofree sync.Once
func Get_Control_Comonad_Cofree_eqCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_eqCofree.Do(func() {
		cache_Control_Comonad_Cofree_eqCofree = gopurs_runtime.Func2(func(dictEq1_0_box gopurs_runtime.Value, dictEq_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_eqCofree(dictEq1_0_box, dictEq_1_box)
})
	})
	return cache_Control_Comonad_Cofree_eqCofree
}

var cache_Control_Comonad_Cofree_ordCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_ordCofree sync.Once
func Get_Control_Comonad_Cofree_ordCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_ordCofree.Do(func() {
		cache_Control_Comonad_Cofree_ordCofree = gopurs_runtime.Func(func(dictOrd1_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_ordCofree(dictOrd1_0_box)
})
	})
	return cache_Control_Comonad_Cofree_ordCofree
}

var cache_Control_Comonad_Cofree_eq1Cofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_eq1Cofree sync.Once
func Get_Control_Comonad_Cofree_eq1Cofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_eq1Cofree.Do(func() {
		cache_Control_Comonad_Cofree_eq1Cofree = gopurs_runtime.Func(func(dictEq1_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_eq1Cofree(dictEq1_0_box)
})
	})
	return cache_Control_Comonad_Cofree_eq1Cofree
}

var cache_Control_Comonad_Cofree_ord1Cofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_ord1Cofree sync.Once
func Get_Control_Comonad_Cofree_ord1Cofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_ord1Cofree.Do(func() {
		cache_Control_Comonad_Cofree_ord1Cofree = gopurs_runtime.Func(func(dictOrd1_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_ord1Cofree(dictOrd1_0_box)
})
	})
	return cache_Control_Comonad_Cofree_ord1Cofree
}

var cache_Control_Comonad_Cofree_deferCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_deferCofree sync.Once
func Get_Control_Comonad_Cofree_deferCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_deferCofree.Do(func() {
		cache_Control_Comonad_Cofree_deferCofree = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Control_Comonad_Cofree_Cofree(), Get_Data_Lazy_go__defer())
	})
	return cache_Control_Comonad_Cofree_deferCofree
}

var cache_Control_Comonad_Cofree_semigroupCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_semigroupCofree sync.Once
func Get_Control_Comonad_Cofree_semigroupCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_semigroupCofree.Do(func() {
		cache_Control_Comonad_Cofree_semigroupCofree = gopurs_runtime.Func2(func(dictApply_0_box gopurs_runtime.Value, dictSemigroup_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_semigroupCofree(dictApply_0_box, dictSemigroup_1_box)
})
	})
	return cache_Control_Comonad_Cofree_semigroupCofree
}

var cache_Control_Comonad_Cofree_monoidCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_monoidCofree sync.Once
func Get_Control_Comonad_Cofree_monoidCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_monoidCofree.Do(func() {
		cache_Control_Comonad_Cofree_monoidCofree = gopurs_runtime.Func(func(dictApplicative_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_monoidCofree(dictApplicative_0_box)
})
	})
	return cache_Control_Comonad_Cofree_monoidCofree
}

var cache_Control_Comonad_Cofree_comonadCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_comonadCofree sync.Once
func Get_Control_Comonad_Cofree_comonadCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_comonadCofree.Do(func() {
		cache_Control_Comonad_Cofree_comonadCofree = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_comonadCofree(dictFunctor_0_box)
})
	})
	return cache_Control_Comonad_Cofree_comonadCofree
}

var cache_Control_Comonad_Cofree_explore gopurs_runtime.Value
var once_Control_Comonad_Cofree_explore sync.Once
func Get_Control_Comonad_Cofree_explore() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_explore.Do(func() {
		cache_Control_Comonad_Cofree_explore = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_explore(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box))
})
	})
	return cache_Control_Comonad_Cofree_explore
}

var cache_Control_Comonad_Cofree_exploreM gopurs_runtime.Value
var once_Control_Comonad_Cofree_exploreM sync.Once
func Get_Control_Comonad_Cofree_exploreM() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_exploreM.Do(func() {
		cache_Control_Comonad_Cofree_exploreM = gopurs_runtime.Func3(func(dictFunctor_0_box gopurs_runtime.Value, dictFunctor1_1_box gopurs_runtime.Value, dictMonadRec_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_exploreM(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor1_1_box), gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]](dictMonadRec_2_box))
})
	})
	return cache_Control_Comonad_Cofree_exploreM
}

var cache_Control_Comonad_Cofree_buildCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_buildCofree sync.Once
func Get_Control_Comonad_Cofree_buildCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_buildCofree.Do(func() {
		cache_Control_Comonad_Cofree_buildCofree = gopurs_runtime.Func3(func(dictFunctor_0_box gopurs_runtime.Value, k_1_box gopurs_runtime.Value, s_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_buildCofree(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), k_1_box, s_2_box)
})
	})
	return cache_Control_Comonad_Cofree_buildCofree
}

var cache_Control_Comonad_Cofree_monadCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_monadCofree sync.Once
func Get_Control_Comonad_Cofree_monadCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_monadCofree.Do(func() {
		cache_Control_Comonad_Cofree_monadCofree = gopurs_runtime.Func(func(dictAlternative_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_monadCofree(dictAlternative_0_box)
})
	})
	return cache_Control_Comonad_Cofree_monadCofree
}

var cache_Control_Comonad_Cofree_bindCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_bindCofree sync.Once
func Get_Control_Comonad_Cofree_bindCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_bindCofree.Do(func() {
		cache_Control_Comonad_Cofree_bindCofree = gopurs_runtime.Func(func(dictAlternative_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_bindCofree(dictAlternative_0_box)
})
	})
	return cache_Control_Comonad_Cofree_bindCofree
}

var cache_Control_Comonad_Cofree_applyCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_applyCofree sync.Once
func Get_Control_Comonad_Cofree_applyCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_applyCofree.Do(func() {
		cache_Control_Comonad_Cofree_applyCofree = gopurs_runtime.Func(func(dictAlternative_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_applyCofree(dictAlternative_0_box)
})
	})
	return cache_Control_Comonad_Cofree_applyCofree
}

var cache_Control_Comonad_Cofree_applicativeCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_applicativeCofree sync.Once
func Get_Control_Comonad_Cofree_applicativeCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_applicativeCofree.Do(func() {
		cache_Control_Comonad_Cofree_applicativeCofree = gopurs_runtime.Func(func(dictAlternative_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_applicativeCofree(dictAlternative_0_box)
})
	})
	return cache_Control_Comonad_Cofree_applicativeCofree
}

var cache_Control_Comonad_Cofree___cached_dict_0 gopurs_runtime.Value
var once_Control_Comonad_Cofree___cached_dict_0 sync.Once
func Get_Control_Comonad_Cofree___cached_dict_0() gopurs_runtime.Value {
	once_Control_Comonad_Cofree___cached_dict_0.Do(func() {
		cache_Control_Comonad_Cofree___cached_dict_0 = Call_Control_Monad_State_Trans_monadRecStateT(gopurs_runtime.Value{Type: 9, IntVal: 3709389635, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]](Get_Control_Monad_Rec_Class_monadRecIdentity()))})
	})
	return cache_Control_Comonad_Cofree___cached_dict_0
}

func Call_Control_Comonad_Cofree_identity(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Control_Comonad_Cofree_Cofree(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Control_Comonad_Cofree_tail(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
return (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), v_0).UnsafePtr).V1
}

func Call_Control_Comonad_Cofree_mkCofree(a_0 gopurs_runtime.Value, t_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{a_0, t_1}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
}

func Call_Control_Comonad_Cofree_hoistCofree(dictFunctor_0_loop *Constructor_Data_Functor_Functor[gopurs_runtime.Value], nat_1_loop gopurs_runtime.Value, v_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
hoistCofree:
for {
if false { continue hoistCofree }
var dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = dictFunctor_0_loop
_ = dictFunctor_0
var nat_1 gopurs_runtime.Value = nat_1_loop
_ = nat_1
var v_2 gopurs_runtime.Value = v_2_loop
_ = v_2
// TAST (Let): __local_var_3_0 shape=App(Var) bindingType=Any
__local_var_3_0 := gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), nat_1, gopurs_runtime.Apply(dictFunctor_0.V0, gopurs_runtime.Apply2(Get_Control_Comonad_Cofree_hoistCofree(), gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(dictFunctor_0)}, nat_1)))
_ = __local_var_3_0
return gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_5_1 shape=App(Var) bindingType=(TypeVar a$scope106)
__local_var_5_1 := gopurs_runtime.Apply(Get_Data_Lazy_force(), v_2)
_ = __local_var_5_1
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_1.UnsafePtr).V0, gopurs_runtime.Apply(__local_var_3_0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_1.UnsafePtr).V1)}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
}
}

func Call_Control_Comonad_Cofree_head(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
return (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), v_0).UnsafePtr).V0
}

func Call_Control_Comonad_Cofree_functorCofree(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_1 gopurs_runtime.Value) gopurs_runtime.Value {
var loop_2_0_0 gopurs_runtime.Value
_ = loop_2_0_0
var loop_2_0_0_cell *gopurs_runtime.Value
_ = loop_2_0_0_cell
// FALLBACK TCO: isLoop=false len=1
loop_2_0_0 = gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_5_1 shape=App(Var) bindingType=(TypeVar a$scope106)
__local_var_5_1 := gopurs_runtime.Apply(Get_Data_Lazy_force(), v_3)
_ = __local_var_5_1
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Apply(f_1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_1.UnsafePtr).V0), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), (*loop_2_0_0_cell), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_1.UnsafePtr).V1)}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
})
loop_2_0_0_cell = &loop_2_0_0
return loop_2_0_0
})}))}
}

func Call_Control_Comonad_Cofree_functorWithIndexCofree(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): functorCofree1_1_0 shape=App(Var) bindingType=(ADT ["Data","Functor","Functor"] [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeApp (TypeVar f$scope81) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope81), (TypeVar a)])])])])])
functorCofree1_1_0 := Call_Control_Comonad_Cofree_functorCofree(dictFunctor_0)
_ = functorCofree1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 4077743418, UnsafePtr: unsafe.Pointer(Rebox_Control_Comonad_Cofree_2773701683_2412140840((&Constructor_Data_FunctorWithIndex_FunctorWithIndex[int64, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return functorCofree1_1_0
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return functorCofree1_1_0
}), gopurs_runtime.Func(func(f_2 gopurs_runtime.Value) gopurs_runtime.Value {
var loop__3225803991_3_1_1 gopurs_runtime.Value
_ = loop__3225803991_3_1_1
var loop__3225803991_3_1_1_cell *gopurs_runtime.Value
_ = loop__3225803991_3_1_1_cell
// FALLBACK TCO: isLoop=false len=2
var loop_3_2_2 gopurs_runtime.Value
_ = loop_3_2_2
var loop_3_2_2_cell *gopurs_runtime.Value
_ = loop_3_2_2_cell
// FALLBACK TCO: isLoop=false len=2
loop__3225803991_3_1_1 = gopurs_runtime.Func2(func(n_4 gopurs_runtime.Value, v_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v_6 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_7_3 shape=App(Var) bindingType=(TypeVar a$scope106)
__local_var_7_3 := gopurs_runtime.Apply(Get_Data_Lazy_force(), v_5)
_ = __local_var_7_3
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Apply2(f_2, gopurs_runtime.Int(n_4.IntVal), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_3.UnsafePtr).V0), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), gopurs_runtime.Apply((*loop__3225803991_3_1_1_cell), gopurs_runtime.Int(gopurs_runtime.IntAdd(n_4.IntVal, int64(1)))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_3.UnsafePtr).V1)}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
})
loop__3225803991_3_1_1_cell = &loop__3225803991_3_1_1
loop_3_2_2 = gopurs_runtime.Func2(func(n_4 gopurs_runtime.Value, v_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v_6 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_7_4 shape=App(Var) bindingType=(TypeVar a$scope106)
__local_var_7_4 := gopurs_runtime.Apply(Get_Data_Lazy_force(), v_5)
_ = __local_var_7_4
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Apply2(f_2, gopurs_runtime.Int(n_4.IntVal), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_4.UnsafePtr).V0), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), gopurs_runtime.Apply((*loop__3225803991_3_1_1_cell), gopurs_runtime.Int(gopurs_runtime.IntAdd(n_4.IntVal, int64(1)))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_4.UnsafePtr).V1)}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
})
loop_3_2_2_cell = &loop_3_2_2
return gopurs_runtime.Apply(loop__3225803991_3_1_1, gopurs_runtime.Int(int64(0)))
})})))}
}

func Call_Control_Comonad_Cofree_foldableCofree(dictFoldable_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictMonoid_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): foldMap1_2_0 shape=App(Other) bindingType=(Func [(Func [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope132), (TypeApp (TypeVar f$scope120) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope120), (TypeVar a$scope132)])])])])] (TypeVar m$scope133)), (TypeApp (TypeVar f$scope120) [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope132), (TypeApp (TypeVar f$scope120) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope120), (TypeVar a$scope132)])])])])])] (TypeVar m$scope133))
foldMap1_2_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_1)
_ = foldMap1_2_0
return gopurs_runtime.Func(func(f_3 gopurs_runtime.Value) gopurs_runtime.Value {
var go__go_4_1_3 gopurs_runtime.Value
_ = go__go_4_1_3
var go__go_4_1_3_cell *gopurs_runtime.Value
_ = go__go_4_1_3_cell
// FALLBACK TCO: isLoop=false len=1
go__go_4_1_3 = gopurs_runtime.Func(func(fa_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_1, "Semigroup0"), gopurs_runtime.Value{}), "append"), gopurs_runtime.Apply(f_3, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_5).UnsafePtr).V0), gopurs_runtime.Apply2(foldMap1_2_0, (*go__go_4_1_3_cell), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_5).UnsafePtr).V1))
})
go__go_4_1_3_cell = &go__go_4_1_3
return go__go_4_1_3
})
}), gopurs_runtime.Func(func(f_1 gopurs_runtime.Value) gopurs_runtime.Value {
var go__go_2_2_4 gopurs_runtime.Value
_ = go__go_2_2_4
var go__go_2_2_4_cell *gopurs_runtime.Value
_ = go__go_2_2_4_cell
// FALLBACK TCO: isLoop=false len=1
go__go_2_2_4 = gopurs_runtime.Func2(func(b_3 gopurs_runtime.Value, fa_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), (*go__go_2_2_4_cell), gopurs_runtime.Apply2(f_1, b_3, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_4).UnsafePtr).V0), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_4).UnsafePtr).V1)
})
go__go_2_2_4_cell = &go__go_2_2_4
return go__go_2_2_4
}), gopurs_runtime.Func(func(f_1 gopurs_runtime.Value) gopurs_runtime.Value {
var go__go_2_3_5 gopurs_runtime.Value
_ = go__go_2_3_5
var go__go_2_3_5_cell *gopurs_runtime.Value
_ = go__go_2_3_5_cell
// FALLBACK TCO: isLoop=false len=1
go__go_2_3_5 = gopurs_runtime.Func2(func(fa_3 gopurs_runtime.Value, b_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(f_1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_3).UnsafePtr).V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), (*go__go_2_3_5_cell), b_4, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_3).UnsafePtr).V1))
})
go__go_2_3_5_cell = &go__go_2_3_5
return gopurs_runtime.Func2(func(b_3 gopurs_runtime.Value, a_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(go__go_2_3_5, a_4, b_3)
})
})}))}
}

func Call_Control_Comonad_Cofree_foldableWithIndexCofree(dictFoldable_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): foldableCofree1_1_0 shape=App(Var) bindingType=(ADT ["Data","Foldable","Foldable"] [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeApp (TypeVar f$scope104) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope104), (TypeVar a)])])])])])
foldableCofree1_1_0 := Call_Control_Comonad_Cofree_foldableCofree(dictFoldable_0)
_ = foldableCofree1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 74250362, UnsafePtr: unsafe.Pointer(Rebox_Control_Comonad_Cofree_2491554675_3725484264((&Constructor_Data_FoldableWithIndex_FoldableWithIndex[int64, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return foldableCofree1_1_0
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return foldableCofree1_1_0
}), gopurs_runtime.Func(func(dictMonoid_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_1 shape=App(Other) bindingType=Any
__local_var_3_1 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_2, "Semigroup0"), gopurs_runtime.Value{})
_ = __local_var_3_1
// TAST (Let): foldMap1_4_2 shape=App(Other) bindingType=(Func [(Func [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope117), (TypeApp (TypeVar f$scope104) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope104), (TypeVar a$scope117)])])])])] (TypeVar m$scope118)), (TypeApp (TypeVar f$scope104) [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope117), (TypeApp (TypeVar f$scope104) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope104), (TypeVar a$scope117)])])])])])] (TypeVar m$scope118))
foldMap1_4_2 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_0, "foldMap"), dictMonoid_2)
_ = foldMap1_4_2
return gopurs_runtime.Func(func(f_5 gopurs_runtime.Value) gopurs_runtime.Value {
var go__2313347252_6_3_6 gopurs_runtime.Value
_ = go__2313347252_6_3_6
var go__2313347252_6_3_6_cell *gopurs_runtime.Value
_ = go__2313347252_6_3_6_cell
// FALLBACK TCO: isLoop=false len=2
var go__go_6_4_7 gopurs_runtime.Value
_ = go__go_6_4_7
var go__go_6_4_7_cell *gopurs_runtime.Value
_ = go__go_6_4_7_cell
// FALLBACK TCO: isLoop=false len=2
go__2313347252_6_3_6 = gopurs_runtime.Func2(func(ix_7 gopurs_runtime.Value, fa_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply2(f_5, gopurs_runtime.Int(ix_7.IntVal), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_8).UnsafePtr).V0), gopurs_runtime.Apply2(foldMap1_4_2, gopurs_runtime.Apply((*go__2313347252_6_3_6_cell), gopurs_runtime.Int(gopurs_runtime.IntAdd(ix_7.IntVal, int64(1)))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_8).UnsafePtr).V1))
})
go__2313347252_6_3_6_cell = &go__2313347252_6_3_6
go__go_6_4_7 = gopurs_runtime.Func2(func(ix_7 gopurs_runtime.Value, fa_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_1, "append"), gopurs_runtime.Apply2(f_5, gopurs_runtime.Int(ix_7.IntVal), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_8).UnsafePtr).V0), gopurs_runtime.Apply2(foldMap1_4_2, gopurs_runtime.Apply((*go__2313347252_6_3_6_cell), gopurs_runtime.Int(gopurs_runtime.IntAdd(ix_7.IntVal, int64(1)))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_8).UnsafePtr).V1))
})
go__go_6_4_7_cell = &go__go_6_4_7
return gopurs_runtime.Apply(go__2313347252_6_3_6, gopurs_runtime.Int(int64(0)))
})
}), gopurs_runtime.Func(func(f_2 gopurs_runtime.Value) gopurs_runtime.Value {
var go__2583091773_3_5_8 gopurs_runtime.Value
_ = go__2583091773_3_5_8
var go__2583091773_3_5_8_cell *gopurs_runtime.Value
_ = go__2583091773_3_5_8_cell
// FALLBACK TCO: isLoop=false len=2
var go__go_3_6_9 gopurs_runtime.Value
_ = go__go_3_6_9
var go__go_3_6_9_cell *gopurs_runtime.Value
_ = go__go_3_6_9_cell
// FALLBACK TCO: isLoop=false len=2
go__2583091773_3_5_8 = gopurs_runtime.Func3(func(ix_4 gopurs_runtime.Value, b_5 gopurs_runtime.Value, fa_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), gopurs_runtime.Apply((*go__2583091773_3_5_8_cell), gopurs_runtime.Int(gopurs_runtime.IntAdd(ix_4.IntVal, int64(1)))), gopurs_runtime.Apply3(f_2, gopurs_runtime.Int(ix_4.IntVal), b_5, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_6).UnsafePtr).V0), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_6).UnsafePtr).V1)
})
go__2583091773_3_5_8_cell = &go__2583091773_3_5_8
go__go_3_6_9 = gopurs_runtime.Func3(func(ix_4 gopurs_runtime.Value, b_5 gopurs_runtime.Value, fa_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldl"), gopurs_runtime.Apply((*go__2583091773_3_5_8_cell), gopurs_runtime.Int(gopurs_runtime.IntAdd(ix_4.IntVal, int64(1)))), gopurs_runtime.Apply3(f_2, gopurs_runtime.Int(ix_4.IntVal), b_5, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_6).UnsafePtr).V0), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_6).UnsafePtr).V1)
})
go__go_3_6_9_cell = &go__go_3_6_9
return gopurs_runtime.Apply(go__2583091773_3_5_8, gopurs_runtime.Int(int64(0)))
}), gopurs_runtime.Func(func(f_2 gopurs_runtime.Value) gopurs_runtime.Value {
var go__2583091773_3_7_10 gopurs_runtime.Value
_ = go__2583091773_3_7_10
var go__2583091773_3_7_10_cell *gopurs_runtime.Value
_ = go__2583091773_3_7_10_cell
// FALLBACK TCO: isLoop=false len=2
var go__go_3_8_11 gopurs_runtime.Value
_ = go__go_3_8_11
var go__go_3_8_11_cell *gopurs_runtime.Value
_ = go__go_3_8_11_cell
// FALLBACK TCO: isLoop=false len=2
go__2583091773_3_7_10 = gopurs_runtime.Func3(func(ix_4 gopurs_runtime.Value, b_5 gopurs_runtime.Value, fa_6 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_7_9 shape=App(Other) bindingType=(Func [Any, (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [Any, (TypeApp Any [(ADT ["Control","Comonad","Cofree","Cofree"] [Any, Any])])])])] Any)
__local_var_7_9 := gopurs_runtime.Apply((*go__2583091773_3_7_10_cell), gopurs_runtime.Int(gopurs_runtime.IntAdd(ix_4.IntVal, int64(1))))
_ = __local_var_7_9
return gopurs_runtime.Apply3(f_2, gopurs_runtime.Int(ix_4.IntVal), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_6).UnsafePtr).V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), gopurs_runtime.Func2(func(b_8 gopurs_runtime.Value, a_9 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(__local_var_7_9, a_9, b_8)
}), b_5, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_6).UnsafePtr).V1))
})
go__2583091773_3_7_10_cell = &go__2583091773_3_7_10
go__go_3_8_11 = gopurs_runtime.Func3(func(ix_4 gopurs_runtime.Value, b_5 gopurs_runtime.Value, fa_6 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_7_10 shape=App(Other) bindingType=(Func [Any, (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [Any, (TypeApp Any [(ADT ["Control","Comonad","Cofree","Cofree"] [Any, Any])])])])] Any)
__local_var_7_10 := gopurs_runtime.Apply((*go__2583091773_3_7_10_cell), gopurs_runtime.Int(gopurs_runtime.IntAdd(ix_4.IntVal, int64(1))))
_ = __local_var_7_10
return gopurs_runtime.Apply3(f_2, gopurs_runtime.Int(ix_4.IntVal), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_6).UnsafePtr).V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_0, "foldr"), gopurs_runtime.Func2(func(b_8 gopurs_runtime.Value, a_9 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(__local_var_7_10, a_9, b_8)
}), b_5, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_6).UnsafePtr).V1))
})
go__go_3_8_11_cell = &go__go_3_8_11
return gopurs_runtime.Apply(go__2583091773_3_7_10, gopurs_runtime.Int(int64(0)))
})})))}
}

func Call_Control_Comonad_Cofree_traversableCofree(dictTraversable_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
traversableCofree:
for {
if false { continue traversableCofree }
var dictTraversable_0 gopurs_runtime.Value = dictTraversable_0_loop
_ = dictTraversable_0
// TAST (Let): functorCofree1_1_0 shape=App(Var) bindingType=(ADT ["Data","Functor","Functor"] [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeApp (TypeVar f$scope57) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope57), (TypeVar a)])])])])])
functorCofree1_1_0 := Call_Control_Comonad_Cofree_functorCofree(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "Functor0"), gopurs_runtime.Value{}))
_ = functorCofree1_1_0
// TAST (Let): foldableCofree1_2_1 shape=App(Var) bindingType=(ADT ["Data","Foldable","Foldable"] [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeApp (TypeVar f$scope57) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope57), (TypeVar a)])])])])])
foldableCofree1_2_1 := Call_Control_Comonad_Cofree_foldableCofree(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "Foldable1"), gopurs_runtime.Value{}))
_ = foldableCofree1_2_1
return gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer((&Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
return foldableCofree1_2_1
}), func(_dollar___unused_3 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return foldableCofree1_2_1
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
return functorCofree1_1_0
}), func(_dollar___unused_3 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return functorCofree1_1_0
}), gopurs_runtime.Func(func(dictApplicative_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Control_Comonad_Cofree_traversableCofree(dictTraversable_0), "traverse"), dictApplicative_3, gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
return x_4
}))
}), gopurs_runtime.Func(func(dictApplicative_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): traverse1_4_2 shape=App(Other) bindingType=(Func [(Func [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope67), (TypeApp (TypeVar f$scope57) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope57), (TypeVar a$scope67)])])])])] (TypeApp (TypeVar m$scope69) [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar b$scope68), (TypeApp (TypeVar f$scope57) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope57), (TypeVar b$scope68)])])])])])), (TypeApp (TypeVar f$scope57) [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope67), (TypeApp (TypeVar f$scope57) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope57), (TypeVar a$scope67)])])])])])] (TypeApp (TypeVar m$scope69) [(TypeApp (TypeVar f$scope57) [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar b$scope68), (TypeApp (TypeVar f$scope57) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope57), (TypeVar b$scope68)])])])])])]))
traverse1_4_2 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_3)
_ = traverse1_4_2
return gopurs_runtime.Func(func(f_5 gopurs_runtime.Value) gopurs_runtime.Value {
var loop_6_3_12 gopurs_runtime.Value
_ = loop_6_3_12
var loop_6_3_12_cell *gopurs_runtime.Value
_ = loop_6_3_12_cell
// FALLBACK TCO: isLoop=false len=1
loop_6_3_12 = gopurs_runtime.Func(func(ta_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_3, "Apply0"), gopurs_runtime.Value{}), "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_3, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), Get_Control_Comonad_Cofree_mkCofree(), gopurs_runtime.Apply(f_5, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), ta_7).UnsafePtr).V0)), gopurs_runtime.Apply2(traverse1_4_2, (*loop_6_3_12_cell), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), ta_7).UnsafePtr).V1))
})
loop_6_3_12_cell = &loop_6_3_12
return loop_6_3_12
})
})}))}
}
}

func Call_Control_Comonad_Cofree_traversableWithIndexCofree(dictTraversable_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): functorWithIndexCofree1_1_0 shape=App(Var) bindingType=(ADT ["Data","FunctorWithIndex","FunctorWithIndex"] [Int, (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeApp (TypeVar f$scope71) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope71), (TypeVar a)])])])])])
functorWithIndexCofree1_1_0 := Call_Control_Comonad_Cofree_functorWithIndexCofree(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "Functor0"), gopurs_runtime.Value{}))
_ = functorWithIndexCofree1_1_0
// TAST (Let): foldableWithIndexCofree1_2_1 shape=App(Var) bindingType=(ADT ["Data","FoldableWithIndex","FoldableWithIndex"] [Int, (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeApp (TypeVar f$scope71) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope71), (TypeVar a)])])])])])
foldableWithIndexCofree1_2_1 := Call_Control_Comonad_Cofree_foldableWithIndexCofree(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "Foldable1"), gopurs_runtime.Value{}))
_ = foldableWithIndexCofree1_2_1
// TAST (Let): traversableCofree1_3_2 shape=App(Var) bindingType=(ADT ["Data","Traversable","Traversable"] [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeApp (TypeVar f$scope71) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope71), (TypeVar a)])])])])])
traversableCofree1_3_2 := Call_Control_Comonad_Cofree_traversableCofree(dictTraversable_0)
_ = traversableCofree1_3_2
return gopurs_runtime.Value{Type: 9, IntVal: 2078610234, UnsafePtr: unsafe.Pointer(Rebox_Control_Comonad_Cofree_2955889203_1812164904((&Constructor_Data_TraversableWithIndex_TraversableWithIndex[int64, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return foldableWithIndexCofree1_2_1
}), func(_dollar___unused_4 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return foldableWithIndexCofree1_2_1
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return functorWithIndexCofree1_1_0
}), func(_dollar___unused_4 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return functorWithIndexCofree1_1_0
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return traversableCofree1_3_2
}), func(_dollar___unused_4 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return traversableCofree1_3_2
}), gopurs_runtime.Func(func(dictApplicative_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_5_3 shape=App(Other) bindingType=Any
__local_var_5_3 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_4, "Apply0"), gopurs_runtime.Value{})
_ = __local_var_5_3
// TAST (Let): __local_var_6_4 shape=App(Other) bindingType=Any
__local_var_6_4 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_4, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{})
_ = __local_var_6_4
// TAST (Let): traverse1_7_5 shape=App(Other) bindingType=(Func [(Func [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope77), (TypeApp (TypeVar f$scope71) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope71), (TypeVar a$scope77)])])])])] (TypeApp (TypeVar m$scope79) [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar b$scope78), (TypeApp (TypeVar f$scope71) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope71), (TypeVar b$scope78)])])])])])), (TypeApp (TypeVar f$scope71) [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope77), (TypeApp (TypeVar f$scope71) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope71), (TypeVar a$scope77)])])])])])] (TypeApp (TypeVar m$scope79) [(TypeApp (TypeVar f$scope71) [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar b$scope78), (TypeApp (TypeVar f$scope71) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope71), (TypeVar b$scope78)])])])])])]))
traverse1_7_5 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_4)
_ = traverse1_7_5
return gopurs_runtime.Func(func(f_8 gopurs_runtime.Value) gopurs_runtime.Value {
var loop__2806921752_9_6_13 gopurs_runtime.Value
_ = loop__2806921752_9_6_13
var loop__2806921752_9_6_13_cell *gopurs_runtime.Value
_ = loop__2806921752_9_6_13_cell
// FALLBACK TCO: isLoop=false len=2
var loop_9_7_14 gopurs_runtime.Value
_ = loop_9_7_14
var loop_9_7_14_cell *gopurs_runtime.Value
_ = loop_9_7_14_cell
// FALLBACK TCO: isLoop=false len=2
loop__2806921752_9_6_13 = gopurs_runtime.Func2(func(ix_10 gopurs_runtime.Value, ta_11 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_3, "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_4, "map"), Get_Control_Comonad_Cofree_mkCofree(), gopurs_runtime.Apply2(f_8, gopurs_runtime.Int(ix_10.IntVal), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), ta_11).UnsafePtr).V0)), gopurs_runtime.Apply2(traverse1_7_5, gopurs_runtime.Apply((*loop__2806921752_9_6_13_cell), gopurs_runtime.Int(gopurs_runtime.IntAdd(ix_10.IntVal, int64(1)))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), ta_11).UnsafePtr).V1))
})
loop__2806921752_9_6_13_cell = &loop__2806921752_9_6_13
loop_9_7_14 = gopurs_runtime.Func2(func(ix_10 gopurs_runtime.Value, ta_11 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_5_3, "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_6_4, "map"), Get_Control_Comonad_Cofree_mkCofree(), gopurs_runtime.Apply2(f_8, gopurs_runtime.Int(ix_10.IntVal), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), ta_11).UnsafePtr).V0)), gopurs_runtime.Apply2(traverse1_7_5, gopurs_runtime.Apply((*loop__2806921752_9_6_13_cell), gopurs_runtime.Int(gopurs_runtime.IntAdd(ix_10.IntVal, int64(1)))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), ta_11).UnsafePtr).V1))
})
loop_9_7_14_cell = &loop_9_7_14
return gopurs_runtime.Apply(loop__2806921752_9_6_13, gopurs_runtime.Int(int64(0)))
})
})})))}
}

func Call_Control_Comonad_Cofree_extendCofree(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): functorCofree1_1_0 shape=App(Var) bindingType=(ADT ["Data","Functor","Functor"] [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeApp (TypeVar f$scope135) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope135), (TypeVar a)])])])])])
functorCofree1_1_0 := Call_Control_Comonad_Cofree_functorCofree(dictFunctor_0)
_ = functorCofree1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 3028639021, UnsafePtr: unsafe.Pointer((&Constructor_Control_Extend_Extend[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return functorCofree1_1_0
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return functorCofree1_1_0
}), gopurs_runtime.Func(func(f_2 gopurs_runtime.Value) gopurs_runtime.Value {
var loop_3_1_15 gopurs_runtime.Value
_ = loop_3_1_15
var loop_3_1_15_cell *gopurs_runtime.Value
_ = loop_3_1_15_cell
// FALLBACK TCO: isLoop=false len=1
loop_3_1_15 = gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v_5 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Apply(f_2, v_4), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), (*loop_3_1_15_cell), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), v_4).UnsafePtr).V1)}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
})
loop_3_1_15_cell = &loop_3_1_15
return loop_3_1_15
})}))}
}

func Call_Control_Comonad_Cofree_eqCofree(dictEq1_0_loop gopurs_runtime.Value, dictEq_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
eqCofree:
for {
if false { continue eqCofree }
var dictEq1_0 gopurs_runtime.Value = dictEq1_0_loop
_ = dictEq1_0
var dictEq_1 gopurs_runtime.Value = dictEq_1_loop
_ = dictEq_1
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_1, "eq"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), x_2).UnsafePtr).V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), y_3).UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_0, "eq1"), Call_Control_Comonad_Cofree_eqCofree(dictEq1_0, dictEq_1), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), x_2).UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), y_3).UnsafePtr).V1).IntVal) != (0)))
})}))}
}
}

func Call_Control_Comonad_Cofree_ordCofree(dictOrd1_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
ordCofree:
for {
if false { continue ordCofree }
var dictOrd1_0 gopurs_runtime.Value = dictOrd1_0_loop
_ = dictOrd1_0
// TAST (Let): eqCofree1_1_0 shape=App(Var) bindingType=Any
eqCofree1_1_0 := gopurs_runtime.Apply(Get_Control_Comonad_Cofree_eqCofree(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd1_0, "Eq10"), gopurs_runtime.Value{}))
_ = eqCofree1_1_0
return gopurs_runtime.Func(func(dictOrd_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): eqCofree2_3_1 shape=App(Other) bindingType=(ADT ["Data","Eq","Eq"] [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope54), (TypeApp (TypeVar f$scope53) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope53), (TypeVar a$scope54)])])])])])
eqCofree2_3_1 := gopurs_runtime.Apply(eqCofree1_1_0, gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd_2, "Eq0"), gopurs_runtime.Value{}))
_ = eqCofree2_3_1
return gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return eqCofree2_3_1
}), func(_dollar___unused_4 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return eqCofree2_3_1
}), gopurs_runtime.Func2(func(x_4 gopurs_runtime.Value, y_5 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_6_2 shape=App(Other) bindingType=(ADT ["Data","Ordering","Ordering"] [])
v_6_2 := uint32(gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictOrd_2, "compare"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), x_4).UnsafePtr).V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), y_5).UnsafePtr).V0).IntVal)
_ = v_6_2
var __t3 gopurs_runtime.Value
{
if (v_6_2 == 902936544) {
__t3 = gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictOrd1_0, "compare1"), gopurs_runtime.Apply(Call_Control_Comonad_Cofree_ordCofree(dictOrd1_0), dictOrd_2), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), x_4).UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), y_5).UnsafePtr).V1)
goto end_branch_3
} else {

}
}
{
__t3 = gopurs_runtime.Value{Type: 9, IntVal: int64(v_6_2), UnsafePtr: nil}
}
end_branch_3:
return __t3
})}))}
})
}
}

func Call_Control_Comonad_Cofree_eq1Cofree(dictEq1_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictEq_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Eq_eq(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Control_Comonad_Cofree_eqCofree(dictEq1_0, dictEq_1)))
})}))}
}

func Call_Control_Comonad_Cofree_ord1Cofree(dictOrd1_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): ordCofree1_1_0 shape=App(Var) bindingType=Any
ordCofree1_1_0 := Call_Control_Comonad_Cofree_ordCofree(dictOrd1_0)
_ = ordCofree1_1_0
// TAST (Let): eq1Cofree1_2_1 shape=App(Var) bindingType=(ADT ["Data","Eq","Eq1"] [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeApp (TypeVar f$scope6) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope6), (TypeVar a)])])])])])
eq1Cofree1_2_1 := Call_Control_Comonad_Cofree_eq1Cofree(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd1_0, "Eq10"), gopurs_runtime.Value{}))
_ = eq1Cofree1_2_1
return gopurs_runtime.Value{Type: 9, IntVal: 1632188299, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord1[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
return eq1Cofree1_2_1
}), func(_dollar___unused_3 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return eq1Cofree1_2_1
}), gopurs_runtime.Func(func(dictOrd_3 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Ord_compare(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](gopurs_runtime.Apply(ordCofree1_1_0, dictOrd_3)))
})}))}
}

func Call_Control_Comonad_Cofree_semigroupCofree(dictApply_0_loop gopurs_runtime.Value, dictSemigroup_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
semigroupCofree:
for {
if false { continue semigroupCofree }
var dictApply_0 gopurs_runtime.Value = dictApply_0_loop
_ = dictApply_0
var dictSemigroup_1 gopurs_runtime.Value = dictSemigroup_1_loop
_ = dictSemigroup_1
return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer((&Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Control_Comonad_Cofree_deferCofree(), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictSemigroup_1, "append"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), x_2).UnsafePtr).V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), y_3).UnsafePtr).V0), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictApply_0, "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApply_0, "Functor0"), gopurs_runtime.Value{}), "map"), Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](Call_Control_Comonad_Cofree_semigroupCofree(dictApply_0, dictSemigroup_1))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), x_2).UnsafePtr).V1), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), y_3).UnsafePtr).V1)}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
})}))}
}
}

func Call_Control_Comonad_Cofree_monoidCofree(dictApplicative_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
monoidCofree:
for {
if false { continue monoidCofree }
var dictApplicative_0 gopurs_runtime.Value = dictApplicative_0_loop
_ = dictApplicative_0
// TAST (Let): semigroupCofree1_1_0 shape=App(Var) bindingType=Any
semigroupCofree1_1_0 := gopurs_runtime.Apply(Get_Control_Comonad_Cofree_semigroupCofree(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}))
_ = semigroupCofree1_1_0
return gopurs_runtime.Func(func(dictMonoid_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): mempty_3_1 shape=Other bindingType=(TypeVar a$scope201)
mempty_3_1 := gopurs_runtime.RecordGet(dictMonoid_2, "mempty")
_ = mempty_3_1
// TAST (Let): semigroupCofree2_4_2 shape=App(Other) bindingType=(ADT ["Data","Semigroup","Semigroup"] [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope201), (TypeApp (TypeVar f$scope200) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope200), (TypeVar a$scope201)])])])])])
semigroupCofree2_4_2 := gopurs_runtime.Apply(semigroupCofree1_1_0, gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_2, "Semigroup0"), gopurs_runtime.Value{}))
_ = semigroupCofree2_4_2
return gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer((&Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
return semigroupCofree2_4_2
}), func(_dollar___unused_5 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return semigroupCofree2_4_2
}), gopurs_runtime.Apply(Get_Control_Comonad_Cofree_deferCofree(), gopurs_runtime.Func(func(v_5 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{mempty_3_1, gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "pure"), gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Control_Comonad_Cofree_monoidCofree(dictApplicative_0), dictMonoid_2), "mempty"))}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))}))}
})
}
}

func Call_Control_Comonad_Cofree_comonadCofree(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): extendCofree1_1_0 shape=App(Var) bindingType=(ADT ["Control","Extend","Extend"] [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeApp (TypeVar f$scope213) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope213), (TypeVar a)])])])])])
extendCofree1_1_0 := Call_Control_Comonad_Cofree_extendCofree(dictFunctor_0)
_ = extendCofree1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 2886863693, UnsafePtr: unsafe.Pointer((&Constructor_Control_Comonad_Comonad[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return extendCofree1_1_0
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return extendCofree1_1_0
}), Get_Control_Comonad_Cofree_head()}))}
}

func Call_Control_Comonad_Cofree_explore(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): runFreeM_1_0 shape=App(Var) bindingType=(Func [(Func [(TypeApp (TypeVar f$scope174) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope174), (Func [(TypeVar a$scope176)] (TypeVar b$scope177))])]), (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope176), (TypeApp (TypeVar g$scope175) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar g$scope175), (TypeVar a$scope176)])])])])] (ADT ["Data","Tuple","Tuple"] [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope174), (Func [(TypeVar a$scope176)] (TypeVar b$scope177))]), (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope176), (TypeApp (TypeVar g$scope175) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar g$scope175), (TypeVar a$scope176)])])])])])), (ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope174), (Func [(TypeVar a$scope176)] (TypeVar b$scope177))]), (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope176), (TypeApp (TypeVar g$scope175) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar g$scope175), (TypeVar a$scope176)])])])])] (ADT ["Data","Tuple","Tuple"] [(Func [(TypeVar a$scope176)] (TypeVar b$scope177)), (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope176), (TypeApp (TypeVar g$scope175) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar g$scope175), (TypeVar a$scope176)])])])])]))
runFreeM_1_0 := Call_Control_Monad_Free_runFreeM(dictFunctor_0, gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]](Get_Control_Comonad_Cofree___cached_dict_0()))
_ = runFreeM_1_0
return gopurs_runtime.Func4(func(dictFunctor1_2 gopurs_runtime.Value, pair_3 gopurs_runtime.Value, m_4 gopurs_runtime.Value, w_5 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_6_1 shape=App(Var) bindingType=(ADT ["Data","Tuple","Tuple"] [(Func [(TypeVar a$scope176)] (TypeVar b$scope177)), (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope176), (TypeApp (TypeVar g$scope175) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar g$scope175), (TypeVar a$scope176)])])])])])
v_6_1 := gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{})), gopurs_runtime.Apply2(runFreeM_1_0, gopurs_runtime.Func(func(ff_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_monadStateStateT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))}), "state"), gopurs_runtime.Func(func(cof_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(pair_3, gopurs_runtime.Apply2(dictFunctor_0.V0, Get_Data_Tuple_Tuple(), ff_6), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), cof_7).UnsafePtr).V1)
}))
}), m_4), w_5)
_ = v_6_1
return gopurs_runtime.Apply((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6_1.UnsafePtr).V0, gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Control_Comonad_Cofree_comonadCofree(dictFunctor1_2), "extract"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6_1.UnsafePtr).V1))
})
}

func Call_Control_Comonad_Cofree_exploreM(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], dictFunctor1_1 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], dictMonadRec_2 *Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): runFreeM1_3_0 shape=App(Var) bindingType=(Func [(Func [(TypeApp (TypeVar f$scope154) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope154), (Func [(TypeVar a$scope156)] (TypeVar b$scope157))])]), (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope156), (TypeApp (TypeVar g$scope155) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar g$scope155), (TypeVar a$scope156)])])])])] (TypeApp (TypeVar m$scope158) [(ADT ["Data","Tuple","Tuple"] [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope154), (Func [(TypeVar a$scope156)] (TypeVar b$scope157))]), (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope156), (TypeApp (TypeVar g$scope155) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar g$scope155), (TypeVar a$scope156)])])])])])])), (ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope154), (Func [(TypeVar a$scope156)] (TypeVar b$scope157))]), (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope156), (TypeApp (TypeVar g$scope155) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar g$scope155), (TypeVar a$scope156)])])])])] (TypeApp (TypeVar m$scope158) [(ADT ["Data","Tuple","Tuple"] [(Func [(TypeVar a$scope156)] (TypeVar b$scope157)), (ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope156), (TypeApp (TypeVar g$scope155) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar g$scope155), (TypeVar a$scope156)])])])])])]))
runFreeM1_3_0 := Call_Control_Monad_Free_runFreeM(dictFunctor_0, gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_monadRecStateT(gopurs_runtime.Value{Type: 9, IntVal: 3709389635, UnsafePtr: unsafe.Pointer(dictMonadRec_2)})))
_ = runFreeM1_3_0
return gopurs_runtime.Func3(func(pair_4 gopurs_runtime.Value, m_5 gopurs_runtime.Value, w_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictMonadRec_2.V0, gopurs_runtime.Value{}), "Bind1"), gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), gopurs_runtime.Func(func(v_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_7.UnsafePtr).V0, gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Control_Comonad_Cofree_comonadCofree(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(dictFunctor1_1)}), "extract"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_7.UnsafePtr).V1))
}), gopurs_runtime.Apply3(runFreeM1_3_0, gopurs_runtime.Func2(func(ff_7 gopurs_runtime.Value, cof_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(pair_4, gopurs_runtime.Apply2(dictFunctor_0.V0, Get_Data_Tuple_Tuple(), ff_7), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), cof_8).UnsafePtr).V1)
}), m_5, w_6))
})
}

func Call_Control_Comonad_Cofree_buildCofree(dictFunctor_0_loop *Constructor_Data_Functor_Functor[gopurs_runtime.Value], k_1_loop gopurs_runtime.Value, s_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
buildCofree:
for {
if false { continue buildCofree }
var dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = dictFunctor_0_loop
_ = dictFunctor_0
var k_1 gopurs_runtime.Value = k_1_loop
_ = k_1
var s_2 gopurs_runtime.Value = s_2_loop
_ = s_2
return gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_4_0 shape=App(Other) bindingType=(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope222), (TypeApp (TypeVar f$scope220) [(TypeVar s$scope221)])])
__local_var_4_0 := gopurs_runtime.Apply(k_1, s_2)
_ = __local_var_4_0
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_0.UnsafePtr).V0, gopurs_runtime.Apply2(dictFunctor_0.V0, gopurs_runtime.Apply2(Get_Control_Comonad_Cofree_buildCofree(), gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(dictFunctor_0)}, k_1), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_0.UnsafePtr).V1)}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
}
}

func Call_Control_Comonad_Cofree_monadCofree(dictAlternative_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Monad[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_applicativeCofree(dictAlternative_0)
}), func(_dollar___unused_1 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_applicativeCofree(dictAlternative_0)
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_bindCofree(dictAlternative_0)
}), func(_dollar___unused_1 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_bindCofree(dictAlternative_0)
})}))}
}

func Call_Control_Comonad_Cofree_bindCofree(dictAlternative_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): Plus1_1_0 shape=App(Other) bindingType=Any
Plus1_1_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictAlternative_0, "Plus1"), gopurs_runtime.Value{})
_ = Plus1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_applyCofree(dictAlternative_0)
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_applyCofree(dictAlternative_0)
}), gopurs_runtime.Func2(func(fa_2 gopurs_runtime.Value, f_3 gopurs_runtime.Value) gopurs_runtime.Value {
var loop_4_1_16 gopurs_runtime.Value
_ = loop_4_1_16
var loop_4_1_16_cell *gopurs_runtime.Value
_ = loop_4_1_16_cell
// FALLBACK TCO: isLoop=false len=1
loop_4_1_16 = gopurs_runtime.Func(func(fa_prime__5 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): fh_6_2 shape=App(Other) bindingType=(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar b$scope235), (TypeApp (TypeVar f$scope230) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope230), (TypeVar b$scope235)])])])])
fh_6_2 := gopurs_runtime.Apply(f_3, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_prime__5).UnsafePtr).V0)
_ = fh_6_2
// TAST (Let): __local_var_7_3 shape=Other bindingType=(TypeVar b$scope235)
__local_var_7_3 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fh_6_2).UnsafePtr).V0
_ = __local_var_7_3
// TAST (Let): __local_var_8_4 shape=App(Other) bindingType=(TypeApp (TypeVar f$scope230) [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar b$scope235), (TypeApp (TypeVar f$scope230) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope230), (TypeVar b$scope235)])])])])])
__local_var_8_4 := gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Plus1_1_0, "Alt0"), gopurs_runtime.Value{}), "alt"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fh_6_2).UnsafePtr).V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Plus1_1_0, "Alt0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), (*loop_4_1_16_cell), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(Get_Data_Lazy_force(), fa_prime__5).UnsafePtr).V1))
_ = __local_var_8_4
return gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v_9 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{__local_var_7_3, __local_var_8_4}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
})
loop_4_1_16_cell = &loop_4_1_16
return gopurs_runtime.Apply(loop_4_1_16, fa_2)
})}))}
}

func Call_Control_Comonad_Cofree_applyCofree(dictAlternative_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): functorCofree1_1_0 shape=App(Var) bindingType=(ADT ["Data","Functor","Functor"] [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeApp (TypeVar f$scope237) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope237), (TypeVar a)])])])])])
functorCofree1_1_0 := Call_Control_Comonad_Cofree_functorCofree(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictAlternative_0, "Plus1"), gopurs_runtime.Value{}), "Alt0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))
_ = functorCofree1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return functorCofree1_1_0
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return functorCofree1_1_0
}), Call_Control_Monad_ap(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Call_Control_Comonad_Cofree_monadCofree(dictAlternative_0)))}))}
}

func Call_Control_Comonad_Cofree_applicativeCofree(dictAlternative_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): empty_1_0 shape=App(Var) bindingType=(TypeApp (TypeVar f$scope244) [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a$scope247), (TypeApp (TypeVar f$scope244) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope244), (TypeVar a$scope247)])])])])])
empty_1_0 := Call_Control_Plus_empty(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictAlternative_0, "Plus1"), gopurs_runtime.Value{}))
_ = empty_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_applyCofree(dictAlternative_0)
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_applyCofree(dictAlternative_0)
}), gopurs_runtime.Func(func(a_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{a_2, empty_1_0}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
})}))}
}

func Rebox_Control_Comonad_Cofree_2491554675_3725484264(in *Constructor_Data_FoldableWithIndex_FoldableWithIndex[int64, gopurs_runtime.Value]) *Constructor_Data_FoldableWithIndex_FoldableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_FoldableWithIndex_FoldableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Control_Comonad_Cofree_2773701683_2412140840(in *Constructor_Data_FunctorWithIndex_FunctorWithIndex[int64, gopurs_runtime.Value]) *Constructor_Data_FunctorWithIndex_FunctorWithIndex[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_FunctorWithIndex_FunctorWithIndex[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Control_Comonad_Cofree_2955889203_1812164904(in *Constructor_Data_TraversableWithIndex_TraversableWithIndex[int64, gopurs_runtime.Value]) *Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}


