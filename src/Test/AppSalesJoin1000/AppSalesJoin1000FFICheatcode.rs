// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_app_sales_join_1000_ffi_cheatcode {
    #[derive(Clone, Copy)]
    pub struct SProd {
        id: i32,
        cat: i32,
        price: i32,
        cost: i32,
    }

    #[derive(Clone, Copy)]
    pub struct SSale {
        prod_id: i32,
        region: i32,
        qty: i32,
    }

    #[derive(Clone, Copy)]
    struct SGrp {
        used: bool,
        region: i32,
        cat: i32,
        rev: i64,
        prof: i64,
        units: i64,
    }

    #[inline(always)]
    fn hash_i32(k: i32) -> u32 {
        let mut x = k as u32;
        x = ((x >> 16) ^ x).wrapping_mul(0x45d9_f3b);
        (x >> 16) ^ x
    }

    pub fn build_products(n: usize) -> Vec<SProd> {
        let mut prods = Vec::with_capacity(n);
        for i in 0..n {
            let ii = i as i32;
            let c = 20 + (ii * 19 + 5) % 180;
            prods.push(SProd {
                id: ii,
                cat: ii % 10,
                price: c + 10 + (ii * 13) % 90,
                cost: c,
            });
        }
        prods
    }

    pub fn build_sales(n: usize) -> Vec<SSale> {
        let mut sales = Vec::with_capacity(n);
        for i in 0..n {
            let ii = i as i32;
            sales.push(SSale {
                prod_id: (ii * 37 + 11) % 120,
                region: (ii * 7 + 3) % 8,
                qty: 1 + (ii * 5) % 12,
            });
        }
        sales
    }

    pub fn run(prods: &[SProd], sales: &[SSale]) -> i64 {
        let mut p_ht = [-1_i32; 256];
        for (i, p) in prods.iter().enumerate() {
            let mut s = (hash_i32(p.id) & 255) as usize;
            while p_ht[s] != -1 {
                s = (s + 1) & 255;
            }
            p_ht[s] = i as i32;
        }

        let mut g_ht = [SGrp {
            used: false,
            region: 0,
            cat: 0,
            rev: 0,
            prof: 0,
            units: 0,
        }; 256];

        for &sa in sales {
            let mut ps = (hash_i32(sa.prod_id) & 255) as usize;
            let mut pi: i32 = -1;
            while p_ht[ps] != -1 {
                let idx = p_ht[ps] as usize;
                if prods[idx].id == sa.prod_id {
                    pi = p_ht[ps];
                    break;
                }
                ps = (ps + 1) & 255;
            }
            if pi < 0 {
                continue;
            }
            let p = prods[pi as usize];
            let mut gs = (hash_i32(sa.region * 1000 + p.cat) & 255) as usize;
            while g_ht[gs].used && (g_ht[gs].region != sa.region || g_ht[gs].cat != p.cat) {
                gs = (gs + 1) & 255;
            }
            if !g_ht[gs].used {
                g_ht[gs] = SGrp {
                    used: true,
                    region: sa.region,
                    cat: p.cat,
                    rev: 0,
                    prof: 0,
                    units: 0,
                };
            }
            let qty = sa.qty as i64;
            g_ht[gs].rev += qty * (p.price as i64);
            g_ht[gs].prof += qty * ((p.price - p.cost) as i64);
            g_ht[gs].units += qty;
        }

        let mut list: Vec<SGrp> = Vec::with_capacity(80);
        for &g in &g_ht {
            if g.used {
                list.push(g);
            }
        }
        list.sort_unstable_by(|a, b| {
            b.prof
                .cmp(&a.prof)
                .then_with(|| a.region.cmp(&b.region))
                .then_with(|| a.cat.cmp(&b.cat))
        });

        let mut acc: i64 = 0;
        for g in &list {
            acc = (acc * 31 + g.rev + g.prof * 3 + g.units) % 1_000_003;
        }
        acc
    }
}

pub fn Test_AppSalesJoin1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let prods = std::rc::Rc::new(test_app_sales_join_1000_ffi_cheatcode::build_products(100));
        let sales = std::rc::Rc::new(test_app_sales_join_1000_ffi_cheatcode::build_sales(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(sales.len());
            test_app_sales_join_1000_ffi_cheatcode::run(&prods, &sales[..k])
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
