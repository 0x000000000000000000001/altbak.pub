// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_geom_rect_sweep_500_cheat {
    const MOD: i64 = 1_000_003;

    #[derive(Clone, Copy)]
    pub struct REvent {
        x: i32,
        y1: usize,
        y2: usize,
        delta: i32,
    }

    pub fn build_events(rect_count: usize) -> Vec<REvent> {
        let mut out = Vec::with_capacity(rect_count * 2);
        for i in 0..rect_count {
            let ii = i as i32;
            let x1 = (ii * 37 + 11) % 420;
            let y1 = ((ii * 53 + 7) % 420) as usize;
            let w = 10 + (ii * 19 + 3) % 70;
            let h = (10 + (ii * 23 + 5) % 70) as usize;
            out.push(REvent {
                x: x1,
                y1,
                y2: y1 + h,
                delta: 1,
            });
            out.push(REvent {
                x: x1 + w,
                y1,
                y2: y1 + h,
                delta: -1,
            });
        }
        out
    }

    pub fn run(events: &[REvent], count: i64) -> i64 {
        let m = ((count.max(0) as usize) * 2).min(events.len());
        let mut sorted = events[..m].to_vec();
        sorted.sort_unstable_by_key(|e| e.x);
        let mut cover = [0_i32; 500];
        let mut prev_x = 0_i32;
        let mut active = 0_i64;
        let mut area = 0_i64;
        for ev in &sorted {
            area = (area + (ev.x - prev_x) as i64 * active) % MOD;
            for y in ev.y1..ev.y2 {
                let c = cover[y];
                let c2 = c + ev.delta;
                cover[y] = c2;
                if c == 0 && c2 > 0 {
                    active += 1;
                } else if c > 0 && c2 == 0 {
                    active -= 1;
                }
            }
            prev_x = ev.x;
        }
        area
    }
}

pub fn Test_GeomRectSweep500FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let events = std::rc::Rc::new(ffi_impl_geom_rect_sweep_500_cheat::build_events(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_geom_rect_sweep_500_cheat::run(&events, count)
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
