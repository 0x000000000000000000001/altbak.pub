// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_dsl_expr_eval_500_cheat {
    const MOD: i64 = 1_000_003;

    pub fn build_programs(n: usize) -> Vec<Vec<u8>> {
        let mut out = Vec::with_capacity(n);
        for i in 0..n {
            let ii = i as i32;
            let a = (ii * 7 + 3) % 41 + 1;
            let b = (ii * 11 + 5) % 29 + 1;
            let c = (ii * 13 + 2) % 19 + 1;
            out.push(
                format!(
                    "let x = {} * {} + {} in let y = x - {} * 3 in if y ? (x + y) * {} : x * 2 + {}",
                    a, b, c, b, c, a
                )
                .into_bytes(),
            );
        }
        out
    }

    struct ExprParser<'a> {
        s: &'a [u8],
        pos: usize,
        env_k: [&'a [u8]; 8],
        env_v: [i32; 8],
        nenv: usize,
    }

    impl<'a> ExprParser<'a> {
        #[inline(always)]
        fn ws(&mut self) {
            while self.pos < self.s.len() && self.s[self.pos] == b' ' {
                self.pos += 1;
            }
        }

        fn atom(&mut self) -> i32 {
            self.ws();
            if self.pos >= self.s.len() {
                return 0;
            }
            let c = self.s[self.pos];
            if c == b'(' {
                self.pos += 1;
                let v = self.expr();
                self.ws();
                if self.pos < self.s.len() {
                    self.pos += 1;
                }
                return v;
            }
            if c.is_ascii_digit() {
                let mut v = 0_i32;
                while self.pos < self.s.len() && self.s[self.pos].is_ascii_digit() {
                    v = v * 10 + (self.s[self.pos] - b'0') as i32;
                    self.pos += 1;
                }
                return v;
            }
            let start = self.pos;
            while self.pos < self.s.len()
                && (self.s[self.pos].is_ascii_lowercase() || self.s[self.pos].is_ascii_digit())
            {
                self.pos += 1;
            }
            let nm = &self.s[start..self.pos];
            for i in (0..self.nenv).rev() {
                if self.env_k[i] == nm {
                    return self.env_v[i];
                }
            }
            0
        }

        fn mul(&mut self) -> i32 {
            let mut lhs = self.atom();
            loop {
                self.ws();
                if self.pos < self.s.len() && self.s[self.pos] == b'*' {
                    self.pos += 1;
                    let rhs = self.atom();
                    lhs = ((lhs as i64 * rhs as i64) % MOD) as i32;
                } else {
                    break;
                }
            }
            lhs
        }

        fn add(&mut self) -> i32 {
            let mut lhs = self.mul();
            loop {
                self.ws();
                if self.pos < self.s.len() && self.s[self.pos] == b'+' {
                    self.pos += 1;
                    let rhs = self.mul();
                    lhs = ((lhs as i64 + rhs as i64) % MOD) as i32;
                } else if self.pos < self.s.len() && self.s[self.pos] == b'-' {
                    self.pos += 1;
                    let rhs = self.mul();
                    lhs = ((lhs as i64 - rhs as i64 + MOD).rem_euclid(MOD)) as i32;
                } else {
                    break;
                }
            }
            lhs
        }

        fn expr(&mut self) -> i32 {
            self.ws();
            if self.pos + 4 <= self.s.len() && &self.s[self.pos..self.pos + 4] == b"let " {
                self.pos += 4;
                self.ws();
                let start = self.pos;
                while self.pos < self.s.len()
                    && (self.s[self.pos].is_ascii_lowercase()
                        || self.s[self.pos].is_ascii_digit())
                {
                    self.pos += 1;
                }
                let nm = &self.s[start..self.pos];
                self.ws();
                self.pos += 1; // '='
                let rhs = self.expr();
                self.ws();
                self.pos += 3; // "in "
                let saved = self.nenv;
                self.env_k[self.nenv] = nm;
                self.env_v[self.nenv] = rhs;
                self.nenv += 1;
                let body = self.expr();
                self.nenv = saved;
                return body;
            }
            if self.pos + 3 <= self.s.len() && &self.s[self.pos..self.pos + 3] == b"if " {
                self.pos += 3;
                let cond = self.expr();
                self.ws();
                self.pos += 1; // '?'
                let tbr = self.expr();
                self.ws();
                self.pos += 1; // ':'
                let fbr = self.expr();
                return if cond > 0 { tbr } else { fbr };
            }
            self.add()
        }
    }

    pub fn run(progs: &[Vec<u8>], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(progs.len());
        let mut total = 0_i64;
        for src in &progs[..k] {
            let mut p = ExprParser {
                s: src,
                pos: 0,
                env_k: [b""; 8],
                env_v: [0; 8],
                nenv: 0,
            };
            total = (total * 31 + p.expr() as i64) % MOD;
        }
        total
    }
}

pub fn Test_DslExprEval500FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let progs = std::rc::Rc::new(ffi_impl_dsl_expr_eval_500_cheat::build_programs(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_dsl_expr_eval_500_cheat::run(&progs, count)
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
