package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Control_Apply_Apply_dollar_Dict gopurs_runtime.Value
var once_Control_Apply_Apply_dollar_Dict sync.Once
func Get_Control_Apply_Apply_dollar_Dict() gopurs_runtime.Value {
	once_Control_Apply_Apply_dollar_Dict.Do(func() {
		cache_Control_Apply_Apply_dollar_Dict = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(Call_Control_Apply_Apply_dollar_Dict(func() struct{
	Functor0 gopurs_runtime.Value
	apply gopurs_runtime.Value
/*gopurs:record-v1:2:00460075006e00630074006f00720030,006100700070006c0079*/
} {
					orig := x_0_box
					_ = orig
					clone := struct{
	Functor0 gopurs_runtime.Value
	apply gopurs_runtime.Value
/*gopurs:record-v1:2:00460075006e00630074006f00720030,006100700070006c0079*/
}{}
					clone.Functor0 = gopurs_runtime.RecordGet(orig, "Functor0")
					clone.apply = gopurs_runtime.RecordGet(orig, "apply")
					return clone
				}()))}
})
	})
	return cache_Control_Apply_Apply_dollar_Dict
}

var cache_Control_Apply_applyProxy gopurs_runtime.Value
var once_Control_Apply_applyProxy sync.Once
func Get_Control_Apply_applyProxy() gopurs_runtime.Value {
	once_Control_Apply_applyProxy.Do(func() {
		cache_Control_Apply_applyProxy = gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(Rebox_Control_Apply_1303115796_3741347833((&Constructor_Control_Apply_Apply[uint32]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Rebox_Control_Apply_562069347_2812149806(Rebox_Control_Apply_2812149806_562069347(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorProxy()))))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Rebox_Control_Apply_562069347_2812149806(Rebox_Control_Apply_2812149806_562069347(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorProxy()))))}
}), gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: int64(513803634), UnsafePtr: nil}
})})))}
	})
	return cache_Control_Apply_applyProxy
}

var cache_Control_Apply_applyFn gopurs_runtime.Value
var once_Control_Apply_applyFn sync.Once
func Get_Control_Apply_applyFn() gopurs_runtime.Value {
	once_Control_Apply_applyFn.Do(func() {
		cache_Control_Apply_applyFn = gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Functor_functorFn()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Functor_functorFn()
}), gopurs_runtime.Func3(func(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(f_0, x_2, gopurs_runtime.Apply(g_1, x_2))
})}))}
	})
	return cache_Control_Apply_applyFn
}

var cache_Control_Apply_applyArray gopurs_runtime.Value
var once_Control_Apply_applyArray sync.Once
func Get_Control_Apply_applyArray() gopurs_runtime.Value {
	once_Control_Apply_applyArray.Do(func() {
		cache_Control_Apply_applyArray = gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}
}), Get_Control_Apply_arrayApply()}))}
	})
	return cache_Control_Apply_applyArray
}

var cache_Control_Apply_apply gopurs_runtime.Value
var once_Control_Apply_apply sync.Once
func Get_Control_Apply_apply() gopurs_runtime.Value {
	once_Control_Apply_apply.Do(func() {
		cache_Control_Apply_apply = gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Apply_apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](dict_0_box))
})
	})
	return cache_Control_Apply_apply
}

var cache_Control_Apply_applyFirst gopurs_runtime.Value
var once_Control_Apply_applyFirst sync.Once
func Get_Control_Apply_applyFirst() gopurs_runtime.Value {
	once_Control_Apply_applyFirst.Do(func() {
		cache_Control_Apply_applyFirst = gopurs_runtime.Func(func(dictApply_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Apply_applyFirst(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](dictApply_0_box))
})
	})
	return cache_Control_Apply_applyFirst
}

var cache_Control_Apply_applySecond gopurs_runtime.Value
var once_Control_Apply_applySecond sync.Once
func Get_Control_Apply_applySecond() gopurs_runtime.Value {
	once_Control_Apply_applySecond.Do(func() {
		cache_Control_Apply_applySecond = gopurs_runtime.Func(func(dictApply_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Apply_applySecond(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](dictApply_0_box))
})
	})
	return cache_Control_Apply_applySecond
}

var cache_Control_Apply_lift2 gopurs_runtime.Value
var once_Control_Apply_lift2 sync.Once
func Get_Control_Apply_lift2() gopurs_runtime.Value {
	once_Control_Apply_lift2.Do(func() {
		cache_Control_Apply_lift2 = gopurs_runtime.Func(func(dictApply_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Apply_lift2(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](dictApply_0_box))
})
	})
	return cache_Control_Apply_lift2
}

var cache_Control_Apply_lift3 gopurs_runtime.Value
var once_Control_Apply_lift3 sync.Once
func Get_Control_Apply_lift3() gopurs_runtime.Value {
	once_Control_Apply_lift3.Do(func() {
		cache_Control_Apply_lift3 = gopurs_runtime.Func(func(dictApply_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Apply_lift3(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](dictApply_0_box))
})
	})
	return cache_Control_Apply_lift3
}

var cache_Control_Apply_lift4 gopurs_runtime.Value
var once_Control_Apply_lift4 sync.Once
func Get_Control_Apply_lift4() gopurs_runtime.Value {
	once_Control_Apply_lift4.Do(func() {
		cache_Control_Apply_lift4 = gopurs_runtime.Func(func(dictApply_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Apply_lift4(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](dictApply_0_box))
})
	})
	return cache_Control_Apply_lift4
}

var cache_Control_Apply_lift5 gopurs_runtime.Value
var once_Control_Apply_lift5 sync.Once
func Get_Control_Apply_lift5() gopurs_runtime.Value {
	once_Control_Apply_lift5.Do(func() {
		cache_Control_Apply_lift5 = gopurs_runtime.Func(func(dictApply_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Apply_lift5(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](dictApply_0_box))
})
	})
	return cache_Control_Apply_lift5
}

type Constructor_Control_Apply_Apply[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}


//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f004100700070006c0079:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f004100700070006c0079005f004100700070006c0079
func init() {
	gopurs_runtime.StructGetters[3032403085] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Control_Apply_Apply[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "Functor0": return gopurs_runtime.Box(c.V0)
		case "apply": return gopurs_runtime.Box(c.V1)
		default: panic("Key not found in dictionary Constructor_Control_Apply_Apply: " + key)
		}
	}
}


func Call_Control_Apply_Apply_dollar_Dict(x_0 struct{
	Functor0 gopurs_runtime.Value
	apply gopurs_runtime.Value
/*gopurs:record-v1:2:00460075006e00630074006f00720030,006100700070006c0079*/
}) *Constructor_Control_Apply_Apply[gopurs_runtime.Value] {
return gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				orig := x_0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c79_0, orig.Functor0, orig.apply)
				}())
}

func Call_Control_Apply_apply(dict_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) gopurs_runtime.Value {
return dict_0.V1
}

func Call_Control_Apply_applyFirst(dictApply_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Functor0_1_0 shape=App(Other) bindingType=(ADT ["Data","Functor","Functor"] [(TypeVar f$scope29)])
Functor0_1_0 := gopurs_runtime.Apply(dictApply_0.V0, gopurs_runtime.Value{})
_ = Functor0_1_0
return gopurs_runtime.Func2(func(a_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_1_0, "map"), Get_Data_Function_go__const(), a_2), b_3)
})
}

func Call_Control_Apply_applySecond(dictApply_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Functor0_1_0 shape=App(Other) bindingType=(ADT ["Data","Functor","Functor"] [(TypeVar f$scope35)])
Functor0_1_0 := gopurs_runtime.Apply(dictApply_0.V0, gopurs_runtime.Value{})
_ = Functor0_1_0
return gopurs_runtime.Func2(func(a_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_4_1 shape=App(Var) bindingType=Any
__local_var_4_1 := Call_Control_Category_identity(gopurs_runtime.Value{Type: 9, IntVal: 784524589, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Category_Category[gopurs_runtime.Value]](Get_Control_Category_categoryFn()))})
_ = __local_var_4_1
return gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_1_0, "map"), gopurs_runtime.Func(func(v_5 gopurs_runtime.Value) gopurs_runtime.Value {
return __local_var_4_1
}), a_2), b_3)
})
}

func Call_Control_Apply_lift2(dictApply_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Functor0_1_0 shape=App(Other) bindingType=(ADT ["Data","Functor","Functor"] [(TypeVar f$scope44)])
Functor0_1_0 := gopurs_runtime.Apply(dictApply_0.V0, gopurs_runtime.Value{})
_ = Functor0_1_0
return gopurs_runtime.Func3(func(f_2 gopurs_runtime.Value, a_3 gopurs_runtime.Value, b_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_1_0, "map"), f_2, a_3), b_4)
})
}

func Call_Control_Apply_lift3(dictApply_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Functor0_1_0 shape=App(Other) bindingType=(ADT ["Data","Functor","Functor"] [(TypeVar f$scope54)])
Functor0_1_0 := gopurs_runtime.Apply(dictApply_0.V0, gopurs_runtime.Value{})
_ = Functor0_1_0
return gopurs_runtime.Func4(func(f_2 gopurs_runtime.Value, a_3 gopurs_runtime.Value, b_4 gopurs_runtime.Value, c_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_1_0, "map"), f_2, a_3), b_4), c_5)
})
}

func Call_Control_Apply_lift4(dictApply_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Functor0_1_0 shape=App(Other) bindingType=(ADT ["Data","Functor","Functor"] [(TypeVar f$scope66)])
Functor0_1_0 := gopurs_runtime.Apply(dictApply_0.V0, gopurs_runtime.Value{})
_ = Functor0_1_0
return gopurs_runtime.Func5(func(f_2 gopurs_runtime.Value, a_3 gopurs_runtime.Value, b_4 gopurs_runtime.Value, c_5 gopurs_runtime.Value, d_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_1_0, "map"), f_2, a_3), b_4), c_5), d_6)
})
}

func Call_Control_Apply_lift5(dictApply_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Functor0_1_0 shape=App(Other) bindingType=(ADT ["Data","Functor","Functor"] [(TypeVar f$scope79)])
Functor0_1_0 := gopurs_runtime.Apply(dictApply_0.V0, gopurs_runtime.Value{})
_ = Functor0_1_0
return gopurs_runtime.Func5(func(f_2 gopurs_runtime.Value, a_3 gopurs_runtime.Value, b_4 gopurs_runtime.Value, c_5 gopurs_runtime.Value, d_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(e_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_1_0, "map"), f_2, a_3), b_4), c_5), d_6), e_7)
})
})
}

func Rebox_Control_Apply_1303115796_3741347833(in *Constructor_Control_Apply_Apply[uint32]) *Constructor_Control_Apply_Apply[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Control_Apply_Apply[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Control_Apply_2812149806_562069347(in *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) *Constructor_Data_Functor_Functor[uint32] {
	if in == nil { return nil }
	return (*Constructor_Data_Functor_Functor[uint32])(unsafe.Pointer(in))
}

func Rebox_Control_Apply_562069347_2812149806(in *Constructor_Data_Functor_Functor[uint32]) *Constructor_Data_Functor_Functor[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Functor_Functor[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Get_Control_Apply_arrayApply() gopurs_runtime.Value {
	return _Gopurs_Control_Apply_ArrayApply
}

var GopursRecordKeys_436f6e74726f6c5f4170706c79_0 = gopurs_runtime.InternRecordKeys2("Functor0", "apply")
