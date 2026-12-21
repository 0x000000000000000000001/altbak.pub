// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_set_ops {
    use std::collections::BTreeSet;

    pub(super) struct Fixtures {
        pub(super) as_vec: Vec<i64>,
        pub(super) bs_vec: Vec<i64>,
        pub(super) qs_vec: Vec<i64>,
    }

    pub(super) fn build_fixtures(size: usize) -> Fixtures {
        let as_vec = (0..size).map(|i| ((i as i64) * 37 + 11) % 1500).collect();
        let bs_vec = (0..size)
            .map(|i| 500 + ((i as i64) * 43 + 7) % 1500)
            .collect();
        let qs_vec = (0..size).map(|i| ((i as i64) * 29) % 2200).collect();
        Fixtures {
            as_vec,
            bs_vec,
            qs_vec,
        }
    }

    pub(super) fn run(fx: &Fixtures, count: usize) -> i64 {
        let k = count.min(fx.as_vec.len());
        let sa: BTreeSet<i64> = fx.as_vec[..k].iter().copied().collect();
        let sb: BTreeSet<i64> = fx.bs_vec[..k].iter().copied().collect();
        let su: BTreeSet<i64> = sa.union(&sb).copied().collect();
        let si: BTreeSet<i64> = sa.intersection(&sb).copied().collect();
        let sd: BTreeSet<i64> = sa.difference(&sb).copied().collect();
        let hits = fx.qs_vec[..k]
            .iter()
            .fold(0_i64, |acc, x| if su.contains(x) { acc + 1 } else { acc });
        let s1 = si.iter().fold(0_i64, |acc, &x| (acc + x) % 1_000_003);
        let s2 = sd.iter().fold(0_i64, |acc, &x| (acc + x) % 1_000_003);
        (hits * 13 + s1 + s2 + (su.len() as i64)) % 1_000_003
    }
}

pub fn Test_SetOps1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let fx = std::rc::Rc::new(ffi_set_ops::build_fixtures(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_set_ops::run(&fx, count.max(0) as usize)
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
