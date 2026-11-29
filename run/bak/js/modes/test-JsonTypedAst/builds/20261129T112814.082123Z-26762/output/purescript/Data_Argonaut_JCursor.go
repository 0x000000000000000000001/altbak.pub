package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Argonaut_JCursor_go__append gopurs_runtime.Value
var once_Data_Argonaut_JCursor_go__append sync.Once
func Get_Data_Argonaut_JCursor_go__append() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_go__append.Do(func() {
		cache_Data_Argonaut_JCursor_go__append = Get_Data_Semigroup_append__1694605992()
	})
	return cache_Data_Argonaut_JCursor_go__append
}

var cache_Data_Argonaut_JCursor_show gopurs_runtime.Value
var once_Data_Argonaut_JCursor_show sync.Once
func Get_Data_Argonaut_JCursor_show() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_show.Do(func() {
		cache_Data_Argonaut_JCursor_show = Get_Data_Show_show__3588520802()
	})
	return cache_Data_Argonaut_JCursor_show
}

var cache_Data_Argonaut_JCursor_show1 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_show1 sync.Once
func Get_Data_Argonaut_JCursor_show1() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_show1.Do(func() {
		cache_Data_Argonaut_JCursor_show1 = Get_Data_Show_show__1986550628()
	})
	return cache_Data_Argonaut_JCursor_show1
}

var cache_Data_Argonaut_JCursor_show2 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_show2 sync.Once
func Get_Data_Argonaut_JCursor_show2() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_show2.Do(func() {
		cache_Data_Argonaut_JCursor_show2 = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showUnit()).V0
	})
	return cache_Data_Argonaut_JCursor_show2
}

var cache_Data_Argonaut_JCursor_show3 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_show3 sync.Once
func Get_Data_Argonaut_JCursor_show3() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_show3.Do(func() {
		cache_Data_Argonaut_JCursor_show3 = Rebox_Data_Argonaut_JCursor_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())).V0
	})
	return cache_Data_Argonaut_JCursor_show3
}

var cache_Data_Argonaut_JCursor_show4 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_show4 sync.Once
func Get_Data_Argonaut_JCursor_show4() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_show4.Do(func() {
		cache_Data_Argonaut_JCursor_show4 = Get_Data_Show_showNumberImpl()
	})
	return cache_Data_Argonaut_JCursor_show4
}

var cache_Data_Argonaut_JCursor_show5 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_show5 sync.Once
func Get_Data_Argonaut_JCursor_show5() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_show5.Do(func() {
		cache_Data_Argonaut_JCursor_show5 = Get_Data_Show_showStringImpl()
	})
	return cache_Data_Argonaut_JCursor_show5
}

var cache_Data_Argonaut_JCursor_go__map gopurs_runtime.Value
var once_Data_Argonaut_JCursor_go__map sync.Once
func Get_Data_Argonaut_JCursor_go__map() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_go__map.Do(func() {
		cache_Data_Argonaut_JCursor_go__map = Get_Data_List_Types_listMap()
	})
	return cache_Data_Argonaut_JCursor_go__map
}

var cache_Data_Argonaut_JCursor_bind gopurs_runtime.Value
var once_Data_Argonaut_JCursor_bind sync.Once
func Get_Data_Argonaut_JCursor_bind() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_bind.Do(func() {
		cache_Data_Argonaut_JCursor_bind = Rebox_Data_Argonaut_JCursor_2748095225_2183599445(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_List_Types_bindList())).V1
	})
	return cache_Data_Argonaut_JCursor_bind
}

var cache_Data_Argonaut_JCursor_toUnfoldable gopurs_runtime.Value
var once_Data_Argonaut_JCursor_toUnfoldable sync.Once
func Get_Data_Argonaut_JCursor_toUnfoldable() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_toUnfoldable.Do(func() {
		cache_Data_Argonaut_JCursor_toUnfoldable = Get_Foreign_Object_toUnfoldable__2857030380()
	})
	return cache_Data_Argonaut_JCursor_toUnfoldable
}

var cache_Data_Argonaut_JCursor_fromFoldable gopurs_runtime.Value
var once_Data_Argonaut_JCursor_fromFoldable sync.Once
func Get_Data_Argonaut_JCursor_fromFoldable() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_fromFoldable.Do(func() {
		cache_Data_Argonaut_JCursor_fromFoldable = gopurs_runtime.Apply2(Rebox_Data_Argonaut_JCursor_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V2, Get_Data_List_Types_Cons(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
	})
	return cache_Data_Argonaut_JCursor_fromFoldable
}

var cache_Data_Argonaut_JCursor_sub gopurs_runtime.Value
var once_Data_Argonaut_JCursor_sub sync.Once
func Get_Data_Argonaut_JCursor_sub() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_sub.Do(func() {
		cache_Data_Argonaut_JCursor_sub = Get_Data_Ring_sub__4157804846()
	})
	return cache_Data_Argonaut_JCursor_sub
}

var cache_Data_Argonaut_JCursor_fromFoldable1 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_fromFoldable1 sync.Once
func Get_Data_Argonaut_JCursor_fromFoldable1() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_fromFoldable1.Do(func() {
		cache_Data_Argonaut_JCursor_fromFoldable1 = gopurs_runtime.Apply2(Get_Data_Foldable_foldrArray(), Get_Data_List_Types_Cons(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
	})
	return cache_Data_Argonaut_JCursor_fromFoldable1
}

var cache_Data_Argonaut_JCursor_fromFoldable1__3572834249 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_fromFoldable1__3572834249 sync.Once
func Get_Data_Argonaut_JCursor_fromFoldable1__3572834249() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_fromFoldable1__3572834249.Do(func() {
		cache_Data_Argonaut_JCursor_fromFoldable1__3572834249 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_Argonaut_JCursor_fromFoldable1__3572834249(gopurs_runtime.ArrayValues(__eta_norm_0_0_box)))}
})
	})
	return cache_Data_Argonaut_JCursor_fromFoldable1__3572834249
}

var cache_Data_Argonaut_JCursor_bind1 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_bind1 sync.Once
func Get_Data_Argonaut_JCursor_bind1() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_bind1.Do(func() {
		cache_Data_Argonaut_JCursor_bind1 = Rebox_Data_Argonaut_JCursor_2748095225_2183599445(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_List_Types_bindList())).V1
	})
	return cache_Data_Argonaut_JCursor_bind1
}

var cache_Data_Argonaut_JCursor_conj gopurs_runtime.Value
var once_Data_Argonaut_JCursor_conj sync.Once
func Get_Data_Argonaut_JCursor_conj() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_conj.Do(func() {
		cache_Data_Argonaut_JCursor_conj = Get_Data_HeytingAlgebra_conj__2421783737()
	})
	return cache_Data_Argonaut_JCursor_conj
}

var cache_Data_Argonaut_JCursor_eq gopurs_runtime.Value
var once_Data_Argonaut_JCursor_eq sync.Once
func Get_Data_Argonaut_JCursor_eq() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_eq.Do(func() {
		cache_Data_Argonaut_JCursor_eq = Get_Data_Eq_eq__3478410105()
	})
	return cache_Data_Argonaut_JCursor_eq
}

var cache_Data_Argonaut_JCursor_eq1 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_eq1 sync.Once
func Get_Data_Argonaut_JCursor_eq1() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_eq1.Do(func() {
		cache_Data_Argonaut_JCursor_eq1 = Get_Data_Eq_eq__3020190905()
	})
	return cache_Data_Argonaut_JCursor_eq1
}

var cache_Data_Argonaut_JCursor_compare gopurs_runtime.Value
var once_Data_Argonaut_JCursor_compare sync.Once
func Get_Data_Argonaut_JCursor_compare() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_compare.Do(func() {
		cache_Data_Argonaut_JCursor_compare = Get_Data_Ord_compare__3009265731()
	})
	return cache_Data_Argonaut_JCursor_compare
}

var cache_Data_Argonaut_JCursor_compare1 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_compare1 sync.Once
func Get_Data_Argonaut_JCursor_compare1() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_compare1.Do(func() {
		cache_Data_Argonaut_JCursor_compare1 = Get_Data_Ord_compare__1925727043()
	})
	return cache_Data_Argonaut_JCursor_compare1
}

var cache_Data_Argonaut_JCursor_append1 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_append1 sync.Once
func Get_Data_Argonaut_JCursor_append1() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_append1.Do(func() {
		cache_Data_Argonaut_JCursor_append1 = Get_Data_Semigroup_append__1615937796()
	})
	return cache_Data_Argonaut_JCursor_append1
}

var cache_Data_Argonaut_JCursor_encodeJson gopurs_runtime.Value
var once_Data_Argonaut_JCursor_encodeJson sync.Once
func Get_Data_Argonaut_JCursor_encodeJson() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_encodeJson.Do(func() {
		cache_Data_Argonaut_JCursor_encodeJson = Get_Data_Argonaut_Encode_Class_encodeJson__2907244682()
	})
	return cache_Data_Argonaut_JCursor_encodeJson
}

var cache_Data_Argonaut_JCursor_encodeJson1 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_encodeJson1 sync.Once
func Get_Data_Argonaut_JCursor_encodeJson1() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_encodeJson1.Do(func() {
		cache_Data_Argonaut_JCursor_encodeJson1 = Get_Data_Argonaut_Encode_Class_encodeJson__1353823398()
	})
	return cache_Data_Argonaut_JCursor_encodeJson1
}

var cache_Data_Argonaut_JCursor_compose gopurs_runtime.Value
var once_Data_Argonaut_JCursor_compose sync.Once
func Get_Data_Argonaut_JCursor_compose() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_compose.Do(func() {
		cache_Data_Argonaut_JCursor_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Argonaut_JCursor_compose
}

var cache_Data_Argonaut_JCursor_compose1 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_compose1 sync.Once
func Get_Data_Argonaut_JCursor_compose1() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_compose1.Do(func() {
		cache_Data_Argonaut_JCursor_compose1 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Argonaut_JCursor_compose1
}

var cache_Data_Argonaut_JCursor_apply gopurs_runtime.Value
var once_Data_Argonaut_JCursor_apply sync.Once
func Get_Data_Argonaut_JCursor_apply() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_apply.Do(func() {
		cache_Data_Argonaut_JCursor_apply = Get_Control_Apply_apply__2008753247()
	})
	return cache_Data_Argonaut_JCursor_apply
}

var cache_Data_Argonaut_JCursor_map1 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_map1 sync.Once
func Get_Data_Argonaut_JCursor_map1() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_map1.Do(func() {
		cache_Data_Argonaut_JCursor_map1 = Get_Data_Functor_map__1660381002()
	})
	return cache_Data_Argonaut_JCursor_map1
}

var cache_Data_Argonaut_JCursor_bind2 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_bind2 sync.Once
func Get_Data_Argonaut_JCursor_bind2() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_bind2.Do(func() {
		cache_Data_Argonaut_JCursor_bind2 = Get_Control_Bind_bind__2292572042()
	})
	return cache_Data_Argonaut_JCursor_bind2
}

var cache_Data_Argonaut_JCursor_compose2 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_compose2 sync.Once
func Get_Data_Argonaut_JCursor_compose2() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_compose2.Do(func() {
		cache_Data_Argonaut_JCursor_compose2 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Argonaut_JCursor_compose2
}

var cache_Data_Argonaut_JCursor_bind3 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_bind3 sync.Once
func Get_Data_Argonaut_JCursor_bind3() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_bind3.Do(func() {
		cache_Data_Argonaut_JCursor_bind3 = Get_Control_Bind_bind__3923856106()
	})
	return cache_Data_Argonaut_JCursor_bind3
}

var cache_Data_Argonaut_JCursor_decodeJson gopurs_runtime.Value
var once_Data_Argonaut_JCursor_decodeJson sync.Once
func Get_Data_Argonaut_JCursor_decodeJson() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_decodeJson.Do(func() {
		cache_Data_Argonaut_JCursor_decodeJson = Get_Data_Argonaut_Decode_Class_decodeJson__1769542392()
	})
	return cache_Data_Argonaut_JCursor_decodeJson
}

var cache_Data_Argonaut_JCursor_compose3 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_compose3 sync.Once
func Get_Data_Argonaut_JCursor_compose3() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_compose3.Do(func() {
		cache_Data_Argonaut_JCursor_compose3 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Argonaut_JCursor_compose3
}

var cache_Data_Argonaut_JCursor_pure gopurs_runtime.Value
var once_Data_Argonaut_JCursor_pure sync.Once
func Get_Data_Argonaut_JCursor_pure() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_pure.Do(func() {
		cache_Data_Argonaut_JCursor_pure = Get_Data_Maybe_Just()
	})
	return cache_Data_Argonaut_JCursor_pure
}

var cache_Data_Argonaut_JCursor_map2 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_map2 sync.Once
func Get_Data_Argonaut_JCursor_map2() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_map2.Do(func() {
		cache_Data_Argonaut_JCursor_map2 = Get_Data_Functor_map__282001866()
	})
	return cache_Data_Argonaut_JCursor_map2
}

var cache_Data_Argonaut_JCursor_compose4 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_compose4 sync.Once
func Get_Data_Argonaut_JCursor_compose4() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_compose4.Do(func() {
		cache_Data_Argonaut_JCursor_compose4 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Argonaut_JCursor_compose4
}

var cache_Data_Argonaut_JCursor_compose5 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_compose5 sync.Once
func Get_Data_Argonaut_JCursor_compose5() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_compose5.Do(func() {
		cache_Data_Argonaut_JCursor_compose5 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Argonaut_JCursor_compose5
}

var cache_Data_Argonaut_JCursor_lessThan gopurs_runtime.Value
var once_Data_Argonaut_JCursor_lessThan sync.Once
func Get_Data_Argonaut_JCursor_lessThan() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_lessThan.Do(func() {
		cache_Data_Argonaut_JCursor_lessThan = Get_Data_Ord_lessThan__3348776441()
	})
	return cache_Data_Argonaut_JCursor_lessThan
}

var cache_Data_Argonaut_JCursor_greaterThanOrEq gopurs_runtime.Value
var once_Data_Argonaut_JCursor_greaterThanOrEq sync.Once
func Get_Data_Argonaut_JCursor_greaterThanOrEq() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_greaterThanOrEq.Do(func() {
		cache_Data_Argonaut_JCursor_greaterThanOrEq = Get_Data_Ord_greaterThanOrEq__3348776441()
	})
	return cache_Data_Argonaut_JCursor_greaterThanOrEq
}

var cache_Data_Argonaut_JCursor_replicate gopurs_runtime.Value
var once_Data_Argonaut_JCursor_replicate sync.Once
func Get_Data_Argonaut_JCursor_replicate() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_replicate.Do(func() {
		cache_Data_Argonaut_JCursor_replicate = Get_Data_Unfoldable_replicate__3168486984()
	})
	return cache_Data_Argonaut_JCursor_replicate
}

var cache_Data_Argonaut_JCursor_add gopurs_runtime.Value
var once_Data_Argonaut_JCursor_add sync.Once
func Get_Data_Argonaut_JCursor_add() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_add.Do(func() {
		cache_Data_Argonaut_JCursor_add = Get_Data_Semiring_add__4086903470()
	})
	return cache_Data_Argonaut_JCursor_add
}

var cache_Data_Argonaut_JCursor_map3 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_map3 sync.Once
func Get_Data_Argonaut_JCursor_map3() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_map3.Do(func() {
		cache_Data_Argonaut_JCursor_map3 = Get_Data_Functor_map__3301516234()
	})
	return cache_Data_Argonaut_JCursor_map3
}

var cache_Data_Argonaut_JCursor_bindFlipped gopurs_runtime.Value
var once_Data_Argonaut_JCursor_bindFlipped sync.Once
func Get_Data_Argonaut_JCursor_bindFlipped() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_bindFlipped.Do(func() {
		cache_Data_Argonaut_JCursor_bindFlipped = Get_Control_Bind_bindFlipped__1668124970()
	})
	return cache_Data_Argonaut_JCursor_bindFlipped
}

var cache_Data_Argonaut_JCursor_bindFlipped1 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_bindFlipped1 sync.Once
func Get_Data_Argonaut_JCursor_bindFlipped1() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_bindFlipped1.Do(func() {
		cache_Data_Argonaut_JCursor_bindFlipped1 = Get_Control_Bind_bindFlipped__4124315818()
	})
	return cache_Data_Argonaut_JCursor_bindFlipped1
}

var cache_Data_Argonaut_JCursor_bind4 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_bind4 sync.Once
func Get_Data_Argonaut_JCursor_bind4() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_bind4.Do(func() {
		cache_Data_Argonaut_JCursor_bind4 = Get_Control_Bind_bind__3512601898()
	})
	return cache_Data_Argonaut_JCursor_bind4
}

var cache_Data_Argonaut_JCursor_foldl gopurs_runtime.Value
var once_Data_Argonaut_JCursor_foldl sync.Once
func Get_Data_Argonaut_JCursor_foldl() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_foldl.Do(func() {
		cache_Data_Argonaut_JCursor_foldl = Rebox_Data_Argonaut_JCursor_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V1
	})
	return cache_Data_Argonaut_JCursor_foldl
}

var cache_Data_Argonaut_JCursor_map4 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_map4 sync.Once
func Get_Data_Argonaut_JCursor_map4() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_map4.Do(func() {
		cache_Data_Argonaut_JCursor_map4 = Rebox_Data_Argonaut_JCursor_2812149806_3689823567(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Maybe_functorMaybe())).V0
	})
	return cache_Data_Argonaut_JCursor_map4
}

var cache_Data_Argonaut_JCursor_compose6 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_compose6 sync.Once
func Get_Data_Argonaut_JCursor_compose6() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_compose6.Do(func() {
		cache_Data_Argonaut_JCursor_compose6 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Argonaut_JCursor_compose6
}

var cache_Data_Argonaut_JCursor_composeKleisliFlipped gopurs_runtime.Value
var once_Data_Argonaut_JCursor_composeKleisliFlipped sync.Once
func Get_Data_Argonaut_JCursor_composeKleisliFlipped() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_composeKleisliFlipped.Do(func() {
		cache_Data_Argonaut_JCursor_composeKleisliFlipped = Get_Control_Bind_composeKleisliFlipped__1094635659()
	})
	return cache_Data_Argonaut_JCursor_composeKleisliFlipped
}

var cache_Data_Argonaut_JCursor_composeKleisliFlipped1 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_composeKleisliFlipped1 sync.Once
func Get_Data_Argonaut_JCursor_composeKleisliFlipped1() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_composeKleisliFlipped1.Do(func() {
		cache_Data_Argonaut_JCursor_composeKleisliFlipped1 = Get_Control_Bind_composeKleisliFlipped__799959083()
	})
	return cache_Data_Argonaut_JCursor_composeKleisliFlipped1
}

var cache_Data_Argonaut_JCursor_JsonPrim gopurs_runtime.Value
var once_Data_Argonaut_JCursor_JsonPrim sync.Once
func Get_Data_Argonaut_JCursor_JsonPrim() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_JsonPrim.Do(func() {
		cache_Data_Argonaut_JCursor_JsonPrim = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_JsonPrim(x_0_box)
})
	})
	return cache_Data_Argonaut_JCursor_JsonPrim
}

var cache_Data_Argonaut_JCursor_JCursorTop gopurs_runtime.Value
var once_Data_Argonaut_JCursor_JCursorTop sync.Once
func Get_Data_Argonaut_JCursor_JCursorTop() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_JCursorTop.Do(func() {
		cache_Data_Argonaut_JCursor_JCursorTop = gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Data_Argonaut_JCursor_JCursorTop
}

var cache_Data_Argonaut_JCursor_JField gopurs_runtime.Value
var once_Data_Argonaut_JCursor_JField sync.Once
func Get_Data_Argonaut_JCursor_JField() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_JField.Do(func() {
		cache_Data_Argonaut_JCursor_JField = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1663436664, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JField{1, value0.StrVal(), value1}))}
})
})
	})
	return cache_Data_Argonaut_JCursor_JField
}

var cache_Data_Argonaut_JCursor_JIndex gopurs_runtime.Value
var once_Data_Argonaut_JCursor_JIndex sync.Once
func Get_Data_Argonaut_JCursor_JIndex() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_JIndex.Do(func() {
		cache_Data_Argonaut_JCursor_JIndex = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3867462884, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JIndex{1, value0.IntVal, value1}))}
})
})
	})
	return cache_Data_Argonaut_JCursor_JIndex
}

var cache_Data_Argonaut_JCursor_showJCursor gopurs_runtime.Value
var once_Data_Argonaut_JCursor_showJCursor sync.Once
func Get_Data_Argonaut_JCursor_showJCursor() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_showJCursor.Do(func() {
		cache_Data_Argonaut_JCursor_showJCursor = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 1412326491) {
__t0 = gopurs_runtime.StrWithCodeUnits("JCursorTop", 10)
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1663436664) {
__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString("(JField ", Data_Show_ShowStringImpl((*Constructor_Data_Argonaut_JCursor_JField)(v_0.UnsafePtr).V0)), " "), gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_showJCursor()).V0, (*Constructor_Data_Argonaut_JCursor_JField)(v_0.UnsafePtr).V1).StrVal()), ")"))
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3867462884) {
__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString("(JIndex ", Data_Show_ShowIntImpl((*Constructor_Data_Argonaut_JCursor_JIndex)(v_0.UnsafePtr).V0)), " "), gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_showJCursor()).V0, (*Constructor_Data_Argonaut_JCursor_JIndex)(v_0.UnsafePtr).V1).StrVal()), ")"))
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
})}))}
	})
	return cache_Data_Argonaut_JCursor_showJCursor
}

var cache_Data_Argonaut_JCursor_show6 gopurs_runtime.Value
var once_Data_Argonaut_JCursor_show6 sync.Once
func Get_Data_Argonaut_JCursor_show6() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_show6.Do(func() {
		cache_Data_Argonaut_JCursor_show6 = Get_Data_Show_show__3097324431()
	})
	return cache_Data_Argonaut_JCursor_show6
}

var cache_Data_Argonaut_JCursor_semigroupJCursor gopurs_runtime.Value
var once_Data_Argonaut_JCursor_semigroupJCursor sync.Once
func Get_Data_Argonaut_JCursor_semigroupJCursor() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_semigroupJCursor.Do(func() {
		cache_Data_Argonaut_JCursor_semigroupJCursor = gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer((&Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v1_1.Type == 9 && v1_1.IntVal == 1412326491) {
__t0 = v_0
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1412326491) {
__t0 = v1_1
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1663436664) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1663436664, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JField{1, (*Constructor_Data_Argonaut_JCursor_JField)(v_0.UnsafePtr).V0, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_semigroupJCursor()).V0, (*Constructor_Data_Argonaut_JCursor_JField)(v_0.UnsafePtr).V1, v1_1)}))}
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3867462884) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 3867462884, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JIndex{1, (*Constructor_Data_Argonaut_JCursor_JIndex)(v_0.UnsafePtr).V0, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_semigroupJCursor()).V0, (*Constructor_Data_Argonaut_JCursor_JIndex)(v_0.UnsafePtr).V1, v1_1)}))}
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
})}))}
	})
	return cache_Data_Argonaut_JCursor_semigroupJCursor
}

var cache_Data_Argonaut_JCursor_runJsonPrim gopurs_runtime.Value
var once_Data_Argonaut_JCursor_runJsonPrim sync.Once
func Get_Data_Argonaut_JCursor_runJsonPrim() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_runJsonPrim.Do(func() {
		cache_Data_Argonaut_JCursor_runJsonPrim = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_runJsonPrim(v_0_box)
})
	})
	return cache_Data_Argonaut_JCursor_runJsonPrim
}

var cache_Data_Argonaut_JCursor_showJsonPrim gopurs_runtime.Value
var once_Data_Argonaut_JCursor_showJsonPrim sync.Once
func Get_Data_Argonaut_JCursor_showJsonPrim() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_showJsonPrim.Do(func() {
		cache_Data_Argonaut_JCursor_showJsonPrim = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply4(p_0, gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showUnit()).V0, Rebox_Data_Argonaut_JCursor_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())).V0, Get_Data_Show_showNumberImpl(), Get_Data_Show_showStringImpl())
})}))}
	})
	return cache_Data_Argonaut_JCursor_showJsonPrim
}

var cache_Data_Argonaut_JCursor_go__print gopurs_runtime.Value
var once_Data_Argonaut_JCursor_go__print sync.Once
func Get_Data_Argonaut_JCursor_go__print() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_go__print.Do(func() {
		cache_Data_Argonaut_JCursor_go__print = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(Call_Data_Argonaut_JCursor_go__print(v_0_box))
})
	})
	return cache_Data_Argonaut_JCursor_go__print
}

var cache_Data_Argonaut_JCursor_primToJson gopurs_runtime.Value
var once_Data_Argonaut_JCursor_primToJson sync.Once
func Get_Data_Argonaut_JCursor_primToJson() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_primToJson.Do(func() {
		cache_Data_Argonaut_JCursor_primToJson = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_primToJson(p_0_box)
})
	})
	return cache_Data_Argonaut_JCursor_primToJson
}

var cache_Data_Argonaut_JCursor_primStr gopurs_runtime.Value
var once_Data_Argonaut_JCursor_primStr sync.Once
func Get_Data_Argonaut_JCursor_primStr() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_primStr.Do(func() {
		cache_Data_Argonaut_JCursor_primStr = gopurs_runtime.Func5(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value, v3_3_box gopurs_runtime.Value, f_4_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_primStr(v_0_box.StrVal(), v1_1_box, v2_2_box, v3_3_box, f_4_box)
})
	})
	return cache_Data_Argonaut_JCursor_primStr
}

var cache_Data_Argonaut_JCursor_primNum gopurs_runtime.Value
var once_Data_Argonaut_JCursor_primNum sync.Once
func Get_Data_Argonaut_JCursor_primNum() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_primNum.Do(func() {
		cache_Data_Argonaut_JCursor_primNum = gopurs_runtime.Func5(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value, f_3_box gopurs_runtime.Value, v3_4_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_primNum(v_0_box.FloatVal(), v1_1_box, v2_2_box, f_3_box, v3_4_box)
})
	})
	return cache_Data_Argonaut_JCursor_primNum
}

var cache_Data_Argonaut_JCursor_primNull gopurs_runtime.Value
var once_Data_Argonaut_JCursor_primNull sync.Once
func Get_Data_Argonaut_JCursor_primNull() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_primNull.Do(func() {
		cache_Data_Argonaut_JCursor_primNull = gopurs_runtime.Func4(func(f_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, v1_2_box gopurs_runtime.Value, v2_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_primNull(f_0_box, v_1_box, v1_2_box, v2_3_box)
})
	})
	return cache_Data_Argonaut_JCursor_primNull
}

var cache_Data_Argonaut_JCursor_primBool gopurs_runtime.Value
var once_Data_Argonaut_JCursor_primBool sync.Once
func Get_Data_Argonaut_JCursor_primBool() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_primBool.Do(func() {
		cache_Data_Argonaut_JCursor_primBool = gopurs_runtime.Func5(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, f_2_box gopurs_runtime.Value, v2_3_box gopurs_runtime.Value, v3_4_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_primBool((v_0_box.IntVal) != (0), v1_1_box, f_2_box, v2_3_box, v3_4_box)
})
	})
	return cache_Data_Argonaut_JCursor_primBool
}

var cache_Data_Argonaut_JCursor_toPrims gopurs_runtime.Value
var once_Data_Argonaut_JCursor_toPrims sync.Once
func Get_Data_Argonaut_JCursor_toPrims() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_toPrims.Do(func() {
		cache_Data_Argonaut_JCursor_toPrims = gopurs_runtime.Apply6(Get_Data_Argonaut_Core_caseJson(), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_singleton(gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}, Get_Data_Argonaut_JCursor_primNull()}))}))}
}), gopurs_runtime.Func(func(b_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_singleton(gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}, gopurs_runtime.Func4(func(v1_1 gopurs_runtime.Value, f_2 gopurs_runtime.Value, v2_3 gopurs_runtime.Value, v3_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_2, gopurs_runtime.Bool((b_0.IntVal) != (0)))
})}))}))}
}), gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_singleton(gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}, gopurs_runtime.Func4(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, f_3 gopurs_runtime.Value, v3_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_3, gopurs_runtime.Float(n_0.FloatVal()))
})}))}))}
}), gopurs_runtime.Func(func(s_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Data_List_singleton(gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}, gopurs_runtime.Func4(func(v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, f_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_4, gopurs_runtime.NormalizeStringValue(s_0))
})}))}))}
}), gopurs_runtime.Func(func(arr_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_1_0 shape=Other bindingType=Int
__local_var_1_0 := gopurs_runtime.IntSub(gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(arr_0))).IntVal, int64(1))
_ = __local_var_1_0
var __t5 *Constructor_Data_List_Types_Cons[int64]
{
if (int64(0)) == (__local_var_1_0) {
__t5 = (&Constructor_Data_List_Types_Cons[int64]{1, int64(0), (*Constructor_Data_List_Types_Cons[int64])(nil)})
goto end_branch_5
} else {

}
}
{
var Call_local_Data_Argonaut_JCursor_go__535684919_2_1_0 func(int64, int64, int64, *Constructor_Data_List_Types_Cons[int64]) *Constructor_Data_List_Types_Cons[int64] = func(s_3_loop int64, e_4_loop int64, step_5_loop int64, rest_6_loop *Constructor_Data_List_Types_Cons[int64]) *Constructor_Data_List_Types_Cons[int64] {
go__535684919_2_1_0:
for {
if false { continue go__535684919_2_1_0 }
var s_3 int64 = s_3_loop
_ = s_3
var e_4 int64 = e_4_loop
_ = e_4
var step_5 int64 = step_5_loop
_ = step_5
var rest_6 *Constructor_Data_List_Types_Cons[int64] = rest_6_loop
_ = rest_6
var __t3 *Constructor_Data_List_Types_Cons[int64]
{
if (s_3) == (e_4) {
__t3 = (&Constructor_Data_List_Types_Cons[int64]{1, s_3, rest_6})
goto end_branch_3
} else {

}
}
{
s_3_loop = gopurs_runtime.IntAdd(s_3, step_5)
e_4_loop = e_4
step_5_loop = step_5
rest_6_loop = (&Constructor_Data_List_Types_Cons[int64]{1, s_3, rest_6})
continue go__535684919_2_1_0
__t3 = func() *Constructor_Data_List_Types_Cons[int64] { panic("unreachable") }()
}
end_branch_3:
return __t3
}
}
_ = Call_local_Data_Argonaut_JCursor_go__535684919_2_1_0
var __t4 int64
{
if (int64(0)) > (__local_var_1_0) {
__t4 = int64(1)
goto end_branch_4
} else {

}
}
{
__t4 = int64(-1)
}
end_branch_4:
__t5 = Call_local_Data_Argonaut_JCursor_go__535684919_2_1_0(__local_var_1_0, int64(0), __t4, (*Constructor_Data_List_Types_Cons[int64])(nil))
}
end_branch_5:
return gopurs_runtime.Apply2(Rebox_Data_Argonaut_JCursor_2748095225_2183599445(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_List_Types_bindList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_Argonaut_JCursor_2766682879_849153993(Call_Data_List_zipWith__2931612499(Get_Data_Tuple_Tuple(), __t5, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply3(Get_Data_Foldable_foldrArray(), Get_Data_List_Types_Cons(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}, arr_0)))))}, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_6 shape=Other bindingType=Any
__local_var_2_6 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0
_ = __local_var_2_6
return gopurs_runtime.Apply3(Rebox_Data_Argonaut_JCursor_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V2, Get_Data_List_Types_Cons(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}, gopurs_runtime.Apply(Call_Data_List_Types_listMap(gopurs_runtime.Func(func(t_3 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Value{Type: 9, IntVal: 3867462884, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JIndex{1, __local_var_2_6.IntVal, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(t_3.UnsafePtr).V0}))}, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(t_3.UnsafePtr).V1}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
})), gopurs_runtime.Apply(Get_Data_Argonaut_JCursor_toPrims(), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V1)))
}))
}), gopurs_runtime.Func(func(obj_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Rebox_Data_Argonaut_JCursor_2748095225_2183599445(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Data_List_Types_bindList())).V1, gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_Array_toUnfoldable(), gopurs_runtime.Value{Type: 9, IntVal: 2670894170, UnsafePtr: unsafe.Pointer(Rebox_Data_Argonaut_JCursor_132451362_2738507278(Rebox_Data_Argonaut_JCursor_2738507278_132451362(gopurs_runtime.CoerceToStruct[Constructor_Data_Unfoldable_Unfoldable[gopurs_runtime.Value]](Get_Data_List_Types_unfoldableList()))))}), gopurs_runtime.Apply(Get_Foreign_Object_toArrayWithKey(), Get_Data_Tuple_Tuple()), obj_0), gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_7 shape=Other bindingType=Any
__local_var_2_7 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0
_ = __local_var_2_7
return gopurs_runtime.Apply(Call_Data_List_Types_listMap(gopurs_runtime.Func(func(t_3 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Value{Type: 9, IntVal: 1663436664, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JField{1, __local_var_2_7.StrVal(), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(t_3.UnsafePtr).V0}))}, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(t_3.UnsafePtr).V1}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
})), gopurs_runtime.Apply(Get_Data_Argonaut_JCursor_toPrims(), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V1))
}))
}))
	})
	return cache_Data_Argonaut_JCursor_toPrims
}

var cache_Data_Argonaut_JCursor_monoidJCursor gopurs_runtime.Value
var once_Data_Argonaut_JCursor_monoidJCursor sync.Once
func Get_Data_Argonaut_JCursor_monoidJCursor() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_monoidJCursor.Do(func() {
		cache_Data_Argonaut_JCursor_monoidJCursor = gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer((&Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_semigroupJCursor()))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_semigroupJCursor()))}
}), gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}}))}
	})
	return cache_Data_Argonaut_JCursor_monoidJCursor
}

var cache_Data_Argonaut_JCursor_inferEmpty gopurs_runtime.Value
var once_Data_Argonaut_JCursor_inferEmpty sync.Once
func Get_Data_Argonaut_JCursor_inferEmpty() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_inferEmpty.Do(func() {
		cache_Data_Argonaut_JCursor_inferEmpty = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_inferEmpty(v_0_box)
})
	})
	return cache_Data_Argonaut_JCursor_inferEmpty
}

var cache_Data_Argonaut_JCursor_eqJCursor gopurs_runtime.Value
var once_Data_Argonaut_JCursor_eqJCursor sync.Once
func Get_Data_Argonaut_JCursor_eqJCursor() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_eqJCursor.Do(func() {
		cache_Data_Argonaut_JCursor_eqJCursor = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 1412326491) {
__t0 = gopurs_runtime.Bool((y_1.Type == 9 && y_1.IntVal == 1412326491))
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1663436664) {
__t0 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 1663436664)) && ((((*Constructor_Data_Argonaut_JCursor_JField)(x_0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_JCursor_JField)(y_1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_eqJCursor()).V0, (*Constructor_Data_Argonaut_JCursor_JField)(x_0.UnsafePtr).V1, (*Constructor_Data_Argonaut_JCursor_JField)(y_1.UnsafePtr).V1).IntVal) != (0))))
goto end_branch_0
} else {

}
}
{
__t0 = gopurs_runtime.Bool(((x_0.Type == 9 && x_0.IntVal == 3867462884)) && (((y_1.Type == 9 && y_1.IntVal == 3867462884)) && ((((*Constructor_Data_Argonaut_JCursor_JIndex)(x_0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_JCursor_JIndex)(y_1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_eqJCursor()).V0, (*Constructor_Data_Argonaut_JCursor_JIndex)(x_0.UnsafePtr).V1, (*Constructor_Data_Argonaut_JCursor_JIndex)(y_1.UnsafePtr).V1).IntVal) != (0)))))
}
end_branch_0:
return __t0
})}))}
	})
	return cache_Data_Argonaut_JCursor_eqJCursor
}

var cache_Data_Argonaut_JCursor_ordJCursor gopurs_runtime.Value
var once_Data_Argonaut_JCursor_ordJCursor sync.Once
func Get_Data_Argonaut_JCursor_ordJCursor() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_ordJCursor.Do(func() {
		cache_Data_Argonaut_JCursor_ordJCursor = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_eqJCursor()))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_eqJCursor()))}
}), gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t6 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 1412326491) {
var __t0 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 1412326491) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_0
} else {

}
}
{
__t0 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_0:
__t6 = __t0
goto end_branch_6
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 1412326491) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_6
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1663436664) {
var __t3 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 1663436664) {
// TAST (Let): v_2_1 shape=App(Other) bindingType=(ADT ["Data","Ordering","Ordering"] [])
v_2_1 := uint32(gopurs_runtime.Apply2(Rebox_Data_Argonaut_JCursor_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())).V1, gopurs_runtime.Str((*Constructor_Data_Argonaut_JCursor_JField)(x_0.UnsafePtr).V0), gopurs_runtime.Str((*Constructor_Data_Argonaut_JCursor_JField)(y_1.UnsafePtr).V0)).IntVal)
_ = v_2_1
var __t2 gopurs_runtime.Value
{
if (v_2_1 == 1527465420) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
goto end_branch_2
} else {

}
}
{
if (v_2_1 == 380165415) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_ordJCursor()).V1, (*Constructor_Data_Argonaut_JCursor_JField)(x_0.UnsafePtr).V1, (*Constructor_Data_Argonaut_JCursor_JField)(y_1.UnsafePtr).V1)
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
__t3 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_3:
__t6 = __t3
goto end_branch_6
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 1663436664) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_6
} else {

}
}
{
if ((x_0.Type == 9 && x_0.IntVal == 3867462884)) && ((y_1.Type == 9 && y_1.IntVal == 3867462884)) {
// TAST (Let): v_2_4 shape=App(Other) bindingType=(ADT ["Data","Ordering","Ordering"] [])
v_2_4 := uint32(gopurs_runtime.Apply2(Rebox_Data_Argonaut_JCursor_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt())).V1, gopurs_runtime.Int((*Constructor_Data_Argonaut_JCursor_JIndex)(x_0.UnsafePtr).V0), gopurs_runtime.Int((*Constructor_Data_Argonaut_JCursor_JIndex)(y_1.UnsafePtr).V0)).IntVal)
_ = v_2_4
var __t5 gopurs_runtime.Value
{
if (v_2_4 == 1527465420) {
__t5 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
goto end_branch_5
} else {

}
}
{
if (v_2_4 == 380165415) {
__t5 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_5
} else {

}
}
{
__t5 = gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_ordJCursor()).V1, (*Constructor_Data_Argonaut_JCursor_JIndex)(x_0.UnsafePtr).V1, (*Constructor_Data_Argonaut_JCursor_JIndex)(y_1.UnsafePtr).V1)
}
end_branch_5:
__t6 = __t5
goto end_branch_6
} else {

}
}
{
__t6 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
})}))}
	})
	return cache_Data_Argonaut_JCursor_ordJCursor
}

var cache_Data_Argonaut_JCursor_encodeJsonJCursor gopurs_runtime.Value
var once_Data_Argonaut_JCursor_encodeJsonJCursor sync.Once
func Get_Data_Argonaut_JCursor_encodeJsonJCursor() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_encodeJsonJCursor.Do(func() {
		cache_Data_Argonaut_JCursor_encodeJsonJCursor = func() gopurs_runtime.Value {
var loop_0_0_2 gopurs_runtime.Value
_ = loop_0_0_2
var loop_0_0_2_cell *gopurs_runtime.Value
_ = loop_0_0_2_cell
// FALLBACK TCO: isLoop=false len=1
loop_0_0_2 = gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (v_1.Type == 9 && v_1.IntVal == 1412326491) {
__t1 = gopurs_runtime.Array([]gopurs_runtime.Value{})
goto end_branch_1
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 1663436664) {
__t1 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.Array([]gopurs_runtime.Value{Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str((*Constructor_Data_Argonaut_JCursor_JField)(v_1.UnsafePtr).V0))}), gopurs_runtime.Apply((*loop_0_0_2_cell), (*Constructor_Data_Argonaut_JCursor_JField)(v_1.UnsafePtr).V1))
goto end_branch_1
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 3867462884) {
__t1 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.Array([]gopurs_runtime.Value{gopurs_runtime.Apply(Get_Data_Argonaut_Encode_Encoders_encodeInt(), gopurs_runtime.Int((*Constructor_Data_Argonaut_JCursor_JIndex)(v_1.UnsafePtr).V0))}), gopurs_runtime.Apply((*loop_0_0_2_cell), (*Constructor_Data_Argonaut_JCursor_JIndex)(v_1.UnsafePtr).V1))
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
loop_0_0_2_cell = &loop_0_0_2
return gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]{1, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Data_Argonaut_Encode_Class_encodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Call_Data_Argonaut_Encode_Class_encodeJsonArray(gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Encode_Class_encodeJsonJson()))}))), loop_0_0_2)}))}
}()
	})
	return cache_Data_Argonaut_JCursor_encodeJsonJCursor
}

var cache_Data_Argonaut_JCursor_downIndex gopurs_runtime.Value
var once_Data_Argonaut_JCursor_downIndex sync.Once
func Get_Data_Argonaut_JCursor_downIndex() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_downIndex.Do(func() {
		cache_Data_Argonaut_JCursor_downIndex = gopurs_runtime.Func(func(i_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_downIndex(i_0_box.IntVal)
})
	})
	return cache_Data_Argonaut_JCursor_downIndex
}

var cache_Data_Argonaut_JCursor_downField gopurs_runtime.Value
var once_Data_Argonaut_JCursor_downField sync.Once
func Get_Data_Argonaut_JCursor_downField() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_downField.Do(func() {
		cache_Data_Argonaut_JCursor_downField = gopurs_runtime.Func(func(i_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_downField(i_0_box.StrVal())
})
	})
	return cache_Data_Argonaut_JCursor_downField
}

var cache_Data_Argonaut_JCursor_insideOut gopurs_runtime.Value
var once_Data_Argonaut_JCursor_insideOut sync.Once
func Get_Data_Argonaut_JCursor_insideOut() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_insideOut.Do(func() {
		cache_Data_Argonaut_JCursor_insideOut = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_insideOut(v_0_box)
})
	})
	return cache_Data_Argonaut_JCursor_insideOut
}

var cache_Data_Argonaut_JCursor_decodeJsonJCursor gopurs_runtime.Value
var once_Data_Argonaut_JCursor_decodeJsonJCursor sync.Once
func Get_Data_Argonaut_JCursor_decodeJsonJCursor() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_decodeJsonJCursor.Do(func() {
		cache_Data_Argonaut_JCursor_decodeJsonJCursor = gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(j_0 gopurs_runtime.Value) gopurs_runtime.Value {
var loop_1_0_7 gopurs_runtime.Value
_ = loop_1_0_7
var loop_1_0_7_cell *gopurs_runtime.Value
_ = loop_1_0_7_cell
// FALLBACK TCO: isLoop=false len=2
var goLoop_1_1_8 gopurs_runtime.Value
_ = goLoop_1_1_8
var goLoop_1_1_8_cell *gopurs_runtime.Value
_ = goLoop_1_1_8_cell
// FALLBACK TCO: isLoop=false len=2
loop_1_0_7 = gopurs_runtime.Func(func(arr_2 gopurs_runtime.Value) gopurs_runtime.Value {
arrayIndex_arg_3 := Get_Data_Maybe_Just()
_ = arrayIndex_arg_3
arrayIndex_arg_4 := gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
_ = arrayIndex_arg_4
arrayIndex_arg_5 := arr_2
_ = arrayIndex_arg_5
arrayIndex_arg_6 := int64(0)
_ = arrayIndex_arg_6
// TAST (Let): __local_var_3_2 shape=UncurriedApp(Var) bindingType=Any
__local_var_3_2 := func() gopurs_runtime.Value {
arrayIndex_value := arrayIndex_arg_5
_ = arrayIndex_value
if ((arrayIndex_arg_6) >= (0)) && ((arrayIndex_arg_6) < (int64(gopurs_runtime.ArrayLength(arrayIndex_value)))) {
return gopurs_runtime.Apply(arrayIndex_arg_3, gopurs_runtime.ArrayAccess(arrayIndex_value, int(arrayIndex_arg_6)))
} else {

}
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(arrayIndex_arg_4)}
}()
_ = __local_var_3_2
var __t12 gopurs_runtime.Value
{
if (__local_var_3_2.Type == 9 && __local_var_3_2.IntVal == 930809136 && __local_var_3_2.UnsafePtr != nil) {
var __t11 gopurs_runtime.Value
{
var __t_tag_7 gopurs_runtime.Value = gopurs_runtime.UncurriedApp3(Get_Data_Array_unconsImpl(), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}), gopurs_runtime.Func2(func(v_4 gopurs_runtime.Value, xs_5 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{xs_5, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
}), arr_2)
_ = __t_tag_7
if ((__t_tag_7.Type == 9 && __t_tag_7.IntVal == 930809136 && __t_tag_7.UnsafePtr != nil)) != (true) {
__t11 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}}))}
goto end_branch_11
} else {

}
}
{
var __t_tag_8 gopurs_runtime.Value = gopurs_runtime.UncurriedApp3(Get_Data_Array_unconsImpl(), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}), gopurs_runtime.Func2(func(v_4 gopurs_runtime.Value, xs_5 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{xs_5, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
}), arr_2)
_ = __t_tag_8
if (__t_tag_8.Type == 9 && __t_tag_8.IntVal == 930809136 && __t_tag_8.UnsafePtr != nil) {
// TAST (Let): __local_var_4_9 shape=UncurriedApp(Var) bindingType=Any
__local_var_4_9 := gopurs_runtime.UncurriedApp3(Get_Data_Array_unconsImpl(), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
}), gopurs_runtime.Func2(func(v_4 gopurs_runtime.Value, xs_5 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{xs_5, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
}), arr_2)
_ = __local_var_4_9
var __t10 gopurs_runtime.Value
{
if (__local_var_4_9.Type == 9 && __local_var_4_9.IntVal == 930809136 && __local_var_4_9.UnsafePtr != nil) {
__t10 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_3_2.UnsafePtr).V0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_4_9.UnsafePtr).V0}))}
goto end_branch_10
} else {

}
}
{
__t10 = ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil)).V0
}
end_branch_10:
__t11 = gopurs_runtime.Apply((*goLoop_1_1_8_cell), __t10)
goto end_branch_11
} else {

}
}
{
__t11 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_11:
__t12 = __t11
goto end_branch_12
} else {

}
}
{
__t12 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}}))}
}
end_branch_12:
return __t12
})
loop_1_0_7_cell = &loop_1_0_7
goLoop_1_1_8 = gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_13 shape=App(Other) bindingType=(ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Argonaut","JCursor","JCursor"] [])])
__local_var_3_13 := gopurs_runtime.Apply((*loop_1_0_7_cell), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V1)
_ = __local_var_3_13
var __t16 gopurs_runtime.Value
{
if (__local_var_3_13.Type == 9 && __local_var_3_13.IntVal == 3711209382) {
__t16 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_13.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_16
} else {

}
}
{
if (__local_var_3_13.Type == 9 && __local_var_3_13.IntVal == 2465973597) {
// TAST (Let): __local_var_4_14 shape=App(Var) bindingType=(Func [Int] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (ADT ["Data","Argonaut","JCursor","JCursor"] [])]))
__local_var_4_14 := gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Either_Right(), gopurs_runtime.Apply2(Get_Data_Function_flip__4076254937(), Get_Data_Argonaut_JCursor_JIndex(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_13.UnsafePtr).V0))
_ = __local_var_4_14
__t16 = Call_Data_Argonaut_Core_caseJson(gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2718035288, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_Named{1, "Int or String", gopurs_runtime.Value{Type: 9, IntVal: 2101242581, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_UnexpectedValue{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V0}))}}))}}))}
}), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2718035288, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_Named{1, "Int or String", gopurs_runtime.Value{Type: 9, IntVal: 2101242581, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_UnexpectedValue{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V0}))}}))}}))}
}), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Func(func(v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
var __t15 gopurs_runtime.Value
{
if (v2_5.Type == 9 && v2_5.IntVal == 930809136 && v2_5.UnsafePtr == nil) {
__t15 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "Int"}))}, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_15
} else {

}
}
{
if (v2_5.Type == 9 && v2_5.IntVal == 930809136 && v2_5.UnsafePtr != nil) {
__t15 = gopurs_runtime.Apply(__local_var_4_14, gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v2_5.UnsafePtr).V0.IntVal))
goto end_branch_15
} else {

}
}
{
__t15 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_15:
return __t15
}), Get_Data_Int_fromNumber()), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Either_Right(), gopurs_runtime.Apply2(Get_Data_Function_flip__1084851493(), Get_Data_Argonaut_JCursor_JField(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_13.UnsafePtr).V0)), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2718035288, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_Named{1, "Int or String", gopurs_runtime.Value{Type: 9, IntVal: 2101242581, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_UnexpectedValue{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V0}))}}))}}))}
}), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2718035288, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_Named{1, "Int or String", gopurs_runtime.Value{Type: 9, IntVal: 2101242581, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_UnexpectedValue{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V0}))}}))}}))}
}), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V0)
goto end_branch_16
} else {

}
}
{
__t16 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_16:
return __t16
})
goLoop_1_1_8_cell = &goLoop_1_1_8
// TAST (Let): __local_var_2_17 shape=App(Other) bindingType=Any
__local_var_2_17 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Argonaut_Decode_Class_decodeArray(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonJson()))}), "decodeJson"), j_0)
_ = __local_var_2_17
var __t18 gopurs_runtime.Value
{
if (__local_var_2_17.Type == 9 && __local_var_2_17.IntVal == 3711209382) {
__t18 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_2_17.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_18
} else {

}
}
{
if (__local_var_2_17.Type == 9 && __local_var_2_17.IntVal == 2465973597) {
__t18 = gopurs_runtime.Apply(loop_1_0_7, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_2_17.UnsafePtr).V0)
goto end_branch_18
} else {

}
}
{
__t18 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_18:
return __t18
})}))}
	})
	return cache_Data_Argonaut_JCursor_decodeJsonJCursor
}

var cache_Data_Argonaut_JCursor_cursorSet gopurs_runtime.Value
var once_Data_Argonaut_JCursor_cursorSet sync.Once
func Get_Data_Argonaut_JCursor_cursorSet() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_cursorSet.Do(func() {
		cache_Data_Argonaut_JCursor_cursorSet = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_cursorSet(v_0_box, v1_1_box)
})
	})
	return cache_Data_Argonaut_JCursor_cursorSet
}

var cache_Data_Argonaut_JCursor_fromPrims gopurs_runtime.Value
var once_Data_Argonaut_JCursor_fromPrims sync.Once
func Get_Data_Argonaut_JCursor_fromPrims() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_fromPrims.Do(func() {
		cache_Data_Argonaut_JCursor_fromPrims = gopurs_runtime.Func(func(lst_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Argonaut_JCursor_fromPrims(Rebox_Data_Argonaut_JCursor_849153993_3266529732(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](lst_0_box)))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Argonaut_JCursor_fromPrims
}

var cache_Data_Argonaut_JCursor_cursorGet gopurs_runtime.Value
var once_Data_Argonaut_JCursor_cursorGet sync.Once
func Get_Data_Argonaut_JCursor_cursorGet() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_cursorGet.Do(func() {
		cache_Data_Argonaut_JCursor_cursorGet = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_cursorGet(v_0_box)
})
	})
	return cache_Data_Argonaut_JCursor_cursorGet
}

type Constructor_Data_Argonaut_JCursor_JCursorTop struct {
	Rc uint32
}


type Constructor_Data_Argonaut_JCursor_JField struct {
	Rc uint32
	V0 string
	V1 gopurs_runtime.Value
}


type Constructor_Data_Argonaut_JCursor_JIndex struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
}


func Call_Data_Argonaut_JCursor_fromFoldable1__3572834249(__eta_norm_0_0_loop []gopurs_runtime.Value) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
fromFoldable1__3572834249:
for {
if false { continue fromFoldable1__3572834249 }
var __eta_norm_0_0 []gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply3(Get_Data_Foldable_foldrArray(), Get_Data_List_Types_Cons(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}, gopurs_runtime.Array(__eta_norm_0_0)))
}
}

func Call_Data_Argonaut_JCursor_JsonPrim(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Argonaut_JCursor_runJsonPrim(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
return v_0
}

func Call_Data_Argonaut_JCursor_go__print(v_0 gopurs_runtime.Value) string {
var __t0 string
{
if (v_0.Type == 9 && v_0.IntVal == 1412326491) {
__t0 = ""
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1663436664) {
__t0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(".", (*Constructor_Data_Argonaut_JCursor_JField)(v_0.UnsafePtr).V0), gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_showJCursor()).V0, (*Constructor_Data_Argonaut_JCursor_JField)(v_0.UnsafePtr).V1).StrVal())
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3867462884) {
__t0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString("[", Data_Show_ShowIntImpl((*Constructor_Data_Argonaut_JCursor_JIndex)(v_0.UnsafePtr).V0)), "]"), gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_JCursor_showJCursor()).V0, (*Constructor_Data_Argonaut_JCursor_JIndex)(v_0.UnsafePtr).V1).StrVal())
goto end_branch_0
} else {

}
}
{
__t0 = func() string { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Data_Argonaut_JCursor_primToJson(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply4(p_0, gopurs_runtime.Apply(Get_Data_Function_const__1740749855(), Get_Data_Argonaut_Core_jsonNull()), Get_Data_Argonaut_Core_fromBoolean(), Get_Data_Argonaut_Core_fromNumber(), Get_Data_Argonaut_Core_fromString())
}

func Call_Data_Argonaut_JCursor_primStr(v_0 string, v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value, f_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_4, gopurs_runtime.Str(v_0))
}

func Call_Data_Argonaut_JCursor_primNum(v_0 float64, v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, f_3 gopurs_runtime.Value, v3_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_3, gopurs_runtime.Float(v_0))
}

func Call_Data_Argonaut_JCursor_primNull(f_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value, v1_2 gopurs_runtime.Value, v2_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_0, Get_Data_Unit_unit())
}

func Call_Data_Argonaut_JCursor_primBool(v_0 bool, v1_1 gopurs_runtime.Value, f_2 gopurs_runtime.Value, v2_3 gopurs_runtime.Value, v3_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_2, gopurs_runtime.Bool(v_0))
}

func Call_Data_Argonaut_JCursor_inferEmpty(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 1412326491) {
__t0 = Get_Data_Argonaut_Core_jsonNull()
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1663436664) {
__t0 = Get_Data_Argonaut_Core_jsonEmptyObject()
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3867462884) {
__t0 = Get_Data_Argonaut_Core_jsonEmptyArray()
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Data_Argonaut_JCursor_downIndex(i_0 int64) gopurs_runtime.Value {
var downIndex_prime__1_0_3 gopurs_runtime.Value
_ = downIndex_prime__1_0_3
var downIndex_prime__1_0_3_cell *gopurs_runtime.Value
_ = downIndex_prime__1_0_3_cell
// FALLBACK TCO: isLoop=false len=1
downIndex_prime__1_0_3 = gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (v_2.Type == 9 && v_2.IntVal == 1412326491) {
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 3867462884, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JIndex{1, i_0, gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}}))}
goto end_branch_1
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 1663436664) {
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 1663436664, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JField{1, (*Constructor_Data_Argonaut_JCursor_JField)(v_2.UnsafePtr).V0, gopurs_runtime.Apply((*downIndex_prime__1_0_3_cell), (*Constructor_Data_Argonaut_JCursor_JField)(v_2.UnsafePtr).V1)}))}
goto end_branch_1
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 3867462884) {
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 3867462884, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JIndex{1, (*Constructor_Data_Argonaut_JCursor_JIndex)(v_2.UnsafePtr).V0, gopurs_runtime.Apply((*downIndex_prime__1_0_3_cell), (*Constructor_Data_Argonaut_JCursor_JIndex)(v_2.UnsafePtr).V1)}))}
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
downIndex_prime__1_0_3_cell = &downIndex_prime__1_0_3
return downIndex_prime__1_0_3
}

func Call_Data_Argonaut_JCursor_downField(i_0 string) gopurs_runtime.Value {
var downField_prime__1_0_4 gopurs_runtime.Value
_ = downField_prime__1_0_4
var downField_prime__1_0_4_cell *gopurs_runtime.Value
_ = downField_prime__1_0_4_cell
// FALLBACK TCO: isLoop=false len=1
downField_prime__1_0_4 = gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (v_2.Type == 9 && v_2.IntVal == 1412326491) {
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 1663436664, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JField{1, i_0, gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}}))}
goto end_branch_1
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 1663436664) {
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 1663436664, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JField{1, (*Constructor_Data_Argonaut_JCursor_JField)(v_2.UnsafePtr).V0, gopurs_runtime.Apply((*downField_prime__1_0_4_cell), (*Constructor_Data_Argonaut_JCursor_JField)(v_2.UnsafePtr).V1)}))}
goto end_branch_1
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 3867462884) {
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 3867462884, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JIndex{1, (*Constructor_Data_Argonaut_JCursor_JIndex)(v_2.UnsafePtr).V0, gopurs_runtime.Apply((*downField_prime__1_0_4_cell), (*Constructor_Data_Argonaut_JCursor_JIndex)(v_2.UnsafePtr).V1)}))}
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
downField_prime__1_0_4_cell = &downField_prime__1_0_4
return downField_prime__1_0_4
}

func Call_Data_Argonaut_JCursor_insideOut(v_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
insideOut:
for {
if false { continue insideOut }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var __t6 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 1412326491) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_6
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1663436664) {
// TAST (Let): __local_var_1_0 shape=Other bindingType=Any
__local_var_1_0 := (*Constructor_Data_Argonaut_JCursor_JField)(v_0.UnsafePtr).V0
_ = __local_var_1_0
var downField_prime__2_1_5 gopurs_runtime.Value
_ = downField_prime__2_1_5
var downField_prime__2_1_5_cell *gopurs_runtime.Value
_ = downField_prime__2_1_5_cell
// FALLBACK TCO: isLoop=false len=1
downField_prime__2_1_5 = gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t2 gopurs_runtime.Value
{
if (v_3.Type == 9 && v_3.IntVal == 1412326491) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 1663436664, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JField{1, __local_var_1_0, gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}}))}
goto end_branch_2
} else {

}
}
{
if (v_3.Type == 9 && v_3.IntVal == 1663436664) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 1663436664, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JField{1, (*Constructor_Data_Argonaut_JCursor_JField)(v_3.UnsafePtr).V0, gopurs_runtime.Apply((*downField_prime__2_1_5_cell), (*Constructor_Data_Argonaut_JCursor_JField)(v_3.UnsafePtr).V1)}))}
goto end_branch_2
} else {

}
}
{
if (v_3.Type == 9 && v_3.IntVal == 3867462884) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 3867462884, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JIndex{1, (*Constructor_Data_Argonaut_JCursor_JIndex)(v_3.UnsafePtr).V0, gopurs_runtime.Apply((*downField_prime__2_1_5_cell), (*Constructor_Data_Argonaut_JCursor_JIndex)(v_3.UnsafePtr).V1)}))}
goto end_branch_2
} else {

}
}
{
__t2 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
})
downField_prime__2_1_5_cell = &downField_prime__2_1_5
__t6 = gopurs_runtime.Apply(downField_prime__2_1_5, Call_Data_Argonaut_JCursor_insideOut((*Constructor_Data_Argonaut_JCursor_JField)(v_0.UnsafePtr).V1))
goto end_branch_6
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3867462884) {
// TAST (Let): __local_var_1_3 shape=Other bindingType=Any
__local_var_1_3 := (*Constructor_Data_Argonaut_JCursor_JIndex)(v_0.UnsafePtr).V0
_ = __local_var_1_3
var downIndex_prime__2_4_6 gopurs_runtime.Value
_ = downIndex_prime__2_4_6
var downIndex_prime__2_4_6_cell *gopurs_runtime.Value
_ = downIndex_prime__2_4_6_cell
// FALLBACK TCO: isLoop=false len=1
downIndex_prime__2_4_6 = gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t5 gopurs_runtime.Value
{
if (v_3.Type == 9 && v_3.IntVal == 1412326491) {
__t5 = gopurs_runtime.Value{Type: 9, IntVal: 3867462884, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JIndex{1, __local_var_1_3, gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)}}))}
goto end_branch_5
} else {

}
}
{
if (v_3.Type == 9 && v_3.IntVal == 1663436664) {
__t5 = gopurs_runtime.Value{Type: 9, IntVal: 1663436664, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JField{1, (*Constructor_Data_Argonaut_JCursor_JField)(v_3.UnsafePtr).V0, gopurs_runtime.Apply((*downIndex_prime__2_4_6_cell), (*Constructor_Data_Argonaut_JCursor_JField)(v_3.UnsafePtr).V1)}))}
goto end_branch_5
} else {

}
}
{
if (v_3.Type == 9 && v_3.IntVal == 3867462884) {
__t5 = gopurs_runtime.Value{Type: 9, IntVal: 3867462884, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_JCursor_JIndex{1, (*Constructor_Data_Argonaut_JCursor_JIndex)(v_3.UnsafePtr).V0, gopurs_runtime.Apply((*downIndex_prime__2_4_6_cell), (*Constructor_Data_Argonaut_JCursor_JIndex)(v_3.UnsafePtr).V1)}))}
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
downIndex_prime__2_4_6_cell = &downIndex_prime__2_4_6
__t6 = gopurs_runtime.Apply(downIndex_prime__2_4_6, Call_Data_Argonaut_JCursor_insideOut((*Constructor_Data_Argonaut_JCursor_JIndex)(v_0.UnsafePtr).V1))
goto end_branch_6
} else {

}
}
{
__t6 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}
}

func Call_Data_Argonaut_JCursor_cursorSet(v_0_loop gopurs_runtime.Value, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
cursorSet:
for {
if false { continue cursorSet }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var v1_1 gopurs_runtime.Value = v1_1_loop
_ = v1_1
var __t37 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 1412326491) {
__t37 = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Maybe_Just(), gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
return v1_1
}))
goto end_branch_37
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1663436664) {
// TAST (Let): __local_var_2_0 shape=Other bindingType=Any
__local_var_2_0 := (*Constructor_Data_Argonaut_JCursor_JField)(v_0.UnsafePtr).V1
_ = __local_var_2_0
// TAST (Let): __local_var_3_1 shape=Other bindingType=Any
__local_var_3_1 := (*Constructor_Data_Argonaut_JCursor_JField)(v_0.UnsafePtr).V0
_ = __local_var_3_1
// TAST (Let): __local_var_4_2 shape=App(Var) bindingType=Any
__local_var_4_2 := gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromObject(), gopurs_runtime.Apply(Get_Foreign_Object_singleton__3258702335(), gopurs_runtime.Str(__local_var_3_1)))
_ = __local_var_4_2
var __t4 gopurs_runtime.Value
{
if (__local_var_2_0.Type == 9 && __local_var_2_0.IntVal == 1412326491) {
__t4 = Get_Data_Argonaut_Core_jsonNull()
goto end_branch_4
} else {

}
}
{
if (__local_var_2_0.Type == 9 && __local_var_2_0.IntVal == 1663436664) {
__t4 = Get_Data_Argonaut_Core_jsonEmptyObject()
goto end_branch_4
} else {

}
}
{
if (__local_var_2_0.Type == 9 && __local_var_2_0.IntVal == 3867462884) {
__t4 = Get_Data_Argonaut_Core_jsonEmptyArray()
goto end_branch_4
} else {

}
}
{
__t4 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_4:
// TAST (Let): __local_var_5_3 shape=App(Var) bindingType=Any
__local_var_5_3 := gopurs_runtime.Apply(Call_Data_Argonaut_JCursor_cursorSet(__local_var_2_0, v1_1), __t4)
_ = __local_var_5_3
var __t5 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
if (__local_var_5_3.Type == 9 && __local_var_5_3.IntVal == 930809136 && __local_var_5_3.UnsafePtr != nil) {
__t5 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Apply(__local_var_4_2, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_5_3.UnsafePtr).V0), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_5
} else {

}
}
{
__t5 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
}
end_branch_5:
__t37 = gopurs_runtime.Apply2(Get_Data_Argonaut_Core_caseJsonObject(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__t5)}, gopurs_runtime.Func(func(m_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_5_6 shape=App(Var) bindingType=Any
__local_var_5_6 := gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_Core_fromObject(), gopurs_runtime.Func(func(a_5 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.Str(__local_var_3_1), a_5), m_4)
}))
_ = __local_var_5_6
var __t9 gopurs_runtime.Value
{
if (__local_var_2_0.Type == 9 && __local_var_2_0.IntVal == 1412326491) {
__t9 = Get_Data_Argonaut_Core_jsonNull()
goto end_branch_9
} else {

}
}
{
if (__local_var_2_0.Type == 9 && __local_var_2_0.IntVal == 1663436664) {
__t9 = Get_Data_Argonaut_Core_jsonEmptyObject()
goto end_branch_9
} else {

}
}
{
if (__local_var_2_0.Type == 9 && __local_var_2_0.IntVal == 3867462884) {
__t9 = Get_Data_Argonaut_Core_jsonEmptyArray()
goto end_branch_9
} else {

}
}
{
__t9 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_9:
// TAST (Let): __local_var_6_8 shape=Branch(Var, Var, Var, def=Other) bindingType=Any
__local_var_6_8 := __t9
_ = __local_var_6_8
// TAST (Let): __local_var_7_10 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
__local_var_7_10 := gopurs_runtime.UncurriedApp4(Get_Foreign_Object__lookup(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just(), gopurs_runtime.Str(__local_var_3_1), m_4)
_ = __local_var_7_10
var __t11 gopurs_runtime.Value
{
if (__local_var_7_10.Type == 9 && __local_var_7_10.IntVal == 930809136 && __local_var_7_10.UnsafePtr == nil) {
__t11 = __local_var_6_8
goto end_branch_11
} else {

}
}
{
if (__local_var_7_10.Type == 9 && __local_var_7_10.IntVal == 930809136 && __local_var_7_10.UnsafePtr != nil) {
__t11 = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_7_10.UnsafePtr).V0
goto end_branch_11
} else {

}
}
{
__t11 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_11:
// TAST (Let): __local_var_6_7 shape=App(Var) bindingType=Any
__local_var_6_7 := gopurs_runtime.Apply(Call_Data_Argonaut_JCursor_cursorSet(__local_var_2_0, v1_1), __t11)
_ = __local_var_6_7
var __t12 gopurs_runtime.Value
{
if (__local_var_6_7.Type == 9 && __local_var_6_7.IntVal == 930809136 && __local_var_6_7.UnsafePtr != nil) {
__t12 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Apply(__local_var_5_6, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_6_7.UnsafePtr).V0), true}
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
__t12 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
}
end_branch_12:
return __t12
}))
goto end_branch_37
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3867462884) {
// TAST (Let): __local_var_2_13 shape=Other bindingType=Any
__local_var_2_13 := (*Constructor_Data_Argonaut_JCursor_JIndex)(v_0.UnsafePtr).V1
_ = __local_var_2_13
// TAST (Let): __local_var_3_14 shape=Other bindingType=Any
__local_var_3_14 := (*Constructor_Data_Argonaut_JCursor_JIndex)(v_0.UnsafePtr).V0
_ = __local_var_3_14
var Call_local_Data_Argonaut_JCursor_setArr__2416693400_4_15_9 func([]gopurs_runtime.Value, int64, gopurs_runtime.Value) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = func(xs_5_loop []gopurs_runtime.Value, i_prime__6_loop int64, v_prime__7_loop gopurs_runtime.Value) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
setArr__2416693400_4_15_9:
for {
if false { continue setArr__2416693400_4_15_9 }
var xs_5 []gopurs_runtime.Value = xs_5_loop
_ = xs_5
var i_prime__6 int64 = i_prime__6_loop
_ = i_prime__6
var v_prime__7 gopurs_runtime.Value = v_prime__7_loop
_ = v_prime__7
// TAST (Let): len_8_17 shape=Other bindingType=Int
len_8_17 := gopurs_runtime.Int(int64(len(xs_5))).IntVal
_ = len_8_17
var __t21 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
if (i_prime__6) < (int64(0)) {
__t21 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_21
} else {

}
}
{
var __t20 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
if (i_prime__6) >= (len_8_17) {
xs_5_loop = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.Array(xs_5), Call_Data_Unfoldable_replicate__3168486984(gopurs_runtime.IntAdd(gopurs_runtime.IntSub(i_prime__6, len_8_17), int64(1)), Get_Data_Argonaut_Core_jsonNull())))
i_prime__6_loop = i_prime__6
v_prime__7_loop = v_prime__7
continue setArr__2416693400_4_15_9
__t20 = func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_20
} else {

}
}
{
// TAST (Let): __local_var_9_18 shape=UncurriedApp(Var) bindingType=Any
__local_var_9_18 := gopurs_runtime.UncurriedApp5(Get_Data_Array__updateAt(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))}, gopurs_runtime.Int(i_prime__6), v_prime__7, gopurs_runtime.Array(xs_5))
_ = __local_var_9_18
var __t19 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
if (__local_var_9_18.Type == 9 && __local_var_9_18.IntVal == 930809136 && __local_var_9_18.UnsafePtr != nil) {
__t19 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{Data_Argonaut_Core_FromArray_nativeWorker((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_9_18.UnsafePtr).V0), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_19
} else {

}
}
{
__t19 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
}
end_branch_19:
__t20 = __t19
}
end_branch_20:
__t21 = __t20
}
end_branch_21:
return __t21
}
}
_ = Call_local_Data_Argonaut_JCursor_setArr__2416693400_4_15_9
var __t23 gopurs_runtime.Value
{
if (__local_var_2_13.Type == 9 && __local_var_2_13.IntVal == 1412326491) {
__t23 = Get_Data_Argonaut_Core_jsonNull()
goto end_branch_23
} else {

}
}
{
if (__local_var_2_13.Type == 9 && __local_var_2_13.IntVal == 1663436664) {
__t23 = Get_Data_Argonaut_Core_jsonEmptyObject()
goto end_branch_23
} else {

}
}
{
if (__local_var_2_13.Type == 9 && __local_var_2_13.IntVal == 3867462884) {
__t23 = Get_Data_Argonaut_Core_jsonEmptyArray()
goto end_branch_23
} else {

}
}
{
__t23 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_23:
// TAST (Let): __local_var_5_22 shape=App(Var) bindingType=Any
__local_var_5_22 := gopurs_runtime.Apply(Call_Data_Argonaut_JCursor_cursorSet(__local_var_2_13, v1_1), __t23)
_ = __local_var_5_22
var __t25 gopurs_runtime.Value
{
if (__local_var_5_22.Type == 9 && __local_var_5_22.IntVal == 930809136 && __local_var_5_22.UnsafePtr != nil) {
__t25 = gopurs_runtime.UncurriedApp5(Get_Data_Array__updateAt(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))}, gopurs_runtime.Int(__local_var_3_14), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_5_22.UnsafePtr).V0, Call_Data_Unfoldable_replicate__3168486984(gopurs_runtime.IntAdd(__local_var_3_14, int64(1)), Get_Data_Argonaut_Core_jsonNull()))
goto end_branch_25
} else {

}
}
{
if (__local_var_5_22.Type == 9 && __local_var_5_22.IntVal == 930809136 && __local_var_5_22.UnsafePtr == nil) {
__t25 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))}
goto end_branch_25
} else {

}
}
{
__t25 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] { panic("Failed pattern match") }())}
}
end_branch_25:
// TAST (Let): __local_var_6_24 shape=Branch(UncurriedApp(Var), Other, def=Other) bindingType=(ADT ["Data","Maybe","Maybe"] [(Array (ADT ["Data","Argonaut","Core","Json"] []))])
__local_var_6_24 := __t25
_ = __local_var_6_24
var __t26 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
if (__local_var_6_24.Type == 9 && __local_var_6_24.IntVal == 930809136 && __local_var_6_24.UnsafePtr != nil) {
__t26 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{Data_Argonaut_Core_FromArray_nativeWorker((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_6_24.UnsafePtr).V0), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_26
} else {

}
}
{
__t26 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
}
end_branch_26:
__t37 = gopurs_runtime.Apply2(Get_Data_Argonaut_Core_caseJsonArray(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__t26)}, gopurs_runtime.Func(func(a_5 gopurs_runtime.Value) gopurs_runtime.Value {
var __t29 gopurs_runtime.Value
{
if (__local_var_2_13.Type == 9 && __local_var_2_13.IntVal == 1412326491) {
__t29 = Get_Data_Argonaut_Core_jsonNull()
goto end_branch_29
} else {

}
}
{
if (__local_var_2_13.Type == 9 && __local_var_2_13.IntVal == 1663436664) {
__t29 = Get_Data_Argonaut_Core_jsonEmptyObject()
goto end_branch_29
} else {

}
}
{
if (__local_var_2_13.Type == 9 && __local_var_2_13.IntVal == 3867462884) {
__t29 = Get_Data_Argonaut_Core_jsonEmptyArray()
goto end_branch_29
} else {

}
}
{
__t29 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_29:
// TAST (Let): __local_var_6_28 shape=Branch(Var, Var, Var, def=Other) bindingType=Any
__local_var_6_28 := __t29
_ = __local_var_6_28
arrayIndex_arg_31 := Get_Data_Maybe_Just()
_ = arrayIndex_arg_31
arrayIndex_arg_32 := gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
_ = arrayIndex_arg_32
arrayIndex_arg_33 := a_5
_ = arrayIndex_arg_33
arrayIndex_arg_34 := __local_var_3_14
_ = arrayIndex_arg_34
// TAST (Let): __local_var_7_30 shape=UncurriedApp(Var) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Argonaut","Core","Json"] [])])
__local_var_7_30 := func() gopurs_runtime.Value {
arrayIndex_value := arrayIndex_arg_33
_ = arrayIndex_value
if ((arrayIndex_arg_34) >= (0)) && ((arrayIndex_arg_34) < (int64(gopurs_runtime.ArrayLength(arrayIndex_value)))) {
return gopurs_runtime.Apply(arrayIndex_arg_31, gopurs_runtime.ArrayAccess(arrayIndex_value, int(arrayIndex_arg_34)))
} else {

}
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(arrayIndex_arg_32)}
}()
_ = __local_var_7_30
var __t35 gopurs_runtime.Value
{
if (__local_var_7_30.Type == 9 && __local_var_7_30.IntVal == 930809136 && __local_var_7_30.UnsafePtr == nil) {
__t35 = __local_var_6_28
goto end_branch_35
} else {

}
}
{
if (__local_var_7_30.Type == 9 && __local_var_7_30.IntVal == 930809136 && __local_var_7_30.UnsafePtr != nil) {
__t35 = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_7_30.UnsafePtr).V0
goto end_branch_35
} else {

}
}
{
__t35 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_35:
// TAST (Let): __local_var_6_27 shape=App(Var) bindingType=Any
__local_var_6_27 := gopurs_runtime.Apply(Call_Data_Argonaut_JCursor_cursorSet(__local_var_2_13, v1_1), __t35)
_ = __local_var_6_27
var __t36 gopurs_runtime.Value
{
if (__local_var_6_27.Type == 9 && __local_var_6_27.IntVal == 930809136 && __local_var_6_27.UnsafePtr != nil) {
__t36 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Call_local_Data_Argonaut_JCursor_setArr__2416693400_4_15_9(gopurs_runtime.ArrayValues(a_5), __local_var_3_14, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_6_27.UnsafePtr).V0))}
goto end_branch_36
} else {

}
}
{
if (__local_var_6_27.Type == 9 && __local_var_6_27.IntVal == 930809136 && __local_var_6_27.UnsafePtr == nil) {
__t36 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_36
} else {

}
}
{
__t36 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_36:
return __t36
}))
goto end_branch_37
} else {

}
}
{
__t37 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_37:
return __t37
}
}

func Call_Data_Argonaut_JCursor_fromPrims(lst_0 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]) struct{V0 gopurs_runtime.Value; V1 bool} {
var Call_local_Data_Argonaut_JCursor_go__go_1_0_11 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value = func(b_2_loop gopurs_runtime.Value, v_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
go__go_1_0_11:
for {
if false { continue go__go_1_0_11 }
var b_2 gopurs_runtime.Value = b_2_loop
_ = b_2
var v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_3_loop
_ = v_3
var __t2 gopurs_runtime.Value
{
if (v_3 == nil) {
__t2 = b_2
goto end_branch_2
} else {

}
}
{
if (v_3 != nil) {
var __t1 gopurs_runtime.Value
{
if (b_2.Type == 9 && b_2.IntVal == 930809136 && b_2.UnsafePtr != nil) {
__t1 = gopurs_runtime.Apply(Call_Data_Argonaut_JCursor_cursorSet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_3).V0.UnsafePtr).V0, gopurs_runtime.Apply4((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_3).V0.UnsafePtr).V1, gopurs_runtime.Apply(Get_Data_Function_const__1740749855(), Get_Data_Argonaut_Core_jsonNull()), Get_Data_Argonaut_Core_fromBoolean(), Get_Data_Argonaut_Core_fromNumber(), Get_Data_Argonaut_Core_fromString())), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(b_2.UnsafePtr).V0)
goto end_branch_1
} else {

}
}
{
if (b_2.Type == 9 && b_2.IntVal == 930809136 && b_2.UnsafePtr == nil) {
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))}
goto end_branch_1
} else {

}
}
{
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] { panic("Failed pattern match") }())}
}
end_branch_1:
b_2_loop = __t1
v_3_loop = (v_3).V1
continue go__go_1_0_11
__t2 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_2
} else {

}
}
{
__t2 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
}
}
_ = Call_local_Data_Argonaut_JCursor_go__go_1_0_11
// TAST (Let): __local_var_2_3 shape=App(Var) bindingType=Any
__local_var_2_3 := gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Argonaut_JCursor_inferEmpty(), Get_Data_Tuple_fst())
_ = __local_var_2_3
var __t4 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
{
if (lst_0 == nil) {
__t4 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_4
} else {

}
}
{
if (lst_0 != nil) {
__t4 = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Apply(__local_var_2_3, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((lst_0).V0)}), true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
goto end_branch_4
} else {

}
}
{
__t4 = func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_4:
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := Call_local_Data_Argonaut_JCursor_go__go_1_0_11(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__t4)}, Rebox_Data_Argonaut_JCursor_3266529732_849153993(lst_0))
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}

func Call_Data_Argonaut_JCursor_cursorGet(v_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
cursorGet:
for {
if false { continue cursorGet }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var __t5 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 1412326491) {
__t5 = Get_Data_Maybe_Just()
goto end_branch_5
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1663436664) {
__t5 = gopurs_runtime.Apply2(Get_Data_Argonaut_Core_caseJsonObject(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, gopurs_runtime.Apply2(Get_Control_Bind_composeKleisliFlipped__1094635659(), Call_Data_Argonaut_JCursor_cursorGet((*Constructor_Data_Argonaut_JCursor_JField)(v_0.UnsafePtr).V1), gopurs_runtime.Apply(Get_Foreign_Object_lookup__2791897758(), gopurs_runtime.Str((*Constructor_Data_Argonaut_JCursor_JField)(v_0.UnsafePtr).V0))))
goto end_branch_5
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3867462884) {
// TAST (Let): __local_var_1_0 shape=Other bindingType=Any
__local_var_1_0 := (*Constructor_Data_Argonaut_JCursor_JIndex)(v_0.UnsafePtr).V0
_ = __local_var_1_0
__t5 = gopurs_runtime.Apply2(Get_Data_Argonaut_Core_caseJsonArray(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, gopurs_runtime.Apply2(Get_Control_Bind_composeKleisliFlipped__799959083(), Call_Data_Argonaut_JCursor_cursorGet((*Constructor_Data_Argonaut_JCursor_JIndex)(v_0.UnsafePtr).V1), gopurs_runtime.Func(func(v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
arrayIndex_arg_1 := Get_Data_Maybe_Just()
_ = arrayIndex_arg_1
arrayIndex_arg_2 := gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())
_ = arrayIndex_arg_2
arrayIndex_arg_3 := v1_2
_ = arrayIndex_arg_3
arrayIndex_arg_4 := __local_var_1_0
_ = arrayIndex_arg_4
return func() gopurs_runtime.Value {
arrayIndex_value := arrayIndex_arg_3
_ = arrayIndex_value
if ((arrayIndex_arg_4) >= (0)) && ((arrayIndex_arg_4) < (int64(gopurs_runtime.ArrayLength(arrayIndex_value)))) {
return gopurs_runtime.Apply(arrayIndex_arg_1, gopurs_runtime.ArrayAccess(arrayIndex_value, int(arrayIndex_arg_4)))
} else {

}
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(arrayIndex_arg_2)}
}()
})))
goto end_branch_5
} else {

}
}
{
__t5 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_5:
return __t5
}
}

func Rebox_Data_Argonaut_JCursor_132451362_2738507278(in *Constructor_Data_Unfoldable_Unfoldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Unfoldable_Unfoldable[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Unfoldable_Unfoldable[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_JCursor_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil { return nil }
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_JCursor_1680800814_1022383170(in *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) *Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_JCursor_1728839155_138441832(in *Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Int(in.V0)
		out.V1 = in.V1
	return out
}

func Rebox_Data_Argonaut_JCursor_2738507278_132451362(in *Constructor_Data_Unfoldable_Unfoldable[gopurs_runtime.Value]) *Constructor_Data_Unfoldable_Unfoldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Data_Unfoldable_Unfoldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_JCursor_2748095225_2183599445(in *Constructor_Control_Bind_Bind[gopurs_runtime.Value]) *Constructor_Control_Bind_Bind[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Control_Bind_Bind[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_JCursor_2766682879_849153993(in *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Argonaut_JCursor_1728839155_138441832(in.V0))}
		out.V1 = Rebox_Data_Argonaut_JCursor_2766682879_849153993(in.V1)
	return out
}

func Rebox_Data_Argonaut_JCursor_2812149806_3689823567(in *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) *Constructor_Data_Functor_Functor[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Data_Functor_Functor[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_JCursor_3266529732_849153993(in *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(in.V0)}
		out.V1 = Rebox_Data_Argonaut_JCursor_3266529732_849153993(in.V1)
	return out
}

func Rebox_Data_Argonaut_JCursor_3704040722_849153993(in *Constructor_Data_List_Types_Cons[int64]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Int(in.V0)
		out.V1 = Rebox_Data_Argonaut_JCursor_3704040722_849153993(in.V1)
	return out
}

func Rebox_Data_Argonaut_JCursor_4177771502_2406510097(in *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) *Constructor_Data_Ord_Ord[string] {
	if in == nil { return nil }
	return (*Constructor_Data_Ord_Ord[string])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_JCursor_4177771502_3308271157(in *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) *Constructor_Data_Ord_Ord[int64] {
	if in == nil { return nil }
	return (*Constructor_Data_Ord_Ord[int64])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_JCursor_849153993_3266529732(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{}
		out.V0 = gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0)
		out.V1 = Rebox_Data_Argonaut_JCursor_849153993_3266529732(in.V1)
	return out
}

func Rebox_Data_Argonaut_JCursor_849153993_3704040722(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[int64] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[int64]{}
		out.V0 = in.V0.IntVal
		out.V1 = Rebox_Data_Argonaut_JCursor_849153993_3704040722(in.V1)
	return out
}


