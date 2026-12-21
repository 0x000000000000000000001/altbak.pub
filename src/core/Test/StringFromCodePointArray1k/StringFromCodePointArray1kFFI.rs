// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn from_code_points(cps: &[char]) -> String {
    let mut out = String::with_capacity(cps.len());
    for &c in cps {
        out.push(c);
    }
    out
}

pub fn Test_StringFromCodePointArray1kFFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let mut sample = "a😀é".repeat(n.max(0) as usize);
        sample.push('z');
        let cps: std::rc::Rc<Vec<char>> = std::rc::Rc::new(sample.chars().collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let out = from_code_points(&cps);
            out.chars().fold(0_i64, |acc, c| acc + (c as u32) as i64)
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
