// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_map_union_with_asymmetric {
    use std::collections::HashMap;

    pub(super) struct Entry {
        pub(super) k: String,
        pub(super) v: i64,
    }

    pub(super) fn build_deltas(size: usize) -> Vec<Vec<Entry>> {
        let mut deltas = Vec::with_capacity(size);
        for i in 0..size {
            let ii = i as i64;
            let k1 = format!("sym_{}", (ii * 11 + 3) % 503);
            let v1 = (ii % 17) + 1;
            let k2 = format!("sym_{}", (ii * 7 + 1) % 503);
            let v2 = (ii % 13) + 1;
            if k1 == k2 {
                deltas.push(vec![Entry { k: k2, v: v2 }]);
            } else {
                deltas.push(vec![Entry { k: k1, v: v1 }, Entry { k: k2, v: v2 }]);
            }
        }
        deltas
    }

    pub(super) fn run(deltas: &[Vec<Entry>], count: usize) -> i64 {
        let k = count.min(deltas.len());
        let mut merged: HashMap<&str, i64> = HashMap::with_capacity(512);
        for i in 0..k {
            for e in &deltas[i] {
                *merged.entry(e.k.as_str()).or_insert(0) += e.v;
            }
        }
        let mut total = 0_i64;
        for &v in merged.values() {
            total = (total + v) % 1_000_000_007;
        }
        total + (merged.len() as i64)
    }
}

pub fn Test_MapUnionWithAsymmetric2000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let deltas = std::rc::Rc::new(imp_map_union_with_asymmetric::build_deltas(
            n.max(0) as usize
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_map_union_with_asymmetric::run(&deltas, count.max(0) as usize)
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
