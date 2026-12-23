// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_optics_profunctor_2000_ffi_cheatcode {
    #[derive(Clone, Copy, PartialEq, Eq)]
    #[repr(u8)]
    enum DiscountTag {
        None = 0,
        Flat = 2,
        Percent = 3,
    }

    #[derive(Clone, Copy)]
    struct Price {
        base: i32,
        tax: i32,
        disc_tag: DiscountTag,
        disc_val: i32,
    }

    #[derive(Clone, Copy)]
    struct LineItem {
        sku: i32,
        qty: i32,
        price: Price,
    }

    #[derive(Clone, Copy)]
    pub struct Order {
        id: i32,
        region: i32,
        priority: i32,
        has_primary: bool,
        primary_item: LineItem,
        items: [LineItem; 6],
    }

    #[inline(always)]
    fn ps_mod(a: i64, b: i32) -> i32 {
        a.rem_euclid(b as i64) as i32
    }

    fn mk_item(i: i32) -> LineItem {
        let (disc_tag, disc_val) = match ps_mod(i as i64, 3) {
            0 => (DiscountTag::Flat, 10 + i),
            1 => (DiscountTag::Percent, 5 + i),
            _ => (DiscountTag::None, 0),
        };
        LineItem {
            sku: 100 + i,
            qty: ps_mod(i as i64, 5) + 1,
            price: Price {
                base: 50 + i * 17,
                tax: ps_mod((i as i64) * 7 + 3, 41),
                disc_tag,
                disc_val,
            },
        }
    }

    pub fn mk_initial_order() -> Order {
        Order {
            id: 42,
            region: 7,
            priority: 3,
            has_primary: true,
            primary_item: mk_item(0),
            items: [
                mk_item(1),
                mk_item(2),
                mk_item(3),
                mk_item(4),
                mk_item(5),
                mk_item(6),
            ],
        }
    }

    pub fn run(n: i32, init: &Order) -> i64 {
        let mut ord = std::hint::black_box(*init);
        let mut acc: i32 = 0;
        let mut tmp_tax = [0_i32; 6];

        for i in 0..n {
            ord.priority = ps_mod(ord.priority as i64 + (i as i64) * 3 + 1, 1009);
            ord.region = ps_mod(ord.priority as i64 + i as i64, 97);

            if ord.has_primary {
                ord.primary_item.price.base =
                    ps_mod(ord.primary_item.price.base as i64 + ord.region as i64 + 7, 1_000_003);
                if ord.primary_item.price.disc_tag == DiscountTag::Flat {
                    ord.primary_item.price.disc_val =
                        ps_mod(ord.primary_item.price.disc_val as i64 + 5, 251);
                }
            }

            let flat_val = if ord.has_primary && ord.primary_item.price.disc_tag == DiscountTag::Flat {
                ord.primary_item.price.disc_val
            } else {
                0
            };

            for item in &mut ord.items {
                item.price.base = ps_mod(item.price.base as i64 + flat_val as i64 + 1, 1_000_003);
            }

            let mut ok = true;
            let check_fail = (i & 15) == 15;
            for j in 0..6 {
                let t = ord.items[j].price.tax;
                if check_fail && (t % 5 == 0) {
                    ok = false;
                    break;
                }
                tmp_tax[j] = ps_mod(t as i64 + 1, 503);
            }
            if ok {
                for j in 0..6 {
                    ord.items[j].price.tax = tmp_tax[j];
                }
            }

            let mut base_sum: i32 = 0;
            let mut qty_sum: i32 = 0;
            for item in &ord.items {
                base_sum = base_sum.wrapping_add(item.price.base);
                qty_sum = qty_sum.wrapping_add(item.qty);
            }
            let p_base = if ord.has_primary { ord.primary_item.price.base } else { 0 };
            acc = ps_mod(
                acc as i64
                    + base_sum as i64
                    + (qty_sum as i64) * 3
                    + p_base as i64
                    + ord.priority as i64
                    + flat_val as i64,
                1_000_003,
            );
        }
        acc as i64
    }
}

pub fn Test_OpticsProfunctor2000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let init = test_optics_profunctor_2000_ffi_cheatcode::mk_initial_order();
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_optics_profunctor_2000_ffi_cheatcode::run(count as i32, &init)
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
