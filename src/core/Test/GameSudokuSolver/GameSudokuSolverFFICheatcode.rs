// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_game_sudoku_solver_cheat {
    const MOD: i64 = 1_000_003;

    pub const PUZZLES: [[i32; 81]; 3] = [
        [
            5, 3, 0, 0, 7, 0, 0, 0, 0, 6, 0, 0, 1, 9, 5, 0, 0, 0, 0, 9, 8, 0, 0, 0, 0, 6, 0, 8, 0,
            0, 0, 6, 0, 0, 0, 3, 4, 0, 0, 8, 0, 3, 0, 0, 1, 7, 0, 0, 0, 2, 0, 0, 0, 6, 0, 6, 0, 0,
            0, 0, 2, 8, 0, 0, 0, 0, 4, 1, 9, 0, 0, 5, 0, 0, 0, 0, 8, 0, 0, 7, 9,
        ],
        [
            0, 0, 0, 2, 6, 0, 7, 0, 1, 6, 8, 0, 0, 7, 0, 0, 9, 0, 1, 9, 0, 0, 0, 4, 5, 0, 0, 8, 2,
            0, 1, 0, 0, 0, 4, 0, 0, 0, 4, 6, 0, 2, 9, 0, 0, 0, 5, 0, 0, 0, 3, 0, 2, 8, 0, 0, 9, 3,
            0, 0, 0, 7, 4, 0, 4, 0, 0, 5, 0, 0, 3, 6, 7, 0, 3, 0, 1, 8, 0, 0, 0,
        ],
        [
            0, 2, 0, 6, 0, 8, 0, 0, 0, 5, 8, 0, 0, 0, 9, 7, 0, 0, 0, 0, 0, 0, 4, 0, 0, 0, 0, 3, 7,
            0, 0, 0, 0, 5, 0, 0, 6, 0, 0, 0, 0, 0, 0, 0, 4, 0, 0, 8, 0, 0, 0, 0, 1, 3, 0, 0, 0, 0,
            2, 0, 0, 0, 0, 0, 0, 9, 8, 0, 0, 0, 3, 6, 0, 0, 0, 3, 0, 6, 0, 9, 0,
        ],
    ];

    fn sud_bt(
        pos: usize,
        nemp: usize,
        bd: &mut [i32; 81],
        rows: &mut [u16; 9],
        cols: &mut [u16; 9],
        boxes: &mut [u16; 9],
        emp: &[usize; 81],
    ) -> bool {
        if pos >= nemp {
            return true;
        }
        let cell = emp[pos];
        let r = cell / 9;
        let c = cell % 9;
        let b = (r / 3) * 3 + (c / 3);
        let used = rows[r] | cols[c] | boxes[b];
        for d in 1..=9_i32 {
            let bit = 1_u16 << d;
            if (used & bit) != 0 {
                continue;
            }
            bd[cell] = d;
            rows[r] |= bit;
            cols[c] |= bit;
            boxes[b] |= bit;
            if sud_bt(pos + 1, nemp, bd, rows, cols, boxes, emp) {
                return true;
            }
            bd[cell] = 0;
            rows[r] &= !bit;
            cols[c] &= !bit;
            boxes[b] &= !bit;
        }
        false
    }

    pub fn run(puzzles: &[[i32; 81]], count: i64) -> i64 {
        let np = (count.max(0) as usize).min(puzzles.len());
        let mut acc = 0_i64;
        for puzzle in &puzzles[..np] {
            let mut bd = *puzzle;
            let mut rows = [0_u16; 9];
            let mut cols = [0_u16; 9];
            let mut boxes = [0_u16; 9];
            let mut emp = [0_usize; 81];
            let mut nemp = 0_usize;
            for i in 0..81 {
                if bd[i] == 0 {
                    emp[nemp] = i;
                    nemp += 1;
                } else {
                    let r = i / 9;
                    let c = i % 9;
                    let b = (r / 3) * 3 + (c / 3);
                    let bit = 1_u16 << bd[i];
                    rows[r] |= bit;
                    cols[c] |= bit;
                    boxes[b] |= bit;
                }
            }
            sud_bt(0, nemp, &mut bd, &mut rows, &mut cols, &mut boxes, &emp);
            let mut sc = 0_i64;
            for &v in &bd {
                sc = (sc * 11 + v as i64) % MOD;
            }
            acc = (acc * 31 + sc) % MOD;
        }
        acc
    }
}

pub fn Test_GameSudokuSolverFFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let k = (n.max(0) as usize).min(ffi_impl_game_sudoku_solver_cheat::PUZZLES.len());
        let puzzles = std::rc::Rc::new(ffi_impl_game_sudoku_solver_cheat::PUZZLES[..k].to_vec());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_game_sudoku_solver_cheat::run(&puzzles, count)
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
