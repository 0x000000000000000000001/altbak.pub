// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

enum LazyState<A> {
    Thunk(Option<Box<dyn FnOnce() -> A>>),
    Evaluated(A),
}

struct LazyVal<A>(std::rc::Rc<std::cell::RefCell<LazyState<A>>>);

impl<A> Clone for LazyVal<A> {
    fn clone(&self) -> Self {
        LazyVal(self.0.clone())
    }
}

fn lazy_defer<A: 'static, F: FnOnce() -> A + 'static>(f: F) -> LazyVal<A> {
    LazyVal(std::rc::Rc::new(std::cell::RefCell::new(LazyState::Thunk(
        Some(Box::new(f)),
    ))))
}

fn lazy_force<A: Clone>(l: &LazyVal<A>) -> A {
    {
        let state = l.0.borrow();
        if let LazyState::Evaluated(ref v) = *state {
            return v.clone();
        }
    }
    let thunk = {
        let mut state = l.0.borrow_mut();
        match &mut *state {
            LazyState::Evaluated(v) => return v.clone(),
            LazyState::Thunk(slot) => slot.take().expect("lazy thunk already forced"),
        }
    };
    let val = thunk();
    *l.0.borrow_mut() = LazyState::Evaluated(val.clone());
    val
}

fn lazy_map<A: Clone + 'static, B: 'static, F: FnOnce(A) -> B + 'static>(
    f: F,
    l: LazyVal<A>,
) -> LazyVal<B> {
    lazy_defer(move || f(lazy_force(&l)))
}

fn lazy_bind<A: Clone + 'static, B: Clone + 'static, F: FnOnce(A) -> LazyVal<B> + 'static>(
    l: LazyVal<A>,
    f: F,
) -> LazyVal<B> {
    lazy_defer(move || {
        let next = f(lazy_force(&l));
        lazy_force(&next)
    })
}

fn lazy_ap<A: Clone + 'static, B: 'static>(
    lf: LazyVal<std::rc::Rc<dyn Fn(A) -> B>>,
    lx: LazyVal<A>,
) -> LazyVal<B> {
    lazy_defer(move || {
        let f = lazy_force(&lf);
        f(lazy_force(&lx))
    })
}

fn lazy_build(k: i64, l: LazyVal<i64>) -> LazyVal<i64> {
    if k <= 0 {
        return l;
    }
    let mapped = lazy_map(move |x| (x + k) % 1000003, l);
    let bound = lazy_bind(mapped, |x| lazy_defer(move || (x * 2 + 1) % 1000003));
    let applied = lazy_ap(
        lazy_map(
            |a: i64| {
                std::rc::Rc::new(move |b: i64| (a + b) % 1000003) as std::rc::Rc<dyn Fn(i64) -> i64>
            },
            bound,
        ),
        lazy_defer(move || k),
    );
    lazy_build(k - 1, applied)
}

pub fn Test_LazyChain100FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let mut total = 0_i64;
            for r in (1..=10_i64).rev() {
                total += lazy_force(&lazy_build(count, lazy_defer(move || r)));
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
