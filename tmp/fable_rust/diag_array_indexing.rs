// Array Indexing diagnostic harness appended after Fable's generated DiagArrayIndexing.rs.
// Calls sharpurs's generated Test_ArrayIndexing_boxedReads (and nativeReads) compiled through Fable -> Rust.
mod polypurs_fable_array_indexing {
    use super::DiagArrayIndexing;
    use std::hint::black_box;
    use std::time::Instant;

    fn oracle(values: &[i64], size: i64, start: i64, count: i64) -> i64 {
        let total: i64 = values.iter().sum();
        let mut result = total * (count / size);
        for k in 0..(count % size) {
            result += values[((start + k) % size) as usize];
        }
        result
    }

    pub fn main() {
        let mut accesses: i32 = 1 << 23; // 8,388,608
        let mut batches: usize = 10;
        let mut seed: i32 = 5;
        let mut check_only = false;
        let mut json_output = false;

        let args: Vec<String> = std::env::args().collect();
        let mut i = 1;
        while i < args.len() {
            match args[i].as_str() {
                "-accesses" | "--accesses" => {
                    accesses = args[i + 1].parse().expect("accesses");
                    i += 2;
                }
                "-batches" | "--batches" => {
                    batches = args[i + 1].parse().expect("batches");
                    i += 2;
                }
                "-seed" | "--seed" => {
                    seed = args[i + 1].parse().expect("seed");
                    i += 2;
                }
                "--check-only" => {
                    check_only = true;
                    i += 1;
                }
                "--json" => {
                    json_output = true;
                    i += 1;
                }
                other => {
                    eprintln!("Unknown argument: {other}");
                    std::process::exit(2);
                }
            }
        }

        assert!(
            (16384..=1 << 23).contains(&accesses) && batches >= 3 && (0..=1000).contains(&seed),
            "invalid accesses, batches or seed"
        );

        let mut boxed_16384_us: Option<f64> = None;
        let mut boxed_16384_ns: Option<f64> = None;
        let mut details: Vec<String> = Vec::new();

        for size in [16i32, 1024, 16384] {
            let values: Vec<i64> = (0..size as i64)
                .map(|k| (k * 17 + (seed as i64) * 31) % 251 + 1)
                .collect();
            let start = seed % size;
            let boxed = DiagArrayIndexing::makeBoxedArray(size, seed);

            let probe_expected = oracle(&values, size as i64, start as i64, 1024);
            let probe = black_box(DiagArrayIndexing::runBoxedReads(
                black_box(boxed.clone()),
                black_box(size),
                black_box(1024),
                black_box(start),
            )) as i64;
            assert_eq!(probe, probe_expected, "preflight checksum mismatch at size={size}");

            let expected = oracle(&values, size as i64, start as i64, accesses as i64);

            if check_only {
                let got_boxed = black_box(DiagArrayIndexing::runBoxedReads(
                    black_box(boxed.clone()),
                    black_box(size),
                    black_box(accesses),
                    black_box(start),
                )) as i64;
                assert_eq!(got_boxed, expected, "boxed checksum mismatch at size={size}");
                let got_native = black_box(DiagArrayIndexing::runNativeReads(
                    black_box(boxed.clone()),
                    black_box(size),
                    black_box(accesses),
                    black_box(start),
                )) as i64;
                assert_eq!(got_native, expected, "native checksum mismatch at size={size}");
                println!("OK Array Indexing size={size} accesses={accesses} seed={seed} checksum={expected}");
                continue;
            }

            // 3 warmups
            for _ in 0..3 {
                let w = black_box(DiagArrayIndexing::runBoxedReads(
                    black_box(boxed.clone()),
                    black_box(size),
                    black_box(accesses),
                    black_box(start),
                )) as i64;
                assert_eq!(w, expected, "warm-up checksum mismatch at size={size}");
            }

            let mut ns_list: Vec<f64> = Vec::with_capacity(batches);
            let mut min_ns = f64::INFINITY;
            for _ in 0..batches {
                let begin = Instant::now();
                let sink = black_box(DiagArrayIndexing::runBoxedReads(
                    black_box(boxed.clone()),
                    black_box(size),
                    black_box(accesses),
                    black_box(start),
                )) as i64;
                let elapsed_ns = begin.elapsed().as_nanos() as f64;
                assert_eq!(sink, expected, "measured checksum mismatch at size={size}");
                let ns_per = elapsed_ns / (accesses as f64);
                if ns_per < min_ns {
                    min_ns = ns_per;
                }
                ns_list.push(ns_per);
            }

            let us = min_ns * (accesses as f64) / 1000.0;
            if size == 16384 {
                boxed_16384_ns = Some(min_ns);
                boxed_16384_us = Some(us);
            }
            let ns_str = ns_list
                .iter()
                .map(|v| format!("{v:.6}"))
                .collect::<Vec<_>>()
                .join(",");
            details.push(format!(
                "{{\"representation\":\"boxed\",\"size\":{size},\"accesses\":{accesses},\"seed\":{seed},\"checksum\":{expected},\"warmups\":3,\"ns_per_access\":[{ns_str}],\"min_ns_per_access\":{min_ns:.6},\"time_us\":{us:.6}}}"
            ));
        }

        if check_only {
            println!("VERIFIED Array Indexing 3/3 sizes");
            return;
        }

        let us = boxed_16384_us.expect("size=16384 missing");
        let ns = boxed_16384_ns.expect("size=16384 missing");
        if json_output {
            println!(
                "{{\"label\":\"Array Indexing\",\"time_us\":{us:.6},\"boxed_16384_ns_per_access\":{ns:.6},\"accesses\":{accesses},\"seed\":{seed},\"batches\":{batches},\"cases\":[{}]}}",
                details.join(",")
            );
        } else {
            println!("Array Indexing (boxed, size=16384, accesses={accesses}): {us:.6} us ({ns:.6} ns/access)");
        }
    }
}

#[global_allocator]
static FABLE_AI_ALLOCATOR: mimalloc::MiMalloc = mimalloc::MiMalloc;

fn main() {
    std::thread::Builder::new()
        .name("diag-array-indexing".into())
        .stack_size(1024 * 1024 * 1024)
        .spawn(polypurs_fable_array_indexing::main)
        .expect("diag thread")
        .join()
        .expect("diag completed");
}
