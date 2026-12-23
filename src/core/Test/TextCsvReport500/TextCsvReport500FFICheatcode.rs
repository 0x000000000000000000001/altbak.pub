// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_text_csv_report_500_ffi_cheatcode {
    pub fn mk_csv(n: usize) -> String {
        let cats = ["books", "food", "tech", "home", "music", "games", "tools", "sport"];
        let mut out = String::with_capacity(n * 40);
        for i in 0..n {
            if i > 0 {
                out.push('\n');
            }
            let ii = i as i32;
            let qty = 1 + (ii * 3).rem_euclid(9);
            let price = 100 + (ii * 47 + 19).rem_euclid(900);
            if i % 5 == 0 {
                out.push_str(&format!("{i},{},{qty},{price},\"item, {i}\"", cats[i % 8]));
            } else {
                out.push_str(&format!("{i},{},{qty},{price},item_{i}", cats[i % 8]));
            }
        }
        out
    }

    pub fn run(text: &str, max_lines: usize) -> i64 {
        let sorted_cats: [&[u8]; 8] = [
            b"books", b"food", b"games", b"home", b"music", b"sport", b"tech", b"tools",
        ];
        let mut cnt = [0_i64; 8];
        let mut tot = [0_i64; 8];
        let mut mx = [0_i64; 8];
        let bytes = text.as_bytes();
        let n = bytes.len();
        let mut p = 0_usize;
        let mut lines = 0_usize;

        while p < n && lines < max_lines {
            lines += 1;
            // field 0: id
            while p < n && bytes[p] != b',' && bytes[p] != b'\n' {
                p += 1;
            }
            if p < n && bytes[p] == b',' {
                p += 1;
            }
            // field 1: cat
            let cs = p;
            while p < n && bytes[p] != b',' && bytes[p] != b'\n' {
                p += 1;
            }
            let cat = &bytes[cs..p];
            if p < n && bytes[p] == b',' {
                p += 1;
            }
            // field 2: qty
            let mut qty: i64 = 0;
            while p < n && bytes[p].is_ascii_digit() {
                qty = qty * 10 + (bytes[p] - b'0') as i64;
                p += 1;
            }
            while p < n && bytes[p] != b',' && bytes[p] != b'\n' {
                p += 1;
            }
            if p < n && bytes[p] == b',' {
                p += 1;
            }
            // field 3: price
            let mut price: i64 = 0;
            while p < n && bytes[p].is_ascii_digit() {
                price = price * 10 + (bytes[p] - b'0') as i64;
                p += 1;
            }
            while p < n && bytes[p] != b'\n' {
                p += 1;
            }
            if p < n && bytes[p] == b'\n' {
                p += 1;
            }
            for k in 0..8 {
                if sorted_cats[k] == cat {
                    let amt = qty * price;
                    cnt[k] += 1;
                    tot[k] += amt;
                    if amt > mx[k] {
                        mx[k] = amt;
                    }
                    break;
                }
            }
        }

        let mut acc: i64 = 0;
        for k in 0..8 {
            if cnt[k] > 0 {
                acc = (acc * 31 + cnt[k] * 7 + tot[k] + mx[k]) % 1_000_003;
            }
        }
        acc
    }
}

pub fn Test_TextCsvReport500FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let csv = std::rc::Rc::new(test_text_csv_report_500_ffi_cheatcode::mk_csv(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_text_csv_report_500_ffi_cheatcode::run(&csv, count.max(0) as usize)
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
