package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Data_Argonaut_Encode_composeFlipped gopurs_runtime.Value
var once_Data_Argonaut_Encode_composeFlipped sync.Once
func Get_Data_Argonaut_Encode_composeFlipped() gopurs_runtime.Value {
	once_Data_Argonaut_Encode_composeFlipped.Do(func() {
		cache_Data_Argonaut_Encode_composeFlipped = Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Argonaut_Encode_composeFlipped
}

var cache_Data_Argonaut_Encode_toJsonString gopurs_runtime.Value
var once_Data_Argonaut_Encode_toJsonString sync.Once
func Get_Data_Argonaut_Encode_toJsonString() gopurs_runtime.Value {
	once_Data_Argonaut_Encode_toJsonString.Do(func() {
		cache_Data_Argonaut_Encode_toJsonString = gopurs_runtime.Func(func(dictEncodeJson_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_Encode_toJsonString(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](dictEncodeJson_0_box))
})
	})
	return cache_Data_Argonaut_Encode_toJsonString
}

func Call_Data_Argonaut_Encode_toJsonString(dictEncodeJson_0 *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Call_Data_Argonaut_Encode_Class_encodeJson(dictEncodeJson_0), Get_Data_Argonaut_Core_stringify())
}


