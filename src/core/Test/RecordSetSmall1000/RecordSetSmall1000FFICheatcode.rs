// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

#[derive(Clone, Copy)]
struct SmallRecord {
    a: i64,
    b: i64,
}

fn sum_record(value: SmallRecord) -> i64 {
    value.a + value.b
}

pub fn Test_RecordSetSmall1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    let _ = n;
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let fixture = SmallRecord { a: 1, b: 2 };
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let mut result = fixture;
            for _ in 0..count.max(0) {
                result.b += 1;
            }
            sum_record(result) + sum_record(fixture)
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
