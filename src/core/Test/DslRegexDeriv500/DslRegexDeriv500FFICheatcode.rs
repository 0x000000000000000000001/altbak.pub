// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_dsl_regex_deriv_500_cheat {
    const MOD: i64 = 1_000_003;
    const RX_EMPTY: u8 = 0;
    const RX_EPS: u8 = 1;
    const RX_LIT: u8 = 2;
    const RX_ALT: u8 = 3;
    const RX_SEQ: u8 = 4;
    const RX_STAR: u8 = 5;
    const NONE: u32 = u32::MAX;

    #[derive(Clone, Copy)]
    struct Rx {
        tag: u8,
        ch: u8,
        a: u32,
        b: u32,
    }

    struct Pool {
        nodes: Vec<Rx>,
    }

    impl Pool {
        #[inline(always)]
        fn mk(&mut self, tag: u8, ch: u8, a: u32, b: u32) -> u32 {
            let id = self.nodes.len() as u32;
            self.nodes.push(Rx { tag, ch, a, b });
            id
        }

        fn eq(&self, x: u32, y: u32) -> bool {
            if x == y {
                return true;
            }
            let nx = self.nodes[x as usize];
            let ny = self.nodes[y as usize];
            if nx.tag != ny.tag {
                return false;
            }
            match nx.tag {
                RX_EMPTY | RX_EPS => true,
                RX_LIT => nx.ch == ny.ch,
                RX_STAR => self.eq(nx.a, ny.a),
                _ => self.eq(nx.a, ny.a) && self.eq(nx.b, ny.b),
            }
        }

        fn nullable(&self, r: u32) -> bool {
            let nr = self.nodes[r as usize];
            match nr.tag {
                RX_EMPTY | RX_LIT => false,
                RX_EPS | RX_STAR => true,
                RX_ALT => self.nullable(nr.a) || self.nullable(nr.b),
                _ => self.nullable(nr.a) && self.nullable(nr.b),
            }
        }

        fn alt(&mut self, a: u32, b: u32) -> u32 {
            if self.nodes[a as usize].tag == RX_EMPTY {
                return b;
            }
            if self.nodes[b as usize].tag == RX_EMPTY {
                return a;
            }
            if self.eq(a, b) {
                a
            } else {
                self.mk(RX_ALT, 0, a, b)
            }
        }

        fn seq(&mut self, a: u32, b: u32) -> u32 {
            let ta = self.nodes[a as usize].tag;
            let tb = self.nodes[b as usize].tag;
            if ta == RX_EMPTY || tb == RX_EMPTY {
                return self.mk(RX_EMPTY, 0, NONE, NONE);
            }
            if ta == RX_EPS {
                return b;
            }
            if tb == RX_EPS {
                return a;
            }
            self.mk(RX_SEQ, 0, a, b)
        }

        fn deriv(&mut self, c: u8, r: u32) -> u32 {
            let nr = self.nodes[r as usize];
            match nr.tag {
                RX_EMPTY | RX_EPS => self.mk(RX_EMPTY, 0, NONE, NONE),
                RX_LIT => {
                    if nr.ch == c {
                        self.mk(RX_EPS, 0, NONE, NONE)
                    } else {
                        self.mk(RX_EMPTY, 0, NONE, NONE)
                    }
                }
                RX_ALT => {
                    let da = self.deriv(c, nr.a);
                    let db = self.deriv(c, nr.b);
                    self.alt(da, db)
                }
                RX_SEQ => {
                    let da = self.deriv(c, nr.a);
                    let s = self.seq(da, nr.b);
                    if self.nullable(nr.a) {
                        let db = self.deriv(c, nr.b);
                        self.alt(s, db)
                    } else {
                        s
                    }
                }
                _ => {
                    let da = self.deriv(c, nr.a);
                    self.seq(da, r)
                }
            }
        }
    }

    pub fn build_samples(n: usize) -> Vec<Vec<u8>> {
        let bodies = [
            "aababbaaba",
            "bbbaabaaab",
            "abababbbaa",
            "aaaaaaaaab",
            "bababababb",
        ];
        let mut out = Vec::with_capacity(n);
        for i in 0..n {
            let body = bodies[i % 5];
            let s = if i % 2 == 0 {
                format!("{}ab", body)
            } else {
                format!("ba{}", body)
            };
            out.push(s.into_bytes());
        }
        out
    }

    pub fn run(samples: &[Vec<u8>], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(samples.len());
        let mut pool = Pool {
            nodes: Vec::with_capacity(4096),
        };
        let mut acc = 0_i64;
        for sample in &samples[..k] {
            pool.nodes.clear();
            let la = pool.mk(RX_LIT, b'a', NONE, NONE);
            let lb = pool.mk(RX_LIT, b'b', NONE, NONE);
            let alt_ab = pool.mk(RX_ALT, 0, la, lb);
            let ab = pool.mk(RX_STAR, 0, alt_ab, NONE);
            let lb2 = pool.mk(RX_LIT, b'b', NONE, NONE);
            let s3 = pool.mk(RX_SEQ, 0, lb2, ab);
            let lb1 = pool.mk(RX_LIT, b'b', NONE, NONE);
            let s2 = pool.mk(RX_SEQ, 0, lb1, s3);
            let la1 = pool.mk(RX_LIT, b'a', NONE, NONE);
            let s1 = pool.mk(RX_SEQ, 0, la1, s2);
            let mut cur = pool.mk(RX_SEQ, 0, ab, s1);
            for &ch in sample {
                if pool.nodes[cur as usize].tag == RX_EMPTY {
                    break;
                }
                cur = pool.deriv(ch, cur);
            }
            let ok = pool.nodes[cur as usize].tag != RX_EMPTY && pool.nullable(cur);
            acc = (acc * 3 + if ok { 1 } else { 0 }) % MOD;
        }
        acc
    }
}

pub fn Test_DslRegexDeriv500FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let samples = std::rc::Rc::new(ffi_impl_dsl_regex_deriv_500_cheat::build_samples(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_dsl_regex_deriv_500_cheat::run(&samples, count)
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
