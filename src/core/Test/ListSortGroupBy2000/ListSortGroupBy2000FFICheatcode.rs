// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_ListSortGroupBy2000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut xs = Vec::with_capacity(len);
        for i in 0..len {
            xs.push((((i as i64) + 1) * 73 + 19) % 199);
        }
        let xs = std::rc::Rc::new(xs);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(xs.len());
            let mut buf = xs[..k].to_vec();
            buf.sort_unstable();
            let mut acc = 0_i64;
            let mut i = 0_usize;
            while i < k {
                let v = buf[i];
                let mut j = i + 1;
                while j < k && buf[j] == v {
                    j += 1;
                }
                acc = (acc * 31 + v * ((j - i) as i64)) % 1_000_003;
                i = j;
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
