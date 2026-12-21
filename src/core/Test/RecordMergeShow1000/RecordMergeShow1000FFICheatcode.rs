// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

struct LeftRec {
    a: i64,
    b: &'static str,
    c: bool,
}

struct RightRec {
    d: i64,
    e: &'static str,
    f: i64,
}

struct MergedRec {
    a: i64,
    b: &'static str,
    c: bool,
    d: i64,
    e: &'static str,
    f: i64,
}

pub fn Test_RecordMergeShow1000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let l0 = LeftRec {
            a: 1,
            b: "hello",
            c: true,
        };
        let r0 = RightRec {
            d: 42,
            e: "world",
            f: 7,
        };
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            use std::fmt::Write;
            let mut buf = String::with_capacity(64);
            let mut acc = 0_i64;
            for i in 0..count.max(0) {
                let m = MergedRec {
                    a: l0.a + i,
                    b: l0.b,
                    c: l0.c,
                    d: r0.d,
                    e: r0.e,
                    f: r0.f + i,
                };
                buf.clear();
                let _ = write!(
                    &mut buf,
                    "{{ a: {}, b: \"{}\", c: {}, d: {}, e: \"{}\", f: {} }}",
                    m.a, m.b, m.c, m.d, m.e, m.f
                );
                acc += buf.len() as i64;
            }
            acc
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
