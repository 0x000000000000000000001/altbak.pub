// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

#[derive(Clone, Copy)]
struct Node {
    head: i32,
    tail: usize,
}

pub fn Test_PureListCons100000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let len = count.max(0) as usize;
            let mut nodes = vec![Node { head: 0, tail: usize::MAX }; len];
            let mut head = usize::MAX;
            for n in (1..=len).rev() {
                let idx = n - 1;
                nodes[idx] = Node {
                    head: ((n as i64 % 1000) + 1) as i32,
                    tail: head,
                };
                head = idx;
            }
            let mut total = 0_i64;
            let mut idx = 0_i64;
            let mut cur = head;
            while cur != usize::MAX {
                let nd = nodes[cur];
                total += (1 + (idx & 1)) * (nd.head as i64);
                cur = nd.tail;
                idx += 1;
            }
            total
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
