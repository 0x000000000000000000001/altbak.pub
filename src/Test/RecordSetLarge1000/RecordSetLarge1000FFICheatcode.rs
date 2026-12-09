// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

#[derive(Clone, Copy)]
struct LargeRecord {
    a: i64,
    b: i64,
    c: i64,
    d: i64,
    e: i64,
    f: i64,
    g: i64,
    h: i64,
    i: i64,
    j: i64,
    k: i64,
    l: i64,
    m: i64,
    n: i64,
    o: i64,
    p: i64,
}

fn sum_record(value: LargeRecord) -> i64 {
    value.a
        + value.b
        + value.c
        + value.d
        + value.e
        + value.f
        + value.g
        + value.h
        + value.i
        + value.j
        + value.k
        + value.l
        + value.m
        + value.n
        + value.o
        + value.p
}

pub fn Test_RecordSetLarge1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    let _ = n;
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let fixture = LargeRecord {
            a: 1,
            b: 2,
            c: 3,
            d: 4,
            e: 5,
            f: 6,
            g: 7,
            h: 8,
            i: 9,
            j: 10,
            k: 11,
            l: 12,
            m: 13,
            n: 14,
            o: 15,
            p: 16,
        };
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let mut result = fixture;
            for _ in 0..count.max(0) {
                result.p += 1;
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
