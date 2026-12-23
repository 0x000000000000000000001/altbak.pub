// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_text_json_diff_200_ffi {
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
    pub struct AvlMap<K, V>(Option<Rc<Node<K, V>>>);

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

    fn collect_entries<'a, K, V>(node: &'a Option<Rc<Node<K, V>>>, out: &mut Vec<(&'a K, &'a V)>) {
        if let Some(n) = node {
            collect_entries(&n.left, out);
            out.push((&n.key, &n.val));
            collect_entries(&n.right, out);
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

        fn entries(&self) -> Vec<(&K, &V)> {
            let mut out = Vec::with_capacity(self.len());
            collect_entries(&self.0, &mut out);
            out
        }
    }

    impl<K: Ord + Clone + PartialEq, V: Clone + PartialEq> PartialEq for AvlMap<K, V> {
        fn eq(&self, other: &Self) -> bool {
            self.len() == other.len() && self.entries() == other.entries()
        }
    }

    #[allow(dead_code)]
    #[derive(Clone, PartialEq)]
    pub enum JVal {
        JNull,
        JBool(bool),
        JInt(i32),
        JStr(String),
        JArr(Vec<JVal>),
        JObj(AvlMap<String, JVal>),
    }

    #[allow(dead_code)]
    #[derive(Clone)]
    enum Patch {
        Added(String, JVal),
        Removed(String),
        Changed(String, JVal),
        Nested(String, Vec<Patch>),
    }

    fn diff_obj(a: &AvlMap<String, JVal>, b: &AvlMap<String, JVal>) -> Vec<Patch> {
        let on_a = a.entries().into_iter().fold(Vec::new(), |mut acc, (k, va)| {
            match b.lookup(k) {
                None => acc.push(Patch::Removed(k.clone())),
                Some(vb) => {
                    if va != vb {
                        match (va, vb) {
                            (JVal::JObj(ma), JVal::JObj(mb)) => {
                                let sub = diff_obj(ma, mb);
                                if !sub.is_empty() {
                                    acc.push(Patch::Nested(k.clone(), sub));
                                }
                            }
                            _ => acc.push(Patch::Changed(k.clone(), vb.clone())),
                        }
                    }
                }
            }
            acc
        });
        b.entries().into_iter().fold(on_a, |mut acc, (k, vb)| {
            if a.lookup(k).is_none() {
                acc.push(Patch::Added(k.clone(), vb.clone()));
            }
            acc
        })
    }

    fn score_patch(p: &Patch) -> i64 {
        match p {
            Patch::Added(_, _) => 3,
            Patch::Removed(_) => 5,
            Patch::Changed(_, v) => match v {
                JVal::JInt(n) => 7 + (*n as i64).rem_euclid(19),
                JVal::JBool(b) => {
                    if *b {
                        11
                    } else {
                        13
                    }
                }
                _ => 17,
            },
            Patch::Nested(_, ps) => ps
                .iter()
                .fold(1_i64, |a, sub| (a * 3 + score_patch(sub)).rem_euclid(1_000_003)),
        }
    }

    fn mk_node(variant: i32, i: i32) -> AvlMap<String, JVal> {
        let meta = AvlMap::empty()
            .insert(
                "ver".to_string(),
                JVal::JInt(1 + if variant == 1 && i % 4 == 0 { 1 } else { 0 }),
            )
            .insert(
                "tag".to_string(),
                JVal::JStr(
                    if variant == 1 && i % 6 == 0 {
                        "new"
                    } else {
                        "old"
                    }
                    .to_string(),
                ),
            );
        let base = AvlMap::empty()
            .insert("id".to_string(), JVal::JInt(i))
            .insert(
                "score".to_string(),
                JVal::JInt((i * 13 + variant * if i % 5 == 0 { 7 } else { 0 }).rem_euclid(500)),
            )
            .insert(
                "flag".to_string(),
                JVal::JBool((i + variant * if i % 9 == 0 { 1 } else { 0 }).rem_euclid(2) == 0),
            )
            .insert("meta".to_string(), JVal::JObj(meta));
        if variant == 0 && i % 11 == 0 {
            base.insert("legacy".to_string(), JVal::JNull)
        } else if variant == 1 && i % 13 == 0 {
            base.insert("extra".to_string(), JVal::JInt(i + 1))
        } else {
            base
        }
    }

    pub fn build_pairs(n: usize) -> (Vec<AvlMap<String, JVal>>, Vec<AvlMap<String, JVal>>) {
        let lefts = (0..n).map(|i| mk_node(0, i as i32)).collect();
        let rights = (0..n).map(|i| mk_node(1, i as i32)).collect();
        (lefts, rights)
    }

    pub fn run(lefts: &[AvlMap<String, JVal>], rights: &[AvlMap<String, JVal>]) -> i64 {
        lefts
            .iter()
            .zip(rights.iter())
            .fold(0_i64, |acc, (a, b)| {
                let ps = diff_obj(a, b);
                ps.iter()
                    .fold(acc, |s, p| (s * 7 + score_patch(p)).rem_euclid(1_000_003))
            })
    }
}

pub fn Test_TextJsonDiff200FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let (lefts, rights) = test_text_json_diff_200_ffi::build_pairs(n.max(0) as usize);
        let lefts = std::rc::Rc::new(lefts);
        let rights = std::rc::Rc::new(rights);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(lefts.len());
            test_text_json_diff_200_ffi::run(&lefts[..k], &rights[..k])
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
