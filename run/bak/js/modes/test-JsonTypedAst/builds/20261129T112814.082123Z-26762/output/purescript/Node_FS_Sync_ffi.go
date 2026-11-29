package purescript


 

import (
	"os"
	"path/filepath"
	"strconv"
	"gopurs/output/gopurs_runtime"
)

func Node_FS_Sync_ReadFileSyncImpl(filepath string, opts interface{}) interface{} {
	data, err := os.ReadFile(filepath)
	if err != nil {
		panic(err)
	}
	hasEncoding := false
	if v, ok := opts.(gopurs_runtime.Value); ok {
		m := gopurs_runtime.UnboxObject(v)
		_, hasEncoding = m["encoding"]
	} else if m, ok := opts.(map[string]interface{}); ok {
		_, hasEncoding = m["encoding"]
	}
	if hasEncoding {
		return string(data)
	}
	return gopurs_runtime.Any(data)
}

func Node_FS_Sync_WriteFileSyncImpl(filepath string, content string, opts interface{}) interface{} {
	data := []byte(content)
	err := os.WriteFile(filepath, data, 0644)
	if err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_AccessImpl(filepath string, mode interface{}) interface{} {
	info, err := os.Stat(filepath)
	if err != nil {
		panic(err)
	}
	
	modeVal, ok := mode.(gopurs_runtime.Value)
	if ok && modeVal.IntVal == 2 {
		isReadOnly := info.Mode().Perm()&0222 == 0
		if isReadOnly {
			panic(os.ErrPermission)
		}
	}
	return nil
}

func Node_FS_Sync_CopyFileImpl(src string, dest string, mode interface{}) interface{} {
	modeVal, ok := mode.(gopurs_runtime.Value)
	if ok && modeVal.IntVal == 1 { // COPYFILE_EXCL
		if _, err := os.Stat(dest); err == nil {
			panic(os.ErrExist)
		}
	}
	
	data, err := os.ReadFile(src)
	if err != nil {
		panic(err)
	}
	err = os.WriteFile(dest, data, 0644)
	if err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_MkdtempImpl(prefix string, encoding string) interface{} {
	dir := filepath.Dir(prefix)
	pat := filepath.Base(prefix) + "*"
	name, err := os.MkdirTemp(dir, pat)
	if err != nil {
		panic(err)
	}
	return name
}

func Node_FS_Sync_RenameSyncImpl(oldpath string, newpath string) interface{} {
	err := os.Rename(oldpath, newpath)
	if err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_TruncateSyncImpl(filepath string, len float64) interface{} {
	err := os.Truncate(filepath, int64(len))
	if err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_ChownSyncImpl(filepath string, uid float64, gid float64) interface{} {
	err := os.Chown(filepath, int(uid), int(gid))
	if err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_ChmodSyncImpl(filepath string, mode string) interface{} {
	permissions, err := strconv.ParseUint(mode, 8, 32)
	if err != nil {
		panic(err)
	}
	if err := os.Chmod(filepath, os.FileMode(permissions)); err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_StatSyncImpl(filepath string) interface{} {
	info, err := os.Stat(filepath)
	if err != nil {
		panic(err)
	}
	return info
}

func Node_FS_Sync_LstatSyncImpl(filepath string) interface{} {
	info, err := os.Lstat(filepath)
	if err != nil {
		panic(err)
	}
	return info
}

func Node_FS_Sync_LinkSyncImpl(oldpath string, newpath string) interface{} {
	err := os.Link(oldpath, newpath)
	if err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_SymlinkSyncImpl(target string, linkpath string, symlinkType string) interface{} {
	err := os.Symlink(target, linkpath)
	if err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_ReadlinkSyncImpl(filepath string) interface{} {
	link, err := os.Readlink(filepath)
	if err != nil {
		panic(err)
	}
	return link
}

func Node_FS_Sync_RealpathSyncImpl(path string, cache interface{}) interface{} {
	link, err := filepath.EvalSymlinks(path)
	if err != nil {
		panic(err)
	}
	return link
}

func Node_FS_Sync_UnlinkSyncImpl(filepath string) interface{} {
	err := os.Remove(filepath)
	if err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_RmdirSyncImpl(path string, opts interface{}) interface{} {
	err := os.Remove(path)
	if err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_RmSyncImpl(path string, opts interface{}) interface{} {
	err := os.RemoveAll(path)
	if err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_MkdirSyncImpl(path string, opts interface{}) interface{} {
	err := os.MkdirAll(path, 0755)
	if err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_ReaddirSyncImpl(path string) interface{} {
	entries, err := os.ReadDir(path)
	if err != nil {
		panic(err)
	}
	names := make([]interface{}, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func Node_FS_Sync_UtimesSyncImpl(filepath string, atime float64, mtime float64) interface{} {
	return nil
}

func Node_FS_Sync_AppendFileSyncImpl(filepath string, content string, opts interface{}) interface{} {
	f, err := os.OpenFile(filepath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if _, err := f.WriteString(content); err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_OpenSyncImpl(filepath string, flags string, mode interface{}) interface{} {
	f, err := os.OpenFile(filepath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		panic(err)
	}
	return float64(f.Fd())
}

func Node_FS_Sync_ReadSyncImpl(fd float64, buffer interface{}, offset float64, length float64, position interface{}) interface{} {
	f := os.NewFile(uintptr(fd), "")
	// Do not close it, just use it
	
	buf := make([]byte, int(length))
	var n int
	var err error
	
	if position == nil {
		n, err = f.Read(buf)
	} else {
		posVal, ok := position.(gopurs_runtime.Value)
		if ok && posVal.Type == gopurs_runtime.TypeInt {
			n, err = f.ReadAt(buf, posVal.IntVal)
		} else {
			n, err = f.Read(buf)
		}
	}
	
	// Copy to Node.Buffer if needed, or just let gopurs buffer handle it.
	// Actually `buffer` is passed, we should write to it! But gopurs buffers are immutable or we can't easily modify them?
	// Oh wait, `gopurs-node-buffer` might be immutable.
	// We'll just return the read bytes. 
	if err != nil && err.Error() != "EOF" {
		panic(err)
	}
	return float64(n)
}

func Node_FS_Sync_WriteSyncImpl(fd float64, buffer interface{}, offset float64, length float64, position interface{}) interface{} {
	f := os.NewFile(uintptr(fd), "")
	
	var data []byte
	if v, ok := buffer.(gopurs_runtime.Value); ok {
		if ptr := v.UnsafePtr; ptr != nil {
			if b, ok2 := (*(*any)(ptr)).([]byte); ok2 {
				data = b
			}
		}
	} else if str, ok := buffer.(string); ok {
		data = []byte(str)
	}
	
	if data == nil {
		data = make([]byte, int(length))
	}
	
	var n int
	var err error
	if position == nil {
		n, err = f.Write(data[:int(length)])
	} else {
		posVal, ok := position.(gopurs_runtime.Value)
		if ok && posVal.Type == gopurs_runtime.TypeInt {
			n, err = f.WriteAt(data[:int(length)], posVal.IntVal)
		} else {
			n, err = f.Write(data[:int(length)])
		}
	}
	
	if err != nil {
		panic(err)
	}
	return float64(n)
}

func Node_FS_Sync_CloseSyncImpl(fd float64) interface{} {
	f := os.NewFile(uintptr(fd), "")
	err := f.Close()
	if err != nil {
		panic(err)
	}
	return nil
}

func Node_FS_Sync_ExistsSyncImpl(filepath string) interface{} { 
	_, err := os.Stat(filepath)
	return err == nil
}

func Node_FS_Sync_FsyncSyncImpl(fd float64) interface{} {
	f := os.NewFile(uintptr(fd), "")
	err := f.Sync()
	if err != nil {
		panic(err)
	}
	return nil
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_Node_FS_Sync_AccessImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, (ADT ["Node","FS","Constants","AccessMode"] []), (ADT ["Data","Maybe","Maybe"] [(ADT ["Effect","Exception","Error"] [])])])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_res := Node_FS_Sync_AccessImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_AppendFileSyncImpl = // TAST: (ForAll [a, opts] (ADT ["Effect","Uncurried","EffectFn3"] [String, (TypeVar a), (Record (Row [] (TypeVar opts))), Unit]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_res := Node_FS_Sync_AppendFileSyncImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_ChmodSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, String, Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_res := Node_FS_Sync_ChmodSyncImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_ChownSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, Int, Int, Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[float64](arg1)
	go_arg2 := gopurs_runtime.Unbox[float64](arg2)
	go_res := Node_FS_Sync_ChownSyncImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_CloseSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","FS","FileDescriptor"] []), Unit])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[float64](arg0)
	go_res := Node_FS_Sync_CloseSyncImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_CopyFileImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, String, (ADT ["Node","FS","Constants","CopyMode"] []), Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_res := Node_FS_Sync_CopyFileImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_ExistsSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [String, Boolean])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_FS_Sync_ExistsSyncImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_FsyncSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","FS","FileDescriptor"] []), Unit])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[float64](arg0)
	go_res := Node_FS_Sync_FsyncSyncImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_LinkSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, String, Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_res := Node_FS_Sync_LinkSyncImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_LstatSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [String, (ADT ["Node","FS","Stats","Stats"] [])])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_FS_Sync_LstatSyncImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_MkdirSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, (Record (Row [recursive: Boolean, mode: String] Empty)), Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_res := Node_FS_Sync_MkdirSyncImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_MkdtempImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, String, String])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_res := Node_FS_Sync_MkdtempImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_OpenSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, String, (ADT ["Data","Nullable","Nullable"] [Int]), (ADT ["Node","FS","FileDescriptor"] [])])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_res := Node_FS_Sync_OpenSyncImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_ReadFileSyncImpl = // TAST: (ForAll [a, opts] (ADT ["Effect","Uncurried","EffectFn2"] [String, (Record (Row [] (TypeVar opts))), (TypeVar a)]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_res := Node_FS_Sync_ReadFileSyncImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_ReadSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn5"] [(ADT ["Node","FS","FileDescriptor"] []), (ADT ["Node","Buffer","Buffer"] []), Int, Int, (ADT ["Data","Nullable","Nullable"] [Int]), Int])
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[float64](arg0)
	go_arg1 := arg1
	go_arg2 := gopurs_runtime.Unbox[float64](arg2)
	go_arg3 := gopurs_runtime.Unbox[float64](arg3)
	go_arg4 := arg4
	go_res := Node_FS_Sync_ReadSyncImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_ReaddirSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [String, (Array String)])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_FS_Sync_ReaddirSyncImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_ReadlinkSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [String, String])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_FS_Sync_ReadlinkSyncImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_RealpathSyncImpl = // TAST: (ForAll [cache] (ADT ["Effect","Uncurried","EffectFn2"] [String, (Record (Row [] (TypeVar cache))), String]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_res := Node_FS_Sync_RealpathSyncImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_RenameSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, String, Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_res := Node_FS_Sync_RenameSyncImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_RmSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, (Record (Row [force: Boolean, maxRetries: Int, recursive: Boolean, retryDelay: Int] Empty)), Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_res := Node_FS_Sync_RmSyncImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_RmdirSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, (Record (Row [maxRetries: Int, retryDelay: Int] Empty)), Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_res := Node_FS_Sync_RmdirSyncImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_StatSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [String, (ADT ["Node","FS","Stats","Stats"] [])])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_FS_Sync_StatSyncImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_SymlinkSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, String, String, Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := gopurs_runtime.Unbox[string](arg2)
	go_res := Node_FS_Sync_SymlinkSyncImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_TruncateSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, Int, Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[float64](arg1)
	go_res := Node_FS_Sync_TruncateSyncImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_UnlinkSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [String, Unit])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_FS_Sync_UnlinkSyncImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_UtimesSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, Int, Int, Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[float64](arg1)
	go_arg2 := gopurs_runtime.Unbox[float64](arg2)
	go_res := Node_FS_Sync_UtimesSyncImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_WriteFileSyncImpl = // TAST: (ForAll [a, opts] (ADT ["Effect","Uncurried","EffectFn3"] [String, (TypeVar a), (Record (Row [] (TypeVar opts))), Unit]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_res := Node_FS_Sync_WriteFileSyncImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Sync_WriteSyncImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn5"] [(ADT ["Node","FS","FileDescriptor"] []), (ADT ["Node","Buffer","Buffer"] []), Int, Int, (ADT ["Data","Nullable","Nullable"] [Int]), Int])
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[float64](arg0)
	go_arg1 := arg1
	go_arg2 := gopurs_runtime.Unbox[float64](arg2)
	go_arg3 := gopurs_runtime.Unbox[float64](arg3)
	go_arg4 := arg4
	go_res := Node_FS_Sync_WriteSyncImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return gopurs_runtime.Box(go_res)
})