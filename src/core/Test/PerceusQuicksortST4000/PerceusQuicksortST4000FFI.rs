// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_perceus_quicksort_st_4000 {
    const MOD: i64 = 1_000_003;

    pub fn build_input(n: usize) -> Vec<i32> {
        let (_, vals) = (0..n).fold((12345_i32, Vec::with_capacity(n)), |(seed, mut acc), _| {
            let next = (seed * 11035 + 12345).rem_euclid(65521);
            acc.push(next);
            (next, acc)
        });
        vals
    }

    fn qsort_fp(xs: &[i32]) -> Vec<i32> {
        if xs.len() <= 1 {
            return xs.to_vec();
        }
        let pivot = xs[xs.len() / 2];
        let (lt, eq, gt) = xs.iter().copied().fold(
            (Vec::new(), Vec::new(), Vec::new()),
            |(mut lt, mut eq, mut gt), v| {
                if v < pivot {
                    lt.push(v);
                } else if v > pivot {
                    gt.push(v);
                } else {
                    eq.push(v);
                }
                (lt, eq, gt)
            },
        );
        let left = qsort_fp(&lt);
        let right = qsort_fp(&gt);
        left.into_iter()
            .chain(eq.into_iter())
            .chain(right.into_iter())
            .collect()
    }

    pub fn checksum(xs: &[i32]) -> i64 {
        xs.iter().enumerate().fold(0_i64, |acc, (i, &v)| {
            (acc * 31 + v as i64 + i as i64).rem_euclid(MOD)
        })
    }

    pub fn run(input: &[i32], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(input.len());
        let sorted = qsort_fp(&input[..k]);
        checksum(&sorted)
    }
}

pub fn Test_PerceusQuicksortST4000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input = std::rc::Rc::new(ffi_impl_perceus_quicksort_st_4000::build_input(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_perceus_quicksort_st_4000::run(&input, count)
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
