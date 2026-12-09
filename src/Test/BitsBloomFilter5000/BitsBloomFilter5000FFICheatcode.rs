// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_bits_bloom_filter_5000_ffi_cheatcode {
    #[inline(always)]
    fn bf_h1(x: i32) -> usize {
        (x.wrapping_mul(26543).wrapping_add(17) ^ ((x as u32) >> 4) as i32).rem_euclid(16384)
            as usize
    }

    #[inline(always)]
    fn bf_h2(x: i32) -> usize {
        (x.wrapping_mul(15973).wrapping_add(97) ^ ((x as u32) >> 6) as i32).rem_euclid(16384)
            as usize
    }

    #[inline(always)]
    fn bf_h3(x: i32) -> usize {
        (x.wrapping_mul(31337).wrapping_add(53) ^ ((x as u32) >> 3) as i32).rem_euclid(16384)
            as usize
    }

    pub fn run(n: i32) -> i64 {
        let mut words = [0_u16; 1024];
        for i in 0..n {
            let k = i * 2;
            let p1 = bf_h1(k);
            let p2 = bf_h2(k);
            let p3 = bf_h3(k);
            words[p1 >> 4] |= 1_u16 << (p1 & 15);
            words[p2 >> 4] |= 1_u16 << (p2 & 15);
            words[p3 >> 4] |= 1_u16 << (p3 & 15);
        }
        let mut hits: i64 = 0;
        let limit = n * 2;
        for i in 0..limit {
            let p1 = bf_h1(i);
            if (words[p1 >> 4] & (1_u16 << (p1 & 15))) == 0 {
                continue;
            }
            let p2 = bf_h2(i);
            if (words[p2 >> 4] & (1_u16 << (p2 & 15))) == 0 {
                continue;
            }
            let p3 = bf_h3(i);
            if (words[p3 >> 4] & (1_u16 << (p3 & 15))) != 0 {
                hits += 1;
            }
        }
        hits
    }
}

pub fn Test_BitsBloomFilter5000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_bits_bloom_filter_5000_ffi_cheatcode::run(count.max(0) as i32)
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
