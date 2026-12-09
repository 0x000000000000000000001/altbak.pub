// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_graph_word_ladder_bfs_cheat {
    const MOD: i64 = 1_000_003;
    const ALPHABET: [u8; 4] = [b'a', b'b', b'c', b'd'];

    pub fn build_vocab() -> Vec<[u8; 4]> {
        let mut out = Vec::with_capacity(200);
        for i in 0..256_usize {
            if (i * 7 + 3) % 10 < 7 || i == 0 || i == 255 {
                out.push([
                    ALPHABET[(i / 64) & 3],
                    ALPHABET[(i / 16) & 3],
                    ALPHABET[(i / 4) & 3],
                    ALPHABET[i & 3],
                ]);
            }
        }
        out
    }

    #[inline(always)]
    fn hash_str4(s: &[u8; 4]) -> u32 {
        let mut h = 2166136261_u32;
        for &b in s {
            h ^= b as u32;
            h = h.wrapping_mul(16777619);
        }
        h
    }

    fn run_once(words: &[[u8; 4]]) -> i64 {
        let nw = words.len();
        let mut ht_idx = [-1_i32; 512];
        let mut dist = [-1_i32; 256];
        for i in 0..nw {
            let mut slot = (hash_str4(&words[i]) & 511) as usize;
            while ht_idx[slot] != -1 {
                slot = (slot + 1) & 511;
            }
            ht_idx[slot] = i as i32;
        }
        let mut q = [0_usize; 256];
        let mut qh = 0_usize;
        let mut qt = 0_usize;
        dist[0] = 0;
        q[qt] = 0;
        qt += 1;
        while qh < qt {
            let u = q[qh];
            qh += 1;
            let mut cand = words[u];
            for pos in 0..4 {
                let orig = cand[pos];
                for &ch in &ALPHABET {
                    if ch == orig {
                        continue;
                    }
                    cand[pos] = ch;
                    let mut slot = (hash_str4(&cand) & 511) as usize;
                    while ht_idx[slot] != -1 {
                        let v = ht_idx[slot] as usize;
                        if words[v] == cand {
                            if dist[v] < 0 {
                                dist[v] = dist[u] + 1;
                                q[qt] = v;
                                qt += 1;
                            }
                            break;
                        }
                        slot = (slot + 1) & 511;
                    }
                }
                cand[pos] = orig;
            }
        }
        let mut total = 0_i64;
        for &d in &dist[..nw] {
            if d >= 0 {
                total = (total * 31 + d as i64 + 1) % MOD;
            }
        }
        total
    }

    pub fn run(words: &[[u8; 4]], count: i64) -> i64 {
        let nw = if count > 0 { (count as usize).min(words.len()) } else { words.len() };
        run_once(&words[..nw])
    }
}

pub fn Test_GraphWordLadderBfsFFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let words = std::rc::Rc::new(ffi_impl_graph_word_ladder_bfs_cheat::build_vocab());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_graph_word_ladder_bfs_cheat::run(&words, count)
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
