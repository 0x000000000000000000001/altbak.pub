// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

#[derive(Clone, Copy)]
enum Op {
    Lit(i64),
    Neg(i64),
    Add(i64, i64),
    Sub(i64, i64),
    Mul(i64, i64),
    Select(i64, i64, i64),
}

fn mk_op(i: i64) -> Op {
    match i % 6 {
        0 => Op::Lit(i % 97),
        1 => Op::Neg(i % 53),
        2 => Op::Add(i % 41, i % 29),
        3 => Op::Sub(i % 83, i % 19),
        4 => Op::Mul(i % 17, (i % 13) + 1),
        _ => Op::Select(i % 3, i % 61, i % 37),
    }
}

fn eval_op(op: &Op) -> i64 {
    match *op {
        Op::Lit(x) => x,
        Op::Neg(x) => -x,
        Op::Add(a, b) => a + b,
        Op::Sub(a, b) => a - b,
        Op::Mul(a, b) => a * b,
        Op::Select(c, t, f) => {
            if c == 0 {
                t
            } else {
                f
            }
        }
    }
}

fn foldl<A, B, F>(f: F, initial: B, values: &[A]) -> B
where
    F: Fn(B, &A) -> B,
{
    let mut acc = initial;
    for value in values {
        acc = f(acc, value);
    }
    acc
}

pub fn Test_PurePatternMatch10000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let ops: std::rc::Rc<Vec<Op>> = std::rc::Rc::new((0..len).map(|i| mk_op(i as i64)).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &ops[..(count.max(0) as usize).min(ops.len())];
            foldl(|acc, op| acc + eval_op(op), 0_i64, slice)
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
