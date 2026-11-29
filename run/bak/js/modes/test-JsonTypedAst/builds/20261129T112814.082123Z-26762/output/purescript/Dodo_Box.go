package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Dodo_Box_go__map gopurs_runtime.Value
var once_Dodo_Box_go__map sync.Once
func Get_Dodo_Box_go__map() gopurs_runtime.Value {
	once_Dodo_Box_go__map.Do(func() {
		cache_Dodo_Box_go__map = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Dodo_Internal_functorDoc()).V0
	})
	return cache_Dodo_Box_go__map
}

var cache_Dodo_Box_lessThanOrEq gopurs_runtime.Value
var once_Dodo_Box_lessThanOrEq sync.Once
func Get_Dodo_Box_lessThanOrEq() gopurs_runtime.Value {
	once_Dodo_Box_lessThanOrEq.Do(func() {
		cache_Dodo_Box_lessThanOrEq = Get_Data_Ord_lessThanOrEq__3348776441()
	})
	return cache_Dodo_Box_lessThanOrEq
}

var cache_Dodo_Box_max gopurs_runtime.Value
var once_Dodo_Box_max sync.Once
func Get_Dodo_Box_max() gopurs_runtime.Value {
	once_Dodo_Box_max.Do(func() {
		cache_Dodo_Box_max = Get_Data_Ord_max__4009478382()
	})
	return cache_Dodo_Box_max
}

var cache_Dodo_Box_add gopurs_runtime.Value
var once_Dodo_Box_add sync.Once
func Get_Dodo_Box_add() gopurs_runtime.Value {
	once_Dodo_Box_add.Do(func() {
		cache_Dodo_Box_add = Get_Data_Semiring_add__4086903470()
	})
	return cache_Dodo_Box_add
}

var cache_Dodo_Box_eq gopurs_runtime.Value
var once_Dodo_Box_eq sync.Once
func Get_Dodo_Box_eq() gopurs_runtime.Value {
	once_Dodo_Box_eq.Do(func() {
		cache_Dodo_Box_eq = Get_Data_Eq_eq__3020190905()
	})
	return cache_Dodo_Box_eq
}

var cache_Dodo_Box_sub gopurs_runtime.Value
var once_Dodo_Box_sub sync.Once
func Get_Dodo_Box_sub() gopurs_runtime.Value {
	once_Dodo_Box_sub.Do(func() {
		cache_Dodo_Box_sub = Get_Data_Ring_sub__4157804846()
	})
	return cache_Dodo_Box_sub
}

var cache_Dodo_Box_div gopurs_runtime.Value
var once_Dodo_Box_div sync.Once
func Get_Dodo_Box_div() gopurs_runtime.Value {
	once_Dodo_Box_div.Do(func() {
		cache_Dodo_Box_div = Get_Data_EuclideanRing_div__266314078()
	})
	return cache_Dodo_Box_div
}

var cache_Dodo_Box_go__append gopurs_runtime.Value
var once_Dodo_Box_go__append sync.Once
func Get_Dodo_Box_go__append() gopurs_runtime.Value {
	once_Dodo_Box_go__append.Do(func() {
		cache_Dodo_Box_go__append = gopurs_runtime.RecordGet(Get_Dodo_Internal_semigroupDoc(), "append")
	})
	return cache_Dodo_Box_go__append
}

var cache_Dodo_Box_power gopurs_runtime.Value
var once_Dodo_Box_power sync.Once
func Get_Dodo_Box_power() gopurs_runtime.Value {
	once_Dodo_Box_power.Do(func() {
		cache_Dodo_Box_power = Call_Data_Monoid_power(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Dodo_Internal_monoidDoc()))
	})
	return cache_Dodo_Box_power
}

var cache_Dodo_Box_power1 gopurs_runtime.Value
var once_Dodo_Box_power1 sync.Once
func Get_Dodo_Box_power1() gopurs_runtime.Value {
	once_Dodo_Box_power1.Do(func() {
		cache_Dodo_Box_power1 = Call_Data_Monoid_power(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Dodo_Internal_monoidDoc()))
	})
	return cache_Dodo_Box_power1
}

var cache_Dodo_Box_under gopurs_runtime.Value
var once_Dodo_Box_under sync.Once
func Get_Dodo_Box_under() gopurs_runtime.Value {
	once_Dodo_Box_under.Do(func() {
		cache_Dodo_Box_under = gopurs_runtime.Apply2(Get_Data_Newtype_under(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Dodo_Box_under
}

var cache_Dodo_Box_append1 gopurs_runtime.Value
var once_Dodo_Box_append1 sync.Once
func Get_Dodo_Box_append1() gopurs_runtime.Value {
	once_Dodo_Box_append1.Do(func() {
		cache_Dodo_Box_append1 = gopurs_runtime.RecordGet(Get_Dodo_Internal_semigroupDoc(), "append")
	})
	return cache_Dodo_Box_append1
}

var cache_Dodo_Box_mempty gopurs_runtime.Value
var once_Dodo_Box_mempty sync.Once
func Get_Dodo_Box_mempty() gopurs_runtime.Value {
	once_Dodo_Box_mempty.Do(func() {
		cache_Dodo_Box_mempty = gopurs_runtime.Value{Type: 9, IntVal: 595440952, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Dodo_Box_mempty
}

var cache_Dodo_Box_conj gopurs_runtime.Value
var once_Dodo_Box_conj sync.Once
func Get_Dodo_Box_conj() gopurs_runtime.Value {
	once_Dodo_Box_conj.Do(func() {
		cache_Dodo_Box_conj = Get_Data_HeytingAlgebra_conj__2421783737()
	})
	return cache_Dodo_Box_conj
}

var cache_Dodo_Box_append2 gopurs_runtime.Value
var once_Dodo_Box_append2 sync.Once
func Get_Dodo_Box_append2() gopurs_runtime.Value {
	once_Dodo_Box_append2.Do(func() {
		cache_Dodo_Box_append2 = gopurs_runtime.RecordGet(Get_Dodo_Internal_semigroupDoc(), "append")
	})
	return cache_Dodo_Box_append2
}

var cache_Dodo_Box_mempty1 gopurs_runtime.Value
var once_Dodo_Box_mempty1 sync.Once
func Get_Dodo_Box_mempty1() gopurs_runtime.Value {
	once_Dodo_Box_mempty1.Do(func() {
		cache_Dodo_Box_mempty1 = gopurs_runtime.Value{Type: 9, IntVal: 595440952, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Dodo_Box_mempty1
}

var cache_Dodo_Box_LinePad gopurs_runtime.Value
var once_Dodo_Box_LinePad sync.Once
func Get_Dodo_Box_LinePad() gopurs_runtime.Value {
	once_Dodo_Box_LinePad.Do(func() {
		cache_Dodo_Box_LinePad = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4008032132, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_LinePad[gopurs_runtime.Value]{1, value0.IntVal}))}
})
	})
	return cache_Dodo_Box_LinePad
}

var cache_Dodo_Box_LineDoc gopurs_runtime.Value
var once_Dodo_Box_LineDoc sync.Once
func Get_Dodo_Box_LineDoc() gopurs_runtime.Value {
	once_Dodo_Box_LineDoc.Do(func() {
		cache_Dodo_Box_LineDoc = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1780894361, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_LineDoc[gopurs_runtime.Value]{1, value0}))}
})
	})
	return cache_Dodo_Box_LineDoc
}

var cache_Dodo_Box_LineAppend gopurs_runtime.Value
var once_Dodo_Box_LineAppend sync.Once
func Get_Dodo_Box_LineAppend() gopurs_runtime.Value {
	once_Dodo_Box_LineAppend.Do(func() {
		cache_Dodo_Box_LineAppend = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2914016991, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_LineAppend[gopurs_runtime.Value]{1, value0, value1}))}
})
})
	})
	return cache_Dodo_Box_LineAppend
}

var cache_Dodo_Box_FullHeight gopurs_runtime.Value
var once_Dodo_Box_FullHeight sync.Once
func Get_Dodo_Box_FullHeight() gopurs_runtime.Value {
	once_Dodo_Box_FullHeight.Do(func() {
		cache_Dodo_Box_FullHeight = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4033042643, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_FullHeight{1, value0.IntVal}))}
})
	})
	return cache_Dodo_Box_FullHeight
}

var cache_Dodo_Box_FullWidth gopurs_runtime.Value
var once_Dodo_Box_FullWidth sync.Once
func Get_Dodo_Box_FullWidth() gopurs_runtime.Value {
	once_Dodo_Box_FullWidth.Do(func() {
		cache_Dodo_Box_FullWidth = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4242058730, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_FullWidth{1, value0.IntVal}))}
})
	})
	return cache_Dodo_Box_FullWidth
}

var cache_Dodo_Box_AsIs gopurs_runtime.Value
var once_Dodo_Box_AsIs sync.Once
func Get_Dodo_Box_AsIs() gopurs_runtime.Value {
	once_Dodo_Box_AsIs.Do(func() {
		cache_Dodo_Box_AsIs = gopurs_runtime.Value{Type: 9, IntVal: 2855997623, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Dodo_Box_AsIs
}

var cache_Dodo_Box_StpDone gopurs_runtime.Value
var once_Dodo_Box_StpDone sync.Once
func Get_Dodo_Box_StpDone() gopurs_runtime.Value {
	once_Dodo_Box_StpDone.Do(func() {
		cache_Dodo_Box_StpDone = gopurs_runtime.Value{Type: 9, IntVal: 2025093608, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Dodo_Box_StpDone
}

var cache_Dodo_Box_StpLine gopurs_runtime.Value
var once_Dodo_Box_StpLine sync.Once
func Get_Dodo_Box_StpLine() gopurs_runtime.Value {
	once_Dodo_Box_StpLine.Do(func() {
		cache_Dodo_Box_StpLine = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 769843814, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_StpLine[gopurs_runtime.Value]{1, value0, value1}))}
})
})
	})
	return cache_Dodo_Box_StpLine
}

var cache_Dodo_Box_StpPad gopurs_runtime.Value
var once_Dodo_Box_StpPad sync.Once
func Get_Dodo_Box_StpPad() gopurs_runtime.Value {
	once_Dodo_Box_StpPad.Do(func() {
		cache_Dodo_Box_StpPad = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2909555517, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_StpPad[gopurs_runtime.Value]{1, value0.IntVal, value1.IntVal, value2}))}
})
})
})
	})
	return cache_Dodo_Box_StpPad
}

var cache_Dodo_Box_StpHorz gopurs_runtime.Value
var once_Dodo_Box_StpHorz sync.Once
func Get_Dodo_Box_StpHorz() gopurs_runtime.Value {
	once_Dodo_Box_StpHorz.Do(func() {
		cache_Dodo_Box_StpHorz = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3214727975, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_StpHorz[gopurs_runtime.Value]{1, value0, value1, value2}))}
})
})
})
	})
	return cache_Dodo_Box_StpHorz
}

var cache_Dodo_Box_ResumeEnter gopurs_runtime.Value
var once_Dodo_Box_ResumeEnter sync.Once
func Get_Dodo_Box_ResumeEnter() gopurs_runtime.Value {
	once_Dodo_Box_ResumeEnter.Do(func() {
		cache_Dodo_Box_ResumeEnter = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3941867374, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value]{1, value0}))}
})
	})
	return cache_Dodo_Box_ResumeEnter
}

var cache_Dodo_Box_ResumeLeave gopurs_runtime.Value
var once_Dodo_Box_ResumeLeave sync.Once
func Get_Dodo_Box_ResumeLeave() gopurs_runtime.Value {
	once_Dodo_Box_ResumeLeave.Do(func() {
		cache_Dodo_Box_ResumeLeave = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 559587517, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeLeave[gopurs_runtime.Value]{1, Rebox_Dodo_Box_3094389156_2755284572(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](value0))}))}
})
	})
	return cache_Dodo_Box_ResumeLeave
}

var cache_Dodo_Box_ResumeHorzR gopurs_runtime.Value
var once_Dodo_Box_ResumeHorzR sync.Once
func Get_Dodo_Box_ResumeHorzR() gopurs_runtime.Value {
	once_Dodo_Box_ResumeHorzR.Do(func() {
		cache_Dodo_Box_ResumeHorzR = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 534140059, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeHorzR[gopurs_runtime.Value]{1, value0, value1, value2}))}
})
})
})
	})
	return cache_Dodo_Box_ResumeHorzR
}

var cache_Dodo_Box_ResumeHorzH gopurs_runtime.Value
var once_Dodo_Box_ResumeHorzH sync.Once
func Get_Dodo_Box_ResumeHorzH() gopurs_runtime.Value {
	once_Dodo_Box_ResumeHorzH.Do(func() {
		cache_Dodo_Box_ResumeHorzH = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 447282433, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeHorzH[gopurs_runtime.Value]{1, Rebox_Dodo_Box_3094389156_2755284572(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](value0)), value1, value2}))}
})
})
})
	})
	return cache_Dodo_Box_ResumeHorzH
}

var cache_Dodo_Box_ResumeNil gopurs_runtime.Value
var once_Dodo_Box_ResumeNil sync.Once
func Get_Dodo_Box_ResumeNil() gopurs_runtime.Value {
	once_Dodo_Box_ResumeNil.Do(func() {
		cache_Dodo_Box_ResumeNil = gopurs_runtime.Value{Type: 9, IntVal: 2669206765, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Dodo_Box_ResumeNil
}

var cache_Dodo_Box_Start gopurs_runtime.Value
var once_Dodo_Box_Start sync.Once
func Get_Dodo_Box_Start() gopurs_runtime.Value {
	once_Dodo_Box_Start.Do(func() {
		cache_Dodo_Box_Start = gopurs_runtime.Value{Type: 9, IntVal: int64(2924596575), UnsafePtr: nil}
	})
	return cache_Dodo_Box_Start
}

var cache_Dodo_Box_Middle gopurs_runtime.Value
var once_Dodo_Box_Middle sync.Once
func Get_Dodo_Box_Middle() gopurs_runtime.Value {
	once_Dodo_Box_Middle.Do(func() {
		cache_Dodo_Box_Middle = gopurs_runtime.Value{Type: 9, IntVal: int64(1668450770), UnsafePtr: nil}
	})
	return cache_Dodo_Box_Middle
}

var cache_Dodo_Box_End gopurs_runtime.Value
var once_Dodo_Box_End sync.Once
func Get_Dodo_Box_End() gopurs_runtime.Value {
	once_Dodo_Box_End.Do(func() {
		cache_Dodo_Box_End = gopurs_runtime.Value{Type: 9, IntVal: int64(3363984720), UnsafePtr: nil}
	})
	return cache_Dodo_Box_End
}

var cache_Dodo_Box_DocLine gopurs_runtime.Value
var once_Dodo_Box_DocLine sync.Once
func Get_Dodo_Box_DocLine() gopurs_runtime.Value {
	once_Dodo_Box_DocLine.Do(func() {
		cache_Dodo_Box_DocLine = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2997721177, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocLine[gopurs_runtime.Value]{1, value0, value1.IntVal}))}
})
})
	})
	return cache_Dodo_Box_DocLine
}

var cache_Dodo_Box_DocVApp gopurs_runtime.Value
var once_Dodo_Box_DocVApp sync.Once
func Get_Dodo_Box_DocVApp() gopurs_runtime.Value {
	once_Dodo_Box_DocVApp.Do(func() {
		cache_Dodo_Box_DocVApp = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1943620448, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value]{1, value0, value1, func() struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
} {
					orig := value2
					_ = orig
					clone := struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "height" && recordProjection_keys.K1 == "width" {
clone.height = recordProjection_value0
clone.width = recordProjection_value1
return clone
}
}
					clone.height = gopurs_runtime.RecordGet(orig, "height").IntVal
					clone.width = gopurs_runtime.RecordGet(orig, "width").IntVal
					return clone
				}()}))}
})
})
})
	})
	return cache_Dodo_Box_DocVApp
}

var cache_Dodo_Box_DocHApp gopurs_runtime.Value
var once_Dodo_Box_DocHApp sync.Once
func Get_Dodo_Box_DocHApp() gopurs_runtime.Value {
	once_Dodo_Box_DocHApp.Do(func() {
		cache_Dodo_Box_DocHApp = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1586655294, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value]{1, value0, value1, func() struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
} {
					orig := value2
					_ = orig
					clone := struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "height" && recordProjection_keys.K1 == "width" {
clone.height = recordProjection_value0
clone.width = recordProjection_value1
return clone
}
}
					clone.height = gopurs_runtime.RecordGet(orig, "height").IntVal
					clone.width = gopurs_runtime.RecordGet(orig, "width").IntVal
					return clone
				}()}))}
})
})
})
	})
	return cache_Dodo_Box_DocHApp
}

var cache_Dodo_Box_DocAlign gopurs_runtime.Value
var once_Dodo_Box_DocAlign sync.Once
func Get_Dodo_Box_DocAlign() gopurs_runtime.Value {
	once_Dodo_Box_DocAlign.Do(func() {
		cache_Dodo_Box_DocAlign = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, uint32(value0.IntVal), uint32(value1.IntVal), value2}))}
})
})
})
	})
	return cache_Dodo_Box_DocAlign
}

var cache_Dodo_Box_DocPad gopurs_runtime.Value
var once_Dodo_Box_DocPad sync.Once
func Get_Dodo_Box_DocPad() gopurs_runtime.Value {
	once_Dodo_Box_DocPad.Do(func() {
		cache_Dodo_Box_DocPad = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 637548866, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocPad[gopurs_runtime.Value]{1, func() struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
} {
					orig := value0
					_ = orig
					clone := struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "height" && recordProjection_keys.K1 == "width" {
clone.height = recordProjection_value0
clone.width = recordProjection_value1
return clone
}
}
					clone.height = gopurs_runtime.RecordGet(orig, "height").IntVal
					clone.width = gopurs_runtime.RecordGet(orig, "width").IntVal
					return clone
				}()}))}
})
	})
	return cache_Dodo_Box_DocPad
}

var cache_Dodo_Box_DocEmpty gopurs_runtime.Value
var once_Dodo_Box_DocEmpty sync.Once
func Get_Dodo_Box_DocEmpty() gopurs_runtime.Value {
	once_Dodo_Box_DocEmpty.Do(func() {
		cache_Dodo_Box_DocEmpty = gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Dodo_Box_DocEmpty
}

var cache_Dodo_Box_DocBoxBuffer gopurs_runtime.Value
var once_Dodo_Box_DocBoxBuffer sync.Once
func Get_Dodo_Box_DocBoxBuffer() gopurs_runtime.Value {
	once_Dodo_Box_DocBoxBuffer.Do(func() {
		cache_Dodo_Box_DocBoxBuffer = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_Dodo_Box_DocBoxBuffer(func() struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
} {
					orig := x_0_box
					_ = orig
					clone := struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
}{}
					clone.currentIndent = gopurs_runtime.RecordGet(orig, "currentIndent")
					clone.currentLine = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "currentLine"))
					clone.currentWidth = gopurs_runtime.RecordGet(orig, "currentWidth").IntVal
					clone.lines = gopurs_runtime.RecordGet(orig, "lines")
					return clone
				}())
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f426f78_0, orig.currentIndent, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.currentLine)}, gopurs_runtime.Int(orig.currentWidth), orig.lines)
				}()
})
	})
	return cache_Dodo_Box_DocBoxBuffer
}

var cache_Dodo_Box_BuildEnter gopurs_runtime.Value
var once_Dodo_Box_BuildEnter sync.Once
func Get_Dodo_Box_BuildEnter() gopurs_runtime.Value {
	once_Dodo_Box_BuildEnter.Do(func() {
		cache_Dodo_Box_BuildEnter = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3502127521, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value]{1, value0, value1, value2}))}
})
})
})
	})
	return cache_Dodo_Box_BuildEnter
}

var cache_Dodo_Box_BuildLeave gopurs_runtime.Value
var once_Dodo_Box_BuildLeave sync.Once
func Get_Dodo_Box_BuildLeave() gopurs_runtime.Value {
	once_Dodo_Box_BuildLeave.Do(func() {
		cache_Dodo_Box_BuildLeave = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1936313106, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildLeave[gopurs_runtime.Value]{1, value0}))}
})
	})
	return cache_Dodo_Box_BuildLeave
}

var cache_Dodo_Box_BuildVAppR gopurs_runtime.Value
var once_Dodo_Box_BuildVAppR sync.Once
func Get_Dodo_Box_BuildVAppR() gopurs_runtime.Value {
	once_Dodo_Box_BuildVAppR.Do(func() {
		cache_Dodo_Box_BuildVAppR = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4191668684, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildVAppR[gopurs_runtime.Value]{1, value0.IntVal, value1, value2}))}
})
})
})
	})
	return cache_Dodo_Box_BuildVAppR
}

var cache_Dodo_Box_BuildHAppR gopurs_runtime.Value
var once_Dodo_Box_BuildHAppR sync.Once
func Get_Dodo_Box_BuildHAppR() gopurs_runtime.Value {
	once_Dodo_Box_BuildHAppR.Do(func() {
		cache_Dodo_Box_BuildHAppR = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 505650578, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildHAppR[gopurs_runtime.Value]{1, value0.IntVal, value1, value2, value3}))}
})
})
})
})
	})
	return cache_Dodo_Box_BuildHAppR
}

var cache_Dodo_Box_BuildHAppH gopurs_runtime.Value
var once_Dodo_Box_BuildHAppH sync.Once
func Get_Dodo_Box_BuildHAppH() gopurs_runtime.Value {
	once_Dodo_Box_BuildHAppH.Do(func() {
		cache_Dodo_Box_BuildHAppH = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3300313672, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildHAppH[gopurs_runtime.Value]{1, value0, value1, value2}))}
})
})
})
	})
	return cache_Dodo_Box_BuildHAppH
}

var cache_Dodo_Box_BuildNil gopurs_runtime.Value
var once_Dodo_Box_BuildNil sync.Once
func Get_Dodo_Box_BuildNil() gopurs_runtime.Value {
	once_Dodo_Box_BuildNil.Do(func() {
		cache_Dodo_Box_BuildNil = gopurs_runtime.Value{Type: 9, IntVal: 3892613058, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Dodo_Box_BuildNil
}

var cache_Dodo_Box_Horizontal gopurs_runtime.Value
var once_Dodo_Box_Horizontal sync.Once
func Get_Dodo_Box_Horizontal() gopurs_runtime.Value {
	once_Dodo_Box_Horizontal.Do(func() {
		cache_Dodo_Box_Horizontal = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_Horizontal(x_0_box)
})
	})
	return cache_Dodo_Box_Horizontal
}

var cache_Dodo_Box_Vertical gopurs_runtime.Value
var once_Dodo_Box_Vertical sync.Once
func Get_Dodo_Box_Vertical() gopurs_runtime.Value {
	once_Dodo_Box_Vertical.Do(func() {
		cache_Dodo_Box_Vertical = gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_Vertical(x_0_box)
})
	})
	return cache_Dodo_Box_Vertical
}

var cache_Dodo_Box_newtypeVertical_ gopurs_runtime.Value
var once_Dodo_Box_newtypeVertical_ sync.Once
func Get_Dodo_Box_newtypeVertical_() gopurs_runtime.Value {
	once_Dodo_Box_newtypeVertical_.Do(func() {
		cache_Dodo_Box_newtypeVertical_ = gopurs_runtime.Value{Type: 9, IntVal: 3322196858, UnsafePtr: unsafe.Pointer((&Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{}
})}))}
	})
	return cache_Dodo_Box_newtypeVertical_
}

var cache_Dodo_Box_newtypeHorizontal_ gopurs_runtime.Value
var once_Dodo_Box_newtypeHorizontal_ sync.Once
func Get_Dodo_Box_newtypeHorizontal_() gopurs_runtime.Value {
	once_Dodo_Box_newtypeHorizontal_.Do(func() {
		cache_Dodo_Box_newtypeHorizontal_ = gopurs_runtime.Value{Type: 9, IntVal: 3322196858, UnsafePtr: unsafe.Pointer((&Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{}
})}))}
	})
	return cache_Dodo_Box_newtypeHorizontal_
}

var cache_Dodo_Box_functorDocBox gopurs_runtime.Value
var once_Dodo_Box_functorDocBox sync.Once
func Get_Dodo_Box_functorDocBox() gopurs_runtime.Value {
	once_Dodo_Box_functorDocBox.Do(func() {
		cache_Dodo_Box_functorDocBox = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (m_1.Type == 9 && m_1.IntVal == 2997721177) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 2997721177, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocLine[gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Dodo_Internal_functorDoc()).V0, f_0, (*Constructor_Dodo_Box_DocLine[gopurs_runtime.Value])(m_1.UnsafePtr).V0), (*Constructor_Dodo_Box_DocLine[gopurs_runtime.Value])(m_1.UnsafePtr).V1}))}
goto end_branch_0
} else {

}
}
{
if (m_1.Type == 9 && m_1.IntVal == 1943620448) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1943620448, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Dodo_Box_functorDocBox()).V0, f_0, (*Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value])(m_1.UnsafePtr).V0), gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Dodo_Box_functorDocBox()).V0, f_0, (*Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value])(m_1.UnsafePtr).V1), (*Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value])(m_1.UnsafePtr).V2}))}
goto end_branch_0
} else {

}
}
{
if (m_1.Type == 9 && m_1.IntVal == 1586655294) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1586655294, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value]{1, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Dodo_Box_functorDocBox()).V0, f_0, (*Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value])(m_1.UnsafePtr).V0), gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Dodo_Box_functorDocBox()).V0, f_0, (*Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value])(m_1.UnsafePtr).V1), (*Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value])(m_1.UnsafePtr).V2}))}
goto end_branch_0
} else {

}
}
{
if (m_1.Type == 9 && m_1.IntVal == 609311002) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(m_1.UnsafePtr).V0, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(m_1.UnsafePtr).V1, gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Dodo_Box_functorDocBox()).V0, f_0, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(m_1.UnsafePtr).V2)}))}
goto end_branch_0
} else {

}
}
{
if (m_1.Type == 9 && m_1.IntVal == 637548866) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 637548866, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocPad[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_DocPad[gopurs_runtime.Value])(m_1.UnsafePtr).V0}))}
goto end_branch_0
} else {

}
}
{
if (m_1.Type == 9 && m_1.IntVal == 1839905666) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
})}))}
	})
	return cache_Dodo_Box_functorDocBox
}

var cache_Dodo_Box_functorHorizontal gopurs_runtime.Value
var once_Dodo_Box_functorHorizontal sync.Once
func Get_Dodo_Box_functorHorizontal() gopurs_runtime.Value {
	once_Dodo_Box_functorHorizontal.Do(func() {
		cache_Dodo_Box_functorHorizontal = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Dodo_Box_functorDocBox()))}
	})
	return cache_Dodo_Box_functorHorizontal
}

var cache_Dodo_Box_functorVertical gopurs_runtime.Value
var once_Dodo_Box_functorVertical sync.Once
func Get_Dodo_Box_functorVertical() gopurs_runtime.Value {
	once_Dodo_Box_functorVertical.Do(func() {
		cache_Dodo_Box_functorVertical = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Dodo_Box_functorDocBox()))}
	})
	return cache_Dodo_Box_functorVertical
}

var cache_Dodo_Box_eqAlign gopurs_runtime.Value
var once_Dodo_Box_eqAlign sync.Once
func Get_Dodo_Box_eqAlign() gopurs_runtime.Value {
	once_Dodo_Box_eqAlign.Do(func() {
		cache_Dodo_Box_eqAlign = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Box_3768443459_3790796878((&Constructor_Data_Eq_Eq[uint32]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t7 gopurs_runtime.Value
{
var __t_tag_3 uint32 = uint32(x_0.IntVal)
_ = __t_tag_3
if (uint32(__t_tag_3) == 2924596575) {
var __t_tag_4 uint32 = uint32(y_1.IntVal)
_ = __t_tag_4
__t7 = gopurs_runtime.Bool((uint32(__t_tag_4) == 2924596575))
goto end_branch_7
} else {

}
}
{
var __t_tag_5 uint32 = uint32(x_0.IntVal)
_ = __t_tag_5
if (uint32(__t_tag_5) == 1668450770) {
var __t_tag_6 uint32 = uint32(y_1.IntVal)
_ = __t_tag_6
__t7 = gopurs_runtime.Bool((uint32(__t_tag_6) == 1668450770))
goto end_branch_7
} else {

}
}
{
var __t_tag_0 uint32 = uint32(x_0.IntVal)
_ = __t_tag_0
var __t_and_2 bool = false
if (uint32(__t_tag_0) == 3363984720) {
var __t_tag_1 uint32 = uint32(y_1.IntVal)
_ = __t_tag_1
__t_and_2 = (uint32(__t_tag_1) == 3363984720)
} else {

}
__t7 = gopurs_runtime.Bool(__t_and_2)
}
end_branch_7:
return __t7
})})))}
	})
	return cache_Dodo_Box_eqAlign
}

var cache_Dodo_Box_vpadding gopurs_runtime.Value
var once_Dodo_Box_vpadding sync.Once
func Get_Dodo_Box_vpadding() gopurs_runtime.Value {
	once_Dodo_Box_vpadding.Do(func() {
		cache_Dodo_Box_vpadding = gopurs_runtime.Func(func(height_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_vpadding(height_0_box.IntVal)
})
	})
	return cache_Dodo_Box_vpadding
}

var cache_Dodo_Box_valignOf gopurs_runtime.Value
var once_Dodo_Box_valignOf sync.Once
func Get_Dodo_Box_valignOf() gopurs_runtime.Value {
	once_Dodo_Box_valignOf.Do(func() {
		cache_Dodo_Box_valignOf = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: int64(Call_Dodo_Box_valignOf(v_0_box)), UnsafePtr: nil}
})
	})
	return cache_Dodo_Box_valignOf
}

var cache_Dodo_Box_valign gopurs_runtime.Value
var once_Dodo_Box_valign sync.Once
func Get_Dodo_Box_valign() gopurs_runtime.Value {
	once_Dodo_Box_valign.Do(func() {
		cache_Dodo_Box_valign = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_valign(uint32(a_0_box.IntVal), v_1_box)
})
	})
	return cache_Dodo_Box_valign
}

var cache_Dodo_Box_sizeOf gopurs_runtime.Value
var once_Dodo_Box_sizeOf sync.Once
func Get_Dodo_Box_sizeOf() gopurs_runtime.Value {
	once_Dodo_Box_sizeOf.Do(func() {
		cache_Dodo_Box_sizeOf = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := Call_Dodo_Box_sizeOf(v_0_box)
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446f646f5f426f78_1, gopurs_runtime.Int(orig.height), gopurs_runtime.Int(orig.width))
				}()
})
	})
	return cache_Dodo_Box_sizeOf
}

var cache_Dodo_Box_vappend gopurs_runtime.Value
var once_Dodo_Box_vappend sync.Once
func Get_Dodo_Box_vappend() gopurs_runtime.Value {
	once_Dodo_Box_vappend.Do(func() {
		cache_Dodo_Box_vappend = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_vappend(v_0_box, v1_1_box)
})
	})
	return cache_Dodo_Box_vappend
}

var cache_Dodo_Box_vertical gopurs_runtime.Value
var once_Dodo_Box_vertical sync.Once
func Get_Dodo_Box_vertical() gopurs_runtime.Value {
	once_Dodo_Box_vertical.Do(func() {
		cache_Dodo_Box_vertical = gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_vertical(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
})
	})
	return cache_Dodo_Box_vertical
}

var cache_Dodo_Box_semigroupVertical gopurs_runtime.Value
var once_Dodo_Box_semigroupVertical sync.Once
func Get_Dodo_Box_semigroupVertical() gopurs_runtime.Value {
	once_Dodo_Box_semigroupVertical.Do(func() {
		cache_Dodo_Box_semigroupVertical = gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer((&Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]{1, Get_Dodo_Box_vappend()}))}
	})
	return cache_Dodo_Box_semigroupVertical
}

var cache_Dodo_Box_monoidVertical gopurs_runtime.Value
var once_Dodo_Box_monoidVertical sync.Once
func Get_Dodo_Box_monoidVertical() gopurs_runtime.Value {
	once_Dodo_Box_monoidVertical.Do(func() {
		cache_Dodo_Box_monoidVertical = gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer((&Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Dodo_Box_semigroupVertical()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Dodo_Box_semigroupVertical()
}), gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)}}))}
	})
	return cache_Dodo_Box_monoidVertical
}

var cache_Dodo_Box_power2 gopurs_runtime.Value
var once_Dodo_Box_power2 sync.Once
func Get_Dodo_Box_power2() gopurs_runtime.Value {
	once_Dodo_Box_power2.Do(func() {
		cache_Dodo_Box_power2 = Call_Data_Monoid_power(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Dodo_Box_monoidVertical()))
	})
	return cache_Dodo_Box_power2
}

var cache_Dodo_Box_resume gopurs_runtime.Value
var once_Dodo_Box_resume sync.Once
func Get_Dodo_Box_resume() gopurs_runtime.Value {
	once_Dodo_Box_resume.Do(func() {
		cache_Dodo_Box_resume = func() gopurs_runtime.Value {
var Call_local_Dodo_Box_go__go_0_0_0 func(gopurs_runtime.Value, gopurs_runtime.Value) *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] = func(cmd_1_loop gopurs_runtime.Value, stack_2_loop gopurs_runtime.Value) *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] {
go__go_0_0_0:
for {
if false { continue go__go_0_0_0 }
var cmd_1 gopurs_runtime.Value = cmd_1_loop
_ = cmd_1
var stack_2 gopurs_runtime.Value = stack_2_loop
_ = stack_2
var __t12 *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]
{
if (cmd_1.Type == 9 && cmd_1.IntVal == 3941867374) {
var __t6 *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]
{
var __t_tag_1 gopurs_runtime.Value = (*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0
_ = __t_tag_1
if (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 2025093608) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 559587517, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeLeave[gopurs_runtime.Value]{1, (*Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}])(nil)}))}
stack_2_loop = stack_2
continue go__go_0_0_0
__t6 = func() *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] { panic("unreachable") }()
goto end_branch_6
} else {

}
}
{
var __t_tag_2 gopurs_runtime.Value = (*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0
_ = __t_tag_2
if (__t_tag_2.Type == 9 && __t_tag_2.IntVal == 769843814) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 559587517, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeLeave[gopurs_runtime.Value]{1, (&Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]{1, struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}{gopurs_runtime.Value{Type: 9, IntVal: 1780894361, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_LineDoc[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_StpLine[gopurs_runtime.Value])((*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V0}))}, (*Constructor_Dodo_Box_StpLine[gopurs_runtime.Value])((*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V1}})}))}
stack_2_loop = stack_2
continue go__go_0_0_0
__t6 = func() *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] { panic("unreachable") }()
goto end_branch_6
} else {

}
}
{
var __t_tag_3 gopurs_runtime.Value = (*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0
_ = __t_tag_3
if (__t_tag_3.Type == 9 && __t_tag_3.IntVal == 2909555517) {
var __t4 *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]
{
if ((*Constructor_Dodo_Box_StpPad[gopurs_runtime.Value])((*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V1) == (int64(0)) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3941867374, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_StpPad[gopurs_runtime.Value])((*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V2}))}
stack_2_loop = stack_2
continue go__go_0_0_0
__t4 = func() *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] { panic("unreachable") }()
goto end_branch_4
} else {

}
}
{
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 559587517, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeLeave[gopurs_runtime.Value]{1, (&Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]{1, struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}{gopurs_runtime.Value{Type: 9, IntVal: 4008032132, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_LinePad[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_StpPad[gopurs_runtime.Value])((*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V0}))}, gopurs_runtime.Value{Type: 9, IntVal: 2909555517, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_StpPad[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_StpPad[gopurs_runtime.Value])((*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.IntSub((*Constructor_Dodo_Box_StpPad[gopurs_runtime.Value])((*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V1, int64(1)), (*Constructor_Dodo_Box_StpPad[gopurs_runtime.Value])((*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V2}))}}})}))}
stack_2_loop = stack_2
continue go__go_0_0_0
__t4 = func() *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] { panic("unreachable") }()
}
end_branch_4:
__t6 = __t4
goto end_branch_6
} else {

}
}
{
var __t_tag_5 gopurs_runtime.Value = (*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0
_ = __t_tag_5
if (__t_tag_5.Type == 9 && __t_tag_5.IntVal == 3214727975) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3941867374, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_StpHorz[gopurs_runtime.Value])((*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V1}))}
stack_2_loop = gopurs_runtime.Value{Type: 9, IntVal: 534140059, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeHorzR[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_StpHorz[gopurs_runtime.Value])((*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Dodo_Box_StpHorz[gopurs_runtime.Value])((*Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V2, stack_2}))}
continue go__go_0_0_0
__t6 = func() *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] { panic("unreachable") }()
goto end_branch_6
} else {

}
}
{
__t6 = func() *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] { panic("Failed pattern match") }()
}
end_branch_6:
__t12 = __t6
goto end_branch_12
} else {

}
}
{
if (cmd_1.Type == 9 && cmd_1.IntVal == 559587517) {
var __t11 *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]
{
if (stack_2.Type == 9 && stack_2.IntVal == 534140059) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3941867374, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_ResumeHorzR[gopurs_runtime.Value])(stack_2.UnsafePtr).V0}))}
stack_2_loop = gopurs_runtime.Value{Type: 9, IntVal: 447282433, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeHorzH[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_ResumeLeave[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0, (*Constructor_Dodo_Box_ResumeHorzR[gopurs_runtime.Value])(stack_2.UnsafePtr).V1, (*Constructor_Dodo_Box_ResumeHorzR[gopurs_runtime.Value])(stack_2.UnsafePtr).V2}))}
continue go__go_0_0_0
__t11 = func() *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] { panic("unreachable") }()
goto end_branch_11
} else {

}
}
{
if (stack_2.Type == 9 && stack_2.IntVal == 447282433) {
var __t10 *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]
{
var __t_tag_7 *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] = (*Constructor_Dodo_Box_ResumeLeave[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0
_ = __t_tag_7
var __t_and_9 bool = false
if (__t_tag_7 != nil) {
var __t_tag_8 *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] = (*Constructor_Dodo_Box_ResumeHorzH[gopurs_runtime.Value])(stack_2.UnsafePtr).V0
_ = __t_tag_8
__t_and_9 = (__t_tag_8 != nil)
} else {

}
if __t_and_9 {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 559587517, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeLeave[gopurs_runtime.Value]{1, (&Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]{1, struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}{gopurs_runtime.Value{Type: 9, IntVal: 2914016991, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_LineAppend[gopurs_runtime.Value]{1, ((*Constructor_Dodo_Box_ResumeLeave[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0).V0.line, ((*Constructor_Dodo_Box_ResumeHorzH[gopurs_runtime.Value])(stack_2.UnsafePtr).V0).V0.line}))}, gopurs_runtime.Value{Type: 9, IntVal: 3214727975, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_StpHorz[gopurs_runtime.Value]{1, ((*Constructor_Dodo_Box_ResumeLeave[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0).V0.next, ((*Constructor_Dodo_Box_ResumeHorzH[gopurs_runtime.Value])(stack_2.UnsafePtr).V0).V0.next, (*Constructor_Dodo_Box_ResumeHorzH[gopurs_runtime.Value])(stack_2.UnsafePtr).V1}))}}})}))}
stack_2_loop = (*Constructor_Dodo_Box_ResumeHorzH[gopurs_runtime.Value])(stack_2.UnsafePtr).V2
continue go__go_0_0_0
__t10 = func() *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] { panic("unreachable") }()
goto end_branch_10
} else {

}
}
{
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3941867374, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_ResumeEnter[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_ResumeHorzH[gopurs_runtime.Value])(stack_2.UnsafePtr).V1}))}
stack_2_loop = (*Constructor_Dodo_Box_ResumeHorzH[gopurs_runtime.Value])(stack_2.UnsafePtr).V2
continue go__go_0_0_0
__t10 = func() *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] { panic("unreachable") }()
}
end_branch_10:
__t11 = __t10
goto end_branch_11
} else {

}
}
{
if (stack_2.Type == 9 && stack_2.IntVal == 2669206765) {
__t11 = (*Constructor_Dodo_Box_ResumeLeave[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0
goto end_branch_11
} else {

}
}
{
__t11 = func() *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] { panic("Failed pattern match") }()
}
end_branch_11:
__t12 = __t11
goto end_branch_12
} else {

}
}
{
__t12 = func() *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] { panic("Failed pattern match") }()
}
end_branch_12:
return __t12
}
}
_ = Call_local_Dodo_Box_go__go_0_0_0
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Func(func(a_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Dodo_Box_2755284572_3094389156(Call_local_Dodo_Box_go__go_0_0_0(a_1, gopurs_runtime.Value{Type: 9, IntVal: 2669206765, UnsafePtr: unsafe.Pointer(nil)})))}
}), Get_Dodo_Box_ResumeEnter())
}()
	})
	return cache_Dodo_Box_resume
}

var cache_Dodo_Box_padWithAlign gopurs_runtime.Value
var once_Dodo_Box_padWithAlign sync.Once
func Get_Dodo_Box_padWithAlign() gopurs_runtime.Value {
	once_Dodo_Box_padWithAlign.Do(func() {
		cache_Dodo_Box_padWithAlign = gopurs_runtime.Func5(func(appendFn_0_box gopurs_runtime.Value, paddingFn_1_box gopurs_runtime.Value, padWidth_2_box gopurs_runtime.Value, doc_3_box gopurs_runtime.Value, v_4_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_padWithAlign(appendFn_0_box, paddingFn_1_box, padWidth_2_box.IntVal, doc_3_box, uint32(v_4_box.IntVal))
})
	})
	return cache_Dodo_Box_padWithAlign
}

var cache_Dodo_Box_isEmpty gopurs_runtime.Value
var once_Dodo_Box_isEmpty sync.Once
func Get_Dodo_Box_isEmpty() gopurs_runtime.Value {
	once_Dodo_Box_isEmpty.Do(func() {
		cache_Dodo_Box_isEmpty = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Dodo_Box_isEmpty(v_0_box))
})
	})
	return cache_Dodo_Box_isEmpty
}

var cache_Dodo_Box_hpadding gopurs_runtime.Value
var once_Dodo_Box_hpadding sync.Once
func Get_Dodo_Box_hpadding() gopurs_runtime.Value {
	once_Dodo_Box_hpadding.Do(func() {
		cache_Dodo_Box_hpadding = gopurs_runtime.Func(func(width_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_hpadding(width_0_box.IntVal)
})
	})
	return cache_Dodo_Box_hpadding
}

var cache_Dodo_Box_happend gopurs_runtime.Value
var once_Dodo_Box_happend sync.Once
func Get_Dodo_Box_happend() gopurs_runtime.Value {
	once_Dodo_Box_happend.Do(func() {
		cache_Dodo_Box_happend = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_happend(v_0_box, v1_1_box)
})
	})
	return cache_Dodo_Box_happend
}

var cache_Dodo_Box_horizontal gopurs_runtime.Value
var once_Dodo_Box_horizontal sync.Once
func Get_Dodo_Box_horizontal() gopurs_runtime.Value {
	once_Dodo_Box_horizontal.Do(func() {
		cache_Dodo_Box_horizontal = gopurs_runtime.Func(func(dictFoldable_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_horizontal(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box))
})
	})
	return cache_Dodo_Box_horizontal
}

var cache_Dodo_Box_horizontalWithAlign gopurs_runtime.Value
var once_Dodo_Box_horizontalWithAlign sync.Once
func Get_Dodo_Box_horizontalWithAlign() gopurs_runtime.Value {
	once_Dodo_Box_horizontalWithAlign.Do(func() {
		cache_Dodo_Box_horizontalWithAlign = gopurs_runtime.Func2(func(dictFoldable_0_box gopurs_runtime.Value, align_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_horizontalWithAlign(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box), uint32(align_1_box.IntVal))
})
	})
	return cache_Dodo_Box_horizontalWithAlign
}

var cache_Dodo_Box_semigroupHorizontal gopurs_runtime.Value
var once_Dodo_Box_semigroupHorizontal sync.Once
func Get_Dodo_Box_semigroupHorizontal() gopurs_runtime.Value {
	once_Dodo_Box_semigroupHorizontal.Do(func() {
		cache_Dodo_Box_semigroupHorizontal = gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer((&Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]{1, Get_Dodo_Box_happend()}))}
	})
	return cache_Dodo_Box_semigroupHorizontal
}

var cache_Dodo_Box_monoidHorizontal gopurs_runtime.Value
var once_Dodo_Box_monoidHorizontal sync.Once
func Get_Dodo_Box_monoidHorizontal() gopurs_runtime.Value {
	once_Dodo_Box_monoidHorizontal.Do(func() {
		cache_Dodo_Box_monoidHorizontal = gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer((&Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Dodo_Box_semigroupHorizontal()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Dodo_Box_semigroupHorizontal()
}), gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)}}))}
	})
	return cache_Dodo_Box_monoidHorizontal
}

var cache_Dodo_Box_halignOf gopurs_runtime.Value
var once_Dodo_Box_halignOf sync.Once
func Get_Dodo_Box_halignOf() gopurs_runtime.Value {
	once_Dodo_Box_halignOf.Do(func() {
		cache_Dodo_Box_halignOf = gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: int64(Call_Dodo_Box_halignOf(v_0_box)), UnsafePtr: nil}
})
	})
	return cache_Dodo_Box_halignOf
}

var cache_Dodo_Box_halign gopurs_runtime.Value
var once_Dodo_Box_halign sync.Once
func Get_Dodo_Box_halign() gopurs_runtime.Value {
	once_Dodo_Box_halign.Do(func() {
		cache_Dodo_Box_halign = gopurs_runtime.Func2(func(b_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_halign(uint32(b_0_box.IntVal), v_1_box)
})
	})
	return cache_Dodo_Box_halign
}

var cache_Dodo_Box_resize gopurs_runtime.Value
var once_Dodo_Box_resize sync.Once
func Get_Dodo_Box_resize() gopurs_runtime.Value {
	once_Dodo_Box_resize.Do(func() {
		cache_Dodo_Box_resize = gopurs_runtime.Func2(func(newSize_0_box gopurs_runtime.Value, box_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_resize(func() struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
} {
					orig := newSize_0_box
					_ = orig
					clone := struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "height" && recordProjection_keys.K1 == "width" {
clone.height = recordProjection_value0
clone.width = recordProjection_value1
return clone
}
}
					clone.height = gopurs_runtime.RecordGet(orig, "height").IntVal
					clone.width = gopurs_runtime.RecordGet(orig, "width").IntVal
					return clone
				}(), box_1_box)
})
	})
	return cache_Dodo_Box_resize
}

var cache_Dodo_Box_verticalWithAlign gopurs_runtime.Value
var once_Dodo_Box_verticalWithAlign sync.Once
func Get_Dodo_Box_verticalWithAlign() gopurs_runtime.Value {
	once_Dodo_Box_verticalWithAlign.Do(func() {
		cache_Dodo_Box_verticalWithAlign = gopurs_runtime.Func2(func(dictFoldable_0_box gopurs_runtime.Value, align_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_verticalWithAlign(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box), uint32(align_1_box.IntVal))
})
	})
	return cache_Dodo_Box_verticalWithAlign
}

var cache_Dodo_Box_formatLine gopurs_runtime.Value
var once_Dodo_Box_formatLine sync.Once
func Get_Dodo_Box_formatLine() gopurs_runtime.Value {
	once_Dodo_Box_formatLine.Do(func() {
		cache_Dodo_Box_formatLine = func() gopurs_runtime.Value {
var Call_local_Dodo_Box_go__go_0_0_3 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value = func(acc_1_loop gopurs_runtime.Value, v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
go__go_0_0_3:
for {
if false { continue go__go_0_0_3 }
var acc_1 gopurs_runtime.Value = acc_1_loop
_ = acc_1
var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
_ = v_2
var __t13 gopurs_runtime.Value
{
if (v_2 == nil) {
__t13 = acc_1
goto end_branch_13
} else {

}
}
{
if (v_2 != nil) {
var __t12 gopurs_runtime.Value
{
var __t_tag_1 gopurs_runtime.Value = (v_2).V0
_ = __t_tag_1
if (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 4008032132) {
var __t5 gopurs_runtime.Value
{
if (acc_1.Type == 9 && acc_1.IntVal == 595440952) {
acc_1_loop = acc_1
v_2_loop = (v_2).V1
continue go__go_0_0_3
__t5 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_5
} else {

}
}
{
// TAST (Let): __local_var_3_2 shape=App(Var) bindingType=Any
__local_var_3_2 := gopurs_runtime.Apply2(Call_Data_Monoid_power(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Dodo_Internal_monoidDoc())), Get_Dodo_space(), gopurs_runtime.Int((*Constructor_Dodo_Box_LinePad[gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0))
_ = __local_var_3_2
var __t4 gopurs_runtime.Value
{
if (__local_var_3_2.Type == 9 && __local_var_3_2.IntVal == 595440952) {
__t4 = acc_1
goto end_branch_4
} else {

}
}
{
if (acc_1.Type == 9 && acc_1.IntVal == 595440952) {
__t4 = __local_var_3_2
goto end_branch_4
} else {

}
}
{
var __t3 gopurs_runtime.Value
{
if ((__local_var_3_2.Type == 9 && __local_var_3_2.IntVal == 3431609008)) && ((acc_1.Type == 9 && acc_1.IntVal == 3431609008)) {
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(__local_var_3_2.UnsafePtr).V0, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(acc_1.UnsafePtr).V0), gopurs_runtime.ConcatString((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(__local_var_3_2.UnsafePtr).V1, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(acc_1.UnsafePtr).V1)}))}
goto end_branch_3
} else {

}
}
{
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, __local_var_3_2, acc_1}))}
}
end_branch_3:
__t4 = __t3
}
end_branch_4:
acc_1_loop = __t4
v_2_loop = (v_2).V1
continue go__go_0_0_3
__t5 = func() gopurs_runtime.Value { panic("unreachable") }()
}
end_branch_5:
__t12 = __t5
goto end_branch_12
} else {

}
}
{
var __t_tag_6 gopurs_runtime.Value = (v_2).V0
_ = __t_tag_6
if (__t_tag_6.Type == 9 && __t_tag_6.IntVal == 1780894361) {
var __t10 gopurs_runtime.Value
{
var __t_tag_9 gopurs_runtime.Value = (*Constructor_Dodo_Box_LineDoc[gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0
_ = __t_tag_9
if (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 595440952) {
__t10 = acc_1
goto end_branch_10
} else {

}
}
{
if (acc_1.Type == 9 && acc_1.IntVal == 595440952) {
__t10 = (*Constructor_Dodo_Box_LineDoc[gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0
goto end_branch_10
} else {

}
}
{
var __t8 gopurs_runtime.Value
{
var __t_tag_7 gopurs_runtime.Value = (*Constructor_Dodo_Box_LineDoc[gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0
_ = __t_tag_7
if ((__t_tag_7.Type == 9 && __t_tag_7.IntVal == 3431609008)) && ((acc_1.Type == 9 && acc_1.IntVal == 3431609008)) {
__t8 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])((*Constructor_Dodo_Box_LineDoc[gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(acc_1.UnsafePtr).V0), gopurs_runtime.ConcatString((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])((*Constructor_Dodo_Box_LineDoc[gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(acc_1.UnsafePtr).V1)}))}
goto end_branch_8
} else {

}
}
{
__t8 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_LineDoc[gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0, acc_1}))}
}
end_branch_8:
__t10 = __t8
}
end_branch_10:
acc_1_loop = __t10
v_2_loop = (v_2).V1
continue go__go_0_0_3
__t12 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_12
} else {

}
}
{
var __t_tag_11 gopurs_runtime.Value = (v_2).V0
_ = __t_tag_11
if (__t_tag_11.Type == 9 && __t_tag_11.IntVal == 2914016991) {
acc_1_loop = acc_1
v_2_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_LineAppend[gopurs_runtime.Value])((v_2).V0.UnsafePtr).V1, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_LineAppend[gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0, (v_2).V1})})
continue go__go_0_0_3
__t12 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_12
} else {

}
}
{
__t12 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_12:
__t13 = __t12
goto end_branch_13
} else {

}
}
{
__t13 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_13:
return __t13
}
}
_ = Call_local_Dodo_Box_go__go_0_0_3
var go__go_0_0_3 func(acc_1_loop_val gopurs_runtime.Value) gopurs_runtime.Value
_ = go__go_0_0_3
go__go_0_0_3 = func(acc_1_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return Call_local_Dodo_Box_go__go_0_0_3(acc_1_loop_val, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_2_loop_val))
})
}
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), go__go_0_0_3(gopurs_runtime.Value{Type: 9, IntVal: 595440952, UnsafePtr: unsafe.Pointer(nil)}), Get_Data_List_singleton())
}()
	})
	return cache_Dodo_Box_formatLine
}

var cache_Dodo_Box_fill gopurs_runtime.Value
var once_Dodo_Box_fill sync.Once
func Get_Dodo_Box_fill() gopurs_runtime.Value {
	once_Dodo_Box_fill.Do(func() {
		cache_Dodo_Box_fill = gopurs_runtime.Func2(func(ch_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Dodo_Box_fill(ch_0_box, func() struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
} {
					orig := v_1_box
					_ = orig
					clone := struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "height" && recordProjection_keys.K1 == "width" {
clone.height = recordProjection_value0
clone.width = recordProjection_value1
return clone
}
}
					clone.height = gopurs_runtime.RecordGet(orig, "height").IntVal
					clone.width = gopurs_runtime.RecordGet(orig, "width").IntVal
					return clone
				}())
})
	})
	return cache_Dodo_Box_fill
}

var cache_Dodo_Box_empty gopurs_runtime.Value
var once_Dodo_Box_empty sync.Once
func Get_Dodo_Box_empty() gopurs_runtime.Value {
	once_Dodo_Box_empty.Do(func() {
		cache_Dodo_Box_empty = gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Dodo_Box_empty
}

var cache_Dodo_Box_docBox gopurs_runtime.Value
var once_Dodo_Box_docBox sync.Once
func Get_Dodo_Box_docBox() gopurs_runtime.Value {
	once_Dodo_Box_docBox.Do(func() {
		cache_Dodo_Box_docBox = func() gopurs_runtime.Value {
var Call_local_Dodo_Box_go__go_0_0_4 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value = func(b_1_loop gopurs_runtime.Value, v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
go__go_0_0_4:
for {
if false { continue go__go_0_0_4 }
var b_1 gopurs_runtime.Value = b_1_loop
_ = b_1
var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
_ = v_2
var __t8 gopurs_runtime.Value
{
if (v_2 == nil) {
__t8 = b_1
goto end_branch_8
} else {

}
}
{
if (v_2 != nil) {
var __t7 gopurs_runtime.Value
{
var __t_tag_1 gopurs_runtime.Value = (v_2).V0
_ = __t_tag_1
if (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 3711209382) {
__t7 = gopurs_runtime.Apply2(Get_Dodo_annotate(), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0, b_1)
goto end_branch_7
} else {

}
}
{
var __t_tag_2 gopurs_runtime.Value = (v_2).V0
_ = __t_tag_2
if (__t_tag_2.Type == 9 && __t_tag_2.IntVal == 2465973597) {
var __t6 gopurs_runtime.Value
{
var __t_tag_5 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0
_ = __t_tag_5
if (__t_tag_5.Type == 9 && __t_tag_5.IntVal == 595440952) {
__t6 = b_1
goto end_branch_6
} else {

}
}
{
if (b_1.Type == 9 && b_1.IntVal == 595440952) {
__t6 = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0
goto end_branch_6
} else {

}
}
{
var __t4 gopurs_runtime.Value
{
var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0
_ = __t_tag_3
if ((__t_tag_3.Type == 9 && __t_tag_3.IntVal == 3431609008)) && ((b_1.Type == 9 && b_1.IntVal == 3431609008)) {
__t4 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(b_1.UnsafePtr).V0), gopurs_runtime.ConcatString((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(b_1.UnsafePtr).V1)}))}
goto end_branch_4
} else {

}
}
{
__t4 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((v_2).V0.UnsafePtr).V0, b_1}))}
}
end_branch_4:
__t6 = __t4
}
end_branch_6:
__t7 = __t6
goto end_branch_7
} else {

}
}
{
__t7 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_7:
b_1_loop = __t7
v_2_loop = (v_2).V1
continue go__go_0_0_4
__t8 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_8
} else {

}
}
{
__t8 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_8:
return __t8
}
}
_ = Call_local_Dodo_Box_go__go_0_0_4
var go__go_0_0_4 func(b_1_loop_val gopurs_runtime.Value) gopurs_runtime.Value
_ = go__go_0_0_4
go__go_0_0_4 = func(b_1_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(v_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
return Call_local_Dodo_Box_go__go_0_0_4(b_1_loop_val, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_2_loop_val))
})
}
// TAST (Let): stkToDoc_1_9 shape=App(Other) bindingType=(Func [(ADT ["Data","List","Types","List"] [(ADT ["Data","Either","Either"] [(TypeVar a$scope133), (ADT ["Dodo","Internal","Doc"] [(TypeVar a$scope133)])])])] (ADT ["Dodo","Internal","Doc"] [(TypeVar a$scope133)]))
stkToDoc_1_9 := go__go_0_0_4(gopurs_runtime.Value{Type: 9, IntVal: 595440952, UnsafePtr: unsafe.Pointer(nil)})
_ = stkToDoc_1_9
return func() gopurs_runtime.Value {
				orig := struct{
	emptyBuffer struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
}
	enterAnnotation gopurs_runtime.Value
	flushBuffer gopurs_runtime.Value
	leaveAnnotation gopurs_runtime.Value
	writeBreak gopurs_runtime.Value
	writeIndent gopurs_runtime.Value
	writeText gopurs_runtime.Value
/*gopurs:record-v1:7:0065006d007000740079004200750066006600650072,0065006e0074006500720041006e006e006f0074006100740069006f006e,0066006c007500730068004200750066006600650072,006c00650061007600650041006e006e006f0074006100740069006f006e,007700720069007400650042007200650061006b,007700720069007400650049006e00640065006e0074,007700720069007400650054006500780074*/
}{struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
}{gopurs_runtime.Value{Type: 9, IntVal: 595440952, UnsafePtr: unsafe.Pointer(nil)}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), int64(0), gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)}}, gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(ann_2 gopurs_runtime.Value, v_3 gopurs_runtime.Value, v1_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.RecordUpdate1(v1_4, "currentLine", gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, ann_2}))}, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(v1_4, "currentLine"))}))})
}), func(ann_2 gopurs_runtime.Value, v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_4 struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
}) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				orig := func() struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
} {
clone := v1_4
clone.currentLine = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, ann_2}))}, v1_4.currentLine})
return clone
}()
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f426f78_0, orig.currentIndent, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.currentLine)}, gopurs_runtime.Int(orig.currentWidth), orig.lines)
				}()
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t18 gopurs_runtime.Value
{
var __t_tag_15 gopurs_runtime.Value = gopurs_runtime.RecordGet(v_2, "lines")
_ = __t_tag_15
var __t_and_17 bool = false
if (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 1839905666) {
var __t_tag_16 gopurs_runtime.Value = gopurs_runtime.RecordGet(v_2, "currentLine")
_ = __t_tag_16
__t_and_17 = (__t_tag_16.Type == 9 && __t_tag_16.IntVal == 1358893437 && __t_tag_16.UnsafePtr == nil)
} else {

}
if __t_and_17 {
__t18 = gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_18
} else {

}
}
{
// TAST (Let): __local_var_3_10 shape=App(Other) bindingType=(ADT ["Dodo","Internal","Doc"] [(TypeVar a$scope133)])
__local_var_3_10 := gopurs_runtime.Apply(stkToDoc_1_9, gopurs_runtime.RecordGet(v_2, "currentLine"))
_ = __local_var_3_10
var __t14 gopurs_runtime.Value
{
var __t_tag_13 gopurs_runtime.Value = gopurs_runtime.RecordGet(v_2, "currentIndent")
_ = __t_tag_13
if (__t_tag_13.Type == 9 && __t_tag_13.IntVal == 595440952) {
__t14 = __local_var_3_10
goto end_branch_14
} else {

}
}
{
if (__local_var_3_10.Type == 9 && __local_var_3_10.IntVal == 595440952) {
__t14 = gopurs_runtime.RecordGet(v_2, "currentIndent")
goto end_branch_14
} else {

}
}
{
var __t12 gopurs_runtime.Value
{
var __t_tag_11 gopurs_runtime.Value = gopurs_runtime.RecordGet(v_2, "currentIndent")
_ = __t_tag_11
if ((__t_tag_11.Type == 9 && __t_tag_11.IntVal == 3431609008)) && ((__local_var_3_10.Type == 9 && __local_var_3_10.IntVal == 3431609008)) {
__t12 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_2, "currentIndent").UnsafePtr).V0, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(__local_var_3_10.UnsafePtr).V0), gopurs_runtime.ConcatString((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_2, "currentIndent").UnsafePtr).V1, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(__local_var_3_10.UnsafePtr).V1)}))}
goto end_branch_12
} else {

}
}
{
__t12 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, gopurs_runtime.RecordGet(v_2, "currentIndent"), __local_var_3_10}))}
}
end_branch_12:
__t14 = __t12
}
end_branch_14:
__t18 = Call_Dodo_Box_vappend(gopurs_runtime.RecordGet(v_2, "lines"), gopurs_runtime.Value{Type: 9, IntVal: 2997721177, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocLine[gopurs_runtime.Value]{1, __t14, gopurs_runtime.RecordGet(v_2, "currentWidth").IntVal}))})
}
end_branch_18:
return __t18
}), func(v_2 struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
}) gopurs_runtime.Value {
var __t27 gopurs_runtime.Value
{
var __t_tag_24 gopurs_runtime.Value = v_2.lines
_ = __t_tag_24
var __t_and_26 bool = false
if (__t_tag_24.Type == 9 && __t_tag_24.IntVal == 1839905666) {
var __t_tag_25 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2.currentLine
_ = __t_tag_25
__t_and_26 = (__t_tag_25 == nil)
} else {

}
if __t_and_26 {
__t27 = gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_27
} else {

}
}
{
// TAST (Let): __local_var_3_19 shape=App(Other) bindingType=(ADT ["Dodo","Internal","Doc"] [(TypeVar a$scope133)])
__local_var_3_19 := gopurs_runtime.Apply(stkToDoc_1_9, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(v_2.currentLine)})
_ = __local_var_3_19
var __t23 gopurs_runtime.Value
{
var __t_tag_22 gopurs_runtime.Value = v_2.currentIndent
_ = __t_tag_22
if (__t_tag_22.Type == 9 && __t_tag_22.IntVal == 595440952) {
__t23 = __local_var_3_19
goto end_branch_23
} else {

}
}
{
if (__local_var_3_19.Type == 9 && __local_var_3_19.IntVal == 595440952) {
__t23 = v_2.currentIndent
goto end_branch_23
} else {

}
}
{
var __t21 gopurs_runtime.Value
{
var __t_tag_20 gopurs_runtime.Value = v_2.currentIndent
_ = __t_tag_20
if ((__t_tag_20.Type == 9 && __t_tag_20.IntVal == 3431609008)) && ((__local_var_3_19.Type == 9 && __local_var_3_19.IntVal == 3431609008)) {
__t21 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(v_2.currentIndent.UnsafePtr).V0, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(__local_var_3_19.UnsafePtr).V0), gopurs_runtime.ConcatString((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(v_2.currentIndent.UnsafePtr).V1, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(__local_var_3_19.UnsafePtr).V1)}))}
goto end_branch_21
} else {

}
}
{
__t21 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, v_2.currentIndent, __local_var_3_19}))}
}
end_branch_21:
__t23 = __t21
}
end_branch_23:
__t27 = Call_Dodo_Box_vappend(v_2.lines, gopurs_runtime.Value{Type: 9, IntVal: 2997721177, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocLine[gopurs_runtime.Value]{1, __t23, v_2.currentWidth}))})
}
end_branch_27:
return __t27
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(v_2 gopurs_runtime.Value, v1_3 gopurs_runtime.Value, v2_4 gopurs_runtime.Value) gopurs_runtime.Value {
var __t38 gopurs_runtime.Value
{
var __t_tag_28 gopurs_runtime.Value = gopurs_runtime.RecordGet(v2_4, "currentLine")
_ = __t_tag_28
if (__t_tag_28.Type == 9 && __t_tag_28.IntVal == 1358893437 && __t_tag_28.UnsafePtr != nil) {
var __t37 gopurs_runtime.Value
{
var __t_tag_29 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v2_4, "currentLine").UnsafePtr).V1
_ = __t_tag_29
if (__t_tag_29 != nil) {
var __t35 gopurs_runtime.Value
{
var __t_tag_30 gopurs_runtime.Value = ((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v2_4, "currentLine").UnsafePtr).V1).V0
_ = __t_tag_30
if (__t_tag_30.Type == 9 && __t_tag_30.IntVal == 3711209382) {
var __t33 gopurs_runtime.Value
{
var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v2_4, "currentLine").UnsafePtr).V0
_ = __t_tag_31
if (__t_tag_31.Type == 9 && __t_tag_31.IntVal == 2465973597) {
__t33 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(Get_Dodo_annotate(), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v2_4, "currentLine").UnsafePtr).V1).V0.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v2_4, "currentLine").UnsafePtr).V0.UnsafePtr).V0)}))}, ((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v2_4, "currentLine").UnsafePtr).V1).V1}))}
goto end_branch_33
} else {

}
}
{
var __t_tag_32 gopurs_runtime.Value = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v2_4, "currentLine").UnsafePtr).V0
_ = __t_tag_32
if (__t_tag_32.Type == 9 && __t_tag_32.IntVal == 3711209382) {
__t33 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v2_4, "currentLine").UnsafePtr).V1)}
goto end_branch_33
} else {

}
}
{
__t33 = gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("leaveAnnotation: docs and annotations must be interleaved", 57))
}
end_branch_33:
__t35 = __t33
goto end_branch_35
} else {

}
}
{
var __t_tag_34 gopurs_runtime.Value = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v2_4, "currentLine").UnsafePtr).V0
_ = __t_tag_34
if (__t_tag_34.Type == 9 && __t_tag_34.IntVal == 3711209382) {
__t35 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v2_4, "currentLine").UnsafePtr).V1)}
goto end_branch_35
} else {

}
}
{
__t35 = gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("leaveAnnotation: docs and annotations must be interleaved", 57))
}
end_branch_35:
__t37 = __t35
goto end_branch_37
} else {

}
}
{
var __t_tag_36 gopurs_runtime.Value = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v2_4, "currentLine").UnsafePtr).V0
_ = __t_tag_36
if (__t_tag_36.Type == 9 && __t_tag_36.IntVal == 3711209382) {
__t37 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v2_4, "currentLine").UnsafePtr).V1)}
goto end_branch_37
} else {

}
}
{
__t37 = gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("leaveAnnotation: docs and annotations must be interleaved", 57))
}
end_branch_37:
__t38 = __t37
goto end_branch_38
} else {

}
}
{
__t38 = gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("leaveAnnotation: docs and annotations must be interleaved", 57))
}
end_branch_38:
return gopurs_runtime.RecordUpdate1(v2_4, "currentLine", __t38)
}), func(v_2 gopurs_runtime.Value, v1_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_4 struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
}) gopurs_runtime.Value {
var __t49 gopurs_runtime.Value
{
var __t_tag_39 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_4.currentLine
_ = __t_tag_39
if (__t_tag_39 != nil) {
var __t48 gopurs_runtime.Value
{
var __t_tag_40 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (v2_4.currentLine).V1
_ = __t_tag_40
if (__t_tag_40 != nil) {
var __t46 gopurs_runtime.Value
{
var __t_tag_41 gopurs_runtime.Value = ((v2_4.currentLine).V1).V0
_ = __t_tag_41
if (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 3711209382) {
var __t44 gopurs_runtime.Value
{
var __t_tag_42 gopurs_runtime.Value = (v2_4.currentLine).V0
_ = __t_tag_42
if (__t_tag_42.Type == 9 && __t_tag_42.IntVal == 2465973597) {
__t44 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply2(Get_Dodo_annotate(), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(((v2_4.currentLine).V1).V0.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((v2_4.currentLine).V0.UnsafePtr).V0)}))}, ((v2_4.currentLine).V1).V1}))}
goto end_branch_44
} else {

}
}
{
var __t_tag_43 gopurs_runtime.Value = (v2_4.currentLine).V0
_ = __t_tag_43
if (__t_tag_43.Type == 9 && __t_tag_43.IntVal == 3711209382) {
__t44 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((v2_4.currentLine).V1)}
goto end_branch_44
} else {

}
}
{
__t44 = gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("leaveAnnotation: docs and annotations must be interleaved", 57))
}
end_branch_44:
__t46 = __t44
goto end_branch_46
} else {

}
}
{
var __t_tag_45 gopurs_runtime.Value = (v2_4.currentLine).V0
_ = __t_tag_45
if (__t_tag_45.Type == 9 && __t_tag_45.IntVal == 3711209382) {
__t46 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((v2_4.currentLine).V1)}
goto end_branch_46
} else {

}
}
{
__t46 = gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("leaveAnnotation: docs and annotations must be interleaved", 57))
}
end_branch_46:
__t48 = __t46
goto end_branch_48
} else {

}
}
{
var __t_tag_47 gopurs_runtime.Value = (v2_4.currentLine).V0
_ = __t_tag_47
if (__t_tag_47.Type == 9 && __t_tag_47.IntVal == 3711209382) {
__t48 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((v2_4.currentLine).V1)}
goto end_branch_48
} else {

}
}
{
__t48 = gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("leaveAnnotation: docs and annotations must be interleaved", 57))
}
end_branch_48:
__t49 = __t48
goto end_branch_49
} else {

}
}
{
__t49 = gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("leaveAnnotation: docs and annotations must be interleaved", 57))
}
end_branch_49:
return func() gopurs_runtime.Value {
				orig := func() struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
} {
clone := v2_4
clone.currentLine = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__t49)
return clone
}()
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f426f78_0, orig.currentIndent, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.currentLine)}, gopurs_runtime.Int(orig.currentWidth), orig.lines)
				}()
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
var Call_local_Dodo_Box_go__go_3_50_5 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_3_50_5:
for {
if false { continue go__go_3_50_5 }
var v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_4_loop
_ = v_4
var v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_5_loop
_ = v1_5
var __t54 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_5 == nil) {
var Call_local_Dodo_Box_go__go_6_51_6 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_7_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_8_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_6_51_6:
for {
if false { continue go__go_6_51_6 }
var v_7 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_7_loop
_ = v_7
var v1_8 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_8_loop
_ = v1_8
var __t52 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_8 == nil) {
__t52 = v_7
goto end_branch_52
} else {

}
}
{
if (v1_8 != nil) {
v_7_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_8).V0, v_7})
v1_8_loop = (v1_8).V1
continue go__go_6_51_6
__t52 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_52
} else {

}
}
{
__t52 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_52:
return __t52
}
}
_ = Call_local_Dodo_Box_go__go_6_51_6
__t54 = Call_local_Dodo_Box_go__go_6_51_6((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_4)
goto end_branch_54
} else {

}
}
{
if (v1_5 != nil) {
var __t53 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if Call_Data_Either_isLeft((v1_5).V0) {
v_4_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_5).V0, v_4})
v1_5_loop = (v1_5).V1
continue go__go_3_50_5
__t53 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_53
} else {

}
}
{
v_4_loop = v_4
v1_5_loop = (v1_5).V1
continue go__go_3_50_5
__t53 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
}
end_branch_53:
__t54 = __t53
goto end_branch_54
} else {

}
}
{
__t54 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_54:
return __t54
}
}
_ = Call_local_Dodo_Box_go__go_3_50_5
// TAST (Let): __local_var_3_55 shape=App(Other) bindingType=(ADT ["Dodo","Internal","Doc"] [(TypeVar a$scope133)])
__local_var_3_55 := gopurs_runtime.Apply(stkToDoc_1_9, gopurs_runtime.RecordGet(v_2, "currentLine"))
_ = __local_var_3_55
var __t59 gopurs_runtime.Value
{
var __t_tag_58 gopurs_runtime.Value = gopurs_runtime.RecordGet(v_2, "currentIndent")
_ = __t_tag_58
if (__t_tag_58.Type == 9 && __t_tag_58.IntVal == 595440952) {
__t59 = __local_var_3_55
goto end_branch_59
} else {

}
}
{
if (__local_var_3_55.Type == 9 && __local_var_3_55.IntVal == 595440952) {
__t59 = gopurs_runtime.RecordGet(v_2, "currentIndent")
goto end_branch_59
} else {

}
}
{
var __t57 gopurs_runtime.Value
{
var __t_tag_56 gopurs_runtime.Value = gopurs_runtime.RecordGet(v_2, "currentIndent")
_ = __t_tag_56
if ((__t_tag_56.Type == 9 && __t_tag_56.IntVal == 3431609008)) && ((__local_var_3_55.Type == 9 && __local_var_3_55.IntVal == 3431609008)) {
__t57 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_2, "currentIndent").UnsafePtr).V0, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(__local_var_3_55.UnsafePtr).V0), gopurs_runtime.ConcatString((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_2, "currentIndent").UnsafePtr).V1, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(__local_var_3_55.UnsafePtr).V1)}))}
goto end_branch_57
} else {

}
}
{
__t57 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, gopurs_runtime.RecordGet(v_2, "currentIndent"), __local_var_3_55}))}
}
end_branch_57:
__t59 = __t57
}
end_branch_59:
return gopurs_runtime.RecordUpdateDict(v_2, []string{"currentIndent", "currentLine", "currentWidth", "lines"}, []gopurs_runtime.Value{gopurs_runtime.Value{Type: 9, IntVal: 595440952, UnsafePtr: unsafe.Pointer(nil)}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Dodo_Box_go__go_3_50_5((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(v_2, "currentLine"))))}, gopurs_runtime.Int(int64(0)), Call_Dodo_Box_vappend(gopurs_runtime.RecordGet(v_2, "lines"), gopurs_runtime.Value{Type: 9, IntVal: 2997721177, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocLine[gopurs_runtime.Value]{1, __t59, gopurs_runtime.RecordGet(v_2, "currentWidth").IntVal}))})})
}), func(v_2 struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
}) gopurs_runtime.Value {
var Call_local_Dodo_Box_go__go_3_60_7 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_3_60_7:
for {
if false { continue go__go_3_60_7 }
var v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_4_loop
_ = v_4
var v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_5_loop
_ = v1_5
var __t64 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_5 == nil) {
var Call_local_Dodo_Box_go__go_6_61_8 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_7_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_8_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
go__go_6_61_8:
for {
if false { continue go__go_6_61_8 }
var v_7 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_7_loop
_ = v_7
var v1_8 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_8_loop
_ = v1_8
var __t62 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if (v1_8 == nil) {
__t62 = v_7
goto end_branch_62
} else {

}
}
{
if (v1_8 != nil) {
v_7_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_8).V0, v_7})
v1_8_loop = (v1_8).V1
continue go__go_6_61_8
__t62 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_62
} else {

}
}
{
__t62 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_62:
return __t62
}
}
_ = Call_local_Dodo_Box_go__go_6_61_8
__t64 = Call_local_Dodo_Box_go__go_6_61_8((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_4)
goto end_branch_64
} else {

}
}
{
if (v1_5 != nil) {
var __t63 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
if Call_Data_Either_isLeft((v1_5).V0) {
v_4_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (v1_5).V0, v_4})
v1_5_loop = (v1_5).V1
continue go__go_3_60_7
__t63 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
goto end_branch_63
} else {

}
}
{
v_4_loop = v_4
v1_5_loop = (v1_5).V1
continue go__go_3_60_7
__t63 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
}
end_branch_63:
__t64 = __t63
goto end_branch_64
} else {

}
}
{
__t64 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("Failed pattern match") }()
}
end_branch_64:
return __t64
}
}
_ = Call_local_Dodo_Box_go__go_3_60_7
// TAST (Let): __local_var_3_65 shape=App(Other) bindingType=(ADT ["Dodo","Internal","Doc"] [(TypeVar a$scope133)])
__local_var_3_65 := gopurs_runtime.Apply(stkToDoc_1_9, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(v_2.currentLine)})
_ = __local_var_3_65
var __t69 gopurs_runtime.Value
{
var __t_tag_68 gopurs_runtime.Value = v_2.currentIndent
_ = __t_tag_68
if (__t_tag_68.Type == 9 && __t_tag_68.IntVal == 595440952) {
__t69 = __local_var_3_65
goto end_branch_69
} else {

}
}
{
if (__local_var_3_65.Type == 9 && __local_var_3_65.IntVal == 595440952) {
__t69 = v_2.currentIndent
goto end_branch_69
} else {

}
}
{
var __t67 gopurs_runtime.Value
{
var __t_tag_66 gopurs_runtime.Value = v_2.currentIndent
_ = __t_tag_66
if ((__t_tag_66.Type == 9 && __t_tag_66.IntVal == 3431609008)) && ((__local_var_3_65.Type == 9 && __local_var_3_65.IntVal == 3431609008)) {
__t67 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(v_2.currentIndent.UnsafePtr).V0, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(__local_var_3_65.UnsafePtr).V0), gopurs_runtime.ConcatString((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(v_2.currentIndent.UnsafePtr).V1, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(__local_var_3_65.UnsafePtr).V1)}))}
goto end_branch_67
} else {

}
}
{
__t67 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, v_2.currentIndent, __local_var_3_65}))}
}
end_branch_67:
__t69 = __t67
}
end_branch_69:
return func() gopurs_runtime.Value {
				orig := func() struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
} {
clone := v_2
clone.currentIndent = gopurs_runtime.Value{Type: 9, IntVal: 595440952, UnsafePtr: unsafe.Pointer(nil)}
clone.currentLine = Call_local_Dodo_Box_go__go_3_60_7((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), v_2.currentLine)
clone.currentWidth = int64(0)
clone.lines = Call_Dodo_Box_vappend(v_2.lines, gopurs_runtime.Value{Type: 9, IntVal: 2997721177, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocLine[gopurs_runtime.Value]{1, __t69, v_2.currentWidth}))})
return clone
}()
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f426f78_0, orig.currentIndent, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.currentLine)}, gopurs_runtime.Int(orig.currentWidth), orig.lines)
				}()
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(width_2 gopurs_runtime.Value, text_3 gopurs_runtime.Value, v_4 gopurs_runtime.Value) gopurs_runtime.Value {
var __t73 gopurs_runtime.Value
{
var __t_tag_72 gopurs_runtime.Value = gopurs_runtime.RecordGet(v_4, "currentIndent")
_ = __t_tag_72
if (__t_tag_72.Type == 9 && __t_tag_72.IntVal == 595440952) {
__t73 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, width_2.IntVal, text_3.StrVal()}))}
goto end_branch_73
} else {

}
}
{
var __t71 gopurs_runtime.Value
{
var __t_tag_70 gopurs_runtime.Value = gopurs_runtime.RecordGet(v_4, "currentIndent")
_ = __t_tag_70
if (__t_tag_70.Type == 9 && __t_tag_70.IntVal == 3431609008) {
__t71 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_4, "currentIndent").UnsafePtr).V0, width_2.IntVal), gopurs_runtime.ConcatString((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_4, "currentIndent").UnsafePtr).V1, text_3.StrVal())}))}
goto end_branch_71
} else {

}
}
{
__t71 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, gopurs_runtime.RecordGet(v_4, "currentIndent"), gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, width_2.IntVal, text_3.StrVal()}))}}))}
}
end_branch_71:
__t73 = __t71
}
end_branch_73:
return gopurs_runtime.RecordUpdate2(v_4, "currentIndent", __t73, "currentWidth", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_4, "currentWidth").IntVal, width_2.IntVal)))
}), func(width_2 int64, text_3 string, v_4 struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
}) gopurs_runtime.Value {
var __t77 gopurs_runtime.Value
{
var __t_tag_76 gopurs_runtime.Value = v_4.currentIndent
_ = __t_tag_76
if (__t_tag_76.Type == 9 && __t_tag_76.IntVal == 595440952) {
__t77 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, width_2, text_3}))}
goto end_branch_77
} else {

}
}
{
var __t75 gopurs_runtime.Value
{
var __t_tag_74 gopurs_runtime.Value = v_4.currentIndent
_ = __t_tag_74
if (__t_tag_74.Type == 9 && __t_tag_74.IntVal == 3431609008) {
__t75 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(v_4.currentIndent.UnsafePtr).V0, width_2), gopurs_runtime.ConcatString((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(v_4.currentIndent.UnsafePtr).V1, text_3)}))}
goto end_branch_75
} else {

}
}
{
__t75 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, v_4.currentIndent, gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, width_2, text_3}))}}))}
}
end_branch_75:
__t77 = __t75
}
end_branch_77:
return func() gopurs_runtime.Value {
				orig := func() struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
} {
clone := v_4
clone.currentIndent = __t77
clone.currentWidth = gopurs_runtime.IntAdd(v_4.currentWidth, width_2)
return clone
}()
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f426f78_0, orig.currentIndent, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.currentLine)}, gopurs_runtime.Int(orig.currentWidth), orig.lines)
				}()
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func3(func(width_2 gopurs_runtime.Value, text_3 gopurs_runtime.Value, v_4 gopurs_runtime.Value) gopurs_runtime.Value {
var __t85 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
var __t_tag_78 gopurs_runtime.Value = gopurs_runtime.RecordGet(v_4, "currentLine")
_ = __t_tag_78
var __t_and_80 bool = false
if (__t_tag_78.Type == 9 && __t_tag_78.IntVal == 1358893437 && __t_tag_78.UnsafePtr != nil) {
var __t_tag_79 gopurs_runtime.Value = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_4, "currentLine").UnsafePtr).V0
_ = __t_tag_79
__t_and_80 = (__t_tag_79.Type == 9 && __t_tag_79.IntVal == 2465973597)
} else {

}
if __t_and_80 {
var __t84 gopurs_runtime.Value
{
var __t_tag_83 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_4, "currentLine").UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_83
if (__t_tag_83.Type == 9 && __t_tag_83.IntVal == 595440952) {
__t84 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, width_2.IntVal, text_3.StrVal()}))}
goto end_branch_84
} else {

}
}
{
var __t82 gopurs_runtime.Value
{
var __t_tag_81 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_4, "currentLine").UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_81
if (__t_tag_81.Type == 9 && __t_tag_81.IntVal == 3431609008) {
__t82 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_4, "currentLine").UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0, width_2.IntVal), gopurs_runtime.ConcatString((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_4, "currentLine").UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V1, text_3.StrVal())}))}
goto end_branch_82
} else {

}
}
{
__t82 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_4, "currentLine").UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, width_2.IntVal, text_3.StrVal()}))}}))}
}
end_branch_82:
__t84 = __t82
}
end_branch_84:
__t85 = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, __t84}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(gopurs_runtime.RecordGet(v_4, "currentLine").UnsafePtr).V1})
goto end_branch_85
} else {

}
}
{
__t85 = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, width_2.IntVal, text_3.StrVal()}))}}))}, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(v_4, "currentLine"))})
}
end_branch_85:
return gopurs_runtime.RecordUpdate2(v_4, "currentLine", gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__t85)}, "currentWidth", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_4, "currentWidth").IntVal, width_2.IntVal)))
}), func(width_2 int64, text_3 string, v_4 struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
}) gopurs_runtime.Value {
var __t93 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
{
var __t_tag_86 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_4.currentLine
_ = __t_tag_86
var __t_and_88 bool = false
if (__t_tag_86 != nil) {
var __t_tag_87 gopurs_runtime.Value = (v_4.currentLine).V0
_ = __t_tag_87
__t_and_88 = (__t_tag_87.Type == 9 && __t_tag_87.IntVal == 2465973597)
} else {

}
if __t_and_88 {
var __t92 gopurs_runtime.Value
{
var __t_tag_91 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((v_4.currentLine).V0.UnsafePtr).V0
_ = __t_tag_91
if (__t_tag_91.Type == 9 && __t_tag_91.IntVal == 595440952) {
__t92 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, width_2, text_3}))}
goto end_branch_92
} else {

}
}
{
var __t90 gopurs_runtime.Value
{
var __t_tag_89 gopurs_runtime.Value = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((v_4.currentLine).V0.UnsafePtr).V0
_ = __t_tag_89
if (__t_tag_89.Type == 9 && __t_tag_89.IntVal == 3431609008) {
__t90 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((v_4.currentLine).V0.UnsafePtr).V0.UnsafePtr).V0, width_2), gopurs_runtime.ConcatString((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((v_4.currentLine).V0.UnsafePtr).V0.UnsafePtr).V1, text_3)}))}
goto end_branch_90
} else {

}
}
{
__t90 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])((v_4.currentLine).V0.UnsafePtr).V0, gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, width_2, text_3}))}}))}
}
end_branch_90:
__t92 = __t90
}
end_branch_92:
__t93 = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, __t92}))}, (v_4.currentLine).V1})
goto end_branch_93
} else {

}
}
{
__t93 = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, width_2, text_3}))}}))}, v_4.currentLine})
}
end_branch_93:
return func() gopurs_runtime.Value {
				orig := func() struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
} {
clone := v_4
clone.currentLine = __t93
clone.currentWidth = gopurs_runtime.IntAdd(v_4.currentWidth, width_2)
return clone
}()
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f426f78_0, orig.currentIndent, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.currentLine)}, gopurs_runtime.Int(orig.currentWidth), orig.lines)
				}()
})}
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"emptyBuffer", "enterAnnotation", "flushBuffer", "leaveAnnotation", "writeBreak", "writeIndent", "writeText"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
				orig := orig.emptyBuffer
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446f646f5f426f78_0, orig.currentIndent, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.currentLine)}, gopurs_runtime.Int(orig.currentWidth), orig.lines)
				}(), orig.enterAnnotation, orig.flushBuffer, orig.leaveAnnotation, orig.writeBreak, orig.writeIndent, orig.writeText})
				}()
}()
	})
	return cache_Dodo_Box_docBox
}

var cache_Dodo_Box_build gopurs_runtime.Value
var once_Dodo_Box_build sync.Once
func Get_Dodo_Box_build() gopurs_runtime.Value {
	once_Dodo_Box_build.Do(func() {
		cache_Dodo_Box_build = func() gopurs_runtime.Value {
var Call_local_Dodo_Box_go__go_0_0_9 func(gopurs_runtime.Value, gopurs_runtime.Value) gopurs_runtime.Value = func(cmd_1_loop gopurs_runtime.Value, stack_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_0_0_9:
for {
if false { continue go__go_0_0_9 }
var cmd_1 gopurs_runtime.Value = cmd_1_loop
_ = cmd_1
var stack_2 gopurs_runtime.Value = stack_2_loop
_ = stack_2
var __t17 gopurs_runtime.Value
{
if (cmd_1.Type == 9 && cmd_1.IntVal == 3502127521) {
var __t15 gopurs_runtime.Value
{
var __t_tag_1 gopurs_runtime.Value = (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0
_ = __t_tag_1
if (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 4033042643) {
var __t3 gopurs_runtime.Value
{
var __t_tag_2 gopurs_runtime.Value = (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2
_ = __t_tag_2
if (__t_tag_2.Type == 9 && __t_tag_2.IntVal == 1586655294) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3502127521, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0, gopurs_runtime.Value{Type: 9, IntVal: 2025093608, UnsafePtr: unsafe.Pointer(nil)}, (*Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V1}))}
stack_2_loop = gopurs_runtime.Value{Type: 9, IntVal: 505650578, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildHAppR[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_FullHeight)((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V0, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V1, stack_2}))}
continue go__go_0_0_9
__t3 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_3
} else {

}
}
{
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3502127521, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2855997623, UnsafePtr: unsafe.Pointer(nil)}, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V1, Call_Dodo_Box_resize(struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{(*Constructor_Dodo_Box_FullHeight)((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V0, int64(0)}, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2)}))}
stack_2_loop = stack_2
continue go__go_0_0_9
__t3 = func() gopurs_runtime.Value { panic("unreachable") }()
}
end_branch_3:
__t15 = __t3
goto end_branch_15
} else {

}
}
{
var __t_tag_4 gopurs_runtime.Value = (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0
_ = __t_tag_4
if (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 4242058730) {
var __t6 gopurs_runtime.Value
{
var __t_tag_5 gopurs_runtime.Value = (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2
_ = __t_tag_5
if (__t_tag_5.Type == 9 && __t_tag_5.IntVal == 1943620448) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3502127521, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V1, (*Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V1}))}
stack_2_loop = gopurs_runtime.Value{Type: 9, IntVal: 4191668684, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildVAppR[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_FullWidth)((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V0, stack_2}))}
continue go__go_0_0_9
__t6 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_6
} else {

}
}
{
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3502127521, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2855997623, UnsafePtr: unsafe.Pointer(nil)}, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V1, Call_Dodo_Box_resize(struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{int64(0), (*Constructor_Dodo_Box_FullWidth)((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0.UnsafePtr).V0}, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2)}))}
stack_2_loop = stack_2
continue go__go_0_0_9
__t6 = func() gopurs_runtime.Value { panic("unreachable") }()
}
end_branch_6:
__t15 = __t6
goto end_branch_15
} else {

}
}
{
var __t_tag_7 gopurs_runtime.Value = (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0
_ = __t_tag_7
if (__t_tag_7.Type == 9 && __t_tag_7.IntVal == 2855997623) {
var __t14 gopurs_runtime.Value
{
var __t_tag_8 gopurs_runtime.Value = (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2
_ = __t_tag_8
if (__t_tag_8.Type == 9 && __t_tag_8.IntVal == 1943620448) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3502127521, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 4242058730, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_FullWidth{1, (*Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V2.width}))}, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V1, (*Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V1}))}
stack_2_loop = gopurs_runtime.Value{Type: 9, IntVal: 4191668684, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildVAppR[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V2.width, (*Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V0, stack_2}))}
continue go__go_0_0_9
__t14 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_14
} else {

}
}
{
var __t_tag_9 gopurs_runtime.Value = (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2
_ = __t_tag_9
if (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 1586655294) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3502127521, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 4033042643, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_FullHeight{1, (*Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V2.height}))}, gopurs_runtime.Value{Type: 9, IntVal: 2025093608, UnsafePtr: unsafe.Pointer(nil)}, (*Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V1}))}
stack_2_loop = gopurs_runtime.Value{Type: 9, IntVal: 505650578, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildHAppR[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V2.height, (*Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V0, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V1, stack_2}))}
continue go__go_0_0_9
__t14 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_14
} else {

}
}
{
var __t_tag_10 gopurs_runtime.Value = (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2
_ = __t_tag_10
if (__t_tag_10.Type == 9 && __t_tag_10.IntVal == 609311002) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3502127521, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V1, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V2}))}
stack_2_loop = stack_2
continue go__go_0_0_9
__t14 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_14
} else {

}
}
{
var __t_tag_11 gopurs_runtime.Value = (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2
_ = __t_tag_11
if (__t_tag_11.Type == 9 && __t_tag_11.IntVal == 2997721177) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 1936313106, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildLeave[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 769843814, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_StpLine[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_DocLine[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V0, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V1}))}}))}
stack_2_loop = stack_2
continue go__go_0_0_9
__t14 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_14
} else {

}
}
{
var __t_tag_12 gopurs_runtime.Value = (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2
_ = __t_tag_12
if (__t_tag_12.Type == 9 && __t_tag_12.IntVal == 637548866) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 1936313106, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildLeave[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2909555517, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_StpPad[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_DocPad[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V0.width, (*Constructor_Dodo_Box_DocPad[gopurs_runtime.Value])((*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2.UnsafePtr).V0.height, (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V1}))}}))}
stack_2_loop = stack_2
continue go__go_0_0_9
__t14 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_14
} else {

}
}
{
var __t_tag_13 gopurs_runtime.Value = (*Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value])(cmd_1.UnsafePtr).V2
_ = __t_tag_13
if (__t_tag_13.Type == 9 && __t_tag_13.IntVal == 1839905666) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 1936313106, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildLeave[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2025093608, UnsafePtr: unsafe.Pointer(nil)}}))}
stack_2_loop = stack_2
continue go__go_0_0_9
__t14 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_14
} else {

}
}
{
__t14 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_14:
__t15 = __t14
goto end_branch_15
} else {

}
}
{
__t15 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_15:
__t17 = __t15
goto end_branch_17
} else {

}
}
{
if (cmd_1.Type == 9 && cmd_1.IntVal == 1936313106) {
var __t16 gopurs_runtime.Value
{
if (stack_2.Type == 9 && stack_2.IntVal == 4191668684) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3502127521, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 4242058730, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_FullWidth{1, (*Constructor_Dodo_Box_BuildVAppR[gopurs_runtime.Value])(stack_2.UnsafePtr).V0}))}, (*Constructor_Dodo_Box_BuildLeave[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0, (*Constructor_Dodo_Box_BuildVAppR[gopurs_runtime.Value])(stack_2.UnsafePtr).V1}))}
stack_2_loop = (*Constructor_Dodo_Box_BuildVAppR[gopurs_runtime.Value])(stack_2.UnsafePtr).V2
continue go__go_0_0_9
__t16 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_16
} else {

}
}
{
if (stack_2.Type == 9 && stack_2.IntVal == 505650578) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 3502127521, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 4033042643, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_FullHeight{1, (*Constructor_Dodo_Box_BuildHAppR[gopurs_runtime.Value])(stack_2.UnsafePtr).V0}))}, gopurs_runtime.Value{Type: 9, IntVal: 2025093608, UnsafePtr: unsafe.Pointer(nil)}, (*Constructor_Dodo_Box_BuildHAppR[gopurs_runtime.Value])(stack_2.UnsafePtr).V1}))}
stack_2_loop = gopurs_runtime.Value{Type: 9, IntVal: 3300313672, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildHAppH[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_BuildLeave[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0, (*Constructor_Dodo_Box_BuildHAppR[gopurs_runtime.Value])(stack_2.UnsafePtr).V2, (*Constructor_Dodo_Box_BuildHAppR[gopurs_runtime.Value])(stack_2.UnsafePtr).V3}))}
continue go__go_0_0_9
__t16 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_16
} else {

}
}
{
if (stack_2.Type == 9 && stack_2.IntVal == 3300313672) {
cmd_1_loop = gopurs_runtime.Value{Type: 9, IntVal: 1936313106, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildLeave[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3214727975, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_StpHorz[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_BuildLeave[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0, (*Constructor_Dodo_Box_BuildHAppH[gopurs_runtime.Value])(stack_2.UnsafePtr).V0, (*Constructor_Dodo_Box_BuildHAppH[gopurs_runtime.Value])(stack_2.UnsafePtr).V1}))}}))}
stack_2_loop = (*Constructor_Dodo_Box_BuildHAppH[gopurs_runtime.Value])(stack_2.UnsafePtr).V2
continue go__go_0_0_9
__t16 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_16
} else {

}
}
{
if (stack_2.Type == 9 && stack_2.IntVal == 3892613058) {
__t16 = (*Constructor_Dodo_Box_BuildLeave[gopurs_runtime.Value])(cmd_1.UnsafePtr).V0
goto end_branch_16
} else {

}
}
{
__t16 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_16:
__t17 = __t16
goto end_branch_17
} else {

}
}
{
__t17 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_17:
return __t17
}
}
_ = Call_local_Dodo_Box_go__go_0_0_9
return gopurs_runtime.Func3(func(size_1 gopurs_runtime.Value, next_2 gopurs_runtime.Value, box_3 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_local_Dodo_Box_go__go_0_0_9(gopurs_runtime.Value{Type: 9, IntVal: 3502127521, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_BuildEnter[gopurs_runtime.Value]{1, size_1, next_2, box_3}))}, gopurs_runtime.Value{Type: 9, IntVal: 3892613058, UnsafePtr: unsafe.Pointer(nil)})
})
}()
	})
	return cache_Dodo_Box_build
}

var cache_Dodo_Box_toDoc gopurs_runtime.Value
var once_Dodo_Box_toDoc sync.Once
func Get_Dodo_Box_toDoc() gopurs_runtime.Value {
	once_Dodo_Box_toDoc.Do(func() {
		cache_Dodo_Box_toDoc = func() gopurs_runtime.Value {
var Call_local_Dodo_Box_go2_0_0_10 func(gopurs_runtime.Value, *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]) gopurs_runtime.Value = func(acc_1_loop gopurs_runtime.Value, v_2_loop *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]) gopurs_runtime.Value {
go2_0_0_10:
for {
if false { continue go2_0_0_10 }
var acc_1 gopurs_runtime.Value = acc_1_loop
_ = acc_1
var v_2 *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] = v_2_loop
_ = v_2
var __t6 gopurs_runtime.Value
{
if (v_2 == nil) {
__t6 = acc_1
goto end_branch_6
} else {

}
}
{
if (v_2 != nil) {
// TAST (Let): __local_var_3_1 shape=App(Var) bindingType=(ADT ["Dodo","Internal","Doc"] [(TypeVar a$scope192)])
__local_var_3_1 := gopurs_runtime.Apply(Get_Dodo_Box_formatLine(), (v_2).V0.line)
_ = __local_var_3_1
var __t3 gopurs_runtime.Value
{
if (__local_var_3_1.Type == 9 && __local_var_3_1.IntVal == 595440952) {
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 3060395314, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_3
} else {

}
}
{
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3060395314, UnsafePtr: unsafe.Pointer(nil)}, __local_var_3_1}))}
}
end_branch_3:
// TAST (Let): __local_var_4_2 shape=Branch(Other, def=Other) bindingType=(ADT ["Dodo","Internal","Doc"] [(TypeVar a$scope192)])
__local_var_4_2 := __t3
_ = __local_var_4_2
var __t5 gopurs_runtime.Value
{
if (acc_1.Type == 9 && acc_1.IntVal == 595440952) {
__t5 = __local_var_4_2
goto end_branch_5
} else {

}
}
{
if (__local_var_4_2.Type == 9 && __local_var_4_2.IntVal == 595440952) {
__t5 = acc_1
goto end_branch_5
} else {

}
}
{
var __t4 gopurs_runtime.Value
{
if ((acc_1.Type == 9 && acc_1.IntVal == 3431609008)) && ((__local_var_4_2.Type == 9 && __local_var_4_2.IntVal == 3431609008)) {
__t4 = gopurs_runtime.Value{Type: 9, IntVal: 3431609008, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Text[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(acc_1.UnsafePtr).V0, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(__local_var_4_2.UnsafePtr).V0), gopurs_runtime.ConcatString((*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(acc_1.UnsafePtr).V1, (*Constructor_Dodo_Internal_Text[gopurs_runtime.Value])(__local_var_4_2.UnsafePtr).V1)}))}
goto end_branch_4
} else {

}
}
{
__t4 = gopurs_runtime.Value{Type: 9, IntVal: 1068712387, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Internal_Append[gopurs_runtime.Value]{1, acc_1, __local_var_4_2}))}
}
end_branch_4:
__t5 = __t4
}
end_branch_5:
acc_1_loop = __t5
v_2_loop = Rebox_Dodo_Box_3094389156_2755284572(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(Get_Dodo_Box_resume(), (v_2).V0.next)))
continue go2_0_0_10
__t6 = func() gopurs_runtime.Value { panic("unreachable") }()
goto end_branch_6
} else {

}
}
{
__t6 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}
}
_ = Call_local_Dodo_Box_go2_0_0_10
return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t7 gopurs_runtime.Value
{
if (v_1.Type == 9 && v_1.IntVal == 930809136 && v_1.UnsafePtr == nil) {
__t7 = gopurs_runtime.Value{Type: 9, IntVal: 595440952, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_7
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 930809136 && v_1.UnsafePtr != nil) {
__t7 = Call_local_Dodo_Box_go2_0_0_10(gopurs_runtime.Apply(Get_Dodo_Box_formatLine(), gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_1.UnsafePtr).V0, "line")), Rebox_Dodo_Box_3094389156_2755284572(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(Get_Dodo_Box_resume(), gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_1.UnsafePtr).V0, "next")))))
goto end_branch_7
} else {

}
}
{
__t7 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_7:
return __t7
}), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Dodo_Box_resume(), gopurs_runtime.Apply2(Get_Dodo_Box_build(), gopurs_runtime.Value{Type: 9, IntVal: 2855997623, UnsafePtr: unsafe.Pointer(nil)}, gopurs_runtime.Value{Type: 9, IntVal: 2025093608, UnsafePtr: unsafe.Pointer(nil)})))
}()
	})
	return cache_Dodo_Box_toDoc
}

type Constructor_Dodo_Box_LinePad[T_a any] struct {
	Rc uint32
	V0 int64
}


type Constructor_Dodo_Box_LineDoc[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}


type Constructor_Dodo_Box_LineAppend[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}


type Constructor_Dodo_Box_FullHeight struct {
	Rc uint32
	V0 int64
}


type Constructor_Dodo_Box_FullWidth struct {
	Rc uint32
	V0 int64
}


type Constructor_Dodo_Box_AsIs struct {
	Rc uint32
}


type Constructor_Dodo_Box_StpDone[T_a any] struct {
	Rc uint32
}


type Constructor_Dodo_Box_StpLine[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}


type Constructor_Dodo_Box_StpPad[T_a any] struct {
	Rc uint32
	V0 int64
	V1 int64
	V2 gopurs_runtime.Value
}


type Constructor_Dodo_Box_StpHorz[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}


type Constructor_Dodo_Box_ResumeEnter[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}


type Constructor_Dodo_Box_ResumeLeave[T_a any] struct {
	Rc uint32
	V0 *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]
}


type Constructor_Dodo_Box_ResumeHorzR[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}


type Constructor_Dodo_Box_ResumeHorzH[T_a any] struct {
	Rc uint32
	V0 *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}


type Constructor_Dodo_Box_ResumeNil[T_a any] struct {
	Rc uint32
}


type Constructor_Dodo_Box_Start struct {
	Rc uint32
}


type Constructor_Dodo_Box_Middle struct {
	Rc uint32
}


type Constructor_Dodo_Box_End struct {
	Rc uint32
}


type Constructor_Dodo_Box_DocLine[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 int64
}


type Constructor_Dodo_Box_DocVApp[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}
}


type Constructor_Dodo_Box_DocHApp[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}
}


type Constructor_Dodo_Box_DocAlign[T_a any] struct {
	Rc uint32
	V0 uint32
	V1 uint32
	V2 gopurs_runtime.Value
}


type Constructor_Dodo_Box_DocPad[T_a any] struct {
	Rc uint32
	V0 struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}
}


type Constructor_Dodo_Box_DocEmpty[T_a any] struct {
	Rc uint32
}


type Constructor_Dodo_Box_BuildEnter[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}


type Constructor_Dodo_Box_BuildLeave[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}


type Constructor_Dodo_Box_BuildVAppR[T_a any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}


type Constructor_Dodo_Box_BuildHAppR[T_a any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
}


type Constructor_Dodo_Box_BuildHAppH[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}


type Constructor_Dodo_Box_BuildNil[T_a any] struct {
	Rc uint32
}


func Call_Dodo_Box_DocBoxBuffer(x_0 struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
}) struct{
	currentIndent gopurs_runtime.Value
	currentLine *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	currentWidth int64
	lines gopurs_runtime.Value
/*gopurs:record-v1:4:00630075007200720065006e00740049006e00640065006e0074,00630075007200720065006e0074004c0069006e0065,00630075007200720065006e007400570069006400740068,006c0069006e00650073*/
} {
return x_0
}

func Call_Dodo_Box_Horizontal(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Dodo_Box_Vertical(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
return x_0
}

func Call_Dodo_Box_vpadding(height_0 int64) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (height_0) <= (int64(0)) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_0
} else {

}
}
{
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 637548866, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocPad[gopurs_runtime.Value]{1, struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{height_0, int64(0)}}))}
}
end_branch_0:
return __t0
}

func Call_Dodo_Box_valignOf(v_0 gopurs_runtime.Value) uint32 {
var __t0 uint32
{
if (v_0.Type == 9 && v_0.IntVal == 609311002) {
__t0 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(v_0.UnsafePtr).V0
goto end_branch_0
} else {

}
}
{
__t0 = 2924596575
}
end_branch_0:
return __t0
}

func Call_Dodo_Box_valign(a_0 uint32, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t3 gopurs_runtime.Value
{
var __t_and_2 bool = false
if (v_1.Type == 9 && v_1.IntVal == 609311002) {
var __t_and_1 bool = false
if (a_0 == 2924596575) {
var __t_tag_0 uint32 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(v_1.UnsafePtr).V1
_ = __t_tag_0
__t_and_1 = (uint32(__t_tag_0) == 2924596575)
} else {

}
__t_and_2 = __t_and_1
} else {

}
if __t_and_2 {
__t3 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(v_1.UnsafePtr).V2
goto end_branch_3
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 609311002) {
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, a_0, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(v_1.UnsafePtr).V1, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(v_1.UnsafePtr).V2}))}
goto end_branch_3
} else {

}
}
{
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, a_0, 2924596575, v_1}))}
}
end_branch_3:
return __t3
}

func Call_Dodo_Box_sizeOf(v_0_loop gopurs_runtime.Value) struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
} {
sizeOf:
for {
if false { continue sizeOf }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var __t0 struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}
{
if (v_0.Type == 9 && v_0.IntVal == 2997721177) {
__t0 = struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{int64(1), (*Constructor_Dodo_Box_DocLine[gopurs_runtime.Value])(v_0.UnsafePtr).V1}
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1943620448) {
__t0 = (*Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value])(v_0.UnsafePtr).V2
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1586655294) {
__t0 = (*Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value])(v_0.UnsafePtr).V2
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 609311002) {
v_0_loop = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(v_0.UnsafePtr).V2
continue sizeOf
__t0 = func() struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
} { panic("unreachable") }()
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 637548866) {
__t0 = (*Constructor_Dodo_Box_DocPad[gopurs_runtime.Value])(v_0.UnsafePtr).V0
goto end_branch_0
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 1839905666) {
__t0 = struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{int64(0), int64(0)}
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_Dodo_Box_vappend(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t2 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 1839905666) {
__t2 = v1_1
goto end_branch_2
} else {

}
}
{
if (v1_1.Type == 9 && v1_1.IntVal == 1839905666) {
__t2 = v_0
goto end_branch_2
} else {

}
}
{
if ((v_0.Type == 9 && v_0.IntVal == 637548866)) && ((v1_1.Type == 9 && v1_1.IntVal == 637548866)) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 637548866, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocPad[gopurs_runtime.Value]{1, struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{gopurs_runtime.IntAdd((*Constructor_Dodo_Box_DocPad[gopurs_runtime.Value])(v_0.UnsafePtr).V0.height, (*Constructor_Dodo_Box_DocPad[gopurs_runtime.Value])(v1_1.UnsafePtr).V0.height), Call_Data_Ord_max__4009478382((*Constructor_Dodo_Box_DocPad[gopurs_runtime.Value])(v_0.UnsafePtr).V0.width, (*Constructor_Dodo_Box_DocPad[gopurs_runtime.Value])(v1_1.UnsafePtr).V0.width)}}))}
goto end_branch_2
} else {

}
}
{
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=(Record (Row [width: Int, height: Int] Empty))
__local_var_2_0 := Call_Dodo_Box_sizeOf(v_0)
_ = __local_var_2_0
// TAST (Let): __local_var_3_1 shape=App(Var) bindingType=(Record (Row [width: Int, height: Int] Empty))
__local_var_3_1 := Call_Dodo_Box_sizeOf(v1_1)
_ = __local_var_3_1
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 1943620448, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocVApp[gopurs_runtime.Value]{1, v_0, v1_1, struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{gopurs_runtime.IntAdd(__local_var_2_0.height, __local_var_3_1.height), Call_Data_Ord_max__4009478382(__local_var_2_0.width, __local_var_3_1.width)}}))}
}
end_branch_2:
return __t2
}

func Call_Dodo_Box_vertical(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictFoldable_0.V2, Get_Dodo_Box_vappend(), gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)})
}

func Call_Dodo_Box_padWithAlign(appendFn_0 gopurs_runtime.Value, paddingFn_1 gopurs_runtime.Value, padWidth_2 int64, doc_3 gopurs_runtime.Value, v_4 uint32) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (v_4 == 2924596575) {
__t1 = gopurs_runtime.Apply2(appendFn_0, doc_3, gopurs_runtime.Apply(paddingFn_1, gopurs_runtime.Int(padWidth_2)))
goto end_branch_1
} else {

}
}
{
if (v_4 == 1668450770) {
// TAST (Let): mid_5_0 shape=Other bindingType=Number
mid_5_0 := (gopurs_runtime.Apply(Get_Data_Int_toNumber(), gopurs_runtime.Int(padWidth_2)).FloatVal()) / (2.0)
_ = mid_5_0
__t1 = gopurs_runtime.Apply2(appendFn_0, gopurs_runtime.Apply2(appendFn_0, gopurs_runtime.Apply(paddingFn_1, gopurs_runtime.Int(gopurs_runtime.Apply(Get_Data_Int_floor(), gopurs_runtime.Float(mid_5_0)).IntVal)), doc_3), gopurs_runtime.Apply(paddingFn_1, gopurs_runtime.Int(gopurs_runtime.Apply(Get_Data_Int_ceil(), gopurs_runtime.Float(mid_5_0)).IntVal)))
goto end_branch_1
} else {

}
}
{
if (v_4 == 3363984720) {
__t1 = gopurs_runtime.Apply2(appendFn_0, gopurs_runtime.Apply(paddingFn_1, gopurs_runtime.Int(padWidth_2)), doc_3)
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

func Call_Dodo_Box_isEmpty(v_0 gopurs_runtime.Value) bool {
return (v_0.Type == 9 && v_0.IntVal == 1839905666)
}

func Call_Dodo_Box_hpadding(width_0 int64) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (width_0) <= (int64(0)) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_0
} else {

}
}
{
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 637548866, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocPad[gopurs_runtime.Value]{1, struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{int64(1), width_0}}))}
}
end_branch_0:
return __t0
}

func Call_Dodo_Box_happend(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t2 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 1839905666) {
__t2 = v1_1
goto end_branch_2
} else {

}
}
{
if (v1_1.Type == 9 && v1_1.IntVal == 1839905666) {
__t2 = v_0
goto end_branch_2
} else {

}
}
{
if ((v_0.Type == 9 && v_0.IntVal == 637548866)) && ((v1_1.Type == 9 && v1_1.IntVal == 637548866)) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 637548866, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocPad[gopurs_runtime.Value]{1, struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{Call_Data_Ord_max__4009478382((*Constructor_Dodo_Box_DocPad[gopurs_runtime.Value])(v_0.UnsafePtr).V0.height, (*Constructor_Dodo_Box_DocPad[gopurs_runtime.Value])(v1_1.UnsafePtr).V0.height), gopurs_runtime.IntAdd((*Constructor_Dodo_Box_DocPad[gopurs_runtime.Value])(v_0.UnsafePtr).V0.width, (*Constructor_Dodo_Box_DocPad[gopurs_runtime.Value])(v1_1.UnsafePtr).V0.width)}}))}
goto end_branch_2
} else {

}
}
{
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=(Record (Row [width: Int, height: Int] Empty))
__local_var_2_0 := Call_Dodo_Box_sizeOf(v_0)
_ = __local_var_2_0
// TAST (Let): __local_var_3_1 shape=App(Var) bindingType=(Record (Row [width: Int, height: Int] Empty))
__local_var_3_1 := Call_Dodo_Box_sizeOf(v1_1)
_ = __local_var_3_1
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 1586655294, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocHApp[gopurs_runtime.Value]{1, v_0, v1_1, struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}{Call_Data_Ord_max__4009478382(__local_var_2_0.height, __local_var_3_1.height), gopurs_runtime.IntAdd(__local_var_2_0.width, __local_var_3_1.width)}}))}
}
end_branch_2:
return __t2
}

func Call_Dodo_Box_horizontal(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictFoldable_0.V2, Get_Dodo_Box_happend(), gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)})
}

func Call_Dodo_Box_horizontalWithAlign(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value], align_1 uint32) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictFoldable_0.V2, gopurs_runtime.Func2(func(a_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t3 gopurs_runtime.Value
{
var __t_and_2 bool = false
if (a_2.Type == 9 && a_2.IntVal == 609311002) {
var __t_and_1 bool = false
if (align_1 == 2924596575) {
var __t_tag_0 uint32 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(a_2.UnsafePtr).V1
_ = __t_tag_0
__t_and_1 = (uint32(__t_tag_0) == 2924596575)
} else {

}
__t_and_2 = __t_and_1
} else {

}
if __t_and_2 {
__t3 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(a_2.UnsafePtr).V2
goto end_branch_3
} else {

}
}
{
if (a_2.Type == 9 && a_2.IntVal == 609311002) {
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, align_1, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(a_2.UnsafePtr).V1, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(a_2.UnsafePtr).V2}))}
goto end_branch_3
} else {

}
}
{
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, align_1, 2924596575, a_2}))}
}
end_branch_3:
return Call_Dodo_Box_happend(__t3, b_3)
}), gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)})
}

func Call_Dodo_Box_halignOf(v_0 gopurs_runtime.Value) uint32 {
var __t0 uint32
{
if (v_0.Type == 9 && v_0.IntVal == 609311002) {
__t0 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(v_0.UnsafePtr).V1
goto end_branch_0
} else {

}
}
{
__t0 = 2924596575
}
end_branch_0:
return __t0
}

func Call_Dodo_Box_halign(b_0 uint32, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t2 gopurs_runtime.Value
{
var __t_and_1 bool = false
if (v_1.Type == 9 && v_1.IntVal == 609311002) {
var __t_tag_0 uint32 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(v_1.UnsafePtr).V0
_ = __t_tag_0
__t_and_1 = ((uint32(__t_tag_0) == 2924596575)) && ((b_0 == 2924596575))
} else {

}
if __t_and_1 {
__t2 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(v_1.UnsafePtr).V2
goto end_branch_2
} else {

}
}
{
if (v_1.Type == 9 && v_1.IntVal == 609311002) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(v_1.UnsafePtr).V0, b_0, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(v_1.UnsafePtr).V2}))}
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, 2924596575, b_0, v_1}))}
}
end_branch_2:
return __t2
}

//go:noinline
func Call_Dodo_Box___gopurs_cold_branch_1(cold_arg_0 gopurs_runtime.Value, cold_arg_1 int64) gopurs_runtime.Value {
var __t0 uint32
{
if (cold_arg_0.Type == 9 && cold_arg_0.IntVal == 609311002) {
__t0 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V1
goto end_branch_0
} else {

}
}
{
__t0 = 2924596575
}
end_branch_0:
return Call_Dodo_Box_padWithAlign(Get_Dodo_Box_happend(), Get_Dodo_Box_hpadding(), cold_arg_1, cold_arg_0, __t0)
}

//go:noinline
func Call_Dodo_Box___gopurs_cold_branch_2(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value, cold_arg_2 int64) gopurs_runtime.Value {
var __t0 uint32
{
if (cold_arg_0.Type == 9 && cold_arg_0.IntVal == 609311002) {
__t0 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0
goto end_branch_0
} else {

}
}
{
__t0 = 2924596575
}
end_branch_0:
return Call_Dodo_Box_padWithAlign(Get_Dodo_Box_vappend(), Get_Dodo_Box_vpadding(), cold_arg_2, cold_arg_1, __t0)
}

func Call_Dodo_Box_resize(newSize_0 struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}, box_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): size_2_0 shape=App(Var) bindingType=(Record (Row [width: Int, height: Int] Empty))
size_2_0 := Call_Dodo_Box_sizeOf(box_1)
_ = size_2_0
// TAST (Let): vpad_3_1 shape=Other bindingType=Int
vpad_3_1 := gopurs_runtime.IntSub(newSize_0.height, size_2_0.height)
_ = vpad_3_1
// TAST (Let): hpad_4_2 shape=Other bindingType=Int
hpad_4_2 := gopurs_runtime.IntSub(newSize_0.width, size_2_0.width)
_ = hpad_4_2
var __t4 gopurs_runtime.Value
{
if (box_1.Type == 9 && box_1.IntVal == 609311002) {
__t4 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(box_1.UnsafePtr).V2
goto end_branch_4
} else {

}
}
{
__t4 = box_1
}
end_branch_4:
// TAST (Let): box_prime__5_3 shape=Branch(Other, def=Other) bindingType=Any
box_prime__5_3 := __t4
_ = box_prime__5_3
var __t10 gopurs_runtime.Value
{
if (hpad_4_2) <= (int64(0)) {
var __t9 gopurs_runtime.Value
{
var __t_and_8 bool = false
if (box_prime__5_3.Type == 9 && box_prime__5_3.IntVal == 609311002) {
var __t_tag_7 uint32 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(box_prime__5_3.UnsafePtr).V1
_ = __t_tag_7
__t_and_8 = (uint32(__t_tag_7) == 2924596575)
} else {

}
if __t_and_8 {
__t9 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(box_prime__5_3.UnsafePtr).V2
goto end_branch_9
} else {

}
}
{
if (box_prime__5_3.Type == 9 && box_prime__5_3.IntVal == 609311002) {
__t9 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, 2924596575, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(box_prime__5_3.UnsafePtr).V1, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(box_prime__5_3.UnsafePtr).V2}))}
goto end_branch_9
} else {

}
}
{
__t9 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, 2924596575, 2924596575, box_prime__5_3}))}
}
end_branch_9:
__t10 = __t9
goto end_branch_10
} else {

}
}
__t10 = Call_Dodo_Box___gopurs_cold_branch_1(box_1, hpad_4_2)
end_branch_10:
// TAST (Let): hdoc_6_5 shape=Branch(Branch(Other, Other, def=Other), def=App(Var)) bindingType=Any
hdoc_6_5 := __t10
_ = hdoc_6_5
var __t15 gopurs_runtime.Value
{
if (vpad_3_1) <= (int64(0)) {
var __t14 gopurs_runtime.Value
{
var __t_and_13 bool = false
if (hdoc_6_5.Type == 9 && hdoc_6_5.IntVal == 609311002) {
var __t_tag_12 uint32 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(hdoc_6_5.UnsafePtr).V0
_ = __t_tag_12
__t_and_13 = (uint32(__t_tag_12) == 2924596575)
} else {

}
if __t_and_13 {
__t14 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(hdoc_6_5.UnsafePtr).V2
goto end_branch_14
} else {

}
}
{
if (hdoc_6_5.Type == 9 && hdoc_6_5.IntVal == 609311002) {
__t14 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(hdoc_6_5.UnsafePtr).V0, 2924596575, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(hdoc_6_5.UnsafePtr).V2}))}
goto end_branch_14
} else {

}
}
{
__t14 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, 2924596575, 2924596575, hdoc_6_5}))}
}
end_branch_14:
__t15 = __t14
goto end_branch_15
} else {

}
}
__t15 = Call_Dodo_Box___gopurs_cold_branch_2(box_1, hdoc_6_5, vpad_3_1)
end_branch_15:
return __t15
}

func Call_Dodo_Box_verticalWithAlign(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value], align_1 uint32) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictFoldable_0.V2, gopurs_runtime.Func2(func(a_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t2 gopurs_runtime.Value
{
var __t_and_1 bool = false
if (a_2.Type == 9 && a_2.IntVal == 609311002) {
var __t_tag_0 uint32 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(a_2.UnsafePtr).V0
_ = __t_tag_0
__t_and_1 = ((uint32(__t_tag_0) == 2924596575)) && ((align_1 == 2924596575))
} else {

}
if __t_and_1 {
__t2 = (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(a_2.UnsafePtr).V2
goto end_branch_2
} else {

}
}
{
if (a_2.Type == 9 && a_2.IntVal == 609311002) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(a_2.UnsafePtr).V0, align_1, (*Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value])(a_2.UnsafePtr).V2}))}
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.Value{Type: 9, IntVal: 609311002, UnsafePtr: unsafe.Pointer((&Constructor_Dodo_Box_DocAlign[gopurs_runtime.Value]{1, 2924596575, align_1, a_2}))}
}
end_branch_2:
return Call_Dodo_Box_vappend(__t2, b_3)
}), gopurs_runtime.Value{Type: 9, IntVal: 1839905666, UnsafePtr: unsafe.Pointer(nil)})
}

func Call_Dodo_Box_fill(ch_0 gopurs_runtime.Value, v_1 struct{
	height int64
	width int64
/*gopurs:record-v1:2:006800650069006700680074,00770069006400740068*/
}) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := Call_Data_Monoid_power(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Dodo_Box_monoidVertical()))
_ = __local_var_2_0
// TAST (Let): __local_var_3_1 shape=Other bindingType=Int
__local_var_3_1 := v_1.height
_ = __local_var_3_1
var __t2 *Constructor_Dodo_Box_DocLine[gopurs_runtime.Value]
{
if (ch_0.Type == 9 && ch_0.IntVal == 135336007) {
__t2 = (&Constructor_Dodo_Box_DocLine[gopurs_runtime.Value]{1, gopurs_runtime.Apply2(Get_Dodo_annotate(), (*Constructor_Dodo_Internal_Annotate[gopurs_runtime.Value])(ch_0.UnsafePtr).V0, gopurs_runtime.Apply2(Call_Data_Monoid_power(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Dodo_Internal_monoidDoc())), (*Constructor_Dodo_Internal_Annotate[gopurs_runtime.Value])(ch_0.UnsafePtr).V1, gopurs_runtime.Int(v_1.width))), v_1.width})
goto end_branch_2
} else {

}
}
{
__t2 = (&Constructor_Dodo_Box_DocLine[gopurs_runtime.Value]{1, gopurs_runtime.Apply2(Call_Data_Monoid_power(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Dodo_Internal_monoidDoc())), ch_0, gopurs_runtime.Int(v_1.width)), v_1.width})
}
end_branch_2:
return gopurs_runtime.Apply2(Call_Safe_Coerce_coerce(gopurs_runtime.Value{}), gopurs_runtime.Func(func(a_4 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(__local_var_2_0, a_4, gopurs_runtime.Int(__local_var_3_1))
}), gopurs_runtime.Value{Type: 9, IntVal: 2997721177, UnsafePtr: unsafe.Pointer(__t2)})
}

func Rebox_Dodo_Box_2755284572_3094389156(in *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446f646f5f426f78_2, orig.line, orig.next)
				}()
	return out
}

func Rebox_Dodo_Box_3094389156_2755284572(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}]{}
		out.V0 = func() struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	line gopurs_runtime.Value
	next gopurs_runtime.Value
/*gopurs:record-v1:2:006c0069006e0065,006e006500780074*/
}{}
					clone.line = gopurs_runtime.RecordGet(orig, "line")
					clone.next = gopurs_runtime.RecordGet(orig, "next")
					return clone
				}()
	return out
}

func Rebox_Dodo_Box_3768443459_3790796878(in *Constructor_Data_Eq_Eq[uint32]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}



var GopursRecordKeys_446f646f5f426f78_0 = gopurs_runtime.InternRecordKeys4("currentIndent", "currentLine", "currentWidth", "lines")

var GopursRecordKeys_446f646f5f426f78_1 = gopurs_runtime.InternRecordKeys2("height", "width")

var GopursRecordKeys_446f646f5f426f78_2 = gopurs_runtime.InternRecordKeys2("line", "next")
