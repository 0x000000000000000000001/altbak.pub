// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_StringFromCodePointArray1kFFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let mut sample = "a😀é".repeat(n.max(0) as usize);
        sample.push('z');
        let cps: std::rc::Rc<Vec<char>> = std::rc::Rc::new(sample.chars().collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let mut out = String::with_capacity(cps.len() * 3);
            for &c in cps.iter() {
                out.push(c);
            }
            let mut total = 0_i64;
            for c in out.chars() {
                total += (c as u32) as i64;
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
