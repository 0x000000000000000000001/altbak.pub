// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_map_composite_key {
    use std::collections::BTreeMap;

    #[derive(Clone, Copy, PartialEq, Eq, PartialOrd, Ord)]
    struct KeyRef<'a> {
        a: i64,
        b: &'a str,
    }

    pub(super) fn build_keys(size: usize) -> Vec<(i64, String)> {
        (0..size)
            .map(|i| {
                let ii = i as i64;
                ((ii * 19) % 97, format!("tag_{}", ii % 29))
            })
            .collect()
    }

    pub(super) fn run(ks: &[(i64, String)], count: usize) -> i64 {
        let slice = &ks[..count.min(ks.len())];
        let m1 = slice.iter().fold(BTreeMap::new(), |mut m, (a, b)| {
            let key = KeyRef { a: *a, b: b.as_str() };
            let next = m.get(&key).copied().unwrap_or(0) + 1;
            m.insert(key, next);
            m
        });
        let del_n = 200.min(slice.len());
        let m2 = slice[..del_n].iter().fold(m1, |mut m, (a, b)| {
            let key = KeyRef { a: *a, b: b.as_str() };
            if m.get(&key).copied().unwrap_or(0) % 3 == 0 {
                m.remove(&key);
            }
            m
        });
        let hit_sum = slice.iter().fold(0_i64, |acc, (a, b)| {
            let key = KeyRef { a: *a, b: b.as_str() };
            acc + m2.get(&key).copied().unwrap_or(0)
        });
        let fold_sum = m2.iter().fold(0_i64, |acc, (k, &v)| {
            (acc + k.a * 7 + v) % 1_000_003
        });
        (hit_sum + fold_sum) % 1_000_003
    }
}

pub fn Test_MapCompositeKey1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let ks = std::rc::Rc::new(ffi_map_composite_key::build_keys(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_map_composite_key::run(&ks, count.max(0) as usize)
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
