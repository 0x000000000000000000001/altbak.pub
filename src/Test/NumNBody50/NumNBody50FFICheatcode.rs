// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_num_n_body_50_ffi_cheatcode {
    #[derive(Clone, Copy)]
    pub struct Body {
        x: f64,
        y: f64,
        z: f64,
        vx: f64,
        vy: f64,
        vz: f64,
        mass: f64,
    }

    pub fn mk_bodies() -> [Body; 24] {
        std::array::from_fn(|i| {
            let fi = (i + 1) as f64;
            Body {
                x: (fi * 0.7).sin() * 2.5,
                y: (fi * 1.1).cos() * 2.5,
                z: (fi * 1.7).sin() * 1.2,
                vx: (fi * 0.5).cos() * 0.2,
                vy: (fi * 0.9).sin() * 0.2,
                vz: (fi * 1.3).cos() * 0.1,
                mass: 0.5 + ((i % 5) as f64) * 0.25,
            }
        })
    }

    pub fn run(initial: &[Body; 24], steps: usize) -> i64 {
        let mut b = *initial;
        let dt = 0.01_f64;
        for _ in 0..steps {
            for i in 0..24 {
                for j in (i + 1)..24 {
                    let dx = b[i].x - b[j].x;
                    let dy = b[i].y - b[j].y;
                    let dz = b[i].z - b[j].z;
                    let d2 = dx * dx + dy * dy + dz * dz + 0.01;
                    let inv = 1.0 / d2.sqrt();
                    let mag = dt * inv * inv * inv;
                    let mi = b[i].mass;
                    let mj = b[j].mass;
                    b[i].vx -= dx * mj * mag;
                    b[i].vy -= dy * mj * mag;
                    b[i].vz -= dz * mj * mag;
                    b[j].vx += dx * mi * mag;
                    b[j].vy += dy * mi * mag;
                    b[j].vz += dz * mi * mag;
                }
            }
            for body in b.iter_mut() {
                body.x += dt * body.vx;
                body.y += dt * body.vy;
                body.z += dt * body.vz;
            }
        }
        let mut e = 0.0_f64;
        for body in &b {
            let ke = 0.5 * body.mass * (body.vx * body.vx + body.vy * body.vy + body.vz * body.vz);
            let pos = body.x.abs() + body.y.abs() + body.z.abs();
            e += ke + pos * 0.01;
        }
        ((e * 1000.0).floor() as i64).rem_euclid(1_000_003)
    }
}

pub fn Test_NumNBody50FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let bodies = std::rc::Rc::new(test_num_n_body_50_ffi_cheatcode::mk_bodies());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_num_n_body_50_ffi_cheatcode::run(&bodies, count.max(0) as usize)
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
