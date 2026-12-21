// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_graph_kruskal_uf_1000 {
    use std::rc::Rc;

    const MOD: i64 = 1_000_003;

    #[derive(Clone, Copy)]
    pub struct Edge {
        u: usize,
        v: usize,
        w: i32,
    }

    #[derive(Clone, Copy, PartialEq, Eq)]
    enum Color {
        Red,
        Black,
    }

    enum RBMap {
        Leaf,
        Node(Color, Rc<RBMap>, usize, usize, Rc<RBMap>),
    }

    fn mk_map(c: Color, l: Rc<RBMap>, k: usize, v: usize, r: Rc<RBMap>) -> Rc<RBMap> {
        Rc::new(RBMap::Node(c, l, k, v, r))
    }

    fn balance(c: Color, l: Rc<RBMap>, k: usize, v: usize, r: Rc<RBMap>) -> Rc<RBMap> {
        if c == Color::Black {
            if let RBMap::Node(Color::Red, ll, lk, lv, lr) = l.as_ref() {
                if let RBMap::Node(Color::Red, a, xk, xv, b) = ll.as_ref() {
                    return mk_map(
                        Color::Red,
                        mk_map(Color::Black, a.clone(), *xk, *xv, b.clone()),
                        *lk,
                        *lv,
                        mk_map(Color::Black, lr.clone(), k, v, r),
                    );
                }
                if let RBMap::Node(Color::Red, b, yk, yv, c_tree) = lr.as_ref() {
                    return mk_map(
                        Color::Red,
                        mk_map(Color::Black, ll.clone(), *lk, *lv, b.clone()),
                        *yk,
                        *yv,
                        mk_map(Color::Black, c_tree.clone(), k, v, r),
                    );
                }
            }
            if let RBMap::Node(Color::Red, rl, rk, rv, rr) = r.as_ref() {
                if let RBMap::Node(Color::Red, b, yk, yv, c_tree) = rl.as_ref() {
                    return mk_map(
                        Color::Red,
                        mk_map(Color::Black, l, k, v, b.clone()),
                        *yk,
                        *yv,
                        mk_map(Color::Black, c_tree.clone(), *rk, *rv, rr.clone()),
                    );
                }
                if let RBMap::Node(Color::Red, c_tree, zk, zv, d) = rr.as_ref() {
                    return mk_map(
                        Color::Red,
                        mk_map(Color::Black, l, k, v, rl.clone()),
                        *rk,
                        *rv,
                        mk_map(Color::Black, c_tree.clone(), *zk, *zv, d.clone()),
                    );
                }
            }
        }
        mk_map(c, l, k, v, r)
    }

    fn ins(t: &Rc<RBMap>, k: usize, v: usize, leaf: &Rc<RBMap>) -> Rc<RBMap> {
        match t.as_ref() {
            RBMap::Leaf => mk_map(Color::Red, leaf.clone(), k, v, leaf.clone()),
            RBMap::Node(c, l, tk, tv, r) => {
                if k < *tk {
                    balance(*c, ins(l, k, v, leaf), *tk, *tv, r.clone())
                } else if k > *tk {
                    balance(*c, l.clone(), *tk, *tv, ins(r, k, v, leaf))
                } else {
                    mk_map(*c, l.clone(), k, v, r.clone())
                }
            }
        }
    }

    fn map_insert(t: &Rc<RBMap>, k: usize, v: usize, leaf: &Rc<RBMap>) -> Rc<RBMap> {
        let res = ins(t, k, v, leaf);
        match res.as_ref() {
            RBMap::Node(_, l, rk, rv, r) => mk_map(Color::Black, l.clone(), *rk, *rv, r.clone()),
            RBMap::Leaf => res,
        }
    }

    fn map_get_or(t: &RBMap, k: usize, default: usize) -> usize {
        match t {
            RBMap::Leaf => default,
            RBMap::Node(_, l, tk, tv, r) => {
                if k < *tk {
                    map_get_or(l, k, default)
                } else if k > *tk {
                    map_get_or(r, k, default)
                } else {
                    *tv
                }
            }
        }
    }

    fn merge_sort(edges: &[Edge]) -> Vec<Edge> {
        if edges.len() <= 1 {
            return edges.to_vec();
        }
        let mid = edges.len() / 2;
        let left = merge_sort(&edges[..mid]);
        let right = merge_sort(&edges[mid..]);
        let mut out = Vec::with_capacity(edges.len());
        let (mut i, mut j) = (0, 0);
        while i < left.len() && j < right.len() {
            if left[i].w <= right[j].w {
                out.push(left[i]);
                i += 1;
            } else {
                out.push(right[j]);
                j += 1;
            }
        }
        out.extend_from_slice(&left[i..]);
        out.extend_from_slice(&right[j..]);
        out
    }

    fn find_root(x: usize, parent: Rc<RBMap>, leaf: &Rc<RBMap>) -> (usize, Rc<RBMap>) {
        let p = map_get_or(&parent, x, x);
        if p == x {
            (x, parent)
        } else {
            let (root, parent1) = find_root(p, parent, leaf);
            let parent2 = if root == p {
                parent1
            } else {
                map_insert(&parent1, x, root, leaf)
            };
            (root, parent2)
        }
    }

    pub fn build_edges(n: usize) -> Vec<Edge> {
        if n == 0 {
            return Vec::new();
        }
        (0..n)
            .flat_map(|u| {
                let ui = u as i32;
                let ni = n as i32;
                [
                    Edge {
                        u,
                        v: (ui + 1).rem_euclid(ni) as usize,
                        w: 1 + (ui * 17 + 3).rem_euclid(997),
                    },
                    Edge {
                        u,
                        v: (ui * 7 + 13).rem_euclid(ni) as usize,
                        w: 1 + (ui * 31 + 11).rem_euclid(997),
                    },
                    Edge {
                        u,
                        v: (ui * 13 + 29).rem_euclid(ni) as usize,
                        w: 1 + (ui * 47 + 5).rem_euclid(997),
                    },
                ]
            })
            .collect()
    }

    pub fn run(edges: &[Edge], fixture_n: usize, count: i64) -> i64 {
        let n = (count.max(0) as usize).min(fixture_n);
        if n <= 1 {
            return 0;
        }
        let m = (n * 3).min(edges.len());
        let sorted = merge_sort(&edges[..m]);
        let leaf = Rc::new(RBMap::Leaf);
        let (_, _, taken, total) = sorted.iter().fold(
            (leaf.clone(), leaf.clone(), 0_usize, 0_i64),
            |(parent, rank, taken, total), &e| {
                if taken >= n - 1 || e.u >= n || e.v >= n {
                    return (parent, rank, taken, total);
                }
                let (ru, p1) = find_root(e.u, parent, &leaf);
                let (rv, p2) = find_root(e.v, p1, &leaf);
                if ru == rv {
                    (p2, rank, taken, total)
                } else {
                    let rku = map_get_or(&rank, ru, 0);
                    let rkv = map_get_or(&rank, rv, 0);
                    let (p3, r3) = if rku < rkv {
                        (map_insert(&p2, ru, rv, &leaf), rank)
                    } else if rku > rkv {
                        (map_insert(&p2, rv, ru, &leaf), rank)
                    } else {
                        (
                            map_insert(&p2, rv, ru, &leaf),
                            map_insert(&rank, ru, rku + 1, &leaf),
                        )
                    };
                    (p3, r3, taken + 1, (total + e.w as i64).rem_euclid(MOD))
                }
            },
        );
        (total * 13 + taken as i64).rem_euclid(MOD)
    }
}

pub fn Test_GraphKruskalUf1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let nv = n.max(0) as usize;
        let edges = std::rc::Rc::new(ffi_impl_graph_kruskal_uf_1000::build_edges(nv));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_graph_kruskal_uf_1000::run(&edges, nv, count)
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
