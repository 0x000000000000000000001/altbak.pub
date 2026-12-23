// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_typeclass_generic {
    use std::cmp::Ordering;

    #[derive(PartialEq, Eq, PartialOrd, Ord)]
    pub(super) enum GVal {
        GNull,
        GBool(bool),
        GInt(i64),
        GStr(String),
        GPair(i64, String),
        GNode(i64, String, i64),
    }

    fn show_gval(x: &GVal) -> String {
        match x {
            GVal::GNull => "GNull".to_string(),
            GVal::GBool(true) => "(GBool true)".to_string(),
            GVal::GBool(false) => "(GBool false)".to_string(),
            GVal::GInt(a) => format!("(GInt {a})"),
            GVal::GStr(s) => format!("(GStr \"{s}\")"),
            GVal::GPair(a, s) => format!("(GPair {a} \"{s}\")"),
            GVal::GNode(a, s, c) => format!("(GNode {a} \"{s}\" {c})"),
        }
    }

    pub(super) fn build_vals(size: usize) -> Vec<GVal> {
        (0..size)
            .map(|i| {
                let ii = i as i64;
                match i % 6 {
                    0 => GVal::GNull,
                    1 => GVal::GBool(i % 2 == 0),
                    2 => GVal::GInt(ii * 7),
                    3 => GVal::GStr(format!("str_{}", ii % 31)),
                    4 => GVal::GPair(ii, format!("p_{}", ii % 19)),
                    _ => GVal::GNode(ii, format!("n_{}", ii % 23), ii * 3),
                }
            })
            .collect()
    }

    pub(super) fn run(xs: &[GVal], count: usize) -> i64 {
        let k = count.min(xs.len());
        if k < 2 {
            return 0;
        }
        xs[..k].windows(2).enumerate().fold(0_i64, |acc, (i, w)| {
            let a = &w[0];
            let b = &w[1];
            let (eq_bit, cmp_bit) = match a.cmp(b) {
                Ordering::Less => (0_i64, 2_i64),
                Ordering::Equal => (1_i64, 3_i64),
                Ordering::Greater => (0_i64, 5_i64),
            };
            let show_len = if i % 4 == 0 {
                show_gval(a).len() as i64
            } else {
                0
            };
            (acc + eq_bit + cmp_bit + show_len) % 1_000_003
        })
    }
}

pub fn Test_TypeclassGeneric2000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let xs = std::rc::Rc::new(ffi_typeclass_generic::build_vals(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_typeclass_generic::run(&xs, count.max(0) as usize)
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
