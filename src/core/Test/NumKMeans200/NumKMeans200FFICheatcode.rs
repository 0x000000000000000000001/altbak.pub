// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_num_k_means_200_ffi_cheatcode {
    pub struct Points {
        px: Vec<f64>,
        py: Vec<f64>,
    }

    pub fn build_points(n: usize) -> Points {
        let mut px = Vec::with_capacity(n);
        let mut py = Vec::with_capacity(n);
        for i in 0..n {
            let ii = i as i32;
            let cl = ii.rem_euclid(8);
            px.push((cl.rem_euclid(4) as f64) * 10.0 + ((ii * 37 + 11).rem_euclid(29) - 14) as f64 * 0.25);
            py.push(((cl / 4) as f64) * 10.0 + ((ii * 53 + 7).rem_euclid(29) - 14) as f64 * 0.25);
        }
        Points { px, py }
    }

    pub fn run(pts: &Points, count: usize) -> i64 {
        let n = count.min(pts.px.len());
        let mut cx = [0.0_f64; 8];
        let mut cy = [0.0_f64; 8];
        for c in 0..8 {
            let idx = c * 19;
            if idx < n {
                cx[c] = pts.px[idx];
                cy[c] = pts.py[idx];
            }
        }
        for _ in 0..15 {
            let mut sx = [0.0_f64; 8];
            let mut sy = [0.0_f64; 8];
            let mut cnt = [0_i32; 8];
            for i in 0..n {
                let px = pts.px[i];
                let py = pts.py[i];
                let mut best = 0_usize;
                let mut best_d = 1.0e18_f64;
                for c in 0..8 {
                    let dx = px - cx[c];
                    let dy = py - cy[c];
                    let d = dx * dx + dy * dy;
                    if d < best_d {
                        best_d = d;
                        best = c;
                    }
                }
                sx[best] += px;
                sy[best] += py;
                cnt[best] += 1;
            }
            for c in 0..8 {
                if cnt[c] > 0 {
                    let inv = 1.0 / (cnt[c] as f64);
                    cx[c] = sx[c] * inv;
                    cy[c] = sy[c] * inv;
                }
            }
        }
        let mut s = 0.0_f64;
        for c in 0..8 {
            s += cx[c] * ((c + 1) as f64) + cy[c] * 2.0;
        }
        ((s * 100.0).floor() as i64 + 1_000_003).rem_euclid(1_000_003)
    }
}

pub fn Test_NumKMeans200FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let pts = std::rc::Rc::new(test_num_k_means_200_ffi_cheatcode::build_points(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_num_k_means_200_ffi_cheatcode::run(&pts, count.max(0) as usize)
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
