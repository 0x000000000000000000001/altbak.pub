// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

const AVL_NIL: u32 = u32::MAX;

#[derive(Clone, Copy)]
struct AvlArenaNode {
    k: i64,
    v: i64,
    h: i8,
    l: u32,
    r: u32,
}

fn arena_ht(pool: &[AvlArenaNode], idx: u32) -> i8 {
    if idx == AVL_NIL {
        0
    } else {
        pool[idx as usize].h
    }
}

fn arena_upd(pool: &mut [AvlArenaNode], idx: u32) {
    let n = pool[idx as usize];
    let hl = arena_ht(pool, n.l);
    let hr = arena_ht(pool, n.r);
    pool[idx as usize].h = hl.max(hr) + 1;
}

fn arena_rot_r(pool: &mut [AvlArenaNode], y: u32) -> u32 {
    let x = pool[y as usize].l;
    pool[y as usize].l = pool[x as usize].r;
    pool[x as usize].r = y;
    arena_upd(pool, y);
    arena_upd(pool, x);
    x
}

fn arena_rot_l(pool: &mut [AvlArenaNode], x: u32) -> u32 {
    let y = pool[x as usize].r;
    pool[x as usize].r = pool[y as usize].l;
    pool[y as usize].l = x;
    arena_upd(pool, x);
    arena_upd(pool, y);
    y
}

fn arena_bal(pool: &mut [AvlArenaNode], t: u32) -> u32 {
    arena_upd(pool, t);
    let l = pool[t as usize].l;
    let r = pool[t as usize].r;
    let d = arena_ht(pool, l) - arena_ht(pool, r);
    if d > 1 {
        let ll = pool[l as usize].l;
        let lr = pool[l as usize].r;
        if arena_ht(pool, ll) < arena_ht(pool, lr) {
            pool[t as usize].l = arena_rot_l(pool, l);
        }
        return arena_rot_r(pool, t);
    }
    if d < -1 {
        let rr = pool[r as usize].r;
        let rl = pool[r as usize].l;
        if arena_ht(pool, rr) < arena_ht(pool, rl) {
            pool[t as usize].r = arena_rot_r(pool, r);
        }
        return arena_rot_l(pool, t);
    }
    t
}

fn arena_ins(pool: &mut Vec<AvlArenaNode>, t: u32, k: i64, v: i64) -> u32 {
    if t == AVL_NIL {
        let idx = pool.len() as u32;
        pool.push(AvlArenaNode {
            k,
            v,
            h: 1,
            l: AVL_NIL,
            r: AVL_NIL,
        });
        return idx;
    }
    let tk = pool[t as usize].k;
    if k < tk {
        let nl = arena_ins(pool, pool[t as usize].l, k, v);
        pool[t as usize].l = nl;
    } else if k > tk {
        let nr = arena_ins(pool, pool[t as usize].r, k, v);
        pool[t as usize].r = nr;
    } else {
        pool[t as usize].v = v;
        return t;
    }
    arena_bal(pool, t)
}

fn arena_pop_min(pool: &mut [AvlArenaNode], t: u32) -> (u32, u32) {
    let l = pool[t as usize].l;
    if l == AVL_NIL {
        return (t, pool[t as usize].r);
    }
    let (mn, nl) = arena_pop_min(pool, l);
    pool[t as usize].l = nl;
    (mn, arena_bal(pool, t))
}

fn arena_del(pool: &mut [AvlArenaNode], t: u32, k: i64) -> u32 {
    if t == AVL_NIL {
        return AVL_NIL;
    }
    let tk = pool[t as usize].k;
    if k < tk {
        let nl = arena_del(pool, pool[t as usize].l, k);
        pool[t as usize].l = nl;
    } else if k > tk {
        let nr = arena_del(pool, pool[t as usize].r, k);
        pool[t as usize].r = nr;
    } else {
        let l = pool[t as usize].l;
        let r = pool[t as usize].r;
        if l == AVL_NIL {
            return r;
        }
        if r == AVL_NIL {
            return l;
        }
        let (mn, nr) = arena_pop_min(pool, r);
        pool[mn as usize].l = l;
        pool[mn as usize].r = nr;
        return arena_bal(pool, mn);
    }
    arena_bal(pool, t)
}

fn arena_sum_size(pool: &[AvlArenaNode], t: u32) -> (i64, i64) {
    if t == AVL_NIL {
        return (0, 0);
    }
    let n = pool[t as usize];
    let (ls, lc) = arena_sum_size(pool, n.l);
    let (rs, rc) = arena_sum_size(pool, n.r);
    (ls + n.v + rs, lc + 1 + rc)
}

fn map_key(i: i64) -> i64 {
    (i * 7919 + 104729) % 100003
}

pub fn Test_MapOrderedOps1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut keys = Vec::with_capacity(len);
        let mut vals = Vec::with_capacity(len);
        let mut queries = Vec::with_capacity(len);
        let mut deletes = Vec::with_capacity(len / 4);
        for i in 0..len as i64 {
            keys.push(map_key(i));
            vals.push(i + 1);
            if i % 2 == 0 {
                queries.push(map_key(i));
            } else {
                queries.push(map_key(i + len as i64));
            }
        }
        for i in 0..(len / 4) as i64 {
            deletes.push(map_key(i * 4));
        }
        let keys = std::rc::Rc::new(keys);
        let vals = std::rc::Rc::new(vals);
        let queries = std::rc::Rc::new(queries);
        let deletes = std::rc::Rc::new(deletes);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let mut pool = Vec::with_capacity(keys.len());
            let mut root = AVL_NIL;
            for i in 0..keys.len() {
                root = arena_ins(&mut pool, root, keys[i], vals[i]);
            }
            let mut lsum = 0_i64;
            for &k in queries.iter() {
                let mut cur = root;
                while cur != AVL_NIL {
                    let node = pool[cur as usize];
                    if k < node.k {
                        cur = node.l;
                    } else if k > node.k {
                        cur = node.r;
                    } else {
                        lsum += node.v;
                        break;
                    }
                }
            }
            for &k in deletes.iter() {
                root = arena_del(&mut pool, root, k);
            }
            let (rsum, sz) = arena_sum_size(&pool, root);
            lsum + rsum + sz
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
