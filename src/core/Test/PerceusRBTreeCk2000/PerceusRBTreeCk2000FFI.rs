// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_perceus_rbtree_ck_2000 {
    use std::rc::Rc;

    #[derive(Clone, Copy, PartialEq, Eq)]
    enum Color {
        Red,
        Black,
    }

    enum Tree {
        Leaf,
        Node(Color, Rc<Tree>, i32, i32, Rc<Tree>),
    }

    enum List<T> {
        Nil,
        Cons(T, Rc<List<T>>),
    }

    fn mk_node(c: Color, l: Rc<Tree>, k: i32, v: i32, r: Rc<Tree>) -> Rc<Tree> {
        Rc::new(Tree::Node(c, l, k, v, r))
    }

    fn is_red(t: &Tree) -> bool {
        matches!(t, Tree::Node(Color::Red, _, _, _, _))
    }

    fn balance1(kv: i32, vv: i32, t: Rc<Tree>, x: Rc<Tree>) -> Rc<Tree> {
        match x.as_ref() {
            Tree::Node(_, l, ky, vy, r2) => {
                if let Tree::Node(Color::Red, ll, kx, vx, r1) = l.as_ref() {
                    return mk_node(
                        Color::Red,
                        mk_node(Color::Black, ll.clone(), *kx, *vx, r1.clone()),
                        *ky,
                        *vy,
                        mk_node(Color::Black, r2.clone(), kv, vv, t),
                    );
                }
                if let Tree::Node(Color::Red, l2, kx, vx, rr) = r2.as_ref() {
                    return mk_node(
                        Color::Red,
                        mk_node(Color::Black, l.clone(), *ky, *vy, l2.clone()),
                        *kx,
                        *vx,
                        mk_node(Color::Black, rr.clone(), kv, vv, t),
                    );
                }
                mk_node(
                    Color::Black,
                    mk_node(Color::Red, l.clone(), *ky, *vy, r2.clone()),
                    kv,
                    vv,
                    t,
                )
            }
            Tree::Leaf => x,
        }
    }

    fn balance2(t: Rc<Tree>, kv: i32, vv: i32, x: Rc<Tree>) -> Rc<Tree> {
        match x.as_ref() {
            Tree::Node(_, l, ky, vy, r) => {
                if let Tree::Node(Color::Red, ll, kx1, vx1, r1) = l.as_ref() {
                    return mk_node(
                        Color::Red,
                        mk_node(Color::Black, t, kv, vv, ll.clone()),
                        *kx1,
                        *vx1,
                        mk_node(Color::Black, r1.clone(), *ky, *vy, r.clone()),
                    );
                }
                if let Tree::Node(Color::Red, l2, kx2, vx2, r2) = r.as_ref() {
                    return mk_node(
                        Color::Red,
                        mk_node(Color::Black, t, kv, vv, l.clone()),
                        *ky,
                        *vy,
                        mk_node(Color::Black, l2.clone(), *kx2, *vx2, r2.clone()),
                    );
                }
                mk_node(
                    Color::Black,
                    t,
                    kv,
                    vv,
                    mk_node(Color::Red, l.clone(), *ky, *vy, r.clone()),
                )
            }
            Tree::Leaf => x,
        }
    }

    fn ins(t: &Rc<Tree>, kx: i32, vx: i32, leaf: &Rc<Tree>) -> Rc<Tree> {
        match t.as_ref() {
            Tree::Leaf => mk_node(Color::Red, leaf.clone(), kx, vx, leaf.clone()),
            Tree::Node(Color::Red, a, ky, vy, b) => {
                if kx < *ky {
                    mk_node(Color::Red, ins(a, kx, vx, leaf), *ky, *vy, b.clone())
                } else if *ky < kx {
                    mk_node(Color::Red, a.clone(), *ky, *vy, ins(b, kx, vx, leaf))
                } else {
                    mk_node(Color::Red, a.clone(), kx, vx, b.clone())
                }
            }
            Tree::Node(Color::Black, a, ky, vy, b) => {
                if kx < *ky {
                    if is_red(a) {
                        balance1(*ky, *vy, b.clone(), ins(a, kx, vx, leaf))
                    } else {
                        mk_node(Color::Black, ins(a, kx, vx, leaf), *ky, *vy, b.clone())
                    }
                } else if *ky < kx {
                    if is_red(b) {
                        balance2(a.clone(), *ky, *vy, ins(b, kx, vx, leaf))
                    } else {
                        mk_node(Color::Black, a.clone(), *ky, *vy, ins(b, kx, vx, leaf))
                    }
                } else {
                    mk_node(Color::Black, a.clone(), kx, vx, b.clone())
                }
            }
        }
    }

    fn set_black(t: Rc<Tree>) -> Rc<Tree> {
        match t.as_ref() {
            Tree::Node(_, l, k, v, r) => mk_node(Color::Black, l.clone(), *k, *v, r.clone()),
            Tree::Leaf => t,
        }
    }

    fn insert(t: &Rc<Tree>, k: i32, v: i32, leaf: &Rc<Tree>) -> Rc<Tree> {
        if is_red(t) {
            set_black(ins(t, k, v, leaf))
        } else {
            ins(t, k, v, leaf)
        }
    }

    fn find_val(t: &Tree, k: i32) -> i32 {
        match t {
            Tree::Leaf => 0,
            Tree::Node(_, l, ky, vy, r) => {
                if k < *ky {
                    find_val(l, k)
                } else if *ky < k {
                    find_val(r, k)
                } else {
                    *vy
                }
            }
        }
    }

    fn lookup_sum(t: &Tree, i: i32, stride: i32, acc: i64) -> i64 {
        if i <= 0 {
            acc
        } else {
            let v = find_val(t, (i * stride).rem_euclid(2000)) as i64;
            lookup_sum(t, i - 1, stride, (acc + v).rem_euclid(1_000_003))
        }
    }

    fn foldl_list<T, B, F>(f: F, initial: B, list: &List<T>) -> B
    where
        F: Fn(B, &T) -> B,
    {
        let mut acc = initial;
        let mut cur = list;
        while let List::Cons(head, tail) = cur {
            acc = f(acc, head);
            cur = tail;
        }
        acc
    }

    pub fn run(count: i64) -> i64 {
        if count <= 0 {
            return 0;
        }
        let n = count as i32;
        let leaf = Rc::new(Tree::Leaf);
        let mut t = leaf.clone();
        let mut snapshots = Rc::new(List::Nil);
        for i in 0..n {
            let key = (i * 37 + 13).rem_euclid(n);
            let val = (i * 7 + 1).rem_euclid(997);
            t = insert(&t, key, val, &leaf);
            if i.rem_euclid(5) == 0 {
                snapshots = Rc::new(List::Cons(t.clone(), snapshots));
            }
        }
        snapshots = Rc::new(List::Cons(t, snapshots));
        foldl_list(
            |acc, tr| (acc * 3 + lookup_sum(tr, 12, 167, 0)).rem_euclid(1_000_003),
            0_i64,
            &snapshots,
        )
    }
}

pub fn Test_PerceusRBTreeCk2000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_perceus_rbtree_ck_2000::run(count)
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
