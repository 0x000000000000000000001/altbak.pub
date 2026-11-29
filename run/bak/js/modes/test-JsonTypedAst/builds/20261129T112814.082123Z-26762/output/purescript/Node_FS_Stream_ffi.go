package purescript


 

import (
	"os"
	"gopurs/output/gopurs_runtime"
)

func Node_FS_Stream_CreateWriteStreamImpl(filepath string) interface{} {
	f, err := os.OpenFile(filepath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	return Node_Stream_CreateNativeWritable(f, err)
}

func Node_FS_Stream_CreateWriteStreamOptsImpl(filepath string, opts interface{}) interface{} {
	f, _ := os.OpenFile(filepath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	return Node_EventEmitter_NewImpl(f)
}

func Node_FS_Stream_FdCreateWriteStreamImpl(fd interface{}) interface{} {
	fdFloat := 0.0
	if val, ok := fd.(gopurs_runtime.Value); ok {
		fdFloat = val.FloatVal()
	} else if v, ok := fd.(float64); ok {
		fdFloat = v
	}
	f := os.NewFile(uintptr(fdFloat), "")
	return Node_EventEmitter_NewImpl(f)
}

func Node_FS_Stream_FdCreateWriteStreamOptsImpl(fd interface{}, opts interface{}) interface{} {
	fdFloat := 0.0
	if val, ok := fd.(gopurs_runtime.Value); ok {
		fdFloat = val.FloatVal()
	} else if v, ok := fd.(float64); ok {
		fdFloat = v
	}
	f := os.NewFile(uintptr(fdFloat), "")
	return Node_EventEmitter_NewImpl(f)
}

func Node_FS_Stream_CreateReadStreamImpl(filepath string) interface{} {
	f, err := os.Open(filepath)
	return Node_Stream_CreateNativeReadable(f, err)
}

func Node_FS_Stream_CreateReadStreamOptsImpl(filepath string, opts interface{}) interface{} {
	f, _ := os.Open(filepath)
	return Node_EventEmitter_NewImpl(f)
}

func Node_FS_Stream_FdCreateReadStreamImpl(fd interface{}) interface{} {
	fdFloat := 0.0
	if val, ok := fd.(gopurs_runtime.Value); ok {
		fdFloat = val.FloatVal()
	} else if v, ok := fd.(float64); ok {
		fdFloat = v
	}
	f := os.NewFile(uintptr(fdFloat), "")
	return Node_EventEmitter_NewImpl(f)
}

func Node_FS_Stream_FdCreateReadStreamOptsImpl(fd interface{}, opts interface{}) interface{} {
	fdFloat := 0.0
	if val, ok := fd.(gopurs_runtime.Value); ok {
		fdFloat = val.FloatVal()
	} else if v, ok := fd.(float64); ok {
		fdFloat = v
	}
	f := os.NewFile(uintptr(fdFloat), "")
	return Node_EventEmitter_NewImpl(f)
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_Node_FS_Stream_CreateReadStreamImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [String, (ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] Empty)])])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_FS_Stream_CreateReadStreamImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stream_CreateReadStreamOptsImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn2"] [String, (Record (Row [] (TypeVar r))), (ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] Empty)])]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_res := Node_FS_Stream_CreateReadStreamOptsImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stream_CreateWriteStreamImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [String, (ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] Empty)])])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Node_FS_Stream_CreateWriteStreamImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stream_CreateWriteStreamOptsImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn2"] [String, (Record (Row [] (TypeVar r))), (ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] Empty)])]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_res := Node_FS_Stream_CreateWriteStreamOptsImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stream_FdCreateReadStreamImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","FS","FileDescriptor"] []), (ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] Empty)])])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stream_FdCreateReadStreamImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stream_FdCreateReadStreamOptsImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","FS","FileDescriptor"] []), (Record (Row [] (TypeVar r))), (ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] Empty)])]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_FS_Stream_FdCreateReadStreamOptsImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stream_FdCreateWriteStreamImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","FS","FileDescriptor"] []), (ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] Empty)])])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_FS_Stream_FdCreateWriteStreamImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_FS_Stream_FdCreateWriteStreamOptsImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","FS","FileDescriptor"] []), (Record (Row [] (TypeVar r))), (ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] Empty)])]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_FS_Stream_FdCreateWriteStreamOptsImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})