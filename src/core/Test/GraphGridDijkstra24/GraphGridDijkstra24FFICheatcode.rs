// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_graph_grid_dijkstra_24_cheat {
    const MOD: i64 = 1_000_003;
    const INF: i32 = 1_000_000_000;

    pub fn build_weights(size: usize) -> Vec<i32> {
        let total = size * size;
        let mut out = Vec::with_capacity(total);
        for i in 0..total {
            out.push(1 + ((i as i32) * 29 + 13) % 19);
        }
        out
    }

    pub fn run(weights: &[i32], fixture_size: usize, count: i64) -> i64 {
        let sz = (count.max(0) as usize).min(fixture_size);
        if sz == 0 {
            return 0;
        }
        let total = sz * sz;
        let mut dist = vec![INF; total];
        let mut hd = vec![0_i32; total * 8];
        let mut hn = vec![0_usize; total * 8];
        dist[0] = weights[0];
        hd[0] = weights[0];
        hn[0] = 0;
        let mut hsz = 1_usize;

        while hsz > 0 {
            let d = hd[0];
            let u = hn[0];
            hsz -= 1;
            if hsz > 0 {
                hd[0] = hd[hsz];
                hn[0] = hn[hsz];
                let mut idx = 0_usize;
                loop {
                    let l = idx * 2 + 1;
                    if l >= hsz {
                        break;
                    }
                    let s = if l + 1 < hsz && hd[l + 1] < hd[l] {
                        l + 1
                    } else {
                        l
                    };
                    if hd[s] < hd[idx] {
                        hd.swap(idx, s);
                        hn.swap(idx, s);
                        idx = s;
                    } else {
                        break;
                    }
                }
            }
            if d > dist[u] {
                continue;
            }
            let r = u / sz;
            let c = u % sz;
            let mut nbs = [0_usize; 4];
            let mut nn = 0_usize;
            if r > 0 {
                nbs[nn] = u - sz;
                nn += 1;
            }
            if r + 1 < sz {
                nbs[nn] = u + sz;
                nn += 1;
            }
            if c > 0 {
                nbs[nn] = u - 1;
                nn += 1;
            }
            if c + 1 < sz {
                nbs[nn] = u + 1;
                nn += 1;
            }
            for &v in &nbs[..nn] {
                let nd = d + weights[v];
                if nd < dist[v] {
                    dist[v] = nd;
                    let mut idx = hsz;
                    hsz += 1;
                    hd[idx] = nd;
                    hn[idx] = v;
                    while idx > 0 {
                        let p = (idx - 1) >> 1;
                        if hd[idx] < hd[p] {
                            hd.swap(idx, p);
                            hn.swap(idx, p);
                            idx = p;
                        } else {
                            break;
                        }
                    }
                }
            }
        }

        let mut acc = 0_i64;
        for &d in &dist {
            acc = (acc * 7 + d as i64) % MOD;
        }
        acc
    }
}

pub fn Test_GraphGridDijkstra24FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let size = n.max(0) as usize;
        let weights = std::rc::Rc::new(ffi_impl_graph_grid_dijkstra_24_cheat::build_weights(size));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_graph_grid_dijkstra_24_cheat::run(&weights, size, count)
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
