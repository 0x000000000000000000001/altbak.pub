use crate::UnknownType;

pub fn benchNow() -> f64 {
    static EPOCH: std::sync::OnceLock<std::time::Instant> = std::sync::OnceLock::new();
    let elapsed = EPOCH.get_or_init(std::time::Instant::now).elapsed();
    elapsed.as_secs_f64() * 1_000_000.0
}

#[inline(always)]
pub fn opaque(a0: UnknownType) -> UnknownType {
    std::hint::black_box(a0)
}

pub fn formatNumber(n: f64) -> String {
    format!("{:.6}", n)
}

pub fn measureBatch(iterations: i64, expected: i64, action: UnknownType) -> f64 {
    let act = std::hint::black_box(action).unwrap_func1();
    let mut result = 0;
    let start = std::time::Instant::now();
    match &act {
        purust_core::Func1::Static(f) => {
            for _ in 0..iterations {
                result = std::hint::black_box(f(crate::Value::Unit).unwrap_int());
            }
        }
        purust_core::Func1::Shared(f) => {
            for _ in 0..iterations {
                result = std::hint::black_box(f(crate::Value::Unit).unwrap_int());
            }
        }
    }
    let elapsed = start.elapsed().as_secs_f64() * 1_000_000.0;
    assert_eq!(result, expected, "Unstable benchmark result");
    elapsed / iterations as f64
}
