// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

struct Node {
    head: i64,
    tail: List,
}

struct List(Option<Box<Node>>);

impl Drop for List {
    fn drop(&mut self) {
        let mut cur = self.0.take();
        while let Some(mut node) = cur {
            cur = node.tail.0.take();
        }
    }
}

fn build_list(mut n: i64, mut acc: List) -> List {
    while n > 0 {
        acc = List(Some(Box::new(Node {
            head: (n % 1000) + 1,
            tail: acc,
        })));
        n -= 1;
    }
    acc
}

fn fold_list<F>(f: F, init: i64, mut node: &List) -> i64
where
    F: Fn(i64, i64, i64) -> i64,
{
    let mut acc = init;
    let mut idx = 0_i64;
    while let Some(cur) = &node.0 {
        acc = f(idx, acc, cur.head);
        node = &cur.tail;
        idx += 1;
    }
    acc
}

pub fn Test_PureListCons100000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let list = build_list(count, List(None));
            fold_list(|idx, total, x| total + (1 + (idx % 2)) * x, 0_i64, &list)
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
