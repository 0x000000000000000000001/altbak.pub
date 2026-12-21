// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_typeclass_generic {
    use std::cmp::Ordering;

    pub(super) struct GVal {
        tag: u8,
        b: bool,
        a: i64,
        c: i64,
        s: String,
    }

    #[inline]
    fn push_bytes(buf: &mut [u8; 64], pos: &mut usize, bytes: &[u8]) {
        let end = *pos + bytes.len();
        buf[*pos..end].copy_from_slice(bytes);
        *pos = end;
    }

    #[inline]
    fn push_i64(buf: &mut [u8; 64], pos: &mut usize, v: i64) {
        if v == 0 {
            buf[*pos] = b'0';
            *pos += 1;
            return;
        }
        let mut neg = false;
        let mut u: u64 = if v < 0 {
            neg = true;
            v.wrapping_neg() as u64
        } else {
            v as u64
        };
        if neg {
            buf[*pos] = b'-';
            *pos += 1;
        }
        let mut tmp = [0_u8; 20];
        let mut len = 0_usize;
        while u > 0 {
            tmp[len] = b'0' + (u % 10) as u8;
            u /= 10;
            len += 1;
        }
        while len > 0 {
            len -= 1;
            buf[*pos] = tmp[len];
            *pos += 1;
        }
    }

    pub(super) fn build_vals(size: usize) -> Vec<GVal> {
        let mut xs = Vec::with_capacity(size);
        for i in 0..size {
            let ii = i as i64;
            let v = match i % 6 {
                0 => GVal { tag: 0, b: false, a: 0, c: 0, s: String::new() },
                1 => GVal { tag: 1, b: i % 2 == 0, a: 0, c: 0, s: String::new() },
                2 => GVal { tag: 2, b: false, a: ii * 7, c: 0, s: String::new() },
                3 => GVal { tag: 3, b: false, a: 0, c: 0, s: format!("str_{}", ii % 31) },
                4 => GVal { tag: 4, b: false, a: ii, c: 0, s: format!("p_{}", ii % 19) },
                _ => GVal { tag: 5, b: false, a: ii, c: ii * 3, s: format!("n_{}", ii % 23) },
            };
            xs.push(v);
        }
        xs
    }

    pub(super) fn run(xs: &[GVal], count: usize) -> i64 {
        let k = count.min(xs.len());
        let mut acc = 0_i64;
        let mut buf = [0_u8; 64];
        let mut i = 0_usize;
        while i + 1 < k {
            let x = &xs[i];
            let y = &xs[i + 1];
            let ord = x.tag.cmp(&y.tag).then_with(|| match x.tag {
                0 => Ordering::Equal,
                1 => x.b.cmp(&y.b),
                2 => x.a.cmp(&y.a),
                3 => x.s.cmp(&y.s),
                4 => x.a.cmp(&y.a).then_with(|| x.s.cmp(&y.s)),
                _ => x.a.cmp(&y.a).then_with(|| x.s.cmp(&y.s)).then_with(|| x.c.cmp(&y.c)),
            });
            let (eq_bit, cmp_bit) = match ord {
                Ordering::Less => (0_i64, 2_i64),
                Ordering::Equal => (1_i64, 3_i64),
                Ordering::Greater => (0_i64, 5_i64),
            };
            let mut show_len = 0_i64;
            if (i & 3) == 0 {
                let mut pos = 0_usize;
                match x.tag {
                    0 => show_len = 5,
                    1 => show_len = if x.b { 12 } else { 13 },
                    2 => {
                        push_bytes(&mut buf, &mut pos, b"(GInt ");
                        push_i64(&mut buf, &mut pos, x.a);
                        push_bytes(&mut buf, &mut pos, b")");
                        show_len = pos as i64;
                    }
                    3 => show_len = 9 + x.s.len() as i64,
                    4 => {
                        push_bytes(&mut buf, &mut pos, b"(GPair ");
                        push_i64(&mut buf, &mut pos, x.a);
                        push_bytes(&mut buf, &mut pos, b" \"");
                        push_bytes(&mut buf, &mut pos, x.s.as_bytes());
                        push_bytes(&mut buf, &mut pos, b"\")");
                        show_len = pos as i64;
                    }
                    _ => {
                        push_bytes(&mut buf, &mut pos, b"(GNode ");
                        push_i64(&mut buf, &mut pos, x.a);
                        push_bytes(&mut buf, &mut pos, b" \"");
                        push_bytes(&mut buf, &mut pos, x.s.as_bytes());
                        push_bytes(&mut buf, &mut pos, b"\" ");
                        push_i64(&mut buf, &mut pos, x.c);
                        push_bytes(&mut buf, &mut pos, b")");
                        show_len = pos as i64;
                    }
                }
            }
            acc = (acc + eq_bit + cmp_bit + show_len) % 1_000_003;
            i += 1;
        }
        acc
    }
}

pub fn Test_TypeclassGeneric2000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let xs = std::rc::Rc::new(imp_typeclass_generic::build_vals(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_typeclass_generic::run(&xs, count.max(0) as usize)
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
