// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_StringRegexTokenize1kFFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input = std::rc::Rc::new(
            "let value42 = (alpha + beta9) * 123 - gamma\n".repeat(n.max(0) as usize),
        );
        let re = std::rc::Rc::new(
            fancy_regex::Regex::new(r"^([a-zA-Z_][a-zA-Z0-9_]*|[0-9]+|[+*/=()-]+|[ \t\n]+)")
                .unwrap(),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let mut rem = input.as_str();
            let mut idx = 0_i64;
            let mut acc = 0_i64;
            while !rem.is_empty() {
                match re.find(rem).unwrap() {
                    Some(m) => {
                        let end = m.end();
                        if end == 0 {
                            break;
                        }
                        acc += (end as i64) * (1 + (idx % 3));
                        rem = &rem[end..];
                        idx += 1;
                    }
                    None => break,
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
