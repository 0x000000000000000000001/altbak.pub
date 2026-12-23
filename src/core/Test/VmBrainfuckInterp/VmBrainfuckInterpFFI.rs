// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_vm_brainfuck_interp {
    use std::rc::Rc;

    const MOD: i64 = 1_000_003;

    pub const BF_SOURCE: &str =
        "+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>.";

    #[derive(Clone, Copy)]
    enum Instr {
        IncPtr,
        DecPtr,
        IncByte,
        DecByte,
        Emit,
        JmpZ(usize),
        JmpNZ(usize),
    }

    enum List<T> {
        Nil,
        Cons(T, Rc<List<T>>),
    }

    struct Tape {
        left: Rc<List<i32>>,
        focus: i32,
        right: Rc<List<i32>>,
    }

    enum Step<S, R> {
        Loop(S),
        Done(R),
    }

    struct State {
        pc: usize,
        tape: Tape,
        acc: i64,
    }

    fn pop_list(list: &Rc<List<i32>>) -> (i32, Rc<List<i32>>) {
        match list.as_ref() {
            List::Cons(v, rest) => (*v, rest.clone()),
            List::Nil => (0, list.clone()),
        }
    }

    fn move_right(tape: Tape) -> Tape {
        let (next_focus, next_right) = pop_list(&tape.right);
        Tape {
            left: Rc::new(List::Cons(tape.focus, tape.left)),
            focus: next_focus,
            right: next_right,
        }
    }

    fn move_left(tape: Tape) -> Tape {
        let (next_focus, next_left) = pop_list(&tape.left);
        Tape {
            left: next_left,
            focus: next_focus,
            right: Rc::new(List::Cons(tape.focus, tape.right)),
        }
    }

    fn parse_bf(src: &str) -> Vec<Instr> {
        let tokens: Vec<char> = src
            .chars()
            .filter(|c| matches!(c, '>' | '<' | '+' | '-' | '.' | '[' | ']'))
            .collect();
        let (_, pairs) = tokens.iter().enumerate().fold(
            (Rc::new(List::Nil), Vec::<(usize, usize)>::new()),
            |(stk, mut pairs), (pos, &c)| match c {
                '[' => (Rc::new(List::Cons(pos, stk)), pairs),
                ']' => match stk.as_ref() {
                    List::Cons(open, rest) => {
                        pairs.push((*open, pos));
                        (rest.clone(), pairs)
                    }
                    List::Nil => (stk, pairs),
                },
                _ => (stk, pairs),
            },
        );
        let find_match = |pos: usize, is_open: bool| -> usize {
            pairs
                .iter()
                .find_map(|&(o, c)| {
                    if is_open && o == pos {
                        Some(c)
                    } else if !is_open && c == pos {
                        Some(o)
                    } else {
                        None
                    }
                })
                .unwrap_or(pos)
        };
        tokens
            .iter()
            .enumerate()
            .map(|(pos, &c)| match c {
                '>' => Instr::IncPtr,
                '<' => Instr::DecPtr,
                '+' => Instr::IncByte,
                '-' => Instr::DecByte,
                '.' => Instr::Emit,
                '[' => Instr::JmpZ(find_match(pos, true)),
                ']' => Instr::JmpNZ(find_match(pos, false)),
                _ => Instr::Emit,
            })
            .collect()
    }

    fn tail_rec_m<S, R, F>(f: F, initial: S) -> R
    where
        F: Fn(S) -> Step<S, R>,
    {
        let mut state = initial;
        loop {
            match f(state) {
                Step::Loop(next) => state = next,
                Step::Done(res) => return res,
            }
        }
    }

    fn exec_bf(code: &[Instr]) -> i64 {
        let nil = Rc::new(List::Nil);
        let init = State {
            pc: 0,
            tape: Tape {
                left: nil.clone(),
                focus: 0,
                right: nil,
            },
            acc: 0,
        };
        tail_rec_m(
            |st| match code.get(st.pc) {
                None => Step::Done(st.acc),
                Some(&instr) => match instr {
                    Instr::IncPtr => Step::Loop(State {
                        pc: st.pc + 1,
                        tape: move_right(st.tape),
                        acc: st.acc,
                    }),
                    Instr::DecPtr => Step::Loop(State {
                        pc: st.pc + 1,
                        tape: move_left(st.tape),
                        acc: st.acc,
                    }),
                    Instr::IncByte => Step::Loop(State {
                        pc: st.pc + 1,
                        tape: Tape {
                            focus: (st.tape.focus + 1).rem_euclid(256),
                            ..st.tape
                        },
                        acc: st.acc,
                    }),
                    Instr::DecByte => Step::Loop(State {
                        pc: st.pc + 1,
                        tape: Tape {
                            focus: (st.tape.focus + 255).rem_euclid(256),
                            ..st.tape
                        },
                        acc: st.acc,
                    }),
                    Instr::Emit => {
                        let next_acc = (st.acc * 31 + st.tape.focus as i64).rem_euclid(MOD);
                        Step::Loop(State {
                            pc: st.pc + 1,
                            tape: st.tape,
                            acc: next_acc,
                        })
                    }
                    Instr::JmpZ(target) => {
                        let next_pc = if st.tape.focus == 0 {
                            target + 1
                        } else {
                            st.pc + 1
                        };
                        Step::Loop(State {
                            pc: next_pc,
                            tape: st.tape,
                            acc: st.acc,
                        })
                    }
                    Instr::JmpNZ(target) => {
                        let next_pc = if st.tape.focus != 0 {
                            target + 1
                        } else {
                            st.pc + 1
                        };
                        Step::Loop(State {
                            pc: next_pc,
                            tape: st.tape,
                            acc: st.acc,
                        })
                    }
                },
            },
            init,
        )
    }

    pub fn run(src: &str, count: i64) -> i64 {
        let k = (count.max(0) as usize).min(src.len());
        exec_bf(&parse_bf(&src[..k]))
    }
}

pub fn Test_VmBrainfuckInterpFFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let src = std::rc::Rc::new(ffi_impl_vm_brainfuck_interp::BF_SOURCE.to_string());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_vm_brainfuck_interp::run(&src, count)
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
