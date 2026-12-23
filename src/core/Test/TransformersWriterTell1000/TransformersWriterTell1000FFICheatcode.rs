// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

struct WriterNode {
    leaf: bool,
    v: i64,
    l: Option<Box<WriterNode>>,
    r: Option<Box<WriterNode>>,
}

fn build_writer_node(d: i64, seed: i64) -> WriterNode {
    if d <= 0 {
        return WriterNode {
            leaf: true,
            v: (seed * 17 + 3) % 997,
            l: None,
            r: None,
        };
    }
    WriterNode {
        leaf: false,
        v: (seed * 31 + d) % 997,
        l: Some(Box::new(build_writer_node(d - 1, seed * 2 + 1))),
        r: Some(Box::new(build_writer_node(d - 1, seed * 2 + 2))),
    }
}

pub fn Test_TransformersWriterTell1000FFICheatcode_makeAction(depth: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let tree = std::rc::Rc::new(build_writer_node(depth, 5));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let mut out = Vec::with_capacity(1024);
            let mut stack: Vec<&WriterNode> = Vec::with_capacity(64);
            stack.push(&tree);
            while let Some(node) = stack.pop() {
                out.push(node.v);
                if !node.leaf {
                    if let Some(ref r) = node.r {
                        stack.push(r);
                    }
                    if let Some(ref l) = node.l {
                        stack.push(l);
                    }
                }
            }
            let mut acc = 0_i64;
            for &v in &out {
                acc = (acc * 31 + v) % 1000003;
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
