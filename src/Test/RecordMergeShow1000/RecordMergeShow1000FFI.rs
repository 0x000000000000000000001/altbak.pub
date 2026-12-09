// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

struct LeftRec {
    a: i64,
    b: String,
    c: bool,
}

struct RightRec {
    d: i64,
    e: String,
    f: i64,
}

struct MergedRec {
    a: i64,
    b: String,
    c: bool,
    d: i64,
    e: String,
    f: i64,
}

fn merge_records(l: LeftRec, r: RightRec) -> MergedRec {
    MergedRec {
        a: l.a,
        b: l.b,
        c: l.c,
        d: r.d,
        e: r.e,
        f: r.f,
    }
}

fn show_merged(m: &MergedRec) -> String {
    format!(
        "{{ a: {}, b: {:?}, c: {}, d: {}, e: {:?}, f: {} }}",
        m.a, m.b, m.c, m.d, m.e, m.f
    )
}

pub fn Test_RecordMergeShow1000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let l0 = std::rc::Rc::new(LeftRec {
            a: 1,
            b: "hello".to_owned(),
            c: true,
        });
        let r0 = std::rc::Rc::new(RightRec {
            d: 42,
            e: "world".to_owned(),
            f: 7,
        });
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            (0..count.max(0)).fold(0_i64, |acc, i| {
                let merged = merge_records(
                    LeftRec {
                        a: l0.a + i,
                        b: l0.b.clone(),
                        c: l0.c,
                    },
                    RightRec {
                        d: r0.d,
                        e: r0.e.clone(),
                        f: r0.f + i,
                    },
                );
                acc + show_merged(&merged).len() as i64
            })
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
