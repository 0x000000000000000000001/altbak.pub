// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_text_csv_report_500_ffi {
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

    fn fold_in_order<K, V, B, F>(node: &Option<Rc<Node<K, V>>>, init: B, f: &F) -> B
    where
        F: Fn(B, &K, &V) -> B,
    {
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

    #[derive(Clone, Copy)]
    struct RowStats {
        count: i64,
        total_cents: i64,
        max_cents: i64,
    }

    fn parse_csv_fields(line: &str) -> Vec<String> {
        let bytes = line.as_bytes();
        let n = bytes.len();
        fn go(bytes: &[u8], i: usize, n: usize, in_q: bool, mut cur: String, mut acc: Vec<String>) -> Vec<String> {
            if i >= n {
                acc.push(cur);
                return acc;
            }
            match bytes[i] {
                b'"' => {
                    if in_q && i + 1 < n && bytes[i + 1] == b'"' {
                        cur.push('"');
                        go(bytes, i + 2, n, true, cur, acc)
                    } else {
                        go(bytes, i + 1, n, !in_q, cur, acc)
                    }
                }
                b',' if !in_q => {
                    acc.push(cur);
                    go(bytes, i + 1, n, false, String::new(), acc)
                }
                c => {
                    cur.push(c as char);
                    go(bytes, i + 1, n, in_q, cur, acc)
                }
            }
        }
        go(bytes, 0, n, false, String::new(), Vec::new())
    }

    fn parse_int_simple(s: &str) -> i64 {
        let mut acc = 0_i64;
        for b in s.bytes() {
            if b.is_ascii_digit() {
                acc = acc * 10 + (b - b'0') as i64;
            } else {
                break;
            }
        }
        acc
    }

    pub fn mk_csv(n: usize) -> String {
        let cats = ["books", "food", "tech", "home", "music", "games", "tools", "sport"];
        let lines: Vec<String> = (0..n)
            .map(|i| {
                let ii = i as i32;
                let cat = cats[i % 8];
                let qty = 1 + (ii * 3).rem_euclid(9);
                let price = 100 + (ii * 47 + 19).rem_euclid(900);
                if i % 5 == 0 {
                    format!("{i},{cat},{qty},{price},\"item, {i}\"")
                } else {
                    format!("{i},{cat},{qty},{price},item_{i}")
                }
            })
            .collect();
        lines.join("\n")
    }

    pub fn run(text: &str, max_lines: usize) -> i64 {
        let agg = text
            .split('\n')
            .take(max_lines)
            .fold(AvlMap::<String, RowStats>::empty(), |m, line| {
                let cols = parse_csv_fields(line);
                let cat = cols.get(1).map(|s| s.as_str()).unwrap_or("");
                let qty = parse_int_simple(cols.get(2).map(|s| s.as_str()).unwrap_or("0"));
                let price = parse_int_simple(cols.get(3).map(|s| s.as_str()).unwrap_or("0"));
                let amt = qty * price;
                if cat.is_empty() {
                    m
                } else {
                    let key = cat.to_string();
                    match m.lookup(&key).copied() {
                        None => m.insert(
                            key,
                            RowStats {
                                count: 1,
                                total_cents: amt,
                                max_cents: amt,
                            },
                        ),
                        Some(st) => m.insert(
                            key,
                            RowStats {
                                count: st.count + 1,
                                total_cents: st.total_cents + amt,
                                max_cents: st.max_cents.max(amt),
                            },
                        ),
                    }
                }
            });

        agg.foldl(0_i64, |acc, _, st| {
            (acc * 31 + st.count * 7 + st.total_cents + st.max_cents).rem_euclid(1_000_003)
        })
    }
}

pub fn Test_TextCsvReport500FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let csv = std::rc::Rc::new(test_text_csv_report_500_ffi::mk_csv(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_text_csv_report_500_ffi::run(&csv, count.max(0) as usize)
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
