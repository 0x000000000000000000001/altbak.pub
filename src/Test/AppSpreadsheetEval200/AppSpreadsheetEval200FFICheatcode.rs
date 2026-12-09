// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_app_spreadsheet_eval_200_ffi_cheatcode {
    fn ss_eval_cell(idx: usize, vals: &mut [i64], done: &mut [bool]) -> i64 {
        if done[idx] {
            return vals[idx];
        }
        let v = if idx < 20 {
            3 + ((idx as i64) * 11 + 5) % 47
        } else {
            match idx % 5 {
                0 => {
                    let a = ss_eval_cell(idx - 1, vals, done);
                    let b = (ss_eval_cell(idx - 7, vals, done) * 3) % 1_000_003;
                    (a + b) % 1_000_003
                }
                1 => {
                    let lo = idx.saturating_sub(8);
                    let mut s: i64 = 0;
                    for k in lo..idx {
                        s = (s + ss_eval_cell(k, vals, done)) % 1_000_003;
                    }
                    s
                }
                2 => {
                    let c = ss_eval_cell(idx - 3, vals, done);
                    if (c & 1) == 0 {
                        (ss_eval_cell(idx - 2, vals, done) + 11) % 1_000_003
                    } else {
                        (ss_eval_cell(idx - 5, vals, done) * 2) % 1_000_003
                    }
                }
                3 => {
                    let a = ss_eval_cell((idx * 3) % idx, vals, done);
                    let b = (ss_eval_cell(idx - 1, vals, done) + 1) % 1_000_003;
                    (a * b) % 1_000_003
                }
                _ => {
                    let lo = idx.saturating_sub(5);
                    let mut s: i64 = 0;
                    for k in lo..idx {
                        s = (s + ss_eval_cell(k, vals, done)) % 1_000_003;
                    }
                    (s + ss_eval_cell(idx - 9, vals, done)) % 1_000_003
                }
            }
        };
        vals[idx] = v;
        done[idx] = true;
        v
    }

    pub fn run(n: usize) -> i64 {
        let mut vals = vec![0_i64; n];
        let mut done = vec![false; n];
        let mut acc: i64 = 0;
        for i in 0..n {
            acc = (acc * 7 + ss_eval_cell(i, &mut vals, &mut done)) % 1_000_003;
        }
        acc
    }
}

pub fn Test_AppSpreadsheetEval200FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_app_spreadsheet_eval_200_ffi_cheatcode::run(count.max(0) as usize)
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
