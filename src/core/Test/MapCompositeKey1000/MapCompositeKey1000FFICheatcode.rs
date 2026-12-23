// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_map_composite_key {
    use std::collections::HashMap;

    #[derive(Clone, Copy, PartialEq, Eq, Hash)]
    struct KeyRef<'a> {
        a: i64,
        b: &'a str,
    }

    pub(super) fn build_keys(size: usize) -> Vec<(i64, String)> {
        let mut ks = Vec::with_capacity(size);
        for i in 0..size {
            let ii = i as i64;
            ks.push(((ii * 19) % 97, format!("tag_{}", ii % 29)));
        }
        ks
    }

    pub(super) fn run(ks: &[(i64, String)], count: usize) -> i64 {
        let k_len = count.min(ks.len());
        let mut m: HashMap<KeyRef<'_>, i64> = HashMap::with_capacity(1024);
        for i in 0..k_len {
            let key = KeyRef { a: ks[i].0, b: ks[i].1.as_str() };
            *m.entry(key).or_insert(0) += 1;
        }
        let del_n = 200.min(k_len);
        for i in 0..del_n {
            let key = KeyRef { a: ks[i].0, b: ks[i].1.as_str() };
            if m.get(&key).copied().unwrap_or(0) % 3 == 0 {
                m.remove(&key);
            }
        }
        let mut hit_sum = 0_i64;
        for i in 0..k_len {
            let key = KeyRef { a: ks[i].0, b: ks[i].1.as_str() };
            if let Some(&v) = m.get(&key) {
                hit_sum += v;
            }
        }
        let mut fold_sum = 0_i64;
        for (k, &v) in &m {
            fold_sum = (fold_sum + k.a * 7 + v) % 1_000_003;
        }
        (hit_sum + fold_sum) % 1_000_003
    }
}

pub fn Test_MapCompositeKey1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let ks = std::rc::Rc::new(imp_map_composite_key::build_keys(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_map_composite_key::run(&ks, count.max(0) as usize)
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
