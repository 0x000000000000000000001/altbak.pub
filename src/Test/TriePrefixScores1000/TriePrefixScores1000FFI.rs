// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_trie_prefix_scores_1000_ffi {
    use std::rc::Rc;

    #[derive(Clone)]
    struct TrieNode {
        count: i32,
        children: [Option<Rc<TrieNode>>; 8],
    }

    fn empty_node() -> Rc<TrieNode> {
        Rc::new(TrieNode {
            count: 0,
            children: [None, None, None, None, None, None, None, None],
        })
    }

    fn insert_word(node: &Rc<TrieNode>, word: &[u8]) -> Rc<TrieNode> {
        let Some((&ch, rest)) = word.split_first() else {
            return node.clone();
        };
        let idx = ch as usize;
        let child = match &node.children[idx] {
            Some(existing) => {
                let bumped = Rc::new(TrieNode {
                    count: existing.count + 1,
                    children: existing.children.clone(),
                });
                insert_word(&bumped, rest)
            }
            None => {
                let fresh = Rc::new(TrieNode {
                    count: 1,
                    children: [None, None, None, None, None, None, None, None],
                });
                insert_word(&fresh, rest)
            }
        };
        let mut next_children = node.children.clone();
        next_children[idx] = Some(child);
        Rc::new(TrieNode {
            count: node.count,
            children: next_children,
        })
    }

    fn score_word(node: &Rc<TrieNode>, word: &[u8], acc: i64) -> i64 {
        let Some((&ch, rest)) = word.split_first() else {
            return acc;
        };
        match &node.children[ch as usize] {
            None => acc,
            Some(nxt) => score_word(nxt, rest, acc + nxt.count as i64),
        }
    }

    pub fn build_words(n: usize) -> Vec<Vec<u8>> {
        (0..n)
            .map(|i| {
                let len = 4 + (i % 5);
                (0..len)
                    .map(|j| ((i * (j + 3) + j * 5 + 1) % 8) as u8)
                    .collect()
            })
            .collect()
    }

    pub fn run(words: &[Vec<u8>]) -> i64 {
        let root = words
            .iter()
            .fold(empty_node(), |trie, w| insert_word(&trie, w));
        words.iter().fold(0_i64, |acc, w| {
            let s = score_word(&root, w, 0);
            (acc * 7 + s).rem_euclid(1_000_003)
        })
    }
}

pub fn Test_TriePrefixScores1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let words = std::rc::Rc::new(test_trie_prefix_scores_1000_ffi::build_words(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(words.len());
            test_trie_prefix_scores_1000_ffi::run(&words[..k])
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
