// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_app_spreadsheet_eval_200_ffi {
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
    }

    #[derive(Clone)]
    pub enum Formula {
        FConst(i64),
        FRef(usize),
        FAdd(Box<Formula>, Box<Formula>),
        FMul(Box<Formula>, Box<Formula>),
        FSumRange(usize, usize),
        FIfPos(Box<Formula>, Box<Formula>, Box<Formula>),
    }

    fn eval_cell(idx: usize, sheet: &[Formula], memo: AvlMap<usize, i64>) -> (i64, AvlMap<usize, i64>) {
        if let Some(&v) = memo.lookup(&idx) {
            return (v, memo);
        }
        match sheet.get(idx) {
            None => (0, memo),
            Some(f) => {
                let (v, memo1) = eval_formula(f, sheet, memo);
                let memo2 = memo1.insert(idx, v);
                (v, memo2)
            }
        }
    }

    fn eval_formula(f: &Formula, sheet: &[Formula], memo: AvlMap<usize, i64>) -> (i64, AvlMap<usize, i64>) {
        match f {
            Formula::FConst(v) => (*v, memo),
            Formula::FRef(idx) => eval_cell(*idx, sheet, memo),
            Formula::FAdd(a, b) => {
                let (va, m1) = eval_formula(a, sheet, memo);
                let (vb, m2) = eval_formula(b, sheet, m1);
                ((va + vb).rem_euclid(1_000_003), m2)
            }
            Formula::FMul(a, b) => {
                let (va, m1) = eval_formula(a, sheet, memo);
                let (vb, m2) = eval_formula(b, sheet, m1);
                ((va * vb).rem_euclid(1_000_003), m2)
            }
            Formula::FSumRange(lo, hi) => (*lo..=*hi).fold((0_i64, memo), |(acc, m), i| {
                let (v, m1) = eval_cell(i, sheet, m);
                ((acc + v).rem_euclid(1_000_003), m1)
            }),
            Formula::FIfPos(c, t, e) => {
                let (vc, m1) = eval_formula(c, sheet, memo);
                if vc.rem_euclid(2) == 0 {
                    eval_formula(t, sheet, m1)
                } else {
                    eval_formula(e, sheet, m1)
                }
            }
        }
    }

    pub fn build_sheet(n: usize) -> Vec<Formula> {
        (0..n)
            .map(|i| {
                if i < 20 {
                    Formula::FConst(3 + ((i as i64) * 11 + 5).rem_euclid(47))
                } else {
                    match i % 5 {
                        0 => Formula::FAdd(
                            Box::new(Formula::FRef(i - 1)),
                            Box::new(Formula::FMul(
                                Box::new(Formula::FRef(i - 7)),
                                Box::new(Formula::FConst(3)),
                            )),
                        ),
                        1 => Formula::FSumRange(i.saturating_sub(8), i - 1),
                        2 => Formula::FIfPos(
                            Box::new(Formula::FRef(i - 3)),
                            Box::new(Formula::FAdd(
                                Box::new(Formula::FRef(i - 2)),
                                Box::new(Formula::FConst(11)),
                            )),
                            Box::new(Formula::FMul(
                                Box::new(Formula::FRef(i - 5)),
                                Box::new(Formula::FConst(2)),
                            )),
                        ),
                        3 => Formula::FMul(
                            Box::new(Formula::FRef((i * 3) % i)),
                            Box::new(Formula::FAdd(
                                Box::new(Formula::FRef(i - 1)),
                                Box::new(Formula::FConst(1)),
                            )),
                        ),
                        _ => Formula::FAdd(
                            Box::new(Formula::FSumRange(i.saturating_sub(5), i - 1)),
                            Box::new(Formula::FRef(i - 9)),
                        ),
                    }
                }
            })
            .collect()
    }

    pub fn run(sheet: &[Formula]) -> i64 {
        let (acc, _) = (0..sheet.len()).fold((0_i64, AvlMap::<usize, i64>::empty()), |(acc, m), i| {
            let (v, m1) = eval_cell(i, sheet, m);
            ((acc * 7 + v).rem_euclid(1_000_003), m1)
        });
        acc
    }
}

pub fn Test_AppSpreadsheetEval200FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let sheet = std::rc::Rc::new(test_app_spreadsheet_eval_200_ffi::build_sheet(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(sheet.len());
            test_app_spreadsheet_eval_200_ffi::run(&sheet[..k])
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
