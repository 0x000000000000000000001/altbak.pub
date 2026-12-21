// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_text_json_printer_500_ffi_cheatcode {
    #[inline(always)]
    fn push_int(buf: &mut Vec<u8>, mut v: i32) {
        if v == 0 {
            buf.push(b'0');
            return;
        }
        if v < 0 {
            buf.push(b'-');
            v = -v;
        }
        let mut tmp = [0_u8; 12];
        let mut len = 0;
        while v > 0 {
            tmp[len] = b'0' + (v % 10) as u8;
            v /= 10;
            len += 1;
        }
        while len > 0 {
            len -= 1;
            buf.push(tmp[len]);
        }
    }

    #[inline(always)]
    fn push_esc(buf: &mut Vec<u8>, s: &[u8]) {
        buf.push(b'"');
        for &b in s {
            match b {
                b'"' => buf.extend_from_slice(b"\\\""),
                b'\\' => buf.extend_from_slice(b"\\\\"),
                b'\n' => buf.extend_from_slice(b"\\n"),
                _ => buf.push(b),
            }
        }
        buf.push(b'"');
    }

    pub fn build_names(n: usize) -> Vec<String> {
        let mut names = Vec::with_capacity(n);
        for i in 0..n {
            if i % 7 == 0 {
                names.push(format!("item_{i}\\\"ok"));
            } else {
                names.push(format!("item_{i}"));
            }
        }
        names
    }

    pub fn run(names: &[String]) -> i64 {
        let n = names.len();
        let mut buf: Vec<u8> = Vec::with_capacity((n * 96).max(16384));
        buf.push(b'[');
        for i in 0..n {
            if i > 0 {
                buf.push(b',');
            }
            let ii = i as i32;
            buf.extend_from_slice(b"{\"id\":");
            push_int(&mut buf, ii);
            buf.extend_from_slice(b",\"name\":");
            push_esc(&mut buf, names[i].as_bytes());
            buf.extend_from_slice(b",\"active\":");
            if i % 2 == 0 {
                buf.extend_from_slice(b"true");
            } else {
                buf.extend_from_slice(b"false");
            }
            buf.extend_from_slice(b",\"tags\":[");
            push_int(&mut buf, ii % 5);
            buf.push(b',');
            push_int(&mut buf, (ii * 3) % 11);
            buf.push(b',');
            if i % 4 == 0 {
                buf.extend_from_slice(b"null");
            } else {
                push_esc(&mut buf, b"std");
            }
            buf.extend_from_slice(b"]}");
        }
        buf.push(b']');
        let mut h: i64 = 0;
        for &b in &buf {
            h = (h * 31 + b as i64) % 1_000_003;
        }
        ((buf.len() as i64) * 17 + h) % 1_000_003
    }
}

pub fn Test_TextJsonPrinter500FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let names = std::rc::Rc::new(test_text_json_printer_500_ffi_cheatcode::build_names(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(names.len());
            test_text_json_printer_500_ffi_cheatcode::run(&names[..k])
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
