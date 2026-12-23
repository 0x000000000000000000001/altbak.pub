// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_app_inventory_reducer_2000_ffi {
    use std::cmp::Ordering;
    use std::rc::Rc;

    #[derive(Clone)]
    struct Node<K, V> {
        key: K,
        val: V,
        height: i32,
        size: usize,
        left: Option<Rc<Node<K, V>>>,
        right: Option<Rc<Node<K, V>>>,
    }

    #[derive(Clone)]
    struct AvlMap<K, V>(Option<Rc<Node<K, V>>>);

    fn height<K, V>(n: &Option<Rc<Node<K, V>>>) -> i32 {
        n.as_ref().map_or(0, |x| x.height)
    }

    fn size<K, V>(n: &Option<Rc<Node<K, V>>>) -> usize {
        n.as_ref().map_or(0, |x| x.size)
    }

    fn mk<K, V>(
        key: K,
        val: V,
        left: Option<Rc<Node<K, V>>>,
        right: Option<Rc<Node<K, V>>>,
    ) -> Rc<Node<K, V>> {
        let h = 1 + height(&left).max(height(&right));
        let s = 1 + size(&left) + size(&right);
        Rc::new(Node {
            key,
            val,
            height: h,
            size: s,
            left,
            right,
        })
    }

    fn rot_right<K: Clone, V: Clone>(y: &Node<K, V>) -> Rc<Node<K, V>> {
        let x = y.left.as_ref().unwrap();
        let new_y = mk(y.key.clone(), y.val.clone(), x.right.clone(), y.right.clone());
        mk(x.key.clone(), x.val.clone(), x.left.clone(), Some(new_y))
    }

    fn rot_left<K: Clone, V: Clone>(x: &Node<K, V>) -> Rc<Node<K, V>> {
        let y = x.right.as_ref().unwrap();
        let new_x = mk(x.key.clone(), x.val.clone(), x.left.clone(), y.left.clone());
        mk(y.key.clone(), y.val.clone(), Some(new_x), y.right.clone())
    }

    fn balance<K: Clone, V: Clone>(
        key: K,
        val: V,
        left: Option<Rc<Node<K, V>>>,
        right: Option<Rc<Node<K, V>>>,
    ) -> Rc<Node<K, V>> {
        let bf = height(&left) - height(&right);
        if bf > 1 {
            let l = left.as_ref().unwrap();
            if height(&l.left) < height(&l.right) {
                let nl = rot_left(l);
                let tmp = mk(key, val, Some(nl), right);
                rot_right(&tmp)
            } else {
                let tmp = mk(key, val, left, right);
                rot_right(&tmp)
            }
        } else if bf < -1 {
            let r = right.as_ref().unwrap();
            if height(&r.right) < height(&r.left) {
                let nr = rot_right(r);
                let tmp = mk(key, val, left, Some(nr));
                rot_left(&tmp)
            } else {
                let tmp = mk(key, val, left, right);
                rot_left(&tmp)
            }
        } else {
            mk(key, val, left, right)
        }
    }

    fn insert_node<K: Ord + Clone, V: Clone>(
        node: &Option<Rc<Node<K, V>>>,
        key: K,
        val: V,
    ) -> Rc<Node<K, V>> {
        match node {
            None => mk(key, val, None, None),
            Some(n) => match key.cmp(&n.key) {
                Ordering::Less => balance(
                    n.key.clone(),
                    n.val.clone(),
                    Some(insert_node(&n.left, key, val)),
                    n.right.clone(),
                ),
                Ordering::Greater => balance(
                    n.key.clone(),
                    n.val.clone(),
                    n.left.clone(),
                    Some(insert_node(&n.right, key, val)),
                ),
                Ordering::Equal => mk(key, val, n.left.clone(), n.right.clone()),
            },
        }
    }

    fn map_node<K: Clone, V, F: Fn(&V) -> V>(
        node: &Option<Rc<Node<K, V>>>,
        f: &F,
    ) -> Option<Rc<Node<K, V>>> {
        node.as_ref().map(|n| {
            Rc::new(Node {
                key: n.key.clone(),
                val: f(&n.val),
                height: n.height,
                size: n.size,
                left: map_node(&n.left, f),
                right: map_node(&n.right, f),
            })
        })
    }

    fn fold_in_order<K, V, B, F: Fn(B, &K, &V) -> B>(
        node: &Option<Rc<Node<K, V>>>,
        init: B,
        f: &F,
    ) -> B {
        match node {
            None => init,
            Some(n) => {
                let b1 = fold_in_order(&n.left, init, f);
                let b2 = f(b1, &n.key, &n.val);
                fold_in_order(&n.right, b2, f)
            }
        }
    }

    impl<K: Ord + Clone, V: Clone> AvlMap<K, V> {
        fn empty() -> Self {
            AvlMap(None)
        }

        fn len(&self) -> usize {
            size(&self.0)
        }

        fn lookup(&self, key: &K) -> Option<&V> {
            let mut cur = self.0.as_deref();
            while let Some(n) = cur {
                match key.cmp(&n.key) {
                    Ordering::Less => cur = n.left.as_deref(),
                    Ordering::Greater => cur = n.right.as_deref(),
                    Ordering::Equal => return Some(&n.val),
                }
            }
            None
        }

        fn insert(&self, key: K, val: V) -> Self {
            AvlMap(Some(insert_node(&self.0, key, val)))
        }

        fn map_values<F: Fn(&V) -> V>(&self, f: F) -> Self {
            AvlMap(map_node(&self.0, &f))
        }

        fn foldl<B, F: Fn(B, &K, &V) -> B>(&self, init: B, f: F) -> B {
            fold_in_order(&self.0, init, &f)
        }
    }

    #[allow(dead_code)]
    #[derive(Clone)]
    struct ItemRec {
        sku: i32,
        name: String,
        qty: i32,
        reserved: i32,
        price_cents: i32,
        bin: i32,
        category: i32,
    }

    #[derive(Clone)]
    pub enum Action {
        AddItem {
            sku: i32,
            name: String,
            price_cents: i32,
            category: i32,
            bin: i32,
        },
        Restock {
            sku: i32,
            delta: i32,
        },
        Sell {
            sku: i32,
            delta: i32,
        },
        Reserve {
            sku: i32,
            delta: i32,
        },
        Release {
            sku: i32,
            delta: i32,
        },
        Reprice {
            sku: i32,
            new_price: i32,
        },
        MoveBin {
            sku: i32,
            new_bin: i32,
        },
        Rename {
            sku: i32,
            new_name: String,
        },
        DiscountCat {
            category: i32,
            pct: i32,
        },
        Audit {
            tag: i32,
        },
    }

    struct InvState {
        items: AvlMap<i32, ItemRec>,
        revenue: i64,
        audits: i64,
    }

    fn reduce(st: InvState, act: &Action) -> InvState {
        match act {
            Action::AddItem {
                sku,
                name,
                price_cents,
                category,
                bin,
            } => {
                let item = ItemRec {
                    sku: *sku,
                    name: name.clone(),
                    qty: 10,
                    reserved: 0,
                    price_cents: *price_cents,
                    bin: *bin,
                    category: *category,
                };
                InvState {
                    items: st.items.insert(*sku, item),
                    ..st
                }
            }
            Action::Restock { sku, delta } => match st.items.lookup(sku).cloned() {
                None => st,
                Some(it) => InvState {
                    items: st.items.insert(
                        *sku,
                        ItemRec {
                            qty: it.qty + *delta,
                            ..it
                        },
                    ),
                    ..st
                },
            },
            Action::Sell { sku, delta } => match st.items.lookup(sku).cloned() {
                None => st,
                Some(it) => {
                    let avail = it.qty - it.reserved;
                    let sold = avail.min(*delta);
                    if sold <= 0 {
                        st
                    } else {
                        let price = it.price_cents as i64;
                        InvState {
                            items: st.items.insert(
                                *sku,
                                ItemRec {
                                    qty: it.qty - sold,
                                    ..it
                                },
                            ),
                            revenue: (st.revenue + (sold as i64) * price).rem_euclid(1_000_003),
                            audits: st.audits,
                        }
                    }
                }
            },
            Action::Reserve { sku, delta } => match st.items.lookup(sku).cloned() {
                None => st,
                Some(it) => {
                    let take_amt = (it.qty - it.reserved).min(*delta);
                    InvState {
                        items: st.items.insert(
                            *sku,
                            ItemRec {
                                reserved: it.reserved + take_amt,
                                ..it
                            },
                        ),
                        ..st
                    }
                }
            },
            Action::Release { sku, delta } => match st.items.lookup(sku).cloned() {
                None => st,
                Some(it) => {
                    let rel = it.reserved.min(*delta);
                    InvState {
                        items: st.items.insert(
                            *sku,
                            ItemRec {
                                reserved: it.reserved - rel,
                                ..it
                            },
                        ),
                        ..st
                    }
                }
            },
            Action::Reprice { sku, new_price } => match st.items.lookup(sku).cloned() {
                None => st,
                Some(it) => InvState {
                    items: st.items.insert(
                        *sku,
                        ItemRec {
                            price_cents: *new_price,
                            ..it
                        },
                    ),
                    ..st
                },
            },
            Action::MoveBin { sku, new_bin } => match st.items.lookup(sku).cloned() {
                None => st,
                Some(it) => InvState {
                    items: st.items.insert(
                        *sku,
                        ItemRec {
                            bin: *new_bin,
                            ..it
                        },
                    ),
                    ..st
                },
            },
            Action::Rename { sku, new_name } => match st.items.lookup(sku).cloned() {
                None => st,
                Some(it) => InvState {
                    items: st.items.insert(
                        *sku,
                        ItemRec {
                            name: new_name.clone(),
                            ..it
                        },
                    ),
                    ..st
                },
            },
            Action::DiscountCat { category, pct } => {
                let cat = *category;
                let p = *pct;
                InvState {
                    items: st.items.map_values(|it| {
                        if it.category == cat {
                            let np = (it.price_cents * (100 - p)) / 100;
                            ItemRec {
                                price_cents: np.max(10),
                                ..it.clone()
                            }
                        } else {
                            it.clone()
                        }
                    }),
                    ..st
                }
            }
            Action::Audit { tag } => InvState {
                audits: (st.audits + *tag as i64 + st.items.len() as i64).rem_euclid(1_000_003),
                ..st
            },
        }
    }

    pub fn build_actions(n: usize) -> Vec<Action> {
        (0..n)
            .map(|i| {
                let ii = i as i32;
                if ii < 64 {
                    Action::AddItem {
                        sku: ii,
                        name: format!("sku_{ii}"),
                        price_cents: 100 + (ii * 37).rem_euclid(900),
                        category: ii.rem_euclid(6),
                        bin: ii.rem_euclid(16),
                    }
                } else {
                    let sku = (ii * 23 + 7).rem_euclid(64);
                    match ii.rem_euclid(10) {
                        0 => Action::Restock {
                            sku,
                            delta: 1 + ii.rem_euclid(12),
                        },
                        1 => Action::Sell {
                            sku,
                            delta: 1 + ii.rem_euclid(7),
                        },
                        2 => Action::Reserve {
                            sku,
                            delta: 1 + ii.rem_euclid(5),
                        },
                        3 => Action::Release {
                            sku,
                            delta: 1 + ii.rem_euclid(4),
                        },
                        4 => Action::Reprice {
                            sku,
                            new_price: 120 + (ii * 19).rem_euclid(800),
                        },
                        5 => Action::MoveBin {
                            sku,
                            new_bin: (ii * 5).rem_euclid(16),
                        },
                        6 => Action::Rename {
                            sku,
                            new_name: format!("rn_{}", ii.rem_euclid(31)),
                        },
                        7 => Action::Sell { sku, delta: 2 },
                        8 => {
                            if ii.rem_euclid(40) == 8 {
                                Action::DiscountCat {
                                    category: ii.rem_euclid(6),
                                    pct: 5,
                                }
                            } else {
                                Action::Restock { sku, delta: 3 }
                            }
                        }
                        _ => Action::Audit {
                            tag: ii.rem_euclid(97),
                        },
                    }
                }
            })
            .collect()
    }

    pub fn run(acts: &[Action]) -> i64 {
        let init = InvState {
            items: AvlMap::empty(),
            revenue: 0,
            audits: 0,
        };
        let final_st = acts.iter().fold(init, reduce);
        let stock_hash = final_st.items.foldl(0_i64, |acc, _, it| {
            (acc * 7
                + (it.qty as i64) * 3
                + (it.reserved as i64)
                + (it.price_cents as i64)
                + (it.bin as i64))
                .rem_euclid(1_000_003)
        });
        (final_st.revenue + final_st.audits * 13 + stock_hash).rem_euclid(1_000_003)
    }
}

pub fn Test_AppInventoryReducer2000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let acts = std::rc::Rc::new(test_app_inventory_reducer_2000_ffi::build_actions(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(acts.len());
            test_app_inventory_reducer_2000_ffi::run(&acts[..k])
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
