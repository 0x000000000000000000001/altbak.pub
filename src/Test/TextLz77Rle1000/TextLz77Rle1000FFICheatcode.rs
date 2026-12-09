// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_text_lz77_rle_1000_ffi_cheatcode {
    #[derive(Clone, Copy)]
    struct Tok {
        is_match: bool,
        a: i16,
        b: i16,
    }

    pub fn mk_input(n: usize) -> Vec<i32> {
        let mut out = Vec::with_capacity(n);
        for i in 0..n {
            let ii = i as i32;
            let blk = ii % 32;
            let v = if blk < 16 {
                65 + (blk % 6)
            } else {
                65 + (ii * 7 + blk) % 12
            };
            out.push(v);
        }
        out
    }

    pub fn run(input: &[i32]) -> i64 {
        let n = input.len();
        let mut toks: Vec<Tok> = Vec::with_capacity(n);
        let mut pos = 0;
        while pos < n {
            let start = pos.saturating_sub(64);
            let mut best_dist = 0_usize;
            let mut best_len = 0_usize;
            for cur in start..pos {
                let mut l = 0_usize;
                while l < 18 && pos + l < n && input[cur + l] == input[pos + l] {
                    l += 1;
                }
                if l > best_len {
                    best_len = l;
                    best_dist = pos - cur;
                }
            }
            if best_len >= 3 {
                toks.push(Tok {
                    is_match: true,
                    a: best_dist as i16,
                    b: best_len as i16,
                });
                pos += best_len;
            } else {
                toks.push(Tok {
                    is_match: false,
                    a: input[pos] as i16,
                    b: 0,
                });
                pos += 1;
            }
        }

        let mut out: Vec<i32> = Vec::with_capacity(n);
        for tok in &toks {
            if !tok.is_match {
                out.push(tok.a as i32);
            } else {
                let dist = tok.a as usize;
                let len = tok.b as usize;
                for _ in 0..len {
                    let v = out[out.len() - dist];
                    out.push(v);
                }
            }
        }

        let mut ck: i64 = 0;
        for &v in &out {
            ck = (ck * 31 + v as i64) % 1_000_003;
        }
        ((toks.len() as i64) * 17 + ck) % 1_000_003
    }
}

pub fn Test_TextLz77Rle1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input = std::rc::Rc::new(test_text_lz77_rle_1000_ffi_cheatcode::mk_input(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(input.len());
            test_text_lz77_rle_1000_ffi_cheatcode::run(&input[..k])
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
