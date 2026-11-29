package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Control_Alt_Alt_dollar_Dict gopurs_runtime.Value
var once_Control_Alt_Alt_dollar_Dict sync.Once
func Get_Control_Alt_Alt_dollar_Dict() gopurs_runtime.Value {
	once_Control_Alt_Alt_dollar_Dict.Do(func() {
		cache_Control_Alt_Alt_dollar_Dict = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4060500237, UnsafePtr: unsafe.Pointer(Call_Control_Alt_Alt_dollar_Dict(func() struct{
	Functor0 gopurs_runtime.Value
	alt gopurs_runtime.Value
/*gopurs:record-v1:2:00460075006e00630074006f00720030,0061006c0074*/
} {
					orig := x_0_box
					_ = orig
					clone := struct{
	Functor0 gopurs_runtime.Value
	alt gopurs_runtime.Value
/*gopurs:record-v1:2:00460075006e00630074006f00720030,0061006c0074*/
}{}
					clone.Functor0 = gopurs_runtime.RecordGet(orig, "Functor0")
					clone.alt = gopurs_runtime.RecordGet(orig, "alt")
					return clone
				}()))}
})
	})
	return cache_Control_Alt_Alt_dollar_Dict
}

var cache_Control_Alt_altArray gopurs_runtime.Value
var once_Control_Alt_altArray sync.Once
func Get_Control_Alt_altArray() gopurs_runtime.Value {
	once_Control_Alt_altArray.Do(func() {
		cache_Control_Alt_altArray = gopurs_runtime.Value{Type: 9, IntVal: 4060500237, UnsafePtr: unsafe.Pointer((&Constructor_Control_Alt_Alt[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}
}), Get_Data_Semigroup_concatArray()}))}
	})
	return cache_Control_Alt_altArray
}

var cache_Control_Alt_alt gopurs_runtime.Value
var once_Control_Alt_alt sync.Once
func Get_Control_Alt_alt() gopurs_runtime.Value {
	once_Control_Alt_alt.Do(func() {
		cache_Control_Alt_alt = gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Alt_alt(gopurs_runtime.CoerceToStruct[Constructor_Control_Alt_Alt[gopurs_runtime.Value]](dict_0_box))
})
	})
	return cache_Control_Alt_alt
}

var cache_Control_Alt_alt__2495837629 gopurs_runtime.Value
var once_Control_Alt_alt__2495837629 sync.Once
func Get_Control_Alt_alt__2495837629() gopurs_runtime.Value {
	once_Control_Alt_alt__2495837629.Do(func() {
		cache_Control_Alt_alt__2495837629 = gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Alt_alt__2495837629(__eta_norm_1_0_box, __eta_norm_0_1_box)
})
	})
	return cache_Control_Alt_alt__2495837629
}

var cache_Control_Alt_alt__3445325604 gopurs_runtime.Value
var once_Control_Alt_alt__3445325604 sync.Once
func Get_Control_Alt_alt__3445325604() gopurs_runtime.Value {
	once_Control_Alt_alt__3445325604.Do(func() {
		cache_Control_Alt_alt__3445325604 = gopurs_runtime.Func2(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Alt_alt__3445325604(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta0_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta1_1_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Control_Alt_alt__3445325604
}

var cache_Control_Alt_alt__436560004 gopurs_runtime.Value
var once_Control_Alt_alt__436560004 sync.Once
func Get_Control_Alt_alt__436560004() gopurs_runtime.Value {
	once_Control_Alt_alt__436560004.Do(func() {
		cache_Control_Alt_alt__436560004 = gopurs_runtime.Func2(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Control_Alt_alt__436560004(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta0_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta1_1_box))
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Control_Alt_alt__436560004
}

type Constructor_Control_Alt_Alt[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}


//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f0041006c0074:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f0041006c0074005f0041006c0074
func init() {
	gopurs_runtime.StructGetters[4060500237] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Control_Alt_Alt[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "Functor0": return gopurs_runtime.Box(c.V0)
		case "alt": return gopurs_runtime.Box(c.V1)
		default: panic("Key not found in dictionary Constructor_Control_Alt_Alt: " + key)
		}
	}
}


func Call_Control_Alt_Alt_dollar_Dict(x_0 struct{
	Functor0 gopurs_runtime.Value
	alt gopurs_runtime.Value
/*gopurs:record-v1:2:00460075006e00630074006f00720030,0061006c0074*/
}) *Constructor_Control_Alt_Alt[gopurs_runtime.Value] {
return gopurs_runtime.CoerceToStruct[Constructor_Control_Alt_Alt[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				orig := x_0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f416c74_0, orig.Functor0, orig.alt)
				}())
}

func Call_Control_Alt_alt(dict_0 *Constructor_Control_Alt_Alt[gopurs_runtime.Value]) gopurs_runtime.Value {
return dict_0.V1
}

func Call_Control_Alt_alt__2495837629(__eta_norm_1_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
alt__2495837629:
for {
if false { continue alt__2495837629 }
var __eta_norm_1_0 gopurs_runtime.Value = __eta_norm_1_0_loop
_ = __eta_norm_1_0
var __eta_norm_0_1 gopurs_runtime.Value = __eta_norm_0_1_loop
_ = __eta_norm_0_1
return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Alt_Alt[gopurs_runtime.Value]](Get_PureScript_CST_Parser_Monad_altParser()).V1, __eta_norm_1_0, __eta_norm_0_1)
}
}

func Call_Control_Alt_alt__3445325604(__eta0_0_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value], __eta1_1_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
alt__3445325604:
for {
if false { continue alt__3445325604 }
var __eta0_0 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = __eta0_0_loop
_ = __eta0_0
var __eta1_1 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = __eta1_1_loop
_ = __eta1_1
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply2(Rebox_Control_Alt_3421983481_3904200120(gopurs_runtime.CoerceToStruct[Constructor_Control_Alt_Alt[gopurs_runtime.Value]](Get_Data_Maybe_altMaybe())).V1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__eta0_0)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__eta1_1)})
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Call_Control_Alt_alt__436560004(__eta0_0_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value], __eta1_1_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 bool} {
alt__436560004:
for {
if false { continue alt__436560004 }
var __eta0_0 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = __eta0_0_loop
_ = __eta0_0
var __eta1_1 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = __eta1_1_loop
_ = __eta1_1
return func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Apply2(Rebox_Control_Alt_3421983481_3904200120(gopurs_runtime.CoerceToStruct[Constructor_Control_Alt_Alt[gopurs_runtime.Value]](Get_Data_Maybe_altMaybe())).V1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__eta0_0)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__eta1_1)})
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
}
}

func Rebox_Control_Alt_3421983481_3904200120(in *Constructor_Control_Alt_Alt[gopurs_runtime.Value]) *Constructor_Control_Alt_Alt[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Control_Alt_Alt[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]])(unsafe.Pointer(in))
}



var GopursRecordKeys_436f6e74726f6c5f416c74_0 = gopurs_runtime.InternRecordKeys2("Functor0", "alt")
