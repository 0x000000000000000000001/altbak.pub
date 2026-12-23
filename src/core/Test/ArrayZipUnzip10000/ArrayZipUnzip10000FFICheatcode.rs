// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

#[derive(Clone, Copy)]
struct Pair {
    fst: i64,
    snd: i64,
}

pub fn Test_ArrayZipUnzip10000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut xs = Vec::with_capacity(len);
        let mut ys = Vec::with_capacity(len);
        for i in 0..len {
            let v = (i + 1) as i64;
            xs.push(v);
            ys.push((v % 500) + 1);
        }
        let xs = std::rc::Rc::new(xs);
        let ys = std::rc::Rc::new(ys);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(xs.len());
            let mut zipped = Vec::with_capacity(k);
            for i in 0..k {
                zipped.push(Pair { fst: xs[i], snd: ys[i] });
            }
            let mut left = Vec::with_capacity(k);
            let mut right = Vec::with_capacity(k);
            for p in &zipped {
                left.push(p.fst);
                right.push(p.snd);
            }
            let mut total = 0_i64;
            for i in 0..k {
                total += (1 + ((i as i64) & 1)) * (left[i] + right[i]);
            }
            total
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
