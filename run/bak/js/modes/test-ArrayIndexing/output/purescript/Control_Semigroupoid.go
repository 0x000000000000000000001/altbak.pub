package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Control_Semigroupoid_Semigroupoid_dollar_Dict gopurs_runtime.Value
var once_Control_Semigroupoid_Semigroupoid_dollar_Dict sync.Once
func Get_Control_Semigroupoid_Semigroupoid_dollar_Dict() gopurs_runtime.Value {
	once_Control_Semigroupoid_Semigroupoid_dollar_Dict.Do(func() {
		cache_Control_Semigroupoid_Semigroupoid_dollar_Dict = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 350442445, UnsafePtr: unsafe.Pointer(Call_Control_Semigroupoid_Semigroupoid_dollar_Dict(func() struct{
	compose gopurs_runtime.Value
/*gopurs:record-v1:1:0063006f006d0070006f00730065*/
} {
					orig := x_0_box
					_ = orig
					clone := struct{
	compose gopurs_runtime.Value
/*gopurs:record-v1:1:0063006f006d0070006f00730065*/
}{}
					clone.compose = gopurs_runtime.RecordGet(orig, "compose")
					return clone
				}()))}
})
	})
	return cache_Control_Semigroupoid_Semigroupoid_dollar_Dict
}

var cache_Control_Semigroupoid_semigroupoidFn gopurs_runtime.Value
var once_Control_Semigroupoid_semigroupoidFn sync.Once
func Get_Control_Semigroupoid_semigroupoidFn() gopurs_runtime.Value {
	once_Control_Semigroupoid_semigroupoidFn.Do(func() {
		cache_Control_Semigroupoid_semigroupoidFn = gopurs_runtime.Value{Type: 9, IntVal: 350442445, UnsafePtr: unsafe.Pointer((&Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]{1, gopurs_runtime.Func3(func(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_0, gopurs_runtime.Apply(g_1, x_2))
})}))}
	})
	return cache_Control_Semigroupoid_semigroupoidFn
}

var cache_Control_Semigroupoid_compose gopurs_runtime.Value
var once_Control_Semigroupoid_compose sync.Once
func Get_Control_Semigroupoid_compose() gopurs_runtime.Value {
	once_Control_Semigroupoid_compose.Do(func() {
		cache_Control_Semigroupoid_compose = gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](dict_0_box))
})
	})
	return cache_Control_Semigroupoid_compose
}

var cache_Control_Semigroupoid_composeFlipped gopurs_runtime.Value
var once_Control_Semigroupoid_composeFlipped sync.Once
func Get_Control_Semigroupoid_composeFlipped() gopurs_runtime.Value {
	once_Control_Semigroupoid_composeFlipped.Do(func() {
		cache_Control_Semigroupoid_composeFlipped = gopurs_runtime.Func3(func(dictSemigroupoid_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, g_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](dictSemigroupoid_0_box), f_1_box, g_2_box)
})
	})
	return cache_Control_Semigroupoid_composeFlipped
}

type Constructor_Control_Semigroupoid_Semigroupoid[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}


//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f00530065006d006900670072006f00750070006f00690064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f00530065006d006900670072006f00750070006f00690064005f00530065006d006900670072006f00750070006f00690064
func init() {
	gopurs_runtime.StructGetters[350442445] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "compose": return gopurs_runtime.Box(c.V0)
		default: panic("Key not found in dictionary Constructor_Control_Semigroupoid_Semigroupoid: " + key)
		}
	}
}


func Call_Control_Semigroupoid_Semigroupoid_dollar_Dict(x_0 struct{
	compose gopurs_runtime.Value
/*gopurs:record-v1:1:0063006f006d0070006f00730065*/
}) *Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value] {
return gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				orig := x_0
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_436f6e74726f6c5f53656d6967726f75706f6964_0, orig.compose)
				}())
}

func Call_Control_Semigroupoid_compose(dict_0 *Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]) gopurs_runtime.Value {
return dict_0.V0
}

func Call_Control_Semigroupoid_composeFlipped(dictSemigroupoid_0 *Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value], f_1 gopurs_runtime.Value, g_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(dictSemigroupoid_0), g_2, f_1)
}



var GopursRecordKeys_436f6e74726f6c5f53656d6967726f75706f6964_0 = gopurs_runtime.InternRecordKeys1("compose")
