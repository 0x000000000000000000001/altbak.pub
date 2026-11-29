package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Argonaut_Decode_composeKleisli gopurs_runtime.Value
var once_Data_Argonaut_Decode_composeKleisli sync.Once
func Get_Data_Argonaut_Decode_composeKleisli() gopurs_runtime.Value {
	once_Data_Argonaut_Decode_composeKleisli.Do(func() {
		cache_Data_Argonaut_Decode_composeKleisli = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Argonaut_Decode_composeKleisli(f_0_box, g_1_box, a_2_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Argonaut_Decode_composeKleisli
}

var cache_Data_Argonaut_Decode_fromJsonString gopurs_runtime.Value
var once_Data_Argonaut_Decode_fromJsonString sync.Once
func Get_Data_Argonaut_Decode_fromJsonString() gopurs_runtime.Value {
	once_Data_Argonaut_Decode_fromJsonString.Do(func() {
		cache_Data_Argonaut_Decode_fromJsonString = gopurs_runtime.Func(func(dictDecodeJson_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_Decode_fromJsonString(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](dictDecodeJson_0_box))
})
	})
	return cache_Data_Argonaut_Decode_fromJsonString
}

func Call_Data_Argonaut_Decode_composeKleisli(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, a_2 string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
// TAST (Let): __local_var_3_0 shape=App(Other) bindingType=(TypeApp (TypeVar m$scope48) [(TypeVar b$scope46)])
__local_var_3_0 := gopurs_runtime.Apply(f_0, gopurs_runtime.Str(a_2))
_ = __local_var_3_0
var __t1 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (__local_var_3_0.Type == 9 && __local_var_3_0.IntVal == 3711209382) {
__t1 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_1
} else {

}
}
{
if (__local_var_3_0.Type == 9 && __local_var_3_0.IntVal == 2465973597) {
__t1 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(g_1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_0.UnsafePtr).V0)
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
goto end_branch_1
} else {

}
}
{
__t1 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}

func Call_Data_Argonaut_Decode_fromJsonString(dictDecodeJson_0 *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): __local_var_1_0 shape=App(Var) bindingType=(Func [(ADT ["Data","Argonaut","Core","Json"] [])] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), (TypeVar json$scope1)]))
__local_var_1_0 := Call_Data_Argonaut_Decode_Class_decodeJson(dictDecodeJson_0)
_ = __local_var_1_0
return gopurs_runtime.Func(func(a_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_1 shape=App(Var) bindingType=(TypeApp (TypeVar m$scope48) [(TypeVar b$scope46)])
__local_var_3_1 := gopurs_runtime.Apply(Get_Data_Argonaut_Decode_Parser_parseJson(), gopurs_runtime.NormalizeStringValue(a_2))
_ = __local_var_3_1
var __t2 gopurs_runtime.Value
{
if (__local_var_3_1.Type == 9 && __local_var_3_1.IntVal == 3711209382) {
__t2 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_1.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_2
} else {

}
}
{
if (__local_var_3_1.Type == 9 && __local_var_3_1.IntVal == 2465973597) {
__t2 = gopurs_runtime.Apply(__local_var_1_0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_1.UnsafePtr).V0)
goto end_branch_2
} else {

}
}
{
__t2 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
})
}


