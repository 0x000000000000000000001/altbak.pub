// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_optics_profunctor_2000_ffi {
    #[derive(Clone, Copy)]
    pub enum Discount {
        NoDiscount,
        Flat(i32),
        Percent(i32),
    }

    #[derive(Clone, Copy)]
    pub struct Price {
        pub base: i32,
        pub tax: i32,
        pub discount: Option<Discount>,
    }

    #[derive(Clone, Copy)]
    pub struct LineItem {
        pub sku: i32,
        pub qty: i32,
        pub price: Price,
    }

    #[derive(Clone, Copy)]
    pub struct Meta {
        pub region: i32,
        pub priority: i32,
    }

    #[derive(Clone)]
    pub struct Order {
        pub id: i32,
        pub meta: Meta,
        pub primary: Result<LineItem, i32>,
        pub items: Vec<LineItem>,
    }

    #[inline(always)]
    fn ps_mod(a: i32, b: i32) -> i32 {
        a.rem_euclid(b)
    }

    struct Lens<S, A> {
        get: fn(&S) -> A,
        set: fn(S, A) -> S,
    }

    impl<S, A> Lens<S, A> {
        #[inline]
        fn view(&self, s: &S) -> A {
            (self.get)(s)
        }

        #[inline]
        fn set_val(&self, s: S, a: A) -> S {
            (self.set)(s, a)
        }

        #[inline]
        fn over(&self, s: S, f: impl FnOnce(A) -> A) -> S {
            let cur = (self.get)(&s);
            (self.set)(s, f(cur))
        }
    }

    struct Affine<S, A> {
        preview: fn(&S) -> Option<A>,
        over_fn: fn(S, &dyn Fn(A) -> A) -> S,
    }

    impl<S, A> Affine<S, A> {
        #[inline]
        fn preview(&self, s: &S) -> Option<A> {
            (self.preview)(s)
        }

        #[inline]
        fn over(&self, s: S, f: impl Fn(A) -> A) -> S {
            (self.over_fn)(s, &f)
        }
    }

    fn mk_item(i: i32) -> LineItem {
        let discount = match ps_mod(i, 3) {
            0 => Some(Discount::Flat(10 + i)),
            1 => Some(Discount::Percent(5 + i)),
            _ => None,
        };
        LineItem {
            sku: 100 + i,
            qty: ps_mod(i, 5) + 1,
            price: Price {
                base: 50 + i * 17,
                tax: ps_mod(i * 7 + 3, 41),
                discount,
            },
        }
    }

    pub fn mk_initial_order(count: i32) -> Order {
        let items = (0..count).map(|i| mk_item(i + 1)).collect();
        Order {
            id: 42,
            meta: Meta {
                region: 7,
                priority: 3,
            },
            primary: Ok(mk_item(0)),
            items,
        }
    }

    const ORDER_PRIORITY: Lens<Order, i32> = Lens {
        get: |o| o.meta.priority,
        set: |o, p| Order {
            meta: Meta {
                priority: p,
                ..o.meta
            },
            ..o
        },
    };

    const ORDER_REGION: Lens<Order, i32> = Lens {
        get: |o| o.meta.region,
        set: |o, r| Order {
            meta: Meta {
                region: r,
                ..o.meta
            },
            ..o
        },
    };

    const PRIMARY_BASE: Affine<Order, i32> = Affine {
        preview: |o| o.primary.ok().map(|it| it.price.base),
        over_fn: |o, f| match o.primary {
            Ok(it) => Order {
                primary: Ok(LineItem {
                    price: Price {
                        base: f(it.price.base),
                        ..it.price
                    },
                    ..it
                }),
                ..o
            },
            Err(_) => o,
        },
    };

    const PRIMARY_FLAT: Affine<Order, i32> = Affine {
        preview: |o| match o.primary {
            Ok(LineItem {
                price:
                    Price {
                        discount: Some(Discount::Flat(v)),
                        ..
                    },
                ..
            }) => Some(v),
            _ => None,
        },
        over_fn: |o, f| match o.primary {
            Ok(
                it @ LineItem {
                    price:
                        Price {
                            discount: Some(Discount::Flat(v)),
                            ..
                        },
                    ..
                },
            ) => Order {
                primary: Ok(LineItem {
                    price: Price {
                        discount: Some(Discount::Flat(f(v))),
                        ..it.price
                    },
                    ..it
                }),
                ..o
            },
            _ => o,
        },
    };

    fn over_all_item_bases(o: Order, f: impl Fn(i32) -> i32) -> Order {
        let items = o
            .items
            .iter()
            .map(|&it| LineItem {
                price: Price {
                    base: f(it.price.base),
                    ..it.price
                },
                ..it
            })
            .collect();
        Order { items, ..o }
    }

    fn traverse_all_item_taxes(o: &Order, f: impl Fn(i32) -> Option<i32>) -> Option<Order> {
        let items: Option<Vec<LineItem>> = o
            .items
            .iter()
            .map(|&it| {
                f(it.price.tax).map(|tax| LineItem {
                    price: Price { tax, ..it.price },
                    ..it
                })
            })
            .collect();
        items.map(|items| Order {
            id: o.id,
            meta: o.meta,
            primary: o.primary,
            items,
        })
    }

    fn fold_sum_item_bases(o: &Order) -> i32 {
        o.items.iter().fold(0_i32, |acc, it| acc.wrapping_add(it.price.base))
    }

    fn fold_sum_item_qtys(o: &Order) -> i32 {
        o.items.iter().fold(0_i32, |acc, it| acc.wrapping_add(it.qty))
    }

    pub fn run(n: i32, init: &Order) -> i64 {
        let (_ord, acc) = (0..n).fold((init.clone(), 0_i32), |(order, acc), i| {
            let o1 = ORDER_PRIORITY.over(order, |p| ps_mod(p.wrapping_add(i * 3).wrapping_add(1), 1009));
            let prio1 = ORDER_PRIORITY.view(&o1);
            let o2 = ORDER_REGION.set_val(o1, ps_mod(prio1.wrapping_add(i), 97));
            let reg2 = ORDER_REGION.view(&o2);
            let o3 = PRIMARY_BASE.over(o2, |b| ps_mod(b.wrapping_add(reg2).wrapping_add(7), 1_000_003));
            let o4 = PRIMARY_FLAT.over(o3, |d| ps_mod(d.wrapping_add(5), 251));
            let flat_val = PRIMARY_FLAT.preview(&o4).unwrap_or(0);
            let o5 = over_all_item_bases(o4, |b| ps_mod(b.wrapping_add(flat_val).wrapping_add(1), 1_000_003));
            let o6 = traverse_all_item_taxes(&o5, |t| {
                if ps_mod(i, 16) == 15 && ps_mod(t, 5) == 0 {
                    None
                } else {
                    Some(ps_mod(t.wrapping_add(1), 503))
                }
            })
            .unwrap_or(o5);
            let base_sum = fold_sum_item_bases(&o6);
            let qty_sum = fold_sum_item_qtys(&o6);
            let p_base = PRIMARY_BASE.preview(&o6).unwrap_or(0);
            let prio = ORDER_PRIORITY.view(&o6);
            let next_acc = ps_mod(
                acc.wrapping_add(base_sum)
                    .wrapping_add(qty_sum.wrapping_mul(3))
                    .wrapping_add(p_base)
                    .wrapping_add(prio)
                    .wrapping_add(flat_val),
                1_000_003,
            );
            (o6, next_acc)
        });
        acc as i64
    }
}

pub fn Test_OpticsProfunctor2000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let init = std::rc::Rc::new(test_optics_profunctor_2000_ffi::mk_initial_order(6));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_optics_profunctor_2000_ffi::run(count as i32, &init)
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
