// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_ArrayPartitionSpan5000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut xs = Vec::with_capacity(len);
        for i in 0..len {
            xs.push(((i as i64) * 41 + 7) % 5000);
        }
        let xs = std::rc::Rc::new(xs);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(xs.len());
            let mut s1 = 0_i64;
            let mut yes_idx = 0_i64;
            let mut s2 = 0_i64;
            let mut rest_len = 0_i64;
            let mut span_open = true;
            for i in 0..k {
                let x = xs[i];
                if x % 3 == 0 {
                    s1 = (s1 + (x + yes_idx * 2) % 1_000_003) % 1_000_003;
                    yes_idx += 1;
                } else if span_open && x < 4500 {
                    s2 = (s2 + x) % 1_000_003;
                } else {
                    span_open = false;
                    rest_len += 1;
                }
            }
            (s1 + s2 + rest_len) % 1_000_003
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
