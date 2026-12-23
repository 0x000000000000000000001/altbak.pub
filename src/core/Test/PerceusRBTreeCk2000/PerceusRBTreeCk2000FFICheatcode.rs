// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_perceus_rbtree_ck_2000_cheat {
    const NONE: u32 = u32::MAX;
    const RED: u8 = 0;
    const BLACK: u8 = 1;

    #[derive(Clone, Copy)]
    struct RBNode {
        color: u8,
        key: i32,
        val: i32,
        left: u32,
        right: u32,
    }

    struct Arena {
        nodes: Vec<RBNode>,
    }

    impl Arena {
        #[inline(always)]
        fn alloc(&mut self, color: u8, left: u32, key: i32, val: i32, right: u32) -> u32 {
            let idx = self.nodes.len() as u32;
            self.nodes.push(RBNode {
                color,
                key,
                val,
                left,
                right,
            });
            idx
        }

        #[inline(always)]
        fn is_red(&self, t: u32) -> bool {
            t != NONE && self.nodes[t as usize].color == RED
        }

        fn balance1(&mut self, kv: i32, vv: i32, t: u32, x: u32) -> u32 {
            if x == NONE {
                return NONE;
            }
            let xn = self.nodes[x as usize];
            if xn.left != NONE && self.nodes[xn.left as usize].color == RED {
                let ll = self.nodes[xn.left as usize];
                let l = self.alloc(BLACK, ll.left, ll.key, ll.val, ll.right);
                let r = self.alloc(BLACK, xn.right, kv, vv, t);
                return self.alloc(RED, l, xn.key, xn.val, r);
            }
            if xn.right != NONE && self.nodes[xn.right as usize].color == RED {
                let lr = self.nodes[xn.right as usize];
                let l = self.alloc(BLACK, xn.left, xn.key, xn.val, lr.left);
                let r = self.alloc(BLACK, lr.right, kv, vv, t);
                return self.alloc(RED, l, lr.key, lr.val, r);
            }
            let l = self.alloc(RED, xn.left, xn.key, xn.val, xn.right);
            self.alloc(BLACK, l, kv, vv, t)
        }

        fn balance2(&mut self, t: u32, kv: i32, vv: i32, x: u32) -> u32 {
            if x == NONE {
                return NONE;
            }
            let xn = self.nodes[x as usize];
            if xn.left != NONE && self.nodes[xn.left as usize].color == RED {
                let rl = self.nodes[xn.left as usize];
                let l = self.alloc(BLACK, t, kv, vv, rl.left);
                let r = self.alloc(BLACK, rl.right, xn.key, xn.val, xn.right);
                return self.alloc(RED, l, rl.key, rl.val, r);
            }
            if xn.right != NONE && self.nodes[xn.right as usize].color == RED {
                let rr = self.nodes[xn.right as usize];
                let l = self.alloc(BLACK, t, kv, vv, xn.left);
                let r = self.alloc(BLACK, rr.left, rr.key, rr.val, rr.right);
                return self.alloc(RED, l, xn.key, xn.val, r);
            }
            let r = self.alloc(RED, xn.left, xn.key, xn.val, xn.right);
            self.alloc(BLACK, t, kv, vv, r)
        }

        fn ins(&mut self, t: u32, kx: i32, vx: i32) -> u32 {
            if t == NONE {
                return self.alloc(RED, NONE, kx, vx, NONE);
            }
            let tn = self.nodes[t as usize];
            if tn.color == RED {
                if kx < tn.key {
                    let nl = self.ins(tn.left, kx, vx);
                    self.alloc(RED, nl, tn.key, tn.val, tn.right)
                } else if tn.key < kx {
                    let nr = self.ins(tn.right, kx, vx);
                    self.alloc(RED, tn.left, tn.key, tn.val, nr)
                } else {
                    self.alloc(RED, tn.left, kx, vx, tn.right)
                }
            } else if kx < tn.key {
                let nl = self.ins(tn.left, kx, vx);
                if self.is_red(tn.left) {
                    self.balance1(tn.key, tn.val, tn.right, nl)
                } else {
                    self.alloc(BLACK, nl, tn.key, tn.val, tn.right)
                }
            } else if tn.key < kx {
                let nr = self.ins(tn.right, kx, vx);
                if self.is_red(tn.right) {
                    self.balance2(tn.left, tn.key, tn.val, nr)
                } else {
                    self.alloc(BLACK, tn.left, tn.key, tn.val, nr)
                }
            } else {
                self.alloc(BLACK, tn.left, kx, vx, tn.right)
            }
        }

        fn insert(&mut self, t: u32, k: i32, v: i32) -> u32 {
            let res = self.ins(t, k, v);
            if self.is_red(t) && res != NONE {
                let rn = self.nodes[res as usize];
                self.alloc(BLACK, rn.left, rn.key, rn.val, rn.right)
            } else {
                res
            }
        }

        #[inline]
        fn find(&self, mut t: u32, k: i32) -> i32 {
            while t != NONE {
                let tn = self.nodes[t as usize];
                if k < tn.key {
                    t = tn.left;
                } else if tn.key < k {
                    t = tn.right;
                } else {
                    return tn.val;
                }
            }
            0
        }
    }

    pub fn run(count: i64) -> i64 {
        if count <= 0 {
            return 0;
        }
        let n = count as i32;
        let mut arena = Arena {
            nodes: Vec::with_capacity((n as usize).saturating_mul(28).max(1024)),
        };
        let mut snaps = Vec::with_capacity((n as usize) / 5 + 2);
        let mut t = NONE;
        for i in 0..n {
            let key = (i * 37 + 13) % n;
            t = arena.insert(t, key, (i * 7 + 1) % 997);
            if i % 5 == 0 {
                snaps.push(t);
            }
        }
        snaps.push(t);
        let mut total: i64 = 0;
        for &snap in snaps.iter().rev() {
            let mut acc: i64 = 0;
            for i in (1..=12).rev() {
                acc = (acc + arena.find(snap, (i * 167) % 2000) as i64) % 1_000_003;
            }
            total = (total * 3 + acc) % 1_000_003;
        }
        total
    }
}

pub fn Test_PerceusRBTreeCk2000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_perceus_rbtree_ck_2000_cheat::run(count)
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
