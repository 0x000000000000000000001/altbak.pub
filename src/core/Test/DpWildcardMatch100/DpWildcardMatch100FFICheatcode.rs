// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_dp_wildcard_match_100_cheat {
    pub fn build_pairs(pair_count: usize) -> Vec<(Vec<i32>, Vec<i32>)> {
        let mut pairs = Vec::with_capacity(pair_count);
        for s in 0..pair_count as i32 {
            let mut txt = Vec::with_capacity(100);
            for i in 0..100_i32 {
                txt.push(2 + (i * 3 + s) % 4);
            }
            let mut pat = Vec::with_capacity(66);
            for j in 0..66_i32 {
                let v = if j == 65 || j % 11 == 0 {
                    0
                } else if j % 7 == 0 {
                    1
                } else {
                    2 + (j * 3 + s + if s % 3 == 0 && j == 50 { 1 } else { 0 }) % 4
                };
                pat.push(v);
            }
            pairs.push((txt, pat));
        }
        pairs
    }

    fn wc_match(t: &[i32], p: &[i32]) -> bool {
        let n = t.len();
        let m = p.len();
        let mut prev = vec![false; m + 1];
        let mut curr = vec![false; m + 1];
        prev[0] = true;
        let mut j = 1;
        while j <= m && p[j - 1] == 0 {
            prev[j] = true;
            j += 1;
        }
        for i in 1..=n {
            curr[0] = false;
            let tc = t[i - 1];
            for col in 1..=m {
                let pc = p[col - 1];
                if pc == 0 {
                    curr[col] = prev[col] || curr[col - 1];
                } else if pc == 1 || pc == tc {
                    curr[col] = prev[col - 1];
                } else {
                    curr[col] = false;
                }
            }
            std::mem::swap(&mut prev, &mut curr);
        }
        prev[m]
    }

    pub fn run(pairs: &[(Vec<i32>, Vec<i32>)], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(pairs.len());
        let mut acc = 0_i64;
        for (txt, pat) in &pairs[..k] {
            acc = acc * 2 + if wc_match(txt, pat) { 1 } else { 0 };
        }
        acc
    }
}

pub fn Test_DpWildcardMatch100FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let pairs = std::rc::Rc::new(ffi_impl_dp_wildcard_match_100_cheat::build_pairs(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_dp_wildcard_match_100_cheat::run(&pairs, count)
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
