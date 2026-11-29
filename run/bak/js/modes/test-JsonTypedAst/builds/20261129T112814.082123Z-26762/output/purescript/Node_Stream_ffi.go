package purescript


 

import (
    "gopurs/output/gopurs_runtime"
    "os"
    "io"
    "fmt"
    "sync"
)

type MockStream struct {
    Closed bool
    Err    error
}

func extractAny(val interface{}) any {
    if v, ok := val.(gopurs_runtime.Value); ok {
        if v.Type == gopurs_runtime.TypeAny {
            return *(*any)(v.UnsafePtr)
        }
    }
    return val
}

func newStream() interface{} {
    ee := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
    ee.Any = &MockStream{}
	return ee
}

func Node_Stream_ReadChunkImpl(useBuffer interface{}, useString interface{}, chunk interface{}) interface{} {
    chunkVal := extractAny(chunk)
    switch v := chunkVal.(type) {
    case []byte:
        return gopurs_runtime.Apply(useBuffer.(gopurs_runtime.Value), chunk.(gopurs_runtime.Value))
    case string:
        return gopurs_runtime.Apply(useString.(gopurs_runtime.Value), chunk.(gopurs_runtime.Value))
    default:
        panic(fmt.Sprintf("Node.Stream.readChunkImpl: Unrecognised chunk type; got: %T", v))
    }
}
func Node_Stream_ReadImpl(_ interface{}) interface{} { return nil }
func Node_Stream_ReadSizeImpl(_ interface{}, _ interface{}) interface{} { return nil }
func Node_Stream_SetEncodingImpl(_ interface{}, _ interface{}) interface{} { return nil }
func Node_Stream_ReadableImpl(_ interface{}) interface{} { return false }
func Node_Stream_ReadableEndedImpl(_ interface{}) interface{} { return false }
func Node_Stream_ReadableFlowingImpl(_ interface{}) interface{} { return false }
func Node_Stream_ReadableHighWaterMarkImpl(_ interface{}) interface{} { return false }
func Node_Stream_ReadableLengthImpl(_ interface{}) interface{} { return false }
func Node_Stream_ResumeImpl(_ interface{}) interface{} { return nil }
func Node_Stream_PauseImpl(_ interface{}) interface{} { return nil }
func Node_Stream_IsPausedImpl(_ interface{}) interface{} { return false }
func Node_Stream_PipeImpl(readable interface{}, writable interface{}) interface{} {
	return nativePipeStart(readable, writable, true)
}
func Node_Stream_PipeCbImpl(readable interface{}, writable interface{}, options interface{}) interface{} {
	end := gopurs_runtime.RecordGet(options.(gopurs_runtime.Value), "end")
	return nativePipeStart(readable, writable, end.IntVal != 0)
}

type nativePipe struct {
	source, destination  gopurs_runtime.Value
	writer               io.Writer
	end                  bool
	mu                   sync.Mutex
	writeMu              sync.Mutex
	active               bool
	data, ended, stopped gopurs_runtime.Value
}

func (p *nativePipe) isActive() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.active
}
func (p *nativePipe) markStopped() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	wasActive := p.active
	p.active = false
	return wasActive
}
func (p *nativePipe) detach() {
	Node_EventEmitter_GopursUnsafeOff(p.source, "data", p.data, nil)
	Node_EventEmitter_GopursUnsafeOff(p.source, "end", p.ended, nil)
	for _, event := range []string{"error", "close"} {
		Node_EventEmitter_GopursUnsafeOff(p.source, event, p.stopped, nil)
	}
	for _, event := range []string{"error", "close", "finish"} {
		Node_EventEmitter_GopursUnsafeOff(p.destination, event, p.stopped, nil)
	}
}
func (p *nativePipe) stop() {
	if p.markStopped() {
		p.detach()
		Node_EventEmitter_GopursUnsafeEmitFn2(p.destination, "unpipe", p.source, nil)
	}
}
func (p *nativePipe) write(chunk gopurs_runtime.Value) {
	p.writeMu.Lock()
	if !p.isActive() {
		p.writeMu.Unlock()
		return
	}
	var data []byte
	var err error
	switch value := extractAny(chunk).(type) {
	case []byte:
		data = value
	default:
		if chunk.Type == gopurs_runtime.TypeString {
			data = []byte(chunk.StrVal())
		} else {
			err = fmt.Errorf("Node.Stream.pipe: unsupported chunk type %T", value)
		}
	}
	if err == nil {
		n, writeError := p.writer.Write(data)
		err = writeError
		if err == nil && n != len(data) {
			err = io.ErrShortWrite
		}
	}
	stopped := err != nil && p.markStopped()
	p.writeMu.Unlock()
	if err != nil {
		if stopped {
			p.detach()
			Node_EventEmitter_GopursUnsafeEmitFn2(p.destination, "unpipe", p.source, nil)
		}
		Node_EventEmitter_GopursUnsafeEmitFn2(p.destination, "error", gopurs_runtime.Box(err), nil)
	}
}
func (p *nativePipe) finish() {
	p.writeMu.Lock()
	if !p.markStopped() {
		p.writeMu.Unlock()
		return
	}
	var err error
	shouldEnd := p.end && p.writer != os.Stdout && p.writer != os.Stderr
	if shouldEnd {
		if writer, ok := p.writer.(interface{ CloseWrite() error }); ok {
			err = writer.CloseWrite()
		} else if writer, ok := p.writer.(io.Closer); ok {
			err = writer.Close()
		}
	}
	p.writeMu.Unlock()
	p.detach()
	if err != nil {
		Node_EventEmitter_GopursUnsafeEmitFn2(p.destination, "error", gopurs_runtime.Box(err), nil)
	} else if shouldEnd {
		Node_EventEmitter_GopursUnsafeEmitFn1(p.destination, "finish", nil)
	}
	Node_EventEmitter_GopursUnsafeEmitFn2(p.destination, "unpipe", p.source, nil)
}
func nativePipeStart(readable interface{}, writable interface{}, end bool) interface{} {
	source := readable.(gopurs_runtime.Value)
	destination := writable.(gopurs_runtime.Value)
	emitter := extractAny(destination).(*EventEmitter)
	writer, ok := emitter.Any.(io.Writer)
	if !ok {
		Node_EventEmitter_GopursUnsafeEmitFn2(destination, "error", gopurs_runtime.Box(fmt.Errorf("Node.Stream.pipe: destination has no native writer")), nil)
		return nil
	}
	p := &nativePipe{source: source, destination: destination, writer: writer, end: end, active: true}
	p.data = gopurs_runtime.Func(func(chunk gopurs_runtime.Value) gopurs_runtime.Value { p.write(chunk); return gopurs_runtime.Value{} })
	p.ended = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value { p.finish(); return gopurs_runtime.Value{} })
	p.stopped = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value { p.stop(); return gopurs_runtime.Value{} })
	Node_EventEmitter_GopursUnsafeOn(source, "end", p.ended, nil)
	for _, event := range []string{"error", "close"} {
		Node_EventEmitter_GopursUnsafeOn(source, event, p.stopped, nil)
	}
	for _, event := range []string{"error", "close", "finish"} {
		Node_EventEmitter_GopursUnsafeOn(destination, event, p.stopped, nil)
	}
	Node_EventEmitter_GopursUnsafeEmitFn2(destination, "pipe", source, nil)
	// Register data last: a native file/HTTPS producer may start at this point.
	if p.isActive() {
		Node_EventEmitter_GopursUnsafeOn(source, "data", p.data, nil)
	}
	if !p.isActive() {
		p.detach()
	}
	return nil
}

// These adapters give file streams a producer while leaving event-driven
// sockets and HTTPS responses with their existing, single reader.
type nativeReadable struct {
	reader    io.ReadCloser
	openError error
	emitter   *EventEmitter
	once      sync.Once
}

func Node_Stream_CreateNativeReadable(reader io.ReadCloser, openError error) interface{} {
	emitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
	emitter.Any = &nativeReadable{reader: reader, openError: openError, emitter: emitter}
	return emitter
}
func (r *nativeReadable) OnListenerAdded(event string) {
	if event == "data" {
		r.once.Do(func() { go r.read() })
	}
}
func (r *nativeReadable) read() {
	boxed := gopurs_runtime.Box(r.emitter)
	defer func() {
		if r.openError == nil && r.reader != nil {
			if err := r.reader.Close(); err != nil {
				Node_EventEmitter_GopursUnsafeEmitFn2(boxed, "error", gopurs_runtime.Box(err), nil)
			}
		}
		Node_EventEmitter_GopursUnsafeEmitFn1(boxed, "close", nil)
	}()
	if r.openError != nil {
		Node_EventEmitter_GopursUnsafeEmitFn2(boxed, "error", gopurs_runtime.Box(r.openError), nil)
		return
	}
	buffer := make([]byte, 32*1024)
	for {
		n, err := r.reader.Read(buffer)
		if n > 0 {
			chunk := append([]byte(nil), buffer[:n]...)
			Node_EventEmitter_GopursUnsafeEmitFn2(boxed, "data", gopurs_runtime.Box(chunk), nil)
		}
		if err != nil {
			if err == io.EOF {
				Node_EventEmitter_GopursUnsafeEmitFn1(boxed, "end", nil)
			} else {
				Node_EventEmitter_GopursUnsafeEmitFn2(boxed, "error", gopurs_runtime.Box(err), nil)
			}
			return
		}
	}
}

type nativeWritable struct {
	writer     io.WriteCloser
	openError  error
	mu         sync.Mutex
	closed     bool
	closeError error
}

func Node_Stream_CreateNativeWritable(writer io.WriteCloser, openError error) interface{} {
	emitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
	emitter.Any = &nativeWritable{writer: writer, openError: openError}
	return emitter
}
func (w *nativeWritable) Write(data []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.openError != nil {
		return 0, w.openError
	}
	if w.closed {
		return 0, io.ErrClosedPipe
	}
	return w.writer.Write(data)
}
func (w *nativeWritable) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.openError != nil {
		return w.openError
	}
	if !w.closed {
		w.closed = true
		w.closeError = w.writer.Close()
	}
	return w.closeError
}
func Node_Stream_UnpipeImpl(readable interface{}, writable interface{}) interface{} {
	// General unpipe control is not implemented by this targeted pipe adapter.
	return nil
}
func Node_Stream_UnpipeAllImpl(_ interface{}) interface{} { return nil }
func Node_Stream_WriteableImpl(_ interface{}) interface{} { return false }
func Node_Stream_WriteableEndedImpl(_ interface{}) interface{} { return false }
func Node_Stream_WriteableCorkedImpl(_ interface{}) interface{} { return false }
func Node_Stream_ErroredImpl(_ interface{}) interface{} { return false }
func Node_Stream_WriteableFinishedImpl(_ interface{}) interface{} { return false }
func Node_Stream_WriteableHighWaterMarkImpl(_ interface{}) interface{} { return 0.0 }
func Node_Stream_WriteableLengthImpl(_ interface{}) interface{} { return 0.0 }
func Node_Stream_WriteableNeedDrainImpl(_ interface{}) interface{} { return false }
func Node_Stream_WriteImpl(writable interface{}, buffer interface{}) interface{} {
    w := extractAny(writable)
    
    var iw io.Writer
    if e, ok := w.(*EventEmitter); ok {
        iw, _ = e.Any.(io.Writer)
    } else {
        iw, _ = w.(io.Writer)
    }
    
    if iw != nil {
        if bufVal, ok2 := buffer.(gopurs_runtime.Value); ok2 {
            if b, ok3 := extractAny(bufVal).([]byte); ok3 {
                iw.Write(b)
            }
        }
    }
    return nil
}
func Node_Stream_WriteCbImpl(writable interface{}, buffer interface{}, cb interface{}) interface{} {
    Node_Stream_WriteImpl(writable, buffer)
    w := extractAny(writable)
    if e, ok := w.(*EventEmitter); ok {
        if ms, ok := e.Any.(*MockStream); ok {
            if ms.Err != nil {
                gopurs_runtime.Apply(cb.(gopurs_runtime.Value), gopurs_runtime.Box(ms.Err))
                return nil
            }
            if ms.Closed {
                gopurs_runtime.Apply(cb.(gopurs_runtime.Value), gopurs_runtime.Box(fmt.Errorf("write after end")))
                return nil
            }
        }
    }
    gopurs_runtime.Apply(cb.(gopurs_runtime.Value), gopurs_runtime.Box[any](nil))
    return nil
}
func Node_Stream_WriteStringImpl(writable interface{}, str interface{}, enc interface{}) interface{} {
    w := extractAny(writable)
    var iw io.Writer
    if e, ok := w.(*EventEmitter); ok {
        iw, _ = e.Any.(io.Writer)
    } else {
        iw, _ = w.(io.Writer)
    }
    if iw != nil {
        iw.Write([]byte(gopurs_runtime.Unbox[string](str)))
    }
    return nil
}
func Node_Stream_WriteStringCbImpl(writable interface{}, str interface{}, enc interface{}, cb interface{}) interface{} {
    Node_Stream_WriteStringImpl(writable, str, enc)
    w := extractAny(writable)
    if e, ok := w.(*EventEmitter); ok {
        if ms, ok := e.Any.(*MockStream); ok {
            if ms.Err != nil {
                gopurs_runtime.Apply(cb.(gopurs_runtime.Value), gopurs_runtime.Box(ms.Err))
                return nil
            }
            if ms.Closed {
                gopurs_runtime.Apply(cb.(gopurs_runtime.Value), gopurs_runtime.Box(fmt.Errorf("write after end")))
                return nil
            }
        }
    }
    gopurs_runtime.Apply(cb.(gopurs_runtime.Value), gopurs_runtime.Box[any](nil))
    return nil
}
func Node_Stream_CorkImpl(_ interface{}) interface{} { return nil }
func Node_Stream_UncorkImpl(_ interface{}) interface{} { return nil }
func Node_Stream_SetDefaultEncodingImpl(writable interface{}, enc interface{}) interface{} { return nil }
func Node_Stream_EndImpl(writable interface{}) interface{} {
    w := extractAny(writable)
    var ic io.Closer
    if e, ok := w.(*EventEmitter); ok {
        ic, _ = e.Any.(io.Closer)
        if ms, ok := e.Any.(*MockStream); ok {
            ms.Closed = true
        }
        Node_EventEmitter_GopursUnsafeEmitFn1(gopurs_runtime.Box(e), "finish", nil)
    } else {
        ic, _ = w.(io.Closer)
    }
    if ic != nil {
        ic.Close()
    }
    return nil
}
func Node_Stream_EndCbImpl(writable interface{}, cb interface{}) interface{} {
    w := extractAny(writable)
    var err error
    if e, ok := w.(*EventEmitter); ok {
        if ms, ok := e.Any.(*MockStream); ok {
            if ms.Err != nil {
                err = ms.Err
            }
        }
    }
    Node_Stream_EndImpl(writable)
    if err != nil {
        gopurs_runtime.Apply(cb.(gopurs_runtime.Value), gopurs_runtime.Box(err))
    } else {
        gopurs_runtime.Apply(cb.(gopurs_runtime.Value), gopurs_runtime.Box[any](nil))
    }
    return nil
}
func Node_Stream_DestroyImpl(stream interface{}) interface{} { return nil }
func Node_Stream_DestroyErrorImpl(stream interface{}, err interface{}) interface{} {
    w := extractAny(stream)
    if e, ok := w.(*EventEmitter); ok {
        if ms, ok := e.Any.(*MockStream); ok {
            ms.Err = fmt.Errorf("stream destroyed")
        }
    }
    return nil
}
func Node_Stream_ClosedImpl(stream interface{}) interface{} { return false }
func Node_Stream_DestroyedImpl(stream interface{}) interface{} { return false }
func Node_Stream_AllowHalfOpenImpl(duplex interface{}) interface{} { return false }
func Node_Stream_PipelineImpl(r interface{}, arr interface{}, w interface{}, cb interface{}) interface{} { return nil }
func Node_Stream_ReadableFromStrImpl(str interface{}, enc interface{}) interface{} { return newStream() }
func Node_Stream_ReadableFromBufImpl(buf interface{}) interface{} { return newStream() }
func Node_Stream_NewPassThrough() interface{} { return newStream() }


// --- Auto-generated FFI wrappers ---
var _Gopurs_Node_Stream_AllowHalfOpenImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] []), write: (ADT ["Node","Stream","Write"] [])] Empty)]), Boolean])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_AllowHalfOpenImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ClosedImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(TypeVar r)]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_ClosedImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_CorkImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), Unit]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_CorkImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_DestroyErrorImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","Stream","Stream"] [(TypeVar r)]), (ADT ["Effect","Exception","Error"] []), Unit]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Stream_DestroyErrorImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_DestroyImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(TypeVar r)]), Unit]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_DestroyImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_DestroyedImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(TypeVar r)]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_DestroyedImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_EndCbImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit]), Unit]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Stream_EndCbImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_EndImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), Unit]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_EndImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ErroredImpl = // TAST: (ForAll [rw] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(TypeVar rw)]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_ErroredImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_IsPausedImpl = // TAST: (ForAll [w] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_IsPausedImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_NewPassThrough = // TAST: (ADT ["Effect","Effect"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] []), write: (ADT ["Node","Stream","Write"] [])] Empty)])])
gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {

	go_res := Node_Stream_NewPassThrough()
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_PauseImpl = // TAST: (ForAll [w] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), Unit]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_PauseImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_PipeCbImpl = // TAST: (ForAll [w, r] (ADT ["Effect","Uncurried","EffectFn3"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), (ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), (Record (Row [end: Boolean] Empty)), Unit]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Node_Stream_PipeCbImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_PipeImpl = // TAST: (ForAll [w, r] (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), (ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), Unit]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Stream_PipeImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_PipelineImpl = // TAST: (ForAll [w, r] (ADT ["Effect","Uncurried","EffectFn4"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), (Array (ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] []), write: (ADT ["Node","Stream","Write"] [])] Empty)])), (ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit]), Unit]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Node_Stream_PipelineImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ReadChunkImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn3"] [(ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Buffer","Buffer"] []), (TypeVar r)]), (ADT ["Effect","Uncurried","EffectFn1"] [String, (TypeVar r)]), (ADT ["Node","Stream","Chunk"] []), (TypeVar r)]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Node_Stream_ReadChunkImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ReadImpl = // TAST: (ForAll [w] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), (ADT ["Data","Nullable","Nullable"] [(ADT ["Node","Stream","Chunk"] [])])]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_ReadImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ReadSizeImpl = // TAST: (ForAll [w] (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), Int, (ADT ["Data","Nullable","Nullable"] [(ADT ["Node","Stream","Chunk"] [])])]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Stream_ReadSizeImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ReadableEndedImpl = // TAST: (ForAll [w] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_ReadableEndedImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ReadableFlowingImpl = // TAST: (ForAll [w] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_ReadableFlowingImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ReadableFromBufImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Buffer","Buffer"] []), (ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] Empty)])])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_ReadableFromBufImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ReadableFromStrImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [String, String, (ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] Empty)])])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Stream_ReadableFromStrImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ReadableHighWaterMarkImpl = // TAST: (ForAll [w] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_ReadableHighWaterMarkImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ReadableImpl = // TAST: (ForAll [w] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_ReadableImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ReadableLengthImpl = // TAST: (ForAll [w] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_ReadableLengthImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_ResumeImpl = // TAST: (ForAll [w] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), Unit]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_ResumeImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_SetDefaultEncodingImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), String, Unit]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Stream_SetDefaultEncodingImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_SetEncodingImpl = // TAST: (ForAll [w] (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), String, Unit]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Stream_SetEncodingImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_UncorkImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), Unit]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_UncorkImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_UnpipeAllImpl = // TAST: (ForAll [w] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), Unit]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_UnpipeAllImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_UnpipeImpl = // TAST: (ForAll [w, r] (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","Stream","Stream"] [(Row [read: (ADT ["Node","Stream","Read"] [])] (TypeVar w))]), (ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), Unit]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Stream_UnpipeImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_WriteCbImpl = // TAST: (ForAll [r, a] (ADT ["Effect","Uncurried","EffectFn3"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), (ADT ["Node","Buffer","Buffer"] []), (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit]), (TypeVar a)]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Node_Stream_WriteCbImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_WriteImpl = // TAST: (ForAll [r, a] (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), (ADT ["Node","Buffer","Buffer"] []), (TypeVar a)]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_Stream_WriteImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_WriteStringCbImpl = // TAST: (ForAll [r, a] (ADT ["Effect","Uncurried","EffectFn4"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), String, String, (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Data","Nullable","Nullable"] [(ADT ["Effect","Exception","Error"] [])]), Unit]), (TypeVar a)]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Node_Stream_WriteStringCbImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_WriteStringImpl = // TAST: (ForAll [r, a] (ADT ["Effect","Uncurried","EffectFn3"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), String, String, (TypeVar a)]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Node_Stream_WriteStringImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_WriteableCorkedImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_WriteableCorkedImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_WriteableEndedImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_WriteableEndedImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_WriteableFinishedImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_WriteableFinishedImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_WriteableHighWaterMarkImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), Number]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_WriteableHighWaterMarkImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_WriteableImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_WriteableImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_WriteableLengthImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), Number]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_WriteableLengthImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_Stream_WriteableNeedDrainImpl = // TAST: (ForAll [r] (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","Stream","Stream"] [(Row [write: (ADT ["Node","Stream","Write"] [])] (TypeVar r))]), Boolean]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_Stream_WriteableNeedDrainImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})