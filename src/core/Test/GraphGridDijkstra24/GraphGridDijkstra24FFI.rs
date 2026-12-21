// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_graph_grid_dijkstra_24 {
    use std::rc::Rc;

    const MOD: i64 = 1_000_003;
    const INF: i32 = 1_000_000_000;

    #[derive(Clone, Copy, PartialEq, Eq)]
    enum Color {
        Red,
        Black,
    }

    enum RBMap {
        Leaf,
        Node(Color, Rc<RBMap>, usize, i32, Rc<RBMap>),
    }

    fn mk_map(c: Color, l: Rc<RBMap>, k: usize, v: i32, r: Rc<RBMap>) -> Rc<RBMap> {
        Rc::new(RBMap::Node(c, l, k, v, r))
    }

    fn balance(c: Color, l: Rc<RBMap>, k: usize, v: i32, r: Rc<RBMap>) -> Rc<RBMap> {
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

    fn ins(t: &Rc<RBMap>, k: usize, v: i32, leaf: &Rc<RBMap>) -> Rc<RBMap> {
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

    fn map_insert(t: &Rc<RBMap>, k: usize, v: i32, leaf: &Rc<RBMap>) -> Rc<RBMap> {
        let res = ins(t, k, v, leaf);
        match res.as_ref() {
            RBMap::Node(_, l, rk, rv, r) => mk_map(Color::Black, l.clone(), *rk, *rv, r.clone()),
            RBMap::Leaf => res,
        }
    }

    fn map_get(t: &RBMap, k: usize) -> i32 {
        match t {
            RBMap::Leaf => INF,
            RBMap::Node(_, l, tk, tv, r) => {
                if k < *tk {
                    map_get(l, k)
                } else if k > *tk {
                    map_get(r, k)
                } else {
                    *tv
                }
            }
        }
    }

    // Persistent leftist min-heap keyed by distance.
    enum Heap {
        Empty,
        Node(usize, i32, usize, Rc<Heap>, Rc<Heap>),
    }

    fn heap_rank(h: &Heap) -> usize {
        match h {
            Heap::Empty => 0,
            Heap::Node(r, _, _, _, _) => *r,
        }
    }

    fn mk_heap(d: i32, u: usize, a: Rc<Heap>, b: Rc<Heap>) -> Rc<Heap> {
        let ra = heap_rank(&a);
        let rb = heap_rank(&b);
        if ra >= rb {
            Rc::new(Heap::Node(rb + 1, d, u, a, b))
        } else {
            Rc::new(Heap::Node(ra + 1, d, u, b, a))
        }
    }

    fn heap_merge(h1: &Rc<Heap>, h2: &Rc<Heap>) -> Rc<Heap> {
        match (h1.as_ref(), h2.as_ref()) {
            (Heap::Empty, _) => h2.clone(),
            (_, Heap::Empty) => h1.clone(),
            (Heap::Node(_, d1, u1, a1, b1), Heap::Node(_, d2, u2, a2, b2)) => {
                if d1 <= d2 {
                    mk_heap(*d1, *u1, a1.clone(), heap_merge(b1, h2))
                } else {
                    mk_heap(*d2, *u2, a2.clone(), heap_merge(h1, b2))
                }
            }
        }
    }

    fn heap_push(h: &Rc<Heap>, d: i32, u: usize, empty: &Rc<Heap>) -> Rc<Heap> {
        let single = Rc::new(Heap::Node(1, d, u, empty.clone(), empty.clone()));
        heap_merge(&single, h)
    }

    fn heap_pop(h: &Heap) -> Option<(i32, usize, Rc<Heap>)> {
        match h {
            Heap::Empty => None,
            Heap::Node(_, d, u, a, b) => Some((*d, *u, heap_merge(a, b))),
        }
    }

    pub fn build_weights(size: usize) -> Vec<i32> {
        (0..size * size)
            .map(|i| 1 + ((i as i32) * 29 + 13).rem_euclid(19))
            .collect()
    }

    pub fn run(weights: &[i32], fixture_size: usize, count: i64) -> i64 {
        let size = (count.max(0) as usize).min(fixture_size);
        if size == 0 {
            return 0;
        }
        let total = size * size;
        let leaf = Rc::new(RBMap::Leaf);
        let empty_heap = Rc::new(Heap::Empty);
        let w0 = weights[0];
        let mut dist = map_insert(&leaf, 0, w0, &leaf);
        let mut heap = heap_push(&empty_heap, w0, 0, &empty_heap);

        while let Some((d, u, rest_heap)) = heap_pop(&heap) {
            heap = rest_heap;
            if d > map_get(&dist, u) {
                continue;
            }
            let r = u / size;
            let c = u % size;
            let mut nbs = [usize::MAX; 4];
            let mut nn = 0;
            if r > 0 {
                nbs[nn] = u - size;
                nn += 1;
            }
            if r + 1 < size {
                nbs[nn] = u + size;
                nn += 1;
            }
            if c > 0 {
                nbs[nn] = u - 1;
                nn += 1;
            }
            if c + 1 < size {
                nbs[nn] = u + 1;
                nn += 1;
            }
            let (next_dist, next_heap) =
                nbs[..nn].iter().fold((dist, heap), |(dm, hp), &v| {
                    let nd = d + weights[v];
                    if nd < map_get(&dm, v) {
                        (
                            map_insert(&dm, v, nd, &leaf),
                            heap_push(&hp, nd, v, &empty_heap),
                        )
                    } else {
                        (dm, hp)
                    }
                });
            dist = next_dist;
            heap = next_heap;
        }

        (0..total).fold(0_i64, |acc, i| {
            (acc * 7 + map_get(&dist, i) as i64).rem_euclid(MOD)
        })
    }
}

pub fn Test_GraphGridDijkstra24FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let size = n.max(0) as usize;
        let weights = std::rc::Rc::new(ffi_impl_graph_grid_dijkstra_24::build_weights(size));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_graph_grid_dijkstra_24::run(&weights, size, count)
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
