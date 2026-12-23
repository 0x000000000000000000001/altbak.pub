// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_StringShowEscapes1kFFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input = std::rc::Rc::new("line\"a\\b\tc\n123456789".repeat(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let bytes = input.as_bytes();
            let mut out = String::with_capacity(bytes.len() + bytes.len() / 4 + 2);
            out.push('"');
            let mut start = 0_usize;
            for (i, &b) in bytes.iter().enumerate() {
                let esc = match b {
                    b'\\' => "\\\\",
                    b'"' => "\\\"",
                    b'\n' => "\\n",
                    b'\r' => "\\r",
                    b'\t' => "\\t",
                    _ => continue,
                };
                if start < i {
                    out.push_str(&input[start..i]);
                }
                out.push_str(esc);
                start = i + 1;
            }
            if start < bytes.len() {
                out.push_str(&input[start..]);
            }
            out.push('"');
            let mut total = 0_i64;
            for &b in out.as_bytes() {
                total += b as i64;
            }
            total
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
