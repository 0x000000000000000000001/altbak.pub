// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_set_ops {
    pub(super) struct Fixtures {
        pub(super) as_vec: Vec<usize>,
        pub(super) bs_vec: Vec<usize>,
        pub(super) qs_vec: Vec<usize>,
    }

    pub(super) fn build_fixtures(size: usize) -> Fixtures {
        let mut as_vec = Vec::with_capacity(size);
        let mut bs_vec = Vec::with_capacity(size);
        let mut qs_vec = Vec::with_capacity(size);
        for i in 0..size {
            as_vec.push((i * 37 + 11) % 1500);
            bs_vec.push(500 + (i * 43 + 7) % 1500);
            qs_vec.push((i * 29) % 2200);
        }
        Fixtures {
            as_vec,
            bs_vec,
            qs_vec,
        }
    }

    pub(super) fn run(fx: &Fixtures, count: usize) -> i64 {
        let k = count.min(fx.as_vec.len());
        let mut sa = [0_u8; 2200];
        let mut sb = [0_u8; 2200];
        for i in 0..k {
            sa[fx.as_vec[i]] = 1;
            sb[fx.bs_vec[i]] = 1;
        }
        let mut su_size = 0_i64;
        let mut s1 = 0_i64;
        let mut s2 = 0_i64;
        for x in 0..2200 {
            if (sa[x] | sb[x]) != 0 {
                su_size += 1;
            }
            if sa[x] != 0 {
                if sb[x] != 0 {
                    s1 = (s1 + x as i64) % 1_000_003;
                } else {
                    s2 = (s2 + x as i64) % 1_000_003;
                }
            }
        }
        let mut hits = 0_i64;
        for i in 0..k {
            let x = fx.qs_vec[i];
            if (sa[x] | sb[x]) != 0 {
                hits += 1;
            }
        }
        (hits * 13 + s1 + s2 + su_size) % 1_000_003
    }
}

pub fn Test_SetOps1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let fx = std::rc::Rc::new(imp_set_ops::build_fixtures(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_set_ops::run(&fx, count.max(0) as usize)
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
