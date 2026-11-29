package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Lens_Traversal_identity gopurs_runtime.Value
var once_Data_Lens_Traversal_identity sync.Once
func Get_Data_Lens_Traversal_identity() gopurs_runtime.Value {
	once_Data_Lens_Traversal_identity.Do(func() {
		cache_Data_Lens_Traversal_identity = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Traversal_identity(x_0_box)
})
	})
	return cache_Data_Lens_Traversal_identity
}

var cache_Data_Lens_Traversal_compose gopurs_runtime.Value
var once_Data_Lens_Traversal_compose sync.Once
func Get_Data_Lens_Traversal_compose() gopurs_runtime.Value {
	once_Data_Lens_Traversal_compose.Do(func() {
		cache_Data_Lens_Traversal_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Traversal_compose
}

var cache_Data_Lens_Traversal_under gopurs_runtime.Value
var once_Data_Lens_Traversal_under sync.Once
func Get_Data_Lens_Traversal_under() gopurs_runtime.Value {
	once_Data_Lens_Traversal_under.Do(func() {
		cache_Data_Lens_Traversal_under = gopurs_runtime.Apply2(Get_Data_Newtype_under(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Data_Lens_Traversal_under
}

var cache_Data_Lens_Traversal_compose1 gopurs_runtime.Value
var once_Data_Lens_Traversal_compose1 sync.Once
func Get_Data_Lens_Traversal_compose1() gopurs_runtime.Value {
	once_Data_Lens_Traversal_compose1.Do(func() {
		cache_Data_Lens_Traversal_compose1 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Traversal_compose1
}

var cache_Data_Lens_Traversal_unwrap gopurs_runtime.Value
var once_Data_Lens_Traversal_unwrap sync.Once
func Get_Data_Lens_Traversal_unwrap() gopurs_runtime.Value {
	once_Data_Lens_Traversal_unwrap.Do(func() {
		cache_Data_Lens_Traversal_unwrap = Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
	})
	return cache_Data_Lens_Traversal_unwrap
}

var cache_Data_Lens_Traversal_compose2 gopurs_runtime.Value
var once_Data_Lens_Traversal_compose2 sync.Once
func Get_Data_Lens_Traversal_compose2() gopurs_runtime.Value {
	once_Data_Lens_Traversal_compose2.Do(func() {
		cache_Data_Lens_Traversal_compose2 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Lens_Traversal_compose2
}

var cache_Data_Lens_Traversal_unwrap1 gopurs_runtime.Value
var once_Data_Lens_Traversal_unwrap1 sync.Once
func Get_Data_Lens_Traversal_unwrap1() gopurs_runtime.Value {
	once_Data_Lens_Traversal_unwrap1.Do(func() {
		cache_Data_Lens_Traversal_unwrap1 = Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}))
	})
	return cache_Data_Lens_Traversal_unwrap1
}

var cache_Data_Lens_Traversal_eq gopurs_runtime.Value
var once_Data_Lens_Traversal_eq sync.Once
func Get_Data_Lens_Traversal_eq() gopurs_runtime.Value {
	once_Data_Lens_Traversal_eq.Do(func() {
		cache_Data_Lens_Traversal_eq = Get_Data_Eq_eq__3020190905()
	})
	return cache_Data_Lens_Traversal_eq
}

var cache_Data_Lens_Traversal_identity1 gopurs_runtime.Value
var once_Data_Lens_Traversal_identity1 sync.Once
func Get_Data_Lens_Traversal_identity1() gopurs_runtime.Value {
	once_Data_Lens_Traversal_identity1.Do(func() {
		cache_Data_Lens_Traversal_identity1 = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Traversal_identity1(x_0_box)
})
	})
	return cache_Data_Lens_Traversal_identity1
}

var cache_Data_Lens_Traversal_join gopurs_runtime.Value
var once_Data_Lens_Traversal_join sync.Once
func Get_Data_Lens_Traversal_join() gopurs_runtime.Value {
	once_Data_Lens_Traversal_join.Do(func() {
		cache_Data_Lens_Traversal_join = gopurs_runtime.Func2(func(m_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Traversal_join(m_0_box, x_1_box)
})
	})
	return cache_Data_Lens_Traversal_join
}

var cache_Data_Lens_Traversal_traversed gopurs_runtime.Value
var once_Data_Lens_Traversal_traversed sync.Once
func Get_Data_Lens_Traversal_traversed() gopurs_runtime.Value {
	once_Data_Lens_Traversal_traversed.Do(func() {
		cache_Data_Lens_Traversal_traversed = gopurs_runtime.Func(func(dictTraversable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Traversal_traversed(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](dictTraversable_0_box))
})
	})
	return cache_Data_Lens_Traversal_traversed
}

var cache_Data_Lens_Traversal_traverseOf gopurs_runtime.Value
var once_Data_Lens_Traversal_traverseOf sync.Once
func Get_Data_Lens_Traversal_traverseOf() gopurs_runtime.Value {
	once_Data_Lens_Traversal_traverseOf.Do(func() {
		cache_Data_Lens_Traversal_traverseOf = Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
	})
	return cache_Data_Lens_Traversal_traverseOf
}

var cache_Data_Lens_Traversal_sequenceOf gopurs_runtime.Value
var once_Data_Lens_Traversal_sequenceOf sync.Once
func Get_Data_Lens_Traversal_sequenceOf() gopurs_runtime.Value {
	once_Data_Lens_Traversal_sequenceOf.Do(func() {
		cache_Data_Lens_Traversal_sequenceOf = gopurs_runtime.Func(func(t_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Traversal_sequenceOf(t_0_box)
})
	})
	return cache_Data_Lens_Traversal_sequenceOf
}

var cache_Data_Lens_Traversal_itraverseOf gopurs_runtime.Value
var once_Data_Lens_Traversal_itraverseOf sync.Once
func Get_Data_Lens_Traversal_itraverseOf() gopurs_runtime.Value {
	once_Data_Lens_Traversal_itraverseOf.Do(func() {
		cache_Data_Lens_Traversal_itraverseOf = gopurs_runtime.Func(func(t_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Traversal_itraverseOf(t_0_box)
})
	})
	return cache_Data_Lens_Traversal_itraverseOf
}

var cache_Data_Lens_Traversal_iforOf gopurs_runtime.Value
var once_Data_Lens_Traversal_iforOf sync.Once
func Get_Data_Lens_Traversal_iforOf() gopurs_runtime.Value {
	once_Data_Lens_Traversal_iforOf.Do(func() {
		cache_Data_Lens_Traversal_iforOf = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Function_flip(), Get_Data_Lens_Traversal_itraverseOf())
	})
	return cache_Data_Lens_Traversal_iforOf
}

var cache_Data_Lens_Traversal_failover gopurs_runtime.Value
var once_Data_Lens_Traversal_failover sync.Once
func Get_Data_Lens_Traversal_failover() gopurs_runtime.Value {
	once_Data_Lens_Traversal_failover.Do(func() {
		cache_Data_Lens_Traversal_failover = gopurs_runtime.Func(func(dictAlternative_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Traversal_failover(gopurs_runtime.CoerceToStruct[Constructor_Control_Alternative_Alternative[gopurs_runtime.Value]](dictAlternative_0_box))
})
	})
	return cache_Data_Lens_Traversal_failover
}

var cache_Data_Lens_Traversal_elementsOf gopurs_runtime.Value
var once_Data_Lens_Traversal_elementsOf sync.Once
func Get_Data_Lens_Traversal_elementsOf() gopurs_runtime.Value {
	once_Data_Lens_Traversal_elementsOf.Do(func() {
		cache_Data_Lens_Traversal_elementsOf = gopurs_runtime.Func3(func(dictWander_0_box gopurs_runtime.Value, tr_1_box gopurs_runtime.Value, pr_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Traversal_elementsOf(gopurs_runtime.CoerceToStruct[Constructor_Data_Lens_Internal_Wander_Wander[gopurs_runtime.Value]](dictWander_0_box), tr_1_box, pr_2_box)
})
	})
	return cache_Data_Lens_Traversal_elementsOf
}

var cache_Data_Lens_Traversal_element gopurs_runtime.Value
var once_Data_Lens_Traversal_element sync.Once
func Get_Data_Lens_Traversal_element() gopurs_runtime.Value {
	once_Data_Lens_Traversal_element.Do(func() {
		cache_Data_Lens_Traversal_element = gopurs_runtime.Func(func(dictWander_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Traversal_element(gopurs_runtime.CoerceToStruct[Constructor_Data_Lens_Internal_Wander_Wander[gopurs_runtime.Value]](dictWander_0_box))
})
	})
	return cache_Data_Lens_Traversal_element
}

var cache_Data_Lens_Traversal_cloneTraversal gopurs_runtime.Value
var once_Data_Lens_Traversal_cloneTraversal sync.Once
func Get_Data_Lens_Traversal_cloneTraversal() gopurs_runtime.Value {
	once_Data_Lens_Traversal_cloneTraversal.Do(func() {
		cache_Data_Lens_Traversal_cloneTraversal = gopurs_runtime.Func2(func(l_0_box gopurs_runtime.Value, dictWander_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Traversal_cloneTraversal(l_0_box, dictWander_1_box)
})
	})
	return cache_Data_Lens_Traversal_cloneTraversal
}

var cache_Data_Lens_Traversal_both gopurs_runtime.Value
var once_Data_Lens_Traversal_both sync.Once
func Get_Data_Lens_Traversal_both() gopurs_runtime.Value {
	once_Data_Lens_Traversal_both.Do(func() {
		cache_Data_Lens_Traversal_both = gopurs_runtime.Func(func(dictBitraversable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Traversal_both(gopurs_runtime.CoerceToStruct[Constructor_Data_Bitraversable_Bitraversable[gopurs_runtime.Value]](dictBitraversable_0_box))
})
	})
	return cache_Data_Lens_Traversal_both
}

func Call_Data_Lens_Traversal_identity(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Lens_Traversal_identity1(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Lens_Traversal_join(m_0 gopurs_runtime.Value, x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(m_0, x_1, x_1)
}

func Call_Data_Lens_Traversal_traversed(dictTraversable_0 *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): traverse_1_0 shape=App(Var) bindingType=Any
traverse_1_0 := Call_Data_Traversable_traverse(dictTraversable_0)
_ = traverse_1_0
return gopurs_runtime.Func(func(dictWander_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictWander_2, "wander"), gopurs_runtime.Func(func(dictApplicative_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(traverse_1_0, dictApplicative_3)
}))
})
}

func Call_Data_Lens_Traversal_sequenceOf(t_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Data_Lens_Traversal_traverseOf(), t_0, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_1
}))
}

func Call_Data_Lens_Traversal_itraverseOf(t_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Call_Safe_Coerce_coerce(gopurs_runtime.Value{}), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), t_0, Get_Data_Lens_Internal_Indexed_Indexed())), Get_Data_Tuple_uncurry())
}

func Call_Data_Lens_Traversal_failover(dictAlternative_0 *Constructor_Control_Alternative_Alternative[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): empty_1_0 shape=App(Var) bindingType=(TypeApp (TypeVar f$scope72) [(TypeVar t$scope74)])
empty_1_0 := Call_Control_Plus_empty(gopurs_runtime.Apply(dictAlternative_0.V1, gopurs_runtime.Value{}))
_ = empty_1_0
return gopurs_runtime.Func3(func(t_2 gopurs_runtime.Value, f_3 gopurs_runtime.Value, s_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_5_1 shape=App(Var) bindingType=(ADT ["Data","Tuple","Tuple"] [Boolean, (TypeVar t$scope74)])
v_5_1 := gopurs_runtime.Apply2(Call_Safe_Coerce_coerce(gopurs_runtime.Value{}), gopurs_runtime.Apply(t_2, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Tuple_Tuple(), gopurs_runtime.Bool(true)), f_3)), s_4)
_ = v_5_1
var __t2 gopurs_runtime.Value
{
if ((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_5_1.UnsafePtr).V0.IntVal) != (0) {
__t2 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictAlternative_0.V0, gopurs_runtime.Value{}), "pure"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_5_1.UnsafePtr).V1)
goto end_branch_2
} else {

}
}
{
__t2 = empty_1_0
}
end_branch_2:
return __t2
})
}

func Call_Data_Lens_Traversal_elementsOf(dictWander_0 *Constructor_Data_Lens_Internal_Wander_Wander[gopurs_runtime.Value], tr_1 gopurs_runtime.Value, pr_2 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Indexed_iwander(gopurs_runtime.Func(func(dictApplicative_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): tr1_4_0 shape=App(Other) bindingType=(Func [(TypeApp (Func [(TypeVar a)] (TypeApp (TypeVar f) [(TypeVar b)])) [(TypeVar f$scope96), (ADT ["Data","Tuple","Tuple"] [(TypeVar i$scope92), (TypeVar a$scope95)]), (TypeVar a$scope95)])] (TypeApp (Func [(TypeVar a)] (TypeApp (TypeVar f) [(TypeVar b)])) [(TypeVar f$scope96), (TypeVar s$scope93), (TypeVar t$scope94)]))
tr1_4_0 := gopurs_runtime.Apply(tr_1, Call_Data_Lens_Internal_Wander_wanderStar(dictApplicative_3))
_ = tr1_4_0
return gopurs_runtime.Func(func(f_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{})), gopurs_runtime.Apply(tr1_4_0, gopurs_runtime.Func(func(v_6 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (gopurs_runtime.Apply(pr_2, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V0).IntVal) != (0) {
__t1 = gopurs_runtime.Apply2(f_5, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V1)
goto end_branch_1
} else {

}
}
{
__t1 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_3, "pure"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V1)
}
end_branch_1:
return __t1
})))
})
}), gopurs_runtime.Value{Type: 9, IntVal: 3064239113, UnsafePtr: unsafe.Pointer(dictWander_0)})
}

func Call_Data_Lens_Traversal_element(dictWander_0 *Constructor_Data_Lens_Internal_Wander_Wander[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): unIndex_1_0 shape=App(Var) bindingType=(Func [(Func [(TypeApp (TypeVar p$scope110) [(ADT ["Data","Tuple","Tuple"] [Int, (TypeVar a$scope113)]), (TypeVar a$scope113)])] (TypeApp (TypeVar p$scope110) [(TypeVar s$scope111), (TypeVar t$scope112)])), (TypeApp (TypeVar p$scope110) [(TypeVar a$scope113), (TypeVar a$scope113)])] (TypeApp (TypeVar p$scope110) [(TypeVar s$scope111), (TypeVar t$scope112)]))
unIndex_1_0 := gopurs_runtime.Apply(Get_Data_Lens_Indexed_unIndex(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictWander_0.V0, gopurs_runtime.Value{}), "Profunctor0"), gopurs_runtime.Value{}))
_ = unIndex_1_0
return gopurs_runtime.Func2(func(n_2 gopurs_runtime.Value, tr_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(unIndex_1_0, Call_Data_Lens_Traversal_elementsOf(dictWander_0, gopurs_runtime.Func(func(dictWander1_4 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Indexed_positions(gopurs_runtime.Func(func(dictWander2_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(tr_3, dictWander2_5)
}), dictWander1_4)
}), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool((v_4.IntVal) == (n_2.IntVal))
})))
})
}

func Call_Data_Lens_Traversal_cloneTraversal(l_0 gopurs_runtime.Value, dictWander_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictWander_1, "wander"), gopurs_runtime.Func(func(dictApplicative_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(l_0, gopurs_runtime.Func2(func(dictApplicative1_3 gopurs_runtime.Value, x_4 gopurs_runtime.Value) gopurs_runtime.Value {
return x_4
}), dictApplicative_2)
}))
}

func Call_Data_Lens_Traversal_both(dictBitraversable_0 *Constructor_Data_Bitraversable_Bitraversable[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): bitraverse_1_0 shape=App(Var) bindingType=Any
bitraverse_1_0 := Call_Data_Bitraversable_bitraverse(dictBitraversable_0)
_ = bitraverse_1_0
return gopurs_runtime.Func(func(dictWander_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictWander_2, "wander"), gopurs_runtime.Func(func(dictApplicative_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_4_1 shape=App(Other) bindingType=(Func [(Func [(TypeVar a$scope140)] (TypeApp (TypeVar f$scope143) [(TypeVar b$scope141)])), (Func [(TypeVar a$scope140)] (TypeApp (TypeVar f$scope143) [(TypeVar b$scope141)])), (TypeApp (TypeVar r$scope139) [(TypeVar a$scope140), (TypeVar a$scope140)])] (TypeApp (TypeVar f$scope143) [(TypeApp (TypeVar r$scope139) [(TypeVar b$scope141), (TypeVar b$scope141)])]))
__local_var_4_1 := gopurs_runtime.Apply(bitraverse_1_0, dictApplicative_3)
_ = __local_var_4_1
return gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(__local_var_4_1, x_5, x_5)
})
}))
})
}


