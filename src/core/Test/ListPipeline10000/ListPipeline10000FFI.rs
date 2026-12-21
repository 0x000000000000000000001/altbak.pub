// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_list_pipeline {
    struct Node {
        head: i64,
        tail: List,
    }

    struct List(Option<Box<Node>>);

    impl List {
        fn nil() -> Self {
            List(None)
        }

        fn cons(head: i64, tail: Self) -> Self {
            List(Some(Box::new(Node { head, tail })))
        }

        fn reverse(&self) -> Self {
            let mut acc = List::nil();
            let mut cur = self.0.as_deref();
            while let Some(node) = cur {
                acc = List::cons(node.head, acc);
                cur = node.tail.0.as_deref();
            }
            acc
        }

        fn filter<F>(&self, pred: F) -> Self
        where
            F: Fn(i64) -> bool,
        {
            let mut rev = List::nil();
            let mut cur = self.0.as_deref();
            while let Some(node) = cur {
                if pred(node.head) {
                    rev = List::cons(node.head, rev);
                }
                cur = node.tail.0.as_deref();
            }
            rev.reverse()
        }

        fn map_rev<F>(&self, f: F) -> Self
        where
            F: Fn(i64) -> i64,
        {
            let mut rev = List::nil();
            let mut cur = self.0.as_deref();
            while let Some(node) = cur {
                rev = List::cons(f(node.head), rev);
                cur = node.tail.0.as_deref();
            }
            rev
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

    pub(super) fn run(count: i64) -> i64 {
        let mut xs = List::nil();
        let mut k = count;
        while k > 0 {
            xs = List::cons(k, xs);
            k -= 1;
        }
        let evens = xs.filter(|v| v % 2 == 0);
        let mapped_rev = evens.map_rev(|v| (v * 3 + 1) % 1_000_003);
        let mapped_fwd = mapped_rev.reverse();
        let mut acc = 0_i64;
        let mut a = mapped_fwd.0.as_deref();
        let mut b = mapped_rev.0.as_deref();
        while let (Some(na), Some(nb)) = (a, b) {
            acc = (acc + (na.head + nb.head) % 1_000_003) % 1_000_003;
            a = na.tail.0.as_deref();
            b = nb.tail.0.as_deref();
        }
        acc
    }
}

pub fn Test_ListPipeline10000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_list_pipeline::run(count)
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
