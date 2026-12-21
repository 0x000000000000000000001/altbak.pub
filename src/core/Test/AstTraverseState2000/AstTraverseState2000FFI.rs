// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_ast_traverse_state {
    pub(super) enum Node {
        Lit(i64),
        Var(i64),
        App(Box<Node>, Vec<Node>),
        Let(i64, Box<Node>, Box<Node>),
        Case(Vec<(Node, Node)>, Box<Node>),
    }

    pub(super) fn build(n: i64, seed: i64) -> Node {
        if n <= 1 {
            if seed % 2 == 0 {
                return Node::Lit(seed % 19);
            }
            return Node::Var(seed % 31);
        }
        match seed % 3 {
            0 => {
                let k = n - 1;
                let a = k / 3;
                let b = (k - a) / 2;
                let c = k - a - b;
                Node::App(
                    Box::new(build(a, (seed * 3 + 1) % 1_000_003)),
                    vec![
                        build(b, (seed * 5 + 2) % 1_000_003),
                        build(c, (seed * 7 + 3) % 1_000_003),
                    ],
                )
            }
            1 => {
                let left_n = (n - 1) / 2;
                let right_n = n - 1 - left_n;
                Node::Let(
                    seed % 97,
                    Box::new(build(left_n, (seed * 11 + 5) % 1_000_003)),
                    Box::new(build(right_n, (seed * 13 + 7) % 1_000_003)),
                )
            }
            _ => {
                let k = n - 1;
                let a = k / 3;
                let b = (k - a) / 2;
                let c = k - a - b;
                Node::Case(
                    vec![(
                        build(a, (seed * 17 + 1) % 1_000_003),
                        build(b, (seed * 19 + 2) % 1_000_003),
                    )],
                    Box::new(build(c, (seed * 23 + 3) % 1_000_003)),
                )
            }
        }
    }

    fn rewrite(n: &Node, st: i64) -> (Node, i64) {
        match n {
            Node::Lit(iv) => (Node::Lit(*iv), st),
            Node::Var(iv) => (Node::Var(*iv), st),
            Node::App(fn_node, args) => {
                let (fn_out, mut st1) = rewrite(fn_node, st);
                let mut args_out = Vec::with_capacity(args.len());
                for ch in args {
                    let (ch_out, next_st) = rewrite(ch, st1);
                    args_out.push(ch_out);
                    st1 = next_st;
                }
                (Node::App(Box::new(fn_out), args_out), st1)
            }
            Node::Let(iv, rhs, body) => {
                let (rhs_out, st1) = rewrite(rhs, st);
                let (body_out, st2) = rewrite(body, st1);
                (
                    Node::Let(*iv + st2, Box::new(rhs_out), Box::new(body_out)),
                    st2 + 1,
                )
            }
            Node::Case(pairs, fb) => {
                let mut st1 = st;
                let mut pairs_out = Vec::with_capacity(pairs.len());
                for (c, b) in pairs {
                    let (c_out, st2) = rewrite(c, st1);
                    let (b_out, st3) = rewrite(b, st2);
                    pairs_out.push((c_out, b_out));
                    st1 = st3;
                }
                let (fb_out, st_end) = rewrite(fb, st1);
                (Node::Case(pairs_out, Box::new(fb_out)), st_end)
            }
        }
    }

    fn hash(n: &Node) -> i64 {
        match n {
            Node::Lit(iv) => (iv * 3 + 1) % 1_000_003,
            Node::Var(iv) => (iv * 5 + 2) % 1_000_003,
            Node::App(fn_node, args) => {
                let init = hash(fn_node) * 7 + 3;
                args.iter()
                    .fold(init, |acc, ch| (acc * 31 + hash(ch)) % 1_000_003)
            }
            Node::Let(iv, rhs, body) => {
                (iv * 11 + hash(rhs) * 13 + hash(body) * 17 + 5) % 1_000_003
            }
            Node::Case(pairs, fb) => {
                let init = hash(fb) + 7;
                pairs.iter().fold(init, |acc, (p0, p1)| {
                    (acc * 29 + hash(p0) * 19 + hash(p1) * 23) % 1_000_003
                })
            }
        }
    }

    pub(super) fn run(tree: &Node) -> i64 {
        let (out, _) = rewrite(tree, 1);
        hash(&out)
    }
}

pub fn Test_AstTraverseState2000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let tree = std::rc::Rc::new(ffi_ast_traverse_state::build(n, 17));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            ffi_ast_traverse_state::run(&tree)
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
