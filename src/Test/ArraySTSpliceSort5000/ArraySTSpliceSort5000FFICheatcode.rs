// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_array_st_splice_sort {
    fn splice_in_place(a: &mut Vec<i64>, start: isize, del: isize, ins: &[i64]) {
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
        let old_len = a.len();
        let ins_len = ins.len();
        if ins_len > d {
            let diff = ins_len - d;
            a.resize(old_len + diff, 0);
            a.copy_within(s + d..old_len, s + ins_len);
        } else if ins_len < d {
            a.copy_within(s + d..old_len, s + ins_len);
            a.truncate(old_len - (d - ins_len));
        }
        a[s..s + ins_len].copy_from_slice(ins);
    }

    pub(super) fn run(xs: &[i64], count: usize) -> i64 {
        let k = count.min(xs.len());
        let mut st = Vec::with_capacity(k + 64);
        st.extend_from_slice(&xs[..k]);
        for i in 0..50_i64 {
            let idx = i * 50;
            splice_in_place(&mut st, idx as isize, 2, &[idx + 1, idx + 2, idx + 3]);
        }
        splice_in_place(&mut st, -5, 2, &[999, 998]);
        splice_in_place(&mut st, 999_999, 5, &[777]);
        for i in 0..500_usize {
            let pos = i * 7;
            if pos < st.len() {
                st[pos] = ((i as i64) * 53 + 11) % 1000;
            }
        }
        st.push(42);
        st.sort_unstable();
        let mut acc = 0_i64;
        for &x in &st {
            acc = (acc * 3 + x) % 1_000_003;
        }
        acc
    }
}

pub fn Test_ArraySTSpliceSort5000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut xs = Vec::with_capacity(len);
        for i in 0..len {
            xs.push(((i as i64) * 79 + 17) % 5000);
        }
        let xs = std::rc::Rc::new(xs);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_array_st_splice_sort::run(&xs, count.max(0) as usize)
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
