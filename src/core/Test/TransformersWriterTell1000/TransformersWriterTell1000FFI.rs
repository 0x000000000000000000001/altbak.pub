// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

enum WriterTree {
    Leaf(i64),
    Branch(i64, Box<WriterTree>, Box<WriterTree>),
}

enum IntList {
    Nil,
    Cons(i64, Box<IntList>),
}

fn build_writer_tree(d: i64, seed: i64) -> WriterTree {
    if d <= 0 {
        return WriterTree::Leaf((seed * 17 + 3) % 997);
    }
    WriterTree::Branch(
        (seed * 31 + d) % 997,
        Box::new(build_writer_tree(d - 1, seed * 2 + 1)),
        Box::new(build_writer_tree(d - 1, seed * 2 + 2)),
    )
}

fn collect_writer_tree(node: &WriterTree, tail: IntList) -> IntList {
    match node {
        WriterTree::Leaf(v) => IntList::Cons(*v, Box::new(tail)),
        WriterTree::Branch(v, l, r) => IntList::Cons(
            *v,
            Box::new(collect_writer_tree(l, collect_writer_tree(r, tail))),
        ),
    }
}

pub fn Test_TransformersWriterTell1000FFI_makeAction(depth: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let tree = std::rc::Rc::new(build_writer_tree(depth, 5));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let mut xs = collect_writer_tree(&tree, IntList::Nil);
            let mut acc = 0_i64;
            while let IntList::Cons(h, t) = xs {
                acc = (acc * 31 + h) % 1000003;
                xs = *t;
            }
            acc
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
