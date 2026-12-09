// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_graph_bfs_topo {
    use std::collections::{BTreeMap, BTreeSet};

    #[derive(Clone, Copy)]
    struct Item {
        node: usize,
        depth: i64,
    }

    struct Node {
        head: Item,
        tail: List,
    }

    struct List(Option<Box<Node>>);

    impl List {
        fn nil() -> Self {
            List(None)
        }

        fn cons(head: Item, tail: Self) -> Self {
            List(Some(Box::new(Node { head, tail })))
        }

        fn uncons(mut self) -> Option<(Item, Self)> {
            self.0.take().map(|n| (n.head, n.tail))
        }

        fn reverse(mut self) -> Self {
            let mut acc = List::nil();
            while let Some((h, t)) = self.uncons() {
                acc = List::cons(h, acc);
                self = t;
            }
            acc
        }
    }

    impl Drop for List {
        fn drop(&mut self) {
            let mut cur = self.0.take();
            while let Some(mut node) = cur {
                cur = node.tail.0.take();
            }
        }
    }

    pub(super) fn build_graph(n: usize) -> BTreeMap<usize, [usize; 3]> {
        (0..n)
            .map(|u| (u, [(u * 3 + 1) % n, (u * 7 + 5) % n, (u + 13) % n]))
            .collect()
    }

    pub(super) fn run(graph: &BTreeMap<usize, [usize; 3]>) -> i64 {
        if graph.is_empty() {
            return 0;
        }
        let mut visited = BTreeSet::new();
        visited.insert(0_usize);
        let mut front = List::nil();
        let mut back = List::cons(Item { node: 0, depth: 0 }, List::nil());
        let mut acc = 0_i64;
        loop {
            let (cur, next_front) = match front.uncons() {
                Some(pair) => pair,
                None => match back.reverse().uncons() {
                    Some(pair) => {
                        back = List::nil();
                        pair
                    }
                    None => break,
                },
            };
            front = next_front;
            if let Some(neighbors) = graph.get(&cur.node) {
                for &nxt in neighbors {
                    if visited.insert(nxt) {
                        back = List::cons(
                            Item {
                                node: nxt,
                                depth: cur.depth + 1,
                            },
                            back,
                        );
                    }
                }
            }
            acc = (acc + (cur.node as i64) * 17 + cur.depth * 31) % 1_000_003;
        }
        acc
    }
}

pub fn Test_GraphBfsTopo500FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let graph = std::rc::Rc::new(ffi_graph_bfs_topo::build_graph(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            ffi_graph_bfs_topo::run(&graph)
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
