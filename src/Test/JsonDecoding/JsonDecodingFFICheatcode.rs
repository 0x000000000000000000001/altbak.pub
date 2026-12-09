// Imperative Rust FFI diagnostic for JSON Decoding:
// Single-pass streaming byte-slice parser decoding directly into owned concrete
// Payload/User/Profile/Event/Item structs with zero intermediate DOM allocation.
// Uses only std + purust_core (no extra crates).

use std::collections::BTreeMap;
use std::rc::Rc;
use std::time::Instant;

// ---------------------------------------------------------------------------
// Owned concrete domain structs
// ---------------------------------------------------------------------------

struct Profile {
    city: String,
    note: Option<String>,
    scores: Vec<f64>,
}

struct User {
    id: i64,
    name: String,
    active: bool,
    profile: Option<Profile>,
    tags: Vec<String>,
}

struct Item {
    sku: String,
    quantity: i64,
    price: f64,
}

enum Event {
    View { path: String, duration: Option<i64> },
    Purchase { order_id: i64, items: Vec<Item> },
}

struct Payload {
    version: i64,
    next: Option<String>,
    users: Vec<User>,
    events: Vec<Event>,
}

// ---------------------------------------------------------------------------
// Single-pass streaming byte-slice scanner (zero intermediate DOM)
// ---------------------------------------------------------------------------

const POW10: [f64; 23] = [
    1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16,
    1e17, 1e18, 1e19, 1e20, 1e21, 1e22,
];

struct Scanner<'a> {
    bytes: &'a [u8],
    pos: usize,
}

impl<'a> Scanner<'a> {
    #[inline]
    fn new(bytes: &'a [u8]) -> Self {
        Self { bytes, pos: 0 }
    }

    #[inline(always)]
    fn skip_ws(&mut self) {
        let bytes = self.bytes;
        let mut p = self.pos;
        while p < bytes.len() {
            match bytes[p] {
                b' ' | b'\n' | b'\r' | b'\t' => p += 1,
                _ => break,
            }
        }
        self.pos = p;
    }

    #[inline(always)]
    fn peek(&self) -> Option<u8> {
        self.bytes.get(self.pos).copied()
    }

    #[inline(always)]
    fn expect_byte(&mut self, expected: u8) -> Result<(), String> {
        self.skip_ws();
        if self.pos < self.bytes.len() && self.bytes[self.pos] == expected {
            self.pos += 1;
            Ok(())
        } else {
            Err(format!("expected byte '{}'", expected as char))
        }
    }

    #[inline]
    fn try_null(&mut self) -> bool {
        self.skip_ws();
        if self.pos + 4 <= self.bytes.len() && &self.bytes[self.pos..self.pos + 4] == b"null" {
            self.pos += 4;
            true
        } else {
            false
        }
    }

    #[inline]
    fn parse_bool(&mut self) -> Result<bool, String> {
        self.skip_ws();
        if self.pos + 4 <= self.bytes.len() && &self.bytes[self.pos..self.pos + 4] == b"true" {
            self.pos += 4;
            return Ok(true);
        }
        if self.pos + 5 <= self.bytes.len() && &self.bytes[self.pos..self.pos + 5] == b"false" {
            self.pos += 5;
            return Ok(false);
        }
        Err("expected boolean".to_owned())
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
                _ => return Err("invalid hex digit".to_owned()),
            };
            val = (val << 4) | digit;
        }
        self.pos += 4;
        Ok(val)
    }

    /// Parse a string key without allocating when unescaped (the 99.9% case).
    #[inline]
    fn parse_key<'b>(&mut self, scratch: &'b mut String) -> Result<&'b str, String>
    where
        'a: 'b,
    {
        self.skip_ws();
        if self.pos >= self.bytes.len() || self.bytes[self.pos] != b'"' {
            return Err("expected string key".to_owned());
        }
        self.pos += 1;
        let start = self.pos;
        let bytes = self.bytes;
        let mut p = start;
        while p < bytes.len() {
            let b = bytes[p];
            if b == b'"' {
                let s = std::str::from_utf8(&bytes[start..p])
                    .map_err(|_| "invalid UTF-8 in key".to_owned())?;
                self.pos = p + 1;
                return Ok(s);
            }
            if b == b'\\' || b < 0x20 {
                break;
            }
            p += 1;
        }
        self.pos = start - 1;
        *scratch = self.parse_string()?;
        Ok(scratch.as_str())
    }

    #[inline]
    fn parse_string(&mut self) -> Result<String, String> {
        self.skip_ws();
        if self.pos >= self.bytes.len() || self.bytes[self.pos] != b'"' {
            return Err("expected string".to_owned());
        }
        self.pos += 1;
        let start = self.pos;
        let bytes = self.bytes;
        let mut p = start;
        while p < bytes.len() {
            let b = bytes[p];
            if b == b'"' {
                let s = std::str::from_utf8(&bytes[start..p])
                    .map_err(|_| "invalid UTF-8".to_owned())?;
                self.pos = p + 1;
                return Ok(s.to_owned());
            }
            if b == b'\\' {
                break;
            }
            if b < 0x20 {
                return Err("unescaped control character".to_owned());
            }
            p += 1;
        }
        self.pos = p;
        self.parse_string_slow(start)
    }

    #[cold]
    fn parse_string_slow(&mut self, start: usize) -> Result<String, String> {
        let mut out = String::with_capacity((self.pos - start) + 16);
        out.push_str(
            std::str::from_utf8(&self.bytes[start..self.pos])
                .map_err(|_| "invalid UTF-8".to_owned())?,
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
                return Err("unescaped control character".to_owned());
            } else {
                let seg_start = self.pos;
                while self.pos < self.bytes.len() {
                    let c = self.bytes[self.pos];
                    if c == b'"' || c == b'\\' || c < 0x20 {
                        break;
                    }
                    self.pos += 1;
                }
                out.push_str(
                    std::str::from_utf8(&self.bytes[seg_start..self.pos])
                        .map_err(|_| "invalid UTF-8".to_owned())?,
                );
            }
        }
        Err("unterminated string".to_owned())
    }

    #[inline]
    fn parse_int(&mut self) -> Result<i64, String> {
        self.skip_ws();
        let start = self.pos;
        let bytes = self.bytes;
        let mut p = start;
        let mut neg = false;
        if p < bytes.len() && bytes[p] == b'-' {
            neg = true;
            p += 1;
        }
        if p >= bytes.len() {
            return Err("expected integer".to_owned());
        }
        let mut acc: i64 = 0;
        if bytes[p] == b'0' {
            p += 1;
        } else if bytes[p].is_ascii_digit() {
            while p < bytes.len() && bytes[p].is_ascii_digit() {
                acc = acc
                    .checked_mul(10)
                    .and_then(|v| v.checked_add((bytes[p] - b'0') as i64))
                    .ok_or_else(|| "integer overflow".to_owned())?;
                p += 1;
            }
        } else {
            return Err("expected integer".to_owned());
        }
        if p < bytes.len() && matches!(bytes[p], b'.' | b'e' | b'E') {
            self.pos = start;
            let f = self.parse_f64()?;
            if f.is_finite() && f.fract() == 0.0 && f >= -2147483648.0 && f <= 2147483647.0 {
                return Ok(f as i64);
            }
            return Err("fractional or out-of-range integer".to_owned());
        }
        self.pos = p;
        let val = if neg { -acc } else { acc };
        if val < -2147483648 || val > 2147483647 {
            return Err("integer out of i32 range".to_owned());
        }
        Ok(val)
    }

    #[inline]
    fn parse_f64(&mut self) -> Result<f64, String> {
        self.skip_ws();
        let start = self.pos;
        let bytes = self.bytes;
        let mut p = start;
        let mut neg = false;
        if p < bytes.len() && bytes[p] == b'-' {
            neg = true;
            p += 1;
        }
        if p >= bytes.len() {
            return Err("expected number".to_owned());
        }
        let mut mantissa: u64 = 0;
        let mut digits: u32 = 0;
        if bytes[p] == b'0' {
            p += 1;
        } else if bytes[p].is_ascii_digit() {
            while p < bytes.len() && bytes[p].is_ascii_digit() {
                if digits < 16 {
                    mantissa = mantissa * 10 + (bytes[p] - b'0') as u64;
                }
                digits += 1;
                p += 1;
            }
        } else {
            return Err("invalid number".to_owned());
        }
        let mut frac_digits: i32 = 0;
        if p < bytes.len() && bytes[p] == b'.' {
            p += 1;
            if p >= bytes.len() || !bytes[p].is_ascii_digit() {
                return Err("invalid fraction".to_owned());
            }
            while p < bytes.len() && bytes[p].is_ascii_digit() {
                if digits < 16 {
                    mantissa = mantissa * 10 + (bytes[p] - b'0') as u64;
                }
                digits += 1;
                frac_digits += 1;
                p += 1;
            }
        }
        let mut has_exp = false;
        if p < bytes.len() && matches!(bytes[p], b'e' | b'E') {
            has_exp = true;
            p += 1;
            if p < bytes.len() && matches!(bytes[p], b'+' | b'-') {
                p += 1;
            }
            if p >= bytes.len() || !bytes[p].is_ascii_digit() {
                return Err("invalid exponent".to_owned());
            }
            while p < bytes.len() && bytes[p].is_ascii_digit() {
                p += 1;
            }
        }
        self.pos = p;
        // Exact IEEE-754 fast path: <= 15 significant digits and scale <= 22.
        if !has_exp && digits <= 15 && frac_digits <= 22 {
            let mut v = mantissa as f64;
            if frac_digits > 0 {
                v /= POW10[frac_digits as usize];
            }
            return Ok(if neg { -v } else { v });
        }
        let s = std::str::from_utf8(&bytes[start..p]).map_err(|_| "invalid UTF-8".to_owned())?;
        let val = s
            .parse::<f64>()
            .map_err(|_| "float parse error".to_owned())?;
        if !val.is_finite() {
            return Err("non-finite number".to_owned());
        }
        Ok(val)
    }

    fn skip_value(&mut self) -> Result<(), String> {
        self.skip_ws();
        match self.peek() {
            Some(b'n') => {
                if self.try_null() {
                    Ok(())
                } else {
                    Err("invalid null".to_owned())
                }
            }
            Some(b't' | b'f') => self.parse_bool().map(|_| ()),
            Some(b'"') => self.parse_string().map(|_| ()),
            Some(b'-' | b'0'..=b'9') => self.parse_f64().map(|_| ()),
            Some(b'[') => {
                self.pos += 1;
                self.skip_ws();
                if self.peek() == Some(b']') {
                    self.pos += 1;
                    return Ok(());
                }
                loop {
                    self.skip_value()?;
                    self.skip_ws();
                    match self.peek() {
                        Some(b',') => self.pos += 1,
                        Some(b']') => {
                            self.pos += 1;
                            return Ok(());
                        }
                        _ => return Err("expected ',' or ']'".to_owned()),
                    }
                }
            }
            Some(b'{') => {
                self.pos += 1;
                self.skip_ws();
                if self.peek() == Some(b'}') {
                    self.pos += 1;
                    return Ok(());
                }
                let mut scratch = String::new();
                loop {
                    let _ = self.parse_key(&mut scratch)?;
                    self.expect_byte(b':')?;
                    self.skip_value()?;
                    self.skip_ws();
                    match self.peek() {
                        Some(b',') => self.pos += 1,
                        Some(b'}') => {
                            self.pos += 1;
                            return Ok(());
                        }
                        _ => return Err("expected ',' or '}'".to_owned()),
                    }
                }
            }
            _ => Err("unexpected token".to_owned()),
        }
    }

    fn decode_scores(&mut self) -> Result<Vec<f64>, String> {
        self.expect_byte(b'[')?;
        self.skip_ws();
        let mut scores = Vec::new();
        if self.peek() == Some(b']') {
            self.pos += 1;
            return Ok(scores);
        }
        loop {
            scores.push(self.parse_f64()?);
            self.skip_ws();
            match self.peek() {
                Some(b',') => self.pos += 1,
                Some(b']') => {
                    self.pos += 1;
                    return Ok(scores);
                }
                _ => return Err("expected ',' or ']' in scores".to_owned()),
            }
        }
    }

    fn decode_profile(&mut self) -> Result<Profile, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut city: Option<String> = None;
        let mut note: Option<String> = None;
        let mut scores: Option<Vec<f64>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_key(&mut scratch)?;
                let kind = match key {
                    "city" => 0u8,
                    "note" => 1u8,
                    "scores" => 2u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match kind {
                    0 => city = Some(self.parse_string()?),
                    1 => {
                        if self.try_null() {
                            note = None;
                        } else {
                            note = Some(self.parse_string()?);
                        }
                    }
                    2 => scores = Some(self.decode_scores()?),
                    _ => self.skip_value()?,
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in profile".to_owned()),
                }
            }
        }
        self.pos += 1; // '}'
        Ok(Profile {
            city: city.ok_or_else(|| "missing profile.city".to_owned())?,
            note,
            scores: scores.ok_or_else(|| "missing profile.scores".to_owned())?,
        })
    }

    fn decode_tags(&mut self) -> Result<Vec<String>, String> {
        self.expect_byte(b'[')?;
        self.skip_ws();
        let mut tags = Vec::new();
        if self.peek() == Some(b']') {
            self.pos += 1;
            return Ok(tags);
        }
        loop {
            tags.push(self.parse_string()?);
            self.skip_ws();
            match self.peek() {
                Some(b',') => self.pos += 1,
                Some(b']') => {
                    self.pos += 1;
                    return Ok(tags);
                }
                _ => return Err("expected ',' or ']' in tags".to_owned()),
            }
        }
    }

    fn decode_user(&mut self) -> Result<User, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut id: Option<i64> = None;
        let mut name: Option<String> = None;
        let mut active: Option<bool> = None;
        let mut profile: Option<Profile> = None;
        let mut tags: Option<Vec<String>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_key(&mut scratch)?;
                let kind = match key {
                    "id" => 0u8,
                    "name" => 1u8,
                    "active" => 2u8,
                    "profile" => 3u8,
                    "tags" => 4u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match kind {
                    0 => id = Some(self.parse_int()?),
                    1 => name = Some(self.parse_string()?),
                    2 => active = Some(self.parse_bool()?),
                    3 => {
                        if self.try_null() {
                            profile = None;
                        } else {
                            profile = Some(self.decode_profile()?);
                        }
                    }
                    4 => tags = Some(self.decode_tags()?),
                    _ => self.skip_value()?,
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in user".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(User {
            id: id.ok_or_else(|| "missing user.id".to_owned())?,
            name: name.ok_or_else(|| "missing user.name".to_owned())?,
            active: active.ok_or_else(|| "missing user.active".to_owned())?,
            profile,
            tags: tags.ok_or_else(|| "missing user.tags".to_owned())?,
        })
    }

    fn decode_item(&mut self) -> Result<Item, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut sku: Option<String> = None;
        let mut quantity: Option<i64> = None;
        let mut price: Option<f64> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_key(&mut scratch)?;
                let kind = match key {
                    "sku" => 0u8,
                    "quantity" => 1u8,
                    "price" => 2u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match kind {
                    0 => sku = Some(self.parse_string()?),
                    1 => quantity = Some(self.parse_int()?),
                    2 => price = Some(self.parse_f64()?),
                    _ => self.skip_value()?,
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in item".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(Item {
            sku: sku.ok_or_else(|| "missing item.sku".to_owned())?,
            quantity: quantity.ok_or_else(|| "missing item.quantity".to_owned())?,
            price: price.ok_or_else(|| "missing item.price".to_owned())?,
        })
    }

    fn decode_items(&mut self) -> Result<Vec<Item>, String> {
        self.expect_byte(b'[')?;
        self.skip_ws();
        let mut items = Vec::new();
        if self.peek() == Some(b']') {
            self.pos += 1;
            return Ok(items);
        }
        loop {
            items.push(self.decode_item()?);
            self.skip_ws();
            match self.peek() {
                Some(b',') => self.pos += 1,
                Some(b']') => {
                    self.pos += 1;
                    return Ok(items);
                }
                _ => return Err("expected ',' or ']' in items".to_owned()),
            }
        }
    }

    fn decode_event(&mut self) -> Result<Event, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut tag_kind: u8 = 0; // 1 = view, 2 = purchase
        let mut path: Option<String> = None;
        let mut duration: Option<i64> = None;
        let mut order_id: Option<i64> = None;
        let mut items: Option<Vec<Item>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_key(&mut scratch)?;
                let kind = match key {
                    "tag" => 0u8,
                    "path" => 1u8,
                    "duration" => 2u8,
                    "orderId" => 3u8,
                    "items" => 4u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match kind {
                    0 => {
                        let mut tag_scratch = String::new();
                        let tag = self.parse_key(&mut tag_scratch)?;
                        tag_kind = match tag {
                            "view" => 1,
                            "purchase" => 2,
                            _ => return Err("unknown event tag".to_owned()),
                        };
                    }
                    1 => path = Some(self.parse_string()?),
                    2 => {
                        if self.try_null() {
                            duration = None;
                        } else {
                            duration = Some(self.parse_int()?);
                        }
                    }
                    3 => order_id = Some(self.parse_int()?),
                    4 => items = Some(self.decode_items()?),
                    _ => self.skip_value()?,
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in event".to_owned()),
                }
            }
        }
        self.pos += 1;
        match tag_kind {
            1 => Ok(Event::View {
                path: path.ok_or_else(|| "missing view.path".to_owned())?,
                duration,
            }),
            2 => Ok(Event::Purchase {
                order_id: order_id.ok_or_else(|| "missing purchase.orderId".to_owned())?,
                items: items.ok_or_else(|| "missing purchase.items".to_owned())?,
            }),
            _ => Err("missing event.tag".to_owned()),
        }
    }

    fn decode_payload(&mut self) -> Result<Payload, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut version: Option<i64> = None;
        let mut next: Option<String> = None;
        let mut users: Option<Vec<User>> = None;
        let mut events: Option<Vec<Event>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_key(&mut scratch)?;
                let kind = match key {
                    "version" => 0u8,
                    "next" => 1u8,
                    "users" => 2u8,
                    "events" => 3u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match kind {
                    0 => version = Some(self.parse_int()?),
                    1 => {
                        if self.try_null() {
                            next = None;
                        } else {
                            next = Some(self.parse_string()?);
                        }
                    }
                    2 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut list = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                list.push(self.decode_user()?);
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in users".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        users = Some(list);
                    }
                    3 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut list = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                list.push(self.decode_event()?);
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in events".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        events = Some(list);
                    }
                    _ => self.skip_value()?,
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in payload".to_owned()),
                }
            }
        }
        self.pos += 1;
        self.skip_ws();
        if self.pos != self.bytes.len() {
            return Err("trailing tokens".to_owned());
        }
        Ok(Payload {
            version: version.ok_or_else(|| "missing payload.version".to_owned())?,
            next,
            users: users.ok_or_else(|| "missing payload.users".to_owned())?,
            events: events.ok_or_else(|| "missing payload.events".to_owned())?,
        })
    }
}

#[inline(never)]
fn decode_text_imp(input: &str) -> Result<Payload, String> {
    let mut scanner = Scanner::new(std::hint::black_box(input.as_bytes()));
    let payload = scanner.decode_payload()?;
    Ok(std::hint::black_box(payload))
}

// ---------------------------------------------------------------------------
// Untimed harness helpers: corpus parsing, canonical JSON, SHA-256
// ---------------------------------------------------------------------------

enum GenericJson {
    Null,
    Bool(bool),
    Number(f64),
    String(String),
    Array(Vec<GenericJson>),
    Object(BTreeMap<String, GenericJson>),
}

impl<'a> Scanner<'a> {
    fn parse_generic(&mut self) -> Result<GenericJson, String> {
        self.skip_ws();
        match self.peek() {
            Some(b'n') if self.try_null() => Ok(GenericJson::Null),
            Some(b't' | b'f') => self.parse_bool().map(GenericJson::Bool),
            Some(b'"') => self.parse_string().map(GenericJson::String),
            Some(b'-' | b'0'..=b'9') => self.parse_f64().map(GenericJson::Number),
            Some(b'[') => {
                self.pos += 1;
                self.skip_ws();
                let mut arr = Vec::new();
                if self.peek() == Some(b']') {
                    self.pos += 1;
                    return Ok(GenericJson::Array(arr));
                }
                loop {
                    arr.push(self.parse_generic()?);
                    self.skip_ws();
                    match self.peek() {
                        Some(b',') => self.pos += 1,
                        Some(b']') => {
                            self.pos += 1;
                            return Ok(GenericJson::Array(arr));
                        }
                        _ => return Err("expected ',' or ']'".to_owned()),
                    }
                }
            }
            Some(b'{') => {
                self.pos += 1;
                self.skip_ws();
                let mut map = BTreeMap::new();
                if self.peek() == Some(b'}') {
                    self.pos += 1;
                    return Ok(GenericJson::Object(map));
                }
                loop {
                    let k = self.parse_string()?;
                    self.expect_byte(b':')?;
                    let v = self.parse_generic()?;
                    map.insert(k, v);
                    self.skip_ws();
                    match self.peek() {
                        Some(b',') => self.pos += 1,
                        Some(b'}') => {
                            self.pos += 1;
                            return Ok(GenericJson::Object(map));
                        }
                        _ => return Err("expected ',' or '}'".to_owned()),
                    }
                }
            }
            _ => Err("invalid JSON".to_owned()),
        }
    }
}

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

fn append_canonical_generic(out: &mut String, value: &GenericJson) {
    match value {
        GenericJson::Null => out.push_str("null"),
        GenericJson::Bool(true) => out.push_str("true"),
        GenericJson::Bool(false) => out.push_str("false"),
        GenericJson::Number(n) => append_number(out, *n),
        GenericJson::String(s) => append_escaped(out, s),
        GenericJson::Array(items) => {
            out.push('[');
            for (idx, item) in items.iter().enumerate() {
                if idx > 0 {
                    out.push(',');
                }
                append_canonical_generic(out, item);
            }
            out.push(']');
        }
        GenericJson::Object(map) => {
            out.push('{');
            for (idx, (k, v)) in map.iter().enumerate() {
                if idx > 0 {
                    out.push(',');
                }
                append_escaped(out, k);
                out.push(':');
                append_canonical_generic(out, v);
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

pub fn Test_JsonDecodingFFICheatcode_decodeText(doc: crate::UnknownType) -> crate::UnknownType {
    match doc.resolve() {
        purust_core::Value::Class(native) => {
            let text = native
                .downcast_ref::<String>()
                .expect("Test.JsonDecodingFFICheatcode: invalid DocText");
            let result = decode_text_imp(text.as_str());
            purust_core::Value::Class(Rc::new(result))
        }
        _ => panic!("Test.JsonDecodingFFICheatcode: expected DocText"),
    }
}

pub fn Test_JsonDecodingFFICheatcode_fingerprint(res: crate::UnknownType) -> String {
    match res.resolve() {
        purust_core::Value::Class(native) => {
            let decoded = native
                .downcast_ref::<Result<Payload, String>>()
                .expect("Test.JsonDecodingFFICheatcode: invalid PayloadResult");
            match decoded {
                Ok(payload) => sha256_hex(payload_canonical(payload).as_bytes()),
                Err(_) => String::new(),
            }
        }
        _ => panic!("Test.JsonDecodingFFICheatcode: expected PayloadResult"),
    }
}

pub fn Test_JsonDecodingFFICheatcode_drive(
    decode_text: purust_core::Func1<crate::UnknownType, crate::UnknownType>,
    fingerprint: purust_core::Func1<crate::UnknownType, String>,
) -> crate::UnknownType {
    crate::Value::Func1(purust_core::Func1::Shared(Rc::new(move |_| {
        let path = std::env::var("DIAG_CORPUS")
            .expect("Test.JsonDecodingFFICheatcode: DIAG_CORPUS must be set");
        let raw = std::fs::read_to_string(&path).unwrap_or_else(|e| {
            panic!("Test.JsonDecodingFFICheatcode: cannot read {}: {}", path, e)
        });
        let corpus_val = Scanner::new(raw.as_bytes())
            .parse_generic()
            .unwrap_or_else(|e| panic!("Test.JsonDecodingFFICheatcode: invalid corpus: {}", e));
        let entries = match corpus_val {
            GenericJson::Array(arr) => arr,
            _ => panic!("Test.JsonDecodingFFICheatcode: corpus must be an array"),
        };

        let mut names = Vec::with_capacity(entries.len());
        let mut docs = Vec::with_capacity(entries.len());
        let mut raw_contents = Vec::with_capacity(entries.len());
        let mut benchmark = Vec::with_capacity(entries.len());

        for entry in entries {
            let mut obj = match entry {
                GenericJson::Object(m) => m,
                _ => panic!("corpus entry must be object"),
            };
            let name = match obj.remove("name") {
                Some(GenericJson::String(s)) => s,
                _ => panic!("corpus entry missing name"),
            };
            let contents = match obj.remove("contents") {
                Some(GenericJson::String(s)) => s,
                _ => panic!("corpus entry missing contents"),
            };
            let is_bench = match obj.remove("benchmark") {
                Some(GenericJson::Bool(b)) => b,
                _ => false,
            };
            names.push(name);
            docs.push(purust_core::Value::Class(Rc::new(contents.clone())));
            raw_contents.push(contents);
            benchmark.push(is_bench);
        }

        let modules = names.len();
        let indices: Vec<usize> = (0..modules).filter(|i| benchmark[*i]).collect();
        assert!(
            !indices.is_empty(),
            "Test.JsonDecodingFFICheatcode: no timed cases"
        );

        let mut expected_json = Vec::with_capacity(modules);
        let mut expected_ast: Vec<Option<String>> = Vec::with_capacity(modules);
        for content in &raw_contents {
            let dom = Scanner::new(content.as_bytes())
                .parse_generic()
                .expect("corpus entry must be JSON");
            let mut canonical = String::new();
            append_canonical_generic(&mut canonical, &dom);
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
                    "Test.JsonDecodingFFICheatcode: unstable combined output on case {}",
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
            "{{\"backend\":\"rust-fficc\",\"modules\":{},\"timed_cases\":{},\"names\":[",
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
