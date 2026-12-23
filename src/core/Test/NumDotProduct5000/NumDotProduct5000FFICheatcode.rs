// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_num_dot_product_5000_ffi_cheatcode {
    #[inline(always)]
    fn c_dot_norm(a: &[f64], b: &[f64]) -> f64 {
        let mut dot = 0.0_f64;
        let mut sx = 0.0_f64;
        let mut sy = 0.0_f64;
        for i in 0..a.len() {
            let ai = a[i];
            let bi = b[i];
            dot += ai * bi;
            sx += ai * ai;
            sy += bi * bi;
        }
        dot / (sx.sqrt() * sy.sqrt() + 1.0) + dot * 0.001
    }

    #[inline(always)]
    fn c_taxed(rate: f64, a: &[f64]) -> f64 {
        let mut acc = 0.0_f64;
        for &ai in a {
            acc += ai * rate + 0.25;
        }
        acc
    }

    pub fn build_vectors(n: usize) -> (Vec<f64>, Vec<f64>) {
        let mut xs = Vec::with_capacity(n);
        let mut ys = Vec::with_capacity(n);
        for i in 0..n {
            xs.push((((i as i32) * 17 + 3).rem_euclid(97) as f64) * 0.125 + 0.5);
            ys.push((((i as i32) * 31 + 7).rem_euclid(89) as f64) * 0.125 + 0.25);
        }
        (xs, ys)
    }

    pub fn run(a: &[f64], b: &[f64]) -> i64 {
        let r1 = c_dot_norm(a, b);
        let r2 = c_dot_norm(b, a);
        let r3 = c_taxed(1.07, a) + c_taxed(1.13, b);
        (((r1 + r2 + r3 * 0.01) * 100.0).floor() as i64).rem_euclid(1_000_003)
    }
}

pub fn Test_NumDotProduct5000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let (xs, ys) = test_num_dot_product_5000_ffi_cheatcode::build_vectors(n.max(0) as usize);
        let xs = std::rc::Rc::new(xs);
        let ys = std::rc::Rc::new(ys);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(xs.len());
            test_num_dot_product_5000_ffi_cheatcode::run(&xs[..k], &ys[..k])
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
