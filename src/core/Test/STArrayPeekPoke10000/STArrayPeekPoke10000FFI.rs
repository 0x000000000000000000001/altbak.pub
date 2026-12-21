// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn run_st<A, F>(f: F) -> A
where
    F: FnOnce() -> A,
{
    f()
}

fn foldl<A, B, F>(f: F, initial: B, values: &[A]) -> B
where
    F: Fn(B, &A) -> B,
{
    let mut acc = initial;
    for value in values {
        acc = f(acc, value);
    }
    acc
}

pub fn Test_STArrayPeekPoke10000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((1..=n).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(input.len());
            let updated = run_st(|| {
                let arr = std::cell::RefCell::new(input[..k].to_vec());
                let peek = |i: usize| {
                    let arr_ref = &arr;
                    move || -> Option<i64> { arr_ref.borrow().get(i).copied() }
                };
                let poke = |i: usize, v: i64| {
                    let arr_ref = &arr;
                    move || -> bool {
                        let mut borrow = arr_ref.borrow_mut();
                        if i < borrow.len() {
                            borrow[i] = v;
                            true
                        } else {
                            false
                        }
                    }
                };
                for i in 0..k {
                    if let Some(v) = peek(i)() {
                        poke(i, v + 1)();
                    }
                }
                arr.into_inner()
            });
            let (_idx, total) = foldl(
                |(idx, total), &v| (idx + 1, total + (1 + (idx % 2)) * v),
                (0_i64, 0_i64),
                &updated,
            );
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
