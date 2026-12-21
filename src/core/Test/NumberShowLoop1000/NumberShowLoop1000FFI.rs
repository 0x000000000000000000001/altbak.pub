// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn bench_foldl<A, B, F>(f: F, initial: B, values: &[A]) -> B
where
    F: Fn(B, &A) -> B,
{
    let mut acc = initial;
    for value in values {
        acc = f(acc, value);
    }
    acc
}

fn show_number(x: f64) -> String {
    let mut s = x.to_string();
    if !s.contains('.') && !s.contains('e') && !s.contains('E') {
        s.push_str(".0");
    }
    s
}

pub fn Test_NumberShowLoop1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let nums: std::rc::Rc<Vec<f64>> = std::rc::Rc::new(
            (0..len as i64)
                .map(|i| match i % 4 {
                    0 => (i % 97) as f64 + 0.25,
                    1 => -(((i % 53) + 1) as f64 + 0.5),
                    2 => ((i % 89) + 1) as f64,
                    _ => (i % 41) as f64 + 0.75,
                })
                .collect(),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &nums[..(count.max(0) as usize).min(nums.len())];
            bench_foldl(|acc, &x| acc + show_number(x).len() as i64, 0_i64, slice)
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
