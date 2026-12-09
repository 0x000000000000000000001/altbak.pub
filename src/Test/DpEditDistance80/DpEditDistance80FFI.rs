// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_dp_edit_distance_80 {
    pub fn mk_codes(seed: i32, len: usize) -> Vec<i32> {
        (0..len)
            .map(|i| 97 + ((i as i32) * seed + 7).rem_euclid(13))
            .collect()
    }

    fn next_row(i: i32, ca: i32, b: &[i32], prev: &[i32]) -> Vec<i32> {
        let mut init = Vec::with_capacity(b.len() + 1);
        init.push(i);
        let (_, row) = b.iter().enumerate().fold((i, init), |(left, mut acc), (idx, &cb)| {
            let diag = prev[idx];
            let up = prev[idx + 1];
            let cost = if ca == cb {
                diag
            } else {
                1 + diag.min(up.min(left))
            };
            acc.push(cost);
            (cost, acc)
        });
        row
    }

    fn edit_distance(a: &[i32], b: &[i32]) -> i64 {
        let init_row: Vec<i32> = (0..=b.len() as i32).collect();
        let final_row = a.iter().enumerate().fold(init_row, |prev, (idx, &ca)| {
            next_row((idx + 1) as i32, ca, b, &prev)
        });
        *final_row.last().unwrap_or(&0) as i64
    }

    pub fn run(a: &[i32], b: &[i32], c: &[i32], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(a.len());
        let sa = &a[..k];
        let sb = &b[..k];
        let sc = &c[..k];
        let d1 = edit_distance(sa, sb);
        let d2 = edit_distance(sb, sc);
        let d3 = edit_distance(sa, sc);
        d1 * 10000 + d2 * 100 + d3
    }
}

pub fn Test_DpEditDistance80FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let a = std::rc::Rc::new(ffi_impl_dp_edit_distance_80::mk_codes(5, len));
        let b = std::rc::Rc::new(ffi_impl_dp_edit_distance_80::mk_codes(9, len));
        let c = std::rc::Rc::new(ffi_impl_dp_edit_distance_80::mk_codes(11, len));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_dp_edit_distance_80::run(&a, &b, &c, count)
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
