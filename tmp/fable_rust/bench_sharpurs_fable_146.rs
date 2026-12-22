// Harness appended after Fable's generated BenchFable146.rs and generated_cases.
// Uses mimalloc global allocator and 1 GiB stack thread, matching bench_fable.rs.
mod polypurs_fable_146_benchmark {
    use super::generated_cases::{CORE_CASES, LIB_CASES};
    use fable_library_rust::Native_::Func1;
    use std::hint::black_box;
    use std::time::{Duration, Instant};

    pub struct CoreCase {
        pub key: &'static str,
        pub label: &'static str,
        pub act: fn(i32) -> i32,
        pub input: i32,
        pub expected: i32,
    }

    pub struct LibCase {
        pub key: &'static str,
        pub label: &'static str,
        pub prepare: fn() -> Func1<i32, i32>,
        pub expected: i32,
    }

    enum PreparedCase {
        Core(&'static CoreCase),
        Lib {
            meta: &'static LibCase,
            action: Func1<i32, i32>,
        },
    }

    impl PreparedCase {
        fn key(&self) -> &'static str {
            match self {
                PreparedCase::Core(c) => c.key,
                PreparedCase::Lib { meta, .. } => meta.key,
            }
        }

        fn label(&self) -> &'static str {
            match self {
                PreparedCase::Core(c) => c.label,
                PreparedCase::Lib { meta, .. } => meta.label,
            }
        }

        fn expected(&self) -> i32 {
            match self {
                PreparedCase::Core(c) => c.expected,
                PreparedCase::Lib { meta, .. } => meta.expected,
            }
        }

        #[inline(never)]
        fn run_once(&self) -> i32 {
            match self {
                PreparedCase::Core(c) => black_box((black_box(c.act))(black_box(c.input))),
                PreparedCase::Lib { action, .. } => {
                    let act = black_box(action);
                    black_box(act(black_box(0)))
                }
            }
        }

        #[inline(never)]
        fn run_batch(&self, iterations: u32) -> (Duration, i32) {
            let mut result = 0;
            match self {
                PreparedCase::Core(c) => {
                    let act = black_box(c.act);
                    let input = c.input;
                    let start = Instant::now();
                    for _ in 0..iterations {
                        result = black_box(act(black_box(input)));
                    }
                    (start.elapsed(), result)
                }
                PreparedCase::Lib { action, .. } => {
                    let act = black_box(action);
                    let start = Instant::now();
                    for _ in 0..iterations {
                        result = black_box(act(black_box(0)));
                    }
                    (start.elapsed(), result)
                }
            }
        }
    }

    fn check_result(case: &PreparedCase, result: i32) {
        assert_eq!(
            result,
            case.expected(),
            "Incorrect result for {} ({}): got {}, expected {}",
            case.label(),
            case.key(),
            result,
            case.expected()
        );
    }

    fn warmup(case: &PreparedCase) -> i32 {
        let result = case.run_once();
        check_result(case, result);
        result
    }

    fn bench(case: &PreparedCase) -> (f64, u32) {
        warmup(case);
        warmup(case);
        warmup(case);

        let mut iterations = 1u32;
        loop {
            let (elapsed, result) = case.run_batch(iterations);
            check_result(case, result);
            if elapsed >= Duration::from_millis(10) || iterations >= 16_777_216 {
                break;
            }
            iterations *= 2;
        }

        let mut best = Duration::MAX;
        for _ in 0..10 {
            let (elapsed, result) = case.run_batch(iterations);
            check_result(case, result);
            best = best.min(elapsed);
        }
        let us = best.as_secs_f64() * 1_000_000.0 / f64::from(iterations);
        (us, iterations)
    }

    fn json_escape(s: &str) -> String {
        let mut out = String::with_capacity(s.len() + 2);
        out.push('"');
        for ch in s.chars() {
            match ch {
                '"' => out.push_str("\\\""),
                '\\' => out.push_str("\\\\"),
                '\n' => out.push_str("\\n"),
                '\r' => out.push_str("\\r"),
                '\t' => out.push_str("\\t"),
                c => out.push(c),
            }
        }
        out.push('"');
        out
    }

    pub fn main() {
        let mut selected_keys: Vec<String> = Vec::new();
        let mut check_only = false;
        let mut json_output = false;
        let mut args = std::env::args().skip(1);
        while let Some(arg) = args.next() {
            match arg.as_str() {
                "--case" => {
                    let key = args.next().expect("--case requires a case key or label");
                    selected_keys.push(key);
                }
                "--check-only" => check_only = true,
                "--json" => json_output = true,
                other => {
                    eprintln!("Unknown argument: {other}");
                    std::process::exit(2);
                }
            }
        }

        let mut prepared: Vec<PreparedCase> = Vec::with_capacity(CORE_CASES.len() + LIB_CASES.len());
        let matches_filter = |key: &str, label: &str| -> bool {
            selected_keys.is_empty()
                || selected_keys.iter().any(|k| k == key || k == label)
        };

        for case in CORE_CASES {
            if matches_filter(case.key, case.label) {
                prepared.push(PreparedCase::Core(case));
            }
        }
        for case in LIB_CASES {
            if matches_filter(case.key, case.label) {
                let action = (case.prepare)();
                prepared.push(PreparedCase::Lib { meta: case, action });
            }
        }

        if prepared.is_empty() {
            eprintln!("No matching benchmark cases selected.");
            std::process::exit(2);
        }

        if check_only {
            for case in &prepared {
                let result = warmup(case);
                println!("OK {} [{}] = {}", case.label(), case.key(), result);
            }
            println!("VERIFIED {}/{}", prepared.len(), prepared.len());
            return;
        }

        // Global warm-up (3 passes across all selected cases)
        for _ in 0..3 {
            for case in &prepared {
                warmup(case);
            }
        }

        let mut results: Vec<(&'static str, &'static str, f64, u32, i32)> =
            Vec::with_capacity(prepared.len());
        for case in &prepared {
            let (us, iterations) = bench(case);
            results.push((case.label(), case.key(), us, iterations, case.expected()));
            if !json_output {
                println!(
                    "{}\t{:.6} us\t(iters={}, oracle={})",
                    case.label(),
                    us,
                    iterations,
                    case.expected()
                );
            }
        }

        if json_output {
            print!("{{\"benchmarks\":{{");
            for (idx, (label, _key, us, _iters, _exp)) in results.iter().enumerate() {
                if idx > 0 {
                    print!(",");
                }
                print!("{}:{:.6}", json_escape(label), us);
            }
            print!("}},\"iterations\":{{");
            for (idx, (label, _key, _us, iters, _exp)) in results.iter().enumerate() {
                if idx > 0 {
                    print!(",");
                }
                print!("{}:{}", json_escape(label), iters);
            }
            println!("}},\"count\":{}}}", results.len());
        } else {
            let total_ms: f64 = results.iter().map(|r| r.2).sum::<f64>() / 1000.0;
            println!("TOTAL ({} cases): {:.6} ms", results.len(), total_ms);
        }
    }
}

#[global_allocator]
static FABLE_BENCH_146_ALLOCATOR: mimalloc::MiMalloc = mimalloc::MiMalloc;

fn main() {
    std::thread::Builder::new()
        .name("benchmark-146".into())
        .stack_size(1024 * 1024 * 1024)
        .spawn(polypurs_fable_146_benchmark::main)
        .expect("benchmark thread")
        .join()
        .expect("benchmark completed");
}
