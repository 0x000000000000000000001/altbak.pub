package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Functor_Contravariant_Contravariant_dollar_Dict gopurs_runtime.Value
var once_Data_Functor_Contravariant_Contravariant_dollar_Dict sync.Once
func Get_Data_Functor_Contravariant_Contravariant_dollar_Dict() gopurs_runtime.Value {
	once_Data_Functor_Contravariant_Contravariant_dollar_Dict.Do(func() {
		cache_Data_Functor_Contravariant_Contravariant_dollar_Dict = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 85171506, UnsafePtr: unsafe.Pointer(Call_Data_Functor_Contravariant_Contravariant_dollar_Dict(func() struct{
	cmap gopurs_runtime.Value
/*gopurs:record-v1:1:0063006d00610070*/
} {
					orig := x_0_box
					_ = orig
					clone := struct{
	cmap gopurs_runtime.Value
/*gopurs:record-v1:1:0063006d00610070*/
}{}
					clone.cmap = gopurs_runtime.RecordGet(orig, "cmap")
					return clone
				}()))}
})
	})
	return cache_Data_Functor_Contravariant_Contravariant_dollar_Dict
}

var cache_Data_Functor_Contravariant_contravariantConst gopurs_runtime.Value
var once_Data_Functor_Contravariant_contravariantConst sync.Once
func Get_Data_Functor_Contravariant_contravariantConst() gopurs_runtime.Value {
	once_Data_Functor_Contravariant_contravariantConst.Do(func() {
		cache_Data_Functor_Contravariant_contravariantConst = gopurs_runtime.Value{Type: 9, IntVal: 85171506, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
return v1_1
})}))}
	})
	return cache_Data_Functor_Contravariant_contravariantConst
}

var cache_Data_Functor_Contravariant_cmap gopurs_runtime.Value
var once_Data_Functor_Contravariant_cmap sync.Once
func Get_Data_Functor_Contravariant_cmap() gopurs_runtime.Value {
	once_Data_Functor_Contravariant_cmap.Do(func() {
		cache_Data_Functor_Contravariant_cmap = gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Functor_Contravariant_cmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](dict_0_box))
})
	})
	return cache_Data_Functor_Contravariant_cmap
}

var cache_Data_Functor_Contravariant_cmapFlipped gopurs_runtime.Value
var once_Data_Functor_Contravariant_cmapFlipped sync.Once
func Get_Data_Functor_Contravariant_cmapFlipped() gopurs_runtime.Value {
	once_Data_Functor_Contravariant_cmapFlipped.Do(func() {
		cache_Data_Functor_Contravariant_cmapFlipped = gopurs_runtime.Func3(func(dictContravariant_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value, f_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Functor_Contravariant_cmapFlipped(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](dictContravariant_0_box), x_1_box, f_2_box)
})
	})
	return cache_Data_Functor_Contravariant_cmapFlipped
}

var cache_Data_Functor_Contravariant_coerce gopurs_runtime.Value
var once_Data_Functor_Contravariant_coerce sync.Once
func Get_Data_Functor_Contravariant_coerce() gopurs_runtime.Value {
	once_Data_Functor_Contravariant_coerce.Do(func() {
		cache_Data_Functor_Contravariant_coerce = gopurs_runtime.Func3(func(dictContravariant_0_box gopurs_runtime.Value, dictFunctor_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Functor_Contravariant_coerce(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](dictContravariant_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_1_box), a_2_box)
})
	})
	return cache_Data_Functor_Contravariant_coerce
}

var cache_Data_Functor_Contravariant_imapC gopurs_runtime.Value
var once_Data_Functor_Contravariant_imapC sync.Once
func Get_Data_Functor_Contravariant_imapC() gopurs_runtime.Value {
	once_Data_Functor_Contravariant_imapC.Do(func() {
		cache_Data_Functor_Contravariant_imapC = gopurs_runtime.Func3(func(dictContravariant_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, f_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Functor_Contravariant_imapC(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](dictContravariant_0_box), v_1_box, f_2_box)
})
	})
	return cache_Data_Functor_Contravariant_imapC
}

type Constructor_Data_Functor_Contravariant_Contravariant[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}


//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00460075006e00630074006f0072005f0043006f006e00740072006100760061007200690061006e0074:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00460075006e00630074006f0072005f0043006f006e00740072006100760061007200690061006e0074005f0043006f006e00740072006100760061007200690061006e0074
func init() {
	gopurs_runtime.StructGetters[85171506] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "cmap": return gopurs_runtime.Box(c.V0)
		default: panic("Key not found in dictionary Constructor_Data_Functor_Contravariant_Contravariant: " + key)
		}
	}
}


func Call_Data_Functor_Contravariant_Contravariant_dollar_Dict(x_0 struct{
	cmap gopurs_runtime.Value
/*gopurs:record-v1:1:0063006d00610070*/
}) *Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value] {
return gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				orig := x_0
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f46756e63746f725f436f6e74726176617269616e74_0, orig.cmap)
				}())
}

func Call_Data_Functor_Contravariant_cmap(dict_0 *Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]) gopurs_runtime.Value {
return dict_0.V0
}

func Call_Data_Functor_Contravariant_cmapFlipped(dictContravariant_0 *Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value], x_1 gopurs_runtime.Value, f_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictContravariant_0.V0, f_2, x_1)
}

func Call_Data_Functor_Contravariant_coerce(dictContravariant_0 *Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value], dictFunctor_1 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], a_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictFunctor_1.V0, Get_Data_Void_absurd(), gopurs_runtime.Apply2(dictContravariant_0.V0, Get_Data_Void_absurd(), a_2))
}

func Call_Data_Functor_Contravariant_imapC(dictContravariant_0 *Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value], v_1 gopurs_runtime.Value, f_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(dictContravariant_0.V0, f_2)
}



var GopursRecordKeys_446174615f46756e63746f725f436f6e74726176617269616e74_0 = gopurs_runtime.InternRecordKeys1("cmap")
