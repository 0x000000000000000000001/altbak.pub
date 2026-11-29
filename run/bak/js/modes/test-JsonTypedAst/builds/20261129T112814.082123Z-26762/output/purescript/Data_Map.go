package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Map_SemigroupMap gopurs_runtime.Value
var once_Data_Map_SemigroupMap sync.Once
func Get_Data_Map_SemigroupMap() gopurs_runtime.Value {
	once_Data_Map_SemigroupMap.Do(func() {
		cache_Data_Map_SemigroupMap = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Map_SemigroupMap(x_0_box)
})
	})
	return cache_Data_Map_SemigroupMap
}

var cache_Data_Map_SemigroupMap__2207702917 gopurs_runtime.Value
var once_Data_Map_SemigroupMap__2207702917 sync.Once
func Get_Data_Map_SemigroupMap__2207702917() gopurs_runtime.Value {
	once_Data_Map_SemigroupMap__2207702917.Do(func() {
		cache_Data_Map_SemigroupMap__2207702917 = gopurs_runtime.Func(func(x_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Map_SemigroupMap__2207702917(x_unused_0_box)
})
	})
	return cache_Data_Map_SemigroupMap__2207702917
}

var cache_Data_Map_semigroupSemigroupMap gopurs_runtime.Value
var once_Data_Map_semigroupSemigroupMap sync.Once
func Get_Data_Map_semigroupSemigroupMap() gopurs_runtime.Value {
	once_Data_Map_semigroupSemigroupMap.Do(func() {
		cache_Data_Map_semigroupSemigroupMap = gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Map_semigroupSemigroupMap(dictOrd_0_box)
})
	})
	return cache_Data_Map_semigroupSemigroupMap
}

var cache_Data_Map_newtypeSemigroupMap gopurs_runtime.Value
var once_Data_Map_newtypeSemigroupMap sync.Once
func Get_Data_Map_newtypeSemigroupMap() gopurs_runtime.Value {
	once_Data_Map_newtypeSemigroupMap.Do(func() {
		cache_Data_Map_newtypeSemigroupMap = gopurs_runtime.Value{Type: 9, IntVal: 3322196858, UnsafePtr: unsafe.Pointer((&Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{}
})}))}
	})
	return cache_Data_Map_newtypeSemigroupMap
}

var cache_Data_Map_monoidSemigroupMap gopurs_runtime.Value
var once_Data_Map_monoidSemigroupMap sync.Once
func Get_Data_Map_monoidSemigroupMap() gopurs_runtime.Value {
	once_Data_Map_monoidSemigroupMap.Do(func() {
		cache_Data_Map_monoidSemigroupMap = gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Map_monoidSemigroupMap(dictOrd_0_box)
})
	})
	return cache_Data_Map_monoidSemigroupMap
}

var cache_Data_Map_keys gopurs_runtime.Value
var once_Data_Map_keys sync.Once
func Get_Data_Map_keys() gopurs_runtime.Value {
	once_Data_Map_keys.Do(func() {
		cache_Data_Map_keys = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Set_fromMap(), Call_Data_Functor_void(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Map_Internal_functorMap())))
	})
	return cache_Data_Map_keys
}

var cache_Data_Map_keys__3772934864 gopurs_runtime.Value
var once_Data_Map_keys__3772934864 sync.Once
func Get_Data_Map_keys__3772934864() gopurs_runtime.Value {
	once_Data_Map_keys__3772934864.Do(func() {
		cache_Data_Map_keys__3772934864 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Map_keys__3772934864(__eta_norm_0_0_box)
})
	})
	return cache_Data_Map_keys__3772934864
}

var cache_Data_Map_keys__64206379 gopurs_runtime.Value
var once_Data_Map_keys__64206379 sync.Once
func Get_Data_Map_keys__64206379() gopurs_runtime.Value {
	once_Data_Map_keys__64206379.Do(func() {
		cache_Data_Map_keys__64206379 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Map_keys__64206379(__eta_norm_0_0_box)
})
	})
	return cache_Data_Map_keys__64206379
}

var cache_Data_Map_keys__2279474644 gopurs_runtime.Value
var once_Data_Map_keys__2279474644 sync.Once
func Get_Data_Map_keys__2279474644() gopurs_runtime.Value {
	once_Data_Map_keys__2279474644.Do(func() {
		cache_Data_Map_keys__2279474644 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Map_keys__2279474644(__eta_norm_0_0_box)
})
	})
	return cache_Data_Map_keys__2279474644
}

var cache_Data_Map_keys__3409258543 gopurs_runtime.Value
var once_Data_Map_keys__3409258543 sync.Once
func Get_Data_Map_keys__3409258543() gopurs_runtime.Value {
	once_Data_Map_keys__3409258543.Do(func() {
		cache_Data_Map_keys__3409258543 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Map_keys__3409258543(__eta_norm_0_0_box)
})
	})
	return cache_Data_Map_keys__3409258543
}

var cache_Data_Map_eqSemigroupMap gopurs_runtime.Value
var once_Data_Map_eqSemigroupMap sync.Once
func Get_Data_Map_eqSemigroupMap() gopurs_runtime.Value {
	once_Data_Map_eqSemigroupMap.Do(func() {
		cache_Data_Map_eqSemigroupMap = gopurs_runtime.Func2(func(dictEq_0_box gopurs_runtime.Value, dictEq1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Map_eqSemigroupMap(dictEq_0_box, dictEq1_1_box)
})
	})
	return cache_Data_Map_eqSemigroupMap
}

func Call_Data_Map_SemigroupMap(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Data_Map_SemigroupMap__2207702917(x_unused_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
SemigroupMap__2207702917:
for {
if false { continue SemigroupMap__2207702917 }
var x_unused_0 gopurs_runtime.Value = x_unused_0_loop
_ = x_unused_0
return Get_Data_Map_Internal_empty()
}
}

func Call_Data_Map_semigroupSemigroupMap(dictOrd_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): unionWith_1_0 shape=App(Var) bindingType=(Func [(Func [(TypeVar v$scope3), (TypeVar v$scope3)] (TypeVar v$scope3)), (ADT ["Data","Map","Internal","Map"] [(TypeVar k$scope2), (TypeVar v$scope3)]), (ADT ["Data","Map","Internal","Map"] [(TypeVar k$scope2), (TypeVar v$scope3)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k$scope2), (TypeVar v$scope3)]))
unionWith_1_0 := gopurs_runtime.Apply(Get_Data_Map_Internal_unionWithImpl(), gopurs_runtime.Apply(Get_Data_Map_Internal_compareInt(), dictOrd_0))
_ = unionWith_1_0
return gopurs_runtime.Func(func(dictSemigroup_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): append_3_1 shape=App(Var) bindingType=(Func [(TypeVar v$scope3), (TypeVar v$scope3)] (TypeVar v$scope3))
append_3_1 := Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](dictSemigroup_2))
_ = append_3_1
return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer((&Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(v_4 gopurs_runtime.Value, v1_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(unionWith_1_0, append_3_1, v_4, v1_5)
})}))}
})
}

func Call_Data_Map_monoidSemigroupMap(dictOrd_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): semigroupSemigroupMap1_1_0 shape=App(Var) bindingType=Any
semigroupSemigroupMap1_1_0 := Call_Data_Map_semigroupSemigroupMap(dictOrd_0)
_ = semigroupSemigroupMap1_1_0
return gopurs_runtime.Func(func(dictSemigroup_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): semigroupSemigroupMap2_3_1 shape=App(Other) bindingType=(ADT ["Data","Semigroup","Semigroup"] [(ADT ["Data","Map","Internal","Map"] [(TypeVar k$scope16), (TypeVar v$scope17)])])
semigroupSemigroupMap2_3_1 := gopurs_runtime.Apply(semigroupSemigroupMap1_1_0, dictSemigroup_2)
_ = semigroupSemigroupMap2_3_1
return gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer((&Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return semigroupSemigroupMap2_3_1
}), func(_dollar___unused_4 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return semigroupSemigroupMap2_3_1
}), Get_Data_Map_Internal_empty()}))}
})
}

func Call_Data_Map_keys__3772934864(__eta_norm_0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
keys__3772934864:
for {
if false { continue keys__3772934864 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Set_fromMap(), Call_Data_Functor_void(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Map_Internal_functorMap())), __eta_norm_0_0)
}
}

func Call_Data_Map_keys__64206379(__eta_norm_0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
keys__64206379:
for {
if false { continue keys__64206379 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Set_fromMap(), Call_Data_Functor_void(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Map_Internal_functorMap())), __eta_norm_0_0)
}
}

func Call_Data_Map_keys__2279474644(__eta_norm_0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
keys__2279474644:
for {
if false { continue keys__2279474644 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Set_fromMap(), Call_Data_Functor_void(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Map_Internal_functorMap())), __eta_norm_0_0)
}
}

func Call_Data_Map_keys__3409258543(__eta_norm_0_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
keys__3409258543:
for {
if false { continue keys__3409258543 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Set_fromMap(), Call_Data_Functor_void(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Map_Internal_functorMap())), __eta_norm_0_0)
}
}

func Call_Data_Map_eqSemigroupMap(dictEq_0 gopurs_runtime.Value, dictEq1_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Map_Internal_eqMap(dictEq_0, dictEq1_1)
}


