// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_variant_dispatch_2000_ffi_cheatcode {
    #[derive(Clone, Copy)]
    #[repr(u8)]
    enum EventTag {
        Add = 0,
        Mul = 1,
        Clamp = 2,
        Shift = 3,
        Pair = 4,
        MaybeBoost = 5,
    }

    #[derive(Clone, Copy)]
    pub struct Event {
        tag: EventTag,
        a: i32,
        b: i32,
        present: bool,
    }

    #[derive(Clone, Copy)]
    pub struct State {
        pub total: i32,
        pub energy: i32,
        pub count: i32,
    }

    #[inline(always)]
    fn ps_mod(a: i64, b: i32) -> i32 {
        a.rem_euclid(b as i64) as i32
    }

    #[inline(always)]
    fn apply_event(st: &mut State, ev: Event) {
        match ev.tag {
            EventTag::Add => {
                st.total = ps_mod(st.total as i64 + (ev.a as i64) * (ev.b as i64), 1_000_003);
                st.count += 1;
            }
            EventTag::Mul => {
                st.total = ps_mod((st.total as i64) * (ev.a as i64) + ev.b as i64, 1_000_003);
                st.energy = ps_mod(st.energy as i64 + ev.b as i64, 1009);
            }
            EventTag::Clamp => {
                if st.total < ev.a {
                    st.total = ev.a;
                } else if st.total > ev.b {
                    st.total = ev.b;
                }
                st.count += 1;
            }
            EventTag::Shift => {
                st.total = ps_mod(st.total as i64 + (ev.a as i64) * 7 + st.energy as i64, 1_000_003);
                st.energy = ps_mod(st.energy as i64 + ev.a as i64, 1009);
            }
            EventTag::Pair => {
                st.total = ps_mod(st.total as i64 + (ev.a as i64) * 3 + (ev.b as i64) * 5, 1_000_003);
                st.energy = ps_mod(st.energy as i64 + ev.a as i64 + ev.b as i64, 1009);
                st.count += 1;
            }
            EventTag::MaybeBoost => {
                if ev.present {
                    st.total = ps_mod(st.total as i64 + (ev.a as i64) * 11, 1_000_003);
                    st.energy = ps_mod(st.energy as i64 + ev.a as i64, 1009);
                } else {
                    st.count += 1;
                }
            }
        }
    }

    #[inline(always)]
    fn score_event(ev: Event) -> i32 {
        match ev.tag {
            EventTag::Add => ps_mod(ev.a as i64 + (ev.b as i64) * 3, 997),
            EventTag::Mul => ps_mod((ev.a as i64) * 13 + ev.b as i64, 997),
            EventTag::Clamp => ps_mod(ev.b as i64 - ev.a as i64 + 7, 997),
            EventTag::Shift => ps_mod((ev.a as i64) * 19 + 5, 997),
            EventTag::Pair => ps_mod((ev.a as i64) * 7 + (ev.b as i64) * 11, 997),
            EventTag::MaybeBoost => {
                if ev.present {
                    ps_mod((ev.a as i64) * 23 + 1, 997)
                } else {
                    13
                }
            }
        }
    }

    #[inline(always)]
    fn mk_step_event(i: i32, seed: i32) -> Event {
        match i % 6 {
            0 => Event { tag: EventTag::Add, a: ps_mod((i as i64) * 7 + seed as i64, 97) + 1, b: (i % 5) + 1, present: false },
            1 => Event { tag: EventTag::Mul, a: (i % 7) + 2, b: ps_mod((i as i64) * 3 + 11, 89), present: false },
            2 => Event { tag: EventTag::Clamp, a: 100, b: 500_000, present: false },
            3 => Event { tag: EventTag::Shift, a: ps_mod((i as i64) * 11 + 3, 43), b: 0, present: false },
            4 => Event { tag: EventTag::Pair, a: ps_mod((i as i64) * 5 + 2, 61), b: ps_mod(seed as i64 + i as i64, 59), present: false },
            _ => {
                if i % 12 == 5 {
                    Event { tag: EventTag::MaybeBoost, a: 0, b: 0, present: false }
                } else {
                    Event { tag: EventTag::MaybeBoost, a: ps_mod((i as i64) * 3 + 7, 37), b: 0, present: true }
                }
            }
        }
    }

    pub fn mk_table() -> [Event; 8] {
        [
            Event { tag: EventTag::Add, a: 17, b: 3, present: false },
            Event { tag: EventTag::Mul, a: 3, b: 19, present: false },
            Event { tag: EventTag::Shift, a: 11, b: 0, present: false },
            Event { tag: EventTag::Pair, a: 23, b: 29, present: false },
            Event { tag: EventTag::MaybeBoost, a: 13, b: 0, present: true },
            Event { tag: EventTag::Clamp, a: 50, b: 400_000, present: false },
            Event { tag: EventTag::MaybeBoost, a: 0, b: 0, present: false },
            Event { tag: EventTag::Add, a: 31, b: 2, present: false },
        ]
    }

    pub fn run(n: i32, table0: &[Event; 8], st0: State) -> i64 {
        let tbl = std::hint::black_box(*table0);
        let mut st = std::hint::black_box(st0);
        let mut acc: i32 = 0;

        for i in 0..n {
            let ev1 = mk_step_event(i, st.total);
            let ev2 = tbl[(i & 7) as usize];
            apply_event(&mut st, ev1);
            apply_event(&mut st, ev2);
            let s1 = score_event(ev1);
            let s2 = score_event(ev2);
            acc = ps_mod(acc as i64 + s1 as i64 + (s2 as i64) * 3, 1_000_003);
        }
        ps_mod(
            acc as i64 + st.total as i64 + (st.energy as i64) * 3 + (st.count as i64) * 7,
            1_000_003,
        ) as i64
    }
}

pub fn Test_VariantDispatch2000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let table = test_variant_dispatch_2000_ffi_cheatcode::mk_table();
        let st = test_variant_dispatch_2000_ffi_cheatcode::State {
            total: 42,
            energy: 7,
            count: 0,
        };
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_variant_dispatch_2000_ffi_cheatcode::run(count as i32, &table, st)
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
