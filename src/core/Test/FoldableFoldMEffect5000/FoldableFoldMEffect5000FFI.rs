// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_foldable_fold_m_effect {
    use std::cell::Cell;

    fn for_e<F>(lo: i64, hi: i64, f: F)
    where
        F: Fn(i64),
    {
        for i in lo..hi {
            f(i);
        }
    }

    fn foreach_e<T, F>(xs: &[T], f: F)
    where
        F: Fn(&T),
    {
        for x in xs {
            f(x);
        }
    }

    fn fold_m_result<T, A, E, F>(f: F, init: A, xs: &[T]) -> Result<A, E>
    where
        F: Fn(A, &T) -> Result<A, E>,
    {
        let mut acc = init;
        for x in xs {
            acc = f(acc, x)?;
        }
        Ok(acc)
    }

    fn fold_m_eff<T, A, F>(f: F, init: A, xs: &[T]) -> A
    where
        F: Fn(A, &T) -> A,
    {
        let mut acc = init;
        for x in xs {
            acc = f(acc, x);
        }
        acc
    }

    pub(super) fn run(xs: &[i64], count: usize) -> i64 {
        let k = count.min(xs.len());
        let slice = &xs[..k];
        let state = Cell::new(0_i64);
        for_e(0, k as i64, |i| {
            state.set((state.get() + i * 3) % 1_000_003);
        });
        foreach_e(slice, |&x| {
            state.set((state.get() + x) % 1_000_003);
        });
        let e_res = match fold_m_result(
            |acc, &x| {
                if x < 0 {
                    Err("neg")
                } else {
                    Ok((acc + x * 5) % 1_000_003)
                }
            },
            0_i64,
            slice,
        ) {
            Ok(v) => v,
            Err(_) => -1,
        };
        let eff_res = fold_m_eff(
            |acc, &x| {
                let cur = state.get();
                (acc + x + (cur % 17)) % 1_000_003
            },
            0_i64,
            slice,
        );
        let final_ref = state.get();
        (e_res + eff_res + final_ref) % 1_000_003
    }
}

pub fn Test_FoldableFoldMEffect5000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let xs: std::rc::Rc<Vec<i64>> = std::rc::Rc::new(
            (0..len).map(|i| ((i as i64) * 23 + 7) % 997).collect(),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_foldable_fold_m_effect::run(&xs, count.max(0) as usize)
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
