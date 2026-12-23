// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_variant_dispatch_2000_ffi {
    #[derive(Clone, Copy)]
    pub struct State {
        pub total: i32,
        pub energy: i32,
        pub count: i32,
    }

    #[derive(Clone, Copy)]
    pub enum OpenEvent {
        Add { amount: i32, weight: i32 },
        Mul { factor: i32, offset: i32 },
        Clamp { lo: i32, hi: i32 },
        Shift(i32),
        Pair(i32, i32),
        MaybeBoost(Option<i32>),
    }

    struct Handlers<R, F1, F2, F3, F4, F5, F6> {
        add: F1,
        mul: F2,
        clamp: F3,
        shift: F4,
        pair: F5,
        maybe_boost: F6,
        _marker: std::marker::PhantomData<R>,
    }

    impl OpenEvent {
        #[inline(always)]
        fn dispatch<R, F1, F2, F3, F4, F5, F6>(
            self,
            h: Handlers<R, F1, F2, F3, F4, F5, F6>,
        ) -> R
        where
            F1: FnOnce(i32, i32) -> R,
            F2: FnOnce(i32, i32) -> R,
            F3: FnOnce(i32, i32) -> R,
            F4: FnOnce(i32) -> R,
            F5: FnOnce((i32, i32)) -> R,
            F6: FnOnce(Option<i32>) -> R,
        {
            match self {
                OpenEvent::Add { amount, weight } => (h.add)(amount, weight),
                OpenEvent::Mul { factor, offset } => (h.mul)(factor, offset),
                OpenEvent::Clamp { lo, hi } => (h.clamp)(lo, hi),
                OpenEvent::Shift(k) => (h.shift)(k),
                OpenEvent::Pair(a, b) => (h.pair)((a, b)),
                OpenEvent::MaybeBoost(m) => (h.maybe_boost)(m),
            }
        }
    }

    #[inline(always)]
    fn ps_mod(a: i32, b: i32) -> i32 {
        a.rem_euclid(b)
    }

    #[inline(always)]
    fn apply_event(st: State, ev: OpenEvent) -> State {
        ev.dispatch(Handlers {
            add: |amount: i32, weight: i32| State {
                total: ps_mod(st.total.wrapping_add(amount.wrapping_mul(weight)), 1_000_003),
                count: st.count.wrapping_add(1),
                ..st
            },
            mul: |factor: i32, offset: i32| State {
                total: ps_mod(st.total.wrapping_mul(factor).wrapping_add(offset), 1_000_003),
                energy: ps_mod(st.energy.wrapping_add(offset), 1009),
                ..st
            },
            clamp: |lo: i32, hi: i32| {
                let clamped = if st.total < lo {
                    lo
                } else if st.total > hi {
                    hi
                } else {
                    st.total
                };
                State {
                    total: clamped,
                    count: st.count.wrapping_add(1),
                    ..st
                }
            },
            shift: |k: i32| State {
                total: ps_mod(
                    st.total.wrapping_add(k.wrapping_mul(7)).wrapping_add(st.energy),
                    1_000_003,
                ),
                energy: ps_mod(st.energy.wrapping_add(k), 1009),
                ..st
            },
            pair: |(a, b): (i32, i32)| State {
                total: ps_mod(
                    st.total
                        .wrapping_add(a.wrapping_mul(3))
                        .wrapping_add(b.wrapping_mul(5)),
                    1_000_003,
                ),
                energy: ps_mod(st.energy.wrapping_add(a).wrapping_add(b), 1009),
                count: st.count.wrapping_add(1),
            },
            maybe_boost: |m: Option<i32>| match m {
                Some(b) => State {
                    total: ps_mod(st.total.wrapping_add(b.wrapping_mul(11)), 1_000_003),
                    energy: ps_mod(st.energy.wrapping_add(b), 1009),
                    ..st
                },
                None => State {
                    count: st.count.wrapping_add(1),
                    ..st
                },
            },
            _marker: std::marker::PhantomData,
        })
    }

    #[inline(always)]
    fn score_event(ev: OpenEvent) -> i32 {
        ev.dispatch(Handlers {
            add: |amount: i32, weight: i32| ps_mod(amount.wrapping_add(weight.wrapping_mul(3)), 997),
            mul: |factor: i32, offset: i32| ps_mod(factor.wrapping_mul(13).wrapping_add(offset), 997),
            clamp: |lo: i32, hi: i32| ps_mod(hi.wrapping_sub(lo).wrapping_add(7), 997),
            shift: |k: i32| ps_mod(k.wrapping_mul(19).wrapping_add(5), 997),
            pair: |(a, b): (i32, i32)| ps_mod(a.wrapping_mul(7).wrapping_add(b.wrapping_mul(11)), 997),
            maybe_boost: |m: Option<i32>| match m {
                Some(b) => ps_mod(b.wrapping_mul(23).wrapping_add(1), 997),
                None => 13,
            },
            _marker: std::marker::PhantomData,
        })
    }

    #[inline(always)]
    fn mk_step_event(i: i32, seed: i32) -> OpenEvent {
        match ps_mod(i, 6) {
            0 => OpenEvent::Add {
                amount: ps_mod(i.wrapping_mul(7).wrapping_add(seed), 97) + 1,
                weight: ps_mod(i, 5) + 1,
            },
            1 => OpenEvent::Mul {
                factor: ps_mod(i, 7) + 2,
                offset: ps_mod(i.wrapping_mul(3).wrapping_add(11), 89),
            },
            2 => OpenEvent::Clamp { lo: 100, hi: 500_000 },
            3 => OpenEvent::Shift(ps_mod(i.wrapping_mul(11).wrapping_add(3), 43)),
            4 => OpenEvent::Pair(
                ps_mod(i.wrapping_mul(5).wrapping_add(2), 61),
                ps_mod(seed.wrapping_add(i), 59),
            ),
            _ => {
                if ps_mod(i, 12) == 5 {
                    OpenEvent::MaybeBoost(None)
                } else {
                    OpenEvent::MaybeBoost(Some(ps_mod(i.wrapping_mul(3).wrapping_add(7), 37)))
                }
            }
        }
    }

    pub fn mk_table() -> Vec<OpenEvent> {
        vec![
            OpenEvent::Add { amount: 17, weight: 3 },
            OpenEvent::Mul { factor: 3, offset: 19 },
            OpenEvent::Shift(11),
            OpenEvent::Pair(23, 29),
            OpenEvent::MaybeBoost(Some(13)),
            OpenEvent::Clamp { lo: 50, hi: 400_000 },
            OpenEvent::MaybeBoost(None),
            OpenEvent::Add { amount: 31, weight: 2 },
        ]
    }

    pub fn run(n: i32, table: &[OpenEvent], init: State) -> i64 {
        let fallback = OpenEvent::Shift(1);
        let (st, acc) = (0..n).fold((init, 0_i32), |(st, acc), i| {
            let ev1 = mk_step_event(i, st.total);
            let ev2 = table.get((i & 7) as usize).copied().unwrap_or(fallback);
            let st1 = apply_event(st, ev1);
            let st2 = apply_event(st1, ev2);
            let s1 = score_event(ev1);
            let s2 = score_event(ev2);
            let next_acc = ps_mod(
                acc.wrapping_add(s1).wrapping_add(s2.wrapping_mul(3)),
                1_000_003,
            );
            (st2, next_acc)
        });
        ps_mod(
            acc.wrapping_add(st.total)
                .wrapping_add(st.energy.wrapping_mul(3))
                .wrapping_add(st.count.wrapping_mul(7)),
            1_000_003,
        ) as i64
    }
}

pub fn Test_VariantDispatch2000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let table = std::rc::Rc::new(test_variant_dispatch_2000_ffi::mk_table());
        let st0 = test_variant_dispatch_2000_ffi::State {
            total: 42,
            energy: 7,
            count: 0,
        };
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_variant_dispatch_2000_ffi::run(count as i32, &table, st0)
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
