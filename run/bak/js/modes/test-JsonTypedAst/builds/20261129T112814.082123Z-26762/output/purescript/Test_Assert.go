package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Test_Assert_go__append gopurs_runtime.Value
var once_Test_Assert_go__append sync.Once
func Get_Test_Assert_go__append() gopurs_runtime.Value {
	once_Test_Assert_go__append.Do(func() {
		cache_Test_Assert_go__append = Get_Data_Semigroup_append__1694605992()
	})
	return cache_Test_Assert_go__append
}

var cache_Test_Assert_eq gopurs_runtime.Value
var once_Test_Assert_eq sync.Once
func Get_Test_Assert_eq() gopurs_runtime.Value {
	once_Test_Assert_eq.Do(func() {
		cache_Test_Assert_eq = Get_Data_Eq_eq__3478410105()
	})
	return cache_Test_Assert_eq
}

var cache_Test_Assert_discard gopurs_runtime.Value
var once_Test_Assert_discard sync.Once
func Get_Test_Assert_discard() gopurs_runtime.Value {
	once_Test_Assert_discard.Do(func() {
		cache_Test_Assert_discard = Get_Control_Bind_discard__143037513()
	})
	return cache_Test_Assert_discard
}

var cache_Test_Assert_unless gopurs_runtime.Value
var once_Test_Assert_unless sync.Once
func Get_Test_Assert_unless() gopurs_runtime.Value {
	once_Test_Assert_unless.Do(func() {
		cache_Test_Assert_unless = Get_Control_Applicative_unless__3989841225()
	})
	return cache_Test_Assert_unless
}

var cache_Test_Assert_bindFlipped gopurs_runtime.Value
var once_Test_Assert_bindFlipped sync.Once
func Get_Test_Assert_bindFlipped() gopurs_runtime.Value {
	once_Test_Assert_bindFlipped.Do(func() {
		cache_Test_Assert_bindFlipped = Get_Control_Bind_bindFlipped__321919444()
	})
	return cache_Test_Assert_bindFlipped
}

var cache_Test_Assert_assert_prime_ gopurs_runtime.Value
var once_Test_Assert_assert_prime_ sync.Once
func Get_Test_Assert_assert_prime_() gopurs_runtime.Value {
	once_Test_Assert_assert_prime_.Do(func() {
		cache_Test_Assert_assert_prime_ = Get_Test_Assert_assertImpl()
	})
	return cache_Test_Assert_assert_prime_
}

var cache_Test_Assert_assertEqual_prime_ gopurs_runtime.Value
var once_Test_Assert_assertEqual_prime_ sync.Once
func Get_Test_Assert_assertEqual_prime_() gopurs_runtime.Value {
	once_Test_Assert_assertEqual_prime_.Do(func() {
		cache_Test_Assert_assertEqual_prime_ = gopurs_runtime.Func4(func(dictEq_0_box gopurs_runtime.Value, dictShow_1_box gopurs_runtime.Value, userMessage_2_box gopurs_runtime.Value, v_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_Assert_assertEqual_prime_(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dictShow_1_box), userMessage_2_box.StrVal(), func() struct{
	actual gopurs_runtime.Value
	expected gopurs_runtime.Value
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
} {
					orig := v_3_box
					_ = orig
					clone := struct{
	actual gopurs_runtime.Value
	expected gopurs_runtime.Value
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}{}
					clone.actual = gopurs_runtime.RecordGet(orig, "actual")
					clone.expected = gopurs_runtime.RecordGet(orig, "expected")
					return clone
				}())
})
	})
	return cache_Test_Assert_assertEqual_prime_
}

var cache_Test_Assert_assertEqual_prime___1094418358 gopurs_runtime.Value
var once_Test_Assert_assertEqual_prime___1094418358 sync.Once
func Get_Test_Assert_assertEqual_prime___1094418358() gopurs_runtime.Value {
	once_Test_Assert_assertEqual_prime___1094418358.Do(func() {
		cache_Test_Assert_assertEqual_prime___1094418358 = gopurs_runtime.Func3(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value, __eta2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Test_Assert_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](__eta0_0_box)), __eta1_1_box.StrVal(), func() struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
} {
					orig := __eta2_2_box
					_ = orig
					clone := struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}{}
					clone.actual = (gopurs_runtime.RecordGet(orig, "actual").IntVal) != (0)
					clone.expected = (gopurs_runtime.RecordGet(orig, "expected").IntVal) != (0)
					return clone
				}())
})
	})
	return cache_Test_Assert_assertEqual_prime___1094418358
}

var cache_Test_Assert_assertEqual_prime___3376685983 gopurs_runtime.Value
var once_Test_Assert_assertEqual_prime___3376685983 sync.Once
func Get_Test_Assert_assertEqual_prime___3376685983() gopurs_runtime.Value {
	once_Test_Assert_assertEqual_prime___3376685983.Do(func() {
		cache_Test_Assert_assertEqual_prime___3376685983 = gopurs_runtime.Func2(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_Assert_assertEqual_prime___3376685983(__eta0_0_box.StrVal(), func() struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
} {
					orig := __eta1_1_box
					_ = orig
					clone := struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}{}
					clone.actual = (gopurs_runtime.RecordGet(orig, "actual").IntVal) != (0)
					clone.expected = (gopurs_runtime.RecordGet(orig, "expected").IntVal) != (0)
					return clone
				}())
})
	})
	return cache_Test_Assert_assertEqual_prime___3376685983
}

var cache_Test_Assert_assertEqual_prime_1 gopurs_runtime.Value
var once_Test_Assert_assertEqual_prime_1 sync.Once
func Get_Test_Assert_assertEqual_prime_1() gopurs_runtime.Value {
	once_Test_Assert_assertEqual_prime_1.Do(func() {
		cache_Test_Assert_assertEqual_prime_1 = Get_Test_Assert_assertEqual_prime___3376685983()
	})
	return cache_Test_Assert_assertEqual_prime_1
}

var cache_Test_Assert_assertEqual gopurs_runtime.Value
var once_Test_Assert_assertEqual sync.Once
func Get_Test_Assert_assertEqual() gopurs_runtime.Value {
	once_Test_Assert_assertEqual.Do(func() {
		cache_Test_Assert_assertEqual = gopurs_runtime.Func2(func(dictEq_0_box gopurs_runtime.Value, dictShow_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dictShow_1_box))
})
	})
	return cache_Test_Assert_assertEqual
}

var cache_Test_Assert_assertEqual__2127306453 gopurs_runtime.Value
var once_Test_Assert_assertEqual__2127306453 sync.Once
func Get_Test_Assert_assertEqual__2127306453() gopurs_runtime.Value {
	once_Test_Assert_assertEqual__2127306453.Do(func() {
		cache_Test_Assert_assertEqual__2127306453 = gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_Assert_assertEqual__2127306453(func() struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
} {
					orig := __eta0_0_box
					_ = orig
					clone := struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}{}
					clone.actual = (gopurs_runtime.RecordGet(orig, "actual").IntVal) != (0)
					clone.expected = (gopurs_runtime.RecordGet(orig, "expected").IntVal) != (0)
					return clone
				}())
})
	})
	return cache_Test_Assert_assertEqual__2127306453
}

var cache_Test_Assert_assertEqual1 gopurs_runtime.Value
var once_Test_Assert_assertEqual1 sync.Once
func Get_Test_Assert_assertEqual1() gopurs_runtime.Value {
	once_Test_Assert_assertEqual1.Do(func() {
		cache_Test_Assert_assertEqual1 = Get_Test_Assert_assertEqual__2127306453()
	})
	return cache_Test_Assert_assertEqual1
}

var cache_Test_Assert_assertFalse gopurs_runtime.Value
var once_Test_Assert_assertFalse sync.Once
func Get_Test_Assert_assertFalse() gopurs_runtime.Value {
	once_Test_Assert_assertFalse.Do(func() {
		cache_Test_Assert_assertFalse = gopurs_runtime.Func(func(actual_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_Assert_assertFalse((actual_0_box.IntVal) != (0))
})
	})
	return cache_Test_Assert_assertFalse
}

var cache_Test_Assert_assertTrue gopurs_runtime.Value
var once_Test_Assert_assertTrue sync.Once
func Get_Test_Assert_assertTrue() gopurs_runtime.Value {
	once_Test_Assert_assertTrue.Do(func() {
		cache_Test_Assert_assertTrue = gopurs_runtime.Func(func(actual_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_Assert_assertTrue((actual_0_box.IntVal) != (0))
})
	})
	return cache_Test_Assert_assertTrue
}

var cache_Test_Assert_assertFalse_prime_ gopurs_runtime.Value
var once_Test_Assert_assertFalse_prime_ sync.Once
func Get_Test_Assert_assertFalse_prime_() gopurs_runtime.Value {
	once_Test_Assert_assertFalse_prime_.Do(func() {
		cache_Test_Assert_assertFalse_prime_ = gopurs_runtime.Func2(func(message_0_box gopurs_runtime.Value, actual_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_Assert_assertFalse_prime_(message_0_box.StrVal(), (actual_1_box.IntVal) != (0))
})
	})
	return cache_Test_Assert_assertFalse_prime_
}

var cache_Test_Assert_assertTrue_prime_ gopurs_runtime.Value
var once_Test_Assert_assertTrue_prime_ sync.Once
func Get_Test_Assert_assertTrue_prime_() gopurs_runtime.Value {
	once_Test_Assert_assertTrue_prime_.Do(func() {
		cache_Test_Assert_assertTrue_prime_ = gopurs_runtime.Func2(func(message_0_box gopurs_runtime.Value, actual_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_Assert_assertTrue_prime_(message_0_box.StrVal(), (actual_1_box.IntVal) != (0))
})
	})
	return cache_Test_Assert_assertTrue_prime_
}

var cache_Test_Assert_assertThrows_prime_ gopurs_runtime.Value
var once_Test_Assert_assertThrows_prime_ sync.Once
func Get_Test_Assert_assertThrows_prime_() gopurs_runtime.Value {
	once_Test_Assert_assertThrows_prime_.Do(func() {
		cache_Test_Assert_assertThrows_prime_ = gopurs_runtime.Func2(func(msg_0_box gopurs_runtime.Value, fn_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Test_Assert_assertThrows_prime_(msg_0_box.StrVal(), fn_1_box)
})
	})
	return cache_Test_Assert_assertThrows_prime_
}

var cache_Test_Assert_assertThrows gopurs_runtime.Value
var once_Test_Assert_assertThrows sync.Once
func Get_Test_Assert_assertThrows() gopurs_runtime.Value {
	once_Test_Assert_assertThrows.Do(func() {
		cache_Test_Assert_assertThrows = gopurs_runtime.Apply(Get_Test_Assert_assertThrows_prime_(), gopurs_runtime.StrWithCodeUnits("Assertion failed: An error should have been thrown", 50))
	})
	return cache_Test_Assert_assertThrows
}

var cache_Test_Assert_assert gopurs_runtime.Value
var once_Test_Assert_assert sync.Once
func Get_Test_Assert_assert() gopurs_runtime.Value {
	once_Test_Assert_assert.Do(func() {
		cache_Test_Assert_assert = gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("Assertion failed", 16))
	})
	return cache_Test_Assert_assert
}

func Call_Test_Assert_assertEqual_prime_(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], dictShow_1 *Constructor_Data_Show_Show[gopurs_runtime.Value], userMessage_2 string, v_3 struct{
	actual gopurs_runtime.Value
	expected gopurs_runtime.Value
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): result_4_0 shape=App(Other) bindingType=Boolean
result_4_0 := (gopurs_runtime.Apply2(dictEq_0.V0, v_3.actual, v_3.expected).IntVal) != (0)
_ = result_4_0
var __t2 string
{
if (userMessage_2) == ("") {
__t2 = gopurs_runtime.ConcatString("", "Expected: ")
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.ConcatString(userMessage_2, "\x0aExpected: ")
}
end_branch_2:
// TAST (Let): message_5_1 shape=Other bindingType=String
message_5_1 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(__t2, gopurs_runtime.Apply(dictShow_1.V0, v_3.expected).StrVal()), "\x0aActual:   "), gopurs_runtime.Apply(dictShow_1.V0, v_3.actual).StrVal())
_ = message_5_1
// TAST (Let): __local_var_6_3 shape=App(Var) bindingType=Any
__local_var_6_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_1))
_ = __local_var_6_3
var __t5 gopurs_runtime.Value
{
if (result_4_0) != (true) {
__t5 = __local_var_6_3
goto end_branch_5
} else {

}
}
{
if result_4_0 {
__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Unit_unit()
})
goto end_branch_5
} else {

}
}
{
__t5 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_5:
__local_var_7_4 := gopurs_runtime.Apply(__t5, gopurs_runtime.Value{})
_ = __local_var_7_4
return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_5_1), gopurs_runtime.Bool(result_4_0), gopurs_runtime.Value{})
})
}

func Call_Test_Assert_assertEqual_prime___1094418358(__eta0_0_loop *Constructor_Data_Show_Show[bool], __eta1_1_loop string, __eta2_2_loop struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value {
assertEqual_prime___1094418358:
for {
if false { continue assertEqual_prime___1094418358 }
var __eta0_0 *Constructor_Data_Show_Show[bool] = __eta0_0_loop
_ = __eta0_0
var __eta1_1 string = __eta1_1_loop
_ = __eta1_1
var __eta2_2 struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
} = __eta2_2_loop
_ = __eta2_2
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): result_3_0 shape=Other bindingType=Boolean
result_3_0 := (__eta2_2.actual) == (__eta2_2.expected)
_ = result_3_0
var __t2 string
{
if (__eta1_1) == ("") {
__t2 = gopurs_runtime.ConcatString("", "Expected: ")
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.ConcatString(__eta1_1, "\x0aExpected: ")
}
end_branch_2:
// TAST (Let): message_4_1 shape=Other bindingType=String
message_4_1 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(__t2, gopurs_runtime.Apply(__eta0_0.V0, gopurs_runtime.Bool(__eta2_2.expected)).StrVal()), "\x0aActual:   "), gopurs_runtime.Apply(__eta0_0.V0, gopurs_runtime.Bool(__eta2_2.actual)).StrVal())
_ = message_4_1
// TAST (Let): __local_var_5_3 shape=App(Var) bindingType=Any
__local_var_5_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_1))
_ = __local_var_5_3
var __t5 gopurs_runtime.Value
{
if (result_3_0) != (true) {
__t5 = __local_var_5_3
goto end_branch_5
} else {

}
}
{
if result_3_0 {
__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Unit_unit()
})
goto end_branch_5
} else {

}
}
{
__t5 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_5:
__local_var_6_4 := gopurs_runtime.Apply(__t5, gopurs_runtime.Value{})
_ = __local_var_6_4
return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_4_1), gopurs_runtime.Bool(result_3_0), gopurs_runtime.Value{})
})
}
}

func Call_Test_Assert_assertEqual_prime___3376685983(__eta0_0_loop string, __eta1_1_loop struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value {
assertEqual_prime___3376685983:
for {
if false { continue assertEqual_prime___3376685983 }
var __eta0_0 string = __eta0_0_loop
_ = __eta0_0
var __eta1_1 struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
} = __eta1_1_loop
_ = __eta1_1
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): result_2_0 shape=Other bindingType=Boolean
result_2_0 := (__eta1_1.actual) == (__eta1_1.expected)
_ = result_2_0
var __t2 string
{
if (__eta0_0) == ("") {
__t2 = gopurs_runtime.ConcatString("", "Expected: ")
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.ConcatString(__eta0_0, "\x0aExpected: ")
}
end_branch_2:
var __t3 string
{
if __eta1_1.expected {
__t3 = "true"
goto end_branch_3
} else {

}
}
{
__t3 = "false"
}
end_branch_3:
var __t4 string
{
if __eta1_1.actual {
__t4 = "true"
goto end_branch_4
} else {

}
}
{
__t4 = "false"
}
end_branch_4:
// TAST (Let): message_3_1 shape=Other bindingType=String
message_3_1 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(__t2, __t3), "\x0aActual:   "), __t4)
_ = message_3_1
// TAST (Let): __local_var_4_5 shape=App(Var) bindingType=Any
__local_var_4_5 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_1))
_ = __local_var_4_5
var __t7 gopurs_runtime.Value
{
if (result_2_0) != (true) {
__t7 = __local_var_4_5
goto end_branch_7
} else {

}
}
{
if result_2_0 {
__t7 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Unit_unit()
})
goto end_branch_7
} else {

}
}
{
__t7 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_7:
__local_var_5_6 := gopurs_runtime.Apply(__t7, gopurs_runtime.Value{})
_ = __local_var_5_6
return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_3_1), gopurs_runtime.Bool(result_2_0), gopurs_runtime.Value{})
})
}
}

func Call_Test_Assert_assertEqual(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], dictShow_1 *Constructor_Data_Show_Show[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Get_Test_Assert_assertEqual_prime_(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(dictEq_0)}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(dictShow_1)}, gopurs_runtime.StrWithCodeUnits("", 0))
}

func Call_Test_Assert_assertEqual__2127306453(__eta0_0_loop struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value {
assertEqual__2127306453:
for {
if false { continue assertEqual__2127306453 }
var __eta0_0 struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
} = __eta0_0_loop
_ = __eta0_0
__callback_fn_0 := Get_Test_Assert_assertEqual_prime___1094418358()
_ = __callback_fn_0
__callback_arg_1 := Rebox_Test_Assert_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))
_ = __callback_arg_1
__callback_arg_2 := ""
_ = __callback_arg_2
__callback_arg_3 := __eta0_0
_ = __callback_arg_3
return func(__native_callback func(*Constructor_Data_Show_Show[bool], string, struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2, __callback_arg_3)
} else {

}
return gopurs_runtime.Apply3(__callback_fn_0, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Test_Assert_2735895690_1386611502(__callback_arg_1))}, gopurs_runtime.Str(__callback_arg_2), func() gopurs_runtime.Value {
				orig := __callback_arg_3
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f417373657274_0, gopurs_runtime.Bool(orig.actual), gopurs_runtime.Bool(orig.expected))
				}())
}(gopurs_runtime.FunctionData[func(*Constructor_Data_Show_Show[bool], string, struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value](__callback_fn_0))
}
}

func Call_Test_Assert_assertFalse(actual_0 bool) gopurs_runtime.Value {
__callback_fn_0 := Get_Test_Assert_assertEqual_prime___1094418358()
_ = __callback_fn_0
__callback_arg_1 := Rebox_Test_Assert_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))
_ = __callback_arg_1
__callback_arg_2 := ""
_ = __callback_arg_2
__callback_arg_3 := struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}{actual_0, false}
_ = __callback_arg_3
return func(__native_callback func(*Constructor_Data_Show_Show[bool], string, struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2, __callback_arg_3)
} else {

}
return gopurs_runtime.Apply3(__callback_fn_0, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Test_Assert_2735895690_1386611502(__callback_arg_1))}, gopurs_runtime.Str(__callback_arg_2), func() gopurs_runtime.Value {
				orig := __callback_arg_3
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f417373657274_0, gopurs_runtime.Bool(orig.actual), gopurs_runtime.Bool(orig.expected))
				}())
}(gopurs_runtime.FunctionData[func(*Constructor_Data_Show_Show[bool], string, struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value](__callback_fn_0))
}

func Call_Test_Assert_assertTrue(actual_0 bool) gopurs_runtime.Value {
__callback_fn_0 := Get_Test_Assert_assertEqual_prime___1094418358()
_ = __callback_fn_0
__callback_arg_1 := Rebox_Test_Assert_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))
_ = __callback_arg_1
__callback_arg_2 := ""
_ = __callback_arg_2
__callback_arg_3 := struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}{actual_0, true}
_ = __callback_arg_3
return func(__native_callback func(*Constructor_Data_Show_Show[bool], string, struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2, __callback_arg_3)
} else {

}
return gopurs_runtime.Apply3(__callback_fn_0, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Test_Assert_2735895690_1386611502(__callback_arg_1))}, gopurs_runtime.Str(__callback_arg_2), func() gopurs_runtime.Value {
				orig := __callback_arg_3
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f417373657274_0, gopurs_runtime.Bool(orig.actual), gopurs_runtime.Bool(orig.expected))
				}())
}(gopurs_runtime.FunctionData[func(*Constructor_Data_Show_Show[bool], string, struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value](__callback_fn_0))
}

func Call_Test_Assert_assertFalse_prime_(message_0 string, actual_1 bool) gopurs_runtime.Value {
__callback_fn_0 := Get_Test_Assert_assertEqual_prime___3376685983()
_ = __callback_fn_0
__callback_arg_1 := message_0
_ = __callback_arg_1
__callback_arg_2 := struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}{actual_1, false}
_ = __callback_arg_2
return func(__native_callback func(string, struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, gopurs_runtime.Str(__callback_arg_1), func() gopurs_runtime.Value {
				orig := __callback_arg_2
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f417373657274_0, gopurs_runtime.Bool(orig.actual), gopurs_runtime.Bool(orig.expected))
				}())
}(gopurs_runtime.FunctionData[func(string, struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value](__callback_fn_0))
}

func Call_Test_Assert_assertTrue_prime_(message_0 string, actual_1 bool) gopurs_runtime.Value {
__callback_fn_0 := Get_Test_Assert_assertEqual_prime___3376685983()
_ = __callback_fn_0
__callback_arg_1 := message_0
_ = __callback_arg_1
__callback_arg_2 := struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}{actual_1, true}
_ = __callback_arg_2
return func(__native_callback func(string, struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, gopurs_runtime.Str(__callback_arg_1), func() gopurs_runtime.Value {
				orig := __callback_arg_2
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_546573745f417373657274_0, gopurs_runtime.Bool(orig.actual), gopurs_runtime.Bool(orig.expected))
				}())
}(gopurs_runtime.FunctionData[func(string, struct{
	actual bool
	expected bool
/*gopurs:record-v1:2:00610063007400750061006c,00650078007000650063007400650064*/
}) gopurs_runtime.Value](__callback_fn_0))
}

func Call_Test_Assert_assertThrows_prime_(msg_0 string, fn_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := gopurs_runtime.Apply(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(msg_0))
_ = __local_var_2_0
// TAST (Let): __local_var_3_1 shape=App(Var) bindingType=Any
__local_var_3_1 := gopurs_runtime.Apply(Get_Test_Assert_checkThrows(), fn_1)
_ = __local_var_3_1
__local_var_4_2 := gopurs_runtime.Apply(__local_var_3_1, gopurs_runtime.Value{})
_ = __local_var_4_2
return gopurs_runtime.Apply2(__local_var_2_0, __local_var_4_2, gopurs_runtime.Value{})
})
}

func Rebox_Test_Assert_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil { return nil }
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Test_Assert_2735895690_1386611502(in *Constructor_Data_Show_Show[bool]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Get_Test_Assert_assertImpl() gopurs_runtime.Value {
	return _Gopurs_Test_Assert_AssertImpl
}

func Get_Test_Assert_checkThrows() gopurs_runtime.Value {
	return _Gopurs_Test_Assert_CheckThrows
}

var GopursRecordKeys_546573745f417373657274_0 = gopurs_runtime.InternRecordKeys2("actual", "expected")
