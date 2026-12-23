// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn fold_map_string<A, F>(f: F, values: &[A]) -> String
where
    F: Fn(&A) -> String,
{
    let mut acc = String::new();
    for value in values {
        acc.push_str(&f(value));
    }
    acc
}

fn checksum(s: &str) -> i64 {
    s.chars().fold(0_i64, |acc, r| acc + (r as i64))
}

pub fn Test_FoldableFoldMapString100FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((1..=n).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &input[..(count.max(0) as usize).min(input.len())];
            let out = fold_map_string(|&x| format!("{},", x), slice);
            checksum(&out)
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
