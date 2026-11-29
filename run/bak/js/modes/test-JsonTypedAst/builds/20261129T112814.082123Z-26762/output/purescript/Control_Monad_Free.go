package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Control_Monad_Free_identity gopurs_runtime.Value
var once_Control_Monad_Free_identity sync.Once
func Get_Control_Monad_Free_identity() gopurs_runtime.Value {
	once_Control_Monad_Free_identity.Do(func() {
		cache_Control_Monad_Free_identity = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_identity(x_0_box)
})
	})
	return cache_Control_Monad_Free_identity
}

var cache_Control_Monad_Free_compose gopurs_runtime.Value
var once_Control_Monad_Free_compose sync.Once
func Get_Control_Monad_Free_compose() gopurs_runtime.Value {
	once_Control_Monad_Free_compose.Do(func() {
		cache_Control_Monad_Free_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Control_Monad_Free_compose
}

var cache_Control_Monad_Free_composeFlipped gopurs_runtime.Value
var once_Control_Monad_Free_composeFlipped sync.Once
func Get_Control_Monad_Free_composeFlipped() gopurs_runtime.Value {
	once_Control_Monad_Free_composeFlipped.Do(func() {
		cache_Control_Monad_Free_composeFlipped = Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Control_Monad_Free_composeFlipped
}

var cache_Control_Monad_Free_composeFlipped1 gopurs_runtime.Value
var once_Control_Monad_Free_composeFlipped1 sync.Once
func Get_Control_Monad_Free_composeFlipped1() gopurs_runtime.Value {
	once_Control_Monad_Free_composeFlipped1.Do(func() {
		cache_Control_Monad_Free_composeFlipped1 = Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Control_Monad_Free_composeFlipped1
}

var cache_Control_Monad_Free_composeFlipped2 gopurs_runtime.Value
var once_Control_Monad_Free_composeFlipped2 sync.Once
func Get_Control_Monad_Free_composeFlipped2() gopurs_runtime.Value {
	once_Control_Monad_Free_composeFlipped2.Do(func() {
		cache_Control_Monad_Free_composeFlipped2 = Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Control_Monad_Free_composeFlipped2
}

var cache_Control_Monad_Free_identity1 gopurs_runtime.Value
var once_Control_Monad_Free_identity1 sync.Once
func Get_Control_Monad_Free_identity1() gopurs_runtime.Value {
	once_Control_Monad_Free_identity1.Do(func() {
		cache_Control_Monad_Free_identity1 = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_identity1(x_0_box)
})
	})
	return cache_Control_Monad_Free_identity1
}

var cache_Control_Monad_Free_composeFlipped3 gopurs_runtime.Value
var once_Control_Monad_Free_composeFlipped3 sync.Once
func Get_Control_Monad_Free_composeFlipped3() gopurs_runtime.Value {
	once_Control_Monad_Free_composeFlipped3.Do(func() {
		cache_Control_Monad_Free_composeFlipped3 = Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Control_Monad_Free_composeFlipped3
}

var cache_Control_Monad_Free_compose1 gopurs_runtime.Value
var once_Control_Monad_Free_compose1 sync.Once
func Get_Control_Monad_Free_compose1() gopurs_runtime.Value {
	once_Control_Monad_Free_compose1.Do(func() {
		cache_Control_Monad_Free_compose1 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Control_Monad_Free_compose1
}

var cache_Control_Monad_Free_identity2 gopurs_runtime.Value
var once_Control_Monad_Free_identity2 sync.Once
func Get_Control_Monad_Free_identity2() gopurs_runtime.Value {
	once_Control_Monad_Free_identity2.Do(func() {
		cache_Control_Monad_Free_identity2 = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_identity2(x_0_box)
})
	})
	return cache_Control_Monad_Free_identity2
}

var cache_Control_Monad_Free_substFree gopurs_runtime.Value
var once_Control_Monad_Free_substFree sync.Once
func Get_Control_Monad_Free_substFree() gopurs_runtime.Value {
	once_Control_Monad_Free_substFree.Do(func() {
		cache_Control_Monad_Free_substFree = gopurs_runtime.Func(func(k_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_substFree(k_0_box)
})
	})
	return cache_Control_Monad_Free_substFree
}

var cache_Control_Monad_Free_runFreeM gopurs_runtime.Value
var once_Control_Monad_Free_runFreeM sync.Once
func Get_Control_Monad_Free_runFreeM() gopurs_runtime.Value {
	once_Control_Monad_Free_runFreeM.Do(func() {
		cache_Control_Monad_Free_runFreeM = gopurs_runtime.Func2(func(dictFunctor_0_box gopurs_runtime.Value, dictMonadRec_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_runFreeM(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]](dictMonadRec_1_box))
})
	})
	return cache_Control_Monad_Free_runFreeM
}

var cache_Control_Monad_Free_runFree gopurs_runtime.Value
var once_Control_Monad_Free_runFree sync.Once
func Get_Control_Monad_Free_runFree() gopurs_runtime.Value {
	once_Control_Monad_Free_runFree.Do(func() {
		cache_Control_Monad_Free_runFree = gopurs_runtime.Func2(func(dictFunctor_0_box gopurs_runtime.Value, k_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_runFree(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), k_1_box)
})
	})
	return cache_Control_Monad_Free_runFree
}

var cache_Control_Monad_Free_resume_prime_ gopurs_runtime.Value
var once_Control_Monad_Free_resume_prime_ sync.Once
func Get_Control_Monad_Free_resume_prime_() gopurs_runtime.Value {
	once_Control_Monad_Free_resume_prime_.Do(func() {
		cache_Control_Monad_Free_resume_prime_ = Get_Control_Monad_Free_resumePrime()
	})
	return cache_Control_Monad_Free_resume_prime_
}

var cache_Control_Monad_Free_resume gopurs_runtime.Value
var once_Control_Monad_Free_resume sync.Once
func Get_Control_Monad_Free_resume() gopurs_runtime.Value {
	once_Control_Monad_Free_resume.Do(func() {
		cache_Control_Monad_Free_resume = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_resume(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box))
})
	})
	return cache_Control_Monad_Free_resume
}

var cache_Control_Monad_Free_monadTransFree gopurs_runtime.Value
var once_Control_Monad_Free_monadTransFree sync.Once
func Get_Control_Monad_Free_monadTransFree() gopurs_runtime.Value {
	once_Control_Monad_Free_monadTransFree.Do(func() {
		cache_Control_Monad_Free_monadTransFree = gopurs_runtime.Value{Type: 9, IntVal: 2835982595, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Trans_Class_MonadTrans[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Control_Monad_Free_liftF()
})}))}
	})
	return cache_Control_Monad_Free_monadTransFree
}

var cache_Control_Monad_Free_hoistFree gopurs_runtime.Value
var once_Control_Monad_Free_hoistFree sync.Once
func Get_Control_Monad_Free_hoistFree() gopurs_runtime.Value {
	once_Control_Monad_Free_hoistFree.Do(func() {
		cache_Control_Monad_Free_hoistFree = gopurs_runtime.Func(func(k_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_hoistFree(k_0_box)
})
	})
	return cache_Control_Monad_Free_hoistFree
}

var cache_Control_Monad_Free_functorFree gopurs_runtime.Value
var once_Control_Monad_Free_functorFree sync.Once
func Get_Control_Monad_Free_functorFree() gopurs_runtime.Value {
	once_Control_Monad_Free_functorFree.Do(func() {
		cache_Control_Monad_Free_functorFree = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(k_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Control_Monad_Free_bindImpl(), f_1, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Control_Monad_Free_pureImpl(), k_0))
})}))}
	})
	return cache_Control_Monad_Free_functorFree
}

var cache_Control_Monad_Free_foldableFree gopurs_runtime.Value
var once_Control_Monad_Free_foldableFree sync.Once
func Get_Control_Monad_Free_foldableFree() gopurs_runtime.Value {
	once_Control_Monad_Free_foldableFree.Do(func() {
		cache_Control_Monad_Free_foldableFree = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_foldableFree(dictFunctor_0_box)
})
	})
	return cache_Control_Monad_Free_foldableFree
}

var cache_Control_Monad_Free_foldFree gopurs_runtime.Value
var once_Control_Monad_Free_foldFree sync.Once
func Get_Control_Monad_Free_foldFree() gopurs_runtime.Value {
	once_Control_Monad_Free_foldFree.Do(func() {
		cache_Control_Monad_Free_foldFree = gopurs_runtime.Func(func(dictMonadRec_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_foldFree(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]](dictMonadRec_0_box))
})
	})
	return cache_Control_Monad_Free_foldFree
}

var cache_Control_Monad_Free_eqFree gopurs_runtime.Value
var once_Control_Monad_Free_eqFree sync.Once
func Get_Control_Monad_Free_eqFree() gopurs_runtime.Value {
	once_Control_Monad_Free_eqFree.Do(func() {
		cache_Control_Monad_Free_eqFree = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_eqFree(dictFunctor_0_box)
})
	})
	return cache_Control_Monad_Free_eqFree
}

var cache_Control_Monad_Free_ordFree gopurs_runtime.Value
var once_Control_Monad_Free_ordFree sync.Once
func Get_Control_Monad_Free_ordFree() gopurs_runtime.Value {
	once_Control_Monad_Free_ordFree.Do(func() {
		cache_Control_Monad_Free_ordFree = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_ordFree(dictFunctor_0_box)
})
	})
	return cache_Control_Monad_Free_ordFree
}

var cache_Control_Monad_Free_eq1Free gopurs_runtime.Value
var once_Control_Monad_Free_eq1Free sync.Once
func Get_Control_Monad_Free_eq1Free() gopurs_runtime.Value {
	once_Control_Monad_Free_eq1Free.Do(func() {
		cache_Control_Monad_Free_eq1Free = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_eq1Free(dictFunctor_0_box)
})
	})
	return cache_Control_Monad_Free_eq1Free
}

var cache_Control_Monad_Free_ord1Free gopurs_runtime.Value
var once_Control_Monad_Free_ord1Free sync.Once
func Get_Control_Monad_Free_ord1Free() gopurs_runtime.Value {
	once_Control_Monad_Free_ord1Free.Do(func() {
		cache_Control_Monad_Free_ord1Free = gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_ord1Free(dictFunctor_0_box)
})
	})
	return cache_Control_Monad_Free_ord1Free
}

var cache_Control_Monad_Free_monadFree gopurs_runtime.Value
var once_Control_Monad_Free_monadFree sync.Once
func Get_Control_Monad_Free_monadFree() gopurs_runtime.Value {
	once_Control_Monad_Free_monadFree.Do(func() {
		cache_Control_Monad_Free_monadFree = gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Monad[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Control_Monad_Free_applicativeFree()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Control_Monad_Free_applicativeFree()
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Control_Monad_Free_bindFree()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Control_Monad_Free_bindFree()
})}))}
	})
	return cache_Control_Monad_Free_monadFree
}

var cache_Control_Monad_Free_bindFree gopurs_runtime.Value
var once_Control_Monad_Free_bindFree sync.Once
func Get_Control_Monad_Free_bindFree() gopurs_runtime.Value {
	once_Control_Monad_Free_bindFree.Do(func() {
		cache_Control_Monad_Free_bindFree = gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Control_Monad_Free_applyFree()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Control_Monad_Free_applyFree()
}), Get_Control_Monad_Free_bindImpl()}))}
	})
	return cache_Control_Monad_Free_bindFree
}

var cache_Control_Monad_Free_applyFree gopurs_runtime.Value
var once_Control_Monad_Free_applyFree sync.Once
func Get_Control_Monad_Free_applyFree() gopurs_runtime.Value {
	once_Control_Monad_Free_applyFree.Do(func() {
		cache_Control_Monad_Free_applyFree = gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Control_Monad_Free_functorFree()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Control_Monad_Free_functorFree()
}), Call_Control_Monad_ap(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Control_Monad_Free_monadFree()))}))}
	})
	return cache_Control_Monad_Free_applyFree
}

var cache_Control_Monad_Free_applicativeFree gopurs_runtime.Value
var once_Control_Monad_Free_applicativeFree sync.Once
func Get_Control_Monad_Free_applicativeFree() gopurs_runtime.Value {
	once_Control_Monad_Free_applicativeFree.Do(func() {
		cache_Control_Monad_Free_applicativeFree = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Control_Monad_Free_applyFree()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Control_Monad_Free_applyFree()
}), Get_Control_Monad_Free_pureImpl()}))}
	})
	return cache_Control_Monad_Free_applicativeFree
}

var cache_Control_Monad_Free_bind gopurs_runtime.Value
var once_Control_Monad_Free_bind sync.Once
func Get_Control_Monad_Free_bind() gopurs_runtime.Value {
	once_Control_Monad_Free_bind.Do(func() {
		cache_Control_Monad_Free_bind = Get_Control_Monad_Free_bindImpl()
	})
	return cache_Control_Monad_Free_bind
}

var cache_Control_Monad_Free_lift2 gopurs_runtime.Value
var once_Control_Monad_Free_lift2 sync.Once
func Get_Control_Monad_Free_lift2() gopurs_runtime.Value {
	once_Control_Monad_Free_lift2.Do(func() {
		cache_Control_Monad_Free_lift2 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_lift2(f_0_box, a_1_box, b_2_box)
})
	})
	return cache_Control_Monad_Free_lift2
}

var cache_Control_Monad_Free_pure gopurs_runtime.Value
var once_Control_Monad_Free_pure sync.Once
func Get_Control_Monad_Free_pure() gopurs_runtime.Value {
	once_Control_Monad_Free_pure.Do(func() {
		cache_Control_Monad_Free_pure = Get_Control_Monad_Free_pureImpl()
	})
	return cache_Control_Monad_Free_pure
}

var cache_Control_Monad_Free_join gopurs_runtime.Value
var once_Control_Monad_Free_join sync.Once
func Get_Control_Monad_Free_join() gopurs_runtime.Value {
	once_Control_Monad_Free_join.Do(func() {
		cache_Control_Monad_Free_join = gopurs_runtime.Apply(Get_Control_Bind_join(), Get_Control_Monad_Free_bindFree())
	})
	return cache_Control_Monad_Free_join
}

var cache_Control_Monad_Free_pure1 gopurs_runtime.Value
var once_Control_Monad_Free_pure1 sync.Once
func Get_Control_Monad_Free_pure1() gopurs_runtime.Value {
	once_Control_Monad_Free_pure1.Do(func() {
		cache_Control_Monad_Free_pure1 = Get_Control_Monad_Free_pureImpl()
	})
	return cache_Control_Monad_Free_pure1
}

var cache_Control_Monad_Free_wrap gopurs_runtime.Value
var once_Control_Monad_Free_wrap sync.Once
func Get_Control_Monad_Free_wrap() gopurs_runtime.Value {
	once_Control_Monad_Free_wrap.Do(func() {
		cache_Control_Monad_Free_wrap = gopurs_runtime.Func(func(f_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_wrap(f_0_box)
})
	})
	return cache_Control_Monad_Free_wrap
}

var cache_Control_Monad_Free_suspendF gopurs_runtime.Value
var once_Control_Monad_Free_suspendF sync.Once
func Get_Control_Monad_Free_suspendF() gopurs_runtime.Value {
	once_Control_Monad_Free_suspendF.Do(func() {
		cache_Control_Monad_Free_suspendF = gopurs_runtime.Func2(func(dictApplicative_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_suspendF(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0_box), f_1_box)
})
	})
	return cache_Control_Monad_Free_suspendF
}

var cache_Control_Monad_Free_semigroupFree gopurs_runtime.Value
var once_Control_Monad_Free_semigroupFree sync.Once
func Get_Control_Monad_Free_semigroupFree() gopurs_runtime.Value {
	once_Control_Monad_Free_semigroupFree.Do(func() {
		cache_Control_Monad_Free_semigroupFree = gopurs_runtime.Func(func(dictSemigroup_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_semigroupFree(dictSemigroup_0_box)
})
	})
	return cache_Control_Monad_Free_semigroupFree
}

var cache_Control_Monad_Free_monadRecFree gopurs_runtime.Value
var once_Control_Monad_Free_monadRecFree sync.Once
func Get_Control_Monad_Free_monadRecFree() gopurs_runtime.Value {
	once_Control_Monad_Free_monadRecFree.Do(func() {
		cache_Control_Monad_Free_monadRecFree = gopurs_runtime.Value{Type: 9, IntVal: 3709389635, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Control_Monad_Free_monadFree()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Control_Monad_Free_monadFree()
}), gopurs_runtime.Func2(func(k_0 gopurs_runtime.Value, a_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Control_Monad_Free_bindImpl(), gopurs_runtime.Apply(k_0, a_1), gopurs_runtime.Func(func(res_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (res_2.Type == 9 && res_2.IntVal == 525585346) {
__t0 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Get_Control_Monad_Free_monadRecFree(), "tailRecM"), k_0, (*Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value])(res_2.UnsafePtr).V0)
goto end_branch_0
} else {

}
}
{
if (res_2.Type == 9 && res_2.IntVal == 60402430) {
__t0 = gopurs_runtime.Apply(Get_Control_Monad_Free_pureImpl(), (*Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value])(res_2.UnsafePtr).V0)
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}))
})}))}
	})
	return cache_Control_Monad_Free_monadRecFree
}

var cache_Control_Monad_Free_monoidFree gopurs_runtime.Value
var once_Control_Monad_Free_monoidFree sync.Once
func Get_Control_Monad_Free_monoidFree() gopurs_runtime.Value {
	once_Control_Monad_Free_monoidFree.Do(func() {
		cache_Control_Monad_Free_monoidFree = gopurs_runtime.Func(func(dictMonoid_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_monoidFree(dictMonoid_0_box)
})
	})
	return cache_Control_Monad_Free_monoidFree
}

var cache_Control_Monad_Free_traversableFree gopurs_runtime.Value
var once_Control_Monad_Free_traversableFree sync.Once
func Get_Control_Monad_Free_traversableFree() gopurs_runtime.Value {
	once_Control_Monad_Free_traversableFree.Do(func() {
		cache_Control_Monad_Free_traversableFree = gopurs_runtime.Func(func(dictTraversable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_traversableFree(dictTraversable_0_box)
})
	})
	return cache_Control_Monad_Free_traversableFree
}

func Call_Control_Monad_Free_identity(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Control_Monad_Free_identity1(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Control_Monad_Free_identity2(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Control_Monad_Free_substFree(k_0 gopurs_runtime.Value) gopurs_runtime.Value {
var go__go_1_0_0 gopurs_runtime.Value
_ = go__go_1_0_0
var go__go_1_0_0_cell *gopurs_runtime.Value
_ = go__go_1_0_0_cell
// FALLBACK TCO: isLoop=false len=1
go__go_1_0_0 = gopurs_runtime.Func(func(f_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Get_Control_Monad_Free_resumePrime(), gopurs_runtime.Func2(func(g_3 gopurs_runtime.Value, i_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Control_Monad_Free_bindImpl(), gopurs_runtime.Apply(k_0, g_3), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply((*go__go_1_0_0_cell), gopurs_runtime.Apply(i_4, x_5))
}))
}), Get_Control_Monad_Free_pureImpl(), f_2)
})
go__go_1_0_0_cell = &go__go_1_0_0
return go__go_1_0_0
}

func Call_Control_Monad_Free_runFreeM(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], dictMonadRec_1 *Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Monad0_2_0 shape=App(Other) bindingType=Any
Monad0_2_0 := gopurs_runtime.Apply(dictMonadRec_1.V0, gopurs_runtime.Value{})
_ = Monad0_2_0
return gopurs_runtime.Func(func(k_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(dictMonadRec_1.V1, gopurs_runtime.Func(func(f_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Get_Control_Monad_Free_resumePrime(), gopurs_runtime.Func2(func(g_5 gopurs_runtime.Value, i_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Monad0_2_0, "Bind1"), gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), Get_Control_Monad_Rec_Class_Loop(), gopurs_runtime.Apply(k_3, gopurs_runtime.Apply2(dictFunctor_0.V0, i_6, g_5)))
}), gopurs_runtime.Func(func(a_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Monad0_2_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 60402430, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]{1, a_5}))})
}), f_4)
}))
})
}

func Call_Control_Monad_Free_runFree(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], k_1 gopurs_runtime.Value) gopurs_runtime.Value {
var go__go_2_0_1 gopurs_runtime.Value
_ = go__go_2_0_1
var go__go_2_0_1_cell *gopurs_runtime.Value
_ = go__go_2_0_1_cell
// FALLBACK TCO: isLoop=false len=1
go__go_2_0_1 = gopurs_runtime.Func(func(f_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Get_Control_Monad_Free_resumePrime(), gopurs_runtime.Func2(func(g_4 gopurs_runtime.Value, i_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply((*go__go_2_0_1_cell), gopurs_runtime.Apply(k_1, gopurs_runtime.Apply2(dictFunctor_0.V0, i_5, g_4)))
}), gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
return x_4
}), f_3)
})
go__go_2_0_1_cell = &go__go_2_0_1
return go__go_2_0_1
}

func Call_Control_Monad_Free_resume(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Control_Monad_Free_resumePrime(), gopurs_runtime.Func2(func(g_1 gopurs_runtime.Value, i_2 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Apply2(dictFunctor_0.V0, i_2, g_1), gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}), Get_Data_Either_Right())
}

func Call_Control_Monad_Free_hoistFree(k_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Monad_Free_substFree(gopurs_runtime.Func(func(fa_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Control_Monad_Free_liftF(), gopurs_runtime.Apply(k_0, fa_1))
}))
}

func Call_Control_Monad_Free_foldableFree(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): resume1_1_0 shape=App(Var) bindingType=(Func [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope165), (TypeVar a$scope173)])] (ADT ["Data","Either","Either"] [(TypeApp (TypeVar f$scope165) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope165), (TypeVar a$scope173)])]), (TypeVar a$scope173)]))
resume1_1_0 := Call_Control_Monad_Free_resume(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0))
_ = resume1_1_0
// TAST (Let): resume2_2_1 shape=App(Var) bindingType=(Func [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope165), (TypeVar a$scope176)])] (ADT ["Data","Either","Either"] [(TypeApp (TypeVar f$scope165) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope165), (TypeVar a$scope176)])]), (TypeVar a$scope176)]))
resume2_2_1 := Call_Control_Monad_Free_resume(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0))
_ = resume2_2_1
// TAST (Let): resume3_3_2 shape=App(Var) bindingType=(Func [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope165), (TypeVar a$scope179)])] (ADT ["Data","Either","Either"] [(TypeApp (TypeVar f$scope165) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope165), (TypeVar a$scope179)])]), (TypeVar a$scope179)]))
resume3_3_2 := Call_Control_Monad_Free_resume(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0))
_ = resume3_3_2
return gopurs_runtime.Func(func(dictFoldable_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictMonoid_5 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): foldMap1_6_3 shape=App(Other) bindingType=(Func [(Func [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope165), (TypeVar a$scope173)])] (TypeVar m$scope174)), (TypeApp (TypeVar f$scope165) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope165), (TypeVar a$scope173)])])] (TypeVar m$scope174))
foldMap1_6_3 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFoldable_4, "foldMap"), dictMonoid_5)
_ = foldMap1_6_3
return gopurs_runtime.Func(func(f_7 gopurs_runtime.Value) gopurs_runtime.Value {
var go__go_8_4_2 gopurs_runtime.Value
_ = go__go_8_4_2
var go__go_8_4_2_cell *gopurs_runtime.Value
_ = go__go_8_4_2_cell
// FALLBACK TCO: isLoop=false len=1
go__go_8_4_2 = gopurs_runtime.Apply2(Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), resume1_1_0, gopurs_runtime.Func(func(v_9 gopurs_runtime.Value) gopurs_runtime.Value {
var __t5 gopurs_runtime.Value
{
if (v_9.Type == 9 && v_9.IntVal == 3711209382) {
__t5 = gopurs_runtime.Apply2(foldMap1_6_3, (*go__go_8_4_2_cell), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_9.UnsafePtr).V0)
goto end_branch_5
} else {

}
}
{
if (v_9.Type == 9 && v_9.IntVal == 2465973597) {
__t5 = gopurs_runtime.Apply(f_7, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_9.UnsafePtr).V0)
goto end_branch_5
} else {

}
}
{
__t5 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_5:
return __t5
}))
go__go_8_4_2_cell = &go__go_8_4_2
return go__go_8_4_2
})
}), gopurs_runtime.Func(func(f_5 gopurs_runtime.Value) gopurs_runtime.Value {
var go__go_6_6_3 gopurs_runtime.Value
_ = go__go_6_6_3
var go__go_6_6_3_cell *gopurs_runtime.Value
_ = go__go_6_6_3_cell
// FALLBACK TCO: isLoop=false len=1
go__go_6_6_3 = gopurs_runtime.Func(func(r_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), resume2_2_1, gopurs_runtime.Func(func(v_8 gopurs_runtime.Value) gopurs_runtime.Value {
var __t7 gopurs_runtime.Value
{
if (v_8.Type == 9 && v_8.IntVal == 3711209382) {
__t7 = gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_4, "foldl"), (*go__go_6_6_3_cell), r_7, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_8.UnsafePtr).V0)
goto end_branch_7
} else {

}
}
{
if (v_8.Type == 9 && v_8.IntVal == 2465973597) {
__t7 = gopurs_runtime.Apply2(f_5, r_7, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_8.UnsafePtr).V0)
goto end_branch_7
} else {

}
}
{
__t7 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_7:
return __t7
}))
})
go__go_6_6_3_cell = &go__go_6_6_3
return go__go_6_6_3
}), gopurs_runtime.Func(func(f_5 gopurs_runtime.Value) gopurs_runtime.Value {
var go__go_6_8_4 gopurs_runtime.Value
_ = go__go_6_8_4
var go__go_6_8_4_cell *gopurs_runtime.Value
_ = go__go_6_8_4_cell
// FALLBACK TCO: isLoop=false len=1
go__go_6_8_4 = gopurs_runtime.Func(func(r_7 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), resume3_3_2, gopurs_runtime.Func(func(v_8 gopurs_runtime.Value) gopurs_runtime.Value {
var __t9 gopurs_runtime.Value
{
if (v_8.Type == 9 && v_8.IntVal == 3711209382) {
__t9 = gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictFoldable_4, "foldr"), gopurs_runtime.Func2(func(b_9 gopurs_runtime.Value, a_10 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2((*go__go_6_8_4_cell), a_10, b_9)
}), r_7, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_8.UnsafePtr).V0)
goto end_branch_9
} else {

}
}
{
if (v_8.Type == 9 && v_8.IntVal == 2465973597) {
__t9 = gopurs_runtime.Apply2(f_5, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_8.UnsafePtr).V0, r_7)
goto end_branch_9
} else {

}
}
{
__t9 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_9:
return __t9
}))
})
go__go_6_8_4_cell = &go__go_6_8_4
return go__go_6_8_4
})}))}
})
}

func Call_Control_Monad_Free_foldFree(dictMonadRec_0 *Constructor_Control_Monad_Rec_Class_MonadRec[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Monad0_1_0 shape=App(Other) bindingType=Any
Monad0_1_0 := gopurs_runtime.Apply(dictMonadRec_0.V0, gopurs_runtime.Value{})
_ = Monad0_1_0
return gopurs_runtime.Func(func(k_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(dictMonadRec_0.V1, gopurs_runtime.Func(func(f_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(Get_Control_Monad_Free_resumePrime(), gopurs_runtime.Func2(func(g_4 gopurs_runtime.Value, i_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Monad0_1_0, "Bind1"), gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(i_5, x_6)}))}
}), gopurs_runtime.Apply(k_2, g_4))
}), gopurs_runtime.Func(func(a_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Monad0_1_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 60402430, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]{1, a_4}))})
}), f_3)
}))
})
}

func Call_Control_Monad_Free_eqFree(dictFunctor_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
eqFree:
for {
if false { continue eqFree }
var dictFunctor_0 gopurs_runtime.Value = dictFunctor_0_loop
_ = dictFunctor_0
// TAST (Let): resume1_1_0 shape=App(Var) bindingType=(Func [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope202), (TypeVar a$scope203)])] (ADT ["Data","Either","Either"] [(TypeApp (TypeVar f$scope202) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope202), (TypeVar a$scope203)])]), (TypeVar a$scope203)]))
resume1_1_0 := gopurs_runtime.Apply2(Get_Control_Monad_Free_resumePrime(), gopurs_runtime.Func2(func(g_1 gopurs_runtime.Value, i_2 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), i_2, g_1), gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}), Get_Data_Either_Right())
_ = resume1_1_0
return gopurs_runtime.Func2(func(dictEq1_2 gopurs_runtime.Value, dictEq_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_4 gopurs_runtime.Value, y_5 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_6_1 shape=App(Other) bindingType=(ADT ["Data","Either","Either"] [(TypeApp (TypeVar f$scope202) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope202), (TypeVar a$scope203)])]), (TypeVar a$scope203)])
v_6_1 := gopurs_runtime.Apply(resume1_1_0, y_5)
_ = v_6_1
// TAST (Let): v1_7_2 shape=App(Other) bindingType=(ADT ["Data","Either","Either"] [(TypeApp (TypeVar f$scope202) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope202), (TypeVar a$scope203)])]), (TypeVar a$scope203)])
v1_7_2 := gopurs_runtime.Apply(resume1_1_0, x_4)
_ = v1_7_2
var __t3 gopurs_runtime.Value
{
if (v1_7_2.Type == 9 && v1_7_2.IntVal == 3711209382) {
__t3 = gopurs_runtime.Bool(((v_6_1.Type == 9 && v_6_1.IntVal == 3711209382)) && ((gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictEq1_2, "eq1"), gopurs_runtime.Apply2(Call_Control_Monad_Free_eqFree(dictFunctor_0), dictEq1_2, dictEq_3), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_7_2.UnsafePtr).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_6_1.UnsafePtr).V0).IntVal) != (0)))
goto end_branch_3
} else {

}
}
{
__t3 = gopurs_runtime.Bool(((v1_7_2.Type == 9 && v1_7_2.IntVal == 2465973597)) && (((v_6_1.Type == 9 && v_6_1.IntVal == 2465973597)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_3, "eq"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_7_2.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_6_1.UnsafePtr).V0).IntVal) != (0))))
}
end_branch_3:
return __t3
})}))}
})
}
}

func Call_Control_Monad_Free_ordFree(dictFunctor_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
ordFree:
for {
if false { continue ordFree }
var dictFunctor_0 gopurs_runtime.Value = dictFunctor_0_loop
_ = dictFunctor_0
// TAST (Let): resume1_1_0 shape=App(Var) bindingType=(Func [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope106), (TypeVar a$scope107)])] (ADT ["Data","Either","Either"] [(TypeApp (TypeVar f$scope106) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope106), (TypeVar a$scope107)])]), (TypeVar a$scope107)]))
resume1_1_0 := gopurs_runtime.Apply2(Get_Control_Monad_Free_resumePrime(), gopurs_runtime.Func2(func(g_1 gopurs_runtime.Value, i_2 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictFunctor_0, "map"), i_2, g_1), gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}), Get_Data_Either_Right())
_ = resume1_1_0
// TAST (Let): eqFree1_2_1 shape=App(Var) bindingType=Any
eqFree1_2_1 := Call_Control_Monad_Free_eqFree(dictFunctor_0)
_ = eqFree1_2_1
return gopurs_runtime.Func(func(dictOrd1_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): eqFree2_4_2 shape=App(Other) bindingType=Any
eqFree2_4_2 := gopurs_runtime.Apply(eqFree1_2_1, gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd1_3, "Eq10"), gopurs_runtime.Value{}))
_ = eqFree2_4_2
return gopurs_runtime.Func(func(dictOrd_5 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): eqFree3_6_3 shape=App(Other) bindingType=(ADT ["Data","Eq","Eq"] [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope106), (TypeVar a$scope107)])])
eqFree3_6_3 := gopurs_runtime.Apply(eqFree2_4_2, gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd_5, "Eq0"), gopurs_runtime.Value{}))
_ = eqFree3_6_3
return gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_7 gopurs_runtime.Value) gopurs_runtime.Value {
return eqFree3_6_3
}), func(_dollar___unused_7 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return eqFree3_6_3
}), gopurs_runtime.Func2(func(x_7 gopurs_runtime.Value, y_8 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): v_9_4 shape=App(Other) bindingType=(ADT ["Data","Either","Either"] [(TypeApp (TypeVar f$scope106) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope106), (TypeVar a$scope107)])]), (TypeVar a$scope107)])
v_9_4 := gopurs_runtime.Apply(resume1_1_0, y_8)
_ = v_9_4
// TAST (Let): v1_10_5 shape=App(Other) bindingType=(ADT ["Data","Either","Either"] [(TypeApp (TypeVar f$scope106) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope106), (TypeVar a$scope107)])]), (TypeVar a$scope107)])
v1_10_5 := gopurs_runtime.Apply(resume1_1_0, x_7)
_ = v1_10_5
var __t7 gopurs_runtime.Value
{
if (v1_10_5.Type == 9 && v1_10_5.IntVal == 3711209382) {
var __t6 gopurs_runtime.Value
{
if (v_9_4.Type == 9 && v_9_4.IntVal == 3711209382) {
__t6 = gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictOrd1_3, "compare1"), gopurs_runtime.Apply2(Call_Control_Monad_Free_ordFree(dictFunctor_0), dictOrd1_3, dictOrd_5), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_10_5.UnsafePtr).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_9_4.UnsafePtr).V0)
goto end_branch_6
} else {

}
}
{
__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_6:
__t7 = __t6
goto end_branch_7
} else {

}
}
{
if (v_9_4.Type == 9 && v_9_4.IntVal == 3711209382) {
__t7 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_7
} else {

}
}
{
if ((v1_10_5.Type == 9 && v1_10_5.IntVal == 2465973597)) && ((v_9_4.Type == 9 && v_9_4.IntVal == 2465973597)) {
__t7 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictOrd_5, "compare"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_10_5.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_9_4.UnsafePtr).V0)
goto end_branch_7
} else {

}
}
{
__t7 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_7:
return __t7
})}))}
})
})
}
}

func Call_Control_Monad_Free_eq1Free(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): eqFree1_1_0 shape=App(Var) bindingType=Any
eqFree1_1_0 := Call_Control_Monad_Free_eqFree(dictFunctor_0)
_ = eqFree1_1_0
return gopurs_runtime.Func(func(dictEq1_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): eqFree2_3_1 shape=App(Other) bindingType=Any
eqFree2_3_1 := gopurs_runtime.Apply(eqFree1_1_0, dictEq1_2)
_ = eqFree2_3_1
return gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictEq_4 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Eq_eq(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](gopurs_runtime.Apply(eqFree2_3_1, dictEq_4)))
})}))}
})
}

func Call_Control_Monad_Free_ord1Free(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): ordFree1_1_0 shape=App(Var) bindingType=Any
ordFree1_1_0 := Call_Control_Monad_Free_ordFree(dictFunctor_0)
_ = ordFree1_1_0
// TAST (Let): eq1Free1_2_1 shape=App(Var) bindingType=Any
eq1Free1_2_1 := Call_Control_Monad_Free_eq1Free(dictFunctor_0)
_ = eq1Free1_2_1
return gopurs_runtime.Func(func(dictOrd1_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): ordFree2_4_2 shape=App(Other) bindingType=Any
ordFree2_4_2 := gopurs_runtime.Apply(ordFree1_1_0, dictOrd1_3)
_ = ordFree2_4_2
// TAST (Let): eq1Free2_5_3 shape=App(Other) bindingType=(ADT ["Data","Eq","Eq1"] [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope110)])])
eq1Free2_5_3 := gopurs_runtime.Apply(eq1Free1_2_1, gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd1_3, "Eq10"), gopurs_runtime.Value{}))
_ = eq1Free2_5_3
return gopurs_runtime.Value{Type: 9, IntVal: 1632188299, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord1[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_6 gopurs_runtime.Value) gopurs_runtime.Value {
return eq1Free2_5_3
}), func(_dollar___unused_6 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return eq1Free2_5_3
}), gopurs_runtime.Func(func(dictOrd_6 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Ord_compare(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](gopurs_runtime.Apply(ordFree2_4_2, dictOrd_6)))
})}))}
})
}

func Call_Control_Monad_Free_lift2(f_0 gopurs_runtime.Value, a_1 gopurs_runtime.Value, b_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Get_Control_Monad_Free_applyFree(), "apply"), gopurs_runtime.Apply2(Get_Control_Monad_Free_bindImpl(), a_1, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Control_Monad_Free_pureImpl(), f_0)), b_2)
}

func Call_Control_Monad_Free_wrap(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Control_Monad_Free_bindImpl(), gopurs_runtime.Apply(Get_Control_Monad_Free_liftF(), f_0), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_1
}))
}

func Call_Control_Monad_Free_suspendF(dictApplicative_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value], f_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Control_Monad_Free_bindImpl(), gopurs_runtime.Apply(Get_Control_Monad_Free_liftF(), gopurs_runtime.Apply(dictApplicative_0.V1, f_1)), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
return x_2
}))
}

func Call_Control_Monad_Free_semigroupFree(dictSemigroup_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_1_0 shape=App(Var) bindingType=(Func [(TypeVar a$scope34), (TypeVar a$scope34)] (TypeVar a$scope34))
__local_var_1_0 := Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](dictSemigroup_0))
_ = __local_var_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer((&Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(a_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Get_Control_Monad_Free_applyFree(), "apply"), gopurs_runtime.Apply2(Get_Control_Monad_Free_bindImpl(), a_2, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Control_Monad_Free_pureImpl(), __local_var_1_0)), b_3)
})}))}
}

func Call_Control_Monad_Free_monoidFree(dictMonoid_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): semigroupFree1_1_0 shape=App(Var) bindingType=(ADT ["Data","Semigroup","Semigroup"] [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope117), (TypeVar a$scope116)])])
semigroupFree1_1_0 := Call_Control_Monad_Free_semigroupFree(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}))
_ = semigroupFree1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer((&Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
return semigroupFree1_1_0
}), func(_dollar___unused_2 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return semigroupFree1_1_0
}), gopurs_runtime.Apply(Get_Control_Monad_Free_pureImpl(), gopurs_runtime.RecordGet(dictMonoid_0, "mempty"))}))}
}

func Call_Control_Monad_Free_traversableFree(dictTraversable_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
traversableFree:
for {
if false { continue traversableFree }
var dictTraversable_0 gopurs_runtime.Value = dictTraversable_0_loop
_ = dictTraversable_0
// TAST (Let): Functor0_1_0 shape=App(Other) bindingType=Any
Functor0_1_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "Functor0"), gopurs_runtime.Value{})
_ = Functor0_1_0
// TAST (Let): resume1_2_1 shape=App(Var) bindingType=(Func [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope87), (TypeVar a$scope94)])] (ADT ["Data","Either","Either"] [(TypeApp (TypeVar f$scope87) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope87), (TypeVar a$scope94)])]), (TypeVar a$scope94)]))
resume1_2_1 := Call_Control_Monad_Free_resume(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Functor0_1_0))
_ = resume1_2_1
// TAST (Let): foldableFree1_3_2 shape=App(Var) bindingType=(ADT ["Data","Foldable","Foldable"] [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope87)])])
foldableFree1_3_2 := gopurs_runtime.Apply(Call_Control_Monad_Free_foldableFree(Functor0_1_0), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "Foldable1"), gopurs_runtime.Value{}))
_ = foldableFree1_3_2
return gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer((&Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return foldableFree1_3_2
}), func(_dollar___unused_4 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return foldableFree1_3_2
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Control_Monad_Free_functorFree()
}), func(_dollar___unused_4 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Control_Monad_Free_functorFree()
}), gopurs_runtime.Func2(func(dictApplicative_4 gopurs_runtime.Value, tma_5 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply3(gopurs_runtime.RecordGet(Call_Control_Monad_Free_traversableFree(dictTraversable_0), "traverse"), dictApplicative_4, gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
return x_6
}), tma_5)
}), gopurs_runtime.Func(func(dictApplicative_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): Functor01_5_3 shape=App(Other) bindingType=(ADT ["Data","Functor","Functor"] [(TypeVar m$scope96)])
Functor01_5_3 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_4, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{})
_ = Functor01_5_3
// TAST (Let): traverse1_6_4 shape=App(Other) bindingType=(Func [(Func [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope87), (TypeVar a$scope94)])] (TypeApp (TypeVar m$scope96) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope87), (TypeVar b$scope95)])])), (TypeApp (TypeVar f$scope87) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope87), (TypeVar a$scope94)])])] (TypeApp (TypeVar m$scope96) [(TypeApp (TypeVar f$scope87) [(ADT ["Control","Monad","Free","Free"] [(TypeVar f$scope87), (TypeVar b$scope95)])])]))
traverse1_6_4 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictTraversable_0, "traverse"), dictApplicative_4)
_ = traverse1_6_4
return gopurs_runtime.Func(func(f_7 gopurs_runtime.Value) gopurs_runtime.Value {
var go__go_8_5_5 gopurs_runtime.Value
_ = go__go_8_5_5
var go__go_8_5_5_cell *gopurs_runtime.Value
_ = go__go_8_5_5_cell
// FALLBACK TCO: isLoop=false len=1
go__go_8_5_5 = gopurs_runtime.Apply2(Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), resume1_2_1, gopurs_runtime.Func(func(v_9 gopurs_runtime.Value) gopurs_runtime.Value {
var __t6 gopurs_runtime.Value
{
if (v_9.Type == 9 && v_9.IntVal == 3711209382) {
__t6 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor01_5_3, "map"), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply(Get_Control_Bind_join(), Get_Control_Monad_Free_bindFree()), Get_Control_Monad_Free_liftF()), gopurs_runtime.Apply2(traverse1_6_4, (*go__go_8_5_5_cell), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_9.UnsafePtr).V0))
goto end_branch_6
} else {

}
}
{
if (v_9.Type == 9 && v_9.IntVal == 2465973597) {
__t6 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor01_5_3, "map"), Get_Control_Monad_Free_pureImpl(), gopurs_runtime.Apply(f_7, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_9.UnsafePtr).V0))
goto end_branch_6
} else {

}
}
{
__t6 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}))
go__go_8_5_5_cell = &go__go_8_5_5
return go__go_8_5_5
})
})}))}
}
}

func Get_Control_Monad_Free_bindImpl() gopurs_runtime.Value {
	return _Gopurs_Control_Monad_Free_BindImpl
}

func Get_Control_Monad_Free_bindLeafClass() gopurs_runtime.Value {
	return _Gopurs_Control_Monad_Free_BindLeafClass
}

func Get_Control_Monad_Free_bindNodeClass() gopurs_runtime.Value {
	return _Gopurs_Control_Monad_Free_BindNodeClass
}

func Get_Control_Monad_Free_freeObjClass() gopurs_runtime.Value {
	return _Gopurs_Control_Monad_Free_FreeObjClass
}

func Get_Control_Monad_Free_liftF() gopurs_runtime.Value {
	return _Gopurs_Control_Monad_Free_LiftF
}

func Get_Control_Monad_Free_pureImpl() gopurs_runtime.Value {
	return _Gopurs_Control_Monad_Free_PureImpl
}

func Get_Control_Monad_Free_resumePrime() gopurs_runtime.Value {
	return _Gopurs_Control_Monad_Free_ResumePrime
}
