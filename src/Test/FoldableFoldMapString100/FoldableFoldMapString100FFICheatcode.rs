// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_FoldableFoldMapString100FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut input = Vec::with_capacity(len);
        for i in 0..len {
            input.push((i + 1) as i64);
        }
        let input = std::rc::Rc::new(input);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            use std::fmt::Write;
            let k = (count.max(0) as usize).min(input.len());
            let mut out = String::with_capacity(k * 4);
            for &x in &input[..k] {
                let _ = write!(out, "{},", x);
            }
            let mut total = 0_i64;
            for &b in out.as_bytes() {
                total += b as i64;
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
