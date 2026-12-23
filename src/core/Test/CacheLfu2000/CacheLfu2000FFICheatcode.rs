// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_cache_lfu_2000_ffi_cheatcode {
    #[derive(Clone, Copy)]
    pub struct CacheOp {
        is_put: bool,
        k: i32,
        v: i32,
    }

    #[derive(Clone, Copy)]
    struct LfuItem {
        k: i32,
        v: i32,
        freq: i32,
        tick: i32,
    }

    #[inline(always)]
    fn hash_i32(k: i32) -> u32 {
        let mut x = k as u32;
        x = ((x >> 16) ^ x).wrapping_mul(0x45d9_f3b);
        (x >> 16) ^ x
    }

    #[inline(always)]
    fn lfu_less(a: LfuItem, b: LfuItem) -> bool {
        a.freq < b.freq || (a.freq == b.freq && a.tick < b.tick)
    }

    #[inline(always)]
    fn ht_set(ht_key: &[i32; 512], ht_pos: &mut [i32; 512], key: i32, newp: i32) {
        let mut s = (hash_i32(key) & 511) as usize;
        while ht_pos[s] != -1 {
            if ht_pos[s] >= 0 && ht_key[s] == key {
                ht_pos[s] = newp;
                break;
            }
            s = (s + 1) & 511;
        }
    }

    #[inline(always)]
    fn sift_down(
        items: &mut [LfuItem; 128],
        sz: usize,
        ht_key: &[i32; 512],
        ht_pos: &mut [i32; 512],
        mut i: usize,
    ) {
        loop {
            let l = i * 2 + 1;
            if l >= sz {
                break;
            }
            let s = if l + 1 < sz && lfu_less(items[l + 1], items[l]) {
                l + 1
            } else {
                l
            };
            if lfu_less(items[s], items[i]) {
                items.swap(i, s);
                ht_set(ht_key, ht_pos, items[i].k, i as i32);
                ht_set(ht_key, ht_pos, items[s].k, s as i32);
                i = s;
            } else {
                break;
            }
        }
    }

    #[inline(always)]
    fn sift_up(
        items: &mut [LfuItem; 128],
        ht_key: &[i32; 512],
        ht_pos: &mut [i32; 512],
        mut i: usize,
    ) {
        while i > 0 {
            let p = (i - 1) >> 1;
            if lfu_less(items[i], items[p]) {
                items.swap(i, p);
                ht_set(ht_key, ht_pos, items[i].k, i as i32);
                ht_set(ht_key, ht_pos, items[p].k, p as i32);
                i = p;
            } else {
                break;
            }
        }
    }

    pub fn build_ops(n: usize) -> Vec<CacheOp> {
        let mut ops = Vec::with_capacity(n);
        for i in 0..n {
            let ii = i as i32;
            ops.push(CacheOp {
                is_put: ii % 3 == 0,
                k: (ii * 29 + 7).rem_euclid(180),
                v: (ii * 13 + 3).rem_euclid(997),
            });
        }
        ops
    }

    pub fn run(ops: &[CacheOp]) -> i64 {
        let mut items = [LfuItem {
            k: 0,
            v: 0,
            freq: 0,
            tick: 0,
        }; 128];
        let mut ht_key = [0_i32; 512];
        let mut ht_pos = [-1_i32; 512];
        let mut sz: usize = 0;
        let mut clk: i32 = 0;
        let mut acc: i64 = 0;

        for &op in ops {
            let mut s = (hash_i32(op.k) & 511) as usize;
            let mut found: i32 = -1;
            let mut first_tomb: i32 = -1;
            while ht_pos[s] != -1 {
                if ht_pos[s] == -2 {
                    if first_tomb < 0 {
                        first_tomb = s as i32;
                    }
                } else if ht_key[s] == op.k {
                    found = ht_pos[s];
                    break;
                }
                s = (s + 1) & 511;
            }
            if !op.is_put {
                if found < 0 {
                    acc = (acc * 5 + 1) % 1_000_003;
                    continue;
                }
                let f = found as usize;
                acc = (acc * 5 + items[f].v as i64) % 1_000_003;
                clk += 1;
                items[f].freq += 1;
                items[f].tick = clk;
                sift_down(&mut items, sz, &ht_key, &mut ht_pos, f);
            } else {
                clk += 1;
                if found >= 0 {
                    let f = found as usize;
                    items[f].v = op.v;
                    items[f].freq += 1;
                    items[f].tick = clk;
                    sift_down(&mut items, sz, &ht_key, &mut ht_pos, f);
                } else if sz >= 128 {
                    ht_set(&ht_key, &mut ht_pos, items[0].k, -2);
                    items[0] = LfuItem {
                        k: op.k,
                        v: op.v,
                        freq: 1,
                        tick: clk,
                    };
                    let ins = if first_tomb >= 0 {
                        first_tomb as usize
                    } else {
                        s
                    };
                    ht_key[ins] = op.k;
                    ht_pos[ins] = 0;
                    sift_down(&mut items, sz, &ht_key, &mut ht_pos, 0);
                } else {
                    let idx = sz;
                    sz += 1;
                    items[idx] = LfuItem {
                        k: op.k,
                        v: op.v,
                        freq: 1,
                        tick: clk,
                    };
                    let ins = if first_tomb >= 0 {
                        first_tomb as usize
                    } else {
                        s
                    };
                    ht_key[ins] = op.k;
                    ht_pos[ins] = idx as i32;
                    sift_up(&mut items, &ht_key, &mut ht_pos, idx);
                }
            }
        }
        acc
    }
}

pub fn Test_CacheLfu2000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let ops = std::rc::Rc::new(test_cache_lfu_2000_ffi_cheatcode::build_ops(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(ops.len());
            test_cache_lfu_2000_ffi_cheatcode::run(&ops[..k])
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
