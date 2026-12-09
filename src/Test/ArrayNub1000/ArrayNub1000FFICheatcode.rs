// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_ArrayNub1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut input = Vec::with_capacity(len);
        for i in 0..len as i64 {
            input.push((i * 37 + 13) % 251);
        }
        let input = std::rc::Rc::new(input);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(input.len());
            let mut seen = std::collections::HashSet::with_capacity(k);
            let mut out = Vec::with_capacity(k);
            for i in 0..k {
                let v = input[i];
                if seen.insert(v) {
                    out.push(v);
                }
            }
            let mut total = 0_i64;
            for (i, &v) in out.iter().enumerate() {
                total += (1 + ((i as i64) & 1)) * v;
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
