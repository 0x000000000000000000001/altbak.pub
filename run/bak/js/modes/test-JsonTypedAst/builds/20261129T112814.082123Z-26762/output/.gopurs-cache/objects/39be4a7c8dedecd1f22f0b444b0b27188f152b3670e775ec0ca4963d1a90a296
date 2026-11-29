package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Node_FS_FileLink gopurs_runtime.Value
var once_Node_FS_FileLink sync.Once
func Get_Node_FS_FileLink() gopurs_runtime.Value {
	once_Node_FS_FileLink.Do(func() {
		cache_Node_FS_FileLink = gopurs_runtime.Value{Type: 9, IntVal: int64(412807545), UnsafePtr: nil}
	})
	return cache_Node_FS_FileLink
}

var cache_Node_FS_DirLink gopurs_runtime.Value
var once_Node_FS_DirLink sync.Once
func Get_Node_FS_DirLink() gopurs_runtime.Value {
	once_Node_FS_DirLink.Do(func() {
		cache_Node_FS_DirLink = gopurs_runtime.Value{Type: 9, IntVal: int64(1233639648), UnsafePtr: nil}
	})
	return cache_Node_FS_DirLink
}

var cache_Node_FS_JunctionLink gopurs_runtime.Value
var once_Node_FS_JunctionLink sync.Once
func Get_Node_FS_JunctionLink() gopurs_runtime.Value {
	once_Node_FS_JunctionLink.Do(func() {
		cache_Node_FS_JunctionLink = gopurs_runtime.Value{Type: 9, IntVal: int64(2452691345), UnsafePtr: nil}
	})
	return cache_Node_FS_JunctionLink
}

var cache_Node_FS_symlinkTypeToNode gopurs_runtime.Value
var once_Node_FS_symlinkTypeToNode sync.Once
func Get_Node_FS_symlinkTypeToNode() gopurs_runtime.Value {
	once_Node_FS_symlinkTypeToNode.Do(func() {
		cache_Node_FS_symlinkTypeToNode = gopurs_runtime.Func(func(ty_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(Call_Node_FS_symlinkTypeToNode(uint32(ty_0_box.IntVal)))
})
	})
	return cache_Node_FS_symlinkTypeToNode
}

var cache_Node_FS_showSymlinkType gopurs_runtime.Value
var once_Node_FS_showSymlinkType sync.Once
func Get_Node_FS_showSymlinkType() gopurs_runtime.Value {
	once_Node_FS_showSymlinkType.Do(func() {
		cache_Node_FS_showSymlinkType = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Node_FS_1209612131_1386611502((&Constructor_Data_Show_Show[uint32]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t3 gopurs_runtime.Value
{
var __t_tag_0 uint32 = uint32(v_0.IntVal)
_ = __t_tag_0
if (uint32(__t_tag_0) == 412807545) {
__t3 = gopurs_runtime.StrWithCodeUnits("FileLink", 8)
goto end_branch_3
} else {

}
}
{
var __t_tag_1 uint32 = uint32(v_0.IntVal)
_ = __t_tag_1
if (uint32(__t_tag_1) == 1233639648) {
__t3 = gopurs_runtime.StrWithCodeUnits("DirLink", 7)
goto end_branch_3
} else {

}
}
{
var __t_tag_2 uint32 = uint32(v_0.IntVal)
_ = __t_tag_2
if (uint32(__t_tag_2) == 2452691345) {
__t3 = gopurs_runtime.StrWithCodeUnits("JunctionLink", 12)
goto end_branch_3
} else {

}
}
{
__t3 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
})})))}
	})
	return cache_Node_FS_showSymlinkType
}

var cache_Node_FS_eqSymlinkType gopurs_runtime.Value
var once_Node_FS_eqSymlinkType sync.Once
func Get_Node_FS_eqSymlinkType() gopurs_runtime.Value {
	once_Node_FS_eqSymlinkType.Do(func() {
		cache_Node_FS_eqSymlinkType = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Node_FS_3768443459_3790796878((&Constructor_Data_Eq_Eq[uint32]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t7 gopurs_runtime.Value
{
var __t_tag_3 uint32 = uint32(x_0.IntVal)
_ = __t_tag_3
if (uint32(__t_tag_3) == 412807545) {
var __t_tag_4 uint32 = uint32(y_1.IntVal)
_ = __t_tag_4
__t7 = gopurs_runtime.Bool((uint32(__t_tag_4) == 412807545))
goto end_branch_7
} else {

}
}
{
var __t_tag_5 uint32 = uint32(x_0.IntVal)
_ = __t_tag_5
if (uint32(__t_tag_5) == 1233639648) {
var __t_tag_6 uint32 = uint32(y_1.IntVal)
_ = __t_tag_6
__t7 = gopurs_runtime.Bool((uint32(__t_tag_6) == 1233639648))
goto end_branch_7
} else {

}
}
{
var __t_tag_0 uint32 = uint32(x_0.IntVal)
_ = __t_tag_0
var __t_and_2 bool = false
if (uint32(__t_tag_0) == 2452691345) {
var __t_tag_1 uint32 = uint32(y_1.IntVal)
_ = __t_tag_1
__t_and_2 = (uint32(__t_tag_1) == 2452691345)
} else {

}
__t7 = gopurs_runtime.Bool(__t_and_2)
}
end_branch_7:
return __t7
})})))}
	})
	return cache_Node_FS_eqSymlinkType
}

type Constructor_Node_FS_FileLink struct {
	Rc uint32
}


type Constructor_Node_FS_DirLink struct {
	Rc uint32
}


type Constructor_Node_FS_JunctionLink struct {
	Rc uint32
}


func Call_Node_FS_symlinkTypeToNode(ty_0 uint32) string {
var __t0 string
{
if (ty_0 == 412807545) {
__t0 = "file"
goto end_branch_0
} else {

}
}
{
if (ty_0 == 1233639648) {
__t0 = "dir"
goto end_branch_0
} else {

}
}
{
if (ty_0 == 2452691345) {
__t0 = "junction"
goto end_branch_0
} else {

}
}
{
__t0 = func() string { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Rebox_Node_FS_1209612131_1386611502(in *Constructor_Data_Show_Show[uint32]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Node_FS_3768443459_3790796878(in *Constructor_Data_Eq_Eq[uint32]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}


