// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_dsl_free_run_2000 {
    const MOD: i64 = 1_000_003;

    type Cont = Box<dyn FnOnce(i64) -> Free>;

    enum Cmd {
        GetState(Cont),
        PutState(i64, Box<Free>),
        EmitVal(i64, Box<Free>),
    }

    enum Free {
        Pure(i64),
        Impure(Cmd),
        Bind(Box<Free>, Cont),
    }

    enum ContStack {
        DoneK,
        PushK(Cont, Box<ContStack>),
    }

    fn bind_free<F>(m: Free, k: F) -> Free
    where
        F: FnOnce(i64) -> Free + 'static,
    {
        Free::Bind(Box::new(m), Box::new(k))
    }

    fn get_state() -> Free {
        Free::Impure(Cmd::GetState(Box::new(Free::Pure)))
    }

    fn put_state(s: i64) -> Free {
        Free::Impure(Cmd::PutState(s, Box::new(Free::Pure(s))))
    }

    fn emit_val(v: i64) -> Free {
        Free::Impure(Cmd::EmitVal(v, Box::new(Free::Pure(v))))
    }

    fn step_program(x: i64) -> Free {
        bind_free(get_state(), move |s| {
            let s_next = (s + x * 3 + 7).rem_euclid(MOD);
            bind_free(put_state(s_next), move |_| {
                if x.rem_euclid(4) == 0 {
                    emit_val(s_next)
                } else {
                    Free::Pure(s_next)
                }
            })
        })
    }

    fn build_chain(n: i64) -> Free {
        (0..n).fold(Free::Pure(0), |acc, i| {
            bind_free(acc, move |_| step_program(i))
        })
    }

    fn run_free(mut st: i64, mut em: i64, mut prog: Free) -> i64 {
        let mut stk = ContStack::DoneK;
        loop {
            match prog {
                Free::Pure(a) => match stk {
                    ContStack::DoneK => return (st * 7 + em).rem_euclid(MOD),
                    ContStack::PushK(k, rest) => {
                        prog = k(a);
                        stk = *rest;
                    }
                },
                Free::Bind(m, k) => {
                    stk = ContStack::PushK(k, Box::new(stk));
                    prog = *m;
                }
                Free::Impure(cmd) => match cmd {
                    Cmd::GetState(k) => {
                        prog = k(st);
                    }
                    Cmd::PutState(s, next) => {
                        st = s;
                        prog = *next;
                    }
                    Cmd::EmitVal(v, next) => {
                        em = (em * 31 + v).rem_euclid(MOD);
                        prog = *next;
                    }
                },
            }
        }
    }

    pub fn run(count: i64) -> i64 {
        let prog = build_chain(count.max(0));
        run_free(17, 0, prog)
    }
}

pub fn Test_DslFreeRun2000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_dsl_free_run_2000::run(count)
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
