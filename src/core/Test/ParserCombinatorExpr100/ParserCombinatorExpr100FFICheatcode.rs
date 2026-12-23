// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_parser_combinator_expr {
    struct Parser<'a> {
        s: &'a [u8],
        pos: usize,
    }

    impl<'a> Parser<'a> {
        fn atom(&mut self) -> i64 {
            if self.pos < self.s.len() && self.s[self.pos] == b'(' {
                self.pos += 1;
                let v = self.expr();
                self.pos += 1;
                return v;
            }
            let mut v = 0_i64;
            while self.pos < self.s.len() && self.s[self.pos].is_ascii_digit() {
                v = v * 10 + (self.s[self.pos] - b'0') as i64;
                self.pos += 1;
            }
            v
        }

        fn term(&mut self) -> i64 {
            let mut v = self.atom();
            while self.pos < self.s.len() && self.s[self.pos] == b'*' {
                self.pos += 1;
                v *= self.atom();
            }
            v
        }

        fn expr(&mut self) -> i64 {
            let mut v = self.term();
            while self.pos < self.s.len() {
                if self.s[self.pos] == b'+' {
                    self.pos += 1;
                    v += self.term();
                } else if self.s[self.pos] == b'-' {
                    self.pos += 1;
                    v -= self.term();
                } else {
                    break;
                }
            }
            v
        }
    }

    pub(super) fn build_exprs(size: usize) -> Vec<String> {
        let mut exprs = Vec::with_capacity(size);
        for i in 0..size {
            let ii = i as i64;
            let a = (ii * 7 + 3) % 40 + 1;
            let b = (ii * 11 + 5) % 30 + 1;
            let c = (ii * 13 + 2) % 15 + 1;
            let d = (ii * 5 + 1) % 12 + 1;
            exprs.push(format!("({a}+{b})*{c}-({d}*{}+{a})+({b}+{d})*3", c + 1));
        }
        exprs
    }

    pub(super) fn run(exprs: &[String], count: usize) -> i64 {
        let k = count.min(exprs.len());
        let mut acc = 0_i64;
        for i in 0..k {
            let mut p = Parser {
                s: exprs[i].as_bytes(),
                pos: 0,
            };
            acc = (acc + p.expr()).rem_euclid(1_000_003);
        }
        acc
    }
}

pub fn Test_ParserCombinatorExpr100FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let exprs = std::rc::Rc::new(imp_parser_combinator_expr::build_exprs(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_parser_combinator_expr::run(&exprs, count.max(0) as usize)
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
