package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Functor_Functor_dollar_Dict gopurs_runtime.Value
var once_Data_Functor_Functor_dollar_Dict sync.Once
func Get_Data_Functor_Functor_dollar_Dict() gopurs_runtime.Value {
	once_Data_Functor_Functor_dollar_Dict.Do(func() {
		cache_Data_Functor_Functor_dollar_Dict = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Call_Data_Functor_Functor_dollar_Dict(func() struct{
	go__map gopurs_runtime.Value
/*gopurs:record-v1:1:006d00610070*/
} {
					orig := x_0_box
					_ = orig
					clone := struct{
	go__map gopurs_runtime.Value
/*gopurs:record-v1:1:006d00610070*/
}{}
					clone.go__map = gopurs_runtime.RecordGet(orig, "map")
					return clone
				}()))}
})
	})
	return cache_Data_Functor_Functor_dollar_Dict
}

var cache_Data_Functor_go__map gopurs_runtime.Value
var once_Data_Functor_go__map sync.Once
func Get_Data_Functor_go__map() gopurs_runtime.Value {
	once_Data_Functor_go__map.Do(func() {
		cache_Data_Functor_go__map = gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_box))
})
	})
	return cache_Data_Functor_go__map
}

var cache_Data_Functor_mapFlipped gopurs_runtime.Value
var once_Data_Functor_mapFlipped sync.Once
func Get_Data_Functor_mapFlipped() gopurs_runtime.Value {
	once_Data_Functor_mapFlipped.Do(func() {
		cache_Data_Functor_mapFlipped = gopurs_runtime.Func3(func(dictFunctor_0_box gopurs_runtime.Value, fa_1_box gopurs_runtime.Value, f_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Functor_mapFlipped(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), fa_1_box, f_2_box)
})
	})
	return cache_Data_Functor_mapFlipped
}

var cache_Data_Functor_void gopurs_runtime.Value
var once_Data_Functor_void sync.Once
func Get_Data_Functor_void() gopurs_runtime.Value {
	once_Data_Functor_void.Do(func() {
		cache_Data_Functor_void = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Functor_void(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box))
})
	})
	return cache_Data_Functor_void
}

var cache_Data_Functor_voidLeft gopurs_runtime.Value
var once_Data_Functor_voidLeft sync.Once
func Get_Data_Functor_voidLeft() gopurs_runtime.Value {
	once_Data_Functor_voidLeft.Do(func() {
		cache_Data_Functor_voidLeft = gopurs_runtime.Func3(func(dictFunctor_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Functor_voidLeft(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), f_1_box, x_2_box)
})
	})
	return cache_Data_Functor_voidLeft
}

var cache_Data_Functor_voidRight gopurs_runtime.Value
var once_Data_Functor_voidRight sync.Once
func Get_Data_Functor_voidRight() gopurs_runtime.Value {
	once_Data_Functor_voidRight.Do(func() {
		cache_Data_Functor_voidRight = gopurs_runtime.Func2(func(dictFunctor_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Functor_voidRight(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), x_1_box)
})
	})
	return cache_Data_Functor_voidRight
}

var cache_Data_Functor_functorProxy gopurs_runtime.Value
var once_Data_Functor_functorProxy sync.Once
func Get_Data_Functor_functorProxy() gopurs_runtime.Value {
	once_Data_Functor_functorProxy.Do(func() {
		cache_Data_Functor_functorProxy = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Rebox_Data_Functor_562069347_2812149806((&Constructor_Data_Functor_Functor[uint32]{1, gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: int64(513803634), UnsafePtr: nil}
})})))}
	})
	return cache_Data_Functor_functorProxy
}

var cache_Data_Functor_functorFn gopurs_runtime.Value
var once_Data_Functor_functorFn sync.Once
func Get_Data_Functor_functorFn() gopurs_runtime.Value {
	once_Data_Functor_functorFn.Do(func() {
		cache_Data_Functor_functorFn = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0}))}
	})
	return cache_Data_Functor_functorFn
}

var cache_Data_Functor_functorArray gopurs_runtime.Value
var once_Data_Functor_functorArray sync.Once
func Get_Data_Functor_functorArray() gopurs_runtime.Value {
	once_Data_Functor_functorArray.Do(func() {
		cache_Data_Functor_functorArray = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, Get_Data_Functor_arrayMap()}))}
	})
	return cache_Data_Functor_functorArray
}

var cache_Data_Functor_flap gopurs_runtime.Value
var once_Data_Functor_flap sync.Once
func Get_Data_Functor_flap() gopurs_runtime.Value {
	once_Data_Functor_flap.Do(func() {
		cache_Data_Functor_flap = gopurs_runtime.Func3(func(dictFunctor_0_box gopurs_runtime.Value, ff_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Functor_flap(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), ff_1_box, x_2_box)
})
	})
	return cache_Data_Functor_flap
}

type Constructor_Data_Functor_Functor[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}


//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00460075006e00630074006f0072:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00460075006e00630074006f0072005f00460075006e00630074006f0072
func init() {
	gopurs_runtime.StructGetters[929368378] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Data_Functor_Functor[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "map": return gopurs_runtime.Box(c.V0)
		default: panic("Key not found in dictionary Constructor_Data_Functor_Functor: " + key)
		}
	}
}


func Call_Data_Functor_Functor_dollar_Dict(x_0 struct{
	go__map gopurs_runtime.Value
/*gopurs:record-v1:1:006d00610070*/
}) *Constructor_Data_Functor_Functor[gopurs_runtime.Value] {
return gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				orig := x_0
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f46756e63746f72_0, orig.go__map)
				}())
}

func Call_Data_Functor_go__map(dict_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) gopurs_runtime.Value {
return dict_0.V0
}

func Call_Data_Functor_mapFlipped(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], fa_1 gopurs_runtime.Value, f_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictFunctor_0.V0, f_2, fa_1)
}

func Call_Data_Functor_void(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply(dictFunctor_0.V0, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Unit_unit()
}))
}

func Call_Data_Functor_voidLeft(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], f_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictFunctor_0.V0, gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
}), f_1)
}

func Call_Data_Functor_voidRight(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(dictFunctor_0.V0, gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_1
}))
}

func Call_Data_Functor_flap(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], ff_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictFunctor_0.V0, gopurs_runtime.Func(func(f_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_3, x_2)
}), ff_1)
}

func Rebox_Data_Functor_562069347_2812149806(in *Constructor_Data_Functor_Functor[uint32]) *Constructor_Data_Functor_Functor[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Functor_Functor[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Get_Data_Functor_arrayMap() gopurs_runtime.Value {
	return _Gopurs_Data_Functor_ArrayMap
}

var GopursRecordKeys_446174615f46756e63746f72_0 = gopurs_runtime.InternRecordKeys1("map")
