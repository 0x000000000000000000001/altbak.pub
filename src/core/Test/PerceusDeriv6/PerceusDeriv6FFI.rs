// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_perceus_deriv_6 {
    use std::rc::Rc;

    const MOD: i64 = 1_000_003;

    enum Expr {
        Val(i64),
        Var(i64),
        Add(Rc<Expr>, Rc<Expr>),
        Mul(Rc<Expr>, Rc<Expr>),
        Pow(Rc<Expr>, Rc<Expr>),
        Ln(Rc<Expr>),
    }

    fn pown(a: i64, n: i64) -> i64 {
        fn go(a: i64, k: i64, acc: i64) -> i64 {
            if k <= 0 {
                acc
            } else {
                go(a, k - 1, (acc * a).rem_euclid(MOD))
            }
        }
        go(a, n, 1)
    }

    fn add_e(a: Rc<Expr>, b: Rc<Expr>) -> Rc<Expr> {
        match (a.as_ref(), b.as_ref()) {
            (Expr::Val(n), Expr::Val(m)) => Rc::new(Expr::Val((n + m).rem_euclid(MOD))),
            (Expr::Val(0), _) => b,
            (_, Expr::Val(0)) => a,
            (_, Expr::Val(_)) => add_e(b, a),
            (Expr::Val(n), Expr::Add(l, f)) => {
                if let Expr::Val(m) = l.as_ref() {
                    return add_e(Rc::new(Expr::Val((n + m).rem_euclid(MOD))), f.clone());
                }
                Rc::new(Expr::Add(a, b))
            }
            (_, Expr::Add(l, g)) => {
                if let Expr::Val(_) = l.as_ref() {
                    return add_e(l.clone(), add_e(a, g.clone()));
                }
                if let Expr::Add(f, g2) = a.as_ref() {
                    return add_e(f.clone(), add_e(g2.clone(), b));
                }
                Rc::new(Expr::Add(a, b))
            }
            (Expr::Add(f, g), _) => add_e(f.clone(), add_e(g.clone(), b)),
            _ => Rc::new(Expr::Add(a, b)),
        }
    }

    fn mul_e(a: Rc<Expr>, b: Rc<Expr>) -> Rc<Expr> {
        match (a.as_ref(), b.as_ref()) {
            (Expr::Val(n), Expr::Val(m)) => Rc::new(Expr::Val((n * m).rem_euclid(MOD))),
            (Expr::Val(0), _) | (_, Expr::Val(0)) => Rc::new(Expr::Val(0)),
            (Expr::Val(1), _) => b,
            (_, Expr::Val(1)) => a,
            (_, Expr::Val(_)) => mul_e(b, a),
            (Expr::Val(n), Expr::Mul(l, f)) => {
                if let Expr::Val(m) = l.as_ref() {
                    return mul_e(Rc::new(Expr::Val((n * m).rem_euclid(MOD))), f.clone());
                }
                Rc::new(Expr::Mul(a, b))
            }
            (_, Expr::Mul(l, g)) => {
                if let Expr::Val(_) = l.as_ref() {
                    return mul_e(l.clone(), mul_e(a, g.clone()));
                }
                if let Expr::Mul(f, g2) = a.as_ref() {
                    return mul_e(f.clone(), mul_e(g2.clone(), b));
                }
                Rc::new(Expr::Mul(a, b))
            }
            (Expr::Mul(f, g), _) => mul_e(f.clone(), mul_e(g.clone(), b)),
            _ => Rc::new(Expr::Mul(a, b)),
        }
    }

    fn pow_e(a: Rc<Expr>, b: Rc<Expr>) -> Rc<Expr> {
        match (a.as_ref(), b.as_ref()) {
            (Expr::Val(m), Expr::Val(n)) => Rc::new(Expr::Val(pown(*m, *n))),
            (_, Expr::Val(0)) => Rc::new(Expr::Val(1)),
            (_, Expr::Val(1)) => a,
            (Expr::Val(0), _) => Rc::new(Expr::Val(0)),
            _ => Rc::new(Expr::Pow(a, b)),
        }
    }

    fn ln_e(a: Rc<Expr>) -> Rc<Expr> {
        match a.as_ref() {
            Expr::Val(1) => Rc::new(Expr::Val(0)),
            _ => Rc::new(Expr::Ln(a)),
        }
    }

    fn deriv(x: i64, e: &Rc<Expr>) -> Rc<Expr> {
        match e.as_ref() {
            Expr::Val(_) => Rc::new(Expr::Val(0)),
            Expr::Var(y) => Rc::new(Expr::Val(if x == *y { 1 } else { 0 })),
            Expr::Add(f, g) => add_e(deriv(x, f), deriv(x, g)),
            Expr::Mul(f, g) => add_e(mul_e(f.clone(), deriv(x, g)), mul_e(g.clone(), deriv(x, f))),
            Expr::Pow(f, g) => mul_e(
                pow_e(f.clone(), g.clone()),
                add_e(
                    mul_e(
                        mul_e(g.clone(), deriv(x, f)),
                        pow_e(f.clone(), Rc::new(Expr::Val(-1))),
                    ),
                    mul_e(ln_e(f.clone()), deriv(x, g)),
                ),
            ),
            Expr::Ln(f) => mul_e(deriv(x, f), pow_e(f.clone(), Rc::new(Expr::Val(-1)))),
        }
    }

    fn count_nodes(e: &Expr) -> i64 {
        match e {
            Expr::Val(_) | Expr::Var(_) => 1,
            Expr::Add(f, g) | Expr::Mul(f, g) | Expr::Pow(f, g) => {
                1 + count_nodes(f) + count_nodes(g)
            }
            Expr::Ln(f) => 1 + count_nodes(f),
        }
    }

    fn nest(i: i64, e: Rc<Expr>, acc: i64) -> i64 {
        if i <= 0 {
            acc
        } else {
            let e_next = deriv(1, &e);
            let c = count_nodes(&e_next);
            nest(i - 1, e_next, (acc * 31 + c).rem_euclid(MOD))
        }
    }

    pub fn run(count: i64) -> i64 {
        let init = Rc::new(Expr::Pow(Rc::new(Expr::Var(1)), Rc::new(Expr::Var(1))));
        nest(count, init, 0)
    }
}

pub fn Test_PerceusDeriv6FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_perceus_deriv_6::run(count)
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
