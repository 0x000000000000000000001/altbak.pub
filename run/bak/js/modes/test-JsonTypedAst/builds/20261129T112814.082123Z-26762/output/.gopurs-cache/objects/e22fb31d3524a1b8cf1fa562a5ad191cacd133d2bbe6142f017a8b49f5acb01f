package purescript


 

import "gopurs/output/gopurs_runtime"

type FreeObj struct {
	Tag       int // 0 = Pure, 1 = Bind
	ValueOrFa gopurs_runtime.Value
	Binds     any
}

type BindLeaf struct {
	K gopurs_runtime.Value
}

type BindNode struct {
	Left  any
	Right any
}

func Control_Monad_Free_PureImpl(a gopurs_runtime.Value) any {
	return &FreeObj{Tag: 0, ValueOrFa: a, Binds: nil}
}

func Control_Monad_Free_LiftF(fa gopurs_runtime.Value) any {
	return &FreeObj{Tag: 1, ValueOrFa: fa, Binds: nil}
}

func Control_Monad_Free_BindImpl(freeAny gopurs_runtime.Value, k gopurs_runtime.Value) any {
	var free *FreeObj
	if freeAny.Type == gopurs_runtime.TypeAny {
		free = (*(*any)(freeAny.UnsafePtr)).(*FreeObj)
	} else {
		free = (*FreeObj)(freeAny.UnsafePtr) // Try direct unbox
	}

	var newBinds any
	if free.Binds == nil {
		newBinds = &BindLeaf{K: k}
	} else {
		newBinds = &BindNode{Left: free.Binds, Right: &BindLeaf{K: k}}
	}
	return &FreeObj{Tag: free.Tag, ValueOrFa: free.ValueOrFa, Binds: newBinds}
}

func Control_Monad_Free_ResumePrime(k gopurs_runtime.Value, j gopurs_runtime.Value, fAny gopurs_runtime.Value) any {
	var f *FreeObj
	if fAny.Type == gopurs_runtime.TypeAny {
		f = (*(*any)(fAny.UnsafePtr)).(*FreeObj)
	} else {
		f = (*FreeObj)(fAny.UnsafePtr)
	}

	for {
		if f.Tag == 0 { // Pure
			curr := f.Binds
			var stack []any
			var first gopurs_runtime.Value
			hasFirst := false

			for curr != nil {
				if leaf, ok := curr.(*BindLeaf); ok {
					first = leaf.K
					hasFirst = true
					break
				} else if node, ok := curr.(*BindNode); ok {
					stack = append(stack, node.Right)
					curr = node.Left
				}
			}

			if !hasFirst {
				return gopurs_runtime.Apply(j, f.ValueOrFa)
			}

			var restBinds any
			for _, s := range stack {
				if restBinds == nil {
					restBinds = s
				} else {
					restBinds = &BindNode{Left: s, Right: restBinds}
				}
			}

			f2Any := gopurs_runtime.Apply(first, f.ValueOrFa)
			var f2 *FreeObj
			if f2Any.Type == gopurs_runtime.TypeAny {
				f2 = (*(*any)(f2Any.UnsafePtr)).(*FreeObj)
			} else {
				f2 = (*FreeObj)(f2Any.UnsafePtr)
			}

			var newBinds any
			if f2.Binds == nil {
				newBinds = restBinds
			} else if restBinds == nil {
				newBinds = f2.Binds
			} else {
				newBinds = &BindNode{Left: f2.Binds, Right: restBinds}
			}

			f = &FreeObj{Tag: f2.Tag, ValueOrFa: f2.ValueOrFa, Binds: newBinds}
		} else { // Lift
			cont := func(b gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Box(&FreeObj{Tag: 0, ValueOrFa: b, Binds: f.Binds})
			}
			kfAny := gopurs_runtime.Apply(k, f.ValueOrFa)
			
			contWrapped := gopurs_runtime.Func(func(p0_0 gopurs_runtime.Value) gopurs_runtime.Value {
				return cont(p0_0)
			})
			return gopurs_runtime.Apply(kfAny, contWrapped)
		}
	}
}

var Control_Monad_Free_BindNodeClass any = "BindNode"
var Control_Monad_Free_BindLeafClass any = "BindLeaf"
var Control_Monad_Free_FreeObjClass any = "FreeObj"


// --- Auto-generated FFI wrappers ---
var _Gopurs_Control_Monad_Free_BindImpl = // TAST: (ForAll [f, a, b] (Func [(ADT ["Control","Monad","Free","Free"] [(TypeVar f), (TypeVar a)]), (Func [(TypeVar a)] (ADT ["Control","Monad","Free","Free"] [(TypeVar f), (TypeVar b)]))] (ADT ["Control","Monad","Free","Free"] [(TypeVar f), (TypeVar b)])))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Control_Monad_Free_BindImpl(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Control_Monad_Free_BindLeafClass = // TAST: (ADT ["Control","Monad","Free","BindLeafClass"] [])
gopurs_runtime.Box(Control_Monad_Free_BindLeafClass)
var _Gopurs_Control_Monad_Free_BindNodeClass = // TAST: (ADT ["Control","Monad","Free","BindNodeClass"] [])
gopurs_runtime.Box(Control_Monad_Free_BindNodeClass)
var _Gopurs_Control_Monad_Free_FreeObjClass = // TAST: (ADT ["Control","Monad","Free","FreeObjClass"] [])
gopurs_runtime.Box(Control_Monad_Free_FreeObjClass)
var _Gopurs_Control_Monad_Free_LiftF = // TAST: (ForAll [f, a] (Func [(TypeApp (TypeVar f) [(TypeVar a)])] (ADT ["Control","Monad","Free","Free"] [(TypeVar f), (TypeVar a)])))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Control_Monad_Free_LiftF(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Control_Monad_Free_PureImpl = // TAST: (ForAll [f, a] (Func [(TypeVar a)] (ADT ["Control","Monad","Free","Free"] [(TypeVar f), (TypeVar a)])))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Control_Monad_Free_PureImpl(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Control_Monad_Free_ResumePrime = // TAST: (ForAll [f, a, r] (Func [(ForAll [b] (Func [(TypeApp (TypeVar f) [(TypeVar b)]), (Func [(TypeVar b)] (ADT ["Control","Monad","Free","Free"] [(TypeVar f), (TypeVar a)]))] (TypeVar r))), (Func [(TypeVar a)] (TypeVar r)), (ADT ["Control","Monad","Free","Free"] [(TypeVar f), (TypeVar a)])] (TypeVar r)))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Control_Monad_Free_ResumePrime(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})