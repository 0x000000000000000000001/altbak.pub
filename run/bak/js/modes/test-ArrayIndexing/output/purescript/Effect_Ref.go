package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Effect_Ref_go__new gopurs_runtime.Value
var once_Effect_Ref_go__new sync.Once
func Get_Effect_Ref_go__new() gopurs_runtime.Value {
	once_Effect_Ref_go__new.Do(func() {
		cache_Effect_Ref_go__new = Get_Effect_Ref__new()
	})
	return cache_Effect_Ref_go__new
}

var cache_Effect_Ref_modify_prime_ gopurs_runtime.Value
var once_Effect_Ref_modify_prime_ sync.Once
func Get_Effect_Ref_modify_prime_() gopurs_runtime.Value {
	once_Effect_Ref_modify_prime_.Do(func() {
		cache_Effect_Ref_modify_prime_ = Get_Effect_Ref_modifyImpl()
	})
	return cache_Effect_Ref_modify_prime_
}

var cache_Effect_Ref_modify gopurs_runtime.Value
var once_Effect_Ref_modify sync.Once
func Get_Effect_Ref_modify() gopurs_runtime.Value {
	once_Effect_Ref_modify.Do(func() {
		cache_Effect_Ref_modify = gopurs_runtime.Func(func(f_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Effect_Ref_modify(f_0_box)
})
	})
	return cache_Effect_Ref_modify
}

func Call_Effect_Ref_modify(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Get_Effect_Ref_modifyImpl(), gopurs_runtime.Func(func(s_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): s_prime__2_0 shape=App(Other) bindingType=(TypeVar s$scope10)
s_prime__2_0 := gopurs_runtime.Apply(f_0, s_1)
_ = s_prime__2_0
return gopurs_runtime.RecordShape2(GopursRecordKeys_4566666563745f526566_0, s_prime__2_0, s_prime__2_0)
}))
}

func Get_Effect_Ref__new() gopurs_runtime.Value {
	return _Gopurs_Effect_Ref__New
}

func Get_Effect_Ref_modifyImpl() gopurs_runtime.Value {
	return _Gopurs_Effect_Ref_ModifyImpl
}

func Get_Effect_Ref_modify_() gopurs_runtime.Value {
	return _Gopurs_Effect_Ref_Modify_
}

func Get_Effect_Ref_newWithSelf() gopurs_runtime.Value {
	return _Gopurs_Effect_Ref_NewWithSelf
}

func Get_Effect_Ref_read() gopurs_runtime.Value {
	return _Gopurs_Effect_Ref_Read
}

func Get_Effect_Ref_write() gopurs_runtime.Value {
	return _Gopurs_Effect_Ref_Write
}

var GopursRecordKeys_4566666563745f526566_0 = gopurs_runtime.InternRecordKeys2("state", "value")
