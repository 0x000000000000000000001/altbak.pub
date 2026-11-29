package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Ansi_Codes_genericShowConstructor gopurs_runtime.Value
var once_Ansi_Codes_genericShowConstructor sync.Once
func Get_Ansi_Codes_genericShowConstructor() gopurs_runtime.Value {
	once_Ansi_Codes_genericShowConstructor.Do(func() {
		cache_Ansi_Codes_genericShowConstructor = gopurs_runtime.Apply(Get_Data_Show_Generic_genericShowConstructor(), gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))})
	})
	return cache_Ansi_Codes_genericShowConstructor
}

var cache_Ansi_Codes_genericShowArgsArgument gopurs_runtime.Value
var once_Ansi_Codes_genericShowArgsArgument sync.Once
func Get_Ansi_Codes_genericShowArgsArgument() gopurs_runtime.Value {
	once_Ansi_Codes_genericShowArgsArgument.Do(func() {
		cache_Ansi_Codes_genericShowArgsArgument = Call_Data_Show_Generic_genericShowArgsArgument(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1636311157_1386611502(Rebox_Ansi_Codes_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))))})
	})
	return cache_Ansi_Codes_genericShowArgsArgument
}

var cache_Ansi_Codes_genericShowConstructor1 gopurs_runtime.Value
var once_Ansi_Codes_genericShowConstructor1 sync.Once
func Get_Ansi_Codes_genericShowConstructor1() gopurs_runtime.Value {
	once_Ansi_Codes_genericShowConstructor1.Do(func() {
		cache_Ansi_Codes_genericShowConstructor1 = gopurs_runtime.Apply(Get_Data_Show_Generic_genericShowConstructor(), Get_Ansi_Codes_genericShowArgsArgument())
	})
	return cache_Ansi_Codes_genericShowConstructor1
}

var cache_Ansi_Codes_eq gopurs_runtime.Value
var once_Ansi_Codes_eq sync.Once
func Get_Ansi_Codes_eq() gopurs_runtime.Value {
	once_Ansi_Codes_eq.Do(func() {
		cache_Ansi_Codes_eq = Get_Data_Eq_eq__3020190905()
	})
	return cache_Ansi_Codes_eq
}

var cache_Ansi_Codes_conj gopurs_runtime.Value
var once_Ansi_Codes_conj sync.Once
func Get_Ansi_Codes_conj() gopurs_runtime.Value {
	once_Ansi_Codes_conj.Do(func() {
		cache_Ansi_Codes_conj = Get_Data_HeytingAlgebra_conj__2421783737()
	})
	return cache_Ansi_Codes_conj
}

var cache_Ansi_Codes_compare gopurs_runtime.Value
var once_Ansi_Codes_compare sync.Once
func Get_Ansi_Codes_compare() gopurs_runtime.Value {
	once_Ansi_Codes_compare.Do(func() {
		cache_Ansi_Codes_compare = Get_Data_Ord_compare__1925727043()
	})
	return cache_Ansi_Codes_compare
}

var cache_Ansi_Codes_show gopurs_runtime.Value
var once_Ansi_Codes_show sync.Once
func Get_Ansi_Codes_show() gopurs_runtime.Value {
	once_Ansi_Codes_show.Do(func() {
		cache_Ansi_Codes_show = Get_Data_Show_show__1986550628()
	})
	return cache_Ansi_Codes_show
}

var cache_Ansi_Codes_add gopurs_runtime.Value
var once_Ansi_Codes_add sync.Once
func Get_Ansi_Codes_add() gopurs_runtime.Value {
	once_Ansi_Codes_add.Do(func() {
		cache_Ansi_Codes_add = Get_Data_Semiring_add__4086903470()
	})
	return cache_Ansi_Codes_add
}

var cache_Ansi_Codes_go__append gopurs_runtime.Value
var once_Ansi_Codes_go__append sync.Once
func Get_Ansi_Codes_go__append() gopurs_runtime.Value {
	once_Ansi_Codes_go__append.Do(func() {
		cache_Ansi_Codes_go__append = Get_Data_Semigroup_append__1694605992()
	})
	return cache_Ansi_Codes_go__append
}

var cache_Ansi_Codes_intercalate gopurs_runtime.Value
var once_Ansi_Codes_intercalate sync.Once
func Get_Ansi_Codes_intercalate() gopurs_runtime.Value {
	once_Ansi_Codes_intercalate.Do(func() {
		cache_Ansi_Codes_intercalate = Call_Data_Foldable_intercalate(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Ansi_Codes___cached_dict_0()), Rebox_Ansi_Codes_1950344881_1201789390(Rebox_Ansi_Codes_1201789390_1950344881(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))))
	})
	return cache_Ansi_Codes_intercalate
}

var cache_Ansi_Codes_go__map gopurs_runtime.Value
var once_Ansi_Codes_go__map sync.Once
func Get_Ansi_Codes_go__map() gopurs_runtime.Value {
	once_Ansi_Codes_go__map.Do(func() {
		cache_Ansi_Codes_go__map = gopurs_runtime.RecordGet(Call_Data_NonEmpty_functorNonEmpty(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3262795586_2812149806(Rebox_Ansi_Codes_2812149806_3262795586(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_List_Types_functorList()))))}), "map")
	})
	return cache_Ansi_Codes_go__map
}

var cache_Ansi_Codes_Bold gopurs_runtime.Value
var once_Ansi_Codes_Bold sync.Once
func Get_Ansi_Codes_Bold() gopurs_runtime.Value {
	once_Ansi_Codes_Bold.Do(func() {
		cache_Ansi_Codes_Bold = gopurs_runtime.Value{Type: 9, IntVal: int64(2832962756), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Bold
}

var cache_Ansi_Codes_Dim gopurs_runtime.Value
var once_Ansi_Codes_Dim sync.Once
func Get_Ansi_Codes_Dim() gopurs_runtime.Value {
	once_Ansi_Codes_Dim.Do(func() {
		cache_Ansi_Codes_Dim = gopurs_runtime.Value{Type: 9, IntVal: int64(3080734401), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Dim
}

var cache_Ansi_Codes_Italic gopurs_runtime.Value
var once_Ansi_Codes_Italic sync.Once
func Get_Ansi_Codes_Italic() gopurs_runtime.Value {
	once_Ansi_Codes_Italic.Do(func() {
		cache_Ansi_Codes_Italic = gopurs_runtime.Value{Type: 9, IntVal: int64(3170196251), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Italic
}

var cache_Ansi_Codes_Underline gopurs_runtime.Value
var once_Ansi_Codes_Underline sync.Once
func Get_Ansi_Codes_Underline() gopurs_runtime.Value {
	once_Ansi_Codes_Underline.Do(func() {
		cache_Ansi_Codes_Underline = gopurs_runtime.Value{Type: 9, IntVal: int64(3481139591), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Underline
}

var cache_Ansi_Codes_Inverse gopurs_runtime.Value
var once_Ansi_Codes_Inverse sync.Once
func Get_Ansi_Codes_Inverse() gopurs_runtime.Value {
	once_Ansi_Codes_Inverse.Do(func() {
		cache_Ansi_Codes_Inverse = gopurs_runtime.Value{Type: 9, IntVal: int64(1914318769), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Inverse
}

var cache_Ansi_Codes_Strikethrough gopurs_runtime.Value
var once_Ansi_Codes_Strikethrough sync.Once
func Get_Ansi_Codes_Strikethrough() gopurs_runtime.Value {
	once_Ansi_Codes_Strikethrough.Do(func() {
		cache_Ansi_Codes_Strikethrough = gopurs_runtime.Value{Type: 9, IntVal: int64(2281939432), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Strikethrough
}

var cache_Ansi_Codes_ToEnd gopurs_runtime.Value
var once_Ansi_Codes_ToEnd sync.Once
func Get_Ansi_Codes_ToEnd() gopurs_runtime.Value {
	once_Ansi_Codes_ToEnd.Do(func() {
		cache_Ansi_Codes_ToEnd = gopurs_runtime.Value{Type: 9, IntVal: int64(3316178357), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_ToEnd
}

var cache_Ansi_Codes_FromBeginning gopurs_runtime.Value
var once_Ansi_Codes_FromBeginning sync.Once
func Get_Ansi_Codes_FromBeginning() gopurs_runtime.Value {
	once_Ansi_Codes_FromBeginning.Do(func() {
		cache_Ansi_Codes_FromBeginning = gopurs_runtime.Value{Type: 9, IntVal: int64(4063976830), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_FromBeginning
}

var cache_Ansi_Codes_Entire gopurs_runtime.Value
var once_Ansi_Codes_Entire sync.Once
func Get_Ansi_Codes_Entire() gopurs_runtime.Value {
	once_Ansi_Codes_Entire.Do(func() {
		cache_Ansi_Codes_Entire = gopurs_runtime.Value{Type: 9, IntVal: int64(3614722912), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Entire
}

var cache_Ansi_Codes_Black gopurs_runtime.Value
var once_Ansi_Codes_Black sync.Once
func Get_Ansi_Codes_Black() gopurs_runtime.Value {
	once_Ansi_Codes_Black.Do(func() {
		cache_Ansi_Codes_Black = gopurs_runtime.Value{Type: 9, IntVal: int64(3558611270), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Black
}

var cache_Ansi_Codes_Red gopurs_runtime.Value
var once_Ansi_Codes_Red sync.Once
func Get_Ansi_Codes_Red() gopurs_runtime.Value {
	once_Ansi_Codes_Red.Do(func() {
		cache_Ansi_Codes_Red = gopurs_runtime.Value{Type: 9, IntVal: int64(1965766738), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Red
}

var cache_Ansi_Codes_Green gopurs_runtime.Value
var once_Ansi_Codes_Green sync.Once
func Get_Ansi_Codes_Green() gopurs_runtime.Value {
	once_Ansi_Codes_Green.Do(func() {
		cache_Ansi_Codes_Green = gopurs_runtime.Value{Type: 9, IntVal: int64(1814247066), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Green
}

var cache_Ansi_Codes_Yellow gopurs_runtime.Value
var once_Ansi_Codes_Yellow sync.Once
func Get_Ansi_Codes_Yellow() gopurs_runtime.Value {
	once_Ansi_Codes_Yellow.Do(func() {
		cache_Ansi_Codes_Yellow = gopurs_runtime.Value{Type: 9, IntVal: int64(2306717797), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Yellow
}

var cache_Ansi_Codes_Blue gopurs_runtime.Value
var once_Ansi_Codes_Blue sync.Once
func Get_Ansi_Codes_Blue() gopurs_runtime.Value {
	once_Ansi_Codes_Blue.Do(func() {
		cache_Ansi_Codes_Blue = gopurs_runtime.Value{Type: 9, IntVal: int64(2863668575), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Blue
}

var cache_Ansi_Codes_Magenta gopurs_runtime.Value
var once_Ansi_Codes_Magenta sync.Once
func Get_Ansi_Codes_Magenta() gopurs_runtime.Value {
	once_Ansi_Codes_Magenta.Do(func() {
		cache_Ansi_Codes_Magenta = gopurs_runtime.Value{Type: 9, IntVal: int64(4021052084), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Magenta
}

var cache_Ansi_Codes_Cyan gopurs_runtime.Value
var once_Ansi_Codes_Cyan sync.Once
func Get_Ansi_Codes_Cyan() gopurs_runtime.Value {
	once_Ansi_Codes_Cyan.Do(func() {
		cache_Ansi_Codes_Cyan = gopurs_runtime.Value{Type: 9, IntVal: int64(2389970196), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_Cyan
}

var cache_Ansi_Codes_White gopurs_runtime.Value
var once_Ansi_Codes_White sync.Once
func Get_Ansi_Codes_White() gopurs_runtime.Value {
	once_Ansi_Codes_White.Do(func() {
		cache_Ansi_Codes_White = gopurs_runtime.Value{Type: 9, IntVal: int64(125028454), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_White
}

var cache_Ansi_Codes_BrightBlack gopurs_runtime.Value
var once_Ansi_Codes_BrightBlack sync.Once
func Get_Ansi_Codes_BrightBlack() gopurs_runtime.Value {
	once_Ansi_Codes_BrightBlack.Do(func() {
		cache_Ansi_Codes_BrightBlack = gopurs_runtime.Value{Type: 9, IntVal: int64(1503036932), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_BrightBlack
}

var cache_Ansi_Codes_BrightRed gopurs_runtime.Value
var once_Ansi_Codes_BrightRed sync.Once
func Get_Ansi_Codes_BrightRed() gopurs_runtime.Value {
	once_Ansi_Codes_BrightRed.Do(func() {
		cache_Ansi_Codes_BrightRed = gopurs_runtime.Value{Type: 9, IntVal: int64(2906960400), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_BrightRed
}

var cache_Ansi_Codes_BrightGreen gopurs_runtime.Value
var once_Ansi_Codes_BrightGreen sync.Once
func Get_Ansi_Codes_BrightGreen() gopurs_runtime.Value {
	once_Ansi_Codes_BrightGreen.Do(func() {
		cache_Ansi_Codes_BrightGreen = gopurs_runtime.Value{Type: 9, IntVal: int64(3406067544), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_BrightGreen
}

var cache_Ansi_Codes_BrightYellow gopurs_runtime.Value
var once_Ansi_Codes_BrightYellow sync.Once
func Get_Ansi_Codes_BrightYellow() gopurs_runtime.Value {
	once_Ansi_Codes_BrightYellow.Do(func() {
		cache_Ansi_Codes_BrightYellow = gopurs_runtime.Value{Type: 9, IntVal: int64(3830170535), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_BrightYellow
}

var cache_Ansi_Codes_BrightBlue gopurs_runtime.Value
var once_Ansi_Codes_BrightBlue sync.Once
func Get_Ansi_Codes_BrightBlue() gopurs_runtime.Value {
	once_Ansi_Codes_BrightBlue.Do(func() {
		cache_Ansi_Codes_BrightBlue = gopurs_runtime.Value{Type: 9, IntVal: int64(2903531357), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_BrightBlue
}

var cache_Ansi_Codes_BrightMagenta gopurs_runtime.Value
var once_Ansi_Codes_BrightMagenta sync.Once
func Get_Ansi_Codes_BrightMagenta() gopurs_runtime.Value {
	once_Ansi_Codes_BrightMagenta.Do(func() {
		cache_Ansi_Codes_BrightMagenta = gopurs_runtime.Value{Type: 9, IntVal: int64(3246044598), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_BrightMagenta
}

var cache_Ansi_Codes_BrightCyan gopurs_runtime.Value
var once_Ansi_Codes_BrightCyan sync.Once
func Get_Ansi_Codes_BrightCyan() gopurs_runtime.Value {
	once_Ansi_Codes_BrightCyan.Do(func() {
		cache_Ansi_Codes_BrightCyan = gopurs_runtime.Value{Type: 9, IntVal: int64(4242367702), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_BrightCyan
}

var cache_Ansi_Codes_BrightWhite gopurs_runtime.Value
var once_Ansi_Codes_BrightWhite sync.Once
func Get_Ansi_Codes_BrightWhite() gopurs_runtime.Value {
	once_Ansi_Codes_BrightWhite.Do(func() {
		cache_Ansi_Codes_BrightWhite = gopurs_runtime.Value{Type: 9, IntVal: int64(3712030308), UnsafePtr: nil}
	})
	return cache_Ansi_Codes_BrightWhite
}

var cache_Ansi_Codes_Reset gopurs_runtime.Value
var once_Ansi_Codes_Reset sync.Once
func Get_Ansi_Codes_Reset() gopurs_runtime.Value {
	once_Ansi_Codes_Reset.Do(func() {
		cache_Ansi_Codes_Reset = gopurs_runtime.Value{Type: 9, IntVal: 40780596, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Ansi_Codes_Reset
}

var cache_Ansi_Codes_PMode gopurs_runtime.Value
var once_Ansi_Codes_PMode sync.Once
func Get_Ansi_Codes_PMode() gopurs_runtime.Value {
	once_Ansi_Codes_PMode.Do(func() {
		cache_Ansi_Codes_PMode = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, uint32(value0.IntVal)}))}
})
	})
	return cache_Ansi_Codes_PMode
}

var cache_Ansi_Codes_PForeground gopurs_runtime.Value
var once_Ansi_Codes_PForeground sync.Once
func Get_Ansi_Codes_PForeground() gopurs_runtime.Value {
	once_Ansi_Codes_PForeground.Do(func() {
		cache_Ansi_Codes_PForeground = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3414560906, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PForeground{1, uint32(value0.IntVal)}))}
})
	})
	return cache_Ansi_Codes_PForeground
}

var cache_Ansi_Codes_PBackground gopurs_runtime.Value
var once_Ansi_Codes_PBackground sync.Once
func Get_Ansi_Codes_PBackground() gopurs_runtime.Value {
	once_Ansi_Codes_PBackground.Do(func() {
		cache_Ansi_Codes_PBackground = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 54934463, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PBackground{1, uint32(value0.IntVal)}))}
})
	})
	return cache_Ansi_Codes_PBackground
}

var cache_Ansi_Codes_Up gopurs_runtime.Value
var once_Ansi_Codes_Up sync.Once
func Get_Ansi_Codes_Up() gopurs_runtime.Value {
	once_Ansi_Codes_Up.Do(func() {
		cache_Ansi_Codes_Up = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 4184544292, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Up{1, value0.IntVal}))}
})
	})
	return cache_Ansi_Codes_Up
}

var cache_Ansi_Codes_Down gopurs_runtime.Value
var once_Ansi_Codes_Down sync.Once
func Get_Ansi_Codes_Down() gopurs_runtime.Value {
	once_Ansi_Codes_Down.Do(func() {
		cache_Ansi_Codes_Down = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3383493011, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Down{1, value0.IntVal}))}
})
	})
	return cache_Ansi_Codes_Down
}

var cache_Ansi_Codes_Forward gopurs_runtime.Value
var once_Ansi_Codes_Forward sync.Once
func Get_Ansi_Codes_Forward() gopurs_runtime.Value {
	once_Ansi_Codes_Forward.Do(func() {
		cache_Ansi_Codes_Forward = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2774854970, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Forward{1, value0.IntVal}))}
})
	})
	return cache_Ansi_Codes_Forward
}

var cache_Ansi_Codes_Back gopurs_runtime.Value
var once_Ansi_Codes_Back sync.Once
func Get_Ansi_Codes_Back() gopurs_runtime.Value {
	once_Ansi_Codes_Back.Do(func() {
		cache_Ansi_Codes_Back = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2920501290, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Back{1, value0.IntVal}))}
})
	})
	return cache_Ansi_Codes_Back
}

var cache_Ansi_Codes_NextLine gopurs_runtime.Value
var once_Ansi_Codes_NextLine sync.Once
func Get_Ansi_Codes_NextLine() gopurs_runtime.Value {
	once_Ansi_Codes_NextLine.Do(func() {
		cache_Ansi_Codes_NextLine = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 502677480, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_NextLine{1, value0.IntVal}))}
})
	})
	return cache_Ansi_Codes_NextLine
}

var cache_Ansi_Codes_PreviousLine gopurs_runtime.Value
var once_Ansi_Codes_PreviousLine sync.Once
func Get_Ansi_Codes_PreviousLine() gopurs_runtime.Value {
	once_Ansi_Codes_PreviousLine.Do(func() {
		cache_Ansi_Codes_PreviousLine = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2752787422, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PreviousLine{1, value0.IntVal}))}
})
	})
	return cache_Ansi_Codes_PreviousLine
}

var cache_Ansi_Codes_HorizontalAbsolute gopurs_runtime.Value
var once_Ansi_Codes_HorizontalAbsolute sync.Once
func Get_Ansi_Codes_HorizontalAbsolute() gopurs_runtime.Value {
	once_Ansi_Codes_HorizontalAbsolute.Do(func() {
		cache_Ansi_Codes_HorizontalAbsolute = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3429788168, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_HorizontalAbsolute{1, value0.IntVal}))}
})
	})
	return cache_Ansi_Codes_HorizontalAbsolute
}

var cache_Ansi_Codes_Position gopurs_runtime.Value
var once_Ansi_Codes_Position sync.Once
func Get_Ansi_Codes_Position() gopurs_runtime.Value {
	once_Ansi_Codes_Position.Do(func() {
		cache_Ansi_Codes_Position = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1275819032, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Position{1, value0.IntVal, value1.IntVal}))}
})
})
	})
	return cache_Ansi_Codes_Position
}

var cache_Ansi_Codes_EraseData gopurs_runtime.Value
var once_Ansi_Codes_EraseData sync.Once
func Get_Ansi_Codes_EraseData() gopurs_runtime.Value {
	once_Ansi_Codes_EraseData.Do(func() {
		cache_Ansi_Codes_EraseData = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1092505713, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_EraseData{1, uint32(value0.IntVal)}))}
})
	})
	return cache_Ansi_Codes_EraseData
}

var cache_Ansi_Codes_EraseLine gopurs_runtime.Value
var once_Ansi_Codes_EraseLine sync.Once
func Get_Ansi_Codes_EraseLine() gopurs_runtime.Value {
	once_Ansi_Codes_EraseLine.Do(func() {
		cache_Ansi_Codes_EraseLine = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2025333039, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_EraseLine{1, uint32(value0.IntVal)}))}
})
	})
	return cache_Ansi_Codes_EraseLine
}

var cache_Ansi_Codes_ScrollUp gopurs_runtime.Value
var once_Ansi_Codes_ScrollUp sync.Once
func Get_Ansi_Codes_ScrollUp() gopurs_runtime.Value {
	once_Ansi_Codes_ScrollUp.Do(func() {
		cache_Ansi_Codes_ScrollUp = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1896714441, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_ScrollUp{1, value0.IntVal}))}
})
	})
	return cache_Ansi_Codes_ScrollUp
}

var cache_Ansi_Codes_ScrollDown gopurs_runtime.Value
var once_Ansi_Codes_ScrollDown sync.Once
func Get_Ansi_Codes_ScrollDown() gopurs_runtime.Value {
	once_Ansi_Codes_ScrollDown.Do(func() {
		cache_Ansi_Codes_ScrollDown = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3246667774, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_ScrollDown{1, value0.IntVal}))}
})
	})
	return cache_Ansi_Codes_ScrollDown
}

var cache_Ansi_Codes_Graphics gopurs_runtime.Value
var once_Ansi_Codes_Graphics sync.Once
func Get_Ansi_Codes_Graphics() gopurs_runtime.Value {
	once_Ansi_Codes_Graphics.Do(func() {
		cache_Ansi_Codes_Graphics = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2882975988, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Graphics{1, Rebox_Ansi_Codes_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](value0))}))}
})
	})
	return cache_Ansi_Codes_Graphics
}

var cache_Ansi_Codes_SavePosition gopurs_runtime.Value
var once_Ansi_Codes_SavePosition sync.Once
func Get_Ansi_Codes_SavePosition() gopurs_runtime.Value {
	once_Ansi_Codes_SavePosition.Do(func() {
		cache_Ansi_Codes_SavePosition = gopurs_runtime.Value{Type: 9, IntVal: 3587861369, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Ansi_Codes_SavePosition
}

var cache_Ansi_Codes_RestorePosition gopurs_runtime.Value
var once_Ansi_Codes_RestorePosition sync.Once
func Get_Ansi_Codes_RestorePosition() gopurs_runtime.Value {
	once_Ansi_Codes_RestorePosition.Do(func() {
		cache_Ansi_Codes_RestorePosition = gopurs_runtime.Value{Type: 9, IntVal: 1808899056, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Ansi_Codes_RestorePosition
}

var cache_Ansi_Codes_QueryPosition gopurs_runtime.Value
var once_Ansi_Codes_QueryPosition sync.Once
func Get_Ansi_Codes_QueryPosition() gopurs_runtime.Value {
	once_Ansi_Codes_QueryPosition.Do(func() {
		cache_Ansi_Codes_QueryPosition = gopurs_runtime.Value{Type: 9, IntVal: 815124786, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Ansi_Codes_QueryPosition
}

var cache_Ansi_Codes_HideCursor gopurs_runtime.Value
var once_Ansi_Codes_HideCursor sync.Once
func Get_Ansi_Codes_HideCursor() gopurs_runtime.Value {
	once_Ansi_Codes_HideCursor.Do(func() {
		cache_Ansi_Codes_HideCursor = gopurs_runtime.Value{Type: 9, IntVal: 3874307787, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Ansi_Codes_HideCursor
}

var cache_Ansi_Codes_ShowCursor gopurs_runtime.Value
var once_Ansi_Codes_ShowCursor sync.Once
func Get_Ansi_Codes_ShowCursor() gopurs_runtime.Value {
	once_Ansi_Codes_ShowCursor.Do(func() {
		cache_Ansi_Codes_ShowCursor = gopurs_runtime.Value{Type: 9, IntVal: 2288131880, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Ansi_Codes_ShowCursor
}

var cache_Ansi_Codes_prefix gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("\x1b[", 2)
func Get_Ansi_Codes_prefix() gopurs_runtime.Value {
	return cache_Ansi_Codes_prefix
}

var cache_Ansi_Codes_genericRenderingMode gopurs_runtime.Value
var once_Ansi_Codes_genericRenderingMode sync.Once
func Get_Ansi_Codes_genericRenderingMode() gopurs_runtime.Value {
	once_Ansi_Codes_genericRenderingMode.Do(func() {
		cache_Ansi_Codes_genericRenderingMode = gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_660272253_2818661616((&Constructor_Data_Generic_Rep_Generic[uint32, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t6 gopurs_runtime.Value
{
var __t_tag_0 uint32 = uint32(x_0.IntVal)
_ = __t_tag_0
if (uint32(__t_tag_0) == 2832962756) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}
goto end_branch_6
} else {

}
}
{
var __t_tag_1 uint32 = uint32(x_0.IntVal)
_ = __t_tag_1
if (uint32(__t_tag_1) == 3080734401) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}
goto end_branch_6
} else {

}
}
{
var __t_tag_2 uint32 = uint32(x_0.IntVal)
_ = __t_tag_2
if (uint32(__t_tag_2) == 3170196251) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}
goto end_branch_6
} else {

}
}
{
var __t_tag_3 uint32 = uint32(x_0.IntVal)
_ = __t_tag_3
if (uint32(__t_tag_3) == 3481139591) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}
goto end_branch_6
} else {

}
}
{
var __t_tag_4 uint32 = uint32(x_0.IntVal)
_ = __t_tag_4
if (uint32(__t_tag_4) == 1914318769) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}
goto end_branch_6
} else {

}
}
{
var __t_tag_5 uint32 = uint32(x_0.IntVal)
_ = __t_tag_5
if (uint32(__t_tag_5) == 2281939432) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}
goto end_branch_6
} else {

}
}
{
__t6 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_6:
return __t6
}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t19 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 3478632216) {
__t19 = gopurs_runtime.Value{Type: 9, IntVal: int64(2832962756), UnsafePtr: nil}
goto end_branch_19
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 492034566) {
var __t18 gopurs_runtime.Value
{
var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
_ = __t_tag_7
if (__t_tag_7.Type == 9 && __t_tag_7.IntVal == 3478632216) {
__t18 = gopurs_runtime.Value{Type: 9, IntVal: int64(3080734401), UnsafePtr: nil}
goto end_branch_18
} else {

}
}
{
var __t_tag_8 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
_ = __t_tag_8
if (__t_tag_8.Type == 9 && __t_tag_8.IntVal == 492034566) {
var __t17 gopurs_runtime.Value
{
var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_9
if (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 3478632216) {
__t17 = gopurs_runtime.Value{Type: 9, IntVal: int64(3170196251), UnsafePtr: nil}
goto end_branch_17
} else {

}
}
{
var __t_tag_10 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_10
if (__t_tag_10.Type == 9 && __t_tag_10.IntVal == 492034566) {
var __t16 gopurs_runtime.Value
{
var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_11
if (__t_tag_11.Type == 9 && __t_tag_11.IntVal == 3478632216) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: int64(3481139591), UnsafePtr: nil}
goto end_branch_16
} else {

}
}
{
var __t_tag_12 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_12
if (__t_tag_12.Type == 9 && __t_tag_12.IntVal == 492034566) {
var __t15 gopurs_runtime.Value
{
var __t_tag_13 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_13
if (__t_tag_13.Type == 9 && __t_tag_13.IntVal == 3478632216) {
__t15 = gopurs_runtime.Value{Type: 9, IntVal: int64(1914318769), UnsafePtr: nil}
goto end_branch_15
} else {

}
}
{
var __t_tag_14 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_14
if (__t_tag_14.Type == 9 && __t_tag_14.IntVal == 492034566) {
__t15 = gopurs_runtime.Value{Type: 9, IntVal: int64(2281939432), UnsafePtr: nil}
goto end_branch_15
} else {

}
}
{
__t15 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_15:
__t16 = __t15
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
__t18 = __t17
goto end_branch_18
} else {

}
}
{
__t18 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_18:
__t19 = __t18
goto end_branch_19
} else {

}
}
{
__t19 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_19:
return __t19
})})))}
	})
	return cache_Ansi_Codes_genericRenderingMode
}

var cache_Ansi_Codes_showRenderingMode gopurs_runtime.Value
var once_Ansi_Codes_showRenderingMode sync.Once
func Get_Ansi_Codes_showRenderingMode() gopurs_runtime.Value {
	once_Ansi_Codes_showRenderingMode.Do(func() {
		cache_Ansi_Codes_showRenderingMode = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1209612131_1386611502((&Constructor_Data_Show_Show[uint32]{1, gopurs_runtime.Apply2(Get_Data_Show_Generic_genericShow(), gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_660272253_2818661616(Rebox_Ansi_Codes_2818661616_660272253(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Ansi_Codes_genericRenderingMode()))))}, Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Bold", 4)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Dim", 3)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Italic", 6)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Underline", 9)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Inverse", 7)
}))), Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Strikethrough", 13)
})))))))))})))}
	})
	return cache_Ansi_Codes_showRenderingMode
}

var cache_Ansi_Codes_genericGraphicsParam gopurs_runtime.Value
var once_Ansi_Codes_genericGraphicsParam sync.Once
func Get_Ansi_Codes_genericGraphicsParam() gopurs_runtime.Value {
	once_Ansi_Codes_genericGraphicsParam.Do(func() {
		cache_Ansi_Codes_genericGraphicsParam = gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 40780596) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1107598066) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0), UnsafePtr: nil}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3414560906) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_PForeground)(x_0.UnsafePtr).V0), UnsafePtr: nil}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 54934463) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_PBackground)(x_0.UnsafePtr).V0), UnsafePtr: nil}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t7 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 3478632216) {
__t7 = gopurs_runtime.Value{Type: 9, IntVal: 40780596, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_7
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 492034566) {
var __t6 gopurs_runtime.Value
{
var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
_ = __t_tag_1
if (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 3478632216) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: 1107598066, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PMode{1, uint32((*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.IntVal)}))}
goto end_branch_6
} else {

}
}
{
var __t_tag_2 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
_ = __t_tag_2
if (__t_tag_2.Type == 9 && __t_tag_2.IntVal == 492034566) {
var __t5 gopurs_runtime.Value
{
var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_3
if (__t_tag_3.Type == 9 && __t_tag_3.IntVal == 3478632216) {
__t5 = gopurs_runtime.Value{Type: 9, IntVal: 3414560906, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PForeground{1, uint32((*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.IntVal)}))}
goto end_branch_5
} else {

}
}
{
var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_4
if (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 492034566) {
__t5 = gopurs_runtime.Value{Type: 9, IntVal: 54934463, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PBackground{1, uint32((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.IntVal)}))}
goto end_branch_5
} else {

}
}
{
__t5 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_5:
__t6 = __t5
goto end_branch_6
} else {

}
}
{
__t6 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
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
return __t7
})}))}
	})
	return cache_Ansi_Codes_genericGraphicsParam
}

var cache_Ansi_Codes_genericEscapeCode gopurs_runtime.Value
var once_Ansi_Codes_genericEscapeCode sync.Once
func Get_Ansi_Codes_genericEscapeCode() gopurs_runtime.Value {
	once_Ansi_Codes_genericEscapeCode.Do(func() {
		cache_Ansi_Codes_genericEscapeCode = gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 4184544292) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int((*Constructor_Ansi_Codes_Up)(x_0.UnsafePtr).V0)}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3383493011) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int((*Constructor_Ansi_Codes_Down)(x_0.UnsafePtr).V0)}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2774854970) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int((*Constructor_Ansi_Codes_Forward)(x_0.UnsafePtr).V0)}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2920501290) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int((*Constructor_Ansi_Codes_Back)(x_0.UnsafePtr).V0)}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 502677480) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int((*Constructor_Ansi_Codes_NextLine)(x_0.UnsafePtr).V0)}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2752787422) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int((*Constructor_Ansi_Codes_PreviousLine)(x_0.UnsafePtr).V0)}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3429788168) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int((*Constructor_Ansi_Codes_HorizontalAbsolute)(x_0.UnsafePtr).V0)}))}}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1275819032) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1171963320, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Product[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int((*Constructor_Ansi_Codes_Position)(x_0.UnsafePtr).V0), gopurs_runtime.Int((*Constructor_Ansi_Codes_Position)(x_0.UnsafePtr).V1)}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1092505713) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_EraseData)(x_0.UnsafePtr).V0), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2025333039) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_EraseLine)(x_0.UnsafePtr).V0), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1896714441) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int((*Constructor_Ansi_Codes_ScrollUp)(x_0.UnsafePtr).V0)}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3246667774) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int((*Constructor_Ansi_Codes_ScrollDown)(x_0.UnsafePtr).V0)}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2882975988) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3123684004_1293498952((*Constructor_Ansi_Codes_Graphics)(x_0.UnsafePtr).V0))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3587861369) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1808899056) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 815124786) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3874307787) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2288131880) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_0
} else {

}
}
{
__t0 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t49 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 3478632216) {
__t49 = gopurs_runtime.Value{Type: 9, IntVal: 4184544292, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Up{1, (*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.IntVal}))}
goto end_branch_49
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 492034566) {
var __t48 gopurs_runtime.Value
{
var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
_ = __t_tag_1
if (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 3478632216) {
__t48 = gopurs_runtime.Value{Type: 9, IntVal: 3383493011, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Down{1, (*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.IntVal}))}
goto end_branch_48
} else {

}
}
{
var __t_tag_2 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
_ = __t_tag_2
if (__t_tag_2.Type == 9 && __t_tag_2.IntVal == 492034566) {
var __t47 gopurs_runtime.Value
{
var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_3
if (__t_tag_3.Type == 9 && __t_tag_3.IntVal == 3478632216) {
__t47 = gopurs_runtime.Value{Type: 9, IntVal: 2774854970, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Forward{1, (*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.IntVal}))}
goto end_branch_47
} else {

}
}
{
var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_4
if (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 492034566) {
var __t46 gopurs_runtime.Value
{
var __t_tag_5 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_5
if (__t_tag_5.Type == 9 && __t_tag_5.IntVal == 3478632216) {
__t46 = gopurs_runtime.Value{Type: 9, IntVal: 2920501290, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Back{1, (*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.IntVal}))}
goto end_branch_46
} else {

}
}
{
var __t_tag_6 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_6
if (__t_tag_6.Type == 9 && __t_tag_6.IntVal == 492034566) {
var __t45 gopurs_runtime.Value
{
var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_7
if (__t_tag_7.Type == 9 && __t_tag_7.IntVal == 3478632216) {
__t45 = gopurs_runtime.Value{Type: 9, IntVal: 502677480, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_NextLine{1, (*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.IntVal}))}
goto end_branch_45
} else {

}
}
{
var __t_tag_8 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_8
if (__t_tag_8.Type == 9 && __t_tag_8.IntVal == 492034566) {
var __t44 gopurs_runtime.Value
{
var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_9
if (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 3478632216) {
__t44 = gopurs_runtime.Value{Type: 9, IntVal: 2752787422, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_PreviousLine{1, (*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.IntVal}))}
goto end_branch_44
} else {

}
}
{
var __t_tag_10 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_10
if (__t_tag_10.Type == 9 && __t_tag_10.IntVal == 492034566) {
var __t43 gopurs_runtime.Value
{
var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_11
if (__t_tag_11.Type == 9 && __t_tag_11.IntVal == 3478632216) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: 3429788168, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_HorizontalAbsolute{1, (*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.IntVal}))}
goto end_branch_43
} else {

}
}
{
var __t_tag_12 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_12
if (__t_tag_12.Type == 9 && __t_tag_12.IntVal == 492034566) {
var __t42 gopurs_runtime.Value
{
var __t_tag_13 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_13
if (__t_tag_13.Type == 9 && __t_tag_13.IntVal == 3478632216) {
__t42 = gopurs_runtime.Value{Type: 9, IntVal: 1275819032, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Position{1, (*Constructor_Data_Generic_Rep_Product[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.IntVal, (*Constructor_Data_Generic_Rep_Product[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V1.IntVal}))}
goto end_branch_42
} else {

}
}
{
var __t_tag_14 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_14
if (__t_tag_14.Type == 9 && __t_tag_14.IntVal == 492034566) {
var __t41 gopurs_runtime.Value
{
var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_15
if (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 3478632216) {
__t41 = gopurs_runtime.Value{Type: 9, IntVal: 1092505713, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_EraseData{1, uint32((*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.IntVal)}))}
goto end_branch_41
} else {

}
}
{
var __t_tag_16 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_16
if (__t_tag_16.Type == 9 && __t_tag_16.IntVal == 492034566) {
var __t40 gopurs_runtime.Value
{
var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_17
if (__t_tag_17.Type == 9 && __t_tag_17.IntVal == 3478632216) {
__t40 = gopurs_runtime.Value{Type: 9, IntVal: 2025333039, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_EraseLine{1, uint32((*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.IntVal)}))}
goto end_branch_40
} else {

}
}
{
var __t_tag_18 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_18
if (__t_tag_18.Type == 9 && __t_tag_18.IntVal == 492034566) {
var __t39 gopurs_runtime.Value
{
var __t_tag_19 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_19
if (__t_tag_19.Type == 9 && __t_tag_19.IntVal == 3478632216) {
__t39 = gopurs_runtime.Value{Type: 9, IntVal: 1896714441, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_ScrollUp{1, (*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.IntVal}))}
goto end_branch_39
} else {

}
}
{
var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_20
if (__t_tag_20.Type == 9 && __t_tag_20.IntVal == 492034566) {
var __t38 gopurs_runtime.Value
{
var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_21
if (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 3478632216) {
__t38 = gopurs_runtime.Value{Type: 9, IntVal: 3246667774, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_ScrollDown{1, (*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.IntVal}))}
goto end_branch_38
} else {

}
}
{
var __t_tag_22 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_22
if (__t_tag_22.Type == 9 && __t_tag_22.IntVal == 492034566) {
var __t37 gopurs_runtime.Value
{
var __t_tag_23 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_23
if (__t_tag_23.Type == 9 && __t_tag_23.IntVal == 3478632216) {
__t37 = gopurs_runtime.Value{Type: 9, IntVal: 2882975988, UnsafePtr: unsafe.Pointer((&Constructor_Ansi_Codes_Graphics{1, Rebox_Ansi_Codes_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]]((*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0))}))}
goto end_branch_37
} else {

}
}
{
var __t_tag_24 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_24
if (__t_tag_24.Type == 9 && __t_tag_24.IntVal == 492034566) {
var __t36 gopurs_runtime.Value
{
var __t_tag_25 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_25
if (__t_tag_25.Type == 9 && __t_tag_25.IntVal == 3478632216) {
__t36 = gopurs_runtime.Value{Type: 9, IntVal: 3587861369, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_36
} else {

}
}
{
var __t_tag_26 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_26
if (__t_tag_26.Type == 9 && __t_tag_26.IntVal == 492034566) {
var __t35 gopurs_runtime.Value
{
var __t_tag_27 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_27
if (__t_tag_27.Type == 9 && __t_tag_27.IntVal == 3478632216) {
__t35 = gopurs_runtime.Value{Type: 9, IntVal: 1808899056, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_35
} else {

}
}
{
var __t_tag_28 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_28
if (__t_tag_28.Type == 9 && __t_tag_28.IntVal == 492034566) {
var __t34 gopurs_runtime.Value
{
var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_29
if (__t_tag_29.Type == 9 && __t_tag_29.IntVal == 3478632216) {
__t34 = gopurs_runtime.Value{Type: 9, IntVal: 815124786, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_34
} else {

}
}
{
var __t_tag_30 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_30
if (__t_tag_30.Type == 9 && __t_tag_30.IntVal == 492034566) {
var __t33 gopurs_runtime.Value
{
var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_31
if (__t_tag_31.Type == 9 && __t_tag_31.IntVal == 3478632216) {
__t33 = gopurs_runtime.Value{Type: 9, IntVal: 3874307787, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_33
} else {

}
}
{
var __t_tag_32 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_32
if (__t_tag_32.Type == 9 && __t_tag_32.IntVal == 492034566) {
__t33 = gopurs_runtime.Value{Type: 9, IntVal: 2288131880, UnsafePtr: unsafe.Pointer(nil)}
goto end_branch_33
} else {

}
}
{
__t33 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_33:
__t34 = __t33
goto end_branch_34
} else {

}
}
{
__t34 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_34:
__t35 = __t34
goto end_branch_35
} else {

}
}
{
__t35 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_35:
__t36 = __t35
goto end_branch_36
} else {

}
}
{
__t36 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_36:
__t37 = __t36
goto end_branch_37
} else {

}
}
{
__t37 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_37:
__t38 = __t37
goto end_branch_38
} else {

}
}
{
__t38 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_38:
__t39 = __t38
goto end_branch_39
} else {

}
}
{
__t39 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_39:
__t40 = __t39
goto end_branch_40
} else {

}
}
{
__t40 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_40:
__t41 = __t40
goto end_branch_41
} else {

}
}
{
__t41 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_41:
__t42 = __t41
goto end_branch_42
} else {

}
}
{
__t42 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_42:
__t43 = __t42
goto end_branch_43
} else {

}
}
{
__t43 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_43:
__t44 = __t43
goto end_branch_44
} else {

}
}
{
__t44 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_44:
__t45 = __t44
goto end_branch_45
} else {

}
}
{
__t45 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_45:
__t46 = __t45
goto end_branch_46
} else {

}
}
{
__t46 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_46:
__t47 = __t46
goto end_branch_47
} else {

}
}
{
__t47 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_47:
__t48 = __t47
goto end_branch_48
} else {

}
}
{
__t48 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_48:
__t49 = __t48
goto end_branch_49
} else {

}
}
{
__t49 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_49:
return __t49
})}))}
	})
	return cache_Ansi_Codes_genericEscapeCode
}

var cache_Ansi_Codes_genericEraseParam gopurs_runtime.Value
var once_Ansi_Codes_genericEraseParam sync.Once
func Get_Ansi_Codes_genericEraseParam() gopurs_runtime.Value {
	once_Ansi_Codes_genericEraseParam.Do(func() {
		cache_Ansi_Codes_genericEraseParam = gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_660272253_2818661616((&Constructor_Data_Generic_Rep_Generic[uint32, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t3 gopurs_runtime.Value
{
var __t_tag_0 uint32 = uint32(x_0.IntVal)
_ = __t_tag_0
if (uint32(__t_tag_0) == 3316178357) {
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}
goto end_branch_3
} else {

}
}
{
var __t_tag_1 uint32 = uint32(x_0.IntVal)
_ = __t_tag_1
if (uint32(__t_tag_1) == 4063976830) {
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}
goto end_branch_3
} else {

}
}
{
var __t_tag_2 uint32 = uint32(x_0.IntVal)
_ = __t_tag_2
if (uint32(__t_tag_2) == 3614722912) {
__t3 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}
goto end_branch_3
} else {

}
}
{
__t3 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t7 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 3478632216) {
__t7 = gopurs_runtime.Value{Type: 9, IntVal: int64(3316178357), UnsafePtr: nil}
goto end_branch_7
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 492034566) {
var __t6 gopurs_runtime.Value
{
var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
_ = __t_tag_4
if (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 3478632216) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(4063976830), UnsafePtr: nil}
goto end_branch_6
} else {

}
}
{
var __t_tag_5 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
_ = __t_tag_5
if (__t_tag_5.Type == 9 && __t_tag_5.IntVal == 492034566) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(3614722912), UnsafePtr: nil}
goto end_branch_6
} else {

}
}
{
__t6 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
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
return __t7
})})))}
	})
	return cache_Ansi_Codes_genericEraseParam
}

var cache_Ansi_Codes_showEraseParam gopurs_runtime.Value
var once_Ansi_Codes_showEraseParam sync.Once
func Get_Ansi_Codes_showEraseParam() gopurs_runtime.Value {
	once_Ansi_Codes_showEraseParam.Do(func() {
		cache_Ansi_Codes_showEraseParam = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1209612131_1386611502((&Constructor_Data_Show_Show[uint32]{1, gopurs_runtime.Apply2(Get_Data_Show_Generic_genericShow(), gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_660272253_2818661616(Rebox_Ansi_Codes_2818661616_660272253(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Ansi_Codes_genericEraseParam()))))}, Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("ToEnd", 5)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("FromBeginning", 13)
}))), Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Entire", 6)
}))))))})))}
	})
	return cache_Ansi_Codes_showEraseParam
}

var cache_Ansi_Codes_genericShowConstructor2 gopurs_runtime.Value
var once_Ansi_Codes_genericShowConstructor2 sync.Once
func Get_Ansi_Codes_genericShowConstructor2() gopurs_runtime.Value {
	once_Ansi_Codes_genericShowConstructor2.Do(func() {
		cache_Ansi_Codes_genericShowConstructor2 = gopurs_runtime.Apply(Get_Data_Show_Generic_genericShowConstructor(), Call_Data_Show_Generic_genericShowArgsArgument(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1209612131_1386611502(Rebox_Ansi_Codes_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Ansi_Codes_showEraseParam()))))}))
	})
	return cache_Ansi_Codes_genericShowConstructor2
}

var cache_Ansi_Codes_genericColor gopurs_runtime.Value
var once_Ansi_Codes_genericColor sync.Once
func Get_Ansi_Codes_genericColor() gopurs_runtime.Value {
	once_Ansi_Codes_genericColor.Do(func() {
		cache_Ansi_Codes_genericColor = gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_660272253_2818661616((&Constructor_Data_Generic_Rep_Generic[uint32, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t16 gopurs_runtime.Value
{
var __t_tag_0 uint32 = uint32(x_0.IntVal)
_ = __t_tag_0
if (uint32(__t_tag_0) == 3558611270) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_1 uint32 = uint32(x_0.IntVal)
_ = __t_tag_1
if (uint32(__t_tag_1) == 1965766738) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_2 uint32 = uint32(x_0.IntVal)
_ = __t_tag_2
if (uint32(__t_tag_2) == 1814247066) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_3 uint32 = uint32(x_0.IntVal)
_ = __t_tag_3
if (uint32(__t_tag_3) == 2306717797) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_4 uint32 = uint32(x_0.IntVal)
_ = __t_tag_4
if (uint32(__t_tag_4) == 2863668575) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_5 uint32 = uint32(x_0.IntVal)
_ = __t_tag_5
if (uint32(__t_tag_5) == 4021052084) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_6 uint32 = uint32(x_0.IntVal)
_ = __t_tag_6
if (uint32(__t_tag_6) == 2389970196) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_7 uint32 = uint32(x_0.IntVal)
_ = __t_tag_7
if (uint32(__t_tag_7) == 125028454) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_8 uint32 = uint32(x_0.IntVal)
_ = __t_tag_8
if (uint32(__t_tag_8) == 1503036932) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_9 uint32 = uint32(x_0.IntVal)
_ = __t_tag_9
if (uint32(__t_tag_9) == 2906960400) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_10 uint32 = uint32(x_0.IntVal)
_ = __t_tag_10
if (uint32(__t_tag_10) == 3406067544) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_11 uint32 = uint32(x_0.IntVal)
_ = __t_tag_11
if (uint32(__t_tag_11) == 3830170535) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_12 uint32 = uint32(x_0.IntVal)
_ = __t_tag_12
if (uint32(__t_tag_12) == 2903531357) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_13 uint32 = uint32(x_0.IntVal)
_ = __t_tag_13
if (uint32(__t_tag_13) == 3246044598) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_14 uint32 = uint32(x_0.IntVal)
_ = __t_tag_14
if (uint32(__t_tag_14) == 4242367702) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
var __t_tag_15 uint32 = uint32(x_0.IntVal)
_ = __t_tag_15
if (uint32(__t_tag_15) == 3712030308) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(1454898258), UnsafePtr: nil}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}}))}
goto end_branch_16
} else {

}
}
{
__t16 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_16:
return __t16
}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t59 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 3478632216) {
__t59 = gopurs_runtime.Value{Type: 9, IntVal: int64(3558611270), UnsafePtr: nil}
goto end_branch_59
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 492034566) {
var __t58 gopurs_runtime.Value
{
var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
_ = __t_tag_17
if (__t_tag_17.Type == 9 && __t_tag_17.IntVal == 3478632216) {
__t58 = gopurs_runtime.Value{Type: 9, IntVal: int64(1965766738), UnsafePtr: nil}
goto end_branch_58
} else {

}
}
{
var __t_tag_18 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
_ = __t_tag_18
if (__t_tag_18.Type == 9 && __t_tag_18.IntVal == 492034566) {
var __t57 gopurs_runtime.Value
{
var __t_tag_19 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_19
if (__t_tag_19.Type == 9 && __t_tag_19.IntVal == 3478632216) {
__t57 = gopurs_runtime.Value{Type: 9, IntVal: int64(1814247066), UnsafePtr: nil}
goto end_branch_57
} else {

}
}
{
var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_20
if (__t_tag_20.Type == 9 && __t_tag_20.IntVal == 492034566) {
var __t56 gopurs_runtime.Value
{
var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_21
if (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 3478632216) {
__t56 = gopurs_runtime.Value{Type: 9, IntVal: int64(2306717797), UnsafePtr: nil}
goto end_branch_56
} else {

}
}
{
var __t_tag_22 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_22
if (__t_tag_22.Type == 9 && __t_tag_22.IntVal == 492034566) {
var __t55 gopurs_runtime.Value
{
var __t_tag_23 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_23
if (__t_tag_23.Type == 9 && __t_tag_23.IntVal == 3478632216) {
__t55 = gopurs_runtime.Value{Type: 9, IntVal: int64(2863668575), UnsafePtr: nil}
goto end_branch_55
} else {

}
}
{
var __t_tag_24 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_24
if (__t_tag_24.Type == 9 && __t_tag_24.IntVal == 492034566) {
var __t54 gopurs_runtime.Value
{
var __t_tag_25 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_25
if (__t_tag_25.Type == 9 && __t_tag_25.IntVal == 3478632216) {
__t54 = gopurs_runtime.Value{Type: 9, IntVal: int64(4021052084), UnsafePtr: nil}
goto end_branch_54
} else {

}
}
{
var __t_tag_26 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_26
if (__t_tag_26.Type == 9 && __t_tag_26.IntVal == 492034566) {
var __t53 gopurs_runtime.Value
{
var __t_tag_27 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_27
if (__t_tag_27.Type == 9 && __t_tag_27.IntVal == 3478632216) {
__t53 = gopurs_runtime.Value{Type: 9, IntVal: int64(2389970196), UnsafePtr: nil}
goto end_branch_53
} else {

}
}
{
var __t_tag_28 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_28
if (__t_tag_28.Type == 9 && __t_tag_28.IntVal == 492034566) {
var __t52 gopurs_runtime.Value
{
var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_29
if (__t_tag_29.Type == 9 && __t_tag_29.IntVal == 3478632216) {
__t52 = gopurs_runtime.Value{Type: 9, IntVal: int64(125028454), UnsafePtr: nil}
goto end_branch_52
} else {

}
}
{
var __t_tag_30 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_30
if (__t_tag_30.Type == 9 && __t_tag_30.IntVal == 492034566) {
var __t51 gopurs_runtime.Value
{
var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_31
if (__t_tag_31.Type == 9 && __t_tag_31.IntVal == 3478632216) {
__t51 = gopurs_runtime.Value{Type: 9, IntVal: int64(1503036932), UnsafePtr: nil}
goto end_branch_51
} else {

}
}
{
var __t_tag_32 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_32
if (__t_tag_32.Type == 9 && __t_tag_32.IntVal == 492034566) {
var __t50 gopurs_runtime.Value
{
var __t_tag_33 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_33
if (__t_tag_33.Type == 9 && __t_tag_33.IntVal == 3478632216) {
__t50 = gopurs_runtime.Value{Type: 9, IntVal: int64(2906960400), UnsafePtr: nil}
goto end_branch_50
} else {

}
}
{
var __t_tag_34 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_34
if (__t_tag_34.Type == 9 && __t_tag_34.IntVal == 492034566) {
var __t49 gopurs_runtime.Value
{
var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_35
if (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 3478632216) {
__t49 = gopurs_runtime.Value{Type: 9, IntVal: int64(3406067544), UnsafePtr: nil}
goto end_branch_49
} else {

}
}
{
var __t_tag_36 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_36
if (__t_tag_36.Type == 9 && __t_tag_36.IntVal == 492034566) {
var __t48 gopurs_runtime.Value
{
var __t_tag_37 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_37
if (__t_tag_37.Type == 9 && __t_tag_37.IntVal == 3478632216) {
__t48 = gopurs_runtime.Value{Type: 9, IntVal: int64(3830170535), UnsafePtr: nil}
goto end_branch_48
} else {

}
}
{
var __t_tag_38 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_38
if (__t_tag_38.Type == 9 && __t_tag_38.IntVal == 492034566) {
var __t47 gopurs_runtime.Value
{
var __t_tag_39 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_39
if (__t_tag_39.Type == 9 && __t_tag_39.IntVal == 3478632216) {
__t47 = gopurs_runtime.Value{Type: 9, IntVal: int64(2903531357), UnsafePtr: nil}
goto end_branch_47
} else {

}
}
{
var __t_tag_40 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_40
if (__t_tag_40.Type == 9 && __t_tag_40.IntVal == 492034566) {
var __t46 gopurs_runtime.Value
{
var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_41
if (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 3478632216) {
__t46 = gopurs_runtime.Value{Type: 9, IntVal: int64(3246044598), UnsafePtr: nil}
goto end_branch_46
} else {

}
}
{
var __t_tag_42 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_42
if (__t_tag_42.Type == 9 && __t_tag_42.IntVal == 492034566) {
var __t45 gopurs_runtime.Value
{
var __t_tag_43 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_43
if (__t_tag_43.Type == 9 && __t_tag_43.IntVal == 3478632216) {
__t45 = gopurs_runtime.Value{Type: 9, IntVal: int64(4242367702), UnsafePtr: nil}
goto end_branch_45
} else {

}
}
{
var __t_tag_44 gopurs_runtime.Value = (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0.UnsafePtr).V0
_ = __t_tag_44
if (__t_tag_44.Type == 9 && __t_tag_44.IntVal == 492034566) {
__t45 = gopurs_runtime.Value{Type: 9, IntVal: int64(3712030308), UnsafePtr: nil}
goto end_branch_45
} else {

}
}
{
__t45 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_45:
__t46 = __t45
goto end_branch_46
} else {

}
}
{
__t46 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_46:
__t47 = __t46
goto end_branch_47
} else {

}
}
{
__t47 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_47:
__t48 = __t47
goto end_branch_48
} else {

}
}
{
__t48 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_48:
__t49 = __t48
goto end_branch_49
} else {

}
}
{
__t49 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_49:
__t50 = __t49
goto end_branch_50
} else {

}
}
{
__t50 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_50:
__t51 = __t50
goto end_branch_51
} else {

}
}
{
__t51 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_51:
__t52 = __t51
goto end_branch_52
} else {

}
}
{
__t52 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_52:
__t53 = __t52
goto end_branch_53
} else {

}
}
{
__t53 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_53:
__t54 = __t53
goto end_branch_54
} else {

}
}
{
__t54 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_54:
__t55 = __t54
goto end_branch_55
} else {

}
}
{
__t55 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_55:
__t56 = __t55
goto end_branch_56
} else {

}
}
{
__t56 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_56:
__t57 = __t56
goto end_branch_57
} else {

}
}
{
__t57 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_57:
__t58 = __t57
goto end_branch_58
} else {

}
}
{
__t58 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_58:
__t59 = __t58
goto end_branch_59
} else {

}
}
{
__t59 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_59:
return __t59
})})))}
	})
	return cache_Ansi_Codes_genericColor
}

var cache_Ansi_Codes_showColor gopurs_runtime.Value
var once_Ansi_Codes_showColor sync.Once
func Get_Ansi_Codes_showColor() gopurs_runtime.Value {
	once_Ansi_Codes_showColor.Do(func() {
		cache_Ansi_Codes_showColor = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1209612131_1386611502((&Constructor_Data_Show_Show[uint32]{1, gopurs_runtime.Apply2(Get_Data_Show_Generic_genericShow(), gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_660272253_2818661616(Rebox_Ansi_Codes_2818661616_660272253(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Ansi_Codes_genericColor()))))}, Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Black", 5)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Red", 3)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Green", 5)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Yellow", 6)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Blue", 4)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Magenta", 7)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Cyan", 4)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("White", 5)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("BrightBlack", 11)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("BrightRed", 9)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("BrightGreen", 11)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("BrightYellow", 12)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("BrightBlue", 10)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("BrightMagenta", 13)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("BrightCyan", 10)
}))), Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("BrightWhite", 11)
})))))))))))))))))))})))}
	})
	return cache_Ansi_Codes_showColor
}

var cache_Ansi_Codes_genericShowConstructor3 gopurs_runtime.Value
var once_Ansi_Codes_genericShowConstructor3 sync.Once
func Get_Ansi_Codes_genericShowConstructor3() gopurs_runtime.Value {
	once_Ansi_Codes_genericShowConstructor3.Do(func() {
		cache_Ansi_Codes_genericShowConstructor3 = gopurs_runtime.Apply(Get_Data_Show_Generic_genericShowConstructor(), Call_Data_Show_Generic_genericShowArgsArgument(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1209612131_1386611502(Rebox_Ansi_Codes_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Ansi_Codes_showColor()))))}))
	})
	return cache_Ansi_Codes_genericShowConstructor3
}

var cache_Ansi_Codes_showGraphicsParam gopurs_runtime.Value
var once_Ansi_Codes_showGraphicsParam sync.Once
func Get_Ansi_Codes_showGraphicsParam() gopurs_runtime.Value {
	once_Ansi_Codes_showGraphicsParam.Do(func() {
		cache_Ansi_Codes_showGraphicsParam = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Apply2(Get_Data_Show_Generic_genericShow(), gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Ansi_Codes_genericGraphicsParam()))}, Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Reset", 5)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Call_Data_Show_Generic_genericShowArgsArgument(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1209612131_1386611502(Rebox_Ansi_Codes_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Ansi_Codes_showRenderingMode()))))}), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("PMode", 5)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Call_Data_Show_Generic_genericShowArgsArgument(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1209612131_1386611502(Rebox_Ansi_Codes_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Ansi_Codes_showColor()))))}), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("PForeground", 11)
}))), Call_Data_Show_Generic_genericShowConstructor(Call_Data_Show_Generic_genericShowArgsArgument(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1209612131_1386611502(Rebox_Ansi_Codes_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Ansi_Codes_showColor()))))}), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("PBackground", 11)
})))))))}))}
	})
	return cache_Ansi_Codes_showGraphicsParam
}

var cache_Ansi_Codes_showEscapeCode gopurs_runtime.Value
var once_Ansi_Codes_showEscapeCode sync.Once
func Get_Ansi_Codes_showEscapeCode() gopurs_runtime.Value {
	once_Ansi_Codes_showEscapeCode.Do(func() {
		cache_Ansi_Codes_showEscapeCode = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Apply2(Get_Data_Show_Generic_genericShow(), gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Ansi_Codes_genericEscapeCode()))}, Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Get_Ansi_Codes_genericShowArgsArgument(), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Up", 2)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Get_Ansi_Codes_genericShowArgsArgument(), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Down", 4)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Get_Ansi_Codes_genericShowArgsArgument(), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Forward", 7)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Get_Ansi_Codes_genericShowArgsArgument(), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Back", 4)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Get_Ansi_Codes_genericShowArgsArgument(), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("NextLine", 8)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Get_Ansi_Codes_genericShowArgsArgument(), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("PreviousLine", 12)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Get_Ansi_Codes_genericShowArgsArgument(), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("HorizontalAbsolute", 18)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Call_Data_Show_Generic_genericShowArgsProduct(Get_Ansi_Codes_genericShowArgsArgument(), Get_Ansi_Codes_genericShowArgsArgument()), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Position", 8)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Call_Data_Show_Generic_genericShowArgsArgument(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1209612131_1386611502(Rebox_Ansi_Codes_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Ansi_Codes_showEraseParam()))))}), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("EraseData", 9)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Call_Data_Show_Generic_genericShowArgsArgument(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1209612131_1386611502(Rebox_Ansi_Codes_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Ansi_Codes_showEraseParam()))))}), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("EraseLine", 9)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Get_Ansi_Codes_genericShowArgsArgument(), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("ScrollUp", 8)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Get_Ansi_Codes_genericShowArgsArgument(), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("ScrollDown", 10)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(Call_Data_Show_Generic_genericShowArgsArgument(Call_Data_List_Types_showNonEmptyList(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Ansi_Codes_showGraphicsParam()))})), gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("Graphics", 8)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("SavePosition", 12)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("RestorePosition", 15)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("QueryPosition", 13)
}))), Call_Data_Show_Generic_genericShowSum(Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("HideCursor", 10)
}))), Call_Data_Show_Generic_genericShowConstructor(gopurs_runtime.Value{Type: 9, IntVal: 1968625250, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_127695515_242610358(Rebox_Ansi_Codes_242610358_127695515(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]](Get_Data_Show_Generic_genericShowArgsNoArguments()))))}, gopurs_runtime.RecordShape1(GopursRecordKeys_416e73695f436f646573_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.StrWithCodeUnits("ShowCursor", 10)
})))))))))))))))))))))}))}
	})
	return cache_Ansi_Codes_showEscapeCode
}

var cache_Ansi_Codes_eraseParamToString gopurs_runtime.Value
var once_Ansi_Codes_eraseParamToString sync.Once
func Get_Ansi_Codes_eraseParamToString() gopurs_runtime.Value {
	once_Ansi_Codes_eraseParamToString.Do(func() {
		cache_Ansi_Codes_eraseParamToString = gopurs_runtime.Func(func(ep_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(Call_Ansi_Codes_eraseParamToString(uint32(ep_0_box.IntVal)))
})
	})
	return cache_Ansi_Codes_eraseParamToString
}

var cache_Ansi_Codes_eqRenderingMode gopurs_runtime.Value
var once_Ansi_Codes_eqRenderingMode sync.Once
func Get_Ansi_Codes_eqRenderingMode() gopurs_runtime.Value {
	once_Ansi_Codes_eqRenderingMode.Do(func() {
		cache_Ansi_Codes_eqRenderingMode = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3768443459_3790796878((&Constructor_Data_Eq_Eq[uint32]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t13 gopurs_runtime.Value
{
var __t_tag_3 uint32 = uint32(x_0.IntVal)
_ = __t_tag_3
if (uint32(__t_tag_3) == 2832962756) {
var __t_tag_4 uint32 = uint32(y_1.IntVal)
_ = __t_tag_4
__t13 = gopurs_runtime.Bool((uint32(__t_tag_4) == 2832962756))
goto end_branch_13
} else {

}
}
{
var __t_tag_5 uint32 = uint32(x_0.IntVal)
_ = __t_tag_5
if (uint32(__t_tag_5) == 3080734401) {
var __t_tag_6 uint32 = uint32(y_1.IntVal)
_ = __t_tag_6
__t13 = gopurs_runtime.Bool((uint32(__t_tag_6) == 3080734401))
goto end_branch_13
} else {

}
}
{
var __t_tag_7 uint32 = uint32(x_0.IntVal)
_ = __t_tag_7
if (uint32(__t_tag_7) == 3170196251) {
var __t_tag_8 uint32 = uint32(y_1.IntVal)
_ = __t_tag_8
__t13 = gopurs_runtime.Bool((uint32(__t_tag_8) == 3170196251))
goto end_branch_13
} else {

}
}
{
var __t_tag_9 uint32 = uint32(x_0.IntVal)
_ = __t_tag_9
if (uint32(__t_tag_9) == 3481139591) {
var __t_tag_10 uint32 = uint32(y_1.IntVal)
_ = __t_tag_10
__t13 = gopurs_runtime.Bool((uint32(__t_tag_10) == 3481139591))
goto end_branch_13
} else {

}
}
{
var __t_tag_11 uint32 = uint32(x_0.IntVal)
_ = __t_tag_11
if (uint32(__t_tag_11) == 1914318769) {
var __t_tag_12 uint32 = uint32(y_1.IntVal)
_ = __t_tag_12
__t13 = gopurs_runtime.Bool((uint32(__t_tag_12) == 1914318769))
goto end_branch_13
} else {

}
}
{
var __t_tag_0 uint32 = uint32(x_0.IntVal)
_ = __t_tag_0
var __t_and_2 bool = false
if (uint32(__t_tag_0) == 2281939432) {
var __t_tag_1 uint32 = uint32(y_1.IntVal)
_ = __t_tag_1
__t_and_2 = (uint32(__t_tag_1) == 2281939432)
} else {

}
__t13 = gopurs_runtime.Bool(__t_and_2)
}
end_branch_13:
return __t13
})})))}
	})
	return cache_Ansi_Codes_eqRenderingMode
}

var cache_Ansi_Codes_eq1 gopurs_runtime.Value
var once_Ansi_Codes_eq1 sync.Once
func Get_Ansi_Codes_eq1() gopurs_runtime.Value {
	once_Ansi_Codes_eq1.Do(func() {
		cache_Ansi_Codes_eq1 = Get_Data_Eq_eq__2151755987()
	})
	return cache_Ansi_Codes_eq1
}

var cache_Ansi_Codes_ordRenderingMode gopurs_runtime.Value
var once_Ansi_Codes_ordRenderingMode sync.Once
func Get_Ansi_Codes_ordRenderingMode() gopurs_runtime.Value {
	once_Ansi_Codes_ordRenderingMode.Do(func() {
		cache_Ansi_Codes_ordRenderingMode = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3730953251_4177771502((&Constructor_Data_Ord_Ord[uint32]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3768443459_3790796878(Rebox_Ansi_Codes_3790796878_3768443459(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqRenderingMode()))))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3768443459_3790796878(Rebox_Ansi_Codes_3790796878_3768443459(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqRenderingMode()))))}
}), gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t23 gopurs_runtime.Value
{
var __t_tag_0 uint32 = uint32(x_0.IntVal)
_ = __t_tag_0
if (uint32(__t_tag_0) == 2832962756) {
var __t2 gopurs_runtime.Value
{
var __t_tag_1 uint32 = uint32(y_1.IntVal)
_ = __t_tag_1
if (uint32(__t_tag_1) == 2832962756) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_2:
__t23 = __t2
goto end_branch_23
} else {

}
}
{
var __t_tag_3 uint32 = uint32(y_1.IntVal)
_ = __t_tag_3
if (uint32(__t_tag_3) == 2832962756) {
__t23 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_23
} else {

}
}
{
var __t_tag_4 uint32 = uint32(x_0.IntVal)
_ = __t_tag_4
if (uint32(__t_tag_4) == 3080734401) {
var __t6 gopurs_runtime.Value
{
var __t_tag_5 uint32 = uint32(y_1.IntVal)
_ = __t_tag_5
if (uint32(__t_tag_5) == 3080734401) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_6
} else {

}
}
{
__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_6:
__t23 = __t6
goto end_branch_23
} else {

}
}
{
var __t_tag_7 uint32 = uint32(y_1.IntVal)
_ = __t_tag_7
if (uint32(__t_tag_7) == 3080734401) {
__t23 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_23
} else {

}
}
{
var __t_tag_8 uint32 = uint32(x_0.IntVal)
_ = __t_tag_8
if (uint32(__t_tag_8) == 3170196251) {
var __t10 gopurs_runtime.Value
{
var __t_tag_9 uint32 = uint32(y_1.IntVal)
_ = __t_tag_9
if (uint32(__t_tag_9) == 3170196251) {
__t10 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_10
} else {

}
}
{
__t10 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_10:
__t23 = __t10
goto end_branch_23
} else {

}
}
{
var __t_tag_11 uint32 = uint32(y_1.IntVal)
_ = __t_tag_11
if (uint32(__t_tag_11) == 3170196251) {
__t23 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_23
} else {

}
}
{
var __t_tag_12 uint32 = uint32(x_0.IntVal)
_ = __t_tag_12
if (uint32(__t_tag_12) == 3481139591) {
var __t14 gopurs_runtime.Value
{
var __t_tag_13 uint32 = uint32(y_1.IntVal)
_ = __t_tag_13
if (uint32(__t_tag_13) == 3481139591) {
__t14 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_14
} else {

}
}
{
__t14 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_14:
__t23 = __t14
goto end_branch_23
} else {

}
}
{
var __t_tag_15 uint32 = uint32(y_1.IntVal)
_ = __t_tag_15
if (uint32(__t_tag_15) == 3481139591) {
__t23 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_23
} else {

}
}
{
var __t_tag_16 uint32 = uint32(x_0.IntVal)
_ = __t_tag_16
if (uint32(__t_tag_16) == 1914318769) {
var __t18 gopurs_runtime.Value
{
var __t_tag_17 uint32 = uint32(y_1.IntVal)
_ = __t_tag_17
if (uint32(__t_tag_17) == 1914318769) {
__t18 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_18
} else {

}
}
{
__t18 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_18:
__t23 = __t18
goto end_branch_23
} else {

}
}
{
var __t_tag_19 uint32 = uint32(y_1.IntVal)
_ = __t_tag_19
if (uint32(__t_tag_19) == 1914318769) {
__t23 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_23
} else {

}
}
{
var __t_tag_20 uint32 = uint32(x_0.IntVal)
_ = __t_tag_20
var __t_and_22 bool = false
if (uint32(__t_tag_20) == 2281939432) {
var __t_tag_21 uint32 = uint32(y_1.IntVal)
_ = __t_tag_21
__t_and_22 = (uint32(__t_tag_21) == 2281939432)
} else {

}
if __t_and_22 {
__t23 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_23
} else {

}
}
{
__t23 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_23:
return __t23
})})))}
	})
	return cache_Ansi_Codes_ordRenderingMode
}

var cache_Ansi_Codes_compare1 gopurs_runtime.Value
var once_Ansi_Codes_compare1 sync.Once
func Get_Ansi_Codes_compare1() gopurs_runtime.Value {
	once_Ansi_Codes_compare1.Do(func() {
		cache_Ansi_Codes_compare1 = Get_Data_Ord_compare__3067315972()
	})
	return cache_Ansi_Codes_compare1
}

var cache_Ansi_Codes_eqEraseParam gopurs_runtime.Value
var once_Ansi_Codes_eqEraseParam sync.Once
func Get_Ansi_Codes_eqEraseParam() gopurs_runtime.Value {
	once_Ansi_Codes_eqEraseParam.Do(func() {
		cache_Ansi_Codes_eqEraseParam = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3768443459_3790796878((&Constructor_Data_Eq_Eq[uint32]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t7 gopurs_runtime.Value
{
var __t_tag_3 uint32 = uint32(x_0.IntVal)
_ = __t_tag_3
if (uint32(__t_tag_3) == 3316178357) {
var __t_tag_4 uint32 = uint32(y_1.IntVal)
_ = __t_tag_4
__t7 = gopurs_runtime.Bool((uint32(__t_tag_4) == 3316178357))
goto end_branch_7
} else {

}
}
{
var __t_tag_5 uint32 = uint32(x_0.IntVal)
_ = __t_tag_5
if (uint32(__t_tag_5) == 4063976830) {
var __t_tag_6 uint32 = uint32(y_1.IntVal)
_ = __t_tag_6
__t7 = gopurs_runtime.Bool((uint32(__t_tag_6) == 4063976830))
goto end_branch_7
} else {

}
}
{
var __t_tag_0 uint32 = uint32(x_0.IntVal)
_ = __t_tag_0
var __t_and_2 bool = false
if (uint32(__t_tag_0) == 3614722912) {
var __t_tag_1 uint32 = uint32(y_1.IntVal)
_ = __t_tag_1
__t_and_2 = (uint32(__t_tag_1) == 3614722912)
} else {

}
__t7 = gopurs_runtime.Bool(__t_and_2)
}
end_branch_7:
return __t7
})})))}
	})
	return cache_Ansi_Codes_eqEraseParam
}

var cache_Ansi_Codes_eq2 gopurs_runtime.Value
var once_Ansi_Codes_eq2 sync.Once
func Get_Ansi_Codes_eq2() gopurs_runtime.Value {
	once_Ansi_Codes_eq2.Do(func() {
		cache_Ansi_Codes_eq2 = Get_Data_Eq_eq__969626003()
	})
	return cache_Ansi_Codes_eq2
}

var cache_Ansi_Codes_ordEraseParam gopurs_runtime.Value
var once_Ansi_Codes_ordEraseParam sync.Once
func Get_Ansi_Codes_ordEraseParam() gopurs_runtime.Value {
	once_Ansi_Codes_ordEraseParam.Do(func() {
		cache_Ansi_Codes_ordEraseParam = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3730953251_4177771502((&Constructor_Data_Ord_Ord[uint32]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3768443459_3790796878(Rebox_Ansi_Codes_3790796878_3768443459(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqEraseParam()))))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3768443459_3790796878(Rebox_Ansi_Codes_3790796878_3768443459(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqEraseParam()))))}
}), gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t11 gopurs_runtime.Value
{
var __t_tag_0 uint32 = uint32(x_0.IntVal)
_ = __t_tag_0
if (uint32(__t_tag_0) == 3316178357) {
var __t2 gopurs_runtime.Value
{
var __t_tag_1 uint32 = uint32(y_1.IntVal)
_ = __t_tag_1
if (uint32(__t_tag_1) == 3316178357) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_2:
__t11 = __t2
goto end_branch_11
} else {

}
}
{
var __t_tag_3 uint32 = uint32(y_1.IntVal)
_ = __t_tag_3
if (uint32(__t_tag_3) == 3316178357) {
__t11 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_11
} else {

}
}
{
var __t_tag_4 uint32 = uint32(x_0.IntVal)
_ = __t_tag_4
if (uint32(__t_tag_4) == 4063976830) {
var __t6 gopurs_runtime.Value
{
var __t_tag_5 uint32 = uint32(y_1.IntVal)
_ = __t_tag_5
if (uint32(__t_tag_5) == 4063976830) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_6
} else {

}
}
{
__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_6:
__t11 = __t6
goto end_branch_11
} else {

}
}
{
var __t_tag_7 uint32 = uint32(y_1.IntVal)
_ = __t_tag_7
if (uint32(__t_tag_7) == 4063976830) {
__t11 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_11
} else {

}
}
{
var __t_tag_8 uint32 = uint32(x_0.IntVal)
_ = __t_tag_8
var __t_and_10 bool = false
if (uint32(__t_tag_8) == 3614722912) {
var __t_tag_9 uint32 = uint32(y_1.IntVal)
_ = __t_tag_9
__t_and_10 = (uint32(__t_tag_9) == 3614722912)
} else {

}
if __t_and_10 {
__t11 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_11
} else {

}
}
{
__t11 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_11:
return __t11
})})))}
	})
	return cache_Ansi_Codes_ordEraseParam
}

var cache_Ansi_Codes_compare2 gopurs_runtime.Value
var once_Ansi_Codes_compare2 sync.Once
func Get_Ansi_Codes_compare2() gopurs_runtime.Value {
	once_Ansi_Codes_compare2.Do(func() {
		cache_Ansi_Codes_compare2 = Get_Data_Ord_compare__3252128420()
	})
	return cache_Ansi_Codes_compare2
}

var cache_Ansi_Codes_eqColor gopurs_runtime.Value
var once_Ansi_Codes_eqColor sync.Once
func Get_Ansi_Codes_eqColor() gopurs_runtime.Value {
	once_Ansi_Codes_eqColor.Do(func() {
		cache_Ansi_Codes_eqColor = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3768443459_3790796878((&Constructor_Data_Eq_Eq[uint32]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t33 gopurs_runtime.Value
{
var __t_tag_3 uint32 = uint32(x_0.IntVal)
_ = __t_tag_3
if (uint32(__t_tag_3) == 3558611270) {
var __t_tag_4 uint32 = uint32(y_1.IntVal)
_ = __t_tag_4
__t33 = gopurs_runtime.Bool((uint32(__t_tag_4) == 3558611270))
goto end_branch_33
} else {

}
}
{
var __t_tag_5 uint32 = uint32(x_0.IntVal)
_ = __t_tag_5
if (uint32(__t_tag_5) == 1965766738) {
var __t_tag_6 uint32 = uint32(y_1.IntVal)
_ = __t_tag_6
__t33 = gopurs_runtime.Bool((uint32(__t_tag_6) == 1965766738))
goto end_branch_33
} else {

}
}
{
var __t_tag_7 uint32 = uint32(x_0.IntVal)
_ = __t_tag_7
if (uint32(__t_tag_7) == 1814247066) {
var __t_tag_8 uint32 = uint32(y_1.IntVal)
_ = __t_tag_8
__t33 = gopurs_runtime.Bool((uint32(__t_tag_8) == 1814247066))
goto end_branch_33
} else {

}
}
{
var __t_tag_9 uint32 = uint32(x_0.IntVal)
_ = __t_tag_9
if (uint32(__t_tag_9) == 2306717797) {
var __t_tag_10 uint32 = uint32(y_1.IntVal)
_ = __t_tag_10
__t33 = gopurs_runtime.Bool((uint32(__t_tag_10) == 2306717797))
goto end_branch_33
} else {

}
}
{
var __t_tag_11 uint32 = uint32(x_0.IntVal)
_ = __t_tag_11
if (uint32(__t_tag_11) == 2863668575) {
var __t_tag_12 uint32 = uint32(y_1.IntVal)
_ = __t_tag_12
__t33 = gopurs_runtime.Bool((uint32(__t_tag_12) == 2863668575))
goto end_branch_33
} else {

}
}
{
var __t_tag_13 uint32 = uint32(x_0.IntVal)
_ = __t_tag_13
if (uint32(__t_tag_13) == 4021052084) {
var __t_tag_14 uint32 = uint32(y_1.IntVal)
_ = __t_tag_14
__t33 = gopurs_runtime.Bool((uint32(__t_tag_14) == 4021052084))
goto end_branch_33
} else {

}
}
{
var __t_tag_15 uint32 = uint32(x_0.IntVal)
_ = __t_tag_15
if (uint32(__t_tag_15) == 2389970196) {
var __t_tag_16 uint32 = uint32(y_1.IntVal)
_ = __t_tag_16
__t33 = gopurs_runtime.Bool((uint32(__t_tag_16) == 2389970196))
goto end_branch_33
} else {

}
}
{
var __t_tag_17 uint32 = uint32(x_0.IntVal)
_ = __t_tag_17
if (uint32(__t_tag_17) == 125028454) {
var __t_tag_18 uint32 = uint32(y_1.IntVal)
_ = __t_tag_18
__t33 = gopurs_runtime.Bool((uint32(__t_tag_18) == 125028454))
goto end_branch_33
} else {

}
}
{
var __t_tag_19 uint32 = uint32(x_0.IntVal)
_ = __t_tag_19
if (uint32(__t_tag_19) == 1503036932) {
var __t_tag_20 uint32 = uint32(y_1.IntVal)
_ = __t_tag_20
__t33 = gopurs_runtime.Bool((uint32(__t_tag_20) == 1503036932))
goto end_branch_33
} else {

}
}
{
var __t_tag_21 uint32 = uint32(x_0.IntVal)
_ = __t_tag_21
if (uint32(__t_tag_21) == 2906960400) {
var __t_tag_22 uint32 = uint32(y_1.IntVal)
_ = __t_tag_22
__t33 = gopurs_runtime.Bool((uint32(__t_tag_22) == 2906960400))
goto end_branch_33
} else {

}
}
{
var __t_tag_23 uint32 = uint32(x_0.IntVal)
_ = __t_tag_23
if (uint32(__t_tag_23) == 3406067544) {
var __t_tag_24 uint32 = uint32(y_1.IntVal)
_ = __t_tag_24
__t33 = gopurs_runtime.Bool((uint32(__t_tag_24) == 3406067544))
goto end_branch_33
} else {

}
}
{
var __t_tag_25 uint32 = uint32(x_0.IntVal)
_ = __t_tag_25
if (uint32(__t_tag_25) == 3830170535) {
var __t_tag_26 uint32 = uint32(y_1.IntVal)
_ = __t_tag_26
__t33 = gopurs_runtime.Bool((uint32(__t_tag_26) == 3830170535))
goto end_branch_33
} else {

}
}
{
var __t_tag_27 uint32 = uint32(x_0.IntVal)
_ = __t_tag_27
if (uint32(__t_tag_27) == 2903531357) {
var __t_tag_28 uint32 = uint32(y_1.IntVal)
_ = __t_tag_28
__t33 = gopurs_runtime.Bool((uint32(__t_tag_28) == 2903531357))
goto end_branch_33
} else {

}
}
{
var __t_tag_29 uint32 = uint32(x_0.IntVal)
_ = __t_tag_29
if (uint32(__t_tag_29) == 3246044598) {
var __t_tag_30 uint32 = uint32(y_1.IntVal)
_ = __t_tag_30
__t33 = gopurs_runtime.Bool((uint32(__t_tag_30) == 3246044598))
goto end_branch_33
} else {

}
}
{
var __t_tag_31 uint32 = uint32(x_0.IntVal)
_ = __t_tag_31
if (uint32(__t_tag_31) == 4242367702) {
var __t_tag_32 uint32 = uint32(y_1.IntVal)
_ = __t_tag_32
__t33 = gopurs_runtime.Bool((uint32(__t_tag_32) == 4242367702))
goto end_branch_33
} else {

}
}
{
var __t_tag_0 uint32 = uint32(x_0.IntVal)
_ = __t_tag_0
var __t_and_2 bool = false
if (uint32(__t_tag_0) == 3712030308) {
var __t_tag_1 uint32 = uint32(y_1.IntVal)
_ = __t_tag_1
__t_and_2 = (uint32(__t_tag_1) == 3712030308)
} else {

}
__t33 = gopurs_runtime.Bool(__t_and_2)
}
end_branch_33:
return __t33
})})))}
	})
	return cache_Ansi_Codes_eqColor
}

var cache_Ansi_Codes_eq3 gopurs_runtime.Value
var once_Ansi_Codes_eq3 sync.Once
func Get_Ansi_Codes_eq3() gopurs_runtime.Value {
	once_Ansi_Codes_eq3.Do(func() {
		cache_Ansi_Codes_eq3 = Get_Data_Eq_eq__4172723539()
	})
	return cache_Ansi_Codes_eq3
}

var cache_Ansi_Codes_eqGraphicsParam gopurs_runtime.Value
var once_Ansi_Codes_eqGraphicsParam sync.Once
func Get_Ansi_Codes_eqGraphicsParam() gopurs_runtime.Value {
	once_Ansi_Codes_eqGraphicsParam.Do(func() {
		cache_Ansi_Codes_eqGraphicsParam = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t15 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 40780596) {
__t15 = gopurs_runtime.Bool((y_1.Type == 9 && y_1.IntVal == 40780596))
goto end_branch_15
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1107598066) {
var __t_and_14 bool = false
if (y_1.Type == 9 && y_1.IntVal == 1107598066) {
var __t13 bool
{
var __t_tag_3 uint32 = (*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0
_ = __t_tag_3
if (uint32(__t_tag_3) == 2832962756) {
var __t_tag_4 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_4
__t13 = (uint32(__t_tag_4) == 2832962756)
goto end_branch_13
} else {

}
}
{
var __t_tag_5 uint32 = (*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0
_ = __t_tag_5
if (uint32(__t_tag_5) == 3080734401) {
var __t_tag_6 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_6
__t13 = (uint32(__t_tag_6) == 3080734401)
goto end_branch_13
} else {

}
}
{
var __t_tag_7 uint32 = (*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0
_ = __t_tag_7
if (uint32(__t_tag_7) == 3170196251) {
var __t_tag_8 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_8
__t13 = (uint32(__t_tag_8) == 3170196251)
goto end_branch_13
} else {

}
}
{
var __t_tag_9 uint32 = (*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0
_ = __t_tag_9
if (uint32(__t_tag_9) == 3481139591) {
var __t_tag_10 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_10
__t13 = (uint32(__t_tag_10) == 3481139591)
goto end_branch_13
} else {

}
}
{
var __t_tag_11 uint32 = (*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0
_ = __t_tag_11
if (uint32(__t_tag_11) == 1914318769) {
var __t_tag_12 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_12
__t13 = (uint32(__t_tag_12) == 1914318769)
goto end_branch_13
} else {

}
}
{
var __t_tag_0 uint32 = (*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0
_ = __t_tag_0
var __t_and_2 bool = false
if (uint32(__t_tag_0) == 2281939432) {
var __t_tag_1 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_1
__t_and_2 = (uint32(__t_tag_1) == 2281939432)
} else {

}
__t13 = __t_and_2
}
end_branch_13:
__t_and_14 = __t13
} else {

}
__t15 = gopurs_runtime.Bool(__t_and_14)
goto end_branch_15
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3414560906) {
__t15 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 3414560906)) && ((gopurs_runtime.Apply2(Rebox_Ansi_Codes_3790796878_3768443459(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqColor())).V0, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_PForeground)(x_0.UnsafePtr).V0), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_PForeground)(y_1.UnsafePtr).V0), UnsafePtr: nil}).IntVal) != (0)))
goto end_branch_15
} else {

}
}
{
__t15 = gopurs_runtime.Bool(((x_0.Type == 9 && x_0.IntVal == 54934463)) && (((y_1.Type == 9 && y_1.IntVal == 54934463)) && ((gopurs_runtime.Apply2(Rebox_Ansi_Codes_3790796878_3768443459(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqColor())).V0, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_PBackground)(x_0.UnsafePtr).V0), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_PBackground)(y_1.UnsafePtr).V0), UnsafePtr: nil}).IntVal) != (0))))
}
end_branch_15:
return __t15
})}))}
	})
	return cache_Ansi_Codes_eqGraphicsParam
}

var cache_Ansi_Codes_eq4 gopurs_runtime.Value
var once_Ansi_Codes_eq4 sync.Once
func Get_Ansi_Codes_eq4() gopurs_runtime.Value {
	once_Ansi_Codes_eq4.Do(func() {
		cache_Ansi_Codes_eq4 = Get_Data_Eq_eq__1918668278()
	})
	return cache_Ansi_Codes_eq4
}

var cache_Ansi_Codes_eqEscapeCode gopurs_runtime.Value
var once_Ansi_Codes_eqEscapeCode sync.Once
func Get_Ansi_Codes_eqEscapeCode() gopurs_runtime.Value {
	once_Ansi_Codes_eqEscapeCode.Do(func() {
		cache_Ansi_Codes_eqEscapeCode = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t18 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 4184544292) {
__t18 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 4184544292)) && (((*Constructor_Ansi_Codes_Up)(x_0.UnsafePtr).V0) == ((*Constructor_Ansi_Codes_Up)(y_1.UnsafePtr).V0)))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3383493011) {
__t18 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 3383493011)) && (((*Constructor_Ansi_Codes_Down)(x_0.UnsafePtr).V0) == ((*Constructor_Ansi_Codes_Down)(y_1.UnsafePtr).V0)))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2774854970) {
__t18 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 2774854970)) && (((*Constructor_Ansi_Codes_Forward)(x_0.UnsafePtr).V0) == ((*Constructor_Ansi_Codes_Forward)(y_1.UnsafePtr).V0)))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2920501290) {
__t18 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 2920501290)) && (((*Constructor_Ansi_Codes_Back)(x_0.UnsafePtr).V0) == ((*Constructor_Ansi_Codes_Back)(y_1.UnsafePtr).V0)))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 502677480) {
__t18 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 502677480)) && (((*Constructor_Ansi_Codes_NextLine)(x_0.UnsafePtr).V0) == ((*Constructor_Ansi_Codes_NextLine)(y_1.UnsafePtr).V0)))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2752787422) {
__t18 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 2752787422)) && (((*Constructor_Ansi_Codes_PreviousLine)(x_0.UnsafePtr).V0) == ((*Constructor_Ansi_Codes_PreviousLine)(y_1.UnsafePtr).V0)))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3429788168) {
__t18 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 3429788168)) && (((*Constructor_Ansi_Codes_HorizontalAbsolute)(x_0.UnsafePtr).V0) == ((*Constructor_Ansi_Codes_HorizontalAbsolute)(y_1.UnsafePtr).V0)))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1275819032) {
__t18 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 1275819032)) && ((((*Constructor_Ansi_Codes_Position)(x_0.UnsafePtr).V0) == ((*Constructor_Ansi_Codes_Position)(y_1.UnsafePtr).V0)) && (((*Constructor_Ansi_Codes_Position)(x_0.UnsafePtr).V1) == ((*Constructor_Ansi_Codes_Position)(y_1.UnsafePtr).V1))))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1092505713) {
var __t_and_8 bool = false
if (y_1.Type == 9 && y_1.IntVal == 1092505713) {
var __t7 bool
{
var __t_tag_3 uint32 = (*Constructor_Ansi_Codes_EraseData)(x_0.UnsafePtr).V0
_ = __t_tag_3
if (uint32(__t_tag_3) == 3316178357) {
var __t_tag_4 uint32 = (*Constructor_Ansi_Codes_EraseData)(y_1.UnsafePtr).V0
_ = __t_tag_4
__t7 = (uint32(__t_tag_4) == 3316178357)
goto end_branch_7
} else {

}
}
{
var __t_tag_5 uint32 = (*Constructor_Ansi_Codes_EraseData)(x_0.UnsafePtr).V0
_ = __t_tag_5
if (uint32(__t_tag_5) == 4063976830) {
var __t_tag_6 uint32 = (*Constructor_Ansi_Codes_EraseData)(y_1.UnsafePtr).V0
_ = __t_tag_6
__t7 = (uint32(__t_tag_6) == 4063976830)
goto end_branch_7
} else {

}
}
{
var __t_tag_0 uint32 = (*Constructor_Ansi_Codes_EraseData)(x_0.UnsafePtr).V0
_ = __t_tag_0
var __t_and_2 bool = false
if (uint32(__t_tag_0) == 3614722912) {
var __t_tag_1 uint32 = (*Constructor_Ansi_Codes_EraseData)(y_1.UnsafePtr).V0
_ = __t_tag_1
__t_and_2 = (uint32(__t_tag_1) == 3614722912)
} else {

}
__t7 = __t_and_2
}
end_branch_7:
__t_and_8 = __t7
} else {

}
__t18 = gopurs_runtime.Bool(__t_and_8)
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2025333039) {
var __t_and_17 bool = false
if (y_1.Type == 9 && y_1.IntVal == 2025333039) {
var __t16 bool
{
var __t_tag_12 uint32 = (*Constructor_Ansi_Codes_EraseLine)(x_0.UnsafePtr).V0
_ = __t_tag_12
if (uint32(__t_tag_12) == 3316178357) {
var __t_tag_13 uint32 = (*Constructor_Ansi_Codes_EraseLine)(y_1.UnsafePtr).V0
_ = __t_tag_13
__t16 = (uint32(__t_tag_13) == 3316178357)
goto end_branch_16
} else {

}
}
{
var __t_tag_14 uint32 = (*Constructor_Ansi_Codes_EraseLine)(x_0.UnsafePtr).V0
_ = __t_tag_14
if (uint32(__t_tag_14) == 4063976830) {
var __t_tag_15 uint32 = (*Constructor_Ansi_Codes_EraseLine)(y_1.UnsafePtr).V0
_ = __t_tag_15
__t16 = (uint32(__t_tag_15) == 4063976830)
goto end_branch_16
} else {

}
}
{
var __t_tag_9 uint32 = (*Constructor_Ansi_Codes_EraseLine)(x_0.UnsafePtr).V0
_ = __t_tag_9
var __t_and_11 bool = false
if (uint32(__t_tag_9) == 3614722912) {
var __t_tag_10 uint32 = (*Constructor_Ansi_Codes_EraseLine)(y_1.UnsafePtr).V0
_ = __t_tag_10
__t_and_11 = (uint32(__t_tag_10) == 3614722912)
} else {

}
__t16 = __t_and_11
}
end_branch_16:
__t_and_17 = __t16
} else {

}
__t18 = gopurs_runtime.Bool(__t_and_17)
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1896714441) {
__t18 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 1896714441)) && (((*Constructor_Ansi_Codes_ScrollUp)(x_0.UnsafePtr).V0) == ((*Constructor_Ansi_Codes_ScrollUp)(y_1.UnsafePtr).V0)))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3246667774) {
__t18 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 3246667774)) && (((*Constructor_Ansi_Codes_ScrollDown)(x_0.UnsafePtr).V0) == ((*Constructor_Ansi_Codes_ScrollDown)(y_1.UnsafePtr).V0)))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2882975988) {
__t18 = gopurs_runtime.Bool(((y_1.Type == 9 && y_1.IntVal == 2882975988)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_List_Types_eqNonEmptyList(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqGraphicsParam()))}), "eq"), gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3123684004_1293498952((*Constructor_Ansi_Codes_Graphics)(x_0.UnsafePtr).V0))}, gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3123684004_1293498952((*Constructor_Ansi_Codes_Graphics)(y_1.UnsafePtr).V0))}).IntVal) != (0)))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3587861369) {
__t18 = gopurs_runtime.Bool((y_1.Type == 9 && y_1.IntVal == 3587861369))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1808899056) {
__t18 = gopurs_runtime.Bool((y_1.Type == 9 && y_1.IntVal == 1808899056))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 815124786) {
__t18 = gopurs_runtime.Bool((y_1.Type == 9 && y_1.IntVal == 815124786))
goto end_branch_18
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3874307787) {
__t18 = gopurs_runtime.Bool((y_1.Type == 9 && y_1.IntVal == 3874307787))
goto end_branch_18
} else {

}
}
{
__t18 = gopurs_runtime.Bool(((x_0.Type == 9 && x_0.IntVal == 2288131880)) && ((y_1.Type == 9 && y_1.IntVal == 2288131880)))
}
end_branch_18:
return __t18
})}))}
	})
	return cache_Ansi_Codes_eqEscapeCode
}

var cache_Ansi_Codes_ordColor gopurs_runtime.Value
var once_Ansi_Codes_ordColor sync.Once
func Get_Ansi_Codes_ordColor() gopurs_runtime.Value {
	once_Ansi_Codes_ordColor.Do(func() {
		cache_Ansi_Codes_ordColor = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3730953251_4177771502((&Constructor_Data_Ord_Ord[uint32]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3768443459_3790796878(Rebox_Ansi_Codes_3790796878_3768443459(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqColor()))))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3768443459_3790796878(Rebox_Ansi_Codes_3790796878_3768443459(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqColor()))))}
}), gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t63 gopurs_runtime.Value
{
var __t_tag_0 uint32 = uint32(x_0.IntVal)
_ = __t_tag_0
if (uint32(__t_tag_0) == 3558611270) {
var __t2 gopurs_runtime.Value
{
var __t_tag_1 uint32 = uint32(y_1.IntVal)
_ = __t_tag_1
if (uint32(__t_tag_1) == 3558611270) {
__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_2:
__t63 = __t2
goto end_branch_63
} else {

}
}
{
var __t_tag_3 uint32 = uint32(y_1.IntVal)
_ = __t_tag_3
if (uint32(__t_tag_3) == 3558611270) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_4 uint32 = uint32(x_0.IntVal)
_ = __t_tag_4
if (uint32(__t_tag_4) == 1965766738) {
var __t6 gopurs_runtime.Value
{
var __t_tag_5 uint32 = uint32(y_1.IntVal)
_ = __t_tag_5
if (uint32(__t_tag_5) == 1965766738) {
__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_6
} else {

}
}
{
__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_6:
__t63 = __t6
goto end_branch_63
} else {

}
}
{
var __t_tag_7 uint32 = uint32(y_1.IntVal)
_ = __t_tag_7
if (uint32(__t_tag_7) == 1965766738) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_8 uint32 = uint32(x_0.IntVal)
_ = __t_tag_8
if (uint32(__t_tag_8) == 1814247066) {
var __t10 gopurs_runtime.Value
{
var __t_tag_9 uint32 = uint32(y_1.IntVal)
_ = __t_tag_9
if (uint32(__t_tag_9) == 1814247066) {
__t10 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_10
} else {

}
}
{
__t10 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_10:
__t63 = __t10
goto end_branch_63
} else {

}
}
{
var __t_tag_11 uint32 = uint32(y_1.IntVal)
_ = __t_tag_11
if (uint32(__t_tag_11) == 1814247066) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_12 uint32 = uint32(x_0.IntVal)
_ = __t_tag_12
if (uint32(__t_tag_12) == 2306717797) {
var __t14 gopurs_runtime.Value
{
var __t_tag_13 uint32 = uint32(y_1.IntVal)
_ = __t_tag_13
if (uint32(__t_tag_13) == 2306717797) {
__t14 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_14
} else {

}
}
{
__t14 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_14:
__t63 = __t14
goto end_branch_63
} else {

}
}
{
var __t_tag_15 uint32 = uint32(y_1.IntVal)
_ = __t_tag_15
if (uint32(__t_tag_15) == 2306717797) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_16 uint32 = uint32(x_0.IntVal)
_ = __t_tag_16
if (uint32(__t_tag_16) == 2863668575) {
var __t18 gopurs_runtime.Value
{
var __t_tag_17 uint32 = uint32(y_1.IntVal)
_ = __t_tag_17
if (uint32(__t_tag_17) == 2863668575) {
__t18 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_18
} else {

}
}
{
__t18 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_18:
__t63 = __t18
goto end_branch_63
} else {

}
}
{
var __t_tag_19 uint32 = uint32(y_1.IntVal)
_ = __t_tag_19
if (uint32(__t_tag_19) == 2863668575) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_20 uint32 = uint32(x_0.IntVal)
_ = __t_tag_20
if (uint32(__t_tag_20) == 4021052084) {
var __t22 gopurs_runtime.Value
{
var __t_tag_21 uint32 = uint32(y_1.IntVal)
_ = __t_tag_21
if (uint32(__t_tag_21) == 4021052084) {
__t22 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_22
} else {

}
}
{
__t22 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_22:
__t63 = __t22
goto end_branch_63
} else {

}
}
{
var __t_tag_23 uint32 = uint32(y_1.IntVal)
_ = __t_tag_23
if (uint32(__t_tag_23) == 4021052084) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_24 uint32 = uint32(x_0.IntVal)
_ = __t_tag_24
if (uint32(__t_tag_24) == 2389970196) {
var __t26 gopurs_runtime.Value
{
var __t_tag_25 uint32 = uint32(y_1.IntVal)
_ = __t_tag_25
if (uint32(__t_tag_25) == 2389970196) {
__t26 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_26
} else {

}
}
{
__t26 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_26:
__t63 = __t26
goto end_branch_63
} else {

}
}
{
var __t_tag_27 uint32 = uint32(y_1.IntVal)
_ = __t_tag_27
if (uint32(__t_tag_27) == 2389970196) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_28 uint32 = uint32(x_0.IntVal)
_ = __t_tag_28
if (uint32(__t_tag_28) == 125028454) {
var __t30 gopurs_runtime.Value
{
var __t_tag_29 uint32 = uint32(y_1.IntVal)
_ = __t_tag_29
if (uint32(__t_tag_29) == 125028454) {
__t30 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_30
} else {

}
}
{
__t30 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_30:
__t63 = __t30
goto end_branch_63
} else {

}
}
{
var __t_tag_31 uint32 = uint32(y_1.IntVal)
_ = __t_tag_31
if (uint32(__t_tag_31) == 125028454) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_32 uint32 = uint32(x_0.IntVal)
_ = __t_tag_32
if (uint32(__t_tag_32) == 1503036932) {
var __t34 gopurs_runtime.Value
{
var __t_tag_33 uint32 = uint32(y_1.IntVal)
_ = __t_tag_33
if (uint32(__t_tag_33) == 1503036932) {
__t34 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_34
} else {

}
}
{
__t34 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_34:
__t63 = __t34
goto end_branch_63
} else {

}
}
{
var __t_tag_35 uint32 = uint32(y_1.IntVal)
_ = __t_tag_35
if (uint32(__t_tag_35) == 1503036932) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_36 uint32 = uint32(x_0.IntVal)
_ = __t_tag_36
if (uint32(__t_tag_36) == 2906960400) {
var __t38 gopurs_runtime.Value
{
var __t_tag_37 uint32 = uint32(y_1.IntVal)
_ = __t_tag_37
if (uint32(__t_tag_37) == 2906960400) {
__t38 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_38
} else {

}
}
{
__t38 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_38:
__t63 = __t38
goto end_branch_63
} else {

}
}
{
var __t_tag_39 uint32 = uint32(y_1.IntVal)
_ = __t_tag_39
if (uint32(__t_tag_39) == 2906960400) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_40 uint32 = uint32(x_0.IntVal)
_ = __t_tag_40
if (uint32(__t_tag_40) == 3406067544) {
var __t42 gopurs_runtime.Value
{
var __t_tag_41 uint32 = uint32(y_1.IntVal)
_ = __t_tag_41
if (uint32(__t_tag_41) == 3406067544) {
__t42 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_42
} else {

}
}
{
__t42 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_42:
__t63 = __t42
goto end_branch_63
} else {

}
}
{
var __t_tag_43 uint32 = uint32(y_1.IntVal)
_ = __t_tag_43
if (uint32(__t_tag_43) == 3406067544) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_44 uint32 = uint32(x_0.IntVal)
_ = __t_tag_44
if (uint32(__t_tag_44) == 3830170535) {
var __t46 gopurs_runtime.Value
{
var __t_tag_45 uint32 = uint32(y_1.IntVal)
_ = __t_tag_45
if (uint32(__t_tag_45) == 3830170535) {
__t46 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_46
} else {

}
}
{
__t46 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_46:
__t63 = __t46
goto end_branch_63
} else {

}
}
{
var __t_tag_47 uint32 = uint32(y_1.IntVal)
_ = __t_tag_47
if (uint32(__t_tag_47) == 3830170535) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_48 uint32 = uint32(x_0.IntVal)
_ = __t_tag_48
if (uint32(__t_tag_48) == 2903531357) {
var __t50 gopurs_runtime.Value
{
var __t_tag_49 uint32 = uint32(y_1.IntVal)
_ = __t_tag_49
if (uint32(__t_tag_49) == 2903531357) {
__t50 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_50
} else {

}
}
{
__t50 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_50:
__t63 = __t50
goto end_branch_63
} else {

}
}
{
var __t_tag_51 uint32 = uint32(y_1.IntVal)
_ = __t_tag_51
if (uint32(__t_tag_51) == 2903531357) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_52 uint32 = uint32(x_0.IntVal)
_ = __t_tag_52
if (uint32(__t_tag_52) == 3246044598) {
var __t54 gopurs_runtime.Value
{
var __t_tag_53 uint32 = uint32(y_1.IntVal)
_ = __t_tag_53
if (uint32(__t_tag_53) == 3246044598) {
__t54 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_54
} else {

}
}
{
__t54 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_54:
__t63 = __t54
goto end_branch_63
} else {

}
}
{
var __t_tag_55 uint32 = uint32(y_1.IntVal)
_ = __t_tag_55
if (uint32(__t_tag_55) == 3246044598) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_56 uint32 = uint32(x_0.IntVal)
_ = __t_tag_56
if (uint32(__t_tag_56) == 4242367702) {
var __t58 gopurs_runtime.Value
{
var __t_tag_57 uint32 = uint32(y_1.IntVal)
_ = __t_tag_57
if (uint32(__t_tag_57) == 4242367702) {
__t58 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_58
} else {

}
}
{
__t58 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_58:
__t63 = __t58
goto end_branch_63
} else {

}
}
{
var __t_tag_59 uint32 = uint32(y_1.IntVal)
_ = __t_tag_59
if (uint32(__t_tag_59) == 4242367702) {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
var __t_tag_60 uint32 = uint32(x_0.IntVal)
_ = __t_tag_60
var __t_and_62 bool = false
if (uint32(__t_tag_60) == 3712030308) {
var __t_tag_61 uint32 = uint32(y_1.IntVal)
_ = __t_tag_61
__t_and_62 = (uint32(__t_tag_61) == 3712030308)
} else {

}
if __t_and_62 {
__t63 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_63
} else {

}
}
{
__t63 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_63:
return __t63
})})))}
	})
	return cache_Ansi_Codes_ordColor
}

var cache_Ansi_Codes_compare3 gopurs_runtime.Value
var once_Ansi_Codes_compare3 sync.Once
func Get_Ansi_Codes_compare3() gopurs_runtime.Value {
	once_Ansi_Codes_compare3.Do(func() {
		cache_Ansi_Codes_compare3 = Get_Data_Ord_compare__2333260100()
	})
	return cache_Ansi_Codes_compare3
}

var cache_Ansi_Codes_ordGraphicsParam gopurs_runtime.Value
var once_Ansi_Codes_ordGraphicsParam sync.Once
func Get_Ansi_Codes_ordGraphicsParam() gopurs_runtime.Value {
	once_Ansi_Codes_ordGraphicsParam.Do(func() {
		cache_Ansi_Codes_ordGraphicsParam = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqGraphicsParam()))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqGraphicsParam()))}
}), gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t27 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 40780596) {
var __t0 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 40780596) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_0
} else {

}
}
{
__t0 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_0:
__t27 = __t0
goto end_branch_27
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 40780596) {
__t27 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_27
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1107598066) {
var __t25 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 1107598066) {
var __t24 gopurs_runtime.Value
{
var __t_tag_1 uint32 = (*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0
_ = __t_tag_1
if (uint32(__t_tag_1) == 2832962756) {
var __t3 gopurs_runtime.Value
{
var __t_tag_2 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_2
if (uint32(__t_tag_2) == 2832962756) {
__t3 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_3
} else {

}
}
{
__t3 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_3:
__t24 = __t3
goto end_branch_24
} else {

}
}
{
var __t_tag_4 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_4
if (uint32(__t_tag_4) == 2832962756) {
__t24 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_24
} else {

}
}
{
var __t_tag_5 uint32 = (*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0
_ = __t_tag_5
if (uint32(__t_tag_5) == 3080734401) {
var __t7 gopurs_runtime.Value
{
var __t_tag_6 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_6
if (uint32(__t_tag_6) == 3080734401) {
__t7 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_7
} else {

}
}
{
__t7 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_7:
__t24 = __t7
goto end_branch_24
} else {

}
}
{
var __t_tag_8 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_8
if (uint32(__t_tag_8) == 3080734401) {
__t24 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_24
} else {

}
}
{
var __t_tag_9 uint32 = (*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0
_ = __t_tag_9
if (uint32(__t_tag_9) == 3170196251) {
var __t11 gopurs_runtime.Value
{
var __t_tag_10 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_10
if (uint32(__t_tag_10) == 3170196251) {
__t11 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_11
} else {

}
}
{
__t11 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_11:
__t24 = __t11
goto end_branch_24
} else {

}
}
{
var __t_tag_12 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_12
if (uint32(__t_tag_12) == 3170196251) {
__t24 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_24
} else {

}
}
{
var __t_tag_13 uint32 = (*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0
_ = __t_tag_13
if (uint32(__t_tag_13) == 3481139591) {
var __t15 gopurs_runtime.Value
{
var __t_tag_14 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_14
if (uint32(__t_tag_14) == 3481139591) {
__t15 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_15
} else {

}
}
{
__t15 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_15:
__t24 = __t15
goto end_branch_24
} else {

}
}
{
var __t_tag_16 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_16
if (uint32(__t_tag_16) == 3481139591) {
__t24 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_24
} else {

}
}
{
var __t_tag_17 uint32 = (*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0
_ = __t_tag_17
if (uint32(__t_tag_17) == 1914318769) {
var __t19 gopurs_runtime.Value
{
var __t_tag_18 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_18
if (uint32(__t_tag_18) == 1914318769) {
__t19 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_19
} else {

}
}
{
__t19 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_19:
__t24 = __t19
goto end_branch_24
} else {

}
}
{
var __t_tag_20 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_20
if (uint32(__t_tag_20) == 1914318769) {
__t24 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_24
} else {

}
}
{
var __t_tag_21 uint32 = (*Constructor_Ansi_Codes_PMode)(x_0.UnsafePtr).V0
_ = __t_tag_21
var __t_and_23 bool = false
if (uint32(__t_tag_21) == 2281939432) {
var __t_tag_22 uint32 = (*Constructor_Ansi_Codes_PMode)(y_1.UnsafePtr).V0
_ = __t_tag_22
__t_and_23 = (uint32(__t_tag_22) == 2281939432)
} else {

}
if __t_and_23 {
__t24 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_24
} else {

}
}
{
__t24 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_24:
__t25 = __t24
goto end_branch_25
} else {

}
}
{
__t25 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_25:
__t27 = __t25
goto end_branch_27
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 1107598066) {
__t27 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_27
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3414560906) {
var __t26 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 3414560906) {
__t26 = gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3730953251(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Ansi_Codes_ordColor())).V1, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_PForeground)(x_0.UnsafePtr).V0), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_PForeground)(y_1.UnsafePtr).V0), UnsafePtr: nil})
goto end_branch_26
} else {

}
}
{
__t26 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_26:
__t27 = __t26
goto end_branch_27
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 3414560906) {
__t27 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_27
} else {

}
}
{
if ((x_0.Type == 9 && x_0.IntVal == 54934463)) && ((y_1.Type == 9 && y_1.IntVal == 54934463)) {
__t27 = gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3730953251(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Ansi_Codes_ordColor())).V1, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_PBackground)(x_0.UnsafePtr).V0), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64((*Constructor_Ansi_Codes_PBackground)(y_1.UnsafePtr).V0), UnsafePtr: nil})
goto end_branch_27
} else {

}
}
{
__t27 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_27:
return __t27
})}))}
	})
	return cache_Ansi_Codes_ordGraphicsParam
}

var cache_Ansi_Codes_compare4 gopurs_runtime.Value
var once_Ansi_Codes_compare4 sync.Once
func Get_Ansi_Codes_compare4() gopurs_runtime.Value {
	once_Ansi_Codes_compare4.Do(func() {
		cache_Ansi_Codes_compare4 = Get_Data_Ord_compare__64803852()
	})
	return cache_Ansi_Codes_compare4
}

var cache_Ansi_Codes_ordEscapeCode gopurs_runtime.Value
var once_Ansi_Codes_ordEscapeCode sync.Once
func Get_Ansi_Codes_ordEscapeCode() gopurs_runtime.Value {
	once_Ansi_Codes_ordEscapeCode.Do(func() {
		cache_Ansi_Codes_ordEscapeCode = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqEscapeCode()))}
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Ansi_Codes_eqEscapeCode()))}
}), gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t43 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 4184544292) {
var __t0 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 4184544292) {
__t0 = gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt())).V1, gopurs_runtime.Int((*Constructor_Ansi_Codes_Up)(x_0.UnsafePtr).V0), gopurs_runtime.Int((*Constructor_Ansi_Codes_Up)(y_1.UnsafePtr).V0))
goto end_branch_0
} else {

}
}
{
__t0 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_0:
__t43 = __t0
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 4184544292) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3383493011) {
var __t1 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 3383493011) {
__t1 = gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt())).V1, gopurs_runtime.Int((*Constructor_Ansi_Codes_Down)(x_0.UnsafePtr).V0), gopurs_runtime.Int((*Constructor_Ansi_Codes_Down)(y_1.UnsafePtr).V0))
goto end_branch_1
} else {

}
}
{
__t1 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_1:
__t43 = __t1
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 3383493011) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2774854970) {
var __t2 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 2774854970) {
__t2 = gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt())).V1, gopurs_runtime.Int((*Constructor_Ansi_Codes_Forward)(x_0.UnsafePtr).V0), gopurs_runtime.Int((*Constructor_Ansi_Codes_Forward)(y_1.UnsafePtr).V0))
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_2:
__t43 = __t2
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 2774854970) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2920501290) {
var __t3 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 2920501290) {
__t3 = gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt())).V1, gopurs_runtime.Int((*Constructor_Ansi_Codes_Back)(x_0.UnsafePtr).V0), gopurs_runtime.Int((*Constructor_Ansi_Codes_Back)(y_1.UnsafePtr).V0))
goto end_branch_3
} else {

}
}
{
__t3 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_3:
__t43 = __t3
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 2920501290) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 502677480) {
var __t4 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 502677480) {
__t4 = gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt())).V1, gopurs_runtime.Int((*Constructor_Ansi_Codes_NextLine)(x_0.UnsafePtr).V0), gopurs_runtime.Int((*Constructor_Ansi_Codes_NextLine)(y_1.UnsafePtr).V0))
goto end_branch_4
} else {

}
}
{
__t4 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_4:
__t43 = __t4
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 502677480) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2752787422) {
var __t5 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 2752787422) {
__t5 = gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt())).V1, gopurs_runtime.Int((*Constructor_Ansi_Codes_PreviousLine)(x_0.UnsafePtr).V0), gopurs_runtime.Int((*Constructor_Ansi_Codes_PreviousLine)(y_1.UnsafePtr).V0))
goto end_branch_5
} else {

}
}
{
__t5 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_5:
__t43 = __t5
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 2752787422) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3429788168) {
var __t6 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 3429788168) {
__t6 = gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt())).V1, gopurs_runtime.Int((*Constructor_Ansi_Codes_HorizontalAbsolute)(x_0.UnsafePtr).V0), gopurs_runtime.Int((*Constructor_Ansi_Codes_HorizontalAbsolute)(y_1.UnsafePtr).V0))
goto end_branch_6
} else {

}
}
{
__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_6:
__t43 = __t6
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 3429788168) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1275819032) {
var __t9 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 1275819032) {
// TAST (Let): v_2_7 shape=App(Other) bindingType=(ADT ["Data","Ordering","Ordering"] [])
v_2_7 := uint32(gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt())).V1, gopurs_runtime.Int((*Constructor_Ansi_Codes_Position)(x_0.UnsafePtr).V0), gopurs_runtime.Int((*Constructor_Ansi_Codes_Position)(y_1.UnsafePtr).V0)).IntVal)
_ = v_2_7
var __t8 gopurs_runtime.Value
{
if (v_2_7 == 1527465420) {
__t8 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
goto end_branch_8
} else {

}
}
{
if (v_2_7 == 380165415) {
__t8 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_8
} else {

}
}
{
__t8 = gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt())).V1, gopurs_runtime.Int((*Constructor_Ansi_Codes_Position)(x_0.UnsafePtr).V1), gopurs_runtime.Int((*Constructor_Ansi_Codes_Position)(y_1.UnsafePtr).V1))
}
end_branch_8:
__t9 = __t8
goto end_branch_9
} else {

}
}
{
__t9 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_9:
__t43 = __t9
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 1275819032) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1092505713) {
var __t22 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 1092505713) {
var __t21 gopurs_runtime.Value
{
var __t_tag_10 uint32 = (*Constructor_Ansi_Codes_EraseData)(x_0.UnsafePtr).V0
_ = __t_tag_10
if (uint32(__t_tag_10) == 3316178357) {
var __t12 gopurs_runtime.Value
{
var __t_tag_11 uint32 = (*Constructor_Ansi_Codes_EraseData)(y_1.UnsafePtr).V0
_ = __t_tag_11
if (uint32(__t_tag_11) == 3316178357) {
__t12 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_12
} else {

}
}
{
__t12 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_12:
__t21 = __t12
goto end_branch_21
} else {

}
}
{
var __t_tag_13 uint32 = (*Constructor_Ansi_Codes_EraseData)(y_1.UnsafePtr).V0
_ = __t_tag_13
if (uint32(__t_tag_13) == 3316178357) {
__t21 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_21
} else {

}
}
{
var __t_tag_14 uint32 = (*Constructor_Ansi_Codes_EraseData)(x_0.UnsafePtr).V0
_ = __t_tag_14
if (uint32(__t_tag_14) == 4063976830) {
var __t16 gopurs_runtime.Value
{
var __t_tag_15 uint32 = (*Constructor_Ansi_Codes_EraseData)(y_1.UnsafePtr).V0
_ = __t_tag_15
if (uint32(__t_tag_15) == 4063976830) {
__t16 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_16
} else {

}
}
{
__t16 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_16:
__t21 = __t16
goto end_branch_21
} else {

}
}
{
var __t_tag_17 uint32 = (*Constructor_Ansi_Codes_EraseData)(y_1.UnsafePtr).V0
_ = __t_tag_17
if (uint32(__t_tag_17) == 4063976830) {
__t21 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_21
} else {

}
}
{
var __t_tag_18 uint32 = (*Constructor_Ansi_Codes_EraseData)(x_0.UnsafePtr).V0
_ = __t_tag_18
var __t_and_20 bool = false
if (uint32(__t_tag_18) == 3614722912) {
var __t_tag_19 uint32 = (*Constructor_Ansi_Codes_EraseData)(y_1.UnsafePtr).V0
_ = __t_tag_19
__t_and_20 = (uint32(__t_tag_19) == 3614722912)
} else {

}
if __t_and_20 {
__t21 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_21
} else {

}
}
{
__t21 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_21:
__t22 = __t21
goto end_branch_22
} else {

}
}
{
__t22 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_22:
__t43 = __t22
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 1092505713) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2025333039) {
var __t35 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 2025333039) {
var __t34 gopurs_runtime.Value
{
var __t_tag_23 uint32 = (*Constructor_Ansi_Codes_EraseLine)(x_0.UnsafePtr).V0
_ = __t_tag_23
if (uint32(__t_tag_23) == 3316178357) {
var __t25 gopurs_runtime.Value
{
var __t_tag_24 uint32 = (*Constructor_Ansi_Codes_EraseLine)(y_1.UnsafePtr).V0
_ = __t_tag_24
if (uint32(__t_tag_24) == 3316178357) {
__t25 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_25
} else {

}
}
{
__t25 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_25:
__t34 = __t25
goto end_branch_34
} else {

}
}
{
var __t_tag_26 uint32 = (*Constructor_Ansi_Codes_EraseLine)(y_1.UnsafePtr).V0
_ = __t_tag_26
if (uint32(__t_tag_26) == 3316178357) {
__t34 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_34
} else {

}
}
{
var __t_tag_27 uint32 = (*Constructor_Ansi_Codes_EraseLine)(x_0.UnsafePtr).V0
_ = __t_tag_27
if (uint32(__t_tag_27) == 4063976830) {
var __t29 gopurs_runtime.Value
{
var __t_tag_28 uint32 = (*Constructor_Ansi_Codes_EraseLine)(y_1.UnsafePtr).V0
_ = __t_tag_28
if (uint32(__t_tag_28) == 4063976830) {
__t29 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_29
} else {

}
}
{
__t29 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_29:
__t34 = __t29
goto end_branch_34
} else {

}
}
{
var __t_tag_30 uint32 = (*Constructor_Ansi_Codes_EraseLine)(y_1.UnsafePtr).V0
_ = __t_tag_30
if (uint32(__t_tag_30) == 4063976830) {
__t34 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_34
} else {

}
}
{
var __t_tag_31 uint32 = (*Constructor_Ansi_Codes_EraseLine)(x_0.UnsafePtr).V0
_ = __t_tag_31
var __t_and_33 bool = false
if (uint32(__t_tag_31) == 3614722912) {
var __t_tag_32 uint32 = (*Constructor_Ansi_Codes_EraseLine)(y_1.UnsafePtr).V0
_ = __t_tag_32
__t_and_33 = (uint32(__t_tag_32) == 3614722912)
} else {

}
if __t_and_33 {
__t34 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_34
} else {

}
}
{
__t34 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_34:
__t35 = __t34
goto end_branch_35
} else {

}
}
{
__t35 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_35:
__t43 = __t35
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 2025333039) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1896714441) {
var __t36 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 1896714441) {
__t36 = gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt())).V1, gopurs_runtime.Int((*Constructor_Ansi_Codes_ScrollUp)(x_0.UnsafePtr).V0), gopurs_runtime.Int((*Constructor_Ansi_Codes_ScrollUp)(y_1.UnsafePtr).V0))
goto end_branch_36
} else {

}
}
{
__t36 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_36:
__t43 = __t36
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 1896714441) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3246667774) {
var __t37 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 3246667774) {
__t37 = gopurs_runtime.Apply2(Rebox_Ansi_Codes_4177771502_3308271157(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt())).V1, gopurs_runtime.Int((*Constructor_Ansi_Codes_ScrollDown)(x_0.UnsafePtr).V0), gopurs_runtime.Int((*Constructor_Ansi_Codes_ScrollDown)(y_1.UnsafePtr).V0))
goto end_branch_37
} else {

}
}
{
__t37 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_37:
__t43 = __t37
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 3246667774) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2882975988) {
var __t38 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 2882975988) {
__t38 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_List_Types_ordNonEmptyList(gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Ansi_Codes_ordGraphicsParam()))}), "compare"), gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3123684004_1293498952((*Constructor_Ansi_Codes_Graphics)(x_0.UnsafePtr).V0))}, gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3123684004_1293498952((*Constructor_Ansi_Codes_Graphics)(y_1.UnsafePtr).V0))})
goto end_branch_38
} else {

}
}
{
__t38 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_38:
__t43 = __t38
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 2882975988) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3587861369) {
var __t39 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 3587861369) {
__t39 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_39
} else {

}
}
{
__t39 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_39:
__t43 = __t39
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 3587861369) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 1808899056) {
var __t40 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 1808899056) {
__t40 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_40
} else {

}
}
{
__t40 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_40:
__t43 = __t40
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 1808899056) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 815124786) {
var __t41 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 815124786) {
__t41 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_41
} else {

}
}
{
__t41 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_41:
__t43 = __t41
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 815124786) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 3874307787) {
var __t42 gopurs_runtime.Value
{
if (y_1.Type == 9 && y_1.IntVal == 3874307787) {
__t42 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_42
} else {

}
}
{
__t42 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_42:
__t43 = __t42
goto end_branch_43
} else {

}
}
{
if (y_1.Type == 9 && y_1.IntVal == 3874307787) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
if ((x_0.Type == 9 && x_0.IntVal == 2288131880)) && ((y_1.Type == 9 && y_1.IntVal == 2288131880)) {
__t43 = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
goto end_branch_43
} else {

}
}
{
__t43 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_43:
return __t43
})}))}
	})
	return cache_Ansi_Codes_ordEscapeCode
}

var cache_Ansi_Codes_colorSuffix gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("m", 1)
func Get_Ansi_Codes_colorSuffix() gopurs_runtime.Value {
	return cache_Ansi_Codes_colorSuffix
}

var cache_Ansi_Codes_colorCode gopurs_runtime.Value
var once_Ansi_Codes_colorCode sync.Once
func Get_Ansi_Codes_colorCode() gopurs_runtime.Value {
	once_Ansi_Codes_colorCode.Do(func() {
		cache_Ansi_Codes_colorCode = gopurs_runtime.Func(func(c_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Int(Call_Ansi_Codes_colorCode(uint32(c_0_box.IntVal)))
})
	})
	return cache_Ansi_Codes_colorCode
}

var cache_Ansi_Codes_codeForRenderingMode gopurs_runtime.Value
var once_Ansi_Codes_codeForRenderingMode sync.Once
func Get_Ansi_Codes_codeForRenderingMode() gopurs_runtime.Value {
	once_Ansi_Codes_codeForRenderingMode.Do(func() {
		cache_Ansi_Codes_codeForRenderingMode = gopurs_runtime.Func(func(m_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Int(Call_Ansi_Codes_codeForRenderingMode(uint32(m_0_box.IntVal)))
})
	})
	return cache_Ansi_Codes_codeForRenderingMode
}

var cache_Ansi_Codes_graphicsParamToString gopurs_runtime.Value
var once_Ansi_Codes_graphicsParamToString sync.Once
func Get_Ansi_Codes_graphicsParamToString() gopurs_runtime.Value {
	once_Ansi_Codes_graphicsParamToString.Do(func() {
		cache_Ansi_Codes_graphicsParamToString = gopurs_runtime.Func(func(gp_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(Call_Ansi_Codes_graphicsParamToString(gp_0_box))
})
	})
	return cache_Ansi_Codes_graphicsParamToString
}

var cache_Ansi_Codes_escapeCodeToString gopurs_runtime.Value
var once_Ansi_Codes_escapeCodeToString sync.Once
func Get_Ansi_Codes_escapeCodeToString() gopurs_runtime.Value {
	once_Ansi_Codes_escapeCodeToString.Do(func() {
		cache_Ansi_Codes_escapeCodeToString = gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Str(gopurs_runtime.ConcatString("\x1b[", v_0.StrVal()))
}), gopurs_runtime.Func(func(c_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t8 gopurs_runtime.Value
{
if (c_0.Type == 9 && c_0.IntVal == 4184544292) {
__t8 = gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowIntImpl((*Constructor_Ansi_Codes_Up)(c_0.UnsafePtr).V0), "A"))
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 3383493011) {
__t8 = gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowIntImpl((*Constructor_Ansi_Codes_Down)(c_0.UnsafePtr).V0), "B"))
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 2774854970) {
__t8 = gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowIntImpl((*Constructor_Ansi_Codes_Forward)(c_0.UnsafePtr).V0), "C"))
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 2920501290) {
__t8 = gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowIntImpl((*Constructor_Ansi_Codes_Back)(c_0.UnsafePtr).V0), "D"))
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 502677480) {
__t8 = gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowIntImpl((*Constructor_Ansi_Codes_NextLine)(c_0.UnsafePtr).V0), "E"))
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 2752787422) {
__t8 = gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowIntImpl((*Constructor_Ansi_Codes_PreviousLine)(c_0.UnsafePtr).V0), "F"))
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 3429788168) {
__t8 = gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowIntImpl((*Constructor_Ansi_Codes_HorizontalAbsolute)(c_0.UnsafePtr).V0), "G"))
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 1275819032) {
__t8 = gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString(Data_Show_ShowIntImpl((*Constructor_Ansi_Codes_Position)(c_0.UnsafePtr).V0), ";"), Data_Show_ShowIntImpl((*Constructor_Ansi_Codes_Position)(c_0.UnsafePtr).V1)), "H"))
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 1092505713) {
var __t3 gopurs_runtime.Value
{
var __t_tag_0 uint32 = (*Constructor_Ansi_Codes_EraseData)(c_0.UnsafePtr).V0
_ = __t_tag_0
if (uint32(__t_tag_0) == 3316178357) {
__t3 = gopurs_runtime.Str(gopurs_runtime.ConcatString("0", "J"))
goto end_branch_3
} else {

}
}
{
var __t_tag_1 uint32 = (*Constructor_Ansi_Codes_EraseData)(c_0.UnsafePtr).V0
_ = __t_tag_1
if (uint32(__t_tag_1) == 4063976830) {
__t3 = gopurs_runtime.Str(gopurs_runtime.ConcatString("1", "J"))
goto end_branch_3
} else {

}
}
{
var __t_tag_2 uint32 = (*Constructor_Ansi_Codes_EraseData)(c_0.UnsafePtr).V0
_ = __t_tag_2
if (uint32(__t_tag_2) == 3614722912) {
__t3 = gopurs_runtime.Str(gopurs_runtime.ConcatString("2", "J"))
goto end_branch_3
} else {

}
}
{
__t3 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_3:
__t8 = __t3
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 2025333039) {
var __t7 gopurs_runtime.Value
{
var __t_tag_4 uint32 = (*Constructor_Ansi_Codes_EraseLine)(c_0.UnsafePtr).V0
_ = __t_tag_4
if (uint32(__t_tag_4) == 3316178357) {
__t7 = gopurs_runtime.Str(gopurs_runtime.ConcatString("0", "K"))
goto end_branch_7
} else {

}
}
{
var __t_tag_5 uint32 = (*Constructor_Ansi_Codes_EraseLine)(c_0.UnsafePtr).V0
_ = __t_tag_5
if (uint32(__t_tag_5) == 4063976830) {
__t7 = gopurs_runtime.Str(gopurs_runtime.ConcatString("1", "K"))
goto end_branch_7
} else {

}
}
{
var __t_tag_6 uint32 = (*Constructor_Ansi_Codes_EraseLine)(c_0.UnsafePtr).V0
_ = __t_tag_6
if (uint32(__t_tag_6) == 3614722912) {
__t7 = gopurs_runtime.Str(gopurs_runtime.ConcatString("2", "K"))
goto end_branch_7
} else {

}
}
{
__t7 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_7:
__t8 = __t7
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 1896714441) {
__t8 = gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowIntImpl((*Constructor_Ansi_Codes_ScrollUp)(c_0.UnsafePtr).V0), "S"))
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 3246667774) {
__t8 = gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowIntImpl((*Constructor_Ansi_Codes_ScrollDown)(c_0.UnsafePtr).V0), "T"))
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 2882975988) {
__t8 = gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.Apply2(Call_Data_Foldable_intercalate(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Ansi_Codes___cached_dict_1()), Rebox_Ansi_Codes_1950344881_1201789390(Rebox_Ansi_Codes_1201789390_1950344881(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString())))), gopurs_runtime.StrWithCodeUnits(";", 1), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_NonEmpty_functorNonEmpty(gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3262795586_2812149806(Rebox_Ansi_Codes_2812149806_3262795586(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_List_Types_functorList()))))}), "map"), Get_Ansi_Codes_graphicsParamToString(), gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_3123684004_1293498952((*Constructor_Ansi_Codes_Graphics)(c_0.UnsafePtr).V0))})).StrVal(), "m"))
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 3587861369) {
__t8 = gopurs_runtime.StrWithCodeUnits("s", 1)
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 1808899056) {
__t8 = gopurs_runtime.StrWithCodeUnits("u", 1)
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 815124786) {
__t8 = gopurs_runtime.StrWithCodeUnits("6n", 2)
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 3874307787) {
__t8 = gopurs_runtime.StrWithCodeUnits("?25l", 4)
goto end_branch_8
} else {

}
}
{
if (c_0.Type == 9 && c_0.IntVal == 2288131880) {
__t8 = gopurs_runtime.StrWithCodeUnits("?25h", 4)
goto end_branch_8
} else {

}
}
{
__t8 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_8:
return __t8
}))
	})
	return cache_Ansi_Codes_escapeCodeToString
}

var cache_Ansi_Codes___cached_dict_0 gopurs_runtime.Value
var once_Ansi_Codes___cached_dict_0 sync.Once
func Get_Ansi_Codes___cached_dict_0() gopurs_runtime.Value {
	once_Ansi_Codes___cached_dict_0.Do(func() {
		cache_Ansi_Codes___cached_dict_0 = Call_Data_NonEmpty_foldableNonEmpty(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1022383170_1680800814(Rebox_Ansi_Codes_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList()))))})
	})
	return cache_Ansi_Codes___cached_dict_0
}

var cache_Ansi_Codes___cached_dict_1 gopurs_runtime.Value
var once_Ansi_Codes___cached_dict_1 sync.Once
func Get_Ansi_Codes___cached_dict_1() gopurs_runtime.Value {
	once_Ansi_Codes___cached_dict_1.Do(func() {
		cache_Ansi_Codes___cached_dict_1 = Call_Data_NonEmpty_foldableNonEmpty(gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(Rebox_Ansi_Codes_1022383170_1680800814(Rebox_Ansi_Codes_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList()))))})
	})
	return cache_Ansi_Codes___cached_dict_1
}

type Constructor_Ansi_Codes_Bold struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Dim struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Italic struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Underline struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Inverse struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Strikethrough struct {
	Rc uint32
}


type Constructor_Ansi_Codes_ToEnd struct {
	Rc uint32
}


type Constructor_Ansi_Codes_FromBeginning struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Entire struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Black struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Red struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Green struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Yellow struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Blue struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Magenta struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Cyan struct {
	Rc uint32
}


type Constructor_Ansi_Codes_White struct {
	Rc uint32
}


type Constructor_Ansi_Codes_BrightBlack struct {
	Rc uint32
}


type Constructor_Ansi_Codes_BrightRed struct {
	Rc uint32
}


type Constructor_Ansi_Codes_BrightGreen struct {
	Rc uint32
}


type Constructor_Ansi_Codes_BrightYellow struct {
	Rc uint32
}


type Constructor_Ansi_Codes_BrightBlue struct {
	Rc uint32
}


type Constructor_Ansi_Codes_BrightMagenta struct {
	Rc uint32
}


type Constructor_Ansi_Codes_BrightCyan struct {
	Rc uint32
}


type Constructor_Ansi_Codes_BrightWhite struct {
	Rc uint32
}


type Constructor_Ansi_Codes_Reset struct {
	Rc uint32
}


type Constructor_Ansi_Codes_PMode struct {
	Rc uint32
	V0 uint32
}


type Constructor_Ansi_Codes_PForeground struct {
	Rc uint32
	V0 uint32
}


type Constructor_Ansi_Codes_PBackground struct {
	Rc uint32
	V0 uint32
}


type Constructor_Ansi_Codes_Up struct {
	Rc uint32
	V0 int64
}


type Constructor_Ansi_Codes_Down struct {
	Rc uint32
	V0 int64
}


type Constructor_Ansi_Codes_Forward struct {
	Rc uint32
	V0 int64
}


type Constructor_Ansi_Codes_Back struct {
	Rc uint32
	V0 int64
}


type Constructor_Ansi_Codes_NextLine struct {
	Rc uint32
	V0 int64
}


type Constructor_Ansi_Codes_PreviousLine struct {
	Rc uint32
	V0 int64
}


type Constructor_Ansi_Codes_HorizontalAbsolute struct {
	Rc uint32
	V0 int64
}


type Constructor_Ansi_Codes_Position struct {
	Rc uint32
	V0 int64
	V1 int64
}


type Constructor_Ansi_Codes_EraseData struct {
	Rc uint32
	V0 uint32
}


type Constructor_Ansi_Codes_EraseLine struct {
	Rc uint32
	V0 uint32
}


type Constructor_Ansi_Codes_ScrollUp struct {
	Rc uint32
	V0 int64
}


type Constructor_Ansi_Codes_ScrollDown struct {
	Rc uint32
	V0 int64
}


type Constructor_Ansi_Codes_Graphics struct {
	Rc uint32
	V0 *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]
}


type Constructor_Ansi_Codes_SavePosition struct {
	Rc uint32
}


type Constructor_Ansi_Codes_RestorePosition struct {
	Rc uint32
}


type Constructor_Ansi_Codes_QueryPosition struct {
	Rc uint32
}


type Constructor_Ansi_Codes_HideCursor struct {
	Rc uint32
}


type Constructor_Ansi_Codes_ShowCursor struct {
	Rc uint32
}


func Call_Ansi_Codes_eraseParamToString(ep_0 uint32) string {
var __t0 string
{
if (ep_0 == 3316178357) {
__t0 = "0"
goto end_branch_0
} else {

}
}
{
if (ep_0 == 4063976830) {
__t0 = "1"
goto end_branch_0
} else {

}
}
{
if (ep_0 == 3614722912) {
__t0 = "2"
goto end_branch_0
} else {

}
}
{
__t0 = func() string { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Ansi_Codes_colorCode(c_0 uint32) int64 {
var __t0 int64
{
if (c_0 == 3558611270) {
__t0 = int64(30)
goto end_branch_0
} else {

}
}
{
if (c_0 == 1965766738) {
__t0 = int64(31)
goto end_branch_0
} else {

}
}
{
if (c_0 == 1814247066) {
__t0 = int64(32)
goto end_branch_0
} else {

}
}
{
if (c_0 == 2306717797) {
__t0 = int64(33)
goto end_branch_0
} else {

}
}
{
if (c_0 == 2863668575) {
__t0 = int64(34)
goto end_branch_0
} else {

}
}
{
if (c_0 == 4021052084) {
__t0 = int64(35)
goto end_branch_0
} else {

}
}
{
if (c_0 == 2389970196) {
__t0 = int64(36)
goto end_branch_0
} else {

}
}
{
if (c_0 == 125028454) {
__t0 = int64(37)
goto end_branch_0
} else {

}
}
{
if (c_0 == 1503036932) {
__t0 = int64(90)
goto end_branch_0
} else {

}
}
{
if (c_0 == 2906960400) {
__t0 = int64(91)
goto end_branch_0
} else {

}
}
{
if (c_0 == 3406067544) {
__t0 = int64(92)
goto end_branch_0
} else {

}
}
{
if (c_0 == 3830170535) {
__t0 = int64(93)
goto end_branch_0
} else {

}
}
{
if (c_0 == 2903531357) {
__t0 = int64(94)
goto end_branch_0
} else {

}
}
{
if (c_0 == 3246044598) {
__t0 = int64(95)
goto end_branch_0
} else {

}
}
{
if (c_0 == 4242367702) {
__t0 = int64(96)
goto end_branch_0
} else {

}
}
{
if (c_0 == 3712030308) {
__t0 = int64(97)
goto end_branch_0
} else {

}
}
{
__t0 = func() int64 { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Ansi_Codes_codeForRenderingMode(m_0 uint32) int64 {
var __t0 int64
{
if (m_0 == 2832962756) {
__t0 = int64(1)
goto end_branch_0
} else {

}
}
{
if (m_0 == 3080734401) {
__t0 = int64(2)
goto end_branch_0
} else {

}
}
{
if (m_0 == 3170196251) {
__t0 = int64(3)
goto end_branch_0
} else {

}
}
{
if (m_0 == 3481139591) {
__t0 = int64(4)
goto end_branch_0
} else {

}
}
{
if (m_0 == 1914318769) {
__t0 = int64(7)
goto end_branch_0
} else {

}
}
{
if (m_0 == 2281939432) {
__t0 = int64(9)
goto end_branch_0
} else {

}
}
{
__t0 = func() int64 { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Ansi_Codes_graphicsParamToString(gp_0 gopurs_runtime.Value) string {
var __t41 string
{
if (gp_0.Type == 9 && gp_0.IntVal == 40780596) {
__t41 = "0"
goto end_branch_41
} else {

}
}
{
if (gp_0.Type == 9 && gp_0.IntVal == 1107598066) {
var __t6 int64
{
var __t_tag_0 uint32 = (*Constructor_Ansi_Codes_PMode)(gp_0.UnsafePtr).V0
_ = __t_tag_0
if (uint32(__t_tag_0) == 2832962756) {
__t6 = int64(1)
goto end_branch_6
} else {

}
}
{
var __t_tag_1 uint32 = (*Constructor_Ansi_Codes_PMode)(gp_0.UnsafePtr).V0
_ = __t_tag_1
if (uint32(__t_tag_1) == 3080734401) {
__t6 = int64(2)
goto end_branch_6
} else {

}
}
{
var __t_tag_2 uint32 = (*Constructor_Ansi_Codes_PMode)(gp_0.UnsafePtr).V0
_ = __t_tag_2
if (uint32(__t_tag_2) == 3170196251) {
__t6 = int64(3)
goto end_branch_6
} else {

}
}
{
var __t_tag_3 uint32 = (*Constructor_Ansi_Codes_PMode)(gp_0.UnsafePtr).V0
_ = __t_tag_3
if (uint32(__t_tag_3) == 3481139591) {
__t6 = int64(4)
goto end_branch_6
} else {

}
}
{
var __t_tag_4 uint32 = (*Constructor_Ansi_Codes_PMode)(gp_0.UnsafePtr).V0
_ = __t_tag_4
if (uint32(__t_tag_4) == 1914318769) {
__t6 = int64(7)
goto end_branch_6
} else {

}
}
{
var __t_tag_5 uint32 = (*Constructor_Ansi_Codes_PMode)(gp_0.UnsafePtr).V0
_ = __t_tag_5
if (uint32(__t_tag_5) == 2281939432) {
__t6 = int64(9)
goto end_branch_6
} else {

}
}
{
__t6 = func() int64 { panic("Failed pattern match") }()
}
end_branch_6:
__t41 = Data_Show_ShowIntImpl(__t6)
goto end_branch_41
} else {

}
}
{
if (gp_0.Type == 9 && gp_0.IntVal == 3414560906) {
var __t23 int64
{
var __t_tag_7 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_7
if (uint32(__t_tag_7) == 3558611270) {
__t23 = int64(30)
goto end_branch_23
} else {

}
}
{
var __t_tag_8 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_8
if (uint32(__t_tag_8) == 1965766738) {
__t23 = int64(31)
goto end_branch_23
} else {

}
}
{
var __t_tag_9 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_9
if (uint32(__t_tag_9) == 1814247066) {
__t23 = int64(32)
goto end_branch_23
} else {

}
}
{
var __t_tag_10 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_10
if (uint32(__t_tag_10) == 2306717797) {
__t23 = int64(33)
goto end_branch_23
} else {

}
}
{
var __t_tag_11 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_11
if (uint32(__t_tag_11) == 2863668575) {
__t23 = int64(34)
goto end_branch_23
} else {

}
}
{
var __t_tag_12 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_12
if (uint32(__t_tag_12) == 4021052084) {
__t23 = int64(35)
goto end_branch_23
} else {

}
}
{
var __t_tag_13 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_13
if (uint32(__t_tag_13) == 2389970196) {
__t23 = int64(36)
goto end_branch_23
} else {

}
}
{
var __t_tag_14 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_14
if (uint32(__t_tag_14) == 125028454) {
__t23 = int64(37)
goto end_branch_23
} else {

}
}
{
var __t_tag_15 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_15
if (uint32(__t_tag_15) == 1503036932) {
__t23 = int64(90)
goto end_branch_23
} else {

}
}
{
var __t_tag_16 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_16
if (uint32(__t_tag_16) == 2906960400) {
__t23 = int64(91)
goto end_branch_23
} else {

}
}
{
var __t_tag_17 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_17
if (uint32(__t_tag_17) == 3406067544) {
__t23 = int64(92)
goto end_branch_23
} else {

}
}
{
var __t_tag_18 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_18
if (uint32(__t_tag_18) == 3830170535) {
__t23 = int64(93)
goto end_branch_23
} else {

}
}
{
var __t_tag_19 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_19
if (uint32(__t_tag_19) == 2903531357) {
__t23 = int64(94)
goto end_branch_23
} else {

}
}
{
var __t_tag_20 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_20
if (uint32(__t_tag_20) == 3246044598) {
__t23 = int64(95)
goto end_branch_23
} else {

}
}
{
var __t_tag_21 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_21
if (uint32(__t_tag_21) == 4242367702) {
__t23 = int64(96)
goto end_branch_23
} else {

}
}
{
var __t_tag_22 uint32 = (*Constructor_Ansi_Codes_PForeground)(gp_0.UnsafePtr).V0
_ = __t_tag_22
if (uint32(__t_tag_22) == 3712030308) {
__t23 = int64(97)
goto end_branch_23
} else {

}
}
{
__t23 = func() int64 { panic("Failed pattern match") }()
}
end_branch_23:
__t41 = Data_Show_ShowIntImpl(__t23)
goto end_branch_41
} else {

}
}
{
if (gp_0.Type == 9 && gp_0.IntVal == 54934463) {
var __t40 int64
{
var __t_tag_24 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_24
if (uint32(__t_tag_24) == 3558611270) {
__t40 = int64(40)
goto end_branch_40
} else {

}
}
{
var __t_tag_25 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_25
if (uint32(__t_tag_25) == 1965766738) {
__t40 = int64(41)
goto end_branch_40
} else {

}
}
{
var __t_tag_26 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_26
if (uint32(__t_tag_26) == 1814247066) {
__t40 = int64(42)
goto end_branch_40
} else {

}
}
{
var __t_tag_27 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_27
if (uint32(__t_tag_27) == 2306717797) {
__t40 = int64(43)
goto end_branch_40
} else {

}
}
{
var __t_tag_28 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_28
if (uint32(__t_tag_28) == 2863668575) {
__t40 = int64(44)
goto end_branch_40
} else {

}
}
{
var __t_tag_29 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_29
if (uint32(__t_tag_29) == 4021052084) {
__t40 = int64(45)
goto end_branch_40
} else {

}
}
{
var __t_tag_30 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_30
if (uint32(__t_tag_30) == 2389970196) {
__t40 = int64(46)
goto end_branch_40
} else {

}
}
{
var __t_tag_31 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_31
if (uint32(__t_tag_31) == 125028454) {
__t40 = int64(47)
goto end_branch_40
} else {

}
}
{
var __t_tag_32 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_32
if (uint32(__t_tag_32) == 1503036932) {
__t40 = int64(100)
goto end_branch_40
} else {

}
}
{
var __t_tag_33 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_33
if (uint32(__t_tag_33) == 2906960400) {
__t40 = int64(101)
goto end_branch_40
} else {

}
}
{
var __t_tag_34 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_34
if (uint32(__t_tag_34) == 3406067544) {
__t40 = int64(102)
goto end_branch_40
} else {

}
}
{
var __t_tag_35 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_35
if (uint32(__t_tag_35) == 3830170535) {
__t40 = int64(103)
goto end_branch_40
} else {

}
}
{
var __t_tag_36 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_36
if (uint32(__t_tag_36) == 2903531357) {
__t40 = int64(104)
goto end_branch_40
} else {

}
}
{
var __t_tag_37 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_37
if (uint32(__t_tag_37) == 3246044598) {
__t40 = int64(105)
goto end_branch_40
} else {

}
}
{
var __t_tag_38 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_38
if (uint32(__t_tag_38) == 4242367702) {
__t40 = int64(106)
goto end_branch_40
} else {

}
}
{
var __t_tag_39 uint32 = (*Constructor_Ansi_Codes_PBackground)(gp_0.UnsafePtr).V0
_ = __t_tag_39
if (uint32(__t_tag_39) == 3712030308) {
__t40 = int64(107)
goto end_branch_40
} else {

}
}
{
__t40 = func() int64 { panic("Failed pattern match") }()
}
end_branch_40:
__t41 = Data_Show_ShowIntImpl(__t40)
goto end_branch_41
} else {

}
}
{
__t41 = func() string { panic("Failed pattern match") }()
}
end_branch_41:
return __t41
}

func Rebox_Ansi_Codes_1022383170_1680800814(in *Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Foldable_Foldable[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_1201789390_1950344881(in *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]) *Constructor_Data_Monoid_Monoid[string] {
	if in == nil { return nil }
	out := &Constructor_Data_Monoid_Monoid[string]{}
		out.V0 = in.V0
		out.V1 = in.V1.StrVal()
	return out
}

func Rebox_Ansi_Codes_1209612131_1386611502(in *Constructor_Data_Show_Show[uint32]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_127695515_242610358(in *Constructor_Data_Show_Generic_GenericShowArgs[uint32]) *Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_1293498952_3123684004(in *Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_1386611502_1209612131(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[uint32] {
	if in == nil { return nil }
	return (*Constructor_Data_Show_Show[uint32])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil { return nil }
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_1636311157_1386611502(in *Constructor_Data_Show_Show[int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_1680800814_1022383170(in *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) *Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_1950344881_1201789390(in *Constructor_Data_Monoid_Monoid[string]) *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]{}
		out.V0 = in.V0
		out.V1 = gopurs_runtime.Str(in.V1)
	return out
}

func Rebox_Ansi_Codes_242610358_127695515(in *Constructor_Data_Show_Generic_GenericShowArgs[gopurs_runtime.Value]) *Constructor_Data_Show_Generic_GenericShowArgs[uint32] {
	if in == nil { return nil }
	return (*Constructor_Data_Show_Generic_GenericShowArgs[uint32])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_2812149806_3262795586(in *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) *Constructor_Data_Functor_Functor[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil { return nil }
	return (*Constructor_Data_Functor_Functor[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_2818661616_660272253(in *Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Generic_Rep_Generic[uint32, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Generic_Rep_Generic[uint32, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_3123684004_1293498952(in *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_3262795586_2812149806(in *Constructor_Data_Functor_Functor[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Functor_Functor[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Functor_Functor[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_3730953251_4177771502(in *Constructor_Data_Ord_Ord[uint32]) *Constructor_Data_Ord_Ord[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Ord_Ord[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_3768443459_3790796878(in *Constructor_Data_Eq_Eq[uint32]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_3790796878_3768443459(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[uint32] {
	if in == nil { return nil }
	return (*Constructor_Data_Eq_Eq[uint32])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_4177771502_3308271157(in *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) *Constructor_Data_Ord_Ord[int64] {
	if in == nil { return nil }
	return (*Constructor_Data_Ord_Ord[int64])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_4177771502_3730953251(in *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) *Constructor_Data_Ord_Ord[uint32] {
	if in == nil { return nil }
	return (*Constructor_Data_Ord_Ord[uint32])(unsafe.Pointer(in))
}

func Rebox_Ansi_Codes_660272253_2818661616(in *Constructor_Data_Generic_Rep_Generic[uint32, gopurs_runtime.Value]) *Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}



var GopursRecordKeys_416e73695f436f646573_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")
