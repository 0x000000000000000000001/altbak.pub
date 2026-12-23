// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

#[derive(Clone, Copy)]
struct RecLoopState {
    i: i64,
    a: i64,
    b: i64,
}

enum RecStep<S, R> {
    Loop(S),
    Done(R),
}

fn tail_rec_m_either<S, R, E, F>(f: F, mut st: S) -> Result<R, E>
where
    F: Fn(S) -> Result<RecStep<S, R>, E>,
{
    loop {
        match f(st)? {
            RecStep::Loop(next) => st = next,
            RecStep::Done(val) => return Ok(val),
        }
    }
}

fn trme_step(n: i64, st: RecLoopState) -> Result<RecStep<RecLoopState, i64>, ()> {
    if st.i >= n {
        return Ok(RecStep::Done((st.a * 7 + st.b * 13) % 1000003));
    }
    if st.a < 0 {
        return Err(());
    }
    Ok(RecStep::Loop(RecLoopState {
        i: st.i + 1,
        a: (st.a + st.b + st.i) % 1000003,
        b: (st.b * 3 + st.a + 1) % 1000003,
    }))
}

pub fn Test_TailRecMEither10000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            tail_rec_m_either(|st| trme_step(count, st), RecLoopState { i: 0, a: 1, b: 2 })
                .unwrap_or(-1)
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
