// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_vm_brainfuck_interp_cheat {
    const MOD: i64 = 1_000_003;

    pub const BF_SOURCE: &str =
        "+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>.";

    fn run_once(src: &[u8]) -> i64 {
        let mut ops = [0_u8; 256];
        let mut jmp = [0_usize; 256];
        let mut stk = [0_usize; 64];
        let mut sp = 0_usize;
        let mut nops = 0_usize;
        for &c in src {
            match c {
                b'>' | b'<' | b'+' | b'-' | b'.' => {
                    ops[nops] = c;
                    nops += 1;
                }
                b'[' => {
                    stk[sp] = nops;
                    sp += 1;
                    ops[nops] = b'[';
                    nops += 1;
                }
                b']' => {
                    sp -= 1;
                    let o = stk[sp];
                    jmp[o] = nops;
                    jmp[nops] = o;
                    ops[nops] = b']';
                    nops += 1;
                }
                _ => {}
            }
        }
        let mut tape = [0_i32; 256];
        let mut pc = 0_usize;
        let mut dp = 0_usize;
        let mut acc = 0_i64;
        while pc < nops {
            match ops[pc] {
                b'>' => {
                    dp += 1;
                    pc += 1;
                }
                b'<' => {
                    dp -= 1;
                    pc += 1;
                }
                b'+' => {
                    tape[dp] = (tape[dp] + 1) & 255;
                    pc += 1;
                }
                b'-' => {
                    tape[dp] = (tape[dp] + 255) & 255;
                    pc += 1;
                }
                b'.' => {
                    acc = (acc * 31 + tape[dp] as i64) % MOD;
                    pc += 1;
                }
                b'[' => {
                    pc = if tape[dp] == 0 { jmp[pc] + 1 } else { pc + 1 };
                }
                b']' => {
                    pc = if tape[dp] != 0 { jmp[pc] + 1 } else { pc + 1 };
                }
                _ => pc += 1,
            }
        }
        acc
    }

    pub fn run(src: &[u8], count: i64) -> i64 {
        let k = (count.max(0) as usize).min(src.len());
        run_once(&src[..k])
    }
}

pub fn Test_VmBrainfuckInterpFFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let src = std::rc::Rc::new(ffi_impl_vm_brainfuck_interp_cheat::BF_SOURCE.as_bytes().to_vec());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_vm_brainfuck_interp_cheat::run(&src, count)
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
