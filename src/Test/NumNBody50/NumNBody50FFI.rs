// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_num_n_body_50_ffi {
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

    pub fn mk_bodies(n: usize) -> Vec<Body> {
        (0..n)
            .map(|i| {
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
            .collect()
    }

    fn step_once(bodies: &[Body], dt: f64) -> Vec<Body> {
        let n = bodies.len();
        (0..n)
            .map(|k| {
                let bk = bodies[k];
                // First accumulate impulses from i < k (identical order to pairOuter/pairInner).
                let (vx1, vy1, vz1) = (0..k).fold((bk.vx, bk.vy, bk.vz), |(vx, vy, vz), i| {
                    let bi = bodies[i];
                    let dx = bi.x - bk.x;
                    let dy = bi.y - bk.y;
                    let dz = bi.z - bk.z;
                    let d2 = dx * dx + dy * dy + dz * dz + 0.01;
                    let inv = 1.0 / d2.sqrt();
                    let mag = dt * inv * inv * inv;
                    (
                        vx + dx * bi.mass * mag,
                        vy + dy * bi.mass * mag,
                        vz + dz * bi.mass * mag,
                    )
                });
                // Then accumulate impulses from j > k.
                let (vx2, vy2, vz2) = ((k + 1)..n).fold((vx1, vy1, vz1), |(vx, vy, vz), j| {
                    let bj = bodies[j];
                    let dx = bk.x - bj.x;
                    let dy = bk.y - bj.y;
                    let dz = bk.z - bj.z;
                    let d2 = dx * dx + dy * dy + dz * dz + 0.01;
                    let inv = 1.0 / d2.sqrt();
                    let mag = dt * inv * inv * inv;
                    (
                        vx - dx * bj.mass * mag,
                        vy - dy * bj.mass * mag,
                        vz - dz * bj.mass * mag,
                    )
                });
                Body {
                    x: bk.x + dt * vx2,
                    y: bk.y + dt * vy2,
                    z: bk.z + dt * vz2,
                    vx: vx2,
                    vy: vy2,
                    vz: vz2,
                    mass: bk.mass,
                }
            })
            .collect()
    }

    fn energy(bodies: &[Body]) -> f64 {
        bodies.iter().fold(0.0_f64, |acc, b| {
            let ke = 0.5 * b.mass * (b.vx * b.vx + b.vy * b.vy + b.vz * b.vz);
            let pos = b.x.abs() + b.y.abs() + b.z.abs();
            acc + ke + pos * 0.01
        })
    }

    pub fn run(initial: &[Body], steps: usize) -> i64 {
        let final_bodies = (0..steps).fold(initial.to_vec(), |bodies, _| step_once(&bodies, 0.01));
        let e = energy(&final_bodies);
        ((e * 1000.0).floor() as i64).rem_euclid(1_000_003)
    }
}

pub fn Test_NumNBody50FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let bodies = std::rc::Rc::new(test_num_n_body_50_ffi::mk_bodies(24));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_num_n_body_50_ffi::run(&bodies, count.max(0) as usize)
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
