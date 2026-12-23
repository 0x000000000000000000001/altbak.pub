// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

struct Pair {
    k: String,
    v: i64,
}

pub fn Test_ForeignObjectFromFoldable1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut pairs = Vec::with_capacity(len);
        for i in 0..len {
            pairs.push(Pair {
                k: format!("k{}", i),
                v: (i + 1) as i64,
            });
        }
        let pairs = std::rc::Rc::new(pairs);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(pairs.len());
            let mut m: std::collections::HashMap<&str, i64> =
                std::collections::HashMap::with_capacity(k);
            for p in &pairs[..k] {
                m.insert(p.k.as_str(), p.v);
            }
            let mut total = m.len() as i64;
            for &v in m.values() {
                total += v;
            }
            total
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
