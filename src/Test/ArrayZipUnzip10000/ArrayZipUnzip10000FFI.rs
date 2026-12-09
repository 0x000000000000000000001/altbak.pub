// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

#[derive(Clone, Copy)]
struct Pair<A, B> {
    fst: A,
    snd: B,
}

fn zip_arrays<A: Copy, B: Copy>(xs: &[A], ys: &[B]) -> Vec<Pair<A, B>> {
    let n = xs.len().min(ys.len());
    let mut out = Vec::with_capacity(n);
    for i in 0..n {
        out.push(Pair { fst: xs[i], snd: ys[i] });
    }
    out
}

fn unzip_arrays<A: Copy, B: Copy>(ps: &[Pair<A, B>]) -> (Vec<A>, Vec<B>) {
    let mut left = Vec::with_capacity(ps.len());
    let mut right = Vec::with_capacity(ps.len());
    for p in ps {
        left.push(p.fst);
        right.push(p.snd);
    }
    (left, right)
}

fn foldl<A, B, F>(f: F, initial: B, values: &[A]) -> B
where
    F: Fn(B, &A) -> B,
{
    let mut acc = initial;
    for value in values {
        acc = f(acc, value);
    }
    acc
}

fn weighted_checksum(values: &[i64]) -> i64 {
    let (_idx, total) = foldl(
        |(idx, total), &value| (idx + 1, total + (1 + (idx % 2)) * value),
        (0_i64, 0_i64),
        values,
    );
    total
}

pub fn Test_ArrayZipUnzip10000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let xs: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((1..=len as i64).collect());
        let ys: std::rc::Rc<Vec<i64>> =
            std::rc::Rc::new((1..=len as i64).map(|v| (v % 500) + 1).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(xs.len());
            let (l, r) = unzip_arrays(&zip_arrays(&xs[..k], &ys[..k]));
            weighted_checksum(&l) + weighted_checksum(&r)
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
