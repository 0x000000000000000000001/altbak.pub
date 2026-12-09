// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_app_inventory_reducer_2000_ffi_cheatcode {
    const ACT_ADD: u8 = 0;
    const ACT_RESTOCK: u8 = 1;
    const ACT_SELL: u8 = 2;
    const ACT_RESERVE: u8 = 3;
    const ACT_RELEASE: u8 = 4;
    const ACT_REPRICE: u8 = 5;
    const ACT_MOVE: u8 = 6;
    const ACT_RENAME: u8 = 7;
    const ACT_DISC: u8 = 8;
    const ACT_AUDIT: u8 = 9;

    pub struct InvAct {
        tag: u8,
        a: i32,
        b: i32,
        c: i32,
        d: i32,
        s: String,
    }

    #[derive(Clone, Copy)]
    struct InvItem<'a> {
        used: bool,
        sku: i32,
        qty: i32,
        reserved: i32,
        price: i32,
        bin: i32,
        cat: i32,
        _name: &'a str,
    }

    #[inline(always)]
    fn hash_i32(k: i32) -> u32 {
        let mut x = k as u32;
        x = ((x >> 16) ^ x).wrapping_mul(0x45d9_f3b);
        (x >> 16) ^ x
    }

    #[inline(always)]
    fn inv_find(ht: &[InvItem<'_>; 256], sku: i32) -> usize {
        let mut s = (hash_i32(sku) & 255) as usize;
        while ht[s].used && ht[s].sku != sku {
            s = (s + 1) & 255;
        }
        s
    }

    pub fn build_actions(n: usize) -> Vec<InvAct> {
        let mut acts = Vec::with_capacity(n);
        for i in 0..n {
            let ii = i as i32;
            if ii < 64 {
                acts.push(InvAct {
                    tag: ACT_ADD,
                    a: ii,
                    b: 100 + (ii * 37) % 900,
                    c: ii % 6,
                    d: ii % 16,
                    s: format!("sku_{ii}"),
                });
            } else {
                let sku = (ii * 23 + 7) % 64;
                let act = match ii % 10 {
                    0 => InvAct { tag: ACT_RESTOCK, a: sku, b: 1 + ii % 12, c: 0, d: 0, s: String::new() },
                    1 => InvAct { tag: ACT_SELL, a: sku, b: 1 + ii % 7, c: 0, d: 0, s: String::new() },
                    2 => InvAct { tag: ACT_RESERVE, a: sku, b: 1 + ii % 5, c: 0, d: 0, s: String::new() },
                    3 => InvAct { tag: ACT_RELEASE, a: sku, b: 1 + ii % 4, c: 0, d: 0, s: String::new() },
                    4 => InvAct { tag: ACT_REPRICE, a: sku, b: 120 + (ii * 19) % 800, c: 0, d: 0, s: String::new() },
                    5 => InvAct { tag: ACT_MOVE, a: sku, b: (ii * 5) % 16, c: 0, d: 0, s: String::new() },
                    6 => InvAct { tag: ACT_RENAME, a: sku, b: 0, c: 0, d: 0, s: format!("rn_{}", ii % 31) },
                    7 => InvAct { tag: ACT_SELL, a: sku, b: 2, c: 0, d: 0, s: String::new() },
                    8 => {
                        if ii % 40 == 8 {
                            InvAct { tag: ACT_DISC, a: ii % 6, b: 5, c: 0, d: 0, s: String::new() }
                        } else {
                            InvAct { tag: ACT_RESTOCK, a: sku, b: 3, c: 0, d: 0, s: String::new() }
                        }
                    }
                    _ => InvAct { tag: ACT_AUDIT, a: ii % 97, b: 0, c: 0, d: 0, s: String::new() },
                };
                acts.push(act);
            }
        }
        acts
    }

    pub fn run(acts: &[InvAct]) -> i64 {
        let mut ht = [InvItem {
            used: false,
            sku: 0,
            qty: 0,
            reserved: 0,
            price: 0,
            bin: 0,
            cat: 0,
            _name: "",
        }; 256];
        let mut count: i64 = 0;
        let mut rev: i64 = 0;
        let mut aud: i64 = 0;

        for act in acts {
            match act.tag {
                ACT_ADD => {
                    let slot = inv_find(&ht, act.a);
                    if !ht[slot].used {
                        count += 1;
                    }
                    ht[slot] = InvItem {
                        used: true,
                        sku: act.a,
                        qty: 10,
                        reserved: 0,
                        price: act.b,
                        bin: act.d,
                        cat: act.c,
                        _name: act.s.as_str(),
                    };
                }
                ACT_RESTOCK => {
                    let slot = inv_find(&ht, act.a);
                    if ht[slot].used {
                        ht[slot].qty += act.b;
                    }
                }
                ACT_SELL => {
                    let slot = inv_find(&ht, act.a);
                    if ht[slot].used {
                        let avail = ht[slot].qty - ht[slot].reserved;
                        let sold = avail.min(act.b);
                        if sold > 0 {
                            ht[slot].qty -= sold;
                            rev = (rev + (sold as i64) * (ht[slot].price as i64)) % 1_000_003;
                        }
                    }
                }
                ACT_RESERVE => {
                    let slot = inv_find(&ht, act.a);
                    if ht[slot].used {
                        let av = ht[slot].qty - ht[slot].reserved;
                        ht[slot].reserved += av.min(act.b);
                    }
                }
                ACT_RELEASE => {
                    let slot = inv_find(&ht, act.a);
                    if ht[slot].used {
                        let r = ht[slot].reserved.min(act.b);
                        ht[slot].reserved -= r;
                    }
                }
                ACT_REPRICE => {
                    let slot = inv_find(&ht, act.a);
                    if ht[slot].used {
                        ht[slot].price = act.b;
                    }
                }
                ACT_MOVE => {
                    let slot = inv_find(&ht, act.a);
                    if ht[slot].used {
                        ht[slot].bin = act.b;
                    }
                }
                ACT_RENAME => {
                    let slot = inv_find(&ht, act.a);
                    if ht[slot].used {
                        ht[slot]._name = act.s.as_str();
                    }
                }
                ACT_DISC => {
                    for slot in ht.iter_mut() {
                        if slot.used && slot.cat == act.a {
                            let np = (slot.price * (100 - act.b)) / 100;
                            slot.price = np.max(10);
                        }
                    }
                }
                _ => {
                    aud = (aud + act.a as i64 + count) % 1_000_003;
                }
            }
        }

        let mut list: Vec<InvItem<'_>> = Vec::with_capacity(count as usize);
        for &it in &ht {
            if it.used {
                list.push(it);
            }
        }
        list.sort_unstable_by_key(|it| it.sku);
        let mut sh: i64 = 0;
        for it in &list {
            sh = (sh * 7
                + (it.qty as i64) * 3
                + (it.reserved as i64)
                + (it.price as i64)
                + (it.bin as i64))
                % 1_000_003;
        }
        (rev + aud * 13 + sh) % 1_000_003
    }
}

pub fn Test_AppInventoryReducer2000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let acts = std::rc::Rc::new(
            test_app_inventory_reducer_2000_ffi_cheatcode::build_actions(n.max(0) as usize),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(acts.len());
            test_app_inventory_reducer_2000_ffi_cheatcode::run(&acts[..k])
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
