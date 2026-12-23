// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_list_sort_group_by {
    use std::rc::Rc;

    struct RcNode {
        head: i64,
        tail: RcList,
    }

    #[derive(Clone)]
    pub(super) struct RcList(Option<Rc<RcNode>>);

    impl RcList {
        fn nil() -> Self {
            RcList(None)
        }

        fn cons(head: i64, tail: Self) -> Self {
            RcList(Some(Rc::new(RcNode { head, tail })))
        }
    }

    impl Drop for RcList {
        fn drop(&mut self) {
            let mut cur = self.0.take();
            while let Some(rc) = cur {
                match Rc::try_unwrap(rc) {
                    Ok(mut node) => cur = node.tail.0.take(),
                    Err(_) => break,
                }
            }
        }
    }

    struct OwnNode<T> {
        head: T,
        tail: OwnList<T>,
    }

    struct OwnList<T>(Option<Box<OwnNode<T>>>);

    impl<T> OwnList<T> {
        fn nil() -> Self {
            OwnList(None)
        }

        fn cons(head: T, tail: Self) -> Self {
            OwnList(Some(Box::new(OwnNode { head, tail })))
        }

        fn uncons(mut self) -> Option<(T, Self)> {
            self.0.take().map(|n| (n.head, n.tail))
        }

        fn reverse(mut self) -> Self {
            let mut acc = OwnList::nil();
            while let Some((h, t)) = self.uncons() {
                acc = OwnList::cons(h, acc);
                self = t;
            }
            acc
        }
    }

    impl<T> Drop for OwnList<T> {
        fn drop(&mut self) {
            let mut cur = self.0.take();
            while let Some(mut node) = cur {
                cur = node.tail.0.take();
            }
        }
    }

    fn merge_sorted(mut a: OwnList<i64>, mut b: OwnList<i64>) -> OwnList<i64> {
        let mut rev = OwnList::nil();
        loop {
            match (a.0.as_ref(), b.0.as_ref()) {
                (Some(na), Some(nb)) => {
                    if na.head <= nb.head {
                        let (h, t) = a.uncons().unwrap();
                        rev = OwnList::cons(h, rev);
                        a = t;
                    } else {
                        let (h, t) = b.uncons().unwrap();
                        rev = OwnList::cons(h, rev);
                        b = t;
                    }
                }
                (Some(_), None) => {
                    while let Some((h, t)) = a.uncons() {
                        rev = OwnList::cons(h, rev);
                        a = t;
                    }
                    break;
                }
                (None, Some(_)) => {
                    while let Some((h, t)) = b.uncons() {
                        rev = OwnList::cons(h, rev);
                        b = t;
                    }
                    break;
                }
                (None, None) => break,
            }
        }
        rev.reverse()
    }

    fn sort_list(xs: &RcList, limit: usize) -> OwnList<i64> {
        let mut runs: OwnList<OwnList<i64>> = OwnList::nil();
        let mut cur = xs.0.as_deref();
        let mut taken = 0_usize;
        while let Some(node) = cur {
            if taken >= limit {
                break;
            }
            runs = OwnList::cons(OwnList::cons(node.head, OwnList::nil()), runs);
            cur = node.tail.0.as_deref();
            taken += 1;
        }
        loop {
            let Some((first, rest)) = runs.uncons() else {
                return OwnList::nil();
            };
            let Some((second, mut tail)) = rest.uncons() else {
                return first;
            };
            let mut next_runs = OwnList::cons(merge_sorted(first, second), OwnList::nil());
            while let Some((a, t1)) = tail.uncons() {
                match t1.uncons() {
                    Some((b, t2)) => {
                        next_runs = OwnList::cons(merge_sorted(a, b), next_runs);
                        tail = t2;
                    }
                    None => {
                        next_runs = OwnList::cons(a, next_runs);
                        break;
                    }
                }
            }
            runs = next_runs;
        }
    }

    fn group_sorted(mut sorted: OwnList<i64>) -> OwnList<OwnList<i64>> {
        let mut groups_rev: OwnList<OwnList<i64>> = OwnList::nil();
        while let Some((v, mut rest)) = sorted.uncons() {
            let mut grp = OwnList::cons(v, OwnList::nil());
            while let Some(next_node) = rest.0.as_ref() {
                if next_node.head == v {
                    let (h, t) = rest.uncons().unwrap();
                    grp = OwnList::cons(h, grp);
                    rest = t;
                } else {
                    break;
                }
            }
            groups_rev = OwnList::cons(grp, groups_rev);
            sorted = rest;
        }
        groups_rev.reverse()
    }

    pub(super) fn build_fixture(size: i64) -> RcList {
        let mut acc = RcList::nil();
        let mut k = size;
        while k > 0 {
            acc = RcList::cons((k * 73 + 19) % 199, acc);
            k -= 1;
        }
        acc
    }

    pub(super) fn run(xs: &RcList, count: usize) -> i64 {
        let sorted = sort_list(xs, count);
        let groups = group_sorted(sorted);
        let mut acc = 0_i64;
        let mut gcur = groups.0.as_deref();
        while let Some(gnode) = gcur {
            let mut len = 0_i64;
            let mut head_val = 0_i64;
            let mut ecur = gnode.head.0.as_deref();
            if let Some(first) = ecur {
                head_val = first.head;
            }
            while let Some(enode) = ecur {
                len += 1;
                ecur = enode.tail.0.as_deref();
            }
            acc = (acc * 31 + head_val * len) % 1_000_003;
            gcur = gnode.tail.0.as_deref();
        }
        acc
    }
}

pub fn Test_ListSortGroupBy2000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let xs = std::rc::Rc::new(ffi_list_sort_group_by::build_fixture(n.max(0)));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_list_sort_group_by::run(&xs, count.max(0) as usize)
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
