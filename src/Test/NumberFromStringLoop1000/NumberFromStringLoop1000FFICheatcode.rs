// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_NumberFromStringLoop1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut samples = Vec::with_capacity(len);
        for i in 0..len as i64 {
            let s = match i % 4 {
                0 => format!("{}.25", i % 97),
                1 => format!("-{}.5", (i % 53) + 1),
                2 => format!("{}.5e2", (i % 9) + 1),
                _ => format!("badnum{}", i),
            };
            samples.push(s);
        }
        let samples = std::rc::Rc::new(samples);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(samples.len());
            let mut total = 0.0_f64;
            for i in 0..k {
                match samples[i].parse::<f64>() {
                    Ok(v) if v.is_finite() => total += v,
                    _ => total -= 1.0,
                }
            }
            (total * 100.0).floor() as i64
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
