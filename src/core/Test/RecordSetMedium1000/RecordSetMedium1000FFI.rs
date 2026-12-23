// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

#[derive(Clone, Copy)]
struct MediumRecord {
    a: i64,
    b: i64,
    c: i64,
    d: i64,
    e: i64,
    f: i64,
    g: i64,
    h: i64,
}

fn sum_record(value: MediumRecord) -> i64 {
    value.a + value.b + value.c + value.d + value.e + value.f + value.g + value.h
}

fn iterate<T, F>(f: F, count: i64, initial: T) -> T
where
    F: Fn(T) -> T,
{
    let mut result = initial;
    for _ in 0..count.max(0) {
        result = f(result);
    }
    result
}

fn increment_last(value: MediumRecord) -> MediumRecord {
    MediumRecord {
        h: value.h + 1,
        ..value
    }
}

pub fn Test_RecordSetMedium1000FFI_makeAction(n: i64) -> crate::UnknownType {
    let _ = n;
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let fixture = MediumRecord {
            a: 1,
            b: 2,
            c: 3,
            d: 4,
            e: 5,
            f: 6,
            g: 7,
            h: 8,
        };
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let result = iterate(increment_last, count, fixture);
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
