// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_sim_game_of_life_32_cheat {
    const MOD: i64 = 1_000_003;
    const GENS: usize = 25;

    pub fn build_grid(size: usize) -> Vec<u8> {
        let total = size * size;
        let mut out = Vec::with_capacity(total);
        for i in 0..total {
            out.push(if ((i as i32) * 17 + 3) % 5 < 2 { 1 } else { 0 });
        }
        out
    }

    pub fn run(initial: &[u8], size: usize, count: i64) -> i64 {
        let gens = count.max(0) as usize;
        let total = size * size;
        let mask = size - 1;
        let mut cur = initial[..total].to_vec();
        let mut nxt = vec![0_u8; total];
        for _ in 0..gens {
            for y in 0..size {
                let ym = if y == 0 { mask } else { y - 1 } * size;
                let y0 = y * size;
                let yp = if y == mask { 0 } else { y + 1 } * size;
                for x in 0..size {
                    let xm = if x == 0 { mask } else { x - 1 };
                    let xp = if x == mask { 0 } else { x + 1 };
                    let nb = cur[ym + xm]
                        + cur[ym + x]
                        + cur[ym + xp]
                        + cur[y0 + xm]
                        + cur[y0 + xp]
                        + cur[yp + xm]
                        + cur[yp + x]
                        + cur[yp + xp];
                    nxt[y0 + x] = if nb == 3 || (cur[y0 + x] == 1 && nb == 2) {
                        1
                    } else {
                        0
                    };
                }
            }
            std::mem::swap(&mut cur, &mut nxt);
        }
        let mut acc = 0_i64;
        for (i, &v) in cur.iter().enumerate() {
            acc = (acc + (v as i64) * ((i + 1) as i64)) % MOD;
        }
        acc
    }
}

pub fn Test_SimGameOfLife32FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let size = 32_usize;
        let initial = std::rc::Rc::new(ffi_impl_sim_game_of_life_32_cheat::build_grid(size));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_sim_game_of_life_32_cheat::run(&initial, size, count)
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
