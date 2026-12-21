// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_app_bank_ledger_2000_ffi {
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

        fn insert(&self, key: K, val: V) -> Self {
            AvlMap(Some(insert_node(&self.0, key, val)))
        }

        fn foldl<B, F: Fn(B, &K, &V) -> B>(&self, init: B, f: F) -> B {
            fold_in_order(&self.0, init, &f)
        }
    }

    #[derive(Clone)]
    pub enum Tx {
        Deposit(String, i32),
        Withdraw(String, i32),
        Transfer(String, String, i32),
    }

    struct Ledger {
        balances: AvlMap<String, i32>,
        rejected: i64,
        fees: i64,
    }

    fn apply_tx(st: Ledger, tx: &Tx) -> Ledger {
        match tx {
            Tx::Deposit(acc, amt) => {
                let cur = st.balances.lookup(acc).copied().unwrap_or(0);
                Ledger {
                    balances: st.balances.insert(acc.clone(), cur + *amt),
                    ..st
                }
            }
            Tx::Withdraw(acc, amt) => {
                let cur = st.balances.lookup(acc).copied().unwrap_or(0);
                if cur < *amt {
                    Ledger {
                        rejected: st.rejected + 1,
                        ..st
                    }
                } else {
                    Ledger {
                        balances: st.balances.insert(acc.clone(), cur - *amt),
                        ..st
                    }
                }
            }
            Tx::Transfer(src, dst, amt) => {
                let fee = (*amt / 50).max(1);
                let cur_src = st.balances.lookup(src).copied().unwrap_or(0);
                if src == dst || cur_src < *amt + fee {
                    Ledger {
                        rejected: st.rejected + 1,
                        ..st
                    }
                } else {
                    let cur_dst = st.balances.lookup(dst).copied().unwrap_or(0);
                    let b1 = st.balances.insert(src.clone(), cur_src - *amt - fee);
                    let b2 = b1.insert(dst.clone(), cur_dst + *amt);
                    Ledger {
                        balances: b2,
                        rejected: st.rejected,
                        fees: (st.fees + fee as i64).rem_euclid(1_000_003),
                    }
                }
            }
        }
    }

    pub fn build_txs(n: usize) -> Vec<Tx> {
        let accts: Vec<String> = (0..64).map(|i| format!("acct_{i}")).collect();
        (0..n)
            .map(|i| {
                let ii = i as i32;
                if ii < 64 {
                    Tx::Deposit(accts[i].clone(), 500 + (ii * 37).rem_euclid(500))
                } else {
                    match ii.rem_euclid(5) {
                        0 => Tx::Deposit(
                            accts[(ii * 7).rem_euclid(64) as usize].clone(),
                            50 + (ii * 13).rem_euclid(200),
                        ),
                        1 => Tx::Withdraw(
                            accts[(ii * 11).rem_euclid(64) as usize].clone(),
                            30 + (ii * 17).rem_euclid(300),
                        ),
                        _ => Tx::Transfer(
                            accts[(ii * 13 + 3).rem_euclid(64) as usize].clone(),
                            accts[(ii * 29 + 7).rem_euclid(64) as usize].clone(),
                            20 + (ii * 19).rem_euclid(180),
                        ),
                    }
                }
            })
            .collect()
    }

    pub fn run(txs: &[Tx]) -> i64 {
        let init = Ledger {
            balances: AvlMap::empty(),
            rejected: 0,
            fees: 0,
        };
        let final_st = txs.iter().fold(init, apply_tx);
        let bal_sum = final_st
            .balances
            .foldl(0_i64, |acc, _, &b| (acc * 3 + b as i64).rem_euclid(1_000_003));
        (bal_sum + final_st.fees * 7 + final_st.rejected * 19).rem_euclid(1_000_003)
    }
}

pub fn Test_AppBankLedger2000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let txs = std::rc::Rc::new(test_app_bank_ledger_2000_ffi::build_txs(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(txs.len());
            test_app_bank_ledger_2000_ffi::run(&txs[..k])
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
