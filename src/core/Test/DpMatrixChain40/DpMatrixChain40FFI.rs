// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_dp_matrix_chain_40 {
    use std::rc::Rc;

    const MOD: i64 = 1_000_003;

    #[derive(Clone, Copy, PartialEq, Eq)]
    enum Color {
        Red,
        Black,
    }

    enum RBMap {
        Leaf,
        Node(Color, Rc<RBMap>, u32, i32, Rc<RBMap>),
    }

    fn mk(c: Color, l: Rc<RBMap>, k: u32, v: i32, r: Rc<RBMap>) -> Rc<RBMap> {
        Rc::new(RBMap::Node(c, l, k, v, r))
    }

    fn balance(c: Color, l: Rc<RBMap>, k: u32, v: i32, r: Rc<RBMap>) -> Rc<RBMap> {
        if c == Color::Black {
            if let RBMap::Node(Color::Red, ll, lk, lv, lr) = l.as_ref() {
                if let RBMap::Node(Color::Red, a, xk, xv, b) = ll.as_ref() {
                    return mk(
                        Color::Red,
                        mk(Color::Black, a.clone(), *xk, *xv, b.clone()),
                        *lk,
                        *lv,
                        mk(Color::Black, lr.clone(), k, v, r),
                    );
                }
                if let RBMap::Node(Color::Red, b, yk, yv, c_tree) = lr.as_ref() {
                    return mk(
                        Color::Red,
                        mk(Color::Black, ll.clone(), *lk, *lv, b.clone()),
                        *yk,
                        *yv,
                        mk(Color::Black, c_tree.clone(), k, v, r),
                    );
                }
            }
            if let RBMap::Node(Color::Red, rl, rk, rv, rr) = r.as_ref() {
                if let RBMap::Node(Color::Red, b, yk, yv, c_tree) = rl.as_ref() {
                    return mk(
                        Color::Red,
                        mk(Color::Black, l, k, v, b.clone()),
                        *yk,
                        *yv,
                        mk(Color::Black, c_tree.clone(), *rk, *rv, rr.clone()),
                    );
                }
                if let RBMap::Node(Color::Red, c_tree, zk, zv, d) = rr.as_ref() {
                    return mk(
                        Color::Red,
                        mk(Color::Black, l, k, v, rl.clone()),
                        *rk,
                        *rv,
                        mk(Color::Black, c_tree.clone(), *zk, *zv, d.clone()),
                    );
                }
            }
        }
        mk(c, l, k, v, r)
    }

    fn ins(t: &Rc<RBMap>, k: u32, v: i32, leaf: &Rc<RBMap>) -> Rc<RBMap> {
        match t.as_ref() {
            RBMap::Leaf => mk(Color::Red, leaf.clone(), k, v, leaf.clone()),
            RBMap::Node(c, l, tk, tv, r) => {
                if k < *tk {
                    balance(*c, ins(l, k, v, leaf), *tk, *tv, r.clone())
                } else if k > *tk {
                    balance(*c, l.clone(), *tk, *tv, ins(r, k, v, leaf))
                } else {
                    mk(*c, l.clone(), k, v, r.clone())
                }
            }
        }
    }

    fn map_insert(t: &Rc<RBMap>, k: u32, v: i32, leaf: &Rc<RBMap>) -> Rc<RBMap> {
        let res = ins(t, k, v, leaf);
        match res.as_ref() {
            RBMap::Node(_, l, rk, rv, r) => mk(Color::Black, l.clone(), *rk, *rv, r.clone()),
            RBMap::Leaf => res,
        }
    }

    fn map_get(t: &RBMap, k: u32) -> i32 {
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

    pub fn build_dims(n: usize) -> Vec<i32> {
        (0..=n)
            .map(|i| 5 + ((i as i32) * 17 + 11).rem_euclid(43))
            .collect()
    }

    pub fn run(dims: &[i32], count: i64) -> i64 {
        let max_n = dims.len().saturating_sub(1);
        let n = (count.max(0) as usize).min(max_n);
        if n <= 1 {
            return 0;
        }
        let leaf = Rc::new(RBMap::Leaf);
        let key = |i: usize, j: usize| -> u32 { (i * n + j) as u32 };
        let dp = (2..=n).fold(leaf.clone(), |dp_len, chain_len| {
            (0..=(n - chain_len)).fold(dp_len, |dp_i, i| {
                let j = i + chain_len - 1;
                let best = (i..j).fold(1_000_000_000_i32, |acc, k| {
                    let left_cost = if i == k { 0 } else { map_get(&dp_i, key(i, k)) };
                    let right_cost = if k + 1 == j {
                        0
                    } else {
                        map_get(&dp_i, key(k + 1, j))
                    };
                    let cost = left_cost + right_cost + dims[i] * dims[k + 1] * dims[j + 1];
                    acc.min(cost)
                });
                map_insert(&dp_i, key(i, j), best, &leaf)
            })
        });
        (map_get(&dp, key(0, n - 1)) as i64).rem_euclid(MOD)
    }
}

pub fn Test_DpMatrixChain40FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let dims = std::rc::Rc::new(ffi_impl_dp_matrix_chain_40::build_dims(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_dp_matrix_chain_40::run(&dims, count)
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
