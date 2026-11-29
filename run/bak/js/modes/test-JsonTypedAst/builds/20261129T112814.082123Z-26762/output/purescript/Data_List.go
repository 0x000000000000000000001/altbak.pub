package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_List_go__map gopurs_runtime.Value
var once_Data_List_go__map sync.Once
func Get_Data_List_go__map() gopurs_runtime.Value {
	once_Data_List_go__map.Do(func() {
		cache_Data_List_go__map = Rebox_Data_List_2812149806_3689823567(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Maybe_functorMaybe())).V0
	})
	return cache_Data_List_go__map
}

var cache_Data_List_sub gopurs_runtime.Value
var once_Data_List_sub sync.Once
func Get_Data_List_sub() gopurs_runtime.Value {
	once_Data_List_sub.Do(func() {
		cache_Data_List_sub = Get_Data_Ring_sub__4157804846()
	})
	return cache_Data_List_sub
}

var cache_Data_List_map1 gopurs_runtime.Value
var once_Data_List_map1 sync.Once
func Get_Data_List_map1() gopurs_runtime.Value {
	once_Data_List_map1.Do(func() {
		cache_Data_List_map1 = Rebox_Data_List_2812149806_3689823567(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Maybe_functorMaybe())).V0
	})
	return cache_Data_List_map1
}

var cache_Data_List_tailRecM2 gopurs_runtime.Value
var once_Data_List_tailRecM2 sync.Once
func Get_Data_List_tailRecM2() gopurs_runtime.Value {
	once_Data_List_tailRecM2.Do(func() {
		cache_Data_List_tailRecM2 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_tailRecM2(f_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](a_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](b_2_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_tailRecM2
}

var cache_Data_List_foldr gopurs_runtime.Value
var once_Data_List_foldr sync.Once
func Get_Data_List_foldr() gopurs_runtime.Value {
	once_Data_List_foldr.Do(func() {
		cache_Data_List_foldr = Rebox_Data_List_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V2
	})
	return cache_Data_List_foldr
}

var cache_Data_List_eq gopurs_runtime.Value
var once_Data_List_eq sync.Once
func Get_Data_List_eq() gopurs_runtime.Value {
	once_Data_List_eq.Do(func() {
		cache_Data_List_eq = Get_Data_Eq_eq__2123013075()
	})
	return cache_Data_List_eq
}

var cache_Data_List_notEq gopurs_runtime.Value
var once_Data_List_notEq sync.Once
func Get_Data_List_notEq() gopurs_runtime.Value {
	once_Data_List_notEq.Do(func() {
		cache_Data_List_notEq = Get_Data_Eq_notEq__2123013075()
	})
	return cache_Data_List_notEq
}

var cache_Data_List_compose gopurs_runtime.Value
var once_Data_List_compose sync.Once
func Get_Data_List_compose() gopurs_runtime.Value {
	once_Data_List_compose.Do(func() {
		cache_Data_List_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_List_compose
}

var cache_Data_List_go__append gopurs_runtime.Value
var once_Data_List_go__append sync.Once
func Get_Data_List_go__append() gopurs_runtime.Value {
	once_Data_List_go__append.Do(func() {
		cache_Data_List_go__append = Get_Data_Semigroup_append__1694605992()
	})
	return cache_Data_List_go__append
}

var cache_Data_List_lessThan gopurs_runtime.Value
var once_Data_List_lessThan sync.Once
func Get_Data_List_lessThan() gopurs_runtime.Value {
	once_Data_List_lessThan.Do(func() {
		cache_Data_List_lessThan = Get_Data_Ord_lessThan__3348776441()
	})
	return cache_Data_List_lessThan
}

var cache_Data_List_map2 gopurs_runtime.Value
var once_Data_List_map2 sync.Once
func Get_Data_List_map2() gopurs_runtime.Value {
	once_Data_List_map2.Do(func() {
		cache_Data_List_map2 = Rebox_Data_List_2812149806_3689823567(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Maybe_functorMaybe())).V0
	})
	return cache_Data_List_map2
}

var cache_Data_List_sequence gopurs_runtime.Value
var once_Data_List_sequence sync.Once
func Get_Data_List_sequence() gopurs_runtime.Value {
	once_Data_List_sequence.Do(func() {
		cache_Data_List_sequence = Rebox_Data_List_3043886126_3037784642(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_List_Types_traversableList())).V2
	})
	return cache_Data_List_sequence
}

var cache_Data_List_eq1 gopurs_runtime.Value
var once_Data_List_eq1 sync.Once
func Get_Data_List_eq1() gopurs_runtime.Value {
	once_Data_List_eq1.Do(func() {
		cache_Data_List_eq1 = Get_Data_Eq_eq__3020190905()
	})
	return cache_Data_List_eq1
}

var cache_Data_List_add gopurs_runtime.Value
var once_Data_List_add sync.Once
func Get_Data_List_add() gopurs_runtime.Value {
	once_Data_List_add.Do(func() {
		cache_Data_List_add = Get_Data_Semiring_add__4086903470()
	})
	return cache_Data_List_add
}

var cache_Data_List_greaterThan gopurs_runtime.Value
var once_Data_List_greaterThan sync.Once
func Get_Data_List_greaterThan() gopurs_runtime.Value {
	once_Data_List_greaterThan.Do(func() {
		cache_Data_List_greaterThan = Get_Data_Ord_greaterThan__3348776441()
	})
	return cache_Data_List_greaterThan
}

var cache_Data_List_negate gopurs_runtime.Value
var once_Data_List_negate sync.Once
func Get_Data_List_negate() gopurs_runtime.Value {
	once_Data_List_negate.Do(func() {
		cache_Data_List_negate = gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Int(Call_Data_List_negate(a_0_box.IntVal))
})
	})
	return cache_Data_List_negate
}

var cache_Data_List_foldr1 gopurs_runtime.Value
var once_Data_List_foldr1 sync.Once
func Get_Data_List_foldr1() gopurs_runtime.Value {
	once_Data_List_foldr1.Do(func() {
		cache_Data_List_foldr1 = Rebox_Data_List_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V2
	})
	return cache_Data_List_foldr1
}

var cache_Data_List_compose1 gopurs_runtime.Value
var once_Data_List_compose1 sync.Once
func Get_Data_List_compose1() gopurs_runtime.Value {
	once_Data_List_compose1.Do(func() {
		cache_Data_List_compose1 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_List_compose1
}

var cache_Data_List_bimap gopurs_runtime.Value
var once_Data_List_bimap sync.Once
func Get_Data_List_bimap() gopurs_runtime.Value {
	once_Data_List_bimap.Do(func() {
		cache_Data_List_bimap = gopurs_runtime.CoerceToStruct[Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]](Get_Control_Monad_Rec_Class_bifunctorStep()).V0
	})
	return cache_Data_List_bimap
}

var cache_Data_List_map3 gopurs_runtime.Value
var once_Data_List_map3 sync.Once
func Get_Data_List_map3() gopurs_runtime.Value {
	once_Data_List_map3.Do(func() {
		cache_Data_List_map3 = Rebox_Data_List_2812149806_3689823567(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Maybe_functorMaybe())).V0
	})
	return cache_Data_List_map3
}

var cache_Data_List_map4 gopurs_runtime.Value
var once_Data_List_map4 sync.Once
func Get_Data_List_map4() gopurs_runtime.Value {
	once_Data_List_map4.Do(func() {
		cache_Data_List_map4 = Rebox_Data_List_2812149806_3689823567(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Maybe_functorMaybe())).V0
	})
	return cache_Data_List_map4
}

var cache_Data_List_compose2 gopurs_runtime.Value
var once_Data_List_compose2 sync.Once
func Get_Data_List_compose2() gopurs_runtime.Value {
	once_Data_List_compose2.Do(func() {
		cache_Data_List_compose2 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_List_compose2
}

var cache_Data_List_compose3 gopurs_runtime.Value
var once_Data_List_compose3 sync.Once
func Get_Data_List_compose3() gopurs_runtime.Value {
	once_Data_List_compose3.Do(func() {
		cache_Data_List_compose3 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_List_compose3
}

var cache_Data_List_map5 gopurs_runtime.Value
var once_Data_List_map5 sync.Once
func Get_Data_List_map5() gopurs_runtime.Value {
	once_Data_List_map5.Do(func() {
		cache_Data_List_map5 = Get_Data_Functor_map__3627393546()
	})
	return cache_Data_List_map5
}

var cache_Data_List_any gopurs_runtime.Value
var once_Data_List_any sync.Once
func Get_Data_List_any() gopurs_runtime.Value {
	once_Data_List_any.Do(func() {
		cache_Data_List_any = gopurs_runtime.Apply(Call_Data_Foldable_any(Rebox_Data_List_1022383170_1680800814(Rebox_Data_List_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())))), gopurs_runtime.Value{Type: 9, IntVal: 926771738, UnsafePtr: unsafe.Pointer(Rebox_Data_List_3591112874_2663347022(Rebox_Data_List_2663347022_3591112874(gopurs_runtime.CoerceToStruct[Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]](Get_Data_HeytingAlgebra_heytingAlgebraBoolean()))))})
	})
	return cache_Data_List_any
}

var cache_Data_List_not gopurs_runtime.Value
var once_Data_List_not sync.Once
func Get_Data_List_not() gopurs_runtime.Value {
	once_Data_List_not.Do(func() {
		cache_Data_List_not = Get_Data_HeytingAlgebra_not__1990131970()
	})
	return cache_Data_List_not
}

var cache_Data_List_append1 gopurs_runtime.Value
var once_Data_List_append1 sync.Once
func Get_Data_List_append1() gopurs_runtime.Value {
	once_Data_List_append1.Do(func() {
		cache_Data_List_append1 = gopurs_runtime.RecordGet(Get_Data_List_Types_semigroupList(), "append")
	})
	return cache_Data_List_append1
}

var cache_Data_List_foldl gopurs_runtime.Value
var once_Data_List_foldl sync.Once
func Get_Data_List_foldl() gopurs_runtime.Value {
	once_Data_List_foldl.Do(func() {
		cache_Data_List_foldl = Rebox_Data_List_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V1
	})
	return cache_Data_List_foldl
}

var cache_Data_List_map6 gopurs_runtime.Value
var once_Data_List_map6 sync.Once
func Get_Data_List_map6() gopurs_runtime.Value {
	once_Data_List_map6.Do(func() {
		cache_Data_List_map6 = Rebox_Data_List_2812149806_3689823567(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Maybe_functorMaybe())).V0
	})
	return cache_Data_List_map6
}

var cache_Data_List_foldl1 gopurs_runtime.Value
var once_Data_List_foldl1 sync.Once
func Get_Data_List_foldl1() gopurs_runtime.Value {
	once_Data_List_foldl1.Do(func() {
		cache_Data_List_foldl1 = Rebox_Data_List_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V1
	})
	return cache_Data_List_foldl1
}

var cache_Data_List_bind gopurs_runtime.Value
var once_Data_List_bind sync.Once
func Get_Data_List_bind() gopurs_runtime.Value {
	once_Data_List_bind.Do(func() {
		cache_Data_List_bind = Rebox_Data_List_2748095225_2183599445(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_List_Types_bindList())).V1
	})
	return cache_Data_List_bind
}

var cache_Data_List_identity gopurs_runtime.Value
var once_Data_List_identity sync.Once
func Get_Data_List_identity() gopurs_runtime.Value {
	once_Data_List_identity.Do(func() {
		cache_Data_List_identity = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_identity(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](x_0_box)))}
})
	})
	return cache_Data_List_identity
}

var cache_Data_List_map7 gopurs_runtime.Value
var once_Data_List_map7 sync.Once
func Get_Data_List_map7() gopurs_runtime.Value {
	once_Data_List_map7.Do(func() {
		cache_Data_List_map7 = Rebox_Data_List_2812149806_3689823567(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Maybe_functorMaybe())).V0
	})
	return cache_Data_List_map7
}

var cache_Data_List_compose4 gopurs_runtime.Value
var once_Data_List_compose4 sync.Once
func Get_Data_List_compose4() gopurs_runtime.Value {
	once_Data_List_compose4.Do(func() {
		cache_Data_List_compose4 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_List_compose4
}

var cache_Data_List_Pattern gopurs_runtime.Value
var once_Data_List_Pattern sync.Once
func Get_Data_List_Pattern() gopurs_runtime.Value {
	once_Data_List_Pattern.Do(func() {
		cache_Data_List_Pattern = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_Pattern(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](x_0_box)))}
})
	})
	return cache_Data_List_Pattern
}

var cache_Data_List_updateAt gopurs_runtime.Value
var once_Data_List_updateAt sync.Once
func Get_Data_List_updateAt() gopurs_runtime.Value {
	once_Data_List_updateAt.Do(func() {
		cache_Data_List_updateAt = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_updateAt(v_0_box.IntVal, v1_1_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v2_2_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_updateAt
}

var cache_Data_List_unzip gopurs_runtime.Value
var once_Data_List_unzip sync.Once
func Get_Data_List_unzip() gopurs_runtime.Value {
	once_Data_List_unzip.Do(func() {
		cache_Data_List_unzip = gopurs_runtime.Apply2(Rebox_Data_List_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V2, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_1_0 shape=Other bindingType=Any
__local_var_1_0 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0
_ = __local_var_1_0
// TAST (Let): __local_var_2_1 shape=Other bindingType=Any
__local_var_2_1 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V1
_ = __local_var_2_1
return gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, __local_var_1_0, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v1_3.UnsafePtr).V0)}))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, __local_var_2_1, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v1_3.UnsafePtr).V1)}))}}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
})
}), gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_List_22134120_138441832((&Constructor_Data_Tuple_Tuple[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})})))})
	})
	return cache_Data_List_unzip
}

var cache_Data_List_uncons gopurs_runtime.Value
var once_Data_List_uncons sync.Once
func Get_Data_List_uncons() gopurs_runtime.Value {
	once_Data_List_uncons.Do(func() {
		cache_Data_List_uncons = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_uncons(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_0_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_0, orig.head, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.tail)})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_uncons
}

var cache_Data_List_toUnfoldable gopurs_runtime.Value
var once_Data_List_toUnfoldable sync.Once
func Get_Data_List_toUnfoldable() gopurs_runtime.Value {
	once_Data_List_toUnfoldable.Do(func() {
		cache_Data_List_toUnfoldable = gopurs_runtime.Func(func(dictUnfoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_toUnfoldable(gopurs_runtime.CoerceToStruct[Constructor_Data_Unfoldable_Unfoldable[gopurs_runtime.Value]](dictUnfoldable_0_box))
})
	})
	return cache_Data_List_toUnfoldable
}

var cache_Data_List_toUnfoldable__3169878189 gopurs_runtime.Value
var once_Data_List_toUnfoldable__3169878189 sync.Once
func Get_Data_List_toUnfoldable__3169878189() gopurs_runtime.Value {
	once_Data_List_toUnfoldable__3169878189.Do(func() {
		cache_Data_List_toUnfoldable__3169878189 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_toUnfoldable__3169878189(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_norm_0_0_box))
})
	})
	return cache_Data_List_toUnfoldable__3169878189
}

var cache_Data_List_toUnfoldable__1570779501 gopurs_runtime.Value
var once_Data_List_toUnfoldable__1570779501 sync.Once
func Get_Data_List_toUnfoldable__1570779501() gopurs_runtime.Value {
	once_Data_List_toUnfoldable__1570779501.Do(func() {
		cache_Data_List_toUnfoldable__1570779501 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_toUnfoldable__1570779501(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_norm_0_0_box))
})
	})
	return cache_Data_List_toUnfoldable__1570779501
}

var cache_Data_List_tail gopurs_runtime.Value
var once_Data_List_tail sync.Once
func Get_Data_List_tail() gopurs_runtime.Value {
	once_Data_List_tail.Do(func() {
		cache_Data_List_tail = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_tail(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_0_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_tail
}

var cache_Data_List_stripPrefix gopurs_runtime.Value
var once_Data_List_stripPrefix sync.Once
func Get_Data_List_stripPrefix() gopurs_runtime.Value {
	once_Data_List_stripPrefix.Do(func() {
		cache_Data_List_stripPrefix = gopurs_runtime.Func3(func(dictEq_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, s_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_stripPrefix(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](s_2_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_stripPrefix
}

var cache_Data_List_span gopurs_runtime.Value
var once_Data_List_span sync.Once
func Get_Data_List_span() gopurs_runtime.Value {
	once_Data_List_span.Do(func() {
		cache_Data_List_span = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_Data_List_span(v_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_1_box))
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.go__init)}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.rest)})
				}()
})
	})
	return cache_Data_List_span
}

var cache_Data_List_span__2097567232 gopurs_runtime.Value
var once_Data_List_span__2097567232 sync.Once
func Get_Data_List_span__2097567232() gopurs_runtime.Value {
	once_Data_List_span__2097567232.Do(func() {
		cache_Data_List_span__2097567232 = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_Data_List_span__2097567232(v_0_box, Rebox_Data_List_849153993_2442833393(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_1_box)))
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_2442833393_849153993(orig.go__init))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_2442833393_849153993(orig.rest))})
				}()
})
	})
	return cache_Data_List_span__2097567232
}

var cache_Data_List_snoc gopurs_runtime.Value
var once_Data_List_snoc sync.Once
func Get_Data_List_snoc() gopurs_runtime.Value {
	once_Data_List_snoc.Do(func() {
		cache_Data_List_snoc = gopurs_runtime.Func2(func(xs_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_snoc(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_0_box), x_1_box))}
})
	})
	return cache_Data_List_snoc
}

var cache_Data_List_singleton gopurs_runtime.Value
var once_Data_List_singleton sync.Once
func Get_Data_List_singleton() gopurs_runtime.Value {
	once_Data_List_singleton.Do(func() {
		cache_Data_List_singleton = gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_singleton(a_0_box))}
})
	})
	return cache_Data_List_singleton
}

var cache_Data_List_singleton__115143311 gopurs_runtime.Value
var once_Data_List_singleton__115143311 sync.Once
func Get_Data_List_singleton__115143311() gopurs_runtime.Value {
	once_Data_List_singleton__115143311.Do(func() {
		cache_Data_List_singleton__115143311 = gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_3704040722_849153993(Call_Data_List_singleton__115143311(a_0_box.IntVal)))}
})
	})
	return cache_Data_List_singleton__115143311
}

var cache_Data_List_sortBy gopurs_runtime.Value
var once_Data_List_sortBy sync.Once
func Get_Data_List_sortBy() gopurs_runtime.Value {
	once_Data_List_sortBy.Do(func() {
		cache_Data_List_sortBy = gopurs_runtime.Func(func(cmp_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_sortBy(cmp_0_box)
})
	})
	return cache_Data_List_sortBy
}

var cache_Data_List_sort gopurs_runtime.Value
var once_Data_List_sort sync.Once
func Get_Data_List_sort() gopurs_runtime.Value {
	once_Data_List_sort.Do(func() {
		cache_Data_List_sort = gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_sort(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box))
})
	})
	return cache_Data_List_sort
}

var cache_Data_List_tails gopurs_runtime.Value
var once_Data_List_tails sync.Once
func Get_Data_List_tails() gopurs_runtime.Value {
	once_Data_List_tails.Do(func() {
		cache_Data_List_tails = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1116310629_849153993(Call_Data_List_tails(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_0_box))))}
})
	})
	return cache_Data_List_tails
}

var cache_Data_List_showPattern gopurs_runtime.Value
var once_Data_List_showPattern sync.Once
func Get_Data_List_showPattern() gopurs_runtime.Value {
	once_Data_List_showPattern.Do(func() {
		cache_Data_List_showPattern = gopurs_runtime.Func(func(dictShow_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_showPattern(dictShow_0_box)
})
	})
	return cache_Data_List_showPattern
}

var cache_Data_List_reverse gopurs_runtime.Value
var once_Data_List_reverse sync.Once
func Get_Data_List_reverse() gopurs_runtime.Value {
	once_Data_List_reverse.Do(func() {
		cache_Data_List_reverse = func() gopurs_runtime.Value {
var Call_local_Data_List_go__go_0_0_6 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_0_0_6:
for {
if false { continue go__go_0_0_6 }
var v_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_1_loop
_ = v_1
var v1_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_2_loop
_ = v1_2
var __t1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_2 == nil) {
__t1 = v_1
goto end_branch_1
} else {

}
}
{
if (v1_2 != nil) {
v_1_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_2).V0, v_1})
v1_2_loop = (v1_2).V1
continue go__go_0_0_6
__t1 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_1
} else {

}
}
{
__t1 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}
_ = Call_local_Data_List_go__go_0_0_6
var go__go_0_0_6 func(v_1_loop_val gopurs_runtime.Value) gopurs_runtime.Value
_ = go__go_0_0_6
go__go_0_0_6 = func(v_1_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v1_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_go__go_0_0_6(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_1_loop_val), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_2_loop_val)))}
})
}
return go__go_0_0_6(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
}()
	})
	return cache_Data_List_reverse
}

var cache_Data_List_reverse__3670093338 gopurs_runtime.Value
var once_Data_List_reverse__3670093338 sync.Once
func Get_Data_List_reverse__3670093338() gopurs_runtime.Value {
	once_Data_List_reverse__3670093338.Do(func() {
		cache_Data_List_reverse__3670093338 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_reverse__3670093338(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_norm_0_0_box)))}
})
	})
	return cache_Data_List_reverse__3670093338
}

var cache_Data_List_reverse__4012840474 gopurs_runtime.Value
var once_Data_List_reverse__4012840474 sync.Once
func Get_Data_List_reverse__4012840474() gopurs_runtime.Value {
	once_Data_List_reverse__4012840474.Do(func() {
		cache_Data_List_reverse__4012840474 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_2442833393_849153993(Call_Data_List_reverse__4012840474(Rebox_Data_List_849153993_2442833393(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_norm_0_0_box)))))}
})
	})
	return cache_Data_List_reverse__4012840474
}

var cache_Data_List_reverse__4275590618 gopurs_runtime.Value
var once_Data_List_reverse__4275590618 sync.Once
func Get_Data_List_reverse__4275590618() gopurs_runtime.Value {
	once_Data_List_reverse__4275590618.Do(func() {
		cache_Data_List_reverse__4275590618 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_2766682879_849153993(Call_Data_List_reverse__4275590618(Rebox_Data_List_849153993_2766682879(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_norm_0_0_box)))))}
})
	})
	return cache_Data_List_reverse__4275590618
}

var cache_Data_List_reverse__1665941850 gopurs_runtime.Value
var once_Data_List_reverse__1665941850 sync.Once
func Get_Data_List_reverse__1665941850() gopurs_runtime.Value {
	once_Data_List_reverse__1665941850.Do(func() {
		cache_Data_List_reverse__1665941850 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_3120380191_849153993(Call_Data_List_reverse__1665941850(Rebox_Data_List_849153993_3120380191(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_norm_0_0_box)))))}
})
	})
	return cache_Data_List_reverse__1665941850
}

var cache_Data_List_take gopurs_runtime.Value
var once_Data_List_take sync.Once
func Get_Data_List_take() gopurs_runtime.Value {
	once_Data_List_take.Do(func() {
		cache_Data_List_take = func() gopurs_runtime.Value {
var Call_local_Data_List_go__go_0_0_15 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], int64, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_2_loop int64, v2_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_0_0_15:
for {
if false { continue go__go_0_0_15 }
var v_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_1_loop
_ = v_1
var v1_2 int64 = v1_2_loop
_ = v1_2
var v2_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_3_loop
_ = v2_3
var __t5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_2) < (int64(1)) {
var Call_local_Data_List_go__go_4_1_16 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_4_1_16:
for {
if false { continue go__go_4_1_16 }
var v_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_5_loop
_ = v_5
var v1_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_6_loop
_ = v1_6
var __t2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_6 == nil) {
__t2 = v_5
goto end_branch_2
} else {

}
}
{
if (v1_6 != nil) {
v_5_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_6).V0, v_5})
v1_6_loop = (v1_6).V1
continue go__go_4_1_16
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_List_go__go_4_1_16
__t5 = Call_local_Data_List_go__go_4_1_16((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_1)
goto end_branch_5
} else {

}
}
{
if (v2_3 == nil) {
var Call_local_Data_List_go__go_4_3_17 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_4_3_17:
for {
if false { continue go__go_4_3_17 }
var v_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_5_loop
_ = v_5
var v1_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_6_loop
_ = v1_6
var __t4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_6 == nil) {
__t4 = v_5
goto end_branch_4
} else {

}
}
{
if (v1_6 != nil) {
v_5_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_6).V0, v_5})
v1_6_loop = (v1_6).V1
continue go__go_4_3_17
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_4
} else {

}
}
{
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_4:
return __t4
}
}
_ = Call_local_Data_List_go__go_4_3_17
__t5 = Call_local_Data_List_go__go_4_3_17((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_1)
goto end_branch_5
} else {

}
}
{
if (v2_3 != nil) {
v_1_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v2_3).V0, v_1})
v1_2_loop = gopurs_runtime.IntSub(v1_2, int64(1))
v2_3_loop = (v2_3).V1
continue go__go_0_0_15
__t5 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_5
} else {

}
}
{
__t5 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_5:
return __t5
}
}
_ = Call_local_Data_List_go__go_0_0_15
var go__go_0_0_15 func(v_1_loop_val gopurs_runtime.Value) gopurs_runtime.Value
_ = go__go_0_0_15
go__go_0_0_15 = func(v_1_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v1_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v2_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_go__go_0_0_15(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_1_loop_val), v1_2_loop_val.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v2_3_loop_val)))}
})
})
}
return go__go_0_0_15(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
}()
	})
	return cache_Data_List_take
}

var cache_Data_List_takeWhile gopurs_runtime.Value
var once_Data_List_takeWhile sync.Once
func Get_Data_List_takeWhile() gopurs_runtime.Value {
	once_Data_List_takeWhile.Do(func() {
		cache_Data_List_takeWhile = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_takeWhile(p_0_box)
})
	})
	return cache_Data_List_takeWhile
}

var cache_Data_List_takeWhile__908444224 gopurs_runtime.Value
var once_Data_List_takeWhile__908444224 sync.Once
func Get_Data_List_takeWhile__908444224() gopurs_runtime.Value {
	once_Data_List_takeWhile__908444224.Do(func() {
		cache_Data_List_takeWhile__908444224 = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_takeWhile__908444224(p_0_box)
})
	})
	return cache_Data_List_takeWhile__908444224
}

var cache_Data_List_unsnoc gopurs_runtime.Value
var once_Data_List_unsnoc sync.Once
func Get_Data_List_unsnoc() gopurs_runtime.Value {
	once_Data_List_unsnoc.Do(func() {
		cache_Data_List_unsnoc = gopurs_runtime.Func(func(lst_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_unsnoc(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](lst_0_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_2, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.go__init)}, orig.last)
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_unsnoc
}

var cache_Data_List_zipWith gopurs_runtime.Value
var once_Data_List_zipWith sync.Once
func Get_Data_List_zipWith() gopurs_runtime.Value {
	once_Data_List_zipWith.Do(func() {
		cache_Data_List_zipWith = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, xs_1_box gopurs_runtime.Value, ys_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_zipWith(f_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_2_box)))}
})
	})
	return cache_Data_List_zipWith
}

var cache_Data_List_zipWith__2931612499 gopurs_runtime.Value
var once_Data_List_zipWith__2931612499 sync.Once
func Get_Data_List_zipWith__2931612499() gopurs_runtime.Value {
	once_Data_List_zipWith__2931612499.Do(func() {
		cache_Data_List_zipWith__2931612499 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, xs_1_box gopurs_runtime.Value, ys_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_2766682879_849153993(Call_Data_List_zipWith__2931612499(f_unused_0_box, Rebox_Data_List_849153993_3704040722(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_1_box)), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_2_box))))}
})
	})
	return cache_Data_List_zipWith__2931612499
}

var cache_Data_List_zip gopurs_runtime.Value
var once_Data_List_zip sync.Once
func Get_Data_List_zip() gopurs_runtime.Value {
	once_Data_List_zip.Do(func() {
		cache_Data_List_zip = gopurs_runtime.Apply(Get_Data_List_zipWith(), Get_Data_Tuple_Tuple())
	})
	return cache_Data_List_zip
}

var cache_Data_List_zipWithA gopurs_runtime.Value
var once_Data_List_zipWithA sync.Once
func Get_Data_List_zipWithA() gopurs_runtime.Value {
	once_Data_List_zipWithA.Do(func() {
		cache_Data_List_zipWithA = gopurs_runtime.Func(func(dictApplicative_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_zipWithA(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0_box))
})
	})
	return cache_Data_List_zipWithA
}

var cache_Data_List_go__range gopurs_runtime.Value
var once_Data_List_go__range sync.Once
func Get_Data_List_go__range() gopurs_runtime.Value {
	once_Data_List_go__range.Do(func() {
		cache_Data_List_go__range = gopurs_runtime.Func2(func(start_0_box gopurs_runtime.Value, end_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_3704040722_849153993(Call_Data_List_go__range(start_0_box.IntVal, end_1_box.IntVal)))}
})
	})
	return cache_Data_List_go__range
}

var cache_Data_List_partition gopurs_runtime.Value
var once_Data_List_partition sync.Once
func Get_Data_List_partition() gopurs_runtime.Value {
	once_Data_List_partition.Do(func() {
		cache_Data_List_partition = gopurs_runtime.Func2(func(p_0_box gopurs_runtime.Value, xs_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_Data_List_partition(p_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_1_box))
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_3, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.no)}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.yes)})
				}()
})
	})
	return cache_Data_List_partition
}

var cache_Data_List_null gopurs_runtime.Value
var once_Data_List_null sync.Once
func Get_Data_List_null() gopurs_runtime.Value {
	once_Data_List_null.Do(func() {
		cache_Data_List_null = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_List_null(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_0_box)))
})
	})
	return cache_Data_List_null
}

var cache_Data_List_null__3210256500 gopurs_runtime.Value
var once_Data_List_null__3210256500 sync.Once
func Get_Data_List_null__3210256500() gopurs_runtime.Value {
	once_Data_List_null__3210256500.Do(func() {
		cache_Data_List_null__3210256500 = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_List_null__3210256500(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_0_box)))
})
	})
	return cache_Data_List_null__3210256500
}

var cache_Data_List_null__1968419687 gopurs_runtime.Value
var once_Data_List_null__1968419687 sync.Once
func Get_Data_List_null__1968419687() gopurs_runtime.Value {
	once_Data_List_null__1968419687.Do(func() {
		cache_Data_List_null__1968419687 = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_List_null__1968419687(Rebox_Data_List_849153993_2442833393(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_0_box))))
})
	})
	return cache_Data_List_null__1968419687
}

var cache_Data_List_null__3230589941 gopurs_runtime.Value
var once_Data_List_null__3230589941 sync.Once
func Get_Data_List_null__3230589941() gopurs_runtime.Value {
	once_Data_List_null__3230589941.Do(func() {
		cache_Data_List_null__3230589941 = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_List_null__3230589941(Rebox_Data_List_849153993_2772534685(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_0_box))))
})
	})
	return cache_Data_List_null__3230589941
}

var cache_Data_List_nubBy gopurs_runtime.Value
var once_Data_List_nubBy sync.Once
func Get_Data_List_nubBy() gopurs_runtime.Value {
	once_Data_List_nubBy.Do(func() {
		cache_Data_List_nubBy = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_nubBy(p_0_box)
})
	})
	return cache_Data_List_nubBy
}

var cache_Data_List_nub gopurs_runtime.Value
var once_Data_List_nub sync.Once
func Get_Data_List_nub() gopurs_runtime.Value {
	once_Data_List_nub.Do(func() {
		cache_Data_List_nub = gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_nub(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box))
})
	})
	return cache_Data_List_nub
}

var cache_Data_List_newtypePattern gopurs_runtime.Value
var once_Data_List_newtypePattern sync.Once
func Get_Data_List_newtypePattern() gopurs_runtime.Value {
	once_Data_List_newtypePattern.Do(func() {
		cache_Data_List_newtypePattern = gopurs_runtime.Value{Type: 9, IntVal: 3322196858, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1501865320_385277032((&Constructor_Data_Newtype_Newtype[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{}
})})))}
	})
	return cache_Data_List_newtypePattern
}

var cache_Data_List_mapMaybe gopurs_runtime.Value
var once_Data_List_mapMaybe sync.Once
func Get_Data_List_mapMaybe() gopurs_runtime.Value {
	once_Data_List_mapMaybe.Do(func() {
		cache_Data_List_mapMaybe = gopurs_runtime.Func(func(f_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_mapMaybe(f_0_box)
})
	})
	return cache_Data_List_mapMaybe
}

var cache_Data_List_manyRec gopurs_runtime.Value
var once_Data_List_manyRec sync.Once
func Get_Data_List_manyRec() gopurs_runtime.Value {
	once_Data_List_manyRec.Do(func() {
		cache_Data_List_manyRec = gopurs_runtime.Func2(func(dictMonadRec_0_box gopurs_runtime.Value, dictAlternative_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_manyRec(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]](dictMonadRec_0_box), gopurs_runtime.CoerceToStruct[Constructor_Control_Alternative_Alternative[gopurs_runtime.Value]](dictAlternative_1_box))
})
	})
	return cache_Data_List_manyRec
}

var cache_Data_List_someRec gopurs_runtime.Value
var once_Data_List_someRec sync.Once
func Get_Data_List_someRec() gopurs_runtime.Value {
	once_Data_List_someRec.Do(func() {
		cache_Data_List_someRec = gopurs_runtime.Func2(func(dictMonadRec_0_box gopurs_runtime.Value, dictAlternative_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_someRec(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]](dictMonadRec_0_box), gopurs_runtime.CoerceToStruct[Constructor_Control_Alternative_Alternative[gopurs_runtime.Value]](dictAlternative_1_box))
})
	})
	return cache_Data_List_someRec
}

var cache_Data_List_some gopurs_runtime.Value
var once_Data_List_some sync.Once
func Get_Data_List_some() gopurs_runtime.Value {
	once_Data_List_some.Do(func() {
		cache_Data_List_some = gopurs_runtime.Func3(func(dictAlternative_0_box gopurs_runtime.Value, dictLazy_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_some(gopurs_runtime.CoerceToStruct[Constructor_Control_Alternative_Alternative[gopurs_runtime.Value]](dictAlternative_0_box), gopurs_runtime.CoerceToStruct[Constructor_Control_Lazy_Lazy[gopurs_runtime.Value]](dictLazy_1_box), v_2_box)
})
	})
	return cache_Data_List_some
}

var cache_Data_List_many gopurs_runtime.Value
var once_Data_List_many sync.Once
func Get_Data_List_many() gopurs_runtime.Value {
	once_Data_List_many.Do(func() {
		cache_Data_List_many = gopurs_runtime.Func3(func(dictAlternative_0_box gopurs_runtime.Value, dictLazy_1_box gopurs_runtime.Value, v_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_many(gopurs_runtime.CoerceToStruct[Constructor_Control_Alternative_Alternative[gopurs_runtime.Value]](dictAlternative_0_box), gopurs_runtime.CoerceToStruct[Constructor_Control_Lazy_Lazy[gopurs_runtime.Value]](dictLazy_1_box), v_2_box)
})
	})
	return cache_Data_List_many
}

var cache_Data_List_length gopurs_runtime.Value
var once_Data_List_length sync.Once
func Get_Data_List_length() gopurs_runtime.Value {
	once_Data_List_length.Do(func() {
		cache_Data_List_length = func() gopurs_runtime.Value {
var Call_local_Data_List_go__go_0_0_37 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value = func(b_1_loop gopurs_runtime.Value, v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
go__go_0_0_37:
for {
if false { continue go__go_0_0_37 }
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
_ = v_2
var __t1 gopurs_runtime.Value
{
if (v_2 == nil) {
__t1 = b_1
goto end_branch_1
} else {

}
}
{
if (v_2 != nil) {
b_1_loop = gopurs_runtime.Int(gopurs_runtime.IntAdd(b_1.IntVal, int64(1)))
v_2_loop = (v_2).V1
continue go__go_0_0_37
__t1 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}
_ = Call_local_Data_List_go__go_0_0_37
var go__go_0_0_37 func(b_1_loop_val gopurs_runtime.Value) gopurs_runtime.Value
_ = go__go_0_0_37
go__go_0_0_37 = func(b_1_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return Call_local_Data_List_go__go_0_0_37(b_1_loop_val, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_2_loop_val))
})
}
return go__go_0_0_37(gopurs_runtime.Int(int64(0)))
}()
	})
	return cache_Data_List_length
}

var cache_Data_List_length__2449901444 gopurs_runtime.Value
var once_Data_List_length__2449901444 sync.Once
func Get_Data_List_length__2449901444() gopurs_runtime.Value {
	once_Data_List_length__2449901444.Do(func() {
		cache_Data_List_length__2449901444 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Int(Call_Data_List_length__2449901444(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_norm_0_0_box)))
})
	})
	return cache_Data_List_length__2449901444
}

var cache_Data_List_length__3938726699 gopurs_runtime.Value
var once_Data_List_length__3938726699 sync.Once
func Get_Data_List_length__3938726699() gopurs_runtime.Value {
	once_Data_List_length__3938726699.Do(func() {
		cache_Data_List_length__3938726699 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Int(Call_Data_List_length__3938726699(Rebox_Data_List_849153993_3120380191(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_norm_0_0_box))))
})
	})
	return cache_Data_List_length__3938726699
}

var cache_Data_List_last gopurs_runtime.Value
var once_Data_List_last sync.Once
func Get_Data_List_last() gopurs_runtime.Value {
	once_Data_List_last.Do(func() {
		cache_Data_List_last = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_last(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_0_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_last
}

var cache_Data_List_insertBy gopurs_runtime.Value
var once_Data_List_insertBy sync.Once
func Get_Data_List_insertBy() gopurs_runtime.Value {
	once_Data_List_insertBy.Do(func() {
		cache_Data_List_insertBy = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_insertBy(v_0_box, v1_1_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v2_2_box)))}
})
	})
	return cache_Data_List_insertBy
}

var cache_Data_List_insertAt gopurs_runtime.Value
var once_Data_List_insertAt sync.Once
func Get_Data_List_insertAt() gopurs_runtime.Value {
	once_Data_List_insertAt.Do(func() {
		cache_Data_List_insertAt = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_insertAt(v_0_box.IntVal, v1_1_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v2_2_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_insertAt
}

var cache_Data_List_insert gopurs_runtime.Value
var once_Data_List_insert sync.Once
func Get_Data_List_insert() gopurs_runtime.Value {
	once_Data_List_insert.Do(func() {
		cache_Data_List_insert = gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_insert(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box))
})
	})
	return cache_Data_List_insert
}

var cache_Data_List_go__init gopurs_runtime.Value
var once_Data_List_go__init sync.Once
func Get_Data_List_go__init() gopurs_runtime.Value {
	once_Data_List_go__init.Do(func() {
		cache_Data_List_go__init = gopurs_runtime.Func(func(lst_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_go__init(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](lst_0_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_go__init
}

var cache_Data_List_index gopurs_runtime.Value
var once_Data_List_index sync.Once
func Get_Data_List_index() gopurs_runtime.Value {
	once_Data_List_index.Do(func() {
		cache_Data_List_index = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_index(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_0_box), v1_1_box.IntVal)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_index
}

var cache_Data_List_head gopurs_runtime.Value
var once_Data_List_head sync.Once
func Get_Data_List_head() gopurs_runtime.Value {
	once_Data_List_head.Do(func() {
		cache_Data_List_head = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_head(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_0_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_head
}

var cache_Data_List_transpose gopurs_runtime.Value
var once_Data_List_transpose sync.Once
func Get_Data_List_transpose() gopurs_runtime.Value {
	once_Data_List_transpose.Do(func() {
		cache_Data_List_transpose = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1116310629_849153993(Call_Data_List_transpose(Rebox_Data_List_849153993_1116310629(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_0_box)))))}
})
	})
	return cache_Data_List_transpose
}

var cache_Data_List_groupBy gopurs_runtime.Value
var once_Data_List_groupBy sync.Once
func Get_Data_List_groupBy() gopurs_runtime.Value {
	once_Data_List_groupBy.Do(func() {
		cache_Data_List_groupBy = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_587109416_849153993(Call_Data_List_groupBy(v_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_1_box))))}
})
	})
	return cache_Data_List_groupBy
}

var cache_Data_List_groupAllBy gopurs_runtime.Value
var once_Data_List_groupAllBy sync.Once
func Get_Data_List_groupAllBy() gopurs_runtime.Value {
	once_Data_List_groupAllBy.Do(func() {
		cache_Data_List_groupAllBy = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_groupAllBy(p_0_box)
})
	})
	return cache_Data_List_groupAllBy
}

var cache_Data_List_group gopurs_runtime.Value
var once_Data_List_group sync.Once
func Get_Data_List_group() gopurs_runtime.Value {
	once_Data_List_group.Do(func() {
		cache_Data_List_group = gopurs_runtime.Func(func(dictEq_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_group(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box))
})
	})
	return cache_Data_List_group
}

var cache_Data_List_groupAll gopurs_runtime.Value
var once_Data_List_groupAll sync.Once
func Get_Data_List_groupAll() gopurs_runtime.Value {
	once_Data_List_groupAll.Do(func() {
		cache_Data_List_groupAll = gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_groupAll(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box))
})
	})
	return cache_Data_List_groupAll
}

var cache_Data_List_fromFoldable gopurs_runtime.Value
var once_Data_List_fromFoldable sync.Once
func Get_Data_List_fromFoldable() gopurs_runtime.Value {
	once_Data_List_fromFoldable.Do(func() {
		cache_Data_List_fromFoldable = gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_fromFoldable(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
})
	})
	return cache_Data_List_fromFoldable
}

var cache_Data_List_foldM gopurs_runtime.Value
var once_Data_List_foldM sync.Once
func Get_Data_List_foldM() gopurs_runtime.Value {
	once_Data_List_foldM.Do(func() {
		cache_Data_List_foldM = gopurs_runtime.Func4(func(dictMonad_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, v1_2_box gopurs_runtime.Value, v2_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_foldM(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0_box), v_1_box, v1_2_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v2_3_box))
})
	})
	return cache_Data_List_foldM
}

var cache_Data_List_findIndex gopurs_runtime.Value
var once_Data_List_findIndex sync.Once
func Get_Data_List_findIndex() gopurs_runtime.Value {
	once_Data_List_findIndex.Do(func() {
		cache_Data_List_findIndex = gopurs_runtime.Func(func(fn_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_findIndex(fn_0_box)
})
	})
	return cache_Data_List_findIndex
}

var cache_Data_List_findLastIndex gopurs_runtime.Value
var once_Data_List_findLastIndex sync.Once
func Get_Data_List_findLastIndex() gopurs_runtime.Value {
	once_Data_List_findLastIndex.Do(func() {
		cache_Data_List_findLastIndex = gopurs_runtime.Func2(func(fn_0_box gopurs_runtime.Value, xs_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_findLastIndex(fn_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_1_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_findLastIndex
}

var cache_Data_List_filterM gopurs_runtime.Value
var once_Data_List_filterM sync.Once
func Get_Data_List_filterM() gopurs_runtime.Value {
	once_Data_List_filterM.Do(func() {
		cache_Data_List_filterM = gopurs_runtime.Func(func(dictMonad_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_filterM(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0_box))
})
	})
	return cache_Data_List_filterM
}

var cache_Data_List_filter gopurs_runtime.Value
var once_Data_List_filter sync.Once
func Get_Data_List_filter() gopurs_runtime.Value {
	once_Data_List_filter.Do(func() {
		cache_Data_List_filter = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_filter(p_0_box)
})
	})
	return cache_Data_List_filter
}

var cache_Data_List_filter__2947104754 gopurs_runtime.Value
var once_Data_List_filter__2947104754 sync.Once
func Get_Data_List_filter__2947104754() gopurs_runtime.Value {
	once_Data_List_filter__2947104754.Do(func() {
		cache_Data_List_filter__2947104754 = gopurs_runtime.Func2(func(p_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_filter__2947104754(p_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_norm_0_1_box)))}
})
	})
	return cache_Data_List_filter__2947104754
}

var cache_Data_List_intersectBy gopurs_runtime.Value
var once_Data_List_intersectBy sync.Once
func Get_Data_List_intersectBy() gopurs_runtime.Value {
	once_Data_List_intersectBy.Do(func() {
		cache_Data_List_intersectBy = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_intersectBy(v_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v2_2_box)))}
})
	})
	return cache_Data_List_intersectBy
}

var cache_Data_List_intersect gopurs_runtime.Value
var once_Data_List_intersect sync.Once
func Get_Data_List_intersect() gopurs_runtime.Value {
	once_Data_List_intersect.Do(func() {
		cache_Data_List_intersect = gopurs_runtime.Func(func(dictEq_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_intersect(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box))
})
	})
	return cache_Data_List_intersect
}

var cache_Data_List_nubByEq gopurs_runtime.Value
var once_Data_List_nubByEq sync.Once
func Get_Data_List_nubByEq() gopurs_runtime.Value {
	once_Data_List_nubByEq.Do(func() {
		cache_Data_List_nubByEq = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_nubByEq(v_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_1_box)))}
})
	})
	return cache_Data_List_nubByEq
}

var cache_Data_List_nubByEq__3919587762 gopurs_runtime.Value
var once_Data_List_nubByEq__3919587762 sync.Once
func Get_Data_List_nubByEq__3919587762() gopurs_runtime.Value {
	once_Data_List_nubByEq__3919587762.Do(func() {
		cache_Data_List_nubByEq__3919587762 = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_nubByEq__3919587762(v_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_1_box)))}
})
	})
	return cache_Data_List_nubByEq__3919587762
}

var cache_Data_List_nubByEq__1321777856 gopurs_runtime.Value
var once_Data_List_nubByEq__1321777856 sync.Once
func Get_Data_List_nubByEq__1321777856() gopurs_runtime.Value {
	once_Data_List_nubByEq__1321777856.Do(func() {
		cache_Data_List_nubByEq__1321777856 = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_nubByEq__1321777856(v_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_1_box)))}
})
	})
	return cache_Data_List_nubByEq__1321777856
}

var cache_Data_List_nubEq gopurs_runtime.Value
var once_Data_List_nubEq sync.Once
func Get_Data_List_nubEq() gopurs_runtime.Value {
	once_Data_List_nubEq.Do(func() {
		cache_Data_List_nubEq = gopurs_runtime.Func(func(dictEq_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_nubEq(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box))
})
	})
	return cache_Data_List_nubEq
}

var cache_Data_List_eqPattern gopurs_runtime.Value
var once_Data_List_eqPattern sync.Once
func Get_Data_List_eqPattern() gopurs_runtime.Value {
	once_Data_List_eqPattern.Do(func() {
		cache_Data_List_eqPattern = gopurs_runtime.Func(func(dictEq_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_eqPattern(dictEq_0_box)
})
	})
	return cache_Data_List_eqPattern
}

var cache_Data_List_ordPattern gopurs_runtime.Value
var once_Data_List_ordPattern sync.Once
func Get_Data_List_ordPattern() gopurs_runtime.Value {
	once_Data_List_ordPattern.Do(func() {
		cache_Data_List_ordPattern = gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_ordPattern(dictOrd_0_box)
})
	})
	return cache_Data_List_ordPattern
}

var cache_Data_List_elemLastIndex gopurs_runtime.Value
var once_Data_List_elemLastIndex sync.Once
func Get_Data_List_elemLastIndex() gopurs_runtime.Value {
	once_Data_List_elemLastIndex.Do(func() {
		cache_Data_List_elemLastIndex = gopurs_runtime.Func2(func(dictEq_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_elemLastIndex(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box), x_1_box)
})
	})
	return cache_Data_List_elemLastIndex
}

var cache_Data_List_elemIndex gopurs_runtime.Value
var once_Data_List_elemIndex sync.Once
func Get_Data_List_elemIndex() gopurs_runtime.Value {
	once_Data_List_elemIndex.Do(func() {
		cache_Data_List_elemIndex = gopurs_runtime.Func2(func(dictEq_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_elemIndex(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box), x_1_box)
})
	})
	return cache_Data_List_elemIndex
}

var cache_Data_List_dropWhile gopurs_runtime.Value
var once_Data_List_dropWhile sync.Once
func Get_Data_List_dropWhile() gopurs_runtime.Value {
	once_Data_List_dropWhile.Do(func() {
		cache_Data_List_dropWhile = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_dropWhile(p_0_box)
})
	})
	return cache_Data_List_dropWhile
}

var cache_Data_List_dropEnd gopurs_runtime.Value
var once_Data_List_dropEnd sync.Once
func Get_Data_List_dropEnd() gopurs_runtime.Value {
	once_Data_List_dropEnd.Do(func() {
		cache_Data_List_dropEnd = gopurs_runtime.Func2(func(n_0_box gopurs_runtime.Value, xs_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_dropEnd(n_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_1_box)))}
})
	})
	return cache_Data_List_dropEnd
}

var cache_Data_List_drop gopurs_runtime.Value
var once_Data_List_drop sync.Once
func Get_Data_List_drop() gopurs_runtime.Value {
	once_Data_List_drop.Do(func() {
		cache_Data_List_drop = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_drop(v_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_1_box)))}
})
	})
	return cache_Data_List_drop
}

var cache_Data_List_slice gopurs_runtime.Value
var once_Data_List_slice sync.Once
func Get_Data_List_slice() gopurs_runtime.Value {
	once_Data_List_slice.Do(func() {
		cache_Data_List_slice = gopurs_runtime.Func3(func(start_0_box gopurs_runtime.Value, end_1_box gopurs_runtime.Value, xs_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_slice(start_0_box.IntVal, end_1_box.IntVal, xs_2_box)
})
	})
	return cache_Data_List_slice
}

var cache_Data_List_takeEnd gopurs_runtime.Value
var once_Data_List_takeEnd sync.Once
func Get_Data_List_takeEnd() gopurs_runtime.Value {
	once_Data_List_takeEnd.Do(func() {
		cache_Data_List_takeEnd = gopurs_runtime.Func2(func(n_0_box gopurs_runtime.Value, xs_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_takeEnd(n_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_1_box)))}
})
	})
	return cache_Data_List_takeEnd
}

var cache_Data_List_deleteBy gopurs_runtime.Value
var once_Data_List_deleteBy sync.Once
func Get_Data_List_deleteBy() gopurs_runtime.Value {
	once_Data_List_deleteBy.Do(func() {
		cache_Data_List_deleteBy = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_deleteBy(v_0_box, v1_1_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v2_2_box)))}
})
	})
	return cache_Data_List_deleteBy
}

var cache_Data_List_unionBy gopurs_runtime.Value
var once_Data_List_unionBy sync.Once
func Get_Data_List_unionBy() gopurs_runtime.Value {
	once_Data_List_unionBy.Do(func() {
		cache_Data_List_unionBy = gopurs_runtime.Func3(func(eq2_0_box gopurs_runtime.Value, xs_1_box gopurs_runtime.Value, ys_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_unionBy(eq2_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_2_box)))}
})
	})
	return cache_Data_List_unionBy
}

var cache_Data_List_union gopurs_runtime.Value
var once_Data_List_union sync.Once
func Get_Data_List_union() gopurs_runtime.Value {
	once_Data_List_union.Do(func() {
		cache_Data_List_union = gopurs_runtime.Func(func(dictEq_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_union(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box))
})
	})
	return cache_Data_List_union
}

var cache_Data_List_deleteAt gopurs_runtime.Value
var once_Data_List_deleteAt sync.Once
func Get_Data_List_deleteAt() gopurs_runtime.Value {
	once_Data_List_deleteAt.Do(func() {
		cache_Data_List_deleteAt = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_deleteAt(v_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_1_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_deleteAt
}

var cache_Data_List_go__delete gopurs_runtime.Value
var once_Data_List_go__delete sync.Once
func Get_Data_List_go__delete() gopurs_runtime.Value {
	once_Data_List_go__delete.Do(func() {
		cache_Data_List_go__delete = gopurs_runtime.Func(func(dictEq_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_go__delete(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box))
})
	})
	return cache_Data_List_go__delete
}

var cache_Data_List_difference gopurs_runtime.Value
var once_Data_List_difference sync.Once
func Get_Data_List_difference() gopurs_runtime.Value {
	once_Data_List_difference.Do(func() {
		cache_Data_List_difference = gopurs_runtime.Func(func(dictEq_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_difference(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box))
})
	})
	return cache_Data_List_difference
}

var cache_Data_List_concatMap gopurs_runtime.Value
var once_Data_List_concatMap sync.Once
func Get_Data_List_concatMap() gopurs_runtime.Value {
	once_Data_List_concatMap.Do(func() {
		cache_Data_List_concatMap = gopurs_runtime.Func2(func(b_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_concatMap(b_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](a_1_box)))}
})
	})
	return cache_Data_List_concatMap
}

var cache_Data_List_concat gopurs_runtime.Value
var once_Data_List_concat sync.Once
func Get_Data_List_concat() gopurs_runtime.Value {
	once_Data_List_concat.Do(func() {
		cache_Data_List_concat = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_concat(Rebox_Data_List_849153993_1116310629(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_0_box))))}
})
	})
	return cache_Data_List_concat
}

var cache_Data_List_catMaybes gopurs_runtime.Value
var once_Data_List_catMaybes sync.Once
func Get_Data_List_catMaybes() gopurs_runtime.Value {
	once_Data_List_catMaybes.Do(func() {
		cache_Data_List_catMaybes = func() gopurs_runtime.Value {
var Call_local_Data_List_go__go_0_0_67 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_2_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_0_0_67:
for {
if false { continue go__go_0_0_67 }
var v_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_1_loop
_ = v_1
var v1_2 *Constructor_Data_List_Types_Cons[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] = v1_2_loop
_ = v1_2
var __t6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_2 == nil) {
var Call_local_Data_List_go__go_3_1_68 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_3_1_68:
for {
if false { continue go__go_3_1_68 }
var v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_4_loop
_ = v_4
var v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_5_loop
_ = v1_5
var __t2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_5 == nil) {
__t2 = v_4
goto end_branch_2
} else {

}
}
{
if (v1_5 != nil) {
v_4_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_5).V0, v_4})
v1_5_loop = (v1_5).V1
continue go__go_3_1_68
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_List_go__go_3_1_68
__t6 = Call_local_Data_List_go__go_3_1_68((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_1)
goto end_branch_6
} else {

}
}
{
if (v1_2 != nil) {
var __t5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
var __t_tag_3 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = (v1_2).V0
_ = __t_tag_3
if (__t_tag_3 == nil) {
v_1_loop = v_1
v1_2_loop = (v1_2).V1
continue go__go_0_0_67
__t5 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_5
} else {

}
}
{
var __t_tag_4 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = (v1_2).V0
_ = __t_tag_4
if (__t_tag_4 != nil) {
v_1_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, ((v1_2).V0).V0, v_1})
v1_2_loop = (v1_2).V1
continue go__go_0_0_67
__t5 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_5
} else {

}
}
{
__t5 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_5:
__t6 = __t5
goto end_branch_6
} else {

}
}
{
__t6 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}
}
_ = Call_local_Data_List_go__go_0_0_67
var go__go_0_0_67 func(v_1_loop_val gopurs_runtime.Value) gopurs_runtime.Value
_ = go__go_0_0_67
go__go_0_0_67 = func(v_1_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v1_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_go__go_0_0_67(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_1_loop_val), Rebox_Data_List_849153993_1220287592(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_2_loop_val))))}
})
}
return go__go_0_0_67(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
}()
	})
	return cache_Data_List_catMaybes
}

var cache_Data_List_alterAt gopurs_runtime.Value
var once_Data_List_alterAt sync.Once
func Get_Data_List_alterAt() gopurs_runtime.Value {
	once_Data_List_alterAt.Do(func() {
		cache_Data_List_alterAt = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_List_alterAt(v_0_box.IntVal, v1_1_box, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v2_2_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_List_alterAt
}

var cache_Data_List_modifyAt gopurs_runtime.Value
var once_Data_List_modifyAt sync.Once
func Get_Data_List_modifyAt() gopurs_runtime.Value {
	once_Data_List_modifyAt.Do(func() {
		cache_Data_List_modifyAt = gopurs_runtime.Func2(func(n_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_modifyAt(n_0_box.IntVal, f_1_box)
})
	})
	return cache_Data_List_modifyAt
}

func Call_Data_List_tailRecM2(f_0 gopurs_runtime.Value, a_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], b_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
__callback_fn_0 := Rebox_Data_List_4130553207_1542299734(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]](Get_Control_Monad_Rec_Class_monadRecMaybe())).V1
_ = __callback_fn_0
__callback_arg_1 := gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(o_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(f_0, gopurs_runtime.RecordGet(o_3, "a"), gopurs_runtime.RecordGet(o_3, "b"))
}), func(o_3 struct{
	a gopurs_runtime.Value
	b gopurs_runtime.Value
/*gopurs:record-v1:2:0061,0062*/
}) gopurs_runtime.Value {
return gopurs_runtime.Apply2(f_0, o_3.a, o_3.b)
})
_ = __callback_arg_1
__callback_arg_2 := struct{
	a gopurs_runtime.Value
	b gopurs_runtime.Value
/*gopurs:record-v1:2:0061,0062*/
}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(a_1)}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(b_2)}}
_ = __callback_arg_2
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := func(__native_callback func(gopurs_runtime.Value, struct{
	a gopurs_runtime.Value
	b gopurs_runtime.Value
/*gopurs:record-v1:2:0061,0062*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, __callback_arg_1, func() gopurs_runtime.Value {
				orig := __callback_arg_2
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_4, orig.a, orig.b)
				}())
}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, struct{
	a gopurs_runtime.Value
	b gopurs_runtime.Value
/*gopurs:record-v1:2:0061,0062*/
}) gopurs_runtime.Value](__callback_fn_0))
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}

func Call_Data_List_negate(a_0 int64) int64 {
return gopurs_runtime.IntNegate(a_0)
}

func Call_Data_List_identity(x_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
return x_0
}

func Call_Data_List_Pattern(x_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
return x_0
}

func Call_Data_List_updateAt(v_0_loop int64, v1_1_loop gopurs_runtime.Value, v2_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
updateAt:
for {
if false { continue updateAt }
var v_0 int64 = v_0_loop
_ = v_0
var v1_1 gopurs_runtime.Value = v1_1_loop
_ = v1_1
var v2_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_2_loop
_ = v2_2
var __t3 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v2_2 != nil) {
var __t2 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v_0) == (int64(0)) {
__t2 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, v1_1, (v2_2).V1}))}, true}
goto end_branch_2
} else {

}
}
{
// TAST (Let): __local_var_3_0 shape=App(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","List","Types","List"] [(TypeVar a$scope1)])])
__local_var_3_0 := Rebox_Data_List_3094389156_1978018568(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := Call_Data_List_updateAt(gopurs_runtime.IntSub(v_0, int64(1)), v1_1, (v2_2).V1)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
_ = __local_var_3_0
var __t1 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (__local_var_3_0 != nil) {
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v2_2).V0, (__local_var_3_0).V0}))}, true}
goto end_branch_1
} else {

}
}
{
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_1:
__t2 = __t1
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_3:
return __t3
}
}

func Call_Data_List_uncons(v_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 struct{
	head gopurs_runtime.Value
	tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
var __t0 struct{V0 struct{
	head gopurs_runtime.Value
	tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}
{
if (v_0 == nil) {
__t0 = struct{V0 struct{
	head gopurs_runtime.Value
	tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{struct{
	head gopurs_runtime.Value
	tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, false}
goto end_branch_0
} else {

}
}
{
if (v_0 != nil) {
__t0 = struct{V0 struct{
	head gopurs_runtime.Value
	tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{struct{
	head gopurs_runtime.Value
	tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{(v_0).V0, (v_0).V1}, true}
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 struct{
	head gopurs_runtime.Value
	tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Data_List_toUnfoldable(dictUnfoldable_0 *Constructor_Data_Unfoldable_Unfoldable[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply(dictUnfoldable_0.V1, gopurs_runtime.Func(func(xs_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (xs_1.Type == 9 && xs_1.IntVal == 1358893437 && xs_1.UnsafePtr == nil) {
__t0 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_0
} else {

}
}
{
if (xs_1.Type == 9 && xs_1.IntVal == 1358893437 && xs_1.UnsafePtr != nil) {
__t0 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(xs_1.UnsafePtr).V0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(xs_1.UnsafePtr).V1)}}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}(), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}))
}

func Call_Data_List_toUnfoldable__3169878189(__eta_norm_0_0_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
toUnfoldable__3169878189:
for {
if false { continue toUnfoldable__3169878189 }
var __eta_norm_0_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Unfoldable_Unfoldable[gopurs_runtime.Value]](Get_Data_Unfoldable_unfoldableArray()).V1, gopurs_runtime.Func(func(xs_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (xs_1.Type == 9 && xs_1.IntVal == 1358893437 && xs_1.UnsafePtr == nil) {
__t0 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_0
} else {

}
}
{
if (xs_1.Type == 9 && xs_1.IntVal == 1358893437 && xs_1.UnsafePtr != nil) {
__t0 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(xs_1.UnsafePtr).V0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(xs_1.UnsafePtr).V1)}}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}(), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__eta_norm_0_0)})
}
}

func Call_Data_List_toUnfoldable__1570779501(__eta_norm_0_0_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
toUnfoldable__1570779501:
for {
if false { continue toUnfoldable__1570779501 }
var __eta_norm_0_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Unfoldable_Unfoldable[gopurs_runtime.Value]](Get_Data_Unfoldable_unfoldableArray()).V1, gopurs_runtime.Func(func(xs_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (xs_1.Type == 9 && xs_1.IntVal == 1358893437 && xs_1.UnsafePtr == nil) {
__t0 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_0
} else {

}
}
{
if (xs_1.Type == 9 && xs_1.IntVal == 1358893437 && xs_1.UnsafePtr != nil) {
__t0 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(xs_1.UnsafePtr).V0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(xs_1.UnsafePtr).V1)}}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}(), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__eta_norm_0_0)})
}
}

func Call_Data_List_tail(v_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
var __t0 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v_0 == nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
goto end_branch_0
} else {

}
}
{
if (v_0 != nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((v_0).V1)}, true}
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 gopurs_runtime.Value; V1 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Data_List_stripPrefix(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], v_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], s_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
__callback_fn_0 := Rebox_Data_List_4130553207_1542299734(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]](Get_Control_Monad_Rec_Class_monadRecMaybe())).V1
_ = __callback_fn_0
__callback_arg_15 := gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(o_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t7 gopurs_runtime.Value
{
var __t_tag_1 gopurs_runtime.Value = gopurs_runtime.RecordGet(o_3, "b")
_ = __t_tag_1
if (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 1358893437 && __t_tag_1.UnsafePtr != nil) {
var __t5 gopurs_runtime.Value
{
var __t_tag_2 gopurs_runtime.Value = gopurs_runtime.RecordGet(o_3, "a")
_ = __t_tag_2
if (__t_tag_2.Type == 9 && __t_tag_2.IntVal == 1358893437 && __t_tag_2.UnsafePtr != nil) {
var __t3 gopurs_runtime.Value
{
if (gopurs_runtime.Apply2(dictEq_0.V0, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(o_3, "a").UnsafePtr).V0, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(o_3, "b").UnsafePtr).V0).IntVal) != (0) {
__t3 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_4, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(o_3, "a").UnsafePtr).V1)}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(o_3, "b").UnsafePtr).V1)})}))}, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_3
} else {

}
}
{
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}
end_branch_3:
__t5 = __t3
goto end_branch_5
} else {

}
}
{
var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.RecordGet(o_3, "a")
_ = __t_tag_4
if (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 1358893437 && __t_tag_4.UnsafePtr == nil) {
__t5 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 60402430, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordGet(o_3, "b")}))}, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_5
} else {

}
}
{
__t5 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}
end_branch_5:
__t7 = __t5
goto end_branch_7
} else {

}
}
{
var __t_tag_6 gopurs_runtime.Value = gopurs_runtime.RecordGet(o_3, "a")
_ = __t_tag_6
if (__t_tag_6.Type == 9 && __t_tag_6.IntVal == 1358893437 && __t_tag_6.UnsafePtr == nil) {
__t7 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 60402430, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordGet(o_3, "b")}))}, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_7
} else {

}
}
{
__t7 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}
end_branch_7:
return __t7
}), func(o_3 struct{
	a gopurs_runtime.Value
	b gopurs_runtime.Value
/*gopurs:record-v1:2:0061,0062*/
}) gopurs_runtime.Value {
var __t14 gopurs_runtime.Value
{
var __t_tag_8 gopurs_runtime.Value = o_3.b
_ = __t_tag_8
if (__t_tag_8.Type == 9 && __t_tag_8.IntVal == 1358893437 && __t_tag_8.UnsafePtr != nil) {
var __t12 gopurs_runtime.Value
{
var __t_tag_9 gopurs_runtime.Value = o_3.a
_ = __t_tag_9
if (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 1358893437 && __t_tag_9.UnsafePtr != nil) {
var __t10 gopurs_runtime.Value
{
if (gopurs_runtime.Apply2(dictEq_0.V0, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(o_3.a.UnsafePtr).V0, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(o_3.b.UnsafePtr).V0).IntVal) != (0) {
__t10 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_4, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(o_3.a.UnsafePtr).V1)}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(o_3.b.UnsafePtr).V1)})}))}, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_10
} else {

}
}
{
__t10 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}
end_branch_10:
__t12 = __t10
goto end_branch_12
} else {

}
}
{
var __t_tag_11 gopurs_runtime.Value = o_3.a
_ = __t_tag_11
if (__t_tag_11.Type == 9 && __t_tag_11.IntVal == 1358893437 && __t_tag_11.UnsafePtr == nil) {
__t12 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 60402430, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]{1, o_3.b}))}, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_12
} else {

}
}
{
__t12 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}
end_branch_12:
__t14 = __t12
goto end_branch_14
} else {

}
}
{
var __t_tag_13 gopurs_runtime.Value = o_3.a
_ = __t_tag_13
if (__t_tag_13.Type == 9 && __t_tag_13.IntVal == 1358893437 && __t_tag_13.UnsafePtr == nil) {
__t14 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 60402430, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]{1, o_3.b}))}, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_14
} else {

}
}
{
__t14 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}
end_branch_14:
return __t14
})
_ = __callback_arg_15
__callback_arg_16 := struct{
	a gopurs_runtime.Value
	b gopurs_runtime.Value
/*gopurs:record-v1:2:0061,0062*/
}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(v_1)}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(s_2)}}
_ = __callback_arg_16
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := func(__native_callback func(gopurs_runtime.Value, struct{
	a gopurs_runtime.Value
	b gopurs_runtime.Value
/*gopurs:record-v1:2:0061,0062*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_15, __callback_arg_16)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, __callback_arg_15, func() gopurs_runtime.Value {
				orig := __callback_arg_16
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_4, orig.a, orig.b)
				}())
}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, struct{
	a gopurs_runtime.Value
	b gopurs_runtime.Value
/*gopurs:record-v1:2:0061,0062*/
}) gopurs_runtime.Value](__callback_fn_0))
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}

func Call_Data_List_span(v_0_loop gopurs_runtime.Value, v1_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	rest *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0069006e00690074,0072006500730074*/
} {
span:
for {
if false { continue span }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var v1_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_1_loop
_ = v1_1
var __t1 struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	rest *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0069006e00690074,0072006500730074*/
}
{
if ((v1_1 != nil)) && ((gopurs_runtime.Apply(v_0, (v1_1).V0).IntVal) != (0)) {
// TAST (Let): v2_2_0 shape=App(Var) bindingType=(Record (Row [init: (ADT ["Data","List","Types","List"] [(TypeVar a$scope43)]), rest: (ADT ["Data","List","Types","List"] [(TypeVar a$scope43)])] Empty))
v2_2_0 := Call_Data_List_span(v_0, (v1_1).V1)
_ = v2_2_0
__t1 = struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	rest *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0069006e00690074,0072006500730074*/
}{(&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_1).V0, v2_2_0.go__init}), v2_2_0.rest}
goto end_branch_1
} else {

}
}
{
__t1 = struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	rest *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0069006e00690074,0072006500730074*/
}{(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v1_1}
}
end_branch_1:
return __t1
}
}

func Call_Data_List_span__2097567232(v_0_loop gopurs_runtime.Value, v1_1_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]) struct{
	go__init *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]
	rest *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]
/*gopurs:record-v1:2:0069006e00690074,0072006500730074*/
} {
span__2097567232:
for {
if false { continue span__2097567232 }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var v1_1 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] = v1_1_loop
_ = v1_1
var __t1 struct{
	go__init *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]
	rest *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]
/*gopurs:record-v1:2:0069006e00690074,0072006500730074*/
}
{
if ((v1_1 != nil)) && ((gopurs_runtime.Apply(v_0, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_List_3132786365_138441832((v1_1).V0))}).IntVal) != (0)) {
// TAST (Let): v2_2_0 shape=App(Var) bindingType=(Record (Row [init: (ADT ["Data","List","Types","List"] [(ADT ["Data","Tuple","Tuple"] [(ADT ["Data","Interval","Duration","DurationComponent"] []), Number])]), rest: (ADT ["Data","List","Types","List"] [(ADT ["Data","Tuple","Tuple"] [(ADT ["Data","Interval","Duration","DurationComponent"] []), Number])])] Empty))
v2_2_0 := Call_Data_List_span__2097567232(v_0, (v1_1).V1)
_ = v2_2_0
__t1 = struct{
	go__init *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]
	rest *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]
/*gopurs:record-v1:2:0069006e00690074,0072006500730074*/
}{(&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]{1, (v1_1).V0, v2_2_0.go__init}), v2_2_0.rest}
goto end_branch_1
} else {

}
}
{
__t1 = struct{
	go__init *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]
	rest *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]
/*gopurs:record-v1:2:0069006e00690074,0072006500730074*/
}{(*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]])(nil), v1_1}
}
end_branch_1:
return __t1
}
}

func Call_Data_List_snoc(xs_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], x_1 gopurs_runtime.Value) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
return gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply3(Rebox_Data_List_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V2, Get_Data_List_Types_Cons(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, x_1, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(xs_0)}))
}

func Call_Data_List_singleton(a_0 gopurs_runtime.Value) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
return (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, a_0, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})
}

func Call_Data_List_singleton__115143311(a_0_loop int64) *Constructor_Data_List_Types_Cons[int64] {
singleton__115143311:
for {
if false { continue singleton__115143311 }
var a_0 int64 = a_0_loop
_ = a_0
return (&Constructor_Data_List_Types_Cons[int64]{1, a_0, (*Constructor_Data_List_Types_Cons[int64])(nil)})
}
}

func Call_Data_List_sortBy(cmp_0 gopurs_runtime.Value) gopurs_runtime.Value {
var merge_1_0_0 gopurs_runtime.Value
_ = merge_1_0_0
var merge_1_0_0_cell *gopurs_runtime.Value
_ = merge_1_0_0_cell
// FALLBACK TCO: isLoop=false len=1
merge_1_0_0 = gopurs_runtime.Func2(func(v_2 gopurs_runtime.Value, v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t4 gopurs_runtime.Value
{
if (v_2.Type == 9 && v_2.IntVal == 1358893437 && v_2.UnsafePtr != nil) {
var __t3 gopurs_runtime.Value
{
if (v1_3.Type == 9 && v1_3.IntVal == 1358893437 && v1_3.UnsafePtr != nil) {
var __t2 gopurs_runtime.Value
{
var __t_tag_1 uint32 = uint32(gopurs_runtime.Apply2(cmp_0, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(v_2.UnsafePtr).V0, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(v1_3.UnsafePtr).V0).IntVal)
_ = __t_tag_1
if (uint32(__t_tag_1) == 380165415) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(v1_3.UnsafePtr).V0, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply2((*merge_1_0_0_cell), v_2, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(v1_3.UnsafePtr).V1)}))}))}
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(v_2.UnsafePtr).V0, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply2((*merge_1_0_0_cell), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(v_2.UnsafePtr).V1)}, v1_3))}))}
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
if (v1_3.Type == 9 && v1_3.IntVal == 1358893437 && v1_3.UnsafePtr == nil) {
__t3 = v_2
goto end_branch_3
} else {

}
}
{
__t3 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_3:
__t4 = __t3
goto end_branch_4
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 1358893437 && v_2.UnsafePtr == nil) {
__t4 = v1_3
goto end_branch_4
} else {

}
}
{
if (v1_3.Type == 9 && v1_3.IntVal == 1358893437 && v1_3.UnsafePtr == nil) {
__t4 = v_2
goto end_branch_4
} else {

}
}
{
__t4 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_4:
return __t4
})
merge_1_0_0_cell = &merge_1_0_0
var mergePairs_2_5_1 gopurs_runtime.Value
_ = mergePairs_2_5_1
var mergePairs_2_5_1_cell *gopurs_runtime.Value
_ = mergePairs_2_5_1_cell
// FALLBACK TCO: isLoop=false len=1
mergePairs_2_5_1 = gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t8 gopurs_runtime.Value
{
var __t_and_7 bool = false
if (v_3.Type == 9 && v_3.IntVal == 1358893437 && v_3.UnsafePtr != nil) {
var __t_tag_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(v_3.UnsafePtr).V1
_ = __t_tag_6
__t_and_7 = (__t_tag_6 != nil)
} else {

}
if __t_and_7 {
__t8 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply2(merge_1_0_0, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(v_3.UnsafePtr).V0, ((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(v_3.UnsafePtr).V1).V0), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply((*mergePairs_2_5_1_cell), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(v_3.UnsafePtr).V1).V1)}))}))}
goto end_branch_8
} else {

}
}
{
__t8 = v_3
}
end_branch_8:
return __t8
})
mergePairs_2_5_1_cell = &mergePairs_2_5_1
var Call_local_Data_List_mergeAll_3_9_2 func(*Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_4_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
mergeAll_3_9_2:
for {
if false { continue mergeAll_3_9_2 }
var v_4 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] = v_4_loop
_ = v_4
var __t12 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
var __t_and_11 bool = false
if (v_4 != nil) {
var __t_tag_10 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] = (v_4).V1
_ = __t_tag_10
__t_and_11 = (__t_tag_10 == nil)
} else {

}
if __t_and_11 {
__t12 = (v_4).V0
goto end_branch_12
} else {

}
}
{
v_4_loop = Rebox_Data_List_849153993_1116310629(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply(mergePairs_2_5_1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1116310629_849153993(v_4))})))
continue mergeAll_3_9_2
__t12 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
}
end_branch_12:
return __t12
}
}
_ = Call_local_Data_List_mergeAll_3_9_2
var mergeAll_3_9_2 gopurs_runtime.Value
_ = mergeAll_3_9_2
mergeAll_3_9_2 = gopurs_runtime.Func(func(v_4_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_mergeAll_3_9_2(Rebox_Data_List_849153993_1116310629(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_4_loop_val))))}
})
var Call_local_Data_List_sequences_4_13_3 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]
_ = Call_local_Data_List_sequences_4_13_3
var sequences_4_13_3 gopurs_runtime.Value
_ = sequences_4_13_3
var Call_local_Data_List_descending_4_14_4 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]
_ = Call_local_Data_List_descending_4_14_4
var Call_local_Data_List_ascending_4_15_5 func(gopurs_runtime.Value, gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]
_ = Call_local_Data_List_ascending_4_15_5
Call_local_Data_List_sequences_4_13_3 = func(v_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
sequences_4_13_3:
for {
if false { continue sequences_4_13_3 }
var v_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_5_loop
_ = v_5
var __t21 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]
{
var __t_and_17 bool = false
if (v_5 != nil) {
var __t_tag_16 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (v_5).V1
_ = __t_tag_16
__t_and_17 = (__t_tag_16 != nil)
} else {

}
if __t_and_17 {
var __t20 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]
{
var __t_tag_19 uint32 = uint32(gopurs_runtime.Apply2(cmp_0, (v_5).V0, ((v_5).V1).V0).IntVal)
_ = __t_tag_19
if (uint32(__t_tag_19) == 380165415) {
__t20 = Call_local_Data_List_descending_4_14_4(((v_5).V1).V0, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v_5).V0, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)}), ((v_5).V1).V1)
goto end_branch_20
} else {

}
}
{
// TAST (Let): __local_var_6_18 shape=Other bindingType=Any
__local_var_6_18 := (v_5).V0
_ = __local_var_6_18
__t20 = Call_local_Data_List_ascending_4_15_5(((v_5).V1).V0, gopurs_runtime.Func(func(v1_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, __local_var_6_18, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_7)}))}
}), ((v_5).V1).V1)
}
end_branch_20:
__t21 = __t20
goto end_branch_21
} else {

}
}
{
__t21 = (&Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, v_5, (*Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(nil)})
}
end_branch_21:
return __t21
}
}
sequences_4_13_3 = gopurs_runtime.Func(func(v_5_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1116310629_849153993(Call_local_Data_List_sequences_4_13_3(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_5_loop_val))))}
})
Call_local_Data_List_descending_4_14_4 = func(v_5_loop gopurs_runtime.Value, v1_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_7_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
descending_4_14_4:
for {
if false { continue descending_4_14_4 }
var v_5 gopurs_runtime.Value = v_5_loop
_ = v_5
var v1_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_6_loop
_ = v1_6
var v2_7 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_7_loop
_ = v2_7
var __t24 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]
{
var __t_and_23 bool = false
if (v2_7 != nil) {
var __t_tag_22 uint32 = uint32(gopurs_runtime.Apply2(cmp_0, v_5, (v2_7).V0).IntVal)
_ = __t_tag_22
__t_and_23 = (uint32(__t_tag_22) == 380165415)
} else {

}
if __t_and_23 {
v_5_loop = (v2_7).V0
v1_6_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, v_5, v1_6})
v2_7_loop = (v2_7).V1
continue descending_4_14_4
__t24 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] { panic("unreachable") }()
goto end_branch_24
} else {

}
}
{
__t24 = (&Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, v_5, v1_6}), Call_local_Data_List_sequences_4_13_3(v2_7)})
}
end_branch_24:
return __t24
}
}
Call_local_Data_List_ascending_4_15_5 = func(v_5_loop gopurs_runtime.Value, v1_6_loop gopurs_runtime.Value, v2_7_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
ascending_4_15_5:
for {
if false { continue ascending_4_15_5 }
var v_5 gopurs_runtime.Value = v_5_loop
_ = v_5
var v1_6 gopurs_runtime.Value = v1_6_loop
_ = v1_6
var v2_7 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_7_loop
_ = v2_7
var __t27 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]
{
var __t_and_26 bool = false
if (v2_7 != nil) {
var __t_tag_25 uint32 = uint32(gopurs_runtime.Apply2(cmp_0, v_5, (v2_7).V0).IntVal)
_ = __t_tag_25
__t_and_26 = ((uint32(__t_tag_25) == 380165415)) != (true)
} else {

}
if __t_and_26 {
v_5_loop = (v2_7).V0
v1_6_loop = gopurs_runtime.Func(func(ys_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(v1_6, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, v_5, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_8)}))})
})
v2_7_loop = (v2_7).V1
continue ascending_4_15_5
__t27 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] { panic("unreachable") }()
goto end_branch_27
} else {

}
}
{
__t27 = (&Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply(v1_6, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, v_5, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)}))})), Call_local_Data_List_sequences_4_13_3(v2_7)})
}
end_branch_27:
return __t27
}
}
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), mergeAll_3_9_2, sequences_4_13_3)
}

func Call_Data_List_sort(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): compare_1_0 shape=App(Var) bindingType=(Func [(TypeVar a$scope69), (TypeVar a$scope69)] (ADT ["Data","Ordering","Ordering"] []))
compare_1_0 := Call_Data_Ord_compare(dictOrd_0)
_ = compare_1_0
return gopurs_runtime.Func(func(xs_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_Data_List_sortBy(compare_1_0), xs_2)
})
}

func Call_Data_List_tails(v_0_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
tails:
for {
if false { continue tails }
var v_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_0_loop
_ = v_0
var __t0 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]
{
if (v_0 == nil) {
__t0 = (&Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}), (*Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(nil)})
goto end_branch_0
} else {

}
}
{
if (v_0 != nil) {
__t0 = (&Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, v_0, Call_Data_List_tails((v_0).V1)})
goto end_branch_0
} else {

}
}
{
__t0 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_Data_List_showPattern(dictShow_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Data_List_3351995458_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString("(Pattern ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_List_Types_showList(dictShow_0), "show"), v_1).StrVal()), ")"))
})})))}
}

func Call_Data_List_reverse__3670093338(__eta_norm_0_0_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
reverse__3670093338:
for {
if false { continue reverse__3670093338 }
var __eta_norm_0_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
var Call_local_Data_List_go__500577358_1_0_7 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__500577358_1_0_7:
for {
if false { continue go__500577358_1_0_7 }
var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_3_loop
_ = v1_3
var __t2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_3 == nil) {
__t2 = v_2
goto end_branch_2
} else {

}
}
{
if (v1_3 != nil) {
v_2_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_3).V0, v_2})
v1_3_loop = (v1_3).V1
continue go__500577358_1_0_7
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_List_go__500577358_1_0_7
return Call_local_Data_List_go__500577358_1_0_7((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), __eta_norm_0_0)
}
}

func Call_Data_List_reverse__4012840474(__eta_norm_0_0_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] {
reverse__4012840474:
for {
if false { continue reverse__4012840474 }
var __eta_norm_0_0 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
var Call_local_Data_List_go__952457181_1_0_9 func(*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]], *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] = func(v_2_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]], v1_3_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] {
go__952457181_1_0_9:
for {
if false { continue go__952457181_1_0_9 }
var v_2 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] = v1_3_loop
_ = v1_3
var __t2 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]
{
if (v1_3 == nil) {
__t2 = v_2
goto end_branch_2
} else {

}
}
{
if (v1_3 != nil) {
v_2_loop = (&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]{1, (v1_3).V0, v_2})
v1_3_loop = (v1_3).V1
continue go__952457181_1_0_9
__t2 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
__t2 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_List_go__952457181_1_0_9
return Call_local_Data_List_go__952457181_1_0_9((*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]])(nil), __eta_norm_0_0)
}
}

func Call_Data_List_reverse__4275590618(__eta_norm_0_0_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] {
reverse__4275590618:
for {
if false { continue reverse__4275590618 }
var __eta_norm_0_0 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
var Call_local_Data_List_go__2332352139_1_0_11 func(*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]], *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] = func(v_2_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]], v1_3_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] {
go__2332352139_1_0_11:
for {
if false { continue go__2332352139_1_0_11 }
var v_2 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] = v1_3_loop
_ = v1_3
var __t2 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]
{
if (v1_3 == nil) {
__t2 = v_2
goto end_branch_2
} else {

}
}
{
if (v1_3 != nil) {
v_2_loop = (&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]{1, (v1_3).V0, v_2})
v1_3_loop = (v1_3).V1
continue go__2332352139_1_0_11
__t2 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
__t2 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_List_go__2332352139_1_0_11
return Call_local_Data_List_go__2332352139_1_0_11((*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]])(nil), __eta_norm_0_0)
}
}

func Call_Data_List_reverse__1665941850(__eta_norm_0_0_loop *Constructor_Data_List_Types_Cons[struct{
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
}]) *Constructor_Data_List_Types_Cons[struct{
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
}] {
reverse__1665941850:
for {
if false { continue reverse__1665941850 }
var __eta_norm_0_0 *Constructor_Data_List_Types_Cons[struct{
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
}] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
var Call_local_Data_List_go__2594056102_1_0_13 func(*Constructor_Data_List_Types_Cons[struct{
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
}], *Constructor_Data_List_Types_Cons[struct{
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
}]) *Constructor_Data_List_Types_Cons[struct{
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
}] = func(v_2_loop *Constructor_Data_List_Types_Cons[struct{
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
}], v1_3_loop *Constructor_Data_List_Types_Cons[struct{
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
}]) *Constructor_Data_List_Types_Cons[struct{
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
}] {
go__2594056102_1_0_13:
for {
if false { continue go__2594056102_1_0_13 }
var v_2 *Constructor_Data_List_Types_Cons[struct{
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
}] = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[struct{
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
}] = v1_3_loop
_ = v1_3
var __t2 *Constructor_Data_List_Types_Cons[struct{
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
}]
{
if (v1_3 == nil) {
__t2 = v_2
goto end_branch_2
} else {

}
}
{
if (v1_3 != nil) {
v_2_loop = (&Constructor_Data_List_Types_Cons[struct{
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
}]{1, (v1_3).V0, v_2})
v1_3_loop = (v1_3).V1
continue go__2594056102_1_0_13
__t2 = func() *Constructor_Data_List_Types_Cons[struct{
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
}] { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
__t2 = func() *Constructor_Data_List_Types_Cons[struct{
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
}] { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_List_go__2594056102_1_0_13
return Call_local_Data_List_go__2594056102_1_0_13((*Constructor_Data_List_Types_Cons[struct{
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
}])(nil), __eta_norm_0_0)
}
}

func Call_Data_List_takeWhile(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
var Call_local_Data_List_go__go_1_0_18 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_1_0_18:
for {
if false { continue go__go_1_0_18 }
var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_3_loop
_ = v1_3
var __t3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if ((v1_3 != nil)) && ((gopurs_runtime.Apply(p_0, (v1_3).V0).IntVal) != (0)) {
v_2_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_3).V0, v_2})
v1_3_loop = (v1_3).V1
continue go__go_1_0_18
__t3 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_3
} else {

}
}
{
var Call_local_Data_List_go__go_4_1_19 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_4_1_19:
for {
if false { continue go__go_4_1_19 }
var v_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_5_loop
_ = v_5
var v1_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_6_loop
_ = v1_6
var __t2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_6 == nil) {
__t2 = v_5
goto end_branch_2
} else {

}
}
{
if (v1_6 != nil) {
v_5_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_6).V0, v_5})
v1_6_loop = (v1_6).V1
continue go__go_4_1_19
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_List_go__go_4_1_19
__t3 = Call_local_Data_List_go__go_4_1_19((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_2)
}
end_branch_3:
return __t3
}
}
_ = Call_local_Data_List_go__go_1_0_18
var go__go_1_0_18 func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value
_ = go__go_1_0_18
go__go_1_0_18 = func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v1_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_go__go_1_0_18(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_2_loop_val), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_3_loop_val)))}
})
}
return go__go_1_0_18(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
}

func Call_Data_List_takeWhile__908444224(p_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
takeWhile__908444224:
for {
if false { continue takeWhile__908444224 }
var p_0 gopurs_runtime.Value = p_0_loop
_ = p_0
var Call_local_Data_List_go__500577358_1_0_20 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__500577358_1_0_20:
for {
if false { continue go__500577358_1_0_20 }
var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_3_loop
_ = v1_3
var __t5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if ((v1_3 != nil)) && ((gopurs_runtime.Apply(p_0, (v1_3).V0).IntVal) != (0)) {
v_2_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_3).V0, v_2})
v1_3_loop = (v1_3).V1
continue go__500577358_1_0_20
__t5 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_5
} else {

}
}
{
var Call_local_Data_List_go__500577358_4_2_22 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__500577358_4_2_22:
for {
if false { continue go__500577358_4_2_22 }
var v_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_5_loop
_ = v_5
var v1_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_6_loop
_ = v1_6
var __t4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_6 == nil) {
__t4 = v_5
goto end_branch_4
} else {

}
}
{
if (v1_6 != nil) {
v_5_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_6).V0, v_5})
v1_6_loop = (v1_6).V1
continue go__500577358_4_2_22
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_4
} else {

}
}
{
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_4:
return __t4
}
}
_ = Call_local_Data_List_go__500577358_4_2_22
__t5 = Call_local_Data_List_go__500577358_4_2_22((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_2)
}
end_branch_5:
return __t5
}
}
_ = Call_local_Data_List_go__500577358_1_0_20
var go__500577358_1_0_20 func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value
_ = go__500577358_1_0_20
go__500577358_1_0_20 = func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v1_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_go__500577358_1_0_20(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_2_loop_val), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_3_loop_val)))}
})
}
return go__500577358_1_0_20(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
}
}

func Call_Data_List_unsnoc(lst_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}; V1 bool} {
var Call_local_Data_List_go__go_1_0_24 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
}] = func(v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
}] {
go__go_1_0_24:
for {
if false { continue go__go_1_0_24 }
var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_3_loop
_ = v1_3
var __t3 *Constructor_Data_Maybe_Just[struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
}]
{
if (v_2 == nil) {
__t3 = Rebox_Data_List_3094389156_3270864776(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}))
goto end_branch_3
} else {

}
}
{
if (v_2 != nil) {
var __t2 *Constructor_Data_Maybe_Just[struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
}]
{
var __t_tag_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (v_2).V1
_ = __t_tag_1
if (__t_tag_1 == nil) {
__t2 = Rebox_Data_List_3094389156_3270864776(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
}; V1 bool}{struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
}{(v_2).V0, v1_3}, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_5, orig.last, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.revInit)})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
goto end_branch_2
} else {

}
}
{
v_2_loop = (v_2).V1
v1_3_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v_2).V0, v1_3})
continue go__go_1_0_24
__t2 = func() *Constructor_Data_Maybe_Just[struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
}] { panic("unreachable") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() *Constructor_Data_Maybe_Just[struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
}] { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}
_ = Call_local_Data_List_go__go_1_0_24
// TAST (Let): __local_var_2_4 shape=App(Other) bindingType=(ADT ["Data","Maybe","Maybe"] [(Record (Row [revInit: (ADT ["Data","List","Types","List"] [(TypeVar a$scope91)]), last: (TypeVar a$scope91)] Empty))])
__local_var_2_4 := Call_local_Data_List_go__go_1_0_24(lst_0, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))
_ = __local_var_2_4
var __t7 struct{V0 struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}; V1 bool}
{
if (__local_var_2_4 != nil) {
var Call_local_Data_List_go__go_3_5_25 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_3_5_25:
for {
if false { continue go__go_3_5_25 }
var v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_4_loop
_ = v_4
var v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_5_loop
_ = v1_5
var __t6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_5 == nil) {
__t6 = v_4
goto end_branch_6
} else {

}
}
{
if (v1_5 != nil) {
v_4_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_5).V0, v_4})
v1_5_loop = (v1_5).V1
continue go__go_3_5_25
__t6 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_6
} else {

}
}
{
__t6 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}
}
_ = Call_local_Data_List_go__go_3_5_25
__t7 = func() struct{V0 struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}; V1 bool} {
				_v := func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_2, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_go__go_3_5_25((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), (__local_var_2_4).V0.revInit))}, (__local_var_2_4).V0.last), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}; V1 bool}{V0: func() struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
} {
					orig := (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}{}
					clone.go__init = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "init"))
					clone.last = gopurs_runtime.RecordGet(orig, "last")
					return clone
				}(), V1: true}
				}
				return struct{V0 struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}; V1 bool}{V0: struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}{}, V1: false}
			}()
goto end_branch_7
} else {

}
}
{
__t7 = func() struct{V0 struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}; V1 bool} {
				_v := func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}; V1 bool}{V0: func() struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
} {
					orig := (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}{}
					clone.go__init = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "init"))
					clone.last = gopurs_runtime.RecordGet(orig, "last")
					return clone
				}(), V1: true}
				}
				return struct{V0 struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}; V1 bool}{V0: struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}{}, V1: false}
			}()
}
end_branch_7:
return __t7
}

func Call_Data_List_zipWith(f_0 gopurs_runtime.Value, xs_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], ys_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
var Call_local_Data_List_go__go_3_0_26 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_3_0_26:
for {
if false { continue go__go_3_0_26 }
var v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_4_loop
_ = v_4
var v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_5_loop
_ = v1_5
var v2_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_6_loop
_ = v2_6
var __t1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v_4 == nil) {
__t1 = v2_6
goto end_branch_1
} else {

}
}
{
if (v1_5 == nil) {
__t1 = v2_6
goto end_branch_1
} else {

}
}
{
if ((v_4 != nil)) && ((v1_5 != nil)) {
v_4_loop = (v_4).V1
v1_5_loop = (v1_5).V1
v2_6_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply2(f_0, (v_4).V0, (v1_5).V0), v2_6})
continue go__go_3_0_26
__t1 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_1
} else {

}
}
{
__t1 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}
_ = Call_local_Data_List_go__go_3_0_26
return gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply(Get_Data_List_reverse(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_go__go_3_0_26(xs_1, ys_2, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)))}))
}

func Call_Data_List_zipWith__2931612499(f_unused_0_loop gopurs_runtime.Value, xs_1_loop *Constructor_Data_List_Types_Cons[int64], ys_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] {
zipWith__2931612499:
for {
if false { continue zipWith__2931612499 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var xs_1 *Constructor_Data_List_Types_Cons[int64] = xs_1_loop
_ = xs_1
var ys_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = ys_2_loop
_ = ys_2
var Call_local_Data_List_go__2529317215_3_0_27 func(*Constructor_Data_List_Types_Cons[int64], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] = func(v_4_loop *Constructor_Data_List_Types_Cons[int64], v1_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_6_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] {
go__2529317215_3_0_27:
for {
if false { continue go__2529317215_3_0_27 }
var v_4 *Constructor_Data_List_Types_Cons[int64] = v_4_loop
_ = v_4
var v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_5_loop
_ = v1_5
var v2_6 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] = v2_6_loop
_ = v2_6
var __t2 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]
{
if (v_4 == nil) {
__t2 = v2_6
goto end_branch_2
} else {

}
}
{
if (v1_5 == nil) {
__t2 = v2_6
goto end_branch_2
} else {

}
}
{
if ((v_4 != nil)) && ((v1_5 != nil)) {
v_4_loop = (v_4).V1
v1_5_loop = (v1_5).V1
v2_6_loop = (&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]{1, (&Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{1, (v_4).V0, (v1_5).V0}), v2_6})
continue go__2529317215_3_0_27
__t2 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
__t2 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_List_go__2529317215_3_0_27
var Call_local_Data_List_go__2332352139_4_3_29 func(*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]], *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] = func(v_5_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]], v1_6_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] {
go__2332352139_4_3_29:
for {
if false { continue go__2332352139_4_3_29 }
var v_5 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] = v_5_loop
_ = v_5
var v1_6 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] = v1_6_loop
_ = v1_6
var __t5 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]
{
if (v1_6 == nil) {
__t5 = v_5
goto end_branch_5
} else {

}
}
{
if (v1_6 != nil) {
v_5_loop = (&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]{1, (v1_6).V0, v_5})
v1_6_loop = (v1_6).V1
continue go__2332352139_4_3_29
__t5 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] { panic("unreachable") }()
goto end_branch_5
} else {

}
}
{
__t5 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] { panic("Failed pattern match") }()
}
end_branch_5:
return __t5
}
}
_ = Call_local_Data_List_go__2332352139_4_3_29
return Call_local_Data_List_go__2332352139_4_3_29((*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]])(nil), Call_local_Data_List_go__2529317215_3_0_27(xs_1, ys_2, (*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]])(nil)))
}
}

func Call_Data_List_zipWithA(dictApplicative_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): sequence1_1_0 shape=App(Other) bindingType=(Func [(ADT ["Data","List","Types","List"] [(TypeApp (TypeVar m$scope114) [(TypeVar c$scope117)])])] (TypeApp (TypeVar m$scope114) [(ADT ["Data","List","Types","List"] [(TypeVar c$scope117)])]))
sequence1_1_0 := gopurs_runtime.Apply2(Rebox_Data_List_3043886126_3037784642(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_List_Types_traversableList())).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(dictApplicative_0)}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_1
}))
_ = sequence1_1_0
return gopurs_runtime.Func3(func(f_2 gopurs_runtime.Value, xs_3 gopurs_runtime.Value, ys_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(sequence1_1_0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_zipWith(f_2, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_3), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_4)))})
})
}

func Call_Data_List_go__range(start_0 int64, end_1 int64) *Constructor_Data_List_Types_Cons[int64] {
var __t4 *Constructor_Data_List_Types_Cons[int64]
{
if (start_0) == (end_1) {
__t4 = (&Constructor_Data_List_Types_Cons[int64]{1, start_0, (*Constructor_Data_List_Types_Cons[int64])(nil)})
goto end_branch_4
} else {

}
}
{
var Call_local_Data_List_go__535684919_2_0_31 func(int64, int64, int64, *Constructor_Data_List_Types_Cons[int64]) *Constructor_Data_List_Types_Cons[int64] = func(s_3_loop int64, e_4_loop int64, step_5_loop int64, rest_6_loop *Constructor_Data_List_Types_Cons[int64]) *Constructor_Data_List_Types_Cons[int64] {
go__535684919_2_0_31:
for {
if false { continue go__535684919_2_0_31 }
var s_3 int64 = s_3_loop
_ = s_3
var e_4 int64 = e_4_loop
_ = e_4
var step_5 int64 = step_5_loop
_ = step_5
var rest_6 *Constructor_Data_List_Types_Cons[int64] = rest_6_loop
_ = rest_6
var __t2 *Constructor_Data_List_Types_Cons[int64]
{
if (s_3) == (e_4) {
__t2 = (&Constructor_Data_List_Types_Cons[int64]{1, s_3, rest_6})
goto end_branch_2
} else {

}
}
{
s_3_loop = gopurs_runtime.IntAdd(s_3, step_5)
e_4_loop = e_4
step_5_loop = step_5
rest_6_loop = (&Constructor_Data_List_Types_Cons[int64]{1, s_3, rest_6})
continue go__535684919_2_0_31
__t2 = func() *Constructor_Data_List_Types_Cons[int64] { panic("unreachable") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_List_go__535684919_2_0_31
var __t3 int64
{
if (start_0) > (end_1) {
__t3 = int64(1)
goto end_branch_3
} else {

}
}
{
__t3 = int64(-1)
}
end_branch_3:
__t4 = Call_local_Data_List_go__535684919_2_0_31(end_1, start_0, __t3, (*Constructor_Data_List_Types_Cons[int64])(nil))
}
end_branch_4:
return __t4
}

func Call_Data_List_partition(p_0 gopurs_runtime.Value, xs_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{
	no *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	yes *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006e006f,007900650073*/
} {
__callback_fn_0 := Rebox_Data_List_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V2
_ = __callback_fn_0
__callback_arg_3 := gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(x_2 gopurs_runtime.Value, v_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (gopurs_runtime.Apply(p_0, x_2).IntVal) != (0) {
__t1 = gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_3, gopurs_runtime.RecordGet(v_3, "no"), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, x_2, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(v_3, "yes"))}))})
goto end_branch_1
} else {

}
}
{
__t1 = gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_3, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, x_2, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(v_3, "no"))}))}, gopurs_runtime.RecordGet(v_3, "yes"))
}
end_branch_1:
return __t1
}), func(x_2 gopurs_runtime.Value, v_3 struct{
	no *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	yes *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006e006f,007900650073*/
}) gopurs_runtime.Value {
var __t2 gopurs_runtime.Value
{
if (gopurs_runtime.Apply(p_0, x_2).IntVal) != (0) {
__t2 = gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_3, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(v_3.no)}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, x_2, v_3.yes}))})
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_3, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, x_2, v_3.no}))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(v_3.yes)})
}
end_branch_2:
return __t2
})
_ = __callback_arg_3
__callback_arg_4 := struct{
	no *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	yes *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006e006f,007900650073*/
}{(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)}
_ = __callback_arg_4
__callback_arg_5 := xs_1
_ = __callback_arg_5
return func() struct{
	no *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	yes *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006e006f,007900650073*/
} {
					orig := func(__native_callback func(gopurs_runtime.Value, struct{
	no *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	yes *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006e006f,007900650073*/
}, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_3, __callback_arg_4, __callback_arg_5)
} else {

}
return gopurs_runtime.Apply3(__callback_fn_0, __callback_arg_3, func() gopurs_runtime.Value {
				orig := __callback_arg_4
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_3, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.no)}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.yes)})
				}(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__callback_arg_5)})
}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, struct{
	no *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	yes *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006e006f,007900650073*/
}, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value](__callback_fn_0))
					_ = orig
					clone := struct{
	no *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	yes *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006e006f,007900650073*/
}{}
					clone.no = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "no"))
					clone.yes = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "yes"))
					return clone
				}()
}

func Call_Data_List_null(v_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) bool {
return (v_0 == nil)
}

func Call_Data_List_null__3210256500(v_0_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) bool {
null__3210256500:
for {
if false { continue null__3210256500 }
var v_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_0_loop
_ = v_0
return (v_0 == nil)
}
}

func Call_Data_List_null__1968419687(v_0_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]) bool {
null__1968419687:
for {
if false { continue null__1968419687 }
var v_0 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] = v_0_loop
_ = v_0
return (v_0 == nil)
}
}

func Call_Data_List_null__3230589941(v_0_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[string, []gopurs_runtime.Value]]) bool {
null__3230589941:
for {
if false { continue null__3230589941 }
var v_0 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[string, []gopurs_runtime.Value]] = v_0_loop
_ = v_0
return (v_0 == nil)
}
}

func Call_Data_List_nubBy(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
var Call_local_Data_List_go__go_1_0_33 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_2_loop gopurs_runtime.Value, v1_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_1_0_33:
for {
if false { continue go__go_1_0_33 }
var v_2 gopurs_runtime.Value = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_3_loop
_ = v1_3
var v2_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_4_loop
_ = v2_4
var __t3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v2_4 == nil) {
__t3 = v1_3
goto end_branch_3
} else {

}
}
{
if (v2_4 != nil) {
// TAST (Let): v3_5_1 shape=App(Var) bindingType=(Record (Row [found: Boolean, result: (ADT ["Data","List","Internal","Set"] [(TypeVar a$scope133)])] Empty))
v3_5_1 := Call_Data_List_Internal_insertAndLookupBy(p_0, (v2_4).V0, v_2)
_ = v3_5_1
var __t2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if v3_5_1.found {
v_2_loop = v3_5_1.result
v1_3_loop = v1_3
v2_4_loop = (v2_4).V1
continue go__go_1_0_33
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
v_2_loop = v3_5_1.result
v1_3_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v2_4).V0, v1_3})
v2_4_loop = (v2_4).V1
continue go__go_1_0_33
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}
_ = Call_local_Data_List_go__go_1_0_33
var go__go_1_0_33 gopurs_runtime.Value
_ = go__go_1_0_33
go__go_1_0_33 = gopurs_runtime.Func(func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v1_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v2_4_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_go__go_1_0_33(v_2_loop_val, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_3_loop_val), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v2_4_loop_val)))}
})
})
})
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_List_reverse(), gopurs_runtime.Apply2(go__go_1_0_33, Get_Data_List_Internal_emptySet(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}))
}

func Call_Data_List_nub(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
return Call_Data_List_nubBy(Call_Data_Ord_compare(dictOrd_0))
}

func Call_Data_List_mapMaybe(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
var Call_local_Data_List_go__go_1_0_34 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_1_0_34:
for {
if false { continue go__go_1_0_34 }
var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_3_loop
_ = v1_3
var __t5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_3 == nil) {
var Call_local_Data_List_go__go_4_1_35 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_4_1_35:
for {
if false { continue go__go_4_1_35 }
var v_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_5_loop
_ = v_5
var v1_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_6_loop
_ = v1_6
var __t2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_6 == nil) {
__t2 = v_5
goto end_branch_2
} else {

}
}
{
if (v1_6 != nil) {
v_5_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_6).V0, v_5})
v1_6_loop = (v1_6).V1
continue go__go_4_1_35
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_List_go__go_4_1_35
__t5 = Call_local_Data_List_go__go_4_1_35((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_2)
goto end_branch_5
} else {

}
}
{
if (v1_3 != nil) {
// TAST (Let): v2_4_3 shape=App(Other) bindingType=(ADT ["Data","Maybe","Maybe"] [(TypeVar b$scope147)])
v2_4_3 := gopurs_runtime.Apply(f_0, (v1_3).V0)
_ = v2_4_3
var __t4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v2_4_3.Type == 9 && v2_4_3.IntVal == 930809136 && v2_4_3.UnsafePtr == nil) {
v_2_loop = v_2
v1_3_loop = (v1_3).V1
continue go__go_1_0_34
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_4
} else {

}
}
{
if (v2_4_3.Type == 9 && v2_4_3.IntVal == 930809136 && v2_4_3.UnsafePtr != nil) {
v_2_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v2_4_3.UnsafePtr).V0, v_2})
v1_3_loop = (v1_3).V1
continue go__go_1_0_34
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_4
} else {

}
}
{
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_4:
__t5 = __t4
goto end_branch_5
} else {

}
}
{
__t5 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_5:
return __t5
}
}
_ = Call_local_Data_List_go__go_1_0_34
var go__go_1_0_34 func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value
_ = go__go_1_0_34
go__go_1_0_34 = func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v1_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_go__go_1_0_34(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_2_loop_val), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_3_loop_val)))}
})
}
return go__go_1_0_34(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
}

func Call_Data_List_manyRec(dictMonadRec_0 *Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value], dictAlternative_1 *Constructor_Control_Alternative_Alternative[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Plus1_2_0 shape=App(Other) bindingType=Any
Plus1_2_0 := gopurs_runtime.Apply(dictAlternative_1.V1, gopurs_runtime.Value{})
_ = Plus1_2_0
// TAST (Let): pure1_3_1 shape=App(Var) bindingType=(Func [(ADT ["Control","Monad","Rec","Class","Step"] [(ADT ["Data","List","Types","List"] [(TypeVar a$scope153)]), (ADT ["Data","List","Types","List"] [(TypeVar a$scope153)])])] (TypeApp (TypeVar f$scope152) [(ADT ["Control","Monad","Rec","Class","Step"] [(ADT ["Data","List","Types","List"] [(TypeVar a$scope153)]), (ADT ["Data","List","Types","List"] [(TypeVar a$scope153)])])]))
pure1_3_1 := Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(dictAlternative_1.V0, gopurs_runtime.Value{})))
_ = pure1_3_1
return gopurs_runtime.Func(func(p_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictMonadRec_0.V1, gopurs_runtime.Func(func(acc_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictMonadRec_0.V0, gopurs_runtime.Value{}), "Bind1"), gopurs_runtime.Value{}), "bind"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Plus1_2_0, "Alt0"), gopurs_runtime.Value{}), "alt"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Plus1_2_0, "Alt0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), Get_Control_Monad_Rec_Class_Loop(), p_4), gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictAlternative_1.V0, gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 60402430, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]{1, Get_Data_Unit_unit()}))})), gopurs_runtime.Func(func(aa_6 gopurs_runtime.Value) gopurs_runtime.Value {
var __t4 gopurs_runtime.Value
{
if (aa_6.Type == 9 && aa_6.IntVal == 525585346) {
__t4 = gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (*Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value])(aa_6.UnsafePtr).V0, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](acc_5)}))}}))}
goto end_branch_4
} else {

}
}
{
if (aa_6.Type == 9 && aa_6.IntVal == 60402430) {
var Call_local_Data_List_go__go_7_2_36 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_8_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_9_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_7_2_36:
for {
if false { continue go__go_7_2_36 }
var v_8 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_8_loop
_ = v_8
var v1_9 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_9_loop
_ = v1_9
var __t3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_9 == nil) {
__t3 = v_8
goto end_branch_3
} else {

}
}
{
if (v1_9 != nil) {
v_8_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_9).V0, v_8})
v1_9_loop = (v1_9).V1
continue go__go_7_2_36
__t3 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_3
} else {

}
}
{
__t3 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}
_ = Call_local_Data_List_go__go_7_2_36
__t4 = gopurs_runtime.Value{Type: 9, IntVal: 60402430, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_go__go_7_2_36((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](acc_5)))}}))}
goto end_branch_4
} else {

}
}
{
__t4 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_4:
return gopurs_runtime.Apply(pure1_3_1, __t4)
}))
}), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
})
}

func Call_Data_List_someRec(dictMonadRec_0 *Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value], dictAlternative_1 *Constructor_Control_Alternative_Alternative[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): manyRec2_2_0 shape=App(Var) bindingType=(Func [(TypeApp (TypeVar f$scope162) [(TypeVar a$scope163)])] (TypeApp (TypeVar f$scope162) [(ADT ["Data","List","Types","List"] [(TypeVar a$scope163)])]))
manyRec2_2_0 := Call_Data_List_manyRec(dictMonadRec_0, dictAlternative_1)
_ = manyRec2_2_0
return gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictAlternative_1.V0, gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictAlternative_1.V1, gopurs_runtime.Value{}), "Alt0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), Get_Data_List_Types_Cons(), v_3), gopurs_runtime.Apply(manyRec2_2_0, v_3))
})
}

func Call_Data_List_some(dictAlternative_0 *Constructor_Control_Alternative_Alternative[gopurs_runtime.Value], dictLazy_1 *Constructor_Control_Lazy_Lazy[gopurs_runtime.Value], v_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictAlternative_0.V0, gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictAlternative_0.V1, gopurs_runtime.Value{}), "Alt0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), Get_Data_List_Types_Cons(), v_2), gopurs_runtime.Apply(dictLazy_1.V0, gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_many(dictAlternative_0, dictLazy_1, v_2)
})))
}

func Call_Data_List_many(dictAlternative_0 *Constructor_Control_Alternative_Alternative[gopurs_runtime.Value], dictLazy_1 *Constructor_Control_Lazy_Lazy[gopurs_runtime.Value], v_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictAlternative_0.V1, gopurs_runtime.Value{}), "Alt0"), gopurs_runtime.Value{}), "alt"), Call_Data_List_some(dictAlternative_0, dictLazy_1, v_2), gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictAlternative_0.V0, gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}))
}

func Call_Data_List_length__2449901444(__eta_norm_0_0_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) int64 {
length__2449901444:
for {
if false { continue length__2449901444 }
var __eta_norm_0_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
var Call_local_Data_List_go__go_1_0_38 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value = func(b_2_loop gopurs_runtime.Value, v_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
go__go_1_0_38:
for {
if false { continue go__go_1_0_38 }
var b_2 gopurs_runtime.Value = b_2_loop
_ = b_2
var v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_3_loop
_ = v_3
var __t1 gopurs_runtime.Value
{
if (v_3 == nil) {
__t1 = b_2
goto end_branch_1
} else {

}
}
{
if (v_3 != nil) {
b_2_loop = gopurs_runtime.Int(gopurs_runtime.IntAdd(b_2.IntVal, int64(1)))
v_3_loop = (v_3).V1
continue go__go_1_0_38
__t1 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}
_ = Call_local_Data_List_go__go_1_0_38
return Call_local_Data_List_go__go_1_0_38(gopurs_runtime.Int(int64(0)), __eta_norm_0_0).IntVal
}
}

func Call_Data_List_length__3938726699(__eta_norm_0_0_loop *Constructor_Data_List_Types_Cons[struct{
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
}]) int64 {
length__3938726699:
for {
if false { continue length__3938726699 }
var __eta_norm_0_0 *Constructor_Data_List_Types_Cons[struct{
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
}] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
var Call_local_Data_List_go__go_1_0_39 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value = func(b_2_loop gopurs_runtime.Value, v_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
go__go_1_0_39:
for {
if false { continue go__go_1_0_39 }
var b_2 gopurs_runtime.Value = b_2_loop
_ = b_2
var v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_3_loop
_ = v_3
var __t1 gopurs_runtime.Value
{
if (v_3 == nil) {
__t1 = b_2
goto end_branch_1
} else {

}
}
{
if (v_3 != nil) {
b_2_loop = gopurs_runtime.Int(gopurs_runtime.IntAdd(b_2.IntVal, int64(1)))
v_3_loop = (v_3).V1
continue go__go_1_0_39
__t1 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}
_ = Call_local_Data_List_go__go_1_0_39
return Call_local_Data_List_go__go_1_0_39(gopurs_runtime.Int(int64(0)), Rebox_Data_List_3120380191_849153993(__eta_norm_0_0)).IntVal
}
}

func Call_Data_List_last(v_0_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
last:
for {
if false { continue last }
var v_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_0_loop
_ = v_0
var __t2 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v_0 != nil) {
var __t1 struct{V0 gopurs_runtime.Value; V1 bool}
{
var __t_tag_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (v_0).V1
_ = __t_tag_0
if (__t_tag_0 == nil) {
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{(v_0).V0, true}
goto end_branch_1
} else {

}
}
{
v_0_loop = (v_0).V1
continue last
__t1 = func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] { panic("unreachable") }())}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
end_branch_1:
__t2 = __t1
goto end_branch_2
} else {

}
}
{
__t2 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_2:
return __t2
}
}

func Call_Data_List_insertBy(v_0_loop gopurs_runtime.Value, v1_1_loop gopurs_runtime.Value, v2_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
insertBy:
for {
if false { continue insertBy }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var v1_1 gopurs_runtime.Value = v1_1_loop
_ = v1_1
var v2_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_2_loop
_ = v2_2
var __t2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v2_2 == nil) {
__t2 = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, v1_1, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})
goto end_branch_2
} else {

}
}
{
if (v2_2 != nil) {
var __t1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
var __t_tag_0 uint32 = uint32(gopurs_runtime.Apply2(v_0, v1_1, (v2_2).V0).IntVal)
_ = __t_tag_0
if (uint32(__t_tag_0) == 380165415) {
__t1 = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v2_2).V0, Call_Data_List_insertBy(v_0, v1_1, (v2_2).V1)})
goto end_branch_1
} else {

}
}
{
__t1 = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, v1_1, v2_2})
}
end_branch_1:
__t2 = __t1
goto end_branch_2
} else {

}
}
{
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}

func Call_Data_List_insertAt(v_0_loop int64, v1_1_loop gopurs_runtime.Value, v2_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
insertAt:
for {
if false { continue insertAt }
var v_0 int64 = v_0_loop
_ = v_0
var v1_1 gopurs_runtime.Value = v1_1_loop
_ = v1_1
var v2_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_2_loop
_ = v2_2
var __t2 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v_0) == (int64(0)) {
__t2 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, v1_1, v2_2}))}, true}
goto end_branch_2
} else {

}
}
{
if (v2_2 != nil) {
// TAST (Let): __local_var_3_0 shape=App(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","List","Types","List"] [(TypeVar a$scope192)])])
__local_var_3_0 := Rebox_Data_List_3094389156_1978018568(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := Call_Data_List_insertAt(gopurs_runtime.IntSub(v_0, int64(1)), v1_1, (v2_2).V1)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
_ = __local_var_3_0
var __t1 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (__local_var_3_0 != nil) {
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v2_2).V0, (__local_var_3_0).V0}))}, true}
goto end_branch_1
} else {

}
}
{
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_1:
__t2 = __t1
goto end_branch_2
} else {

}
}
{
__t2 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_2:
return __t2
}
}

func Call_Data_List_insert(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_List_insertBy(), Call_Data_Ord_compare(dictOrd_0))
}

func Call_Data_List_go__init(lst_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
// TAST (Let): __local_var_1_0 shape=App(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(Record (Row [init: (ADT ["Data","List","Types","List"] [(TypeVar a$scope201)]), last: (TypeVar a$scope201)] Empty))])
__local_var_1_0 := Rebox_Data_List_3094389156_3371309921(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := Call_Data_List_unsnoc(lst_0)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_2, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.go__init)}, orig.last)
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
_ = __local_var_1_0
var __t1 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (__local_var_1_0 != nil) {
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((__local_var_1_0).V0.go__init)}, true}
goto end_branch_1
} else {

}
}
{
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_1:
return __t1
}

func Call_Data_List_index(v_0_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_1_loop int64) struct{V0 gopurs_runtime.Value; V1 bool} {
index:
for {
if false { continue index }
var v_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_0_loop
_ = v_0
var v1_1 int64 = v1_1_loop
_ = v1_1
var __t1 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v_0 == nil) {
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
goto end_branch_1
} else {

}
}
{
if (v_0 != nil) {
var __t0 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v1_1) == (int64(0)) {
__t0 = struct{V0 gopurs_runtime.Value; V1 bool}{(v_0).V0, true}
goto end_branch_0
} else {

}
}
{
v_0_loop = (v_0).V1
v1_1_loop = gopurs_runtime.IntSub(v1_1, int64(1))
continue index
__t0 = func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] { panic("unreachable") }())}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
end_branch_0:
__t1 = __t0
goto end_branch_1
} else {

}
}
{
__t1 = func() struct{V0 gopurs_runtime.Value; V1 bool} { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}

func Call_Data_List_head(v_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
var __t0 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v_0 == nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
goto end_branch_0
} else {

}
}
{
if (v_0 != nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 bool}{(v_0).V0, true}
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 gopurs_runtime.Value; V1 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Data_List_transpose(v_0_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
transpose:
for {
if false { continue transpose }
var v_0 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] = v_0_loop
_ = v_0
var __t15 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]
{
if (v_0 == nil) {
__t15 = (*Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(nil)
goto end_branch_15
} else {

}
}
{
if (v_0 != nil) {
var __t14 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]
{
var __t_tag_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (v_0).V0
_ = __t_tag_0
if (__t_tag_0 == nil) {
v_0_loop = (v_0).V1
continue transpose
__t14 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] { panic("unreachable") }()
goto end_branch_14
} else {

}
}
{
var __t_tag_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (v_0).V0
_ = __t_tag_1
if (__t_tag_1 != nil) {
var Call_local_Data_List_go__go_1_2_40 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_3_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_1_2_40:
for {
if false { continue go__go_1_2_40 }
var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] = v1_3_loop
_ = v1_3
var __t7 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_3 == nil) {
var Call_local_Data_List_go__go_4_3_41 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_4_3_41:
for {
if false { continue go__go_4_3_41 }
var v_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_5_loop
_ = v_5
var v1_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_6_loop
_ = v1_6
var __t4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_6 == nil) {
__t4 = v_5
goto end_branch_4
} else {

}
}
{
if (v1_6 != nil) {
v_5_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_6).V0, v_5})
v1_6_loop = (v1_6).V1
continue go__go_4_3_41
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_4
} else {

}
}
{
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_4:
return __t4
}
}
_ = Call_local_Data_List_go__go_4_3_41
__t7 = Call_local_Data_List_go__go_4_3_41((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_2)
goto end_branch_7
} else {

}
}
{
if (v1_3 != nil) {
// TAST (Let): v2_4_5 shape=App(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(TypeVar b$scope147)])
v2_4_5 := gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := Call_Data_List_head((v1_3).V0)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
_ = v2_4_5
var __t6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v2_4_5 == nil) {
v_2_loop = v_2
v1_3_loop = (v1_3).V1
continue go__go_1_2_40
__t6 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_6
} else {

}
}
{
if (v2_4_5 != nil) {
v_2_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v2_4_5).V0, v_2})
v1_3_loop = (v1_3).V1
continue go__go_1_2_40
__t6 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_6
} else {

}
}
{
__t6 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_6:
__t7 = __t6
goto end_branch_7
} else {

}
}
{
__t7 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_7:
return __t7
}
}
_ = Call_local_Data_List_go__go_1_2_40
var Call_local_Data_List_go__go_1_8_42 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_3_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_1_8_42:
for {
if false { continue go__go_1_8_42 }
var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] = v1_3_loop
_ = v1_3
var __t13 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_3 == nil) {
var Call_local_Data_List_go__go_4_9_43 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_4_9_43:
for {
if false { continue go__go_4_9_43 }
var v_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_5_loop
_ = v_5
var v1_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_6_loop
_ = v1_6
var __t10 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_6 == nil) {
__t10 = v_5
goto end_branch_10
} else {

}
}
{
if (v1_6 != nil) {
v_5_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_6).V0, v_5})
v1_6_loop = (v1_6).V1
continue go__go_4_9_43
__t10 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_10
} else {

}
}
{
__t10 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_10:
return __t10
}
}
_ = Call_local_Data_List_go__go_4_9_43
__t13 = Call_local_Data_List_go__go_4_9_43((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_2)
goto end_branch_13
} else {

}
}
{
if (v1_3 != nil) {
// TAST (Let): v2_4_11 shape=App(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(TypeVar b$scope147)])
v2_4_11 := gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := Call_Data_List_tail((v1_3).V0)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
_ = v2_4_11
var __t12 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v2_4_11 == nil) {
v_2_loop = v_2
v1_3_loop = (v1_3).V1
continue go__go_1_8_42
__t12 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_12
} else {

}
}
{
if (v2_4_11 != nil) {
v_2_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v2_4_11).V0, v_2})
v1_3_loop = (v1_3).V1
continue go__go_1_8_42
__t12 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_12
} else {

}
}
{
__t12 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_12:
__t13 = __t12
goto end_branch_13
} else {

}
}
{
__t13 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_13:
return __t13
}
}
_ = Call_local_Data_List_go__go_1_8_42
__t14 = (&Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, ((v_0).V0).V0, Call_local_Data_List_go__go_1_2_40((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), (v_0).V1)}), Call_Data_List_transpose((&Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, ((v_0).V0).V1, Rebox_Data_List_849153993_1116310629(Call_local_Data_List_go__go_1_8_42((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), (v_0).V1))}))})
goto end_branch_14
} else {

}
}
{
__t14 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] { panic("Failed pattern match") }()
}
end_branch_14:
__t15 = __t14
goto end_branch_15
} else {

}
}
{
__t15 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] { panic("Failed pattern match") }()
}
end_branch_15:
return __t15
}
}

func Call_Data_List_groupBy(v_0_loop gopurs_runtime.Value, v1_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]] {
groupBy:
for {
if false { continue groupBy }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var v1_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_1_loop
_ = v1_1
var __t1 *Constructor_Data_List_Types_Cons[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
{
if (v1_1 == nil) {
__t1 = (*Constructor_Data_List_Types_Cons[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]])(nil)
goto end_branch_1
} else {

}
}
{
if (v1_1 != nil) {
// TAST (Let): v2_2_0 shape=App(Var) bindingType=(Record (Row [init: (ADT ["Data","List","Types","List"] [(TypeVar a$scope220)]), rest: (ADT ["Data","List","Types","List"] [(TypeVar a$scope220)])] Empty))
v2_2_0 := Call_Data_List_span(gopurs_runtime.Apply(v_0, (v1_1).V0), (v1_1).V1)
_ = v2_2_0
__t1 = (&Constructor_Data_List_Types_Cons[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]{1, (&Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]{1, (v1_1).V0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(v2_2_0.go__init)}}), Call_Data_List_groupBy(v_0, v2_2_0.rest)})
goto end_branch_1
} else {

}
}
{
__t1 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]] { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}

func Call_Data_List_groupAllBy(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_List_groupBy(), gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t_tag_0 uint32 = uint32(gopurs_runtime.Apply2(p_0, x_1, y_2).IntVal)
_ = __t_tag_0
return gopurs_runtime.Bool((uint32(__t_tag_0) == 902936544))
})), Call_Data_List_sortBy(p_0))
}

func Call_Data_List_group(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_List_groupBy(), Call_Data_Eq_eq(dictEq_0))
}

func Call_Data_List_groupAll(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Data_List_group(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](gopurs_runtime.Apply(dictOrd_0.V0, gopurs_runtime.Value{}))), Call_Data_List_sort(dictOrd_0))
}

func Call_Data_List_fromFoldable(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictFoldable_0.V2, Get_Data_List_Types_Cons(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
}

func Call_Data_List_foldM(dictMonad_0_loop *Constructor_Control_Monad_Monad[gopurs_runtime.Value], v_1_loop gopurs_runtime.Value, v1_2_loop gopurs_runtime.Value, v2_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
foldM:
for {
if false { continue foldM }
var dictMonad_0 *Constructor_Control_Monad_Monad[gopurs_runtime.Value] = dictMonad_0_loop
_ = dictMonad_0
var v_1 gopurs_runtime.Value = v_1_loop
_ = v_1
var v1_2 gopurs_runtime.Value = v1_2_loop
_ = v1_2
var v2_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_3_loop
_ = v2_3
var __t1 gopurs_runtime.Value
{
if (v2_3 == nil) {
__t1 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictMonad_0.V0, gopurs_runtime.Value{}), "pure"), v1_2)
goto end_branch_1
} else {

}
}
{
if (v2_3 != nil) {
// TAST (Let): __local_var_4_0 shape=Other bindingType=Any
__local_var_4_0 := (v2_3).V1
_ = __local_var_4_0
__t1 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictMonad_0.V1, gopurs_runtime.Value{}), "bind"), gopurs_runtime.Apply2(v_1, v1_2, (v2_3).V0), gopurs_runtime.Func(func(b_prime__5 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_List_foldM(dictMonad_0, v_1, b_prime__5, __local_var_4_0)
}))
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}

func Call_Data_List_findIndex(fn_0 gopurs_runtime.Value) gopurs_runtime.Value {
var Call_local_Data_List_go__816245670_1_0_44 func(int64, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] = func(v_2_loop int64, v1_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
go__816245670_1_0_44:
for {
if false { continue go__816245670_1_0_44 }
var v_2 int64 = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_3_loop
_ = v1_3
var __t3 *Constructor_Data_Maybe_Just[int64]
{
if (v1_3 != nil) {
var __t2 *Constructor_Data_Maybe_Just[int64]
{
if (gopurs_runtime.Apply(fn_0, (v1_3).V0).IntVal) != (0) {
__t2 = Rebox_Data_List_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Int(v_2), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
goto end_branch_2
} else {

}
}
{
v_2_loop = gopurs_runtime.IntAdd(v_2, int64(1))
v1_3_loop = (v1_3).V1
continue go__816245670_1_0_44
__t2 = func() *Constructor_Data_Maybe_Just[int64] { panic("unreachable") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
if (v1_3 == nil) {
__t3 = Rebox_Data_List_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
goto end_branch_3
} else {

}
}
{
__t3 = func() *Constructor_Data_Maybe_Just[int64] { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}
_ = Call_local_Data_List_go__816245670_1_0_44
var go__816245670_1_0_44 func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value
_ = go__816245670_1_0_44
go__816245670_1_0_44 = func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v1_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1170268447_3094389156(Call_local_Data_List_go__816245670_1_0_44(v_2_loop_val.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_3_loop_val))))}
})
}
return go__816245670_1_0_44(gopurs_runtime.Int(int64(0)))
}

func Call_Data_List_findLastIndex(fn_0 gopurs_runtime.Value, xs_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
var Call_local_Data_List_go__816245670_2_0_46 func(int64, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] = func(v_3_loop int64, v1_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
go__816245670_2_0_46:
for {
if false { continue go__816245670_2_0_46 }
var v_3 int64 = v_3_loop
_ = v_3
var v1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_4_loop
_ = v1_4
var __t3 *Constructor_Data_Maybe_Just[int64]
{
if (v1_4 != nil) {
var __t2 *Constructor_Data_Maybe_Just[int64]
{
if (gopurs_runtime.Apply(fn_0, (v1_4).V0).IntVal) != (0) {
__t2 = Rebox_Data_List_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Int(v_3), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
goto end_branch_2
} else {

}
}
{
v_3_loop = gopurs_runtime.IntAdd(v_3, int64(1))
v1_4_loop = (v1_4).V1
continue go__816245670_2_0_46
__t2 = func() *Constructor_Data_Maybe_Just[int64] { panic("unreachable") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
if (v1_4 == nil) {
__t3 = Rebox_Data_List_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
goto end_branch_3
} else {

}
}
{
__t3 = func() *Constructor_Data_Maybe_Just[int64] { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}
_ = Call_local_Data_List_go__816245670_2_0_46
var Call_local_Data_List_go__go_3_5_48 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_3_5_48:
for {
if false { continue go__go_3_5_48 }
var v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_4_loop
_ = v_4
var v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_5_loop
_ = v1_5
var __t6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_5 == nil) {
__t6 = v_4
goto end_branch_6
} else {

}
}
{
if (v1_5 != nil) {
v_4_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_5).V0, v_4})
v1_5_loop = (v1_5).V1
continue go__go_3_5_48
__t6 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_6
} else {

}
}
{
__t6 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}
}
_ = Call_local_Data_List_go__go_3_5_48
// TAST (Let): __local_var_3_4 shape=App(Other) bindingType=(ADT ["Data","Maybe","Maybe"] [Int])
__local_var_3_4 := Call_local_Data_List_go__816245670_2_0_46(int64(0), Call_local_Data_List_go__go_3_5_48((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), xs_1))
_ = __local_var_3_4
var __t9 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (__local_var_3_4 != nil) {
var Call_local_Data_List_go__go_4_7_49 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value = func(b_5_loop gopurs_runtime.Value, v_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
go__go_4_7_49:
for {
if false { continue go__go_4_7_49 }
var b_5 gopurs_runtime.Value = b_5_loop
_ = b_5
var v_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_6_loop
_ = v_6
var __t8 gopurs_runtime.Value
{
if (v_6 == nil) {
__t8 = b_5
goto end_branch_8
} else {

}
}
{
if (v_6 != nil) {
b_5_loop = gopurs_runtime.Int(gopurs_runtime.IntAdd(b_5.IntVal, int64(1)))
v_6_loop = (v_6).V1
continue go__go_4_7_49
__t8 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_8
} else {

}
}
{
__t8 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_8:
return __t8
}
}
_ = Call_local_Data_List_go__go_4_7_49
__t9 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Int(gopurs_runtime.IntSub(gopurs_runtime.IntSub(Call_local_Data_List_go__go_4_7_49(gopurs_runtime.Int(int64(0)), xs_1).IntVal, int64(1)), gopurs_runtime.Int((__local_var_3_4).V0).IntVal)), true}
goto end_branch_9
} else {

}
}
{
__t9 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_9:
return __t9
}

func Call_Data_List_filterM(dictMonad_0_loop *Constructor_Control_Monad_Monad[gopurs_runtime.Value]) gopurs_runtime.Value {
filterM:
for {
if false { continue filterM }
var dictMonad_0 *Constructor_Control_Monad_Monad[gopurs_runtime.Value] = dictMonad_0_loop
_ = dictMonad_0
// TAST (Let): __local_var_1_0 shape=App(Other) bindingType=Any
__local_var_1_0 := gopurs_runtime.Apply(dictMonad_0.V0, gopurs_runtime.Value{})
_ = __local_var_1_0
// TAST (Let): Bind1_2_1 shape=App(Other) bindingType=(ADT ["Control","Bind","Bind"] [(TypeVar m$scope259)])
Bind1_2_1 := gopurs_runtime.Apply(dictMonad_0.V1, gopurs_runtime.Value{})
_ = Bind1_2_1
return gopurs_runtime.Func2(func(v_3 gopurs_runtime.Value, v1_4 gopurs_runtime.Value) gopurs_runtime.Value {
var __t5 gopurs_runtime.Value
{
if (v1_4.Type == 9 && v1_4.IntVal == 1358893437 && v1_4.UnsafePtr == nil) {
__t5 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_1_0, "pure"), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
goto end_branch_5
} else {

}
}
{
if (v1_4.Type == 9 && v1_4.IntVal == 1358893437 && v1_4.UnsafePtr != nil) {
// TAST (Let): __local_var_5_2 shape=Other bindingType=Any
__local_var_5_2 := (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(v1_4.UnsafePtr).V0
_ = __local_var_5_2
// TAST (Let): __local_var_6_3 shape=Other bindingType=Any
__local_var_6_3 := (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(v1_4.UnsafePtr).V1
_ = __local_var_6_3
__t5 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Bind1_2_1, "bind"), gopurs_runtime.Apply(v_3, __local_var_5_2), gopurs_runtime.Func(func(b_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Bind1_2_1, "bind"), gopurs_runtime.Apply2(Call_Data_List_filterM(dictMonad_0), v_3, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__local_var_6_3)}), gopurs_runtime.Func(func(xs_prime__8 gopurs_runtime.Value) gopurs_runtime.Value {
var __t4 gopurs_runtime.Value
{
if (b_7.IntVal) != (0) {
__t4 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, __local_var_5_2, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_prime__8)}))}
goto end_branch_4
} else {

}
}
{
__t4 = xs_prime__8
}
end_branch_4:
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_1_0, "pure"), __t4)
}))
}))
goto end_branch_5
} else {

}
}
{
__t5 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_5:
return __t5
})
}
}

func Call_Data_List_filter(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
var Call_local_Data_List_go__go_1_0_50 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_1_0_50:
for {
if false { continue go__go_1_0_50 }
var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
_ = v_2
var v1_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_3_loop
_ = v1_3
var __t4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_3 == nil) {
var Call_local_Data_List_go__go_4_1_51 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_4_1_51:
for {
if false { continue go__go_4_1_51 }
var v_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_5_loop
_ = v_5
var v1_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_6_loop
_ = v1_6
var __t2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_6 == nil) {
__t2 = v_5
goto end_branch_2
} else {

}
}
{
if (v1_6 != nil) {
v_5_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_6).V0, v_5})
v1_6_loop = (v1_6).V1
continue go__go_4_1_51
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_List_go__go_4_1_51
__t4 = Call_local_Data_List_go__go_4_1_51((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_2)
goto end_branch_4
} else {

}
}
{
if (v1_3 != nil) {
var __t3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (gopurs_runtime.Apply(p_0, (v1_3).V0).IntVal) != (0) {
v_2_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_3).V0, v_2})
v1_3_loop = (v1_3).V1
continue go__go_1_0_50
__t3 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_3
} else {

}
}
{
v_2_loop = v_2
v1_3_loop = (v1_3).V1
continue go__go_1_0_50
__t3 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
}
end_branch_3:
__t4 = __t3
goto end_branch_4
} else {

}
}
{
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_4:
return __t4
}
}
_ = Call_local_Data_List_go__go_1_0_50
var go__go_1_0_50 func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value
_ = go__go_1_0_50
go__go_1_0_50 = func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v1_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_go__go_1_0_50(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_2_loop_val), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_3_loop_val)))}
})
}
return go__go_1_0_50(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
}

func Call_Data_List_filter__2947104754(p_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
filter__2947104754:
for {
if false { continue filter__2947104754 }
var p_0 gopurs_runtime.Value = p_0_loop
_ = p_0
var __eta_norm_0_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = __eta_norm_0_1_loop
_ = __eta_norm_0_1
var Call_local_Data_List_go__500577358_2_0_52 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__500577358_2_0_52:
for {
if false { continue go__500577358_2_0_52 }
var v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_3_loop
_ = v_3
var v1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_4_loop
_ = v1_4
var __t6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_4 == nil) {
var Call_local_Data_List_go__500577358_5_2_54 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_7_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__500577358_5_2_54:
for {
if false { continue go__500577358_5_2_54 }
var v_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_6_loop
_ = v_6
var v1_7 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_7_loop
_ = v1_7
var __t4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_7 == nil) {
__t4 = v_6
goto end_branch_4
} else {

}
}
{
if (v1_7 != nil) {
v_6_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_7).V0, v_6})
v1_7_loop = (v1_7).V1
continue go__500577358_5_2_54
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_4
} else {

}
}
{
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_4:
return __t4
}
}
_ = Call_local_Data_List_go__500577358_5_2_54
__t6 = Call_local_Data_List_go__500577358_5_2_54((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_3)
goto end_branch_6
} else {

}
}
{
if (v1_4 != nil) {
var __t5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (gopurs_runtime.Apply(p_0, (v1_4).V0).IntVal) != (0) {
v_3_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_4).V0, v_3})
v1_4_loop = (v1_4).V1
continue go__500577358_2_0_52
__t5 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_5
} else {

}
}
{
v_3_loop = v_3
v1_4_loop = (v1_4).V1
continue go__500577358_2_0_52
__t5 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
}
end_branch_5:
__t6 = __t5
goto end_branch_6
} else {

}
}
{
__t6 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}
}
_ = Call_local_Data_List_go__500577358_2_0_52
return Call_local_Data_List_go__500577358_2_0_52((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), __eta_norm_0_1)
}
}

func Call_Data_List_intersectBy(v_0 gopurs_runtime.Value, v1_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
var __t5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_1 == nil) {
__t5 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
goto end_branch_5
} else {

}
}
{
if (v2_2 == nil) {
__t5 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
goto end_branch_5
} else {

}
}
{
var Call_local_Data_List_go__go_3_0_56 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_3_0_56:
for {
if false { continue go__go_3_0_56 }
var v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_4_loop
_ = v_4
var v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_5_loop
_ = v1_5
var __t4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_5 == nil) {
var Call_local_Data_List_go__go_6_1_57 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_7_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_8_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_6_1_57:
for {
if false { continue go__go_6_1_57 }
var v_7 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_7_loop
_ = v_7
var v1_8 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_8_loop
_ = v1_8
var __t2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_8 == nil) {
__t2 = v_7
goto end_branch_2
} else {

}
}
{
if (v1_8 != nil) {
v_7_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_8).V0, v_7})
v1_8_loop = (v1_8).V1
continue go__go_6_1_57
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
__t2 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_List_go__go_6_1_57
__t4 = Call_local_Data_List_go__go_6_1_57((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_4)
goto end_branch_4
} else {

}
}
{
if (v1_5 != nil) {
var __t3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (gopurs_runtime.Apply3(Call_Data_Foldable_any(Rebox_Data_List_1022383170_1680800814(Rebox_Data_List_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())))), gopurs_runtime.Value{Type: 9, IntVal: 926771738, UnsafePtr: unsafe.Pointer(Rebox_Data_List_3591112874_2663347022(Rebox_Data_List_2663347022_3591112874(gopurs_runtime.CoerceToStruct[Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]](Get_Data_HeytingAlgebra_heytingAlgebraBoolean()))))}, gopurs_runtime.Apply(v_0, (v1_5).V0), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(v2_2)}).IntVal) != (0) {
v_4_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_5).V0, v_4})
v1_5_loop = (v1_5).V1
continue go__go_3_0_56
__t3 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_3
} else {

}
}
{
v_4_loop = v_4
v1_5_loop = (v1_5).V1
continue go__go_3_0_56
__t3 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
}
end_branch_3:
__t4 = __t3
goto end_branch_4
} else {

}
}
{
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_4:
return __t4
}
}
_ = Call_local_Data_List_go__go_3_0_56
__t5 = Call_local_Data_List_go__go_3_0_56((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v1_1)
}
end_branch_5:
return __t5
}

func Call_Data_List_intersect(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_List_intersectBy(), Call_Data_Eq_eq(dictEq_0))
}

func Call_Data_List_nubByEq(v_0_loop gopurs_runtime.Value, v1_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
nubByEq:
for {
if false { continue nubByEq }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var v1_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_1_loop
_ = v1_1
var __t6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_1 == nil) {
__t6 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
goto end_branch_6
} else {

}
}
{
if (v1_1 != nil) {
// TAST (Let): __local_var_2_0 shape=Other bindingType=Any
__local_var_2_0 := (v1_1).V0
_ = __local_var_2_0
var Call_local_Data_List_go__go_3_1_58 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_3_1_58:
for {
if false { continue go__go_3_1_58 }
var v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_4_loop
_ = v_4
var v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_5_loop
_ = v1_5
var __t5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_5 == nil) {
var Call_local_Data_List_go__go_6_2_59 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_7_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_8_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_6_2_59:
for {
if false { continue go__go_6_2_59 }
var v_7 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_7_loop
_ = v_7
var v1_8 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_8_loop
_ = v1_8
var __t3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_8 == nil) {
__t3 = v_7
goto end_branch_3
} else {

}
}
{
if (v1_8 != nil) {
v_7_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_8).V0, v_7})
v1_8_loop = (v1_8).V1
continue go__go_6_2_59
__t3 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_3
} else {

}
}
{
__t3 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}
_ = Call_local_Data_List_go__go_6_2_59
__t5 = Call_local_Data_List_go__go_6_2_59((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_4)
goto end_branch_5
} else {

}
}
{
if (v1_5 != nil) {
var __t4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if ((gopurs_runtime.Apply2(v_0, __local_var_2_0, (v1_5).V0).IntVal) != (0)) != (true) {
v_4_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_5).V0, v_4})
v1_5_loop = (v1_5).V1
continue go__go_3_1_58
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_4
} else {

}
}
{
v_4_loop = v_4
v1_5_loop = (v1_5).V1
continue go__go_3_1_58
__t4 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
}
end_branch_4:
__t5 = __t4
goto end_branch_5
} else {

}
}
{
__t5 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_5:
return __t5
}
}
_ = Call_local_Data_List_go__go_3_1_58
__t6 = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, __local_var_2_0, Call_Data_List_nubByEq(v_0, Call_local_Data_List_go__go_3_1_58((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), (v1_1).V1))})
goto end_branch_6
} else {

}
}
{
__t6 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}
}

func Call_Data_List_nubByEq__3919587762(v_0_loop gopurs_runtime.Value, v1_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
nubByEq__3919587762:
for {
if false { continue nubByEq__3919587762 }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var v1_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_1_loop
_ = v1_1
var __t1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_1 == nil) {
__t1 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
goto end_branch_1
} else {

}
}
{
if (v1_1 != nil) {
// TAST (Let): __local_var_2_0 shape=Other bindingType=Any
__local_var_2_0 := (v1_1).V0
_ = __local_var_2_0
__t1 = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, __local_var_2_0, Call_Data_List_nubByEq__3919587762(v_0, Call_Data_List_filter__2947104754(gopurs_runtime.Func(func(y_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(((gopurs_runtime.Apply2(v_0, __local_var_2_0, y_3).IntVal) != (0)) != (true))
}), (v1_1).V1))})
goto end_branch_1
} else {

}
}
{
__t1 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}

func Call_Data_List_nubByEq__1321777856(v_0_loop gopurs_runtime.Value, v1_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
nubByEq__1321777856:
for {
if false { continue nubByEq__1321777856 }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var v1_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_1_loop
_ = v1_1
var __t1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_1 == nil) {
__t1 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
goto end_branch_1
} else {

}
}
{
if (v1_1 != nil) {
// TAST (Let): __local_var_2_0 shape=Other bindingType=Any
__local_var_2_0 := (v1_1).V0
_ = __local_var_2_0
__t1 = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, __local_var_2_0, Call_Data_List_nubByEq__3919587762(v_0, Call_Data_List_filter__2947104754(gopurs_runtime.Func(func(y_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(((gopurs_runtime.Apply2(v_0, __local_var_2_0, y_3).IntVal) != (0)) != (true))
}), (v1_1).V1))})
goto end_branch_1
} else {

}
}
{
__t1 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}

func Call_Data_List_nubEq(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_List_nubByEq(), Call_Data_Eq_eq(dictEq_0))
}

func Call_Data_List_eqPattern(dictEq_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1636902754_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_List_Types_eqList(dictEq_0), "eq"), x_1, y_2)
})})))}
}

func Call_Data_List_ordPattern(dictOrd_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): eqPattern1_1_0 shape=App(Var) bindingType=(ADT ["Data","Eq","Eq"] [(ADT ["Data","List","Types","List"] [(TypeVar a$scope128)])])
eqPattern1_1_0 := Call_Data_List_eqPattern(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd_0, "Eq0"), gopurs_runtime.Value{}))
_ = eqPattern1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Data_List_4210054658_4177771502((&Constructor_Data_Ord_Ord[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return eqPattern1_1_0
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return eqPattern1_1_0
}), gopurs_runtime.Func2(func(x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_List_Types_ordList(dictOrd_0), "compare"), x_2, y_3)
})})))}
}

func Call_Data_List_elemLastIndex(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_List_findLastIndex(), gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictEq_0.V0, v_2, x_1)
}))
}

func Call_Data_List_elemIndex(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], x_1 gopurs_runtime.Value) gopurs_runtime.Value {
var Call_local_Data_List_go__816245670_2_0_60 func(int64, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] = func(v_3_loop int64, v1_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
go__816245670_2_0_60:
for {
if false { continue go__816245670_2_0_60 }
var v_3 int64 = v_3_loop
_ = v_3
var v1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_4_loop
_ = v1_4
var __t3 *Constructor_Data_Maybe_Just[int64]
{
if (v1_4 != nil) {
var __t2 *Constructor_Data_Maybe_Just[int64]
{
if (gopurs_runtime.Apply2(dictEq_0.V0, (v1_4).V0, x_1).IntVal) != (0) {
__t2 = Rebox_Data_List_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Int(v_3), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
goto end_branch_2
} else {

}
}
{
v_3_loop = gopurs_runtime.IntAdd(v_3, int64(1))
v1_4_loop = (v1_4).V1
continue go__816245670_2_0_60
__t2 = func() *Constructor_Data_Maybe_Just[int64] { panic("unreachable") }()
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
if (v1_4 == nil) {
__t3 = Rebox_Data_List_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
goto end_branch_3
} else {

}
}
{
__t3 = func() *Constructor_Data_Maybe_Just[int64] { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}
}
_ = Call_local_Data_List_go__816245670_2_0_60
var go__816245670_2_0_60 func(v_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value
_ = go__816245670_2_0_60
go__816245670_2_0_60 = func(v_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v1_4_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1170268447_3094389156(Call_local_Data_List_go__816245670_2_0_60(v_3_loop_val.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_4_loop_val))))}
})
}
return go__816245670_2_0_60(gopurs_runtime.Int(int64(0)))
}

func Call_Data_List_dropWhile(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
var Call_local_Data_List_go__go_1_0_62 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_1_0_62:
for {
if false { continue go__go_1_0_62 }
var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
_ = v_2
var __t1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if ((v_2 != nil)) && ((gopurs_runtime.Apply(p_0, (v_2).V0).IntVal) != (0)) {
v_2_loop = (v_2).V1
continue go__go_1_0_62
__t1 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_1
} else {

}
}
{
__t1 = v_2
}
end_branch_1:
return __t1
}
}
_ = Call_local_Data_List_go__go_1_0_62
var go__go_1_0_62 gopurs_runtime.Value
_ = go__go_1_0_62
go__go_1_0_62 = gopurs_runtime.Func(func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_go__go_1_0_62(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_2_loop_val)))}
})
return go__go_1_0_62
}

func Call_Data_List_dropEnd(n_0 int64, xs_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
var Call_local_Data_List_go__go_2_0_63 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value = func(b_3_loop gopurs_runtime.Value, v_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
go__go_2_0_63:
for {
if false { continue go__go_2_0_63 }
var b_3 gopurs_runtime.Value = b_3_loop
_ = b_3
var v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_4_loop
_ = v_4
var __t1 gopurs_runtime.Value
{
if (v_4 == nil) {
__t1 = b_3
goto end_branch_1
} else {

}
}
{
if (v_4 != nil) {
b_3_loop = gopurs_runtime.Int(gopurs_runtime.IntAdd(b_3.IntVal, int64(1)))
v_4_loop = (v_4).V1
continue go__go_2_0_63
__t1 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}
_ = Call_local_Data_List_go__go_2_0_63
return gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply2(Get_Data_List_take(), gopurs_runtime.Int(gopurs_runtime.IntSub(Call_local_Data_List_go__go_2_0_63(gopurs_runtime.Int(int64(0)), xs_1).IntVal, n_0)), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(xs_1)}))
}

func Call_Data_List_drop(v_0_loop int64, v1_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
drop:
for {
if false { continue drop }
var v_0 int64 = v_0_loop
_ = v_0
var v1_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_1_loop
_ = v1_1
var __t0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v_0) < (int64(1)) {
__t0 = v1_1
goto end_branch_0
} else {

}
}
{
if (v1_1 == nil) {
__t0 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
goto end_branch_0
} else {

}
}
{
if (v1_1 != nil) {
v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
v1_1_loop = (v1_1).V1
continue drop
__t0 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_0
} else {

}
}
{
__t0 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_Data_List_slice(start_0 int64, end_1 int64, xs_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Data_List_take(), gopurs_runtime.Int(gopurs_runtime.IntSub(end_1, start_0)), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_drop(start_0, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_2)))})
}

func Call_Data_List_takeEnd(n_0 int64, xs_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
var Call_local_Data_List_go__go_2_0_64 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value = func(b_3_loop gopurs_runtime.Value, v_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
go__go_2_0_64:
for {
if false { continue go__go_2_0_64 }
var b_3 gopurs_runtime.Value = b_3_loop
_ = b_3
var v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_4_loop
_ = v_4
var __t1 gopurs_runtime.Value
{
if (v_4 == nil) {
__t1 = b_3
goto end_branch_1
} else {

}
}
{
if (v_4 != nil) {
b_3_loop = gopurs_runtime.Int(gopurs_runtime.IntAdd(b_3.IntVal, int64(1)))
v_4_loop = (v_4).V1
continue go__go_2_0_64
__t1 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}
_ = Call_local_Data_List_go__go_2_0_64
return Call_Data_List_drop(gopurs_runtime.IntSub(Call_local_Data_List_go__go_2_0_64(gopurs_runtime.Int(int64(0)), xs_1).IntVal, n_0), xs_1)
}

func Call_Data_List_deleteBy(v_0_loop gopurs_runtime.Value, v1_1_loop gopurs_runtime.Value, v2_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
deleteBy:
for {
if false { continue deleteBy }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var v1_1 gopurs_runtime.Value = v1_1_loop
_ = v1_1
var v2_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_2_loop
_ = v2_2
var __t1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v2_2 == nil) {
__t1 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
goto end_branch_1
} else {

}
}
{
if (v2_2 != nil) {
var __t0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (gopurs_runtime.Apply2(v_0, v1_1, (v2_2).V0).IntVal) != (0) {
__t0 = (v2_2).V1
goto end_branch_0
} else {

}
}
{
__t0 = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v2_2).V0, Call_Data_List_deleteBy(v_0, v1_1, (v2_2).V1)})
}
end_branch_0:
__t1 = __t0
goto end_branch_1
} else {

}
}
{
__t1 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}

func Call_Data_List_unionBy(eq2_0 gopurs_runtime.Value, xs_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], ys_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
var Call_local_Data_List_go__go_3_0_65 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value = func(b_4_loop gopurs_runtime.Value, v_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
go__go_3_0_65:
for {
if false { continue go__go_3_0_65 }
var b_4 gopurs_runtime.Value = b_4_loop
_ = b_4
var v_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_5_loop
_ = v_5
var __t1 gopurs_runtime.Value
{
if (v_5 == nil) {
__t1 = b_4
goto end_branch_1
} else {

}
}
{
if (v_5 != nil) {
b_4_loop = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_deleteBy(eq2_0, (v_5).V0, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](b_4)))}
v_5_loop = (v_5).V1
continue go__go_3_0_65
__t1 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}
_ = Call_local_Data_List_go__go_3_0_65
return gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply3(Rebox_Data_List_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V2, Get_Data_List_Types_Cons(), Call_local_Data_List_go__go_3_0_65(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_nubByEq(eq2_0, ys_2))}, xs_1), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(xs_1)}))
}

func Call_Data_List_union(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_List_unionBy(), Call_Data_Eq_eq(dictEq_0))
}

func Call_Data_List_deleteAt(v_0_loop int64, v1_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
deleteAt:
for {
if false { continue deleteAt }
var v_0 int64 = v_0_loop
_ = v_0
var v1_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_1_loop
_ = v1_1
var __t3 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v1_1 != nil) {
var __t2 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v_0) == (int64(0)) {
__t2 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((v1_1).V1)}, true}
goto end_branch_2
} else {

}
}
{
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","List","Types","List"] [(TypeVar a$scope310)])])
__local_var_2_0 := Rebox_Data_List_3094389156_1978018568(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := Call_Data_List_deleteAt(gopurs_runtime.IntSub(v_0, int64(1)), (v1_1).V1)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
_ = __local_var_2_0
var __t1 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (__local_var_2_0 != nil) {
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_1).V0, (__local_var_2_0).V0}))}, true}
goto end_branch_1
} else {

}
}
{
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_1:
__t2 = __t1
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_3:
return __t3
}
}

func Call_Data_List_go__delete(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_List_deleteBy(), Call_Data_Eq_eq(dictEq_0))
}

func Call_Data_List_difference(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) gopurs_runtime.Value {
var Call_local_Data_List_go__go_1_0_66 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value = func(b_2_loop gopurs_runtime.Value, v_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
go__go_1_0_66:
for {
if false { continue go__go_1_0_66 }
var b_2 gopurs_runtime.Value = b_2_loop
_ = b_2
var v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_3_loop
_ = v_3
var __t1 gopurs_runtime.Value
{
if (v_3 == nil) {
__t1 = b_2
goto end_branch_1
} else {

}
}
{
if (v_3 != nil) {
b_2_loop = gopurs_runtime.Apply3(Get_Data_List_go__delete(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(dictEq_0)}, (v_3).V0, b_2)
v_3_loop = (v_3).V1
continue go__go_1_0_66
__t1 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}
}
_ = Call_local_Data_List_go__go_1_0_66
var go__go_1_0_66 gopurs_runtime.Value
_ = go__go_1_0_66
go__go_1_0_66 = gopurs_runtime.Func(func(b_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return Call_local_Data_List_go__go_1_0_66(b_2_loop_val, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_3_loop_val))
})
})
return go__go_1_0_66
}

func Call_Data_List_concatMap(b_0 gopurs_runtime.Value, a_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
return gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply2(Rebox_Data_List_2748095225_2183599445(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_List_Types_bindList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(a_1)}, b_0))
}

func Call_Data_List_concat(v_0 *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
return gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply2(Rebox_Data_List_2748095225_2183599445(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_List_Types_bindList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1116310629_849153993(v_0))}, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_1
})))
}

func Call_Data_List_alterAt(v_0_loop int64, v1_1_loop gopurs_runtime.Value, v2_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
alterAt:
for {
if false { continue alterAt }
var v_0 int64 = v_0_loop
_ = v_0
var v1_1 gopurs_runtime.Value = v1_1_loop
_ = v1_1
var v2_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_2_loop
_ = v2_2
var __t5 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v2_2 != nil) {
var __t4 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v_0) == (int64(0)) {
// TAST (Let): v3_3_2 shape=App(Other) bindingType=(ADT ["Data","Maybe","Maybe"] [(TypeVar a$scope330)])
v3_3_2 := gopurs_runtime.Apply(v1_1, (v2_2).V0)
_ = v3_3_2
var __t3 gopurs_runtime.Value
{
if (v3_3_2.Type == 9 && v3_3_2.IntVal == 930809136 && v3_3_2.UnsafePtr == nil) {
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((v2_2).V1)}
goto end_branch_3
} else {

}
}
{
if (v3_3_2.Type == 9 && v3_3_2.IntVal == 930809136 && v3_3_2.UnsafePtr != nil) {
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v3_3_2.UnsafePtr).V0, (v2_2).V1}))}
goto end_branch_3
} else {

}
}
{
__t3 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_3:
__t4 = struct{V0 gopurs_runtime.Value; V1 bool}{__t3, true}
goto end_branch_4
} else {

}
}
{
// TAST (Let): __local_var_3_0 shape=App(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","List","Types","List"] [(TypeVar a$scope330)])])
__local_var_3_0 := Rebox_Data_List_3094389156_1978018568(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := Call_Data_List_alterAt(gopurs_runtime.IntSub(v_0, int64(1)), v1_1, (v2_2).V1)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
_ = __local_var_3_0
var __t1 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (__local_var_3_0 != nil) {
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v2_2).V0, (__local_var_3_0).V0}))}, true}
goto end_branch_1
} else {

}
}
{
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_1:
__t4 = __t1
}
end_branch_4:
__t5 = __t4
goto end_branch_5
} else {

}
}
{
__t5 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_5:
return __t5
}
}

func Call_Data_List_modifyAt(n_0 int64, f_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Data_List_alterAt(), gopurs_runtime.Int(n_0), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Maybe_Just(), f_1))
}

func Rebox_Data_List_1022383170_1680800814(in *Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Foldable_Foldable[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_1044698560_3094389156(in *Constructor_Data_Maybe_Just[bool]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Bool(in.V0)
	return out
}

func Rebox_Data_List_1116310629_849153993(in *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(in.V0)}
		out.V1 = Rebox_Data_List_1116310629_849153993(in.V1)
	return out
}

func Rebox_Data_List_1170268447_3094389156(in *Constructor_Data_Maybe_Just[int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Int(in.V0)
	return out
}

func Rebox_Data_List_138441832_1728839155(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]{}
		out.V0 = in.V0.IntVal
		out.V1 = in.V1
	return out
}

func Rebox_Data_List_138441832_3103076375(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{}
		out.V0 = in.V0.StrVal()
		out.V1 = in.V1
	return out
}

func Rebox_Data_List_138441832_3132786365(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[uint32, float64] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[uint32, float64]{}
		out.V0 = uint32(in.V0.IntVal)
		out.V1 = in.V1.FloatVal()
	return out
}

func Rebox_Data_List_138441832_3658794673(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, []gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, []gopurs_runtime.Value]{}
		out.V0 = in.V0.StrVal()
		out.V1 = gopurs_runtime.ArrayValues(in.V1)
	return out
}

func Rebox_Data_List_138441832_797369175(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.UnboxStringArray(in.V0)
		out.V1 = gopurs_runtime.ArrayValues(in.V1)
	return out
}

func Rebox_Data_List_1501865320_385277032(in *Constructor_Data_Newtype_Newtype[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_154567808_3094389156(in *Constructor_Data_Maybe_Just[struct{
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
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f4c697374_6, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_7, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1044698560_3094389156(orig.hasEscapingUseContext))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1170268447_3094389156(orig.maxUses))})
				}()
	return out
}

func Rebox_Data_List_1636902754_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_1680800814_1022383170(in *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) *Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_List_1728839155_138441832(in *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Int(in.V0)
		out.V1 = in.V1
	return out
}

func Rebox_Data_List_22134120_138441832(in *Constructor_Data_Tuple_Tuple[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(in.V0)}
		out.V1 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(in.V1)}
	return out
}

func Rebox_Data_List_2338568239_3072265762(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f4c697374_8, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_List_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f4c697374_9, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_10, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_10, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()
		out.V1 = in.V1
	return out
}

func Rebox_Data_List_2442833393_849153993(in *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_List_3132786365_138441832(in.V0))}
		out.V1 = Rebox_Data_List_2442833393_849153993(in.V1)
	return out
}

func Rebox_Data_List_2458673413_3094389156(in *Constructor_Data_Maybe_Just[struct{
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
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_11, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_List_154567808_3094389156(orig.bindingUsage))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_List_4260533713_3094389156(orig.variableUse))})
				}()
	return out
}

func Rebox_Data_List_2663347022_3591112874(in *Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]) *Constructor_Data_HeytingAlgebra_HeytingAlgebra[bool] {
	if in == nil { return nil }
	out := &Constructor_Data_HeytingAlgebra_HeytingAlgebra[bool]{}
		out.V0 = in.V0
		out.V1 = in.V1
		out.V2 = (in.V2.IntVal) != (0)
		out.V3 = in.V3
		out.V4 = in.V4
		out.V5 = (in.V5.IntVal) != (0)
	return out
}

func Rebox_Data_List_2748095225_2183599445(in *Constructor_Control_Bind_Bind[gopurs_runtime.Value]) *Constructor_Control_Bind_Bind[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Control_Bind_Bind[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_List_2766682879_849153993(in *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1728839155_138441832(in.V0))}
		out.V1 = Rebox_Data_List_2766682879_849153993(in.V1)
	return out
}

func Rebox_Data_List_2812149806_3689823567(in *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) *Constructor_Data_Functor_Functor[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Data_Functor_Functor[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_List_3043886126_3037784642(in *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]) *Constructor_Data_Traversable_Traversable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Data_Traversable_Traversable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_List_3072265762_2338568239(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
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
					clone.sourceUsage = Rebox_Data_List_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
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

func Rebox_Data_List_3094389156_1044698560(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[bool] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[bool]{}
		out.V0 = (in.V0.IntVal) != (0)
	return out
}

func Rebox_Data_List_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[int64]{}
		out.V0 = in.V0.IntVal
	return out
}

func Rebox_Data_List_3094389156_154567808(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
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
					clone.hasEscapingUseContext = Rebox_Data_List_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "hasEscapingUseContext")))
					clone.maxUses = Rebox_Data_List_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "maxUses")))
					return clone
				}()
	return out
}

func Rebox_Data_List_3094389156_1978018568(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{}
		out.V0 = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](in.V0)
	return out
}

func Rebox_Data_List_3094389156_2458673413(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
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
					clone.bindingUsage = Rebox_Data_List_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "bindingUsage")))
					clone.variableUse = Rebox_Data_List_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "variableUse")))
					return clone
				}()
	return out
}

func Rebox_Data_List_3094389156_3270864776(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
}]{}
		out.V0 = func() struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
}{}
					clone.last = gopurs_runtime.RecordGet(orig, "last")
					clone.revInit = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "revInit"))
					return clone
				}()
	return out
}

func Rebox_Data_List_3094389156_3371309921(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}]{}
		out.V0 = func() struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	go__init *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	last gopurs_runtime.Value
/*gopurs:record-v1:2:0069006e00690074,006c006100730074*/
}{}
					clone.go__init = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "init"))
					clone.last = gopurs_runtime.RecordGet(orig, "last")
					return clone
				}()
	return out
}

func Rebox_Data_List_3094389156_4260533713(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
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
					clone.lastLocalUse = Rebox_Data_List_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "lastLocalUse")))
					return clone
				}()
	return out
}

func Rebox_Data_List_3103076375_138441832(in *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
		out.V1 = in.V1
	return out
}

func Rebox_Data_List_3120380191_849153993(in *Constructor_Data_List_Types_Cons[struct{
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
}]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
					arr := orig.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f4c697374_12, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_List_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_List_797369175_138441832(v))} }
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
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f4c697374_13, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_14, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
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
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Data_List_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f4c697374_9, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_10, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_10, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}()
		out.V1 = Rebox_Data_List_3120380191_849153993(in.V1)
	return out
}

func Rebox_Data_List_3123684004_1293498952(in *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_3132786365_138441832(in *Constructor_Data_Tuple_Tuple[uint32, float64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: int64(in.V0), UnsafePtr: nil}
		out.V1 = gopurs_runtime.Float(in.V1)
	return out
}

func Rebox_Data_List_3270864776_3094389156(in *Constructor_Data_Maybe_Just[struct{
	last gopurs_runtime.Value
	revInit *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:006c006100730074,0072006500760049006e00690074*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_5, orig.last, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.revInit)})
				}()
	return out
}

func Rebox_Data_List_3351995458_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_3591112874_2663347022(in *Constructor_Data_HeytingAlgebra_HeytingAlgebra[bool]) *Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]{}
		out.V0 = in.V0
		out.V1 = in.V1
		out.V2 = gopurs_runtime.Bool(in.V2)
		out.V3 = in.V3
		out.V4 = in.V4
		out.V5 = gopurs_runtime.Bool(in.V5)
	return out
}

func Rebox_Data_List_3704040722_849153993(in *Constructor_Data_List_Types_Cons[int64]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Int(in.V0)
		out.V1 = Rebox_Data_List_3704040722_849153993(in.V1)
	return out
}

func Rebox_Data_List_4130553207_1542299734(in *Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]) *Constructor_Control_Monad_Rec_Class_MonadRec[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Control_Monad_Rec_Class_MonadRec[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_List_4210054658_4177771502(in *Constructor_Data_Ord_Ord[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Ord_Ord[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Ord_Ord[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_4260533713_3094389156(in *Constructor_Data_Maybe_Just[struct{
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
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_15, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4c697374_7, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_List_1044698560_3094389156(orig.lastLocalUse))})
				}()
	return out
}

func Rebox_Data_List_587109416_849153993(in *Constructor_Data_List_Types_Cons[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer(Rebox_Data_List_3123684004_1293498952(in.V0))}
		out.V1 = Rebox_Data_List_587109416_849153993(in.V1)
	return out
}

func Rebox_Data_List_797369175_138441832(in *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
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

func Rebox_Data_List_849153993_1116310629(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{}
		out.V0 = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](in.V0)
		out.V1 = Rebox_Data_List_849153993_1116310629(in.V1)
	return out
}

func Rebox_Data_List_849153993_1220287592(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]]{}
		out.V0 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](in.V0)
		out.V1 = Rebox_Data_List_849153993_1220287592(in.V1)
	return out
}

func Rebox_Data_List_849153993_2442833393(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[uint32, float64]]{}
		out.V0 = Rebox_Data_List_138441832_3132786365(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
		out.V1 = Rebox_Data_List_849153993_2442833393(in.V1)
	return out
}

func Rebox_Data_List_849153993_2766682879(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]{}
		out.V0 = Rebox_Data_List_138441832_1728839155(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
		out.V1 = Rebox_Data_List_849153993_2766682879(in.V1)
	return out
}

func Rebox_Data_List_849153993_2772534685(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[string, []gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[string, []gopurs_runtime.Value]]{}
		out.V0 = Rebox_Data_List_138441832_3658794673(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
		out.V1 = Rebox_Data_List_849153993_2772534685(in.V1)
	return out
}

func Rebox_Data_List_849153993_3120380191(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[struct{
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
}] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[struct{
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
}]{}
		out.V0 = func() struct{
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
					orig := in.V0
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
					for i, v := range arr { unboxed[i] = Rebox_Data_List_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_List_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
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
					for i, v := range arr { unboxed[i] = Rebox_Data_List_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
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
				}()
		out.V1 = Rebox_Data_List_849153993_3120380191(in.V1)
	return out
}

func Rebox_Data_List_849153993_3704040722(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[int64] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[int64]{}
		out.V0 = in.V0.IntVal
		out.V1 = Rebox_Data_List_849153993_3704040722(in.V1)
	return out
}



var GopursRecordKeys_446174615f4c697374_0 = gopurs_runtime.InternRecordKeys2("head", "tail")

var GopursRecordKeys_446174615f4c697374_1 = gopurs_runtime.InternRecordKeys2("init", "rest")

var GopursRecordKeys_446174615f4c697374_2 = gopurs_runtime.InternRecordKeys2("init", "last")

var GopursRecordKeys_446174615f4c697374_3 = gopurs_runtime.InternRecordKeys2("no", "yes")

var GopursRecordKeys_446174615f4c697374_4 = gopurs_runtime.InternRecordKeys2("a", "b")

var GopursRecordKeys_446174615f4c697374_5 = gopurs_runtime.InternRecordKeys2("last", "revInit")

var GopursRecordKeys_446174615f4c697374_6 = gopurs_runtime.InternRecordKeys3("binding", "hasEscapingUseContext", "maxUses")

var GopursRecordKeys_446174615f4c697374_7 = gopurs_runtime.InternRecordKeys2("bindingId", "moduleName")

var GopursRecordKeys_446174615f4c697374_8 = gopurs_runtime.InternRecordKeys4("meta", "sourceUsage", "span", "type")

var GopursRecordKeys_446174615f4c697374_9 = gopurs_runtime.InternRecordKeys3("end", "path", "start")

var GopursRecordKeys_446174615f4c697374_10 = gopurs_runtime.InternRecordKeys2("column", "line")

var GopursRecordKeys_446174615f4c697374_11 = gopurs_runtime.InternRecordKeys2("bindingUsage", "variableUse")

var GopursRecordKeys_446174615f4c697374_12 = gopurs_runtime.InternRecordKeys4("methods", "name", "superclasses", "vars")

var GopursRecordKeys_446174615f4c697374_13 = gopurs_runtime.InternRecordKeys3("constructors", "name", "vars")

var GopursRecordKeys_446174615f4c697374_14 = gopurs_runtime.InternRecordKeys2("fields", "name")

var GopursRecordKeys_446174615f4c697374_15 = gopurs_runtime.InternRecordKeys2("binding", "lastLocalUse")
