#![allow(dead_code, unused_imports, unused_mut, non_snake_case)]
extern crate self as purust_core;
#[derive(Clone)]
pub enum Func1<T> {
    Static(fn(T) -> T),
    Shared(std::rc::Rc<dyn Fn(T) -> T>),
}
#[derive(Clone)]
pub enum Value { Unit, Int(i64), Number(f64), Func1(Func1<Value>) }
impl Value {
    pub fn unwrap_func1(&self) -> Func1<Value> {
        match self { Self::Func1(f) => f.clone(), _ => panic!("expected Effect closure") }
    }
    pub fn unwrap_int(&self) -> i64 {
        match self { Self::Int(value) => *value, _ => panic!("expected integer result") }
    }
}
pub type UnknownType = Value;
mod bench { include!("BENCH_PATH"); }
fn main() {
    let mut previous = 0.0;
    let mut fractional = false;
    for _ in 0..100 {
        let value = bench::benchNow();
        assert!(value.is_finite() && value >= previous);
        fractional |= value.fract() != 0.0;
        previous = value;
    }
    assert!(fractional, "clock truncated all sub-microsecond values");
    let Value::Number(value) = bench::opaque(Value::Number(123.0)) else { panic!() };
    assert_eq!(value, 123.0);
    assert_eq!(bench::formatNumber(0.125), "0.125000");
    let calls = std::rc::Rc::new(std::cell::Cell::new(0));
    let counter = calls.clone();
    let action = Value::Func1(Func1::Shared(std::rc::Rc::new(move |unit| {
        assert!(matches!(unit, Value::Unit));
        counter.set(counter.get() + 1);
        Value::Int(7)
    })));
    let elapsed = bench::measureBatch(3, 7, action.clone());
    assert!(elapsed.is_finite() && elapsed >= 0.0);
    assert_eq!(calls.get(), 3, "a batch must execute exactly its requested calls");
    let elapsed2 = bench::measureBatch(3, 7, action);
    assert!(elapsed2.is_finite() && elapsed2 >= 0.0);
    assert_eq!(calls.get(), 6, "reusing an Effect must rerun all calls");
    // Also verify Func1::Static branch in measureBatch.
    fn static_action(unit: Value) -> Value {
        assert!(matches!(unit, Value::Unit));
        Value::Int(42)
    }
    let elapsed_static = bench::measureBatch(2, 42, Value::Func1(Func1::Static(static_action)));
    assert!(elapsed_static.is_finite() && elapsed_static >= 0.0);
    println!("PASS Rust monotonic fractional clock, numeric Effect batch and opaque barrier contract");
}
