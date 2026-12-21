// FP-style Rust FFI diagnostic for JSON Decoding:
// Two-stage functional architecture:
//   1. Recursive-descent parser into an owned immutable `Json` DOM (`Rc`/`BTreeMap`/`Vec`).
//   2. Functional combinator decoder `decode_payload(&Json) -> Result<Payload, String>`
//      constructing owned immutable Payload/User/Profile/Event/Item structs.
// Uses only std + purust_core (no extra crates).

use std::collections::BTreeMap;
use std::rc::Rc;
use std::time::Instant;

// ---------------------------------------------------------------------------
// Stage 1: Owned immutable JSON DOM + recursive-descent parser
// ---------------------------------------------------------------------------

#[derive(Clone, Debug)]
enum Json {
    Null,
    Bool(bool),
    Number(f64),
    String(Rc<str>),
    Array(Rc<Vec<Json>>),
    Object(Rc<BTreeMap<String, Json>>),
}

struct Parser<'a> {
    bytes: &'a [u8],
    pos: usize,
}

impl<'a> Parser<'a> {
    fn new(input: &'a str) -> Self {
        Self {
            bytes: input.as_bytes(),
            pos: 0,
        }
    }

    fn skip_ws(&mut self) {
        while self.pos < self.bytes.len() {
            match self.bytes[self.pos] {
                b' ' | b'\t' | b'\n' | b'\r' => self.pos += 1,
                _ => break,
            }
        }
    }

    fn peek(&self) -> Option<u8> {
        self.bytes.get(self.pos).copied()
    }

    fn parse_document(&mut self) -> Result<Json, String> {
        self.skip_ws();
        let value = self.parse_value()?;
        self.skip_ws();
        if self.pos != self.bytes.len() {
            return Err("trailing characters after JSON value".to_owned());
        }
        Ok(value)
    }

    fn parse_value(&mut self) -> Result<Json, String> {
        self.skip_ws();
        match self.peek() {
            Some(b'n') => self.parse_null(),
            Some(b't') => self.parse_true(),
            Some(b'f') => self.parse_false(),
            Some(b'"') => self.parse_string().map(|s| Json::String(Rc::from(s))),
            Some(b'[') => self.parse_array(),
            Some(b'{') => self.parse_object(),
            Some(b'-' | b'0'..=b'9') => self.parse_number().map(Json::Number),
            Some(c) => Err(format!("unexpected byte 0x{:02x}", c)),
            None => Err("unexpected end of input".to_owned()),
        }
    }

    fn expect_literal(&mut self, lit: &[u8]) -> Result<(), String> {
        if self.bytes.len() - self.pos >= lit.len()
            && &self.bytes[self.pos..self.pos + lit.len()] == lit
        {
            self.pos += lit.len();
            Ok(())
        } else {
            Err("invalid JSON literal".to_owned())
        }
    }

    fn parse_null(&mut self) -> Result<Json, String> {
        self.expect_literal(b"null").map(|()| Json::Null)
    }

    fn parse_true(&mut self) -> Result<Json, String> {
        self.expect_literal(b"true").map(|()| Json::Bool(true))
    }

    fn parse_false(&mut self) -> Result<Json, String> {
        self.expect_literal(b"false").map(|()| Json::Bool(false))
    }

    fn parse_hex4(&mut self) -> Result<u16, String> {
        if self.pos + 4 > self.bytes.len() {
            return Err("truncated unicode escape".to_owned());
        }
        let mut val: u16 = 0;
        for i in 0..4 {
            let b = self.bytes[self.pos + i];
            let digit = match b {
                b'0'..=b'9' => (b - b'0') as u16,
                b'a'..=b'f' => (b - b'a' + 10) as u16,
                b'A'..=b'F' => (b - b'A' + 10) as u16,
                _ => return Err("invalid hex digit in unicode escape".to_owned()),
            };
            val = (val << 4) | digit;
        }
        self.pos += 4;
        Ok(val)
    }

    fn parse_string(&mut self) -> Result<String, String> {
        if self.peek() != Some(b'"') {
            return Err("expected string".to_owned());
        }
        self.pos += 1;
        let start = self.pos;
        while self.pos < self.bytes.len() {
            let b = self.bytes[self.pos];
            if b == b'"' {
                let s = std::str::from_utf8(&self.bytes[start..self.pos])
                    .map_err(|_| "invalid UTF-8 in string".to_owned())?
                    .to_owned();
                self.pos += 1;
                return Ok(s);
            }
            if b == b'\\' {
                break;
            }
            if b < 0x20 {
                return Err("unescaped control character in string".to_owned());
            }
            self.pos += 1;
        }
        let mut out = String::from(
            std::str::from_utf8(&self.bytes[start..self.pos])
                .map_err(|_| "invalid UTF-8 in string".to_owned())?,
        );
        while self.pos < self.bytes.len() {
            let b = self.bytes[self.pos];
            if b == b'"' {
                self.pos += 1;
                return Ok(out);
            }
            if b == b'\\' {
                self.pos += 1;
                if self.pos >= self.bytes.len() {
                    return Err("unterminated escape".to_owned());
                }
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
                        let u1 = self.parse_hex4()?;
                        if (0xd800..=0xdbff).contains(&u1) {
                            if self.pos + 2 <= self.bytes.len()
                                && self.bytes[self.pos] == b'\\'
                                && self.bytes[self.pos + 1] == b'u'
                            {
                                self.pos += 2;
                                let u2 = self.parse_hex4()?;
                                if (0xdc00..=0xdfff).contains(&u2) {
                                    let cp = 0x10000
                                        + (((u1 as u32 - 0xd800) << 10) | (u2 as u32 - 0xdc00));
                                    let ch = char::from_u32(cp)
                                        .ok_or_else(|| "invalid surrogate pair".to_owned())?;
                                    out.push(ch);
                                } else {
                                    return Err("invalid low surrogate".to_owned());
                                }
                            } else {
                                return Err("unpaired high surrogate".to_owned());
                            }
                        } else if (0xdc00..=0xdfff).contains(&u1) {
                            return Err("unpaired low surrogate".to_owned());
                        } else {
                            let ch = char::from_u32(u1 as u32)
                                .ok_or_else(|| "invalid unicode scalar".to_owned())?;
                            out.push(ch);
                        }
                    }
                    _ => return Err("invalid escape sequence".to_owned()),
                }
            } else if b < 0x20 {
                return Err("unescaped control character in string".to_owned());
            } else {
                let seg_start = self.pos;
                while self.pos < self.bytes.len() {
                    let c = self.bytes[self.pos];
                    if c == b'"' || c == b'\\' || c < 0x20 {
                        break;
                    }
                    self.pos += 1;
                }
                let seg = std::str::from_utf8(&self.bytes[seg_start..self.pos])
                    .map_err(|_| "invalid UTF-8 in string".to_owned())?;
                out.push_str(seg);
            }
        }
        Err("unterminated string".to_owned())
    }

    fn parse_number(&mut self) -> Result<f64, String> {
        let start = self.pos;
        if self.peek() == Some(b'-') {
            self.pos += 1;
        }
        match self.peek() {
            Some(b'0') => self.pos += 1,
            Some(b'1'..=b'9') => {
                self.pos += 1;
                while matches!(self.peek(), Some(b'0'..=b'9')) {
                    self.pos += 1;
                }
            }
            _ => return Err("invalid number".to_owned()),
        }
        if self.peek() == Some(b'.') {
            self.pos += 1;
            if !matches!(self.peek(), Some(b'0'..=b'9')) {
                return Err("invalid fractional number".to_owned());
            }
            while matches!(self.peek(), Some(b'0'..=b'9')) {
                self.pos += 1;
            }
        }
        if matches!(self.peek(), Some(b'e' | b'E')) {
            self.pos += 1;
            if matches!(self.peek(), Some(b'+' | b'-')) {
                self.pos += 1;
            }
            if !matches!(self.peek(), Some(b'0'..=b'9')) {
                return Err("invalid exponent".to_owned());
            }
            while matches!(self.peek(), Some(b'0'..=b'9')) {
                self.pos += 1;
            }
        }
        let s = std::str::from_utf8(&self.bytes[start..self.pos])
            .map_err(|_| "invalid UTF-8 in number".to_owned())?;
        let val = s
            .parse::<f64>()
            .map_err(|_| "number parse error".to_owned())?;
        if !val.is_finite() {
            return Err("non-finite number".to_owned());
        }
        Ok(val)
    }

    fn parse_array(&mut self) -> Result<Json, String> {
        self.pos += 1; // '['
        self.skip_ws();
        if self.peek() == Some(b']') {
            self.pos += 1;
            return Ok(Json::Array(Rc::new(Vec::new())));
        }
        let mut items = Vec::new();
        loop {
            items.push(self.parse_value()?);
            self.skip_ws();
            match self.peek() {
                Some(b',') => {
                    self.pos += 1;
                }
                Some(b']') => {
                    self.pos += 1;
                    return Ok(Json::Array(Rc::new(items)));
                }
                _ => return Err("expected ',' or ']' in array".to_owned()),
            }
        }
    }

    fn parse_object(&mut self) -> Result<Json, String> {
        self.pos += 1; // '{'
        self.skip_ws();
        if self.peek() == Some(b'}') {
            self.pos += 1;
            return Ok(Json::Object(Rc::new(BTreeMap::new())));
        }
        let mut map = BTreeMap::new();
        loop {
            self.skip_ws();
            let key = self.parse_string()?;
            self.skip_ws();
            if self.peek() != Some(b':') {
                return Err("expected ':' in object".to_owned());
            }
            self.pos += 1;
            let value = self.parse_value()?;
            map.insert(key, value);
            self.skip_ws();
            match self.peek() {
                Some(b',') => {
                    self.pos += 1;
                }
                Some(b'}') => {
                    self.pos += 1;
                    return Ok(Json::Object(Rc::new(map)));
                }
                _ => return Err("expected ',' or '}' in object".to_owned()),
            }
        }
    }
}

fn parse_json(input: &str) -> Result<Json, String> {
    Parser::new(input).parse_document()
}

// ---------------------------------------------------------------------------
// Stage 2: Owned immutable domain model + functional combinator decoder
// ---------------------------------------------------------------------------

#[derive(Clone, Debug)]
struct Profile {
    city: String,
    note: Option<String>,
    scores: Vec<f64>,
}

#[derive(Clone, Debug)]
struct User {
    id: i64,
    name: String,
    active: bool,
    profile: Option<Profile>,
    tags: Vec<String>,
}

#[derive(Clone, Debug)]
struct Item {
    sku: String,
    quantity: i64,
    price: f64,
}

#[derive(Clone, Debug)]
enum Event {
    View { path: String, duration: Option<i64> },
    Purchase { order_id: i64, items: Vec<Item> },
}

#[derive(Clone, Debug)]
struct Payload {
    version: i64,
    next: Option<String>,
    users: Vec<User>,
    events: Vec<Event>,
}

fn as_object(json: &Json) -> Result<&BTreeMap<String, Json>, String> {
    match json {
        Json::Object(obj) => Ok(obj.as_ref()),
        _ => Err("expected object".to_owned()),
    }
}

fn as_array(json: &Json) -> Result<&[Json], String> {
    match json {
        Json::Array(arr) => Ok(arr.as_slice()),
        _ => Err("expected array".to_owned()),
    }
}

fn as_string(json: &Json) -> Result<String, String> {
    match json {
        Json::String(s) => Ok(s.to_string()),
        _ => Err("expected string".to_owned()),
    }
}

fn as_str(json: &Json) -> Result<&str, String> {
    match json {
        Json::String(s) => Ok(s.as_ref()),
        _ => Err("expected string".to_owned()),
    }
}

fn as_bool(json: &Json) -> Result<bool, String> {
    match json {
        Json::Bool(b) => Ok(*b),
        _ => Err("expected bool".to_owned()),
    }
}

fn as_number(json: &Json) -> Result<f64, String> {
    match json {
        Json::Number(n) if n.is_finite() => Ok(*n),
        _ => Err("expected number".to_owned()),
    }
}

fn as_int(json: &Json) -> Result<i64, String> {
    match json {
        Json::Number(n)
            if n.is_finite()
                && n.fract() == 0.0
                && *n >= -2147483648.0
                && *n <= 2147483647.0 =>
        {
            Ok(*n as i64)
        }
        _ => Err("expected integer".to_owned()),
    }
}

fn req_field<'a, T, F>(obj: &'a BTreeMap<String, Json>, key: &str, decode: F) -> Result<T, String>
where
    F: FnOnce(&'a Json) -> Result<T, String>,
{
    obj.get(key)
        .ok_or_else(|| format!("missing field {}", key))
        .and_then(decode)
}

fn opt_field<'a, T, F>(
    obj: &'a BTreeMap<String, Json>,
    key: &str,
    decode: F,
) -> Result<Option<T>, String>
where
    F: FnOnce(&'a Json) -> Result<T, String>,
{
    match obj.get(key) {
        None | Some(Json::Null) => Ok(None),
        Some(value) => decode(value).map(Some),
    }
}

fn decode_vec<T, F>(json: &Json, f: F) -> Result<Vec<T>, String>
where
    F: Fn(&Json) -> Result<T, String>,
{
    as_array(json)?.iter().map(f).collect()
}

fn decode_profile(json: &Json) -> Result<Profile, String> {
    let obj = as_object(json)?;
    Ok(Profile {
        city: req_field(obj, "city", as_string)?,
        note: opt_field(obj, "note", as_string)?,
        scores: req_field(obj, "scores", |v| decode_vec(v, as_number))?,
    })
}

fn decode_user(json: &Json) -> Result<User, String> {
    let obj = as_object(json)?;
    Ok(User {
        id: req_field(obj, "id", as_int)?,
        name: req_field(obj, "name", as_string)?,
        active: req_field(obj, "active", as_bool)?,
        profile: opt_field(obj, "profile", decode_profile)?,
        tags: req_field(obj, "tags", |v| decode_vec(v, as_string))?,
    })
}

fn decode_item(json: &Json) -> Result<Item, String> {
    let obj = as_object(json)?;
    Ok(Item {
        sku: req_field(obj, "sku", as_string)?,
        quantity: req_field(obj, "quantity", as_int)?,
        price: req_field(obj, "price", as_number)?,
    })
}

fn decode_event(json: &Json) -> Result<Event, String> {
    let obj = as_object(json)?;
    match req_field(obj, "tag", as_str)? {
        "view" => Ok(Event::View {
            path: req_field(obj, "path", as_string)?,
            duration: opt_field(obj, "duration", as_int)?,
        }),
        "purchase" => Ok(Event::Purchase {
            order_id: req_field(obj, "orderId", as_int)?,
            items: req_field(obj, "items", |v| decode_vec(v, decode_item))?,
        }),
        _ => Err("unknown event tag".to_owned()),
    }
}

fn decode_payload(json: &Json) -> Result<Payload, String> {
    let obj = as_object(json)?;
    Ok(Payload {
        version: req_field(obj, "version", as_int)?,
        next: opt_field(obj, "next", as_string)?,
        users: req_field(obj, "users", |v| decode_vec(v, decode_user))?,
        events: req_field(obj, "events", |v| decode_vec(v, decode_event))?,
    })
}

#[inline(never)]
fn decode_text_fp(input: &str) -> Result<Payload, String> {
    let dom = parse_json(std::hint::black_box(input))?;
    let payload = decode_payload(&dom)?;
    Ok(std::hint::black_box(payload))
}

// ---------------------------------------------------------------------------
// Canonical JSON serialization + pure-std SHA-256 (matching decoding.cc)
// ---------------------------------------------------------------------------

fn append_escaped(out: &mut String, text: &str) {
    out.push('"');
    let bytes = text.as_bytes();
    let mut i = 0;
    while i < bytes.len() {
        let b = bytes[i];
        if b == 0xe2 && i + 2 < bytes.len() && bytes[i + 1] == 0x80 {
            let third = bytes[i + 2];
            if third == 0xa8 {
                out.push_str("\\u2028");
                i += 3;
                continue;
            } else if third == 0xa9 {
                out.push_str("\\u2029");
                i += 3;
                continue;
            }
        }
        match b {
            b'"' => {
                out.push_str("\\\"");
                i += 1;
            }
            b'\\' => {
                out.push_str("\\\\");
                i += 1;
            }
            b'\n' => {
                out.push_str("\\n");
                i += 1;
            }
            b'\r' => {
                out.push_str("\\r");
                i += 1;
            }
            b'\t' => {
                out.push_str("\\t");
                i += 1;
            }
            b'<' => {
                out.push_str("\\u003c");
                i += 1;
            }
            b'>' => {
                out.push_str("\\u003e");
                i += 1;
            }
            b'&' => {
                out.push_str("\\u0026");
                i += 1;
            }
            0..=0x1f => {
                out.push_str(&format!("\\u{:04x}", b));
                i += 1;
            }
            _ => {
                let start = i;
                i += 1;
                while i < bytes.len() {
                    let c = bytes[i];
                    if c < 0x20
                        || c == b'"'
                        || c == b'\\'
                        || c == b'<'
                        || c == b'>'
                        || c == b'&'
                        || c == 0xe2
                    {
                        break;
                    }
                    i += 1;
                }
                out.push_str(&text[start..i]);
            }
        }
    }
    out.push('"');
}

fn append_number(out: &mut String, value: f64) {
    if value == 0.0 {
        out.push('0');
        return;
    }
    if value.is_finite() && value.fract() == 0.0 && value.abs() < 9.0e15 {
        out.push_str(&(value as i64).to_string());
        return;
    }
    out.push_str(&format!("{}", value));
}

fn append_canonical_json(out: &mut String, value: &Json) {
    match value {
        Json::Null => out.push_str("null"),
        Json::Bool(true) => out.push_str("true"),
        Json::Bool(false) => out.push_str("false"),
        Json::Number(n) => append_number(out, *n),
        Json::String(s) => append_escaped(out, s),
        Json::Array(items) => {
            out.push('[');
            for (idx, item) in items.iter().enumerate() {
                if idx > 0 {
                    out.push(',');
                }
                append_canonical_json(out, item);
            }
            out.push(']');
        }
        Json::Object(map) => {
            out.push('{');
            for (idx, (k, v)) in map.iter().enumerate() {
                if idx > 0 {
                    out.push(',');
                }
                append_escaped(out, k);
                out.push(':');
                append_canonical_json(out, v);
            }
            out.push('}');
        }
    }
}

fn append_profile(out: &mut String, p: &Profile) {
    out.push_str("{\"city\":");
    append_escaped(out, &p.city);
    out.push_str(",\"note\":");
    match &p.note {
        Some(n) => append_escaped(out, n),
        None => out.push_str("null"),
    }
    out.push_str(",\"scores\":[");
    for (idx, &sc) in p.scores.iter().enumerate() {
        if idx > 0 {
            out.push(',');
        }
        append_number(out, sc);
    }
    out.push_str("]}");
}

fn append_user(out: &mut String, u: &User) {
    out.push_str("{\"active\":");
    out.push_str(if u.active { "true" } else { "false" });
    out.push_str(",\"id\":");
    out.push_str(&u.id.to_string());
    out.push_str(",\"name\":");
    append_escaped(out, &u.name);
    out.push_str(",\"profile\":");
    match &u.profile {
        Some(p) => append_profile(out, p),
        None => out.push_str("null"),
    }
    out.push_str(",\"tags\":[");
    for (idx, tag) in u.tags.iter().enumerate() {
        if idx > 0 {
            out.push(',');
        }
        append_escaped(out, tag);
    }
    out.push_str("]}");
}

fn append_item(out: &mut String, item: &Item) {
    out.push_str("{\"price\":");
    append_number(out, item.price);
    out.push_str(",\"quantity\":");
    out.push_str(&item.quantity.to_string());
    out.push_str(",\"sku\":");
    append_escaped(out, &item.sku);
    out.push('}');
}

fn append_event(out: &mut String, ev: &Event) {
    match ev {
        Event::View { path, duration } => {
            out.push_str("{\"duration\":");
            match duration {
                Some(d) => out.push_str(&d.to_string()),
                None => out.push_str("null"),
            }
            out.push_str(",\"path\":");
            append_escaped(out, path);
            out.push_str(",\"tag\":\"view\"}");
        }
        Event::Purchase { order_id, items } => {
            out.push_str("{\"items\":[");
            for (idx, item) in items.iter().enumerate() {
                if idx > 0 {
                    out.push(',');
                }
                append_item(out, item);
            }
            out.push_str("],\"orderId\":");
            out.push_str(&order_id.to_string());
            out.push_str(",\"tag\":\"purchase\"}");
        }
    }
}

fn payload_canonical(payload: &Payload) -> String {
    let mut out = String::from("{\"value\":{\"events\":[");
    for (idx, ev) in payload.events.iter().enumerate() {
        if idx > 0 {
            out.push(',');
        }
        append_event(&mut out, ev);
    }
    out.push_str("],\"next\":");
    match &payload.next {
        Some(n) => append_escaped(&mut out, n),
        None => out.push_str("null"),
    }
    out.push_str(",\"users\":[");
    for (idx, u) in payload.users.iter().enumerate() {
        if idx > 0 {
            out.push(',');
        }
        append_user(&mut out, u);
    }
    out.push_str("],\"version\":");
    out.push_str(&payload.version.to_string());
    out.push_str("}}");
    out
}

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
    let mut h: [u32; 8] = [
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab,
        0x5be0cd19,
    ];
    let bit_len = (input.len() as u64) * 8;
    let mut msg = Vec::with_capacity(((input.len() + 9 + 63) / 64) * 64);
    msg.extend_from_slice(input);
    msg.push(0x80);
    while (msg.len() % 64) != 56 {
        msg.push(0);
    }
    msg.extend_from_slice(&bit_len.to_be_bytes());

    let mut w = [0u32; 64];
    for chunk in msg.chunks_exact(64) {
        for i in 0..16 {
            w[i] = u32::from_be_bytes([
                chunk[i * 4],
                chunk[i * 4 + 1],
                chunk[i * 4 + 2],
                chunk[i * 4 + 3],
            ]);
        }
        for i in 16..64 {
            let s0 = w[i - 15].rotate_right(7) ^ w[i - 15].rotate_right(18) ^ (w[i - 15] >> 3);
            let s1 = w[i - 2].rotate_right(17) ^ w[i - 2].rotate_right(19) ^ (w[i - 2] >> 10);
            w[i] = w[i - 16]
                .wrapping_add(s0)
                .wrapping_add(w[i - 7])
                .wrapping_add(s1);
        }
        let [mut a, mut b, mut c, mut d, mut e, mut f, mut g, mut hh] = h;
        for i in 0..64 {
            let s1 = e.rotate_right(6) ^ e.rotate_right(11) ^ e.rotate_right(25);
            let ch = (e & f) ^ ((!e) & g);
            let t1 = hh
                .wrapping_add(s1)
                .wrapping_add(ch)
                .wrapping_add(SHA256_K[i])
                .wrapping_add(w[i]);
            let s0 = a.rotate_right(2) ^ a.rotate_right(13) ^ a.rotate_right(22);
            let maj = (a & b) ^ (a & c) ^ (b & c);
            let t2 = s0.wrapping_add(maj);
            hh = g;
            g = f;
            f = e;
            e = d.wrapping_add(t1);
            d = c;
            c = b;
            b = a;
            a = t1.wrapping_add(t2);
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
    let mut out = String::with_capacity(64);
    for word in h {
        out.push_str(&format!("{:08x}", word));
    }
    out
}

fn json_string_quoted(text: &str) -> String {
    let mut out = String::with_capacity(text.len() + 2);
    append_escaped(&mut out, text);
    out
}

// ---------------------------------------------------------------------------
// PureScript FFI Exports
// ---------------------------------------------------------------------------

pub fn Test_JsonDecodingFFI_decodeText(doc: crate::UnknownType) -> crate::UnknownType {
    match doc.resolve() {
        purust_core::Value::Class(native) => {
            let text = native
                .downcast_ref::<String>()
                .expect("Test.JsonDecodingFFI: invalid DocText");
            let result = decode_text_fp(text.as_str());
            purust_core::Value::Class(Rc::new(result))
        }
        _ => panic!("Test.JsonDecodingFFI: expected DocText"),
    }
}

pub fn Test_JsonDecodingFFI_fingerprint(res: crate::UnknownType) -> String {
    match res.resolve() {
        purust_core::Value::Class(native) => {
            let decoded = native
                .downcast_ref::<Result<Payload, String>>()
                .expect("Test.JsonDecodingFFI: invalid PayloadResult");
            match decoded {
                Ok(payload) => sha256_hex(payload_canonical(payload).as_bytes()),
                Err(_) => String::new(),
            }
        }
        _ => panic!("Test.JsonDecodingFFI: expected PayloadResult"),
    }
}

pub fn Test_JsonDecodingFFI_drive(
    decode_text: purust_core::Func1<crate::UnknownType, crate::UnknownType>,
    fingerprint: purust_core::Func1<crate::UnknownType, String>,
) -> crate::UnknownType {
    crate::Value::Func1(purust_core::Func1::Shared(Rc::new(move |_| {
        let path =
            std::env::var("DIAG_CORPUS").expect("Test.JsonDecodingFFI: DIAG_CORPUS must be set");
        let raw = std::fs::read_to_string(&path)
            .unwrap_or_else(|e| panic!("Test.JsonDecodingFFI: cannot read {}: {}", path, e));
        let corpus_dom = parse_json(&raw)
            .unwrap_or_else(|e| panic!("Test.JsonDecodingFFI: corpus is not JSON: {}", e));
        let entries = as_array(&corpus_dom).expect("Test.JsonDecodingFFI: corpus must be an array");

        let mut names = Vec::with_capacity(entries.len());
        let mut docs = Vec::with_capacity(entries.len());
        let mut raw_contents = Vec::with_capacity(entries.len());
        let mut benchmark = Vec::with_capacity(entries.len());

        for entry in entries {
            let obj = as_object(entry).expect("corpus entry must be object");
            let name = req_field(obj, "name", as_string).expect("corpus entry name");
            let contents = req_field(obj, "contents", as_string).expect("corpus entry contents");
            let is_bench = opt_field(obj, "benchmark", as_bool)
                .expect("corpus entry benchmark")
                .unwrap_or(false);
            names.push(name);
            docs.push(purust_core::Value::Class(Rc::new(contents.clone())));
            raw_contents.push(contents);
            benchmark.push(is_bench);
        }

        let modules = entries.len();
        let indices: Vec<usize> = (0..modules).filter(|i| benchmark[*i]).collect();
        assert!(!indices.is_empty(), "Test.JsonDecodingFFI: no timed cases");

        let mut expected_json = Vec::with_capacity(modules);
        let mut expected_ast: Vec<Option<String>> = Vec::with_capacity(modules);
        for content in &raw_contents {
            let dom = parse_json(content).expect("corpus entry contents must be JSON");
            let mut canonical = String::new();
            append_canonical_json(&mut canonical, &dom);
            expected_json.push(sha256_hex(canonical.as_bytes()));
        }
        for doc in &docs {
            let fp = fingerprint(decode_text(doc.clone()));
            if fp.is_empty() {
                expected_ast.push(None);
            } else {
                expected_ast.push(Some(fp));
            }
        }

        // 2 warmups + 5 samples, dropping decoded results outside timed window.
        let mut samples_json = String::from("[");
        let mut best = f64::INFINITY;
        for pass in 0..7 {
            let start = Instant::now();
            let mut results: Vec<crate::UnknownType> = Vec::with_capacity(indices.len());
            for &idx in &indices {
                results.push(decode_text(docs[idx].clone()));
            }
            let elapsed_us = start.elapsed().as_nanos() as f64 / 1000.0;

            for (slot, result) in results.iter().enumerate() {
                let idx = indices[slot];
                let fp = fingerprint(result.clone());
                assert!(
                    !fp.is_empty() && expected_ast[idx].as_deref() == Some(fp.as_str()),
                    "Test.JsonDecodingFFI: unstable combined output on case {}",
                    names[idx]
                );
            }

            let drop_start = Instant::now();
            drop(results);
            let drop_us = drop_start.elapsed().as_nanos() as f64 / 1000.0;

            if pass >= 2 {
                if elapsed_us < best {
                    best = elapsed_us;
                }
                if pass > 2 {
                    samples_json.push(',');
                }
                samples_json.push_str(&format!(
                    "{{\"time_us\":{},\"drop_us\":{}}}",
                    elapsed_us, drop_us
                ));
            }
        }
        samples_json.push(']');

        let mut report = format!(
            "{{\"backend\":\"rust-ffi\",\"modules\":{},\"timed_cases\":{},\"names\":[",
            modules,
            indices.len()
        );
        for (idx, name) in names.iter().enumerate() {
            if idx > 0 {
                report.push(',');
            }
            report.push_str(&json_string_quoted(name));
        }
        report.push_str("],\"fingerprints\":[");
        for (idx, fp) in expected_ast.iter().enumerate() {
            if idx > 0 {
                report.push(',');
            }
            match fp {
                Some(h) => report.push_str(&json_string_quoted(h)),
                None => report.push_str("null"),
            }
        }
        report.push_str("],\"json_fingerprints\":[");
        for (idx, h) in expected_json.iter().enumerate() {
            if idx > 0 {
                report.push(',');
            }
            report.push_str(&json_string_quoted(h));
        }
        report.push_str("],\"phases\":{\"combined\":{\"samples\":");
        report.push_str(&samples_json);
        report.push_str(&format!(",\"time_us\":{}", best));
        report.push_str("}}}");
        println!("{}", report);
        crate::Value::Unit
    })))
}
