package purescript


 

import (
	"gopurs/output/gopurs_runtime"
	"sync"
)

type listener struct {
	cb   gopurs_runtime.Value
	once bool
}

type EventEmitter struct {
	listeners    map[string][]listener
	mu           sync.RWMutex
	maxListeners int64
	Any          any
}

func (e *EventEmitter) GetEventEmitter() *EventEmitter {
	return e
}

// Payloads may observe listener registration after the emitter lock is released.
type EventEmitterListenerObserver interface {
	OnListenerAdded(eventName string)
}

func nodeEventEmitter_notifyListenerAdded(e *EventEmitter, eventName string) {
	if observer, ok := e.Any.(EventEmitterListenerObserver); ok {
		observer.OnListenerAdded(eventName)
	}
}

func Node_EventEmitter_NewImpl(_ interface{}) interface{} {
	return &EventEmitter{
		listeners:    make(map[string][]listener),
		maxListeners: 10,
	}
}

func Node_EventEmitter_EventNamesImpl(emitter gopurs_runtime.Value, _ interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.RLock()
	defer e.mu.RUnlock()
	names := make([]gopurs_runtime.Value, 0, len(e.listeners))
	for k := range e.listeners {
		names = append(names, gopurs_runtime.Str(k))
	}
	return names
}

func Node_EventEmitter_SymbolOrStr(left, right, sym gopurs_runtime.Value) interface{} {
	return gopurs_runtime.Apply(right, sym)
}

func Node_EventEmitter_GetMaxListenersImpl(emitter gopurs_runtime.Value, _ interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.maxListeners
}

func Node_EventEmitter_ListenerCountImpl(emitter gopurs_runtime.Value, eventName string, _ interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.RLock()
	defer e.mu.RUnlock()
	return int64(len(e.listeners[eventName]))
}

func Node_EventEmitter_SetMaxListenersImpl(emitter gopurs_runtime.Value, max int64, _ interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.maxListeners = max
	return nil
}

func Node_EventEmitter_GopursUnsafeEmitFn1(emitter gopurs_runtime.Value, eventName string, arg1 interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	list := e.listeners[eventName]
	if len(list) == 0 {
		e.mu.Unlock()
		return false
	}
	var next []listener
	for _, l := range list {
		if !l.once {
			next = append(next, l)
		}
	}
	e.listeners[eventName] = next
	e.mu.Unlock()

	for _, l := range list {
		gopurs_runtime.Apply(l.cb, gopurs_runtime.Value{})
	}
	return true
}

func Node_EventEmitter_GopursUnsafeEmitFn2(emitter gopurs_runtime.Value, eventName string, arg1 gopurs_runtime.Value, arg2 interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	list := e.listeners[eventName]
	if len(list) == 0 {
		e.mu.Unlock()
		return false
	}
	var next []listener
	for _, l := range list {
		if !l.once {
			next = append(next, l)
		}
	}
	e.listeners[eventName] = next
	e.mu.Unlock()

	for _, l := range list {
		gopurs_runtime.Apply(l.cb, arg1)
	}
	return true
}

func Node_EventEmitter_GopursUnsafeEmitFn3(emitter gopurs_runtime.Value, eventName string, arg1, arg2 gopurs_runtime.Value, arg3 interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	list := e.listeners[eventName]
	if len(list) == 0 {
		e.mu.Unlock()
		return false
	}
	var next []listener
	for _, l := range list {
		if !l.once {
			next = append(next, l)
		}
	}
	e.listeners[eventName] = next
	e.mu.Unlock()

	for _, l := range list {
		gopurs_runtime.UncurriedApp2(l.cb, arg1, arg2)
	}
	return true
}

func Node_EventEmitter_GopursUnsafeOn(emitter gopurs_runtime.Value, eventName string, cb gopurs_runtime.Value, _ interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	e.listeners[eventName] = append(e.listeners[eventName], listener{cb: cb, once: false})
	e.mu.Unlock()
	nodeEventEmitter_notifyListenerAdded(e, eventName)
	return nil
}

func Node_EventEmitter_GopursUnsafeOff(emitter gopurs_runtime.Value, eventName string, cb gopurs_runtime.Value, _ interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	defer e.mu.Unlock()
	list := e.listeners[eventName]
	for i, l := range list {
		if l.cb.UnsafePtr == cb.UnsafePtr {
			e.listeners[eventName] = append(list[:i], list[i+1:]...)
			break
		}
	}
	return nil
}

func Node_EventEmitter_GopursUnsafeOnce(emitter gopurs_runtime.Value, eventName string, cb gopurs_runtime.Value, _ interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	e.listeners[eventName] = append(e.listeners[eventName], listener{cb: cb, once: true})
	e.mu.Unlock()
	nodeEventEmitter_notifyListenerAdded(e, eventName)
	return nil
}

func Node_EventEmitter_GopursUnsafePrependListener(emitter gopurs_runtime.Value, eventName string, cb gopurs_runtime.Value, _ interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	e.listeners[eventName] = append([]listener{{cb: cb, once: false}}, e.listeners[eventName]...)
	e.mu.Unlock()
	nodeEventEmitter_notifyListenerAdded(e, eventName)
	return nil
}

func Node_EventEmitter_GopursUnsafePrependOnceListener(emitter gopurs_runtime.Value, eventName string, cb gopurs_runtime.Value, _ interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	e.listeners[eventName] = append([]listener{{cb: cb, once: true}}, e.listeners[eventName]...)
	e.mu.Unlock()
	nodeEventEmitter_notifyListenerAdded(e, eventName)
	return nil
}

func Node_EventEmitter_GopursUnsafeEmitFn4(emitter gopurs_runtime.Value, eventName string, arg1, arg2, arg3 gopurs_runtime.Value, arg4 interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	list := e.listeners[eventName]
	if len(list) == 0 {
		e.mu.Unlock()
		return false
	}
	var next []listener
	for _, l := range list {
		if !l.once {
			next = append(next, l)
		}
	}
	e.listeners[eventName] = next
	e.mu.Unlock()

	for _, l := range list {
		gopurs_runtime.UncurriedApp3(l.cb, arg1, arg2, arg3)
	}
	return true
}

func Node_EventEmitter_GopursUnsafeEmitFn5(emitter gopurs_runtime.Value, eventName string, arg1, arg2, arg3, arg4 gopurs_runtime.Value, arg5 interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	list := e.listeners[eventName]
	if len(list) == 0 {
		e.mu.Unlock()
		return false
	}
	var next []listener
	for _, l := range list {
		if !l.once {
			next = append(next, l)
		}
	}
	e.listeners[eventName] = next
	e.mu.Unlock()

	for _, l := range list {
		gopurs_runtime.UncurriedApp4(l.cb, arg1, arg2, arg3, arg4)
	}
	return true
}

func Node_EventEmitter_GopursUnsafeEmitFn6(emitter gopurs_runtime.Value, eventName string, arg1, arg2, arg3, arg4, arg5 gopurs_runtime.Value, arg6 interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	list := e.listeners[eventName]
	if len(list) == 0 {
		e.mu.Unlock()
		return false
	}
	var next []listener
	for _, l := range list {
		if !l.once {
			next = append(next, l)
		}
	}
	e.listeners[eventName] = next
	e.mu.Unlock()

	for _, l := range list {
		gopurs_runtime.UncurriedApp5(l.cb, arg1, arg2, arg3, arg4, arg5)
	}
	return true
}

func Node_EventEmitter_GopursUnsafeEmitFn7(emitter gopurs_runtime.Value, eventName string, arg1, arg2, arg3, arg4, arg5, arg6 gopurs_runtime.Value, arg7 interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	list := e.listeners[eventName]
	if len(list) == 0 {
		e.mu.Unlock()
		return false
	}
	var next []listener
	for _, l := range list {
		if !l.once {
			next = append(next, l)
		}
	}
	e.listeners[eventName] = next
	e.mu.Unlock()

	for _, l := range list {
		gopurs_runtime.UncurriedApp6(l.cb, arg1, arg2, arg3, arg4, arg5, arg6)
	}
	return true
}

func Node_EventEmitter_GopursUnsafeEmitFn8(emitter gopurs_runtime.Value, eventName string, arg1, arg2, arg3, arg4, arg5, arg6, arg7 gopurs_runtime.Value, arg8 interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	list := e.listeners[eventName]
	if len(list) == 0 {
		e.mu.Unlock()
		return false
	}
	var next []listener
	for _, l := range list {
		if !l.once {
			next = append(next, l)
		}
	}
	e.listeners[eventName] = next
	e.mu.Unlock()

	for _, l := range list {
		gopurs_runtime.UncurriedApp7(l.cb, arg1, arg2, arg3, arg4, arg5, arg6, arg7)
	}
	return true
}

func Node_EventEmitter_GopursUnsafeEmitFn9(emitter gopurs_runtime.Value, eventName string, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 gopurs_runtime.Value, arg9 interface{}) interface{} {
	e := nodeEventEmitter_extractEventEmitter(emitter)
	e.mu.Lock()
	list := e.listeners[eventName]
	if len(list) == 0 {
		e.mu.Unlock()
		return false
	}
	var next []listener
	for _, l := range list {
		if !l.once {
			next = append(next, l)
		}
	}
	e.listeners[eventName] = next
	e.mu.Unlock()

	for _, l := range list {
		gopurs_runtime.UncurriedApp8(l.cb, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8)
	}
	return true
}

type EventEmitterLike interface {
	GetEventEmitter() *EventEmitter
}

func nodeEventEmitter_extractEventEmitter(emitter gopurs_runtime.Value) *EventEmitter {
	var val any = emitter
	for {
		if v, ok := val.(gopurs_runtime.Value); ok {
			if v.Type == gopurs_runtime.TypeAny {
				val = v.PtrVal()
			} else {
				break
			}
		} else {
			break
		}
	}
	if e, ok := val.(*EventEmitter); ok {
		return e
	}
	if e, ok := val.(EventEmitterLike); ok {
		return e.GetEventEmitter()
	}
	panic("Cannot extract EventEmitter from value")
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_Node_EventEmitter_EventNamesImpl = // TAST: (Func [(ADT ["Node","EventEmitter","EventEmitter"] [])] (Array (ADT ["Node","EventEmitter","SymbolOrStr"] [])))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_EventEmitter_EventNamesImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GetMaxListenersImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn1"] [(ADT ["Node","EventEmitter","EventEmitter"] []), Int])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_EventEmitter_GetMaxListenersImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn1 = // TAST: (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String] (ADT ["Effect","Effect"] [Boolean]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_res := Node_EventEmitter_GopursUnsafeEmitFn1(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn2 = // TAST: (ForAll [a] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar a)] (ADT ["Effect","Effect"] [Boolean])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Node_EventEmitter_GopursUnsafeEmitFn2(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn3 = // TAST: (ForAll [a, b] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar a), (TypeVar b)] (ADT ["Effect","Effect"] [Boolean])))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_res := Node_EventEmitter_GopursUnsafeEmitFn3(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn4 = // TAST: (ForAll [a, b, c] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar a), (TypeVar b), (TypeVar c)] (ADT ["Effect","Effect"] [Boolean])))
gopurs_runtime.Func6(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value, arg5 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_arg5 := arg5
	go_res := Node_EventEmitter_GopursUnsafeEmitFn4(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4, go_arg5)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn5 = // TAST: (ForAll [a, b, c, d] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar a), (TypeVar b), (TypeVar c), (TypeVar d)] (ADT ["Effect","Effect"] [Boolean])))
gopurs_runtime.Func7(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value, arg5 gopurs_runtime.Value, arg6 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_arg5 := arg5
	go_arg6 := arg6
	go_res := Node_EventEmitter_GopursUnsafeEmitFn5(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4, go_arg5, go_arg6)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn6 = // TAST: (ForAll [a, b, c, d, e] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar a), (TypeVar b), (TypeVar c), (TypeVar d), (TypeVar e)] (ADT ["Effect","Effect"] [Boolean])))
gopurs_runtime.Func8(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value, arg5 gopurs_runtime.Value, arg6 gopurs_runtime.Value, arg7 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_arg5 := arg5
	go_arg6 := arg6
	go_arg7 := arg7
	go_res := Node_EventEmitter_GopursUnsafeEmitFn6(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4, go_arg5, go_arg6, go_arg7)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn7 = // TAST: (ForAll [a, b, c, d, e, f] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar a), (TypeVar b), (TypeVar c), (TypeVar d), (TypeVar e), (TypeVar f)] (ADT ["Effect","Effect"] [Boolean])))
gopurs_runtime.Func9(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value, arg5 gopurs_runtime.Value, arg6 gopurs_runtime.Value, arg7 gopurs_runtime.Value, arg8 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_arg5 := arg5
	go_arg6 := arg6
	go_arg7 := arg7
	go_arg8 := arg8
	go_res := Node_EventEmitter_GopursUnsafeEmitFn7(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4, go_arg5, go_arg6, go_arg7, go_arg8)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn8 = // TAST: (ForAll [a, b, c, d, e, f, g] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar a), (TypeVar b), (TypeVar c), (TypeVar d), (TypeVar e), (TypeVar f), (TypeVar g)] (ADT ["Effect","Effect"] [Boolean])))
gopurs_runtime.Func10(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value, arg5 gopurs_runtime.Value, arg6 gopurs_runtime.Value, arg7 gopurs_runtime.Value, arg8 gopurs_runtime.Value, arg9 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_arg5 := arg5
	go_arg6 := arg6
	go_arg7 := arg7
	go_arg8 := arg8
	go_arg9 := arg9
	go_res := Node_EventEmitter_GopursUnsafeEmitFn8(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4, go_arg5, go_arg6, go_arg7, go_arg8, go_arg9)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafeEmitFn9 = // TAST: (ForAll [a, b, c, d, e, f, g, h] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar a), (TypeVar b), (TypeVar c), (TypeVar d), (TypeVar e), (TypeVar f), (TypeVar g), (TypeVar h)] (ADT ["Effect","Effect"] [Boolean])))
gopurs_runtime.Func11(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value, arg5 gopurs_runtime.Value, arg6 gopurs_runtime.Value, arg7 gopurs_runtime.Value, arg8 gopurs_runtime.Value, arg9 gopurs_runtime.Value, arg10 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_arg5 := arg5
	go_arg6 := arg6
	go_arg7 := arg7
	go_arg8 := arg8
	go_arg9 := arg9
	go_arg10 := arg10
	go_res := Node_EventEmitter_GopursUnsafeEmitFn9(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4, go_arg5, go_arg6, go_arg7, go_arg8, go_arg9, go_arg10)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafeOff = // TAST: (ForAll [f] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar f)] (ADT ["Effect","Effect"] [Unit])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Node_EventEmitter_GopursUnsafeOff(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafeOn = // TAST: (ForAll [f] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar f)] (ADT ["Effect","Effect"] [Unit])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Node_EventEmitter_GopursUnsafeOn(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafeOnce = // TAST: (ForAll [f] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar f)] (ADT ["Effect","Effect"] [Unit])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Node_EventEmitter_GopursUnsafeOnce(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafePrependListener = // TAST: (ForAll [f] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar f)] (ADT ["Effect","Effect"] [Unit])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Node_EventEmitter_GopursUnsafePrependListener(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_GopursUnsafePrependOnceListener = // TAST: (ForAll [f] (Func [(ADT ["Node","EventEmitter","EventEmitter"] []), String, (TypeVar f)] (ADT ["Effect","Effect"] [Unit])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Node_EventEmitter_GopursUnsafePrependOnceListener(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_ListenerCountImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","EventEmitter","EventEmitter"] []), String, Int])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_arg2 := arg2
	go_res := Node_EventEmitter_ListenerCountImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_NewImpl = // TAST: (ADT ["Effect","Effect"] [(ADT ["Node","EventEmitter","EventEmitter"] [])])
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Node_EventEmitter_NewImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_SetMaxListenersImpl = // TAST: (ADT ["Effect","Uncurried","EffectFn2"] [(ADT ["Node","EventEmitter","EventEmitter"] []), Int, Unit])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[int64](arg1)
	go_arg2 := arg2
	go_res := Node_EventEmitter_SetMaxListenersImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Node_EventEmitter_SymbolOrStr = // TAST: (ADT ["Data","Function","Uncurried","Fn3"] [(ForAll [a] (Func [(ADT ["Node","Symbol","JsSymbol"] [])] (ADT ["Data","Either","Either"] [(ADT ["Node","Symbol","JsSymbol"] []), (TypeVar a)]))), (ForAll [b] (Func [String] (ADT ["Data","Either","Either"] [(TypeVar b), String]))), (ADT ["Node","EventEmitter","SymbolOrStr"] []), (ADT ["Data","Either","Either"] [(ADT ["Node","Symbol","JsSymbol"] []), String])])
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Node_EventEmitter_SymbolOrStr(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})

// --- Boxed-result FFI workers ---
func Node_EventEmitter_EventNamesImpl_nativeWorker(arg0 gopurs_runtime.Value, arg1 any) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Node_EventEmitter_EventNamesImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
}

func Node_EventEmitter_SymbolOrStr_nativeWorker(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Node_EventEmitter_SymbolOrStr(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
}
