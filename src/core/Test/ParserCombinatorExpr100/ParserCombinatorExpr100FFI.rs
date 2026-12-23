// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_parser_combinator_expr {
    enum Expr {
        Lit(i64),
        Add(Box<Expr>, Box<Expr>),
        Sub(Box<Expr>, Box<Expr>),
        Mul(Box<Expr>, Box<Expr>),
    }

    fn eval(e: &Expr) -> i64 {
        match e {
            Expr::Lit(v) => *v,
            Expr::Add(l, r) => eval(l) + eval(r),
            Expr::Sub(l, r) => eval(l) - eval(r),
            Expr::Mul(l, r) => eval(l) * eval(r),
        }
    }

    fn atom(s: &[u8], i: usize) -> Option<(Expr, usize)> {
        if i < s.len() && s[i] == b'(' {
            let (e, j) = expr_p(s, i + 1)?;
            if j < s.len() && s[j] == b')' {
                return Some((e, j + 1));
            }
            return None;
        }
        let mut j = i;
        let mut v = 0_i64;
        while j < s.len() && s[j].is_ascii_digit() {
            v = v * 10 + (s[j] - b'0') as i64;
            j += 1;
        }
        if j == i {
            None
        } else {
            Some((Expr::Lit(v), j))
        }
    }

    fn term(s: &[u8], i: usize) -> Option<(Expr, usize)> {
        let (mut lhs, mut j) = atom(s, i)?;
        while j < s.len() && s[j] == b'*' {
            match atom(s, j + 1) {
                Some((rhs, k)) => {
                    lhs = Expr::Mul(Box::new(lhs), Box::new(rhs));
                    j = k;
                }
                None => break,
            }
        }
        Some((lhs, j))
    }

    fn expr_p(s: &[u8], i: usize) -> Option<(Expr, usize)> {
        let (mut lhs, mut j) = term(s, i)?;
        while j < s.len() && (s[j] == b'+' || s[j] == b'-') {
            let is_sub = s[j] == b'-';
            match term(s, j + 1) {
                Some((rhs, k)) => {
                    lhs = if is_sub {
                        Expr::Sub(Box::new(lhs), Box::new(rhs))
                    } else {
                        Expr::Add(Box::new(lhs), Box::new(rhs))
                    };
                    j = k;
                }
                None => break,
            }
        }
        Some((lhs, j))
    }

    pub(super) fn build_exprs(size: usize) -> Vec<String> {
        (0..size)
            .map(|i| {
                let ii = i as i64;
                let a = (ii * 7 + 3) % 40 + 1;
                let b = (ii * 11 + 5) % 30 + 1;
                let c = (ii * 13 + 2) % 15 + 1;
                let d = (ii * 5 + 1) % 12 + 1;
                format!("({a}+{b})*{c}-({d}*{}+{a})+({b}+{d})*3", c + 1)
            })
            .collect()
    }

    pub(super) fn run(exprs: &[String], count: usize) -> i64 {
        let k = count.min(exprs.len());
        exprs[..k].iter().fold(0_i64, |acc, s| {
            match expr_p(s.as_bytes(), 0) {
                Some((e, _)) => (acc + eval(&e)).rem_euclid(1_000_003),
                None => acc - 1,
            }
        })
    }
}

pub fn Test_ParserCombinatorExpr100FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let exprs = std::rc::Rc::new(ffi_parser_combinator_expr::build_exprs(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_parser_combinator_expr::run(&exprs, count.max(0) as usize)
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
