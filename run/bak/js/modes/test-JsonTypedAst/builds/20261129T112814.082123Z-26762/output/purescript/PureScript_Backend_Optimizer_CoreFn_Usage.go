package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_go__append gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_go__append sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_go__append() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_go__append.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_go__append = Get_Data_Semigroup_concatArray()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_go__append
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_append__2431527785 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_append__2431527785 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_append__2431527785() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_append__2431527785.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_append__2431527785 = gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array(Call_PureScript_Backend_Optimizer_CoreFn_Usage_append__2431527785(gopurs_runtime.ArrayValues(__eta_norm_1_0_box), gopurs_runtime.ArrayValues(__eta_norm_0_1_box)))
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_append__2431527785
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_go__map gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_go__map sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_go__map() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_go__map.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_go__map = Get_Data_Functor_map__702596148()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_go__map
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_map1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_map1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_map1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_map1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_map1 = Get_Data_Functor_map__550203690()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_map1
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_applicativeStateT gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_applicativeStateT sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_applicativeStateT() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_applicativeStateT.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_applicativeStateT = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_applicativeStateT
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_pure gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_pure sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_pure() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_pure.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_pure = gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()), "pure")
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_pure
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_bindStateT gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_bindStateT sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_bindStateT() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_bindStateT.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_bindStateT = Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_bindStateT
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_discard gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_discard sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_discard() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_discard.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_discard = Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither())))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_discard
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_map2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_map2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_map2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_map2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_map2 = Get_Data_Functor_map__3850629130()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_map2
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_ gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_ sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_ = gopurs_runtime.Apply(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_0())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1146820559_1680800814(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1680800814_1146820559(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableMaybe()))))})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_discard1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_discard1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_discard1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_discard1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_discard1 = Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither())))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_discard1
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_unless gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_unless sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_unless() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_unless.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_unless = func() gopurs_runtime.Value {
// TAST (Let): __local_var_0_0 shape=App(Var) bindingType=Any
__local_var_0_0 := Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
_ = __local_var_0_0
return gopurs_runtime.Func2(func(v_1 gopurs_runtime.Value, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if ((v_1.IntVal) != (0)) != (true) {
__t1 = v1_2
goto end_branch_1
} else {

}
}
{
if (v_1.IntVal) != (0) {
__t1 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "pure"), Get_Data_Unit_unit())
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
})
}()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_unless
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_eq gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_eq sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_eq() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_eq.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_eq = Get_Data_Eq_eq__3127643060()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_eq
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_bind gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_bind sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_bind() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_bind.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_bind = gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()), "bind")
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_bind
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_get gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_get sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_get() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_get.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_get = Call_Control_Monad_State_Class_get(Call_Control_Monad_State_Trans_monadStateStateT(Get_Data_Either_monadEither()))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_get
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_when gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_when sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_when() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_when.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_when = func() gopurs_runtime.Value {
// TAST (Let): __local_var_0_0 shape=App(Var) bindingType=Any
__local_var_0_0 := Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
_ = __local_var_0_0
return gopurs_runtime.Func2(func(v_1 gopurs_runtime.Value, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (v_1.IntVal) != (0) {
__t1 = v1_2
goto end_branch_1
} else {

}
}
__t1 = Call_PureScript_Backend_Optimizer_CoreFn_Usage___gopurs_cold_branch_0(__local_var_0_0)
end_branch_1:
return __t1
})
}()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_when
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_member gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_member sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_member() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_member.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_member = Get_Data_Set_member__216115653()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_member
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_modify_ gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_modify_ sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_modify_() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_modify_.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_modify_ = gopurs_runtime.Apply(Get_Control_Monad_State_Class_modify_(), Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_1())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_modify_
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_insert gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_insert sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_insert() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_insert.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_insert = Get_Data_Set_insert__4136169028()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_insert
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_pure1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_pure1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_pure1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_pure1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_pure1 = Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_pure1
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_insert1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_insert1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_insert1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_insert1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_insert1 = Get_Data_Map_Internal_insert__733280988()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_insert1
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_voidLeft gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_voidLeft sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_voidLeft() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_voidLeft.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_voidLeft = func() gopurs_runtime.Value {
// TAST (Let): __local_var_0_0 shape=App(Var) bindingType=Any
__local_var_0_0 := Call_Control_Monad_State_Trans_functorStateT(Get_Data_Either_functorEither())
_ = __local_var_0_0
return gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_0, "map"), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
}), f_1)
})
}()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_voidLeft
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_bind1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_bind1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_bind1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_bind1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_bind1 = gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()), "bind")
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_bind1
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_monadStateT gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_monadStateT sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_monadStateT() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_monadStateT.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_monadStateT = Call_Control_Monad_State_Trans_monadStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_monadStateT
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_foldM gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_foldM sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_foldM() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_foldM.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_foldM = func() gopurs_runtime.Value {
// TAST (Let): __local_var_0_0 shape=Var bindingType=(ADT ["Control","Monad","Monad"] [(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [(TypeVar a), (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))])
__local_var_0_0 := Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_2()
_ = __local_var_0_0
return gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, b0_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Data_Foldable_foldlArray(), gopurs_runtime.Func2(func(b_3 gopurs_runtime.Value, a_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "Bind1"), gopurs_runtime.Value{}), "bind"), b_3, gopurs_runtime.Func(func(a_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(f_1, a_5, a_4)
}))
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), b0_2))
})
}()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_foldM
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_1 = gopurs_runtime.Apply(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_3())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1146820559_1680800814(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1680800814_1146820559(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableMaybe()))))})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_1
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_join gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_join sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_join() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_join.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_join = Get_Control_Bind_join__340211755()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_join
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_lookup gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_lookup sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_lookup() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_lookup.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_lookup = Get_Data_Map_Internal_lookup__1133342101()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_lookup
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_eq1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_eq1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_eq1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_eq1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_eq1 = Get_Data_Eq_eq__770074855()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_eq1
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_bind2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_bind2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_bind2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_bind2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_bind2 = gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()), "bind")
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_bind2
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_2 = gopurs_runtime.Apply(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_4())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_foldableLiteral()))})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_2
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_3 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_3 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_3() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_3.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_3 = gopurs_runtime.Apply(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_5())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_3
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_compose gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_compose sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_compose() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_compose.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_compose
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_4 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_4 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_4() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_4.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_4 = gopurs_runtime.Apply(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_6())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_4
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_5 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_5 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_5() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_5.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_5 = gopurs_runtime.Apply(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_7())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_5
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_foldM1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_foldM1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_foldM1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_foldM1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_foldM1 = func() gopurs_runtime.Value {
// TAST (Let): __local_var_0_0 shape=Var bindingType=(ADT ["Control","Monad","Monad"] [(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [(TypeVar a), (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))])
__local_var_0_0 := Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_8()
_ = __local_var_0_0
return gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, b0_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Data_Foldable_foldlArray(), gopurs_runtime.Func2(func(b_3 gopurs_runtime.Value, a_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "Bind1"), gopurs_runtime.Value{}), "bind"), b_3, gopurs_runtime.Func(func(a_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(f_1, a_5, a_4)
}))
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), b0_2))
})
}()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_foldM1
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_6 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_6 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_6() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_6.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_6 = gopurs_runtime.Apply(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_9())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_6
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_pure2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_pure2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_pure2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_pure2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_pure2 = gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()), "pure")
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_pure2
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_foldM2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_foldM2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_foldM2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_foldM2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_foldM2 = func() gopurs_runtime.Value {
// TAST (Let): __local_var_0_0 shape=Var bindingType=(ADT ["Control","Monad","Monad"] [(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [(TypeVar a), (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))])
__local_var_0_0 := Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_10()
_ = __local_var_0_0
return gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, b0_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Data_Foldable_foldlArray(), gopurs_runtime.Func2(func(b_3 gopurs_runtime.Value, a_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "Bind1"), gopurs_runtime.Value{}), "bind"), b_3, gopurs_runtime.Func(func(a_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(f_1, a_5, a_4)
}))
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), b0_2))
})
}()
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_foldM2
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_7 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_7 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_7() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_7.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_7 = gopurs_runtime.Apply(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_11())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_7
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_evalStateT gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_evalStateT sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_evalStateT() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_evalStateT.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_evalStateT = gopurs_runtime.Apply(Get_Control_Monad_State_Trans_evalStateT(), Get_Data_Either_functorEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_evalStateT
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_8 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_8 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_8() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_8.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_8 = gopurs_runtime.Apply(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_12())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_8
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_9 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_9 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_9() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_9.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_9 = gopurs_runtime.Apply(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_13())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_traverse_9
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_usage gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_usage sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_usage() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_usage.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_usage = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_PureScript_Backend_Optimizer_CoreFn_Usage_usage(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := v_0_box
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}())
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_0, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_154567808_3094389156(orig.bindingUsage))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4260533713_3094389156(orig.variableUse))})
				}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_usage
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues = gopurs_runtime.Apply2(Call_Data_Foldable_foldlDefault(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_foldableLiteral())), gopurs_runtime.Func2(func(items_0 gopurs_runtime.Value, item_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), items_0, gopurs_runtime.Array([]gopurs_runtime.Value{item_1}))
}), gopurs_runtime.Array([]gopurs_runtime.Value{}))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues__1456550311 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues__1456550311 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues__1456550311() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues__1456550311.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues__1456550311 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array(Call_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues__1456550311(__eta_norm_0_0_box))
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues__1456550311
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsage gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsage sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsage() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsage.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsage = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsage(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := v_0_box
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}())
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_2, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_3, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_3, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsage
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsageModule gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsageModule sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsageModule() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsageModule.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsageModule = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsageModule(func() struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
} {
					orig := v_0_box
					_ = orig
					clone := struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}{}
					clone.classDecls = func() []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "classDecls"))
					unboxed := make([]struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					orig := v
					_ = orig
					clone := struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}{}
					clone.methods = func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "methods"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}()
					clone.comments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "comments"))
					clone.dataDecls = func() []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "dataDecls"))
					unboxed := make([]struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					orig := v
					_ = orig
					clone := struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}{}
					clone.constructors = func() []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "constructors"))
					unboxed := make([]struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					orig := v
					_ = orig
					clone := struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}{}
					clone.fields = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "fields"))
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					return clone
				}() }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}()
					clone.decls = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "decls"))
					clone.exports = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "exports"))
					clone.foreign = gopurs_runtime.RecordGet(orig, "foreign")
					clone.imports = func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "imports"))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.reExports = func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "reExports"))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport, len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport](v) }
					return unboxed
				}()
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					return clone
				}())
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
					arr := orig.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_4, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Array(orig.comments), func() gopurs_runtime.Value {
					arr := orig.dataDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_5, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_6, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Array(orig.decls), func() gopurs_runtime.Value {
					arr := orig.exports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}(), orig.foreign, func() gopurs_runtime.Value {
					arr := orig.imports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_2, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_3, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_3, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsageModule
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Control_Monad_Error_Class_throwError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Call_Control_Monad_State_Trans_monadThrowStateT(Get_Control_Monad_Error_Class_monadThrowEither()))), Get_Data_Argonaut_Decode_Error_TypeMismatch())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage__785583397 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage__785583397 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage__785583397() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage__785583397.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage__785583397 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage__785583397(__eta_norm_0_0_box.StrVal())
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage__785583397
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_plain gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_plain sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_plain() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_plain.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_plain = gopurs_runtime.Func(func(ann_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := ann_0_box
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}())
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_plain
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_register gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_register sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_register() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_register.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_register = gopurs_runtime.Func4(func(moduleName_0_box gopurs_runtime.Value, scope_1_box gopurs_runtime.Value, ann_2_box gopurs_runtime.Value, ident_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_register(moduleName_0_box.StrVal(), scope_1_box, func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := ann_2_box
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}(), ident_3_box.StrVal())
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_register
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_binder gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_binder sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_binder() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_binder.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_binder = gopurs_runtime.Func3(func(moduleName_0_box gopurs_runtime.Value, scope_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_binder(moduleName_0_box.StrVal(), scope_1_box, v_2_box)
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_binder
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_expression gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_expression sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_expression() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_expression.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_expression = gopurs_runtime.Func3(func(moduleName_0_box gopurs_runtime.Value, scope_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0_box.StrVal(), scope_1_box, v_2_box)
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_expression
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_bindings gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_bindings sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_bindings() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_bindings.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_bindings = gopurs_runtime.Func(func(moduleName_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_bindings(moduleName_0_box.StrVal())
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_bindings
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_alternative gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_alternative sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_alternative() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_alternative.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_alternative = gopurs_runtime.Func3(func(moduleName_0_box gopurs_runtime.Value, scope_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_alternative(moduleName_0_box.StrVal(), scope_1_box, Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1854430756_3448941449(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]](v_2_box)))
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_alternative
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModulePS gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModulePS sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModulePS() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModulePS.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModulePS = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModulePS(func() struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
} {
					orig := v_0_box
					_ = orig
					clone := struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}{}
					clone.classDecls = func() []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "classDecls"))
					unboxed := make([]struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					orig := v
					_ = orig
					clone := struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}{}
					clone.methods = func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "methods"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}()
					clone.comments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "comments"))
					clone.dataDecls = func() []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "dataDecls"))
					unboxed := make([]struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					orig := v
					_ = orig
					clone := struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}{}
					clone.constructors = func() []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "constructors"))
					unboxed := make([]struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					orig := v
					_ = orig
					clone := struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}{}
					clone.fields = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "fields"))
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					return clone
				}() }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}()
					clone.decls = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "decls"))
					clone.exports = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "exports"))
					clone.foreign = gopurs_runtime.RecordGet(orig, "foreign")
					clone.imports = func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "imports"))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.reExports = func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "reExports"))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport, len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport](v) }
					return unboxed
				}()
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					return clone
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModulePS
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModule gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModule sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModule() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModule.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModule = gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModuleImpl(), Get_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModulePS())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModule
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_0 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_0 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_0() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_0.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_0 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_0
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_1 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_1 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_1() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_1.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_1 = Call_Control_Monad_State_Trans_monadStateStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_1
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_2 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_2 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_2() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_2.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_2 = Call_Control_Monad_State_Trans_monadStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_2
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_3 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_3 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_3() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_3.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_3 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_3
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_4 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_4 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_4() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_4.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_4 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_4
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_5 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_5 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_5() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_5.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_5 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_5
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_6 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_6 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_6() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_6.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_6 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_6
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_7 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_7 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_7() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_7.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_7 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_7
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_8 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_8 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_8() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_8.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_8 = Call_Control_Monad_State_Trans_monadStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_8
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_9 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_9 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_9() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_9.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_9 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_9
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_10 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_10 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_10() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_10.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_10 = Call_Control_Monad_State_Trans_monadStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_10
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_11 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_11 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_11() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_11.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_11 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_11
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_12 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_12 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_12() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_12.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_12 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_12
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_13 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_13 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_13() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_13.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_13 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_13
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_14 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_14 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_14() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_14.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_14 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_14
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_15 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_15 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_15() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_15.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_15 = Call_Data_Ord_ordRecord(gopurs_runtime.Value{}, gopurs_runtime.Apply3(Call_Data_Ord_ordRecordCons(gopurs_runtime.Apply3(Call_Data_Ord_ordRecordCons(Get_Data_Ord_ordRecordNil()), gopurs_runtime.Value{}, Get_PureScript_Backend_Optimizer_CoreFn_moduleNameIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2406510097_4177771502(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString()))))})), gopurs_runtime.Value{}, Get_PureScript_Backend_Optimizer_CoreFn_bindingIdIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3308271157_4177771502(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt()))))}))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_15
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_16 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_16 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_16() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_16.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_16 = Call_Data_Ord_ordRecord(gopurs_runtime.Value{}, gopurs_runtime.Apply3(Call_Data_Ord_ordRecordCons(gopurs_runtime.Apply3(Call_Data_Ord_ordRecordCons(Get_Data_Ord_ordRecordNil()), gopurs_runtime.Value{}, Get_PureScript_Backend_Optimizer_CoreFn_moduleNameIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2406510097_4177771502(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString()))))})), gopurs_runtime.Value{}, Get_PureScript_Backend_Optimizer_CoreFn_bindingIdIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3308271157_4177771502(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt()))))}))
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_16
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_17 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_17 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_17() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_17.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_17 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_17
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_18 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_18 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_18() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_18.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_18 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_18
}

var cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_19 gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_19 sync.Once
func Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_19() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_19.Do(func() {
		cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_19 = Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
	})
	return cache_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_19
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_append__2431527785(__eta_norm_1_0_loop []gopurs_runtime.Value, __eta_norm_0_1_loop []gopurs_runtime.Value) []gopurs_runtime.Value {
append__2431527785:
for {
if false { continue append__2431527785 }
var __eta_norm_1_0 []gopurs_runtime.Value = __eta_norm_1_0_loop
_ = __eta_norm_1_0
var __eta_norm_0_1 []gopurs_runtime.Value = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.Array(__eta_norm_1_0), gopurs_runtime.Array(__eta_norm_0_1)))
}
}

//go:noinline
func Call_PureScript_Backend_Optimizer_CoreFn_Usage___gopurs_cold_branch_0(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(cold_arg_0, "pure"), Get_Data_Unit_unit())
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_usage(v_0 struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}) struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
} {
var __t2 struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}
{
var __t_tag_0 *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}] = v_0.sourceUsage
_ = __t_tag_0
if (__t_tag_0 == nil) {
__t2 = struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}{Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))})), Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}))}
goto end_branch_2
} else {

}
}
{
var __t_tag_1 *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}] = v_0.sourceUsage
_ = __t_tag_1
if (__t_tag_1 != nil) {
__t2 = (v_0.sourceUsage).V0
goto end_branch_2
} else {

}
}
{
__t2 = func() struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
} { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_literalValues__1456550311(__eta_norm_0_0_loop gopurs_runtime.Value) []gopurs_runtime.Value {
literalValues__1456550311:
for {
if false { continue literalValues__1456550311 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.ArrayValues(gopurs_runtime.Apply3(Call_Data_Foldable_foldlDefault(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_foldableLiteral())), gopurs_runtime.Func2(func(items_1 gopurs_runtime.Value, item_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), items_1, gopurs_runtime.Array([]gopurs_runtime.Value{item_2}))
}), gopurs_runtime.Array([]gopurs_runtime.Value{}), __eta_norm_0_0))
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsage(v_0 struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}) struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
return func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
clone := v_0
clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}; V1 bool}{struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_0, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_154567808_3094389156(orig.bindingUsage))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4260533713_3094389156(orig.variableUse))})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
return clone
}()
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsageModule(v_0 struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}) struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
} {
arrayIntrinsic_arg_0 := gopurs_runtime.Apply(Get_Data_Functor_map__550203690(), Get_PureScript_Backend_Optimizer_CoreFn_Usage_invalidateSourceUsage())
_ = arrayIntrinsic_arg_0
_ = arrayIntrinsic_arg_0
arrayIntrinsic_arg_1 := gopurs_runtime.Array(v_0.decls)
_ = arrayIntrinsic_arg_1
_ = arrayIntrinsic_arg_1
return func() struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
} {
clone := v_0
clone.decls = gopurs_runtime.ArrayValues(gopurs_runtime.Array(func() []gopurs_runtime.Value {
arr_val_arrayMap1 := arrayIntrinsic_arg_1
_ = arr_val_arrayMap1
_ = arr_val_arrayMap1
arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
_ = arrayIntrinsic_callback_2
arr_go_arrayMap1 := gopurs_runtime.ArrayValues(arr_val_arrayMap1)
_ = arr_go_arrayMap1
res_go_arrayMap1 := make([]gopurs_runtime.Value, len(arr_go_arrayMap1))
_ = res_go_arrayMap1
for i_arrayMap1, v_arrayMap1 := range arr_go_arrayMap1 {
res_go_arrayMap1[i_arrayMap1] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, v_arrayMap1)
}
return res_go_arrayMap1
}()))
return clone
}()
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_failUsage__785583397(__eta_norm_0_0_loop string) gopurs_runtime.Value {
failUsage__785583397:
for {
if false { continue failUsage__785583397 }
var __eta_norm_0_0 string = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Control_Monad_Error_Class_throwError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Call_Control_Monad_State_Trans_monadThrowStateT(Get_Control_Monad_Error_Class_monadThrowEither()))), Get_Data_Argonaut_Decode_Error_TypeMismatch(), gopurs_runtime.Str(__eta_norm_0_0))
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(ann_0 struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}) gopurs_runtime.Value {
var __t3 struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}
{
var __t_tag_1 *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}] = ann_0.sourceUsage
_ = __t_tag_1
if (__t_tag_1 == nil) {
__t3 = struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}{Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))})), Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}))}
goto end_branch_3
} else {

}
}
{
var __t_tag_2 *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}] = ann_0.sourceUsage
_ = __t_tag_2
if (__t_tag_2 != nil) {
__t3 = (ann_0.sourceUsage).V0
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
} { panic("Failed pattern match") }()
}
end_branch_3:
// TAST (Let): v_1_0 shape=Branch(LitRecord, Other, def=Other) bindingType=(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))
v_1_0 := __t3
_ = v_1_0
var __t7 gopurs_runtime.Value
{
var __t_tag_4 *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}] = v_1_0.bindingUsage
_ = __t_tag_4
var __t_and_6 bool = false
if (__t_tag_4 == nil) {
var __t_tag_5 *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}] = v_1_0.variableUse
_ = __t_tag_5
__t_and_6 = (__t_tag_5 == nil)
} else {

}
if __t_and_6 {
__t7 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()), "pure"), Get_Data_Unit_unit())
goto end_branch_7
} else {

}
}
{
__t7 = gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Control_Monad_Error_Class_throwError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Call_Control_Monad_State_Trans_monadThrowStateT(Get_Control_Monad_Error_Class_monadThrowEither()))), Get_Data_Argonaut_Decode_Error_TypeMismatch(), gopurs_runtime.StrWithCodeUnits("source usage facts on a nonlocal annotation", 43))
}
end_branch_7:
return __t7
}

//go:noinline
func Call_PureScript_Backend_Optimizer_CoreFn_Usage___gopurs_cold_branch_1(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(cold_arg_0, "pure"), Get_Data_Unit_unit())
}

//go:noinline
func Call_PureScript_Backend_Optimizer_CoreFn_Usage___gopurs_cold_branch_2(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(cold_arg_0, "pure"), Get_Data_Unit_unit())
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_register(moduleName_0 string, scope_1 gopurs_runtime.Value, ann_2 struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}, ident_3 string) gopurs_runtime.Value {
var __t3 struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}
{
var __t_tag_1 *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}] = ann_2.sourceUsage
_ = __t_tag_1
if (__t_tag_1 == nil) {
__t3 = struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}{Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))})), Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}))}
goto end_branch_3
} else {

}
}
{
var __t_tag_2 *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}] = ann_2.sourceUsage
_ = __t_tag_2
if (__t_tag_2 != nil) {
__t3 = (ann_2.sourceUsage).V0
goto end_branch_3
} else {

}
}
{
__t3 = func() struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
} { panic("Failed pattern match") }()
}
end_branch_3:
// TAST (Let): info_4_0 shape=Branch(LitRecord, Other, def=Other) bindingType=(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))
info_4_0 := __t3
_ = info_4_0
var __t6 gopurs_runtime.Value
{
var __t_tag_4 *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}] = info_4_0.variableUse
_ = __t_tag_4
if (__t_tag_4 != nil) {
__t6 = gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Control_Monad_Error_Class_throwError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Call_Control_Monad_State_Trans_monadThrowStateT(Get_Control_Monad_Error_Class_monadThrowEither()))), Get_Data_Argonaut_Decode_Error_TypeMismatch(), gopurs_runtime.StrWithCodeUnits("variableUse on a binding annotation", 35))
goto end_branch_6
} else {

}
}
{
var __t_tag_5 *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}] = info_4_0.variableUse
_ = __t_tag_5
if (__t_tag_5 == nil) {
__t6 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()), "pure"), Get_Data_Unit_unit())
goto end_branch_6
} else {

}
}
{
__t6 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_6:
return gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), __t6, gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
var __t9 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
var __t_tag_8 *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}] = info_4_0.bindingUsage
_ = __t_tag_8
if (__t_tag_8 != nil) {
__t9 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{func() gopurs_runtime.Value {
				orig := (info_4_0.bindingUsage).V0.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_7, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_9
} else {

}
}
{
__t9 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
}
end_branch_9:
// TAST (Let): identity_6_7 shape=Branch(Other, def=Other) bindingType=(ADT ["Data","Maybe","Maybe"] [(Record (Row [moduleName: String, bindingId: Int] Empty))])
var identity_6_7 *Constructor_Data_Maybe_Just[struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}] = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_3293434752(__t9)
return gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), gopurs_runtime.Apply3(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_14())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1146820559_1680800814(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1680800814_1146820559(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableMaybe()))))}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_7 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_8_10 shape=App(Var) bindingType=Any
__local_var_8_10 := Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
_ = __local_var_8_10
// TAST (Let): __local_var_9_11 shape=Other bindingType=Boolean
__local_var_9_11 := (gopurs_runtime.RecordGet(v_7, "moduleName").StrVal()) == (moduleName_0)
_ = __local_var_9_11
// TAST (Let): __local_var_10_12 shape=App(Var) bindingType=(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [Unit, (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))
__local_var_10_12 := gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Control_Monad_Error_Class_throwError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Call_Control_Monad_State_Trans_monadThrowStateT(Get_Control_Monad_Error_Class_monadThrowEither()))), Get_Data_Argonaut_Decode_Error_TypeMismatch(), gopurs_runtime.StrWithCodeUnits("source binding from another module", 34))
_ = __local_var_10_12
var __t13 gopurs_runtime.Value
{
if (__local_var_9_11) != (true) {
__t13 = __local_var_10_12
goto end_branch_13
} else {

}
}
{
if __local_var_9_11 {
__t13 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_8_10, "pure"), Get_Data_Unit_unit())
goto end_branch_13
} else {

}
}
{
__t13 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_13:
return gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), __t13, gopurs_runtime.Func(func(_dollar___unused_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()), "bind"), Call_Control_Monad_State_Class_get(Call_Control_Monad_State_Trans_monadStateStateT(Get_Data_Either_monadEither())), gopurs_runtime.Func(func(seen_9 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_10_14 shape=App(Var) bindingType=Any
__local_var_10_14 := Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
_ = __local_var_10_14
// TAST (Let): __local_var_11_15 shape=App(Var) bindingType=(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [Unit, (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))
__local_var_11_15 := gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Control_Monad_Error_Class_throwError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Call_Control_Monad_State_Trans_monadThrowStateT(Get_Control_Monad_Error_Class_monadThrowEither()))), Get_Data_Argonaut_Decode_Error_TypeMismatch(), gopurs_runtime.StrWithCodeUnits("duplicate source bindingId", 26))
_ = __local_var_11_15
var __t16 gopurs_runtime.Value
{
if (gopurs_runtime.Apply2(Call_Data_Map_Internal_member(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_15())), v_7, seen_9).IntVal) != (0) {
__t16 = __local_var_11_15
goto end_branch_16
} else {

}
}
__t16 = Call_PureScript_Backend_Optimizer_CoreFn_Usage___gopurs_cold_branch_1(__local_var_10_14)
end_branch_16:
return gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), __t16, gopurs_runtime.Func(func(_dollar___unused_10 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_monadStateStateT(Get_Data_Either_monadEither()), "state"), gopurs_runtime.Func(func(s_11 gopurs_runtime.Value) gopurs_runtime.Value {
__callback_fn_17 := Get_Data_Map_Internal_insertImpl()
_ = __callback_fn_17
__callback_arg_18 := gopurs_runtime.Apply(Get_Data_Map_Internal_compareInt(), Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_16())
_ = __callback_arg_18
__callback_arg_19 := v_7
_ = __callback_arg_19
__callback_arg_20 := Get_Data_Unit_unit()
_ = __callback_arg_20
__callback_arg_21 := s_11
_ = __callback_arg_21
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{Get_Data_Unit_unit(), gopurs_runtime.Apply4(__callback_fn_17, __callback_arg_18, __callback_arg_19, __callback_arg_20, __callback_arg_21)}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
}))
}))
}))
}), func(v_7 struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}) gopurs_runtime.Value {
// TAST (Let): __local_var_8_22 shape=App(Var) bindingType=Any
__local_var_8_22 := Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
_ = __local_var_8_22
// TAST (Let): __local_var_9_23 shape=Other bindingType=Boolean
__local_var_9_23 := (v_7.moduleName) == (moduleName_0)
_ = __local_var_9_23
// TAST (Let): __local_var_10_24 shape=App(Var) bindingType=(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [Unit, (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))
__local_var_10_24 := gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Control_Monad_Error_Class_throwError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Call_Control_Monad_State_Trans_monadThrowStateT(Get_Control_Monad_Error_Class_monadThrowEither()))), Get_Data_Argonaut_Decode_Error_TypeMismatch(), gopurs_runtime.StrWithCodeUnits("source binding from another module", 34))
_ = __local_var_10_24
var __t25 gopurs_runtime.Value
{
if (__local_var_9_23) != (true) {
__t25 = __local_var_10_24
goto end_branch_25
} else {

}
}
{
if __local_var_9_23 {
__t25 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_8_22, "pure"), Get_Data_Unit_unit())
goto end_branch_25
} else {

}
}
{
__t25 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_25:
return gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), __t25, gopurs_runtime.Func(func(_dollar___unused_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()), "bind"), Call_Control_Monad_State_Class_get(Call_Control_Monad_State_Trans_monadStateStateT(Get_Data_Either_monadEither())), gopurs_runtime.Func(func(seen_9 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_10_26 shape=App(Var) bindingType=Any
__local_var_10_26 := Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
_ = __local_var_10_26
// TAST (Let): __local_var_11_27 shape=App(Var) bindingType=(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [Unit, (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))
__local_var_11_27 := gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Control_Monad_Error_Class_throwError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Call_Control_Monad_State_Trans_monadThrowStateT(Get_Control_Monad_Error_Class_monadThrowEither()))), Get_Data_Argonaut_Decode_Error_TypeMismatch(), gopurs_runtime.StrWithCodeUnits("duplicate source bindingId", 26))
_ = __local_var_11_27
var __t28 gopurs_runtime.Value
{
if (gopurs_runtime.Apply2(Call_Data_Map_Internal_member(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_15())), func() gopurs_runtime.Value {
				orig := v_7
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_7, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), seen_9).IntVal) != (0) {
__t28 = __local_var_11_27
goto end_branch_28
} else {

}
}
__t28 = Call_PureScript_Backend_Optimizer_CoreFn_Usage___gopurs_cold_branch_2(__local_var_10_26)
end_branch_28:
return gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), __t28, gopurs_runtime.Func(func(_dollar___unused_10 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_monadStateStateT(Get_Data_Either_monadEither()), "state"), gopurs_runtime.Func(func(s_11 gopurs_runtime.Value) gopurs_runtime.Value {
__callback_fn_29 := Get_Data_Map_Internal_insertImpl()
_ = __callback_fn_29
__callback_arg_30 := gopurs_runtime.Apply(Get_Data_Map_Internal_compareInt(), Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_16())
_ = __callback_arg_30
__callback_arg_31 := v_7
_ = __callback_arg_31
__callback_arg_32 := Get_Data_Unit_unit()
_ = __callback_arg_32
__callback_arg_33 := s_11
_ = __callback_arg_33
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{Get_Data_Unit_unit(), func(__native_callback func(gopurs_runtime.Value, struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}, gopurs_runtime.Value, gopurs_runtime.Value) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_30, __callback_arg_31, __callback_arg_32, __callback_arg_33)
} else {

}
return gopurs_runtime.Apply4(__callback_fn_29, __callback_arg_30, func() gopurs_runtime.Value {
				orig := __callback_arg_31
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_7, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), __callback_arg_32, __callback_arg_33)
}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}, gopurs_runtime.Value, gopurs_runtime.Value) gopurs_runtime.Value](__callback_fn_29))}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
}))
}))
}))
}), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3293434752_3094389156(identity_6_7))}), gopurs_runtime.Func(func(_dollar___unused_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()))), gopurs_runtime.Apply4(Get_Data_Map_Internal_insertImpl(), gopurs_runtime.Apply(Get_Data_Map_Internal_compareInt(), gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2406510097_4177771502(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString()))))}), gopurs_runtime.Str(ident_3), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3293434752_3094389156(identity_6_7))}, scope_1))
}))
}))
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_binder(moduleName_0_loop string, scope_1_loop gopurs_runtime.Value, v_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
binder:
for {
if false { continue binder }
var moduleName_0 string = moduleName_0_loop
_ = moduleName_0
var scope_1 gopurs_runtime.Value = scope_1_loop
_ = scope_1
var v_2 gopurs_runtime.Value = v_2_loop
_ = v_2
var __t13 gopurs_runtime.Value
{
if (v_2.Type == 9 && v_2.IntVal == 3395565766) {
__t13 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_functorStateT(Get_Data_Either_functorEither()), "map"), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return scope_1
}), Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNull[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()))
goto end_branch_13
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 1586641112) {
__t13 = Call_PureScript_Backend_Optimizer_CoreFn_Usage_register(moduleName_0, scope_1, func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderVar[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderVar[gopurs_runtime.Value])(v_2.UnsafePtr).V1)
goto end_branch_13
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 1365461886) {
// TAST (Let): __local_var_3_0 shape=Other bindingType=Any
__local_var_3_0 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNamed[gopurs_runtime.Value])(v_2.UnsafePtr).V2
_ = __local_var_3_0
__t13 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()), "bind"), Call_PureScript_Backend_Optimizer_CoreFn_Usage_register(moduleName_0, scope_1, func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNamed[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNamed[gopurs_runtime.Value])(v_2.UnsafePtr).V1), gopurs_runtime.Func(func(scope_prime__4 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_binder(moduleName_0, scope_prime__4, __local_var_3_0)
}))
goto end_branch_13
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 1517657301) {
// TAST (Let): __local_var_3_1 shape=Other bindingType=Any
__local_var_3_1 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderConstructor[gopurs_runtime.Value])(v_2.UnsafePtr).V3
_ = __local_var_3_1
__t13 = gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderConstructor[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_5_2 shape=App(Var) bindingType=(ADT ["Control","Monad","Monad"] [(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [(TypeVar a), (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))])
__local_var_5_2 := Call_Control_Monad_State_Trans_monadStateT(Get_Data_Either_monadEither())
_ = __local_var_5_2
// TAST (Let): __local_var_6_3 shape=App(Var) bindingType=(Func [(ADT ["Data","Map","Internal","Map"] [String, (ADT ["Data","Maybe","Maybe"] [(Record (Row [moduleName: String, bindingId: Int] Empty))])]), (ADT ["PureScript","Backend","Optimizer","CoreFn","Binder"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))]), (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [(ADT ["Data","Map","Internal","Map"] [String, (ADT ["Data","Maybe","Maybe"] [(Record (Row [moduleName: String, bindingId: Int] Empty))])]), (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))
__local_var_6_3 := gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_Usage_binder(), gopurs_runtime.Str(moduleName_0))
_ = __local_var_6_3
arrayIntrinsic_arg_4 := func(b_7 gopurs_runtime.Value, a_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_5_2, "Bind1"), gopurs_runtime.Value{}), "bind"), b_7, gopurs_runtime.Func(func(a_9 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(__local_var_6_3, a_9, a_8)
}))
}
_ = arrayIntrinsic_arg_4
arrayIntrinsic_arg_5 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_5_2, "Applicative0"), gopurs_runtime.Value{}), "pure"), scope_1)
_ = arrayIntrinsic_arg_5
arrayIntrinsic_arg_6 := gopurs_runtime.Array(__local_var_3_1)
_ = arrayIntrinsic_arg_6
return func() gopurs_runtime.Value {
arr_val_foldlArray6 := arrayIntrinsic_arg_6
_ = arr_val_foldlArray6
res_go_foldlArray6 := arrayIntrinsic_arg_5
_ = res_go_foldlArray6
arr_go_foldlArray6 := gopurs_runtime.ArrayValues(arr_val_foldlArray6)
_ = arr_go_foldlArray6
for _, v_foldlArray6 := range arr_go_foldlArray6 {
res_go_foldlArray6 = arrayIntrinsic_arg_4(res_go_foldlArray6, v_foldlArray6)
}
return res_go_foldlArray6
}()
}))
goto end_branch_13
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 1587391820) {
// TAST (Let): __local_var_3_7 shape=Other bindingType=Any
__local_var_3_7 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderLit[gopurs_runtime.Value])(v_2.UnsafePtr).V1
_ = __local_var_3_7
__t13 = gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderLit[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_5_8 shape=App(Var) bindingType=(ADT ["Control","Monad","Monad"] [(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [(TypeVar a), (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))])
__local_var_5_8 := Call_Control_Monad_State_Trans_monadStateT(Get_Data_Either_monadEither())
_ = __local_var_5_8
// TAST (Let): __local_var_6_9 shape=App(Var) bindingType=(Func [(ADT ["Data","Map","Internal","Map"] [String, (ADT ["Data","Maybe","Maybe"] [(Record (Row [moduleName: String, bindingId: Int] Empty))])]), (ADT ["PureScript","Backend","Optimizer","CoreFn","Binder"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))]), (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [(ADT ["Data","Map","Internal","Map"] [String, (ADT ["Data","Maybe","Maybe"] [(Record (Row [moduleName: String, bindingId: Int] Empty))])]), (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))
__local_var_6_9 := gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_Usage_binder(), gopurs_runtime.Str(moduleName_0))
_ = __local_var_6_9
arrayIntrinsic_arg_10 := func(b_7 gopurs_runtime.Value, a_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_5_8, "Bind1"), gopurs_runtime.Value{}), "bind"), b_7, gopurs_runtime.Func(func(a_9 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(__local_var_6_9, a_9, a_8)
}))
}
_ = arrayIntrinsic_arg_10
arrayIntrinsic_arg_11 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_5_8, "Applicative0"), gopurs_runtime.Value{}), "pure"), scope_1)
_ = arrayIntrinsic_arg_11
arrayIntrinsic_arg_12 := gopurs_runtime.Apply3(Call_Data_Foldable_foldlDefault(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_foldableLiteral())), gopurs_runtime.Func2(func(items_7 gopurs_runtime.Value, item_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), items_7, gopurs_runtime.Array([]gopurs_runtime.Value{item_8}))
}), gopurs_runtime.Array([]gopurs_runtime.Value{}), __local_var_3_7)
_ = arrayIntrinsic_arg_12
return func() gopurs_runtime.Value {
arr_val_foldlArray6 := arrayIntrinsic_arg_12
_ = arr_val_foldlArray6
res_go_foldlArray6 := arrayIntrinsic_arg_11
_ = res_go_foldlArray6
arr_go_foldlArray6 := gopurs_runtime.ArrayValues(arr_val_foldlArray6)
_ = arr_go_foldlArray6
for _, v_foldlArray6 := range arr_go_foldlArray6 {
res_go_foldlArray6 = arrayIntrinsic_arg_10(res_go_foldlArray6, v_foldlArray6)
}
return res_go_foldlArray6
}()
}))
goto end_branch_13
} else {

}
}
{
__t13 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_13:
return __t13
}
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0 string, scope_1 gopurs_runtime.Value, v_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t38 gopurs_runtime.Value
{
if (v_2.Type == 9 && v_2.IntVal == 2055675025) {
// TAST (Let): __local_var_3_0 shape=Other bindingType=Any
__local_var_3_0 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprVar[gopurs_runtime.Value])(v_2.UnsafePtr).V1
_ = __local_var_3_0
var __t4 gopurs_runtime.Value
{
var __t_tag_2 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprVar[gopurs_runtime.Value])(v_2.UnsafePtr).V0, "sourceUsage")
_ = __t_tag_2
if (__t_tag_2.Type == 9 && __t_tag_2.IntVal == 930809136 && __t_tag_2.UnsafePtr == nil) {
__t4 = func() gopurs_runtime.Value {
				orig := struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}{Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))})), Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}))}
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_0, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_154567808_3094389156(orig.bindingUsage))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4260533713_3094389156(orig.variableUse))})
				}()
goto end_branch_4
} else {

}
}
{
var __t_tag_3 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprVar[gopurs_runtime.Value])(v_2.UnsafePtr).V0, "sourceUsage")
_ = __t_tag_3
if (__t_tag_3.Type == 9 && __t_tag_3.IntVal == 930809136 && __t_tag_3.UnsafePtr != nil) {
__t4 = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprVar[gopurs_runtime.Value])(v_2.UnsafePtr).V0, "sourceUsage").UnsafePtr).V0
goto end_branch_4
} else {

}
}
{
__t4 = func() gopurs_runtime.Value {
				orig := func() struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
} { panic("Failed pattern match") }()
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_0, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_154567808_3094389156(orig.bindingUsage))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4260533713_3094389156(orig.variableUse))})
				}()
}
end_branch_4:
// TAST (Let): info_4_1 shape=Branch(LitRecord, Other, def=Other) bindingType=(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))
info_4_1 := __t4
_ = info_4_1
var __t7 gopurs_runtime.Value
{
var __t_tag_5 gopurs_runtime.Value = gopurs_runtime.RecordGet(info_4_1, "bindingUsage")
_ = __t_tag_5
if (__t_tag_5.Type == 9 && __t_tag_5.IntVal == 930809136 && __t_tag_5.UnsafePtr != nil) {
__t7 = gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Control_Monad_Error_Class_throwError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Call_Control_Monad_State_Trans_monadThrowStateT(Get_Control_Monad_Error_Class_monadThrowEither()))), Get_Data_Argonaut_Decode_Error_TypeMismatch(), gopurs_runtime.StrWithCodeUnits("bindingUsage on a variable occurrence", 37))
goto end_branch_7
} else {

}
}
{
var __t_tag_6 gopurs_runtime.Value = gopurs_runtime.RecordGet(info_4_1, "bindingUsage")
_ = __t_tag_6
if (__t_tag_6.Type == 9 && __t_tag_6.IntVal == 930809136 && __t_tag_6.UnsafePtr == nil) {
__t7 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()), "pure"), Get_Data_Unit_unit())
goto end_branch_7
} else {

}
}
{
__t7 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_7:
__t38 = gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), __t7, gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()))), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1146820559_1680800814(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1680800814_1146820559(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableMaybe()))))}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_6 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_7_8 shape=App(Var) bindingType=Any
__local_var_7_8 := Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
_ = __local_var_7_8
var __t14 gopurs_runtime.Value
{
var __t_tag_10 *Constructor_Data_Maybe_Just[string] = (__local_var_3_0).V0
_ = __t_tag_10
if (__t_tag_10 == nil) {
// TAST (Let): __local_var_8_11 shape=App(Var) bindingType=Any
__local_var_8_11 := gopurs_runtime.Apply5(Get_Data_Map_Internal_lookupImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2831883937_3094389156(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2831883937(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))))}, gopurs_runtime.Apply(Get_Data_Map_Internal_compareInt(), gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2406510097_4177771502(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString()))))}), gopurs_runtime.Str((__local_var_3_0).V1), scope_1)
_ = __local_var_8_11
var __t12 gopurs_runtime.Value
{
if (__local_var_8_11.Type == 9 && __local_var_8_11.IntVal == 930809136 && __local_var_8_11.UnsafePtr != nil) {
__t12 = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_8_11.UnsafePtr).V0
goto end_branch_12
} else {

}
}
{
if (__local_var_8_11.Type == 9 && __local_var_8_11.IntVal == 930809136 && __local_var_8_11.UnsafePtr == nil) {
__t12 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))}
goto end_branch_12
} else {

}
}
{
__t12 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] { panic("Failed pattern match") }())}
}
end_branch_12:
__t14 = __t12
goto end_branch_14
} else {

}
}
{
var __t_tag_13 *Constructor_Data_Maybe_Just[string] = (__local_var_3_0).V0
_ = __t_tag_13
if (__t_tag_13 != nil) {
__t14 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
goto end_branch_14
} else {

}
}
{
__t14 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3293434752_3094389156(func() *Constructor_Data_Maybe_Just[struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}] { panic("Failed pattern match") }()))}
}
end_branch_14:
// TAST (Let): __local_var_8_9 shape=App(Other) bindingType=Boolean
__local_var_8_9 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Maybe_eqMaybe(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_PureScript_Backend_Optimizer_CoreFn_moduleNameIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1140313009_3790796878(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3790796878_1140313009(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))))}), gopurs_runtime.Value{}, Get_PureScript_Backend_Optimizer_CoreFn_bindingIdIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1053099733_3790796878(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3790796878_1053099733(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))))}))), "eq"), __t14, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3293434752_3094389156(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_3293434752(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}; V1 bool}{func() struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
} {
					orig := gopurs_runtime.RecordGet(value_6, "binding")
					_ = orig
					clone := struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}{}
					clone.bindingId = gopurs_runtime.RecordGet(orig, "bindingId").IntVal
					clone.moduleName = gopurs_runtime.RecordGet(orig, "moduleName").StrVal()
					return clone
				}(), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_7, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))))}).IntVal) != (0)
_ = __local_var_8_9
// TAST (Let): __local_var_9_15 shape=App(Var) bindingType=(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [Unit, (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))
__local_var_9_15 := gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Control_Monad_Error_Class_throwError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Call_Control_Monad_State_Trans_monadThrowStateT(Get_Control_Monad_Error_Class_monadThrowEither()))), Get_Data_Argonaut_Decode_Error_TypeMismatch(), gopurs_runtime.StrWithCodeUnits("variableUse outside its lexical binding", 39))
_ = __local_var_9_15
var __t16 gopurs_runtime.Value
{
if (__local_var_8_9) != (true) {
__t16 = __local_var_9_15
goto end_branch_16
} else {

}
}
{
if __local_var_8_9 {
__t16 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_7_8, "pure"), Get_Data_Unit_unit())
goto end_branch_16
} else {

}
}
{
__t16 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_16:
return __t16
}), func(value_6 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}) gopurs_runtime.Value {
// TAST (Let): __local_var_7_17 shape=App(Var) bindingType=Any
__local_var_7_17 := Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither())
_ = __local_var_7_17
var __t23 gopurs_runtime.Value
{
var __t_tag_19 *Constructor_Data_Maybe_Just[string] = (__local_var_3_0).V0
_ = __t_tag_19
if (__t_tag_19 == nil) {
// TAST (Let): __local_var_8_20 shape=App(Var) bindingType=Any
__local_var_8_20 := gopurs_runtime.Apply5(Get_Data_Map_Internal_lookupImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2831883937_3094389156(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2831883937(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))))}, gopurs_runtime.Apply(Get_Data_Map_Internal_compareInt(), gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2406510097_4177771502(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString()))))}), gopurs_runtime.Str((__local_var_3_0).V1), scope_1)
_ = __local_var_8_20
var __t21 gopurs_runtime.Value
{
if (__local_var_8_20.Type == 9 && __local_var_8_20.IntVal == 930809136 && __local_var_8_20.UnsafePtr != nil) {
__t21 = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_8_20.UnsafePtr).V0
goto end_branch_21
} else {

}
}
{
if (__local_var_8_20.Type == 9 && __local_var_8_20.IntVal == 930809136 && __local_var_8_20.UnsafePtr == nil) {
__t21 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))}
goto end_branch_21
} else {

}
}
{
__t21 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] { panic("Failed pattern match") }())}
}
end_branch_21:
__t23 = __t21
goto end_branch_23
} else {

}
}
{
var __t_tag_22 *Constructor_Data_Maybe_Just[string] = (__local_var_3_0).V0
_ = __t_tag_22
if (__t_tag_22 != nil) {
__t23 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
goto end_branch_23
} else {

}
}
{
__t23 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3293434752_3094389156(func() *Constructor_Data_Maybe_Just[struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}] { panic("Failed pattern match") }()))}
}
end_branch_23:
// TAST (Let): __local_var_8_18 shape=App(Other) bindingType=Boolean
__local_var_8_18 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Maybe_eqMaybe(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_PureScript_Backend_Optimizer_CoreFn_moduleNameIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1140313009_3790796878(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3790796878_1140313009(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))))}), gopurs_runtime.Value{}, Get_PureScript_Backend_Optimizer_CoreFn_bindingIdIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1053099733_3790796878(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3790796878_1053099733(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))))}))), "eq"), __t23, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3293434752_3094389156(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_3293434752(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}; V1 bool}{value_6.binding, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_7, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))))}).IntVal) != (0)
_ = __local_var_8_18
// TAST (Let): __local_var_9_24 shape=App(Var) bindingType=(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [Unit, (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))
__local_var_9_24 := gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Control_Monad_Error_Class_throwError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Call_Control_Monad_State_Trans_monadThrowStateT(Get_Control_Monad_Error_Class_monadThrowEither()))), Get_Data_Argonaut_Decode_Error_TypeMismatch(), gopurs_runtime.StrWithCodeUnits("variableUse outside its lexical binding", 39))
_ = __local_var_9_24
var __t25 gopurs_runtime.Value
{
if (__local_var_8_18) != (true) {
__t25 = __local_var_9_24
goto end_branch_25
} else {

}
}
{
if __local_var_8_18 {
__t25 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_7_17, "pure"), Get_Data_Unit_unit())
goto end_branch_25
} else {

}
}
{
__t25 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_25:
return __t25
}), gopurs_runtime.RecordGet(info_4_1, "variableUse"))
}))
goto end_branch_38
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 2721098116) {
// TAST (Let): __local_var_3_26 shape=Other bindingType=Any
__local_var_3_26 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAbs[gopurs_runtime.Value])(v_2.UnsafePtr).V2
_ = __local_var_3_26
__t38 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()), "bind"), Call_PureScript_Backend_Optimizer_CoreFn_Usage_register(moduleName_0, scope_1, func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAbs[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAbs[gopurs_runtime.Value])(v_2.UnsafePtr).V1), gopurs_runtime.Func(func(scope_prime__4 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0, scope_prime__4, __local_var_3_26)
}))
goto end_branch_38
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 232770309) {
// TAST (Let): __local_var_3_27 shape=Other bindingType=Any
__local_var_3_27 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLit[gopurs_runtime.Value])(v_2.UnsafePtr).V1
_ = __local_var_3_27
__t38 = gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLit[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()))), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_foldableLiteral()))}, gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_CoreFn_Usage_expression(), gopurs_runtime.Str(moduleName_0), scope_1), __local_var_3_27)
}))
goto end_branch_38
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 697214492) {
__t38 = Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprConstructor[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}())
goto end_branch_38
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 3638357773) {
// TAST (Let): __local_var_3_28 shape=Other bindingType=Any
__local_var_3_28 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAccessor[gopurs_runtime.Value])(v_2.UnsafePtr).V1
_ = __local_var_3_28
__t38 = gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAccessor[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0, scope_1, __local_var_3_28)
}))
goto end_branch_38
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 2514985317) {
// TAST (Let): __local_var_3_29 shape=Other bindingType=Any
__local_var_3_29 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprUpdate[gopurs_runtime.Value])(v_2.UnsafePtr).V1
_ = __local_var_3_29
// TAST (Let): __local_var_4_30 shape=Other bindingType=Any
__local_var_4_30 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprUpdate[gopurs_runtime.Value])(v_2.UnsafePtr).V2
_ = __local_var_4_30
__t38 = gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprUpdate[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0, scope_1, __local_var_3_29), gopurs_runtime.Func(func(_dollar___unused_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()))), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_CoreFn_Usage_expression(), gopurs_runtime.Str(moduleName_0), scope_1), Get_PureScript_Backend_Optimizer_CoreFn_propValue()), func() gopurs_runtime.Value {
					arr := __local_var_4_30
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1651896758, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
}))
}))
goto end_branch_38
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 519619125) {
// TAST (Let): __local_var_3_31 shape=Other bindingType=Any
__local_var_3_31 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprApp[gopurs_runtime.Value])(v_2.UnsafePtr).V2
_ = __local_var_3_31
// TAST (Let): __local_var_4_32 shape=Other bindingType=Any
__local_var_4_32 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprApp[gopurs_runtime.Value])(v_2.UnsafePtr).V1
_ = __local_var_4_32
__t38 = gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprApp[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0, scope_1, __local_var_4_32), gopurs_runtime.Func(func(_dollar___unused_6 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0, scope_1, __local_var_3_31)
}))
}))
goto end_branch_38
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 2509734720) {
// TAST (Let): __local_var_3_33 shape=Other bindingType=Any
__local_var_3_33 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprCase[gopurs_runtime.Value])(v_2.UnsafePtr).V2
_ = __local_var_3_33
// TAST (Let): __local_var_4_34 shape=Other bindingType=Any
__local_var_4_34 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprCase[gopurs_runtime.Value])(v_2.UnsafePtr).V1
_ = __local_var_4_34
__t38 = gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprCase[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), gopurs_runtime.Apply3(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()))), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}, gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_CoreFn_Usage_expression(), gopurs_runtime.Str(moduleName_0), scope_1), gopurs_runtime.Array(__local_var_4_34)), gopurs_runtime.Func(func(_dollar___unused_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()))), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}, gopurs_runtime.Apply2(Get_PureScript_Backend_Optimizer_CoreFn_Usage_alternative(), gopurs_runtime.Str(moduleName_0), scope_1), func() gopurs_runtime.Value {
					arr := func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
					arr := __local_var_3_33
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 4007425008, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1854430756_3448941449(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 4007425008, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3448941449_1854430756(v))} }
					return gopurs_runtime.Array(boxed)
				}())
}))
}))
goto end_branch_38
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 2588226569) {
// TAST (Let): __local_var_3_35 shape=Other bindingType=Any
__local_var_3_35 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLet[gopurs_runtime.Value])(v_2.UnsafePtr).V2
_ = __local_var_3_35
// TAST (Let): __local_var_4_36 shape=Other bindingType=Any
__local_var_4_36 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLet[gopurs_runtime.Value])(v_2.UnsafePtr).V1
_ = __local_var_4_36
__t38 = gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLet[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()), "bind"), gopurs_runtime.Apply2(Call_PureScript_Backend_Optimizer_CoreFn_Usage_bindings(moduleName_0), scope_1, gopurs_runtime.Array(__local_var_4_36)), gopurs_runtime.Func(func(scope_prime__6 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0, scope_prime__6, __local_var_3_35)
}))
}))
goto end_branch_38
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 3654600589) {
// TAST (Let): __local_var_3_37 shape=Other bindingType=Any
__local_var_3_37 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprTypeApp[gopurs_runtime.Value])(v_2.UnsafePtr).V1
_ = __local_var_3_37
__t38 = gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprTypeApp[gopurs_runtime.Value])(v_2.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0, scope_1, __local_var_3_37)
}))
goto end_branch_38
} else {

}
}
{
__t38 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_38:
return __t38
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_bindings(moduleName_0 string) gopurs_runtime.Value {
// TAST (Let): __local_var_1_0 shape=App(Var) bindingType=(ADT ["Control","Monad","Monad"] [(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [(TypeVar a), (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))])
__local_var_1_0 := Call_Control_Monad_State_Trans_monadStateT(Get_Data_Either_monadEither())
_ = __local_var_1_0
return gopurs_runtime.Func(func(b0_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Data_Foldable_foldlArray(), gopurs_runtime.Func2(func(b_3 gopurs_runtime.Value, a_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_1_0, "Bind1"), gopurs_runtime.Value{}), "bind"), b_3, gopurs_runtime.Func(func(a_5 gopurs_runtime.Value) gopurs_runtime.Value {
var __t8 gopurs_runtime.Value
{
if (a_4.Type == 9 && a_4.IntVal == 776125136) {
// TAST (Let): __local_var_6_1 shape=Other bindingType=Any
__local_var_6_1 := ((*Constructor_PureScript_Backend_Optimizer_CoreFn_NonRec[gopurs_runtime.Value])(a_4.UnsafePtr).V0).V0
_ = __local_var_6_1
// TAST (Let): __local_var_7_2 shape=Other bindingType=Any
__local_var_7_2 := ((*Constructor_PureScript_Backend_Optimizer_CoreFn_NonRec[gopurs_runtime.Value])(a_4.UnsafePtr).V0).V1
_ = __local_var_7_2
__t8 = gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0, a_5, ((*Constructor_PureScript_Backend_Optimizer_CoreFn_NonRec[gopurs_runtime.Value])(a_4.UnsafePtr).V0).V2), gopurs_runtime.Func(func(_dollar___unused_8 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_register(moduleName_0, a_5, func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := __local_var_6_1
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}(), __local_var_7_2)
}))
goto end_branch_8
} else {

}
}
{
if (a_4.Type == 9 && a_4.IntVal == 2111926015) {
// TAST (Let): __local_var_6_3 shape=Other bindingType=Any
__local_var_6_3 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Rec[gopurs_runtime.Value])(a_4.UnsafePtr).V0
_ = __local_var_6_3
// TAST (Let): __local_var_7_4 shape=App(Var) bindingType=(ADT ["Control","Monad","Monad"] [(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [(TypeVar a), (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))])
__local_var_7_4 := Call_Control_Monad_State_Trans_monadStateT(Get_Data_Either_monadEither())
_ = __local_var_7_4
arrayIntrinsic_arg_5 := func(b_8 gopurs_runtime.Value, a_9 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_7_4, "Bind1"), gopurs_runtime.Value{}), "bind"), b_8, gopurs_runtime.Func(func(a_10 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_register(moduleName_0, a_10, func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value])(a_9.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}(), (*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value])(a_9.UnsafePtr).V1)
}))
}
_ = arrayIntrinsic_arg_5
arrayIntrinsic_arg_6 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_7_4, "Applicative0"), gopurs_runtime.Value{}), "pure"), a_5)
_ = arrayIntrinsic_arg_6
arrayIntrinsic_arg_7 := func() gopurs_runtime.Value {
					arr := func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
					arr := __local_var_6_3
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_883869363_572372382(v))} }
					return gopurs_runtime.Array(boxed)
				}()
_ = arrayIntrinsic_arg_7
__t8 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()), "bind"), func() gopurs_runtime.Value {
arr_val_foldlArray10 := arrayIntrinsic_arg_7
_ = arr_val_foldlArray10
res_go_foldlArray10 := arrayIntrinsic_arg_6
_ = res_go_foldlArray10
arr_go_foldlArray10 := gopurs_runtime.ArrayValues(arr_val_foldlArray10)
_ = arr_go_foldlArray10
for _, v_foldlArray10 := range arr_go_foldlArray10 {
res_go_foldlArray10 = arrayIntrinsic_arg_5(res_go_foldlArray10, v_foldlArray10)
}
return res_go_foldlArray10
}(), gopurs_runtime.Func(func(scope_prime__7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), gopurs_runtime.Apply3(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()))), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}, gopurs_runtime.Func(func(v1_8 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0, scope_prime__7, (*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value])(v1_8.UnsafePtr).V2)
}), func() gopurs_runtime.Value {
					arr := func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
					arr := __local_var_6_3
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_883869363_572372382(v))} }
					return gopurs_runtime.Array(boxed)
				}()), gopurs_runtime.Func(func(_dollar___unused_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()), "pure"), scope_prime__7)
}))
}))
goto end_branch_8
} else {

}
}
{
__t8 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_8:
return __t8
}))
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_1_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), b0_2))
})
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_alternative(moduleName_0 string, scope_1 gopurs_runtime.Value, v_2 *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) gopurs_runtime.Value {
// TAST (Let): __local_var_3_0 shape=Other bindingType=Any
__local_var_3_0 := (v_2).V1
_ = __local_var_3_0
// TAST (Let): __local_var_4_1 shape=App(Var) bindingType=(ADT ["Control","Monad","Monad"] [(Func [(ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Tuple","Tuple"] [(TypeVar a), (ADT ["Data","Map","Internal","Map"] [(Record (Row [moduleName: String, bindingId: Int] Empty)), Unit])])]))])
__local_var_4_1 := Call_Control_Monad_State_Trans_monadStateT(Get_Data_Either_monadEither())
_ = __local_var_4_1
arrayIntrinsic_arg_2 := func(b_5 gopurs_runtime.Value, a_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_4_1, "Bind1"), gopurs_runtime.Value{}), "bind"), b_5, gopurs_runtime.Func(func(a_7 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_binder(moduleName_0, a_7, a_6)
}))
}
_ = arrayIntrinsic_arg_2
arrayIntrinsic_arg_3 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_4_1, "Applicative0"), gopurs_runtime.Value{}), "pure"), scope_1)
_ = arrayIntrinsic_arg_3
arrayIntrinsic_arg_4 := gopurs_runtime.Array((v_2).V0)
_ = arrayIntrinsic_arg_4
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()), "bind"), func() gopurs_runtime.Value {
arr_val_foldlArray3 := arrayIntrinsic_arg_4
_ = arr_val_foldlArray3
res_go_foldlArray3 := arrayIntrinsic_arg_3
_ = res_go_foldlArray3
arr_go_foldlArray3 := gopurs_runtime.ArrayValues(arr_val_foldlArray3)
_ = arr_go_foldlArray3
for _, v_foldlArray3 := range arr_go_foldlArray3 {
res_go_foldlArray3 = arrayIntrinsic_arg_2(res_go_foldlArray3, v_foldlArray3)
}
return res_go_foldlArray3
}(), gopurs_runtime.Func(func(scope_prime__4 gopurs_runtime.Value) gopurs_runtime.Value {
var __t6 gopurs_runtime.Value
{
if (__local_var_3_0.Type == 9 && __local_var_3_0.IntVal == 2417754510) {
__t6 = Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0, scope_prime__4, (*Constructor_PureScript_Backend_Optimizer_CoreFn_Unconditional[gopurs_runtime.Value])(__local_var_3_0.UnsafePtr).V0)
goto end_branch_6
} else {

}
}
{
if (__local_var_3_0.Type == 9 && __local_var_3_0.IntVal == 1315856655) {
__t6 = gopurs_runtime.Apply3(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_applicativeStateT(Get_Data_Either_monadEither()))), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}, gopurs_runtime.Func(func(v1_5 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_6_5 shape=Other bindingType=Any
__local_var_6_5 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value])(v1_5.UnsafePtr).V1
_ = __local_var_6_5
return gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0, scope_prime__4, (*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value])(v1_5.UnsafePtr).V0), gopurs_runtime.Func(func(_dollar___unused_7 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(moduleName_0, scope_prime__4, __local_var_6_5)
}))
}), func() gopurs_runtime.Value {
					arr := func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Guarded[gopurs_runtime.Value])(__local_var_3_0.UnsafePtr).V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1255105998, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2982481242_1698406903(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1255105998, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1698406903_2982481242(v))} }
					return gopurs_runtime.Array(boxed)
				}())
goto end_branch_6
} else {

}
}
{
__t6 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}))
}

func Call_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModulePS(v_0 struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := Call_Control_Monad_State_Trans_evalStateT(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Either_functorEither()), gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), gopurs_runtime.Apply3(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_17())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}, gopurs_runtime.Func(func(v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value])(v1_1.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}())
}), func() gopurs_runtime.Value {
					arr := v_0.imports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}()), gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_18())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}, gopurs_runtime.Func(func(v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t2 gopurs_runtime.Value
{
if (v1_2.Type == 9 && v1_2.IntVal == 776125136) {
// TAST (Let): __local_var_3_0 shape=Other bindingType=Any
__local_var_3_0 := ((*Constructor_PureScript_Backend_Optimizer_CoreFn_NonRec[gopurs_runtime.Value])(v1_2.UnsafePtr).V0).V2
_ = __local_var_3_0
__t2 = gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := ((*Constructor_PureScript_Backend_Optimizer_CoreFn_NonRec[gopurs_runtime.Value])(v1_2.UnsafePtr).V0).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(v_0.name, Get_Data_Map_Internal_empty(), __local_var_3_0)
}))
goto end_branch_2
} else {

}
}
{
if (v1_2.Type == 9 && v1_2.IntVal == 2111926015) {
__t2 = gopurs_runtime.Apply3(Call_Data_Foldable_traverse_(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_Backend_Optimizer_CoreFn_Usage___cached_dict_19())), gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}, gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_4_1 shape=Other bindingType=Any
__local_var_4_1 := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value])(v1_3.UnsafePtr).V2
_ = __local_var_4_1
return gopurs_runtime.Apply2(Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Call_Control_Monad_State_Trans_bindStateT(Get_Data_Either_monadEither()))), Call_PureScript_Backend_Optimizer_CoreFn_Usage_plain(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value])(v1_3.UnsafePtr).V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_CoreFn_Usage_expression(v_0.name, Get_Data_Map_Internal_empty(), __local_var_4_1)
}))
}), func() gopurs_runtime.Value {
					arr := func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Rec[gopurs_runtime.Value])(v1_2.UnsafePtr).V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}())
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_883869363_572372382(v))} }
					return gopurs_runtime.Array(boxed)
				}())
goto end_branch_2
} else {

}
}
{
__t2 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}), gopurs_runtime.Array(v_0.decls))
})), Get_Data_Map_Internal_empty())
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1044698560_3094389156(in *Constructor_Data_Maybe_Just[bool]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Bool(in.V0)
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1053099733_3790796878(in *Constructor_Data_Eq_Eq[int64]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1140313009_3790796878(in *Constructor_Data_Eq_Eq[string]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1146820559_1680800814(in *Constructor_Data_Foldable_Foldable[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Foldable_Foldable[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1170268447_3094389156(in *Constructor_Data_Maybe_Just[int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Int(in.V0)
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_138441832_3103076375(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{}
		out.V0 = in.V0.StrVal()
		out.V1 = in.V1
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_138441832_797369175(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.UnboxStringArray(in.V0)
		out.V1 = gopurs_runtime.ArrayValues(in.V1)
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_154567808_3094389156(in *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_8, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_7, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1044698560_3094389156(orig.hasEscapingUseContext))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1170268447_3094389156(orig.maxUses))})
				}()
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1680800814_1146820559(in *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) *Constructor_Data_Foldable_Foldable[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Data_Foldable_Foldable[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1698406903_2982481242(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1854430756_3448941449(in *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
	if in == nil { return nil }
	return (*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2338568239_3072265762(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_2, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_3, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_3, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()
		out.V1 = in.V1
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2406510097_4177771502(in *Constructor_Data_Ord_Ord[string]) *Constructor_Data_Ord_Ord[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Ord_Ord[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2458673413_3094389156(in *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_0, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_154567808_3094389156(orig.bindingUsage))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4260533713_3094389156(orig.variableUse))})
				}()
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2831883937_3094389156(in *Constructor_Data_Maybe_Just[*Constructor_Data_Maybe_Just[struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}]]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3293434752_3094389156(in.V0))}
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2982481242_1698406903(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
	if in == nil { return nil }
	return (*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3072265762_2338568239(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]{}
		out.V0 = func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()
		out.V1 = in.V1
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_1044698560(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[bool] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[bool]{}
		out.V0 = (in.V0.IntVal) != (0)
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[int64]{}
		out.V0 = in.V0.IntVal
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_154567808(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]{}
		out.V0 = func() struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}{}
					clone.binding = func() struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "binding")
					_ = orig
					clone := struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}{}
					clone.bindingId = gopurs_runtime.RecordGet(orig, "bindingId").IntVal
					clone.moduleName = gopurs_runtime.RecordGet(orig, "moduleName").StrVal()
					return clone
				}()
					clone.hasEscapingUseContext = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "hasEscapingUseContext")))
					clone.maxUses = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "maxUses")))
					return clone
				}()
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]{}
		out.V0 = func() struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}{}
					clone.bindingUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "bindingUsage")))
					clone.variableUse = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "variableUse")))
					return clone
				}()
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2831883937(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[*Constructor_Data_Maybe_Just[struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}]] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[*Constructor_Data_Maybe_Just[struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}]]{}
		out.V0 = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_3293434752(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](in.V0))
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_3293434752(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}]{}
		out.V0 = func() struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}{}
					clone.bindingId = gopurs_runtime.RecordGet(orig, "bindingId").IntVal
					clone.moduleName = gopurs_runtime.RecordGet(orig, "moduleName").StrVal()
					return clone
				}()
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_4260533713(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]{}
		out.V0 = func() struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}{}
					clone.binding = func() struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "binding")
					_ = orig
					clone := struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}{}
					clone.bindingId = gopurs_runtime.RecordGet(orig, "bindingId").IntVal
					clone.moduleName = gopurs_runtime.RecordGet(orig, "moduleName").StrVal()
					return clone
				}()
					clone.lastLocalUse = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "lastLocalUse")))
					return clone
				}()
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3103076375_138441832(in *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
		out.V1 = in.V1
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3293434752_3094389156(in *Constructor_Data_Maybe_Just[struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_7, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}()
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3308271157_4177771502(in *Constructor_Data_Ord_Ord[int64]) *Constructor_Data_Ord_Ord[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Ord_Ord[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3448941449_1854430756(in *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil { return nil }
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil { return nil }
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4177771502_2406510097(in *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) *Constructor_Data_Ord_Ord[string] {
	if in == nil { return nil }
	return (*Constructor_Data_Ord_Ord[string])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4177771502_3308271157(in *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) *Constructor_Data_Ord_Ord[int64] {
	if in == nil { return nil }
	return (*Constructor_Data_Ord_Ord[int64])(unsafe.Pointer(in))
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_4260533713_3094389156(in *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_9, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_7, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_1044698560_3094389156(orig.lastLocalUse))})
				}()
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_572372382_883869363(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]{}
		out.V0 = func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()
		out.V1 = in.V1
		out.V2 = in.V2
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_797369175_138441832(in *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
					arr := in.V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()
		out.V1 = gopurs_runtime.Array(in.V1)
	return out
}

func Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_883869363_572372382(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_Backend_Optimizer_CoreFn_Usage_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_2, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_3, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_3, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()
		out.V1 = in.V1
		out.V2 = in.V2
	return out
}

func Get_PureScript_Backend_Optimizer_CoreFn_Usage_validateSourceUsageModuleImpl() gopurs_runtime.Value {
	return _Gopurs_PureScript_Backend_Optimizer_CoreFn_Usage_ValidateSourceUsageModuleImpl
}

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_0 = gopurs_runtime.InternRecordKeys2("bindingUsage", "variableUse")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_1 = gopurs_runtime.InternRecordKeys4("meta", "sourceUsage", "span", "type")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_2 = gopurs_runtime.InternRecordKeys3("end", "path", "start")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_3 = gopurs_runtime.InternRecordKeys2("column", "line")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_4 = gopurs_runtime.InternRecordKeys4("methods", "name", "superclasses", "vars")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_5 = gopurs_runtime.InternRecordKeys3("constructors", "name", "vars")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_6 = gopurs_runtime.InternRecordKeys2("fields", "name")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_7 = gopurs_runtime.InternRecordKeys2("bindingId", "moduleName")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_8 = gopurs_runtime.InternRecordKeys3("binding", "hasEscapingUseContext", "maxUses")

var GopursRecordKeys_507572655363726970745f4261636b656e645f4f7074696d697a65725f436f7265466e5f5573616765_9 = gopurs_runtime.InternRecordKeys2("binding", "lastLocalUse")
