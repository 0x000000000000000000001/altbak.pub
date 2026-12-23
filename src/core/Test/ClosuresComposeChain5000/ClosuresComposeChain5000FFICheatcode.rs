// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_closures_compose_chain {
    #[derive(Clone, Copy)]
    pub(super) struct Stage {
        pub(super) a: i64,
        pub(super) b: i64,
        pub(super) c: i64,
    }

    pub(super) fn build_stages(size: usize) -> Vec<Stage> {
        let mut stages = Vec::with_capacity(size);
        for i in 0..size {
            let ii = i as i64;
            stages.push(Stage {
                a: (ii * 7 + 3) % 19 + 1,
                b: (ii * 13 + 5) % 97,
                c: (ii * 29 + 11) % 251,
            });
        }
        stages
    }

    pub(super) fn run(stages: &[Stage], count: usize) -> i64 {
        let k_len = count.min(stages.len());
        let mut acc = 7_i64;
        let mut k = 10_i64;
        while k > 0 {
            let mut x = acc + k;
            for i in 0..k_len {
                let s = stages[i];
                x = ((x * s.a + s.b) ^ s.c) & 1_048_575;
            }
            acc = (acc + x) % 1_000_003;
            k -= 1;
        }
        acc
    }
}

pub fn Test_ClosuresComposeChain5000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let stages = std::rc::Rc::new(imp_closures_compose_chain::build_stages(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_closures_compose_chain::run(&stages, count.max(0) as usize)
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
