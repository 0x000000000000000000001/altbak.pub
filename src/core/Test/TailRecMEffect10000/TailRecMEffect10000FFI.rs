// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_tail_rec_m_effect {
    use std::cell::Cell;

    pub(super) enum Step<A, B> {
        Loop(A),
        Done(B),
    }

    pub(super) fn tail_rec_m<A, B, F>(f: F, initial: A) -> B
    where
        F: Fn(A) -> Step<A, B>,
    {
        let mut cur = initial;
        loop {
            match f(cur) {
                Step::Loop(next) => cur = next,
                Step::Done(result) => return result,
            }
        }
    }

    pub(super) fn run(count: i64) -> i64 {
        let state = Cell::new(1_i64);
        tail_rec_m(
            |i| {
                if i >= count {
                    Step::Done(state.get())
                } else {
                    let v = state.get();
                    state.set((v * 3 + i + 7) % 1_000_003);
                    Step::Loop(i + 1)
                }
            },
            0_i64,
        )
    }
}

pub fn Test_TailRecMEffect10000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_tail_rec_m_effect::run(count)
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
