// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_rowtolist_codec_2000_ffi_cheatcode {
    #[derive(Clone, Copy)]
    pub struct Flags {
        pub active: bool,
        pub priority: i32,
        pub has_bonus: bool,
        pub bonus: i32,
    }

    #[derive(Clone, Copy)]
    pub struct Metrics {
        pub score: i32,
        pub delta: i32,
        pub cap: i32,
    }

    #[derive(Clone, Copy)]
    pub struct Payload {
        pub id: i32,
        pub flags: Flags,
        pub metrics: Metrics,
        pub tag: i32,
    }

    #[inline(always)]
    fn ps_mod(a: i64, b: i32) -> i32 {
        a.rem_euclid(b as i64) as i32
    }

    #[inline(always)]
    fn hash_int(x: i32) -> i32 {
        ps_mod((x as i64) * 31 + 17, 1_000_003)
    }

    #[inline(always)]
    fn hash_bool(b: bool) -> i32 {
        if b { 1231 } else { 1237 }
    }

    #[inline(always)]
    fn hash_maybe_int(has: bool, v: i32) -> i32 {
        if !has {
            7
        } else {
            ps_mod((hash_int(v) as i64) * 3 + 11, 1_000_003)
        }
    }

    #[inline(always)]
    fn hash_payload(p: &Payload) -> i32 {
        let mut hf: i32 = 17;
        hf = ps_mod((hf as i64) * 37 + ps_mod(8 * 131 + hash_int(p.flags.priority) as i64, 1_000_003) as i64, 1_000_003);
        hf = ps_mod((hf as i64) * 37 + ps_mod(5 * 131 + hash_maybe_int(p.flags.has_bonus, p.flags.bonus) as i64, 1_000_003) as i64, 1_000_003);
        hf = ps_mod((hf as i64) * 37 + ps_mod(6 * 131 + hash_bool(p.flags.active) as i64, 1_000_003) as i64, 1_000_003);

        let mut hm: i32 = 17;
        hm = ps_mod((hm as i64) * 37 + ps_mod(5 * 131 + hash_int(p.metrics.score) as i64, 1_000_003) as i64, 1_000_003);
        hm = ps_mod((hm as i64) * 37 + ps_mod(5 * 131 + hash_int(p.metrics.delta) as i64, 1_000_003) as i64, 1_000_003);
        hm = ps_mod((hm as i64) * 37 + ps_mod(3 * 131 + hash_int(p.metrics.cap) as i64, 1_000_003) as i64, 1_000_003);

        let mut hp: i32 = 17;
        hp = ps_mod((hp as i64) * 37 + ps_mod(3 * 131 + hash_int(p.tag) as i64, 1_000_003) as i64, 1_000_003);
        hp = ps_mod((hp as i64) * 37 + ps_mod(7 * 131 + hm as i64, 1_000_003) as i64, 1_000_003);
        hp = ps_mod((hp as i64) * 37 + ps_mod(2 * 131 + hash_int(p.id) as i64, 1_000_003) as i64, 1_000_003);
        hp = ps_mod((hp as i64) * 37 + ps_mod(5 * 131 + hf as i64, 1_000_003) as i64, 1_000_003);
        hp
    }

    #[inline(always)]
    fn eq_payload(a: &Payload, b: &Payload) -> bool {
        a.flags.active == b.flags.active
            && a.flags.priority == b.flags.priority
            && a.flags.has_bonus == b.flags.has_bonus
            && (!a.flags.has_bonus || a.flags.bonus == b.flags.bonus)
            && a.id == b.id
            && a.metrics.cap == b.metrics.cap
            && a.metrics.delta == b.metrics.delta
            && a.metrics.score == b.metrics.score
            && a.tag == b.tag
    }

    pub fn initial_payload() -> Payload {
        Payload {
            id: 11,
            flags: Flags {
                active: true,
                priority: 5,
                has_bonus: true,
                bonus: 19,
            },
            metrics: Metrics {
                score: 42,
                delta: 9,
                cap: 500,
            },
            tag: 3,
        }
    }

    pub fn run(n: i32, init: Payload) -> i64 {
        let mut cur = std::hint::black_box(init);
        let mut acc: i32 = 0;

        for i in 0..n {
            let d = ps_mod((i as i64) * 5 + 1, 53);
            let mut next = cur;
            next.id = ps_mod(cur.id as i64 + d as i64 + 3, 1_000_003);
            next.tag = ps_mod(cur.tag as i64 + d as i64 + 3, 1_000_003);
            next.flags.active = if (d & 1) == 1 { !cur.flags.active } else { cur.flags.active };
            next.flags.priority = ps_mod(cur.flags.priority as i64 + d as i64 + 3, 1_000_003);
            if !cur.flags.has_bonus {
                next.flags.has_bonus = true;
                next.flags.bonus = ps_mod(d as i64, 97);
            } else if ps_mod(cur.flags.bonus as i64 + d as i64, 7) == 0 {
                next.flags.has_bonus = false;
                next.flags.bonus = 0;
            } else {
                next.flags.has_bonus = true;
                next.flags.bonus = ps_mod(cur.flags.bonus as i64 + d as i64 + 5, 251);
            }
            next.metrics.score = ps_mod(cur.metrics.score as i64 + d as i64 + 3, 1_000_003);
            next.metrics.delta = ps_mod(cur.metrics.delta as i64 + d as i64 + 3, 1_000_003);
            next.metrics.cap = ps_mod(cur.metrics.cap as i64 + d as i64 + 3, 1_000_003);

            let same = if eq_payload(&cur, &next) { 1 } else { 0 };
            let h = hash_payload(&next);
            acc = ps_mod(acc as i64 + h as i64 + same as i64, 1_000_003);
            cur = next;
        }
        acc as i64
    }
}

pub fn Test_RowToListCodec2000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let init = test_rowtolist_codec_2000_ffi_cheatcode::initial_payload();
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_rowtolist_codec_2000_ffi_cheatcode::run(count as i32, init)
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
