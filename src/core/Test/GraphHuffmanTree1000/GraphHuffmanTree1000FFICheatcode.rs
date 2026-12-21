// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_graph_huffman_tree_1000_cheat {
    const MOD: i64 = 1_000_003;
    const NONE: usize = usize::MAX;

    #[derive(Clone, Copy)]
    struct HNode {
        w: i32,
        sym: i32,
        l: usize,
        r: usize,
    }

    pub fn build_syms(n: usize) -> Vec<usize> {
        let mut out = Vec::with_capacity(n);
        for i in 0..n {
            out.push(((i * 37 + 11) % 256) as usize);
        }
        out
    }

    fn huf_wsum(pool: &[HNode], idx: usize, depth: i64) -> i64 {
        let n = pool[idx];
        if n.l == NONE {
            (n.w as i64 * depth + n.sym as i64) % MOD
        } else {
            (huf_wsum(pool, n.l, depth + 1) + huf_wsum(pool, n.r, depth + 1)) % MOD
        }
    }

    #[inline]
    fn huf_up(pool: &[HNode], heap: &mut [usize], mut idx: usize) {
        while idx > 0 {
            let p = (idx - 1) >> 1;
            if pool[heap[idx]].w < pool[heap[p]].w {
                heap.swap(idx, p);
                idx = p;
            } else {
                break;
            }
        }
    }

    #[inline]
    fn huf_down(pool: &[HNode], heap: &mut [usize], sz: usize, mut idx: usize) {
        loop {
            let l = idx * 2 + 1;
            if l >= sz {
                break;
            }
            let s = if l + 1 < sz && pool[heap[l + 1]].w < pool[heap[l]].w {
                l + 1
            } else {
                l
            };
            if pool[heap[s]].w < pool[heap[idx]].w {
                heap.swap(idx, s);
                idx = s;
            } else {
                break;
            }
        }
    }

    pub fn run(syms: &[usize], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(syms.len());
        let mut freqs = [0_i32; 256];
        for &s in &syms[..k] {
            freqs[s] += 1;
        }
        let mut pool = [HNode {
            w: 0,
            sym: 0,
            l: NONE,
            r: NONE,
        }; 512];
        let mut np = 0_usize;
        let mut heap = [0_usize; 256];
        let mut hsz = 0_usize;
        for (i, &f) in freqs.iter().enumerate() {
            if f > 0 {
                pool[np] = HNode {
                    w: f,
                    sym: i as i32,
                    l: NONE,
                    r: NONE,
                };
                heap[hsz] = np;
                np += 1;
                huf_up(&pool, &mut heap, hsz);
                hsz += 1;
            }
        }
        while hsz > 1 {
            let a = heap[0];
            hsz -= 1;
            heap[0] = heap[hsz];
            if hsz > 0 {
                huf_down(&pool, &mut heap, hsz, 0);
            }
            let b = heap[0];
            hsz -= 1;
            heap[0] = heap[hsz];
            if hsz > 0 {
                huf_down(&pool, &mut heap, hsz, 0);
            }
            pool[np] = HNode {
                w: pool[a].w + pool[b].w,
                sym: -1,
                l: a,
                r: b,
            };
            heap[hsz] = np;
            np += 1;
            huf_up(&pool, &mut heap, hsz);
            hsz += 1;
        }
        let mut bits = if hsz == 1 {
            huf_wsum(&pool, heap[0], 0)
        } else {
            0
        };
        for &f in &freqs {
            bits = (bits * 3 + f as i64) % MOD;
        }
        bits
    }
}

pub fn Test_GraphHuffmanTree1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let syms = std::rc::Rc::new(ffi_impl_graph_huffman_tree_1000_cheat::build_syms(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_graph_huffman_tree_1000_cheat::run(&syms, count)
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
