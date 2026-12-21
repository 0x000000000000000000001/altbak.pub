// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_num_k_means_200_ffi {
    #[derive(Clone, Copy)]
    pub struct Pt {
        x: f64,
        y: f64,
    }

    const ZERO_PT: Pt = Pt { x: 0.0, y: 0.0 };

    pub fn mk_points(n: usize) -> Vec<Pt> {
        (0..n)
            .map(|i| {
                let ii = i as i32;
                let cluster = ii.rem_euclid(8);
                let bx = (cluster.rem_euclid(4) as f64) * 10.0;
                let by = ((cluster / 4) as f64) * 10.0;
                let jx = ((ii * 37 + 11).rem_euclid(29) - 14) as f64 * 0.25;
                let jy = ((ii * 53 + 7).rem_euclid(29) - 14) as f64 * 0.25;
                Pt {
                    x: bx + jx,
                    y: by + jy,
                }
            })
            .collect()
    }

    fn nearest(p: Pt, centroids: &[Pt]) -> usize {
        centroids
            .iter()
            .enumerate()
            .fold((0_usize, 1.0e18_f64), |(best_c, best_d), (c, m)| {
                let dx = p.x - m.x;
                let dy = p.y - m.y;
                let d = dx * dx + dy * dy;
                if d < best_d {
                    (c, d)
                } else {
                    (best_c, best_d)
                }
            })
            .0
    }

    fn step(centroids: Vec<Pt>, pts: &[Pt]) -> Vec<Pt> {
        let assignments: Vec<usize> = pts.iter().map(|&p| nearest(p, &centroids)).collect();
        centroids
            .iter()
            .enumerate()
            .map(|(c, &old)| {
                let (sx, sy, cnt) = pts.iter().zip(assignments.iter()).fold(
                    (0.0_f64, 0.0_f64, 0_i32),
                    |(ax, ay, n), (&p, &cid)| {
                        if cid == c {
                            (ax + p.x, ay + p.y, n + 1)
                        } else {
                            (ax, ay, n)
                        }
                    },
                );
                if cnt > 0 {
                    let inv = 1.0 / (cnt as f64);
                    Pt {
                        x: sx * inv,
                        y: sy * inv,
                    }
                } else {
                    old
                }
            })
            .collect()
    }

    pub fn run(pts: &[Pt]) -> i64 {
        let k = 8_usize;
        let init_centroids: Vec<Pt> = (0..k)
            .map(|i| pts.get(i * 19).copied().unwrap_or(ZERO_PT))
            .collect();
        let final_centroids = (0..15).fold(init_centroids, |cs, _| step(cs, pts));
        let s = final_centroids
            .iter()
            .enumerate()
            .fold(0.0_f64, |acc, (c, m)| {
                acc + m.x * ((c + 1) as f64) + m.y * 2.0
            });
        ((s * 100.0).floor() as i64 + 1_000_003).rem_euclid(1_000_003)
    }
}

pub fn Test_NumKMeans200FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let pts = std::rc::Rc::new(test_num_k_means_200_ffi::mk_points(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(pts.len());
            test_num_k_means_200_ffi::run(&pts[..k])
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
