// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_num_mat_mul_24_ffi_cheatcode {
    pub fn build_matrices(n: usize) -> (Vec<f64>, Vec<f64>) {
        let total = n * n;
        let mut a = Vec::with_capacity(total);
        let mut b = Vec::with_capacity(total);
        for i in 0..total {
            a.push((((i as i32) * 13 + 5).rem_euclid(23) as f64) * 0.25);
            b.push((((i as i32) * 19 + 7).rem_euclid(29) as f64) * 0.25);
        }
        (a, b)
    }

    pub fn run(n: usize, a: &[f64], b: &[f64]) -> i64 {
        if a.len() < n * n || b.len() < n * n {
            return 0;
        }
        let mut c = vec![0.0_f64; n * n];
        for i in 0..n {
            let row_i = i * n;
            for k in 0..n {
                let aik = a[row_i + k];
                let row_k = k * n;
                for j in 0..n {
                    c[row_i + j] += aik * b[row_k + j];
                }
            }
        }
        let mut s = 0.0_f64;
        for &v in &c {
            s += v;
        }
        ((s * 10.0).floor() as i64).rem_euclid(1_000_003)
    }
}

pub fn Test_NumMatMul24FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let n0 = n.max(0) as usize;
        let (a, b) = test_num_mat_mul_24_ffi_cheatcode::build_matrices(n0);
        let a = std::rc::Rc::new(a);
        let b = std::rc::Rc::new(b);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(n0);
            test_num_mat_mul_24_ffi_cheatcode::run(k, &a, &b)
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
