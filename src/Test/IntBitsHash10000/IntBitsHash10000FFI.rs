// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_int_bits_hash {
    #[inline]
    pub(super) fn js_mul(a: i32, b: i32) -> i32 {
        let p = (a as f64) * (b as f64);
        let bits = p.to_bits();
        let exp = (((bits >> 52) & 0x7ff) as i32) - 1023;
        if exp < 0 {
            return 0;
        }
        let mant = (bits & ((1_u64 << 52) - 1)) | (1_u64 << 52);
        let u: u32 = if exp <= 52 {
            (mant >> (52 - exp) as u32) as u32
        } else if exp < 84 {
            (mant << (exp - 52) as u32) as u32
        } else {
            0
        };
        if (bits >> 63) != 0 {
            (u as i32).wrapping_neg()
        } else {
            u as i32
        }
    }

    #[inline]
    fn mix32(h: i32, x: i32) -> i32 {
        let h1 = js_mul(h ^ x, 16_777_619);
        let h2 = (h1 << 13) | (((h1 as u32) >> 19) as i32);
        js_mul(h2, 5).wrapping_add(386_429_219) ^ (((h2 as u32) >> 16) as i32)
    }

    pub(super) fn build_xs(size: usize) -> Vec<i32> {
        (0..size)
            .map(|i| {
                let ii = i as i32;
                js_mul(ii, -1_640_531_535) ^ (ii.wrapping_mul(31).wrapping_add(17))
            })
            .collect()
    }

    pub(super) fn run(xs: &[i32], count: usize) -> i64 {
        let k = count.min(xs.len());
        let h = xs[..k]
            .iter()
            .fold(-2_128_831_035_i32, |acc, &x| mix32(acc, x));
        (h & 2_147_483_647) as i64
    }
}

pub fn Test_IntBitsHash10000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let xs = std::rc::Rc::new(ffi_int_bits_hash::build_xs(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_int_bits_hash::run(&xs, count.max(0) as usize)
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
