// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_graph_word_ladder_bfs {
    use std::cmp::Ordering;
    use std::rc::Rc;

    const MOD: i64 = 1_000_003;
    const ALPHABET: [u8; 4] = [b'a', b'b', b'c', b'd'];

    #[derive(Clone, Copy, PartialEq, Eq)]
    enum Color {
        Red,
        Black,
    }

    enum RBMap {
        Leaf,
        Node(Color, Rc<RBMap>, String, i32, Rc<RBMap>),
    }

    fn mk_map(c: Color, l: Rc<RBMap>, k: String, v: i32, r: Rc<RBMap>) -> Rc<RBMap> {
        Rc::new(RBMap::Node(c, l, k, v, r))
    }

    fn balance(c: Color, l: Rc<RBMap>, k: String, v: i32, r: Rc<RBMap>) -> Rc<RBMap> {
        if c == Color::Black {
            if let RBMap::Node(Color::Red, ll, lk, lv, lr) = l.as_ref() {
                if let RBMap::Node(Color::Red, a, xk, xv, b) = ll.as_ref() {
                    return mk_map(
                        Color::Red,
                        mk_map(Color::Black, a.clone(), xk.clone(), *xv, b.clone()),
                        lk.clone(),
                        *lv,
                        mk_map(Color::Black, lr.clone(), k, v, r),
                    );
                }
                if let RBMap::Node(Color::Red, b, yk, yv, c_tree) = lr.as_ref() {
                    return mk_map(
                        Color::Red,
                        mk_map(Color::Black, ll.clone(), lk.clone(), *lv, b.clone()),
                        yk.clone(),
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
                        yk.clone(),
                        *yv,
                        mk_map(Color::Black, c_tree.clone(), rk.clone(), *rv, rr.clone()),
                    );
                }
                if let RBMap::Node(Color::Red, c_tree, zk, zv, d) = rr.as_ref() {
                    return mk_map(
                        Color::Red,
                        mk_map(Color::Black, l, k, v, rl.clone()),
                        rk.clone(),
                        *rv,
                        mk_map(Color::Black, c_tree.clone(), zk.clone(), *zv, d.clone()),
                    );
                }
            }
        }
        mk_map(c, l, k, v, r)
    }

    fn ins(t: &Rc<RBMap>, k: String, v: i32, leaf: &Rc<RBMap>) -> Rc<RBMap> {
        match t.as_ref() {
            RBMap::Leaf => mk_map(Color::Red, leaf.clone(), k, v, leaf.clone()),
            RBMap::Node(c, l, tk, tv, r) => match k.cmp(tk) {
                Ordering::Less => balance(*c, ins(l, k, v, leaf), tk.clone(), *tv, r.clone()),
                Ordering::Greater => balance(*c, l.clone(), tk.clone(), *tv, ins(r, k, v, leaf)),
                Ordering::Equal => mk_map(*c, l.clone(), k, v, r.clone()),
            },
        }
    }

    fn map_insert(t: &Rc<RBMap>, k: String, v: i32, leaf: &Rc<RBMap>) -> Rc<RBMap> {
        let res = ins(t, k, v, leaf);
        match res.as_ref() {
            RBMap::Node(_, l, rk, rv, r) => {
                mk_map(Color::Black, l.clone(), rk.clone(), *rv, r.clone())
            }
            RBMap::Leaf => res,
        }
    }

    fn map_member(t: &RBMap, k: &str) -> bool {
        match t {
            RBMap::Leaf => false,
            RBMap::Node(_, l, tk, _, r) => match k.cmp(tk.as_str()) {
                Ordering::Less => map_member(l, k),
                Ordering::Greater => map_member(r, k),
                Ordering::Equal => true,
            },
        }
    }

    fn map_foldl<F>(t: &RBMap, acc: i64, f: &F) -> i64
    where
        F: Fn(i64, i32) -> i64,
    {
        match t {
            RBMap::Leaf => acc,
            RBMap::Node(_, l, _, v, r) => {
                let acc1 = map_foldl(l, acc, f);
                let acc2 = f(acc1, *v);
                map_foldl(r, acc2, f)
            }
        }
    }

    enum List<T> {
        Nil,
        Cons(T, Rc<List<T>>),
    }

    fn reverse_list<T: Clone>(list: &List<T>) -> Rc<List<T>> {
        let mut acc = Rc::new(List::Nil);
        let mut cur = list;
        while let List::Cons(head, tail) = cur {
            acc = Rc::new(List::Cons(head.clone(), acc));
            cur = tail;
        }
        acc
    }

    pub fn build_vocab() -> Vec<String> {
        (0..256_i32)
            .filter_map(|i| {
                if (i * 7 + 3).rem_euclid(10) < 7 || i == 0 || i == 255 {
                    let bytes = [
                        ALPHABET[((i / 64).rem_euclid(4)) as usize],
                        ALPHABET[((i / 16).rem_euclid(4)) as usize],
                        ALPHABET[((i / 4).rem_euclid(4)) as usize],
                        ALPHABET[(i.rem_euclid(4)) as usize],
                    ];
                    Some(String::from_utf8(bytes.to_vec()).unwrap())
                } else {
                    None
                }
            })
            .collect()
    }

    fn neighbors(dict: &RBMap, word: &str) -> Vec<String> {
        let bytes = word.as_bytes();
        (0..4)
            .flat_map(|pos| {
                let orig = bytes[pos];
                ALPHABET.iter().filter_map(move |&ch| {
                    if ch == orig {
                        None
                    } else {
                        let mut cand = [bytes[0], bytes[1], bytes[2], bytes[3]];
                        cand[pos] = ch;
                        let s = std::str::from_utf8(&cand).unwrap();
                        if map_member(dict, s) {
                            Some(s.to_string())
                        } else {
                            None
                        }
                    }
                })
            })
            .collect()
    }

    fn bfs(dict: &RBMap, start: &str, leaf: &Rc<RBMap>) -> Rc<RBMap> {
        let mut front = Rc::new(List::Cons((start.to_string(), 0_i32), Rc::new(List::Nil)));
        let mut back = Rc::new(List::Nil);
        let mut dists = map_insert(leaf, start.to_string(), 0, leaf);
        loop {
            match front.as_ref() {
                List::Nil => match back.as_ref() {
                    List::Nil => return dists,
                    _ => {
                        front = reverse_list(&back);
                        back = Rc::new(List::Nil);
                    }
                },
                List::Cons((w, d), rest) => {
                    let next_d = *d + 1;
                    let nbs = neighbors(dict, w);
                    let (d_next, b_next) =
                        nbs.into_iter().fold((dists, back), |(dm, bk), nb| {
                            if map_member(&dm, &nb) {
                                (dm, bk)
                            } else {
                                (
                                    map_insert(&dm, nb.clone(), next_d, leaf),
                                    Rc::new(List::Cons((nb, next_d), bk)),
                                )
                            }
                        });
                    dists = d_next;
                    back = b_next;
                    front = rest.clone();
                }
            }
        }
    }

    fn run_once(vocab: &[String]) -> i64 {
        let leaf = Rc::new(RBMap::Leaf);
        let dict = vocab
            .iter()
            .fold(leaf.clone(), |acc, w| map_insert(&acc, w.clone(), 1, &leaf));
        let dists = bfs(&dict, "aaaa", &leaf);
        map_foldl(&dists, 0, &|acc, d| (acc * 31 + d as i64 + 1).rem_euclid(MOD))
    }

    pub fn run(vocab: &[String], count: i64) -> i64 {
        let nw = if count > 0 { (count as usize).min(vocab.len()) } else { vocab.len() };
        run_once(&vocab[..nw])
    }
}

pub fn Test_GraphWordLadderBfsFFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let vocab = std::rc::Rc::new(ffi_impl_graph_word_ladder_bfs::build_vocab());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_graph_word_ladder_bfs::run(&vocab, count)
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
