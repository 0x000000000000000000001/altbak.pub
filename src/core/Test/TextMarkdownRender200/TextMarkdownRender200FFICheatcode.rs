// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_text_markdown_render_200_ffi_cheatcode {
    pub fn mk_doc(n: usize) -> String {
        let mut out = String::with_capacity(n * 48);
        for i in 0..n {
            if i > 0 {
                out.push('\n');
            }
            match i % 5 {
                0 => out.push_str(&format!("# Section {i} with `code_{i}`")),
                1 => out.push_str(&format!("## Sub **bold{i}** item")),
                2 => out.push_str(&format!("- bullet `k{i}` and **val{i}**")),
                3 => out.push_str(&format!("### Note {i}")),
                _ => out.push_str(&format!(
                    "Plain text line {i} with `inline` and **emphasis** end."
                )),
            }
        }
        out
    }

    #[inline(always)]
    fn render_inlines(buf: &mut Vec<u8>, s: &[u8]) {
        let n = s.len();
        let mut i = 0;
        while i < n {
            if s[i] == b'`' {
                let mut e = i + 1;
                while e < n && s[e] != b'`' {
                    e += 1;
                }
                buf.extend_from_slice(b"<code>");
                buf.extend_from_slice(&s[(i + 1)..e]);
                buf.extend_from_slice(b"</code>");
                i = e + 1;
            } else if s[i] == b'*' && i + 1 < n && s[i + 1] == b'*' {
                let mut e = i + 2;
                while e < n && s[e] != b'*' {
                    e += 1;
                }
                buf.extend_from_slice(b"<strong>");
                buf.extend_from_slice(&s[(i + 2)..e]);
                buf.extend_from_slice(b"</strong>");
                i = e + 2;
            } else {
                buf.push(s[i]);
                i += 1;
            }
        }
    }

    pub fn run(doc: &str, max_lines: usize) -> i64 {
        let bytes = doc.as_bytes();
        let n = bytes.len();
        let mut buf: Vec<u8> = Vec::with_capacity((max_lines * 80).max(16384));
        let mut p = 0;
        let mut lines = 0;
        while p < n && lines < max_lines {
            let ls = p;
            while p < n && bytes[p] != b'\n' {
                p += 1;
            }
            let line = &bytes[ls..p];
            let len = line.len();
            if lines > 0 {
                buf.push(b'\n');
            }
            lines += 1;
            if len >= 3 && &line[..3] == b"###" {
                buf.extend_from_slice(b"<h3>");
                if len > 4 {
                    render_inlines(&mut buf, &line[4..]);
                }
                buf.extend_from_slice(b"</h3>");
            } else if len >= 2 && &line[..2] == b"##" {
                buf.extend_from_slice(b"<h2>");
                if len > 3 {
                    render_inlines(&mut buf, &line[3..]);
                }
                buf.extend_from_slice(b"</h2>");
            } else if len >= 1 && line[0] == b'#' {
                buf.extend_from_slice(b"<h1>");
                if len > 2 {
                    render_inlines(&mut buf, &line[2..]);
                }
                buf.extend_from_slice(b"</h1>");
            } else if len >= 2 && &line[..2] == b"- " {
                buf.extend_from_slice(b"<li>");
                render_inlines(&mut buf, &line[2..]);
                buf.extend_from_slice(b"</li>");
            } else {
                buf.extend_from_slice(b"<p>");
                render_inlines(&mut buf, line);
                buf.extend_from_slice(b"</p>");
            }
            if p < n && bytes[p] == b'\n' {
                p += 1;
            }
        }
        let mut h: i64 = 0;
        for &b in &buf {
            h = (h * 31 + b as i64) % 1_000_003;
        }
        ((buf.len() as i64) * 13 + h) % 1_000_003
    }
}

pub fn Test_TextMarkdownRender200FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let doc = std::rc::Rc::new(test_text_markdown_render_200_ffi_cheatcode::mk_doc(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_text_markdown_render_200_ffi_cheatcode::run(&doc, count.max(0) as usize)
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
