// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_string_regex_replace_fn {
    pub(super) struct Fixtures {
        pub(super) inputs: Vec<String>,
        pub(super) rx: fancy_regex::Regex,
    }

    pub(super) fn build_fixtures(size: usize) -> Fixtures {
        let mut inputs = Vec::with_capacity(size);
        for i in 0..size {
            let ii = i as i64;
            inputs.push(format!(
                "user_{} sent msg_{} with code_{}",
                ii,
                (ii * 17) % 99,
                (ii * 31) % 500
            ));
        }
        let rx = fancy_regex::Regex::new(r"([a-z]+)_([0-9]+)").unwrap();
        Fixtures { inputs, rx }
    }

    pub(super) fn run(fx: &Fixtures, count: usize) -> i64 {
        let k = count.min(fx.inputs.len());
        let mut acc = 0_i64;
        let mut buf = String::with_capacity(64);
        for i in 0..k {
            let s = &fx.inputs[i];
            buf.clear();
            let mut last = 0_usize;
            for cap_res in fx.rx.captures_iter(s) {
                if let Ok(caps) = cap_res {
                    if let (Some(m0), Some(m1), Some(m2)) = (caps.get(0), caps.get(1), caps.get(2)) {
                        buf.push_str(&s[last..m0.start()]);
                        buf.push('[');
                        buf.push_str(m1.as_str());
                        buf.push(':');
                        buf.push_str(m2.as_str());
                        buf.push(']');
                        last = m0.end();
                    }
                }
            }
            buf.push_str(&s[last..]);
            acc = (acc + (buf.len() as i64)) % 1_000_003;
        }
        acc
    }
}

pub fn Test_StringRegexReplaceFn500FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let fx = std::rc::Rc::new(imp_string_regex_replace_fn::build_fixtures(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_string_regex_replace_fn::run(&fx, count.max(0) as usize)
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
