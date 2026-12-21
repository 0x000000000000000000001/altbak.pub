// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

type Curried1 = Box<dyn FnOnce(i64) -> i64>;
type Curried2 = Box<dyn FnOnce(i64) -> Curried1>;
type Curried3 = Box<dyn FnOnce(i64) -> Curried2>;
type Curried4 = Box<dyn FnOnce(i64) -> Curried3>;

fn calc5_curried(a: i64) -> Curried4 {
    Box::new(move |b| {
        Box::new(move |c| {
            Box::new(move |d| Box::new(move |e| (a * 3 + b * 2 + c - d + e) % 1000003))
        })
    })
}

pub fn Test_FunctionsCurried5Loop10000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let f: fn(i64) -> Curried4 = calc5_curried;
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let mut acc = 1_i64;
            for i in 0..count.max(0) {
                acc = f(acc)(i + 1)(i % 17)(i % 7)((i % 13) + 1);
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
