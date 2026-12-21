// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_ArrayConcat100x100FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut chunks = Vec::with_capacity(len);
        for i in 0..len {
            let mut ch = Vec::with_capacity(100);
            for j in 0..100 {
                ch.push((i * 100 + j + 1) as i64);
            }
            chunks.push(ch);
        }
        let chunks = std::rc::Rc::new(chunks);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(chunks.len());
            let mut total_len = 0_usize;
            for ch in &chunks[..k] {
                total_len += ch.len();
            }
            let mut flat = Vec::with_capacity(total_len);
            for ch in &chunks[..k] {
                flat.extend_from_slice(ch);
            }
            let mut total = 0_i64;
            for (i, &v) in flat.iter().enumerate() {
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
