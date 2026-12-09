// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_dp_wildcard_match_100 {
    pub fn build_pairs(pair_count: usize) -> Vec<(Vec<i32>, Vec<i32>)> {
        (0..pair_count as i32)
            .map(|seed| {
                let txt = (0..100_i32)
                    .map(|i| 2 + (i * 3 + seed).rem_euclid(4))
                    .collect();
                let pat = (0..66_i32)
                    .map(|j| {
                        if j == 65 || j.rem_euclid(11) == 0 {
                            0
                        } else if j.rem_euclid(7) == 0 {
                            1
                        } else {
                            let bump = if seed.rem_euclid(3) == 0 && j == 50 {
                                1
                            } else {
                                0
                            };
                            2 + (j * 3 + seed + bump).rem_euclid(4)
                        }
                    })
                    .collect();
                (txt, pat)
            })
            .collect()
    }

    fn init_row(pat: &[i32]) -> Vec<bool> {
        let mut row = Vec::with_capacity(pat.len() + 1);
        row.push(true);
        let (_, row) = pat.iter().fold((true, row), |(all_stars, mut acc), &pc| {
            let ok = all_stars && pc == 0;
            acc.push(ok);
            (ok, acc)
        });
        row
    }

    fn step_row(tc: i32, pat: &[i32], prev: &[bool]) -> Vec<bool> {
        let mut row = Vec::with_capacity(pat.len() + 1);
        row.push(false);
        let (_, row) = pat.iter().enumerate().fold((false, row), |(left, mut acc), (idx, &pc)| {
            let ok = if pc == 0 {
                prev[idx + 1] || left
            } else if pc == 1 || pc == tc {
                prev[idx]
            } else {
                false
            };
            acc.push(ok);
            (ok, acc)
        });
        row
    }

    fn wildcard_match(text: &[i32], pat: &[i32]) -> bool {
        let final_row = text.iter().fold(init_row(pat), |prev, &tc| step_row(tc, pat, &prev));
        *final_row.last().unwrap_or(&false)
    }

    pub fn run(pairs: &[(Vec<i32>, Vec<i32>)], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(pairs.len());
        pairs[..k].iter().fold(0_i64, |acc, (txt, pat)| {
            acc * 2 + if wildcard_match(txt, pat) { 1 } else { 0 }
        })
    }
}

pub fn Test_DpWildcardMatch100FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let pairs = std::rc::Rc::new(ffi_impl_dp_wildcard_match_100::build_pairs(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_dp_wildcard_match_100::run(&pairs, count)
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
