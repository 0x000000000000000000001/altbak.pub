package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Control_Monad_Trampoline_runTrampoline gopurs_runtime.Value
var once_Control_Monad_Trampoline_runTrampoline sync.Once
func Get_Control_Monad_Trampoline_runTrampoline() gopurs_runtime.Value {
	once_Control_Monad_Trampoline_runTrampoline.Do(func() {
		cache_Control_Monad_Trampoline_runTrampoline = Call_Control_Monad_Free_runFree(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorFn()), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(v_0, Get_Data_Unit_unit())
}))
	})
	return cache_Control_Monad_Trampoline_runTrampoline
}

var cache_Control_Monad_Trampoline_done gopurs_runtime.Value
var once_Control_Monad_Trampoline_done sync.Once
func Get_Control_Monad_Trampoline_done() gopurs_runtime.Value {
	once_Control_Monad_Trampoline_done.Do(func() {
		cache_Control_Monad_Trampoline_done = Get_Control_Monad_Free_pureImpl()
	})
	return cache_Control_Monad_Trampoline_done
}

var cache_Control_Monad_Trampoline_delay gopurs_runtime.Value
var once_Control_Monad_Trampoline_delay sync.Once
func Get_Control_Monad_Trampoline_delay() gopurs_runtime.Value {
	once_Control_Monad_Trampoline_delay.Do(func() {
		cache_Control_Monad_Trampoline_delay = Get_Control_Monad_Free_liftF()
	})
	return cache_Control_Monad_Trampoline_delay
}




