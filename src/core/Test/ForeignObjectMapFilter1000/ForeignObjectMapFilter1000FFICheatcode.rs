// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_ForeignObjectMapFilter1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut obj = std::collections::HashMap::with_capacity(len);
        for i in 0..len {
            obj.insert(format!("k{}", i), (i + 1) as i64);
        }
        let obj = std::rc::Rc::new(obj);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let mut out: std::collections::HashMap<&str, i64> =
                std::collections::HashMap::with_capacity(obj.len() / 2);
            for (k, &v) in obj.iter() {
                let mv = v * 3 + 1;
                if mv % 2 == 0 {
                    out.insert(k.as_str(), mv);
                }
            }
            let mut total = out.len() as i64;
            for &v in out.values() {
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
