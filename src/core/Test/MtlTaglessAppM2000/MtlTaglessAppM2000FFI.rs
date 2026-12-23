// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_mtl_tagless_appm_2000_ffi {
    #[derive(Clone, Copy)]
    pub struct Config {
        pub mul: i32,
        pub bias: i32,
        pub limit: i32,
    }

    #[derive(Clone, Copy)]
    pub struct AccountState {
        pub balance: i32,
        pub fee_acc: i32,
        pub tx_count: i32,
        pub streak: i32,
    }

    type AppRes<A> = Result<(A, AccountState), i32>;

    #[inline(always)]
    fn ps_mod(a: i32, b: i32) -> i32 {
        a.rem_euclid(b)
    }

    trait AppM<A> {
        fn run(self, cfg: Config, st: AccountState) -> AppRes<A>;
    }

    struct FnM<F>(F);

    impl<A, F: FnOnce(Config, AccountState) -> AppRes<A>> AppM<A> for FnM<F> {
        #[inline(always)]
        fn run(self, cfg: Config, st: AccountState) -> AppRes<A> {
            (self.0)(cfg, st)
        }
    }

    #[inline(always)]
    fn pure_m<A>(a: A) -> impl AppM<A> {
        FnM(move |_, st| Ok((a, st)))
    }

    #[inline(always)]
    fn bind_m<A, B, M: AppM<A>, N: AppM<B>, F: FnOnce(A) -> N>(m: M, f: F) -> impl AppM<B> {
        FnM(move |cfg, st| match m.run(cfg, st) {
            Ok((a, st1)) => f(a).run(cfg, st1),
            Err(e) => Err(e),
        })
    }

    #[inline(always)]
    fn get_config() -> impl AppM<Config> {
        FnM(|cfg, st| Ok((cfg, st)))
    }

    #[inline(always)]
    fn get_state() -> impl AppM<AccountState> {
        FnM(|_, st| Ok((st, st)))
    }

    #[inline(always)]
    fn put_state(next: AccountState) -> impl AppM<()> {
        FnM(move |_, _| Ok(((), next)))
    }

    #[inline(always)]
    fn modify_state(f: impl FnOnce(AccountState) -> AccountState) -> impl AppM<()> {
        FnM(move |_, st| Ok(((), f(st))))
    }

    #[inline(always)]
    fn fail_with(code: i32) -> impl AppM<()> {
        FnM(move |_, _| Err(code))
    }

    #[inline(always)]
    fn catch_fail<A, M: AppM<A>, N: AppM<A>, F: FnOnce(i32) -> N>(m: M, handler: F) -> impl AppM<A> {
        FnM(move |cfg, st| match m.run(cfg, st) {
            Ok(ok) => Ok(ok),
            Err(e) => handler(e).run(cfg, st),
        })
    }

    fn apply_bonus(delta: i32) -> impl AppM<()> {
        bind_m(get_config(), move |cfg| {
            bind_m(get_state(), move |st| {
                let bonus = ps_mod(
                    st.streak.wrapping_mul(cfg.mul).wrapping_add(delta).wrapping_add(cfg.bias),
                    97,
                );
                put_state(AccountState {
                    balance: ps_mod(st.balance.wrapping_add(bonus), 1_000_003),
                    streak: st.streak.wrapping_add(1),
                    ..st
                })
            })
        })
    }

    fn step_tx(i: i32) -> impl AppM<()> {
        bind_m(get_config(), move |cfg| {
            bind_m(get_state(), move |st| {
                let amount = ps_mod(
                    i.wrapping_mul(cfg.mul)
                        .wrapping_add(cfg.bias)
                        .wrapping_add(st.tx_count.wrapping_mul(7)),
                    1009,
                );
                let fee = ps_mod(amount.wrapping_add(st.streak.wrapping_mul(3)), 41);
                bind_m(
                    modify_state(move |s| AccountState {
                        balance: ps_mod(s.balance.wrapping_add(amount), 1_000_003),
                        fee_acc: ps_mod(s.fee_acc.wrapping_add(fee), 1_000_003),
                        tx_count: s.tx_count.wrapping_add(1),
                        ..s
                    }),
                    move |()| {
                        FnM(move |cfg2: Config, st2: AccountState| {
                            if amount > cfg2.limit && ps_mod(i, 5) == 0 {
                                fail_with(ps_mod(amount.wrapping_sub(cfg2.limit), 251)).run(cfg2, st2)
                            } else if ps_mod(i, 3) == 0 {
                                apply_bonus(fee).run(cfg2, st2)
                            } else {
                                pure_m(()).run(cfg2, st2)
                            }
                        })
                    },
                )
            })
        })
    }

    pub fn run(n: i32, cfg: Config, init: AccountState) -> i64 {
        let res = (0..n).try_fold(init, |st, i| {
            let act = catch_fail(step_tx(i), |code| {
                modify_state(move |s| AccountState {
                    fee_acc: ps_mod(s.fee_acc.wrapping_add(code).wrapping_add(1), 1_000_003),
                    streak: 0,
                    ..s
                })
            });
            act.run(cfg, st).map(|((), st1)| st1)
        });
        match res {
            Ok(st) => ps_mod(
                st.balance
                    .wrapping_add(st.fee_acc.wrapping_mul(3))
                    .wrapping_add(st.tx_count.wrapping_mul(7))
                    .wrapping_add(st.streak.wrapping_mul(13)),
                1_000_003,
            ) as i64,
            Err(e) => e as i64,
        }
    }
}

pub fn Test_MtlTaglessAppM2000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let cfg0 = test_mtl_tagless_appm_2000_ffi::Config {
            mul: 17,
            bias: 31,
            limit: 650,
        };
        let st0 = test_mtl_tagless_appm_2000_ffi::AccountState {
            balance: 100,
            fee_acc: 0,
            tx_count: 0,
            streak: 1,
        };
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_mtl_tagless_appm_2000_ffi::run(count as i32, cfg0, st0)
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
