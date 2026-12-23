// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_NumberShowLoop1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut nums = Vec::with_capacity(len);
        for i in 0..len as i64 {
            let x = match i % 4 {
                0 => (i % 97) as f64 + 0.25,
                1 => -(((i % 53) + 1) as f64 + 0.5),
                2 => ((i % 89) + 1) as f64,
                _ => (i % 41) as f64 + 0.75,
            };
            nums.push(x);
        }
        let nums = std::rc::Rc::new(nums);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            use std::fmt::Write;
            let k = (count.max(0) as usize).min(nums.len());
            let mut buf = String::with_capacity(64);
            let mut acc = 0_i64;
            for i in 0..k {
                buf.clear();
                let _ = write!(&mut buf, "{}", nums[i]);
                let has_dot = buf
                    .as_bytes()
                    .iter()
                    .any(|&b| b == b'.' || b == b'e' || b == b'E');
                if !has_dot {
                    buf.push_str(".0");
                }
                acc += buf.len() as i64;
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
