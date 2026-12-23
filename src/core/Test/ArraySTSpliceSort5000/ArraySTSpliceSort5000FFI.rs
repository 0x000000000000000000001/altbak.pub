// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_array_st_splice_sort {
    fn splice(a: &[i64], start: isize, del: isize, ins: &[i64]) -> Vec<i64> {
        let n = a.len() as isize;
        let s = if start < 0 {
            (start + n).max(0) as usize
        } else {
            start.min(n) as usize
        };
        let d = if del < 0 {
            0
        } else {
            (del as usize).min(a.len() - s)
        };
        let mut out = Vec::with_capacity(a.len() - d + ins.len());
        out.extend_from_slice(&a[..s]);
        out.extend_from_slice(ins);
        out.extend_from_slice(&a[s + d..]);
        out
    }

    pub(super) fn run(xs: &[i64], count: usize) -> i64 {
        let k = count.min(xs.len());
        let mut st = xs[..k].to_vec();
        for i in 0..50_i64 {
            let idx = i * 50;
            st = splice(&st, idx as isize, 2, &[idx + 1, idx + 2, idx + 3]);
        }
        st = splice(&st, -5, 2, &[999, 998]);
        st = splice(&st, 999_999, 5, &[777]);
        for i in 0..500_usize {
            let pos = i * 7;
            if pos < st.len() {
                st[pos] = ((i as i64) * 53 + 11) % 1000;
            }
        }
        st.push(42);
        st.sort();
        st.iter().fold(0_i64, |acc, &x| (acc * 3 + x) % 1_000_003)
    }
}

pub fn Test_ArraySTSpliceSort5000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let xs: std::rc::Rc<Vec<i64>> = std::rc::Rc::new(
            (0..len).map(|i| ((i as i64) * 79 + 17) % 5000).collect(),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_array_st_splice_sort::run(&xs, count.max(0) as usize)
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
