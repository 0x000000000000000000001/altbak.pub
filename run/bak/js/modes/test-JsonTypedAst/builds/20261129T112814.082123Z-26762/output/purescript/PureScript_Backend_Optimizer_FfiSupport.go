package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_PureScript_Backend_Optimizer_FfiSupport_bind gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_FfiSupport_bind sync.Once
func Get_PureScript_Backend_Optimizer_FfiSupport_bind() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_FfiSupport_bind.Do(func() {
		cache_PureScript_Backend_Optimizer_FfiSupport_bind = Get_Control_Bind_bind__2744199284()
	})
	return cache_PureScript_Backend_Optimizer_FfiSupport_bind
}

var cache_PureScript_Backend_Optimizer_FfiSupport_pure gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_FfiSupport_pure sync.Once
func Get_PureScript_Backend_Optimizer_FfiSupport_pure() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_FfiSupport_pure.Do(func() {
		cache_PureScript_Backend_Optimizer_FfiSupport_pure = Get_Control_Applicative_pure__1139843612()
	})
	return cache_PureScript_Backend_Optimizer_FfiSupport_pure
}

var cache_PureScript_Backend_Optimizer_FfiSupport_findFfiFile gopurs_runtime.Value
var once_PureScript_Backend_Optimizer_FfiSupport_findFfiFile sync.Once
func Get_PureScript_Backend_Optimizer_FfiSupport_findFfiFile() gopurs_runtime.Value {
	once_PureScript_Backend_Optimizer_FfiSupport_findFfiFile.Do(func() {
		cache_PureScript_Backend_Optimizer_FfiSupport_findFfiFile = gopurs_runtime.Func5(func(extension_0_box gopurs_runtime.Value, extraSpagoDirs_1_box gopurs_runtime.Value, mbFfiDir_2_box gopurs_runtime.Value, modName_3_box gopurs_runtime.Value, mbModulePath_4_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_Backend_Optimizer_FfiSupport_findFfiFile(extension_0_box.StrVal(), gopurs_runtime.UnboxStringArray(extraSpagoDirs_1_box), Rebox_PureScript_Backend_Optimizer_FfiSupport_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](mbFfiDir_2_box)), modName_3_box.StrVal(), Rebox_PureScript_Backend_Optimizer_FfiSupport_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](mbModulePath_4_box)))
})
	})
	return cache_PureScript_Backend_Optimizer_FfiSupport_findFfiFile
}

func Call_PureScript_Backend_Optimizer_FfiSupport_findFfiFile(extension_0 string, extraSpagoDirs_1 []string, mbFfiDir_2 *Constructor_Data_Maybe_Just[string], modName_3 string, mbModulePath_4 *Constructor_Data_Maybe_Just[string]) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (mbFfiDir_2 == nil) {
__t1 = Get_Data_Nullable_null()
goto end_branch_1
} else {

}
}
{
if (mbFfiDir_2 != nil) {
__t1 = gopurs_runtime.Apply(Get_Data_Nullable_notNull(), gopurs_runtime.Str((mbFfiDir_2).V0))
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
var __t2 gopurs_runtime.Value
{
if (mbModulePath_4 == nil) {
__t2 = Get_Data_Nullable_null()
goto end_branch_2
} else {

}
}
{
if (mbModulePath_4 != nil) {
__t2 = gopurs_runtime.Apply(Get_Data_Nullable_notNull(), gopurs_runtime.Str((mbModulePath_4).V0))
goto end_branch_2
} else {

}
}
{
__t2 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_2:
// TAST (Let): __local_var_5_0 shape=App(Var) bindingType=Any
__local_var_5_0 := gopurs_runtime.Apply5(Get_PureScript_Backend_Optimizer_FfiSupport_findFfiFileImpl(), gopurs_runtime.Str(extension_0), func() gopurs_runtime.Value {
					arr := extraSpagoDirs_1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}(), __t1, gopurs_runtime.Str(modName_3), __t2)
_ = __local_var_5_0
__local_var_6_3 := gopurs_runtime.Apply(__local_var_5_0, gopurs_runtime.Value{})
_ = __local_var_6_3
return gopurs_runtime.UncurriedApp3(Get_Data_Nullable_nullable(), __local_var_6_3, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}, Get_Data_Maybe_Just())
})
}

func Rebox_PureScript_Backend_Optimizer_FfiSupport_3094389156_742090555(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[string] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[string]{}
		out.V0 = in.V0.StrVal()
	return out
}

func Get_PureScript_Backend_Optimizer_FfiSupport_compareIntImpl() gopurs_runtime.Value {
	return _Gopurs_PureScript_Backend_Optimizer_FfiSupport_CompareIntImpl
}

func Get_PureScript_Backend_Optimizer_FfiSupport_compareStringImpl() gopurs_runtime.Value {
	return _Gopurs_PureScript_Backend_Optimizer_FfiSupport_CompareStringImpl
}

func Get_PureScript_Backend_Optimizer_FfiSupport_findFfiFileImpl() gopurs_runtime.Value {
	return _Gopurs_PureScript_Backend_Optimizer_FfiSupport_FindFfiFileImpl
}

func Get_PureScript_Backend_Optimizer_FfiSupport_hashString() gopurs_runtime.Value {
	return _Gopurs_PureScript_Backend_Optimizer_FfiSupport_HashString
}
