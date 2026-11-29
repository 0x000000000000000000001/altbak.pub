package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Ansi_Output_go__append gopurs_runtime.Value
var once_Ansi_Output_go__append sync.Once
func Get_Ansi_Output_go__append() gopurs_runtime.Value {
	once_Ansi_Output_go__append.Do(func() {
		cache_Ansi_Output_go__append = Get_Data_Semigroup_append__1694605992()
	})
	return cache_Ansi_Output_go__append
}

var cache_Ansi_Output_pure gopurs_runtime.Value
var once_Ansi_Output_pure sync.Once
func Get_Ansi_Output_pure() gopurs_runtime.Value {
	once_Ansi_Output_pure.Do(func() {
		cache_Ansi_Output_pure = Rebox_Ansi_Output_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1
	})
	return cache_Ansi_Output_pure
}

var cache_Ansi_Output_withGraphics gopurs_runtime.Value
var once_Ansi_Output_withGraphics sync.Once
func Get_Ansi_Output_withGraphics() gopurs_runtime.Value {
	once_Ansi_Output_withGraphics.Do(func() {
		cache_Ansi_Output_withGraphics = gopurs_runtime.Func2(func(params_0_box gopurs_runtime.Value, text_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(Call_Ansi_Output_withGraphics(Rebox_Ansi_Output_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](params_0_box)), text_1_box.StrVal()))
})
	})
	return cache_Ansi_Output_withGraphics
}

var cache_Ansi_Output_underline gopurs_runtime.Value
var once_Ansi_Output_underline sync.Once
func Get_Ansi_Output_underline() gopurs_runtime.Value {
	once_Ansi_Output_underline.Do(func() {
		cache_Ansi_Output_underline = gopurs_runtime.Apply(Rebox_Ansi_Output_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, 3481139591}))})
	})
	return cache_Ansi_Output_underline
}

var cache_Ansi_Output_strikethrough gopurs_runtime.Value
var once_Ansi_Output_strikethrough sync.Once
func Get_Ansi_Output_strikethrough() gopurs_runtime.Value {
	once_Ansi_Output_strikethrough.Do(func() {
		cache_Ansi_Output_strikethrough = gopurs_runtime.Apply(Rebox_Ansi_Output_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, 2281939432}))})
	})
	return cache_Ansi_Output_strikethrough
}

var cache_Ansi_Output_italic gopurs_runtime.Value
var once_Ansi_Output_italic sync.Once
func Get_Ansi_Output_italic() gopurs_runtime.Value {
	once_Ansi_Output_italic.Do(func() {
		cache_Ansi_Output_italic = gopurs_runtime.Apply(Rebox_Ansi_Output_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, 3170196251}))})
	})
	return cache_Ansi_Output_italic
}

var cache_Ansi_Output_inverse gopurs_runtime.Value
var once_Ansi_Output_inverse sync.Once
func Get_Ansi_Output_inverse() gopurs_runtime.Value {
	once_Ansi_Output_inverse.Do(func() {
		cache_Ansi_Output_inverse = gopurs_runtime.Apply(Rebox_Ansi_Output_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, 1914318769}))})
	})
	return cache_Ansi_Output_inverse
}

var cache_Ansi_Output_foreground gopurs_runtime.Value
var once_Ansi_Output_foreground sync.Once
func Get_Ansi_Output_foreground() gopurs_runtime.Value {
	once_Ansi_Output_foreground.Do(func() {
		cache_Ansi_Output_foreground = gopurs_runtime.Func(func(c_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Output_3123684004_1293498952(Call_Ansi_Output_foreground(uint32(c_0_box.IntVal))))}
})
	})
	return cache_Ansi_Output_foreground
}

var cache_Ansi_Output_dim gopurs_runtime.Value
var once_Ansi_Output_dim sync.Once
func Get_Ansi_Output_dim() gopurs_runtime.Value {
	once_Ansi_Output_dim.Do(func() {
		cache_Ansi_Output_dim = gopurs_runtime.Apply(Rebox_Ansi_Output_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, 3080734401}))})
	})
	return cache_Ansi_Output_dim
}

var cache_Ansi_Output_bold gopurs_runtime.Value
var once_Ansi_Output_bold sync.Once
func Get_Ansi_Output_bold() gopurs_runtime.Value {
	once_Ansi_Output_bold.Do(func() {
		cache_Ansi_Output_bold = gopurs_runtime.Apply(Rebox_Ansi_Output_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, 2832962756}))})
	})
	return cache_Ansi_Output_bold
}

var cache_Ansi_Output_background gopurs_runtime.Value
var once_Ansi_Output_background sync.Once
func Get_Ansi_Output_background() gopurs_runtime.Value {
	once_Ansi_Output_background.Do(func() {
		cache_Ansi_Output_background = gopurs_runtime.Func(func(c_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Output_3123684004_1293498952(Call_Ansi_Output_background(uint32(c_0_box.IntVal))))}
})
	})
	return cache_Ansi_Output_background
}

func Call_Ansi_Output_withGraphics(params_0 *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value], text_1 string) string {
return gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(gopurs_runtime.Apply(Get_Ansi_Codes_escapeCodeToString(), gopurs_runtime.Value{Type: 9, IntVal: 2882975988, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Graphics{1, params_0}))}).StrVal(), text_1), gopurs_runtime.Apply(Get_Ansi_Codes_escapeCodeToString(), gopurs_runtime.Value{Type: 9, IntVal: 2882975988, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Graphics{1, Rebox_Ansi_Output_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply(Rebox_Ansi_Output_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 40780596, UnsafePtr: unsafe.Pointer(nil)})))}))}).StrVal())
}

func Call_Ansi_Output_foreground(c_0 uint32) *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] {
return Rebox_Ansi_Output_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply(Rebox_Ansi_Output_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 3414560906, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PForeground{1, c_0}))})))
}

func Call_Ansi_Output_background(c_0 uint32) *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] {
return Rebox_Ansi_Output_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply(Rebox_Ansi_Output_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 54934463, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PBackground{1, c_0}))})))
}

func Rebox_Ansi_Output_1293498952_3123684004(in *Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Ansi_Output_1439734649_2334388216(in *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) *Constructor_Control_Applicative_Applicative[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Control_Applicative_Applicative[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Ansi_Output_3123684004_1293498952(in *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}


