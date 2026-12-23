// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_text_lz77_rle_1000_ffi {
    use std::rc::Rc;

    #[derive(Clone, Copy)]
    enum Token {
        Literal(i32),
        Match(usize, usize),
    }

    #[derive(Clone)]
    struct ListNode {
        head: i32,
        tail: List,
    }

    type List = Option<Rc<ListNode>>;

    fn cons(head: i32, tail: List) -> List {
        Some(Rc::new(ListNode { head, tail }))
    }

    fn nth_from_head(list: &List, mut idx: usize) -> i32 {
        let mut cur = list.as_deref();
        while let Some(node) = cur {
            if idx == 0 {
                return node.head;
            }
            idx -= 1;
            cur = node.tail.as_deref();
        }
        0
    }

    fn rev_to_vec(mut list: List) -> Vec<i32> {
        let mut rev = None;
        let mut count = 0;
        while let Some(node) = list {
            rev = cons(node.head, rev);
            count += 1;
            list = node.tail.clone();
        }
        let mut out = Vec::with_capacity(count);
        let mut cur = rev;
        while let Some(node) = cur {
            out.push(node.head);
            cur = node.tail.clone();
        }
        out
    }

    fn match_len(input: &[i32], p1: usize, p2: usize) -> usize {
        (0..18)
            .take_while(|&acc| p2 + acc < input.len() && input[p1 + acc] == input[p2 + acc])
            .count()
    }

    fn find_best(input: &[i32], pos: usize) -> (usize, usize) {
        let win_start = pos.saturating_sub(64);
        (win_start..pos).fold((0_usize, 0_usize), |(best_dist, best_len), cur| {
            let l = match_len(input, cur, pos);
            if l > best_len {
                (pos - cur, l)
            } else {
                (best_dist, best_len)
            }
        })
    }

    fn compress(input: &[i32]) -> Vec<Token> {
        fn go(input: &[i32], pos: usize, mut acc: Vec<Token>) -> Vec<Token> {
            if pos >= input.len() {
                return acc;
            }
            let (dist, len) = find_best(input, pos);
            if len >= 3 {
                acc.push(Token::Match(dist, len));
                go(input, pos + len, acc)
            } else {
                acc.push(Token::Literal(input[pos]));
                go(input, pos + 1, acc)
            }
        }
        go(input, 0, Vec::new())
    }

    fn decompress(tokens: &[Token]) -> Vec<i32> {
        let rev_list = tokens.iter().fold(None, |list, &tok| match tok {
            Token::Literal(b) => cons(b, list),
            Token::Match(dist, len) => (0..len).fold(list, |acc, _| {
                let v = nth_from_head(&acc, dist - 1);
                cons(v, acc)
            }),
        });
        rev_to_vec(rev_list)
    }

    fn checksum(xs: &[i32]) -> i64 {
        xs.iter()
            .fold(0_i64, |acc, &v| (acc * 31 + v as i64).rem_euclid(1_000_003))
    }

    pub fn mk_input(n: usize) -> Vec<i32> {
        (0..n)
            .map(|i| {
                let ii = i as i32;
                let blk = ii.rem_euclid(32);
                if blk < 16 {
                    65 + blk.rem_euclid(6)
                } else {
                    65 + (ii * 7 + blk).rem_euclid(12)
                }
            })
            .collect()
    }

    pub fn run(input: &[i32]) -> i64 {
        let toks = compress(input);
        let rt = decompress(&toks);
        ((toks.len() as i64) * 17 + checksum(&rt)).rem_euclid(1_000_003)
    }
}

pub fn Test_TextLz77Rle1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input = std::rc::Rc::new(test_text_lz77_rle_1000_ffi::mk_input(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(input.len());
            test_text_lz77_rle_1000_ffi::run(&input[..k])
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
