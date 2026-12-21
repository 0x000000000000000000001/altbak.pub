// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn find_item<A: Copy, F>(p: F, xs: &[A]) -> Option<A>
where
    F: Fn(A) -> bool,
{
    for &x in xs {
        if p(x) {
            return Some(x);
        }
    }
    None
}

pub fn Test_FoldableFindLast10000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((1..=n.max(0)).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &input[..(count.max(0) as usize).min(input.len())];
            let a = find_item(|x| x == 9999, slice).unwrap_or(0);
            let b = find_item(|x| x == -1, slice).unwrap_or(-1);
            a + b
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
