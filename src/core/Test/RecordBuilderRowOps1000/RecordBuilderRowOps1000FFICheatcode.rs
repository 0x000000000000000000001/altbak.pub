// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_record_builder_row_ops {
    #[derive(Clone, Copy)]
    pub(super) struct Base {
        pub(super) a: i64,
        pub(super) b: &'static str,
        pub(super) c: i64,
        #[allow(dead_code)]
        pub(super) d: bool,
    }

    #[derive(PartialEq, Eq)]
    struct Built {
        a: i64,
        b: &'static str,
        count: i64,
        extra: i64,
        tag: &'static str,
    }

    pub(super) fn run(base: Base, count: i64) -> i64 {
        let mut acc = 0_i64;
        let mut i = 0_i64;
        while i < count {
            let built = Built {
                a: base.a + i,
                b: base.b,
                count: base.c,
                extra: i * 3 + 1,
                tag: "v1",
            };
            let exp = Built {
                a: base.a + i,
                b: base.b,
                count: base.c,
                extra: i * 3 + 1,
                tag: "v1",
            };
            let eq = if built == exp { 1 } else { 0 };
            acc = (acc + built.a + built.extra + eq) % 1_000_003;
            i += 1;
        }
        acc
    }
}

pub fn Test_RecordBuilderRowOps1000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let base = imp_record_builder_row_ops::Base {
            a: 10,
            b: "alpha",
            c: 99,
            d: true,
        };
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_record_builder_row_ops::run(base, count)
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
