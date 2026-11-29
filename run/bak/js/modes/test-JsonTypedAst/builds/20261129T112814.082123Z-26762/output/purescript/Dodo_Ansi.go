package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Dodo_Ansi_go__append gopurs_runtime.Value
var once_Dodo_Ansi_go__append sync.Once
func Get_Dodo_Ansi_go__append() gopurs_runtime.Value {
	once_Dodo_Ansi_go__append.Do(func() {
		cache_Dodo_Ansi_go__append = Get_Data_Semigroup_append__1694605992()
	})
	return cache_Dodo_Ansi_go__append
}

var cache_Dodo_Ansi_pure gopurs_runtime.Value
var once_Dodo_Ansi_pure sync.Once
func Get_Dodo_Ansi_pure() gopurs_runtime.Value {
	once_Dodo_Ansi_pure.Do(func() {
		cache_Dodo_Ansi_pure = Rebox_Dodo_Ansi_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1
	})
	return cache_Dodo_Ansi_pure
}

var cache_Dodo_Ansi_eq gopurs_runtime.Value
var once_Dodo_Ansi_eq sync.Once
func Get_Dodo_Ansi_eq() gopurs_runtime.Value {
	once_Dodo_Ansi_eq.Do(func() {
		cache_Dodo_Ansi_eq = Get_Data_Eq_eq__2151755987()
	})
	return cache_Dodo_Ansi_eq
}

var cache_Dodo_Ansi_conj gopurs_runtime.Value
var once_Dodo_Ansi_conj sync.Once
func Get_Dodo_Ansi_conj() gopurs_runtime.Value {
	once_Dodo_Ansi_conj.Do(func() {
		cache_Dodo_Ansi_conj = Get_Data_HeytingAlgebra_conj__2421783737()
	})
	return cache_Dodo_Ansi_conj
}

var cache_Dodo_Ansi_notEq gopurs_runtime.Value
var once_Dodo_Ansi_notEq sync.Once
func Get_Dodo_Ansi_notEq() gopurs_runtime.Value {
	once_Dodo_Ansi_notEq.Do(func() {
		cache_Dodo_Ansi_notEq = Get_Data_Eq_notEq__1022983187()
	})
	return cache_Dodo_Ansi_notEq
}

var cache_Dodo_Ansi_AnsiBuffer gopurs_runtime.Value
var once_Dodo_Ansi_AnsiBuffer sync.Once
func Get_Dodo_Ansi_AnsiBuffer() gopurs_runtime.Value {
	once_Dodo_Ansi_AnsiBuffer.Do(func() {
		cache_Dodo_Ansi_AnsiBuffer = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_Dodo_Ansi_AnsiBuffer(func() struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
} {
					orig := x_0_box
					_ = orig
					clone := struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
}{}
					clone.current = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "current"))
					clone.output = gopurs_runtime.RecordGet(orig, "output").StrVal()
					clone.pending = Rebox_Dodo_Ansi_3094389156_470062885(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "pending")))
					clone.previous = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "previous"))
					return clone
				}())
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f416e7369_0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.current)}, gopurs_runtime.Str(orig.output), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Ansi_470062885_3094389156(orig.pending))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.previous)})
				}()
})
	})
	return cache_Dodo_Ansi_AnsiBuffer
}

var cache_Dodo_Ansi_underline gopurs_runtime.Value
var once_Dodo_Ansi_underline sync.Once
func Get_Dodo_Ansi_underline() gopurs_runtime.Value {
	once_Dodo_Ansi_underline.Do(func() {
		cache_Dodo_Ansi_underline = gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Dodo_Internal_notEmpty(), Get_Dodo_Internal_Annotate(), gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, 3481139591}))})
	})
	return cache_Dodo_Ansi_underline
}

var cache_Dodo_Ansi_strikethrough gopurs_runtime.Value
var once_Dodo_Ansi_strikethrough sync.Once
func Get_Dodo_Ansi_strikethrough() gopurs_runtime.Value {
	once_Dodo_Ansi_strikethrough.Do(func() {
		cache_Dodo_Ansi_strikethrough = gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Dodo_Internal_notEmpty(), Get_Dodo_Internal_Annotate(), gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, 2281939432}))})
	})
	return cache_Dodo_Ansi_strikethrough
}

var cache_Dodo_Ansi_reset gopurs_runtime.Value
var once_Dodo_Ansi_reset sync.Once
func Get_Dodo_Ansi_reset() gopurs_runtime.Value {
	once_Dodo_Ansi_reset.Do(func() {
		cache_Dodo_Ansi_reset = gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Dodo_Internal_notEmpty(), Get_Dodo_Internal_Annotate(), gopurs_runtime.Value{Type: 9, IntVal: 40780596, UnsafePtr: unsafe.Pointer(nil)})
	})
	return cache_Dodo_Ansi_reset
}

var cache_Dodo_Ansi_italic gopurs_runtime.Value
var once_Dodo_Ansi_italic sync.Once
func Get_Dodo_Ansi_italic() gopurs_runtime.Value {
	once_Dodo_Ansi_italic.Do(func() {
		cache_Dodo_Ansi_italic = gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Dodo_Internal_notEmpty(), Get_Dodo_Internal_Annotate(), gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, 3170196251}))})
	})
	return cache_Dodo_Ansi_italic
}

var cache_Dodo_Ansi_inverse gopurs_runtime.Value
var once_Dodo_Ansi_inverse sync.Once
func Get_Dodo_Ansi_inverse() gopurs_runtime.Value {
	once_Dodo_Ansi_inverse.Do(func() {
		cache_Dodo_Ansi_inverse = gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Dodo_Internal_notEmpty(), Get_Dodo_Internal_Annotate(), gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, 1914318769}))})
	})
	return cache_Dodo_Ansi_inverse
}

var cache_Dodo_Ansi_foreground gopurs_runtime.Value
var once_Dodo_Ansi_foreground sync.Once
func Get_Dodo_Ansi_foreground() gopurs_runtime.Value {
	once_Dodo_Ansi_foreground.Do(func() {
		cache_Dodo_Ansi_foreground = gopurs_runtime.Func(func(color_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Ansi_foreground(uint32(color_0_box.IntVal))
})
	})
	return cache_Dodo_Ansi_foreground
}

var cache_Dodo_Ansi_dim gopurs_runtime.Value
var once_Dodo_Ansi_dim sync.Once
func Get_Dodo_Ansi_dim() gopurs_runtime.Value {
	once_Dodo_Ansi_dim.Do(func() {
		cache_Dodo_Ansi_dim = gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Dodo_Internal_notEmpty(), Get_Dodo_Internal_Annotate(), gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, 3080734401}))})
	})
	return cache_Dodo_Ansi_dim
}

var cache_Dodo_Ansi_bold gopurs_runtime.Value
var once_Dodo_Ansi_bold sync.Once
func Get_Dodo_Ansi_bold() gopurs_runtime.Value {
	once_Dodo_Ansi_bold.Do(func() {
		cache_Dodo_Ansi_bold = gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Dodo_Internal_notEmpty(), Get_Dodo_Internal_Annotate(), gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, 2832962756}))})
	})
	return cache_Dodo_Ansi_bold
}

var cache_Dodo_Ansi_background gopurs_runtime.Value
var once_Dodo_Ansi_background sync.Once
func Get_Dodo_Ansi_background() gopurs_runtime.Value {
	once_Dodo_Ansi_background.Do(func() {
		cache_Dodo_Ansi_background = gopurs_runtime.Func(func(color_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Ansi_background(uint32(color_0_box.IntVal))
})
	})
	return cache_Dodo_Ansi_background
}

var cache_Dodo_Ansi_ansiGraphics gopurs_runtime.Value
var once_Dodo_Ansi_ansiGraphics sync.Once
func Get_Dodo_Ansi_ansiGraphics() gopurs_runtime.Value {
	once_Dodo_Ansi_ansiGraphics.Do(func() {
		cache_Dodo_Ansi_ansiGraphics = func() gopurs_runtime.Value {
// TAST (Let): getPendingGraphics__1201184251_0_0 shape=App(Var) bindingType=(Func [(ADT ["Data","List","Types","List"] [(ADT ["Ansi","Codes","GraphicsParam"] [])])] (ADT ["Data","Maybe","Maybe"] [(ADT ["Data","NonEmpty","NonEmpty"] [(ADT ["Data","List","Types","List"] []), (ADT ["Ansi","Codes","GraphicsParam"] [])])]))
getPendingGraphics__1201184251_0_0 := gopurs_runtime.Apply2(Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_List_NonEmpty_fromList(), gopurs_runtime.Func(func(v1_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (v1_0.Type == 9 && v1_0.IntVal == 930809136 && v1_0.UnsafePtr != nil) {
__t1 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer((&Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 40780596, UnsafePtr: unsafe.Pointer(nil)}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v1_0.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]((*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v1_0.UnsafePtr).V0.UnsafePtr).V1)}))}}))}, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
}
end_branch_1:
return __t1
}))
_ = getPendingGraphics__1201184251_0_0
// TAST (Let): getCurrentGraphics__3849873915_1_2 shape=App(Var) bindingType=(Func [(ADT ["Data","List","Types","List"] [(ADT ["Ansi","Codes","GraphicsParam"] [])])] (ADT ["Data","List","Types","List"] [(ADT ["Ansi","Codes","GraphicsParam"] [])]))
getCurrentGraphics__3849873915_1_2 := gopurs_runtime.Apply2(Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Data_List_takeWhile__908444224(gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqGraphicsParam()).V0, v_1, gopurs_runtime.Value{Type: 9, IntVal: 40780596, UnsafePtr: unsafe.Pointer(nil)}).IntVal) != (0)) != (true))
})), gopurs_runtime.Apply2(Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Data_List_nubByEq__1321777856(), gopurs_runtime.Func2(func(v_1 gopurs_runtime.Value, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t19 gopurs_runtime.Value
{
if (v_1.Type == 9 && v_1.IntVal == 40780596) {
__t19 = gopurs_runtime.Bool((v1_2.Type == 9 && v1_2.IntVal == 40780596))
goto end_branch_19
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 3414560906) {
__t19 = gopurs_runtime.Bool((v1_2.Type == 9 && v1_2.IntVal == 3414560906))
goto end_branch_19
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 54934463) {
__t19 = gopurs_runtime.Bool((v1_2.Type == 9 && v1_2.IntVal == 54934463))
goto end_branch_19
} else {

}
}
{
var __t_and_18 bool = false
if (v_1.Type == 9 && v_1.IntVal == 1107598066) {
var __t_and_17 bool = false
if (v1_2.Type == 9 && v1_2.IntVal == 1107598066) {
var __t16 bool
{
var __t_tag_6 uint32 = (*Constructor_Ansi_Codes_PMode)(v_1.UnsafePtr).V0
_ = __t_tag_6
if (uint32(__t_tag_6) == 2832962756) {
var __t_tag_7 uint32 = (*Constructor_Ansi_Codes_PMode)(v1_2.UnsafePtr).V0
_ = __t_tag_7
__t16 = (uint32(__t_tag_7) == 2832962756)
goto end_branch_16
} else {

}
}
{
var __t_tag_8 uint32 = (*Constructor_Ansi_Codes_PMode)(v_1.UnsafePtr).V0
_ = __t_tag_8
if (uint32(__t_tag_8) == 3080734401) {
var __t_tag_9 uint32 = (*Constructor_Ansi_Codes_PMode)(v1_2.UnsafePtr).V0
_ = __t_tag_9
__t16 = (uint32(__t_tag_9) == 3080734401)
goto end_branch_16
} else {

}
}
{
var __t_tag_10 uint32 = (*Constructor_Ansi_Codes_PMode)(v_1.UnsafePtr).V0
_ = __t_tag_10
if (uint32(__t_tag_10) == 3170196251) {
var __t_tag_11 uint32 = (*Constructor_Ansi_Codes_PMode)(v1_2.UnsafePtr).V0
_ = __t_tag_11
__t16 = (uint32(__t_tag_11) == 3170196251)
goto end_branch_16
} else {

}
}
{
var __t_tag_12 uint32 = (*Constructor_Ansi_Codes_PMode)(v_1.UnsafePtr).V0
_ = __t_tag_12
if (uint32(__t_tag_12) == 3481139591) {
var __t_tag_13 uint32 = (*Constructor_Ansi_Codes_PMode)(v1_2.UnsafePtr).V0
_ = __t_tag_13
__t16 = (uint32(__t_tag_13) == 3481139591)
goto end_branch_16
} else {

}
}
{
var __t_tag_14 uint32 = (*Constructor_Ansi_Codes_PMode)(v_1.UnsafePtr).V0
_ = __t_tag_14
if (uint32(__t_tag_14) == 1914318769) {
var __t_tag_15 uint32 = (*Constructor_Ansi_Codes_PMode)(v1_2.UnsafePtr).V0
_ = __t_tag_15
__t16 = (uint32(__t_tag_15) == 1914318769)
goto end_branch_16
} else {

}
}
{
var __t_tag_3 uint32 = (*Constructor_Ansi_Codes_PMode)(v_1.UnsafePtr).V0
_ = __t_tag_3
var __t_and_5 bool = false
if (uint32(__t_tag_3) == 2281939432) {
var __t_tag_4 uint32 = (*Constructor_Ansi_Codes_PMode)(v1_2.UnsafePtr).V0
_ = __t_tag_4
__t_and_5 = (uint32(__t_tag_4) == 2281939432)
} else {

}
__t16 = __t_and_5
}
end_branch_16:
__t_and_17 = __t16
} else {

}
__t_and_18 = __t_and_17
} else {

}
__t19 = gopurs_runtime.Bool(__t_and_18)
}
end_branch_19:
return __t19
})), Get_Data_List_reverse()))
_ = getCurrentGraphics__3849873915_1_2
return func() gopurs_runtime.Value {
				orig := struct{
	emptyBuffer struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
}
	enterAnnotation gopurs_runtime.Value
	flushBuffer gopurs_runtime.Value
	leaveAnnotation gopurs_runtime.Value
	writeBreak gopurs_runtime.Value
	writeIndent gopurs_runtime.Value
	writeText gopurs_runtime.Value
/*gopurs:record-v1:7:0065006d007000740079004200750066006600650072,0065006e0074006500720041006e006e006f0074006100740069006f006e,0066006c007500730068004200750066006600650072,006c00650061007600650041006e006e006f0074006100740069006f006e,007700720069007400650042007200650061006b,007700720069007400650049006e00640065006e0074,007700720069007400650054006500780074*/
}{struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
}{(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), "", Rebox_Dodo_Ansi_3094389156_470062885(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}())), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(a_2 gopurs_runtime.Value, as_3 gopurs_runtime.Value, v_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): current_5_20 shape=App(Other) bindingType=(ADT ["Data","List","Types","List"] [(ADT ["Ansi","Codes","GraphicsParam"] [])])
current_5_20 := gopurs_runtime.Apply(getCurrentGraphics__3849873915_1_2, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, a_2, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](as_3)}))})
_ = current_5_20
return gopurs_runtime.RecordUpdate3(v_4, "pending", gopurs_runtime.Apply(getPendingGraphics__1201184251_0_0, current_5_20), "current", current_5_20, "previous", gopurs_runtime.RecordGet(v_4, "current"))
}), func(a_2 gopurs_runtime.Value, as_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v_4 struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
}) gopurs_runtime.Value {
// TAST (Let): current_5_21 shape=App(Other) bindingType=(ADT ["Data","List","Types","List"] [(ADT ["Ansi","Codes","GraphicsParam"] [])])
current_5_21 := gopurs_runtime.Apply(getCurrentGraphics__3849873915_1_2, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, a_2, as_3}))})
_ = current_5_21
return func() gopurs_runtime.Value {
				orig := func() struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
} {
clone := v_4
clone.pending = Rebox_Dodo_Ansi_3094389156_470062885(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(getPendingGraphics__1201184251_0_0, current_5_21)))
clone.current = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](current_5_21)
clone.previous = v_4.current
return clone
}()
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f416e7369_0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.current)}, gopurs_runtime.Str(orig.output), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Ansi_470062885_3094389156(orig.pending))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.previous)})
				}()
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(ansiBuffer_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t24 gopurs_runtime.Value
{
var __t_tag_22 gopurs_runtime.Value = gopurs_runtime.RecordGet(ansiBuffer_2, "pending")
_ = __t_tag_22
if (__t_tag_22.Type == 9 && __t_tag_22.IntVal == 930809136 && __t_tag_22.UnsafePtr == nil) {
__t24 = gopurs_runtime.RecordGet(ansiBuffer_2, "output")
goto end_branch_24
} else {

}
}
{
var __t_tag_23 gopurs_runtime.Value = gopurs_runtime.RecordGet(ansiBuffer_2, "pending")
_ = __t_tag_23
if (__t_tag_23.Type == 9 && __t_tag_23.IntVal == 930809136 && __t_tag_23.UnsafePtr != nil) {
__t24 = gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.RecordGet(ansiBuffer_2, "output").StrVal(), gopurs_runtime.Apply(Get_Ansi_Codes_escapeCodeToString(), gopurs_runtime.Value{Type: 9, IntVal: 2882975988, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Graphics{1, Rebox_Dodo_Ansi_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]]((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(gopurs_runtime.RecordGet(ansiBuffer_2, "pending").UnsafePtr).V0))}))}).StrVal()))
goto end_branch_24
} else {

}
}
{
__t24 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_24:
return __t24
}), func(ansiBuffer_2 struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
}) gopurs_runtime.Value {
var __t27 gopurs_runtime.Value
{
var __t_tag_25 *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]] = ansiBuffer_2.pending
_ = __t_tag_25
if (__t_tag_25 == nil) {
__t27 = gopurs_runtime.Str(ansiBuffer_2.output)
goto end_branch_27
} else {

}
}
{
var __t_tag_26 *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]] = ansiBuffer_2.pending
_ = __t_tag_26
if (__t_tag_26 != nil) {
__t27 = gopurs_runtime.Str(gopurs_runtime.ConcatString(ansiBuffer_2.output, gopurs_runtime.Apply(Get_Ansi_Codes_escapeCodeToString(), gopurs_runtime.Value{Type: 9, IntVal: 2882975988, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Graphics{1, (ansiBuffer_2.pending).V0}))}).StrVal()))
goto end_branch_27
} else {

}
}
{
__t27 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_27:
return __t27
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(v_2 gopurs_runtime.Value, as_3 gopurs_runtime.Value, v1_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): current_5_28 shape=App(Other) bindingType=(ADT ["Data","List","Types","List"] [(ADT ["Ansi","Codes","GraphicsParam"] [])])
current_5_28 := gopurs_runtime.Apply(getCurrentGraphics__3849873915_1_2, as_3)
_ = current_5_28
// TAST (Let): __local_var_6_29 shape=App(Other) bindingType=Any
__local_var_6_29 := gopurs_runtime.Apply(getPendingGraphics__1201184251_0_0, current_5_28)
_ = __local_var_6_29
var __t30 gopurs_runtime.Value
{
if (__local_var_6_29.Type == 9 && __local_var_6_29.IntVal == 930809136 && __local_var_6_29.UnsafePtr == nil) {
__t30 = gopurs_runtime.Apply(Rebox_Dodo_Ansi_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 40780596, UnsafePtr: unsafe.Pointer(nil)})
goto end_branch_30
} else {

}
}
{
if (__local_var_6_29.Type == 9 && __local_var_6_29.IntVal == 930809136 && __local_var_6_29.UnsafePtr != nil) {
__t30 = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_6_29.UnsafePtr).V0
goto end_branch_30
} else {

}
}
{
__t30 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_30:
return gopurs_runtime.RecordUpdate3(v1_4, "pending", gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Ansi_470062885_3094389156(Rebox_Dodo_Ansi_3094389156_470062885(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{__t30, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))))}, "current", current_5_28, "previous", gopurs_runtime.RecordGet(v1_4, "current"))
}), func(v_2 gopurs_runtime.Value, as_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_4 struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
}) gopurs_runtime.Value {
// TAST (Let): current_5_31 shape=App(Other) bindingType=(ADT ["Data","List","Types","List"] [(ADT ["Ansi","Codes","GraphicsParam"] [])])
current_5_31 := gopurs_runtime.Apply(getCurrentGraphics__3849873915_1_2, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(as_3)})
_ = current_5_31
// TAST (Let): __local_var_6_32 shape=App(Other) bindingType=Any
__local_var_6_32 := gopurs_runtime.Apply(getPendingGraphics__1201184251_0_0, current_5_31)
_ = __local_var_6_32
var __t33 gopurs_runtime.Value
{
if (__local_var_6_32.Type == 9 && __local_var_6_32.IntVal == 930809136 && __local_var_6_32.UnsafePtr == nil) {
__t33 = gopurs_runtime.Apply(Rebox_Dodo_Ansi_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 40780596, UnsafePtr: unsafe.Pointer(nil)})
goto end_branch_33
} else {

}
}
{
if (__local_var_6_32.Type == 9 && __local_var_6_32.IntVal == 930809136 && __local_var_6_32.UnsafePtr != nil) {
__t33 = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_6_32.UnsafePtr).V0
goto end_branch_33
} else {

}
}
{
__t33 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_33:
return func() gopurs_runtime.Value {
				orig := func() struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
} {
clone := v1_4
clone.pending = Rebox_Dodo_Ansi_3094389156_470062885(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{__t33, true}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
clone.current = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](current_5_31)
clone.previous = v1_4.current
return clone
}()
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f416e7369_0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.current)}, gopurs_runtime.Str(orig.output), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Ansi_470062885_3094389156(orig.pending))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.previous)})
				}()
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): pending_3_34 shape=App(Other) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","NonEmpty","NonEmpty"] [(ADT ["Data","List","Types","List"] []), (ADT ["Ansi","Codes","GraphicsParam"] [])])])
pending_3_34 := gopurs_runtime.Apply(getPendingGraphics__1201184251_0_0, gopurs_runtime.RecordGet(v_2, "current"))
_ = pending_3_34
var __t38 string
{
var __t35 bool
{
if (pending_3_34.Type == 9 && pending_3_34.IntVal == 930809136 && pending_3_34.UnsafePtr == nil) {
__t35 = true
goto end_branch_35
} else {

}
}
{
if (pending_3_34.Type == 9 && pending_3_34.IntVal == 930809136 && pending_3_34.UnsafePtr != nil) {
__t35 = false
goto end_branch_35
} else {

}
}
{
__t35 = (func() gopurs_runtime.Value { panic("Failed pattern match") }().IntVal) != (0)
}
end_branch_35:
var __t_and_37 bool = false
if __t35 {
var __t_tag_36 gopurs_runtime.Value = gopurs_runtime.RecordGet(v_2, "previous")
_ = __t_tag_36
__t_and_37 = (__t_tag_36.Type == 9 && __t_tag_36.IntVal == 1358893437 && __t_tag_36.UnsafePtr == nil)
} else {

}
if __t_and_37 {
__t38 = gopurs_runtime.ConcatString(gopurs_runtime.RecordGet(v_2, "output").StrVal(), "\x0a")
goto end_branch_38
} else {

}
}
__t38 = Call_Dodo_Ansi___gopurs_cold_branch_0(v_2)
end_branch_38:
return gopurs_runtime.RecordUpdate2(v_2, "output", gopurs_runtime.Str(__t38), "pending", pending_3_34)
}), func(v_2 struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
}) gopurs_runtime.Value {
// TAST (Let): pending_3_39 shape=App(Other) bindingType=(ADT ["Data","Maybe","Maybe"] [(ADT ["Data","NonEmpty","NonEmpty"] [(ADT ["Data","List","Types","List"] []), (ADT ["Ansi","Codes","GraphicsParam"] [])])])
pending_3_39 := gopurs_runtime.Apply(getPendingGraphics__1201184251_0_0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(v_2.current)})
_ = pending_3_39
var __t43 string
{
var __t40 bool
{
if (pending_3_39.Type == 9 && pending_3_39.IntVal == 930809136 && pending_3_39.UnsafePtr == nil) {
__t40 = true
goto end_branch_40
} else {

}
}
{
if (pending_3_39.Type == 9 && pending_3_39.IntVal == 930809136 && pending_3_39.UnsafePtr != nil) {
__t40 = false
goto end_branch_40
} else {

}
}
{
__t40 = (func() gopurs_runtime.Value { panic("Failed pattern match") }().IntVal) != (0)
}
end_branch_40:
var __t_and_42 bool = false
if __t40 {
var __t_tag_41 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2.previous
_ = __t_tag_41
__t_and_42 = (__t_tag_41 == nil)
} else {

}
if __t_and_42 {
__t43 = gopurs_runtime.ConcatString(v_2.output, "\x0a")
goto end_branch_43
} else {

}
}
__t43 = Call_Dodo_Ansi___gopurs_cold_branch_1(v_2)
end_branch_43:
return func() gopurs_runtime.Value {
				orig := func() struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
} {
clone := v_2
clone.output = __t43
clone.pending = Rebox_Dodo_Ansi_3094389156_470062885(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](pending_3_39))
return clone
}()
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f416e7369_0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.current)}, gopurs_runtime.Str(orig.output), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Ansi_470062885_3094389156(orig.pending))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.previous)})
				}()
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(v_2 gopurs_runtime.Value, text_3 gopurs_runtime.Value, v1_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.RecordUpdate1(v1_4, "output", gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.RecordGet(v1_4, "output").StrVal(), text_3.StrVal())))
}), func(v_2 int64, text_3 string, v1_4 struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
}) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := func() struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
} {
clone := v1_4
clone.output = gopurs_runtime.ConcatString(v1_4.output, text_3)
return clone
}()
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f416e7369_0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.current)}, gopurs_runtime.Str(orig.output), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Ansi_470062885_3094389156(orig.pending))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.previous)})
				}()
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(v_2 gopurs_runtime.Value, text_3 gopurs_runtime.Value, output_4 gopurs_runtime.Value) gopurs_runtime.Value {
var __t47 gopurs_runtime.Value
{
var __t_tag_45 gopurs_runtime.Value = gopurs_runtime.RecordGet(output_4, "pending")
_ = __t_tag_45
if (__t_tag_45.Type == 9 && __t_tag_45.IntVal == 930809136 && __t_tag_45.UnsafePtr == nil) {
__t47 = output_4
goto end_branch_47
} else {

}
}
{
var __t_tag_46 gopurs_runtime.Value = gopurs_runtime.RecordGet(output_4, "pending")
_ = __t_tag_46
if (__t_tag_46.Type == 9 && __t_tag_46.IntVal == 930809136 && __t_tag_46.UnsafePtr != nil) {
__t47 = gopurs_runtime.RecordUpdate2(output_4, "output", gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.RecordGet(output_4, "output").StrVal(), gopurs_runtime.Apply(Get_Ansi_Codes_escapeCodeToString(), gopurs_runtime.Value{Type: 9, IntVal: 2882975988, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Graphics{1, Rebox_Dodo_Ansi_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]]((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(gopurs_runtime.RecordGet(output_4, "pending").UnsafePtr).V0))}))}).StrVal())), "pending", gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Ansi_470062885_3094389156(Rebox_Dodo_Ansi_3094389156_470062885(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))))})
goto end_branch_47
} else {

}
}
{
__t47 = func() gopurs_runtime.Value {
				orig := func() struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
} { panic("Failed pattern match") }()
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f416e7369_0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.current)}, gopurs_runtime.Str(orig.output), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Ansi_470062885_3094389156(orig.pending))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.previous)})
				}()
}
end_branch_47:
// TAST (Let): __local_var_5_44 shape=Branch(Other, Other, def=Other) bindingType=(Record (Row [output: String, pending: (ADT ["Data","Maybe","Maybe"] [(ADT ["Data","NonEmpty","NonEmpty"] [(ADT ["Data","List","Types","List"] []), (ADT ["Ansi","Codes","GraphicsParam"] [])])]), current: (ADT ["Data","List","Types","List"] [(ADT ["Ansi","Codes","GraphicsParam"] [])]), previous: (ADT ["Data","List","Types","List"] [(ADT ["Ansi","Codes","GraphicsParam"] [])])] Empty))
__local_var_5_44 := __t47
_ = __local_var_5_44
return gopurs_runtime.RecordUpdate2(__local_var_5_44, "output", gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.RecordGet(__local_var_5_44, "output").StrVal(), text_3.StrVal())), "previous", gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
}), func(v_2 int64, text_3 string, output_4 struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
}) gopurs_runtime.Value {
var __t51 struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
}
{
var __t_tag_49 *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]] = output_4.pending
_ = __t_tag_49
if (__t_tag_49 == nil) {
__t51 = output_4
goto end_branch_51
} else {

}
}
{
var __t_tag_50 *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]] = output_4.pending
_ = __t_tag_50
if (__t_tag_50 != nil) {
__t51 = func() struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
} {
clone := output_4
clone.output = gopurs_runtime.ConcatString(output_4.output, gopurs_runtime.Apply(Get_Ansi_Codes_escapeCodeToString(), gopurs_runtime.Value{Type: 9, IntVal: 2882975988, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Graphics{1, (output_4.pending).V0}))}).StrVal())
clone.pending = Rebox_Dodo_Ansi_3094389156_470062885(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))
return clone
}()
goto end_branch_51
} else {

}
}
{
__t51 = func() struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
} { panic("Failed pattern match") }()
}
end_branch_51:
// TAST (Let): __local_var_5_48 shape=Branch(Other, Other, def=Other) bindingType=(Record (Row [output: String, pending: (ADT ["Data","Maybe","Maybe"] [(ADT ["Data","NonEmpty","NonEmpty"] [(ADT ["Data","List","Types","List"] []), (ADT ["Ansi","Codes","GraphicsParam"] [])])]), current: (ADT ["Data","List","Types","List"] [(ADT ["Ansi","Codes","GraphicsParam"] [])]), previous: (ADT ["Data","List","Types","List"] [(ADT ["Ansi","Codes","GraphicsParam"] [])])] Empty))
__local_var_5_48 := __t51
_ = __local_var_5_48
return func() gopurs_runtime.Value {
				orig := func() struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
} {
clone := __local_var_5_48
clone.output = gopurs_runtime.ConcatString(__local_var_5_48.output, text_3)
clone.previous = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
return clone
}()
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f416e7369_0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.current)}, gopurs_runtime.Str(orig.output), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Ansi_470062885_3094389156(orig.pending))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.previous)})
				}()
})}
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"emptyBuffer", "enterAnnotation", "flushBuffer", "leaveAnnotation", "writeBreak", "writeIndent", "writeText"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
				orig := orig.emptyBuffer
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f416e7369_0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.current)}, gopurs_runtime.Str(orig.output), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Ansi_470062885_3094389156(orig.pending))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.previous)})
				}(), orig.enterAnnotation, orig.flushBuffer, orig.leaveAnnotation, orig.writeBreak, orig.writeIndent, orig.writeText})
				}()
}()
	})
	return cache_Dodo_Ansi_ansiGraphics
}

func Call_Dodo_Ansi_AnsiBuffer(x_0 struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
}) struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
} {
return x_0
}

func Call_Dodo_Ansi_foreground(color_0 uint32) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Dodo_Internal_notEmpty(), Get_Dodo_Internal_Annotate(), gopurs_runtime.Value{Type: 9, IntVal: 3414560906, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PForeground{1, color_0}))})
}

func Call_Dodo_Ansi_background(color_0 uint32) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Dodo_Internal_notEmpty(), Get_Dodo_Internal_Annotate(), gopurs_runtime.Value{Type: 9, IntVal: 54934463, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PBackground{1, color_0}))})
}

//go:noinline
func Call_Dodo_Ansi___gopurs_cold_branch_0(cold_arg_0 gopurs_runtime.Value) string {
return gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(gopurs_runtime.RecordGet(cold_arg_0, "output").StrVal(), gopurs_runtime.Apply(Get_Ansi_Codes_escapeCodeToString(), gopurs_runtime.Value{Type: 9, IntVal: 2882975988, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Graphics{1, Rebox_Dodo_Ansi_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply(Rebox_Dodo_Ansi_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 40780596, UnsafePtr: unsafe.Pointer(nil)})))}))}).StrVal()), "\x0a")
}

//go:noinline
func Call_Dodo_Ansi___gopurs_cold_branch_1(cold_arg_0 struct{
	current *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	output string
	pending *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]
	previous *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:4:00630075007200720065006e0074,006f00750074007000750074,00700065006e00640069006e0067,00700072006500760069006f00750073*/
}) string {
return gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(cold_arg_0.output, gopurs_runtime.Apply(Get_Ansi_Codes_escapeCodeToString(), gopurs_runtime.Value{Type: 9, IntVal: 2882975988, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Graphics{1, Rebox_Dodo_Ansi_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply(Rebox_Dodo_Ansi_1439734649_2334388216(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_List_Types_applicativeNonEmptyList())).V1, gopurs_runtime.Value{Type: 9, IntVal: 40780596, UnsafePtr: unsafe.Pointer(nil)})))}))}).StrVal()), "\x0a")
}

func Rebox_Dodo_Ansi_1293498952_3123684004(in *Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Dodo_Ansi_1439734649_2334388216(in *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) *Constructor_Control_Applicative_Applicative[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Control_Applicative_Applicative[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Dodo_Ansi_3094389156_470062885(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]{}
		out.V0 = Rebox_Dodo_Ansi_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
	return out
}

func Rebox_Dodo_Ansi_3123684004_1293498952(in *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Dodo_Ansi_470062885_3094389156(in *Constructor_Data_Maybe_Just[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Ansi_3123684004_1293498952(in.V0))}
	return out
}



var GopursRecordKeys_446f646f5f416e7369_0 = gopurs_runtime.InternRecordKeys4("current", "output", "pending", "previous")
