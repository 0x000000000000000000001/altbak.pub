package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Either_go__append gopurs_runtime.Value
var once_Data_Either_go__append sync.Once
func Get_Data_Either_go__append() gopurs_runtime.Value {
	once_Data_Either_go__append.Do(func() {
		cache_Data_Either_go__append = Get_Data_Semigroup_append__1694605992()
	})
	return cache_Data_Either_go__append
}

var cache_Data_Either_compose gopurs_runtime.Value
var once_Data_Either_compose sync.Once
func Get_Data_Either_compose() gopurs_runtime.Value {
	once_Data_Either_compose.Do(func() {
		cache_Data_Either_compose = Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))
	})
	return cache_Data_Either_compose
}

var cache_Data_Either_Left gopurs_runtime.Value
var once_Data_Either_Left sync.Once
func Get_Data_Either_Left() gopurs_runtime.Value {
	once_Data_Either_Left.Do(func() {
		cache_Data_Either_Left = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
})
	})
	return cache_Data_Either_Left
}

var cache_Data_Either_Left__2610938387 gopurs_runtime.Value
var once_Data_Either_Left__2610938387 sync.Once
func Get_Data_Either_Left__2610938387() gopurs_runtime.Value {
	once_Data_Either_Left__2610938387.Do(func() {
		cache_Data_Either_Left__2610938387 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2610938387(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2610938387
}

var cache_Data_Either_Left__57764919 gopurs_runtime.Value
var once_Data_Either_Left__57764919 sync.Once
func Get_Data_Either_Left__57764919() gopurs_runtime.Value {
	once_Data_Either_Left__57764919.Do(func() {
		cache_Data_Either_Left__57764919 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__57764919(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__57764919
}

var cache_Data_Either_Left__835936893 gopurs_runtime.Value
var once_Data_Either_Left__835936893 sync.Once
func Get_Data_Either_Left__835936893() gopurs_runtime.Value {
	once_Data_Either_Left__835936893.Do(func() {
		cache_Data_Either_Left__835936893 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__835936893(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__835936893
}

var cache_Data_Either_Left__2441384151 gopurs_runtime.Value
var once_Data_Either_Left__2441384151 sync.Once
func Get_Data_Either_Left__2441384151() gopurs_runtime.Value {
	once_Data_Either_Left__2441384151.Do(func() {
		cache_Data_Either_Left__2441384151 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2441384151(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2441384151
}

var cache_Data_Either_Left__2735565483 gopurs_runtime.Value
var once_Data_Either_Left__2735565483 sync.Once
func Get_Data_Either_Left__2735565483() gopurs_runtime.Value {
	once_Data_Either_Left__2735565483.Do(func() {
		cache_Data_Either_Left__2735565483 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2735565483(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2735565483
}

var cache_Data_Either_Left__2973507556 gopurs_runtime.Value
var once_Data_Either_Left__2973507556 sync.Once
func Get_Data_Either_Left__2973507556() gopurs_runtime.Value {
	once_Data_Either_Left__2973507556.Do(func() {
		cache_Data_Either_Left__2973507556 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2973507556(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2973507556
}

var cache_Data_Either_Left__4276834835 gopurs_runtime.Value
var once_Data_Either_Left__4276834835 sync.Once
func Get_Data_Either_Left__4276834835() gopurs_runtime.Value {
	once_Data_Either_Left__4276834835.Do(func() {
		cache_Data_Either_Left__4276834835 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__4276834835(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__4276834835
}

var cache_Data_Either_Left__1500800534 gopurs_runtime.Value
var once_Data_Either_Left__1500800534 sync.Once
func Get_Data_Either_Left__1500800534() gopurs_runtime.Value {
	once_Data_Either_Left__1500800534.Do(func() {
		cache_Data_Either_Left__1500800534 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1500800534(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1500800534
}

var cache_Data_Either_Left__2655074305 gopurs_runtime.Value
var once_Data_Either_Left__2655074305 sync.Once
func Get_Data_Either_Left__2655074305() gopurs_runtime.Value {
	once_Data_Either_Left__2655074305.Do(func() {
		cache_Data_Either_Left__2655074305 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2655074305(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2655074305
}

var cache_Data_Either_Left__998870710 gopurs_runtime.Value
var once_Data_Either_Left__998870710 sync.Once
func Get_Data_Either_Left__998870710() gopurs_runtime.Value {
	once_Data_Either_Left__998870710.Do(func() {
		cache_Data_Either_Left__998870710 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__998870710(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__998870710
}

var cache_Data_Either_Left__3137217158 gopurs_runtime.Value
var once_Data_Either_Left__3137217158 sync.Once
func Get_Data_Either_Left__3137217158() gopurs_runtime.Value {
	once_Data_Either_Left__3137217158.Do(func() {
		cache_Data_Either_Left__3137217158 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3137217158(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3137217158
}

var cache_Data_Either_Left__2051494354 gopurs_runtime.Value
var once_Data_Either_Left__2051494354 sync.Once
func Get_Data_Either_Left__2051494354() gopurs_runtime.Value {
	once_Data_Either_Left__2051494354.Do(func() {
		cache_Data_Either_Left__2051494354 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2051494354(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2051494354
}

var cache_Data_Either_Left__2801852354 gopurs_runtime.Value
var once_Data_Either_Left__2801852354 sync.Once
func Get_Data_Either_Left__2801852354() gopurs_runtime.Value {
	once_Data_Either_Left__2801852354.Do(func() {
		cache_Data_Either_Left__2801852354 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2801852354(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2801852354
}

var cache_Data_Either_Left__2146333264 gopurs_runtime.Value
var once_Data_Either_Left__2146333264 sync.Once
func Get_Data_Either_Left__2146333264() gopurs_runtime.Value {
	once_Data_Either_Left__2146333264.Do(func() {
		cache_Data_Either_Left__2146333264 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2146333264(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2146333264
}

var cache_Data_Either_Left__3207906823 gopurs_runtime.Value
var once_Data_Either_Left__3207906823 sync.Once
func Get_Data_Either_Left__3207906823() gopurs_runtime.Value {
	once_Data_Either_Left__3207906823.Do(func() {
		cache_Data_Either_Left__3207906823 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3207906823(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3207906823
}

var cache_Data_Either_Left__2898629062 gopurs_runtime.Value
var once_Data_Either_Left__2898629062 sync.Once
func Get_Data_Either_Left__2898629062() gopurs_runtime.Value {
	once_Data_Either_Left__2898629062.Do(func() {
		cache_Data_Either_Left__2898629062 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2898629062(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2898629062
}

var cache_Data_Either_Left__378579399 gopurs_runtime.Value
var once_Data_Either_Left__378579399 sync.Once
func Get_Data_Either_Left__378579399() gopurs_runtime.Value {
	once_Data_Either_Left__378579399.Do(func() {
		cache_Data_Either_Left__378579399 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__378579399(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__378579399
}

var cache_Data_Either_Left__4153321788 gopurs_runtime.Value
var once_Data_Either_Left__4153321788 sync.Once
func Get_Data_Either_Left__4153321788() gopurs_runtime.Value {
	once_Data_Either_Left__4153321788.Do(func() {
		cache_Data_Either_Left__4153321788 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__4153321788(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__4153321788
}

var cache_Data_Either_Left__1174268907 gopurs_runtime.Value
var once_Data_Either_Left__1174268907 sync.Once
func Get_Data_Either_Left__1174268907() gopurs_runtime.Value {
	once_Data_Either_Left__1174268907.Do(func() {
		cache_Data_Either_Left__1174268907 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1174268907(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1174268907
}

var cache_Data_Either_Left__3146603452 gopurs_runtime.Value
var once_Data_Either_Left__3146603452 sync.Once
func Get_Data_Either_Left__3146603452() gopurs_runtime.Value {
	once_Data_Either_Left__3146603452.Do(func() {
		cache_Data_Either_Left__3146603452 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3146603452(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3146603452
}

var cache_Data_Either_Left__1032548395 gopurs_runtime.Value
var once_Data_Either_Left__1032548395 sync.Once
func Get_Data_Either_Left__1032548395() gopurs_runtime.Value {
	once_Data_Either_Left__1032548395.Do(func() {
		cache_Data_Either_Left__1032548395 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1032548395(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1032548395
}

var cache_Data_Either_Left__2348436817 gopurs_runtime.Value
var once_Data_Either_Left__2348436817 sync.Once
func Get_Data_Either_Left__2348436817() gopurs_runtime.Value {
	once_Data_Either_Left__2348436817.Do(func() {
		cache_Data_Either_Left__2348436817 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2348436817(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2348436817
}

var cache_Data_Either_Left__3406396600 gopurs_runtime.Value
var once_Data_Either_Left__3406396600 sync.Once
func Get_Data_Either_Left__3406396600() gopurs_runtime.Value {
	once_Data_Either_Left__3406396600.Do(func() {
		cache_Data_Either_Left__3406396600 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3406396600(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3406396600
}

var cache_Data_Either_Left__1151354203 gopurs_runtime.Value
var once_Data_Either_Left__1151354203 sync.Once
func Get_Data_Either_Left__1151354203() gopurs_runtime.Value {
	once_Data_Either_Left__1151354203.Do(func() {
		cache_Data_Either_Left__1151354203 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1151354203(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1151354203
}

var cache_Data_Either_Left__3977772524 gopurs_runtime.Value
var once_Data_Either_Left__3977772524 sync.Once
func Get_Data_Either_Left__3977772524() gopurs_runtime.Value {
	once_Data_Either_Left__3977772524.Do(func() {
		cache_Data_Either_Left__3977772524 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3977772524(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3977772524
}

var cache_Data_Either_Left__2498954965 gopurs_runtime.Value
var once_Data_Either_Left__2498954965 sync.Once
func Get_Data_Either_Left__2498954965() gopurs_runtime.Value {
	once_Data_Either_Left__2498954965.Do(func() {
		cache_Data_Either_Left__2498954965 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2498954965(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2498954965
}

var cache_Data_Either_Left__3754304239 gopurs_runtime.Value
var once_Data_Either_Left__3754304239 sync.Once
func Get_Data_Either_Left__3754304239() gopurs_runtime.Value {
	once_Data_Either_Left__3754304239.Do(func() {
		cache_Data_Either_Left__3754304239 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3754304239(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3754304239
}

var cache_Data_Either_Left__1038891863 gopurs_runtime.Value
var once_Data_Either_Left__1038891863 sync.Once
func Get_Data_Either_Left__1038891863() gopurs_runtime.Value {
	once_Data_Either_Left__1038891863.Do(func() {
		cache_Data_Either_Left__1038891863 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1038891863(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1038891863
}

var cache_Data_Either_Left__4273920711 gopurs_runtime.Value
var once_Data_Either_Left__4273920711 sync.Once
func Get_Data_Either_Left__4273920711() gopurs_runtime.Value {
	once_Data_Either_Left__4273920711.Do(func() {
		cache_Data_Either_Left__4273920711 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__4273920711(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__4273920711
}

var cache_Data_Either_Left__47265966 gopurs_runtime.Value
var once_Data_Either_Left__47265966 sync.Once
func Get_Data_Either_Left__47265966() gopurs_runtime.Value {
	once_Data_Either_Left__47265966.Do(func() {
		cache_Data_Either_Left__47265966 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__47265966(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__47265966
}

var cache_Data_Either_Left__2689094038 gopurs_runtime.Value
var once_Data_Either_Left__2689094038 sync.Once
func Get_Data_Either_Left__2689094038() gopurs_runtime.Value {
	once_Data_Either_Left__2689094038.Do(func() {
		cache_Data_Either_Left__2689094038 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2689094038(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2689094038
}

var cache_Data_Either_Left__866623921 gopurs_runtime.Value
var once_Data_Either_Left__866623921 sync.Once
func Get_Data_Either_Left__866623921() gopurs_runtime.Value {
	once_Data_Either_Left__866623921.Do(func() {
		cache_Data_Either_Left__866623921 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__866623921(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__866623921
}

var cache_Data_Either_Left__276511992 gopurs_runtime.Value
var once_Data_Either_Left__276511992 sync.Once
func Get_Data_Either_Left__276511992() gopurs_runtime.Value {
	once_Data_Either_Left__276511992.Do(func() {
		cache_Data_Either_Left__276511992 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__276511992(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__276511992
}

var cache_Data_Either_Left__720332399 gopurs_runtime.Value
var once_Data_Either_Left__720332399 sync.Once
func Get_Data_Either_Left__720332399() gopurs_runtime.Value {
	once_Data_Either_Left__720332399.Do(func() {
		cache_Data_Either_Left__720332399 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__720332399(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__720332399
}

var cache_Data_Either_Left__1870012571 gopurs_runtime.Value
var once_Data_Either_Left__1870012571 sync.Once
func Get_Data_Either_Left__1870012571() gopurs_runtime.Value {
	once_Data_Either_Left__1870012571.Do(func() {
		cache_Data_Either_Left__1870012571 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1870012571(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1870012571
}

var cache_Data_Either_Left__3953938069 gopurs_runtime.Value
var once_Data_Either_Left__3953938069 sync.Once
func Get_Data_Either_Left__3953938069() gopurs_runtime.Value {
	once_Data_Either_Left__3953938069.Do(func() {
		cache_Data_Either_Left__3953938069 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3953938069(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3953938069
}

var cache_Data_Either_Left__621665409 gopurs_runtime.Value
var once_Data_Either_Left__621665409 sync.Once
func Get_Data_Either_Left__621665409() gopurs_runtime.Value {
	once_Data_Either_Left__621665409.Do(func() {
		cache_Data_Either_Left__621665409 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__621665409(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__621665409
}

var cache_Data_Either_Left__1156309313 gopurs_runtime.Value
var once_Data_Either_Left__1156309313 sync.Once
func Get_Data_Either_Left__1156309313() gopurs_runtime.Value {
	once_Data_Either_Left__1156309313.Do(func() {
		cache_Data_Either_Left__1156309313 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1156309313(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1156309313
}

var cache_Data_Either_Left__3297607917 gopurs_runtime.Value
var once_Data_Either_Left__3297607917 sync.Once
func Get_Data_Either_Left__3297607917() gopurs_runtime.Value {
	once_Data_Either_Left__3297607917.Do(func() {
		cache_Data_Either_Left__3297607917 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3297607917(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3297607917
}

var cache_Data_Either_Left__3922876026 gopurs_runtime.Value
var once_Data_Either_Left__3922876026 sync.Once
func Get_Data_Either_Left__3922876026() gopurs_runtime.Value {
	once_Data_Either_Left__3922876026.Do(func() {
		cache_Data_Either_Left__3922876026 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3922876026(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3922876026
}

var cache_Data_Either_Left__956163117 gopurs_runtime.Value
var once_Data_Either_Left__956163117 sync.Once
func Get_Data_Either_Left__956163117() gopurs_runtime.Value {
	once_Data_Either_Left__956163117.Do(func() {
		cache_Data_Either_Left__956163117 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__956163117(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__956163117
}

var cache_Data_Either_Left__2007306711 gopurs_runtime.Value
var once_Data_Either_Left__2007306711 sync.Once
func Get_Data_Either_Left__2007306711() gopurs_runtime.Value {
	once_Data_Either_Left__2007306711.Do(func() {
		cache_Data_Either_Left__2007306711 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2007306711(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2007306711
}

var cache_Data_Either_Left__216361342 gopurs_runtime.Value
var once_Data_Either_Left__216361342 sync.Once
func Get_Data_Either_Left__216361342() gopurs_runtime.Value {
	once_Data_Either_Left__216361342.Do(func() {
		cache_Data_Either_Left__216361342 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__216361342(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__216361342
}

var cache_Data_Either_Left__4075934890 gopurs_runtime.Value
var once_Data_Either_Left__4075934890 sync.Once
func Get_Data_Either_Left__4075934890() gopurs_runtime.Value {
	once_Data_Either_Left__4075934890.Do(func() {
		cache_Data_Either_Left__4075934890 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__4075934890(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__4075934890
}

var cache_Data_Either_Left__2296428883 gopurs_runtime.Value
var once_Data_Either_Left__2296428883 sync.Once
func Get_Data_Either_Left__2296428883() gopurs_runtime.Value {
	once_Data_Either_Left__2296428883.Do(func() {
		cache_Data_Either_Left__2296428883 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2296428883(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2296428883
}

var cache_Data_Either_Left__849397225 gopurs_runtime.Value
var once_Data_Either_Left__849397225 sync.Once
func Get_Data_Either_Left__849397225() gopurs_runtime.Value {
	once_Data_Either_Left__849397225.Do(func() {
		cache_Data_Either_Left__849397225 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__849397225(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__849397225
}

var cache_Data_Either_Left__3358774993 gopurs_runtime.Value
var once_Data_Either_Left__3358774993 sync.Once
func Get_Data_Either_Left__3358774993() gopurs_runtime.Value {
	once_Data_Either_Left__3358774993.Do(func() {
		cache_Data_Either_Left__3358774993 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3358774993(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3358774993
}

var cache_Data_Either_Left__964832695 gopurs_runtime.Value
var once_Data_Either_Left__964832695 sync.Once
func Get_Data_Either_Left__964832695() gopurs_runtime.Value {
	once_Data_Either_Left__964832695.Do(func() {
		cache_Data_Either_Left__964832695 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__964832695(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__964832695
}

var cache_Data_Either_Left__3631139262 gopurs_runtime.Value
var once_Data_Either_Left__3631139262 sync.Once
func Get_Data_Either_Left__3631139262() gopurs_runtime.Value {
	once_Data_Either_Left__3631139262.Do(func() {
		cache_Data_Either_Left__3631139262 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3631139262(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3631139262
}

var cache_Data_Either_Left__255003454 gopurs_runtime.Value
var once_Data_Either_Left__255003454 sync.Once
func Get_Data_Either_Left__255003454() gopurs_runtime.Value {
	once_Data_Either_Left__255003454.Do(func() {
		cache_Data_Either_Left__255003454 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__255003454(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__255003454
}

var cache_Data_Either_Left__2123879162 gopurs_runtime.Value
var once_Data_Either_Left__2123879162 sync.Once
func Get_Data_Either_Left__2123879162() gopurs_runtime.Value {
	once_Data_Either_Left__2123879162.Do(func() {
		cache_Data_Either_Left__2123879162 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2123879162(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2123879162
}

var cache_Data_Either_Left__136064849 gopurs_runtime.Value
var once_Data_Either_Left__136064849 sync.Once
func Get_Data_Either_Left__136064849() gopurs_runtime.Value {
	once_Data_Either_Left__136064849.Do(func() {
		cache_Data_Either_Left__136064849 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__136064849(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__136064849
}

var cache_Data_Either_Left__802380488 gopurs_runtime.Value
var once_Data_Either_Left__802380488 sync.Once
func Get_Data_Either_Left__802380488() gopurs_runtime.Value {
	once_Data_Either_Left__802380488.Do(func() {
		cache_Data_Either_Left__802380488 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__802380488(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__802380488
}

var cache_Data_Either_Left__4051294533 gopurs_runtime.Value
var once_Data_Either_Left__4051294533 sync.Once
func Get_Data_Either_Left__4051294533() gopurs_runtime.Value {
	once_Data_Either_Left__4051294533.Do(func() {
		cache_Data_Either_Left__4051294533 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__4051294533(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__4051294533
}

var cache_Data_Either_Left__1107514589 gopurs_runtime.Value
var once_Data_Either_Left__1107514589 sync.Once
func Get_Data_Either_Left__1107514589() gopurs_runtime.Value {
	once_Data_Either_Left__1107514589.Do(func() {
		cache_Data_Either_Left__1107514589 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1107514589(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1107514589
}

var cache_Data_Either_Left__352992325 gopurs_runtime.Value
var once_Data_Either_Left__352992325 sync.Once
func Get_Data_Either_Left__352992325() gopurs_runtime.Value {
	once_Data_Either_Left__352992325.Do(func() {
		cache_Data_Either_Left__352992325 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__352992325(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__352992325
}

var cache_Data_Either_Left__139445714 gopurs_runtime.Value
var once_Data_Either_Left__139445714 sync.Once
func Get_Data_Either_Left__139445714() gopurs_runtime.Value {
	once_Data_Either_Left__139445714.Do(func() {
		cache_Data_Either_Left__139445714 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__139445714(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__139445714
}

var cache_Data_Either_Left__593644535 gopurs_runtime.Value
var once_Data_Either_Left__593644535 sync.Once
func Get_Data_Either_Left__593644535() gopurs_runtime.Value {
	once_Data_Either_Left__593644535.Do(func() {
		cache_Data_Either_Left__593644535 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__593644535(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__593644535
}

var cache_Data_Either_Left__1954447232 gopurs_runtime.Value
var once_Data_Either_Left__1954447232 sync.Once
func Get_Data_Either_Left__1954447232() gopurs_runtime.Value {
	once_Data_Either_Left__1954447232.Do(func() {
		cache_Data_Either_Left__1954447232 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1954447232(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1954447232
}

var cache_Data_Either_Left__1527740476 gopurs_runtime.Value
var once_Data_Either_Left__1527740476 sync.Once
func Get_Data_Either_Left__1527740476() gopurs_runtime.Value {
	once_Data_Either_Left__1527740476.Do(func() {
		cache_Data_Either_Left__1527740476 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1527740476(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1527740476
}

var cache_Data_Either_Left__1641886679 gopurs_runtime.Value
var once_Data_Either_Left__1641886679 sync.Once
func Get_Data_Either_Left__1641886679() gopurs_runtime.Value {
	once_Data_Either_Left__1641886679.Do(func() {
		cache_Data_Either_Left__1641886679 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1641886679(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1641886679
}

var cache_Data_Either_Left__1051279815 gopurs_runtime.Value
var once_Data_Either_Left__1051279815 sync.Once
func Get_Data_Either_Left__1051279815() gopurs_runtime.Value {
	once_Data_Either_Left__1051279815.Do(func() {
		cache_Data_Either_Left__1051279815 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1051279815(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1051279815
}

var cache_Data_Either_Left__1438629299 gopurs_runtime.Value
var once_Data_Either_Left__1438629299 sync.Once
func Get_Data_Either_Left__1438629299() gopurs_runtime.Value {
	once_Data_Either_Left__1438629299.Do(func() {
		cache_Data_Either_Left__1438629299 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1438629299(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_0, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_1, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1044698560_3094389156(orig.lastLocalUse))})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1438629299
}

var cache_Data_Either_Left__4156379555 gopurs_runtime.Value
var once_Data_Either_Left__4156379555 sync.Once
func Get_Data_Either_Left__4156379555() gopurs_runtime.Value {
	once_Data_Either_Left__4156379555.Do(func() {
		cache_Data_Either_Left__4156379555 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__4156379555(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_2, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_1, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1044698560_3094389156(orig.hasEscapingUseContext))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1170268447_3094389156(orig.maxUses))})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__4156379555
}

var cache_Data_Either_Left__2912811707 gopurs_runtime.Value
var once_Data_Either_Left__2912811707 sync.Once
func Get_Data_Either_Left__2912811707() gopurs_runtime.Value {
	once_Data_Either_Left__2912811707.Do(func() {
		cache_Data_Either_Left__2912811707 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2912811707(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_3, orig.head, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.tail)})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2912811707
}

var cache_Data_Either_Left__1871912552 gopurs_runtime.Value
var once_Data_Either_Left__1871912552 sync.Once
func Get_Data_Either_Left__1871912552() gopurs_runtime.Value {
	once_Data_Either_Left__1871912552.Do(func() {
		cache_Data_Either_Left__1871912552 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1871912552(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_3, orig.head, gopurs_runtime.Array(orig.tail))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1871912552
}

var cache_Data_Either_Left__1434515246 gopurs_runtime.Value
var once_Data_Either_Left__1434515246 sync.Once
func Get_Data_Either_Left__1434515246() gopurs_runtime.Value {
	once_Data_Either_Left__1434515246.Do(func() {
		cache_Data_Either_Left__1434515246 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1434515246(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1434515246
}

var cache_Data_Either_Left__950020353 gopurs_runtime.Value
var once_Data_Either_Left__950020353 sync.Once
func Get_Data_Either_Left__950020353() gopurs_runtime.Value {
	once_Data_Either_Left__950020353.Do(func() {
		cache_Data_Either_Left__950020353 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__950020353(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_1, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__950020353
}

var cache_Data_Either_Left__1458053979 gopurs_runtime.Value
var once_Data_Either_Left__1458053979 sync.Once
func Get_Data_Either_Left__1458053979() gopurs_runtime.Value {
	once_Data_Either_Left__1458053979.Do(func() {
		cache_Data_Either_Left__1458053979 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1458053979(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_5, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1458053979
}

var cache_Data_Either_Left__3700456243 gopurs_runtime.Value
var once_Data_Either_Left__3700456243 sync.Once
func Get_Data_Either_Left__3700456243() gopurs_runtime.Value {
	once_Data_Either_Left__3700456243.Do(func() {
		cache_Data_Either_Left__3700456243 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3700456243(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
					arr := orig.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_6, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Array(orig.comments), func() gopurs_runtime.Value {
					arr := orig.dataDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_7, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_5, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Array(orig.decls), func() gopurs_runtime.Value {
					arr := orig.exports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}(), orig.foreign, func() gopurs_runtime.Value {
					arr := orig.imports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_8, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3700456243
}

var cache_Data_Either_Left__3728872131 gopurs_runtime.Value
var once_Data_Either_Left__3728872131 sync.Once
func Get_Data_Either_Left__3728872131() gopurs_runtime.Value {
	once_Data_Either_Left__3728872131.Do(func() {
		cache_Data_Either_Left__3728872131 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3728872131(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_7, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_5, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3728872131
}

var cache_Data_Either_Left__3075632148 gopurs_runtime.Value
var once_Data_Either_Left__3075632148 sync.Once
func Get_Data_Either_Left__3075632148() gopurs_runtime.Value {
	once_Data_Either_Left__3075632148.Do(func() {
		cache_Data_Either_Left__3075632148 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3075632148(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_6, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3075632148
}

var cache_Data_Either_Left__2627083137 gopurs_runtime.Value
var once_Data_Either_Left__2627083137 sync.Once
func Get_Data_Either_Left__2627083137() gopurs_runtime.Value {
	once_Data_Either_Left__2627083137.Do(func() {
		cache_Data_Either_Left__2627083137 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2627083137(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_8, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2627083137
}

var cache_Data_Either_Left__2307778906 gopurs_runtime.Value
var once_Data_Either_Left__2307778906 sync.Once
func Get_Data_Either_Left__2307778906() gopurs_runtime.Value {
	once_Data_Either_Left__2307778906.Do(func() {
		cache_Data_Either_Left__2307778906 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2307778906(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_9, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_8, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2307778906
}

var cache_Data_Either_Left__3194200049 gopurs_runtime.Value
var once_Data_Either_Left__3194200049 sync.Once
func Get_Data_Either_Left__3194200049() gopurs_runtime.Value {
	once_Data_Either_Left__3194200049.Do(func() {
		cache_Data_Either_Left__3194200049 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3194200049(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3194200049
}

var cache_Data_Either_Left__2885441339 gopurs_runtime.Value
var once_Data_Either_Left__2885441339 sync.Once
func Get_Data_Either_Left__2885441339() gopurs_runtime.Value {
	once_Data_Either_Left__2885441339.Do(func() {
		cache_Data_Either_Left__2885441339 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2885441339(Rebox_Data_Either_849153993_128126966(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_10, orig.roots, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_128126966_849153993(orig.sorted))}, orig.usages)
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2885441339
}

var cache_Data_Either_Left__4151004176 gopurs_runtime.Value
var once_Data_Either_Left__4151004176 sync.Once
func Get_Data_Either_Left__4151004176() gopurs_runtime.Value {
	once_Data_Either_Left__4151004176.Do(func() {
		cache_Data_Either_Left__4151004176 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__4151004176(Rebox_Data_Either_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__4151004176
}

var cache_Data_Either_Left__1156215850 gopurs_runtime.Value
var once_Data_Either_Left__1156215850 sync.Once
func Get_Data_Either_Left__1156215850() gopurs_runtime.Value {
	once_Data_Either_Left__1156215850.Do(func() {
		cache_Data_Either_Left__1156215850 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1156215850(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1156215850
}

var cache_Data_Either_Left__600700170 gopurs_runtime.Value
var once_Data_Either_Left__600700170 sync.Once
func Get_Data_Either_Left__600700170() gopurs_runtime.Value {
	once_Data_Either_Left__600700170.Do(func() {
		cache_Data_Either_Left__600700170 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__600700170(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__600700170
}

var cache_Data_Either_Left__169169472 gopurs_runtime.Value
var once_Data_Either_Left__169169472 sync.Once
func Get_Data_Either_Left__169169472() gopurs_runtime.Value {
	once_Data_Either_Left__169169472.Do(func() {
		cache_Data_Either_Left__169169472 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__169169472(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__169169472
}

var cache_Data_Either_Left__3420637932 gopurs_runtime.Value
var once_Data_Either_Left__3420637932 sync.Once
func Get_Data_Either_Left__3420637932() gopurs_runtime.Value {
	once_Data_Either_Left__3420637932.Do(func() {
		cache_Data_Either_Left__3420637932 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3420637932(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3420637932
}

var cache_Data_Either_Left__505789047 gopurs_runtime.Value
var once_Data_Either_Left__505789047 sync.Once
func Get_Data_Either_Left__505789047() gopurs_runtime.Value {
	once_Data_Either_Left__505789047.Do(func() {
		cache_Data_Either_Left__505789047 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__505789047(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__505789047
}

var cache_Data_Either_Left__3641518423 gopurs_runtime.Value
var once_Data_Either_Left__3641518423 sync.Once
func Get_Data_Either_Left__3641518423() gopurs_runtime.Value {
	once_Data_Either_Left__3641518423.Do(func() {
		cache_Data_Either_Left__3641518423 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3641518423(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__3641518423
}

var cache_Data_Either_Left__2132796443 gopurs_runtime.Value
var once_Data_Either_Left__2132796443 sync.Once
func Get_Data_Either_Left__2132796443() gopurs_runtime.Value {
	once_Data_Either_Left__2132796443.Do(func() {
		cache_Data_Either_Left__2132796443 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2132796443(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_11, gopurs_runtime.Array(orig.buffers), gopurs_runtime.Bool(orig.readagain))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2132796443
}

var cache_Data_Either_Left__2664056945 gopurs_runtime.Value
var once_Data_Either_Left__2664056945 sync.Once
func Get_Data_Either_Left__2664056945() gopurs_runtime.Value {
	once_Data_Either_Left__2664056945.Do(func() {
		cache_Data_Either_Left__2664056945 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2664056945(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2664056945
}

var cache_Data_Either_Left__4204059810 gopurs_runtime.Value
var once_Data_Either_Left__4204059810 sync.Once
func Get_Data_Either_Left__4204059810() gopurs_runtime.Value {
	once_Data_Either_Left__4204059810.Do(func() {
		cache_Data_Either_Left__4204059810 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__4204059810(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__4204059810
}

var cache_Data_Either_Left__2115230823 gopurs_runtime.Value
var once_Data_Either_Left__2115230823 sync.Once
func Get_Data_Either_Left__2115230823() gopurs_runtime.Value {
	once_Data_Either_Left__2115230823.Do(func() {
		cache_Data_Either_Left__2115230823 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__2115230823(Rebox_Data_Either_1566812721_4010071022(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__2115230823
}

var cache_Data_Either_Left__1931861404 gopurs_runtime.Value
var once_Data_Either_Left__1931861404 sync.Once
func Get_Data_Either_Left__1931861404() gopurs_runtime.Value {
	once_Data_Either_Left__1931861404.Do(func() {
		cache_Data_Either_Left__1931861404 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__1931861404(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Left__1931861404
}

var cache_Data_Either_Left__504470897 gopurs_runtime.Value
var once_Data_Either_Left__504470897 sync.Once
func Get_Data_Either_Left__504470897() gopurs_runtime.Value {
	once_Data_Either_Left__504470897.Do(func() {
		cache_Data_Either_Left__504470897 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__504470897(func() struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
} {
					orig := __eta_norm_0_0_box
					_ = orig
					clone := struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}{}
					clone.classDecls = func() []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "classDecls"))
					unboxed := make([]struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					orig := v
					_ = orig
					clone := struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}{}
					clone.methods = func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "methods"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}()
					clone.comments = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "comments"))
					clone.dataDecls = func() []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "dataDecls"))
					unboxed := make([]struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					orig := v
					_ = orig
					clone := struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}{}
					clone.constructors = func() []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "constructors"))
					unboxed := make([]struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					orig := v
					_ = orig
					clone := struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}{}
					clone.fields = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "fields"))
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					return clone
				}() }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}()
					clone.decls = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "decls"))
					clone.exports = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "exports"))
					clone.foreign = gopurs_runtime.RecordGet(orig, "foreign")
					clone.imports = func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "imports"))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
					clone.reExports = func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "reExports"))
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport, len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport](v) }
					return unboxed
				}()
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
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
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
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
					return clone
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordDictInterned([]string{"classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
					arr := orig.classDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_6, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Array(orig.comments), func() gopurs_runtime.Value {
					arr := orig.dataDecls
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_7, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_5, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Array(orig.decls), func() gopurs_runtime.Value {
					arr := orig.exports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}(), orig.foreign, func() gopurs_runtime.Value {
					arr := orig.imports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
					arr := orig.reExports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_8, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})
				}()})}
			}()
})
	})
	return cache_Data_Either_Left__504470897
}

var cache_Data_Either_Left__3367228585 gopurs_runtime.Value
var once_Data_Either_Left__3367228585 sync.Once
func Get_Data_Either_Left__3367228585() gopurs_runtime.Value {
	once_Data_Either_Left__3367228585.Do(func() {
		cache_Data_Either_Left__3367228585 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Left__3367228585(func() struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					orig := __eta_norm_0_0_box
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
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_12, orig.error, func() gopurs_runtime.Value {
				orig := orig.position
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})}
			}()
})
	})
	return cache_Data_Either_Left__3367228585
}

var cache_Data_Either_Right gopurs_runtime.Value
var once_Data_Either_Right sync.Once
func Get_Data_Either_Right() gopurs_runtime.Value {
	once_Data_Either_Right.Do(func() {
		cache_Data_Either_Right = gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
})
	})
	return cache_Data_Either_Right
}

var cache_Data_Either_Right__1986130775 gopurs_runtime.Value
var once_Data_Either_Right__1986130775 sync.Once
func Get_Data_Either_Right__1986130775() gopurs_runtime.Value {
	once_Data_Either_Right__1986130775.Do(func() {
		cache_Data_Either_Right__1986130775 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1986130775(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1986130775
}

var cache_Data_Either_Right__1772845656 gopurs_runtime.Value
var once_Data_Either_Right__1772845656 sync.Once
func Get_Data_Either_Right__1772845656() gopurs_runtime.Value {
	once_Data_Either_Right__1772845656.Do(func() {
		cache_Data_Either_Right__1772845656 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1772845656(__eta_norm_0_unused_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1772845656
}

var cache_Data_Either_Right__1001643778 gopurs_runtime.Value
var once_Data_Either_Right__1001643778 sync.Once
func Get_Data_Either_Right__1001643778() gopurs_runtime.Value {
	once_Data_Either_Right__1001643778.Do(func() {
		cache_Data_Either_Right__1001643778 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1001643778(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1001643778
}

var cache_Data_Either_Right__2379519255 gopurs_runtime.Value
var once_Data_Either_Right__2379519255 sync.Once
func Get_Data_Either_Right__2379519255() gopurs_runtime.Value {
	once_Data_Either_Right__2379519255.Do(func() {
		cache_Data_Either_Right__2379519255 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2379519255(Rebox_Data_Either_3094389156_4132485854(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2379519255
}

var cache_Data_Either_Right__2212167799 gopurs_runtime.Value
var once_Data_Either_Right__2212167799 sync.Once
func Get_Data_Either_Right__2212167799() gopurs_runtime.Value {
	once_Data_Either_Right__2212167799.Do(func() {
		cache_Data_Either_Right__2212167799 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2212167799(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_0_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2212167799
}

var cache_Data_Either_Right__2190310039 gopurs_runtime.Value
var once_Data_Either_Right__2190310039 sync.Once
func Get_Data_Either_Right__2190310039() gopurs_runtime.Value {
	once_Data_Either_Right__2190310039.Do(func() {
		cache_Data_Either_Right__2190310039 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2190310039(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_0_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2190310039
}

var cache_Data_Either_Right__740597527 gopurs_runtime.Value
var once_Data_Either_Right__740597527 sync.Once
func Get_Data_Either_Right__740597527() gopurs_runtime.Value {
	once_Data_Either_Right__740597527.Do(func() {
		cache_Data_Either_Right__740597527 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__740597527(Rebox_Data_Either_3094389156_2807397954(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__740597527
}

var cache_Data_Either_Right__3149466391 gopurs_runtime.Value
var once_Data_Either_Right__3149466391 sync.Once
func Get_Data_Either_Right__3149466391() gopurs_runtime.Value {
	once_Data_Either_Right__3149466391.Do(func() {
		cache_Data_Either_Right__3149466391 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3149466391(Rebox_Data_Either_3094389156_3558951502(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3149466391
}

var cache_Data_Either_Right__2720185271 gopurs_runtime.Value
var once_Data_Either_Right__2720185271 sync.Once
func Get_Data_Either_Right__2720185271() gopurs_runtime.Value {
	once_Data_Either_Right__2720185271.Do(func() {
		cache_Data_Either_Right__2720185271 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2720185271(Rebox_Data_Either_3094389156_243371089(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2720185271
}

var cache_Data_Either_Right__4108650327 gopurs_runtime.Value
var once_Data_Either_Right__4108650327 sync.Once
func Get_Data_Either_Right__4108650327() gopurs_runtime.Value {
	once_Data_Either_Right__4108650327.Do(func() {
		cache_Data_Either_Right__4108650327 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__4108650327(Rebox_Data_Either_3094389156_1731162461(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__4108650327
}

var cache_Data_Either_Right__2905661751 gopurs_runtime.Value
var once_Data_Either_Right__2905661751 sync.Once
func Get_Data_Either_Right__2905661751() gopurs_runtime.Value {
	once_Data_Either_Right__2905661751.Do(func() {
		cache_Data_Either_Right__2905661751 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2905661751(Rebox_Data_Either_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2905661751
}

var cache_Data_Either_Right__2088401879 gopurs_runtime.Value
var once_Data_Either_Right__2088401879 sync.Once
func Get_Data_Either_Right__2088401879() gopurs_runtime.Value {
	once_Data_Either_Right__2088401879.Do(func() {
		cache_Data_Either_Right__2088401879 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2088401879(Rebox_Data_Either_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2088401879
}

var cache_Data_Either_Right__3478136919 gopurs_runtime.Value
var once_Data_Either_Right__3478136919 sync.Once
func Get_Data_Either_Right__3478136919() gopurs_runtime.Value {
	once_Data_Either_Right__3478136919.Do(func() {
		cache_Data_Either_Right__3478136919 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3478136919(Rebox_Data_Either_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3478136919
}

var cache_Data_Either_Right__1952212823 gopurs_runtime.Value
var once_Data_Either_Right__1952212823 sync.Once
func Get_Data_Either_Right__1952212823() gopurs_runtime.Value {
	once_Data_Either_Right__1952212823.Do(func() {
		cache_Data_Either_Right__1952212823 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1952212823(Rebox_Data_Either_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1952212823
}

var cache_Data_Either_Right__1114939095 gopurs_runtime.Value
var once_Data_Either_Right__1114939095 sync.Once
func Get_Data_Either_Right__1114939095() gopurs_runtime.Value {
	once_Data_Either_Right__1114939095.Do(func() {
		cache_Data_Either_Right__1114939095 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1114939095(Rebox_Data_Either_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1114939095
}

var cache_Data_Either_Right__647072887 gopurs_runtime.Value
var once_Data_Either_Right__647072887 sync.Once
func Get_Data_Either_Right__647072887() gopurs_runtime.Value {
	once_Data_Either_Right__647072887.Do(func() {
		cache_Data_Either_Right__647072887 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__647072887(Rebox_Data_Either_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__647072887
}

var cache_Data_Either_Right__3586150963 gopurs_runtime.Value
var once_Data_Either_Right__3586150963 sync.Once
func Get_Data_Either_Right__3586150963() gopurs_runtime.Value {
	once_Data_Either_Right__3586150963.Do(func() {
		cache_Data_Either_Right__3586150963 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3586150963(Rebox_Data_Either_138441832_4231783046(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_12, orig.error, func() gopurs_runtime.Value {
				orig := orig.position
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})}
			}()
})
	})
	return cache_Data_Either_Right__3586150963
}

var cache_Data_Either_Right__880301943 gopurs_runtime.Value
var once_Data_Either_Right__880301943 sync.Once
func Get_Data_Either_Right__880301943() gopurs_runtime.Value {
	once_Data_Either_Right__880301943.Do(func() {
		cache_Data_Either_Right__880301943 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__880301943(Rebox_Data_Either_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__880301943
}

var cache_Data_Either_Right__191982834 gopurs_runtime.Value
var once_Data_Either_Right__191982834 sync.Once
func Get_Data_Either_Right__191982834() gopurs_runtime.Value {
	once_Data_Either_Right__191982834.Do(func() {
		cache_Data_Either_Right__191982834 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__191982834(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__191982834
}

var cache_Data_Either_Right__3595055282 gopurs_runtime.Value
var once_Data_Either_Right__3595055282 sync.Once
func Get_Data_Either_Right__3595055282() gopurs_runtime.Value {
	once_Data_Either_Right__3595055282.Do(func() {
		cache_Data_Either_Right__3595055282 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3595055282(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3595055282
}

var cache_Data_Either_Right__3343680146 gopurs_runtime.Value
var once_Data_Either_Right__3343680146 sync.Once
func Get_Data_Either_Right__3343680146() gopurs_runtime.Value {
	once_Data_Either_Right__3343680146.Do(func() {
		cache_Data_Either_Right__3343680146 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3343680146(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3343680146
}

var cache_Data_Either_Right__3694760087 gopurs_runtime.Value
var once_Data_Either_Right__3694760087 sync.Once
func Get_Data_Either_Right__3694760087() gopurs_runtime.Value {
	once_Data_Either_Right__3694760087.Do(func() {
		cache_Data_Either_Right__3694760087 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3694760087(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3694760087
}

var cache_Data_Either_Right__1348505047 gopurs_runtime.Value
var once_Data_Either_Right__1348505047 sync.Once
func Get_Data_Either_Right__1348505047() gopurs_runtime.Value {
	once_Data_Either_Right__1348505047.Do(func() {
		cache_Data_Either_Right__1348505047 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1348505047(uint32(__eta_norm_0_0_box.IntVal))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1348505047
}

var cache_Data_Either_Right__2358035599 gopurs_runtime.Value
var once_Data_Either_Right__2358035599 sync.Once
func Get_Data_Either_Right__2358035599() gopurs_runtime.Value {
	once_Data_Either_Right__2358035599.Do(func() {
		cache_Data_Either_Right__2358035599 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2358035599(__eta_norm_0_unused_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2358035599
}

var cache_Data_Either_Right__2166554583 gopurs_runtime.Value
var once_Data_Either_Right__2166554583 sync.Once
func Get_Data_Either_Right__2166554583() gopurs_runtime.Value {
	once_Data_Either_Right__2166554583.Do(func() {
		cache_Data_Either_Right__2166554583 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2166554583(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2166554583
}

var cache_Data_Either_Right__2336088055 gopurs_runtime.Value
var once_Data_Either_Right__2336088055 sync.Once
func Get_Data_Either_Right__2336088055() gopurs_runtime.Value {
	once_Data_Either_Right__2336088055.Do(func() {
		cache_Data_Either_Right__2336088055 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2336088055(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2336088055
}

var cache_Data_Either_Right__1393496247 gopurs_runtime.Value
var once_Data_Either_Right__1393496247 sync.Once
func Get_Data_Either_Right__1393496247() gopurs_runtime.Value {
	once_Data_Either_Right__1393496247.Do(func() {
		cache_Data_Either_Right__1393496247 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1393496247(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1393496247
}

var cache_Data_Either_Right__984229079 gopurs_runtime.Value
var once_Data_Either_Right__984229079 sync.Once
func Get_Data_Either_Right__984229079() gopurs_runtime.Value {
	once_Data_Either_Right__984229079.Do(func() {
		cache_Data_Either_Right__984229079 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__984229079(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__984229079
}

var cache_Data_Either_Right__1528460535 gopurs_runtime.Value
var once_Data_Either_Right__1528460535 sync.Once
func Get_Data_Either_Right__1528460535() gopurs_runtime.Value {
	once_Data_Either_Right__1528460535.Do(func() {
		cache_Data_Either_Right__1528460535 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1528460535(Rebox_Data_Either_1566812721_4010071022(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[gopurs_runtime.Value]](__eta_norm_0_0_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1528460535
}

var cache_Data_Either_Right__4262033765 gopurs_runtime.Value
var once_Data_Either_Right__4262033765 sync.Once
func Get_Data_Either_Right__4262033765() gopurs_runtime.Value {
	once_Data_Either_Right__4262033765.Do(func() {
		cache_Data_Either_Right__4262033765 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__4262033765(__eta_norm_0_unused_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__4262033765
}

var cache_Data_Either_Right__2666789111 gopurs_runtime.Value
var once_Data_Either_Right__2666789111 sync.Once
func Get_Data_Either_Right__2666789111() gopurs_runtime.Value {
	once_Data_Either_Right__2666789111.Do(func() {
		cache_Data_Either_Right__2666789111 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2666789111(__eta_norm_0_unused_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2666789111
}

var cache_Data_Either_Right__1800783467 gopurs_runtime.Value
var once_Data_Either_Right__1800783467 sync.Once
func Get_Data_Either_Right__1800783467() gopurs_runtime.Value {
	once_Data_Either_Right__1800783467.Do(func() {
		cache_Data_Either_Right__1800783467 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1800783467(__eta_norm_0_unused_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1800783467
}

var cache_Data_Either_Right__1600967712 gopurs_runtime.Value
var once_Data_Either_Right__1600967712 sync.Once
func Get_Data_Either_Right__1600967712() gopurs_runtime.Value {
	once_Data_Either_Right__1600967712.Do(func() {
		cache_Data_Either_Right__1600967712 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1600967712(__eta_norm_0_unused_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1600967712
}

var cache_Data_Either_Right__3689755088 gopurs_runtime.Value
var once_Data_Either_Right__3689755088 sync.Once
func Get_Data_Either_Right__3689755088() gopurs_runtime.Value {
	once_Data_Either_Right__3689755088.Do(func() {
		cache_Data_Either_Right__3689755088 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3689755088(__eta_norm_0_unused_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3689755088
}

var cache_Data_Either_Right__3039858214 gopurs_runtime.Value
var once_Data_Either_Right__3039858214 sync.Once
func Get_Data_Either_Right__3039858214() gopurs_runtime.Value {
	once_Data_Either_Right__3039858214.Do(func() {
		cache_Data_Either_Right__3039858214 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3039858214(__eta_norm_0_unused_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3039858214
}

var cache_Data_Either_Right__2891986549 gopurs_runtime.Value
var once_Data_Either_Right__2891986549 sync.Once
func Get_Data_Either_Right__2891986549() gopurs_runtime.Value {
	once_Data_Either_Right__2891986549.Do(func() {
		cache_Data_Either_Right__2891986549 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2891986549(__eta_norm_0_unused_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2891986549
}

var cache_Data_Either_Right__3887843631 gopurs_runtime.Value
var once_Data_Either_Right__3887843631 sync.Once
func Get_Data_Either_Right__3887843631() gopurs_runtime.Value {
	once_Data_Either_Right__3887843631.Do(func() {
		cache_Data_Either_Right__3887843631 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3887843631(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3887843631
}

var cache_Data_Either_Right__2325716850 gopurs_runtime.Value
var once_Data_Either_Right__2325716850 sync.Once
func Get_Data_Either_Right__2325716850() gopurs_runtime.Value {
	once_Data_Either_Right__2325716850.Do(func() {
		cache_Data_Either_Right__2325716850 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2325716850(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2325716850
}

var cache_Data_Either_Right__899206647 gopurs_runtime.Value
var once_Data_Either_Right__899206647 sync.Once
func Get_Data_Either_Right__899206647() gopurs_runtime.Value {
	once_Data_Either_Right__899206647.Do(func() {
		cache_Data_Either_Right__899206647 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__899206647(func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__899206647
}

var cache_Data_Either_Right__824468343 gopurs_runtime.Value
var once_Data_Either_Right__824468343 sync.Once
func Get_Data_Either_Right__824468343() gopurs_runtime.Value {
	once_Data_Either_Right__824468343.Do(func() {
		cache_Data_Either_Right__824468343 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__824468343(func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__824468343
}

var cache_Data_Either_Right__489929074 gopurs_runtime.Value
var once_Data_Either_Right__489929074 sync.Once
func Get_Data_Either_Right__489929074() gopurs_runtime.Value {
	once_Data_Either_Right__489929074.Do(func() {
		cache_Data_Either_Right__489929074 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__489929074(gopurs_runtime.ArrayValues(__eta_norm_0_0_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__489929074
}

var cache_Data_Either_Right__2998425335 gopurs_runtime.Value
var once_Data_Either_Right__2998425335 sync.Once
func Get_Data_Either_Right__2998425335() gopurs_runtime.Value {
	once_Data_Either_Right__2998425335.Do(func() {
		cache_Data_Either_Right__2998425335 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2998425335(gopurs_runtime.ArrayValues(__eta_norm_0_0_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2998425335
}

var cache_Data_Either_Right__3299315671 gopurs_runtime.Value
var once_Data_Either_Right__3299315671 sync.Once
func Get_Data_Either_Right__3299315671() gopurs_runtime.Value {
	once_Data_Either_Right__3299315671.Do(func() {
		cache_Data_Either_Right__3299315671 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3299315671(gopurs_runtime.ArrayValues(__eta_norm_0_0_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3299315671
}

var cache_Data_Either_Right__2999060055 gopurs_runtime.Value
var once_Data_Either_Right__2999060055 sync.Once
func Get_Data_Either_Right__2999060055() gopurs_runtime.Value {
	once_Data_Either_Right__2999060055.Do(func() {
		cache_Data_Either_Right__2999060055 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2999060055(func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_572372382_883869363(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2999060055
}

var cache_Data_Either_Right__47697431 gopurs_runtime.Value
var once_Data_Either_Right__47697431 sync.Once
func Get_Data_Either_Right__47697431() gopurs_runtime.Value {
	once_Data_Either_Right__47697431.Do(func() {
		cache_Data_Either_Right__47697431 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__47697431(func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_1854430756_3448941449(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__47697431
}

var cache_Data_Either_Right__3723392023 gopurs_runtime.Value
var once_Data_Either_Right__3723392023 sync.Once
func Get_Data_Either_Right__3723392023() gopurs_runtime.Value {
	once_Data_Either_Right__3723392023.Do(func() {
		cache_Data_Either_Right__3723392023 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3723392023(gopurs_runtime.ArrayValues(__eta_norm_0_0_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3723392023
}

var cache_Data_Either_Right__2254933271 gopurs_runtime.Value
var once_Data_Either_Right__2254933271 sync.Once
func Get_Data_Either_Right__2254933271() gopurs_runtime.Value {
	once_Data_Either_Right__2254933271.Do(func() {
		cache_Data_Either_Right__2254933271 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2254933271(gopurs_runtime.ArrayValues(__eta_norm_0_0_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2254933271
}

var cache_Data_Either_Right__2623809271 gopurs_runtime.Value
var once_Data_Either_Right__2623809271 sync.Once
func Get_Data_Either_Right__2623809271() gopurs_runtime.Value {
	once_Data_Either_Right__2623809271.Do(func() {
		cache_Data_Either_Right__2623809271 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2623809271(gopurs_runtime.ArrayValues(__eta_norm_0_0_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2623809271
}

var cache_Data_Either_Right__2327565911 gopurs_runtime.Value
var once_Data_Either_Right__2327565911 sync.Once
func Get_Data_Either_Right__2327565911() gopurs_runtime.Value {
	once_Data_Either_Right__2327565911.Do(func() {
		cache_Data_Either_Right__2327565911 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2327565911(func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_2982481242_1698406903(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2327565911
}

var cache_Data_Either_Right__1311864631 gopurs_runtime.Value
var once_Data_Either_Right__1311864631 sync.Once
func Get_Data_Either_Right__1311864631() gopurs_runtime.Value {
	once_Data_Either_Right__1311864631.Do(func() {
		cache_Data_Either_Right__1311864631 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1311864631(func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_3072265762_2338568239(gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]](v)) }
					return unboxed
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1311864631
}

var cache_Data_Either_Right__832241879 gopurs_runtime.Value
var once_Data_Either_Right__832241879 sync.Once
func Get_Data_Either_Right__832241879() gopurs_runtime.Value {
	once_Data_Either_Right__832241879.Do(func() {
		cache_Data_Either_Right__832241879 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__832241879(func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v) }
					return unboxed
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__832241879
}

var cache_Data_Either_Right__3351306903 gopurs_runtime.Value
var once_Data_Either_Right__3351306903 sync.Once
func Get_Data_Either_Right__3351306903() gopurs_runtime.Value {
	once_Data_Either_Right__3351306903.Do(func() {
		cache_Data_Either_Right__3351306903 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3351306903(func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]](v) }
					return unboxed
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3351306903
}

var cache_Data_Either_Right__256601623 gopurs_runtime.Value
var once_Data_Either_Right__256601623 sync.Once
func Get_Data_Either_Right__256601623() gopurs_runtime.Value {
	once_Data_Either_Right__256601623.Do(func() {
		cache_Data_Either_Right__256601623 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__256601623(func() []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
					unboxed := make([]*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport, len(arr))
					for i, v := range arr { unboxed[i] = gopurs_runtime.CoerceToStruct[Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport](v) }
					return unboxed
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__256601623
}

var cache_Data_Either_Right__800949207 gopurs_runtime.Value
var once_Data_Either_Right__800949207 sync.Once
func Get_Data_Either_Right__800949207() gopurs_runtime.Value {
	once_Data_Either_Right__800949207.Do(func() {
		cache_Data_Either_Right__800949207 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__800949207(gopurs_runtime.UnboxIntArray(__eta_norm_0_0_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__800949207
}

var cache_Data_Either_Right__4099086615 gopurs_runtime.Value
var once_Data_Either_Right__4099086615 sync.Once
func Get_Data_Either_Right__4099086615() gopurs_runtime.Value {
	once_Data_Either_Right__4099086615.Do(func() {
		cache_Data_Either_Right__4099086615 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__4099086615(func() []struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
					unboxed := make([]struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
} {
					orig := v
					_ = orig
					clone := struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}{}
					clone.args = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "args"))
					clone.fqn = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "fqn"))
					return clone
				}() }
					return unboxed
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__4099086615
}

var cache_Data_Either_Right__2094714103 gopurs_runtime.Value
var once_Data_Either_Right__2094714103 sync.Once
func Get_Data_Either_Right__2094714103() gopurs_runtime.Value {
	once_Data_Either_Right__2094714103.Do(func() {
		cache_Data_Either_Right__2094714103 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2094714103(func() []struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
					unboxed := make([]struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
} {
					orig := v
					_ = orig
					clone := struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}{}
					clone.label = gopurs_runtime.RecordGet(orig, "label").StrVal()
					clone.typeId = gopurs_runtime.RecordGet(orig, "typeId").IntVal
					return clone
				}() }
					return unboxed
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2094714103
}

var cache_Data_Either_Right__1520236215 gopurs_runtime.Value
var once_Data_Either_Right__1520236215 sync.Once
func Get_Data_Either_Right__1520236215() gopurs_runtime.Value {
	once_Data_Either_Right__1520236215.Do(func() {
		cache_Data_Either_Right__1520236215 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1520236215(func() []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
					unboxed := make([]struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					orig := v
					_ = orig
					clone := struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}{}
					clone.fields = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "fields"))
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					return clone
				}() }
					return unboxed
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1520236215
}

var cache_Data_Either_Right__2018015287 gopurs_runtime.Value
var once_Data_Either_Right__2018015287 sync.Once
func Get_Data_Either_Right__2018015287() gopurs_runtime.Value {
	once_Data_Either_Right__2018015287.Do(func() {
		cache_Data_Either_Right__2018015287 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2018015287(gopurs_runtime.UnboxStringArray(__eta_norm_0_0_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2018015287
}

var cache_Data_Either_Right__666073490 gopurs_runtime.Value
var once_Data_Either_Right__666073490 sync.Once
func Get_Data_Either_Right__666073490() gopurs_runtime.Value {
	once_Data_Either_Right__666073490.Do(func() {
		cache_Data_Either_Right__666073490 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__666073490(gopurs_runtime.UnboxStringArray(__eta_norm_0_0_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__666073490
}

var cache_Data_Either_Right__3447098071 gopurs_runtime.Value
var once_Data_Either_Right__3447098071 sync.Once
func Get_Data_Either_Right__3447098071() gopurs_runtime.Value {
	once_Data_Either_Right__3447098071.Do(func() {
		cache_Data_Either_Right__3447098071 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3447098071((__eta_norm_0_0_box.IntVal) != (0))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3447098071
}

var cache_Data_Either_Right__1759041559 gopurs_runtime.Value
var once_Data_Either_Right__1759041559 sync.Once
func Get_Data_Either_Right__1759041559() gopurs_runtime.Value {
	once_Data_Either_Right__1759041559.Do(func() {
		cache_Data_Either_Right__1759041559 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1759041559(__eta_norm_0_0_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1759041559
}

var cache_Data_Either_Right__3960807584 gopurs_runtime.Value
var once_Data_Either_Right__3960807584 sync.Once
func Get_Data_Either_Right__3960807584() gopurs_runtime.Value {
	once_Data_Either_Right__3960807584.Do(func() {
		cache_Data_Either_Right__3960807584 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3960807584(__eta_norm_0_unused_0_box.IntVal)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3960807584
}

var cache_Data_Either_Right__1109704087 gopurs_runtime.Value
var once_Data_Either_Right__1109704087 sync.Once
func Get_Data_Either_Right__1109704087() gopurs_runtime.Value {
	once_Data_Either_Right__1109704087.Do(func() {
		cache_Data_Either_Right__1109704087 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1109704087(__eta_norm_0_0_box.IntVal)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1109704087
}

var cache_Data_Either_Right__1648516690 gopurs_runtime.Value
var once_Data_Either_Right__1648516690 sync.Once
func Get_Data_Either_Right__1648516690() gopurs_runtime.Value {
	once_Data_Either_Right__1648516690.Do(func() {
		cache_Data_Either_Right__1648516690 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__1648516690(__eta_norm_0_0_box.IntVal)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__1648516690
}

var cache_Data_Either_Right__4008473015 gopurs_runtime.Value
var once_Data_Either_Right__4008473015 sync.Once
func Get_Data_Either_Right__4008473015() gopurs_runtime.Value {
	once_Data_Either_Right__4008473015.Do(func() {
		cache_Data_Either_Right__4008473015 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__4008473015(__eta_norm_0_0_box.FloatVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__4008473015
}

var cache_Data_Either_Right__558618578 gopurs_runtime.Value
var once_Data_Either_Right__558618578 sync.Once
func Get_Data_Either_Right__558618578() gopurs_runtime.Value {
	once_Data_Either_Right__558618578.Do(func() {
		cache_Data_Either_Right__558618578 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__558618578(func() struct{
	buffers []gopurs_runtime.Value
	readagain bool
/*gopurs:record-v1:2:0062007500660066006500720073,00720065006100640061006700610069006e*/
} {
					orig := __eta_norm_0_0_box
					_ = orig
					clone := struct{
	buffers []gopurs_runtime.Value
	readagain bool
/*gopurs:record-v1:2:0062007500660066006500720073,00720065006100640061006700610069006e*/
}{}
					clone.buffers = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "buffers"))
					clone.readagain = (gopurs_runtime.RecordGet(orig, "readagain").IntVal) != (0)
					return clone
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_11, gopurs_runtime.Array(orig.buffers), gopurs_runtime.Bool(orig.readagain))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__558618578
}

var cache_Data_Either_Right__2744037207 gopurs_runtime.Value
var once_Data_Either_Right__2744037207 sync.Once
func Get_Data_Either_Right__2744037207() gopurs_runtime.Value {
	once_Data_Either_Right__2744037207.Do(func() {
		cache_Data_Either_Right__2744037207 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2744037207(func() struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} {
					orig := __eta_norm_0_0_box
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
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2744037207
}

var cache_Data_Either_Right__3500530231 gopurs_runtime.Value
var once_Data_Either_Right__3500530231 sync.Once
func Get_Data_Either_Right__3500530231() gopurs_runtime.Value {
	once_Data_Either_Right__3500530231.Do(func() {
		cache_Data_Either_Right__3500530231 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3500530231(func() struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
} {
					orig := __eta_norm_0_0_box
					_ = orig
					clone := struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}{}
					clone.bindingId = gopurs_runtime.RecordGet(orig, "bindingId").IntVal
					clone.moduleName = gopurs_runtime.RecordGet(orig, "moduleName").StrVal()
					return clone
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_1, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3500530231
}

var cache_Data_Either_Right__4275660919 gopurs_runtime.Value
var once_Data_Either_Right__4275660919 sync.Once
func Get_Data_Either_Right__4275660919() gopurs_runtime.Value {
	once_Data_Either_Right__4275660919.Do(func() {
		cache_Data_Either_Right__4275660919 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__4275660919(func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := __eta_norm_0_0_box
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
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
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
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
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_8, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__4275660919
}

var cache_Data_Either_Right__947769316 gopurs_runtime.Value
var once_Data_Either_Right__947769316 sync.Once
func Get_Data_Either_Right__947769316() gopurs_runtime.Value {
	once_Data_Either_Right__947769316.Do(func() {
		cache_Data_Either_Right__947769316 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__947769316(func() struct{
	roots gopurs_runtime.Value
	sorted *Constructor_Data_List_Types_Cons[string]
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006f00740073,0073006f0072007400650064,007500730061006700650073*/
} {
					orig := __eta_norm_0_0_box
					_ = orig
					clone := struct{
	roots gopurs_runtime.Value
	sorted *Constructor_Data_List_Types_Cons[string]
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006f00740073,0073006f0072007400650064,007500730061006700650073*/
}{}
					clone.roots = gopurs_runtime.RecordGet(orig, "roots")
					clone.sorted = Rebox_Data_Either_849153993_128126966(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sorted")))
					clone.usages = gopurs_runtime.RecordGet(orig, "usages")
					return clone
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_10, orig.roots, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_128126966_849153993(orig.sorted))}, orig.usages)
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__947769316
}

var cache_Data_Either_Right__2177188823 gopurs_runtime.Value
var once_Data_Either_Right__2177188823 sync.Once
func Get_Data_Either_Right__2177188823() gopurs_runtime.Value {
	once_Data_Either_Right__2177188823.Do(func() {
		cache_Data_Either_Right__2177188823 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__2177188823(func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := __eta_norm_0_0_box
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_Data_Either_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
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
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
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
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_9, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_8, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__2177188823
}

var cache_Data_Either_Right__4143631671 gopurs_runtime.Value
var once_Data_Either_Right__4143631671 sync.Once
func Get_Data_Either_Right__4143631671() gopurs_runtime.Value {
	once_Data_Either_Right__4143631671.Do(func() {
		cache_Data_Either_Right__4143631671 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__4143631671(__eta_norm_0_0_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__4143631671
}

var cache_Data_Either_Right__65422802 gopurs_runtime.Value
var once_Data_Either_Right__65422802 sync.Once
func Get_Data_Either_Right__65422802() gopurs_runtime.Value {
	once_Data_Either_Right__65422802.Do(func() {
		cache_Data_Either_Right__65422802 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__65422802(__eta_norm_0_0_box.StrVal())
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__65422802
}

var cache_Data_Either_Right__3870859976 gopurs_runtime.Value
var once_Data_Either_Right__3870859976 sync.Once
func Get_Data_Either_Right__3870859976() gopurs_runtime.Value {
	once_Data_Either_Right__3870859976.Do(func() {
		cache_Data_Either_Right__3870859976 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__3870859976(__eta_norm_0_unused_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__3870859976
}

var cache_Data_Either_Right__112808109 gopurs_runtime.Value
var once_Data_Either_Right__112808109 sync.Once
func Get_Data_Either_Right__112808109() gopurs_runtime.Value {
	once_Data_Either_Right__112808109.Do(func() {
		cache_Data_Either_Right__112808109 = gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__112808109(__eta_norm_0_unused_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__112808109
}

var cache_Data_Either_Right__615617778 gopurs_runtime.Value
var once_Data_Either_Right__615617778 sync.Once
func Get_Data_Either_Right__615617778() gopurs_runtime.Value {
	once_Data_Either_Right__615617778.Do(func() {
		cache_Data_Either_Right__615617778 = gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_Right__615617778(__eta_norm_0_0_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_Right__615617778
}

var cache_Data_Either_showEither gopurs_runtime.Value
var once_Data_Either_showEither sync.Once
func Get_Data_Either_showEither() gopurs_runtime.Value {
	once_Data_Either_showEither.Do(func() {
		cache_Data_Either_showEither = gopurs_runtime.Func2(func(dictShow_0_box gopurs_runtime.Value, dictShow1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_showEither(dictShow_0_box, dictShow1_1_box)
})
	})
	return cache_Data_Either_showEither
}

var cache_Data_Either_note_prime_ gopurs_runtime.Value
var once_Data_Either_note_prime_ sync.Once
func Get_Data_Either_note_prime_() gopurs_runtime.Value {
	once_Data_Either_note_prime_.Do(func() {
		cache_Data_Either_note_prime_ = gopurs_runtime.Func(func(f_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_note_prime_(f_0_box)
})
	})
	return cache_Data_Either_note_prime_
}

var cache_Data_Either_note gopurs_runtime.Value
var once_Data_Either_note sync.Once
func Get_Data_Either_note() gopurs_runtime.Value {
	once_Data_Either_note.Do(func() {
		cache_Data_Either_note = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_note(a_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v2_1_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_note
}

var cache_Data_Either_note__31668488 gopurs_runtime.Value
var once_Data_Either_note__31668488 sync.Once
func Get_Data_Either_note__31668488() gopurs_runtime.Value {
	once_Data_Either_note__31668488.Do(func() {
		cache_Data_Either_note__31668488 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_note__31668488(a_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_1_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_note__31668488
}

var cache_Data_Either_note__3211399674 gopurs_runtime.Value
var once_Data_Either_note__3211399674 sync.Once
func Get_Data_Either_note__3211399674() gopurs_runtime.Value {
	once_Data_Either_note__3211399674.Do(func() {
		cache_Data_Either_note__3211399674 = gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_note__3211399674(a_0_box)
})
	})
	return cache_Data_Either_note__3211399674
}

var cache_Data_Either_note__2774119816 gopurs_runtime.Value
var once_Data_Either_note__2774119816 sync.Once
func Get_Data_Either_note__2774119816() gopurs_runtime.Value {
	once_Data_Either_note__2774119816.Do(func() {
		cache_Data_Either_note__2774119816 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_note__2774119816(a_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_1_box))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_note__2774119816
}

var cache_Data_Either_note__2066121466 gopurs_runtime.Value
var once_Data_Either_note__2066121466 sync.Once
func Get_Data_Either_note__2066121466() gopurs_runtime.Value {
	once_Data_Either_note__2066121466.Do(func() {
		cache_Data_Either_note__2066121466 = gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_note__2066121466(a_0_box)
})
	})
	return cache_Data_Either_note__2066121466
}

var cache_Data_Either_note__3767567688 gopurs_runtime.Value
var once_Data_Either_note__3767567688 sync.Once
func Get_Data_Either_note__3767567688() gopurs_runtime.Value {
	once_Data_Either_note__3767567688.Do(func() {
		cache_Data_Either_note__3767567688 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_note__3767567688(a_0_box, Rebox_Data_Either_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_1_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_note__3767567688
}

var cache_Data_Either_note__271183866 gopurs_runtime.Value
var once_Data_Either_note__271183866 sync.Once
func Get_Data_Either_note__271183866() gopurs_runtime.Value {
	once_Data_Either_note__271183866.Do(func() {
		cache_Data_Either_note__271183866 = gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_note__271183866(a_0_box)
})
	})
	return cache_Data_Either_note__271183866
}

var cache_Data_Either_note__668048584 gopurs_runtime.Value
var once_Data_Either_note__668048584 sync.Once
func Get_Data_Either_note__668048584() gopurs_runtime.Value {
	once_Data_Either_note__668048584.Do(func() {
		cache_Data_Either_note__668048584 = gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_note__668048584(a_0_box, Rebox_Data_Either_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](__eta_norm_0_1_box)))
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_note__668048584
}

var cache_Data_Either_note__2268946106 gopurs_runtime.Value
var once_Data_Either_note__2268946106 sync.Once
func Get_Data_Either_note__2268946106() gopurs_runtime.Value {
	once_Data_Either_note__2268946106.Do(func() {
		cache_Data_Either_note__2268946106 = gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_note__2268946106(a_0_box)
})
	})
	return cache_Data_Either_note__2268946106
}

var cache_Data_Either_note__67430010 gopurs_runtime.Value
var once_Data_Either_note__67430010 sync.Once
func Get_Data_Either_note__67430010() gopurs_runtime.Value {
	once_Data_Either_note__67430010.Do(func() {
		cache_Data_Either_note__67430010 = gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_note__67430010(a_0_box)
})
	})
	return cache_Data_Either_note__67430010
}

var cache_Data_Either_note__357786010 gopurs_runtime.Value
var once_Data_Either_note__357786010 sync.Once
func Get_Data_Either_note__357786010() gopurs_runtime.Value {
	once_Data_Either_note__357786010.Do(func() {
		cache_Data_Either_note__357786010 = gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_note__357786010(a_0_box)
})
	})
	return cache_Data_Either_note__357786010
}

var cache_Data_Either_genericEither gopurs_runtime.Value
var once_Data_Either_genericEither sync.Once
func Get_Data_Either_genericEither() gopurs_runtime.Value {
	once_Data_Either_genericEither.Do(func() {
		cache_Data_Either_genericEither = gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 3711209382) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0}))}
goto end_branch_0
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 2465973597) {
__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0}))}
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
var __t1 gopurs_runtime.Value
{
if (x_0.Type == 9 && x_0.IntVal == 3478632216) {
__t1 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_1
} else {

}
}
{
if (x_0.Type == 9 && x_0.IntVal == 492034566) {
__t1 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
})}))}
	})
	return cache_Data_Either_genericEither
}

var cache_Data_Either_functorEither gopurs_runtime.Value
var once_Data_Either_functorEither sync.Once
func Get_Data_Either_functorEither() gopurs_runtime.Value {
	once_Data_Either_functorEither.Do(func() {
		cache_Data_Either_functorEither = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (m_1.Type == 9 && m_1.IntVal == 3711209382) {
__t0 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_0
} else {

}
}
{
if (m_1.Type == 9 && m_1.IntVal == 2465973597) {
__t0 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply(f_0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V0), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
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
	return cache_Data_Either_functorEither
}

var cache_Data_Either_go__map gopurs_runtime.Value
var once_Data_Either_go__map sync.Once
func Get_Data_Either_go__map() gopurs_runtime.Value {
	once_Data_Either_go__map.Do(func() {
		cache_Data_Either_go__map = gopurs_runtime.RecordGet(Get_Data_Either_functorEither(), "map")
	})
	return cache_Data_Either_go__map
}

var cache_Data_Either_map1 gopurs_runtime.Value
var once_Data_Either_map1 sync.Once
func Get_Data_Either_map1() gopurs_runtime.Value {
	once_Data_Either_map1.Do(func() {
		cache_Data_Either_map1 = gopurs_runtime.RecordGet(Get_Data_Either_functorEither(), "map")
	})
	return cache_Data_Either_map1
}

var cache_Data_Either_invariantEither gopurs_runtime.Value
var once_Data_Either_invariantEither sync.Once
func Get_Data_Either_invariantEither() gopurs_runtime.Value {
	once_Data_Either_invariantEither.Do(func() {
		cache_Data_Either_invariantEither = gopurs_runtime.Value{Type: 9, IntVal: 2396985522, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Invariant_Invariant[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Data_Functor_Invariant_imapF(), Get_Data_Either_functorEither())}))}
	})
	return cache_Data_Either_invariantEither
}

var cache_Data_Either_fromRight_prime_ gopurs_runtime.Value
var once_Data_Either_fromRight_prime_ sync.Once
func Get_Data_Either_fromRight_prime_() gopurs_runtime.Value {
	once_Data_Either_fromRight_prime_.Do(func() {
		cache_Data_Either_fromRight_prime_ = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_fromRight_prime_(v_0_box, v1_1_box)
})
	})
	return cache_Data_Either_fromRight_prime_
}

var cache_Data_Either_fromRight gopurs_runtime.Value
var once_Data_Either_fromRight sync.Once
func Get_Data_Either_fromRight() gopurs_runtime.Value {
	once_Data_Either_fromRight.Do(func() {
		cache_Data_Either_fromRight = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_fromRight(v_0_box, v1_1_box)
})
	})
	return cache_Data_Either_fromRight
}

var cache_Data_Either_fromLeft_prime_ gopurs_runtime.Value
var once_Data_Either_fromLeft_prime_ sync.Once
func Get_Data_Either_fromLeft_prime_() gopurs_runtime.Value {
	once_Data_Either_fromLeft_prime_.Do(func() {
		cache_Data_Either_fromLeft_prime_ = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_fromLeft_prime_(v_0_box, v1_1_box)
})
	})
	return cache_Data_Either_fromLeft_prime_
}

var cache_Data_Either_fromLeft gopurs_runtime.Value
var once_Data_Either_fromLeft sync.Once
func Get_Data_Either_fromLeft() gopurs_runtime.Value {
	once_Data_Either_fromLeft.Do(func() {
		cache_Data_Either_fromLeft = gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_fromLeft(v_0_box, v1_1_box)
})
	})
	return cache_Data_Either_fromLeft
}

var cache_Data_Either_extendEither gopurs_runtime.Value
var once_Data_Either_extendEither sync.Once
func Get_Data_Either_extendEither() gopurs_runtime.Value {
	once_Data_Either_extendEither.Do(func() {
		cache_Data_Either_extendEither = gopurs_runtime.Value{Type: 9, IntVal: 3028639021, UnsafePtr: unsafe.Pointer((&Constructor_Control_Extend_Extend[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Either_functorEither()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Either_functorEither()
}), gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v1_1.Type == 9 && v1_1.IntVal == 3711209382) {
__t0 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_1.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_0
} else {

}
}
__t0 = Call_Data_Either___gopurs_cold_branch_0(v1_1, v_0)
end_branch_0:
return __t0
})}))}
	})
	return cache_Data_Either_extendEither
}

var cache_Data_Either_eqEither gopurs_runtime.Value
var once_Data_Either_eqEither sync.Once
func Get_Data_Either_eqEither() gopurs_runtime.Value {
	once_Data_Either_eqEither.Do(func() {
		cache_Data_Either_eqEither = gopurs_runtime.Func2(func(dictEq_0_box gopurs_runtime.Value, dictEq1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_eqEither(dictEq_0_box, dictEq1_1_box)
})
	})
	return cache_Data_Either_eqEither
}

var cache_Data_Either_ordEither gopurs_runtime.Value
var once_Data_Either_ordEither sync.Once
func Get_Data_Either_ordEither() gopurs_runtime.Value {
	once_Data_Either_ordEither.Do(func() {
		cache_Data_Either_ordEither = gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_ordEither(dictOrd_0_box)
})
	})
	return cache_Data_Either_ordEither
}

var cache_Data_Either_eq1Either gopurs_runtime.Value
var once_Data_Either_eq1Either sync.Once
func Get_Data_Either_eq1Either() gopurs_runtime.Value {
	once_Data_Either_eq1Either.Do(func() {
		cache_Data_Either_eq1Either = gopurs_runtime.Func(func(dictEq_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_eq1Either(dictEq_0_box)
})
	})
	return cache_Data_Either_eq1Either
}

var cache_Data_Either_ord1Either gopurs_runtime.Value
var once_Data_Either_ord1Either sync.Once
func Get_Data_Either_ord1Either() gopurs_runtime.Value {
	once_Data_Either_ord1Either.Do(func() {
		cache_Data_Either_ord1Either = gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_ord1Either(dictOrd_0_box)
})
	})
	return cache_Data_Either_ord1Either
}

var cache_Data_Either_either gopurs_runtime.Value
var once_Data_Either_either sync.Once
func Get_Data_Either_either() gopurs_runtime.Value {
	once_Data_Either_either.Do(func() {
		cache_Data_Either_either = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_either(v_0_box, v1_1_box, v2_2_box)
})
	})
	return cache_Data_Either_either
}

var cache_Data_Either_either__931018797 gopurs_runtime.Value
var once_Data_Either_either__931018797 sync.Once
func Get_Data_Either_either__931018797() gopurs_runtime.Value {
	once_Data_Either_either__931018797.Do(func() {
		cache_Data_Either_either__931018797 = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_either__931018797(v_0_box, v1_1_box, v2_2_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_either__931018797
}

var cache_Data_Either_either__878214054 gopurs_runtime.Value
var once_Data_Either_either__878214054 sync.Once
func Get_Data_Either_either__878214054() gopurs_runtime.Value {
	once_Data_Either_either__878214054.Do(func() {
		cache_Data_Either_either__878214054 = gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_either__878214054(v_0_box, v1_1_box, v2_2_box)
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
	})
	return cache_Data_Either_either__878214054
}

var cache_Data_Either_either__3820936092 gopurs_runtime.Value
var once_Data_Either_either__3820936092 sync.Once
func Get_Data_Either_either__3820936092() gopurs_runtime.Value {
	once_Data_Either_either__3820936092.Do(func() {
		cache_Data_Either_either__3820936092 = gopurs_runtime.Func3(func(v_unused_0_box gopurs_runtime.Value, v1_unused_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_either__3820936092(v_unused_0_box, v1_unused_1_box, v2_2_box)
})
	})
	return cache_Data_Either_either__3820936092
}

var cache_Data_Either_hush gopurs_runtime.Value
var once_Data_Either_hush sync.Once
func Get_Data_Either_hush() gopurs_runtime.Value {
	once_Data_Either_hush.Do(func() {
		cache_Data_Either_hush = gopurs_runtime.Func(func(v2_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_hush(v2_0_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Either_hush
}

var cache_Data_Either_isLeft gopurs_runtime.Value
var once_Data_Either_isLeft sync.Once
func Get_Data_Either_isLeft() gopurs_runtime.Value {
	once_Data_Either_isLeft.Do(func() {
		cache_Data_Either_isLeft = gopurs_runtime.Func(func(v2_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Either_isLeft(v2_0_box))
})
	})
	return cache_Data_Either_isLeft
}

var cache_Data_Either_isRight gopurs_runtime.Value
var once_Data_Either_isRight sync.Once
func Get_Data_Either_isRight() gopurs_runtime.Value {
	once_Data_Either_isRight.Do(func() {
		cache_Data_Either_isRight = gopurs_runtime.Func(func(v2_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Bool(Call_Data_Either_isRight(v2_0_box))
})
	})
	return cache_Data_Either_isRight
}

var cache_Data_Either_choose gopurs_runtime.Value
var once_Data_Either_choose sync.Once
func Get_Data_Either_choose() gopurs_runtime.Value {
	once_Data_Either_choose.Do(func() {
		cache_Data_Either_choose = gopurs_runtime.Func(func(dictAlt_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_choose(gopurs_runtime.CoerceToStruct[Constructor_Control_Alt_Alt[gopurs_runtime.Value]](dictAlt_0_box))
})
	})
	return cache_Data_Either_choose
}

var cache_Data_Either_boundedEither gopurs_runtime.Value
var once_Data_Either_boundedEither sync.Once
func Get_Data_Either_boundedEither() gopurs_runtime.Value {
	once_Data_Either_boundedEither.Do(func() {
		cache_Data_Either_boundedEither = gopurs_runtime.Func(func(dictBounded_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_boundedEither(dictBounded_0_box)
})
	})
	return cache_Data_Either_boundedEither
}

var cache_Data_Either_blush gopurs_runtime.Value
var once_Data_Either_blush sync.Once
func Get_Data_Either_blush() gopurs_runtime.Value {
	once_Data_Either_blush.Do(func() {
		cache_Data_Either_blush = gopurs_runtime.Func(func(v2_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := Call_Data_Either_blush(v2_0_box)
				if _v.V1 {
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}()
})
	})
	return cache_Data_Either_blush
}

var cache_Data_Either_applyEither gopurs_runtime.Value
var once_Data_Either_applyEither sync.Once
func Get_Data_Either_applyEither() gopurs_runtime.Value {
	once_Data_Either_applyEither.Do(func() {
		cache_Data_Either_applyEither = gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Either_functorEither()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Either_functorEither()
}), gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t1 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 3711209382) {
__t1 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_1
} else {

}
}
{
if (v_0.Type == 9 && v_0.IntVal == 2465973597) {
var __t0 gopurs_runtime.Value
{
if (v1_1.Type == 9 && v1_1.IntVal == 3711209382) {
__t0 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_1.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_0
} else {

}
}
{
if (v1_1.Type == 9 && v1_1.IntVal == 2465973597) {
__t0 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_1.UnsafePtr).V0), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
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
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
return __t1
})}))}
	})
	return cache_Data_Either_applyEither
}

var cache_Data_Either_apply gopurs_runtime.Value
var once_Data_Either_apply sync.Once
func Get_Data_Either_apply() gopurs_runtime.Value {
	once_Data_Either_apply.Do(func() {
		cache_Data_Either_apply = gopurs_runtime.RecordGet(Get_Data_Either_applyEither(), "apply")
	})
	return cache_Data_Either_apply
}

var cache_Data_Either_bindEither gopurs_runtime.Value
var once_Data_Either_bindEither sync.Once
func Get_Data_Either_bindEither() gopurs_runtime.Value {
	once_Data_Either_bindEither.Do(func() {
		cache_Data_Either_bindEither = gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Either_applyEither()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Either_applyEither()
}), gopurs_runtime.Func(func(v2_0 gopurs_runtime.Value) gopurs_runtime.Value {
var __t2 gopurs_runtime.Value
{
if (v2_0.Type == 9 && v2_0.IntVal == 3711209382) {
// TAST (Let): __local_var_1_0 shape=Other bindingType=(TypeVar e$scope161)
__local_var_1_0 := (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_0.UnsafePtr).V0
_ = __local_var_1_0
__t2 = gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__local_var_1_0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
})
goto end_branch_2
} else {

}
}
{
if (v2_0.Type == 9 && v2_0.IntVal == 2465973597) {
// TAST (Let): __local_var_1_1 shape=Other bindingType=(TypeVar b$scope119)
__local_var_1_1 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_0.UnsafePtr).V0
_ = __local_var_1_1
__t2 = gopurs_runtime.Func(func(f_2 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply(f_2, __local_var_1_1)
})
goto end_branch_2
} else {

}
}
{
__t2 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
})}))}
	})
	return cache_Data_Either_bindEither
}

var cache_Data_Either_semigroupEither gopurs_runtime.Value
var once_Data_Either_semigroupEither sync.Once
func Get_Data_Either_semigroupEither() gopurs_runtime.Value {
	once_Data_Either_semigroupEither.Do(func() {
		cache_Data_Either_semigroupEither = gopurs_runtime.Func(func(dictSemigroup_0_box gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Either_semigroupEither(dictSemigroup_0_box)
})
	})
	return cache_Data_Either_semigroupEither
}

var cache_Data_Either_applicativeEither gopurs_runtime.Value
var once_Data_Either_applicativeEither sync.Once
func Get_Data_Either_applicativeEither() gopurs_runtime.Value {
	once_Data_Either_applicativeEither.Do(func() {
		cache_Data_Either_applicativeEither = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Either_applyEither()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Either_applyEither()
}), Get_Data_Either_Right()}))}
	})
	return cache_Data_Either_applicativeEither
}

var cache_Data_Either_monadEither gopurs_runtime.Value
var once_Data_Either_monadEither sync.Once
func Get_Data_Either_monadEither() gopurs_runtime.Value {
	once_Data_Either_monadEither.Do(func() {
		cache_Data_Either_monadEither = gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Monad[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Either_applicativeEither()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Either_applicativeEither()
}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Either_bindEither()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Either_bindEither()
})}))}
	})
	return cache_Data_Either_monadEither
}

var cache_Data_Either_altEither gopurs_runtime.Value
var once_Data_Either_altEither sync.Once
func Get_Data_Either_altEither() gopurs_runtime.Value {
	once_Data_Either_altEither.Do(func() {
		cache_Data_Either_altEither = gopurs_runtime.Value{Type: 9, IntVal: 4060500237, UnsafePtr: unsafe.Pointer((&Constructor_Control_Alt_Alt[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
return Get_Data_Either_functorEither()
}), func(_dollar___unused_0 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return Get_Data_Either_functorEither()
}), gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_0.Type == 9 && v_0.IntVal == 3711209382) {
__t0 = v1_1
goto end_branch_0
} else {

}
}
{
__t0 = v_0
}
end_branch_0:
return __t0
})}))}
	})
	return cache_Data_Either_altEither
}

type Constructor_Data_Either_Left[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
}


type Constructor_Data_Either_Right[T_a any, T_b any] struct {
	Rc uint32
	V0 T_b
}


func Call_Data_Either_Left__2610938387(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2610938387:
for {
if false { continue Left__2610938387 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__57764919(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__57764919:
for {
if false { continue Left__57764919 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__835936893(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__835936893:
for {
if false { continue Left__835936893 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2441384151(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2441384151:
for {
if false { continue Left__2441384151 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2735565483(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2735565483:
for {
if false { continue Left__2735565483 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2973507556(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2973507556:
for {
if false { continue Left__2973507556 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__4276834835(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__4276834835:
for {
if false { continue Left__4276834835 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1500800534(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1500800534:
for {
if false { continue Left__1500800534 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2655074305(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2655074305:
for {
if false { continue Left__2655074305 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__998870710(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__998870710:
for {
if false { continue Left__998870710 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3137217158(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3137217158:
for {
if false { continue Left__3137217158 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2051494354(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2051494354:
for {
if false { continue Left__2051494354 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2801852354(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2801852354:
for {
if false { continue Left__2801852354 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2146333264(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2146333264:
for {
if false { continue Left__2146333264 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3207906823(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3207906823:
for {
if false { continue Left__3207906823 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2898629062(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2898629062:
for {
if false { continue Left__2898629062 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__378579399(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__378579399:
for {
if false { continue Left__378579399 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__4153321788(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__4153321788:
for {
if false { continue Left__4153321788 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1174268907(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1174268907:
for {
if false { continue Left__1174268907 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3146603452(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3146603452:
for {
if false { continue Left__3146603452 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1032548395(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1032548395:
for {
if false { continue Left__1032548395 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2348436817(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2348436817:
for {
if false { continue Left__2348436817 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3406396600(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3406396600:
for {
if false { continue Left__3406396600 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1151354203(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1151354203:
for {
if false { continue Left__1151354203 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3977772524(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3977772524:
for {
if false { continue Left__3977772524 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2498954965(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2498954965:
for {
if false { continue Left__2498954965 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3754304239(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3754304239:
for {
if false { continue Left__3754304239 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1038891863(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1038891863:
for {
if false { continue Left__1038891863 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__4273920711(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__4273920711:
for {
if false { continue Left__4273920711 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__47265966(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__47265966:
for {
if false { continue Left__47265966 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2689094038(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2689094038:
for {
if false { continue Left__2689094038 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__866623921(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__866623921:
for {
if false { continue Left__866623921 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__276511992(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__276511992:
for {
if false { continue Left__276511992 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__720332399(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__720332399:
for {
if false { continue Left__720332399 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1870012571(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1870012571:
for {
if false { continue Left__1870012571 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3953938069(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3953938069:
for {
if false { continue Left__3953938069 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__621665409(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__621665409:
for {
if false { continue Left__621665409 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1156309313(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1156309313:
for {
if false { continue Left__1156309313 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3297607917(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3297607917:
for {
if false { continue Left__3297607917 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3922876026(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3922876026:
for {
if false { continue Left__3922876026 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__956163117(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__956163117:
for {
if false { continue Left__956163117 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2007306711(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2007306711:
for {
if false { continue Left__2007306711 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__216361342(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__216361342:
for {
if false { continue Left__216361342 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__4075934890(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__4075934890:
for {
if false { continue Left__4075934890 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2296428883(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2296428883:
for {
if false { continue Left__2296428883 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__849397225(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__849397225:
for {
if false { continue Left__849397225 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3358774993(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3358774993:
for {
if false { continue Left__3358774993 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__964832695(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__964832695:
for {
if false { continue Left__964832695 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3631139262(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3631139262:
for {
if false { continue Left__3631139262 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__255003454(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__255003454:
for {
if false { continue Left__255003454 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2123879162(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2123879162:
for {
if false { continue Left__2123879162 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__136064849(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__136064849:
for {
if false { continue Left__136064849 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__802380488(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__802380488:
for {
if false { continue Left__802380488 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__4051294533(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__4051294533:
for {
if false { continue Left__4051294533 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1107514589(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1107514589:
for {
if false { continue Left__1107514589 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__352992325(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__352992325:
for {
if false { continue Left__352992325 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__139445714(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__139445714:
for {
if false { continue Left__139445714 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__593644535(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__593644535:
for {
if false { continue Left__593644535 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1954447232(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1954447232:
for {
if false { continue Left__1954447232 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1527740476(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1527740476:
for {
if false { continue Left__1527740476 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1641886679(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1641886679:
for {
if false { continue Left__1641886679 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1051279815(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1051279815:
for {
if false { continue Left__1051279815 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1438629299(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}; V2 bool} {
Left__1438629299:
for {
if false { continue Left__1438629299 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}; V2 bool}{__eta_norm_0_0, struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}{}, false}
}
}

func Call_Data_Either_Left__4156379555(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}; V2 bool} {
Left__4156379555:
for {
if false { continue Left__4156379555 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}; V2 bool}{__eta_norm_0_0, struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}{}, false}
}
}

func Call_Data_Either_Left__2912811707(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	head gopurs_runtime.Value
	tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V2 bool} {
Left__2912811707:
for {
if false { continue Left__2912811707 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	head gopurs_runtime.Value
	tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V2 bool}{__eta_norm_0_0, struct{
	head gopurs_runtime.Value
	tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, false}
}
}

func Call_Data_Either_Left__1871912552(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V2 bool} {
Left__1871912552:
for {
if false { continue Left__1871912552 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V2 bool}{__eta_norm_0_0, struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, false}
}
}

func Call_Data_Either_Left__1434515246(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V2 bool} {
Left__1434515246:
for {
if false { continue Left__1434515246 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V2 bool}{__eta_norm_0_0, struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}{}, false}
}
}

func Call_Data_Either_Left__950020353(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}; V2 bool} {
Left__950020353:
for {
if false { continue Left__950020353 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}; V2 bool}{__eta_norm_0_0, struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}{}, false}
}
}

func Call_Data_Either_Left__1458053979(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}; V2 bool} {
Left__1458053979:
for {
if false { continue Left__1458053979 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}; V2 bool}{__eta_norm_0_0, struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}{}, false}
}
}

func Call_Data_Either_Left__3700456243(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}; V2 bool} {
Left__3700456243:
for {
if false { continue Left__3700456243 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}; V2 bool}{__eta_norm_0_0, struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}{}, false}
}
}

func Call_Data_Either_Left__3728872131(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}; V2 bool} {
Left__3728872131:
for {
if false { continue Left__3728872131 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}; V2 bool}{__eta_norm_0_0, struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}{}, false}
}
}

func Call_Data_Either_Left__3075632148(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}; V2 bool} {
Left__3075632148:
for {
if false { continue Left__3075632148 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}; V2 bool}{__eta_norm_0_0, struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}{}, false}
}
}

func Call_Data_Either_Left__2627083137(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}; V2 bool} {
Left__2627083137:
for {
if false { continue Left__2627083137 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}; V2 bool}{__eta_norm_0_0, struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}{}, false}
}
}

func Call_Data_Either_Left__2307778906(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}; V2 bool} {
Left__2307778906:
for {
if false { continue Left__2307778906 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}; V2 bool}{__eta_norm_0_0, struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}, false}
}
}

func Call_Data_Either_Left__3194200049(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3194200049:
for {
if false { continue Left__3194200049 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2885441339(__eta_norm_0_0_loop *Constructor_Data_List_Types_Cons[string]) struct{V0 gopurs_runtime.Value; V1 struct{
	roots gopurs_runtime.Value
	sorted *Constructor_Data_List_Types_Cons[string]
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006f00740073,0073006f0072007400650064,007500730061006700650073*/
}; V2 bool} {
Left__2885441339:
for {
if false { continue Left__2885441339 }
var __eta_norm_0_0 *Constructor_Data_List_Types_Cons[string] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	roots gopurs_runtime.Value
	sorted *Constructor_Data_List_Types_Cons[string]
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006f00740073,0073006f0072007400650064,007500730061006700650073*/
}; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_128126966_849153993(__eta_norm_0_0))}, struct{
	roots gopurs_runtime.Value
	sorted *Constructor_Data_List_Types_Cons[string]
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006f00740073,0073006f0072007400650064,007500730061006700650073*/
}{}, false}
}
}

func Call_Data_Either_Left__4151004176(__eta_norm_0_0_loop *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__4151004176:
for {
if false { continue Left__4151004176 }
var __eta_norm_0_0 *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_3123684004_1293498952(__eta_norm_0_0))}, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1156215850(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1156215850:
for {
if false { continue Left__1156215850 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__600700170(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__600700170:
for {
if false { continue Left__600700170 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__169169472(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__169169472:
for {
if false { continue Left__169169472 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3420637932(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3420637932:
for {
if false { continue Left__3420637932 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__505789047(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__505789047:
for {
if false { continue Left__505789047 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3641518423(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__3641518423:
for {
if false { continue Left__3641518423 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2132796443(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 struct{
	buffers []gopurs_runtime.Value
	readagain bool
/*gopurs:record-v1:2:0062007500660066006500720073,00720065006100640061006700610069006e*/
}; V2 bool} {
Left__2132796443:
for {
if false { continue Left__2132796443 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	buffers []gopurs_runtime.Value
	readagain bool
/*gopurs:record-v1:2:0062007500660066006500720073,00720065006100640061006700610069006e*/
}; V2 bool}{__eta_norm_0_0, struct{
	buffers []gopurs_runtime.Value
	readagain bool
/*gopurs:record-v1:2:0062007500660066006500720073,00720065006100640061006700610069006e*/
}{}, false}
}
}

func Call_Data_Either_Left__2664056945(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2664056945:
for {
if false { continue Left__2664056945 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__4204059810(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__4204059810:
for {
if false { continue Left__4204059810 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__2115230823(__eta_norm_0_0_loop *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__2115230823:
for {
if false { continue Left__2115230823 }
var __eta_norm_0_0 *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{Type: 9, IntVal: 2183844549, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_4010071022_1566812721(__eta_norm_0_0))}, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__1931861404(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Left__1931861404:
for {
if false { continue Left__1931861404 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__504470897(__eta_norm_0_0_loop struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}) struct{V0 struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}; V1 gopurs_runtime.Value; V2 bool} {
Left__504470897:
for {
if false { continue Left__504470897 }
var __eta_norm_0_0 struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 struct{
	classDecls []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}
	comments []gopurs_runtime.Value
	dataDecls []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}
	decls []gopurs_runtime.Value
	exports []string
	foreign gopurs_runtime.Value
	imports []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]
	name string
	path string
	reExports []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
/*gopurs:record-v1:11:0063006c006100730073004400650063006c0073,0063006f006d006d0065006e00740073,0064006100740061004400650063006c0073,006400650063006c0073,006500780070006f007200740073,0066006f0072006500690067006e,0069006d0070006f007200740073,006e0061006d0065,0070006100740068,00720065004500780070006f007200740073,007300700061006e*/
}; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Left__3367228585(__eta_norm_0_0_loop struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}) struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool} {
Left__3367228585:
for {
if false { continue Left__3367228585 }
var __eta_norm_0_0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool}{__eta_norm_0_0, gopurs_runtime.Value{}, false}
}
}

func Call_Data_Either_Right__1986130775(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1986130775:
for {
if false { continue Right__1986130775 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__1772845656(__eta_norm_0_unused_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1772845656:
for {
if false { continue Right__1772845656 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, Get_Data_Argonaut_JCursor_JCursorTop(), true}
}
}

func Call_Data_Either_Right__1001643778(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1001643778:
for {
if false { continue Right__1001643778 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__2379519255(__eta_norm_0_0_loop *Constructor_Data_Maybe_Just[*Constructor_Data_Maybe_Just[int64]]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2379519255:
for {
if false { continue Right__2379519255 }
var __eta_norm_0_0 *Constructor_Data_Maybe_Just[*Constructor_Data_Maybe_Just[int64]] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_4132485854_3094389156(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__2212167799(__eta_norm_0_0_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2212167799:
for {
if false { continue Right__2212167799 }
var __eta_norm_0_0 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__eta_norm_0_0)}, true}
}
}

func Call_Data_Either_Right__2190310039(__eta_norm_0_0_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2190310039:
for {
if false { continue Right__2190310039 }
var __eta_norm_0_0 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(__eta_norm_0_0)}, true}
}
}

func Call_Data_Either_Right__740597527(__eta_norm_0_0_loop *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__740597527:
for {
if false { continue Right__740597527 }
var __eta_norm_0_0 *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_2807397954_3094389156(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__3149466391(__eta_norm_0_0_loop *Constructor_Data_Maybe_Just[[]struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3149466391:
for {
if false { continue Right__3149466391 }
var __eta_norm_0_0 *Constructor_Data_Maybe_Just[[]struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_3558951502_3094389156(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__2720185271(__eta_norm_0_0_loop *Constructor_Data_Maybe_Just[[]struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2720185271:
for {
if false { continue Right__2720185271 }
var __eta_norm_0_0 *Constructor_Data_Maybe_Just[[]struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_243371089_3094389156(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__4108650327(__eta_norm_0_0_loop *Constructor_Data_Maybe_Just[[]string]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__4108650327:
for {
if false { continue Right__4108650327 }
var __eta_norm_0_0 *Constructor_Data_Maybe_Just[[]string] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1731162461_3094389156(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__2905661751(__eta_norm_0_0_loop *Constructor_Data_Maybe_Just[bool]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2905661751:
for {
if false { continue Right__2905661751 }
var __eta_norm_0_0 *Constructor_Data_Maybe_Just[bool] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1044698560_3094389156(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__2088401879(__eta_norm_0_0_loop *Constructor_Data_Maybe_Just[int64]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2088401879:
for {
if false { continue Right__2088401879 }
var __eta_norm_0_0 *Constructor_Data_Maybe_Just[int64] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1170268447_3094389156(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__3478136919(__eta_norm_0_0_loop *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3478136919:
for {
if false { continue Right__3478136919 }
var __eta_norm_0_0 *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_4260533713_3094389156(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__1952212823(__eta_norm_0_0_loop *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1952212823:
for {
if false { continue Right__1952212823 }
var __eta_norm_0_0 *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_154567808_3094389156(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__1114939095(__eta_norm_0_0_loop *Constructor_Data_Maybe_Just[string]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1114939095:
for {
if false { continue Right__1114939095 }
var __eta_norm_0_0 *Constructor_Data_Maybe_Just[string] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_742090555_3094389156(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__647072887(__eta_norm_0_0_loop *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__647072887:
for {
if false { continue Right__647072887 }
var __eta_norm_0_0 *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_797369175_138441832(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__3586150963(__eta_norm_0_0_loop *Constructor_Data_Tuple_Tuple[struct{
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
}, []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}]) struct{V0 struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}; V1 gopurs_runtime.Value; V2 bool} {
Right__3586150963:
for {
if false { continue Right__3586150963 }
var __eta_norm_0_0 *Constructor_Data_Tuple_Tuple[struct{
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
}, []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 struct{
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
}{}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_4231783046_138441832(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__880301943(__eta_norm_0_0_loop *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__880301943:
for {
if false { continue Right__880301943 }
var __eta_norm_0_0 *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_3103076375_138441832(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__191982834(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__191982834:
for {
if false { continue Right__191982834 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__3595055282(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3595055282:
for {
if false { continue Right__3595055282 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__3343680146(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3343680146:
for {
if false { continue Right__3343680146 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__3694760087(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3694760087:
for {
if false { continue Right__3694760087 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__1348505047(__eta_norm_0_0_loop uint32) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1348505047:
for {
if false { continue Right__1348505047 }
var __eta_norm_0_0 uint32 = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: int64(__eta_norm_0_0), UnsafePtr: nil}, true}
}
}

func Call_Data_Either_Right__2358035599(__eta_norm_0_unused_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2358035599:
for {
if false { continue Right__2358035599 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, Get_PureScript_Backend_Optimizer_CoreFn_Any(), true}
}
}

func Call_Data_Either_Right__2166554583(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2166554583:
for {
if false { continue Right__2166554583 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__2336088055(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2336088055:
for {
if false { continue Right__2336088055 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__1393496247(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1393496247:
for {
if false { continue Right__1393496247 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__984229079(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__984229079:
for {
if false { continue Right__984229079 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__1528460535(__eta_norm_0_0_loop *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1528460535:
for {
if false { continue Right__1528460535 }
var __eta_norm_0_0 *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2183844549, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_4010071022_1566812721(__eta_norm_0_0))}, true}
}
}

func Call_Data_Either_Right__4262033765(__eta_norm_0_unused_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__4262033765:
for {
if false { continue Right__4262033765 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef(), Get_PureScript_Backend_Optimizer_CoreFn_Any()), true}
}
}

func Call_Data_Either_Right__2666789111(__eta_norm_0_unused_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2666789111:
for {
if false { continue Right__2666789111 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef(), Get_PureScript_Backend_Optimizer_CoreFn_Boolean()), true}
}
}

func Call_Data_Either_Right__1800783467(__eta_norm_0_unused_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1800783467:
for {
if false { continue Right__1800783467 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef(), Get_PureScript_Backend_Optimizer_CoreFn_Char()), true}
}
}

func Call_Data_Either_Right__1600967712(__eta_norm_0_unused_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1600967712:
for {
if false { continue Right__1600967712 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef(), Get_PureScript_Backend_Optimizer_CoreFn_Int()), true}
}
}

func Call_Data_Either_Right__3689755088(__eta_norm_0_unused_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3689755088:
for {
if false { continue Right__3689755088 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef(), Get_PureScript_Backend_Optimizer_CoreFn_Number()), true}
}
}

func Call_Data_Either_Right__3039858214(__eta_norm_0_unused_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3039858214:
for {
if false { continue Right__3039858214 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef(), Get_PureScript_Backend_Optimizer_CoreFn_String()), true}
}
}

func Call_Data_Either_Right__2891986549(__eta_norm_0_unused_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2891986549:
for {
if false { continue Right__2891986549 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply(Get_PureScript_Backend_Optimizer_CoreFn_TypeTable_StaticRef(), Get_PureScript_Backend_Optimizer_CoreFn_Unit()), true}
}
}

func Call_Data_Either_Right__3887843631(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3887843631:
for {
if false { continue Right__3887843631 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__2325716850(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2325716850:
for {
if false { continue Right__2325716850 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__899206647(__eta_norm_0_0_loop []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__899206647:
for {
if false { continue Right__899206647 }
var __eta_norm_0_0 []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__824468343(__eta_norm_0_0_loop []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__824468343:
for {
if false { continue Right__824468343 }
var __eta_norm_0_0 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__489929074(__eta_norm_0_0_loop []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__489929074:
for {
if false { continue Right__489929074 }
var __eta_norm_0_0 []gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__2998425335(__eta_norm_0_0_loop []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2998425335:
for {
if false { continue Right__2998425335 }
var __eta_norm_0_0 []gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__3299315671(__eta_norm_0_0_loop []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3299315671:
for {
if false { continue Right__3299315671 }
var __eta_norm_0_0 []gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__2999060055(__eta_norm_0_0_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2999060055:
for {
if false { continue Right__2999060055 }
var __eta_norm_0_0 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 74370570, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_883869363_572372382(v))} }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__47697431(__eta_norm_0_0_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__47697431:
for {
if false { continue Right__47697431 }
var __eta_norm_0_0 []*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 4007425008, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_3448941449_1854430756(v))} }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__3723392023(__eta_norm_0_0_loop []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3723392023:
for {
if false { continue Right__3723392023 }
var __eta_norm_0_0 []gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__2254933271(__eta_norm_0_0_loop []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2254933271:
for {
if false { continue Right__2254933271 }
var __eta_norm_0_0 []gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__2623809271(__eta_norm_0_0_loop []gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2623809271:
for {
if false { continue Right__2623809271 }
var __eta_norm_0_0 []gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Array(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__2327565911(__eta_norm_0_0_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2327565911:
for {
if false { continue Right__2327565911 }
var __eta_norm_0_0 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1255105998, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1698406903_2982481242(v))} }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__1311864631(__eta_norm_0_0_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1311864631:
for {
if false { continue Right__1311864631 }
var __eta_norm_0_0 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2024897590, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_2338568239_3072265762(v))} }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__832241879(__eta_norm_0_0_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__832241879:
for {
if false { continue Right__832241879 }
var __eta_norm_0_0 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1651896758, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__3351306903(__eta_norm_0_0_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3351306903:
for {
if false { continue Right__3351306903 }
var __eta_norm_0_0 []*Constructor_PureScript_Backend_Optimizer_CoreFn_Prop[gopurs_runtime.Value] = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 1651896758, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__256601623(__eta_norm_0_0_loop []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__256601623:
for {
if false { continue Right__256601623 }
var __eta_norm_0_0 []*Constructor_PureScript_Backend_Optimizer_CoreFn_ReExport = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 243426072, UnsafePtr: unsafe.Pointer(v)} }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__800949207(__eta_norm_0_0_loop []int64) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__800949207:
for {
if false { continue Right__800949207 }
var __eta_norm_0_0 []int64 = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.IntArray(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__4099086615(__eta_norm_0_0_loop []struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
}) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__4099086615:
for {
if false { continue Right__4099086615 }
var __eta_norm_0_0 []struct{
	args []int64
	fqn []string
/*gopurs:record-v1:2:0061007200670073,00660071006e*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_13, gopurs_runtime.IntArray(orig.args), func() gopurs_runtime.Value {
					arr := orig.fqn
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__2094714103(__eta_norm_0_0_loop []struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
}) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2094714103:
for {
if false { continue Right__2094714103 }
var __eta_norm_0_0 []struct{
	label string
	typeId int64
/*gopurs:record-v1:2:006c006100620065006c,007400790070006500490064*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_14, gopurs_runtime.Str(orig.label), gopurs_runtime.Int(orig.typeId))
				}() }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__1520236215(__eta_norm_0_0_loop []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1520236215:
for {
if false { continue Right__1520236215 }
var __eta_norm_0_0 []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_5, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__2018015287(__eta_norm_0_0_loop []string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__2018015287:
for {
if false { continue Right__2018015287 }
var __eta_norm_0_0 []string = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__666073490(__eta_norm_0_0_loop []string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__666073490:
for {
if false { continue Right__666073490 }
var __eta_norm_0_0 []string = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, func() gopurs_runtime.Value {
					arr := __eta_norm_0_0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}(), true}
}
}

func Call_Data_Either_Right__3447098071(__eta_norm_0_0_loop bool) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3447098071:
for {
if false { continue Right__3447098071 }
var __eta_norm_0_0 bool = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Bool(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__1759041559(__eta_norm_0_0_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1759041559:
for {
if false { continue Right__1759041559 }
var __eta_norm_0_0 string = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Str(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__3960807584(__eta_norm_0_unused_0_loop int64) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3960807584:
for {
if false { continue Right__3960807584 }
var __eta_norm_0_unused_0 int64 = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Int(Get_PureScript_Backend_Optimizer_CoreFn_Json_bottom().IntVal), true}
}
}

func Call_Data_Either_Right__1109704087(__eta_norm_0_0_loop int64) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1109704087:
for {
if false { continue Right__1109704087 }
var __eta_norm_0_0 int64 = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Int(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__1648516690(__eta_norm_0_0_loop int64) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__1648516690:
for {
if false { continue Right__1648516690 }
var __eta_norm_0_0 int64 = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Int(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__4008473015(__eta_norm_0_0_loop float64) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__4008473015:
for {
if false { continue Right__4008473015 }
var __eta_norm_0_0 float64 = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Float(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__558618578(__eta_norm_0_0_loop struct{
	buffers []gopurs_runtime.Value
	readagain bool
/*gopurs:record-v1:2:0062007500660066006500720073,00720065006100640061006700610069006e*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	buffers []gopurs_runtime.Value
	readagain bool
/*gopurs:record-v1:2:0062007500660066006500720073,00720065006100640061006700610069006e*/
}; V2 bool} {
Right__558618578:
for {
if false { continue Right__558618578 }
var __eta_norm_0_0 struct{
	buffers []gopurs_runtime.Value
	readagain bool
/*gopurs:record-v1:2:0062007500660066006500720073,00720065006100640061006700610069006e*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	buffers []gopurs_runtime.Value
	readagain bool
/*gopurs:record-v1:2:0062007500660066006500720073,00720065006100640061006700610069006e*/
}; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__2744037207(__eta_norm_0_0_loop struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V2 bool} {
Right__2744037207:
for {
if false { continue Right__2744037207 }
var __eta_norm_0_0 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__3500530231(__eta_norm_0_0_loop struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}; V2 bool} {
Right__3500530231:
for {
if false { continue Right__3500530231 }
var __eta_norm_0_0 struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__4275660919(__eta_norm_0_0_loop struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}; V2 bool} {
Right__4275660919:
for {
if false { continue Right__4275660919 }
var __eta_norm_0_0 struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__947769316(__eta_norm_0_0_loop struct{
	roots gopurs_runtime.Value
	sorted *Constructor_Data_List_Types_Cons[string]
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006f00740073,0073006f0072007400650064,007500730061006700650073*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	roots gopurs_runtime.Value
	sorted *Constructor_Data_List_Types_Cons[string]
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006f00740073,0073006f0072007400650064,007500730061006700650073*/
}; V2 bool} {
Right__947769316:
for {
if false { continue Right__947769316 }
var __eta_norm_0_0 struct{
	roots gopurs_runtime.Value
	sorted *Constructor_Data_List_Types_Cons[string]
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006f00740073,0073006f0072007400650064,007500730061006700650073*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	roots gopurs_runtime.Value
	sorted *Constructor_Data_List_Types_Cons[string]
	usages gopurs_runtime.Value
/*gopurs:record-v1:3:0072006f006f00740073,0073006f0072007400650064,007500730061006700650073*/
}; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__2177188823(__eta_norm_0_0_loop struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}) struct{V0 gopurs_runtime.Value; V1 struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}; V2 bool} {
Right__2177188823:
for {
if false { continue Right__2177188823 }
var __eta_norm_0_0 struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_Right__4143631671(__eta_norm_0_0_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__4143631671:
for {
if false { continue Right__4143631671 }
var __eta_norm_0_0 string = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Str(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__65422802(__eta_norm_0_0_loop string) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__65422802:
for {
if false { continue Right__65422802 }
var __eta_norm_0_0 string = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Str(__eta_norm_0_0), true}
}
}

func Call_Data_Either_Right__3870859976(__eta_norm_0_unused_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__3870859976:
for {
if false { continue Right__3870859976 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, Get_Data_Unit_unit(), true}
}
}

func Call_Data_Either_Right__112808109(__eta_norm_0_unused_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__112808109:
for {
if false { continue Right__112808109 }
var __eta_norm_0_unused_0 gopurs_runtime.Value = __eta_norm_0_unused_0_loop
_ = __eta_norm_0_unused_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, Get_Data_Unit_unit(), true}
}
}

func Call_Data_Either_Right__615617778(__eta_norm_0_0_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
Right__615617778:
for {
if false { continue Right__615617778 }
var __eta_norm_0_0 gopurs_runtime.Value = __eta_norm_0_0_loop
_ = __eta_norm_0_0
return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, __eta_norm_0_0, true}
}
}

func Call_Data_Either_showEither(dictShow_0 gopurs_runtime.Value, dictShow1_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v_2.Type == 9 && v_2.IntVal == 3711209382) {
__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString("(Left ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictShow_0, "show"), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V0).StrVal()), ")"))
goto end_branch_0
} else {

}
}
{
if (v_2.Type == 9 && v_2.IntVal == 2465973597) {
__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictShow1_1, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V0).StrVal()), ")"))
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
}

func Call_Data_Either_note_prime_(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(Get_Data_Maybe_maybe_prime_(), gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn())), Get_Data_Either_Left(), f_0), Get_Data_Either_Right())
}

func Call_Data_Either_note(a_0 gopurs_runtime.Value, v2_1 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
var __t0 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v2_1 == nil) {
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, a_0}))}
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
goto end_branch_0
} else {

}
}
{
if (v2_1 != nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (v2_1).V0, true}
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Data_Either_note__31668488(a_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
note__31668488:
for {
if false { continue note__31668488 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var __eta_norm_0_1 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = __eta_norm_0_1_loop
_ = __eta_norm_0_1
var __t0 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (__eta_norm_0_1 == nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{a_0, gopurs_runtime.Value{}, false}
goto end_branch_0
} else {

}
}
{
if (__eta_norm_0_1 != nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (__eta_norm_0_1).V0, true}
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_Data_Either_note__3211399674(a_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
note__3211399674:
for {
if false { continue note__3211399674 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
return gopurs_runtime.Apply2(Get_Data_Maybe_maybe__1843026042(), func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{a_0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}(), Get_Data_Either_Right())
}
}

func Call_Data_Either_note__2774119816(a_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
note__2774119816:
for {
if false { continue note__2774119816 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var __eta_norm_0_1 *Constructor_Data_Maybe_Just[gopurs_runtime.Value] = __eta_norm_0_1_loop
_ = __eta_norm_0_1
var __t0 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (__eta_norm_0_1 == nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{a_0, gopurs_runtime.Value{}, false}
goto end_branch_0
} else {

}
}
{
if (__eta_norm_0_1 != nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, (__eta_norm_0_1).V0, true}
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_Data_Either_note__2066121466(a_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
note__2066121466:
for {
if false { continue note__2066121466 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
return gopurs_runtime.Apply2(Get_Data_Maybe_maybe__2496492979(), func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{a_0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}(), Get_Data_Either_Right())
}
}

func Call_Data_Either_note__3767567688(a_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop *Constructor_Data_Maybe_Just[string]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
note__3767567688:
for {
if false { continue note__3767567688 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var __eta_norm_0_1 *Constructor_Data_Maybe_Just[string] = __eta_norm_0_1_loop
_ = __eta_norm_0_1
var __t0 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (__eta_norm_0_1 == nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{a_0, gopurs_runtime.Value{}, false}
goto end_branch_0
} else {

}
}
{
if (__eta_norm_0_1 != nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Str((__eta_norm_0_1).V0), true}
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_Data_Either_note__271183866(a_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
note__271183866:
for {
if false { continue note__271183866 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
return gopurs_runtime.Apply2(Get_Data_Maybe_maybe__3475452337(), func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{a_0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}(), Get_Data_Either_Right())
}
}

func Call_Data_Either_note__668048584(a_0_loop gopurs_runtime.Value, __eta_norm_0_1_loop *Constructor_Data_Maybe_Just[int64]) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
note__668048584:
for {
if false { continue note__668048584 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
var __eta_norm_0_1 *Constructor_Data_Maybe_Just[int64] = __eta_norm_0_1_loop
_ = __eta_norm_0_1
var __t0 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (__eta_norm_0_1 == nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{a_0, gopurs_runtime.Value{}, false}
goto end_branch_0
} else {

}
}
{
if (__eta_norm_0_1 != nil) {
__t0 = struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Int((__eta_norm_0_1).V0), true}
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_Data_Either_note__2268946106(a_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
note__2268946106:
for {
if false { continue note__2268946106 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
return gopurs_runtime.Apply2(Get_Data_Maybe_maybe__3900273117(), func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 struct{
	head gopurs_runtime.Value
	tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V2 bool}{a_0, struct{
	head gopurs_runtime.Value
	tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_3, orig.head, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.tail)})
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}(), Get_Data_Either_Right())
}
}

func Call_Data_Either_note__67430010(a_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
note__67430010:
for {
if false { continue note__67430010 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
return gopurs_runtime.Apply2(Get_Data_Maybe_maybe__3508964590(), func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}; V2 bool}{a_0, struct{
	head gopurs_runtime.Value
	tail []gopurs_runtime.Value
/*gopurs:record-v1:2:0068006500610064,007400610069006c*/
}{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
				orig := _v.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_3, orig.head, gopurs_runtime.Array(orig.tail))
				}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}(), Get_Data_Either_Right())
}
}

func Call_Data_Either_note__357786010(a_0_loop gopurs_runtime.Value) gopurs_runtime.Value {
note__357786010:
for {
if false { continue note__357786010 }
var a_0 gopurs_runtime.Value = a_0_loop
_ = a_0
return gopurs_runtime.Apply2(Get_Data_Maybe_maybe__3750041495(), func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{a_0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}(), Get_Data_Either_Right())
}
}

func Call_Data_Either_fromRight_prime_(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v1_1.Type == 9 && v1_1.IntVal == 2465973597) {
__t0 = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_1.UnsafePtr).V0
goto end_branch_0
} else {

}
}
{
__t0 = gopurs_runtime.Apply(v_0, Get_Data_Unit_unit())
}
end_branch_0:
return __t0
}

func Call_Data_Either_fromRight(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v1_1.Type == 9 && v1_1.IntVal == 2465973597) {
__t0 = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_1.UnsafePtr).V0
goto end_branch_0
} else {

}
}
{
__t0 = v_0
}
end_branch_0:
return __t0
}

func Call_Data_Either_fromLeft_prime_(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v1_1.Type == 9 && v1_1.IntVal == 3711209382) {
__t0 = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_1.UnsafePtr).V0
goto end_branch_0
} else {

}
}
{
__t0 = gopurs_runtime.Apply(v_0, Get_Data_Unit_unit())
}
end_branch_0:
return __t0
}

func Call_Data_Either_fromLeft(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v1_1.Type == 9 && v1_1.IntVal == 3711209382) {
__t0 = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_1.UnsafePtr).V0
goto end_branch_0
} else {

}
}
{
__t0 = v_0
}
end_branch_0:
return __t0
}

//go:noinline
func Call_Data_Either___gopurs_cold_branch_0(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) gopurs_runtime.Value {
return func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply(cold_arg_1, cold_arg_0), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
}

func Call_Data_Either_eqEither(dictEq_0 gopurs_runtime.Value, dictEq1_1 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (x_2.Type == 9 && x_2.IntVal == 3711209382) {
__t0 = gopurs_runtime.Bool(((y_3.Type == 9 && y_3.IntVal == 3711209382)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_0, "eq"), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_2.UnsafePtr).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_3.UnsafePtr).V0).IntVal) != (0)))
goto end_branch_0
} else {

}
}
{
__t0 = gopurs_runtime.Bool(((x_2.Type == 9 && x_2.IntVal == 2465973597)) && (((y_3.Type == 9 && y_3.IntVal == 2465973597)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq1_1, "eq"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_2.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_3.UnsafePtr).V0).IntVal) != (0))))
}
end_branch_0:
return __t0
})}))}
}

func Call_Data_Either_ordEither(dictOrd_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): eqEither1_1_0 shape=App(Var) bindingType=Any
eqEither1_1_0 := gopurs_runtime.Apply(Get_Data_Either_eqEither(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd_0, "Eq0"), gopurs_runtime.Value{}))
_ = eqEither1_1_0
return gopurs_runtime.Func(func(dictOrd1_2 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): eqEither2_3_1 shape=App(Other) bindingType=(ADT ["Data","Eq","Eq"] [(ADT ["Data","Either","Either"] [(TypeVar a$scope12), (TypeVar b$scope13)])])
eqEither2_3_1 := gopurs_runtime.Apply(eqEither1_1_0, gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd1_2, "Eq0"), gopurs_runtime.Value{}))
_ = eqEither2_3_1
return gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
return eqEither2_3_1
}), func(_dollar___unused_4 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return eqEither2_3_1
}), gopurs_runtime.Func2(func(x_4 gopurs_runtime.Value, y_5 gopurs_runtime.Value) gopurs_runtime.Value {
var __t3 gopurs_runtime.Value
{
if (x_4.Type == 9 && x_4.IntVal == 3711209382) {
var __t2 gopurs_runtime.Value
{
if (y_5.Type == 9 && y_5.IntVal == 3711209382) {
__t2 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictOrd_0, "compare"), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_4.UnsafePtr).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_5.UnsafePtr).V0)
goto end_branch_2
} else {

}
}
{
__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
}
end_branch_2:
__t3 = __t2
goto end_branch_3
} else {

}
}
{
if (y_5.Type == 9 && y_5.IntVal == 3711209382) {
__t3 = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
goto end_branch_3
} else {

}
}
{
if ((x_4.Type == 9 && x_4.IntVal == 2465973597)) && ((y_5.Type == 9 && y_5.IntVal == 2465973597)) {
__t3 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictOrd1_2, "compare"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_4.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_5.UnsafePtr).V0)
goto end_branch_3
} else {

}
}
{
__t3 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_3:
return __t3
})}))}
})
}

func Call_Data_Either_eq1Either(dictEq_0 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Value{Type: 9, IntVal: 1715248107, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictEq1_1 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Eq_eq(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Either_eqEither(dictEq_0, dictEq1_1)))
})}))}
}

func Call_Data_Either_ord1Either(dictOrd_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): ordEither1_1_0 shape=App(Var) bindingType=Any
ordEither1_1_0 := Call_Data_Either_ordEither(dictOrd_0)
_ = ordEither1_1_0
// TAST (Let): eq1Either1_2_1 shape=App(Var) bindingType=(ADT ["Data","Eq","Eq1"] [(ADT ["Data","Either","Either"] [(TypeVar a$scope16)])])
eq1Either1_2_1 := Call_Data_Either_eq1Either(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictOrd_0, "Eq0"), gopurs_runtime.Value{}))
_ = eq1Either1_2_1
return gopurs_runtime.Value{Type: 9, IntVal: 1632188299, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord1[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
return eq1Either1_2_1
}), func(_dollar___unused_3 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return eq1Either1_2_1
}), gopurs_runtime.Func(func(dictOrd1_3 gopurs_runtime.Value) gopurs_runtime.Value {
return Call_Data_Ord_compare(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](gopurs_runtime.Apply(ordEither1_1_0, dictOrd1_3)))
})}))}
}

func Call_Data_Either_either(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
var __t0 gopurs_runtime.Value
{
if (v2_2.Type == 9 && v2_2.IntVal == 3711209382) {
__t0 = gopurs_runtime.Apply(v_0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0)
goto end_branch_0
} else {

}
}
{
if (v2_2.Type == 9 && v2_2.IntVal == 2465973597) {
__t0 = gopurs_runtime.Apply(v1_1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0)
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

func Call_Data_Either_either__931018797(v_0_loop gopurs_runtime.Value, v1_1_loop gopurs_runtime.Value, v2_2_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
either__931018797:
for {
if false { continue either__931018797 }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var v1_1 gopurs_runtime.Value = v1_1_loop
_ = v1_1
var v2_2 gopurs_runtime.Value = v2_2_loop
_ = v2_2
var __t0 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v2_2.Type == 9 && v2_2.IntVal == 3711209382) {
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(v_0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0)
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
goto end_branch_0
} else {

}
}
{
if (v2_2.Type == 9 && v2_2.IntVal == 2465973597) {
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(v1_1, gopurs_runtime.NormalizeStringValue((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_Data_Either_either__878214054(v_0_loop gopurs_runtime.Value, v1_1_loop gopurs_runtime.Value, v2_2_loop gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
either__878214054:
for {
if false { continue either__878214054 }
var v_0 gopurs_runtime.Value = v_0_loop
_ = v_0
var v1_1 gopurs_runtime.Value = v1_1_loop
_ = v1_1
var v2_2 gopurs_runtime.Value = v2_2_loop
_ = v2_2
var __t0 struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}
{
if (v2_2.Type == 9 && v2_2.IntVal == 3711209382) {
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(v_0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0)
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
goto end_branch_0
} else {

}
}
{
if (v2_2.Type == 9 && v2_2.IntVal == 2465973597) {
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} {
				_v := gopurs_runtime.Apply(v1_1, gopurs_runtime.Float((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0.FloatVal()))
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false}
			}()
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}
}

func Call_Data_Either_either__3820936092(v_unused_0_loop gopurs_runtime.Value, v1_unused_1_loop gopurs_runtime.Value, v2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
either__3820936092:
for {
if false { continue either__3820936092 }
var v_unused_0 gopurs_runtime.Value = v_unused_0_loop
_ = v_unused_0
var v1_unused_1 gopurs_runtime.Value = v1_unused_1_loop
_ = v1_unused_1
var v2_2 gopurs_runtime.Value = v2_2_loop
_ = v2_2
var __t0 gopurs_runtime.Value
{
if (v2_2.Type == 9 && v2_2.IntVal == 3711209382) {
__t0 = gopurs_runtime.Apply(Get_Partial_Unsafe_unsafeCrashWith(), gopurs_runtime.NormalizeStringValue((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0))
goto end_branch_0
} else {

}
}
{
if (v2_2.Type == 9 && v2_2.IntVal == 2465973597) {
__t0 = gopurs_runtime.Apply(Get_Data_String_Regex_Unsafe_identity(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0)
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
}

func Call_Data_Either_hush(v2_0 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 bool} {
var __t0 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v2_0.Type == 9 && v2_0.IntVal == 3711209382) {
__t0 = func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
goto end_branch_0
} else {

}
}
{
if (v2_0.Type == 9 && v2_0.IntVal == 2465973597) {
__t0 = struct{V0 gopurs_runtime.Value; V1 bool}{(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_0.UnsafePtr).V0, true}
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 gopurs_runtime.Value; V1 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Data_Either_isLeft(v2_0 gopurs_runtime.Value) bool {
var __t0 bool
{
if (v2_0.Type == 9 && v2_0.IntVal == 3711209382) {
__t0 = true
goto end_branch_0
} else {

}
}
{
if (v2_0.Type == 9 && v2_0.IntVal == 2465973597) {
__t0 = false
goto end_branch_0
} else {

}
}
{
__t0 = func() bool { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Data_Either_isRight(v2_0 gopurs_runtime.Value) bool {
var __t0 bool
{
if (v2_0.Type == 9 && v2_0.IntVal == 3711209382) {
__t0 = false
goto end_branch_0
} else {

}
}
{
if (v2_0.Type == 9 && v2_0.IntVal == 2465973597) {
__t0 = true
goto end_branch_0
} else {

}
}
{
__t0 = func() bool { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Data_Either_choose(dictAlt_0 *Constructor_Control_Alt_Alt[gopurs_runtime.Value]) gopurs_runtime.Value {
// TAST (Let): Functor0_1_0 shape=App(Other) bindingType=(ADT ["Data","Functor","Functor"] [(TypeVar m$scope138)])
Functor0_1_0 := gopurs_runtime.Apply(dictAlt_0.V0, gopurs_runtime.Value{})
_ = Functor0_1_0
return gopurs_runtime.Func2(func(a_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
return gopurs_runtime.Apply2(dictAlt_0.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_1_0, "map"), Get_Data_Either_Left(), a_2), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Functor0_1_0, "map"), Get_Data_Either_Right(), b_3))
})
}

func Call_Data_Either_boundedEither(dictBounded_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): bottom_1_0 shape=Other bindingType=(TypeVar a$scope147)
bottom_1_0 := gopurs_runtime.RecordGet(dictBounded_0, "bottom")
_ = bottom_1_0
// TAST (Let): ordEither1_2_1 shape=App(Var) bindingType=Any
ordEither1_2_1 := Call_Data_Either_ordEither(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictBounded_0, "Ord0"), gopurs_runtime.Value{}))
_ = ordEither1_2_1
return gopurs_runtime.Func(func(dictBounded1_3 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): ordEither2_4_2 shape=App(Other) bindingType=(ADT ["Data","Ord","Ord"] [(ADT ["Data","Either","Either"] [(TypeVar a$scope147), (TypeVar b$scope148)])])
ordEither2_4_2 := gopurs_runtime.Apply(ordEither1_2_1, gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictBounded1_3, "Ord0"), gopurs_runtime.Value{}))
_ = ordEither2_4_2
return gopurs_runtime.Value{Type: 9, IntVal: 3510799738, UnsafePtr: unsafe.Pointer((&Constructor_Data_Bounded_Bounded[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
return ordEither2_4_2
}), func(_dollar___unused_5 struct{

/*gopurs:record-v1:0:*/
}) gopurs_runtime.Value {
return ordEither2_4_2
}), func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{bottom_1_0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}(), func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.RecordGet(dictBounded1_3, "top"), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()}))}
})
}

func Call_Data_Either_blush(v2_0 gopurs_runtime.Value) struct{V0 gopurs_runtime.Value; V1 bool} {
var __t0 struct{V0 gopurs_runtime.Value; V1 bool}
{
if (v2_0.Type == 9 && v2_0.IntVal == 3711209382) {
__t0 = func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_0.UnsafePtr).V0}))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
goto end_branch_0
} else {

}
}
{
if (v2_0.Type == 9 && v2_0.IntVal == 2465973597) {
__t0 = func() struct{V0 gopurs_runtime.Value; V1 bool} {
				_v := gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
				if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
					return struct{V0 gopurs_runtime.Value; V1 bool}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
				}
				return struct{V0 gopurs_runtime.Value; V1 bool}{V0: gopurs_runtime.Value{}, V1: false}
			}()
goto end_branch_0
} else {

}
}
{
__t0 = func() struct{V0 gopurs_runtime.Value; V1 bool} { panic("Failed pattern match") }()
}
end_branch_0:
return __t0
}

func Call_Data_Either_semigroupEither(dictSemigroup_0 gopurs_runtime.Value) gopurs_runtime.Value {
// TAST (Let): append1_1_0 shape=App(Var) bindingType=(Func [(TypeVar b$scope7), (TypeVar b$scope7)] (TypeVar b$scope7))
append1_1_0 := Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](dictSemigroup_0))
_ = append1_1_0
return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer((&Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) gopurs_runtime.Value {
var __t2 gopurs_runtime.Value
{
if (x_2.Type == 9 && x_2.IntVal == 3711209382) {
__t2 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_2.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_2
} else {

}
}
{
if (x_2.Type == 9 && x_2.IntVal == 2465973597) {
var __t1 gopurs_runtime.Value
{
if (y_3.Type == 9 && y_3.IntVal == 3711209382) {
__t1 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_3.UnsafePtr).V0, gopurs_runtime.Value{}, false}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_1
} else {

}
}
{
if (y_3.Type == 9 && y_3.IntVal == 2465973597) {
__t1 = func() gopurs_runtime.Value {
				_v := struct{V0 gopurs_runtime.Value; V1 gopurs_runtime.Value; V2 bool}{gopurs_runtime.Value{}, gopurs_runtime.Apply2(append1_1_0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_2.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_3.UnsafePtr).V0), true}
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
goto end_branch_1
} else {

}
}
{
__t1 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_1:
__t2 = __t1
goto end_branch_2
} else {

}
}
{
__t2 = func() gopurs_runtime.Value { panic("Failed pattern match") }()
}
end_branch_2:
return __t2
})}))}
}

func Rebox_Data_Either_1044698560_3094389156(in *Constructor_Data_Maybe_Just[bool]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Bool(in.V0)
	return out
}

func Rebox_Data_Either_1170268447_3094389156(in *Constructor_Data_Maybe_Just[int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Int(in.V0)
	return out
}

func Rebox_Data_Either_1202430898_138441832(in *Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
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
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_2651936025_3094389156(in.V0))}
		out.V1 = func() gopurs_runtime.Value {
				orig := in.V1
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_15, func() gopurs_runtime.Value {
				orig := orig.go__close
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.open
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.value
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_3, orig.head, func() gopurs_runtime.Value {
					arr := orig.tail
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1871327157_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
				}())
				}()
	return out
}

func Rebox_Data_Either_128126966_849153993(in *Constructor_Data_List_Types_Cons[string]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
		out.V1 = Rebox_Data_Either_128126966_849153993(in.V1)
	return out
}

func Rebox_Data_Either_1293498952_3123684004(in *Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Either_138441832_1202430898(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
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
		out.V0 = Rebox_Data_Either_3094389156_2651936025(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](in.V0))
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
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_138441832_1871327157(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					return clone
				}()
					return clone
				}()
	return out
}

func Rebox_Data_Either_138441832_1871327157(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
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

func Rebox_Data_Either_138441832_3103076375(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{}
		out.V0 = in.V0.StrVal()
		out.V1 = in.V1
	return out
}

func Rebox_Data_Either_138441832_4231783046(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[struct{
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
}, []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[struct{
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
}, []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}]{}
		out.V0 = func() struct{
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
					orig := in.V0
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
					clone.exports = Rebox_Data_Either_3094389156_2899489858(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "exports")))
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
					clone.names = Rebox_Data_Either_3094389156_4243494867(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "names")))
					clone.qualified = Rebox_Data_Either_3094389156_272608891(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "qualified")))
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
				}()
		out.V1 = func() []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
} {
					arr := gopurs_runtime.ArrayValues(in.V1)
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
				}()
	return out
}

func Rebox_Data_Either_138441832_636915546(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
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

func Rebox_Data_Either_138441832_797369175(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.UnboxStringArray(in.V0)
		out.V1 = gopurs_runtime.ArrayValues(in.V1)
	return out
}

func Rebox_Data_Either_154567808_3094389156(in *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_2, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_1, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1044698560_3094389156(orig.hasEscapingUseContext))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1170268447_3094389156(orig.maxUses))})
				}()
	return out
}

func Rebox_Data_Either_1566812721_4010071022(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string]{}
		out.V0 = in.V0
		out.V1 = in.V1.StrVal()
	return out
}

func Rebox_Data_Either_1698406903_2982481242(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Either_1731162461_3094389156(in *Constructor_Data_Maybe_Just[[]string]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
					arr := in.V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()
	return out
}

func Rebox_Data_Either_1854430756_3448941449(in *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
	if in == nil { return nil }
	return (*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}])(unsafe.Pointer(in))
}

func Rebox_Data_Either_1871327157_138441832(in *Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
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
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}()
		out.V1 = in.V1
	return out
}

func Rebox_Data_Either_2338568239_3072265762(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_9, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_8, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()
		out.V1 = in.V1
	return out
}

func Rebox_Data_Either_243371089_3094389156(in *Constructor_Data_Maybe_Just[[]struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
					arr := in.V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_6, func() gopurs_runtime.Value {
					arr := orig.methods
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_3103076375_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.superclasses
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_797369175_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}()
	return out
}

func Rebox_Data_Either_2458673413_3094389156(in *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_18, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_154567808_3094389156(orig.bindingUsage))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_4260533713_3094389156(orig.variableUse))})
				}()
	return out
}

func Rebox_Data_Either_2651936025_3094389156(in *Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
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
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}()
	return out
}

func Rebox_Data_Either_272608891_3094389156(in *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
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
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_636915546_138441832(in.V0))}
	return out
}

func Rebox_Data_Either_2807397954_3094389156(in *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Array(in.V0)
	return out
}

func Rebox_Data_Either_2899489858_3094389156(in *Constructor_Data_Maybe_Just[struct{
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
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_15, func() gopurs_runtime.Value {
				orig := orig.go__close
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.open
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.value
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_3, orig.head, func() gopurs_runtime.Value {
					arr := orig.tail
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1871327157_138441832(v))} }
					return gopurs_runtime.Array(boxed)
				}())
				}())
				}()
	return out
}

func Rebox_Data_Either_2982481242_1698406903(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
	if in == nil { return nil }
	return (*Constructor_PureScript_Backend_Optimizer_CoreFn_Guard[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}])(unsafe.Pointer(in))
}

func Rebox_Data_Either_3072265762_2338568239(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Import[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]{}
		out.V0 = func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_Data_Either_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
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
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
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
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()
		out.V1 = in.V1
	return out
}

func Rebox_Data_Either_3094389156_1044698560(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[bool] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[bool]{}
		out.V0 = (in.V0.IntVal) != (0)
	return out
}

func Rebox_Data_Either_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[int64]{}
		out.V0 = in.V0.IntVal
	return out
}

func Rebox_Data_Either_3094389156_154567808(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]{}
		out.V0 = func() struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}{}
					clone.binding = func() struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "binding")
					_ = orig
					clone := struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}{}
					clone.bindingId = gopurs_runtime.RecordGet(orig, "bindingId").IntVal
					clone.moduleName = gopurs_runtime.RecordGet(orig, "moduleName").StrVal()
					return clone
				}()
					clone.hasEscapingUseContext = Rebox_Data_Either_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "hasEscapingUseContext")))
					clone.maxUses = Rebox_Data_Either_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "maxUses")))
					return clone
				}()
	return out
}

func Rebox_Data_Either_3094389156_1731162461(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[[]string] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[[]string]{}
		out.V0 = gopurs_runtime.UnboxStringArray(in.V0)
	return out
}

func Rebox_Data_Either_3094389156_243371089(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[[]struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[[]struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}]{}
		out.V0 = func() []struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(in.V0)
					unboxed := make([]struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
} {
					orig := v
					_ = orig
					clone := struct{
	methods []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]
	name string
	superclasses []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]
	vars []string
/*gopurs:record-v1:4:006d006500740068006f00640073,006e0061006d0065,007300750070006500720063006c00610073007300650073,0076006100720073*/
}{}
					clone.methods = func() []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "methods"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_138441832_3103076375(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.superclasses = func() []*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value] {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "superclasses"))
					unboxed := make([]*Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value], len(arr))
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_138441832_797369175(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}()
	return out
}

func Rebox_Data_Either_3094389156_2458673413(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]{}
		out.V0 = func() struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}{}
					clone.bindingUsage = Rebox_Data_Either_3094389156_154567808(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "bindingUsage")))
					clone.variableUse = Rebox_Data_Either_3094389156_4260533713(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "variableUse")))
					return clone
				}()
	return out
}

func Rebox_Data_Either_3094389156_2651936025(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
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

func Rebox_Data_Either_3094389156_272608891(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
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
		out.V0 = Rebox_Data_Either_138441832_636915546(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
	return out
}

func Rebox_Data_Either_3094389156_2807397954(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[[]gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.ArrayValues(in.V0)
	return out
}

func Rebox_Data_Either_3094389156_2899489858(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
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
					for i, v := range arr { unboxed[i] = Rebox_Data_Either_138441832_1871327157(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v)) }
					return unboxed
				}()
					return clone
				}()
					return clone
				}()
	return out
}

func Rebox_Data_Either_3094389156_3558951502(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[[]struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[[]struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}]{}
		out.V0 = func() []struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					arr := gopurs_runtime.ArrayValues(in.V0)
					unboxed := make([]struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
} {
					orig := v
					_ = orig
					clone := struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}{}
					clone.constructors = func() []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "constructors"))
					unboxed := make([]struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}, len(arr))
					for i, v := range arr { unboxed[i] = func() struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
} {
					orig := v
					_ = orig
					clone := struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}{}
					clone.fields = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "fields"))
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					return clone
				}() }
					return unboxed
				}()
					clone.name = gopurs_runtime.RecordGet(orig, "name").StrVal()
					clone.vars = gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(orig, "vars"))
					return clone
				}() }
					return unboxed
				}()
	return out
}

func Rebox_Data_Either_3094389156_4132485854(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[*Constructor_Data_Maybe_Just[int64]] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[*Constructor_Data_Maybe_Just[int64]]{}
		out.V0 = Rebox_Data_Either_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](in.V0))
	return out
}

func Rebox_Data_Either_3094389156_4243494867(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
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
		out.V0 = Rebox_Data_Either_138441832_1202430898(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
	return out
}

func Rebox_Data_Either_3094389156_4260533713(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]{}
		out.V0 = func() struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}{}
					clone.binding = func() struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
} {
					orig := gopurs_runtime.RecordGet(orig, "binding")
					_ = orig
					clone := struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}{}
					clone.bindingId = gopurs_runtime.RecordGet(orig, "bindingId").IntVal
					clone.moduleName = gopurs_runtime.RecordGet(orig, "moduleName").StrVal()
					return clone
				}()
					clone.lastLocalUse = Rebox_Data_Either_3094389156_1044698560(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "lastLocalUse")))
					return clone
				}()
	return out
}

func Rebox_Data_Either_3094389156_742090555(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[string] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[string]{}
		out.V0 = in.V0.StrVal()
	return out
}

func Rebox_Data_Either_3103076375_138441832(in *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
		out.V1 = in.V1
	return out
}

func Rebox_Data_Either_3123684004_1293498952(in *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Either_3448941449_1854430756(in *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value] {
	if in == nil { return nil }
	return (*Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Either_3558951502_3094389156(in *Constructor_Data_Maybe_Just[[]struct{
	constructors []struct{
	fields []gopurs_runtime.Value
	name string
/*gopurs:record-v1:2:006600690065006c00640073,006e0061006d0065*/
}
	name string
	vars []string
/*gopurs:record-v1:3:0063006f006e007300740072007500630074006f00720073,006e0061006d0065,0076006100720073*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
					arr := in.V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_7, func() gopurs_runtime.Value {
					arr := orig.constructors
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_5, gopurs_runtime.Array(orig.fields), gopurs_runtime.Str(orig.name))
				}() }
					return gopurs_runtime.Array(boxed)
				}(), gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
					arr := orig.vars
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}()
	return out
}

func Rebox_Data_Either_4010071022_1566812721(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[string]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Qualified[gopurs_runtime.Value]{}
		out.V0 = in.V0
		out.V1 = gopurs_runtime.Str(in.V1)
	return out
}

func Rebox_Data_Either_4132485854_3094389156(in *Constructor_Data_Maybe_Just[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1170268447_3094389156(in.V0))}
	return out
}

func Rebox_Data_Either_4231783046_138441832(in *Constructor_Data_Tuple_Tuple[struct{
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
}, []struct{
	error gopurs_runtime.Value
	position struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:2:006500720072006f0072,0070006f0073006900740069006f006e*/
}]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_19, func() gopurs_runtime.Value {
				orig := orig.body
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_20, gopurs_runtime.Array(orig.decls), func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Array(orig.trailingComments))
				}(), func() gopurs_runtime.Value {
				orig := orig.header
				_ = orig
				return gopurs_runtime.RecordShape5(GopursRecordKeys_446174615f456974686572_21, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_2899489858_3094389156(orig.exports))}, func() gopurs_runtime.Value {
					arr := orig.imports
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_22, func() gopurs_runtime.Value {
				orig := orig.keyword
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.module
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_23, gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
				orig := orig.token
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_4243494867_3094389156(orig.names))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_272608891_3094389156(orig.qualified))})
				}() }
					return gopurs_runtime.Array(boxed)
				}(), func() gopurs_runtime.Value {
				orig := orig.keyword
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}(), func() gopurs_runtime.Value {
				orig := orig.name
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_23, gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
				orig := orig.token
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}(), func() gopurs_runtime.Value {
				orig := orig.where
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}())
				}()
		out.V1 = func() gopurs_runtime.Value {
					arr := in.V1
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_12, orig.error, func() gopurs_runtime.Value {
				orig := orig.position
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}() }
					return gopurs_runtime.Array(boxed)
				}()
	return out
}

func Rebox_Data_Either_4243494867_3094389156(in *Constructor_Data_Maybe_Just[*Constructor_Data_Tuple_Tuple[*Constructor_Data_Maybe_Just[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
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
		out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1202430898_138441832(in.V0))}
	return out
}

func Rebox_Data_Either_4260533713_3094389156(in *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_0, func() gopurs_runtime.Value {
				orig := orig.binding
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_1, gopurs_runtime.Int(orig.bindingId), gopurs_runtime.Str(orig.moduleName))
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_1044698560_3094389156(orig.lastLocalUse))})
				}()
	return out
}

func Rebox_Data_Either_572372382_883869363(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]{}
		out.V0 = func() struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
} {
					orig := in.V0
					_ = orig
					clone := struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}{}
					clone.meta = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "meta"))
					clone.sourceUsage = Rebox_Data_Either_3094389156_2458673413(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "sourceUsage")))
					clone.span = func() struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
} {
					orig := gopurs_runtime.RecordGet(orig, "span")
					_ = orig
					clone := struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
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
					clone.path = gopurs_runtime.RecordGet(orig, "path").StrVal()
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
					clone.go__type = gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "type"))
					return clone
				}()
		out.V1 = in.V1
		out.V2 = in.V2
	return out
}

func Rebox_Data_Either_636915546_138441832(in *Constructor_Data_Tuple_Tuple[struct{
	leadingComments []gopurs_runtime.Value
	go__range struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	start struct{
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
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}()
		out.V1 = func() gopurs_runtime.Value {
				orig := in.V1
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_23, gopurs_runtime.Str(orig.name), func() gopurs_runtime.Value {
				orig := orig.token
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_16, gopurs_runtime.Array(orig.leadingComments), func() gopurs_runtime.Value {
				orig := orig.go__range
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_17, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Array(orig.trailingComments), orig.value)
				}())
				}()
	return out
}

func Rebox_Data_Either_742090555_3094389156(in *Constructor_Data_Maybe_Just[string]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
		out.V0 = gopurs_runtime.Str(in.V0)
	return out
}

func Rebox_Data_Either_797369175_138441832(in *Constructor_Data_Tuple_Tuple[[]string, []gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
					arr := in.V0
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr { boxed[i] = gopurs_runtime.Str(v) }
					return gopurs_runtime.Array(boxed)
				}()
		out.V1 = gopurs_runtime.Array(in.V1)
	return out
}

func Rebox_Data_Either_849153993_128126966(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[string] {
	if in == nil { return nil }
	out := &Constructor_Data_List_Types_Cons[string]{}
		out.V0 = in.V0.StrVal()
		out.V1 = Rebox_Data_Either_849153993_128126966(in.V1)
	return out
}

func Rebox_Data_Either_883869363_572372382(in *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[struct{
	meta *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
	sourceUsage *Constructor_Data_Maybe_Just[struct{
	bindingUsage *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	hasEscapingUseContext *Constructor_Data_Maybe_Just[bool]
	maxUses *Constructor_Data_Maybe_Just[int64]
/*gopurs:record-v1:3:00620069006e00640069006e0067,006800610073004500730063006100700069006e00670055007300650043006f006e0074006500780074,006d006100780055007300650073*/
}]
	variableUse *Constructor_Data_Maybe_Just[struct{
	binding struct{
	bindingId int64
	moduleName string
/*gopurs:record-v1:2:00620069006e00640069006e006700490064,006d006f00640075006c0065004e0061006d0065*/
}
	lastLocalUse *Constructor_Data_Maybe_Just[bool]
/*gopurs:record-v1:2:00620069006e00640069006e0067,006c006100730074004c006f00630061006c005500730065*/
}]
/*gopurs:record-v1:2:00620069006e00640069006e006700550073006100670065,007600610072006900610062006c0065005500730065*/
}]
	span struct{
	end struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
	path string
	start struct{
	column int64
	line int64
/*gopurs:record-v1:2:0063006f006c0075006d006e,006c0069006e0065*/
}
/*gopurs:record-v1:3:0065006e0064,0070006100740068,00730074006100720074*/
}
	go__type *Constructor_Data_Maybe_Just[gopurs_runtime.Value]
/*gopurs:record-v1:4:006d006500740061,0073006f007500720063006500550073006100670065,007300700061006e,0074007900700065*/
}]) *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value] {
	if in == nil { return nil }
	out := &Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]{}
		out.V0 = func() gopurs_runtime.Value {
				orig := in.V0
				_ = orig
				return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f456974686572_9, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.meta)}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Either_2458673413_3094389156(orig.sourceUsage))}, func() gopurs_runtime.Value {
				orig := orig.span
				_ = orig
				return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f456974686572_8, func() gopurs_runtime.Value {
				orig := orig.end
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}(), gopurs_runtime.Str(orig.path), func() gopurs_runtime.Value {
				orig := orig.start
				_ = orig
				return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f456974686572_4, gopurs_runtime.Int(orig.column), gopurs_runtime.Int(orig.line))
				}())
				}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(orig.go__type)})
				}()
		out.V1 = in.V1
		out.V2 = in.V2
	return out
}



var GopursRecordKeys_446174615f456974686572_0 = gopurs_runtime.InternRecordKeys2("binding", "lastLocalUse")

var GopursRecordKeys_446174615f456974686572_1 = gopurs_runtime.InternRecordKeys2("bindingId", "moduleName")

var GopursRecordKeys_446174615f456974686572_2 = gopurs_runtime.InternRecordKeys3("binding", "hasEscapingUseContext", "maxUses")

var GopursRecordKeys_446174615f456974686572_3 = gopurs_runtime.InternRecordKeys2("head", "tail")

var GopursRecordKeys_446174615f456974686572_4 = gopurs_runtime.InternRecordKeys2("column", "line")

var GopursRecordKeys_446174615f456974686572_5 = gopurs_runtime.InternRecordKeys2("fields", "name")

var GopursRecordKeys_446174615f456974686572_6 = gopurs_runtime.InternRecordKeys4("methods", "name", "superclasses", "vars")

var GopursRecordKeys_446174615f456974686572_7 = gopurs_runtime.InternRecordKeys3("constructors", "name", "vars")

var GopursRecordKeys_446174615f456974686572_8 = gopurs_runtime.InternRecordKeys3("end", "path", "start")

var GopursRecordKeys_446174615f456974686572_9 = gopurs_runtime.InternRecordKeys4("meta", "sourceUsage", "span", "type")

var GopursRecordKeys_446174615f456974686572_10 = gopurs_runtime.InternRecordKeys3("roots", "sorted", "usages")

var GopursRecordKeys_446174615f456974686572_11 = gopurs_runtime.InternRecordKeys2("buffers", "readagain")

var GopursRecordKeys_446174615f456974686572_12 = gopurs_runtime.InternRecordKeys2("error", "position")

var GopursRecordKeys_446174615f456974686572_13 = gopurs_runtime.InternRecordKeys2("args", "fqn")

var GopursRecordKeys_446174615f456974686572_14 = gopurs_runtime.InternRecordKeys2("label", "typeId")

var GopursRecordKeys_446174615f456974686572_15 = gopurs_runtime.InternRecordKeys3("close", "open", "value")

var GopursRecordKeys_446174615f456974686572_16 = gopurs_runtime.InternRecordKeys4("leadingComments", "range", "trailingComments", "value")

var GopursRecordKeys_446174615f456974686572_17 = gopurs_runtime.InternRecordKeys2("end", "start")

var GopursRecordKeys_446174615f456974686572_18 = gopurs_runtime.InternRecordKeys2("bindingUsage", "variableUse")

var GopursRecordKeys_446174615f456974686572_19 = gopurs_runtime.InternRecordKeys2("body", "header")

var GopursRecordKeys_446174615f456974686572_20 = gopurs_runtime.InternRecordKeys3("decls", "end", "trailingComments")

var GopursRecordKeys_446174615f456974686572_21 = gopurs_runtime.InternRecordKeys5("exports", "imports", "keyword", "name", "where")

var GopursRecordKeys_446174615f456974686572_22 = gopurs_runtime.InternRecordKeys4("keyword", "module", "names", "qualified")

var GopursRecordKeys_446174615f456974686572_23 = gopurs_runtime.InternRecordKeys2("name", "token")
