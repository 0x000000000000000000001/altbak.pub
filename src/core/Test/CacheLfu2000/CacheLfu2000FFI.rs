// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_cache_lfu_2000_ffi {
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

        fn find_min(&self) -> Option<(&K, &V)> {
            let mut cur = self.0.as_deref()?;
            while let Some(l) = cur.left.as_deref() {
                cur = l;
            }
            Some((&cur.key, &cur.val))
        }

        fn insert(&self, key: K, val: V) -> Self {
            AvlMap(Some(insert_node(&self.0, key, val)))
        }

        fn delete(&self, key: &K) -> Self {
            AvlMap(delete_node(&self.0, key))
        }
    }

    #[derive(Clone, Copy)]
    struct Entry {
        val: i32,
        freq: i32,
        tick: i32,
    }

    #[derive(Clone, Copy)]
    pub enum Op {
        Get(i32),
        Put(i32, i32),
    }

    struct LfuState {
        cap: usize,
        tick: i32,
        by_key: AvlMap<i32, Entry>,
        by_rank: AvlMap<(i32, i32), i32>,
        acc: i64,
    }

    fn lfu_get(k: i32, st: LfuState) -> LfuState {
        match st.by_key.lookup(&k).copied() {
            None => LfuState {
                acc: (st.acc * 5 + 1).rem_euclid(1_000_003),
                ..st
            },
            Some(e) => {
                let t = st.tick + 1;
                let f = e.freq + 1;
                let by_rank = st.by_rank.delete(&(e.freq, e.tick)).insert((f, t), k);
                let by_key = st.by_key.insert(
                    k,
                    Entry {
                        val: e.val,
                        freq: f,
                        tick: t,
                    },
                );
                LfuState {
                    cap: st.cap,
                    tick: t,
                    by_key,
                    by_rank,
                    acc: (st.acc * 5 + e.val as i64).rem_euclid(1_000_003),
                }
            }
        }
    }

    fn lfu_put(k: i32, val: i32, st: LfuState) -> LfuState {
        let t = st.tick + 1;
        match st.by_key.lookup(&k).copied() {
            Some(e) => {
                let f = e.freq + 1;
                let by_rank = st.by_rank.delete(&(e.freq, e.tick)).insert((f, t), k);
                let by_key = st.by_key.insert(
                    k,
                    Entry {
                        val,
                        freq: f,
                        tick: t,
                    },
                );
                LfuState {
                    cap: st.cap,
                    tick: t,
                    by_key,
                    by_rank,
                    acc: st.acc,
                }
            }
            None => {
                let (by_key1, by_rank1) = if st.by_key.len() >= st.cap {
                    match st.by_rank.find_min() {
                        Some((&min_rank, &victim)) => {
                            (st.by_key.delete(&victim), st.by_rank.delete(&min_rank))
                        }
                        None => (st.by_key, st.by_rank),
                    }
                } else {
                    (st.by_key, st.by_rank)
                };
                LfuState {
                    cap: st.cap,
                    tick: t,
                    by_key: by_key1.insert(
                        k,
                        Entry {
                            val,
                            freq: 1,
                            tick: t,
                        },
                    ),
                    by_rank: by_rank1.insert((1, t), k),
                    acc: st.acc,
                }
            }
        }
    }

    fn step_op(st: LfuState, op: &Op) -> LfuState {
        match *op {
            Op::Get(k) => lfu_get(k, st),
            Op::Put(k, v) => lfu_put(k, v, st),
        }
    }

    pub fn build_ops(n: usize) -> Vec<Op> {
        (0..n)
            .map(|i| {
                let ii = i as i32;
                let k = (ii * 29 + 7).rem_euclid(180);
                if ii % 3 == 0 {
                    Op::Put(k, (ii * 13 + 3).rem_euclid(997))
                } else {
                    Op::Get(k)
                }
            })
            .collect()
    }

    pub fn run(ops: &[Op]) -> i64 {
        let init = LfuState {
            cap: 128,
            tick: 0,
            by_key: AvlMap::empty(),
            by_rank: AvlMap::empty(),
            acc: 0,
        };
        ops.iter().fold(init, step_op).acc
    }
}

pub fn Test_CacheLfu2000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let ops = std::rc::Rc::new(test_cache_lfu_2000_ffi::build_ops(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(ops.len());
            test_cache_lfu_2000_ffi::run(&ops[..k])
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
