package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Monoid_Endo_go__append gopurs_runtime.Value
var once_Data_Monoid_Endo_go__append sync.Once
func Get_Data_Monoid_Endo_go__append() gopurs_runtime.Value {
	once_Data_Monoid_Endo_go__append.Do(func() {
		cache_Data_Monoid_Endo_go__append = Get_Data_Semigroup_append__1694605992()
	})
	return cache_Data_Monoid_Endo_go__append
}

var cache_Data_Monoid_Endo_Endo gopurs_runtime.Value
var once_Data_Monoid_Endo_Endo sync.Once
func Get_Data_Monoid_Endo_Endo() gopurs_runtime.Value {
	once_Data_Monoid_Endo_Endo.Do(func() {
		cache_Data_Monoid_Endo_Endo = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Monoid_Endo_Endo(x_0_box)
})
	})
	return cache_Data_Monoid_Endo_Endo
}

var cache_Data_Monoid_Endo_showEndo gopurs_runtime.Value
var once_Data_Monoid_Endo_showEndo sync.Once
func Get_Data_Monoid_Endo_showEndo() gopurs_runtime.Value {
	once_Data_Monoid_Endo_showEndo.Do(func() {
		cache_Data_Monoid_Endo_showEndo = gopurs_runtime.Func(func(dictShow_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Monoid_Endo_showEndo(dictShow_0_box)
})
	})
	return cache_Data_Monoid_Endo_showEndo
}

var cache_Data_Monoid_Endo_semigroupEndo gopurs_runtime.Value
var once_Data_Monoid_Endo_semigroupEndo sync.Once
func Get_Data_Monoid_Endo_semigroupEndo() gopurs_runtime.Value {
	once_Data_Monoid_Endo_semigroupEndo.Do(func() {
		cache_Data_Monoid_Endo_semigroupEndo = gopurs_runtime.Func(func(dictSemigroupoid_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Monoid_Endo_semigroupEndo(dictSemigroupoid_0_box)
})
	})
	return cache_Data_Monoid_Endo_semigroupEndo
}

var cache_Data_Monoid_Endo_ordEndo gopurs_runtime.Value
var once_Data_Monoid_Endo_ordEndo sync.Once
func Get_Data_Monoid_Endo_ordEndo() gopurs_runtime.Value {
	once_Data_Monoid_Endo_ordEndo.Do(func() {
		cache_Data_Monoid_Endo_ordEndo = gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Monoid_Endo_ordEndo(dictOrd_0_box)
})
	})
	return cache_Data_Monoid_Endo_ordEndo
}

var cache_Data_Monoid_Endo_monoidEndo gopurs_runtime.Value
var once_Data_Monoid_Endo_monoidEndo sync.Once
func Get_Data_Monoid_Endo_monoidEndo() gopurs_runtime.Value {
	once_Data_Monoid_Endo_monoidEndo.Do(func() {
		cache_Data_Monoid_Endo_monoidEndo = gopurs_runtime.Func(func(dictCategory_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Monoid_Endo_monoidEndo(dictCategory_0_box)
})
	})
	return cache_Data_Monoid_Endo_monoidEndo
}

var cache_Data_Monoid_Endo_eqEndo gopurs_runtime.Value
var once_Data_Monoid_Endo_eqEndo sync.Once
func Get_Data_Monoid_Endo_eqEndo() gopurs_runtime.Value {
	once_Data_Monoid_Endo_eqEndo.Do(func() {
		cache_Data_Monoid_Endo_eqEndo = gopurs_runtime.Func(func(dictEq_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Monoid_Endo_eqEndo(dictEq_0_box)
})
	})
	return cache_Data_Monoid_Endo_eqEndo
}

var cache_Data_Monoid_Endo_boundedEndo gopurs_runtime.Value
var once_Data_Monoid_Endo_boundedEndo sync.Once
func Get_Data_Monoid_Endo_boundedEndo() gopurs_runtime.Value {
	once_Data_Monoid_Endo_boundedEndo.Do(func() {
		cache_Data_Monoid_Endo_boundedEndo = gopurs_runtime.Func(func(dictBounded_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Monoid_Endo_boundedEndo(dictBounded_0_box)
})
	})
	return cache_Data_Monoid_Endo_boundedEndo
}

func Call_Data_Monoid_Endo_Endo(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Monoid_Endo_showEndo(dictShow_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString("(Endo ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictShow_0, "show"), v_1).StrVal()), ")"))
})}))}
}

func Call_Data_Monoid_Endo_semigroupEndo(dictSemigroupoid_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): compose_1_0 shape=App(Var) bindingType=(Func [(TypeApp (TypeVar c$scope7) [(TypeVar a$scope8), (TypeVar a$scope8)]), (TypeApp (TypeVar c$scope7) [(TypeVar a$scope8), (TypeVar a$scope8)])] (TypeApp (TypeVar c$scope7) [(TypeVar a$scope8), (TypeVar a$scope8)]))
compose_1_0 := Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](dictSemigroupoid_0))
_ = compose_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer((&Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(v_2 gopurs_runtime.Value, v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(compose_1_0, v_2, v1_3)
})}))}
}

func Call_Data_Monoid_Endo_ordEndo(dictOrd_0 gopurs_runtime.Value) gopurs_runtime.Value {
return dictOrd_0
}

func Call_Data_Monoid_Endo_monoidEndo(dictCategory_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): semigroupEndo1_1_0 shape=App(Var) bindingType=(ADT ["Data","Semigroup","Semigroup"] [(TypeApp (TypeApp (TypeVar c) [(TypeVar a), (TypeVar a)]) [(TypeVar c$scope20), (TypeVar a$scope21)])])
semigroupEndo1_1_0 := Call_Data_Monoid_Endo_semigroupEndo(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictCategory_0, "Semigroupoid0"), gopurs_runtime.Value{}))
_ = semigroupEndo1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer((&Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return semigroupEndo1_1_0
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return semigroupEndo1_1_0
}), Call_Control_Category_identity(dictCategory_0)}))}
}

func Call_Data_Monoid_Endo_eqEndo(dictEq_0 gopurs_runtime.Value) gopurs_runtime.Value {
return dictEq_0
}

func Call_Data_Monoid_Endo_boundedEndo(dictBounded_0 gopurs_runtime.Value) gopurs_runtime.Value {
return dictBounded_0
}


