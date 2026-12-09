// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_IntFromStringLoop1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut samples = Vec::with_capacity(len);
        for i in 0..len as i64 {
            let s = match i % 4 {
                0 => (i * 13 + 7).to_string(),
                1 => (-(i * 7 + 3)).to_string(),
                2 => format!("notanint{}", i),
                _ => (i * 5 + 11).to_string(),
            };
            samples.push(s);
        }
        let samples = std::rc::Rc::new(samples);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(samples.len());
            let mut acc = 0_i64;
            for i in 0..k {
                if let Ok(v) = samples[i].parse::<i32>() {
                    acc += v as i64;
                } else {
                    acc -= 1;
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
