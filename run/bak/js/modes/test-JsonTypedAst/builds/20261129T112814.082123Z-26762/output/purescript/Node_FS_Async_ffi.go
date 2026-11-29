package purescript


 

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"gopurs/output/gopurs_runtime"
)

func unboxString(v interface{}) string {
	return v.(string)
}

func Node_FS_Async_MkdirImpl(path string, opts interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		err := os.MkdirAll(path, 0755)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, nil)
		}
	}()
	return nil
}

func Node_FS_Async_ReadFileImpl(filepath string, opts interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		data, err := os.ReadFile(filepath)
		if err != nil {
			cb(err, nil)
		} else {
			hasEncoding := false
			if v, ok := opts.(gopurs_runtime.Value); ok {
				m := gopurs_runtime.UnboxObject(v)
				_, hasEncoding = m["encoding"]
			} else if m, ok := opts.(map[string]interface{}); ok {
				_, hasEncoding = m["encoding"]
			}
			if hasEncoding {
				cb(nil, string(data))
			} else {
				cb(nil, gopurs_runtime.Any(data))
			}
		}
	}()
	return nil
}

func Node_FS_Async_WriteFileImpl(filepath string, content string, opts interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		data := []byte(content)
		err := os.WriteFile(filepath, data, 0644)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, nil)
		}
	}()
	return nil
}

func Node_FS_Async_AccessImpl(filepath string, mode interface{}, cb func(interface{}) interface{}) interface{} {
	go func() {
		info, err := os.Stat(filepath)
		if err != nil {
			cb(err)
			return
		}
		
		modeVal, ok := mode.(gopurs_runtime.Value)
		if ok && modeVal.IntVal == 2 {
			isReadOnly := info.Mode().Perm()&0222 == 0
			if isReadOnly {
				cb(os.ErrPermission)
				return
			}
		}
		cb(nil)
	}()
	return nil
}

func Node_FS_Async_CopyFileImpl(src string, dest string, mode interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		modeVal, ok := mode.(gopurs_runtime.Value)
		if ok && modeVal.IntVal == 1 { // COPYFILE_EXCL
			if _, err := os.Stat(dest); err == nil {
				cb(os.ErrExist, nil)
				return
			}
		}
		
		data, err := os.ReadFile(src)
		if err != nil {
			cb(err, nil)
			return
		}
		err = os.WriteFile(dest, data, 0644)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, nil)
		}
	}()
	return nil
}

func Node_FS_Async_MkdtempImpl(prefix string, encoding string, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		dir := filepath.Dir(prefix)
		pat := filepath.Base(prefix) + "*"
		name, err := os.MkdirTemp(dir, pat)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, name)
		}
	}()
	return nil
}

func Node_FS_Async_RenameImpl(oldPath string, newPath string, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		err := os.Rename(oldPath, newPath)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, nil)
		}
	}()
	return nil
}

func Node_FS_Async_TruncateImpl(path string, len interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		l := 0.0
		if val, ok := len.(gopurs_runtime.Value); ok {
			l = val.FloatVal()
		}
		err := os.Truncate(path, int64(l))
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, nil)
		}
	}()
	return nil
}

func Node_FS_Async_ChownImpl(path string, uid interface{}, gid interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		cb(nil, nil)
	}()
	return nil
}

func Node_FS_Async_ChmodImpl(path string, mode interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		permissions, err := strconv.ParseUint(gopurs_runtime.Unbox[string](mode), 8, 32)
		if err == nil {
			err = os.Chmod(path, os.FileMode(permissions))
		}
		cb(err, nil)
	}()
	return nil
}

func Node_FS_Async_StatImpl(path string, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		info, err := os.Stat(path)
		if err != nil {
			// Match Node's missing-file marker while retaining the native cause.
			if os.IsNotExist(err) {
				err = fmt.Errorf("ENOENT: %w", err)
			}
			cb(err, nil)
		} else {
			cb(nil, info)
		}
	}()
	return nil
}

func Node_FS_Async_LstatImpl(path string, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		info, err := os.Lstat(path)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, info)
		}
	}()
	return nil
}

func Node_FS_Async_LinkImpl(oldpath string, newpath string, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		err := os.Link(oldpath, newpath)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, nil)
		}
	}()
	return nil
}

func Node_FS_Async_SymlinkImpl(target string, path string, type_ string, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		err := os.Symlink(target, path)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, nil)
		}
	}()
	return nil
}

func Node_FS_Async_ReadlinkImpl(path string, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		link, err := os.Readlink(path)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, link)
		}
	}()
	return nil
}

func Node_FS_Async_RealpathImpl(p string, cache interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		link, err := filepath.EvalSymlinks(p)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, link)
		}
	}()
	return nil
}

func Node_FS_Async_UnlinkImpl(path string, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		err := os.Remove(path)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, nil)
		}
	}()
	return nil
}

func Node_FS_Async_RmdirImpl(path string, opts interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		err := os.Remove(path)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, nil)
		}
	}()
	return nil
}

func Node_FS_Async_RmImpl(path string, opts interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		err := os.RemoveAll(path)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, nil)
		}
	}()
	return nil
}

func Node_FS_Async_ReaddirImpl(path string, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		entries, err := os.ReadDir(path)
		if err != nil {
			cb(err, nil)
			return
		}
		names := make([]interface{}, len(entries))
		for i, entry := range entries {
			names[i] = entry.Name()
		}
		cb(nil, names)
	}()
	return nil
}

func Node_FS_Async_UtimesImpl(path string, atime interface{}, mtime interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() { cb(nil, nil) }()
	return nil
}

func Node_FS_Async_AppendFileImpl(filepath string, content string, opts interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		f, err := os.OpenFile(filepath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			cb(err, nil)
			return
		}
		defer f.Close()
		if _, err := f.WriteString(content); err != nil {
			cb(err, nil)
		} else {
			cb(nil, nil)
		}
	}()
	return nil
}

func Node_FS_Async_OpenImpl(filepath string, flags interface{}, mode interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		f, err := os.OpenFile(filepath, os.O_RDWR|os.O_CREATE, 0644)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, float64(f.Fd()))
		}
	}()
	return nil
}

func Node_FS_Async_ReadImpl(fd interface{}, buffer interface{}, offset interface{}, length interface{}, position interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		fdFloat := 0.0
		if val, ok := fd.(gopurs_runtime.Value); ok {
			fdFloat = val.FloatVal()
		} else if v, ok := fd.(float64); ok {
			fdFloat = v
		}
		f := os.NewFile(uintptr(fdFloat), "")
		l := 0.0
		if val, ok := length.(gopurs_runtime.Value); ok {
			l = val.FloatVal()
		} else if v, ok := length.(float64); ok {
			l = v
		}
		
		buf := make([]byte, int(l))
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
		
		if err != nil && err.Error() != "EOF" {
			cb(err, nil)
		} else {
			cb(nil, float64(n))
		}
	}()
	return nil
}

func Node_FS_Async_WriteImpl(fd interface{}, buffer interface{}, offset interface{}, length interface{}, position interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		fdFloat := 0.0
		if val, ok := fd.(gopurs_runtime.Value); ok {
			fdFloat = val.FloatVal()
		} else if v, ok := fd.(float64); ok {
			fdFloat = v
		}
		f := os.NewFile(uintptr(fdFloat), "")
		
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
		
		l := 0.0
		if val, ok := length.(gopurs_runtime.Value); ok {
			l = val.FloatVal()
		} else if v, ok := length.(float64); ok {
			l = v
		}
		
		if data == nil {
			data = make([]byte, int(l))
		}
		
		var n int
		var err error
		if position == nil {
			n, err = f.Write(data[:int(l)])
		} else {
			posVal, ok := position.(gopurs_runtime.Value)
			if ok && posVal.Type == gopurs_runtime.TypeInt {
				n, err = f.WriteAt(data[:int(l)], posVal.IntVal)
			} else {
				n, err = f.Write(data[:int(l)])
			}
		}
		
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, float64(n))
		}
	}()
	return nil
}

func Node_FS_Async_CloseImpl(fd interface{}, cb func(interface{}, interface{}) interface{}) interface{} {
	go func() {
		fdFloat := 0.0
		if val, ok := fd.(gopurs_runtime.Value); ok {
			fdFloat = val.FloatVal()
		} else if v, ok := fd.(float64); ok {
			fdFloat = v
		}
		f := os.NewFile(uintptr(fdFloat), "")
		err := f.Close()
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, nil)
		}
	}()
	return nil
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_Node_FS_Async_AccessImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, (ADT ["Node","FS","Constants","AccessMode"] []), (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit]), Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := func(p0_0 any) any {
			return gopurs_runtime.Apply(arg2, gopurs_runtime.Box(p0_0))
		}
	go_res := Node_FS_Async_AccessImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_AppendFileImpl = // TAST: (ForAll [a, opts] (ADT ["Effect","Uncurried","EffectFn4"] [String, (TypeVar a), (Record (Row [] (TypeVar opts))), (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg3, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_AppendFileImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_ChmodImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, String, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg2, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_ChmodImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_ChownImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn4"] [String, Int, Int, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg3, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_ChownImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_CloseImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","FS","FileDescriptor"] []), (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg1, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_CloseImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_CopyFileImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn4"] [String, String, (ADT ["Node","FS","Constants","CopyMode"] []), (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg3, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_CopyFileImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_LinkImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, String, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg2, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_LinkImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_LstatImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), (ADT ["Node","FS","Stats","Stats"] []), Unit]), Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg1, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_LstatImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_MkdirImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, (Record (Row [recursive: Boolean, mode: String] Empty)), (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg2, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_MkdirImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_MkdtempImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, String, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), String, Unit]), Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg2, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_MkdtempImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_OpenImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn4"] [String, String, (ADT ["Data","Nullable","Nullable"] [Int]), (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), (ADT ["Node","FS","FileDescriptor"] []), Unit]), Unit])
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg3, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_OpenImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_ReadFileImpl = // TAST: (ForAll [a, opts] (ADT ["Effect","Uncurried","EffectFn3"] [String, (Record (Row [] (TypeVar opts))), (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), (TypeVar a), Unit]), Unit]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg2, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_ReadFileImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_ReadImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn6"] [(ADT ["Node","FS","FileDescriptor"] []), (ADT ["Node","Buffer","Buffer"] []), Int, Int, (ADT ["Data","Nullable","Nullable"] [Int]), (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Int, Unit]), Unit])
gopurs_runtime.Func6(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value, arg5 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_arg5 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg5, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_ReadImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4, go_arg5)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_ReaddirImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), (Array String), Unit]), Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg1, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_ReaddirImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_ReadlinkImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), String, Unit]), Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg1, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_ReadlinkImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_RealpathImpl = // TAST: (ForAll [cache] (ADT ["Effect","Uncurried","EffectFn3"] [String, (Record (Row [] (TypeVar cache))), (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), String, Unit]), Unit]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg2, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_RealpathImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_RenameImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, String, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg2, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_RenameImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_RmImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, (Record (Row [force: Boolean, maxRetries: Int, recursive: Boolean, retryDelay: Int] Empty)), (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg2, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_RmImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_RmdirImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, (Record (Row [maxRetries: Int, retryDelay: Int] Empty)), (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg2, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_RmdirImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_StatImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), (ADT ["Node","FS","Stats","Stats"] []), Unit]), Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg1, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_StatImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_SymlinkImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn4"] [String, String, String, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := gopurs_runtime.Unbox[string](arg2)
	go_arg3 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg3, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_SymlinkImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_TruncateImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn3"] [String, Int, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg2, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_TruncateImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_UnlinkImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg1, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_UnlinkImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_UtimesImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn4"] [String, Int, Int, (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit])
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg3, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_UtimesImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_WriteFileImpl = // TAST: (ForAll [a, opts] (ADT ["Effect","Uncurried","EffectFn4"] [String, (TypeVar a), (Record (Row [] (TypeVar opts))), (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit, Unit]), Unit]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg3, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_WriteFileImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Async_WriteImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn6"] [(ADT ["Node","FS","FileDescriptor"] []), (ADT ["Node","Buffer","Buffer"] []), Int, Int, (ADT ["Data","Nullable","Nullable"] [Int]), (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Int, Unit]), Unit])
gopurs_runtime.Func6(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value, arg5 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_arg5 := func(p0_0 any, p0_1 any) any {
			return gopurs_runtime.Apply2(arg5, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		}
	go_res := Node_FS_Async_WriteImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4, go_arg5)
	return gopurs_runtime.Box(go_res)
})