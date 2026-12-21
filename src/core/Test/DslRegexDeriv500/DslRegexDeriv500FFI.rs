// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_dsl_regex_deriv_500 {
    use std::rc::Rc;

    const MOD: i64 = 1_000_003;

    #[derive(PartialEq, Eq)]
    pub enum Regex {
        Empty,
        Eps,
        Lit(u8),
        Alt(Rc<Regex>, Rc<Regex>),
        Seq(Rc<Regex>, Rc<Regex>),
        Star(Rc<Regex>),
    }

    fn nullable(r: &Regex) -> bool {
        match r {
            Regex::Empty | Regex::Lit(_) => false,
            Regex::Eps | Regex::Star(_) => true,
            Regex::Alt(a, b) => nullable(a) || nullable(b),
            Regex::Seq(a, b) => nullable(a) && nullable(b),
        }
    }

    fn mk_alt(a: Rc<Regex>, b: Rc<Regex>) -> Rc<Regex> {
        match (a.as_ref(), b.as_ref()) {
            (Regex::Empty, _) => b,
            (_, Regex::Empty) => a,
            _ => {
                if a == b {
                    a
                } else {
                    Rc::new(Regex::Alt(a, b))
                }
            }
        }
    }

    fn mk_seq(a: Rc<Regex>, b: Rc<Regex>) -> Rc<Regex> {
        match (a.as_ref(), b.as_ref()) {
            (Regex::Empty, _) | (_, Regex::Empty) => Rc::new(Regex::Empty),
            (Regex::Eps, _) => b,
            (_, Regex::Eps) => a,
            _ => Rc::new(Regex::Seq(a, b)),
        }
    }

    fn deriv(c: u8, r: &Rc<Regex>) -> Rc<Regex> {
        match r.as_ref() {
            Regex::Empty | Regex::Eps => Rc::new(Regex::Empty),
            Regex::Lit(ch) => {
                if *ch == c {
                    Rc::new(Regex::Eps)
                } else {
                    Rc::new(Regex::Empty)
                }
            }
            Regex::Alt(a, b) => mk_alt(deriv(c, a), deriv(c, b)),
            Regex::Seq(a, b) => {
                let da = mk_seq(deriv(c, a), b.clone());
                if nullable(a) {
                    mk_alt(da, deriv(c, b))
                } else {
                    da
                }
            }
            Regex::Star(a) => mk_seq(deriv(c, a), r.clone()),
        }
    }

    fn matches(pattern: &Rc<Regex>, s: &[u8]) -> bool {
        fn go(r: Rc<Regex>, s: &[u8], i: usize) -> bool {
            if matches!(r.as_ref(), Regex::Empty) {
                false
            } else if i >= s.len() {
                nullable(&r)
            } else {
                go(deriv(s[i], &r), s, i + 1)
            }
        }
        go(pattern.clone(), s, 0)
    }

    pub fn build_pattern() -> Rc<Regex> {
        let ab = Rc::new(Regex::Star(Rc::new(Regex::Alt(
            Rc::new(Regex::Lit(b'a')),
            Rc::new(Regex::Lit(b'b')),
        ))));
        Rc::new(Regex::Seq(
            ab.clone(),
            Rc::new(Regex::Seq(
                Rc::new(Regex::Lit(b'a')),
                Rc::new(Regex::Seq(
                    Rc::new(Regex::Lit(b'b')),
                    Rc::new(Regex::Seq(Rc::new(Regex::Lit(b'b')), ab)),
                )),
            )),
        ))
    }

    pub fn build_samples(n: usize) -> Vec<String> {
        let bodies = [
            "aababbaaba",
            "bbbaabaaab",
            "abababbbaa",
            "aaaaaaaaab",
            "bababababb",
        ];
        (0..n)
            .map(|i| {
                let body = bodies[i % 5];
                if i % 2 == 0 {
                    format!("{}ab", body)
                } else {
                    format!("ba{}", body)
                }
            })
            .collect()
    }

    pub fn run(pattern: &Rc<Regex>, samples: &[String], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(samples.len());
        samples[..k].iter().fold(0_i64, |acc, s| {
            let next = if matches(pattern, s.as_bytes()) {
                acc * 3 + 1
            } else {
                acc * 3
            };
            next.rem_euclid(MOD)
        })
    }
}

pub fn Test_DslRegexDeriv500FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let pattern = ffi_impl_dsl_regex_deriv_500::build_pattern();
        let samples = std::rc::Rc::new(ffi_impl_dsl_regex_deriv_500::build_samples(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_dsl_regex_deriv_500::run(&pattern, &samples, count)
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
