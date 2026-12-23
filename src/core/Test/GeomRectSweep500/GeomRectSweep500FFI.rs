// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_geom_rect_sweep_500 {
    use std::rc::Rc;

    const MOD: i64 = 1_000_003;

    #[derive(Clone, Copy)]
    pub struct Event {
        x: i32,
        y1: i32,
        y2: i32,
        delta: i32,
    }

    #[derive(Clone, Copy, PartialEq, Eq)]
    enum Color {
        Red,
        Black,
    }

    enum RBMap {
        Leaf,
        Node(Color, Rc<RBMap>, i32, i32, Rc<RBMap>),
    }

    fn mk_map(c: Color, l: Rc<RBMap>, k: i32, v: i32, r: Rc<RBMap>) -> Rc<RBMap> {
        Rc::new(RBMap::Node(c, l, k, v, r))
    }

    fn balance(c: Color, l: Rc<RBMap>, k: i32, v: i32, r: Rc<RBMap>) -> Rc<RBMap> {
        if c == Color::Black {
            if let RBMap::Node(Color::Red, ll, lk, lv, lr) = l.as_ref() {
                if let RBMap::Node(Color::Red, a, xk, xv, b) = ll.as_ref() {
                    return mk_map(
                        Color::Red,
                        mk_map(Color::Black, a.clone(), *xk, *xv, b.clone()),
                        *lk,
                        *lv,
                        mk_map(Color::Black, lr.clone(), k, v, r),
                    );
                }
                if let RBMap::Node(Color::Red, b, yk, yv, c_tree) = lr.as_ref() {
                    return mk_map(
                        Color::Red,
                        mk_map(Color::Black, ll.clone(), *lk, *lv, b.clone()),
                        *yk,
                        *yv,
                        mk_map(Color::Black, c_tree.clone(), k, v, r),
                    );
                }
            }
            if let RBMap::Node(Color::Red, rl, rk, rv, rr) = r.as_ref() {
                if let RBMap::Node(Color::Red, b, yk, yv, c_tree) = rl.as_ref() {
                    return mk_map(
                        Color::Red,
                        mk_map(Color::Black, l, k, v, b.clone()),
                        *yk,
                        *yv,
                        mk_map(Color::Black, c_tree.clone(), *rk, *rv, rr.clone()),
                    );
                }
                if let RBMap::Node(Color::Red, c_tree, zk, zv, d) = rr.as_ref() {
                    return mk_map(
                        Color::Red,
                        mk_map(Color::Black, l, k, v, rl.clone()),
                        *rk,
                        *rv,
                        mk_map(Color::Black, c_tree.clone(), *zk, *zv, d.clone()),
                    );
                }
            }
        }
        mk_map(c, l, k, v, r)
    }

    fn ins(t: &Rc<RBMap>, k: i32, v: i32, leaf: &Rc<RBMap>) -> Rc<RBMap> {
        match t.as_ref() {
            RBMap::Leaf => mk_map(Color::Red, leaf.clone(), k, v, leaf.clone()),
            RBMap::Node(c, l, tk, tv, r) => {
                if k < *tk {
                    balance(*c, ins(l, k, v, leaf), *tk, *tv, r.clone())
                } else if k > *tk {
                    balance(*c, l.clone(), *tk, *tv, ins(r, k, v, leaf))
                } else {
                    mk_map(*c, l.clone(), k, v, r.clone())
                }
            }
        }
    }

    fn map_insert(t: &Rc<RBMap>, k: i32, v: i32, leaf: &Rc<RBMap>) -> Rc<RBMap> {
        let res = ins(t, k, v, leaf);
        match res.as_ref() {
            RBMap::Node(_, l, rk, rv, r) => mk_map(Color::Black, l.clone(), *rk, *rv, r.clone()),
            RBMap::Leaf => res,
        }
    }

    fn map_get(t: &RBMap, k: i32) -> i32 {
        match t {
            RBMap::Leaf => 0,
            RBMap::Node(_, l, tk, tv, r) => {
                if k < *tk {
                    map_get(l, k)
                } else if k > *tk {
                    map_get(r, k)
                } else {
                    *tv
                }
            }
        }
    }

    fn merge_sort(events: &[Event]) -> Vec<Event> {
        if events.len() <= 1 {
            return events.to_vec();
        }
        let mid = events.len() / 2;
        let left = merge_sort(&events[..mid]);
        let right = merge_sort(&events[mid..]);
        let mut out = Vec::with_capacity(events.len());
        let (mut i, mut j) = (0, 0);
        while i < left.len() && j < right.len() {
            if left[i].x <= right[j].x {
                out.push(left[i]);
                i += 1;
            } else {
                out.push(right[j]);
                j += 1;
            }
        }
        out.extend_from_slice(&left[i..]);
        out.extend_from_slice(&right[j..]);
        out
    }

    pub fn build_events(rect_count: usize) -> Vec<Event> {
        (0..rect_count)
            .flat_map(|i| {
                let ii = i as i32;
                let x1 = (ii * 37 + 11).rem_euclid(420);
                let y1 = (ii * 53 + 7).rem_euclid(420);
                let w = 10 + (ii * 19 + 3).rem_euclid(70);
                let h = 10 + (ii * 23 + 5).rem_euclid(70);
                [
                    Event {
                        x: x1,
                        y1,
                        y2: y1 + h,
                        delta: 1,
                    },
                    Event {
                        x: x1 + w,
                        y1,
                        y2: y1 + h,
                        delta: -1,
                    },
                ]
            })
            .collect()
    }

    pub fn run(events: &[Event], count: i64) -> i64 {
        let m = ((count.max(0) as usize) * 2).min(events.len());
        let sorted = merge_sort(&events[..m]);
        let leaf = Rc::new(RBMap::Leaf);
        let (_, _, area, _) = sorted.iter().fold(
            (0_i32, 0_i64, 0_i64, leaf.clone()),
            |(prev_x, active, area, cover), &ev| {
                let dx = (ev.x - prev_x) as i64;
                let area_next = (area + dx * active).rem_euclid(MOD);
                let (active_next, cover_next) =
                    (ev.y1..ev.y2).fold((active, cover), |(act, cov), y| {
                        let c = map_get(&cov, y);
                        let c2 = c + ev.delta;
                        let cov2 = map_insert(&cov, y, c2, &leaf);
                        let act2 = if c == 0 && c2 > 0 {
                            act + 1
                        } else if c > 0 && c2 == 0 {
                            act - 1
                        } else {
                            act
                        };
                        (act2, cov2)
                    });
                (ev.x, active_next, area_next, cover_next)
            },
        );
        area
    }
}

pub fn Test_GeomRectSweep500FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let events = std::rc::Rc::new(ffi_impl_geom_rect_sweep_500::build_events(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_geom_rect_sweep_500::run(&events, count)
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
