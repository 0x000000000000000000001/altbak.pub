// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_app_order_book_1000_ffi_cheatcode {
    #[derive(Clone, Copy)]
    pub struct ObOrder {
        is_buy: bool,
        price: i32,
        qty: i32,
    }

    struct PriceLvl {
        price: i32,
        q: Vec<i32>,
        h: usize,
    }

    fn lvl_find_or_insert(arr: &mut Vec<PriceLvl>, price: i32) -> usize {
        let mut lo = 0_usize;
        let mut hi = arr.len();
        while lo < hi {
            let m = (lo + hi) >> 1;
            if arr[m].price < price {
                lo = m + 1;
            } else {
                hi = m;
            }
        }
        if lo < arr.len() && arr[lo].price == price {
            return lo;
        }
        arr.insert(
            lo,
            PriceLvl {
                price,
                q: Vec::with_capacity(16),
                h: 0,
            },
        );
        lo
    }

    pub fn build_orders(n: usize) -> Vec<ObOrder> {
        let mut orders = Vec::with_capacity(n);
        for i in 0..n {
            let ii = i as i32;
            orders.push(ObOrder {
                is_buy: ii % 2 == 0,
                price: 95 + (ii * 17 + 3) % 20,
                qty: 1 + (ii * 7 + 2) % 15,
            });
        }
        orders
    }

    pub fn run(orders: &[ObOrder]) -> i64 {
        let mut bids: Vec<PriceLvl> = Vec::with_capacity(32);
        let mut asks: Vec<PriceLvl> = Vec::with_capacity(32);
        let mut vol: i64 = 0;
        let mut turn: i64 = 0;

        for &o in orders {
            let mut rem = o.qty;
            if o.is_buy {
                while rem > 0 && !asks.is_empty() && asks[0].price <= o.price {
                    let mut filled: i64 = 0;
                    let ap = asks[0].price as i64;
                    let lvl = &mut asks[0];
                    while rem > 0 && lvl.h < lvl.q.len() {
                        let q = lvl.q[lvl.h];
                        if q <= rem {
                            rem -= q;
                            filled += q as i64;
                            lvl.h += 1;
                        } else {
                            lvl.q[lvl.h] -= rem;
                            filled += rem as i64;
                            rem = 0;
                        }
                    }
                    if lvl.h >= lvl.q.len() {
                        asks.remove(0);
                    }
                    vol = (vol + filled) % 1_000_003;
                    turn = (turn + filled * ap) % 1_000_003;
                }
                if rem > 0 {
                    let idx = lvl_find_or_insert(&mut bids, o.price);
                    bids[idx].q.push(rem);
                }
            } else {
                while rem > 0 && !bids.is_empty() && bids[bids.len() - 1].price >= o.price {
                    let top = bids.len() - 1;
                    let mut filled: i64 = 0;
                    let bp = bids[top].price as i64;
                    let lvl = &mut bids[top];
                    while rem > 0 && lvl.h < lvl.q.len() {
                        let q = lvl.q[lvl.h];
                        if q <= rem {
                            rem -= q;
                            filled += q as i64;
                            lvl.h += 1;
                        } else {
                            lvl.q[lvl.h] -= rem;
                            filled += rem as i64;
                            rem = 0;
                        }
                    }
                    if lvl.h >= lvl.q.len() {
                        bids.pop();
                    }
                    vol = (vol + filled) % 1_000_003;
                    turn = (turn + filled * bp) % 1_000_003;
                }
                if rem > 0 {
                    let idx = lvl_find_or_insert(&mut asks, o.price);
                    asks[idx].q.push(rem);
                }
            }
        }

        let mut bc: i64 = 0;
        for lv in &bids {
            bc += (lv.q.len() - lv.h) as i64;
        }
        let mut ac: i64 = 0;
        for lv in &asks {
            ac += (lv.q.len() - lv.h) as i64;
        }
        (turn + vol * 7 + bc * 13 + ac * 19) % 1_000_003
    }
}

pub fn Test_AppOrderBook1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let orders = std::rc::Rc::new(test_app_order_book_1000_ffi_cheatcode::build_orders(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(orders.len());
            test_app_order_book_1000_ffi_cheatcode::run(&orders[..k])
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
