// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_trie_prefix_scores_1000_ffi_cheatcode {
    pub struct Words {
        data: Vec<[u8; 8]>,
        lens: Vec<u8>,
    }

    pub fn build_words(n: usize) -> Words {
        let mut data = Vec::with_capacity(n);
        let mut lens = Vec::with_capacity(n);
        for i in 0..n {
            let len = 4 + (i % 5);
            let mut w = [0_u8; 8];
            for j in 0..len {
                w[j] = ((i * (j + 3) + j * 5 + 1) % 8) as u8;
            }
            data.push(w);
            lens.push(len as u8);
        }
        Words { data, lens }
    }

    pub fn run(words: &Words, count: usize) -> i64 {
        let n = count.min(words.lens.len());
        let cap = (n * 4).max(16);
        let mut children: Vec<[i32; 8]> = Vec::with_capacity(cap);
        let mut counts: Vec<i32> = Vec::with_capacity(cap);
        children.push([-1_i32; 8]);
        counts.push(0);

        for i in 0..n {
            let len = words.lens[i] as usize;
            let w = &words.data[i];
            let mut node = 0_usize;
            for j in 0..len {
                let ch = w[j] as usize;
                let nxt = children[node][ch];
                if nxt == -1 {
                    let allocated = children.len();
                    children[node][ch] = allocated as i32;
                    children.push([-1_i32; 8]);
                    counts.push(1);
                    node = allocated;
                } else {
                    let nu = nxt as usize;
                    counts[nu] += 1;
                    node = nu;
                }
            }
        }

        let mut acc: i64 = 0;
        for i in 0..n {
            let len = words.lens[i] as usize;
            let w = &words.data[i];
            let mut node = 0_usize;
            let mut s: i64 = 0;
            for j in 0..len {
                let nxt = children[node][w[j] as usize];
                if nxt == -1 {
                    break;
                }
                let nu = nxt as usize;
                s += counts[nu] as i64;
                node = nu;
            }
            acc = (acc * 7 + s) % 1_000_003;
        }
        acc
    }
}

pub fn Test_TriePrefixScores1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let words = std::rc::Rc::new(test_trie_prefix_scores_1000_ffi_cheatcode::build_words(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_trie_prefix_scores_1000_ffi_cheatcode::run(&words, count.max(0) as usize)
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
