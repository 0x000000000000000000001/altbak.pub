// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_string_regex_replace_fn {
    pub(super) struct Fixtures {
        pub(super) inputs: Vec<String>,
        pub(super) rx: fancy_regex::Regex,
    }

    pub(super) fn build_fixtures(size: usize) -> Fixtures {
        let inputs = (0..size)
            .map(|i| {
                let ii = i as i64;
                format!(
                    "user_{} sent msg_{} with code_{}",
                    ii,
                    (ii * 17) % 99,
                    (ii * 31) % 500
                )
            })
            .collect();
        let rx = fancy_regex::Regex::new(r"([a-z]+)_([0-9]+)").unwrap();
        Fixtures { inputs, rx }
    }

    pub(super) fn run(fx: &Fixtures, count: usize) -> i64 {
        let k = count.min(fx.inputs.len());
        fx.inputs[..k].iter().fold(0_i64, |acc, s| {
            let replaced = fx.rx.replace_all(s, |caps: &fancy_regex::Captures<'_>| {
                let g1 = caps.get(1).map(|m| m.as_str()).unwrap_or("");
                let g2 = caps.get(2).map(|m| m.as_str()).unwrap_or("");
                format!("[{g1}:{g2}]")
            });
            (acc + (replaced.len() as i64)) % 1_000_003
        })
    }
}

pub fn Test_StringRegexReplaceFn500FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let fx = std::rc::Rc::new(ffi_string_regex_replace_fn::build_fixtures(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_string_regex_replace_fn::run(&fx, count.max(0) as usize)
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
