// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_num_dot_product_5000_ffi {
    fn dot_and_norm(xs: &[f64], ys: &[f64]) -> f64 {
        let (dot, sx, sy) = xs
            .iter()
            .zip(ys.iter())
            .fold((0.0_f64, 0.0_f64, 0.0_f64), |(dot, sx, sy), (&a, &b)| {
                (dot + a * b, sx + a * a, sy + b * b)
            });
        dot / (sx.sqrt() * sy.sqrt() + 1.0) + dot * 0.001
    }

    fn taxed_sum(rate: f64, xs: &[f64]) -> f64 {
        xs.iter().fold(0.0_f64, |acc, &a| acc + a * rate + 0.25)
    }

    pub fn build_vectors(n: usize) -> (Vec<f64>, Vec<f64>) {
        let xs = (0..n)
            .map(|i| (((i as i32) * 17 + 3).rem_euclid(97) as f64) * 0.125 + 0.5)
            .collect();
        let ys = (0..n)
            .map(|i| (((i as i32) * 31 + 7).rem_euclid(89) as f64) * 0.125 + 0.25)
            .collect();
        (xs, ys)
    }

    pub fn run(a: &[f64], b: &[f64]) -> i64 {
        let r1 = dot_and_norm(a, b);
        let r2 = dot_and_norm(b, a);
        let r3 = taxed_sum(1.07, a) + taxed_sum(1.13, b);
        (((r1 + r2 + r3 * 0.01) * 100.0).floor() as i64).rem_euclid(1_000_003)
    }
}

pub fn Test_NumDotProduct5000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let (xs, ys) = test_num_dot_product_5000_ffi::build_vectors(n.max(0) as usize);
        let xs = std::rc::Rc::new(xs);
        let ys = std::rc::Rc::new(ys);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(xs.len());
            test_num_dot_product_5000_ffi::run(&xs[..k], &ys[..k])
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
