// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_graph_bfs_topo {
    pub(super) fn build_adj(n: usize) -> Vec<[usize; 3]> {
        let mut adj = Vec::with_capacity(n);
        for u in 0..n {
            adj.push([(u * 3 + 1) % n, (u * 7 + 5) % n, (u + 13) % n]);
        }
        adj
    }

    pub(super) fn run(adj: &[[usize; 3]], count: usize) -> i64 {
        let n = count.min(adj.len());
        if n == 0 {
            return 0;
        }
        let mut vis = vec![0_u8; n];
        let mut q_node = vec![0_usize; n];
        let mut q_depth = vec![0_i64; n];
        let mut head = 0_usize;
        let mut tail = 1_usize;
        let mut acc = 0_i64;
        vis[0] = 1;
        while head < tail {
            let node = q_node[head];
            let depth = q_depth[head];
            head += 1;
            for &nxt in &adj[node] {
                if nxt < n && vis[nxt] == 0 {
                    vis[nxt] = 1;
                    q_node[tail] = nxt;
                    q_depth[tail] = depth + 1;
                    tail += 1;
                }
            }
            acc = (acc + (node as i64) * 17 + depth * 31) % 1_000_003;
        }
        acc
    }
}

pub fn Test_GraphBfsTopo500FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let adj = std::rc::Rc::new(imp_graph_bfs_topo::build_adj(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_graph_bfs_topo::run(&adj, count.max(0) as usize)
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
