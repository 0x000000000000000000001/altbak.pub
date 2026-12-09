// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_perceus_nqueens_9 {
    use std::rc::Rc;

    enum List<T> {
        Nil,
        Cons(T, Rc<List<T>>),
    }

    fn safe(queen: i32, diag: i32, placed: &List<i32>) -> bool {
        match placed {
            List::Nil => true,
            List::Cons(q, qs) => {
                queen != *q
                    && queen != *q + diag
                    && queen != *q - diag
                    && safe(queen, diag + 1, qs)
            }
        }
    }

    fn append_safe(
        k: i32,
        soln: &Rc<List<i32>>,
        solns: Rc<List<Rc<List<i32>>>>,
    ) -> Rc<List<Rc<List<i32>>>> {
        if k <= 0 {
            solns
        } else if safe(k, 1, soln) {
            append_safe(
                k - 1,
                soln,
                Rc::new(List::Cons(Rc::new(List::Cons(k, soln.clone())), solns)),
            )
        } else {
            append_safe(k - 1, soln, solns)
        }
    }

    fn extend(
        n: i32,
        mut acc: Rc<List<Rc<List<i32>>>>,
        solns: &List<Rc<List<i32>>>,
    ) -> Rc<List<Rc<List<i32>>>> {
        let mut cur = solns;
        while let List::Cons(soln, rest) = cur {
            acc = append_safe(n, soln, acc);
            cur = rest;
        }
        acc
    }

    fn find_solutions(n: i32, k: i32) -> Rc<List<Rc<List<i32>>>> {
        if k <= 0 {
            Rc::new(List::Cons(Rc::new(List::Nil), Rc::new(List::Nil)))
        } else {
            let prev = find_solutions(n, k - 1);
            extend(n, Rc::new(List::Nil), &prev)
        }
    }

    fn count_list<T>(list: &List<T>) -> i64 {
        let mut acc = 0_i64;
        let mut cur = list;
        while let List::Cons(_, xs) = cur {
            acc += 1;
            cur = xs;
        }
        acc
    }

    pub fn run(count: i64) -> i64 {
        let n = count.max(0) as i32;
        let solns = find_solutions(n, n);
        count_list(&solns)
    }
}

pub fn Test_PerceusNQueens9FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_perceus_nqueens_9::run(count)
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
