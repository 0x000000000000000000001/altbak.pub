// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_graph_kruskal_uf_1000_cheat {
    const MOD: i64 = 1_000_003;

    #[derive(Clone, Copy)]
    pub struct KEdge {
        u: usize,
        v: usize,
        w: i32,
    }

    pub fn build_edges(n: usize) -> Vec<KEdge> {
        let mut out = Vec::with_capacity(n * 3);
        if n == 0 {
            return out;
        }
        for u in 0..n {
            out.push(KEdge {
                u,
                v: (u + 1) % n,
                w: 1 + ((u as i32) * 17 + 3) % 997,
            });
            out.push(KEdge {
                u,
                v: (u * 7 + 13) % n,
                w: 1 + ((u as i32) * 31 + 11) % 997,
            });
            out.push(KEdge {
                u,
                v: (u * 13 + 29) % n,
                w: 1 + ((u as i32) * 47 + 5) % 997,
            });
        }
        out
    }

    #[inline(always)]
    fn uf_find(par: &mut [usize], mut x: usize) -> usize {
        while par[x] != x {
            par[x] = par[par[x]];
            x = par[x];
        }
        x
    }

    pub fn run(edges: &[KEdge], fixture_n: usize, count: i64) -> i64 {
        let n = (count.max(0) as usize).min(fixture_n);
        if n <= 1 {
            return 0;
        }
        let m = (n * 3).min(edges.len());
        let mut sorted = edges[..m].to_vec();
        sorted.sort_unstable_by_key(|e| e.w);
        let mut par: Vec<usize> = (0..n).collect();
        let mut rnk = vec![0_u8; n];
        let mut total = 0_i64;
        let mut taken = 0_usize;
        for e in &sorted {
            if taken >= n - 1 {
                break;
            }
            if e.u >= n || e.v >= n {
                continue;
            }
            let ru = uf_find(&mut par, e.u);
            let rv = uf_find(&mut par, e.v);
            if ru != rv {
                if rnk[ru] < rnk[rv] {
                    par[ru] = rv;
                } else if rnk[ru] > rnk[rv] {
                    par[rv] = ru;
                } else {
                    par[rv] = ru;
                    rnk[ru] += 1;
                }
                total = (total + e.w as i64) % MOD;
                taken += 1;
            }
        }
        (total * 13 + taken as i64) % MOD
    }
}

pub fn Test_GraphKruskalUf1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let nv = n.max(0) as usize;
        let edges = std::rc::Rc::new(ffi_impl_graph_kruskal_uf_1000_cheat::build_edges(nv));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_graph_kruskal_uf_1000_cheat::run(&edges, nv, count)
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
