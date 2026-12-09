// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_StringSort100FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut words = Vec::with_capacity(len);
        for i in 0..len as i64 {
            words.push(format!("word_{}_{}", (i * 73 + 19) % 97, i));
        }
        let words = std::rc::Rc::new(words);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(words.len());
            let mut out: Vec<&str> = Vec::with_capacity(k);
            for i in 0..k {
                out.push(words[i].as_str());
            }
            out.sort_unstable();
            let mut acc = 0_i64;
            for (idx, s) in out.iter().enumerate() {
                acc += (1 + (idx as i64) % 3) * (s.len() as i64 * 17 + s.as_bytes()[5] as i64);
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
