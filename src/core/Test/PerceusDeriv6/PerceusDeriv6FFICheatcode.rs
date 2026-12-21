// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_perceus_deriv_6_cheat {
    const MOD: i64 = 1_000_003;
    const DE_VAL: u8 = 0;
    const DE_VAR: u8 = 1;
    const DE_ADD: u8 = 2;
    const DE_MUL: u8 = 3;
    const DE_POW: u8 = 4;
    const DE_LN: u8 = 5;
    const NONE: u32 = u32::MAX;

    #[derive(Clone, Copy)]
    struct DExpr {
        tag: u8,
        val: i32,
        a: u32,
        b: u32,
    }

    struct Pool {
        nodes: Vec<DExpr>,
    }

    impl Pool {
        #[inline(always)]
        fn mk(&mut self, tag: u8, val: i32, a: u32, b: u32) -> u32 {
            let id = self.nodes.len() as u32;
            self.nodes.push(DExpr { tag, val, a, b });
            id
        }

        #[inline(always)]
        fn ps_mod(a: i64) -> i32 {
            a.rem_euclid(MOD) as i32
        }

        fn pown(a: i32, mut n: i32) -> i32 {
            let mut acc: i64 = 1;
            let base = a as i64;
            while n > 0 {
                n -= 1;
                acc = (acc * base).rem_euclid(MOD);
            }
            acc as i32
        }

        fn add(&mut self, a: u32, b: u32) -> u32 {
            let na = self.nodes[a as usize];
            let nb = self.nodes[b as usize];
            if na.tag == DE_VAL && nb.tag == DE_VAL {
                return self.mk(DE_VAL, Self::ps_mod(na.val as i64 + nb.val as i64), NONE, NONE);
            }
            if na.tag == DE_VAL && na.val == 0 {
                return b;
            }
            if nb.tag == DE_VAL && nb.val == 0 {
                return a;
            }
            if nb.tag == DE_VAL {
                return self.add(b, a);
            }
            if na.tag == DE_VAL && nb.tag == DE_ADD {
                let nba = self.nodes[nb.a as usize];
                if nba.tag == DE_VAL {
                    let s = self.mk(
                        DE_VAL,
                        Self::ps_mod(na.val as i64 + nba.val as i64),
                        NONE,
                        NONE,
                    );
                    return self.add(s, nb.b);
                }
            }
            if nb.tag == DE_ADD && self.nodes[nb.a as usize].tag == DE_VAL {
                let inner = self.add(a, nb.b);
                return self.add(nb.a, inner);
            }
            if na.tag == DE_ADD {
                let inner = self.add(na.b, b);
                return self.add(na.a, inner);
            }
            self.mk(DE_ADD, 0, a, b)
        }

        fn mul(&mut self, a: u32, b: u32) -> u32 {
            let na = self.nodes[a as usize];
            let nb = self.nodes[b as usize];
            if na.tag == DE_VAL && nb.tag == DE_VAL {
                return self.mk(DE_VAL, Self::ps_mod(na.val as i64 * nb.val as i64), NONE, NONE);
            }
            if (na.tag == DE_VAL && na.val == 0) || (nb.tag == DE_VAL && nb.val == 0) {
                return self.mk(DE_VAL, 0, NONE, NONE);
            }
            if na.tag == DE_VAL && na.val == 1 {
                return b;
            }
            if nb.tag == DE_VAL && nb.val == 1 {
                return a;
            }
            if nb.tag == DE_VAL {
                return self.mul(b, a);
            }
            if na.tag == DE_VAL && nb.tag == DE_MUL {
                let nba = self.nodes[nb.a as usize];
                if nba.tag == DE_VAL {
                    let p = self.mk(
                        DE_VAL,
                        Self::ps_mod(na.val as i64 * nba.val as i64),
                        NONE,
                        NONE,
                    );
                    return self.mul(p, nb.b);
                }
            }
            if nb.tag == DE_MUL && self.nodes[nb.a as usize].tag == DE_VAL {
                let inner = self.mul(a, nb.b);
                return self.mul(nb.a, inner);
            }
            if na.tag == DE_MUL {
                let inner = self.mul(na.b, b);
                return self.mul(na.a, inner);
            }
            self.mk(DE_MUL, 0, a, b)
        }

        fn pow(&mut self, a: u32, b: u32) -> u32 {
            let na = self.nodes[a as usize];
            let nb = self.nodes[b as usize];
            if na.tag == DE_VAL && nb.tag == DE_VAL {
                return self.mk(DE_VAL, Self::pown(na.val, nb.val), NONE, NONE);
            }
            if nb.tag == DE_VAL && nb.val == 0 {
                return self.mk(DE_VAL, 1, NONE, NONE);
            }
            if nb.tag == DE_VAL && nb.val == 1 {
                return a;
            }
            if na.tag == DE_VAL && na.val == 0 {
                return self.mk(DE_VAL, 0, NONE, NONE);
            }
            self.mk(DE_POW, 0, a, b)
        }

        fn ln(&mut self, a: u32) -> u32 {
            let na = self.nodes[a as usize];
            if na.tag == DE_VAL && na.val == 1 {
                return self.mk(DE_VAL, 0, NONE, NONE);
            }
            self.mk(DE_LN, 0, a, NONE)
        }

        fn d(&mut self, x: i32, e: u32) -> u32 {
            let ne = self.nodes[e as usize];
            match ne.tag {
                DE_VAL => self.mk(DE_VAL, 0, NONE, NONE),
                DE_VAR => self.mk(DE_VAL, if ne.val == x { 1 } else { 0 }, NONE, NONE),
                DE_ADD => {
                    let da = self.d(x, ne.a);
                    let db = self.d(x, ne.b);
                    self.add(da, db)
                }
                DE_MUL => {
                    let db = self.d(x, ne.b);
                    let t1 = self.mul(ne.a, db);
                    let da = self.d(x, ne.a);
                    let t2 = self.mul(ne.b, da);
                    self.add(t1, t2)
                }
                DE_POW => {
                    let p = self.pow(ne.a, ne.b);
                    let da = self.d(x, ne.a);
                    let bda = self.mul(ne.b, da);
                    let neg1 = self.mk(DE_VAL, -1, NONE, NONE);
                    let inv = self.pow(ne.a, neg1);
                    let term1 = self.mul(bda, inv);
                    let lna = self.ln(ne.a);
                    let db = self.d(x, ne.b);
                    let term2 = self.mul(lna, db);
                    let sum = self.add(term1, term2);
                    self.mul(p, sum)
                }
                _ => {
                    let da = self.d(x, ne.a);
                    let neg1 = self.mk(DE_VAL, -1, NONE, NONE);
                    let inv = self.pow(ne.a, neg1);
                    self.mul(da, inv)
                }
            }
        }

        fn count(&self, e: u32) -> i64 {
            let ne = self.nodes[e as usize];
            match ne.tag {
                DE_VAL | DE_VAR => 1,
                DE_LN => 1 + self.count(ne.a),
                _ => 1 + self.count(ne.a) + self.count(ne.b),
            }
        }
    }

    pub fn run(count: i64) -> i64 {
        let n = count.max(0) as i32;
        let mut pool = Pool {
            nodes: Vec::with_capacity(200_000),
        };
        let v1 = pool.mk(DE_VAR, 1, NONE, NONE);
        let v2 = pool.mk(DE_VAR, 1, NONE, NONE);
        let mut e = pool.mk(DE_POW, 0, v1, v2);
        let mut acc: i64 = 0;
        for _ in 0..n {
            e = pool.d(1, e);
            acc = (acc * 31 + pool.count(e)) % MOD;
        }
        acc
    }
}

pub fn Test_PerceusDeriv6FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_perceus_deriv_6_cheat::run(count)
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
