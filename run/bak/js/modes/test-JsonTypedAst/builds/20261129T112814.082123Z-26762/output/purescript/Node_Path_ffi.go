package purescript


 

import (
	"path/filepath"
	"strings"
	"os"

	"gopurs/output/gopurs_runtime"
)

func Node_Path_Normalize(p string) string {
	return filepath.Clean(p)
}

func Node_Path_Concat(paths []interface{}) string {
	var strPaths []string
	for _, p := range paths {
		if v, ok := p.(gopurs_runtime.Value); ok {
			strPaths = append(strPaths, v.StrVal())
		} else {
			strPaths = append(strPaths, p.(string))
		}
	}
	return filepath.Join(strPaths...)
}

func Node_Path_Resolve(from []interface{}, to string, _ interface{}) interface{} {
	var strPaths []string
	for _, p := range from {
		if v, ok := p.(gopurs_runtime.Value); ok {
			strPaths = append(strPaths, v.StrVal())
		} else {
			strPaths = append(strPaths, p.(string))
		}
	}
	strPaths = append(strPaths, to)
	
	absPath, err := filepath.Abs(filepath.Join(strPaths...))
	if err != nil {
		panic(err)
	}
	return absPath
}

func Node_Path_Relative(from string, to string) string {
	rel, err := filepath.Rel(from, to)
	if err != nil {
		panic(err)
	}
	return rel
}

func Node_Path_Dirname(p string) string {
	return filepath.Dir(p)
}

func Node_Path_Basename(p string) string {
	return filepath.Base(p)
}

func Node_Path_BasenameWithoutExt(p string, ext string) string {
	base := filepath.Base(p)
	if strings.HasSuffix(base, ext) {
		return base[:len(base)-len(ext)]
	}
	return base
}

func Node_Path_Extname(p string) string {
	return filepath.Ext(p)
}

var Node_Path_Sep = string(os.PathSeparator)

var Node_Path_Delimiter = string(os.PathListSeparator)

func Node_Path_Parse(p string) map[string]interface{} {
	dir := filepath.Dir(p)
	base := filepath.Base(p)
	ext := filepath.Ext(p)
	name := base
	if len(ext) > 0 {
		name = base[:len(base)-len(ext)]
	}
	root := filepath.VolumeName(p)
	if root == "" && filepath.IsAbs(p) {
		root = "/"
	}
	
	return map[string]interface{}{
		"root": root,
		"dir":  dir,
		"base": base,
		"ext":  ext,
		"name": name,
	}
}

func Node_Path_IsAbsolute(p string) bool {
	return filepath.IsAbs(p)
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_Node_Path_Basename = // TAST: (Func [String] String)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_Path_Basename(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Path_BasenameWithoutExt = // TAST: (Func [String, String] String)
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_res := Node_Path_BasenameWithoutExt(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Path_Concat = // TAST: (Func [(Array String)] String)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func() []any { _source := arg0; _out := make([]any, gopurs_runtime.ArrayLength(_source)); for _i := range _out { _out[_i] = gopurs_runtime.ArrayAccess(_source, _i) }; return _out }()
	go_res := Node_Path_Concat(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Path_Delimiter = // TAST: String
gopurs_runtime.Box(Node_Path_Delimiter)
var _Gopurs_Node_Path_Dirname = // TAST: (Func [String] String)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_Path_Dirname(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Path_Extname = // TAST: (Func [String] String)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_Path_Extname(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Path_IsAbsolute = // TAST: (Func [String] Boolean)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_Path_IsAbsolute(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Path_Normalize = // TAST: (Func [String] String)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_Path_Normalize(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Path_Parse = // TAST: (Func [String] (Record (Row [root: String, dir: String, base: String, ext: String, name: String] Empty)))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_Path_Parse(go_arg0)
	return func() gopurs_runtime.Value {
				_raw := go_res
				res_map := make(map[string]gopurs_runtime.Value, 5)
					res_map["root"] = gopurs_runtime.Box(_raw["root"])
					res_map["dir"] = gopurs_runtime.Box(_raw["dir"])
					res_map["base"] = gopurs_runtime.Box(_raw["base"])
					res_map["ext"] = gopurs_runtime.Box(_raw["ext"])
					res_map["name"] = gopurs_runtime.Box(_raw["name"])
				return gopurs_runtime.Record(res_map)
			}()
})
var _Gopurs_Node_Path_Relative = // TAST: (Func [String, String] String)
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_res := Node_Path_Relative(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Path_Resolve = // TAST: (Func [(Array String), String] (ADT ["Effect","Effect"] [String]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func() []any { _source := arg0; _out := make([]any, gopurs_runtime.ArrayLength(_source)); for _i := range _out { _out[_i] = gopurs_runtime.ArrayAccess(_source, _i) }; return _out }()
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_res := Node_Path_Resolve(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Path_Sep = // TAST: String
gopurs_runtime.Box(Node_Path_Sep)