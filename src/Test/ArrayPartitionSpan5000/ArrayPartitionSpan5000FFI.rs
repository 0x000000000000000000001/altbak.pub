// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_array_partition_span {
    fn partition<F>(pred: F, xs: &[i64]) -> (Vec<i64>, Vec<i64>)
    where
        F: Fn(i64) -> bool,
    {
        let mut yes = Vec::with_capacity(xs.len() / 2);
        let mut no = Vec::with_capacity(xs.len());
        for &x in xs {
            if pred(x) {
                yes.push(x);
            } else {
                no.push(x);
            }
        }
        (yes, no)
    }

    pub(super) fn run(xs: &[i64], count: usize) -> i64 {
        let k = count.min(xs.len());
        let (yes, no) = partition(|x| x % 3 == 0, &xs[..k]);
        let indexed: Vec<i64> = yes
            .iter()
            .enumerate()
            .map(|(i, &x)| (x + (i as i64) * 2) % 1_000_003)
            .collect();
        let split = no.iter().take_while(|&&x| x < 4500).count();
        let rev: Vec<i64> = no[..split].iter().rev().copied().collect();
        let s1 = indexed.iter().fold(0_i64, |acc, &x| (acc + x) % 1_000_003);
        let s2 = rev.iter().fold(0_i64, |acc, &x| (acc + x) % 1_000_003);
        (s1 + s2 + ((no.len() - split) as i64)) % 1_000_003
    }
}

pub fn Test_ArrayPartitionSpan5000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let xs: std::rc::Rc<Vec<i64>> = std::rc::Rc::new(
            (0..len).map(|i| ((i as i64) * 41 + 7) % 5000).collect(),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_array_partition_span::run(&xs, count.max(0) as usize)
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
