// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

enum AstExpr {
    Lit(i64),
    Var(i64),
    Neg(Box<AstExpr>),
    Add(Box<AstExpr>, Box<AstExpr>),
    Mul(Box<AstExpr>, Box<AstExpr>),
    If(Box<AstExpr>, Box<AstExpr>, Box<AstExpr>),
}

fn ast_build(n: i64, seed: i64) -> AstExpr {
    if n <= 1 {
        if seed % 3 == 0 {
            return AstExpr::Var(seed % 31);
        }
        return AstExpr::Lit(seed % 7);
    }
    if n == 2 {
        return AstExpr::Neg(Box::new(ast_build(1, (seed + 1) % 100003)));
    }
    match seed % 4 {
        0 => {
            let l = (n - 1) / 2;
            AstExpr::Add(
                Box::new(ast_build(l, (seed * 3 + 1) % 100003)),
                Box::new(ast_build(n - 1 - l, (seed * 5 + 2) % 100003)),
            )
        }
        1 => {
            let l = (n - 1) / 2;
            AstExpr::Mul(
                Box::new(ast_build(l, (seed * 7 + 3) % 100003)),
                Box::new(ast_build(n - 1 - l, (seed * 11 + 4) % 100003)),
            )
        }
        2 => AstExpr::Neg(Box::new(ast_build(n - 1, (seed + 13) % 100003))),
        _ => {
            let a = (n - 1) / 3;
            let b = (n - 1 - a) / 2;
            AstExpr::If(
                Box::new(ast_build(a, (seed + 1) % 100003)),
                Box::new(ast_build(b, (seed + 2) % 100003)),
                Box::new(ast_build(n - 1 - a - b, (seed + 3) % 100003)),
            )
        }
    }
}

fn ast_rewrite(e: &AstExpr) -> AstExpr {
    match e {
        AstExpr::Lit(v) => AstExpr::Lit(*v),
        AstExpr::Var(v) => AstExpr::Var(v + 1),
        AstExpr::Neg(inner) => match ast_rewrite(inner) {
            AstExpr::Neg(sub) => *sub,
            AstExpr::Lit(v) => AstExpr::Lit((10007 - v) % 10007),
            other => AstExpr::Neg(Box::new(other)),
        },
        AstExpr::Add(l, r) => match (ast_rewrite(l), ast_rewrite(r)) {
            (AstExpr::Lit(lv), AstExpr::Lit(rv)) => AstExpr::Lit((lv + rv) % 10007),
            (lv, AstExpr::Lit(0)) => lv,
            (AstExpr::Lit(0), rv) => rv,
            (lv, rv) => AstExpr::Add(Box::new(lv), Box::new(rv)),
        },
        AstExpr::Mul(l, r) => match (ast_rewrite(l), ast_rewrite(r)) {
            (AstExpr::Lit(lv), AstExpr::Lit(rv)) => AstExpr::Lit((lv * rv) % 10007),
            (_, AstExpr::Lit(0)) | (AstExpr::Lit(0), _) => AstExpr::Lit(0),
            (lv, AstExpr::Lit(1)) => lv,
            (AstExpr::Lit(1), rv) => rv,
            (lv, rv) => AstExpr::Mul(Box::new(lv), Box::new(rv)),
        },
        AstExpr::If(c, t, f) => match ast_rewrite(c) {
            AstExpr::Lit(0) => ast_rewrite(f),
            AstExpr::Lit(_) => ast_rewrite(t),
            other => AstExpr::If(
                Box::new(other),
                Box::new(ast_rewrite(t)),
                Box::new(ast_rewrite(f)),
            ),
        },
    }
}

fn ast_hash(e: &AstExpr) -> i64 {
    match e {
        AstExpr::Lit(v) => (v * 3 + 1) % 1000003,
        AstExpr::Var(v) => (v * 5 + 2) % 1000003,
        AstExpr::Neg(inner) => (ast_hash(inner) * 7 + 3) % 1000003,
        AstExpr::Add(l, r) => (ast_hash(l) * 11 + ast_hash(r) * 13 + 5) % 1000003,
        AstExpr::Mul(l, r) => (ast_hash(l) * 17 + ast_hash(r) * 19 + 7) % 1000003,
        AstExpr::If(c, t, f) => {
            (ast_hash(c) * 23 + ast_hash(t) * 29 + ast_hash(f) * 31 + 11) % 1000003
        }
    }
}

pub fn Test_AstRewrite10000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let ast = std::rc::Rc::new(ast_build(n, 17));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            ast_hash(&ast_rewrite(&ast))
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
