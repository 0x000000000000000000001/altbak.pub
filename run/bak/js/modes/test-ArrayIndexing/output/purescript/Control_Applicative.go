package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Control_Applicative_Applicative_dollar_Dict gopurs_runtime.Value
var once_Control_Applicative_Applicative_dollar_Dict sync.Once
func Get_Control_Applicative_Applicative_dollar_Dict() gopurs_runtime.Value {
	once_Control_Applicative_Applicative_dollar_Dict.Do(func() {
		cache_Control_Applicative_Applicative_dollar_Dict = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(Call_Control_Applicative_Applicative_dollar_Dict(func() struct{
	Apply0 gopurs_runtime.Value
	pure gopurs_runtime.Value
/*gopurs:record-v1:2:004100700070006c00790030,0070007500720065*/
} {
					orig := x_0_box
					_ = orig
					clone := struct{
	Apply0 gopurs_runtime.Value
	pure gopurs_runtime.Value
/*gopurs:record-v1:2:004100700070006c00790030,0070007500720065*/
}{}
					clone.Apply0 = gopurs_runtime.RecordGet(orig, "Apply0")
					clone.pure = gopurs_runtime.RecordGet(orig, "pure")
					return clone
				}()))}
})
	})
	return cache_Control_Applicative_Applicative_dollar_Dict
}

var cache_Control_Applicative_pure gopurs_runtime.Value
var once_Control_Applicative_pure sync.Once
func Get_Control_Applicative_pure() gopurs_runtime.Value {
	once_Control_Applicative_pure.Do(func() {
		cache_Control_Applicative_pure = gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dict_0_box))
})
	})
	return cache_Control_Applicative_pure
}

var cache_Control_Applicative_pure__1030642624 gopurs_runtime.Value
var once_Control_Applicative_pure__1030642624 sync.Once
func Get_Control_Applicative_pure__1030642624() gopurs_runtime.Value {
	once_Control_Applicative_pure__1030642624.Do(func() {
		cache_Control_Applicative_pure__1030642624 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__1030642624((__eta_norm_0_0_box.IntVal) != (0))
})
	})
	return cache_Control_Applicative_pure__1030642624
}

var cache_Control_Applicative_pure__1906220992 gopurs_runtime.Value
var once_Control_Applicative_pure__1906220992 sync.Once
func Get_Control_Applicative_pure__1906220992() gopurs_runtime.Value {
	once_Control_Applicative_pure__1906220992.Do(func() {
		cache_Control_Applicative_pure__1906220992 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_pure__1906220992(func() struct{
	boxedReads gopurs_runtime.Value
	nativeReads gopurs_runtime.Value
/*gopurs:record-v1:2:0062006f00780065006400520065006100640073,006e0061007400690076006500520065006100640073*/
} {
					orig := __eta_norm_0_0_box
					_ = orig
					clone := struct{
	boxedReads gopurs_runtime.Value
	nativeReads gopurs_runtime.Value
/*gopurs:record-v1:2:0062006f00780065006400520065006100640073,006e0061007400690076006500520065006100640073*/
}{}
					clone.boxedReads = gopurs_runtime.RecordGet(orig, "boxedReads")
					clone.nativeReads = gopurs_runtime.RecordGet(orig, "nativeReads")
					return clone
				}())
})
	})
	return cache_Control_Applicative_pure__1906220992
}

var cache_Control_Applicative_unless gopurs_runtime.Value
var once_Control_Applicative_unless sync.Once
func Get_Control_Applicative_unless() gopurs_runtime.Value {
	once_Control_Applicative_unless.Do(func() {
		cache_Control_Applicative_unless = gopurs_runtime.Func3(func(dictApplicative_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, v1_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_unless(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0_box), (v_1_box.IntVal) != (0), v1_2_box)
})
	})
	return cache_Control_Applicative_unless
}

var cache_Control_Applicative_when gopurs_runtime.Value
var once_Control_Applicative_when sync.Once
func Get_Control_Applicative_when() gopurs_runtime.Value {
	once_Control_Applicative_when.Do(func() {
		cache_Control_Applicative_when = gopurs_runtime.Func3(func(dictApplicative_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, v1_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_when(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0_box), (v_1_box.IntVal) != (0), v1_2_box)
})
	})
	return cache_Control_Applicative_when
}

var cache_Control_Applicative_liftA1 gopurs_runtime.Value
var once_Control_Applicative_liftA1 sync.Once
func Get_Control_Applicative_liftA1() gopurs_runtime.Value {
	once_Control_Applicative_liftA1.Do(func() {
		cache_Control_Applicative_liftA1 = gopurs_runtime.Func(func(dictApplicative_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0_box))
})
	})
	return cache_Control_Applicative_liftA1
}

var cache_Control_Applicative_applicativeProxy gopurs_runtime.Value
var once_Control_Applicative_applicativeProxy sync.Once
func Get_Control_Applicative_applicativeProxy() gopurs_runtime.Value {
	once_Control_Applicative_applicativeProxy.Do(func() {
		cache_Control_Applicative_applicativeProxy = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_3924528404_1439734649((&Constructor_Control_Applicative_Applicative[uint32]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1303115796_3741347833(Rebox_Control_Applicative_3741347833_1303115796(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Control_Apply_applyProxy()))))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(Rebox_Control_Applicative_1303115796_3741347833(Rebox_Control_Applicative_3741347833_1303115796(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Control_Apply_applyProxy()))))}
}), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: int64(513803634), UnsafePtr: nil}
})})))}
	})
	return cache_Control_Applicative_applicativeProxy
}

var cache_Control_Applicative_applicativeFn gopurs_runtime.Value
var once_Control_Applicative_applicativeFn sync.Once
func Get_Control_Applicative_applicativeFn() gopurs_runtime.Value {
	once_Control_Applicative_applicativeFn.Do(func() {
		cache_Control_Applicative_applicativeFn = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Control_Apply_applyFn()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Control_Apply_applyFn()
}), gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
})}))}
	})
	return cache_Control_Applicative_applicativeFn
}

var cache_Control_Applicative_applicativeArray gopurs_runtime.Value
var once_Control_Applicative_applicativeArray sync.Once
func Get_Control_Applicative_applicativeArray() gopurs_runtime.Value {
	once_Control_Applicative_applicativeArray.Do(func() {
		cache_Control_Applicative_applicativeArray = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Control_Apply_applyArray()))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Control_Apply_applyArray()))}
}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Array([]gopurs_runtime.Value{x_0})
})}))}
	})
	return cache_Control_Applicative_applicativeArray
}

type Constructor_Control_Applicative_Applicative[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}


//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f004100700070006c0069006300610074006900760065:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f004100700070006c0069006300610074006900760065005f004100700070006c0069006300610074006900760065
func init() {
	gopurs_runtime.StructGetters[1459134221] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Control_Applicative_Applicative[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "Apply0": return gopurs_runtime.Box(c.V0)
		case "pure": return gopurs_runtime.Box(c.V1)
		default: panic("Key not found in dictionary Constructor_Control_Applicative_Applicative: " + key)
		}
	}
}


func Call_Control_Applicative_Applicative_dollar_Dict(x_0 struct{
	Apply0 gopurs_runtime.Value
	pure gopurs_runtime.Value
/*gopurs:record-v1:2:004100700070006c00790030,0070007500720065*/
}) *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] {
return gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				orig := x_0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_0, orig.Apply0, orig.pure)
				}())
}

func Call_Control_Applicative_pure(dict_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) gopurs_runtime.Value {
return dict_0.V1
}

func Call_Control_Applicative_pure__1030642624(__eta_norm_0_0_loop bool) gopurs_runtime.Value {
pure__1030642624:
for {
if false { continue pure__1030642624 }
var __eta_norm_0_0 bool = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, gopurs_runtime.Bool(__eta_norm_0_0))
}
}

func Call_Control_Applicative_pure__1906220992(__eta_norm_0_0_loop struct{
	boxedReads gopurs_runtime.Value
	nativeReads gopurs_runtime.Value
/*gopurs:record-v1:2:0062006f00780065006400520065006100640073,006e0061007400690076006500520065006100640073*/
}) gopurs_runtime.Value {
pure__1906220992:
for {
if false { continue pure__1906220992 }
var __eta_norm_0_0 struct{
	boxedReads gopurs_runtime.Value
	nativeReads gopurs_runtime.Value
/*gopurs:record-v1:2:0062006f00780065006400520065006100640073,006e0061007400690076006500520065006100640073*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, func() gopurs_runtime.Value {
				orig := __eta_norm_0_0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_1, orig.boxedReads, orig.nativeReads)
				}())
}
}

func Call_Control_Applicative_unless(dictApplicative_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value], v_1 bool, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_1) != (true) {
__t0 = v1_2
goto end_branch_0
} else {

}
}
{
if v_1 {
__t0 = gopurs_runtime.Apply(dictApplicative_0.V1, Get_Data_Unit_unit())
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Control_Applicative_when(dictApplicative_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value], v_1 bool, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if v_1 {
__t0 = v1_2
goto end_branch_0
} else {

}
}
{
__t0 = gopurs_runtime.Apply(dictApplicative_0.V1, Get_Data_Unit_unit())
}
end_branch_0:
return __t0
}

func Call_Control_Applicative_liftA1(dictApplicative_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Apply0_1_0 shape=App(Other) bindingType=(ADT ["Control","Apply","Apply"] [(TypeVar f$scope9)])
Apply0_1_0 := gopurs_runtime.Apply(dictApplicative_0.V0, gopurs_runtime.Value{})
_ = Apply0_1_0
return gopurs_runtime.Func2(func(f_2 gopurs_runtime.Value, a_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Apply0_1_0, "apply"), gopurs_runtime.Apply(dictApplicative_0.V1, f_2), a_3)
})
}

func Rebox_Control_Applicative_1303115796_3741347833(in *Constructor_Control_Apply_Apply[uint32]) *Constructor_Control_Apply_Apply[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Control_Apply_Apply[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Control_Applicative_3741347833_1303115796(in *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) *Constructor_Control_Apply_Apply[uint32] {
	if in == nil { return nil }
	return (*Constructor_Control_Apply_Apply[uint32])(unsafe.Pointer(in))
}

func Rebox_Control_Applicative_3924528404_1439734649(in *Constructor_Control_Applicative_Applicative[uint32]) *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Control_Applicative_Applicative[gopurs_runtime.Value])(unsafe.Pointer(in))
}



var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_0 = gopurs_runtime.InternRecordKeys2("Apply0", "pure")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_1 = gopurs_runtime.InternRecordKeys2("boxedReads", "nativeReads")
