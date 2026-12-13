// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_mtl_tagless_appm_2000_ffi_cheatcode {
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

    #[inline(always)]
    fn ps_mod(a: i64, b: i32) -> i32 {
        a.rem_euclid(b as i64) as i32
    }

    pub fn run(n: i32, cfg0: Config, st0: AccountState) -> i64 {
        let cfg = std::hint::black_box(cfg0);
        let mut st = std::hint::black_box(st0);

        for i in 0..n {
            let amount = ps_mod((i as i64) * (cfg.mul as i64) + cfg.bias as i64 + (st.tx_count as i64) * 7, 1009);
            let fee = ps_mod(amount as i64 + (st.streak as i64) * 3, 41);
            if amount > cfg.limit && (i % 5 == 0) {
                let code = ps_mod((amount - cfg.limit) as i64, 251);
                st.fee_acc = ps_mod(st.fee_acc as i64 + code as i64 + 1, 1_000_003);
                st.streak = 0;
            } else {
                st.balance = ps_mod(st.balance as i64 + amount as i64, 1_000_003);
                st.fee_acc = ps_mod(st.fee_acc as i64 + fee as i64, 1_000_003);
                st.tx_count += 1;
                if i % 3 == 0 {
                    let bonus = ps_mod((st.streak as i64) * (cfg.mul as i64) + fee as i64 + cfg.bias as i64, 97);
                    st.balance = ps_mod(st.balance as i64 + bonus as i64, 1_000_003);
                    st.streak += 1;
                }
            }
        }
        ps_mod(
            st.balance as i64
                + (st.fee_acc as i64) * 3
                + (st.tx_count as i64) * 7
                + (st.streak as i64) * 13,
            1_000_003,
        ) as i64
    }
}

pub fn Test_MtlTaglessAppM2000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let cfg = test_mtl_tagless_appm_2000_ffi_cheatcode::Config {
            mul: 17,
            bias: 31,
            limit: 650,
        };
        let st = test_mtl_tagless_appm_2000_ffi_cheatcode::AccountState {
            balance: 100,
            fee_acc: 0,
            tx_count: 0,
            streak: 1,
        };
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_mtl_tagless_appm_2000_ffi_cheatcode::run(count as i32, cfg, st)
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
