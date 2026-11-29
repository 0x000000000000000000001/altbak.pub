package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_PureScript_CST_TokenStream_TokenEOF gopurs_runtime.Value
var once_PureScript_CST_TokenStream_TokenEOF sync.Once
func Get_PureScript_CST_TokenStream_TokenEOF() gopurs_runtime.Value {
	once_PureScript_CST_TokenStream_TokenEOF.Do(func() {
		cache_PureScript_CST_TokenStream_TokenEOF = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3025356572, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_TokenStream_TokenEOF{1, func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := value0
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}(), gopurs_runtime.ArrayValues(value1)}))}
})
})
	})
	return cache_PureScript_CST_TokenStream_TokenEOF
}

var cache_PureScript_CST_TokenStream_TokenError gopurs_runtime.Value
var once_PureScript_CST_TokenStream_TokenError sync.Once
func Get_PureScript_CST_TokenStream_TokenError() gopurs_runtime.Value {
	once_PureScript_CST_TokenStream_TokenError.Do(func() {
		cache_PureScript_CST_TokenStream_TokenError = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4172345992, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_TokenStream_TokenError{1, func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := value0
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}(), value1, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](value2), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](value3)}))}
})
})
})
})
	})
	return cache_PureScript_CST_TokenStream_TokenError
}

var cache_PureScript_CST_TokenStream_TokenCons gopurs_runtime.Value
var once_PureScript_CST_TokenStream_TokenCons sync.Once
func Get_PureScript_CST_TokenStream_TokenCons() gopurs_runtime.Value {
	once_PureScript_CST_TokenStream_TokenCons.Do(func() {
		cache_PureScript_CST_TokenStream_TokenCons = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 55948097, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_TokenStream_TokenCons{1, func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := value0
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}(), func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := value1
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}(), value2, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](value3)}))}
})
})
})
})
	})
	return cache_PureScript_CST_TokenStream_TokenCons
}

var cache_PureScript_CST_TokenStream_TokenStream gopurs_runtime.Value
var once_PureScript_CST_TokenStream_TokenStream sync.Once
func Get_PureScript_CST_TokenStream_TokenStream() gopurs_runtime.Value {
	once_PureScript_CST_TokenStream_TokenStream.Do(func() {
		cache_PureScript_CST_TokenStream_TokenStream = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_CST_TokenStream_TokenStream(x_0_box)
})
	})
	return cache_PureScript_CST_TokenStream_TokenStream
}

var cache_PureScript_CST_TokenStream_newtypeTokenStream gopurs_runtime.Value
var once_PureScript_CST_TokenStream_newtypeTokenStream sync.Once
func Get_PureScript_CST_TokenStream_newtypeTokenStream() gopurs_runtime.Value {
	once_PureScript_CST_TokenStream_newtypeTokenStream.Do(func() {
		cache_PureScript_CST_TokenStream_newtypeTokenStream = gopurs_runtime.Value{Type: 9, IntVal: 3322196858, UnsafePtr: unsafe.Pointer((&Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{}
})}))}
	})
	return cache_PureScript_CST_TokenStream_newtypeTokenStream
}

var cache_PureScript_CST_TokenStream_step gopurs_runtime.Value
var once_PureScript_CST_TokenStream_step sync.Once
func Get_PureScript_CST_TokenStream_step() gopurs_runtime.Value {
	once_PureScript_CST_TokenStream_step.Do(func() {
		cache_PureScript_CST_TokenStream_step = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Lazy_force(), Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{})))
	})
	return cache_PureScript_CST_TokenStream_step
}

var cache_PureScript_CST_TokenStream_unwindLayout gopurs_runtime.Value
var once_PureScript_CST_TokenStream_unwindLayout sync.Once
func Get_PureScript_CST_TokenStream_unwindLayout() gopurs_runtime.Value {
	once_PureScript_CST_TokenStream_unwindLayout.Do(func() {
		cache_PureScript_CST_TokenStream_unwindLayout = gopurs_runtime.Func2(func(pos_0_box gopurs_runtime.Value, eof_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_CST_TokenStream_unwindLayout(func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := pos_0_box
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}(), eof_1_box)
})
	})
	return cache_PureScript_CST_TokenStream_unwindLayout
}

var cache_PureScript_CST_TokenStream_layoutStack gopurs_runtime.Value
var once_PureScript_CST_TokenStream_layoutStack sync.Once
func Get_PureScript_CST_TokenStream_layoutStack() gopurs_runtime.Value {
	once_PureScript_CST_TokenStream_layoutStack.Do(func() {
		cache_PureScript_CST_TokenStream_layoutStack = gopurs_runtime.Func(func(stream_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_PureScript_CST_TokenStream_layoutStack(stream_0_box))}
})
	})
	return cache_PureScript_CST_TokenStream_layoutStack
}

var cache_PureScript_CST_TokenStream_consTokens gopurs_runtime.Value
var once_PureScript_CST_TokenStream_consTokens sync.Once
func Get_PureScript_CST_TokenStream_consTokens() gopurs_runtime.Value {
	once_PureScript_CST_TokenStream_consTokens.Do(func() {
		cache_PureScript_CST_TokenStream_consTokens = gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_CST_TokenStream_consTokens(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
})
	})
	return cache_PureScript_CST_TokenStream_consTokens
}

var cache_PureScript_CST_TokenStream_consTokens__2719472569 gopurs_runtime.Value
var once_PureScript_CST_TokenStream_consTokens__2719472569 sync.Once
func Get_PureScript_CST_TokenStream_consTokens__2719472569() gopurs_runtime.Value {
	once_PureScript_CST_TokenStream_consTokens__2719472569.Do(func() {
		cache_PureScript_CST_TokenStream_consTokens__2719472569 = gopurs_runtime.Func2(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_PureScript_CST_TokenStream_consTokens__2719472569(__eta0_0_box, Rebox_PureScript_CST_TokenStream_138441832_354384673(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta1_1_box)))
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4353545f546f6b656e53747265616d_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), V1: _v.V1})}
			}()
})
	})
	return cache_PureScript_CST_TokenStream_consTokens__2719472569
}

type Constructor_PureScript_CST_TokenStream_TokenEOF struct {
	Rc uint32
	V0 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	V1 []gopurs_runtime.Value
}


type Constructor_PureScript_CST_TokenStream_TokenError struct {
	Rc uint32
	V0 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	V1 gopurs_runtime.Value
	V2 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	V3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
}


type Constructor_PureScript_CST_TokenStream_TokenCons struct {
	Rc uint32
	V0 struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	V1 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	V2 gopurs_runtime.Value
	V3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
}


func Call_PureScript_CST_TokenStream_TokenStream(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_PureScript_CST_TokenStream_unwindLayout(pos_0 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}, eof_1 gopurs_runtime.Value) gopurs_runtime.Value {
var go__go_2_0_0 gopurs_runtime.Value
_ = go__go_2_0_0
var go__go_2_0_0_cell *gopurs_runtime.Value
_ = go__go_2_0_0_cell
// FALLBACK TCO: isLoop=false len=1
go__go_2_0_0 = gopurs_runtime.Func(func(stk_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
var __t14 gopurs_runtime.Value
{
if (stk_3.Type == 9 && stk_3.IntVal == 1358893437 && stk_3.UnsafePtr == nil) {
__t14 = gopurs_runtime.Apply(Get_PureScript_CST_TokenStream_step(), eof_1)
goto end_branch_14
} else {

}
}
{
if (stk_3.Type == 9 && stk_3.IntVal == 1358893437 && stk_3.UnsafePtr != nil) {
var __t13 gopurs_runtime.Value
{
var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(stk_3.UnsafePtr).V0.UnsafePtr).V1
_ = __t_tag_1
if (uint32(__t_tag_1.IntVal) == 1889748689) {
__t13 = gopurs_runtime.Apply(Get_PureScript_CST_TokenStream_step(), eof_1)
goto end_branch_13
} else {

}
}
{
var __t_tag_2 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(stk_3.UnsafePtr).V0.UnsafePtr).V1
_ = __t_tag_2
var __t_or_12 bool = true
if !((uint32(__t_tag_2.IntVal) == 158486154)) {
var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(stk_3.UnsafePtr).V0.UnsafePtr).V1
_ = __t_tag_3
var __t_or_11 bool = true
if !((uint32(__t_tag_3.IntVal) == 2496975092)) {
var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(stk_3.UnsafePtr).V0.UnsafePtr).V1
_ = __t_tag_4
var __t_or_10 bool = true
if !((uint32(__t_tag_4.IntVal) == 179623034)) {
var __t_tag_5 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(stk_3.UnsafePtr).V0.UnsafePtr).V1
_ = __t_tag_5
var __t_or_9 bool = true
if !((uint32(__t_tag_5.IntVal) == 1091990590)) {
var __t_tag_6 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(stk_3.UnsafePtr).V0.UnsafePtr).V1
_ = __t_tag_6
var __t_or_8 bool = true
if !((uint32(__t_tag_6.IntVal) == 2819235868)) {
var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(stk_3.UnsafePtr).V0.UnsafePtr).V1
_ = __t_tag_7
__t_or_8 = (uint32(__t_tag_7.IntVal) == 2853712317)
} else {

}
__t_or_9 = __t_or_8
} else {

}
__t_or_10 = __t_or_9
} else {

}
__t_or_11 = __t_or_10
} else {

}
__t_or_12 = __t_or_11
} else {

}
if __t_or_12 {
__t13 = gopurs_runtime.Value{Type: 9, IntVal: 55948097, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_TokenStream_TokenCons{1, struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{gopurs_runtime.ArrayValues(gopurs_runtime.Array([]gopurs_runtime.Value{})), struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{pos_0, pos_0}, gopurs_runtime.ArrayValues(gopurs_runtime.Array([]gopurs_runtime.Value{})), gopurs_runtime.Value{Type: 9, IntVal: 2865348962, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_Types_TokLayoutEnd{1, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(stk_3.UnsafePtr).V0.UnsafePtr).V0, "column").IntVal}))}}, pos_0, gopurs_runtime.Apply((*go__go_2_0_0_cell), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(stk_3.UnsafePtr).V1)}), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(stk_3.UnsafePtr).V1}))}
goto end_branch_13
} else {

}
}
{
__t13 = gopurs_runtime.Apply(Get_PureScript_CST_TokenStream_step(), gopurs_runtime.Apply((*go__go_2_0_0_cell), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(stk_3.UnsafePtr).V1)}))
}
end_branch_13:
__t14 = __t13
goto end_branch_14
} else {

}
}
{
__t14 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_14:
return __t14
}))
})
go__go_2_0_0_cell = &go__go_2_0_0
return go__go_2_0_0
}

func Call_PureScript_CST_TokenStream_layoutStack(stream_0 gopurs_runtime.Value) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
// TAST (Let): v_1_0 shape=App(Var) bindingType=(ADT ["PureScript","CST","TokenStream","TokenStep"] [])
v_1_0 := gopurs_runtime.Apply(Get_PureScript_CST_TokenStream_step(), stream_0)
_ = v_1_0
var __t1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 3025356572) {
__t1 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
goto end_branch_1
} else {

}
}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 4172345992) {
__t1 = (*Constructor_PureScript_CST_TokenStream_TokenError)(v_1_0.UnsafePtr).V3
goto end_branch_1
} else {

}
}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 55948097) {
__t1 = (*Constructor_PureScript_CST_TokenStream_TokenCons)(v_1_0.UnsafePtr).V3
goto end_branch_1
} else {

}
}
{
__t1 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}

func Call_PureScript_CST_TokenStream_consTokens(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): __local_var_1_0 shape=App(Other) bindingType=(Func [(TypeVar b), (TypeApp (TypeVar f$scope8) [(TypeVar a)])] (TypeVar b))
__local_var_1_0 := gopurs_runtime.Apply(dictFoldable_0.V2, gopurs_runtime.Func2(func(v_1 gopurs_runtime.Value, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_1 shape=Other bindingType=Any
__local_var_3_1 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2.UnsafePtr).V1
_ = __local_var_3_1
// TAST (Let): __local_var_4_2 shape=Other bindingType=Any
__local_var_4_2 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2.UnsafePtr).V0
_ = __local_var_4_2
// TAST (Let): __local_var_5_3 shape=Other bindingType=Any
__local_var_5_3 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V1
_ = __local_var_5_3
// TAST (Let): __local_var_6_4 shape=Other bindingType=Any
__local_var_6_4 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0
_ = __local_var_6_4
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(__local_var_6_4, "range"), "start"), gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v2_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 55948097, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_TokenStream_TokenCons{1, func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := __local_var_6_4
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}(), func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := __local_var_4_2
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}(), __local_var_3_1, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_5_3)}))}
}))}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}))
_ = __local_var_1_0
return gopurs_runtime.Func2(func(b_2 gopurs_runtime.Value, a_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(__local_var_1_0, a_3, b_2)
})
}

func Call_PureScript_CST_TokenStream_consTokens__2719472569(__eta0_0_loop gopurs_runtime.Value, __eta1_1_loop *Constructor_Data_Tuple_Tuple[struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}, gopurs_runtime.Value]) struct{V0 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V1 gopurs_runtime.Value} {
consTokens__2719472569:
for {
if false { continue consTokens__2719472569 }
var __eta0_0 gopurs_runtime.Value = __eta0_0_loop
_ = __eta0_0
var __eta1_1 *Constructor_Data_Tuple_Tuple[struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}, gopurs_runtime.Value] = __eta1_1_loop
_ = __eta1_1
return func() struct{V0 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V1 gopurs_runtime.Value} {
				_v := gopurs_runtime.Apply3(Get_Data_Foldable_foldrArray(), gopurs_runtime.Func2(func(v_2 gopurs_runtime.Value, v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_4_0 shape=Other bindingType=Any
__local_var_4_0 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v1_3.UnsafePtr).V1
_ = __local_var_4_0
// TAST (Let): __local_var_5_1 shape=Other bindingType=Any
__local_var_5_1 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v1_3.UnsafePtr).V0
_ = __local_var_5_1
// TAST (Let): __local_var_6_2 shape=Other bindingType=Any
__local_var_6_2 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V1
_ = __local_var_6_2
// TAST (Let): __local_var_7_3 shape=Other bindingType=Any
__local_var_7_3 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V0
_ = __local_var_7_3
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(__local_var_7_3, "range"), "start"), gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v2_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 55948097, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_TokenStream_TokenCons{1, func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := __local_var_7_3
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}(), func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := __local_var_5_1
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}(), __local_var_4_0, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_6_2)}))}
}))}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}()
}), gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_TokenStream_354384673_138441832(__eta1_1))}, __eta0_0)
				return struct{V0 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V1 gopurs_runtime.Value}{V0: func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}(), V1: (*(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V1}
			}()
}
}

func Rebox_PureScript_CST_TokenStream_138441832_354384673(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}, gopurs_runtime.Value]{}
		out.V0 = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
		out.V1 = in.V1
	return out
}

func Rebox_PureScript_CST_TokenStream_354384673_138441832(in *Constructor_Data_Tuple_Tuple[struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f4353545f546f6b656e53747265616d_0, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}()
		out.V1 = in.V1
	return out
}



var GopursRecordKeys_507572655363726970745f4353545f546f6b656e53747265616d_0 = gopurs_runtime.InternRecordKeys2("column", "line")
