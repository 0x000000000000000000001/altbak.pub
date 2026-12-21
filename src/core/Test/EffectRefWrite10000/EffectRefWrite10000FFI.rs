// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

struct RefBox {
    value: std::cell::Cell<i64>,
}

fn new_ref(value: i64) -> Box<RefBox> {
    Box::new(RefBox {
        value: std::cell::Cell::new(value),
    })
}

fn read_ref(r: &RefBox) -> i64 {
    r.value.get()
}

fn write_ref(value: i64, r: &RefBox) {
    r.value.set(value);
}

pub fn Test_EffectRefWrite10000FFI_makeAction(n: i64) -> crate::UnknownType {
    let _ = n;
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        // A reference belongs to one invocation, never to the prepared fixture.
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let r = new_ref(0);
            for i in 1..=count {
                write_ref(i, &r);
            }
            read_ref(&r)
        }));
        let action_dyn = action.clone();
        purust_core::Value::mk_typed_func::<purust_core::Func1<i64, i64>>(
            purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(
                move |c: crate::UnknownType| crate::mk_int(action_dyn(c.unwrap_int())),
            ))),
            action,
        )
    })))
}
