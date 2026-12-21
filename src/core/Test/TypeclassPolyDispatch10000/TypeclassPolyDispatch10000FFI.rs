// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_typeclass_poly_dispatch {
    #[derive(Clone, Copy)]
    pub(super) struct Pair {
        pub(super) x: i64,
        pub(super) y: i64,
    }

    pub(super) struct Fixtures {
        pub(super) ints: Vec<i64>,
        pub(super) nums: Vec<f64>,
        pub(super) pairs: Vec<Pair>,
    }

    fn poly_step<T, Ge, Add, Mul, ToInt>(
        ge: Ge,
        add: Add,
        mul: Mul,
        zero: T,
        one: T,
        to_int: ToInt,
        thr: T,
        xs: &[T],
    ) -> i64
    where
        T: Copy,
        Ge: Fn(T, T) -> bool,
        Add: Fn(T, T) -> T,
        Mul: Fn(T, T) -> T,
        ToInt: Fn(T) -> i64,
    {
        let acc = xs.iter().fold(zero, |acc, &x| {
            if ge(x, thr) {
                add(acc, x)
            } else {
                add(mul(acc, one), x)
            }
        });
        to_int(acc) % 1_000_003
    }

    pub(super) fn build_fixtures(size: usize) -> Fixtures {
        let ints = (0..size).map(|i| ((i as i64) * 13 + 5) % 97).collect();
        let nums = (0..size)
            .map(|i| {
                let a = if i % 2 == 0 { 1.5 } else { 0.5 };
                let b = if i % 5 == 0 { 2.0 } else { 0.25 };
                a + b
            })
            .collect();
        let pairs = (0..size)
            .map(|i| Pair {
                x: (i as i64) % 53,
                y: ((i as i64) * 7) % 41,
            })
            .collect();
        Fixtures { ints, nums, pairs }
    }

    pub(super) fn run(fx: &Fixtures, count: usize) -> i64 {
        let k = count.min(fx.ints.len());
        let s1 = poly_step(
            |a, b| a >= b,
            |a, b| a + b,
            |a, b| a * b,
            0_i64,
            1_i64,
            |x| x,
            40_i64,
            &fx.ints[..k],
        );
        let s2 = poly_step(
            |a: f64, b: f64| a >= b,
            |a, b| a + b,
            |a, b| a * b,
            0.0_f64,
            1.0_f64,
            |x: f64| x.floor() as i64,
            1.0_f64,
            &fx.nums[..k],
        );
        let s3 = poly_step(
            |a, b| a >= b,
            |a, b| a + b,
            |a, b| a * b,
            0_i64,
            1_i64,
            |x| x,
            40_i64,
            &fx.ints[..k],
        );
        let s4 = poly_step(
            |a: Pair, b: Pair| if a.x != b.x { a.x > b.x } else { a.y >= b.y },
            |a, b| Pair {
                x: (a.x + b.x) % 1_000_003,
                y: (a.y + b.y) % 1_000_003,
            },
            |a, b| Pair {
                x: (a.x * b.x) % 1_000_003,
                y: (a.y * b.y) % 1_000_003,
            },
            Pair { x: 0, y: 0 },
            Pair { x: 1, y: 1 },
            |p| p.x + p.y,
            Pair { x: 20, y: 10 },
            &fx.pairs[..k],
        );
        (s1 + s2 + s3 + s4) % 1_000_003
    }
}

pub fn Test_TypeclassPolyDispatch10000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let fx = std::rc::Rc::new(ffi_typeclass_poly_dispatch::build_fixtures(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_typeclass_poly_dispatch::run(&fx, count.max(0) as usize)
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
