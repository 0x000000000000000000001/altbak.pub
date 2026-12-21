// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_num_mat_mul_24_ffi {
    pub fn build_matrices(n: usize) -> (Vec<f64>, Vec<f64>) {
        let total = n * n;
        let a = (0..total)
            .map(|i| (((i as i32) * 13 + 5).rem_euclid(23) as f64) * 0.25)
            .collect();
        let b = (0..total)
            .map(|i| (((i as i32) * 19 + 7).rem_euclid(29) as f64) * 0.25)
            .collect();
        (a, b)
    }

    pub fn run(n: usize, a: &[f64], b: &[f64]) -> i64 {
        if a.len() < n * n || b.len() < n * n {
            return 0;
        }
        let c: Vec<f64> = (0..n)
            .flat_map(|i| {
                (0..n).map(move |j| {
                    (0..n).fold(0.0_f64, |acc, k| acc + a[i * n + k] * b[k * n + j])
                })
            })
            .collect();
        let s = c.iter().fold(0.0_f64, |acc, &v| acc + v);
        ((s * 10.0).floor() as i64).rem_euclid(1_000_003)
    }
}

pub fn Test_NumMatMul24FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let n0 = n.max(0) as usize;
        let (a, b) = test_num_mat_mul_24_ffi::build_matrices(n0);
        let a = std::rc::Rc::new(a);
        let b = std::rc::Rc::new(b);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(n0);
            test_num_mat_mul_24_ffi::run(k, &a, &b)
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
