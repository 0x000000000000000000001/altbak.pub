// Timing, fixture-loading, and oracle-verification harness appended after
// Fable's generated NativeDiagnostics.rs at the crate root.
// All benchmark computation (array loops, JSON parsing, typed decoding,
// CoreFn+TAST type-table resolution + usage validation, canonical JSON
// fingerprint serialization) executes in F#-compiled Rust from NativeDiagnostics.
mod polypurs_fable_diagnostics {
    use super::NativeDiagnostics;
    use fable_library_rust::String_::{fromSlice, string as FableString};
    use std::fs;
    use std::hint::black_box;
    use std::time::Instant;

    // ------------------------------------------------------------------------
    // Self-contained FIPS 180-4 SHA-256 (zero external crate dependencies)
    // ------------------------------------------------------------------------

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

    fn sha256_hex(data: &[u8]) -> String {
        let mut h: [u32; 8] = [
            0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
            0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
        ];
        let bit_len = (data.len() as u64).wrapping_mul(8);
        let mut padded = Vec::with_capacity(((data.len() + 9 + 63) / 64) * 64);
        padded.extend_from_slice(data);
        padded.push(0x80);
        while (padded.len() % 64) != 56 {
            padded.push(0);
        }
        padded.extend_from_slice(&bit_len.to_be_bytes());

        let mut w = [0u32; 64];
        for chunk in padded.chunks_exact(64) {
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
            let [mut a, mut b, mut c, mut d, mut e, mut f, mut g, mut hh] = h;
            for i in 0..64 {
                let s1 = e.rotate_right(6) ^ e.rotate_right(11) ^ e.rotate_right(25);
                let ch = (e & f) ^ ((!e) & g);
                let temp1 = hh
                    .wrapping_add(s1)
                    .wrapping_add(ch)
                    .wrapping_add(SHA256_K[i])
                    .wrapping_add(w[i]);
                let s0 = a.rotate_right(2) ^ a.rotate_right(13) ^ a.rotate_right(22);
                let maj = (a & b) ^ (a & c) ^ (b & c);
                let temp2 = s0.wrapping_add(maj);

                hh = g;
                g = f;
                f = e;
                e = d.wrapping_add(temp1);
                d = c;
                c = b;
                b = a;
                a = temp1.wrapping_add(temp2);
            }
            h[0] = h[0].wrapping_add(a);
            h[1] = h[1].wrapping_add(b);
            h[2] = h[2].wrapping_add(c);
            h[3] = h[3].wrapping_add(d);
            h[4] = h[4].wrapping_add(e);
            h[5] = h[5].wrapping_add(f);
            h[6] = h[6].wrapping_add(g);
            h[7] = h[7].wrapping_add(hh);
        }

        const HEX: &[u8; 16] = b"0123456789abcdef";
        let mut out = String::with_capacity(64);
        for word in h {
            for byte in word.to_be_bytes() {
                out.push(HEX[(byte >> 4) as usize] as char);
                out.push(HEX[(byte & 0x0f) as usize] as char);
            }
        }
        out
    }

    // ------------------------------------------------------------------------
    // Minimal fixture JSON reader (ONLY used outside timing to read corpus/oracle files)
    // ------------------------------------------------------------------------

    #[derive(Debug)]
    enum FixtureJson {
        Null,
        Bool(bool),
        Num(f64),
        Str(String),
        Arr(Vec<FixtureJson>),
        Obj(Vec<(String, FixtureJson)>),
    }

    impl FixtureJson {
        fn as_array(&self) -> &[FixtureJson] {
            match self {
                FixtureJson::Arr(items) => items,
                _ => panic!("Fixture JSON: expected array"),
            }
        }
        fn as_str(&self) -> &str {
            match self {
                FixtureJson::Str(s) => s.as_str(),
                _ => panic!("Fixture JSON: expected string"),
            }
        }
        fn as_bool(&self) -> bool {
            match self {
                FixtureJson::Bool(b) => *b,
                _ => panic!("Fixture JSON: expected bool"),
            }
        }
        fn as_usize(&self) -> usize {
            match self {
                FixtureJson::Num(n) => *n as usize,
                _ => panic!("Fixture JSON: expected number"),
            }
        }
        fn get(&self, key: &str) -> Option<&FixtureJson> {
            match self {
                FixtureJson::Obj(fields) => {
                    fields.iter().rev().find(|(k, _)| k == key).map(|(_, v)| v)
                }
                _ => panic!("Fixture JSON: expected object"),
            }
        }
    }

    struct FixtureParser<'a> {
        bytes: &'a [u8],
        pos: usize,
    }

    impl<'a> FixtureParser<'a> {
        fn new(text: &'a str) -> Self {
            Self { bytes: text.as_bytes(), pos: 0 }
        }
        fn skip_ws(&mut self) {
            while self.pos < self.bytes.len() {
                match self.bytes[self.pos] {
                    b' ' | b'\t' | b'\n' | b'\r' => self.pos += 1,
                    _ => break,
                }
            }
        }
        fn parse_hex4(&mut self) -> u32 {
            let mut v = 0u32;
            for _ in 0..4 {
                let b = self.bytes[self.pos];
                self.pos += 1;
                let d = match b {
                    b'0'..=b'9' => (b - b'0') as u32,
                    b'a'..=b'f' => (b - b'a' + 10) as u32,
                    b'A'..=b'F' => (b - b'A' + 10) as u32,
                    _ => panic!("Fixture JSON: bad hex"),
                };
                v = (v << 4) | d;
            }
            v
        }
        fn parse_string(&mut self) -> String {
            assert_eq!(self.bytes[self.pos], b'"');
            self.pos += 1;
            let start = self.pos;
            while self.pos < self.bytes.len() && self.bytes[self.pos] != b'"' && self.bytes[self.pos] != b'\\' {
                self.pos += 1;
            }
            if self.pos < self.bytes.len() && self.bytes[self.pos] == b'"' {
                let s = std::str::from_utf8(&self.bytes[start..self.pos])
                    .expect("valid utf8")
                    .to_owned();
                self.pos += 1;
                return s;
            }
            let mut out = String::from(
                std::str::from_utf8(&self.bytes[start..self.pos]).expect("valid utf8"),
            );
            while self.pos < self.bytes.len() {
                let b = self.bytes[self.pos];
                if b == b'"' {
                    self.pos += 1;
                    return out;
                }
                if b == b'\\' {
                    self.pos += 1;
                    let esc = self.bytes[self.pos];
                    self.pos += 1;
                    match esc {
                        b'"' => out.push('"'),
                        b'\\' => out.push('\\'),
                        b'/' => out.push('/'),
                        b'b' => out.push('\u{0008}'),
                        b'f' => out.push('\u{000c}'),
                        b'n' => out.push('\n'),
                        b'r' => out.push('\r'),
                        b't' => out.push('\t'),
                        b'u' => {
                            let cu = self.parse_hex4();
                            if (0xD800..=0xDBFF).contains(&cu) {
                                assert_eq!(self.bytes[self.pos], b'\\');
                                assert_eq!(self.bytes[self.pos + 1], b'u');
                                self.pos += 2;
                                let low = self.parse_hex4();
                                let cp = 0x10000 + ((cu - 0xD800) << 10) + (low - 0xDC00);
                                out.push(char::from_u32(cp).expect("valid surrogate pair"));
                            } else {
                                out.push(char::from_u32(cu).expect("valid code point"));
                            }
                        }
                        _ => panic!("Fixture JSON: bad escape"),
                    }
                } else {
                    let s_start = self.pos;
                    while self.pos < self.bytes.len() && self.bytes[self.pos] != b'"' && self.bytes[self.pos] != b'\\' {
                        self.pos += 1;
                    }
                    out.push_str(std::str::from_utf8(&self.bytes[s_start..self.pos]).expect("valid utf8"));
                }
            }
            panic!("Fixture JSON: unterminated string");
        }
        fn parse_value(&mut self) -> FixtureJson {
            self.skip_ws();
            match self.bytes[self.pos] {
                b'{' => {
                    self.pos += 1;
                    self.skip_ws();
                    let mut fields = Vec::new();
                    if self.bytes[self.pos] == b'}' {
                        self.pos += 1;
                        return FixtureJson::Obj(fields);
                    }
                    loop {
                        self.skip_ws();
                        let key = self.parse_string();
                        self.skip_ws();
                        assert_eq!(self.bytes[self.pos], b':');
                        self.pos += 1;
                        let val = self.parse_value();
                        fields.push((key, val));
                        self.skip_ws();
                        match self.bytes[self.pos] {
                            b',' => self.pos += 1,
                            b'}' => {
                                self.pos += 1;
                                break;
                            }
                            _ => panic!("Fixture JSON: expected ',' or '}}'"),
                        }
                    }
                    FixtureJson::Obj(fields)
                }
                b'[' => {
                    self.pos += 1;
                    self.skip_ws();
                    let mut items = Vec::new();
                    if self.bytes[self.pos] == b']' {
                        self.pos += 1;
                        return FixtureJson::Arr(items);
                    }
                    loop {
                        items.push(self.parse_value());
                        self.skip_ws();
                        match self.bytes[self.pos] {
                            b',' => self.pos += 1,
                            b']' => {
                                self.pos += 1;
                                break;
                            }
                            _ => panic!("Fixture JSON: expected ',' or ']'"),
                        }
                    }
                    FixtureJson::Arr(items)
                }
                b'"' => FixtureJson::Str(self.parse_string()),
                b't' => {
                    self.pos += 4;
                    FixtureJson::Bool(true)
                }
                b'f' => {
                    self.pos += 5;
                    FixtureJson::Bool(false)
                }
                b'n' => {
                    self.pos += 4;
                    FixtureJson::Null
                }
                _ => {
                    let start = self.pos;
                    while self.pos < self.bytes.len() {
                        match self.bytes[self.pos] {
                            b'-' | b'+' | b'.' | b'e' | b'E' | b'0'..=b'9' => self.pos += 1,
                            _ => break,
                        }
                    }
                    let num_str = std::str::from_utf8(&self.bytes[start..self.pos]).unwrap();
                    FixtureJson::Num(num_str.parse::<f64>().expect("valid number"))
                }
            }
        }
    }

    fn parse_fixture_file(path: &str) -> FixtureJson {
        let text = fs::read_to_string(path).unwrap_or_else(|e| panic!("Cannot read {path}: {e}"));
        let mut p = FixtureParser::new(&text);
        p.parse_value()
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
                c if (c as u32) < 0x20 => out.push_str(&format!("\\u{:04x}", c as u32)),
                c => out.push(c),
            }
        }
        out.push('"');
        out
    }

    // ------------------------------------------------------------------------
    // 1. Array Indexing Benchmark
    // ------------------------------------------------------------------------

    fn array_oracle(size: i32, count: i32, seed: i32) -> i64 {
        let size64 = size as i64;
        let count64 = count as i64;
        let seed64 = seed as i64;
        let start64 = seed64 % size64;
        let mut total = 0i64;
        for i in 0..size64 {
            total += (i * 17 + seed64 * 31) % 251 + 1;
        }
        let mut result = total * (count64 / size64);
        for k in 0..(count64 % size64) {
            let idx = (start64 + k) % size64;
            result += (idx * 17 + seed64 * 31) % 251 + 1;
        }
        result
    }

    struct ArrayBenchResult {
        boxed_16384_us: f64,
        native_16384_us: f64,
        rows_json: String,
    }

    fn run_array_indexing(seed: i32, check_only: bool) -> ArrayBenchResult {
        let sizes = [16i32, 1024, 16384];
        let accesses: i32 = 1 << 23; // 8388608
        let batches: usize = 10;
        let mut boxed_16384_us = 0.0f64;
        let mut native_16384_us = 0.0f64;
        let mut rows = Vec::new();

        for size in sizes {
            let start = seed % size;
            let native = NativeDiagnostics::makeNativeArray(size, seed);
            let boxed = NativeDiagnostics::makeBoxedArray(size, seed);
            let probe_expected = array_oracle(size, 1024, seed);
            let expected = array_oracle(size, accesses, seed);

            for rep in ["native", "boxed"] {
                let call = |count: i32| -> i64 {
                    if rep == "native" {
                        NativeDiagnostics::nativeReads(
                            black_box(native.clone()),
                            black_box(size),
                            black_box(count),
                            black_box(start),
                        )
                    } else {
                        NativeDiagnostics::boxedReads(
                            black_box(boxed.clone()),
                            black_box(size),
                            black_box(count),
                            black_box(start),
                        )
                    }
                };

                let probe = black_box(call(1024));
                assert_eq!(
                    probe, probe_expected,
                    "ArrayIndexing preflight mismatch: rep={rep} size={size}"
                );

                if check_only {
                    let full = black_box(call(accesses));
                    assert_eq!(
                        full, expected,
                        "ArrayIndexing checksum mismatch: rep={rep} size={size}"
                    );
                    rows.push(format!(
                        "{{\"representation\":\"{rep}\",\"size\":{size},\"accesses\":{accesses},\"seed\":{seed},\"checksum\":{expected}}}"
                    ));
                    continue;
                }

                for _ in 0..3 {
                    let w = black_box(call(accesses));
                    assert_eq!(w, expected, "ArrayIndexing warmup mismatch: rep={rep} size={size}");
                }

                let mut ns_per_access = Vec::with_capacity(batches);
                for _ in 0..batches {
                    let begin = Instant::now();
                    let sink = black_box(call(accesses));
                    let elapsed_ns = begin.elapsed().as_nanos() as f64;
                    assert_eq!(sink, expected, "ArrayIndexing measured mismatch: rep={rep} size={size}");
                    ns_per_access.push(elapsed_ns / accesses as f64);
                }
                let min_ns = ns_per_access
                    .iter()
                    .copied()
                    .fold(f64::INFINITY, f64::min);
                let total_us = min_ns * (accesses as f64) / 1000.0;
                if size == 16384 {
                    if rep == "boxed" {
                        boxed_16384_us = total_us;
                    } else {
                        native_16384_us = total_us;
                    }
                }
                let ns_str = ns_per_access
                    .iter()
                    .map(|v| format!("{v:.6}"))
                    .collect::<Vec<_>>()
                    .join(",");
                rows.push(format!(
                    "{{\"representation\":\"{rep}\",\"size\":{size},\"accesses\":{accesses},\"seed\":{seed},\"checksum\":{expected},\"min_ns_per_access\":{min_ns:.6},\"time_us\":{total_us:.6},\"ns_per_access\":[{ns_str}]}}"
                ));
            }
        }

        eprintln!(
            "[Array Indexing] OK (6/6 exact checksums verified; boxed@16384={boxed_16384_us:.3} us, native@16384={native_16384_us:.3} us)"
        );
        ArrayBenchResult {
            boxed_16384_us,
            native_16384_us,
            rows_json: format!("[{}]", rows.join(",")),
        }
    }

    // ------------------------------------------------------------------------
    // 2. JSON Decoding Benchmark
    // ------------------------------------------------------------------------

    struct JsonDecodingResult {
        combined_us: f64,
        parse_us: f64,
        decode_us: f64,
        valid_count: usize,
        malformed_count: usize,
        samples_json: String,
    }

    fn run_json_decoding(
        corpus_path: &str,
        expected_path: &str,
        check_only: bool,
    ) -> JsonDecodingResult {
        let corpus_json = parse_fixture_file(corpus_path);
        let expected_json = parse_fixture_file(expected_path);

        let entries = corpus_json.as_array();
        let expected_modules = expected_json.get("modules").unwrap().as_usize();
        let expected_timed = expected_json.get("timed_cases").unwrap().as_usize();
        let expected_names: Vec<&str> = expected_json
            .get("names")
            .unwrap()
            .as_array()
            .iter()
            .map(|v| v.as_str())
            .collect();
        let expected_fps: Vec<&str> = expected_json
            .get("fingerprints")
            .unwrap()
            .as_array()
            .iter()
            .map(|v| v.as_str())
            .collect();
        let expected_json_fps: Vec<&str> = expected_json
            .get("json_fingerprints")
            .unwrap()
            .as_array()
            .iter()
            .map(|v| v.as_str())
            .collect();

        assert_eq!(entries.len(), expected_modules, "JsonDecoding: module count mismatch");

        let mut names: Vec<String> = Vec::with_capacity(entries.len());
        let mut contents: Vec<FableString> = Vec::with_capacity(entries.len());
        let mut timed_indices: Vec<usize> = Vec::new();
        let mut expect_ok: Vec<bool> = Vec::with_capacity(entries.len());

        for (idx, entry) in entries.iter().enumerate() {
            let name = entry.get("name").unwrap().as_str().to_owned();
            assert_eq!(name, expected_names[idx], "JsonDecoding: name mismatch at {idx}");
            let raw = entry.get("contents").unwrap().as_str();
            let is_bench = entry.get("benchmark").map(|v| v.as_bool()).unwrap_or(false);
            if is_bench {
                timed_indices.push(idx);
            }
            let should_succeed =
                is_bench || name == "optional-fields-missing" || name == "optional-fields-null";
            names.push(name);
            contents.push(fromSlice(raw));
            expect_ok.push(should_succeed);
        }
        assert_eq!(timed_indices.len(), expected_timed, "JsonDecoding: timed_cases mismatch");

        // Pre-parse documents for decode-only control & validate ALL 17 cases bit-for-bit!
        let mut parsed_docs = Vec::with_capacity(contents.len());
        let mut valid_count = 0usize;
        let mut malformed_count = 0usize;

        for idx in 0..contents.len() {
            let parsed = NativeDiagnostics::parseJson(contents[idx].clone()).unwrap_or_else(|e| {
                panic!("JsonDecoding parseJson failed on '{}': {}", names[idx], e.as_str())
            });
            let json_canon = NativeDiagnostics::fingerprintJson(parsed.clone());
            let json_hash = sha256_hex(json_canon.as_str().as_bytes());
            assert_eq!(
                json_hash, expected_json_fps[idx],
                "JsonDecoding json_fingerprint SHA-256 mismatch on '{}'",
                names[idx]
            );
            parsed_docs.push(parsed.clone());

            let combined_res = NativeDiagnostics::decodePayloadText(contents[idx].clone());
            let decode_res = NativeDiagnostics::decodePayload(parsed);

            if expect_ok[idx] {
                assert!(
                    combined_res.is_ok(),
                    "JsonDecoding expected Ok on '{}', got Err({})",
                    names[idx],
                    combined_res.as_ref().err().unwrap().as_str()
                );
                assert!(
                    decode_res.is_ok(),
                    "JsonDecoding decodePayload expected Ok on '{}'",
                    names[idx]
                );
                let canon_combined = NativeDiagnostics::fingerprintPayload(combined_res);
                let hash_combined = sha256_hex(canon_combined.as_str().as_bytes());
                assert_eq!(
                    hash_combined, expected_fps[idx],
                    "JsonDecoding SHA-256 mismatch on '{}': got {hash_combined}, expected {}",
                    names[idx], expected_fps[idx]
                );
                let canon_decode = NativeDiagnostics::fingerprintPayload(decode_res);
                let hash_decode = sha256_hex(canon_decode.as_str().as_bytes());
                assert_eq!(
                    hash_decode, expected_fps[idx],
                    "JsonDecoding decodePayload SHA-256 mismatch on '{}'",
                    names[idx]
                );
                valid_count += 1;
            } else {
                assert!(
                    combined_res.is_err(),
                    "JsonDecoding malformed case '{}' was unexpectedly accepted!",
                    names[idx]
                );
                assert!(
                    decode_res.is_err(),
                    "JsonDecoding decodePayload malformed case '{}' was unexpectedly accepted!",
                    names[idx]
                );
                malformed_count += 1;
            }
        }
        assert_eq!(valid_count, 7, "JsonDecoding: expected 7 valid cases");
        assert_eq!(malformed_count, 10, "JsonDecoding: expected 10 malformed cases");

        if check_only {
            eprintln!(
                "[JSON Decoding] OK (17/17 json_fingerprints + 7/7 exact SHA-256 + 10/10 malformed rejected)"
            );
            return JsonDecodingResult {
                combined_us: 0.0,
                parse_us: 0.0,
                decode_us: 0.0,
                valid_count,
                malformed_count,
                samples_json: "[]".to_owned(),
            };
        }

        // 2 warmups + 5 samples per phase (parse, decode, combined); drop outside timed interval
        let mut best_parse = f64::INFINITY;
        let mut best_decode = f64::INFINITY;
        let mut best_combined = f64::INFINITY;
        let mut combined_samples = Vec::with_capacity(5);

        // Parse phase
        for pass in 0..7 {
            let mut results = Vec::with_capacity(timed_indices.len());
            let begin = Instant::now();
            for &idx in &timed_indices {
                let v = NativeDiagnostics::parseJson(black_box(contents[idx].clone()))
                    .expect("parseJson timed");
                results.push(black_box(v));
            }
            let elapsed_us = begin.elapsed().as_nanos() as f64 / 1000.0;
            for (slot, val) in results.iter().enumerate() {
                let idx = timed_indices[slot];
                let h = sha256_hex(
                    NativeDiagnostics::fingerprintJson(val.clone())
                        .as_str()
                        .as_bytes(),
                );
                assert_eq!(h, expected_json_fps[idx], "JsonDecoding unstable parse");
            }
            drop(results);
            if pass >= 2 {
                best_parse = best_parse.min(elapsed_us);
            }
        }

        // Decode phase
        for pass in 0..7 {
            let mut results = Vec::with_capacity(timed_indices.len());
            let begin = Instant::now();
            for &idx in &timed_indices {
                let v = NativeDiagnostics::decodePayload(black_box(parsed_docs[idx].clone()));
                results.push(black_box(v));
            }
            let elapsed_us = begin.elapsed().as_nanos() as f64 / 1000.0;
            for (slot, val) in results.iter().enumerate() {
                let idx = timed_indices[slot];
                let h = sha256_hex(
                    NativeDiagnostics::fingerprintPayload(val.clone())
                        .as_str()
                        .as_bytes(),
                );
                assert_eq!(h, expected_fps[idx], "JsonDecoding unstable decode");
            }
            drop(results);
            if pass >= 2 {
                best_decode = best_decode.min(elapsed_us);
            }
        }

        // Combined phase
        for pass in 0..7 {
            let mut results = Vec::with_capacity(timed_indices.len());
            let begin = Instant::now();
            for &idx in &timed_indices {
                let v = NativeDiagnostics::decodePayloadText(black_box(contents[idx].clone()));
                results.push(black_box(v));
            }
            let elapsed_us = begin.elapsed().as_nanos() as f64 / 1000.0;
            for (slot, val) in results.iter().enumerate() {
                let idx = timed_indices[slot];
                let h = sha256_hex(
                    NativeDiagnostics::fingerprintPayload(val.clone())
                        .as_str()
                        .as_bytes(),
                );
                assert_eq!(h, expected_fps[idx], "JsonDecoding unstable combined");
            }
            let release_begin = Instant::now();
            drop(results);
            let release_us = release_begin.elapsed().as_nanos() as f64 / 1000.0;
            if pass >= 2 {
                best_combined = best_combined.min(elapsed_us);
                combined_samples.push(format!(
                    "{{\"time_us\":{elapsed_us:.6},\"release_us\":{release_us:.6}}}"
                ));
            }
        }

        eprintln!(
            "[JSON Decoding] OK (17/17 validated; combined={best_combined:.3} us, parse={best_parse:.3} us, decode={best_decode:.3} us)"
        );
        JsonDecodingResult {
            combined_us: best_combined,
            parse_us: best_parse,
            decode_us: best_decode,
            valid_count,
            malformed_count,
            samples_json: format!("[{}]", combined_samples.join(",")),
        }
    }

    // ------------------------------------------------------------------------
    // 3. JSON to Typed AST Benchmark
    // ------------------------------------------------------------------------

    struct JsonTypedAstResult {
        combined_us: f64,
        parse_us: f64,
        decode_us: f64,
        validated_modules: usize,
        samples_json: String,
    }

    fn run_json_typed_ast(
        corpus_path: &str,
        expected_path: &str,
        check_only: bool,
    ) -> JsonTypedAstResult {
        let corpus_json = parse_fixture_file(corpus_path);
        let expected_json = parse_fixture_file(expected_path);

        let entries = corpus_json.as_array();
        let expected_modules = expected_json.get("modules").unwrap().as_usize();
        let expected_fps: Vec<&str> = expected_json
            .get("fingerprints")
            .unwrap()
            .as_array()
            .iter()
            .map(|v| v.as_str())
            .collect();
        let expected_json_fps: Vec<&str> = expected_json
            .get("json_fingerprints")
            .unwrap()
            .as_array()
            .iter()
            .map(|v| v.as_str())
            .collect();

        assert_eq!(entries.len(), expected_modules, "JsonTypedAst: module count mismatch");
        assert_eq!(entries.len(), 12, "JsonTypedAst: expected 12 modules");

        let mut names: Vec<String> = Vec::with_capacity(entries.len());
        let mut contents: Vec<FableString> = Vec::with_capacity(entries.len());
        for entry in entries {
            names.push(entry.get("name").unwrap().as_str().to_owned());
            contents.push(fromSlice(entry.get("contents").unwrap().as_str()));
        }

        // Validate ALL 12 modules BIT-FOR-BIT against expected.json!
        let mut parsed_docs = Vec::with_capacity(contents.len());
        for idx in 0..contents.len() {
            let parsed = NativeDiagnostics::parseJson(contents[idx].clone()).unwrap_or_else(|e| {
                panic!("JsonTypedAst parseJson failed on '{}': {}", names[idx], e.as_str())
            });
            let json_canon = NativeDiagnostics::fingerprintJson(parsed.clone());
            let json_hash = sha256_hex(json_canon.as_str().as_bytes());
            assert_eq!(
                json_hash, expected_json_fps[idx],
                "JsonTypedAst json_fingerprint SHA-256 mismatch on '{}'",
                names[idx]
            );
            parsed_docs.push(parsed.clone());

            let mod_combined =
                NativeDiagnostics::decodeTypedAstText(contents[idx].clone()).unwrap_or_else(|e| {
                    panic!(
                        "JsonTypedAst decodeTypedAstText failed on '{}': {}",
                        names[idx],
                        e.as_str()
                    )
                });
            let fp_combined = NativeDiagnostics::fingerprintModule(mod_combined);
            let hash_combined = sha256_hex(fp_combined.as_str().as_bytes());
            assert_eq!(
                hash_combined, expected_fps[idx],
                "JsonTypedAst SHA-256 mismatch on module {idx} ('{}'): got {hash_combined}, expected {}",
                names[idx], expected_fps[idx]
            );

            let mod_decoded = NativeDiagnostics::decodeTypedAst(parsed).unwrap_or_else(|e| {
                panic!(
                    "JsonTypedAst decodeTypedAst failed on '{}': {}",
                    names[idx],
                    e.as_str()
                )
            });
            let fp_decoded = NativeDiagnostics::fingerprintModule(mod_decoded);
            let hash_decoded = sha256_hex(fp_decoded.as_str().as_bytes());
            assert_eq!(
                hash_decoded, expected_fps[idx],
                "JsonTypedAst decodeTypedAst SHA-256 mismatch on module {idx} ('{}')",
                names[idx]
            );
        }

        if check_only {
            eprintln!(
                "[JSON to Typed AST] OK (12/12 json_fingerprints + 12/12 exact SHA-256 matched)"
            );
            return JsonTypedAstResult {
                combined_us: 0.0,
                parse_us: 0.0,
                decode_us: 0.0,
                validated_modules: contents.len(),
                samples_json: "[]".to_owned(),
            };
        }

        // 2 warmups + 5 samples per phase; drop decoded results outside timed interval
        let mut best_parse = f64::INFINITY;
        let mut best_decode = f64::INFINITY;
        let mut best_combined = f64::INFINITY;
        let mut combined_samples = Vec::with_capacity(5);

        // Parse phase
        for pass in 0..7 {
            let mut results = Vec::with_capacity(contents.len());
            let begin = Instant::now();
            for content in &contents {
                let v = NativeDiagnostics::parseJson(black_box(content.clone()))
                    .expect("parseJson timed");
                results.push(black_box(v));
            }
            let elapsed_us = begin.elapsed().as_nanos() as f64 / 1000.0;
            for (idx, val) in results.iter().enumerate() {
                let h = sha256_hex(
                    NativeDiagnostics::fingerprintJson(val.clone())
                        .as_str()
                        .as_bytes(),
                );
                assert_eq!(h, expected_json_fps[idx], "JsonTypedAst unstable parse");
            }
            drop(results);
            if pass >= 2 {
                best_parse = best_parse.min(elapsed_us);
            }
        }

        // Decode phase
        for pass in 0..7 {
            let mut results = Vec::with_capacity(parsed_docs.len());
            let begin = Instant::now();
            for doc in &parsed_docs {
                let v = NativeDiagnostics::decodeTypedAst(black_box(doc.clone()))
                    .expect("decodeTypedAst timed");
                results.push(black_box(v));
            }
            let elapsed_us = begin.elapsed().as_nanos() as f64 / 1000.0;
            for (idx, val) in results.iter().enumerate() {
                let h = sha256_hex(
                    NativeDiagnostics::fingerprintModule(val.clone())
                        .as_str()
                        .as_bytes(),
                );
                assert_eq!(h, expected_fps[idx], "JsonTypedAst unstable decode");
            }
            drop(results);
            if pass >= 2 {
                best_decode = best_decode.min(elapsed_us);
            }
        }

        // Combined phase
        for pass in 0..7 {
            let mut results = Vec::with_capacity(contents.len());
            let begin = Instant::now();
            for content in &contents {
                let v = NativeDiagnostics::decodeTypedAstText(black_box(content.clone()))
                    .expect("decodeTypedAstText timed");
                results.push(black_box(v));
            }
            let elapsed_us = begin.elapsed().as_nanos() as f64 / 1000.0;
            for (idx, val) in results.iter().enumerate() {
                let h = sha256_hex(
                    NativeDiagnostics::fingerprintModule(val.clone())
                        .as_str()
                        .as_bytes(),
                );
                assert_eq!(h, expected_fps[idx], "JsonTypedAst unstable combined");
            }
            let release_begin = Instant::now();
            drop(results);
            let release_us = release_begin.elapsed().as_nanos() as f64 / 1000.0;
            if pass >= 2 {
                best_combined = best_combined.min(elapsed_us);
                combined_samples.push(format!(
                    "{{\"time_us\":{elapsed_us:.6},\"release_us\":{release_us:.6}}}"
                ));
            }
        }

        eprintln!(
            "[JSON to Typed AST] OK (12/12 validated; combined={best_combined:.3} us, parse={best_parse:.3} us, decode={best_decode:.3} us)"
        );
        JsonTypedAstResult {
            combined_us: best_combined,
            parse_us: best_parse,
            decode_us: best_decode,
            validated_modules: contents.len(),
            samples_json: format!("[{}]", combined_samples.join(",")),
        }
    }

    pub fn main() {
        let mut check_only = false;
        let mut seed: i32 = 5;
        let mut decoding_corpus = String::new();
        let mut decoding_expected = String::new();
        let mut tast_corpus = String::new();
        let mut tast_expected = String::new();

        let mut args = std::env::args().skip(1);
        while let Some(arg) = args.next() {
            match arg.as_str() {
                "--check-only" => check_only = true,
                "--seed" => {
                    seed = args
                        .next()
                        .expect("--seed requires a value")
                        .parse()
                        .expect("invalid --seed");
                }
                "--decoding-corpus" => {
                    decoding_corpus = args.next().expect("--decoding-corpus requires path");
                }
                "--decoding-expected" => {
                    decoding_expected = args.next().expect("--decoding-expected requires path");
                }
                "--tast-corpus" => {
                    tast_corpus = args.next().expect("--tast-corpus requires path");
                }
                "--tast-expected" => {
                    tast_expected = args.next().expect("--tast-expected requires path");
                }
                other => {
                    eprintln!("Unknown argument: {other}");
                    std::process::exit(2);
                }
            }
        }

        assert!(!decoding_corpus.is_empty(), "--decoding-corpus is required");
        assert!(!decoding_expected.is_empty(), "--decoding-expected is required");
        assert!(!tast_corpus.is_empty(), "--tast-corpus is required");
        assert!(!tast_expected.is_empty(), "--tast-expected is required");

        let arr = run_array_indexing(seed, check_only);
        let dec = run_json_decoding(&decoding_corpus, &decoding_expected, check_only);
        let ast = run_json_typed_ast(&tast_corpus, &tast_expected, check_only);

        println!(
            "{{\"check_only\":{},\"Array Indexing\":{:.6},\"JSON Decoding\":{:.6},\"JSON to Typed AST\":{:.6},\"array_indexing\":{{\"seed\":{},\"boxed_16384_us\":{:.6},\"native_16384_us\":{:.6},\"rows\":{}}},\"json_decoding\":{{\"valid\":{},\"malformed\":{},\"combined_us\":{:.6},\"parse_us\":{:.6},\"decode_us\":{:.6},\"samples\":{}}},\"json_typed_ast\":{{\"modules\":{},\"combined_us\":{:.6},\"parse_us\":{:.6},\"decode_us\":{:.6},\"samples\":{}}}}}",
            check_only,
            arr.boxed_16384_us,
            dec.combined_us,
            ast.combined_us,
            seed,
            arr.boxed_16384_us,
            arr.native_16384_us,
            arr.rows_json,
            dec.valid_count,
            dec.malformed_count,
            dec.combined_us,
            dec.parse_us,
            dec.decode_us,
            dec.samples_json,
            ast.validated_modules,
            ast.combined_us,
            ast.parse_us,
            ast.decode_us,
            ast.samples_json
        );
    }
}

fn main() {
    std::thread::Builder::new()
        .name("fable-diagnostics".into())
        .stack_size(1024 * 1024 * 1024)
        .spawn(polypurs_fable_diagnostics::main)
        .expect("diagnostics thread")
        .join()
        .expect("diagnostics completed");
}
