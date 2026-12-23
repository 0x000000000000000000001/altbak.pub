// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_PureMutualRec1000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let mut total = 0_i64;
            for r in (1..=10_i64).rev() {
                let mut acc = r;
                let mut state = 0_u8;
                let mut n = count;
                while n > 0 {
                    match state {
                        0 => {
                            acc = (acc + n) % 1_000_003;
                            state = 1;
                        }
                        1 => {
                            acc = (acc + n * 2 + 1) % 1_000_003;
                            state = 2;
                        }
                        _ => {
                            acc = (acc + (n % 17) + 3) % 1_000_003;
                            state = 0;
                        }
                    }
                    n -= 1;
                }
                total += acc;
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
