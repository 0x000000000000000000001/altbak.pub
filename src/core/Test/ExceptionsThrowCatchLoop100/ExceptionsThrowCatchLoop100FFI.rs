// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

struct BenchExnError {
    message: String,
}

fn catch_exn<H, A>(handler: H, action: A) -> i64
where
    H: FnOnce(&BenchExnError) -> i64,
    A: FnOnce() -> i64,
{
    match std::panic::catch_unwind(std::panic::AssertUnwindSafe(action)) {
        Ok(value) => value,
        Err(payload) => match payload.downcast::<BenchExnError>() {
            Ok(err) => handler(&err),
            Err(payload) => std::panic::resume_unwind(payload),
        },
    }
}

fn throw_exn(message: &str) -> ! {
    std::panic::resume_unwind(Box::new(BenchExnError {
        message: message.to_owned(),
    }))
}

pub fn Test_ExceptionsThrowCatchLoop100FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let mut acc = 0_i64;
            for i in 1..=count {
                let l = catch_exn(|e| e.message.len() as i64, || throw_exn("boom"));
                acc += i + l;
            }
            acc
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
