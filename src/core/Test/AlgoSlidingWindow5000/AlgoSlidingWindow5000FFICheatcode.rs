// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_algo_sliding_window_5000_ffi_cheatcode {
    pub fn build_xs(n: usize) -> Vec<i32> {
        let mut xs = Vec::with_capacity(n);
        for i in 0..n {
            xs.push(1 + ((i as i32) * 73 + 19).rem_euclid(1000));
        }
        xs
    }

    pub fn run(xs: &[i32]) -> i64 {
        let n = xs.len();
        let k = 64_usize;
        let mut deq = vec![0_usize; n];
        let mut hd = 0_usize;
        let mut tl = 0_usize;
        let mut s1: i64 = 0;

        for i in 0..n {
            let v = xs[i];
            if hd < tl && i >= k && deq[hd] <= i - k {
                hd += 1;
            }
            while tl > hd && xs[deq[tl - 1]] <= v {
                tl -= 1;
            }
            deq[tl] = i;
            tl += 1;
            if i + 1 >= k {
                s1 = (s1 + xs[deq[hd]] as i64) % 1_000_003;
            }
        }

        let mut stk = vec![0_usize; n + 1];
        let mut sp = 0_usize;
        let mut best: i64 = 0;
        for i in 0..=n {
            let h = if i < n { xs[i] } else { 0 };
            while sp > 0 && xs[stk[sp - 1]] > h {
                sp -= 1;
                let th = xs[stk[sp]] as i64;
                let width = if sp == 0 {
                    i as i64
                } else {
                    (i - stk[sp - 1] - 1) as i64
                };
                let area = th * width;
                if area > best {
                    best = area;
                }
            }
            stk[sp] = i;
            sp += 1;
        }
        (s1 + best) % 1_000_003
    }
}

pub fn Test_AlgoSlidingWindow5000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let xs = std::rc::Rc::new(test_algo_sliding_window_5000_ffi_cheatcode::build_xs(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(xs.len());
            test_algo_sliding_window_5000_ffi_cheatcode::run(&xs[..k])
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
