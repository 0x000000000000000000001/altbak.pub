// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_vm_stack_machine_5000 {
    use std::rc::Rc;

    #[allow(dead_code)]
    #[derive(Clone, Copy)]
    pub enum Op {
        Push(i32),
        Add,
        Sub,
        Mul,
        Mod(i32),
        Dup,
        Swap,
        Load(usize),
        Store(usize),
        Jnz(usize),
        Halt,
    }

    enum Stack {
        Nil,
        Cons(i32, Rc<Stack>),
    }

    enum Step<S, R> {
        Loop(S),
        Done(R),
    }

    struct VmState {
        pc: usize,
        stack: Rc<Stack>,
        regs: [i32; 8],
    }

    pub fn build_program(iters: i32) -> Vec<Op> {
        vec![
            Op::Push(iters),
            Op::Store(0),
            Op::Push(1),
            Op::Store(1),
            Op::Push(2),
            Op::Store(2),
            Op::Push(0),
            Op::Store(3),
            // loop @ 8:
            Op::Load(1),
            Op::Load(2),
            Op::Add,
            Op::Mod(1_000_003),
            Op::Dup,
            Op::Load(3),
            Op::Add,
            Op::Mod(1_000_003),
            Op::Store(3),
            Op::Load(2),
            Op::Store(1),
            Op::Store(2),
            Op::Load(1),
            Op::Load(2),
            Op::Swap,
            Op::Sub,
            Op::Push(1_000_003),
            Op::Add,
            Op::Mod(1_000_003),
            Op::Load(3),
            Op::Add,
            Op::Mod(1_000_003),
            Op::Store(3),
            Op::Load(0),
            Op::Push(1),
            Op::Sub,
            Op::Dup,
            Op::Store(0),
            Op::Jnz(8),
            Op::Load(3),
            Op::Halt,
        ]
    }

    fn pop(stack: &Rc<Stack>) -> (i32, Rc<Stack>) {
        match stack.as_ref() {
            Stack::Cons(v, rest) => (*v, rest.clone()),
            Stack::Nil => (0, stack.clone()),
        }
    }

    fn peek(stack: &Stack) -> Option<i32> {
        match stack {
            Stack::Cons(v, _) => Some(*v),
            Stack::Nil => None,
        }
    }

    fn push(v: i32, stack: Rc<Stack>) -> Rc<Stack> {
        Rc::new(Stack::Cons(v, stack))
    }

    fn set_reg(regs: [i32; 8], idx: usize, val: i32) -> [i32; 8] {
        let mut next = regs;
        if idx < next.len() {
            next[idx] = val;
        }
        next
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

    pub fn run(prog: &[Op], count: i64) -> i64 {
        if count <= 0 {
            return 0;
        }
        let iters = count as i32;
        let init = VmState {
            pc: 0,
            stack: Rc::new(Stack::Nil),
            regs: [0; 8],
        };
        let res = tail_rec_m(
            |st| match prog.get(st.pc) {
                None => Step::Done(st.regs[3]),
                Some(&op) => match op {
                    Op::Halt => Step::Done(peek(&st.stack).unwrap_or(st.regs[3])),
                    Op::Push(v) => {
                        let pv = if st.pc == 0 { iters } else { v };
                        Step::Loop(VmState {
                            pc: st.pc + 1,
                            stack: push(pv, st.stack),
                            regs: st.regs,
                        })
                    }
                    Op::Add => {
                        let (b, s1) = pop(&st.stack);
                        let (a, s2) = pop(&s1);
                        Step::Loop(VmState {
                            pc: st.pc + 1,
                            stack: push(a.wrapping_add(b), s2),
                            regs: st.regs,
                        })
                    }
                    Op::Sub => {
                        let (b, s1) = pop(&st.stack);
                        let (a, s2) = pop(&s1);
                        Step::Loop(VmState {
                            pc: st.pc + 1,
                            stack: push(a.wrapping_sub(b), s2),
                            regs: st.regs,
                        })
                    }
                    Op::Mul => {
                        let (b, s1) = pop(&st.stack);
                        let (a, s2) = pop(&s1);
                        Step::Loop(VmState {
                            pc: st.pc + 1,
                            stack: push(a.wrapping_mul(b), s2),
                            regs: st.regs,
                        })
                    }
                    Op::Mod(m) => {
                        let (a, s1) = pop(&st.stack);
                        Step::Loop(VmState {
                            pc: st.pc + 1,
                            stack: push(a.rem_euclid(m), s1),
                            regs: st.regs,
                        })
                    }
                    Op::Dup => {
                        let a = peek(&st.stack).unwrap_or(0);
                        Step::Loop(VmState {
                            pc: st.pc + 1,
                            stack: push(a, st.stack),
                            regs: st.regs,
                        })
                    }
                    Op::Swap => {
                        let (b, s1) = pop(&st.stack);
                        let (a, s2) = pop(&s1);
                        Step::Loop(VmState {
                            pc: st.pc + 1,
                            stack: push(a, push(b, s2)),
                            regs: st.regs,
                        })
                    }
                    Op::Load(r) => {
                        let v = st.regs.get(r).copied().unwrap_or(0);
                        Step::Loop(VmState {
                            pc: st.pc + 1,
                            stack: push(v, st.stack),
                            regs: st.regs,
                        })
                    }
                    Op::Store(r) => {
                        let (v, s1) = pop(&st.stack);
                        Step::Loop(VmState {
                            pc: st.pc + 1,
                            stack: s1,
                            regs: set_reg(st.regs, r, v),
                        })
                    }
                    Op::Jnz(target) => {
                        let (v, s1) = pop(&st.stack);
                        Step::Loop(VmState {
                            pc: if v != 0 { target } else { st.pc + 1 },
                            stack: s1,
                            regs: st.regs,
                        })
                    }
                },
            },
            init,
        );
        res as i64
    }
}

pub fn Test_VmStackMachine5000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let prog = std::rc::Rc::new(ffi_impl_vm_stack_machine_5000::build_program(n as i32));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_vm_stack_machine_5000::run(&prog, count)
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
