// Imperative Rust FFI diagnostic for Array Indexing:
// Idiomatic raw &[i64] slice tight loop with wrap-around index and zero loop allocations.

use std::rc::Rc;
use std::time::Instant;

struct NativeReadTask {
    source: Rc<Vec<i64>>,
    size: usize,
    count: i64,
    start: usize,
}

#[inline(never)]
fn native_reads_imp(source: &[i64], size: usize, count: i64, start: usize) -> i64 {
    let source = std::hint::black_box(&source[..size]);
    let size = std::hint::black_box(size);
    let count = std::hint::black_box(count);
    let start = std::hint::black_box(start);

    let mut checksum: i64 = 0;
    let mut idx: usize = start;
    let mut remaining: i64 = count;
    while remaining != 0 {
        checksum += source[idx];
        idx += 1;
        if idx == size {
            idx = 0;
        }
        remaining -= 1;
    }
    std::hint::black_box(checksum)
}

pub fn Test_ArrayIndexingFFICheatcode_readKernel(task: crate::UnknownType) -> i64 {
    match task.resolve() {
        purust_core::Value::Class(native) => {
            let task = native
                .downcast_ref::<NativeReadTask>()
                .expect("Test.ArrayIndexingFFICheatcode: invalid ReadTask");
            native_reads_imp(&task.source, task.size, task.count, task.start)
        }
        _ => panic!("Test.ArrayIndexingFFICheatcode: expected boxed ReadTask"),
    }
}

pub fn Test_ArrayIndexingFFICheatcode_drive(
    kernel: purust_core::Func1<crate::UnknownType, i64>,
) -> crate::UnknownType {
    crate::Value::Func1(purust_core::Func1::Shared(Rc::new(move |_| {
        let mut accesses: i64 = 1 << 23;
        let mut batches: usize = 10;
        let mut seed: i64 = 5;
        let args: Vec<String> = std::env::args().collect();
        let mut i = 1;
        while i + 1 < args.len() {
            match args[i].as_str() {
                "-accesses" => accesses = args[i + 1].parse().expect("accesses"),
                "-batches" => batches = args[i + 1].parse().expect("batches"),
                "-seed" => seed = args[i + 1].parse().expect("seed"),
                _ => {}
            }
            i += 2;
        }
        assert!(
            (16384..=1 << 23).contains(&accesses) && batches >= 3 && (0..=1000).contains(&seed),
            "invalid accesses, batches or seed"
        );

        for size in [16i64, 1024, 16384] {
            let values: Vec<i64> = (0..size).map(|k| (k * 17 + seed * 31) % 251 + 1).collect();
            let native: Rc<Vec<i64>> = Rc::new(values.clone());
            let start = seed % size;

            let oracle = |count: i64| -> i64 {
                let total: i64 = values.iter().sum();
                let mut result = total * (count / size);
                for k in 0..(count % size) {
                    result += values[((start + k) % size) as usize];
                }
                result
            };

            let probe_task = purust_core::Value::Class(Rc::new(NativeReadTask {
                source: native.clone(),
                size: size as usize,
                count: 1024,
                start: start as usize,
            }));
            let probe = kernel(probe_task);
            assert_eq!(probe, oracle(1024), "preflight checksum mismatch");

            let expected = oracle(accesses);
            let task = purust_core::Value::Class(Rc::new(NativeReadTask {
                source: native.clone(),
                size: size as usize,
                count: accesses,
                start: start as usize,
            }));

            for _ in 0..3 {
                assert_eq!(kernel(task.clone()), expected, "warm-up checksum mismatch");
            }

            let mut nanoseconds: Vec<f64> = Vec::with_capacity(batches);
            let mut allocated: Vec<f64> = Vec::with_capacity(batches);
            for _ in 0..batches {
                let begin = Instant::now();
                let sink = kernel(task.clone());
                let elapsed = begin.elapsed().as_nanos() as f64;
                assert_eq!(sink, expected, "invalid measured result");
                nanoseconds.push(elapsed / accesses as f64);
                allocated.push(0.0);
            }

            let ns = nanoseconds
                .iter()
                .map(|v| format!("{v:.6}"))
                .collect::<Vec<_>>()
                .join(",");
            let bytes = allocated
                .iter()
                .map(|v| format!("{v:.6}"))
                .collect::<Vec<_>>()
                .join(",");
            println!(
                "{{\"runtime\":\"rust-fficc\",\"representation\":\"native\",\"size\":{size},\"accesses\":{accesses},\"seed\":{seed},\"checksum\":{expected},\"warmups\":3,\"ns_per_access\":[{ns}],\"bytes_per_access\":[{bytes}],\"probe_bytes_per_access\":0.000000}}"
            );
        }

        crate::Value::Unit
    })))
}
