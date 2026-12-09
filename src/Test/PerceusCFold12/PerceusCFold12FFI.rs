// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_perceus_cfold_12 {
    use std::rc::Rc;

    const MOD: i64 = 1_000_003;

    #[allow(dead_code)]
    enum Expr {
        Var(i64),
        Val(i64),
        Add(Rc<Expr>, Rc<Expr>),
        Mul(Rc<Expr>, Rc<Expr>),
    }

    fn mk_expr(n: i64, v: i64) -> Rc<Expr> {
        if n <= 0 {
            if v == 0 {
                Rc::new(Expr::Var(1))
            } else {
                Rc::new(Expr::Val(v))
            }
        } else {
            Rc::new(Expr::Add(
                mk_expr(n - 1, v + 1),
                mk_expr(n - 1, (v - 1).max(0)),
            ))
        }
    }

    fn append_add(e1: Rc<Expr>, e2: Rc<Expr>) -> Rc<Expr> {
        match e1.as_ref() {
            Expr::Add(a, b) => Rc::new(Expr::Add(a.clone(), append_add(b.clone(), e2))),
            _ => Rc::new(Expr::Add(e1, e2)),
        }
    }

    fn append_mul(e1: Rc<Expr>, e2: Rc<Expr>) -> Rc<Expr> {
        match e1.as_ref() {
            Expr::Mul(a, b) => Rc::new(Expr::Mul(a.clone(), append_mul(b.clone(), e2))),
            _ => Rc::new(Expr::Mul(e1, e2)),
        }
    }

    fn reassoc(e: &Rc<Expr>) -> Rc<Expr> {
        match e.as_ref() {
            Expr::Add(e1, e2) => append_add(reassoc(e1), reassoc(e2)),
            Expr::Mul(e1, e2) => append_mul(reassoc(e1), reassoc(e2)),
            _ => e.clone(),
        }
    }

    fn const_folding(e: &Rc<Expr>) -> Rc<Expr> {
        match e.as_ref() {
            Expr::Add(e1, e2) => {
                let a = const_folding(e1);
                let b = const_folding(e2);
                match (a.as_ref(), b.as_ref()) {
                    (Expr::Val(va), Expr::Val(vb)) => {
                        Rc::new(Expr::Val((va + vb).rem_euclid(MOD)))
                    }
                    (Expr::Val(va), Expr::Add(bl, br)) => {
                        if let Expr::Val(vb) = br.as_ref() {
                            return Rc::new(Expr::Add(
                                Rc::new(Expr::Val((va + vb).rem_euclid(MOD))),
                                bl.clone(),
                            ));
                        }
                        if let Expr::Val(vb) = bl.as_ref() {
                            return Rc::new(Expr::Add(
                                Rc::new(Expr::Val((va + vb).rem_euclid(MOD))),
                                br.clone(),
                            ));
                        }
                        Rc::new(Expr::Add(a, b))
                    }
                    _ => Rc::new(Expr::Add(a, b)),
                }
            }
            Expr::Mul(e1, e2) => {
                let a = const_folding(e1);
                let b = const_folding(e2);
                match (a.as_ref(), b.as_ref()) {
                    (Expr::Val(va), Expr::Val(vb)) => {
                        Rc::new(Expr::Val((va * vb).rem_euclid(MOD)))
                    }
                    (Expr::Val(va), Expr::Mul(bl, br)) => {
                        if let Expr::Val(vb) = br.as_ref() {
                            return Rc::new(Expr::Mul(
                                Rc::new(Expr::Val((va * vb).rem_euclid(MOD))),
                                bl.clone(),
                            ));
                        }
                        if let Expr::Val(vb) = bl.as_ref() {
                            return Rc::new(Expr::Mul(
                                Rc::new(Expr::Val((va * vb).rem_euclid(MOD))),
                                br.clone(),
                            ));
                        }
                        Rc::new(Expr::Mul(a, b))
                    }
                    _ => Rc::new(Expr::Mul(a, b)),
                }
            }
            _ => e.clone(),
        }
    }

    fn eval(e: &Expr) -> i64 {
        match e {
            Expr::Var(_) => 0,
            Expr::Val(v) => *v,
            Expr::Add(l, r) => (eval(l) + eval(r)).rem_euclid(MOD),
            Expr::Mul(l, r) => (eval(l) * eval(r)).rem_euclid(MOD),
        }
    }

    pub fn run(count: i64) -> i64 {
        let e = mk_expr(count.max(0), 1);
        let v1 = eval(&e);
        let folded = const_folding(&reassoc(&e));
        let v2 = eval(&folded);
        (v1 * 3 + v2).rem_euclid(MOD)
    }
}

pub fn Test_PerceusCFold12FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_perceus_cfold_12::run(count)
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
