// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_perceus_quicksort_st_4000_cheat {
    const MOD: i64 = 1_000_003;

    pub fn build_input(n: usize) -> Vec<i32> {
        let mut out = Vec::with_capacity(n);
        let mut seed = 12345_i32;
        for _ in 0..n {
            seed = (seed * 11035 + 12345) % 65521;
            out.push(seed);
        }
        out
    }

    fn qs_sort(a: &mut [i32], lo: isize, hi: isize) {
        if lo >= hi {
            return;
        }
        let mid = ((lo + hi) >> 1) as usize;
        let hi_u = hi as usize;
        a.swap(mid, hi_u);
        let pivot = a[hi_u];
        let mut i = lo as usize;
        for j in (lo as usize)..hi_u {
            if a[j] <= pivot {
                a.swap(i, j);
                i += 1;
            }
        }
        a.swap(i, hi_u);
        qs_sort(a, lo, i as isize - 1);
        qs_sort(a, i as isize + 1, hi);
    }

    pub fn run(input: &[i32], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(input.len());
        let mut buf = input[..k].to_vec();
        if k > 1 {
            qs_sort(&mut buf, 0, (k - 1) as isize);
        }
        let mut acc = 0_i64;
        for (i, &v) in buf.iter().enumerate() {
            acc = (acc * 31 + v as i64 + i as i64) % MOD;
        }
        acc
    }
}

pub fn Test_PerceusQuicksortST4000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input = std::rc::Rc::new(ffi_impl_perceus_quicksort_st_4000_cheat::build_input(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_perceus_quicksort_st_4000_cheat::run(&input, count)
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
