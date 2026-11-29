package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Node_FS_Stats_go__append gopurs_runtime.Value
var once_Node_FS_Stats_go__append sync.Once
func Get_Node_FS_Stats_go__append() gopurs_runtime.Value {
	once_Node_FS_Stats_go__append.Do(func() {
		cache_Node_FS_Stats_go__append = Get_Data_Semigroup_append__1694605992()
	})
	return cache_Node_FS_Stats_go__append
}

var cache_Node_FS_Stats_uid gopurs_runtime.Value
var once_Node_FS_Stats_uid sync.Once
func Get_Node_FS_Stats_uid() gopurs_runtime.Value {
	once_Node_FS_Stats_uid.Do(func() {
		cache_Node_FS_Stats_uid = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_uid(s_0_box))
})
	})
	return cache_Node_FS_Stats_uid
}

var cache_Node_FS_Stats_statusChangedTimeMs gopurs_runtime.Value
var once_Node_FS_Stats_statusChangedTimeMs sync.Once
func Get_Node_FS_Stats_statusChangedTimeMs() gopurs_runtime.Value {
	once_Node_FS_Stats_statusChangedTimeMs.Do(func() {
		cache_Node_FS_Stats_statusChangedTimeMs = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_statusChangedTimeMs(s_0_box))
})
	})
	return cache_Node_FS_Stats_statusChangedTimeMs
}

var cache_Node_FS_Stats_statusChangedTime gopurs_runtime.Value
var once_Node_FS_Stats_statusChangedTime sync.Once
func Get_Node_FS_Stats_statusChangedTime() gopurs_runtime.Value {
	once_Node_FS_Stats_statusChangedTime.Do(func() {
		cache_Node_FS_Stats_statusChangedTime = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1665554298, UnsafePtr: unsafe.Pointer(Call_Node_FS_Stats_statusChangedTime(s_0_box))}
})
	})
	return cache_Node_FS_Stats_statusChangedTime
}

var cache_Node_FS_Stats_size gopurs_runtime.Value
var once_Node_FS_Stats_size sync.Once
func Get_Node_FS_Stats_size() gopurs_runtime.Value {
	once_Node_FS_Stats_size.Do(func() {
		cache_Node_FS_Stats_size = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_size(s_0_box))
})
	})
	return cache_Node_FS_Stats_size
}

var cache_Node_FS_Stats_showStats gopurs_runtime.Value
var once_Node_FS_Stats_showStats sync.Once
func Get_Node_FS_Stats_showStats() gopurs_runtime.Value {
	once_Node_FS_Stats_showStats.Do(func() {
		cache_Node_FS_Stats_showStats = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(s_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(gopurs_runtime.ConcatString("Stats ", Node_FS_Stats_ShowStatsObj_nativeWorker(s_0).StrVal()))
})}))}
	})
	return cache_Node_FS_Stats_showStats
}

var cache_Node_FS_Stats_rdev gopurs_runtime.Value
var once_Node_FS_Stats_rdev sync.Once
func Get_Node_FS_Stats_rdev() gopurs_runtime.Value {
	once_Node_FS_Stats_rdev.Do(func() {
		cache_Node_FS_Stats_rdev = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_rdev(s_0_box))
})
	})
	return cache_Node_FS_Stats_rdev
}

var cache_Node_FS_Stats_nlink gopurs_runtime.Value
var once_Node_FS_Stats_nlink sync.Once
func Get_Node_FS_Stats_nlink() gopurs_runtime.Value {
	once_Node_FS_Stats_nlink.Do(func() {
		cache_Node_FS_Stats_nlink = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_nlink(s_0_box))
})
	})
	return cache_Node_FS_Stats_nlink
}

var cache_Node_FS_Stats_modifiedTimeMs gopurs_runtime.Value
var once_Node_FS_Stats_modifiedTimeMs sync.Once
func Get_Node_FS_Stats_modifiedTimeMs() gopurs_runtime.Value {
	once_Node_FS_Stats_modifiedTimeMs.Do(func() {
		cache_Node_FS_Stats_modifiedTimeMs = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_modifiedTimeMs(s_0_box))
})
	})
	return cache_Node_FS_Stats_modifiedTimeMs
}

var cache_Node_FS_Stats_modifiedTime gopurs_runtime.Value
var once_Node_FS_Stats_modifiedTime sync.Once
func Get_Node_FS_Stats_modifiedTime() gopurs_runtime.Value {
	once_Node_FS_Stats_modifiedTime.Do(func() {
		cache_Node_FS_Stats_modifiedTime = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1665554298, UnsafePtr: unsafe.Pointer(Call_Node_FS_Stats_modifiedTime(s_0_box))}
})
	})
	return cache_Node_FS_Stats_modifiedTime
}

var cache_Node_FS_Stats_mode gopurs_runtime.Value
var once_Node_FS_Stats_mode sync.Once
func Get_Node_FS_Stats_mode() gopurs_runtime.Value {
	once_Node_FS_Stats_mode.Do(func() {
		cache_Node_FS_Stats_mode = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_mode(s_0_box))
})
	})
	return cache_Node_FS_Stats_mode
}

var cache_Node_FS_Stats_isSymbolicLink gopurs_runtime.Value
var once_Node_FS_Stats_isSymbolicLink sync.Once
func Get_Node_FS_Stats_isSymbolicLink() gopurs_runtime.Value {
	once_Node_FS_Stats_isSymbolicLink.Do(func() {
		cache_Node_FS_Stats_isSymbolicLink = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Node_FS_Stats_isSymbolicLink(s_0_box))
})
	})
	return cache_Node_FS_Stats_isSymbolicLink
}

var cache_Node_FS_Stats_isSocket gopurs_runtime.Value
var once_Node_FS_Stats_isSocket sync.Once
func Get_Node_FS_Stats_isSocket() gopurs_runtime.Value {
	once_Node_FS_Stats_isSocket.Do(func() {
		cache_Node_FS_Stats_isSocket = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Node_FS_Stats_isSocket(s_0_box))
})
	})
	return cache_Node_FS_Stats_isSocket
}

var cache_Node_FS_Stats_isFile gopurs_runtime.Value
var once_Node_FS_Stats_isFile sync.Once
func Get_Node_FS_Stats_isFile() gopurs_runtime.Value {
	once_Node_FS_Stats_isFile.Do(func() {
		cache_Node_FS_Stats_isFile = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Node_FS_Stats_isFile(s_0_box))
})
	})
	return cache_Node_FS_Stats_isFile
}

var cache_Node_FS_Stats_isFIFO gopurs_runtime.Value
var once_Node_FS_Stats_isFIFO sync.Once
func Get_Node_FS_Stats_isFIFO() gopurs_runtime.Value {
	once_Node_FS_Stats_isFIFO.Do(func() {
		cache_Node_FS_Stats_isFIFO = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Node_FS_Stats_isFIFO(s_0_box))
})
	})
	return cache_Node_FS_Stats_isFIFO
}

var cache_Node_FS_Stats_isDirectory gopurs_runtime.Value
var once_Node_FS_Stats_isDirectory sync.Once
func Get_Node_FS_Stats_isDirectory() gopurs_runtime.Value {
	once_Node_FS_Stats_isDirectory.Do(func() {
		cache_Node_FS_Stats_isDirectory = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Node_FS_Stats_isDirectory(s_0_box))
})
	})
	return cache_Node_FS_Stats_isDirectory
}

var cache_Node_FS_Stats_isCharacterDevice gopurs_runtime.Value
var once_Node_FS_Stats_isCharacterDevice sync.Once
func Get_Node_FS_Stats_isCharacterDevice() gopurs_runtime.Value {
	once_Node_FS_Stats_isCharacterDevice.Do(func() {
		cache_Node_FS_Stats_isCharacterDevice = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Node_FS_Stats_isCharacterDevice(s_0_box))
})
	})
	return cache_Node_FS_Stats_isCharacterDevice
}

var cache_Node_FS_Stats_isBlockDevice gopurs_runtime.Value
var once_Node_FS_Stats_isBlockDevice sync.Once
func Get_Node_FS_Stats_isBlockDevice() gopurs_runtime.Value {
	once_Node_FS_Stats_isBlockDevice.Do(func() {
		cache_Node_FS_Stats_isBlockDevice = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Node_FS_Stats_isBlockDevice(s_0_box))
})
	})
	return cache_Node_FS_Stats_isBlockDevice
}

var cache_Node_FS_Stats_inode gopurs_runtime.Value
var once_Node_FS_Stats_inode sync.Once
func Get_Node_FS_Stats_inode() gopurs_runtime.Value {
	once_Node_FS_Stats_inode.Do(func() {
		cache_Node_FS_Stats_inode = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_inode(s_0_box))
})
	})
	return cache_Node_FS_Stats_inode
}

var cache_Node_FS_Stats_gid gopurs_runtime.Value
var once_Node_FS_Stats_gid sync.Once
func Get_Node_FS_Stats_gid() gopurs_runtime.Value {
	once_Node_FS_Stats_gid.Do(func() {
		cache_Node_FS_Stats_gid = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_gid(s_0_box))
})
	})
	return cache_Node_FS_Stats_gid
}

var cache_Node_FS_Stats_dev gopurs_runtime.Value
var once_Node_FS_Stats_dev sync.Once
func Get_Node_FS_Stats_dev() gopurs_runtime.Value {
	once_Node_FS_Stats_dev.Do(func() {
		cache_Node_FS_Stats_dev = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_dev(s_0_box))
})
	})
	return cache_Node_FS_Stats_dev
}

var cache_Node_FS_Stats_blocks gopurs_runtime.Value
var once_Node_FS_Stats_blocks sync.Once
func Get_Node_FS_Stats_blocks() gopurs_runtime.Value {
	once_Node_FS_Stats_blocks.Do(func() {
		cache_Node_FS_Stats_blocks = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_blocks(s_0_box))
})
	})
	return cache_Node_FS_Stats_blocks
}

var cache_Node_FS_Stats_blkSize gopurs_runtime.Value
var once_Node_FS_Stats_blkSize sync.Once
func Get_Node_FS_Stats_blkSize() gopurs_runtime.Value {
	once_Node_FS_Stats_blkSize.Do(func() {
		cache_Node_FS_Stats_blkSize = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_blkSize(s_0_box))
})
	})
	return cache_Node_FS_Stats_blkSize
}

var cache_Node_FS_Stats_birthtimeMs gopurs_runtime.Value
var once_Node_FS_Stats_birthtimeMs sync.Once
func Get_Node_FS_Stats_birthtimeMs() gopurs_runtime.Value {
	once_Node_FS_Stats_birthtimeMs.Do(func() {
		cache_Node_FS_Stats_birthtimeMs = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_birthtimeMs(s_0_box))
})
	})
	return cache_Node_FS_Stats_birthtimeMs
}

var cache_Node_FS_Stats_birthTime gopurs_runtime.Value
var once_Node_FS_Stats_birthTime sync.Once
func Get_Node_FS_Stats_birthTime() gopurs_runtime.Value {
	once_Node_FS_Stats_birthTime.Do(func() {
		cache_Node_FS_Stats_birthTime = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1665554298, UnsafePtr: unsafe.Pointer(Call_Node_FS_Stats_birthTime(s_0_box))}
})
	})
	return cache_Node_FS_Stats_birthTime
}

var cache_Node_FS_Stats_accessedTimeMs gopurs_runtime.Value
var once_Node_FS_Stats_accessedTimeMs sync.Once
func Get_Node_FS_Stats_accessedTimeMs() gopurs_runtime.Value {
	once_Node_FS_Stats_accessedTimeMs.Do(func() {
		cache_Node_FS_Stats_accessedTimeMs = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Float(Call_Node_FS_Stats_accessedTimeMs(s_0_box))
})
	})
	return cache_Node_FS_Stats_accessedTimeMs
}

var cache_Node_FS_Stats_accessedTime gopurs_runtime.Value
var once_Node_FS_Stats_accessedTime sync.Once
func Get_Node_FS_Stats_accessedTime() gopurs_runtime.Value {
	once_Node_FS_Stats_accessedTime.Do(func() {
		cache_Node_FS_Stats_accessedTime = gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1665554298, UnsafePtr: unsafe.Pointer(Call_Node_FS_Stats_accessedTime(s_0_box))}
})
	})
	return cache_Node_FS_Stats_accessedTime
}

func Call_Node_FS_Stats_uid(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_UidImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_statusChangedTimeMs(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_StatusChangedTimeMsImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_statusChangedTime(s_0 gopurs_runtime.Value) *Constructor_Data_DateTime_DateTime {
// TAST (Let): __local_var_1_0 shape=App(Var) bindingType=(TypeVar c$scope6)
__local_var_1_0 := gopurs_runtime.Apply(Get_Data_JSDate_toInstant(), Node_FS_Stats_StatusChangedTimeImpl_nativeWorker(s_0))
_ = __local_var_1_0
var __t1 *Constructor_Data_DateTime_DateTime
{
if (__local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 930809136 && __local_var_1_0.UnsafePtr != nil) {
__t1 = gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](gopurs_runtime.Apply(Get_Data_DateTime_Instant_toDateTime(), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0))
goto end_branch_1
} else {

}
}
{
__t1 = gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](Call_Partial_Unsafe_unsafeCrashWith("Impossible: `statusChangedTime` returned invalid DateTime value."))
}
end_branch_1:
return __t1
}

func Call_Node_FS_Stats_size(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_SizeImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_rdev(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_RdevImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_nlink(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_NlinkImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_modifiedTimeMs(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_ModifiedTimeMsImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_modifiedTime(s_0 gopurs_runtime.Value) *Constructor_Data_DateTime_DateTime {
// TAST (Let): __local_var_1_0 shape=App(Var) bindingType=(TypeVar c$scope6)
__local_var_1_0 := gopurs_runtime.Apply(Get_Data_JSDate_toInstant(), Node_FS_Stats_ModifiedTimeImpl_nativeWorker(s_0))
_ = __local_var_1_0
var __t1 *Constructor_Data_DateTime_DateTime
{
if (__local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 930809136 && __local_var_1_0.UnsafePtr != nil) {
__t1 = gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](gopurs_runtime.Apply(Get_Data_DateTime_Instant_toDateTime(), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0))
goto end_branch_1
} else {

}
}
{
__t1 = gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](Call_Partial_Unsafe_unsafeCrashWith("Impossible: `modifiedTime` returned invalid DateTime value."))
}
end_branch_1:
return __t1
}

func Call_Node_FS_Stats_mode(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_ModeImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_isSymbolicLink(s_0 gopurs_runtime.Value) bool {
return (Node_FS_Stats_IsSymbolicLinkImpl_nativeWorker(s_0).IntVal) != (0)
}

func Call_Node_FS_Stats_isSocket(s_0 gopurs_runtime.Value) bool {
return (Node_FS_Stats_IsSocketImpl_nativeWorker(s_0).IntVal) != (0)
}

func Call_Node_FS_Stats_isFile(s_0 gopurs_runtime.Value) bool {
return (Node_FS_Stats_IsFileImpl_nativeWorker(s_0).IntVal) != (0)
}

func Call_Node_FS_Stats_isFIFO(s_0 gopurs_runtime.Value) bool {
return (Node_FS_Stats_IsFIFOImpl_nativeWorker(s_0).IntVal) != (0)
}

func Call_Node_FS_Stats_isDirectory(s_0 gopurs_runtime.Value) bool {
return (Node_FS_Stats_IsDirectoryImpl_nativeWorker(s_0).IntVal) != (0)
}

func Call_Node_FS_Stats_isCharacterDevice(s_0 gopurs_runtime.Value) bool {
return (Node_FS_Stats_IsCharacterDeviceImpl_nativeWorker(s_0).IntVal) != (0)
}

func Call_Node_FS_Stats_isBlockDevice(s_0 gopurs_runtime.Value) bool {
return (Node_FS_Stats_IsBlockDeviceImpl_nativeWorker(s_0).IntVal) != (0)
}

func Call_Node_FS_Stats_inode(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_InodeImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_gid(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_GidImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_dev(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_DevImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_blocks(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_BlocksImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_blkSize(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_BlkSizeImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_birthtimeMs(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_BirthtimeMsImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_birthTime(s_0 gopurs_runtime.Value) *Constructor_Data_DateTime_DateTime {
// TAST (Let): __local_var_1_0 shape=App(Var) bindingType=(TypeVar c$scope6)
__local_var_1_0 := gopurs_runtime.Apply(Get_Data_JSDate_toInstant(), Node_FS_Stats_BirthTimeImpl_nativeWorker(s_0))
_ = __local_var_1_0
var __t1 *Constructor_Data_DateTime_DateTime
{
if (__local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 930809136 && __local_var_1_0.UnsafePtr != nil) {
__t1 = gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](gopurs_runtime.Apply(Get_Data_DateTime_Instant_toDateTime(), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0))
goto end_branch_1
} else {

}
}
{
__t1 = gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](Call_Partial_Unsafe_unsafeCrashWith("Impossible: `birthTime` returned invalid DateTime value."))
}
end_branch_1:
return __t1
}

func Call_Node_FS_Stats_accessedTimeMs(s_0 gopurs_runtime.Value) float64 {
return Node_FS_Stats_AccessedTimeMsImpl_nativeWorker(s_0).FloatVal()
}

func Call_Node_FS_Stats_accessedTime(s_0 gopurs_runtime.Value) *Constructor_Data_DateTime_DateTime {
// TAST (Let): __local_var_1_0 shape=App(Var) bindingType=(TypeVar c$scope6)
__local_var_1_0 := gopurs_runtime.Apply(Get_Data_JSDate_toInstant(), Node_FS_Stats_AccessedTimeImpl_nativeWorker(s_0))
_ = __local_var_1_0
var __t1 *Constructor_Data_DateTime_DateTime
{
if (__local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 930809136 && __local_var_1_0.UnsafePtr != nil) {
__t1 = gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](gopurs_runtime.Apply(Get_Data_DateTime_Instant_toDateTime(), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0))
goto end_branch_1
} else {

}
}
{
__t1 = gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](Call_Partial_Unsafe_unsafeCrashWith("Impossible: `accessedTime` returned invalid DateTime value."))
}
end_branch_1:
return __t1
}

func Get_Node_FS_Stats_accessedTimeImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_AccessedTimeImpl
}

func Get_Node_FS_Stats_accessedTimeMsImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_AccessedTimeMsImpl
}

func Get_Node_FS_Stats_birthTimeImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_BirthTimeImpl
}

func Get_Node_FS_Stats_birthtimeMsImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_BirthtimeMsImpl
}

func Get_Node_FS_Stats_blkSizeImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_BlkSizeImpl
}

func Get_Node_FS_Stats_blocksImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_BlocksImpl
}

func Get_Node_FS_Stats_devImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_DevImpl
}

func Get_Node_FS_Stats_gidImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_GidImpl
}

func Get_Node_FS_Stats_inodeImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_InodeImpl
}

func Get_Node_FS_Stats_isBlockDeviceImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_IsBlockDeviceImpl
}

func Get_Node_FS_Stats_isCharacterDeviceImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_IsCharacterDeviceImpl
}

func Get_Node_FS_Stats_isDirectoryImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_IsDirectoryImpl
}

func Get_Node_FS_Stats_isFIFOImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_IsFIFOImpl
}

func Get_Node_FS_Stats_isFileImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_IsFileImpl
}

func Get_Node_FS_Stats_isSocketImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_IsSocketImpl
}

func Get_Node_FS_Stats_isSymbolicLinkImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_IsSymbolicLinkImpl
}

func Get_Node_FS_Stats_modeImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_ModeImpl
}

func Get_Node_FS_Stats_modifiedTimeImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_ModifiedTimeImpl
}

func Get_Node_FS_Stats_modifiedTimeMsImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_ModifiedTimeMsImpl
}

func Get_Node_FS_Stats_nlinkImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_NlinkImpl
}

func Get_Node_FS_Stats_rdevImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_RdevImpl
}

func Get_Node_FS_Stats_showStatsObj() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_ShowStatsObj
}

func Get_Node_FS_Stats_sizeImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_SizeImpl
}

func Get_Node_FS_Stats_statusChangedTimeImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_StatusChangedTimeImpl
}

func Get_Node_FS_Stats_statusChangedTimeMsImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_StatusChangedTimeMsImpl
}

func Get_Node_FS_Stats_uidImpl() gopurs_runtime.Value {
	return _Gopurs_Node_FS_Stats_UidImpl
}
