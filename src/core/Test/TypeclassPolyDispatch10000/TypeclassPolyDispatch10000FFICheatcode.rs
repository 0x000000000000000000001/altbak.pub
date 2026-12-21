// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_typeclass_poly_dispatch {
    pub(super) struct Fixtures {
        pub(super) ints: Vec<i64>,
        pub(super) nums: Vec<f64>,
        pub(super) px: Vec<i64>,
        pub(super) py: Vec<i64>,
    }

    pub(super) fn build_fixtures(size: usize) -> Fixtures {
        let mut ints = Vec::with_capacity(size);
        let mut nums = Vec::with_capacity(size);
        let mut px = Vec::with_capacity(size);
        let mut py = Vec::with_capacity(size);
        for i in 0..size {
            let ii = i as i64;
            ints.push((ii * 13 + 5) % 97);
            let a = if i % 2 == 0 { 1.5 } else { 0.5 };
            let b = if i % 5 == 0 { 2.0 } else { 0.25 };
            nums.push(a + b);
            px.push(ii % 53);
            py.push((ii * 7) % 41);
        }
        Fixtures { ints, nums, px, py }
    }

    pub(super) fn run(fx: &Fixtures, count: usize) -> i64 {
        let k = count.min(fx.ints.len());
        let mut s1 = 0_i64;
        let mut s3 = 0_i64;
        let mut sx = 0_i64;
        let mut sy = 0_i64;
        let mut s2 = 0.0_f64;
        for i in 0..k {
            s1 += fx.ints[i];
            s2 += fx.nums[i];
            s3 += fx.ints[i];
            sx = (sx + fx.px[i]) % 1_000_003;
            sy = (sy + fx.py[i]) % 1_000_003;
        }
        ((s1 % 1_000_003)
            + ((s2.floor() as i64) % 1_000_003)
            + (s3 % 1_000_003)
            + ((sx + sy) % 1_000_003))
            % 1_000_003
    }
}

pub fn Test_TypeclassPolyDispatch10000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let fx = std::rc::Rc::new(imp_typeclass_poly_dispatch::build_fixtures(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_typeclass_poly_dispatch::run(&fx, count.max(0) as usize)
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
