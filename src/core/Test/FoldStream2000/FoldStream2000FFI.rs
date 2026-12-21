// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_fold_stream_2000_ffi {
    #[inline(always)]
    fn ps_mod(a: i32, b: i32) -> i32 {
        a.rem_euclid(b)
    }

    struct Fold<S, Step, Ext> {
        step: Step,
        init: S,
        extract: Ext,
    }

    impl<S: Clone, Step, Ext> Fold<S, Step, Ext> {
        #[inline(always)]
        fn run<A, B>(&self, iter: impl Iterator<Item = A>) -> B
        where
            Step: Fn(S, A) -> S,
            Ext: Fn(S) -> B,
        {
            let final_st = iter.fold(self.init.clone(), &self.step);
            (self.extract)(final_st)
        }
    }

    #[derive(Clone, Copy)]
    struct WeightedState {
        idx: i32,
        acc: i32,
    }

    #[derive(Clone, Copy)]
    struct MinMaxState {
        empty: bool,
        lo: i32,
        hi: i32,
    }

    #[derive(Clone, Copy)]
    struct CombinedState {
        sum: i32,
        count: i32,
        weighted: WeightedState,
        minmax: MinMaxState,
    }

    pub fn run(length: i32) -> i64 {
        let combined = Fold {
            step: |st: CombinedState, a: i32| {
                let minmax = if st.minmax.empty {
                    MinMaxState {
                        empty: false,
                        lo: a,
                        hi: a,
                    }
                } else {
                    MinMaxState {
                        empty: false,
                        lo: if a < st.minmax.lo { a } else { st.minmax.lo },
                        hi: if a > st.minmax.hi { a } else { st.minmax.hi },
                    }
                };
                CombinedState {
                    sum: ps_mod(st.sum.wrapping_add(a), 1_000_003),
                    count: st.count.wrapping_add(1),
                    weighted: WeightedState {
                        idx: st.weighted.idx.wrapping_add(1),
                        acc: ps_mod(
                            st.weighted
                                .acc
                                .wrapping_add(a.wrapping_mul(ps_mod(st.weighted.idx, 17) + 1)),
                            1_000_003,
                        ),
                    },
                    minmax,
                }
            },
            init: CombinedState {
                sum: 0,
                count: 0,
                weighted: WeightedState { idx: 0, acc: 0 },
                minmax: MinMaxState {
                    empty: true,
                    lo: 0,
                    hi: 0,
                },
            },
            extract: |st: CombinedState| {
                ps_mod(
                    st.sum
                        .wrapping_add(st.count.wrapping_mul(17))
                        .wrapping_add(st.weighted.acc.wrapping_mul(3))
                        .wrapping_add(st.minmax.hi.wrapping_sub(st.minmax.lo)),
                    1_000_003,
                )
            },
        };

        let acc = (0..40).fold(0_i32, |acc, _r| {
            let stream = (0..length)
                .map(|k| ps_mod(k.wrapping_mul(13).wrapping_add(acc).wrapping_add(7), 1009))
                .filter(|&v| ps_mod(v, 3) != 0)
                .filter_map(|v| {
                    if ps_mod(v, 7) == 0 {
                        None
                    } else {
                        Some(ps_mod(v.wrapping_mul(5).wrapping_add(11), 10_007))
                    }
                });
            let res = combined.run(stream);
            ps_mod(acc.wrapping_add(res), 1_000_003)
        });
        acc as i64
    }
}

pub fn Test_FoldStream2000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |length: i64| -> i64 {
            test_fold_stream_2000_ffi::run(length as i32)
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
