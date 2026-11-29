package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Argonaut_JCursor_Gen_greaterThan gopurs_runtime.Value
var once_Data_Argonaut_JCursor_Gen_greaterThan sync.Once
func Get_Data_Argonaut_JCursor_Gen_greaterThan() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_Gen_greaterThan.Do(func() {
		cache_Data_Argonaut_JCursor_Gen_greaterThan = Get_Data_Ord_greaterThan__3348776441()
	})
	return cache_Data_Argonaut_JCursor_Gen_greaterThan
}

var cache_Data_Argonaut_JCursor_Gen_sub gopurs_runtime.Value
var once_Data_Argonaut_JCursor_Gen_sub sync.Once
func Get_Data_Argonaut_JCursor_Gen_sub() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_Gen_sub.Do(func() {
		cache_Data_Argonaut_JCursor_Gen_sub = Get_Data_Ring_sub__4157804846()
	})
	return cache_Data_Argonaut_JCursor_Gen_sub
}

var cache_Data_Argonaut_JCursor_Gen_min gopurs_runtime.Value
var once_Data_Argonaut_JCursor_Gen_min sync.Once
func Get_Data_Argonaut_JCursor_Gen_min() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_Gen_min.Do(func() {
		cache_Data_Argonaut_JCursor_Gen_min = Get_Data_Ord_min__4009478382()
	})
	return cache_Data_Argonaut_JCursor_Gen_min
}

var cache_Data_Argonaut_JCursor_Gen_genJCursor gopurs_runtime.Value
var once_Data_Argonaut_JCursor_Gen_genJCursor sync.Once
func Get_Data_Argonaut_JCursor_Gen_genJCursor() gopurs_runtime.Value {
	once_Data_Argonaut_JCursor_Gen_genJCursor.Do(func() {
		cache_Data_Argonaut_JCursor_Gen_genJCursor = gopurs_runtime.Func(func(dictMonadGen_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Argonaut_JCursor_Gen_genJCursor(dictMonadGen_0_box)
})
	})
	return cache_Data_Argonaut_JCursor_Gen_genJCursor
}

func Call_Data_Argonaut_JCursor_Gen_genJCursor(dictMonadGen_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
genJCursor:
for {
if false { continue genJCursor }
var dictMonadGen_0 gopurs_runtime.Value = dictMonadGen_0_loop
_ = dictMonadGen_0
// TAST (Let): Monad0_1_0 shape=App(Other) bindingType=Any
Monad0_1_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonadGen_0, "Monad0"), gopurs_runtime.Value{})
_ = Monad0_1_0
// TAST (Let): Bind1_2_1 shape=App(Other) bindingType=Any
Bind1_2_1 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Monad0_1_0, "Bind1"), gopurs_runtime.Value{})
_ = Bind1_2_1
// TAST (Let): __local_var_3_2 shape=App(Other) bindingType=Any
__local_var_3_2 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Bind1_2_1, "Apply0"), gopurs_runtime.Value{})
_ = __local_var_3_2
// TAST (Let): Functor0_4_3 shape=App(Other) bindingType=(ADT ["Data","Functor","Functor"] [(TypeVar m$scope1)])
Functor0_4_3 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Bind1_2_1, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{})
_ = Functor0_4_3
// TAST (Let): choose_5_4 shape=App(Var) bindingType=(Func [(TypeApp (TypeVar m$scope1) [(ADT ["Data","Argonaut","JCursor","JCursor"] [])]), (TypeApp (TypeVar m$scope1) [(ADT ["Data","Argonaut","JCursor","JCursor"] [])])] (TypeApp (TypeVar m$scope1) [(ADT ["Data","Argonaut","JCursor","JCursor"] [])]))
choose_5_4 := Call_Control_Monad_Gen_choose(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Gen_Class_MonadGen[gopurs_runtime.Value]](dictMonadGen_0))
_ = choose_5_4
return gopurs_runtime.Func(func(dictMonadRec_6 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): genUnicodeString_7_5 shape=App(Var) bindingType=(TypeApp (TypeVar m$scope1) [String])
genUnicodeString_7_5 := Call_Data_String_Gen_genUnicodeString(dictMonadRec_6, dictMonadGen_0)
_ = genUnicodeString_7_5
return gopurs_runtime.Func(func(dictLazy_8 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): genIndex_9_6 shape=App(Other) bindingType=(TypeApp (TypeVar m$scope1) [(ADT ["Data","Argonaut","JCursor","JCursor"] [])])
genIndex_9_6 := gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_2, "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_4_3, "map"), Get_Data_Argonaut_JCursor_JIndex(), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictMonadGen_0, "chooseInt"), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int(int64(1000)))), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictLazy_8, "defer"), gopurs_runtime.Func(func(v_9 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Data_Argonaut_JCursor_Gen_genJCursor(dictMonadGen_0), dictMonadRec_6, dictLazy_8)
})))
_ = genIndex_9_6
// TAST (Let): genField_10_7 shape=App(Other) bindingType=(TypeApp (TypeVar m$scope1) [(ADT ["Data","Argonaut","JCursor","JCursor"] [])])
genField_10_7 := gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_3_2, "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_4_3, "map"), Get_Data_Argonaut_JCursor_JField(), genUnicodeString_7_5), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictLazy_8, "defer"), gopurs_runtime.Func(func(v_10 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Data_Argonaut_JCursor_Gen_genJCursor(dictMonadGen_0), dictMonadRec_6, dictLazy_8)
})))
_ = genField_10_7
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictMonadGen_0, "resize"), gopurs_runtime.Apply(Get_Data_Ord_min__4009478382(), gopurs_runtime.Int(int64(10))), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonadGen_0, "sized"), gopurs_runtime.Func(func(size_11 gopurs_runtime.Value) gopurs_runtime.Value {
var __t8 gopurs_runtime.Value
{
if (size_11.IntVal) > (int64(0)) {
__t8 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictMonadGen_0, "resize"), gopurs_runtime.IntAddFunc(int64(-1)), gopurs_runtime.Apply2(choose_5_4, genField_10_7, genIndex_9_6))
goto end_branch_8
} else {

}
}
{
__t8 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Monad0_1_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 1412326491, UnsafePtr: unsafe.Pointer(nil)})
}
end_branch_8:
return __t8
})))
})
})
}
}


