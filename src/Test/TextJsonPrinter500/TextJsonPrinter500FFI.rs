// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_text_json_printer_500_ffi {
    #[derive(Clone)]
    pub enum Json {
        JNull,
        JBool(bool),
        JInt(i32),
        JStr(String),
        JArr(Vec<Json>),
        JObj(Vec<(String, Json)>),
    }

    fn escape_str(s: &str) -> String {
        let body = s.chars().fold(String::new(), |mut acc, c| {
            match c {
                '"' => acc.push_str("\\\""),
                '\\' => acc.push_str("\\\\"),
                '\n' => acc.push_str("\\n"),
                other => acc.push(other),
            }
            acc
        });
        format!("\"{body}\"")
    }

    fn print_json(j: &Json) -> String {
        match j {
            Json::JNull => "null".to_string(),
            Json::JBool(b) => {
                if *b {
                    "true".to_string()
                } else {
                    "false".to_string()
                }
            }
            Json::JInt(n) => n.to_string(),
            Json::JStr(s) => escape_str(s),
            Json::JArr(xs) => {
                let parts: Vec<String> = xs.iter().map(print_json).collect();
                format!("[{}]", parts.join(","))
            }
            Json::JObj(kvs) => {
                let parts: Vec<String> = kvs
                    .iter()
                    .map(|(k, v)| format!("{}:{}", escape_str(k), print_json(v)))
                    .collect();
                format!("{{{}}}", parts.join(","))
            }
        }
    }

    fn mk_item(i: i32) -> Json {
        let suffix = if i % 7 == 0 { "\\\"ok" } else { "" };
        Json::JObj(vec![
            ("id".to_string(), Json::JInt(i)),
            ("name".to_string(), Json::JStr(format!("item_{i}{suffix}"))),
            ("active".to_string(), Json::JBool(i % 2 == 0)),
            (
                "tags".to_string(),
                Json::JArr(vec![
                    Json::JInt(i.rem_euclid(5)),
                    Json::JInt((i * 3).rem_euclid(11)),
                    if i % 4 == 0 {
                        Json::JNull
                    } else {
                        Json::JStr("std".to_string())
                    },
                ]),
            ),
        ])
    }

    fn hash_str(s: &str) -> i64 {
        s.bytes()
            .fold(0_i64, |acc, b| (acc * 31 + b as i64).rem_euclid(1_000_003))
    }

    pub fn build_items(n: usize) -> Vec<Json> {
        (0..n).map(|i| mk_item(i as i32)).collect()
    }

    pub fn run(items: &[Json]) -> i64 {
        let doc = Json::JArr(items.to_vec());
        let out = print_json(&doc);
        ((out.len() as i64) * 17 + hash_str(&out)).rem_euclid(1_000_003)
    }
}

pub fn Test_TextJsonPrinter500FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let items = std::rc::Rc::new(test_text_json_printer_500_ffi::build_items(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(items.len());
            test_text_json_printer_500_ffi::run(&items[..k])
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
