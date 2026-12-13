// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_row_to_list_codec_2000_ffi {
    #[derive(Clone, Copy, PartialEq, Eq)]
    pub struct Flags {
        pub active: bool,
        pub priority: i32,
        pub bonus: Option<i32>,
    }

    #[derive(Clone, Copy, PartialEq, Eq)]
    pub struct Metrics {
        pub score: i32,
        pub delta: i32,
        pub cap: i32,
    }

    #[derive(Clone, Copy, PartialEq, Eq)]
    pub struct Payload {
        pub id: i32,
        pub flags: Flags,
        pub metrics: Metrics,
        pub tag: i32,
    }

    #[inline(always)]
    fn ps_mod(a: i32, b: i32) -> i32 {
        a.rem_euclid(b)
    }

    trait HashField {
        fn hash_field(&self) -> i32;
    }

    trait StepField: Sized {
        fn step_field(&self, d: i32) -> Self;
    }

    impl HashField for i32 {
        #[inline(always)]
        fn hash_field(&self) -> i32 {
            ps_mod(self.wrapping_mul(31).wrapping_add(17), 1_000_003)
        }
    }

    impl HashField for bool {
        #[inline(always)]
        fn hash_field(&self) -> i32 {
            if *self { 1231 } else { 1237 }
        }
    }

    impl<T: HashField> HashField for Option<T> {
        #[inline(always)]
        fn hash_field(&self) -> i32 {
            match self {
                None => 7,
                Some(x) => ps_mod(x.hash_field().wrapping_mul(3).wrapping_add(11), 1_000_003),
            }
        }
    }

    #[inline(always)]
    fn combine(h_tail: i32, key: &str, field_hash: i32) -> i32 {
        let h_head = ps_mod((key.len() as i32).wrapping_mul(131).wrapping_add(field_hash), 1_000_003);
        ps_mod(h_tail.wrapping_mul(37).wrapping_add(h_head), 1_000_003)
    }

    impl HashField for Flags {
        #[inline(always)]
        fn hash_field(&self) -> i32 {
            let h = combine(17, "priority", self.priority.hash_field());
            let h = combine(h, "bonus", self.bonus.hash_field());
            combine(h, "active", self.active.hash_field())
        }
    }

    impl HashField for Metrics {
        #[inline(always)]
        fn hash_field(&self) -> i32 {
            let h = combine(17, "score", self.score.hash_field());
            let h = combine(h, "delta", self.delta.hash_field());
            combine(h, "cap", self.cap.hash_field())
        }
    }

    impl HashField for Payload {
        #[inline(always)]
        fn hash_field(&self) -> i32 {
            let h = combine(17, "tag", self.tag.hash_field());
            let h = combine(h, "metrics", self.metrics.hash_field());
            let h = combine(h, "id", self.id.hash_field());
            combine(h, "flags", self.flags.hash_field())
        }
    }

    impl StepField for i32 {
        #[inline(always)]
        fn step_field(&self, d: i32) -> Self {
            ps_mod(self.wrapping_add(d).wrapping_add(3), 1_000_003)
        }
    }

    impl StepField for bool {
        #[inline(always)]
        fn step_field(&self, d: i32) -> Self {
            if ps_mod(d, 2) == 1 { !*self } else { *self }
        }
    }

    impl StepField for Option<i32> {
        #[inline(always)]
        fn step_field(&self, d: i32) -> Self {
            match *self {
                None => Some(ps_mod(d, 97)),
                Some(v) => {
                    if ps_mod(v.wrapping_add(d), 7) == 0 {
                        None
                    } else {
                        Some(ps_mod(v.wrapping_add(d).wrapping_add(5), 251))
                    }
                }
            }
        }
    }

    impl StepField for Flags {
        #[inline(always)]
        fn step_field(&self, d: i32) -> Self {
            Flags {
                active: self.active.step_field(d),
                priority: self.priority.step_field(d),
                bonus: self.bonus.step_field(d),
            }
        }
    }

    impl StepField for Metrics {
        #[inline(always)]
        fn step_field(&self, d: i32) -> Self {
            Metrics {
                score: self.score.step_field(d),
                delta: self.delta.step_field(d),
                cap: self.cap.step_field(d),
            }
        }
    }

    impl StepField for Payload {
        #[inline(always)]
        fn step_field(&self, d: i32) -> Self {
            Payload {
                id: self.id.step_field(d),
                flags: self.flags.step_field(d),
                metrics: self.metrics.step_field(d),
                tag: self.tag.step_field(d),
            }
        }
    }

    pub fn run(n: i32, init: Payload) -> i64 {
        let (_cur, acc) = (0..n).fold((init, 0_i32), |(cur, acc), i| {
            let d = ps_mod(i.wrapping_mul(5).wrapping_add(1), 53);
            let next = cur.step_field(d);
            let same = if cur == next { 1 } else { 0 };
            let h = next.hash_field();
            (next, ps_mod(acc.wrapping_add(h).wrapping_add(same), 1_000_003))
        });
        acc as i64
    }
}

pub fn Test_RowToListCodec2000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let p0 = test_row_to_list_codec_2000_ffi::Payload {
            id: 11,
            flags: test_row_to_list_codec_2000_ffi::Flags {
                active: true,
                priority: 5,
                bonus: Some(19),
            },
            metrics: test_row_to_list_codec_2000_ffi::Metrics {
                score: 42,
                delta: 9,
                cap: 500,
            },
            tag: 3,
        };
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_row_to_list_codec_2000_ffi::run(count as i32, p0)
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
