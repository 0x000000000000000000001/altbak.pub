// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_record_builder_row_ops {
    use std::collections::BTreeMap;

    #[derive(Clone, Copy)]
    pub(super) struct Base {
        pub(super) a: i64,
        pub(super) b: &'static str,
        pub(super) c: i64,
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

    #[derive(Clone, Copy)]
    enum FieldVal {
        Int(i64),
        Str(&'static str),
        Bool(#[allow(dead_code)] bool),
    }

    impl FieldVal {
        fn as_int(self) -> i64 {
            match self {
                FieldVal::Int(v) => v,
                _ => 0,
            }
        }

        fn as_str(self) -> &'static str {
            match self {
                FieldVal::Str(s) => s,
                _ => "",
            }
        }
    }

    pub(super) fn run(base: Base, count: i64) -> i64 {
        (0..count.max(0)).fold(0_i64, |acc, i| {
            let mut m: BTreeMap<&'static str, FieldVal> = BTreeMap::new();
            m.insert("a", FieldVal::Int(base.a));
            m.insert("b", FieldVal::Str(base.b));
            m.insert("c", FieldVal::Int(base.c));
            m.insert("d", FieldVal::Bool(base.d));
            m.insert("tag", FieldVal::Str("v1"));
            m.remove("d");
            if let Some(c_val) = m.remove("c") {
                m.insert("count", c_val);
            }
            let cur_a = m["a"].as_int();
            m.insert("a", FieldVal::Int(cur_a + i));
            m.insert("extra", FieldVal::Int(i * 3 + 1));

            let built = Built {
                a: m["a"].as_int(),
                b: m["b"].as_str(),
                count: m["count"].as_int(),
                extra: m["extra"].as_int(),
                tag: m["tag"].as_str(),
            };
            let exp = Built {
                a: base.a + i,
                b: base.b,
                count: base.c,
                extra: i * 3 + 1,
                tag: "v1",
            };
            let eq = if built == exp { 1 } else { 0 };
            (acc + built.a + built.extra + eq) % 1_000_003
        })
    }
}

pub fn Test_RecordBuilderRowOps1000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let base = ffi_record_builder_row_ops::Base {
            a: 10,
            b: "alpha",
            c: 99,
            d: true,
        };
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_record_builder_row_ops::run(base, count)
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
