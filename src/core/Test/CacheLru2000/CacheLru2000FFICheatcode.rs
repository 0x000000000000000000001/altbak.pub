// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_cache_lru_2000_ffi_cheatcode {
    #[derive(Clone, Copy)]
    pub struct CacheOp {
        is_put: bool,
        k: i32,
        v: i32,
    }

    #[derive(Clone, Copy)]
    struct LruNode {
        k: i32,
        v: i32,
        prev: i32,
        next: i32,
    }

    #[inline(always)]
    fn hash_i32(k: i32) -> u32 {
        let mut x = k as u32;
        x = ((x >> 16) ^ x).wrapping_mul(0x45d9_f3b);
        (x >> 16) ^ x
    }

    pub fn build_ops(n: usize) -> Vec<CacheOp> {
        let mut ops = Vec::with_capacity(n);
        for i in 0..n {
            let ii = i as i32;
            ops.push(CacheOp {
                is_put: ii % 3 == 0,
                k: (ii * 37 + 13).rem_euclid(192),
                v: (ii * 11 + 5).rem_euclid(997),
            });
        }
        ops
    }

    pub fn run(ops: &[CacheOp]) -> i64 {
        let mut nodes = [LruNode {
            k: 0,
            v: 0,
            prev: -1,
            next: -1,
        }; 128];
        let mut ht_key = [0_i32; 512];
        let mut ht_node = [-1_i32; 512];
        let mut head: i32 = -1;
        let mut tail: i32 = -1;
        let mut sz: usize = 0;
        let mut acc: i64 = 0;

        for &op in ops {
            let mut s = (hash_i32(op.k) & 511) as usize;
            let mut found: i32 = -1;
            let mut first_tomb: i32 = -1;
            while ht_node[s] != -1 {
                if ht_node[s] == -2 {
                    if first_tomb < 0 {
                        first_tomb = s as i32;
                    }
                } else if ht_key[s] == op.k {
                    found = ht_node[s];
                    break;
                }
                s = (s + 1) & 511;
            }
            if !op.is_put {
                if found < 0 {
                    acc = (acc * 3 + 1) % 1_000_003;
                    continue;
                }
                let f = found as usize;
                acc = (acc * 3 + nodes[f].v as i64) % 1_000_003;
                if found != head {
                    let prev = nodes[f].prev;
                    let next = nodes[f].next;
                    if prev >= 0 {
                        nodes[prev as usize].next = next;
                    }
                    if next >= 0 {
                        nodes[next as usize].prev = prev;
                    }
                    if found == tail {
                        tail = prev;
                    }
                    nodes[f].prev = -1;
                    nodes[f].next = head;
                    if head >= 0 {
                        nodes[head as usize].prev = found;
                    }
                    head = found;
                }
            } else if found >= 0 {
                let f = found as usize;
                nodes[f].v = op.v;
                if found != head {
                    let prev = nodes[f].prev;
                    let next = nodes[f].next;
                    if prev >= 0 {
                        nodes[prev as usize].next = next;
                    }
                    if next >= 0 {
                        nodes[next as usize].prev = prev;
                    }
                    if found == tail {
                        tail = prev;
                    }
                    nodes[f].prev = -1;
                    nodes[f].next = head;
                    if head >= 0 {
                        nodes[head as usize].prev = found;
                    }
                    head = found;
                }
            } else {
                let idx: i32 = if sz < 128 {
                    let id = sz as i32;
                    sz += 1;
                    id
                } else {
                    let id = tail;
                    let iu = id as usize;
                    let mut es = (hash_i32(nodes[iu].k) & 511) as usize;
                    while ht_node[es] != -1 {
                        if ht_node[es] == id {
                            ht_node[es] = -2;
                            break;
                        }
                        es = (es + 1) & 511;
                    }
                    tail = nodes[iu].prev;
                    if tail >= 0 {
                        nodes[tail as usize].next = -1;
                    } else {
                        head = -1;
                    }
                    id
                };
                let iu = idx as usize;
                nodes[iu] = LruNode {
                    k: op.k,
                    v: op.v,
                    prev: -1,
                    next: head,
                };
                if head >= 0 {
                    nodes[head as usize].prev = idx;
                } else {
                    tail = idx;
                }
                head = idx;
                let ins = if first_tomb >= 0 {
                    first_tomb as usize
                } else {
                    s
                };
                ht_key[ins] = op.k;
                ht_node[ins] = idx;
            }
        }
        acc
    }
}

pub fn Test_CacheLru2000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let ops = std::rc::Rc::new(test_cache_lru_2000_ffi_cheatcode::build_ops(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(ops.len());
            test_cache_lru_2000_ffi_cheatcode::run(&ops[..k])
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
