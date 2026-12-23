// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_text_markdown_render_200_ffi {
    enum Inline {
        Plain(String),
        Code(String),
        Bold(String),
    }

    enum Block {
        Heading(i32, Vec<Inline>),
        ListItem(Vec<Inline>),
        Paragraph(Vec<Inline>),
    }

    fn flush(buf: String, mut acc: Vec<Inline>) -> Vec<Inline> {
        if !buf.is_empty() {
            acc.push(Inline::Plain(buf));
        }
        acc
    }

    fn find_byte(bytes: &[u8], ch: u8, start: usize) -> usize {
        (start..bytes.len())
            .find(|&idx| bytes[idx] == ch)
            .unwrap_or(bytes.len())
    }

    fn parse_inlines(s: &str) -> Vec<Inline> {
        let bytes = s.as_bytes();
        let n = bytes.len();
        fn go(s: &str, bytes: &[u8], i: usize, n: usize, mut buf: String, acc: Vec<Inline>) -> Vec<Inline> {
            if i >= n {
                return flush(buf, acc);
            }
            if bytes[i] == b'`' {
                let end = find_byte(bytes, b'`', i + 1);
                let mut next_acc = flush(buf, acc);
                let slice_end = end.min(n);
                let slice_start = (i + 1).min(slice_end);
                next_acc.push(Inline::Code(s[slice_start..slice_end].to_string()));
                go(s, bytes, end + 1, n, String::new(), next_acc)
            } else if bytes[i] == b'*' && i + 1 < n && bytes[i + 1] == b'*' {
                let end = find_byte(bytes, b'*', i + 2);
                let mut next_acc = flush(buf, acc);
                let slice_end = end.min(n);
                let slice_start = (i + 2).min(slice_end);
                next_acc.push(Inline::Bold(s[slice_start..slice_end].to_string()));
                go(s, bytes, end + 2, n, String::new(), next_acc)
            } else {
                buf.push(bytes[i] as char);
                go(s, bytes, i + 1, n, buf, acc)
            }
        }
        go(s, bytes, 0, n, String::new(), Vec::new())
    }

    fn parse_line(line: &str) -> Block {
        if line.starts_with("###") {
            let rest = if line.len() > 4 { &line[4..] } else { "" };
            Block::Heading(3, parse_inlines(rest))
        } else if line.starts_with("##") {
            let rest = if line.len() > 3 { &line[3..] } else { "" };
            Block::Heading(2, parse_inlines(rest))
        } else if line.starts_with('#') {
            let rest = if line.len() > 2 { &line[2..] } else { "" };
            Block::Heading(1, parse_inlines(rest))
        } else if let Some(rest) = line.strip_prefix("- ") {
            Block::ListItem(parse_inlines(rest))
        } else {
            Block::Paragraph(parse_inlines(line))
        }
    }

    fn render_inline(inl: &Inline) -> String {
        match inl {
            Inline::Plain(s) => s.clone(),
            Inline::Code(s) => format!("<code>{s}</code>"),
            Inline::Bold(s) => format!("<strong>{s}</strong>"),
        }
    }

    fn render_block(blk: &Block) -> String {
        match blk {
            Block::Heading(lvl, xs) => {
                let body: String = xs.iter().map(render_inline).collect();
                format!("<h{lvl}>{body}</h{lvl}>")
            }
            Block::ListItem(xs) => {
                let body: String = xs.iter().map(render_inline).collect();
                format!("<li>{body}</li>")
            }
            Block::Paragraph(xs) => {
                let body: String = xs.iter().map(render_inline).collect();
                format!("<p>{body}</p>")
            }
        }
    }

    fn hash_str(s: &str) -> i64 {
        s.bytes()
            .fold(0_i64, |acc, b| (acc * 31 + b as i64).rem_euclid(1_000_003))
    }

    pub fn mk_doc(n: usize) -> String {
        let lines: Vec<String> = (0..n)
            .map(|i| match i % 5 {
                0 => format!("# Section {i} with `code_{i}`"),
                1 => format!("## Sub **bold{i}** item"),
                2 => format!("- bullet `k{i}` and **val{i}**"),
                3 => format!("### Note {i}"),
                _ => format!("Plain text line {i} with `inline` and **emphasis** end."),
            })
            .collect();
        lines.join("\n")
    }

    pub fn run(doc: &str, max_lines: usize) -> i64 {
        let rendered: Vec<String> = doc
            .split('\n')
            .take(max_lines)
            .map(|line| render_block(&parse_line(line)))
            .collect();
        let html = rendered.join("\n");
        ((html.len() as i64) * 13 + hash_str(&html)).rem_euclid(1_000_003)
    }
}

pub fn Test_TextMarkdownRender200FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let doc = std::rc::Rc::new(test_text_markdown_render_200_ffi::mk_doc(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_text_markdown_render_200_ffi::run(&doc, count.max(0) as usize)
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
