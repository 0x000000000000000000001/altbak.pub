// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_graph_huffman_tree_1000 {
    use std::rc::Rc;

    const MOD: i64 = 1_000_003;

    enum HTree {
        HLeaf(i32, i32),
        HNode(i32, Rc<HTree>, Rc<HTree>),
    }

    fn tree_weight(t: &HTree) -> i32 {
        match t {
            HTree::HLeaf(w, _) | HTree::HNode(w, _, _) => *w,
        }
    }

    #[derive(Clone, Copy, PartialEq, Eq)]
    enum Color {
        Red,
        Black,
    }

    enum RBMap {
        Leaf,
        Node(Color, Rc<RBMap>, i32, i32, Rc<RBMap>),
    }

    fn mk_map(c: Color, l: Rc<RBMap>, k: i32, v: i32, r: Rc<RBMap>) -> Rc<RBMap> {
        Rc::new(RBMap::Node(c, l, k, v, r))
    }

    fn balance(c: Color, l: Rc<RBMap>, k: i32, v: i32, r: Rc<RBMap>) -> Rc<RBMap> {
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

    fn ins_inc(t: &Rc<RBMap>, k: i32, leaf: &Rc<RBMap>) -> Rc<RBMap> {
        match t.as_ref() {
            RBMap::Leaf => mk_map(Color::Red, leaf.clone(), k, 1, leaf.clone()),
            RBMap::Node(c, l, tk, tv, r) => {
                if k < *tk {
                    balance(*c, ins_inc(l, k, leaf), *tk, *tv, r.clone())
                } else if k > *tk {
                    balance(*c, l.clone(), *tk, *tv, ins_inc(r, k, leaf))
                } else {
                    mk_map(*c, l.clone(), k, *tv + 1, r.clone())
                }
            }
        }
    }

    fn map_inc(t: &Rc<RBMap>, k: i32, leaf: &Rc<RBMap>) -> Rc<RBMap> {
        let res = ins_inc(t, k, leaf);
        match res.as_ref() {
            RBMap::Node(_, l, rk, rv, r) => mk_map(Color::Black, l.clone(), *rk, *rv, r.clone()),
            RBMap::Leaf => res,
        }
    }

    fn map_get(t: &RBMap, k: i32) -> i32 {
        match t {
            RBMap::Leaf => 0,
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

    // Persistent leftist min-heap ordered by Huffman tree weight.
    enum Heap {
        Empty,
        Node(usize, Rc<HTree>, Rc<Heap>, Rc<Heap>),
    }

    fn heap_rank(h: &Heap) -> usize {
        match h {
            Heap::Empty => 0,
            Heap::Node(r, _, _, _) => *r,
        }
    }

    fn mk_heap(val: Rc<HTree>, a: Rc<Heap>, b: Rc<Heap>) -> Rc<Heap> {
        let ra = heap_rank(&a);
        let rb = heap_rank(&b);
        if ra >= rb {
            Rc::new(Heap::Node(rb + 1, val, a, b))
        } else {
            Rc::new(Heap::Node(ra + 1, val, b, a))
        }
    }

    fn heap_merge(h1: &Rc<Heap>, h2: &Rc<Heap>) -> Rc<Heap> {
        match (h1.as_ref(), h2.as_ref()) {
            (Heap::Empty, _) => h2.clone(),
            (_, Heap::Empty) => h1.clone(),
            (Heap::Node(_, t1, a1, b1), Heap::Node(_, t2, a2, b2)) => {
                if tree_weight(t1) <= tree_weight(t2) {
                    mk_heap(t1.clone(), a1.clone(), heap_merge(b1, h2))
                } else {
                    mk_heap(t2.clone(), a2.clone(), heap_merge(h1, b2))
                }
            }
        }
    }

    fn heap_push(h: &Rc<Heap>, t: Rc<HTree>, empty: &Rc<Heap>) -> Rc<Heap> {
        let single = Rc::new(Heap::Node(1, t, empty.clone(), empty.clone()));
        heap_merge(&single, h)
    }

    fn heap_pop(h: &Heap) -> Option<(Rc<HTree>, Rc<Heap>)> {
        match h {
            Heap::Empty => None,
            Heap::Node(_, t, a, b) => Some((t.clone(), heap_merge(a, b))),
        }
    }

    fn build_tree(mut heap: Rc<Heap>, empty: &Rc<Heap>) -> Rc<HTree> {
        loop {
            match heap_pop(&heap) {
                None => return Rc::new(HTree::HLeaf(0, 0)),
                Some((a, h1)) => match heap_pop(&h1) {
                    None => return a,
                    Some((b, h2)) => {
                        let combined = Rc::new(HTree::HNode(tree_weight(&a) + tree_weight(&b), a, b));
                        heap = heap_push(&h2, combined, empty);
                    }
                },
            }
        }
    }

    fn weighted_depth_sum(depth: i64, t: &HTree) -> i64 {
        match t {
            HTree::HLeaf(w, sym) => (*w as i64 * depth + *sym as i64).rem_euclid(MOD),
            HTree::HNode(_, l, r) => {
                (weighted_depth_sum(depth + 1, l) + weighted_depth_sum(depth + 1, r)).rem_euclid(MOD)
            }
        }
    }

    pub fn build_syms(n: usize) -> Vec<i32> {
        (0..n)
            .map(|i| ((i as i32) * 37 + 11).rem_euclid(256))
            .collect()
    }

    pub fn run(syms: &[i32], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(syms.len());
        let leaf = Rc::new(RBMap::Leaf);
        let empty_heap = Rc::new(Heap::Empty);
        let freqs = syms[..k]
            .iter()
            .fold(leaf.clone(), |m, &s| map_inc(&m, s, &leaf));
        let init_heap = (0..256_i32).fold(empty_heap.clone(), |hp, sym| {
            let w = map_get(&freqs, sym);
            if w > 0 {
                heap_push(&hp, Rc::new(HTree::HLeaf(w, sym)), &empty_heap)
            } else {
                hp
            }
        });
        let tree = build_tree(init_heap, &empty_heap);
        let bits = weighted_depth_sum(0, &tree);
        (0..256_i32).fold(bits, |acc, sym| {
            (acc * 3 + map_get(&freqs, sym) as i64).rem_euclid(MOD)
        })
    }
}

pub fn Test_GraphHuffmanTree1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let syms = std::rc::Rc::new(ffi_impl_graph_huffman_tree_1000::build_syms(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_graph_huffman_tree_1000::run(&syms, count)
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
