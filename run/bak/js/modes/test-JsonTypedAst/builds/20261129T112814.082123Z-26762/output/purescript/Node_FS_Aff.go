package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Node_FS_Aff_voidLeft gopurs_runtime.Value
var once_Node_FS_Aff_voidLeft sync.Once
func Get_Node_FS_Aff_voidLeft() gopurs_runtime.Value {
	once_Node_FS_Aff_voidLeft.Do(func() {
		cache_Node_FS_Aff_voidLeft = Get_Data_Functor_voidLeft__119224067()
	})
	return cache_Node_FS_Aff_voidLeft
}

var cache_Node_FS_Aff_discard gopurs_runtime.Value
var once_Node_FS_Aff_discard sync.Once
func Get_Node_FS_Aff_discard() gopurs_runtime.Value {
	once_Node_FS_Aff_discard.Do(func() {
		cache_Node_FS_Aff_discard = Get_Control_Bind_discard__1192935977()
	})
	return cache_Node_FS_Aff_discard
}

var cache_Node_FS_Aff_compose gopurs_runtime.Value
var once_Node_FS_Aff_compose sync.Once
func Get_Node_FS_Aff_compose() gopurs_runtime.Value {
	once_Node_FS_Aff_compose.Do(func() {
		cache_Node_FS_Aff_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Node_FS_Aff_compose
}

var cache_Node_FS_Aff_pure gopurs_runtime.Value
var once_Node_FS_Aff_pure sync.Once
func Get_Node_FS_Aff_pure() gopurs_runtime.Value {
	once_Node_FS_Aff_pure.Do(func() {
		cache_Node_FS_Aff_pure = Get_Control_Applicative_pure__3156000668()
	})
	return cache_Node_FS_Aff_pure
}

var cache_Node_FS_Aff_compose1 gopurs_runtime.Value
var once_Node_FS_Aff_compose1 sync.Once
func Get_Node_FS_Aff_compose1() gopurs_runtime.Value {
	once_Node_FS_Aff_compose1.Do(func() {
		cache_Node_FS_Aff_compose1 = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Node_FS_Aff_compose1
}

var cache_Node_FS_Aff_toAff gopurs_runtime.Value
var once_Node_FS_Aff_toAff sync.Once
func Get_Node_FS_Aff_toAff() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff.Do(func() {
		cache_Node_FS_Aff_toAff = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff(p_0_box)
})
	})
	return cache_Node_FS_Aff_toAff
}

var cache_Node_FS_Aff_toAff__3178375572 gopurs_runtime.Value
var once_Node_FS_Aff_toAff__3178375572 sync.Once
func Get_Node_FS_Aff_toAff__3178375572() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff__3178375572.Do(func() {
		cache_Node_FS_Aff_toAff__3178375572 = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff__3178375572(p_0_box)
})
	})
	return cache_Node_FS_Aff_toAff__3178375572
}

var cache_Node_FS_Aff_toAff__3285638164 gopurs_runtime.Value
var once_Node_FS_Aff_toAff__3285638164 sync.Once
func Get_Node_FS_Aff_toAff__3285638164() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff__3285638164.Do(func() {
		cache_Node_FS_Aff_toAff__3285638164 = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff__3285638164(p_0_box)
})
	})
	return cache_Node_FS_Aff_toAff__3285638164
}

var cache_Node_FS_Aff_toAff__1717124724 gopurs_runtime.Value
var once_Node_FS_Aff_toAff__1717124724 sync.Once
func Get_Node_FS_Aff_toAff__1717124724() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff__1717124724.Do(func() {
		cache_Node_FS_Aff_toAff__1717124724 = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff__1717124724(p_0_box)
})
	})
	return cache_Node_FS_Aff_toAff__1717124724
}

var cache_Node_FS_Aff_toAff__2003674836 gopurs_runtime.Value
var once_Node_FS_Aff_toAff__2003674836 sync.Once
func Get_Node_FS_Aff_toAff__2003674836() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff__2003674836.Do(func() {
		cache_Node_FS_Aff_toAff__2003674836 = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff__2003674836(p_0_box)
})
	})
	return cache_Node_FS_Aff_toAff__2003674836
}

var cache_Node_FS_Aff_toAff__3523545172 gopurs_runtime.Value
var once_Node_FS_Aff_toAff__3523545172 sync.Once
func Get_Node_FS_Aff_toAff__3523545172() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff__3523545172.Do(func() {
		cache_Node_FS_Aff_toAff__3523545172 = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff__3523545172(p_0_box)
})
	})
	return cache_Node_FS_Aff_toAff__3523545172
}

var cache_Node_FS_Aff_toAff__3845632980 gopurs_runtime.Value
var once_Node_FS_Aff_toAff__3845632980 sync.Once
func Get_Node_FS_Aff_toAff__3845632980() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff__3845632980.Do(func() {
		cache_Node_FS_Aff_toAff__3845632980 = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff__3845632980(p_0_box)
})
	})
	return cache_Node_FS_Aff_toAff__3845632980
}

var cache_Node_FS_Aff_toAff__1657104020 gopurs_runtime.Value
var once_Node_FS_Aff_toAff__1657104020 sync.Once
func Get_Node_FS_Aff_toAff__1657104020() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff__1657104020.Do(func() {
		cache_Node_FS_Aff_toAff__1657104020 = gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff__1657104020(p_0_box)
})
	})
	return cache_Node_FS_Aff_toAff__1657104020
}

var cache_Node_FS_Aff_toAff1 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1 sync.Once
func Get_Node_FS_Aff_toAff1() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1.Do(func() {
		cache_Node_FS_Aff_toAff1 = gopurs_runtime.Func2(func(f_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1(f_0_box, a_1_box)
})
	})
	return cache_Node_FS_Aff_toAff1
}

var cache_Node_FS_Aff_toAff1__2513917714 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1__2513917714 sync.Once
func Get_Node_FS_Aff_toAff1__2513917714() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1__2513917714.Do(func() {
		cache_Node_FS_Aff_toAff1__2513917714 = gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1__2513917714(f_unused_0_box, a_1_box)
})
	})
	return cache_Node_FS_Aff_toAff1__2513917714
}

var cache_Node_FS_Aff_toAff1__807624754 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1__807624754 sync.Once
func Get_Node_FS_Aff_toAff1__807624754() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1__807624754.Do(func() {
		cache_Node_FS_Aff_toAff1__807624754 = gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1__807624754(f_unused_0_box, a_1_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff1__807624754
}

var cache_Node_FS_Aff_toAff1__842726168 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1__842726168 sync.Once
func Get_Node_FS_Aff_toAff1__842726168() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1__842726168.Do(func() {
		cache_Node_FS_Aff_toAff1__842726168 = gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1__842726168(f_unused_0_box, a_1_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff1__842726168
}

var cache_Node_FS_Aff_toAff1__2642122196 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1__2642122196 sync.Once
func Get_Node_FS_Aff_toAff1__2642122196() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1__2642122196.Do(func() {
		cache_Node_FS_Aff_toAff1__2642122196 = gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1__2642122196(f_unused_0_box, a_1_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff1__2642122196
}

var cache_Node_FS_Aff_toAff1__2188339755 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1__2188339755 sync.Once
func Get_Node_FS_Aff_toAff1__2188339755() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1__2188339755.Do(func() {
		cache_Node_FS_Aff_toAff1__2188339755 = gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1__2188339755(f_unused_0_box, a_1_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff1__2188339755
}

var cache_Node_FS_Aff_toAff1__4120886728 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1__4120886728 sync.Once
func Get_Node_FS_Aff_toAff1__4120886728() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1__4120886728.Do(func() {
		cache_Node_FS_Aff_toAff1__4120886728 = gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1__4120886728(f_unused_0_box, a_1_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff1__4120886728
}

var cache_Node_FS_Aff_toAff1__452676660 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1__452676660 sync.Once
func Get_Node_FS_Aff_toAff1__452676660() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1__452676660.Do(func() {
		cache_Node_FS_Aff_toAff1__452676660 = gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1__452676660(f_unused_0_box, a_1_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff1__452676660
}

var cache_Node_FS_Aff_toAff1__3336477105 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1__3336477105 sync.Once
func Get_Node_FS_Aff_toAff1__3336477105() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1__3336477105.Do(func() {
		cache_Node_FS_Aff_toAff1__3336477105 = gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1__3336477105(f_unused_0_box, a_1_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff1__3336477105
}

var cache_Node_FS_Aff_toAff1__4170596191 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1__4170596191 sync.Once
func Get_Node_FS_Aff_toAff1__4170596191() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1__4170596191.Do(func() {
		cache_Node_FS_Aff_toAff1__4170596191 = gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1__4170596191(f_unused_0_box, a_1_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff1__4170596191
}

var cache_Node_FS_Aff_toAff1__1101416377 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1__1101416377 sync.Once
func Get_Node_FS_Aff_toAff1__1101416377() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1__1101416377.Do(func() {
		cache_Node_FS_Aff_toAff1__1101416377 = gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1__1101416377(f_unused_0_box, a_1_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff1__1101416377
}

var cache_Node_FS_Aff_toAff1__3188972070 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1__3188972070 sync.Once
func Get_Node_FS_Aff_toAff1__3188972070() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1__3188972070.Do(func() {
		cache_Node_FS_Aff_toAff1__3188972070 = gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1__3188972070(f_unused_0_box, a_1_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff1__3188972070
}

var cache_Node_FS_Aff_toAff1__842007645 gopurs_runtime.Value
var once_Node_FS_Aff_toAff1__842007645 sync.Once
func Get_Node_FS_Aff_toAff1__842007645() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff1__842007645.Do(func() {
		cache_Node_FS_Aff_toAff1__842007645 = gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff1__842007645(f_unused_0_box, a_1_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff1__842007645
}

var cache_Node_FS_Aff_unlink gopurs_runtime.Value
var once_Node_FS_Aff_unlink sync.Once
func Get_Node_FS_Aff_unlink() gopurs_runtime.Value {
	once_Node_FS_Aff_unlink.Do(func() {
		cache_Node_FS_Aff_unlink = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff1__842007645(), Get_Node_FS_Async_unlink())
	})
	return cache_Node_FS_Aff_unlink
}

var cache_Node_FS_Aff_toAff2 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2 sync.Once
func Get_Node_FS_Aff_toAff2() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2.Do(func() {
		cache_Node_FS_Aff_toAff2 = gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2(f_0_box, a_1_box, b_2_box)
})
	})
	return cache_Node_FS_Aff_toAff2
}

var cache_Node_FS_Aff_toAff2__4146091535 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__4146091535 sync.Once
func Get_Node_FS_Aff_toAff2__4146091535() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__4146091535.Do(func() {
		cache_Node_FS_Aff_toAff2__4146091535 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__4146091535(f_unused_0_box, uint32(a_1_box.IntVal), b_2_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff2__4146091535
}

var cache_Node_FS_Aff_toAff2__1613052074 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__1613052074 sync.Once
func Get_Node_FS_Aff_toAff2__1613052074() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__1613052074.Do(func() {
		cache_Node_FS_Aff_toAff2__1613052074 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__1613052074(f_unused_0_box, a_1_box, b_2_box)
})
	})
	return cache_Node_FS_Aff_toAff2__1613052074
}

var cache_Node_FS_Aff_toAff2__3028881795 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__3028881795 sync.Once
func Get_Node_FS_Aff_toAff2__3028881795() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__3028881795.Do(func() {
		cache_Node_FS_Aff_toAff2__3028881795 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__3028881795(f_unused_0_box, a_1_box, b_2_box)
})
	})
	return cache_Node_FS_Aff_toAff2__3028881795
}

var cache_Node_FS_Aff_toAff2__1688858926 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__1688858926 sync.Once
func Get_Node_FS_Aff_toAff2__1688858926() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__1688858926.Do(func() {
		cache_Node_FS_Aff_toAff2__1688858926 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__1688858926(f_unused_0_box, a_1_box.StrVal(), b_2_box)
})
	})
	return cache_Node_FS_Aff_toAff2__1688858926
}

var cache_Node_FS_Aff_toAff2__1400029885 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__1400029885 sync.Once
func Get_Node_FS_Aff_toAff2__1400029885() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__1400029885.Do(func() {
		cache_Node_FS_Aff_toAff2__1400029885 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__1400029885(f_unused_0_box, a_1_box.StrVal(), b_2_box)
})
	})
	return cache_Node_FS_Aff_toAff2__1400029885
}

var cache_Node_FS_Aff_toAff2__2449837871 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__2449837871 sync.Once
func Get_Node_FS_Aff_toAff2__2449837871() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__2449837871.Do(func() {
		cache_Node_FS_Aff_toAff2__2449837871 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__2449837871(f_unused_0_box, a_1_box.StrVal(), uint32(b_2_box.IntVal))
})
	})
	return cache_Node_FS_Aff_toAff2__2449837871
}

var cache_Node_FS_Aff_toAff2__3358338792 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__3358338792 sync.Once
func Get_Node_FS_Aff_toAff2__3358338792() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__3358338792.Do(func() {
		cache_Node_FS_Aff_toAff2__3358338792 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__3358338792(f_unused_0_box, a_1_box.StrVal(), b_2_box.IntVal)
})
	})
	return cache_Node_FS_Aff_toAff2__3358338792
}

var cache_Node_FS_Aff_toAff2__4051360670 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__4051360670 sync.Once
func Get_Node_FS_Aff_toAff2__4051360670() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__4051360670.Do(func() {
		cache_Node_FS_Aff_toAff2__4051360670 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__4051360670(f_unused_0_box, a_1_box.StrVal(), func() struct{
	force bool
	maxRetries int64
	recursive bool
	retryDelay int64
/*gopurs:record-v1:4:0066006f007200630065,006d006100780052006500740072006900650073,007200650063007500720073006900760065,0072006500740072007900440065006c00610079*/
} {
					orig := b_2_box
					_ = orig
					clone := struct{
	force bool
	maxRetries int64
	recursive bool
	retryDelay int64
/*gopurs:record-v1:4:0066006f007200630065,006d006100780052006500740072006900650073,007200650063007500720073006900760065,0072006500740072007900440065006c00610079*/
}{}
					clone.force = (gopurs_runtime.RecordGet(orig, "force").IntVal) != (0)
					clone.maxRetries = gopurs_runtime.RecordGet(orig, "maxRetries").IntVal
					clone.recursive = (gopurs_runtime.RecordGet(orig, "recursive").IntVal) != (0)
					clone.retryDelay = gopurs_runtime.RecordGet(orig, "retryDelay").IntVal
					return clone
				}())
})
	})
	return cache_Node_FS_Aff_toAff2__4051360670
}

var cache_Node_FS_Aff_toAff2__1621300897 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__1621300897 sync.Once
func Get_Node_FS_Aff_toAff2__1621300897() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__1621300897.Do(func() {
		cache_Node_FS_Aff_toAff2__1621300897 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__1621300897(f_unused_0_box, a_1_box.StrVal(), func() struct{
	maxRetries int64
	retryDelay int64
/*gopurs:record-v1:2:006d006100780052006500740072006900650073,0072006500740072007900440065006c00610079*/
} {
					orig := b_2_box
					_ = orig
					clone := struct{
	maxRetries int64
	retryDelay int64
/*gopurs:record-v1:2:006d006100780052006500740072006900650073,0072006500740072007900440065006c00610079*/
}{}
if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
if recordProjection_keys != nil && recordProjection_keys.K0 == "maxRetries" && recordProjection_keys.K1 == "retryDelay" {
clone.maxRetries = recordProjection_value0
clone.retryDelay = recordProjection_value1
return clone
}
}
					clone.maxRetries = gopurs_runtime.RecordGet(orig, "maxRetries").IntVal
					clone.retryDelay = gopurs_runtime.RecordGet(orig, "retryDelay").IntVal
					return clone
				}())
})
	})
	return cache_Node_FS_Aff_toAff2__1621300897
}

var cache_Node_FS_Aff_toAff2__1563756568 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__1563756568 sync.Once
func Get_Node_FS_Aff_toAff2__1563756568() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__1563756568.Do(func() {
		cache_Node_FS_Aff_toAff2__1563756568 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__1563756568(f_unused_0_box, a_1_box.StrVal(), func() struct{
	mode struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}
	recursive bool
/*gopurs:record-v1:2:006d006f00640065,007200650063007500720073006900760065*/
} {
					orig := b_2_box
					_ = orig
					clone := struct{
	mode struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}
	recursive bool
/*gopurs:record-v1:2:006d006f00640065,007200650063007500720073006900760065*/
}{}
					clone.mode = func() struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
} {
					orig := gopurs_runtime.RecordGet(orig, "mode")
					_ = orig
					clone := struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}{}
					clone.g = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := gopurs_runtime.RecordGet(orig, "g")
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
					clone.o = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := gopurs_runtime.RecordGet(orig, "o")
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
					clone.u = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := gopurs_runtime.RecordGet(orig, "u")
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
					return clone
				}()
					clone.recursive = (gopurs_runtime.RecordGet(orig, "recursive").IntVal) != (0)
					return clone
				}())
})
	})
	return cache_Node_FS_Aff_toAff2__1563756568
}

var cache_Node_FS_Aff_toAff2__3674589643 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__3674589643 sync.Once
func Get_Node_FS_Aff_toAff2__3674589643() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__3674589643.Do(func() {
		cache_Node_FS_Aff_toAff2__3674589643 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__3674589643(f_unused_0_box, a_1_box.StrVal(), func() struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
} {
					orig := b_2_box
					_ = orig
					clone := struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}{}
					clone.g = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := gopurs_runtime.RecordGet(orig, "g")
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
					clone.o = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := gopurs_runtime.RecordGet(orig, "o")
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
					clone.u = func() struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
} {
					orig := gopurs_runtime.RecordGet(orig, "u")
					_ = orig
					clone := struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}{}
					clone.r = (gopurs_runtime.RecordGet(orig, "r").IntVal) != (0)
					clone.w = (gopurs_runtime.RecordGet(orig, "w").IntVal) != (0)
					clone.x = (gopurs_runtime.RecordGet(orig, "x").IntVal) != (0)
					return clone
				}()
					return clone
				}())
})
	})
	return cache_Node_FS_Aff_toAff2__3674589643
}

var cache_Node_FS_Aff_toAff2__496232229 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__496232229 sync.Once
func Get_Node_FS_Aff_toAff2__496232229() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__496232229.Do(func() {
		cache_Node_FS_Aff_toAff2__496232229 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__496232229(f_unused_0_box, a_1_box.StrVal(), b_2_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff2__496232229
}

var cache_Node_FS_Aff_toAff2__4178784550 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__4178784550 sync.Once
func Get_Node_FS_Aff_toAff2__4178784550() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__4178784550.Do(func() {
		cache_Node_FS_Aff_toAff2__4178784550 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__4178784550(f_unused_0_box, a_1_box.StrVal(), b_2_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff2__4178784550
}

var cache_Node_FS_Aff_toAff2__938894806 gopurs_runtime.Value
var once_Node_FS_Aff_toAff2__938894806 sync.Once
func Get_Node_FS_Aff_toAff2__938894806() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff2__938894806.Do(func() {
		cache_Node_FS_Aff_toAff2__938894806 = gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff2__938894806(f_unused_0_box, a_1_box.StrVal(), b_2_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff2__938894806
}

var cache_Node_FS_Aff_truncate gopurs_runtime.Value
var once_Node_FS_Aff_truncate sync.Once
func Get_Node_FS_Aff_truncate() gopurs_runtime.Value {
	once_Node_FS_Aff_truncate.Do(func() {
		cache_Node_FS_Aff_truncate = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__3358338792(), Get_Node_FS_Async_truncate())
	})
	return cache_Node_FS_Aff_truncate
}

var cache_Node_FS_Aff_writeFile gopurs_runtime.Value
var once_Node_FS_Aff_writeFile sync.Once
func Get_Node_FS_Aff_writeFile() gopurs_runtime.Value {
	once_Node_FS_Aff_writeFile.Do(func() {
		cache_Node_FS_Aff_writeFile = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__1400029885(), Get_Node_FS_Async_writeFile())
	})
	return cache_Node_FS_Aff_writeFile
}

var cache_Node_FS_Aff_toAff3 gopurs_runtime.Value
var once_Node_FS_Aff_toAff3 sync.Once
func Get_Node_FS_Aff_toAff3() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff3.Do(func() {
		cache_Node_FS_Aff_toAff3 = gopurs_runtime.Func4(func(f_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value, c_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff3(f_0_box, a_1_box, b_2_box, c_3_box)
})
	})
	return cache_Node_FS_Aff_toAff3
}

var cache_Node_FS_Aff_toAff3__1700126195 gopurs_runtime.Value
var once_Node_FS_Aff_toAff3__1700126195 sync.Once
func Get_Node_FS_Aff_toAff3__1700126195() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff3__1700126195.Do(func() {
		cache_Node_FS_Aff_toAff3__1700126195 = gopurs_runtime.Func4(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value, c_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff3__1700126195(f_unused_0_box, uint32(a_1_box.IntVal), b_2_box.StrVal(), c_3_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff3__1700126195
}

var cache_Node_FS_Aff_toAff3__3618973312 gopurs_runtime.Value
var once_Node_FS_Aff_toAff3__3618973312 sync.Once
func Get_Node_FS_Aff_toAff3__3618973312() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff3__3618973312.Do(func() {
		cache_Node_FS_Aff_toAff3__3618973312 = gopurs_runtime.Func4(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value, c_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff3__3618973312(f_unused_0_box, uint32(a_1_box.IntVal), b_2_box.StrVal(), c_3_box.StrVal())
})
	})
	return cache_Node_FS_Aff_toAff3__3618973312
}

var cache_Node_FS_Aff_toAff3__2936868821 gopurs_runtime.Value
var once_Node_FS_Aff_toAff3__2936868821 sync.Once
func Get_Node_FS_Aff_toAff3__2936868821() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff3__2936868821.Do(func() {
		cache_Node_FS_Aff_toAff3__2936868821 = gopurs_runtime.Func4(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value, c_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff3__2936868821(f_unused_0_box, a_1_box.StrVal(), gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](b_2_box), gopurs_runtime.CoerceToStruct[Constructor_Data_DateTime_DateTime](c_3_box))
})
	})
	return cache_Node_FS_Aff_toAff3__2936868821
}

var cache_Node_FS_Aff_toAff3__2335045328 gopurs_runtime.Value
var once_Node_FS_Aff_toAff3__2335045328 sync.Once
func Get_Node_FS_Aff_toAff3__2335045328() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff3__2335045328.Do(func() {
		cache_Node_FS_Aff_toAff3__2335045328 = gopurs_runtime.Func4(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value, c_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff3__2335045328(f_unused_0_box, a_1_box.StrVal(), uint32(b_2_box.IntVal), Rebox_Node_FS_Aff_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](c_3_box)))
})
	})
	return cache_Node_FS_Aff_toAff3__2335045328
}

var cache_Node_FS_Aff_toAff3__198719419 gopurs_runtime.Value
var once_Node_FS_Aff_toAff3__198719419 sync.Once
func Get_Node_FS_Aff_toAff3__198719419() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff3__198719419.Do(func() {
		cache_Node_FS_Aff_toAff3__198719419 = gopurs_runtime.Func4(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value, c_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff3__198719419(f_unused_0_box, a_1_box.StrVal(), b_2_box.IntVal, c_3_box.IntVal)
})
	})
	return cache_Node_FS_Aff_toAff3__198719419
}

var cache_Node_FS_Aff_toAff3__189151938 gopurs_runtime.Value
var once_Node_FS_Aff_toAff3__189151938 sync.Once
func Get_Node_FS_Aff_toAff3__189151938() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff3__189151938.Do(func() {
		cache_Node_FS_Aff_toAff3__189151938 = gopurs_runtime.Func4(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value, c_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff3__189151938(f_unused_0_box, a_1_box.StrVal(), b_2_box.StrVal(), c_3_box)
})
	})
	return cache_Node_FS_Aff_toAff3__189151938
}

var cache_Node_FS_Aff_toAff3__372044897 gopurs_runtime.Value
var once_Node_FS_Aff_toAff3__372044897 sync.Once
func Get_Node_FS_Aff_toAff3__372044897() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff3__372044897.Do(func() {
		cache_Node_FS_Aff_toAff3__372044897 = gopurs_runtime.Func4(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value, c_3_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff3__372044897(f_unused_0_box, a_1_box.StrVal(), b_2_box.StrVal(), uint32(c_3_box.IntVal))
})
	})
	return cache_Node_FS_Aff_toAff3__372044897
}

var cache_Node_FS_Aff_utimes gopurs_runtime.Value
var once_Node_FS_Aff_utimes sync.Once
func Get_Node_FS_Aff_utimes() gopurs_runtime.Value {
	once_Node_FS_Aff_utimes.Do(func() {
		cache_Node_FS_Aff_utimes = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff3__2936868821(), Get_Node_FS_Async_utimes())
	})
	return cache_Node_FS_Aff_utimes
}

var cache_Node_FS_Aff_writeTextFile gopurs_runtime.Value
var once_Node_FS_Aff_writeTextFile sync.Once
func Get_Node_FS_Aff_writeTextFile() gopurs_runtime.Value {
	once_Node_FS_Aff_writeTextFile.Do(func() {
		cache_Node_FS_Aff_writeTextFile = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff3__3618973312(), Get_Node_FS_Async_writeTextFile())
	})
	return cache_Node_FS_Aff_writeTextFile
}

var cache_Node_FS_Aff_toAff5 gopurs_runtime.Value
var once_Node_FS_Aff_toAff5 sync.Once
func Get_Node_FS_Aff_toAff5() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff5.Do(func() {
		cache_Node_FS_Aff_toAff5 = gopurs_runtime.Func6(func(f_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value, c_3_box gopurs_runtime.Value, d_4_box gopurs_runtime.Value, e_5_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff5(f_0_box, a_1_box, b_2_box, c_3_box, d_4_box, e_5_box)
})
	})
	return cache_Node_FS_Aff_toAff5
}

var cache_Node_FS_Aff_toAff5__1821725846 gopurs_runtime.Value
var once_Node_FS_Aff_toAff5__1821725846 sync.Once
func Get_Node_FS_Aff_toAff5__1821725846() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff5__1821725846.Do(func() {
		cache_Node_FS_Aff_toAff5__1821725846 = gopurs_runtime.Func6(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value, c_3_box gopurs_runtime.Value, d_4_box gopurs_runtime.Value, e_5_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff5__1821725846(f_unused_0_box, a_1_box, b_2_box, c_3_box.IntVal, d_4_box.IntVal, Rebox_Node_FS_Aff_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](e_5_box)))
})
	})
	return cache_Node_FS_Aff_toAff5__1821725846
}

var cache_Node_FS_Aff_toAff5__34888153 gopurs_runtime.Value
var once_Node_FS_Aff_toAff5__34888153 sync.Once
func Get_Node_FS_Aff_toAff5__34888153() gopurs_runtime.Value {
	once_Node_FS_Aff_toAff5__34888153.Do(func() {
		cache_Node_FS_Aff_toAff5__34888153 = gopurs_runtime.Func6(func(f_unused_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value, c_3_box gopurs_runtime.Value, d_4_box gopurs_runtime.Value, e_5_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff5__34888153(f_unused_0_box, a_1_box, b_2_box, c_3_box.IntVal, d_4_box.IntVal, Rebox_Node_FS_Aff_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](e_5_box)))
})
	})
	return cache_Node_FS_Aff_toAff5__34888153
}

var cache_Node_FS_Aff_symlink gopurs_runtime.Value
var once_Node_FS_Aff_symlink sync.Once
func Get_Node_FS_Aff_symlink() gopurs_runtime.Value {
	once_Node_FS_Aff_symlink.Do(func() {
		cache_Node_FS_Aff_symlink = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff3__372044897(), Get_Node_FS_Async_symlink())
	})
	return cache_Node_FS_Aff_symlink
}

var cache_Node_FS_Aff_stat gopurs_runtime.Value
var once_Node_FS_Aff_stat sync.Once
func Get_Node_FS_Aff_stat() gopurs_runtime.Value {
	once_Node_FS_Aff_stat.Do(func() {
		cache_Node_FS_Aff_stat = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff1__2642122196(), Get_Node_FS_Async_stat())
	})
	return cache_Node_FS_Aff_stat
}

var cache_Node_FS_Aff_rmdir_prime_ gopurs_runtime.Value
var once_Node_FS_Aff_rmdir_prime_ sync.Once
func Get_Node_FS_Aff_rmdir_prime_() gopurs_runtime.Value {
	once_Node_FS_Aff_rmdir_prime_.Do(func() {
		cache_Node_FS_Aff_rmdir_prime_ = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__1621300897(), Get_Node_FS_Async_rmdir_prime_())
	})
	return cache_Node_FS_Aff_rmdir_prime_
}

var cache_Node_FS_Aff_rmdir gopurs_runtime.Value
var once_Node_FS_Aff_rmdir sync.Once
func Get_Node_FS_Aff_rmdir() gopurs_runtime.Value {
	once_Node_FS_Aff_rmdir.Do(func() {
		cache_Node_FS_Aff_rmdir = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff1__3188972070(), Get_Node_FS_Async_rmdir())
	})
	return cache_Node_FS_Aff_rmdir
}

var cache_Node_FS_Aff_rm_prime_ gopurs_runtime.Value
var once_Node_FS_Aff_rm_prime_ sync.Once
func Get_Node_FS_Aff_rm_prime_() gopurs_runtime.Value {
	once_Node_FS_Aff_rm_prime_.Do(func() {
		cache_Node_FS_Aff_rm_prime_ = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__4051360670(), Get_Node_FS_Async_rm_prime_())
	})
	return cache_Node_FS_Aff_rm_prime_
}

var cache_Node_FS_Aff_rm gopurs_runtime.Value
var once_Node_FS_Aff_rm sync.Once
func Get_Node_FS_Aff_rm() gopurs_runtime.Value {
	once_Node_FS_Aff_rm.Do(func() {
		cache_Node_FS_Aff_rm = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff1__1101416377(), Get_Node_FS_Async_rm())
	})
	return cache_Node_FS_Aff_rm
}

var cache_Node_FS_Aff_rename gopurs_runtime.Value
var once_Node_FS_Aff_rename sync.Once
func Get_Node_FS_Aff_rename() gopurs_runtime.Value {
	once_Node_FS_Aff_rename.Do(func() {
		cache_Node_FS_Aff_rename = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__938894806(), Get_Node_FS_Async_rename())
	})
	return cache_Node_FS_Aff_rename
}

var cache_Node_FS_Aff_realpath_prime_ gopurs_runtime.Value
var once_Node_FS_Aff_realpath_prime_ sync.Once
func Get_Node_FS_Aff_realpath_prime_() gopurs_runtime.Value {
	once_Node_FS_Aff_realpath_prime_.Do(func() {
		cache_Node_FS_Aff_realpath_prime_ = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2(), Get_Node_FS_Async_realpath_prime_())
	})
	return cache_Node_FS_Aff_realpath_prime_
}

var cache_Node_FS_Aff_realpath gopurs_runtime.Value
var once_Node_FS_Aff_realpath sync.Once
func Get_Node_FS_Aff_realpath() gopurs_runtime.Value {
	once_Node_FS_Aff_realpath.Do(func() {
		cache_Node_FS_Aff_realpath = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff1__3336477105(), Get_Node_FS_Async_realpath())
	})
	return cache_Node_FS_Aff_realpath
}

var cache_Node_FS_Aff_readlink gopurs_runtime.Value
var once_Node_FS_Aff_readlink sync.Once
func Get_Node_FS_Aff_readlink() gopurs_runtime.Value {
	once_Node_FS_Aff_readlink.Do(func() {
		cache_Node_FS_Aff_readlink = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff1__452676660(), Get_Node_FS_Async_readlink())
	})
	return cache_Node_FS_Aff_readlink
}

var cache_Node_FS_Aff_readdir gopurs_runtime.Value
var once_Node_FS_Aff_readdir sync.Once
func Get_Node_FS_Aff_readdir() gopurs_runtime.Value {
	once_Node_FS_Aff_readdir.Do(func() {
		cache_Node_FS_Aff_readdir = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff1__2188339755(), Get_Node_FS_Async_readdir())
	})
	return cache_Node_FS_Aff_readdir
}

var cache_Node_FS_Aff_readTextFile gopurs_runtime.Value
var once_Node_FS_Aff_readTextFile sync.Once
func Get_Node_FS_Aff_readTextFile() gopurs_runtime.Value {
	once_Node_FS_Aff_readTextFile.Do(func() {
		cache_Node_FS_Aff_readTextFile = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__4146091535(), Get_Node_FS_Async_readTextFile())
	})
	return cache_Node_FS_Aff_readTextFile
}

var cache_Node_FS_Aff_readFile gopurs_runtime.Value
var once_Node_FS_Aff_readFile sync.Once
func Get_Node_FS_Aff_readFile() gopurs_runtime.Value {
	once_Node_FS_Aff_readFile.Do(func() {
		cache_Node_FS_Aff_readFile = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff1__807624754(), Get_Node_FS_Async_readFile())
	})
	return cache_Node_FS_Aff_readFile
}

var cache_Node_FS_Aff_mkdtemp_prime_ gopurs_runtime.Value
var once_Node_FS_Aff_mkdtemp_prime_ sync.Once
func Get_Node_FS_Aff_mkdtemp_prime_() gopurs_runtime.Value {
	once_Node_FS_Aff_mkdtemp_prime_.Do(func() {
		cache_Node_FS_Aff_mkdtemp_prime_ = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__2449837871(), Get_Node_FS_Async_mkdtemp_prime_())
	})
	return cache_Node_FS_Aff_mkdtemp_prime_
}

var cache_Node_FS_Aff_mkdtemp gopurs_runtime.Value
var once_Node_FS_Aff_mkdtemp sync.Once
func Get_Node_FS_Aff_mkdtemp() gopurs_runtime.Value {
	once_Node_FS_Aff_mkdtemp.Do(func() {
		cache_Node_FS_Aff_mkdtemp = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff1__4120886728(), Get_Node_FS_Async_mkdtemp())
	})
	return cache_Node_FS_Aff_mkdtemp
}

var cache_Node_FS_Aff_mkdir_prime_ gopurs_runtime.Value
var once_Node_FS_Aff_mkdir_prime_ sync.Once
func Get_Node_FS_Aff_mkdir_prime_() gopurs_runtime.Value {
	once_Node_FS_Aff_mkdir_prime_.Do(func() {
		cache_Node_FS_Aff_mkdir_prime_ = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__1563756568(), Get_Node_FS_Async_mkdir_prime_())
	})
	return cache_Node_FS_Aff_mkdir_prime_
}

var cache_Node_FS_Aff_mkdir gopurs_runtime.Value
var once_Node_FS_Aff_mkdir sync.Once
func Get_Node_FS_Aff_mkdir() gopurs_runtime.Value {
	once_Node_FS_Aff_mkdir.Do(func() {
		cache_Node_FS_Aff_mkdir = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff1__4170596191(), Get_Node_FS_Async_mkdir())
	})
	return cache_Node_FS_Aff_mkdir
}

var cache_Node_FS_Aff_lstat gopurs_runtime.Value
var once_Node_FS_Aff_lstat sync.Once
func Get_Node_FS_Aff_lstat() gopurs_runtime.Value {
	once_Node_FS_Aff_lstat.Do(func() {
		cache_Node_FS_Aff_lstat = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff1__842726168(), Get_Node_FS_Async_lstat())
	})
	return cache_Node_FS_Aff_lstat
}

var cache_Node_FS_Aff_link gopurs_runtime.Value
var once_Node_FS_Aff_link sync.Once
func Get_Node_FS_Aff_link() gopurs_runtime.Value {
	once_Node_FS_Aff_link.Do(func() {
		cache_Node_FS_Aff_link = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__4178784550(), Get_Node_FS_Async_link())
	})
	return cache_Node_FS_Aff_link
}

var cache_Node_FS_Aff_fdWrite gopurs_runtime.Value
var once_Node_FS_Aff_fdWrite sync.Once
func Get_Node_FS_Aff_fdWrite() gopurs_runtime.Value {
	once_Node_FS_Aff_fdWrite.Do(func() {
		cache_Node_FS_Aff_fdWrite = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff5__34888153(), Get_Node_FS_Async_fdWrite())
	})
	return cache_Node_FS_Aff_fdWrite
}

var cache_Node_FS_Aff_fdRead gopurs_runtime.Value
var once_Node_FS_Aff_fdRead sync.Once
func Get_Node_FS_Aff_fdRead() gopurs_runtime.Value {
	once_Node_FS_Aff_fdRead.Do(func() {
		cache_Node_FS_Aff_fdRead = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff5__1821725846(), Get_Node_FS_Async_fdRead())
	})
	return cache_Node_FS_Aff_fdRead
}

var cache_Node_FS_Aff_fdOpen gopurs_runtime.Value
var once_Node_FS_Aff_fdOpen sync.Once
func Get_Node_FS_Aff_fdOpen() gopurs_runtime.Value {
	once_Node_FS_Aff_fdOpen.Do(func() {
		cache_Node_FS_Aff_fdOpen = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff3__2335045328(), Get_Node_FS_Async_fdOpen())
	})
	return cache_Node_FS_Aff_fdOpen
}

var cache_Node_FS_Aff_fdNext gopurs_runtime.Value
var once_Node_FS_Aff_fdNext sync.Once
func Get_Node_FS_Aff_fdNext() gopurs_runtime.Value {
	once_Node_FS_Aff_fdNext.Do(func() {
		cache_Node_FS_Aff_fdNext = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__3028881795(), Get_Node_FS_Async_fdNext())
	})
	return cache_Node_FS_Aff_fdNext
}

var cache_Node_FS_Aff_fdClose gopurs_runtime.Value
var once_Node_FS_Aff_fdClose sync.Once
func Get_Node_FS_Aff_fdClose() gopurs_runtime.Value {
	once_Node_FS_Aff_fdClose.Do(func() {
		cache_Node_FS_Aff_fdClose = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff1__2513917714(), Get_Node_FS_Async_fdClose())
	})
	return cache_Node_FS_Aff_fdClose
}

var cache_Node_FS_Aff_fdAppend gopurs_runtime.Value
var once_Node_FS_Aff_fdAppend sync.Once
func Get_Node_FS_Aff_fdAppend() gopurs_runtime.Value {
	once_Node_FS_Aff_fdAppend.Do(func() {
		cache_Node_FS_Aff_fdAppend = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__1613052074(), Get_Node_FS_Async_fdAppend())
	})
	return cache_Node_FS_Aff_fdAppend
}

var cache_Node_FS_Aff_copyFile_prime_ gopurs_runtime.Value
var once_Node_FS_Aff_copyFile_prime_ sync.Once
func Get_Node_FS_Aff_copyFile_prime_() gopurs_runtime.Value {
	once_Node_FS_Aff_copyFile_prime_.Do(func() {
		cache_Node_FS_Aff_copyFile_prime_ = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff3__189151938(), Get_Node_FS_Async_copyFile_prime_())
	})
	return cache_Node_FS_Aff_copyFile_prime_
}

var cache_Node_FS_Aff_copyFile gopurs_runtime.Value
var once_Node_FS_Aff_copyFile sync.Once
func Get_Node_FS_Aff_copyFile() gopurs_runtime.Value {
	once_Node_FS_Aff_copyFile.Do(func() {
		cache_Node_FS_Aff_copyFile = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__496232229(), Get_Node_FS_Async_copyFile())
	})
	return cache_Node_FS_Aff_copyFile
}

var cache_Node_FS_Aff_chown gopurs_runtime.Value
var once_Node_FS_Aff_chown sync.Once
func Get_Node_FS_Aff_chown() gopurs_runtime.Value {
	once_Node_FS_Aff_chown.Do(func() {
		cache_Node_FS_Aff_chown = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff3__198719419(), Get_Node_FS_Async_chown())
	})
	return cache_Node_FS_Aff_chown
}

var cache_Node_FS_Aff_chmod gopurs_runtime.Value
var once_Node_FS_Aff_chmod sync.Once
func Get_Node_FS_Aff_chmod() gopurs_runtime.Value {
	once_Node_FS_Aff_chmod.Do(func() {
		cache_Node_FS_Aff_chmod = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__3674589643(), Get_Node_FS_Async_chmod())
	})
	return cache_Node_FS_Aff_chmod
}

var cache_Node_FS_Aff_appendTextFile gopurs_runtime.Value
var once_Node_FS_Aff_appendTextFile sync.Once
func Get_Node_FS_Aff_appendTextFile() gopurs_runtime.Value {
	once_Node_FS_Aff_appendTextFile.Do(func() {
		cache_Node_FS_Aff_appendTextFile = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff3__1700126195(), Get_Node_FS_Async_appendTextFile())
	})
	return cache_Node_FS_Aff_appendTextFile
}

var cache_Node_FS_Aff_appendFile gopurs_runtime.Value
var once_Node_FS_Aff_appendFile sync.Once
func Get_Node_FS_Aff_appendFile() gopurs_runtime.Value {
	once_Node_FS_Aff_appendFile.Do(func() {
		cache_Node_FS_Aff_appendFile = gopurs_runtime.Apply(Get_Node_FS_Aff_toAff2__1688858926(), Get_Node_FS_Async_appendFile())
	})
	return cache_Node_FS_Aff_appendFile
}

var cache_Node_FS_Aff_access_prime_ gopurs_runtime.Value
var once_Node_FS_Aff_access_prime_ sync.Once
func Get_Node_FS_Aff_access_prime_() gopurs_runtime.Value {
	once_Node_FS_Aff_access_prime_.Do(func() {
		cache_Node_FS_Aff_access_prime_ = gopurs_runtime.Func2(func(path_0_box gopurs_runtime.Value, mode_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_access_prime_(path_0_box.StrVal(), mode_1_box)
})
	})
	return cache_Node_FS_Aff_access_prime_
}

var cache_Node_FS_Aff_access gopurs_runtime.Value
var once_Node_FS_Aff_access sync.Once
func Get_Node_FS_Aff_access() gopurs_runtime.Value {
	once_Node_FS_Aff_access.Do(func() {
		cache_Node_FS_Aff_access = gopurs_runtime.Func(func(path_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_access(path_0_box.StrVal())
})
	})
	return cache_Node_FS_Aff_access
}

func Call_Node_FS_Aff_toAff(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Effect_Aff_makeAff(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := gopurs_runtime.Apply(Get_Data_Function_const__4207166068(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
_ = __local_var_2_0
return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return __local_var_2_0
}), gopurs_runtime.Apply(p_0, k_1))
}))
}

func Call_Node_FS_Aff_toAff__3178375572(p_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff__3178375572:
for {
if false { continue toAff__3178375572 }
var p_0 gopurs_runtime.Value = p_0_loop
_ = p_0
return Call_Effect_Aff_makeAff__392193786(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := gopurs_runtime.Apply(Get_Data_Function_const__4207166068(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
_ = __local_var_2_0
return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return __local_var_2_0
}), gopurs_runtime.Apply(p_0, k_1))
}))
}
}

func Call_Node_FS_Aff_toAff__3285638164(p_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff__3285638164:
for {
if false { continue toAff__3285638164 }
var p_0 gopurs_runtime.Value = p_0_loop
_ = p_0
return Call_Effect_Aff_makeAff__910840634(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := gopurs_runtime.Apply(Get_Data_Function_const__4207166068(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
_ = __local_var_2_0
return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return __local_var_2_0
}), gopurs_runtime.Apply(p_0, k_1))
}))
}
}

func Call_Node_FS_Aff_toAff__1717124724(p_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff__1717124724:
for {
if false { continue toAff__1717124724 }
var p_0 gopurs_runtime.Value = p_0_loop
_ = p_0
return Call_Effect_Aff_makeAff__1906343450(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := gopurs_runtime.Apply(Get_Data_Function_const__4207166068(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
_ = __local_var_2_0
return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return __local_var_2_0
}), gopurs_runtime.Apply(p_0, k_1))
}))
}
}

func Call_Node_FS_Aff_toAff__2003674836(p_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff__2003674836:
for {
if false { continue toAff__2003674836 }
var p_0 gopurs_runtime.Value = p_0_loop
_ = p_0
return Call_Effect_Aff_makeAff__80800090(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := gopurs_runtime.Apply(Get_Data_Function_const__4207166068(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
_ = __local_var_2_0
return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return __local_var_2_0
}), gopurs_runtime.Apply(p_0, k_1))
}))
}
}

func Call_Node_FS_Aff_toAff__3523545172(p_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff__3523545172:
for {
if false { continue toAff__3523545172 }
var p_0 gopurs_runtime.Value = p_0_loop
_ = p_0
return Call_Effect_Aff_makeAff__3693715418(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := gopurs_runtime.Apply(Get_Data_Function_const__4207166068(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
_ = __local_var_2_0
return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return __local_var_2_0
}), gopurs_runtime.Apply(p_0, k_1))
}))
}
}

func Call_Node_FS_Aff_toAff__3845632980(p_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff__3845632980:
for {
if false { continue toAff__3845632980 }
var p_0 gopurs_runtime.Value = p_0_loop
_ = p_0
return Call_Effect_Aff_makeAff__1831145114(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := gopurs_runtime.Apply(Get_Data_Function_const__4207166068(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
_ = __local_var_2_0
return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return __local_var_2_0
}), gopurs_runtime.Apply(p_0, k_1))
}))
}
}

func Call_Node_FS_Aff_toAff__1657104020(p_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff__1657104020:
for {
if false { continue toAff__1657104020 }
var p_0 gopurs_runtime.Value = p_0_loop
_ = p_0
return Call_Effect_Aff_makeAff__925755130(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := gopurs_runtime.Apply(Get_Data_Function_const__4207166068(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
_ = __local_var_2_0
return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
return __local_var_2_0
}), gopurs_runtime.Apply(p_0, k_1))
}))
}
}

func Call_Node_FS_Aff_toAff1(f_0 gopurs_runtime.Value, a_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff(gopurs_runtime.Apply(f_0, a_1))
}

func Call_Node_FS_Aff_toAff1__2513917714(f_unused_0_loop gopurs_runtime.Value, a_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff1__2513917714:
for {
if false { continue toAff1__2513917714 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 gopurs_runtime.Value = a_1_loop
_ = a_1
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply(Get_Node_FS_Async_fdClose(), a_1))
}
}

func Call_Node_FS_Aff_toAff1__807624754(f_unused_0_loop gopurs_runtime.Value, a_1_loop string) gopurs_runtime.Value {
toAff1__807624754:
for {
if false { continue toAff1__807624754 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
return Call_Node_FS_Aff_toAff__3178375572(gopurs_runtime.Apply(Get_Node_FS_Async_readFile(), gopurs_runtime.Str(a_1)))
}
}

func Call_Node_FS_Aff_toAff1__842726168(f_unused_0_loop gopurs_runtime.Value, a_1_loop string) gopurs_runtime.Value {
toAff1__842726168:
for {
if false { continue toAff1__842726168 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
return Call_Node_FS_Aff_toAff__1717124724(gopurs_runtime.Apply(Get_Node_FS_Async_lstat(), gopurs_runtime.Str(a_1)))
}
}

func Call_Node_FS_Aff_toAff1__2642122196(f_unused_0_loop gopurs_runtime.Value, a_1_loop string) gopurs_runtime.Value {
toAff1__2642122196:
for {
if false { continue toAff1__2642122196 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
return Call_Node_FS_Aff_toAff__1717124724(gopurs_runtime.Apply(Get_Node_FS_Async_stat(), gopurs_runtime.Str(a_1)))
}
}

func Call_Node_FS_Aff_toAff1__2188339755(f_unused_0_loop gopurs_runtime.Value, a_1_loop string) gopurs_runtime.Value {
toAff1__2188339755:
for {
if false { continue toAff1__2188339755 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
return Call_Node_FS_Aff_toAff__2003674836(gopurs_runtime.Apply(Get_Node_FS_Async_readdir(), gopurs_runtime.Str(a_1)))
}
}

func Call_Node_FS_Aff_toAff1__4120886728(f_unused_0_loop gopurs_runtime.Value, a_1_loop string) gopurs_runtime.Value {
toAff1__4120886728:
for {
if false { continue toAff1__4120886728 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
return Call_Node_FS_Aff_toAff__3845632980(Call_Node_FS_Async_mkdtemp(a_1))
}
}

func Call_Node_FS_Aff_toAff1__452676660(f_unused_0_loop gopurs_runtime.Value, a_1_loop string) gopurs_runtime.Value {
toAff1__452676660:
for {
if false { continue toAff1__452676660 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
return Call_Node_FS_Aff_toAff__3845632980(gopurs_runtime.Apply(Get_Node_FS_Async_readlink(), gopurs_runtime.Str(a_1)))
}
}

func Call_Node_FS_Aff_toAff1__3336477105(f_unused_0_loop gopurs_runtime.Value, a_1_loop string) gopurs_runtime.Value {
toAff1__3336477105:
for {
if false { continue toAff1__3336477105 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
return Call_Node_FS_Aff_toAff__3845632980(gopurs_runtime.Apply(Get_Node_FS_Async_realpath(), gopurs_runtime.Str(a_1)))
}
}

func Call_Node_FS_Aff_toAff1__4170596191(f_unused_0_loop gopurs_runtime.Value, a_1_loop string) gopurs_runtime.Value {
toAff1__4170596191:
for {
if false { continue toAff1__4170596191 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
return Call_Node_FS_Aff_toAff__1657104020(Call_Node_FS_Async_mkdir(a_1))
}
}

func Call_Node_FS_Aff_toAff1__1101416377(f_unused_0_loop gopurs_runtime.Value, a_1_loop string) gopurs_runtime.Value {
toAff1__1101416377:
for {
if false { continue toAff1__1101416377 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
return Call_Node_FS_Aff_toAff__1657104020(Call_Node_FS_Async_rm(a_1))
}
}

func Call_Node_FS_Aff_toAff1__3188972070(f_unused_0_loop gopurs_runtime.Value, a_1_loop string) gopurs_runtime.Value {
toAff1__3188972070:
for {
if false { continue toAff1__3188972070 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply(Get_Node_FS_Async_rmdir(), gopurs_runtime.Str(a_1)))
}
}

func Call_Node_FS_Aff_toAff1__842007645(f_unused_0_loop gopurs_runtime.Value, a_1_loop string) gopurs_runtime.Value {
toAff1__842007645:
for {
if false { continue toAff1__842007645 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply(Get_Node_FS_Async_unlink(), gopurs_runtime.Str(a_1)))
}
}

func Call_Node_FS_Aff_toAff2(f_0 gopurs_runtime.Value, a_1 gopurs_runtime.Value, b_2 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff(gopurs_runtime.Apply2(f_0, a_1, b_2))
}

func Call_Node_FS_Aff_toAff2__4146091535(f_unused_0_loop gopurs_runtime.Value, a_1_loop uint32, b_2_loop string) gopurs_runtime.Value {
toAff2__4146091535:
for {
if false { continue toAff2__4146091535 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 uint32 = a_1_loop
_ = a_1
var b_2 string = b_2_loop
_ = b_2
return Call_Node_FS_Aff_toAff__3845632980(gopurs_runtime.Apply2(Get_Node_FS_Async_readTextFile(), gopurs_runtime.Value{Type: 9, IntVal: int64(a_1), UnsafePtr: nil}, gopurs_runtime.Str(b_2)))
}
}

func Call_Node_FS_Aff_toAff2__1613052074(f_unused_0_loop gopurs_runtime.Value, a_1_loop gopurs_runtime.Value, b_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff2__1613052074:
for {
if false { continue toAff2__1613052074 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 gopurs_runtime.Value = a_1_loop
_ = a_1
var b_2 gopurs_runtime.Value = b_2_loop
_ = b_2
return Call_Node_FS_Aff_toAff__3523545172(gopurs_runtime.Apply2(Get_Node_FS_Async_fdAppend(), a_1, b_2))
}
}

func Call_Node_FS_Aff_toAff2__3028881795(f_unused_0_loop gopurs_runtime.Value, a_1_loop gopurs_runtime.Value, b_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff2__3028881795:
for {
if false { continue toAff2__3028881795 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 gopurs_runtime.Value = a_1_loop
_ = a_1
var b_2 gopurs_runtime.Value = b_2_loop
_ = b_2
return Call_Node_FS_Aff_toAff__3523545172(gopurs_runtime.Apply2(Get_Node_FS_Async_fdNext(), a_1, b_2))
}
}

func Call_Node_FS_Aff_toAff2__1688858926(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff2__1688858926:
for {
if false { continue toAff2__1688858926 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 gopurs_runtime.Value = b_2_loop
_ = b_2
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply2(Get_Node_FS_Async_appendFile(), gopurs_runtime.Str(a_1), b_2))
}
}

func Call_Node_FS_Aff_toAff2__1400029885(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff2__1400029885:
for {
if false { continue toAff2__1400029885 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 gopurs_runtime.Value = b_2_loop
_ = b_2
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply2(Get_Node_FS_Async_writeFile(), gopurs_runtime.Str(a_1), b_2))
}
}

func Call_Node_FS_Aff_toAff2__2449837871(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop uint32) gopurs_runtime.Value {
toAff2__2449837871:
for {
if false { continue toAff2__2449837871 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 uint32 = b_2_loop
_ = b_2
return Call_Node_FS_Aff_toAff__3845632980(gopurs_runtime.Apply2(Get_Node_FS_Async_mkdtemp_prime_(), gopurs_runtime.Str(a_1), gopurs_runtime.Value{Type: 9, IntVal: int64(b_2), UnsafePtr: nil}))
}
}

func Call_Node_FS_Aff_toAff2__3358338792(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop int64) gopurs_runtime.Value {
toAff2__3358338792:
for {
if false { continue toAff2__3358338792 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 int64 = b_2_loop
_ = b_2
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply2(Get_Node_FS_Async_truncate(), gopurs_runtime.Str(a_1), gopurs_runtime.Int(b_2)))
}
}

func Call_Node_FS_Aff_toAff2__4051360670(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop struct{
	force bool
	maxRetries int64
	recursive bool
	retryDelay int64
/*gopurs:record-v1:4:0066006f007200630065,006d006100780052006500740072006900650073,007200650063007500720073006900760065,0072006500740072007900440065006c00610079*/
}) gopurs_runtime.Value {
toAff2__4051360670:
for {
if false { continue toAff2__4051360670 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 struct{
	force bool
	maxRetries int64
	recursive bool
	retryDelay int64
/*gopurs:record-v1:4:0066006f007200630065,006d006100780052006500740072006900650073,007200650063007500720073006900760065,0072006500740072007900440065006c00610079*/
} = b_2_loop
_ = b_2
__callback_fn_0 := Get_Node_FS_Async_rm_prime_()
_ = __callback_fn_0
__callback_arg_1 := a_1
_ = __callback_arg_1
__callback_arg_2 := b_2
_ = __callback_arg_2
return Call_Node_FS_Aff_toAff__1657104020(func(__native_callback func(string, struct{
	force bool
	maxRetries int64
	recursive bool
	retryDelay int64
/*gopurs:record-v1:4:0066006f007200630065,006d006100780052006500740072006900650073,007200650063007500720073006900760065,0072006500740072007900440065006c00610079*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, gopurs_runtime.Str(__callback_arg_1), func() gopurs_runtime.Value {
				orig := __callback_arg_2
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_4e6f64655f46535f416666_0, gopurs_runtime.Bool(orig.force), gopurs_runtime.Int(orig.maxRetries), gopurs_runtime.Bool(orig.recursive), gopurs_runtime.Int(orig.retryDelay))
				}())
}(gopurs_runtime.FunctionData[func(string, struct{
	force bool
	maxRetries int64
	recursive bool
	retryDelay int64
/*gopurs:record-v1:4:0066006f007200630065,006d006100780052006500740072006900650073,007200650063007500720073006900760065,0072006500740072007900440065006c00610079*/
}) gopurs_runtime.Value](__callback_fn_0)))
}
}

func Call_Node_FS_Aff_toAff2__1621300897(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop struct{
	maxRetries int64
	retryDelay int64
/*gopurs:record-v1:2:006d006100780052006500740072006900650073,0072006500740072007900440065006c00610079*/
}) gopurs_runtime.Value {
toAff2__1621300897:
for {
if false { continue toAff2__1621300897 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 struct{
	maxRetries int64
	retryDelay int64
/*gopurs:record-v1:2:006d006100780052006500740072006900650073,0072006500740072007900440065006c00610079*/
} = b_2_loop
_ = b_2
__callback_fn_0 := Get_Node_FS_Async_rmdir_prime_()
_ = __callback_fn_0
__callback_arg_1 := a_1
_ = __callback_arg_1
__callback_arg_2 := b_2
_ = __callback_arg_2
return Call_Node_FS_Aff_toAff__1657104020(func(__native_callback func(string, struct{
	maxRetries int64
	retryDelay int64
/*gopurs:record-v1:2:006d006100780052006500740072006900650073,0072006500740072007900440065006c00610079*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, gopurs_runtime.Str(__callback_arg_1), func() gopurs_runtime.Value {
				orig := __callback_arg_2
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_4e6f64655f46535f416666_1, gopurs_runtime.Int(orig.maxRetries), gopurs_runtime.Int(orig.retryDelay))
				}())
}(gopurs_runtime.FunctionData[func(string, struct{
	maxRetries int64
	retryDelay int64
/*gopurs:record-v1:2:006d006100780052006500740072006900650073,0072006500740072007900440065006c00610079*/
}) gopurs_runtime.Value](__callback_fn_0)))
}
}

func Call_Node_FS_Aff_toAff2__1563756568(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop struct{
	mode struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}
	recursive bool
/*gopurs:record-v1:2:006d006f00640065,007200650063007500720073006900760065*/
}) gopurs_runtime.Value {
toAff2__1563756568:
for {
if false { continue toAff2__1563756568 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 struct{
	mode struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}
	recursive bool
/*gopurs:record-v1:2:006d006f00640065,007200650063007500720073006900760065*/
} = b_2_loop
_ = b_2
__callback_fn_0 := Get_Node_FS_Async_mkdir_prime_()
_ = __callback_fn_0
__callback_arg_1 := a_1
_ = __callback_arg_1
__callback_arg_2 := b_2
_ = __callback_arg_2
return Call_Node_FS_Aff_toAff__1657104020(func(__native_callback func(string, struct{
	mode struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}
	recursive bool
/*gopurs:record-v1:2:006d006f00640065,007200650063007500720073006900760065*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, gopurs_runtime.Str(__callback_arg_1), func() gopurs_runtime.Value {
				orig := __callback_arg_2
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_4e6f64655f46535f416666_2, func() gopurs_runtime.Value {
				orig := orig.mode
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f416666_3, func() gopurs_runtime.Value {
				orig := orig.g
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f416666_4, gopurs_runtime.Bool(orig.r), gopurs_runtime.Bool(orig.w), gopurs_runtime.Bool(orig.x))
				}(), func() gopurs_runtime.Value {
				orig := orig.o
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f416666_4, gopurs_runtime.Bool(orig.r), gopurs_runtime.Bool(orig.w), gopurs_runtime.Bool(orig.x))
				}(), func() gopurs_runtime.Value {
				orig := orig.u
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f416666_4, gopurs_runtime.Bool(orig.r), gopurs_runtime.Bool(orig.w), gopurs_runtime.Bool(orig.x))
				}())
				}(), gopurs_runtime.Bool(orig.recursive))
				}())
}(gopurs_runtime.FunctionData[func(string, struct{
	mode struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}
	recursive bool
/*gopurs:record-v1:2:006d006f00640065,007200650063007500720073006900760065*/
}) gopurs_runtime.Value](__callback_fn_0)))
}
}

func Call_Node_FS_Aff_toAff2__3674589643(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}) gopurs_runtime.Value {
toAff2__3674589643:
for {
if false { continue toAff2__3674589643 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
} = b_2_loop
_ = b_2
__callback_fn_0 := Get_Node_FS_Async_chmod()
_ = __callback_fn_0
__callback_arg_1 := a_1
_ = __callback_arg_1
__callback_arg_2 := b_2
_ = __callback_arg_2
return Call_Node_FS_Aff_toAff__1657104020(func(__native_callback func(string, struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
if __native_callback_ok {
return __native_callback(__callback_arg_1, __callback_arg_2)
} else {

}
return gopurs_runtime.Apply2(__callback_fn_0, gopurs_runtime.Str(__callback_arg_1), func() gopurs_runtime.Value {
				orig := __callback_arg_2
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f416666_3, func() gopurs_runtime.Value {
				orig := orig.g
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f416666_4, gopurs_runtime.Bool(orig.r), gopurs_runtime.Bool(orig.w), gopurs_runtime.Bool(orig.x))
				}(), func() gopurs_runtime.Value {
				orig := orig.o
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f416666_4, gopurs_runtime.Bool(orig.r), gopurs_runtime.Bool(orig.w), gopurs_runtime.Bool(orig.x))
				}(), func() gopurs_runtime.Value {
				orig := orig.u
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_4e6f64655f46535f416666_4, gopurs_runtime.Bool(orig.r), gopurs_runtime.Bool(orig.w), gopurs_runtime.Bool(orig.x))
				}())
				}())
}(gopurs_runtime.FunctionData[func(string, struct{
	g struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	o struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
	u struct{
	r bool
	w bool
	x bool
/*gopurs:record-v1:3:0072,0077,0078*/
}
/*gopurs:record-v1:3:0067,006f,0075*/
}) gopurs_runtime.Value](__callback_fn_0)))
}
}

func Call_Node_FS_Aff_toAff2__496232229(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop string) gopurs_runtime.Value {
toAff2__496232229:
for {
if false { continue toAff2__496232229 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 string = b_2_loop
_ = b_2
return Call_Node_FS_Aff_toAff__1657104020(Call_Node_FS_Async_copyFile(a_1, b_2))
}
}

func Call_Node_FS_Aff_toAff2__4178784550(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop string) gopurs_runtime.Value {
toAff2__4178784550:
for {
if false { continue toAff2__4178784550 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 string = b_2_loop
_ = b_2
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply2(Get_Node_FS_Async_link(), gopurs_runtime.Str(a_1), gopurs_runtime.Str(b_2)))
}
}

func Call_Node_FS_Aff_toAff2__938894806(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop string) gopurs_runtime.Value {
toAff2__938894806:
for {
if false { continue toAff2__938894806 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 string = b_2_loop
_ = b_2
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply2(Get_Node_FS_Async_rename(), gopurs_runtime.Str(a_1), gopurs_runtime.Str(b_2)))
}
}

func Call_Node_FS_Aff_toAff3(f_0 gopurs_runtime.Value, a_1 gopurs_runtime.Value, b_2 gopurs_runtime.Value, c_3 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff(gopurs_runtime.Apply3(f_0, a_1, b_2, c_3))
}

func Call_Node_FS_Aff_toAff3__1700126195(f_unused_0_loop gopurs_runtime.Value, a_1_loop uint32, b_2_loop string, c_3_loop string) gopurs_runtime.Value {
toAff3__1700126195:
for {
if false { continue toAff3__1700126195 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 uint32 = a_1_loop
_ = a_1
var b_2 string = b_2_loop
_ = b_2
var c_3 string = c_3_loop
_ = c_3
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply3(Get_Node_FS_Async_appendTextFile(), gopurs_runtime.Value{Type: 9, IntVal: int64(a_1), UnsafePtr: nil}, gopurs_runtime.Str(b_2), gopurs_runtime.Str(c_3)))
}
}

func Call_Node_FS_Aff_toAff3__3618973312(f_unused_0_loop gopurs_runtime.Value, a_1_loop uint32, b_2_loop string, c_3_loop string) gopurs_runtime.Value {
toAff3__3618973312:
for {
if false { continue toAff3__3618973312 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 uint32 = a_1_loop
_ = a_1
var b_2 string = b_2_loop
_ = b_2
var c_3 string = c_3_loop
_ = c_3
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply3(Get_Node_FS_Async_writeTextFile(), gopurs_runtime.Value{Type: 9, IntVal: int64(a_1), UnsafePtr: nil}, gopurs_runtime.Str(b_2), gopurs_runtime.Str(c_3)))
}
}

func Call_Node_FS_Aff_toAff3__2936868821(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop *Constructor_Data_DateTime_DateTime, c_3_loop *Constructor_Data_DateTime_DateTime) gopurs_runtime.Value {
toAff3__2936868821:
for {
if false { continue toAff3__2936868821 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 *Constructor_Data_DateTime_DateTime = b_2_loop
_ = b_2
var c_3 *Constructor_Data_DateTime_DateTime = c_3_loop
_ = c_3
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply3(Get_Node_FS_Async_utimes(), gopurs_runtime.Str(a_1), gopurs_runtime.Value{Type: 9, IntVal: 1665554298, UnsafePtr: unsafe.Pointer(b_2)}, gopurs_runtime.Value{Type: 9, IntVal: 1665554298, UnsafePtr: unsafe.Pointer(c_3)}))
}
}

func Call_Node_FS_Aff_toAff3__2335045328(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop uint32, c_3_loop *Constructor_Data_Maybe_Just[int64]) gopurs_runtime.Value {
toAff3__2335045328:
for {
if false { continue toAff3__2335045328 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 uint32 = b_2_loop
_ = b_2
var c_3 *Constructor_Data_Maybe_Just[int64] = c_3_loop
_ = c_3
return Call_Node_FS_Aff_toAff__3285638164(gopurs_runtime.Apply3(Get_Node_FS_Async_fdOpen(), gopurs_runtime.Str(a_1), gopurs_runtime.Value{Type: 9, IntVal: int64(b_2), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Node_FS_Aff_1170268447_3094389156(c_3))}))
}
}

func Call_Node_FS_Aff_toAff3__198719419(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop int64, c_3_loop int64) gopurs_runtime.Value {
toAff3__198719419:
for {
if false { continue toAff3__198719419 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 int64 = b_2_loop
_ = b_2
var c_3 int64 = c_3_loop
_ = c_3
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply3(Get_Node_FS_Async_chown(), gopurs_runtime.Str(a_1), gopurs_runtime.Int(b_2), gopurs_runtime.Int(c_3)))
}
}

func Call_Node_FS_Aff_toAff3__189151938(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop string, c_3_loop gopurs_runtime.Value) gopurs_runtime.Value {
toAff3__189151938:
for {
if false { continue toAff3__189151938 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 string = b_2_loop
_ = b_2
var c_3 gopurs_runtime.Value = c_3_loop
_ = c_3
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply3(Get_Node_FS_Async_copyFile_prime_(), gopurs_runtime.Str(a_1), gopurs_runtime.Str(b_2), c_3))
}
}

func Call_Node_FS_Aff_toAff3__372044897(f_unused_0_loop gopurs_runtime.Value, a_1_loop string, b_2_loop string, c_3_loop uint32) gopurs_runtime.Value {
toAff3__372044897:
for {
if false { continue toAff3__372044897 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 string = a_1_loop
_ = a_1
var b_2 string = b_2_loop
_ = b_2
var c_3 uint32 = c_3_loop
_ = c_3
return Call_Node_FS_Aff_toAff__1657104020(gopurs_runtime.Apply3(Get_Node_FS_Async_symlink(), gopurs_runtime.Str(a_1), gopurs_runtime.Str(b_2), gopurs_runtime.Value{Type: 9, IntVal: int64(c_3), UnsafePtr: nil}))
}
}

func Call_Node_FS_Aff_toAff5(f_0 gopurs_runtime.Value, a_1 gopurs_runtime.Value, b_2 gopurs_runtime.Value, c_3 gopurs_runtime.Value, d_4 gopurs_runtime.Value, e_5 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Node_FS_Aff_toAff(gopurs_runtime.Apply5(f_0, a_1, b_2, c_3, d_4, e_5))
}

func Call_Node_FS_Aff_toAff5__1821725846(f_unused_0_loop gopurs_runtime.Value, a_1_loop gopurs_runtime.Value, b_2_loop gopurs_runtime.Value, c_3_loop int64, d_4_loop int64, e_5_loop *Constructor_Data_Maybe_Just[int64]) gopurs_runtime.Value {
toAff5__1821725846:
for {
if false { continue toAff5__1821725846 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 gopurs_runtime.Value = a_1_loop
_ = a_1
var b_2 gopurs_runtime.Value = b_2_loop
_ = b_2
var c_3 int64 = c_3_loop
_ = c_3
var d_4 int64 = d_4_loop
_ = d_4
var e_5 *Constructor_Data_Maybe_Just[int64] = e_5_loop
_ = e_5
return Call_Node_FS_Aff_toAff__3523545172(gopurs_runtime.Apply5(Get_Node_FS_Async_fdRead(), a_1, b_2, gopurs_runtime.Int(c_3), gopurs_runtime.Int(d_4), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Node_FS_Aff_1170268447_3094389156(e_5))}))
}
}

func Call_Node_FS_Aff_toAff5__34888153(f_unused_0_loop gopurs_runtime.Value, a_1_loop gopurs_runtime.Value, b_2_loop gopurs_runtime.Value, c_3_loop int64, d_4_loop int64, e_5_loop *Constructor_Data_Maybe_Just[int64]) gopurs_runtime.Value {
toAff5__34888153:
for {
if false { continue toAff5__34888153 }
var f_unused_0 gopurs_runtime.Value = f_unused_0_loop
_ = f_unused_0
var a_1 gopurs_runtime.Value = a_1_loop
_ = a_1
var b_2 gopurs_runtime.Value = b_2_loop
_ = b_2
var c_3 int64 = c_3_loop
_ = c_3
var d_4 int64 = d_4_loop
_ = d_4
var e_5 *Constructor_Data_Maybe_Just[int64] = e_5_loop
_ = e_5
return Call_Node_FS_Aff_toAff__3523545172(gopurs_runtime.Apply5(Get_Node_FS_Async_fdWrite(), a_1, b_2, gopurs_runtime.Int(c_3), gopurs_runtime.Int(d_4), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Node_FS_Aff_1170268447_3094389156(e_5))}))
}
}

func Call_Node_FS_Aff_access_prime_(path_0 string, mode_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Effect_Aff_makeAff__4193746202(gopurs_runtime.Func(func(k_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_3_0 shape=App(Var) bindingType=Any
__local_var_3_0 := Call_Node_FS_Async_access_prime_(path_0, mode_1, gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), k_2, Get_Data_Either_Right()))
_ = __local_var_3_0
__local_var_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
_ = __local_var_4_1
return gopurs_runtime.Apply(Get_Data_Function_const__4207166068(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
})
}))
}

func Call_Node_FS_Aff_access(path_0 string) gopurs_runtime.Value {
return Call_Effect_Aff_makeAff__4193746202(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): __local_var_2_0 shape=App(Var) bindingType=Any
__local_var_2_0 := Call_Node_FS_Async_access_prime_(path_0, Get_Node_FS_Constants_f_OK(), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), k_1, Get_Data_Either_Right()))
_ = __local_var_2_0
__local_var_3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
_ = __local_var_3_1
return gopurs_runtime.Apply(Get_Data_Function_const__4207166068(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
})
}))
}

func Rebox_Node_FS_Aff_1170268447_3094389156(in *Constructor_Data_Maybe_Just[int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Int(in.V0)
	return out
}

func Rebox_Node_FS_Aff_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[int64]{}
		out.V0 = in.V0.IntVal
	return out
}



var GopursRecordKeys_4e6f64655f46535f416666_0 = gopurs_runtime.InternRecordKeys4("force", "maxRetries", "recursive", "retryDelay")

var GopursRecordKeys_4e6f64655f46535f416666_1 = gopurs_runtime.InternRecordKeys2("maxRetries", "retryDelay")

var GopursRecordKeys_4e6f64655f46535f416666_2 = gopurs_runtime.InternRecordKeys2("mode", "recursive")

var GopursRecordKeys_4e6f64655f46535f416666_3 = gopurs_runtime.InternRecordKeys3("g", "o", "u")

var GopursRecordKeys_4e6f64655f46535f416666_4 = gopurs_runtime.InternRecordKeys3("r", "w", "x")
