// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

type AvlTree = Option<std::rc::Rc<AvlNode>>;

struct AvlNode {
    k: i64,
    v: i64,
    h: i32,
    l: AvlTree,
    r: AvlTree,
}

fn avl_ht(t: &AvlTree) -> i32 {
    match t {
        None => 0,
        Some(n) => n.h,
    }
}

fn avl_mk(k: i64, v: i64, l: AvlTree, r: AvlTree) -> std::rc::Rc<AvlNode> {
    let h = avl_ht(&l).max(avl_ht(&r)) + 1;
    std::rc::Rc::new(AvlNode { k, v, h, l, r })
}

fn avl_rot_r(n: &AvlNode) -> std::rc::Rc<AvlNode> {
    let l = n.l.as_ref().unwrap();
    avl_mk(
        l.k,
        l.v,
        l.l.clone(),
        Some(avl_mk(n.k, n.v, l.r.clone(), n.r.clone())),
    )
}

fn avl_rot_l(n: &AvlNode) -> std::rc::Rc<AvlNode> {
    let r = n.r.as_ref().unwrap();
    avl_mk(
        r.k,
        r.v,
        Some(avl_mk(n.k, n.v, n.l.clone(), r.l.clone())),
        r.r.clone(),
    )
}

fn avl_bal(k: i64, v: i64, l: AvlTree, r: AvlTree) -> std::rc::Rc<AvlNode> {
    let d = avl_ht(&l) - avl_ht(&r);
    if d > 1 {
        let ln = l.as_ref().unwrap();
        if avl_ht(&ln.l) >= avl_ht(&ln.r) {
            return avl_rot_r(&avl_mk(k, v, l, r));
        }
        let rot = Some(avl_rot_l(ln));
        return avl_rot_r(&avl_mk(k, v, rot, r));
    }
    if d < -1 {
        let rn = r.as_ref().unwrap();
        if avl_ht(&rn.r) >= avl_ht(&rn.l) {
            return avl_rot_l(&avl_mk(k, v, l, r));
        }
        let rot = Some(avl_rot_r(rn));
        return avl_rot_l(&avl_mk(k, v, l, rot));
    }
    avl_mk(k, v, l, r)
}

fn avl_ins(t: &AvlTree, k: i64, v: i64) -> AvlTree {
    match t {
        None => Some(avl_mk(k, v, None, None)),
        Some(n) => {
            if k < n.k {
                Some(avl_bal(n.k, n.v, avl_ins(&n.l, k, v), n.r.clone()))
            } else if k > n.k {
                Some(avl_bal(n.k, n.v, n.l.clone(), avl_ins(&n.r, k, v)))
            } else {
                Some(avl_mk(k, v, n.l.clone(), n.r.clone()))
            }
        }
    }
}

fn avl_lookup(mut t: &AvlTree, k: i64) -> i64 {
    while let Some(n) = t {
        if k < n.k {
            t = &n.l;
        } else if k > n.k {
            t = &n.r;
        } else {
            return n.v;
        }
    }
    0
}

fn avl_pop_min(t: &AvlNode) -> (i64, i64, AvlTree) {
    match &t.l {
        None => (t.k, t.v, t.r.clone()),
        Some(l) => {
            let (mk0, mv0, nl) = avl_pop_min(l);
            (mk0, mv0, Some(avl_bal(t.k, t.v, nl, t.r.clone())))
        }
    }
}

fn avl_del(t: &AvlTree, k: i64) -> AvlTree {
    let Some(n) = t else {
        return None;
    };
    if k < n.k {
        return Some(avl_bal(n.k, n.v, avl_del(&n.l, k), n.r.clone()));
    }
    if k > n.k {
        return Some(avl_bal(n.k, n.v, n.l.clone(), avl_del(&n.r, k)));
    }
    if n.l.is_none() {
        return n.r.clone();
    }
    let Some(r) = &n.r else {
        return n.l.clone();
    };
    let (mk0, mv0, nr) = avl_pop_min(r);
    Some(avl_bal(mk0, mv0, n.l.clone(), nr))
}

fn avl_sum_size(t: &AvlTree) -> (i64, i64) {
    match t {
        None => (0, 0),
        Some(n) => {
            let (ls, lc) = avl_sum_size(&n.l);
            let (rs, rc) = avl_sum_size(&n.r);
            (ls + n.v + rs, lc + 1 + rc)
        }
    }
}

fn map_key(i: i64) -> i64 {
    (i * 7919 + 104729) % 100003
}

pub fn Test_MapOrderedOps1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0);
        let pairs: std::rc::Rc<Vec<(i64, i64)>> =
            std::rc::Rc::new((0..len).map(|i| (map_key(i), i + 1)).collect());
        let queries: std::rc::Rc<Vec<i64>> = std::rc::Rc::new(
            (0..len)
                .map(|i| {
                    if i % 2 == 0 {
                        map_key(i)
                    } else {
                        map_key(i + len)
                    }
                })
                .collect(),
        );
        let deletes: std::rc::Rc<Vec<i64>> =
            std::rc::Rc::new((0..(len / 4)).map(|i| map_key(i * 4)).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let m = pairs
                .iter()
                .fold(None, |acc, &(k, v)| avl_ins(&acc, k, v));
            let lsum = queries
                .iter()
                .fold(0_i64, |acc, &k| acc + avl_lookup(&m, k));
            let m = deletes.iter().fold(m, |acc, &k| avl_del(&acc, k));
            let (rsum, sz) = avl_sum_size(&m);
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
