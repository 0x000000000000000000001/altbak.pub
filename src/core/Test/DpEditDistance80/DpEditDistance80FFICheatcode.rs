// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_dp_edit_distance_80_cheat {
    pub fn mk_codes(seed: i32, len: usize) -> Vec<i32> {
        let mut out = Vec::with_capacity(len);
        for i in 0..len {
            out.push(97 + ((i as i32) * seed + 7) % 13);
        }
        out
    }

    fn edit_dist(a: &[i32], b: &[i32]) -> i64 {
        let m = a.len();
        let n = b.len();
        let mut prev = vec![0_i32; n + 1];
        let mut curr = vec![0_i32; n + 1];
        for j in 0..=n {
            prev[j] = j as i32;
        }
        for i in 1..=m {
            curr[0] = i as i32;
            let ca = a[i - 1];
            for j in 1..=n {
                let diag = prev[j - 1];
                if ca == b[j - 1] {
                    curr[j] = diag;
                } else {
                    let mut mn = if diag < prev[j] { diag } else { prev[j] };
                    if curr[j - 1] < mn {
                        mn = curr[j - 1];
                    }
                    curr[j] = 1 + mn;
                }
            }
            std::mem::swap(&mut prev, &mut curr);
        }
        prev[n] as i64
    }

    pub fn run(a: &[i32], b: &[i32], c: &[i32], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(a.len());
        let sa = &a[..k];
        let sb = &b[..k];
        let sc = &c[..k];
        let d1 = edit_dist(sa, sb);
        let d2 = edit_dist(sb, sc);
        let d3 = edit_dist(sa, sc);
        d1 * 10000 + d2 * 100 + d3
    }
}

pub fn Test_DpEditDistance80FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let a = std::rc::Rc::new(ffi_impl_dp_edit_distance_80_cheat::mk_codes(5, len));
        let b = std::rc::Rc::new(ffi_impl_dp_edit_distance_80_cheat::mk_codes(9, len));
        let c = std::rc::Rc::new(ffi_impl_dp_edit_distance_80_cheat::mk_codes(11, len));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_dp_edit_distance_80_cheat::run(&a, &b, &c, count)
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
