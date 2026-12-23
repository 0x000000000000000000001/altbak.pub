// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn is_ident(c: char) -> bool {
    c.is_ascii_alphanumeric() || c == '_'
}

fn uncons(s: &str) -> Option<(char, &str)> {
    let mut chars = s.chars();
    chars.next().map(|head| (head, chars.as_str()))
}

fn count_prefix<P>(p: P, s: &str) -> (usize, usize)
where
    P: Fn(char) -> bool,
{
    let mut count = 0_usize;
    let mut bytes = 0_usize;
    for c in s.chars() {
        if p(c) {
            count += 1;
            bytes += c.len_utf8();
        } else {
            break;
        }
    }
    (count, bytes)
}

pub fn Test_StringUnconsCountPrefix1kFFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input = std::rc::Rc::new("alpha123 + beta_45 = gamma9; ".repeat(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let mut rem = input.as_str();
            let mut idx = 0_i64;
            let mut acc = 0_i64;
            while let Some((head, tail)) = uncons(rem) {
                if is_ident(head) {
                    let (rest_len, rest_bytes) = count_prefix(is_ident, tail);
                    acc += (1 + rest_len as i64) * (1 + (idx % 3)) + (head as i64);
                    rem = &tail[rest_bytes..];
                } else {
                    acc += head as i64;
                    rem = tail;
                }
                idx += 1;
            }
            acc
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
