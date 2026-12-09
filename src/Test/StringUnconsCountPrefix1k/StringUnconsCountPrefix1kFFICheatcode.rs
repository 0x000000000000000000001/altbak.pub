// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_StringUnconsCountPrefix1kFFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input = std::rc::Rc::new("alpha123 + beta_45 = gamma9; ".repeat(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let bytes = input.as_bytes();
            let len = bytes.len();
            let mut pos = 0_usize;
            let mut idx = 0_i64;
            let mut acc = 0_i64;
            while pos < len {
                let c = bytes[pos];
                pos += 1;
                if c.is_ascii_alphanumeric() || c == b'_' {
                    let start = pos;
                    while pos < len {
                        let b = bytes[pos];
                        if b.is_ascii_alphanumeric() || b == b'_' {
                            pos += 1;
                        } else {
                            break;
                        }
                    }
                    acc += (1 + (pos - start) as i64) * (1 + (idx % 3)) + (c as i64);
                } else {
                    acc += c as i64;
                }
                idx += 1;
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
