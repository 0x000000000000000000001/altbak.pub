package purescript


 

import (
	"os"
	"gopurs/output/gopurs_runtime"
)

func unboxStats(arg0 interface{}) os.FileInfo {
	val := arg0.(gopurs_runtime.Value)
	return (*(*any)(val.UnsafePtr)).(os.FileInfo)
}

func Node_FS_Stats_IsFileImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return info.Mode().IsRegular()
}
func Node_FS_Stats_IsDirectoryImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return info.IsDir()
}
func Node_FS_Stats_IsBlockDeviceImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return (info.Mode() & os.ModeDevice) != 0 && (info.Mode() & os.ModeCharDevice) == 0
}
func Node_FS_Stats_IsCharacterDeviceImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return (info.Mode() & os.ModeCharDevice) != 0
}
func Node_FS_Stats_IsFIFOImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return (info.Mode() & os.ModeNamedPipe) != 0
}
func Node_FS_Stats_IsSocketImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return (info.Mode() & os.ModeSocket) != 0
}
func Node_FS_Stats_IsSymbolicLinkImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return (info.Mode() & os.ModeSymlink) != 0
}
func Node_FS_Stats_ModifiedTimeImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return float64(info.ModTime().UnixMilli())
}
func Node_FS_Stats_AccessedTimeImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return float64(info.ModTime().UnixMilli())
}
func Node_FS_Stats_StatusChangedTimeImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return float64(info.ModTime().UnixMilli())
}
func Node_FS_Stats_BirthTimeImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return float64(info.ModTime().UnixMilli())
}
func Node_FS_Stats_DevImpl(arg0 interface{}) interface{} { return 0.0 }
func Node_FS_Stats_ModeImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return float64(info.Mode())
}
func Node_FS_Stats_NlinkImpl(arg0 interface{}) interface{} { return 0.0 }
func Node_FS_Stats_UidImpl(arg0 interface{}) interface{} { return 0.0 }
func Node_FS_Stats_GidImpl(arg0 interface{}) interface{} { return 0.0 }
func Node_FS_Stats_RdevImpl(arg0 interface{}) interface{} { return 0.0 }
func Node_FS_Stats_BlkSizeImpl(arg0 interface{}) interface{} { return 0.0 }
func Node_FS_Stats_InodeImpl(arg0 interface{}) interface{} { return 0.0 }
func Node_FS_Stats_SizeImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return float64(info.Size())
}
func Node_FS_Stats_BlocksImpl(arg0 interface{}) interface{} { return 0.0 }
func Node_FS_Stats_AccessedTimeMsImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return float64(info.ModTime().UnixMilli())
}
func Node_FS_Stats_ModifiedTimeMsImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return float64(info.ModTime().UnixMilli())
}
func Node_FS_Stats_StatusChangedTimeMsImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return float64(info.ModTime().UnixMilli())
}
func Node_FS_Stats_BirthtimeMsImpl(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return float64(info.ModTime().UnixMilli())
}
func Node_FS_Stats_ShowStatsObj(arg0 interface{}) interface{} {
	info := unboxStats(arg0)
	return info.Name()
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_Node_FS_Stats_AccessedTimeImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] (ADT ["Data","JSDate","JSDate"] []))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_AccessedTimeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_AccessedTimeMsImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_AccessedTimeMsImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_BirthTimeImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] (ADT ["Data","JSDate","JSDate"] []))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_BirthTimeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_BirthtimeMsImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_BirthtimeMsImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_BlkSizeImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_BlkSizeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_BlocksImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_BlocksImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_DevImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_DevImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_GidImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_GidImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_InodeImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_InodeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_IsBlockDeviceImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Boolean)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsBlockDeviceImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_IsCharacterDeviceImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Boolean)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsCharacterDeviceImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_IsDirectoryImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Boolean)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsDirectoryImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_IsFIFOImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Boolean)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsFIFOImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_IsFileImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Boolean)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsFileImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_IsSocketImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Boolean)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsSocketImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_IsSymbolicLinkImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Boolean)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsSymbolicLinkImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_ModeImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_ModeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_ModifiedTimeImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] (ADT ["Data","JSDate","JSDate"] []))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_ModifiedTimeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_ModifiedTimeMsImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_ModifiedTimeMsImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_NlinkImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_NlinkImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_RdevImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_RdevImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_ShowStatsObj = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] String)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_ShowStatsObj(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_SizeImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_SizeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_StatusChangedTimeImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] (ADT ["Data","JSDate","JSDate"] []))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_StatusChangedTimeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_StatusChangedTimeMsImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_StatusChangedTimeMsImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stats_UidImpl = // TAST: (Func [(ADT ["Node","FS","Stats","Stats"] [])] Number)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_UidImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})

// --- Boxed-result FFI workers ---
func Node_FS_Stats_AccessedTimeImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_AccessedTimeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_AccessedTimeMsImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_AccessedTimeMsImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_BirthTimeImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_BirthTimeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_BirthtimeMsImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_BirthtimeMsImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_BlkSizeImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_BlkSizeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_BlocksImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_BlocksImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_DevImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_DevImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_GidImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_GidImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_InodeImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_InodeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_IsBlockDeviceImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsBlockDeviceImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_IsCharacterDeviceImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsCharacterDeviceImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_IsDirectoryImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsDirectoryImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_IsFIFOImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsFIFOImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_IsFileImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsFileImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_IsSocketImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsSocketImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_IsSymbolicLinkImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_IsSymbolicLinkImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_ModeImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_ModeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_ModifiedTimeImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_ModifiedTimeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_ModifiedTimeMsImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_ModifiedTimeMsImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_NlinkImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_NlinkImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_RdevImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_RdevImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_ShowStatsObj_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_ShowStatsObj(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_SizeImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_SizeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_StatusChangedTimeImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_StatusChangedTimeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_StatusChangedTimeMsImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_StatusChangedTimeMsImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}

func Node_FS_Stats_UidImpl_nativeWorker(arg0 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stats_UidImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
}
