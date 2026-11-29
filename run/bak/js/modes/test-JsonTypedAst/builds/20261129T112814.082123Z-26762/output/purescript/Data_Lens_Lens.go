package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Lens_Lens_identity gopurs_runtime.Value
var once_Data_Lens_Lens_identity sync.Once
func Get_Data_Lens_Lens_identity() gopurs_runtime.Value {
	once_Data_Lens_Lens_identity.Do(func() {
		cache_Data_Lens_Lens_identity = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_identity(x_0_box)
})
	})
	return cache_Data_Lens_Lens_identity
}

var cache_Data_Lens_Lens_identity1 gopurs_runtime.Value
var once_Data_Lens_Lens_identity1 sync.Once
func Get_Data_Lens_Lens_identity1() gopurs_runtime.Value {
	once_Data_Lens_Lens_identity1.Do(func() {
		cache_Data_Lens_Lens_identity1 = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Lens_Lens_identity1(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](x_0_box))
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
})
	})
	return cache_Data_Lens_Lens_identity1
}

var cache_Data_Lens_Lens_lift2 gopurs_runtime.Value
var once_Data_Lens_Lens_lift2 sync.Once
func Get_Data_Lens_Lens_lift2() gopurs_runtime.Value {
	once_Data_Lens_Lens_lift2.Do(func() {
		cache_Data_Lens_Lens_lift2 = gopurs_runtime.Func4(func(f_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value, x_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Lens_Lens_lift2(f_0_box, a_1_box, b_2_box, x_3_box)
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
})
	})
	return cache_Data_Lens_Lens_lift2
}

var cache_Data_Lens_Lens_un gopurs_runtime.Value
var once_Data_Lens_Lens_un sync.Once
func Get_Data_Lens_Lens_un() gopurs_runtime.Value {
	once_Data_Lens_Lens_un.Do(func() {
		cache_Data_Lens_Lens_un = gopurs_runtime.Apply(Get_Data_Newtype_un(), gopurs_runtime.Value{})
	})
	return cache_Data_Lens_Lens_un
}

var cache_Data_Lens_Lens_withLens gopurs_runtime.Value
var once_Data_Lens_Lens_withLens sync.Once
func Get_Data_Lens_Lens_withLens() gopurs_runtime.Value {
	once_Data_Lens_Lens_withLens.Do(func() {
		cache_Data_Lens_Lens_withLens = gopurs_runtime.Func2(func(l_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_withLens(l_0_box, f_1_box)
})
	})
	return cache_Data_Lens_Lens_withLens
}

var cache_Data_Lens_Lens_withIndexedLens gopurs_runtime.Value
var once_Data_Lens_Lens_withIndexedLens sync.Once
func Get_Data_Lens_Lens_withIndexedLens() gopurs_runtime.Value {
	once_Data_Lens_Lens_withIndexedLens.Do(func() {
		cache_Data_Lens_Lens_withIndexedLens = gopurs_runtime.Func2(func(l_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_withIndexedLens(l_0_box, f_1_box)
})
	})
	return cache_Data_Lens_Lens_withIndexedLens
}

var cache_Data_Lens_Lens_lensStore gopurs_runtime.Value
var once_Data_Lens_Lens_lensStore sync.Once
func Get_Data_Lens_Lens_lensStore() gopurs_runtime.Value {
	once_Data_Lens_Lens_lensStore.Do(func() {
		cache_Data_Lens_Lens_lensStore = gopurs_runtime.Func(func(l_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_lensStore(l_0_box)
})
	})
	return cache_Data_Lens_Lens_lensStore
}

var cache_Data_Lens_Lens_lens_prime_ gopurs_runtime.Value
var once_Data_Lens_Lens_lens_prime_ sync.Once
func Get_Data_Lens_Lens_lens_prime_() gopurs_runtime.Value {
	once_Data_Lens_Lens_lens_prime_.Do(func() {
		cache_Data_Lens_Lens_lens_prime_ = gopurs_runtime.Func3(func(to_0_box gopurs_runtime.Value, dictStrong_1_box gopurs_runtime.Value, pab_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_lens_prime_(to_0_box, dictStrong_1_box, pab_2_box)
})
	})
	return cache_Data_Lens_Lens_lens_prime_
}

var cache_Data_Lens_Lens_lens gopurs_runtime.Value
var once_Data_Lens_Lens_lens sync.Once
func Get_Data_Lens_Lens_lens() gopurs_runtime.Value {
	once_Data_Lens_Lens_lens.Do(func() {
		cache_Data_Lens_Lens_lens = gopurs_runtime.Func4(func(get_0_box gopurs_runtime.Value, set_1_box gopurs_runtime.Value, dictStrong_2_box gopurs_runtime.Value, pab_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_lens(get_0_box, set_1_box, dictStrong_2_box, pab_3_box)
})
	})
	return cache_Data_Lens_Lens_lens
}

var cache_Data_Lens_Lens_ilens_prime_ gopurs_runtime.Value
var once_Data_Lens_Lens_ilens_prime_ sync.Once
func Get_Data_Lens_Lens_ilens_prime_() gopurs_runtime.Value {
	once_Data_Lens_Lens_ilens_prime_.Do(func() {
		cache_Data_Lens_Lens_ilens_prime_ = gopurs_runtime.Func3(func(to_0_box gopurs_runtime.Value, dictStrong_1_box gopurs_runtime.Value, pab_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_ilens_prime_(to_0_box, dictStrong_1_box, pab_2_box)
})
	})
	return cache_Data_Lens_Lens_ilens_prime_
}

var cache_Data_Lens_Lens_ilens gopurs_runtime.Value
var once_Data_Lens_Lens_ilens sync.Once
func Get_Data_Lens_Lens_ilens() gopurs_runtime.Value {
	once_Data_Lens_Lens_ilens.Do(func() {
		cache_Data_Lens_Lens_ilens = gopurs_runtime.Func3(func(get_0_box gopurs_runtime.Value, set_1_box gopurs_runtime.Value, dictStrong_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_ilens(get_0_box, set_1_box, dictStrong_2_box)
})
	})
	return cache_Data_Lens_Lens_ilens
}

var cache_Data_Lens_Lens_cloneLens gopurs_runtime.Value
var once_Data_Lens_Lens_cloneLens sync.Once
func Get_Data_Lens_Lens_cloneLens() gopurs_runtime.Value {
	once_Data_Lens_Lens_cloneLens.Do(func() {
		cache_Data_Lens_Lens_cloneLens = gopurs_runtime.Func2(func(l_0_box gopurs_runtime.Value, dictStrong_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_cloneLens(l_0_box, dictStrong_1_box)
})
	})
	return cache_Data_Lens_Lens_cloneLens
}

var cache_Data_Lens_Lens_cloneIndexedLens gopurs_runtime.Value
var once_Data_Lens_Lens_cloneIndexedLens sync.Once
func Get_Data_Lens_Lens_cloneIndexedLens() gopurs_runtime.Value {
	once_Data_Lens_Lens_cloneIndexedLens.Do(func() {
		cache_Data_Lens_Lens_cloneIndexedLens = gopurs_runtime.Func2(func(l_0_box gopurs_runtime.Value, dictStrong_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Lens_cloneIndexedLens(l_0_box, dictStrong_1_box)
})
	})
	return cache_Data_Lens_Lens_cloneIndexedLens
}

func Call_Data_Lens_Lens_identity(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Lens_Lens_identity1(x_0 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value} {
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(x_0)}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{V0: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1}
			}()
}

func Call_Data_Lens_Lens_lift2(f_0 gopurs_runtime.Value, a_1 gopurs_runtime.Value, b_2 gopurs_runtime.Value, x_3 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value} {
return func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value} {
				_v := gopurs_runtime.Apply2(f_0, gopurs_runtime.Apply(a_1, x_3), gopurs_runtime.Apply(b_2, x_3))
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{V0: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1}
			}()
}

func Call_Data_Lens_Lens_withLens(l_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_2_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Shop","Shop"] [(TypeVar a$scope7), (TypeVar b$scope8), (TypeVar s$scope5), (TypeVar t$scope6)])
v_2_0 := gopurs_runtime.Apply(l_0, gopurs_runtime.Value{Type: 9, IntVal: 2807059753, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
}), gopurs_runtime.Func2(func(v1_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
return b_3
})}))})
_ = v_2_0
return gopurs_runtime.Apply2(f_1, (*Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0, (*Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V1)
}

func Call_Data_Lens_Lens_withIndexedLens(l_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_2_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Shop","Shop"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar i$scope21), (TypeVar a$scope24)]), (TypeVar b$scope25), (TypeVar s$scope22), (TypeVar t$scope23)])
v_2_0 := gopurs_runtime.Apply(l_0, gopurs_runtime.Value{Type: 9, IntVal: 2807059753, UnsafePtr: unsafe.Pointer(Rebox_Data_Lens_Lens_654886779_2083234459((&Constructor_Data_Lens_Internal_Shop_Shop[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value], gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value], gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
}), gopurs_runtime.Func2(func(v1_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
return b_3
})})))})
_ = v_2_0
return gopurs_runtime.Apply2(f_1, (*Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0, (*Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V1)
}

func Call_Data_Lens_Lens_lensStore(l_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_1_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Shop","Shop"] [(TypeVar a$scope7), (TypeVar b$scope8), (TypeVar s$scope40), (TypeVar t$scope6)])
v_1_0 := gopurs_runtime.Apply(l_0, gopurs_runtime.Value{Type: 9, IntVal: 2807059753, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_1
}), gopurs_runtime.Func2(func(v1_1 gopurs_runtime.Value, b_2 gopurs_runtime.Value) gopurs_runtime.Value {
return b_2
})}))})
_ = v_1_0
return gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Apply((*Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V0, x_2), gopurs_runtime.Apply((*Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_1_0.UnsafePtr).V1, x_2)}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
})
}

func Call_Data_Lens_Lens_lens_prime_(to_0 gopurs_runtime.Value, dictStrong_1 gopurs_runtime.Value, pab_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictStrong_1, "Profunctor0"), gopurs_runtime.Value{}), "dimap"), to_0, gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_3.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_3.UnsafePtr).V0)
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictStrong_1, "first"), pab_2))
}

func Call_Data_Lens_Lens_lens(get_0 gopurs_runtime.Value, set_1 gopurs_runtime.Value, dictStrong_2 gopurs_runtime.Value, pab_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictStrong_2, "Profunctor0"), gopurs_runtime.Value{}), "dimap"), gopurs_runtime.Func(func(s_4 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Apply(get_0, s_4), gopurs_runtime.Func(func(b_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(set_1, s_4, b_5)
})}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V0)
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictStrong_2, "first"), pab_3))
}

func Call_Data_Lens_Lens_ilens_prime_(to_0 gopurs_runtime.Value, dictStrong_1 gopurs_runtime.Value, pab_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictStrong_1, "Profunctor0"), gopurs_runtime.Value{}), "dimap"), to_0, gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_3.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_3.UnsafePtr).V0)
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictStrong_1, "first"), gopurs_runtime.Apply(Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{})), pab_2)))
}

func Call_Data_Lens_Lens_ilens(get_0 gopurs_runtime.Value, set_1 gopurs_runtime.Value, dictStrong_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Data_Lens_Lens_ilens_prime_(), gopurs_runtime.Func(func(s_3 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Apply(get_0, s_3), gopurs_runtime.Func(func(b_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(set_1, s_3, b_4)
})}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}), dictStrong_2)
}

func Call_Data_Lens_Lens_cloneLens(l_0 gopurs_runtime.Value, dictStrong_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_2_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Shop","Shop"] [(TypeVar a$scope7), (TypeVar b$scope8), (TypeVar s$scope103), (TypeVar t$scope6)])
v_2_0 := gopurs_runtime.Apply(l_0, gopurs_runtime.Value{Type: 9, IntVal: 2807059753, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
}), gopurs_runtime.Func2(func(v1_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
return b_3
})}))})
_ = v_2_0
return gopurs_runtime.Func(func(p_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.Func2(func(dictStrong_4 gopurs_runtime.Value, pab_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictStrong_4, "Profunctor0"), gopurs_runtime.Value{}), "dimap"), gopurs_runtime.Func(func(s_6 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.Apply((*Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0, s_6), gopurs_runtime.Func(func(b_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2((*Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V1, s_6, b_7)
})}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}), gopurs_runtime.Func(func(v_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_6.UnsafePtr).V0)
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictStrong_4, "first"), pab_5))
}), dictStrong_1, p_3)
})
}

func Call_Data_Lens_Lens_cloneIndexedLens(l_0 gopurs_runtime.Value, dictStrong_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_2_0 shape=App(Other) bindingType=(ADT ["Data","Lens","Internal","Shop","Shop"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar i$scope114), (TypeVar a$scope24)]), (TypeVar b$scope25), (TypeVar s$scope22), (TypeVar t$scope23)])
v_2_0 := gopurs_runtime.Apply(l_0, gopurs_runtime.Value{Type: 9, IntVal: 2807059753, UnsafePtr: unsafe.Pointer(Rebox_Data_Lens_Lens_654886779_2083234459((&Constructor_Data_Lens_Internal_Shop_Shop[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value], gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value], gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
}), gopurs_runtime.Func2(func(v1_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
return b_3
})})))})
_ = v_2_0
// TAST (Let): __local_var_3_1 shape=Other bindingType=(Func [(TypeVar s$scope22)] (ADT ["Data","Tuple","Tuple"] [(TypeVar i$scope114), (TypeVar a$scope24)]))
__local_var_3_1 := (*Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0
_ = __local_var_3_1
// TAST (Let): __local_var_4_2 shape=Other bindingType=(Func [(TypeVar s$scope22), (TypeVar b$scope25)] (TypeVar t$scope23))
__local_var_4_2 := (*Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V1
_ = __local_var_4_2
return gopurs_runtime.Func(func(p_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_Data_Lens_Lens_ilens(__local_var_3_1, __local_var_4_2, dictStrong_1), p_5)
})
}

func Rebox_Data_Lens_Lens_654886779_2083234459(in *Constructor_Data_Lens_Internal_Shop_Shop[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value], gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value], gopurs_runtime.Value]) *Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Lens_Internal_Shop_Shop[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}


