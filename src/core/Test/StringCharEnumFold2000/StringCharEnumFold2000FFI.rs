// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_string_char_enum_fold {
    fn transform_char(c: char) -> char {
        let u = c as u32;
        let out = if (97..=122).contains(&u) {
            u - 32
        } else if (65..=90).contains(&u) {
            u + 32
        } else if (224..=246).contains(&u) {
            u - 32
        } else {
            u
        };
        char::from_u32(out).unwrap_or(c)
    }

    pub(super) fn run(big: &str) -> i64 {
        let chars: Vec<char> = big.chars().map(transform_char).collect();
        let rebuilt: String = chars.into_iter().collect();
        let (hash, cu_len) = rebuilt.chars().fold((0_i64, 0_i64), |(h, len), r| {
            ((h * 31 + (r as u32 as i64)) % 1_000_003, len + 1)
        });
        (hash + cu_len) % 1_000_003
    }
}

pub fn Test_StringCharEnumFold2000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let big = std::rc::Rc::new("Hello_World_0123_éàü_PureScript_".repeat(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            ffi_string_char_enum_fold::run(&big)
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
