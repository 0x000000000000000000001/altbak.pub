// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_dsl_expr_eval_500 {
    use std::cmp::Ordering;
    use std::rc::Rc;

    const MOD: i64 = 1_000_003;

    enum Expr {
        Lit(i64),
        Var(String),
        Add(Box<Expr>, Box<Expr>),
        Sub(Box<Expr>, Box<Expr>),
        Mul(Box<Expr>, Box<Expr>),
        Let(String, Box<Expr>, Box<Expr>),
        IfPos(Box<Expr>, Box<Expr>, Box<Expr>),
    }

    enum EnvMap {
        Empty,
        Node(String, i64, Rc<EnvMap>, Rc<EnvMap>),
    }

    fn env_lookup(env: &EnvMap, key: &str) -> Option<i64> {
        match env {
            EnvMap::Empty => None,
            EnvMap::Node(k, v, l, r) => match key.cmp(k.as_str()) {
                Ordering::Less => env_lookup(l, key),
                Ordering::Greater => env_lookup(r, key),
                Ordering::Equal => Some(*v),
            },
        }
    }

    fn env_insert(env: &Rc<EnvMap>, key: String, val: i64) -> Rc<EnvMap> {
        match env.as_ref() {
            EnvMap::Empty => Rc::new(EnvMap::Node(
                key,
                val,
                Rc::new(EnvMap::Empty),
                Rc::new(EnvMap::Empty),
            )),
            EnvMap::Node(k, v, l, r) => match key.cmp(k) {
                Ordering::Less => Rc::new(EnvMap::Node(
                    k.clone(),
                    *v,
                    env_insert(l, key, val),
                    r.clone(),
                )),
                Ordering::Greater => Rc::new(EnvMap::Node(
                    k.clone(),
                    *v,
                    l.clone(),
                    env_insert(r, key, val),
                )),
                Ordering::Equal => Rc::new(EnvMap::Node(key, val, l.clone(), r.clone())),
            },
        }
    }

    fn skip_ws(s: &[u8], i: usize) -> usize {
        if i < s.len() && s[i] == b' ' {
            skip_ws(s, i + 1)
        } else {
            i
        }
    }

    fn is_digit(c: u8) -> bool {
        (b'0'..=b'9').contains(&c)
    }

    fn is_alpha(c: u8) -> bool {
        (b'a'..=b'z').contains(&c)
    }

    fn parse_num(s: &[u8], i: usize, acc: i64) -> (i64, usize) {
        if i < s.len() && is_digit(s[i]) {
            parse_num(s, i + 1, acc * 10 + (s[i] - b'0') as i64)
        } else {
            (acc, i)
        }
    }

    fn parse_ident(s: &[u8], start: usize, i: usize) -> (String, usize) {
        if i < s.len() && (is_alpha(s[i]) || is_digit(s[i])) {
            parse_ident(s, start, i + 1)
        } else {
            (String::from_utf8_lossy(&s[start..i]).into_owned(), i)
        }
    }

    fn parse_expr(s: &[u8], i0: usize) -> (Expr, usize) {
        let i = skip_ws(s, i0);
        if i + 4 <= s.len() && &s[i..i + 4] == b"let " {
            let nstart = skip_ws(s, i + 4);
            let (name, i1) = parse_ident(s, nstart, nstart);
            let i_eq = skip_ws(s, i1);
            let (rhs, i2) = parse_expr(s, i_eq + 1);
            let i_in = skip_ws(s, i2);
            let (body, i3) = parse_expr(s, i_in + 3);
            (Expr::Let(name, Box::new(rhs), Box::new(body)), i3)
        } else if i + 3 <= s.len() && &s[i..i + 3] == b"if " {
            let (cond, i1) = parse_expr(s, i + 3);
            let i_q = skip_ws(s, i1);
            let (t_br, i2) = parse_expr(s, i_q + 1);
            let i_c = skip_ws(s, i2);
            let (f_br, i3) = parse_expr(s, i_c + 1);
            (
                Expr::IfPos(Box::new(cond), Box::new(t_br), Box::new(f_br)),
                i3,
            )
        } else {
            parse_add(s, i)
        }
    }

    fn parse_add(s: &[u8], i0: usize) -> (Expr, usize) {
        fn go(s: &[u8], acc: Expr, i: usize) -> (Expr, usize) {
            let j = skip_ws(s, i);
            if j < s.len() && s[j] == b'+' {
                let (rhs, k) = parse_mul(s, j + 1);
                go(s, Expr::Add(Box::new(acc), Box::new(rhs)), k)
            } else if j < s.len() && s[j] == b'-' {
                let (rhs, k) = parse_mul(s, j + 1);
                go(s, Expr::Sub(Box::new(acc), Box::new(rhs)), k)
            } else {
                (acc, j)
            }
        }
        let (lhs, i1) = parse_mul(s, i0);
        go(s, lhs, i1)
    }

    fn parse_mul(s: &[u8], i0: usize) -> (Expr, usize) {
        fn go(s: &[u8], acc: Expr, i: usize) -> (Expr, usize) {
            let j = skip_ws(s, i);
            if j < s.len() && s[j] == b'*' {
                let (rhs, k) = parse_atom(s, j + 1);
                go(s, Expr::Mul(Box::new(acc), Box::new(rhs)), k)
            } else {
                (acc, j)
            }
        }
        let (lhs, i1) = parse_atom(s, i0);
        go(s, lhs, i1)
    }

    fn parse_atom(s: &[u8], i0: usize) -> (Expr, usize) {
        let i = skip_ws(s, i0);
        if i >= s.len() {
            return (Expr::Lit(0), i);
        }
        let c = s[i];
        if c == b'(' {
            let (e, i1) = parse_expr(s, i + 1);
            let i2 = skip_ws(s, i1);
            (e, i2 + 1)
        } else if is_digit(c) {
            let (n, i1) = parse_num(s, i, 0);
            (Expr::Lit(n), i1)
        } else if is_alpha(c) {
            let (name, i1) = parse_ident(s, i, i);
            (Expr::Var(name), i1)
        } else {
            (Expr::Lit(0), i)
        }
    }

    fn eval(env: &Rc<EnvMap>, expr: &Expr) -> i64 {
        match expr {
            Expr::Lit(n) => *n,
            Expr::Var(name) => env_lookup(env, name).unwrap_or(0),
            Expr::Add(a, b) => (eval(env, a) + eval(env, b)).rem_euclid(MOD),
            Expr::Sub(a, b) => (eval(env, a) - eval(env, b) + MOD).rem_euclid(MOD),
            Expr::Mul(a, b) => (eval(env, a) * eval(env, b)).rem_euclid(MOD),
            Expr::Let(name, rhs, body) => {
                let v = eval(env, rhs);
                let next_env = env_insert(env, name.clone(), v);
                eval(&next_env, body)
            }
            Expr::IfPos(c, t, f) => {
                if eval(env, c) > 0 {
                    eval(env, t)
                } else {
                    eval(env, f)
                }
            }
        }
    }

    pub fn build_programs(n: usize) -> Vec<String> {
        (0..n)
            .map(|i| {
                let ii = i as i32;
                let a = (ii * 7 + 3).rem_euclid(41) + 1;
                let b = (ii * 11 + 5).rem_euclid(29) + 1;
                let c = (ii * 13 + 2).rem_euclid(19) + 1;
                format!(
                    "let x = {} * {} + {} in let y = x - {} * 3 in if y ? (x + y) * {} : x * 2 + {}",
                    a, b, c, b, c, a
                )
            })
            .collect()
    }

    pub fn run(progs: &[String], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(progs.len());
        let empty = Rc::new(EnvMap::Empty);
        progs[..k].iter().fold(0_i64, |acc, src| {
            let (expr, _) = parse_expr(src.as_bytes(), 0);
            (acc * 31 + eval(&empty, &expr)).rem_euclid(MOD)
        })
    }
}

pub fn Test_DslExprEval500FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let progs = std::rc::Rc::new(ffi_impl_dsl_expr_eval_500::build_programs(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_dsl_expr_eval_500::run(&progs, count)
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
