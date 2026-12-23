// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_game_sudoku_solver {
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

    #[derive(Clone, Copy)]
    struct State {
        board: [i32; 81],
        rows: [u16; 9],
        cols: [u16; 9],
        boxes: [u16; 9],
    }

    fn box_of(r: usize, c: usize) -> usize {
        (r / 3) * 3 + (c / 3)
    }

    fn place(st: State, cell: usize, r: usize, c: usize, b: usize, d: i32, bit: u16) -> State {
        let mut next = st;
        next.board[cell] = d;
        next.rows[r] |= bit;
        next.cols[c] |= bit;
        next.boxes[b] |= bit;
        next
    }

    fn backtrack(empties: &[usize], st: State) -> Option<[i32; 81]> {
        match empties.split_first() {
            None => Some(st.board),
            Some((&cell, rest)) => {
                let r = cell / 9;
                let c = cell % 9;
                let b = box_of(r, c);
                let used = st.rows[r] | st.cols[c] | st.boxes[b];
                (1..=9_i32).find_map(|d| {
                    let bit = 1_u16 << d;
                    if (used & bit) != 0 {
                        None
                    } else {
                        backtrack(rest, place(st, cell, r, c, b, d, bit))
                    }
                })
            }
        }
    }

    fn solve_sudoku(puzzle: &[i32; 81]) -> i64 {
        let init = State {
            board: *puzzle,
            rows: [0; 9],
            cols: [0; 9],
            boxes: [0; 9],
        };
        let (st, empties) = puzzle.iter().enumerate().fold(
            (init, Vec::new()),
            |(st, mut emp), (idx, &v)| {
                if v == 0 {
                    emp.push(idx);
                    (st, emp)
                } else {
                    let r = idx / 9;
                    let c = idx % 9;
                    let b = box_of(r, c);
                    let bit = 1_u16 << v;
                    (place(st, idx, r, c, b, v, bit), emp)
                }
            },
        );
        let solved = backtrack(&empties, st).unwrap_or(*puzzle);
        solved.iter().fold(0_i64, |acc, &v| (acc * 11 + v as i64).rem_euclid(MOD))
    }

    pub fn run(puzzles: &[[i32; 81]], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(puzzles.len());
        puzzles[..k]
            .iter()
            .fold(0_i64, |acc, p| (acc * 31 + solve_sudoku(p)).rem_euclid(MOD))
    }
}

pub fn Test_GameSudokuSolverFFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let k = (n.max(0) as usize).min(ffi_impl_game_sudoku_solver::PUZZLES.len());
        let puzzles = std::rc::Rc::new(ffi_impl_game_sudoku_solver::PUZZLES[..k].to_vec());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_game_sudoku_solver::run(&puzzles, count)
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
