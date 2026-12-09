// JSON to Typed AST diagnostic harness appended after Fable's generated DiagJsonTypedAst.rs.
// Drives sharpurs-compiled Test.JsonTypedAst + PureScript.Backend.Optimizer.CoreFn.Json + Argonaut
// through Fable -> Rust, validates all 12/12 BIT-FOR-BIT SHA-256 against expected.json, and measures parse/decode/combined.
mod altbak_fable_json_typed_ast {
    use super::DiagJsonTypedAst;
    use fable_library_rust::Native_::{Any, LrcPtr};
    use fable_library_rust::String_::{fromSlice, string as FableStr};
    use flate2::read::GzDecoder;
    use serde_json::Value;
    use std::hint::black_box;
    use std::io::Read;
    use std::time::Instant;

    const SHA256_K: [u32; 64] = [
        0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
        0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
        0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
        0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
        0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
        0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
        0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
        0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
    ];

    fn sha256_hex(input: &[u8]) -> String {
        let mut state: [u32; 8] = [
            0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
            0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
        ];
        let mut msg = input.to_vec();
        let bit_len = (input.len() as u64) * 8;
        msg.push(0x80);
        while msg.len() % 64 != 56 {
            msg.push(0);
        }
        msg.extend_from_slice(&bit_len.to_be_bytes());
        for chunk in msg.chunks_exact(64) {
            let mut w = [0u32; 64];
            for i in 0..16 {
                w[i] = u32::from_be_bytes([
                    chunk[4 * i],
                    chunk[4 * i + 1],
                    chunk[4 * i + 2],
                    chunk[4 * i + 3],
                ]);
            }
            for i in 16..64 {
                let s0 = w[i - 15].rotate_right(7) ^ w[i - 15].rotate_right(18) ^ (w[i - 15] >> 3);
                let s1 = w[i - 2].rotate_right(17) ^ w[i - 2].rotate_right(19) ^ (w[i - 2] >> 10);
                w[i] = w[i - 16].wrapping_add(s0).wrapping_add(w[i - 7]).wrapping_add(s1);
            }
            let mut v = state;
            for i in 0..64 {
                let s1 = v[4].rotate_right(6) ^ v[4].rotate_right(11) ^ v[4].rotate_right(25);
                let ch = (v[4] & v[5]) ^ (!v[4] & v[6]);
                let t1 = v[7].wrapping_add(s1).wrapping_add(ch).wrapping_add(SHA256_K[i]).wrapping_add(w[i]);
                let s0 = v[0].rotate_right(2) ^ v[0].rotate_right(13) ^ v[0].rotate_right(22);
                let maj = (v[0] & v[1]) ^ (v[0] & v[2]) ^ (v[1] & v[2]);
                let t2 = s0.wrapping_add(maj);
                v[7] = v[6];
                v[6] = v[5];
                v[5] = v[4];
                v[4] = v[3].wrapping_add(t1);
                v[3] = v[2];
                v[2] = v[1];
                v[1] = v[0];
                v[0] = t1.wrapping_add(t2);
            }
            for i in 0..8 {
                state[i] = state[i].wrapping_add(v[i]);
            }
        }
        state.iter().map(|word| format!("{word:08x}")).collect()
    }

    fn write_canonical_string(s: &str, out: &mut String) {
        let quoted = serde_json::to_string(s).expect("quote string");
        for ch in quoted.chars() {
            match ch {
                '<' => out.push_str("\\u003c"),
                '>' => out.push_str("\\u003e"),
                '&' => out.push_str("\\u0026"),
                '\u{2028}' => out.push_str("\\u2028"),
                '\u{2029}' => out.push_str("\\u2029"),
                other => out.push(other),
            }
        }
    }

    fn write_canonical(val: &Value, out: &mut String) {
        match val {
            Value::Null => out.push_str("null"),
            Value::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
            Value::Number(n) => {
                let f = n.as_f64().expect("finite json number");
                if !f.is_finite() {
                    out.push_str("null");
                } else if f == 0.0 {
                    out.push('0');
                } else {
                    let mut buf = ryu_js::Buffer::new();
                    out.push_str(buf.format_finite(f));
                }
            }
            Value::String(s) => write_canonical_string(s, out),
            Value::Array(arr) => {
                out.push('[');
                for (i, item) in arr.iter().enumerate() {
                    if i > 0 {
                        out.push(',');
                    }
                    write_canonical(item, out);
                }
                out.push(']');
            }
            Value::Object(map) => {
                let mut entries: Vec<(&String, &Value)> = map.iter().collect();
                entries.sort_by(|(a, _), (b, _)| a.cmp(b));
                out.push('{');
                for (i, (k, v)) in entries.into_iter().enumerate() {
                    if i > 0 {
                        out.push(',');
                    }
                    write_canonical_string(k, out);
                    out.push(':');
                    write_canonical(v, out);
                }
                out.push('}');
            }
        }
    }

    fn canonical_json_hash(raw: &str) -> String {
        let val: Value = serde_json::from_str(raw)
            .unwrap_or_else(|e| panic!("canonical_json_hash: invalid JSON: {e}; snippet={:?}", &raw[..raw.len().min(200)]));
        let mut canonical = String::with_capacity(raw.len());
        write_canonical(&val, &mut canonical);
        sha256_hex(canonical.as_bytes())
    }

    fn read_corpus_text(path: &str) -> String {
        if path.ends_with(".gz") {
            let file = std::fs::File::open(path)
                .unwrap_or_else(|e| panic!("Cannot open corpus {path}: {e}"));
            let mut dec = GzDecoder::new(file);
            let mut out = String::new();
            dec.read_to_string(&mut out)
                .unwrap_or_else(|e| panic!("Cannot decompress corpus {path}: {e}"));
            out
        } else {
            std::fs::read_to_string(path)
                .unwrap_or_else(|e| panic!("Cannot read corpus {path}: {e}"))
        }
    }

    pub fn main() {
        let mut corpus_path = String::from(
            "/Users/0x1/Documents/htdocs/altbak.pub-purust/test/fixtures/json-typed-ast/tast-corpus.json.gz",
        );
        let mut expected_path = String::from(
            "/Users/0x1/Documents/htdocs/altbak.pub-purust/test/fixtures/json-typed-ast/expected.json",
        );
        let mut check_only = false;
        let mut json_output = false;

        let args: Vec<String> = std::env::args().collect();
        let mut i = 1;
        while i < args.len() {
            match args[i].as_str() {
                "--corpus" => {
                    corpus_path = args[i + 1].clone();
                    i += 2;
                }
                "--expected" => {
                    expected_path = args[i + 1].clone();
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

        let corpus_raw = read_corpus_text(&corpus_path);
        let expected_raw = std::fs::read_to_string(&expected_path)
            .unwrap_or_else(|e| panic!("Cannot read expected {expected_path}: {e}"));

        let corpus_val: Value = serde_json::from_str(&corpus_raw).expect("parse corpus JSON");
        let expected_val: Value = serde_json::from_str(&expected_raw).expect("parse expected.json");

        let entries = corpus_val.as_array().expect("corpus array");
        let exp_fps: Vec<String> = expected_val["fingerprints"]
            .as_array()
            .expect("expected fingerprints")
            .iter()
            .map(|v| v.as_str().unwrap().to_string())
            .collect();
        let exp_json_fps: Vec<String> = expected_val["json_fingerprints"]
            .as_array()
            .expect("expected json_fingerprints")
            .iter()
            .map(|v| v.as_str().unwrap().to_string())
            .collect();

        assert_eq!(entries.len(), exp_fps.len(), "corpus module count mismatch");

        let mut names: Vec<String> = Vec::with_capacity(entries.len());
        let mut texts: Vec<FableStr> = Vec::with_capacity(entries.len());
        let mut indices: Vec<usize> = Vec::new();
        for (idx, entry) in entries.iter().enumerate() {
            let name = entry["name"].as_str().expect("entry.name").to_string();
            let contents = entry["contents"].as_str().expect("entry.contents");
            let bench = entry.get("benchmark").and_then(|v| v.as_bool()).unwrap_or(true);
            if bench {
                indices.push(idx);
            }
            names.push(name);
            texts.push(fromSlice(contents));
        }

        // Validate ALL 12/12 modules (parse, decode, decodeText) bit-for-bit against expected.json
        let mut parsed: Vec<LrcPtr<dyn Any>> = Vec::with_capacity(entries.len());
        for idx in 0..entries.len() {
            let j = DiagJsonTypedAst::parse(texts[idx].clone());
            let j_str = DiagJsonTypedAst::stringify(j.clone());
            let j_hash = canonical_json_hash(j_str.as_str());
            assert_eq!(
                j_hash, exp_json_fps[idx],
                "JSON parse fingerprint mismatch for module {} ({})",
                idx, names[idx]
            );

            let d = DiagJsonTypedAst::decode(j.clone());
            let d_str = DiagJsonTypedAst::fingerprint(d);
            let d_hash = canonical_json_hash(d_str.as_str());
            assert_eq!(
                d_hash, exp_fps[idx],
                "JSON Typed AST decode fingerprint mismatch for module {} ({})",
                idx, names[idx]
            );

            let dt = DiagJsonTypedAst::decodeText(texts[idx].clone());
            let dt_str = DiagJsonTypedAst::fingerprint(dt);
            let dt_hash = canonical_json_hash(dt_str.as_str());
            assert_eq!(
                dt_hash, exp_fps[idx],
                "JSON Typed AST decodeText fingerprint mismatch for module {} ({})",
                idx, names[idx]
            );

            if check_only {
                println!("OK JSON to Typed AST [{:02}/{}] {} sha256={}", idx + 1, entries.len(), names[idx], d_hash);
            }
            parsed.push(j);
        }

        if check_only {
            println!("VERIFIED JSON to Typed AST {}/{} BIT-FOR-BIT SHA-256", entries.len(), entries.len());
            return;
        }

        let warmups = 2usize;
        let samples = 5usize;
        let mut phase_json_parts: Vec<String> = Vec::new();
        let mut combined_min_us = 0.0f64;

        for phase in ["parse", "decode", "combined"] {
            let mut sample_times: Vec<f64> = Vec::with_capacity(samples);
            let mut best = f64::INFINITY;
            for pass in 0..(warmups + samples) {
                let mut results: Vec<LrcPtr<dyn Any>> = Vec::with_capacity(indices.len());
                let start = Instant::now();
                for &idx in &indices {
                    let res = match phase {
                        "parse" => black_box(DiagJsonTypedAst::parse(black_box(texts[idx].clone()))),
                        "decode" => black_box(DiagJsonTypedAst::decode(black_box(parsed[idx].clone()))),
                        _ => black_box(DiagJsonTypedAst::decodeText(black_box(texts[idx].clone()))),
                    };
                    results.push(res);
                }
                let elapsed_us = start.elapsed().as_nanos() as f64 / 1000.0;

                // Validate outside timed window
                for (slot, res) in results.iter().enumerate() {
                    let idx = indices[slot];
                    let (raw, want) = if phase == "parse" {
                        (DiagJsonTypedAst::stringify(res.clone()), &exp_json_fps[idx])
                    } else {
                        (DiagJsonTypedAst::fingerprint(res.clone()), &exp_fps[idx])
                    };
                    let got = canonical_json_hash(raw.as_str());
                    assert_eq!(&got, want, "Unstable {phase} output for {}", names[idx]);
                }
                drop(results);

                if pass >= warmups {
                    if elapsed_us < best {
                        best = elapsed_us;
                    }
                    sample_times.push(elapsed_us);
                }
            }
            if phase == "combined" {
                combined_min_us = best;
            }
            let samples_str = sample_times
                .iter()
                .map(|t| format!("{{\"time_us\":{t:.6}}}"))
                .collect::<Vec<_>>()
                .join(",");
            phase_json_parts.push(format!(
                "\"{phase}\":{{\"samples\":[{samples_str}],\"time_us\":{best:.6}}}"
            ));
        }

        if json_output {
            println!(
                "{{\"label\":\"JSON to Typed AST\",\"time_us\":{combined_min_us:.6},\"modules\":{},\"timed_cases\":{},\"phases\":{{{}}}}}",
                entries.len(),
                indices.len(),
                phase_json_parts.join(",")
            );
        } else {
            println!(
                "JSON to Typed AST (combined min across {samples} samples, {} timed cases): {combined_min_us:.6} us",
                indices.len()
            );
        }
    }
}

#[global_allocator]
static FABLE_JTA_ALLOCATOR: mimalloc::MiMalloc = mimalloc::MiMalloc;

fn main() {
    std::thread::Builder::new()
        .name("diag-json-typed-ast".into())
        .stack_size(1024 * 1024 * 1024)
        .spawn(altbak_fable_json_typed_ast::main)
        .expect("diag thread")
        .join()
        .expect("diag completed");
}
