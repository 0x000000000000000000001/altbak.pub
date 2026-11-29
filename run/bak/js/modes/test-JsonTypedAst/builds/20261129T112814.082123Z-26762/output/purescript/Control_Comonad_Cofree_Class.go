package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Control_Comonad_Cofree_Class_ComonadCofree_dollar_Dict gopurs_runtime.Value
var once_Control_Comonad_Cofree_Class_ComonadCofree_dollar_Dict sync.Once
func Get_Control_Comonad_Cofree_Class_ComonadCofree_dollar_Dict() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_Class_ComonadCofree_dollar_Dict.Do(func() {
		cache_Control_Comonad_Cofree_Class_ComonadCofree_dollar_Dict = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4160948899, UnsafePtr: unsafe.Pointer(Call_Control_Comonad_Cofree_Class_ComonadCofree_dollar_Dict(func() struct{
	Comonad1 gopurs_runtime.Value
	Functor0 gopurs_runtime.Value
	unwrapCofree gopurs_runtime.Value
/*gopurs:record-v1:3:0043006f006d006f006e006100640031,00460075006e00630074006f00720030,0075006e00770072006100700043006f0066007200650065*/
} {
					orig := x_0_box
					_ = orig
					clone := struct{
	Comonad1 gopurs_runtime.Value
	Functor0 gopurs_runtime.Value
	unwrapCofree gopurs_runtime.Value
/*gopurs:record-v1:3:0043006f006d006f006e006100640031,00460075006e00630074006f00720030,0075006e00770072006100700043006f0066007200650065*/
}{}
					clone.Comonad1 = gopurs_runtime.RecordGet(orig, "Comonad1")
					clone.Functor0 = gopurs_runtime.RecordGet(orig, "Functor0")
					clone.unwrapCofree = gopurs_runtime.RecordGet(orig, "unwrapCofree")
					return clone
				}()))}
})
	})
	return cache_Control_Comonad_Cofree_Class_ComonadCofree_dollar_Dict
}

var cache_Control_Comonad_Cofree_Class_unwrapCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_Class_unwrapCofree sync.Once
func Get_Control_Comonad_Cofree_Class_unwrapCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_Class_unwrapCofree.Do(func() {
		cache_Control_Comonad_Cofree_Class_unwrapCofree = gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_Class_unwrapCofree(gopurs_runtime.CoerceToStruct[Constructor_Control_Comonad_Cofree_Class_ComonadCofree[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
})
	})
	return cache_Control_Comonad_Cofree_Class_unwrapCofree
}

var cache_Control_Comonad_Cofree_Class_comonadCofreeTracedT gopurs_runtime.Value
var once_Control_Comonad_Cofree_Class_comonadCofreeTracedT sync.Once
func Get_Control_Comonad_Cofree_Class_comonadCofreeTracedT() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_Class_comonadCofreeTracedT.Do(func() {
		cache_Control_Comonad_Cofree_Class_comonadCofreeTracedT = gopurs_runtime.Func2(func(dictFunctor_0_box gopurs_runtime.Value, dictComonadCofree_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_Class_comonadCofreeTracedT(dictFunctor_0_box, dictComonadCofree_1_box)
})
	})
	return cache_Control_Comonad_Cofree_Class_comonadCofreeTracedT
}

var cache_Control_Comonad_Cofree_Class_comonadCofreeStoreT gopurs_runtime.Value
var once_Control_Comonad_Cofree_Class_comonadCofreeStoreT sync.Once
func Get_Control_Comonad_Cofree_Class_comonadCofreeStoreT() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_Class_comonadCofreeStoreT.Do(func() {
		cache_Control_Comonad_Cofree_Class_comonadCofreeStoreT = gopurs_runtime.Func2(func(dictFunctor_0_box gopurs_runtime.Value, dictComonadCofree_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_Class_comonadCofreeStoreT(dictFunctor_0_box, dictComonadCofree_1_box)
})
	})
	return cache_Control_Comonad_Cofree_Class_comonadCofreeStoreT
}

var cache_Control_Comonad_Cofree_Class_comonadCofreeEnvT gopurs_runtime.Value
var once_Control_Comonad_Cofree_Class_comonadCofreeEnvT sync.Once
func Get_Control_Comonad_Cofree_Class_comonadCofreeEnvT() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_Class_comonadCofreeEnvT.Do(func() {
		cache_Control_Comonad_Cofree_Class_comonadCofreeEnvT = gopurs_runtime.Func2(func(dictFunctor_0_box gopurs_runtime.Value, dictComonadCofree_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_Class_comonadCofreeEnvT(dictFunctor_0_box, dictComonadCofree_1_box)
})
	})
	return cache_Control_Comonad_Cofree_Class_comonadCofreeEnvT
}

var cache_Control_Comonad_Cofree_Class_comonadCofreeCofree gopurs_runtime.Value
var once_Control_Comonad_Cofree_Class_comonadCofreeCofree sync.Once
func Get_Control_Comonad_Cofree_Class_comonadCofreeCofree() gopurs_runtime.Value {
	once_Control_Comonad_Cofree_Class_comonadCofreeCofree.Do(func() {
		cache_Control_Comonad_Cofree_Class_comonadCofreeCofree = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Comonad_Cofree_Class_comonadCofreeCofree(dictFunctor_0_box)
})
	})
	return cache_Control_Comonad_Cofree_Class_comonadCofreeCofree
}

type Constructor_Control_Comonad_Cofree_Class_ComonadCofree[T_f any, T_w any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}


//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f0043006f006d006f006e00610064005f0043006f0066007200650065005f0043006c006100730073:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f0043006f006d006f006e00610064005f0043006f0066007200650065005f0043006c006100730073005f0043006f006d006f006e006100640043006f0066007200650065
func init() {
	gopurs_runtime.StructGetters[4160948899] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Control_Comonad_Cofree_Class_ComonadCofree[gopurs_runtime.Value, gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "Comonad1": return gopurs_runtime.Box(c.V0)
		case "Functor0": return gopurs_runtime.Box(c.V1)
		case "unwrapCofree": return gopurs_runtime.Box(c.V2)
		default: panic("Key not found in dictionary Constructor_Control_Comonad_Cofree_Class_ComonadCofree: " + key)
		}
	}
}


func Call_Control_Comonad_Cofree_Class_ComonadCofree_dollar_Dict(x_0 struct{
	Comonad1 gopurs_runtime.Value
	Functor0 gopurs_runtime.Value
	unwrapCofree gopurs_runtime.Value
/*gopurs:record-v1:3:0043006f006d006f006e006100640031,00460075006e00630074006f00720030,0075006e00770072006100700043006f0066007200650065*/
}) *Constructor_Control_Comonad_Cofree_Class_ComonadCofree[gopurs_runtime.Value, gopurs_runtime.Value] {
return gopurs_runtime.CoerceToStruct[Constructor_Control_Comonad_Cofree_Class_ComonadCofree[gopurs_runtime.Value, gopurs_runtime.Value]](func() gopurs_runtime.Value {
				orig := x_0
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f436f6d6f6e61645f436f667265655f436c617373_0, orig.Comonad1, orig.Functor0, orig.unwrapCofree)
				}())
}

func Call_Control_Comonad_Cofree_Class_unwrapCofree(dict_0 *Constructor_Control_Comonad_Cofree_Class_ComonadCofree[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
return dict_0.V2
}

func Call_Control_Comonad_Cofree_Class_comonadCofreeTracedT(dictFunctor_0 gopurs_runtime.Value, dictComonadCofree_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): Functor0_2_0 shape=App(Other) bindingType=(ADT ["Data","Functor","Functor"] [(TypeVar f$scope6)])
Functor0_2_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictComonadCofree_1, "Functor0"), gopurs_runtime.Value{})
_ = Functor0_2_0
// TAST (Let): comonadTracedT_3_1 shape=App(Var) bindingType=Any
comonadTracedT_3_1 := Call_Control_Comonad_Traced_Trans_comonadTracedT(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictComonadCofree_1, "Comonad1"), gopurs_runtime.Value{}))
_ = comonadTracedT_3_1
return gopurs_runtime.Func(func(dictMonoid_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): comonadTracedT1_5_2 shape=App(Other) bindingType=(ADT ["Control","Comonad","Comonad"] [(TypeApp (TypeVar w$scope7) [(Func [(TypeVar m$scope8)] (TypeVar a))])])
comonadTracedT1_5_2 := gopurs_runtime.Apply(comonadTracedT_3_1, dictMonoid_4)
_ = comonadTracedT1_5_2
return gopurs_runtime.Value{Type: 9, IntVal: 4160948899, UnsafePtr: unsafe.Pointer((&Constructor_Control_Comonad_Cofree_Class_ComonadCofree[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_6 gopurs_runtime.Value) gopurs_runtime.Value {
return comonadTracedT1_5_2
}), func(_dollar___unused_6 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return comonadTracedT1_5_2
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_6 gopurs_runtime.Value) gopurs_runtime.Value {
return Functor0_2_0
}), func(_dollar___unused_6 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Functor0_2_0
}), gopurs_runtime.Func(func(v_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_2_0, "map"), Get_Control_Comonad_Traced_Trans_TracedT(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictComonadCofree_1, "unwrapCofree"), v_6))
})}))}
})
}

func Call_Control_Comonad_Cofree_Class_comonadCofreeStoreT(dictFunctor_0 gopurs_runtime.Value, dictComonadCofree_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): Functor0_2_0 shape=App(Other) bindingType=(ADT ["Data","Functor","Functor"] [(TypeVar f$scope19)])
Functor0_2_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictComonadCofree_1, "Functor0"), gopurs_runtime.Value{})
_ = Functor0_2_0
// TAST (Let): comonadStoreT_3_1 shape=App(Var) bindingType=(ADT ["Control","Comonad","Comonad"] [(ADT ["Data","Tuple","Tuple"] [(TypeApp (TypeVar w$scope20) [(Func [(TypeVar s$scope21)] (TypeVar a))]), (TypeVar s$scope21)])])
comonadStoreT_3_1 := Call_Control_Comonad_Store_Trans_comonadStoreT(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictComonadCofree_1, "Comonad1"), gopurs_runtime.Value{}))
_ = comonadStoreT_3_1
return gopurs_runtime.Value{Type: 9, IntVal: 4160948899, UnsafePtr: unsafe.Pointer(Rebox_Control_Comonad_Cofree_Class_1884685532_371248401((&Constructor_Control_Comonad_Cofree_Class_ComonadCofree[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return comonadStoreT_3_1
}), func(_dollar___unused_4 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return comonadStoreT_3_1
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return Functor0_2_0
}), func(_dollar___unused_4 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Functor0_2_0
}), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_5_2 shape=Other bindingType=Any
__local_var_5_2 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V1
_ = __local_var_5_2
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_2_0, "map"), gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{x_6, __local_var_5_2}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictComonadCofree_1, "unwrapCofree"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V0))
})})))}
}

func Call_Control_Comonad_Cofree_Class_comonadCofreeEnvT(dictFunctor_0 gopurs_runtime.Value, dictComonadCofree_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): Functor0_2_0 shape=App(Other) bindingType=(ADT ["Data","Functor","Functor"] [(TypeVar f$scope34)])
Functor0_2_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictComonadCofree_1, "Functor0"), gopurs_runtime.Value{})
_ = Functor0_2_0
// TAST (Let): comonadEnvT_3_1 shape=App(Var) bindingType=(ADT ["Control","Comonad","Comonad"] [(TypeApp (ADT ["Data","Tuple","Tuple"] [(TypeVar e), (TypeApp (TypeVar w) [(TypeVar a)])]) [(TypeVar e$scope36), (TypeVar w$scope35)])])
comonadEnvT_3_1 := Call_Control_Comonad_Env_Trans_comonadEnvT(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictComonadCofree_1, "Comonad1"), gopurs_runtime.Value{}))
_ = comonadEnvT_3_1
return gopurs_runtime.Value{Type: 9, IntVal: 4160948899, UnsafePtr: unsafe.Pointer(Rebox_Control_Comonad_Cofree_Class_1884685532_371248401((&Constructor_Control_Comonad_Cofree_Class_ComonadCofree[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return comonadEnvT_3_1
}), func(_dollar___unused_4 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return comonadEnvT_3_1
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return Functor0_2_0
}), func(_dollar___unused_4 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Functor0_2_0
}), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_5_2 shape=Other bindingType=Any
__local_var_5_2 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V0
_ = __local_var_5_2
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_2_0, "map"), gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{__local_var_5_2, x_6}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictComonadCofree_1, "unwrapCofree"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V1))
})})))}
}

func Call_Control_Comonad_Cofree_Class_comonadCofreeCofree(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): comonadCofree_1_0 shape=App(Var) bindingType=(ADT ["Control","Comonad","Comonad"] [(ADT ["Data","Lazy","Lazy"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeApp (TypeVar f$scope48) [(ADT ["Control","Comonad","Cofree","Cofree"] [(TypeVar f$scope48), (TypeVar a)])])])])])
comonadCofree_1_0 := Call_Control_Comonad_Cofree_comonadCofree(dictFunctor_0)
_ = comonadCofree_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 4160948899, UnsafePtr: unsafe.Pointer((&Constructor_Control_Comonad_Cofree_Class_ComonadCofree[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return comonadCofree_1_0
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return comonadCofree_1_0
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return dictFunctor_0
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return dictFunctor_0
}), Get_Control_Comonad_Cofree_tail()}))}
}

func Rebox_Control_Comonad_Cofree_Class_1884685532_371248401(in *Constructor_Control_Comonad_Cofree_Class_ComonadCofree[gopurs_runtime.Value, *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]) *Constructor_Control_Comonad_Cofree_Class_ComonadCofree[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Control_Comonad_Cofree_Class_ComonadCofree[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}



var GopursRecordKeys_436f6e74726f6c5f436f6d6f6e61645f436f667265655f436c617373_0 = gopurs_runtime.InternRecordKeys3("Comonad1", "Functor0", "unwrapCofree")
