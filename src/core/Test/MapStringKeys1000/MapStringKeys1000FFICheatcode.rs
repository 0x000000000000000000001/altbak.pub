// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_map_string_keys {
    use std::collections::HashMap;

    pub(super) struct Fixtures {
        pub(super) pa: Vec<(String, i64)>,
        pub(super) pb: Vec<(String, i64)>,
        pub(super) qs: Vec<String>,
    }

    pub(super) fn build_fixtures() -> Fixtures {
        let mut pa = Vec::with_capacity(500);
        let mut pb = Vec::with_capacity(500);
        for i in 0..500_i64 {
            pa.push((format!("key_{}", (i * 37) % 500), i + 1));
            pb.push((format!("key_{}", 250 + (i * 41) % 500), i * 2 + 3));
        }
        let mut qs = Vec::with_capacity(1000);
        for i in 0..1000_i64 {
            qs.push(format!("key_{}", (i * 53) % 800));
        }
        Fixtures { pa, pb, qs }
    }

    pub(super) fn run(fx: &Fixtures) -> i64 {
        let mut m: HashMap<&str, i64> = HashMap::with_capacity(768);
        for (k, v) in &fx.pa {
            *m.entry(k.as_str()).or_insert(0) += *v;
        }
        for (k, v) in &fx.pb {
            *m.entry(k.as_str()).or_insert(0) += *v;
        }
        let mut fold_sum = 0_i64;
        m.retain(|&k, &mut v| {
            if k.len() >= 5 && (v & 1) == 1 {
                fold_sum = (fold_sum + (k.len() as i64) + v) % 1_000_003;
                true
            } else {
                false
            }
        });
        let mut hit_sum = 0_i64;
        for k in &fx.qs {
            if let Some(&v) = m.get(k.as_str()) {
                hit_sum += v;
            }
        }
        (hit_sum + fold_sum) % 1_000_003
    }
}

pub fn Test_MapStringKeys1000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let fixtures = std::rc::Rc::new(imp_map_string_keys::build_fixtures());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            imp_map_string_keys::run(&fixtures)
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
