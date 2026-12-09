// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_algo_sliding_window_5000_ffi {
    use std::rc::Rc;

    #[derive(Clone)]
    struct ListNode {
        head: usize,
        tail: List,
    }

    type List = Option<Rc<ListNode>>;

    fn cons(head: usize, tail: List) -> List {
        Some(Rc::new(ListNode { head, tail }))
    }

    fn rev_list(mut list: List) -> List {
        let mut acc = None;
        while let Some(node) = list {
            acc = cons(node.head, acc);
            list = node.tail.clone();
        }
        acc
    }

    fn split_half(list: &List, len: usize) -> (List, List) {
        let half = len / 2;
        let mut first_rev = None;
        let mut cur = list.clone();
        for _ in 0..half {
            let node = cur.unwrap();
            first_rev = cons(node.head, first_rev);
            cur = node.tail.clone();
        }
        (rev_list(first_rev), rev_list(cur))
    }

    // Pure functional balanced two-list deque (Okasaki Banker's deque).
    #[derive(Clone)]
    struct Deque {
        front: List,
        flen: usize,
        back: List,
        blen: usize,
    }

    impl Deque {
        fn empty() -> Self {
            Deque {
                front: None,
                flen: 0,
                back: None,
                blen: 0,
            }
        }

        fn check(front: List, flen: usize, back: List, blen: usize) -> Self {
            if flen == 0 && blen > 1 {
                let (b_keep, f_new) = split_half(&back, blen);
                let new_blen = blen / 2;
                let new_flen = blen - new_blen;
                Deque {
                    front: f_new,
                    flen: new_flen,
                    back: b_keep,
                    blen: new_blen,
                }
            } else if blen == 0 && flen > 1 {
                let (f_keep, b_new) = split_half(&front, flen);
                let new_flen = flen / 2;
                let new_blen = flen - new_flen;
                Deque {
                    front: f_keep,
                    flen: new_flen,
                    back: b_new,
                    blen: new_blen,
                }
            } else {
                Deque {
                    front,
                    flen,
                    back,
                    blen,
                }
            }
        }

        fn peek_front(&self) -> Option<usize> {
            self.front
                .as_ref()
                .map(|n| n.head)
                .or_else(|| self.back.as_ref().map(|n| n.head))
        }

        fn peek_back(&self) -> Option<usize> {
            self.back
                .as_ref()
                .map(|n| n.head)
                .or_else(|| self.front.as_ref().map(|n| n.head))
        }

        fn pop_front(&self) -> Self {
            match &self.front {
                Some(n) => Self::check(n.tail.clone(), self.flen - 1, self.back.clone(), self.blen),
                None => Self::empty(),
            }
        }

        fn pop_back(&self) -> Self {
            match &self.back {
                Some(n) => Self::check(self.front.clone(), self.flen, n.tail.clone(), self.blen - 1),
                None => Self::empty(),
            }
        }

        fn push_back(&self, x: usize) -> Self {
            Self::check(self.front.clone(), self.flen, cons(x, self.back.clone()), self.blen + 1)
        }
    }

    fn pop_back_le(deq: Deque, v: i32, xs: &[i32]) -> Deque {
        match deq.peek_back() {
            Some(idx) if xs[idx] <= v => pop_back_le(deq.pop_back(), v, xs),
            _ => deq,
        }
    }

    fn sliding_window_max(k: usize, xs: &[i32]) -> i64 {
        let (_, total) = (0..xs.len()).fold((Deque::empty(), 0_i64), |(deq, acc), i| {
            let v = xs[i];
            let deq1 = match deq.peek_front() {
                Some(front) if i >= k && front <= i - k => deq.pop_front(),
                _ => deq,
            };
            let deq2 = pop_back_le(deq1, v, xs).push_back(i);
            let acc1 = if i + 1 >= k {
                let best_idx = deq2.peek_front().unwrap();
                (acc + xs[best_idx] as i64).rem_euclid(1_000_003)
            } else {
                acc
            };
            (deq2, acc1)
        });
        total
    }

    fn pop_stack(stk: List, i: usize, h: i32, best: i64, heights: &[i32]) -> (List, i64) {
        match stk {
            Some(ref top) if heights[top.head] > h => {
                let top_h = heights[top.head] as i64;
                let rest = top.tail.clone();
                let width = match &rest {
                    None => i as i64,
                    Some(prev) => (i - prev.head - 1) as i64,
                };
                let area = top_h * width;
                pop_stack(rest, i, h, best.max(area), heights)
            }
            other => (other, best),
        }
    }

    fn largest_rect(heights: &[i32]) -> i64 {
        let n = heights.len();
        let (_, best) = (0..=n).fold((None, 0_i64), |(stk, best), i| {
            let h = if i < n { heights[i] } else { 0 };
            let (stk1, best1) = pop_stack(stk, i, h, best, heights);
            (cons(i, stk1), best1)
        });
        best
    }

    pub fn build_xs(n: usize) -> Vec<i32> {
        (0..n)
            .map(|i| 1 + ((i as i32) * 73 + 19).rem_euclid(1000))
            .collect()
    }

    pub fn run(xs: &[i32]) -> i64 {
        let s1 = sliding_window_max(64, xs);
        let s2 = largest_rect(xs);
        (s1 + s2).rem_euclid(1_000_003)
    }
}

pub fn Test_AlgoSlidingWindow5000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let xs = std::rc::Rc::new(test_algo_sliding_window_5000_ffi::build_xs(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(xs.len());
            test_algo_sliding_window_5000_ffi::run(&xs[..k])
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
