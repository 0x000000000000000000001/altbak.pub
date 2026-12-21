// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_map_union_with_asymmetric {
    use std::collections::BTreeMap;

    pub(super) fn build_deltas(size: usize) -> Vec<BTreeMap<String, i64>> {
        (0..size)
            .map(|i| {
                let ii = i as i64;
                let k1 = format!("sym_{}", (ii * 11 + 3) % 503);
                let v1 = (ii % 17) + 1;
                let k2 = format!("sym_{}", (ii * 7 + 1) % 503);
                let v2 = (ii % 13) + 1;
                let mut small = BTreeMap::new();
                small.insert(k1, v1);
                small.insert(k2, v2);
                small
            })
            .collect()
    }

    pub(super) fn run(deltas: &[BTreeMap<String, i64>], count: usize) -> i64 {
        let k = count.min(deltas.len());
        let merged = deltas[..k]
            .iter()
            .fold(BTreeMap::<&str, i64>::new(), |mut acc, small| {
                for (key, &val) in small {
                    *acc.entry(key.as_str()).or_insert(0) += val;
                }
                acc
            });
        let total = merged
            .values()
            .fold(0_i64, |acc, &v| (acc + v) % 1_000_000_007);
        total + (merged.len() as i64)
    }
}

pub fn Test_MapUnionWithAsymmetric2000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let deltas = std::rc::Rc::new(ffi_map_union_with_asymmetric::build_deltas(
            n.max(0) as usize
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_map_union_with_asymmetric::run(&deltas, count.max(0) as usize)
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
