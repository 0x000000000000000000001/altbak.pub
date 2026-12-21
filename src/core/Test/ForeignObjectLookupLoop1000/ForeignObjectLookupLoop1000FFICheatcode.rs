// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_ForeignObjectLookupLoop1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut obj = std::collections::HashMap::with_capacity(len);
        let mut queries = Vec::with_capacity(len);
        for i in 0..len {
            let key = format!("k{}", i);
            obj.insert(key.clone(), (i + 1) as i64);
            if i % 2 == 0 {
                queries.push(key);
            } else {
                queries.push(format!("m{}", i));
            }
        }
        let obj = std::rc::Rc::new(obj);
        let queries = std::rc::Rc::new(queries);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(queries.len());
            let mut acc = 0_i64;
            for key in &queries[..k] {
                if let Some(&v) = obj.get(key.as_str()) {
                    acc += v;
                }
            }
            acc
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
