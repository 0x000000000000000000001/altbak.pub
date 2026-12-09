// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

struct Pair {
    k: String,
    v: i64,
}

fn from_foldable(pairs: &[Pair]) -> std::collections::HashMap<String, i64> {
    let mut m = std::collections::HashMap::new();
    for p in pairs {
        m.insert(p.k.clone(), p.v);
    }
    m
}

fn fold_object<F>(f: F, init: i64, m: &std::collections::HashMap<String, i64>) -> i64
where
    F: Fn(i64, &str, i64) -> i64,
{
    let mut acc = init;
    for (k, &v) in m {
        acc = f(acc, k.as_str(), v);
    }
    acc
}

pub fn Test_ForeignObjectFromFoldable1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let pairs: std::rc::Rc<Vec<Pair>> = std::rc::Rc::new(
            (0..len)
                .map(|i| Pair {
                    k: format!("k{}", i),
                    v: (i + 1) as i64,
                })
                .collect(),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(pairs.len());
            let m = from_foldable(&pairs[..k]);
            fold_object(|acc, _k, v| acc + v, m.len() as i64, &m)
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
