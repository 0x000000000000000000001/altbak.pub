// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn step_a(n: i64, acc: i64) -> i64 {
    if n <= 0 {
        acc
    } else {
        step_b(n - 1, (acc + n) % 1_000_003)
    }
}

fn step_b(n: i64, acc: i64) -> i64 {
    if n <= 0 {
        acc
    } else {
        step_c(n - 1, (acc + n * 2 + 1) % 1_000_003)
    }
}

fn step_c(n: i64, acc: i64) -> i64 {
    if n <= 0 {
        acc
    } else {
        step_a(n - 1, (acc + (n % 17) + 3) % 1_000_003)
    }
}

fn run_rounds(r: i64, depth: i64, total: i64) -> i64 {
    if r <= 0 {
        total
    } else {
        run_rounds(r - 1, depth, total + step_a(depth, r))
    }
}

pub fn Test_PureMutualRec1000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            run_rounds(10, count, 0)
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
