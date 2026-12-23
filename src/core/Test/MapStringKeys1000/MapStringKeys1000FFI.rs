// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_map_string_keys {
    use std::collections::BTreeMap;

    pub(super) struct Fixtures {
        pub(super) pa: Vec<(String, i64)>,
        pub(super) pb: Vec<(String, i64)>,
        pub(super) qs: Vec<String>,
    }

    pub(super) fn build_fixtures() -> Fixtures {
        let pa = (0..500_i64)
            .map(|i| (format!("key_{}", (i * 37) % 500), i + 1))
            .collect();
        let pb = (0..500_i64)
            .map(|i| (format!("key_{}", 250 + (i * 41) % 500), i * 2 + 3))
            .collect();
        let qs = (0..1000_i64)
            .map(|i| format!("key_{}", (i * 53) % 800))
            .collect();
        Fixtures { pa, pb, qs }
    }

    fn from_foldable_with<'a>(pairs: &'a [(String, i64)]) -> BTreeMap<&'a str, i64> {
        pairs.iter().fold(BTreeMap::new(), |mut acc, (k, v)| {
            *acc.entry(k.as_str()).or_insert(0) += *v;
            acc
        })
    }

    fn union_with<'a>(
        ma: &BTreeMap<&'a str, i64>,
        mb: &BTreeMap<&'a str, i64>,
    ) -> BTreeMap<&'a str, i64> {
        let merged = ma.iter().fold(BTreeMap::new(), |mut acc, (&k, &v)| {
            acc.insert(k, v);
            acc
        });
        mb.iter().fold(merged, |mut acc, (&k, &v)| {
            *acc.entry(k).or_insert(0) += v;
            acc
        })
    }

    fn filter_with_key<'a, F>(pred: F, m: &BTreeMap<&'a str, i64>) -> BTreeMap<&'a str, i64>
    where
        F: Fn(&str, i64) -> bool,
    {
        m.iter()
            .filter(|&(&k, &v)| pred(k, v))
            .map(|(&k, &v)| (k, v))
            .collect()
    }

    pub(super) fn run(fx: &Fixtures) -> i64 {
        let ma = from_foldable_with(&fx.pa);
        let mb = from_foldable_with(&fx.pb);
        let merged = union_with(&ma, &mb);
        let filtered = filter_with_key(|k, v| k.len() >= 5 && v % 2 == 1, &merged);
        let hit_sum = fx
            .qs
            .iter()
            .fold(0_i64, |acc, k| acc + filtered.get(k.as_str()).copied().unwrap_or(0));
        let fold_sum = filtered.iter().fold(0_i64, |acc, (&k, &v)| {
            (acc + (k.len() as i64) + v) % 1_000_003
        });
        (hit_sum + fold_sum) % 1_000_003
    }
}

pub fn Test_MapStringKeys1000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let fixtures = std::rc::Rc::new(ffi_map_string_keys::build_fixtures());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            ffi_map_string_keys::run(&fixtures)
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
