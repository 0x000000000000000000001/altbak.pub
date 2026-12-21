// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

#[derive(Clone, Copy)]
struct AstArenaNode {
    tag: u8,
    a: i32,
    b: i32,
    c: i32,
}

fn arena_ast_build(n: i64, seed: i64, nodes: &mut Vec<AstArenaNode>) -> i32 {
    let id = nodes.len() as i32;
    nodes.push(AstArenaNode {
        tag: 0,
        a: 0,
        b: -1,
        c: -1,
    });
    if n <= 1 {
        if seed % 3 == 0 {
            nodes[id as usize] = AstArenaNode {
                tag: 1,
                a: (seed % 31) as i32,
                b: -1,
                c: -1,
            };
        } else {
            nodes[id as usize] = AstArenaNode {
                tag: 0,
                a: (seed % 7) as i32,
                b: -1,
                c: -1,
            };
        }
        return id;
    }
    if n == 2 {
        let child = arena_ast_build(1, (seed + 1) % 100003, nodes);
        nodes[id as usize] = AstArenaNode {
            tag: 2,
            a: child,
            b: -1,
            c: -1,
        };
        return id;
    }
    match seed % 4 {
        0 => {
            let l = (n - 1) / 2;
            let lc = arena_ast_build(l, (seed * 3 + 1) % 100003, nodes);
            let rc = arena_ast_build(n - 1 - l, (seed * 5 + 2) % 100003, nodes);
            nodes[id as usize] = AstArenaNode {
                tag: 3,
                a: lc,
                b: rc,
                c: -1,
            };
        }
        1 => {
            let l = (n - 1) / 2;
            let lc = arena_ast_build(l, (seed * 7 + 3) % 100003, nodes);
            let rc = arena_ast_build(n - 1 - l, (seed * 11 + 4) % 100003, nodes);
            nodes[id as usize] = AstArenaNode {
                tag: 4,
                a: lc,
                b: rc,
                c: -1,
            };
        }
        2 => {
            let child = arena_ast_build(n - 1, (seed + 13) % 100003, nodes);
            nodes[id as usize] = AstArenaNode {
                tag: 2,
                a: child,
                b: -1,
                c: -1,
            };
        }
        _ => {
            let a = (n - 1) / 3;
            let b = (n - 1 - a) / 2;
            let cc = arena_ast_build(a, (seed + 1) % 100003, nodes);
            let tc = arena_ast_build(b, (seed + 2) % 100003, nodes);
            let fc = arena_ast_build(n - 1 - a - b, (seed + 3) % 100003, nodes);
            nodes[id as usize] = AstArenaNode {
                tag: 5,
                a: cc,
                b: tc,
                c: fc,
            };
        }
    }
    id
}

#[inline]
fn arena_ast_emit(out: &mut Vec<AstArenaNode>, tag: u8, a: i32, b: i32, c: i32) -> i32 {
    let nid = out.len() as i32;
    out.push(AstArenaNode { tag, a, b, c });
    nid
}

fn arena_ast_rewrite(src: &[AstArenaNode], id: i32, out: &mut Vec<AstArenaNode>) -> i32 {
    let nd = src[id as usize];
    match nd.tag {
        0 => arena_ast_emit(out, 0, nd.a, -1, -1),
        1 => arena_ast_emit(out, 1, nd.a + 1, -1, -1),
        2 => {
            let r = arena_ast_rewrite(src, nd.a, out);
            let rn = out[r as usize];
            if rn.tag == 2 {
                return rn.a;
            }
            if rn.tag == 0 {
                return arena_ast_emit(out, 0, (10007 - rn.a) % 10007, -1, -1);
            }
            arena_ast_emit(out, 2, r, -1, -1)
        }
        3 => {
            let l = arena_ast_rewrite(src, nd.a, out);
            let r = arena_ast_rewrite(src, nd.b, out);
            let ln = out[l as usize];
            let rn = out[r as usize];
            if ln.tag == 0 && rn.tag == 0 {
                return arena_ast_emit(out, 0, (ln.a + rn.a) % 10007, -1, -1);
            }
            if rn.tag == 0 && rn.a == 0 {
                return l;
            }
            if ln.tag == 0 && ln.a == 0 {
                return r;
            }
            arena_ast_emit(out, 3, l, r, -1)
        }
        4 => {
            let l = arena_ast_rewrite(src, nd.a, out);
            let r = arena_ast_rewrite(src, nd.b, out);
            let ln = out[l as usize];
            let rn = out[r as usize];
            if ln.tag == 0 && rn.tag == 0 {
                return arena_ast_emit(out, 0, (ln.a * rn.a) % 10007, -1, -1);
            }
            if (rn.tag == 0 && rn.a == 0) || (ln.tag == 0 && ln.a == 0) {
                return arena_ast_emit(out, 0, 0, -1, -1);
            }
            if rn.tag == 0 && rn.a == 1 {
                return l;
            }
            if ln.tag == 0 && ln.a == 1 {
                return r;
            }
            arena_ast_emit(out, 4, l, r, -1)
        }
        _ => {
            let c = arena_ast_rewrite(src, nd.a, out);
            let cn = out[c as usize];
            if cn.tag == 0 {
                if cn.a == 0 {
                    return arena_ast_rewrite(src, nd.c, out);
                }
                return arena_ast_rewrite(src, nd.b, out);
            }
            let t = arena_ast_rewrite(src, nd.b, out);
            let f = arena_ast_rewrite(src, nd.c, out);
            arena_ast_emit(out, 5, c, t, f)
        }
    }
}

fn arena_ast_hash(nodes: &[AstArenaNode], id: i32) -> i64 {
    let nd = nodes[id as usize];
    match nd.tag {
        0 => (nd.a as i64 * 3 + 1) % 1000003,
        1 => (nd.a as i64 * 5 + 2) % 1000003,
        2 => (arena_ast_hash(nodes, nd.a) * 7 + 3) % 1000003,
        3 => (arena_ast_hash(nodes, nd.a) * 11 + arena_ast_hash(nodes, nd.b) * 13 + 5) % 1000003,
        4 => (arena_ast_hash(nodes, nd.a) * 17 + arena_ast_hash(nodes, nd.b) * 19 + 7) % 1000003,
        _ => {
            (arena_ast_hash(nodes, nd.a) * 23
                + arena_ast_hash(nodes, nd.b) * 29
                + arena_ast_hash(nodes, nd.c) * 31
                + 11)
                % 1000003
        }
    }
}

pub fn Test_AstRewrite10000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let mut src = Vec::with_capacity(n.max(0) as usize);
        let root = arena_ast_build(n, 17, &mut src);
        let src = std::rc::Rc::new(src);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let mut out = Vec::with_capacity(src.len());
            let rw_root = arena_ast_rewrite(&src, root, &mut out);
            arena_ast_hash(&out, rw_root)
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
