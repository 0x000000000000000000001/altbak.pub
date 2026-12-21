// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_dp_matrix_chain_40_cheat {
    const MOD: i64 = 1_000_003;

    pub fn build_dims(n: usize) -> Vec<i32> {
        let mut dims = Vec::with_capacity(n + 1);
        for i in 0..=n {
            dims.push(5 + ((i as i32) * 17 + 11) % 43);
        }
        dims
    }

    pub fn run(dims: &[i32], count: i64) -> i64 {
        let max_n = dims.len().saturating_sub(1);
        let n = (count.max(0) as usize).min(max_n);
        if n <= 1 {
            return 0;
        }
        let mut dp = vec![0_i32; n * n];
        for cl in 2..=n {
            for i in 0..=(n - cl) {
                let j = i + cl - 1;
                let mut best = 1_000_000_000_i32;
                let di = dims[i];
                let dj1 = dims[j + 1];
                let row_i = i * n;
                for k in i..j {
                    let cost = dp[row_i + k] + dp[(k + 1) * n + j] + di * dims[k + 1] * dj1;
                    if cost < best {
                        best = cost;
                    }
                }
                dp[row_i + j] = best;
            }
        }
        (dp[n - 1] as i64) % MOD
    }
}

pub fn Test_DpMatrixChain40FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let dims = std::rc::Rc::new(ffi_impl_dp_matrix_chain_40_cheat::build_dims(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_dp_matrix_chain_40_cheat::run(&dims, count)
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
