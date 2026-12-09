// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_perceus_cfold_12_cheat {
    const MOD: i64 = 1_000_003;
    const CF_VAR: u8 = 0;
    const CF_VAL: u8 = 1;
    const CF_ADD: u8 = 2;
    const CF_MUL: u8 = 3;
    const NONE: u32 = u32::MAX;

    #[derive(Clone, Copy)]
    struct CFExpr {
        tag: u8,
        val: i32,
        l: u32,
        r: u32,
    }

    struct Pool {
        nodes: Vec<CFExpr>,
    }

    impl Pool {
        #[inline(always)]
        fn mk(&mut self, tag: u8, val: i32, l: u32, r: u32) -> u32 {
            let id = self.nodes.len() as u32;
            self.nodes.push(CFExpr { tag, val, l, r });
            id
        }

        fn build(&mut self, n: i32, v: i32) -> u32 {
            if n <= 0 {
                if v == 0 {
                    self.mk(CF_VAR, 1, NONE, NONE)
                } else {
                    self.mk(CF_VAL, v, NONE, NONE)
                }
            } else {
                let l = self.build(n - 1, v + 1);
                let r = self.build(n - 1, if v > 1 { v - 1 } else { 0 });
                self.mk(CF_ADD, 0, l, r)
            }
        }

        fn append_add(&mut self, e1: u32, e2: u32) -> u32 {
            let n1 = self.nodes[e1 as usize];
            if n1.tag == CF_ADD {
                let nr = self.append_add(n1.r, e2);
                self.mk(CF_ADD, 0, n1.l, nr)
            } else {
                self.mk(CF_ADD, 0, e1, e2)
            }
        }

        fn append_mul(&mut self, e1: u32, e2: u32) -> u32 {
            let n1 = self.nodes[e1 as usize];
            if n1.tag == CF_MUL {
                let nr = self.append_mul(n1.r, e2);
                self.mk(CF_MUL, 0, n1.l, nr)
            } else {
                self.mk(CF_MUL, 0, e1, e2)
            }
        }

        fn reassoc(&mut self, e: u32) -> u32 {
            let ne = self.nodes[e as usize];
            if ne.tag == CF_ADD {
                let rl = self.reassoc(ne.l);
                let rr = self.reassoc(ne.r);
                self.append_add(rl, rr)
            } else if ne.tag == CF_MUL {
                let rl = self.reassoc(ne.l);
                let rr = self.reassoc(ne.r);
                self.append_mul(rl, rr)
            } else {
                e
            }
        }

        fn fold(&mut self, e: u32) -> u32 {
            let ne = self.nodes[e as usize];
            if ne.tag == CF_ADD {
                let a = self.fold(ne.l);
                let b = self.fold(ne.r);
                let na = self.nodes[a as usize];
                let nb = self.nodes[b as usize];
                if na.tag == CF_VAL && nb.tag == CF_VAL {
                    return self.mk(CF_VAL, (na.val + nb.val) % (MOD as i32), NONE, NONE);
                }
                if na.tag == CF_VAL && nb.tag == CF_ADD {
                    let nbr = self.nodes[nb.r as usize];
                    if nbr.tag == CF_VAL {
                        let v = self.mk(CF_VAL, (na.val + nbr.val) % (MOD as i32), NONE, NONE);
                        return self.mk(CF_ADD, 0, v, nb.l);
                    }
                    let nbl = self.nodes[nb.l as usize];
                    if nbl.tag == CF_VAL {
                        let v = self.mk(CF_VAL, (na.val + nbl.val) % (MOD as i32), NONE, NONE);
                        return self.mk(CF_ADD, 0, v, nb.r);
                    }
                }
                return self.mk(CF_ADD, 0, a, b);
            }
            if ne.tag == CF_MUL {
                let a = self.fold(ne.l);
                let b = self.fold(ne.r);
                let na = self.nodes[a as usize];
                let nb = self.nodes[b as usize];
                if na.tag == CF_VAL && nb.tag == CF_VAL {
                    return self.mk(
                        CF_VAL,
                        ((na.val as i64 * nb.val as i64) % MOD) as i32,
                        NONE,
                        NONE,
                    );
                }
                if na.tag == CF_VAL && nb.tag == CF_MUL {
                    let nbr = self.nodes[nb.r as usize];
                    if nbr.tag == CF_VAL {
                        let v = self.mk(
                            CF_VAL,
                            ((na.val as i64 * nbr.val as i64) % MOD) as i32,
                            NONE,
                            NONE,
                        );
                        return self.mk(CF_MUL, 0, v, nb.l);
                    }
                    let nbl = self.nodes[nb.l as usize];
                    if nbl.tag == CF_VAL {
                        let v = self.mk(
                            CF_VAL,
                            ((na.val as i64 * nbl.val as i64) % MOD) as i32,
                            NONE,
                            NONE,
                        );
                        return self.mk(CF_MUL, 0, v, nb.r);
                    }
                }
                return self.mk(CF_MUL, 0, a, b);
            }
            e
        }

        fn eval(&self, e: u32) -> i64 {
            let ne = self.nodes[e as usize];
            match ne.tag {
                CF_VAR => 0,
                CF_VAL => ne.val as i64,
                CF_ADD => (self.eval(ne.l) + self.eval(ne.r)) % MOD,
                _ => (self.eval(ne.l) * self.eval(ne.r)) % MOD,
            }
        }
    }

    pub fn run(count: i64) -> i64 {
        let n = count.max(0) as i32;
        let mut pool = Pool {
            nodes: Vec::with_capacity(100_000),
        };
        let e = pool.build(n, 1);
        let v1 = pool.eval(e);
        let re = pool.reassoc(e);
        let f = pool.fold(re);
        let v2 = pool.eval(f);
        (v1 * 3 + v2) % MOD
    }
}

pub fn Test_PerceusCFold12FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_perceus_cfold_12_cheat::run(count)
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
