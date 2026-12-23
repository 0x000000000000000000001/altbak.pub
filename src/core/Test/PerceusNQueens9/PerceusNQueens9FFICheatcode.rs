// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_perceus_nqueens_9_cheat {
    fn nq_solve(n: i32, row: usize, placed: &mut [i32]) -> i64 {
        if row as i32 == n {
            return 1;
        }
        let mut count = 0_i64;
        for q in 1..=n {
            let mut ok = true;
            for i in 0..row {
                let d = (row - i) as i32;
                let p = placed[i];
                if p == q || p == q + d || p == q - d {
                    ok = false;
                    break;
                }
            }
            if ok {
                placed[row] = q;
                count += nq_solve(n, row + 1, placed);
            }
        }
        count
    }

    pub fn run(count: i64) -> i64 {
        let n = count.max(0) as i32;
        if n <= 32 {
            let mut placed = [0_i32; 32];
            nq_solve(n, 0, &mut placed)
        } else {
            let mut placed = vec![0_i32; n as usize];
            nq_solve(n, 0, &mut placed)
        }
    }
}

pub fn Test_PerceusNQueens9FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_perceus_nqueens_9_cheat::run(count)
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
