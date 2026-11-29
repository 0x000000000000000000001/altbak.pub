package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Lens_Internal_Bazaar_bitraverse gopurs_runtime.Value
var once_Data_Lens_Internal_Bazaar_bitraverse sync.Once
func Get_Data_Lens_Internal_Bazaar_bitraverse() gopurs_runtime.Value {
	once_Data_Lens_Internal_Bazaar_bitraverse.Do(func() {
		cache_Data_Lens_Internal_Bazaar_bitraverse = gopurs_runtime.CoerceToStruct[Constructor_Data_Bitraversable_Bitraversable[gopurs_runtime.Value]](Get_Data_Bitraversable_bitraversableEither()).V3
	})
	return cache_Data_Lens_Internal_Bazaar_bitraverse
}

var cache_Data_Lens_Internal_Bazaar_traverse gopurs_runtime.Value
var once_Data_Lens_Internal_Bazaar_traverse sync.Once
func Get_Data_Lens_Internal_Bazaar_traverse() gopurs_runtime.Value {
	once_Data_Lens_Internal_Bazaar_traverse.Do(func() {
		cache_Data_Lens_Internal_Bazaar_traverse = gopurs_runtime.RecordGet(Get_Data_Traversable_traversableEither(), "traverse")
	})
	return cache_Data_Lens_Internal_Bazaar_traverse
}

var cache_Data_Lens_Internal_Bazaar_Bazaar gopurs_runtime.Value
var once_Data_Lens_Internal_Bazaar_Bazaar sync.Once
func Get_Data_Lens_Internal_Bazaar_Bazaar() gopurs_runtime.Value {
	once_Data_Lens_Internal_Bazaar_Bazaar.Do(func() {
		cache_Data_Lens_Internal_Bazaar_Bazaar = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Internal_Bazaar_Bazaar(x_0_box)
})
	})
	return cache_Data_Lens_Internal_Bazaar_Bazaar
}

var cache_Data_Lens_Internal_Bazaar_runBazaar gopurs_runtime.Value
var once_Data_Lens_Internal_Bazaar_runBazaar sync.Once
func Get_Data_Lens_Internal_Bazaar_runBazaar() gopurs_runtime.Value {
	once_Data_Lens_Internal_Bazaar_runBazaar.Do(func() {
		cache_Data_Lens_Internal_Bazaar_runBazaar = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, dictApplicative_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Lens_Internal_Bazaar_runBazaar(v_0_box, dictApplicative_1_box)
})
	})
	return cache_Data_Lens_Internal_Bazaar_runBazaar
}

var cache_Data_Lens_Internal_Bazaar_profunctorBazaar gopurs_runtime.Value
var once_Data_Lens_Internal_Bazaar_profunctorBazaar sync.Once
func Get_Data_Lens_Internal_Bazaar_profunctorBazaar() gopurs_runtime.Value {
	once_Data_Lens_Internal_Bazaar_profunctorBazaar.Do(func() {
		cache_Data_Lens_Internal_Bazaar_profunctorBazaar = gopurs_runtime.Value{Type: 9, IntVal: 2367018778, UnsafePtr: unsafe.Pointer((&Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]{1, gopurs_runtime.Func4(func(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, v_2 gopurs_runtime.Value, dictApplicative_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): b1_4_0 shape=App(Other) bindingType=(Func [(TypeApp (TypeVar p$scope79) [(TypeVar a$scope80), (TypeApp (TypeVar f$scope98) [(TypeVar b$scope81)])]), (TypeVar b$scope88)] (TypeApp (TypeVar f$scope98) [(TypeVar c$scope89)]))
b1_4_0 := gopurs_runtime.Apply(v_2, dictApplicative_3)
_ = b1_4_0
return gopurs_runtime.Func2(func(pafb_5 gopurs_runtime.Value, s_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_3, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), g_1, gopurs_runtime.Apply2(b1_4_0, pafb_5, gopurs_runtime.Apply(f_0, s_6)))
})
})}))}
	})
	return cache_Data_Lens_Internal_Bazaar_profunctorBazaar
}

var cache_Data_Lens_Internal_Bazaar_strongBazaar gopurs_runtime.Value
var once_Data_Lens_Internal_Bazaar_strongBazaar sync.Once
func Get_Data_Lens_Internal_Bazaar_strongBazaar() gopurs_runtime.Value {
	once_Data_Lens_Internal_Bazaar_strongBazaar.Do(func() {
		cache_Data_Lens_Internal_Bazaar_strongBazaar = gopurs_runtime.Value{Type: 9, IntVal: 1323482783, UnsafePtr: unsafe.Pointer((&Constructor_Data_Profunctor_Strong_Strong[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Lens_Internal_Bazaar_profunctorBazaar()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Lens_Internal_Bazaar_profunctorBazaar()
}), gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, dictApplicative_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): b1_2_0 shape=App(Other) bindingType=(Func [(TypeApp (TypeVar p$scope27) [(TypeVar a$scope28), (TypeApp (TypeVar f$scope47) [(TypeVar b$scope29)])]), (TypeVar a$scope37)] (TypeApp (TypeVar f$scope47) [(TypeVar b$scope38)]))
b1_2_0 := gopurs_runtime.Apply(v_0, dictApplicative_1)
_ = b1_2_0
return gopurs_runtime.Func2(func(pafb_3 gopurs_runtime.Value, v1_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_1, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), gopurs_runtime.Func(func(a_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, a_5, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4.UnsafePtr).V1}))}
}), gopurs_runtime.Apply2(b1_2_0, pafb_3, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4.UnsafePtr).V0))
})
}), gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, dictApplicative_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): b1_2_1 shape=App(Other) bindingType=(Func [(TypeApp (TypeVar p$scope27) [(TypeVar a$scope28), (TypeApp (TypeVar f$scope60) [(TypeVar b$scope29)])]), (TypeVar b$scope51)] (TypeApp (TypeVar f$scope60) [(TypeVar c$scope52)]))
b1_2_1 := gopurs_runtime.Apply(v_0, dictApplicative_1)
_ = b1_2_1
return gopurs_runtime.Func2(func(pafb_3 gopurs_runtime.Value, v1_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_1, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), gopurs_runtime.Apply(Get_Data_Tuple_Tuple(), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4.UnsafePtr).V0), gopurs_runtime.Apply2(b1_2_1, pafb_3, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v1_4.UnsafePtr).V1))
})
})}))}
	})
	return cache_Data_Lens_Internal_Bazaar_strongBazaar
}

var cache_Data_Lens_Internal_Bazaar_choiceBazaar gopurs_runtime.Value
var once_Data_Lens_Internal_Bazaar_choiceBazaar sync.Once
func Get_Data_Lens_Internal_Bazaar_choiceBazaar() gopurs_runtime.Value {
	once_Data_Lens_Internal_Bazaar_choiceBazaar.Do(func() {
		cache_Data_Lens_Internal_Bazaar_choiceBazaar = gopurs_runtime.Value{Type: 9, IntVal: 3666633887, UnsafePtr: unsafe.Pointer((&Constructor_Data_Profunctor_Choice_Choice[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Lens_Internal_Bazaar_profunctorBazaar()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Lens_Internal_Bazaar_profunctorBazaar()
}), gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, dictApplicative_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): bitraverse1_2_0 shape=App(Other) bindingType=(Func [(Func [(TypeVar a$scope112)] (TypeApp (TypeVar f$scope122) [(TypeVar b$scope113)])), (Func [(TypeVar c$scope114)] (TypeApp (TypeVar f$scope122) [(TypeVar c$scope114)])), (ADT ["Data","Either","Either"] [(TypeVar a$scope112), (TypeVar c$scope114)])] (TypeApp (TypeVar f$scope122) [(ADT ["Data","Either","Either"] [(TypeVar b$scope113), (TypeVar c$scope114)])]))
bitraverse1_2_0 := gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Bitraversable_Bitraversable[gopurs_runtime.Value]](Get_Data_Bitraversable_bitraversableEither()).V3, dictApplicative_1)
_ = bitraverse1_2_0
// TAST (Let): b1_3_1 shape=App(Other) bindingType=(Func [(TypeApp (TypeVar p$scope102) [(TypeVar a$scope103), (TypeApp (TypeVar f$scope122) [(TypeVar b$scope104)])]), (TypeVar a$scope112)] (TypeApp (TypeVar f$scope122) [(TypeVar b$scope113)]))
b1_3_1 := gopurs_runtime.Apply(v_0, dictApplicative_1)
_ = b1_3_1
// TAST (Let): pure_4_2 shape=App(Var) bindingType=(Func [(TypeVar c$scope114)] (TypeApp (TypeVar f$scope122) [(TypeVar c$scope114)]))
pure_4_2 := Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_1))
_ = pure_4_2
return gopurs_runtime.Func2(func(pafb_5 gopurs_runtime.Value, e_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(bitraverse1_2_0, gopurs_runtime.Apply(b1_3_1, pafb_5), pure_4_2, e_6)
})
}), gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, dictApplicative_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): b1_2_3 shape=App(Other) bindingType=(Func [(TypeApp (TypeVar p$scope102) [(TypeVar a$scope103), (TypeApp (TypeVar f$scope133) [(TypeVar b$scope104)])]), (TypeVar b$scope124)] (TypeApp (TypeVar f$scope133) [(TypeVar c$scope125)]))
b1_2_3 := gopurs_runtime.Apply(v_0, dictApplicative_1)
_ = b1_2_3
return gopurs_runtime.Func2(func(pafb_3 gopurs_runtime.Value, e_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(Get_Data_Traversable_traversableEither(), "traverse"), dictApplicative_1, gopurs_runtime.Apply(b1_2_3, pafb_3), e_4)
})
})}))}
	})
	return cache_Data_Lens_Internal_Bazaar_choiceBazaar
}

var cache_Data_Lens_Internal_Bazaar_wanderBazaar gopurs_runtime.Value
var once_Data_Lens_Internal_Bazaar_wanderBazaar sync.Once
func Get_Data_Lens_Internal_Bazaar_wanderBazaar() gopurs_runtime.Value {
	once_Data_Lens_Internal_Bazaar_wanderBazaar.Do(func() {
		cache_Data_Lens_Internal_Bazaar_wanderBazaar = gopurs_runtime.Value{Type: 9, IntVal: 3064239113, UnsafePtr: unsafe.Pointer((&Constructor_Data_Lens_Internal_Wander_Wander[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Lens_Internal_Bazaar_choiceBazaar()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Lens_Internal_Bazaar_choiceBazaar()
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Lens_Internal_Bazaar_strongBazaar()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Lens_Internal_Bazaar_strongBazaar()
}), gopurs_runtime.Func3(func(w_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value, dictApplicative_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): w2_3_0 shape=App(Other) bindingType=(Func [(Func [(TypeVar a$scope14)] (TypeApp (TypeVar f$scope23) [(TypeVar b$scope15)])), (TypeVar s$scope12)] (TypeApp (TypeVar f$scope23) [(TypeVar t$scope13)]))
w2_3_0 := gopurs_runtime.Apply(w_0, dictApplicative_2)
_ = w2_3_0
// TAST (Let): f1_4_1 shape=App(Other) bindingType=(Func [(TypeApp (TypeVar p$scope3) [(TypeVar a$scope4), (TypeApp (TypeVar f$scope23) [(TypeVar b$scope5)])]), (TypeVar a$scope14)] (TypeApp (TypeVar f$scope23) [(TypeVar b$scope15)]))
f1_4_1 := gopurs_runtime.Apply(v_1, dictApplicative_2)
_ = f1_4_1
return gopurs_runtime.Func2(func(pafb_5 gopurs_runtime.Value, s_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(w2_3_0, gopurs_runtime.Apply(f1_4_1, pafb_5), s_6)
})
})}))}
	})
	return cache_Data_Lens_Internal_Bazaar_wanderBazaar
}

func Call_Data_Lens_Internal_Bazaar_Bazaar(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Lens_Internal_Bazaar_runBazaar(v_0 gopurs_runtime.Value, dictApplicative_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(v_0, dictApplicative_1)
}


