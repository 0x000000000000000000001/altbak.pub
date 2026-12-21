// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_app_order_book_1000_ffi {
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

    fn pop_min<K: Clone, V: Clone>(node: &Rc<Node<K, V>>) -> (K, V, Option<Rc<Node<K, V>>>) {
        match &node.left {
            None => (node.key.clone(), node.val.clone(), node.right.clone()),
            Some(l) => {
                let (k, v, nl) = pop_min(l);
                (k, v, Some(balance(node.key.clone(), node.val.clone(), nl, node.right.clone())))
            }
        }
    }

    fn delete_node<K: Ord + Clone, V: Clone>(
        node: &Option<Rc<Node<K, V>>>,
        key: &K,
    ) -> Option<Rc<Node<K, V>>> {
        match node {
            None => None,
            Some(n) => match key.cmp(&n.key) {
                Ordering::Less => Some(balance(
                    n.key.clone(),
                    n.val.clone(),
                    delete_node(&n.left, key),
                    n.right.clone(),
                )),
                Ordering::Greater => Some(balance(
                    n.key.clone(),
                    n.val.clone(),
                    n.left.clone(),
                    delete_node(&n.right, key),
                )),
                Ordering::Equal => match (&n.left, &n.right) {
                    (None, r) => r.clone(),
                    (l, None) => l.clone(),
                    (Some(_), Some(r)) => {
                        let (sk, sv, nr) = pop_min(r);
                        Some(balance(sk, sv, n.left.clone(), nr))
                    }
                },
            },
        }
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

        fn find_min(&self) -> Option<(&K, &V)> {
            let mut cur = self.0.as_deref()?;
            while let Some(l) = cur.left.as_deref() {
                cur = l;
            }
            Some((&cur.key, &cur.val))
        }

        fn find_max(&self) -> Option<(&K, &V)> {
            let mut cur = self.0.as_deref()?;
            while let Some(r) = cur.right.as_deref() {
                cur = r;
            }
            Some((&cur.key, &cur.val))
        }

        fn insert(&self, key: K, val: V) -> Self {
            AvlMap(Some(insert_node(&self.0, key, val)))
        }

        fn delete(&self, key: &K) -> Self {
            AvlMap(delete_node(&self.0, key))
        }

        fn foldl<B, F: Fn(B, &K, &V) -> B>(&self, init: B, f: F) -> B {
            fold_in_order(&self.0, init, &f)
        }
    }

    #[derive(Clone, Copy)]
    pub enum Side {
        Buy,
        Sell,
    }

    #[allow(dead_code)]
    #[derive(Clone, Copy)]
    pub struct Order {
        id: i32,
        side: Side,
        price: i32,
        qty: i32,
    }

    struct Book {
        bids: AvlMap<i32, Vec<Order>>,
        asks: AvlMap<i32, Vec<Order>>,
        volume: i64,
        turnover: i64,
    }

    fn add_level(price: i32, ord: Order, m: &AvlMap<i32, Vec<Order>>) -> AvlMap<i32, Vec<Order>> {
        match m.lookup(&price) {
            None => m.insert(price, vec![ord]),
            Some(xs) => {
                let mut next = xs.clone();
                next.push(ord);
                m.insert(price, next)
            }
        }
    }

    fn match_level(qty0: i32, queue: &[Order]) -> (i32, Vec<Order>, i64) {
        queue.iter().fold(
            (qty0, Vec::new(), 0_i64),
            |(rem, mut kept, filled), &o| {
                if rem <= 0 {
                    kept.push(o);
                    (0, kept, filled)
                } else if o.qty <= rem {
                    (rem - o.qty, kept, filled + o.qty as i64)
                } else {
                    kept.push(Order {
                        qty: o.qty - rem,
                        ..o
                    });
                    (0, kept, filled + rem as i64)
                }
            },
        )
    }

    fn match_buy(ord: Order, bk: Book) -> Book {
        if ord.qty <= 0 {
            return bk;
        }
        let best_ask = bk.asks.find_min().map(|(&p, q)| (p, q.clone()));
        match best_ask {
            Some((ask_price, queue)) if ask_price <= ord.price => {
                let (rem, rest, filled) = match_level(ord.qty, &queue);
                let asks = if rest.is_empty() {
                    bk.asks.delete(&ask_price)
                } else {
                    bk.asks.insert(ask_price, rest)
                };
                let bk1 = Book {
                    bids: bk.bids,
                    asks,
                    volume: (bk.volume + filled).rem_euclid(1_000_003),
                    turnover: (bk.turnover + filled * ask_price as i64).rem_euclid(1_000_003),
                };
                match_buy(Order { qty: rem, ..ord }, bk1)
            }
            _ => {
                let bids = add_level(ord.price, ord, &bk.bids);
                Book { bids, ..bk }
            }
        }
    }

    fn match_sell(ord: Order, bk: Book) -> Book {
        if ord.qty <= 0 {
            return bk;
        }
        let best_bid = bk.bids.find_max().map(|(&p, q)| (p, q.clone()));
        match best_bid {
            Some((bid_price, queue)) if bid_price >= ord.price => {
                let (rem, rest, filled) = match_level(ord.qty, &queue);
                let bids = if rest.is_empty() {
                    bk.bids.delete(&bid_price)
                } else {
                    bk.bids.insert(bid_price, rest)
                };
                let bk1 = Book {
                    bids,
                    asks: bk.asks,
                    volume: (bk.volume + filled).rem_euclid(1_000_003),
                    turnover: (bk.turnover + filled * bid_price as i64).rem_euclid(1_000_003),
                };
                match_sell(Order { qty: rem, ..ord }, bk1)
            }
            _ => {
                let asks = add_level(ord.price, ord, &bk.asks);
                Book { asks, ..bk }
            }
        }
    }

    fn process_order(bk: Book, ord: &Order) -> Book {
        match ord.side {
            Side::Buy => match_buy(*ord, bk),
            Side::Sell => match_sell(*ord, bk),
        }
    }

    pub fn build_orders(n: usize) -> Vec<Order> {
        (0..n)
            .map(|i| {
                let ii = i as i32;
                Order {
                    id: ii,
                    side: if ii % 2 == 0 { Side::Buy } else { Side::Sell },
                    price: 95 + (ii * 17 + 3).rem_euclid(20),
                    qty: 1 + (ii * 7 + 2).rem_euclid(15),
                }
            })
            .collect()
    }

    pub fn run(orders: &[Order]) -> i64 {
        let init = Book {
            bids: AvlMap::empty(),
            asks: AvlMap::empty(),
            volume: 0,
            turnover: 0,
        };
        let final_bk = orders.iter().fold(init, process_order);
        let bid_count = final_bk
            .bids
            .foldl(0_i64, |acc, _, xs| acc + xs.len() as i64);
        let ask_count = final_bk
            .asks
            .foldl(0_i64, |acc, _, xs| acc + xs.len() as i64);
        (final_bk.turnover + final_bk.volume * 7 + bid_count * 13 + ask_count * 19)
            .rem_euclid(1_000_003)
    }
}

pub fn Test_AppOrderBook1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let orders = std::rc::Rc::new(test_app_order_book_1000_ffi::build_orders(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(orders.len());
            test_app_order_book_1000_ffi::run(&orders[..k])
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
