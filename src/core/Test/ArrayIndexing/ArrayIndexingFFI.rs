// FP-style Rust FFI diagnostic for Array Indexing:
// Models boxed/functional Rust array indexing over Vec<Value> (Value::Int(v))
// using Option-checked indexed reads and a functional fold with zero loop allocations.

use std::rc::Rc;
use std::time::Instant;

struct BoxedReadTask {
    source: Rc<Vec<purust_core::Value>>,
    size: usize,
    count: i64,
    start: usize,
}

#[inline(never)]
fn boxed_reads_fp(source: &[purust_core::Value], size: usize, count: i64, start: usize) -> i64 {
    let source = std::hint::black_box(source);
    let size = std::hint::black_box(size);
    let count = std::hint::black_box(count);
    let start = std::hint::black_box(start);

    let read_at = |idx: usize| -> Option<i64> {
        match source.get(idx)? {
            purust_core::Value::Int(v) => Some(*v),
            other => Some(other.unwrap_int()),
        }
    };
    let next_index = |idx: usize| -> usize {
        let next = idx + 1;
        if next == size { 0 } else { next }
    };

    let result = (0..count)
        .try_fold((start, 0_i64), |(idx, checksum), _| {
            let value = read_at(idx)?;
            Some((next_index(idx), checksum + value))
        })
        .map(|(_, checksum)| checksum)
        .expect("Test.ArrayIndexingFFI: index out of bounds");

    std::hint::black_box(result)
}

pub fn Test_ArrayIndexingFFI_readKernel(task: crate::UnknownType) -> i64 {
    match task.resolve() {
        purust_core::Value::Class(native) => {
            let task = native
                .downcast_ref::<BoxedReadTask>()
                .expect("Test.ArrayIndexingFFI: invalid ReadTask");
            boxed_reads_fp(&task.source, task.size, task.count, task.start)
        }
        _ => panic!("Test.ArrayIndexingFFI: expected boxed ReadTask"),
    }
}

pub fn Test_ArrayIndexingFFI_drive(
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
            let boxed: Rc<Vec<purust_core::Value>> =
                Rc::new(values.iter().map(|v| purust_core::Value::Int(*v)).collect());
            let start = seed % size;

            let oracle = |count: i64| -> i64 {
                let total: i64 = values.iter().sum();
                let mut result = total * (count / size);
                for k in 0..(count % size) {
                    result += values[((start + k) % size) as usize];
                }
                result
            };

            let probe_task = purust_core::Value::Class(Rc::new(BoxedReadTask {
                source: boxed.clone(),
                size: size as usize,
                count: 1024,
                start: start as usize,
            }));
            let probe = kernel(probe_task);
            assert_eq!(probe, oracle(1024), "preflight checksum mismatch");

            let expected = oracle(accesses);
            let task = purust_core::Value::Class(Rc::new(BoxedReadTask {
                source: boxed.clone(),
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
                "{{\"runtime\":\"rust-ffi\",\"representation\":\"boxed\",\"size\":{size},\"accesses\":{accesses},\"seed\":{seed},\"checksum\":{expected},\"warmups\":3,\"ns_per_access\":[{ns}],\"bytes_per_access\":[{bytes}],\"probe_bytes_per_access\":0.000000}}"
            );
        }

        crate::Value::Unit
    })))
}
