// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_vm_stack_machine_5000_cheat {
    const VM_PUSH: u8 = 0;
    const VM_ADD: u8 = 1;
    const VM_SUB: u8 = 2;
    const VM_MUL: u8 = 3;
    const VM_MOD: u8 = 4;
    const VM_DUP: u8 = 5;
    const VM_SWAP: u8 = 6;
    const VM_LOAD: u8 = 7;
    const VM_STORE: u8 = 8;
    const VM_JNZ: u8 = 9;
    const VM_HALT: u8 = 10;

    #[derive(Clone, Copy)]
    pub struct VmOp {
        op: u8,
        arg: i32,
    }

    pub fn build_program(iters: i32) -> Vec<VmOp> {
        vec![
            VmOp { op: VM_PUSH, arg: iters },
            VmOp { op: VM_STORE, arg: 0 },
            VmOp { op: VM_PUSH, arg: 1 },
            VmOp { op: VM_STORE, arg: 1 },
            VmOp { op: VM_PUSH, arg: 2 },
            VmOp { op: VM_STORE, arg: 2 },
            VmOp { op: VM_PUSH, arg: 0 },
            VmOp { op: VM_STORE, arg: 3 },
            VmOp { op: VM_LOAD, arg: 1 },
            VmOp { op: VM_LOAD, arg: 2 },
            VmOp { op: VM_ADD, arg: 0 },
            VmOp { op: VM_MOD, arg: 1_000_003 },
            VmOp { op: VM_DUP, arg: 0 },
            VmOp { op: VM_LOAD, arg: 3 },
            VmOp { op: VM_ADD, arg: 0 },
            VmOp { op: VM_MOD, arg: 1_000_003 },
            VmOp { op: VM_STORE, arg: 3 },
            VmOp { op: VM_LOAD, arg: 2 },
            VmOp { op: VM_STORE, arg: 1 },
            VmOp { op: VM_STORE, arg: 2 },
            VmOp { op: VM_LOAD, arg: 1 },
            VmOp { op: VM_LOAD, arg: 2 },
            VmOp { op: VM_SWAP, arg: 0 },
            VmOp { op: VM_SUB, arg: 0 },
            VmOp { op: VM_PUSH, arg: 1_000_003 },
            VmOp { op: VM_ADD, arg: 0 },
            VmOp { op: VM_MOD, arg: 1_000_003 },
            VmOp { op: VM_LOAD, arg: 3 },
            VmOp { op: VM_ADD, arg: 0 },
            VmOp { op: VM_MOD, arg: 1_000_003 },
            VmOp { op: VM_STORE, arg: 3 },
            VmOp { op: VM_LOAD, arg: 0 },
            VmOp { op: VM_PUSH, arg: 1 },
            VmOp { op: VM_SUB, arg: 0 },
            VmOp { op: VM_DUP, arg: 0 },
            VmOp { op: VM_STORE, arg: 0 },
            VmOp { op: VM_JNZ, arg: 8 },
            VmOp { op: VM_LOAD, arg: 3 },
            VmOp { op: VM_HALT, arg: 0 },
        ]
    }

    pub fn run(prog: &[VmOp], count: i64) -> i64 {
        if count <= 0 {
            return 0;
        }
        let mut stack = [0_i32; 64];
        let mut regs = [0_i32; 8];
        let mut pc = 0_usize;
        let mut sp = 0_usize;
        let len = prog.len();
        while pc < len {
            let o = prog[pc];
            match o.op {
                VM_HALT => {
                    return if sp > 0 {
                        stack[sp - 1] as i64
                    } else {
                        regs[3] as i64
                    };
                }
                VM_PUSH => {
                    stack[sp] = if pc == 0 { count as i32 } else { o.arg };
                    sp += 1;
                    pc += 1;
                }
                VM_ADD => {
                    stack[sp - 2] = stack[sp - 2].wrapping_add(stack[sp - 1]);
                    sp -= 1;
                    pc += 1;
                }
                VM_SUB => {
                    stack[sp - 2] = stack[sp - 2].wrapping_sub(stack[sp - 1]);
                    sp -= 1;
                    pc += 1;
                }
                VM_MUL => {
                    stack[sp - 2] = stack[sp - 2].wrapping_mul(stack[sp - 1]);
                    sp -= 1;
                    pc += 1;
                }
                VM_MOD => {
                    stack[sp - 1] = stack[sp - 1].rem_euclid(o.arg);
                    pc += 1;
                }
                VM_DUP => {
                    stack[sp] = stack[sp - 1];
                    sp += 1;
                    pc += 1;
                }
                VM_SWAP => {
                    stack.swap(sp - 2, sp - 1);
                    pc += 1;
                }
                VM_LOAD => {
                    stack[sp] = regs[o.arg as usize];
                    sp += 1;
                    pc += 1;
                }
                VM_STORE => {
                    sp -= 1;
                    regs[o.arg as usize] = stack[sp];
                    pc += 1;
                }
                VM_JNZ => {
                    sp -= 1;
                    let v = stack[sp];
                    pc = if v != 0 { o.arg as usize } else { pc + 1 };
                }
                _ => pc += 1,
            }
        }
        regs[3] as i64
    }
}

pub fn Test_VmStackMachine5000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let prog = std::rc::Rc::new(ffi_impl_vm_stack_machine_5000_cheat::build_program(n as i32));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_vm_stack_machine_5000_cheat::run(&prog, count)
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
