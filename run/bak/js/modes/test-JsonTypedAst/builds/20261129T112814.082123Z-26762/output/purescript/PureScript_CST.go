package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_PureScript_CST_compose gopurs_runtime.Value
var once_PureScript_CST_compose sync.Once
func Get_PureScript_CST_compose() gopurs_runtime.Value {
	once_PureScript_CST_compose.Do(func() {
		cache_PureScript_CST_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_PureScript_CST_compose
}

var cache_PureScript_CST_go__append gopurs_runtime.Value
var once_PureScript_CST_go__append sync.Once
func Get_PureScript_CST_go__append() gopurs_runtime.Value {
	once_PureScript_CST_go__append.Do(func() {
		cache_PureScript_CST_go__append = Get_Data_Semigroup_append__1694605992()
	})
	return cache_PureScript_CST_go__append
}

var cache_PureScript_CST_foldMap gopurs_runtime.Value
var once_PureScript_CST_foldMap sync.Once
func Get_PureScript_CST_foldMap() gopurs_runtime.Value {
	once_PureScript_CST_foldMap.Do(func() {
		cache_PureScript_CST_foldMap = Get_Data_Foldable_foldMap__2139264664()
	})
	return cache_PureScript_CST_foldMap
}

var cache_PureScript_CST_foldMap1 gopurs_runtime.Value
var once_PureScript_CST_foldMap1 sync.Once
func Get_PureScript_CST_foldMap1() gopurs_runtime.Value {
	once_PureScript_CST_foldMap1.Do(func() {
		cache_PureScript_CST_foldMap1 = Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), Rebox_PureScript_CST_1950344881_1201789390(Rebox_PureScript_CST_1201789390_1950344881(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))))
	})
	return cache_PureScript_CST_foldMap1
}

var cache_PureScript_CST_unwrap gopurs_runtime.Value
var once_PureScript_CST_unwrap sync.Once
func Get_PureScript_CST_unwrap() gopurs_runtime.Value {
	once_PureScript_CST_unwrap.Do(func() {
		cache_PureScript_CST_unwrap = Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
	})
	return cache_PureScript_CST_unwrap
}

var cache_PureScript_CST_unwrap1 gopurs_runtime.Value
var once_PureScript_CST_unwrap1 sync.Once
func Get_PureScript_CST_unwrap1() gopurs_runtime.Value {
	once_PureScript_CST_unwrap1.Do(func() {
		cache_PureScript_CST_unwrap1 = Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
	})
	return cache_PureScript_CST_unwrap1
}

var cache_PureScript_CST_bind gopurs_runtime.Value
var once_PureScript_CST_bind sync.Once
func Get_PureScript_CST_bind() gopurs_runtime.Value {
	once_PureScript_CST_bind.Do(func() {
		cache_PureScript_CST_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_PureScript_CST_Parser_Monad_bindParser()).V1
	})
	return cache_PureScript_CST_bind
}

var cache_PureScript_CST_pure gopurs_runtime.Value
var once_PureScript_CST_pure sync.Once
func Get_PureScript_CST_pure() gopurs_runtime.Value {
	once_PureScript_CST_pure.Do(func() {
		cache_PureScript_CST_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_PureScript_CST_Parser_Monad_applicativeParser()).V1
	})
	return cache_PureScript_CST_pure
}

var cache_PureScript_CST_ParseSucceeded gopurs_runtime.Value
var once_PureScript_CST_ParseSucceeded sync.Once
func Get_PureScript_CST_ParseSucceeded() gopurs_runtime.Value {
	once_PureScript_CST_ParseSucceeded.Do(func() {
		cache_PureScript_CST_ParseSucceeded = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1112803909, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_ParseSucceeded[gopurs_runtime.Value]{1, value0}))}
})
	})
	return cache_PureScript_CST_ParseSucceeded
}

var cache_PureScript_CST_ParseSucceededWithErrors gopurs_runtime.Value
var once_PureScript_CST_ParseSucceededWithErrors sync.Once
func Get_PureScript_CST_ParseSucceededWithErrors() gopurs_runtime.Value {
	once_PureScript_CST_ParseSucceededWithErrors.Do(func() {
		cache_PureScript_CST_ParseSucceededWithErrors = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2213004844, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_ParseSucceededWithErrors[gopurs_runtime.Value]{1, value0, func() []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					arr := gopurs_runtime.ArrayValues(value1)
					unboxed := make([]struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}
					clone.error = gopurs_runtime.RecordGet(orig, "error")
					clone.position = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "position")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}() }
					return unboxed
				}()}))}
})
})
	})
	return cache_PureScript_CST_ParseSucceededWithErrors
}

var cache_PureScript_CST_ParseFailed gopurs_runtime.Value
var once_PureScript_CST_ParseFailed sync.Once
func Get_PureScript_CST_ParseFailed() gopurs_runtime.Value {
	once_PureScript_CST_ParseFailed.Do(func() {
		cache_PureScript_CST_ParseFailed = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4008681637, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_ParseFailed[gopurs_runtime.Value]{1, func() struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					orig := value0
					_ = orig
					clone := struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}
					clone.error = gopurs_runtime.RecordGet(orig, "error")
					clone.position = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "position")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()}))}
})
	})
	return cache_PureScript_CST_ParseFailed
}

var cache_PureScript_CST_PartialModule gopurs_runtime.Value
var once_PureScript_CST_PartialModule sync.Once
func Get_PureScript_CST_PartialModule() gopurs_runtime.Value {
	once_PureScript_CST_PartialModule.Do(func() {
		cache_PureScript_CST_PartialModule = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_PureScript_CST_PartialModule(func() struct{
	full gopurs_runtime.Value
	header struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
}
/*gopurs:record-v1:2:00660075006c006c,006800650061006400650072*/
} {
					orig := x_0_box
					_ = orig
					clone := struct{
	full gopurs_runtime.Value
	header struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
}
/*gopurs:record-v1:2:00660075006c006c,006800650061006400650072*/
}{}
					clone.full = gopurs_runtime.RecordGet(orig, "full")
					clone.header = func() struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "header")
					_ = orig
					clone := struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
}{}
					clone.exports = Rebox_PureScript_CST_3094389156_2899489858(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "exports")))
					clone.imports = func() []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "imports"))
					unboxed := make([]struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
} {
					orig := v
					_ = orig
					clone := struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}{}
					clone.keyword = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "keyword")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					clone.module = func() struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
} {
					orig := gopurs_runtime.RecordGet(orig, "module")
					_ = orig
					clone := struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}{}
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.token = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "token")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					return clone
				}()
					clone.names = Rebox_PureScript_CST_3094389156_4243494867(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "names")))
					clone.qualified = Rebox_PureScript_CST_3094389156_272608891(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "qualified")))
					return clone
				}() }
					return unboxed
				}()
					clone.keyword = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "keyword")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					clone.name = func() struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
} {
					orig := gopurs_runtime.RecordGet(orig, "name")
					_ = orig
					clone := struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}{}
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.token = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "token")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					return clone
				}()
					clone.where = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "where")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					return clone
				}()
					return clone
				}())
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_0, orig.full, func() gopurs_runtime.Value {
				orig := orig.header
				_ = orig
				return gopurs_runtime.RecordShape5(GopursRecordKeys_507572655363726970745f435354_1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_2899489858_3094389156(orig.exports))}, func() gopurs_runtime.Value {
					arr := orig.imports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_2, func() gopurs_runtime.Value {
				orig := orig.keyword
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.module
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_6, gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
				orig := orig.token
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_4243494867_3094389156(orig.names))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_272608891_3094389156(orig.qualified))})
				}() }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.keyword
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.name
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_6, gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
				orig := orig.token
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}(), func() gopurs_runtime.Value {
				orig := orig.where
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}())
				}()
})
	})
	return cache_PureScript_CST_PartialModule
}

var cache_PureScript_CST_toRecoveredParserResult gopurs_runtime.Value
var once_PureScript_CST_toRecoveredParserResult sync.Once
func Get_PureScript_CST_toRecoveredParserResult() gopurs_runtime.Value {
	once_PureScript_CST_toRecoveredParserResult.Do(func() {
		cache_PureScript_CST_toRecoveredParserResult = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_CST_toRecoveredParserResult(v_0_box)
})
	})
	return cache_PureScript_CST_toRecoveredParserResult
}

var cache_PureScript_CST_toRecovered gopurs_runtime.Value
var once_PureScript_CST_toRecovered sync.Once
func Get_PureScript_CST_toRecovered() gopurs_runtime.Value {
	once_PureScript_CST_toRecovered.Do(func() {
		cache_PureScript_CST_toRecovered = Get_Unsafe_Coerce_unsafeCoerce()
	})
	return cache_PureScript_CST_toRecovered
}

var cache_PureScript_CST_runRecoveredParser gopurs_runtime.Value
var once_PureScript_CST_runRecoveredParser sync.Once
func Get_PureScript_CST_runRecoveredParser() gopurs_runtime.Value {
	once_PureScript_CST_runRecoveredParser.Do(func() {
		cache_PureScript_CST_runRecoveredParser = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_CST_runRecoveredParser(p_0_box)
})
	})
	return cache_PureScript_CST_runRecoveredParser
}

var cache_PureScript_CST_printModule gopurs_runtime.Value
var once_PureScript_CST_printModule sync.Once
func Get_PureScript_CST_printModule() gopurs_runtime.Value {
	once_PureScript_CST_printModule.Do(func() {
		cache_PureScript_CST_printModule = gopurs_runtime.Func2(func(dictTokensOf_0_box gopurs_runtime.Value, mod_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(Call_PureScript_CST_printModule(gopurs_runtime.CoerceToStruct[Constructor_PureScript_CST_Range_TokensOf[gopurs_runtime.Value]](dictTokensOf_0_box), func() struct{
	body struct{
	decls []gopurs_runtime.Value
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	trailingComments []gopurs_runtime.Value
/*gopurs:record-v1:3:006400650063006c0073,0065006e0064,0074007200610069006c0069006e00670043006f006d006d0065006e00740073*/
}
	header struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
}
/*gopurs:record-v1:2:0062006f00640079,006800650061006400650072*/
} {
					orig := mod_1_box
					_ = orig
					clone := struct{
	body struct{
	decls []gopurs_runtime.Value
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	trailingComments []gopurs_runtime.Value
/*gopurs:record-v1:3:006400650063006c0073,0065006e0064,0074007200610069006c0069006e00670043006f006d006d0065006e00740073*/
}
	header struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
}
/*gopurs:record-v1:2:0062006f00640079,006800650061006400650072*/
}{}
					clone.body = func() struct{
	decls []gopurs_runtime.Value
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	trailingComments []gopurs_runtime.Value
/*gopurs:record-v1:3:006400650063006c0073,0065006e0064,0074007200610069006c0069006e00670043006f006d006d0065006e00740073*/
} {
					orig := gopurs_runtime.RecordGet(orig, "body")
					_ = orig
					clone := struct{
	decls []gopurs_runtime.Value
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	trailingComments []gopurs_runtime.Value
/*gopurs:record-v1:3:006400650063006c0073,0065006e0064,0074007200610069006c0069006e00670043006f006d006d0065006e00740073*/
}{}
					clone.decls = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "decls"))
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					return clone
				}()
					clone.header = func() struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "header")
					_ = orig
					clone := struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
}{}
					clone.exports = Rebox_PureScript_CST_3094389156_2899489858(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "exports")))
					clone.imports = func() []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "imports"))
					unboxed := make([]struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
} {
					orig := v
					_ = orig
					clone := struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}{}
					clone.keyword = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "keyword")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					clone.module = func() struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
} {
					orig := gopurs_runtime.RecordGet(orig, "module")
					_ = orig
					clone := struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}{}
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.token = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "token")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					return clone
				}()
					clone.names = Rebox_PureScript_CST_3094389156_4243494867(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "names")))
					clone.qualified = Rebox_PureScript_CST_3094389156_272608891(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "qualified")))
					return clone
				}() }
					return unboxed
				}()
					clone.keyword = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "keyword")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					clone.name = func() struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
} {
					orig := gopurs_runtime.RecordGet(orig, "name")
					_ = orig
					clone := struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}{}
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.token = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "token")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					return clone
				}()
					clone.where = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "where")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					return clone
				}()
					return clone
				}()))
})
	})
	return cache_PureScript_CST_printModule
}

var cache_PureScript_CST_parseType gopurs_runtime.Value
var once_PureScript_CST_parseType sync.Once
func Get_PureScript_CST_parseType() gopurs_runtime.Value {
	once_PureScript_CST_parseType.Do(func() {
		cache_PureScript_CST_parseType = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_PureScript_CST_toRecoveredParserResult(), gopurs_runtime.Func(func(a_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_PureScript_CST_Parser_Monad_runParser(a_0), Get_PureScript_CST_Parser_parseType())
})), Get_PureScript_CST_Lexer_lex())
	})
	return cache_PureScript_CST_parseType
}

var cache_PureScript_CST_parsePartialModule gopurs_runtime.Value
var once_PureScript_CST_parsePartialModule sync.Once
func Get_PureScript_CST_parsePartialModule() gopurs_runtime.Value {
	once_PureScript_CST_parsePartialModule.Do(func() {
		cache_PureScript_CST_parsePartialModule = gopurs_runtime.Func(func(src_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_PureScript_CST_parsePartialModule(src_0_box.StrVal())
})
	})
	return cache_PureScript_CST_parsePartialModule
}

var cache_PureScript_CST_parseModule gopurs_runtime.Value
var once_PureScript_CST_parseModule sync.Once
func Get_PureScript_CST_parseModule() gopurs_runtime.Value {
	once_PureScript_CST_parseModule.Do(func() {
		cache_PureScript_CST_parseModule = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_PureScript_CST_toRecoveredParserResult(), gopurs_runtime.Func(func(a_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_PureScript_CST_Parser_Monad_runParser(a_0), Get_PureScript_CST_Parser_parseModule())
})), Get_PureScript_CST_Lexer_lexModule())
	})
	return cache_PureScript_CST_parseModule
}

var cache_PureScript_CST_parseImportDecl gopurs_runtime.Value
var once_PureScript_CST_parseImportDecl sync.Once
func Get_PureScript_CST_parseImportDecl() gopurs_runtime.Value {
	once_PureScript_CST_parseImportDecl.Do(func() {
		cache_PureScript_CST_parseImportDecl = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_PureScript_CST_toRecoveredParserResult(), gopurs_runtime.Func(func(a_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_PureScript_CST_Parser_Monad_runParser(a_0), Get_PureScript_CST_Parser_parseImportDecl())
})), Get_PureScript_CST_Lexer_lex())
	})
	return cache_PureScript_CST_parseImportDecl
}

var cache_PureScript_CST_parseExpr gopurs_runtime.Value
var once_PureScript_CST_parseExpr sync.Once
func Get_PureScript_CST_parseExpr() gopurs_runtime.Value {
	once_PureScript_CST_parseExpr.Do(func() {
		cache_PureScript_CST_parseExpr = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_PureScript_CST_toRecoveredParserResult(), gopurs_runtime.Func(func(a_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_PureScript_CST_Parser_Monad_runParser(a_0), Get_PureScript_CST_Parser_parseExpr())
})), Get_PureScript_CST_Lexer_lex())
	})
	return cache_PureScript_CST_parseExpr
}

var cache_PureScript_CST_parseDecl gopurs_runtime.Value
var once_PureScript_CST_parseDecl sync.Once
func Get_PureScript_CST_parseDecl() gopurs_runtime.Value {
	once_PureScript_CST_parseDecl.Do(func() {
		cache_PureScript_CST_parseDecl = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_PureScript_CST_toRecoveredParserResult(), gopurs_runtime.Func(func(a_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_PureScript_CST_Parser_Monad_runParser(a_0), Get_PureScript_CST_Parser_parseDecl())
})), Get_PureScript_CST_Lexer_lex())
	})
	return cache_PureScript_CST_parseDecl
}

var cache_PureScript_CST_parseBinder gopurs_runtime.Value
var once_PureScript_CST_parseBinder sync.Once
func Get_PureScript_CST_parseBinder() gopurs_runtime.Value {
	once_PureScript_CST_parseBinder.Do(func() {
		cache_PureScript_CST_parseBinder = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_PureScript_CST_toRecoveredParserResult(), gopurs_runtime.Func(func(a_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_PureScript_CST_Parser_Monad_runParser(a_0), Get_PureScript_CST_Parser_parseBinder())
})), Get_PureScript_CST_Lexer_lex())
	})
	return cache_PureScript_CST_parseBinder
}

type Constructor_PureScript_CST_ParseSucceeded[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}


type Constructor_PureScript_CST_ParseSucceededWithErrors[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}
}


type Constructor_PureScript_CST_ParseFailed[T_f any] struct {
	Rc uint32
	V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}
}


func Call_PureScript_CST_PartialModule(x_0 struct{
	full gopurs_runtime.Value
	header struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
}
/*gopurs:record-v1:2:00660075006c006c,006800650061006400650072*/
}) struct{
	full gopurs_runtime.Value
	header struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
}
/*gopurs:record-v1:2:00660075006c006c,006800650061006400650072*/
} {
return x_0
}

func Call_PureScript_CST_toRecoveredParserResult(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 2465973597) {
var __t0 gopurs_runtime.Value
{
if (gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0.UnsafePtr).V1))).IntVal) > (int64(0)) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 2213004844, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_ParseSucceededWithErrors[gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0.UnsafePtr).V0, func() []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					arr := gopurs_runtime.ArrayValues((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0.UnsafePtr).V1)
					unboxed := make([]struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}
					clone.error = gopurs_runtime.RecordGet(orig, "error")
					clone.position = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "position")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}() }
					return unboxed
				}()}))}
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 2465973597) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1112803909, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_ParseSucceeded[gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0.UnsafePtr).V0}))}
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3711209382) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 4008681637, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_ParseFailed[gopurs_runtime.Value]{1, func() struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					orig := (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0
					_ = orig
					clone := struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}
					clone.error = gopurs_runtime.RecordGet(orig, "error")
					clone.position = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "position")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()}))}
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
__t1 = __t0
goto end_branch_1
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 2465973597) {
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 1112803909, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_ParseSucceeded[gopurs_runtime.Value]{1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0.UnsafePtr).V0}))}
goto end_branch_1
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 3711209382) {
__t1 = gopurs_runtime.Value{Type: 9, IntVal: 4008681637, UnsafePtr: unsafe.Pointer((&Constructor_PureScript_CST_ParseFailed[gopurs_runtime.Value]{1, func() struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					orig := (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0
					_ = orig
					clone := struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}
					clone.error = gopurs_runtime.RecordGet(orig, "error")
					clone.position = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "position")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()}))}
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
}

func Call_PureScript_CST_runRecoveredParser(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_PureScript_CST_toRecoveredParserResult(), gopurs_runtime.Func(func(a_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(Call_PureScript_CST_Parser_Monad_runParser(a_1), p_0)
}))
}

func Call_PureScript_CST_printModule(dictTokensOf_0 *Constructor_PureScript_CST_Range_TokensOf[gopurs_runtime.Value], mod_1 struct{
	body struct{
	decls []gopurs_runtime.Value
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	trailingComments []gopurs_runtime.Value
/*gopurs:record-v1:3:006400650063006c0073,0065006e0064,0074007200610069006c0069006e00670043006f006d006d0065006e00740073*/
}
	header struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
}
/*gopurs:record-v1:2:0062006f00640079,006800650061006400650072*/
}) string {
__callback_fn_0 := gopurs_runtime.RecordGet(Call_PureScript_CST_Range_tokensOfModule(gopurs_runtime.Value{Type: 9, IntVal: 74860914, UnsafePtr: unsafe.Pointer(dictTokensOf_0)}), "tokensOf")
_ = __callback_fn_0
__callback_arg_1 := mod_1
_ = __callback_arg_1
return gopurs_runtime.ConcatString(gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), Rebox_PureScript_CST_1950344881_1201789390(Rebox_PureScript_CST_1201789390_1950344881(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString())))), gopurs_runtime.Apply(Get_PureScript_CST_Print_printSourceTokenWithOption(), gopurs_runtime.Value{Type: 9, IntVal: int64(3270091655), UnsafePtr: nil}), func() gopurs_runtime.Value {
					arr := Call_PureScript_CST_Range_TokenList_toArray(func(__native_callback func(struct{
	body struct{
	decls []gopurs_runtime.Value
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	trailingComments []gopurs_runtime.Value
/*gopurs:record-v1:3:006400650063006c0073,0065006e0064,0074007200610069006c0069006e00670043006f006d006d0065006e00740073*/
}
	header struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
}
/*gopurs:record-v1:2:0062006f00640079,006800650061006400650072*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1)
} else {

}
return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
				orig := __callback_arg_1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_7, func() gopurs_runtime.Value {
				orig := orig.body
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f435354_8, gopurs_runtime.Array(orig.decls), func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Array(orig.trailingComments))
				}(), func() gopurs_runtime.Value {
				orig := orig.header
				_ = orig
				return gopurs_runtime.RecordShape5(GopursRecordKeys_507572655363726970745f435354_1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_2899489858_3094389156(orig.exports))}, func() gopurs_runtime.Value {
					arr := orig.imports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_2, func() gopurs_runtime.Value {
				orig := orig.keyword
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.module
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_6, gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
				orig := orig.token
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_4243494867_3094389156(orig.names))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_272608891_3094389156(orig.qualified))})
				}() }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.keyword
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.name
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_6, gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
				orig := orig.token
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}(), func() gopurs_runtime.Value {
				orig := orig.where
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}())
				}())
}(gopurs_runtime.FunctionData[func(struct{
	body struct{
	decls []gopurs_runtime.Value
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	trailingComments []gopurs_runtime.Value
/*gopurs:record-v1:3:006400650063006c0073,0065006e0064,0074007200610069006c0069006e00670043006f006d006d0065006e00740073*/
}
	header struct{
	exports *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]
	imports []struct{
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	module struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	names *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]
	qualified *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]
/*gopurs:record-v1:4:006b006500790077006f00720064,006d006f00640075006c0065,006e0061006d00650073,007100750061006c00690066006900650064*/
}
	keyword struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	name struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}
	where struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:5:006500780070006f007200740073,0069006d0070006f007200740073,006b006500790077006f00720064,006e0061006d0065,00770068006500720065*/
}
/*gopurs:record-v1:2:0062006f00640079,006800650061006400650072*/
}) gopurs_runtime.Value](__callback_fn_0)))
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}() }
					return gopurs_runtime.Array(boxed)
				}()).StrVal(), gopurs_runtime.Apply2(Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), Rebox_PureScript_CST_1950344881_1201789390(Rebox_PureScript_CST_1201789390_1950344881(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString())))), gopurs_runtime.Apply(Get_PureScript_CST_Print_printComment__4187562240(), Get_PureScript_CST_Print_printLineFeed()), gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Safe_Coerce_coerce(gopurs_runtime.Value{}), gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Safe_Coerce_coerce(gopurs_runtime.Value{}), func() gopurs_runtime.Value {
				orig := mod_1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_7, func() gopurs_runtime.Value {
				orig := orig.body
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f435354_8, gopurs_runtime.Array(orig.decls), func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Array(orig.trailingComments))
				}(), func() gopurs_runtime.Value {
				orig := orig.header
				_ = orig
				return gopurs_runtime.RecordShape5(GopursRecordKeys_507572655363726970745f435354_1, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_2899489858_3094389156(orig.exports))}, func() gopurs_runtime.Value {
					arr := orig.imports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_2, func() gopurs_runtime.Value {
				orig := orig.keyword
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.module
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_6, gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
				orig := orig.token
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_4243494867_3094389156(orig.names))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_272608891_3094389156(orig.qualified))})
				}() }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.keyword
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.name
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_6, gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
				orig := orig.token
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}(), func() gopurs_runtime.Value {
				orig := orig.where
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}())
				}()), "body")), "trailingComments")).StrVal())
}

func Call_PureScript_CST_parsePartialModule(src_0 string) gopurs_runtime.Value {
// TAST (Let): v_1_0 shape=App(Var) bindingType=(ADT ["PureScript","CST","Parser","Monad","ParserResult"] [(Record (Row [keyword: (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)), name: (Record (Row [token: (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)), name: String] Empty)), exports: (ADT ["Data","Maybe","Maybe"] [(Record (Row [open: (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)), value: (Record (Row [head: (ADT ["PureScript","CST","Types","Export"] [(Record (Row [error: (ADT ["PureScript","CST","Errors","ParseError"] []), position: (Record (Row [line: Int, column: Int] Empty)), tokens: (Array (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)))] Empty))]), tail: (Array (ADT ["Data","Tuple","Tuple"] [(Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)), (ADT ["PureScript","CST","Types","Export"] [(Record (Row [error: (ADT ["PureScript","CST","Errors","ParseError"] []), position: (Record (Row [line: Int, column: Int] Empty)), tokens: (Array (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)))] Empty))])]))] Empty)), close: (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty))] Empty))]), where: (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)), imports: (Array (Record (Row [keyword: (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)), module: (Record (Row [token: (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)), name: String] Empty)), names: (ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Tuple","Tuple"] [(ADT ["Data","Maybe","Maybe"] [(Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty))]), (Record (Row [open: (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)), value: (Record (Row [head: (ADT ["PureScript","CST","Types","Import"] [(Record (Row [error: (ADT ["PureScript","CST","Errors","ParseError"] []), position: (Record (Row [line: Int, column: Int] Empty)), tokens: (Array (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)))] Empty))]), tail: (Array (ADT ["Data","Tuple","Tuple"] [(Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)), (ADT ["PureScript","CST","Types","Import"] [(Record (Row [error: (ADT ["PureScript","CST","Errors","ParseError"] []), position: (Record (Row [line: Int, column: Int] Empty)), tokens: (Array (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)))] Empty))])]))] Empty)), close: (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty))] Empty))])]), qualified: (ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Tuple","Tuple"] [(Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)), (Record (Row [token: (Record (Row [range: (Record (Row [start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), leadingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["PureScript","CST","Types","LineFeed"] [])])), trailingComments: (Array (ADT ["PureScript","CST","Types","Comment"] [(ADT ["Data","Void","Void"] [])])), value: (ADT ["PureScript","CST","Types","Token"] [])] Empty)), name: String] Empty))])])] Empty)))] Empty))])
v_1_0 := Call_PureScript_CST_Parser_Monad_runParser_prime_(struct{
	consumed bool
	errors []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}
	stream gopurs_runtime.Value
/*gopurs:record-v1:3:0063006f006e00730075006d00650064,006500720072006f00720073,00730074007200650061006d*/
}{false, []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}, gopurs_runtime.Apply(Get_PureScript_CST_Lexer_lexModule(), gopurs_runtime.Str(src_0))}, Get_PureScript_CST_Parser_parseModuleHeader())
_ = v_1_0
var __t5 struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 191367790) {
// TAST (Let): __local_var_2_1 shape=Other bindingType=Any
__local_var_2_1 := (*Constructor_PureScript_CST_Parser_Monad_ParseSucc[gopurs_runtime.Value])(v_1_0.UnsafePtr).V0
_ = __local_var_2_1
// TAST (Let): __local_var_3_2 shape=Other bindingType=Any
__local_var_3_2 := (*Constructor_PureScript_CST_Parser_Monad_ParseSucc[gopurs_runtime.Value])(v_1_0.UnsafePtr).V1
_ = __local_var_3_2
__t5 = struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool}{struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_0, gopurs_runtime.Apply(Get_Data_Lazy_go__defer(), gopurs_runtime.Func(func(v1_4 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_5_3 shape=App(Var) bindingType=Any
__local_var_5_3 := Call_PureScript_CST_Parser_Monad_runParser_prime_(__local_var_3_2, gopurs_runtime.Func4(func(state1_5 gopurs_runtime.Value, __local_var_6 gopurs_runtime.Value, __local_var_7 gopurs_runtime.Value, __local_var_8 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp4(Get_PureScript_CST_Parser_parseModuleBody(), state1_5, __local_var_6, __local_var_7, gopurs_runtime.Func2(func(state2_9 gopurs_runtime.Value, __local_var_10 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(__local_var_6, gopurs_runtime.Func(func(v1_11 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.UncurriedApp2(__local_var_8, state2_9, gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_7, __local_var_10, __local_var_2_1))
}))
}))
}))
_ = __local_var_5_3
var __t4 struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool}
{
if (__local_var_5_3.Type == 9 && __local_var_5_3.IntVal == 1071183626) {
__t4 = struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_PureScript_CST_Parser_Monad_ParseFail[gopurs_runtime.Value])(__local_var_5_3.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_4
} else {

}
}
{
if (__local_var_5_3.Type == 9 && __local_var_5_3.IntVal == 191367790) {
__t4 = struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool}{struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}, func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value}{(*Constructor_PureScript_CST_Parser_Monad_ParseSucc[gopurs_runtime.Value])(__local_var_5_3.UnsafePtr).V0, func() gopurs_runtime.Value {
					arr := (*Constructor_PureScript_CST_Parser_Monad_ParseSucc[gopurs_runtime.Value])(__local_var_5_3.UnsafePtr).V1.errors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_9, orig.error, func() gopurs_runtime.Value {
				orig := orig.position
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}()}
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
			}(), true}
goto end_branch_4
} else {

}
}
{
__t4 = func() struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value { panic("Failed pattern match") }()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool}{V0: struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool}{V0: func() struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					orig := (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}
					clone.error = gopurs_runtime.RecordGet(orig, "error")
					clone.position = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "position")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}(), V1: gopurs_runtime.Value{}, V2: false}
			}()
}
end_branch_4:
return Call_PureScript_CST_toRecoveredParserResult(func() gopurs_runtime.Value {
				_v := __t4
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_9, orig.error, func() gopurs_runtime.Value {
				orig := orig.position
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})}
			}())
})), __local_var_2_1), func() gopurs_runtime.Value {
					arr := __local_var_3_2.errors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_9, orig.error, func() gopurs_runtime.Value {
				orig := orig.position
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}()}))}, true}
goto end_branch_5
} else {

}
}
{
if (v_1_0.Type == 9 && v_1_0.IntVal == 1071183626) {
__t5 = struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_PureScript_CST_Parser_Monad_ParseFail[gopurs_runtime.Value])(v_1_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
goto end_branch_5
} else {

}
}
{
__t5 = func() struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool} {
				_v := func() gopurs_runtime.Value { panic("Failed pattern match") }()
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool}{V0: struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool}{V0: func() struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					orig := (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
					_ = orig
					clone := struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}{}
					clone.error = gopurs_runtime.RecordGet(orig, "error")
					clone.position = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "position")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}(), V1: gopurs_runtime.Value{}, V2: false}
			}()
}
end_branch_5:
return Call_PureScript_CST_toRecoveredParserResult(func() gopurs_runtime.Value {
				_v := __t5
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_9, orig.error, func() gopurs_runtime.Value {
				orig := orig.position
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})}
			}())
}

func Rebox_PureScript_CST_1201789390_1950344881(in *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]) *Constructor_Data_Monoid_Monoid[string] {
	if in == nil { return nil }
	out := &Constructor_Data_Monoid_Monoid[string]{}
		out.V0 = in.V0
		out.V1 = in.V1.StrVal()
	return out
}

func Rebox_PureScript_CST_1202430898_138441832(in *Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_2651936025_3094389156(in.V0))}
		out.V1 = func() gopurs_runtime.Value {
				orig := in.V1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f435354_10, func() gopurs_runtime.Value {
				orig := orig.go__close
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.open
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.value
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_11, orig.head, func() gopurs_runtime.Value {
					arr := orig.tail
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_1871327157_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
				}())
				}()
	return out
}

func Rebox_PureScript_CST_138441832_1202430898(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]{}
		out.V0 = Rebox_PureScript_CST_3094389156_2651936025(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](in.V0))
		out.V1 = func() struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
} {
					orig := in.V1
					_ = orig
					clone := struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}{}
					clone.go__close = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "close")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					clone.open = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "open")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					clone.value = func() struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := gopurs_runtime.RecordGet(orig, "value")
					_ = orig
					clone := struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = gopurs_runtime.RecordGet(orig, "head")
					clone.tail = func() []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "tail"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_CST_138441832_1871327157(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					return clone
				}()
					return clone
				}()
	return out
}

func Rebox_PureScript_CST_138441832_1871327157(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]{}
		out.V0 = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
		out.V1 = in.V1
	return out
}

func Rebox_PureScript_CST_138441832_636915546(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]{}
		out.V0 = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
		out.V1 = func() struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
} {
					orig := in.V1
					_ = orig
					clone := struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}{}
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.token = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "token")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					return clone
				}()
	return out
}

func Rebox_PureScript_CST_1871327157_138441832(in *Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}()
		out.V1 = in.V1
	return out
}

func Rebox_PureScript_CST_1950344881_1201789390(in *Constructor_Data_Monoid_Monoid[string]) *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]{}
		out.V0 = in.V0
		out.V1 = gopurs_runtime.Str(in.V1)
	return out
}

func Rebox_PureScript_CST_2651936025_3094389156(in *Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}()
	return out
}

func Rebox_PureScript_CST_272608891_3094389156(in *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_636915546_138441832(in.V0))}
	return out
}

func Rebox_PureScript_CST_2899489858_3094389156(in *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_507572655363726970745f435354_10, func() gopurs_runtime.Value {
				orig := orig.go__close
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.open
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.value
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_11, orig.head, func() gopurs_runtime.Value {
					arr := orig.tail
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_1871327157_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
				}())
				}()
	return out
}

func Rebox_PureScript_CST_3094389156_2651936025(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}]{}
		out.V0 = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
	return out
}

func Rebox_PureScript_CST_3094389156_272608891(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]]{}
		out.V0 = Rebox_PureScript_CST_138441832_636915546(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
	return out
}

func Rebox_PureScript_CST_3094389156_2899489858(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]{}
		out.V0 = func() struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}{}
					clone.go__close = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "close")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					clone.open = func() struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "open")
					_ = orig
					clone := struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}{}
					clone.leadingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "leadingComments"))
					clone.go__range = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "range")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}{}
					clone.end = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "end")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					clone.start = func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "start")
					_ = orig
					clone := struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
clone.column = recordProjection_value0
clone.line = recordProjection_value1
return clone
}
}
					clone.column = gopurs_runtime.RecordGet(orig, "column").IntVal
					clone.line = gopurs_runtime.RecordGet(orig, "line").IntVal
					return clone
				}()
					return clone
				}()
					clone.trailingComments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "trailingComments"))
					clone.value = gopurs_runtime.RecordGet(orig, "value")
					return clone
				}()
					clone.value = func() struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
} {
					orig := gopurs_runtime.RecordGet(orig, "value")
					_ = orig
					clone := struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}
					clone.head = gopurs_runtime.RecordGet(orig, "head")
					clone.tail = func() []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "tail"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_PureScript_CST_138441832_1871327157(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					return clone
				}()
					return clone
				}()
	return out
}

func Rebox_PureScript_CST_3094389156_4243494867(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]{}
		out.V0 = Rebox_PureScript_CST_138441832_1202430898(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
	return out
}

func Rebox_PureScript_CST_4243494867_3094389156(in *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}], struct{
	go__close struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	open struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
	value struct{
	head gopurs_runtime.Value
	tail []*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}
/*gopurs:record-v1:3:0063006c006f00730065,006f00700065006e,00760061006c00750065*/
}]]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_PureScript_CST_1202430898_138441832(in.V0))}
	return out
}

func Rebox_PureScript_CST_636915546_138441832(in *Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}, struct{
	name string
	token struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:0065006e0064,00730074006100720074*/
}
	trailingComments []gopurs_runtime.Value
	value gopurs_runtime.Value
/*gopurs:record-v1:4:006c0065006100640069006e00670043006f006d006d0065006e00740073,00720061006e00670065,0074007200610069006c0069006e00670043006f006d006d0065006e00740073,00760061006c00750065*/
}
/*gopurs:record-v1:2:006e0061006d0065,0074006f006b0065006e*/
}]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}()
		out.V1 = func() gopurs_runtime.Value {
				orig := in.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_6, gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
				orig := orig.token
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_507572655363726970745f435354_3, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_4, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_507572655363726970745f435354_5, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}()
	return out
}



var GopursRecordKeys_507572655363726970745f435354_0 = gopurs_runtime.InternRecordKeys2("full", "header")

var GopursRecordKeys_507572655363726970745f435354_1 = gopurs_runtime.InternRecordKeys5("exports", "imports", "keyword", "name", "where")

var GopursRecordKeys_507572655363726970745f435354_2 = gopurs_runtime.InternRecordKeys4("keyword", "module", "names", "qualified")

var GopursRecordKeys_507572655363726970745f435354_3 = gopurs_runtime.InternRecordKeys4("leadingComments", "range", "trailingComments", "value")

var GopursRecordKeys_507572655363726970745f435354_4 = gopurs_runtime.InternRecordKeys2("end", "start")

var GopursRecordKeys_507572655363726970745f435354_5 = gopurs_runtime.InternRecordKeys2("column", "line")

var GopursRecordKeys_507572655363726970745f435354_6 = gopurs_runtime.InternRecordKeys2("name", "token")

var GopursRecordKeys_507572655363726970745f435354_7 = gopurs_runtime.InternRecordKeys2("body", "header")

var GopursRecordKeys_507572655363726970745f435354_8 = gopurs_runtime.InternRecordKeys3("decls", "end", "trailingComments")

var GopursRecordKeys_507572655363726970745f435354_9 = gopurs_runtime.InternRecordKeys2("error", "position")

var GopursRecordKeys_507572655363726970745f435354_10 = gopurs_runtime.InternRecordKeys3("close", "open", "value")

var GopursRecordKeys_507572655363726970745f435354_11 = gopurs_runtime.InternRecordKeys2("head", "tail")
