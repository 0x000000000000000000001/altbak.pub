// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_app_sales_join_1000_ffi {
    use std::cmp::Ordering;
    use std::rc::Rc;

    #[derive(Clone)]
    struct Node<K, V> {
        key: K,
        val: V,
        height: i32,
        left: Option<Rc<Node<K, V>>>,
        right: Option<Rc<Node<K, V>>>,
    }

    #[derive(Clone)]
    struct AvlMap<K, V>(Option<Rc<Node<K, V>>>);

    fn height<K, V>(n: &Option<Rc<Node<K, V>>>) -> i32 {
        n.as_ref().map_or(0, |x| x.height)
    }

    fn mk<K, V>(
        key: K,
        val: V,
        left: Option<Rc<Node<K, V>>>,
        right: Option<Rc<Node<K, V>>>,
    ) -> Rc<Node<K, V>> {
        let h = 1 + height(&left).max(height(&right));
        Rc::new(Node {
            key,
            val,
            height: h,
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

    fn collect_values<K, V: Clone>(node: &Option<Rc<Node<K, V>>>, out: &mut Vec<V>) {
        if let Some(n) = node {
            collect_values(&n.left, out);
            out.push(n.val.clone());
            collect_values(&n.right, out);
        }
    }

    impl<K: Ord + Clone, V: Clone> AvlMap<K, V> {
        fn empty() -> Self {
            AvlMap(None)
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

        fn values(&self) -> Vec<V> {
            let mut out = Vec::new();
            collect_values(&self.0, &mut out);
            out
        }
    }

    #[derive(Clone, Copy)]
    pub struct Product {
        prod_id: i32,
        cat: i32,
        unit_price: i32,
        cost: i32,
    }

    #[derive(Clone, Copy)]
    pub struct Sale {
        prod_id: i32,
        region: i32,
        qty: i32,
    }

    #[derive(Clone, Copy)]
    struct GroupAgg {
        revenue: i64,
        profit: i64,
        units: i64,
    }

    pub fn build_products(n: usize) -> Vec<Product> {
        (0..n)
            .map(|i| {
                let ii = i as i32;
                let cost = 20 + (ii * 19 + 5).rem_euclid(180);
                Product {
                    prod_id: ii,
                    cat: ii.rem_euclid(10),
                    unit_price: cost + 10 + (ii * 13).rem_euclid(90),
                    cost,
                }
            })
            .collect()
    }

    pub fn build_sales(n: usize) -> Vec<Sale> {
        (0..n)
            .map(|i| {
                let ii = i as i32;
                Sale {
                    prod_id: (ii * 37 + 11).rem_euclid(120),
                    region: (ii * 7 + 3).rem_euclid(8),
                    qty: 1 + (ii * 5).rem_euclid(12),
                }
            })
            .collect()
    }

    pub fn run(prods: &[Product], sales: &[Sale]) -> i64 {
        let prod_map = prods
            .iter()
            .fold(AvlMap::<i32, Product>::empty(), |m, &p| m.insert(p.prod_id, p));

        let grouped = sales
            .iter()
            .fold(AvlMap::<(i32, i32), GroupAgg>::empty(), |m, &s| {
                match prod_map.lookup(&s.prod_id).copied() {
                    None => m,
                    Some(p) => {
                        let key = (s.region, p.cat);
                        let rev = (s.qty as i64) * (p.unit_price as i64);
                        let prof = (s.qty as i64) * ((p.unit_price - p.cost) as i64);
                        let units = s.qty as i64;
                        match m.lookup(&key).copied() {
                            None => m.insert(
                                key,
                                GroupAgg {
                                    revenue: rev,
                                    profit: prof,
                                    units,
                                },
                            ),
                            Some(g) => m.insert(
                                key,
                                GroupAgg {
                                    revenue: g.revenue + rev,
                                    profit: g.profit + prof,
                                    units: g.units + units,
                                },
                            ),
                        }
                    }
                }
            });

        let mut sorted = grouped.values();
        sorted.sort_by(|a, b| b.profit.cmp(&a.profit));
        sorted.iter().fold(0_i64, |acc, g| {
            (acc * 31 + g.revenue + g.profit * 3 + g.units).rem_euclid(1_000_003)
        })
    }
}

pub fn Test_AppSalesJoin1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let prods = std::rc::Rc::new(test_app_sales_join_1000_ffi::build_products(100));
        let sales = std::rc::Rc::new(test_app_sales_join_1000_ffi::build_sales(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(sales.len());
            test_app_sales_join_1000_ffi::run(&prods, &sales[..k])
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
