// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_closures_compose_chain {
    #[derive(Clone, Copy)]
    pub(super) struct Stage {
        pub(super) a: i64,
        pub(super) b: i64,
        pub(super) c: i64,
    }

    pub(super) fn build_stages(size: usize) -> Vec<Stage> {
        (0..size)
            .map(|i| {
                let ii = i as i64;
                Stage {
                    a: (ii * 7 + 3) % 19 + 1,
                    b: (ii * 13 + 5) % 97,
                    c: (ii * 29 + 11) % 251,
                }
            })
            .collect()
    }

    fn run_ten(k: i64, f: &dyn Fn(i64) -> i64, acc: i64) -> i64 {
        if k <= 0 {
            acc
        } else {
            run_ten(k - 1, f, (acc + f(acc + k)) % 1_000_003)
        }
    }

    pub(super) fn run(stages: &[Stage], count: usize) -> i64 {
        let k = count.min(stages.len());
        let init: Box<dyn Fn(i64) -> i64> = Box::new(|x| x);
        let pipeline = stages[..k].iter().fold(init, |prev, &cfg| {
            Box::new(move |x| {
                let v = prev(x);
                ((v * cfg.a + cfg.b) ^ cfg.c) & 1_048_575
            })
        });
        run_ten(10, pipeline.as_ref(), 7)
    }
}

pub fn Test_ClosuresComposeChain5000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let stages = std::rc::Rc::new(ffi_closures_compose_chain::build_stages(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_closures_compose_chain::run(&stages, count.max(0) as usize)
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
