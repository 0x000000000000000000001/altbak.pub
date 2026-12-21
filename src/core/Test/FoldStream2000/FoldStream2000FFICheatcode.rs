// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_fold_stream_2000_ffi_cheatcode {
    #[inline(always)]
    fn ps_mod(a: i64, b: i32) -> i32 {
        a.rem_euclid(b as i64) as i32
    }

    pub fn run(rounds0: i32, len: i32) -> i64 {
        let rounds = std::hint::black_box(rounds0);
        let mut acc: i32 = 0;

        for _ in 0..rounds {
            let mut sum: i32 = 0;
            let mut count: i32 = 0;
            let mut w_idx: i32 = 0;
            let mut w_acc: i32 = 0;
            let mut empty = true;
            let mut lo: i32 = 0;
            let mut hi: i32 = 0;

            for k in 0..len {
                let v = ps_mod((k as i64) * 13 + acc as i64 + 7, 1009);
                if v % 3 == 0 || v % 7 == 0 {
                    continue;
                }
                let a = ps_mod((v as i64) * 5 + 11, 10_007);
                sum = ps_mod(sum as i64 + a as i64, 1_000_003);
                count += 1;
                w_acc = ps_mod(w_acc as i64 + (a as i64) * ((w_idx % 17) as i64 + 1), 1_000_003);
                w_idx += 1;
                if empty {
                    empty = false;
                    lo = a;
                    hi = a;
                } else {
                    if a < lo {
                        lo = a;
                    }
                    if a > hi {
                        hi = a;
                    }
                }
            }
            let res = ps_mod(
                sum as i64 + (count as i64) * 17 + (w_acc as i64) * 3 + (hi - lo) as i64,
                1_000_003,
            );
            acc = ps_mod(acc as i64 + res as i64, 1_000_003);
        }
        acc as i64
    }
}

pub fn Test_FoldStream2000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let rounds = 40_i32;
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |len: i64| -> i64 {
            test_fold_stream_2000_ffi_cheatcode::run(rounds, len as i32)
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
