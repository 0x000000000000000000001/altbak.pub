package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_String_CodeUnits_zero gopurs_runtime.Value = gopurs_runtime.Int(int64(0))
func Get_Data_String_CodeUnits_zero() gopurs_runtime.Value {
	return cache_Data_String_CodeUnits_zero
}

var cache_Data_String_CodeUnits_one gopurs_runtime.Value = gopurs_runtime.Int(int64(1))
func Get_Data_String_CodeUnits_one() gopurs_runtime.Value {
	return cache_Data_String_CodeUnits_one
}

var cache_Data_String_CodeUnits_sub gopurs_runtime.Value
var once_Data_String_CodeUnits_sub sync.Once
func Get_Data_String_CodeUnits_sub() gopurs_runtime.Value {
	once_Data_String_CodeUnits_sub.Do(func() {
		cache_Data_String_CodeUnits_sub = Get_Data_Ring_sub__4157804846()
	})
	return cache_Data_String_CodeUnits_sub
}

var cache_Data_String_CodeUnits_eq gopurs_runtime.Value
var once_Data_String_CodeUnits_eq sync.Once
func Get_Data_String_CodeUnits_eq() gopurs_runtime.Value {
	once_Data_String_CodeUnits_eq.Do(func() {
		cache_Data_String_CodeUnits_eq = Get_Data_Eq_eq__3478410105()
	})
	return cache_Data_String_CodeUnits_eq
}

var cache_Data_String_CodeUnits_compose gopurs_runtime.Value
var once_Data_String_CodeUnits_compose sync.Once
func Get_Data_String_CodeUnits_compose() gopurs_runtime.Value {
	once_Data_String_CodeUnits_compose.Do(func() {
		cache_Data_String_CodeUnits_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_String_CodeUnits_compose
}

var cache_Data_String_CodeUnits_compose1 gopurs_runtime.Value
var once_Data_String_CodeUnits_compose1 sync.Once
func Get_Data_String_CodeUnits_compose1() gopurs_runtime.Value {
	once_Data_String_CodeUnits_compose1.Do(func() {
		cache_Data_String_CodeUnits_compose1 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_String_CodeUnits_compose1
}

var cache_Data_String_CodeUnits_compose2 gopurs_runtime.Value
var once_Data_String_CodeUnits_compose2 sync.Once
func Get_Data_String_CodeUnits_compose2() gopurs_runtime.Value {
	once_Data_String_CodeUnits_compose2.Do(func() {
		cache_Data_String_CodeUnits_compose2 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_String_CodeUnits_compose2
}

var cache_Data_String_CodeUnits_uncons gopurs_runtime.Value
var once_Data_String_CodeUnits_uncons sync.Once
func Get_Data_String_CodeUnits_uncons() gopurs_runtime.Value {
	once_Data_String_CodeUnits_uncons.Do(func() {
		cache_Data_String_CodeUnits_uncons = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_String_CodeUnits_uncons(v_0_box.StrVal())
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f537472696e675f436f6465556e697473_0, gopurs_runtime.Str(orig.head), gopurs_runtime.Str(orig.tail))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_String_CodeUnits_uncons
}

var cache_Data_String_CodeUnits_toChar gopurs_runtime.Value
var once_Data_String_CodeUnits_toChar sync.Once
func Get_Data_String_CodeUnits_toChar() gopurs_runtime.Value {
	once_Data_String_CodeUnits_toChar.Do(func() {
		cache_Data_String_CodeUnits_toChar = gopurs_runtime.Apply2(Get_Data_String_CodeUnits__toChar(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))})
	})
	return cache_Data_String_CodeUnits_toChar
}

var cache_Data_String_CodeUnits_takeWhile gopurs_runtime.Value
var once_Data_String_CodeUnits_takeWhile sync.Once
func Get_Data_String_CodeUnits_takeWhile() gopurs_runtime.Value {
	once_Data_String_CodeUnits_takeWhile.Do(func() {
		cache_Data_String_CodeUnits_takeWhile = gopurs_runtime.Func2(func(p_0_box gopurs_runtime.Value, s_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(Call_Data_String_CodeUnits_takeWhile(p_0_box, s_1_box.StrVal()))
})
	})
	return cache_Data_String_CodeUnits_takeWhile
}

var cache_Data_String_CodeUnits_takeRight gopurs_runtime.Value
var once_Data_String_CodeUnits_takeRight sync.Once
func Get_Data_String_CodeUnits_takeRight() gopurs_runtime.Value {
	once_Data_String_CodeUnits_takeRight.Do(func() {
		cache_Data_String_CodeUnits_takeRight = gopurs_runtime.Func2(func(i_0_box gopurs_runtime.Value, s_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(Call_Data_String_CodeUnits_takeRight(i_0_box.IntVal, s_1_box.StrVal()))
})
	})
	return cache_Data_String_CodeUnits_takeRight
}

var cache_Data_String_CodeUnits_stripSuffix gopurs_runtime.Value
var once_Data_String_CodeUnits_stripSuffix sync.Once
func Get_Data_String_CodeUnits_stripSuffix() gopurs_runtime.Value {
	once_Data_String_CodeUnits_stripSuffix.Do(func() {
		cache_Data_String_CodeUnits_stripSuffix = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, str_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_String_CodeUnits_stripSuffix(v_0_box.StrVal(), str_1_box.StrVal())
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_String_CodeUnits_stripSuffix
}

var cache_Data_String_CodeUnits_stripPrefix gopurs_runtime.Value
var once_Data_String_CodeUnits_stripPrefix sync.Once
func Get_Data_String_CodeUnits_stripPrefix() gopurs_runtime.Value {
	once_Data_String_CodeUnits_stripPrefix.Do(func() {
		cache_Data_String_CodeUnits_stripPrefix = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, str_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_String_CodeUnits_stripPrefix(v_0_box.StrVal(), str_1_box.StrVal())
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_String_CodeUnits_stripPrefix
}

var cache_Data_String_CodeUnits_startsWith gopurs_runtime.Value
var once_Data_String_CodeUnits_startsWith sync.Once
func Get_Data_String_CodeUnits_startsWith() gopurs_runtime.Value {
	once_Data_String_CodeUnits_startsWith.Do(func() {
		cache_Data_String_CodeUnits_startsWith = gopurs_runtime.Func(func(pat_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_String_CodeUnits_startsWith(pat_0_box.StrVal())
})
	})
	return cache_Data_String_CodeUnits_startsWith
}

var cache_Data_String_CodeUnits_lastIndexOf_prime_ gopurs_runtime.Value
var once_Data_String_CodeUnits_lastIndexOf_prime_ sync.Once
func Get_Data_String_CodeUnits_lastIndexOf_prime_() gopurs_runtime.Value {
	once_Data_String_CodeUnits_lastIndexOf_prime_.Do(func() {
		cache_Data_String_CodeUnits_lastIndexOf_prime_ = gopurs_runtime.Apply2(Get_Data_String_CodeUnits__lastIndexOfStartingAt(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))})
	})
	return cache_Data_String_CodeUnits_lastIndexOf_prime_
}

var cache_Data_String_CodeUnits_lastIndexOf gopurs_runtime.Value
var once_Data_String_CodeUnits_lastIndexOf sync.Once
func Get_Data_String_CodeUnits_lastIndexOf() gopurs_runtime.Value {
	once_Data_String_CodeUnits_lastIndexOf.Do(func() {
		cache_Data_String_CodeUnits_lastIndexOf = gopurs_runtime.Apply2(Get_Data_String_CodeUnits__lastIndexOf(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))})
	})
	return cache_Data_String_CodeUnits_lastIndexOf
}

var cache_Data_String_CodeUnits_indexOf_prime_ gopurs_runtime.Value
var once_Data_String_CodeUnits_indexOf_prime_ sync.Once
func Get_Data_String_CodeUnits_indexOf_prime_() gopurs_runtime.Value {
	once_Data_String_CodeUnits_indexOf_prime_.Do(func() {
		cache_Data_String_CodeUnits_indexOf_prime_ = gopurs_runtime.Apply2(Get_Data_String_CodeUnits__indexOfStartingAt(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))})
	})
	return cache_Data_String_CodeUnits_indexOf_prime_
}

var cache_Data_String_CodeUnits_indexOf gopurs_runtime.Value
var once_Data_String_CodeUnits_indexOf sync.Once
func Get_Data_String_CodeUnits_indexOf() gopurs_runtime.Value {
	once_Data_String_CodeUnits_indexOf.Do(func() {
		cache_Data_String_CodeUnits_indexOf = gopurs_runtime.Apply2(Get_Data_String_CodeUnits__indexOf(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))})
	})
	return cache_Data_String_CodeUnits_indexOf
}

var cache_Data_String_CodeUnits_endsWith gopurs_runtime.Value
var once_Data_String_CodeUnits_endsWith sync.Once
func Get_Data_String_CodeUnits_endsWith() gopurs_runtime.Value {
	once_Data_String_CodeUnits_endsWith.Do(func() {
		cache_Data_String_CodeUnits_endsWith = gopurs_runtime.Func(func(pat_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_String_CodeUnits_endsWith(pat_0_box.StrVal())
})
	})
	return cache_Data_String_CodeUnits_endsWith
}

var cache_Data_String_CodeUnits_dropWhile gopurs_runtime.Value
var once_Data_String_CodeUnits_dropWhile sync.Once
func Get_Data_String_CodeUnits_dropWhile() gopurs_runtime.Value {
	once_Data_String_CodeUnits_dropWhile.Do(func() {
		cache_Data_String_CodeUnits_dropWhile = gopurs_runtime.Func2(func(p_0_box gopurs_runtime.Value, s_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(Call_Data_String_CodeUnits_dropWhile(p_0_box, s_1_box.StrVal()))
})
	})
	return cache_Data_String_CodeUnits_dropWhile
}

var cache_Data_String_CodeUnits_dropRight gopurs_runtime.Value
var once_Data_String_CodeUnits_dropRight sync.Once
func Get_Data_String_CodeUnits_dropRight() gopurs_runtime.Value {
	once_Data_String_CodeUnits_dropRight.Do(func() {
		cache_Data_String_CodeUnits_dropRight = gopurs_runtime.Func2(func(i_0_box gopurs_runtime.Value, s_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(Call_Data_String_CodeUnits_dropRight(i_0_box.IntVal, s_1_box.StrVal()))
})
	})
	return cache_Data_String_CodeUnits_dropRight
}

var cache_Data_String_CodeUnits_contains gopurs_runtime.Value
var once_Data_String_CodeUnits_contains sync.Once
func Get_Data_String_CodeUnits_contains() gopurs_runtime.Value {
	once_Data_String_CodeUnits_contains.Do(func() {
		cache_Data_String_CodeUnits_contains = gopurs_runtime.Func(func(pat_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_String_CodeUnits_contains(pat_0_box.StrVal())
})
	})
	return cache_Data_String_CodeUnits_contains
}

var cache_Data_String_CodeUnits_charAt gopurs_runtime.Value
var once_Data_String_CodeUnits_charAt sync.Once
func Get_Data_String_CodeUnits_charAt() gopurs_runtime.Value {
	once_Data_String_CodeUnits_charAt.Do(func() {
		cache_Data_String_CodeUnits_charAt = gopurs_runtime.Apply2(Get_Data_String_CodeUnits__charAt(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()))})
	})
	return cache_Data_String_CodeUnits_charAt
}

func Call_Data_String_CodeUnits_uncons(v_0 string) struct{V0 struct{
	head string
	tail string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool} {
var __t0 struct{V0 struct{
	head string
	tail string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}
{
if (v_0) == ("") {
__t0 = struct{V0 struct{
	head string
	tail string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{struct{
	head string
	tail string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, false}
goto end_branch_0
} else {

}
}
{
__t0 = struct{V0 struct{
	head string
	tail string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V1 bool}{struct{
	head string
	tail string
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{gopurs_runtime.Apply(Data_String_Unsafe_CharAt_nativeWorker(gopurs_runtime.Int(int64(0))), gopurs_runtime.Str(v_0)).StrVal(), gopurs_runtime.Apply2(Get_Data_String_CodeUnits_drop(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Str(v_0)).StrVal()}, true}
}
end_branch_0:
return __t0
}

func Call_Data_String_CodeUnits_takeWhile(p_0 gopurs_runtime.Value, s_1 string) string {
return gopurs_runtime.Apply2(Get_Data_String_CodeUnits_take(), gopurs_runtime.Int(Data_String_CodeUnits_CountPrefix_nativeWorker(p_0, s_1).IntVal), gopurs_runtime.Str(s_1)).StrVal()
}

func Call_Data_String_CodeUnits_takeRight(i_0 int64, s_1 string) string {
return gopurs_runtime.Apply2(Get_Data_String_CodeUnits_drop(), gopurs_runtime.Int(gopurs_runtime.IntSub(Data_String_CodeUnits_Length(gopurs_runtime.Str(s_1)), i_0)), gopurs_runtime.Str(s_1)).StrVal()
}

func Call_Data_String_CodeUnits_stripSuffix(v_0 string, str_1 string) struct{V0 gopurs_runtime.Value; V1 bool} {
// TAST (Let): v1_2_0 shape=App(Var) bindingType=(Record (Row [before: String, after: String] Empty))
v1_2_0 := gopurs_runtime.Apply2(Get_Data_String_CodeUnits_splitAt(), gopurs_runtime.Int(gopurs_runtime.IntSub(Data_String_CodeUnits_Length(gopurs_runtime.Str(str_1)), Data_String_CodeUnits_Length(gopurs_runtime.Str(v_0)))), gopurs_runtime.Str(str_1))
_ = v1_2_0
var __t1 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (gopurs_runtime.RecordGet(v1_2_0, "after").StrVal()) == (v_0) {
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.RecordGet(v1_2_0, "before"), true}
goto end_branch_1
} else {

}
}
{
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_1:
return __t1
}

func Call_Data_String_CodeUnits_stripPrefix(v_0 string, str_1 string) struct{V0 gopurs_runtime.Value; V1 bool} {
// TAST (Let): v1_2_0 shape=App(Var) bindingType=(Record (Row [before: String, after: String] Empty))
v1_2_0 := gopurs_runtime.Apply2(Get_Data_String_CodeUnits_splitAt(), gopurs_runtime.Int(Data_String_CodeUnits_Length(gopurs_runtime.Str(v_0))), gopurs_runtime.Str(str_1))
_ = v1_2_0
var __t1 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (gopurs_runtime.RecordGet(v1_2_0, "before").StrVal()) == (v_0) {
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.RecordGet(v1_2_0, "after"), true}
goto end_branch_1
} else {

}
}
{
__t1 = struct{V0 gopurs_runtime.Value; V1 bool}{gopurs_runtime.Value{}, false}
}
end_branch_1:
return __t1
}

func Call_Data_String_CodeUnits_startsWith(pat_0 string) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Maybe_isJust(), gopurs_runtime.Apply(Get_Data_String_CodeUnits_stripPrefix(), gopurs_runtime.Str(pat_0)))
}

func Call_Data_String_CodeUnits_endsWith(pat_0 string) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Maybe_isJust(), gopurs_runtime.Apply(Get_Data_String_CodeUnits_stripSuffix(), gopurs_runtime.Str(pat_0)))
}

func Call_Data_String_CodeUnits_dropWhile(p_0 gopurs_runtime.Value, s_1 string) string {
return gopurs_runtime.Apply2(Get_Data_String_CodeUnits_drop(), gopurs_runtime.Int(Data_String_CodeUnits_CountPrefix_nativeWorker(p_0, s_1).IntVal), gopurs_runtime.Str(s_1)).StrVal()
}

func Call_Data_String_CodeUnits_dropRight(i_0 int64, s_1 string) string {
return gopurs_runtime.Apply2(Get_Data_String_CodeUnits_take(), gopurs_runtime.Int(gopurs_runtime.IntSub(Data_String_CodeUnits_Length(gopurs_runtime.Str(s_1)), i_0)), gopurs_runtime.Str(s_1)).StrVal()
}

func Call_Data_String_CodeUnits_contains(pat_0 string) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Maybe_isJust(), gopurs_runtime.Apply(Get_Data_String_CodeUnits_indexOf(), gopurs_runtime.Str(pat_0)))
}

func Get_Data_String_CodeUnits__charAt() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits__CharAt
}

func Get_Data_String_CodeUnits__indexOf() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits__IndexOf
}

func Get_Data_String_CodeUnits__indexOfStartingAt() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits__IndexOfStartingAt
}

func Get_Data_String_CodeUnits__lastIndexOf() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits__LastIndexOf
}

func Get_Data_String_CodeUnits__lastIndexOfStartingAt() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits__LastIndexOfStartingAt
}

func Get_Data_String_CodeUnits__toChar() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits__ToChar
}

func Get_Data_String_CodeUnits_countPrefix() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits_CountPrefix
}

func Get_Data_String_CodeUnits_drop() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits_Drop
}

func Get_Data_String_CodeUnits_fromCharArray() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits_FromCharArray
}

func Get_Data_String_CodeUnits_length() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits_Length
}

func Get_Data_String_CodeUnits_singleton() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits_Singleton
}

func Get_Data_String_CodeUnits_slice() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits_Slice
}

func Get_Data_String_CodeUnits_splitAt() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits_SplitAt
}

func Get_Data_String_CodeUnits_take() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits_Take
}

func Get_Data_String_CodeUnits_toCharArray() gopurs_runtime.Value {
	return _Gopurs_Data_String_CodeUnits_ToCharArray
}

var GopursRecordKeys_446174615f537472696e675f436f6465556e697473_0 = gopurs_runtime.InternRecordKeys2("head", "tail")
