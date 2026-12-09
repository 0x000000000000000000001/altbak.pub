// Imperative Rust FFI diagnostic for JSON to Typed AST:
// Single-pass byte-slice streaming parser directly into owned concrete Module structs
// (Box<Expr>, Box<Binder>, Rc<ExprType>, Vec<...>) + eager fixed-point type-table
// resolution + lexical source-usage validation (mirroring typed-ast.cc, zero DOM!).
// Canonical `moduleJson` fingerprint + SHA-256 computed strictly outside timed intervals.
// Uses only std + purust_core (no extra crates).

use std::collections::{BTreeMap, HashSet};
use std::rc::Rc;
use std::time::Instant;

// ---------------------------------------------------------------------------
// Owned concrete Typed AST structs
// ---------------------------------------------------------------------------

struct SourcePos {
    line: i64,
    column: i64,
}

struct SourceSpan {
    path: String,
    start: SourcePos,
    end: SourcePos,
}

type TypePtr = Rc<ExprType>;

struct Constraint {
    parts: Vec<String>,
    args: Vec<TypePtr>,
}

enum ExprType {
    Int,
    Number,
    String,
    Char,
    Boolean,
    Unit,
    Any,
    TypeLevelString(String),
    Array(TypePtr),
    TypeVar(String),
    Adt {
        parts: Vec<String>,
        args: Vec<TypePtr>,
    },
    TypeApp {
        constructor: TypePtr,
        args: Vec<TypePtr>,
    },
    Func {
        args: Vec<TypePtr>,
        ret: TypePtr,
    },
    Row {
        fields: Vec<(String, TypePtr)>,
        tail: Option<TypePtr>,
    },
    Record(TypePtr),
    ForAll {
        vars: Vec<String>,
        body: TypePtr,
    },
    ConstrainedType {
        constraints: Vec<Constraint>,
        body: TypePtr,
    },
}

struct BindingUsage {
    binding_id: i64,
    max_uses: Option<i64>,
    has_escaping: Option<bool>,
}

struct VariableUse {
    binding_id: i64,
    last_local: Option<bool>,
}

struct SourceUsage {
    binding: Option<BindingUsage>,
    variable: Option<VariableUse>,
}

#[derive(Clone, Copy)]
enum ConstructorType {
    ProductType,
    SumType,
}

enum Meta {
    IsConstructor(ConstructorType, Vec<String>),
    IsNewtype,
    IsTypeClassConstructor,
    IsForeign,
    IsWhere,
    IsSyntheticApp,
}

struct Ann {
    span: SourceSpan,
    meta: Option<Meta>,
    ty: Option<TypePtr>,
    usage: Option<SourceUsage>,
}

struct Qualified {
    module: Option<String>,
    name: String,
}

enum Literal<T> {
    Int(i64),
    Number(f64),
    String(String),
    Char(String),
    Boolean(bool),
    Array(Vec<T>),
    Record(Vec<(String, T)>),
}

struct Guard {
    condition: Box<Expr>,
    value: Box<Expr>,
}

enum CaseGuard {
    Unconditional(Box<Expr>),
    Guarded(Vec<Guard>),
}

struct CaseAlternative {
    binders: Vec<Box<Binder>>,
    result: CaseGuard,
}

struct Binding {
    ann: Ann,
    name: String,
    expr: Box<Expr>,
}

enum Bind {
    NonRec(Binding),
    Rec(Vec<Binding>),
}

enum Expr {
    Var(Ann, Qualified),
    Lit(Ann, Box<Literal<Box<Expr>>>),
    Constructor(Ann, String, String, Vec<String>),
    Accessor(Ann, Box<Expr>, String),
    Update(Ann, Box<Expr>, Vec<(String, Box<Expr>)>),
    Abs(Ann, String, Box<Expr>),
    App(Ann, Box<Expr>, Box<Expr>),
    Case(Ann, Vec<Box<Expr>>, Vec<CaseAlternative>),
    Let(Ann, Vec<Bind>, Box<Expr>),
    TypeApp(Ann, Box<Expr>, TypePtr),
}

enum Binder {
    Null(Ann),
    Var(Ann, String),
    Named(Ann, String, Box<Binder>),
    Lit(Ann, Box<Literal<Box<Binder>>>),
    Constructor(Ann, Qualified, Qualified, Vec<Box<Binder>>),
}

struct Import {
    ann: Ann,
    module: String,
}

struct ReExport {
    module: String,
    ident: String,
}

struct DataConstructor {
    name: String,
    fields: Vec<TypePtr>,
}

struct DataDecl {
    name: String,
    vars: Vec<String>,
    constructors: Vec<DataConstructor>,
}

struct ClassDecl {
    name: String,
    vars: Vec<String>,
    superclasses: Vec<Constraint>,
    methods: Vec<(String, TypePtr)>,
}

enum Comment {
    Line(String),
    Block(String),
}

struct ForeignEntry {
    ident: String,
    ty: Option<TypePtr>,
}

struct Module {
    name: String,
    path: String,
    span: SourceSpan,
    imports: Vec<Import>,
    exports: Vec<String>,
    re_exports: Vec<ReExport>,
    data_decls: Vec<DataDecl>,
    class_decls: Vec<ClassDecl>,
    decls: Vec<Bind>,
    foreign: Vec<ForeignEntry>,
    comments: Vec<Comment>,
}

// ---------------------------------------------------------------------------
// Eager fixed-point TypeTable resolution
// ---------------------------------------------------------------------------

enum RawType {
    Prim(TypePtr),
    TypeLevelString(String),
    TypeVar(String),
    Adt {
        parts: Vec<String>,
        args: Vec<i64>,
    },
    TypeApp {
        constructor: i64,
        args: Vec<i64>,
    },
    Func {
        args: Vec<i64>,
        ret: i64,
    },
    Array(i64),
    Record(i64),
    Row {
        fields: Vec<(String, i64)>,
        tail: Option<i64>,
    },
    ForAll {
        vars: Vec<String>,
        body: i64,
    },
    ConstrainedType {
        constraints: Vec<(Vec<String>, Vec<i64>)>,
        body: i64,
    },
}

struct PrimCache {
    int: TypePtr,
    number: TypePtr,
    string: TypePtr,
    char_ty: TypePtr,
    boolean: TypePtr,
    unit: TypePtr,
    any: TypePtr,
}

impl PrimCache {
    fn new() -> Self {
        Self {
            int: Rc::new(ExprType::Int),
            number: Rc::new(ExprType::Number),
            string: Rc::new(ExprType::String),
            char_ty: Rc::new(ExprType::Char),
            boolean: Rc::new(ExprType::Boolean),
            unit: Rc::new(ExprType::Unit),
            any: Rc::new(ExprType::Any),
        }
    }

    #[inline]
    fn lookup(&self, tag: &str) -> Option<TypePtr> {
        Some(match tag {
            "Int" => self.int.clone(),
            "Number" => self.number.clone(),
            "String" => self.string.clone(),
            "Char" => self.char_ty.clone(),
            "Boolean" => self.boolean.clone(),
            "Unit" => self.unit.clone(),
            "Any" => self.any.clone(),
            _ => return None,
        })
    }
}

struct TypeTable {
    memo: Vec<TypePtr>,
    any: TypePtr,
}

impl TypeTable {
    fn build(raw_entries: Vec<RawType>, any: TypePtr) -> Self {
        let count = raw_entries.len();
        let mut entries: Vec<Option<RawType>> = raw_entries.into_iter().map(Some).collect();
        let mut memo: Vec<Option<TypePtr>> = vec![None; count];
        let mut pending: Vec<usize> = (0..count).collect();

        let settled = |memo: &[Option<TypePtr>], id: i64| -> bool {
            id >= 0 && (id as usize) < count && memo[id as usize].is_some()
        };

        let is_ready = |memo: &[Option<TypePtr>], raw: &RawType| -> bool {
            let all_ok = |ids: &[i64]| ids.iter().all(|&id| settled(memo, id));
            match raw {
                RawType::Prim(_) | RawType::TypeLevelString(_) | RawType::TypeVar(_) => true,
                RawType::Adt { args, .. } => all_ok(args),
                RawType::TypeApp { constructor, args } => settled(memo, *constructor) && all_ok(args),
                RawType::Func { args, ret } => all_ok(args) && settled(memo, *ret),
                RawType::Array(el) => settled(memo, *el),
                RawType::Record(row) => settled(memo, *row),
                RawType::Row { fields, tail } => {
                    fields.iter().all(|(_, id)| settled(memo, *id))
                        && tail.map_or(true, |t| settled(memo, t))
                }
                RawType::ForAll { body, .. } => settled(memo, *body),
                RawType::ConstrainedType { constraints, body } => {
                    constraints.iter().all(|(_, args)| all_ok(args)) && settled(memo, *body)
                }
            }
        };

        let resolve_id = |memo: &[Option<TypePtr>], id: i64| -> TypePtr {
            if id >= 0 && (id as usize) < count {
                if let Some(ref ty) = memo[id as usize] {
                    return ty.clone();
                }
            }
            any.clone()
        };

        let instantiate = |memo: &[Option<TypePtr>], raw: RawType| -> TypePtr {
            match raw {
                RawType::Prim(p) => p,
                RawType::TypeLevelString(s) => Rc::new(ExprType::TypeLevelString(s)),
                RawType::TypeVar(s) => Rc::new(ExprType::TypeVar(s)),
                RawType::Adt { parts, args } => Rc::new(ExprType::Adt {
                    parts,
                    args: args.into_iter().map(|id| resolve_id(memo, id)).collect(),
                }),
                RawType::TypeApp { constructor, args } => Rc::new(ExprType::TypeApp {
                    constructor: resolve_id(memo, constructor),
                    args: args.into_iter().map(|id| resolve_id(memo, id)).collect(),
                }),
                RawType::Func { args, ret } => Rc::new(ExprType::Func {
                    args: args.into_iter().map(|id| resolve_id(memo, id)).collect(),
                    ret: resolve_id(memo, ret),
                }),
                RawType::Array(el) => Rc::new(ExprType::Array(resolve_id(memo, el))),
                RawType::Record(row) => Rc::new(ExprType::Record(resolve_id(memo, row))),
                RawType::Row { fields, tail } => Rc::new(ExprType::Row {
                    fields: fields
                        .into_iter()
                        .map(|(l, id)| (l, resolve_id(memo, id)))
                        .collect(),
                    tail: tail.map(|id| resolve_id(memo, id)),
                }),
                RawType::ForAll { vars, body } => Rc::new(ExprType::ForAll {
                    vars,
                    body: resolve_id(memo, body),
                }),
                RawType::ConstrainedType { constraints, body } => {
                    Rc::new(ExprType::ConstrainedType {
                        constraints: constraints
                            .into_iter()
                            .map(|(parts, args)| Constraint {
                                parts,
                                args: args.into_iter().map(|id| resolve_id(memo, id)).collect(),
                            })
                            .collect(),
                        body: resolve_id(memo, body),
                    })
                }
            }
        };

        while !pending.is_empty() {
            let previous = pending.len();
            let mut kept = 0usize;
            for i in 0..pending.len() {
                let idx = pending[i];
                if is_ready(&memo, entries[idx].as_ref().unwrap()) {
                    let raw = entries[idx].take().unwrap();
                    memo[idx] = Some(instantiate(&memo, raw));
                } else {
                    pending[kept] = idx;
                    kept += 1;
                }
            }
            pending.truncate(kept);
            if kept == previous {
                let first = pending.remove(0);
                let raw = entries[first].take().unwrap();
                memo[first] = Some(instantiate(&memo, raw));
            }
        }

        let resolved = memo
            .into_iter()
            .map(|opt_ty| opt_ty.unwrap_or_else(|| any.clone()))
            .collect();
        Self {
            memo: resolved,
            any,
        }
    }

    #[inline]
    fn size(&self) -> usize {
        self.memo.len()
    }

    #[inline]
    fn resolve(&self, id: i64) -> TypePtr {
        if id >= 0 && (id as usize) < self.memo.len() {
            self.memo[id as usize].clone()
        } else {
            self.any.clone()
        }
    }

    #[inline]
    fn resolve_checked(&self, id: i64) -> Result<TypePtr, String> {
        if id < 0 || (id as usize) >= self.memo.len() {
            return Err(format!("type id {} out of bounds", id));
        }
        Ok(self.memo[id as usize].clone())
    }
}

// ---------------------------------------------------------------------------
// Streaming byte-slice JSON scanner (zero intermediate DOM)
// ---------------------------------------------------------------------------

const POW10: [f64; 23] = [
    1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16,
    1e17, 1e18, 1e19, 1e20, 1e21, 1e22,
];

#[inline]
fn empty_span() -> SourceSpan {
    SourceSpan {
        path: "<internal>".to_owned(),
        start: SourcePos { line: 0, column: 0 },
        end: SourcePos { line: 0, column: 0 },
    }
}

struct Scanner<'a> {
    bytes: &'a [u8],
    pos: usize,
}

impl<'a> Scanner<'a> {
    #[inline]
    fn new(bytes: &'a [u8]) -> Self {
        Self { bytes, pos: 0 }
    }

    #[inline]
    fn from_range(bytes: &'a [u8], start: usize, end: usize) -> Self {
        Self {
            bytes: &bytes[start..end],
            pos: 0,
        }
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
            Err(format!("expected '{}'", expected as char))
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

    #[inline]
    fn parse_str_ref<'b>(&mut self, scratch: &'b mut String) -> Result<&'b str, String>
    where
        'a: 'b,
    {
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
                    _ => return Err("invalid escape".to_owned()),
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
    fn parse_i64(&mut self) -> Result<i64, String> {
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
            if f.is_finite() && f.fract() == 0.0 {
                return Ok(f as i64);
            }
            return Err("fractional integer".to_owned());
        }
        self.pos = p;
        Ok(if neg { -acc } else { acc })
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

    /// Fast zero-allocation skip over any JSON value, returning its (start, end) byte span.
    #[inline]
    fn skip_value_span(&mut self) -> Result<(usize, usize), String> {
        self.skip_ws();
        let start = self.pos;
        let bytes = self.bytes;
        if start >= bytes.len() {
            return Err("unexpected EOF".to_owned());
        }
        match bytes[start] {
            b'{' | b'[' => {
                let mut depth: usize = 0;
                let mut p = start;
                while p < bytes.len() {
                    match bytes[p] {
                        b'"' => {
                            p += 1;
                            while p < bytes.len() {
                                let b = bytes[p];
                                if b == b'"' {
                                    p += 1;
                                    break;
                                }
                                if b == b'\\' {
                                    p += 2;
                                    continue;
                                }
                                p += 1;
                            }
                        }
                        b'{' | b'[' => {
                            depth += 1;
                            p += 1;
                        }
                        b'}' | b']' => {
                            depth -= 1;
                            p += 1;
                            if depth == 0 {
                                self.pos = p;
                                return Ok((start, p));
                            }
                        }
                        _ => p += 1,
                    }
                }
                Err("unterminated container".to_owned())
            }
            b'"' => {
                let mut p = start + 1;
                while p < bytes.len() {
                    let b = bytes[p];
                    if b == b'"' {
                        self.pos = p + 1;
                        return Ok((start, p + 1));
                    }
                    if b == b'\\' {
                        p += 2;
                        continue;
                    }
                    p += 1;
                }
                Err("unterminated string".to_owned())
            }
            b'n' => {
                if self.try_null() {
                    Ok((start, self.pos))
                } else {
                    Err("invalid null".to_owned())
                }
            }
            b't' | b'f' => {
                let _ = self.parse_bool()?;
                Ok((start, self.pos))
            }
            b'-' | b'0'..=b'9' => {
                let _ = self.parse_f64()?;
                Ok((start, self.pos))
            }
            _ => Err("unexpected byte".to_owned()),
        }
    }

    fn decode_string_list(&mut self) -> Result<Vec<String>, String> {
        self.expect_byte(b'[')?;
        self.skip_ws();
        let mut out = Vec::new();
        if self.peek() == Some(b']') {
            self.pos += 1;
            return Ok(out);
        }
        loop {
            out.push(self.parse_string()?);
            self.skip_ws();
            match self.peek() {
                Some(b',') => self.pos += 1,
                Some(b']') => {
                    self.pos += 1;
                    return Ok(out);
                }
                _ => return Err("expected ',' or ']'".to_owned()),
            }
        }
    }

    fn decode_id_list(&mut self) -> Result<Vec<i64>, String> {
        self.expect_byte(b'[')?;
        self.skip_ws();
        let mut out = Vec::new();
        if self.peek() == Some(b']') {
            self.pos += 1;
            return Ok(out);
        }
        loop {
            out.push(self.parse_i64()?);
            self.skip_ws();
            match self.peek() {
                Some(b',') => self.pos += 1,
                Some(b']') => {
                    self.pos += 1;
                    return Ok(out);
                }
                _ => return Err("expected ',' or ']'".to_owned()),
            }
        }
    }

    fn decode_module_name(&mut self) -> Result<String, String> {
        self.expect_byte(b'[')?;
        self.skip_ws();
        let mut out = String::new();
        if self.peek() == Some(b']') {
            self.pos += 1;
            return Ok(out);
        }
        let mut scratch = String::new();
        let mut first = true;
        loop {
            if !first {
                out.push('.');
            }
            first = false;
            out.push_str(self.parse_str_ref(&mut scratch)?);
            self.skip_ws();
            match self.peek() {
                Some(b',') => self.pos += 1,
                Some(b']') => {
                    self.pos += 1;
                    return Ok(out);
                }
                _ => return Err("expected ',' or ']' in moduleName".to_owned()),
            }
        }
    }

    fn decode_string_literal(&mut self) -> Result<String, String> {
        self.skip_ws();
        if self.peek() == Some(b'"') {
            return self.parse_string();
        }
        let codes = self.decode_id_list()?;
        let mut out = String::with_capacity(codes.len());
        for cp in codes {
            if !(0..=0x10ffff).contains(&cp) {
                return Err("invalid code point".to_owned());
            }
            let ch = char::from_u32(cp as u32).ok_or_else(|| "invalid unicode scalar".to_owned())?;
            out.push(ch);
        }
        Ok(out)
    }

    fn decode_string_literal_list(&mut self) -> Result<Vec<String>, String> {
        self.expect_byte(b'[')?;
        self.skip_ws();
        let mut out = Vec::new();
        if self.peek() == Some(b']') {
            self.pos += 1;
            return Ok(out);
        }
        loop {
            out.push(self.decode_string_literal()?);
            self.skip_ws();
            match self.peek() {
                Some(b',') => self.pos += 1,
                Some(b']') => {
                    self.pos += 1;
                    return Ok(out);
                }
                _ => return Err("expected ',' or ']'".to_owned()),
            }
        }
    }

    fn decode_source_pos(&mut self) -> Result<SourcePos, String> {
        self.expect_byte(b'[')?;
        let line = self.parse_i64()?;
        self.expect_byte(b',')?;
        let column = self.parse_i64()?;
        self.expect_byte(b']')?;
        Ok(SourcePos { line, column })
    }

    fn decode_source_span(&mut self, path: &str) -> Result<SourceSpan, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut start: Option<SourcePos> = None;
        let mut end: Option<SourcePos> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let kind = match key {
                    "start" => 0u8,
                    "end" => 1u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match kind {
                    0 => start = Some(self.decode_source_pos()?),
                    1 => end = Some(self.decode_source_pos()?),
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in sourceSpan".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(SourceSpan {
            path: path.to_owned(),
            start: start.ok_or_else(|| "missing sourceSpan.start".to_owned())?,
            end: end.ok_or_else(|| "missing sourceSpan.end".to_owned())?,
        })
    }

    fn decode_raw_type(&mut self, prims: &PrimCache) -> Result<RawType, String> {
        self.skip_ws();
        if self.peek() == Some(b'"') {
            let mut scratch = String::new();
            let s = self.parse_str_ref(&mut scratch)?;
            return prims
                .lookup(s)
                .map(RawType::Prim)
                .ok_or_else(|| format!("unknown prim type {}", s));
        }
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut tag: Option<String> = None;
        let mut type_var_fallback: Option<String> = None;
        let mut fqn: Option<Vec<String>> = None;
        let mut args: Option<Vec<i64>> = None;
        let mut constructor: Option<i64> = None;
        let mut ret: Option<i64> = None;
        let mut element: Option<i64> = None;
        let mut row: Option<i64> = None;
        let mut name: Option<String> = None;
        let mut value: Option<String> = None;
        let mut fields: Option<Vec<(String, i64)>> = None;
        let mut tail: Option<i64> = None;
        let mut vars: Option<Vec<String>> = None;
        let mut body: Option<i64> = None;
        let mut constraints: Option<Vec<(Vec<String>, Vec<i64>)>> = None;

        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let kind = match key {
                    "type" => 0u8,
                    "TypeVar" => 1u8,
                    "fqn" => 2u8,
                    "args" => 3u8,
                    "constructor" => 4u8,
                    "ret" => 5u8,
                    "element" => 6u8,
                    "row" => 7u8,
                    "name" => 8u8,
                    "value" => 9u8,
                    "fields" => 10u8,
                    "tail" => 11u8,
                    "vars" => 12u8,
                    "body" => 13u8,
                    "constraints" => 14u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match kind {
                    0 => tag = Some(self.parse_string()?),
                    1 => type_var_fallback = Some(self.parse_string()?),
                    2 => fqn = Some(self.decode_string_list()?),
                    3 => args = Some(self.decode_id_list()?),
                    4 => constructor = Some(self.parse_i64()?),
                    5 => ret = Some(self.parse_i64()?),
                    6 => element = Some(self.parse_i64()?),
                    7 => row = Some(self.parse_i64()?),
                    8 => name = Some(self.parse_string()?),
                    9 => value = Some(self.parse_string()?),
                    10 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut fvec = Vec::new();
                        if self.peek() != Some(b']') {
                            let mut fscratch = String::new();
                            loop {
                                self.expect_byte(b'{')?;
                                self.skip_ws();
                                let mut lbl: Option<String> = None;
                                let mut fty: Option<i64> = None;
                                if self.peek() != Some(b'}') {
                                    loop {
                                        let fk = self.parse_str_ref(&mut fscratch)?;
                                        let fkind = match fk {
                                            "label" => 0u8,
                                            "type" => 1u8,
                                            _ => 255u8,
                                        };
                                        self.expect_byte(b':')?;
                                        match fkind {
                                            0 => lbl = Some(self.parse_string()?),
                                            1 => fty = Some(self.parse_i64()?),
                                            _ => {
                                                let _ = self.skip_value_span()?;
                                            }
                                        }
                                        self.skip_ws();
                                        match self.peek() {
                                            Some(b',') => self.pos += 1,
                                            Some(b'}') => break,
                                            _ => return Err("expected ',' or '}' in Row field".to_owned()),
                                        }
                                    }
                                }
                                self.pos += 1;
                                fvec.push((
                                    lbl.ok_or_else(|| "missing Row field label".to_owned())?,
                                    fty.ok_or_else(|| "missing Row field type".to_owned())?,
                                ));
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in Row fields".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        fields = Some(fvec);
                    }
                    11 => {
                        if !self.try_null() {
                            tail = Some(self.parse_i64()?);
                        }
                    }
                    12 => vars = Some(self.decode_string_list()?),
                    13 => body = Some(self.parse_i64()?),
                    14 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut cvec = Vec::new();
                        if self.peek() != Some(b']') {
                            let mut cscratch = String::new();
                            loop {
                                self.expect_byte(b'{')?;
                                self.skip_ws();
                                let mut cfqn: Option<Vec<String>> = None;
                                let mut cargs: Option<Vec<i64>> = None;
                                if self.peek() != Some(b'}') {
                                    loop {
                                        let ck = self.parse_str_ref(&mut cscratch)?;
                                        let ckind = match ck {
                                            "fqn" => 0u8,
                                            "args" => 1u8,
                                            _ => 255u8,
                                        };
                                        self.expect_byte(b':')?;
                                        match ckind {
                                            0 => cfqn = Some(self.decode_string_list()?),
                                            1 => cargs = Some(self.decode_id_list()?),
                                            _ => {
                                                let _ = self.skip_value_span()?;
                                            }
                                        }
                                        self.skip_ws();
                                        match self.peek() {
                                            Some(b',') => self.pos += 1,
                                            Some(b'}') => break,
                                            _ => return Err("expected ',' or '}' in constraint".to_owned()),
                                        }
                                    }
                                }
                                self.pos += 1;
                                cvec.push((
                                    cfqn.ok_or_else(|| "missing constraint.fqn".to_owned())?,
                                    cargs.ok_or_else(|| "missing constraint.args".to_owned())?,
                                ));
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in constraints".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        constraints = Some(cvec);
                    }
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in typeTable entry".to_owned()),
                }
            }
        }
        self.pos += 1;
        let kind_str = match tag {
            Some(ref s) => s.as_str(),
            None => {
                return Ok(RawType::TypeVar(
                    type_var_fallback.ok_or_else(|| "missing type tag".to_owned())?,
                ));
            }
        };
        if let Some(p) = prims.lookup(kind_str) {
            return Ok(RawType::Prim(p));
        }
        match kind_str {
            "Adt" => Ok(RawType::Adt {
                parts: fqn.ok_or_else(|| "missing Adt.fqn".to_owned())?,
                args: args.ok_or_else(|| "missing Adt.args".to_owned())?,
            }),
            "TypeApp" => Ok(RawType::TypeApp {
                constructor: constructor.ok_or_else(|| "missing TypeApp.constructor".to_owned())?,
                args: args.ok_or_else(|| "missing TypeApp.args".to_owned())?,
            }),
            "Func" => Ok(RawType::Func {
                args: args.ok_or_else(|| "missing Func.args".to_owned())?,
                ret: ret.ok_or_else(|| "missing Func.ret".to_owned())?,
            }),
            "Array" => Ok(RawType::Array(
                element.ok_or_else(|| "missing Array.element".to_owned())?,
            )),
            "TypeVar" => Ok(RawType::TypeVar(
                name.ok_or_else(|| "missing TypeVar.name".to_owned())?,
            )),
            "Record" => Ok(RawType::Record(
                row.ok_or_else(|| "missing Record.row".to_owned())?,
            )),
            "Row" => Ok(RawType::Row {
                fields: fields.ok_or_else(|| "missing Row.fields".to_owned())?,
                tail,
            }),
            "ForAll" => Ok(RawType::ForAll {
                vars: vars.ok_or_else(|| "missing ForAll.vars".to_owned())?,
                body: body.ok_or_else(|| "missing ForAll.body".to_owned())?,
            }),
            "ConstrainedType" => Ok(RawType::ConstrainedType {
                constraints: constraints
                    .ok_or_else(|| "missing ConstrainedType.constraints".to_owned())?,
                body: body.ok_or_else(|| "missing ConstrainedType.body".to_owned())?,
            }),
            "TypeLevelString" => Ok(RawType::TypeLevelString(
                value.ok_or_else(|| "missing TypeLevelString.value".to_owned())?,
            )),
            _ => Err(format!("unknown typeTable kind {}", kind_str)),
        }
    }

    fn decode_type_table(&mut self) -> Result<TypeTable, String> {
        let prims = PrimCache::new();
        if self.try_null() {
            return Ok(TypeTable::build(Vec::new(), prims.any));
        }
        self.expect_byte(b'[')?;
        self.skip_ws();
        let mut entries = Vec::new();
        if self.peek() != Some(b']') {
            loop {
                entries.push(self.decode_raw_type(&prims)?);
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b']') => break,
                    _ => return Err("expected ',' or ']' in typeTable".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(TypeTable::build(entries, prims.any))
    }

    fn decode_meta(&mut self) -> Result<Meta, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut meta_kind: u8 = 255;
        let mut ctor_type = ConstructorType::ProductType;
        let mut idents: Option<Vec<String>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "metaType" => 0u8,
                    "constructorType" => 1u8,
                    "identifiers" => 2u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => {
                        let v = self.parse_str_ref(&mut scratch)?;
                        meta_kind = match v {
                            "IsConstructor" => 0,
                            "IsNewtype" => 1,
                            "IsTypeClassConstructor" => 2,
                            "IsForeign" => 3,
                            "IsWhere" => 4,
                            "IsSyntheticApp" => 5,
                            _ => return Err("unknown metaType".to_owned()),
                        };
                    }
                    1 => {
                        let v = self.parse_str_ref(&mut scratch)?;
                        ctor_type = match v {
                            "SumType" => ConstructorType::SumType,
                            "ProductType" => ConstructorType::ProductType,
                            _ => return Err("unknown constructorType".to_owned()),
                        };
                    }
                    2 => idents = Some(self.decode_string_list()?),
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in meta".to_owned()),
                }
            }
        }
        self.pos += 1;
        match meta_kind {
            0 => Ok(Meta::IsConstructor(
                ctor_type,
                idents.ok_or_else(|| "missing IsConstructor.identifiers".to_owned())?,
            )),
            1 => Ok(Meta::IsNewtype),
            2 => Ok(Meta::IsTypeClassConstructor),
            3 => Ok(Meta::IsForeign),
            4 => Ok(Meta::IsWhere),
            5 => Ok(Meta::IsSyntheticApp),
            _ => Err("missing metaType".to_owned()),
        }
    }

    fn decode_binding_id_checked(&mut self) -> Result<i64, String> {
        let v = self.parse_f64()?;
        if !v.is_finite() || v < 0.0 || v > 2147483647.0 || v.fract() != 0.0 {
            return Err("invalid bindingId".to_owned());
        }
        Ok(v as i64)
    }

    fn decode_binding_usage(&mut self) -> Result<BindingUsage, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut binding_id: Option<i64> = None;
        let mut max_uses: Option<i64> = None;
        let mut has_escaping: Option<bool> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "bindingId" => 0u8,
                    "maxUses" => 1u8,
                    "hasEscapingUseContext" => 2u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => binding_id = Some(self.decode_binding_id_checked()?),
                    1 => {
                        if !self.try_null() {
                            let c = self.parse_f64()?;
                            if !c.is_finite() || c < 0.0 || c.fract() != 0.0 {
                                return Err("invalid maxUses".to_owned());
                            }
                            if c <= 2147483647.0 {
                                max_uses = Some(c as i64);
                            }
                        }
                    }
                    2 => {
                        if !self.try_null() {
                            has_escaping = Some(self.parse_bool()?);
                        }
                    }
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in bindingUsage".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(BindingUsage {
            binding_id: binding_id.ok_or_else(|| "missing bindingUsage.bindingId".to_owned())?,
            max_uses,
            has_escaping,
        })
    }

    fn decode_variable_use(&mut self) -> Result<VariableUse, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut binding_id: Option<i64> = None;
        let mut last_local: Option<bool> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "bindingId" => 0u8,
                    "lastLocalUse" => 1u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => binding_id = Some(self.decode_binding_id_checked()?),
                    1 => {
                        if !self.try_null() {
                            let b = self.parse_bool()?;
                            if !b {
                                return Err("lastLocalUse cannot be false".to_owned());
                            }
                            last_local = Some(true);
                        }
                    }
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in variableUse".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(VariableUse {
            binding_id: binding_id.ok_or_else(|| "missing variableUse.bindingId".to_owned())?,
            last_local,
        })
    }

    fn decode_ann(&mut self, table: &TypeTable, with_usage: bool) -> Result<Ann, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut meta: Option<Meta> = None;
        let mut ty: Option<TypePtr> = None;
        let mut binding: Option<BindingUsage> = None;
        let mut variable: Option<VariableUse> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "meta" => 0u8,
                    "type" => 1u8,
                    "bindingUsage" if with_usage => 2u8,
                    "variableUse" if with_usage => 3u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => {
                        if !self.try_null() {
                            meta = Some(self.decode_meta()?);
                        }
                    }
                    1 => {
                        if !self.try_null() {
                            let id = self.parse_i64()?;
                            if id >= 0 && (id as usize) < table.size() {
                                ty = Some(table.resolve(id));
                            }
                        }
                    }
                    2 => {
                        if !self.try_null() {
                            binding = Some(self.decode_binding_usage()?);
                        }
                    }
                    3 => {
                        if !self.try_null() {
                            variable = Some(self.decode_variable_use()?);
                        }
                    }
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in annotation".to_owned()),
                }
            }
        }
        self.pos += 1;
        let usage = if binding.is_some() || variable.is_some() {
            Some(SourceUsage { binding, variable })
        } else {
            None
        };
        Ok(Ann {
            span: empty_span(),
            meta,
            ty,
            usage,
        })
    }

    fn decode_qualified(&mut self) -> Result<Qualified, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut module: Option<String> = None;
        let mut name: Option<String> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "moduleName" => 0u8,
                    "identifier" => 1u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => {
                        if !self.try_null() {
                            module = Some(self.decode_module_name()?);
                        }
                    }
                    1 => name = Some(self.parse_string()?),
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in Qualified".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(Qualified {
            module,
            name: name.ok_or_else(|| "missing Qualified.identifier".to_owned())?,
        })
    }

    fn decode_literal_value<T, F>(
        &mut self,
        lit_kind: u8,
        decode_child: &mut F,
    ) -> Result<Literal<T>, String>
    where
        F: FnMut(&mut Self) -> Result<T, String>,
    {
        match lit_kind {
            0 => Ok(Literal::Int(self.parse_i64()?)),
            1 => Ok(Literal::Number(self.parse_f64()?)),
            2 => Ok(Literal::String(self.decode_string_literal()?)),
            3 => Ok(Literal::Char(self.decode_string_literal()?)),
            4 => Ok(Literal::Boolean(self.parse_bool()?)),
            5 => {
                self.expect_byte(b'[')?;
                self.skip_ws();
                let mut items = Vec::new();
                if self.peek() != Some(b']') {
                    loop {
                        items.push(decode_child(self)?);
                        self.skip_ws();
                        match self.peek() {
                            Some(b',') => self.pos += 1,
                            Some(b']') => break,
                            _ => return Err("expected ',' or ']' in ArrayLiteral".to_owned()),
                        }
                    }
                }
                self.pos += 1;
                Ok(Literal::Array(items))
            }
            6 => {
                self.expect_byte(b'[')?;
                self.skip_ws();
                let mut props = Vec::new();
                if self.peek() != Some(b']') {
                    loop {
                        self.expect_byte(b'[')?;
                        let k = self.decode_string_literal()?;
                        self.expect_byte(b',')?;
                        let v = decode_child(self)?;
                        self.expect_byte(b']')?;
                        props.push((k, v));
                        self.skip_ws();
                        match self.peek() {
                            Some(b',') => self.pos += 1,
                            Some(b']') => break,
                            _ => return Err("expected ',' or ']' in ObjectLiteral".to_owned()),
                        }
                    }
                }
                self.pos += 1;
                Ok(Literal::Record(props))
            }
            _ => Err("unknown literalType".to_owned()),
        }
    }

    fn decode_literal<T, F>(&mut self, mut decode_child: F) -> Result<Literal<T>, String>
    where
        F: FnMut(&mut Self) -> Result<T, String>,
    {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut lit_kind: u8 = 255;
        let mut decoded: Option<Literal<T>> = None;
        let mut deferred_span: Option<(usize, usize)> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "literalType" => 0u8,
                    "value" => 1u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => {
                        let s = self.parse_str_ref(&mut scratch)?;
                        lit_kind = match s {
                            "IntLiteral" => 0,
                            "NumberLiteral" => 1,
                            "StringLiteral" => 2,
                            "CharLiteral" => 3,
                            "BooleanLiteral" => 4,
                            "ArrayLiteral" => 5,
                            "ObjectLiteral" => 6,
                            _ => return Err("unknown literalType".to_owned()),
                        };
                    }
                    1 => {
                        if lit_kind != 255 {
                            decoded = Some(self.decode_literal_value(lit_kind, &mut decode_child)?);
                        } else {
                            deferred_span = Some(self.skip_value_span()?);
                        }
                    }
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in Literal".to_owned()),
                }
            }
        }
        self.pos += 1;
        if let Some(lit) = decoded {
            return Ok(lit);
        }
        if let Some((s, e)) = deferred_span {
            let mut sub = Scanner::from_range(self.bytes, s, e);
            return sub.decode_literal_value(lit_kind, &mut decode_child);
        }
        Err("missing literal.value".to_owned())
    }

    fn decode_binding(&mut self, table: &TypeTable) -> Result<Binding, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut ann: Option<Ann> = None;
        let mut name: Option<String> = None;
        let mut expr: Option<Box<Expr>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "annotation" => 0u8,
                    "identifier" => 1u8,
                    "expression" => 2u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => ann = Some(self.decode_ann(table, true)?),
                    1 => name = Some(self.parse_string()?),
                    2 => expr = Some(Box::new(self.decode_expr(table)?)),
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in Binding".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(Binding {
            ann: ann.ok_or_else(|| "missing Binding.annotation".to_owned())?,
            name: name.ok_or_else(|| "missing Binding.identifier".to_owned())?,
            expr: expr.ok_or_else(|| "missing Binding.expression".to_owned())?,
        })
    }

    fn decode_bind(&mut self, table: &TypeTable) -> Result<Bind, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut bind_kind: u8 = 255;
        let mut ann: Option<Ann> = None;
        let mut name: Option<String> = None;
        let mut expr: Option<Box<Expr>> = None;
        let mut group: Option<Vec<Binding>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "bindType" => 0u8,
                    "annotation" => 1u8,
                    "identifier" => 2u8,
                    "expression" => 3u8,
                    "binds" => 4u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => {
                        let s = self.parse_str_ref(&mut scratch)?;
                        bind_kind = match s {
                            "NonRec" => 0,
                            "Rec" => 1,
                            _ => return Err("unknown bindType".to_owned()),
                        };
                    }
                    1 => ann = Some(self.decode_ann(table, true)?),
                    2 => name = Some(self.parse_string()?),
                    3 => expr = Some(Box::new(self.decode_expr(table)?)),
                    4 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut bs = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                bs.push(self.decode_binding(table)?);
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in Rec.binds".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        group = Some(bs);
                    }
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in Bind".to_owned()),
                }
            }
        }
        self.pos += 1;
        match bind_kind {
            0 => Ok(Bind::NonRec(Binding {
                ann: ann.ok_or_else(|| "missing NonRec.annotation".to_owned())?,
                name: name.ok_or_else(|| "missing NonRec.identifier".to_owned())?,
                expr: expr.ok_or_else(|| "missing NonRec.expression".to_owned())?,
            })),
            1 => Ok(Bind::Rec(
                group.ok_or_else(|| "missing Rec.binds".to_owned())?,
            )),
            _ => Err("missing bindType".to_owned()),
        }
    }

    fn decode_guard(&mut self, table: &TypeTable) -> Result<Guard, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut cond: Option<Box<Expr>> = None;
        let mut val: Option<Box<Expr>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "guard" => 0u8,
                    "expression" => 1u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => cond = Some(Box::new(self.decode_expr(table)?)),
                    1 => val = Some(Box::new(self.decode_expr(table)?)),
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in Guard".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(Guard {
            condition: cond.ok_or_else(|| "missing Guard.guard".to_owned())?,
            value: val.ok_or_else(|| "missing Guard.expression".to_owned())?,
        })
    }

    fn decode_case_alternative(&mut self, table: &TypeTable) -> Result<CaseAlternative, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut binders: Option<Vec<Box<Binder>>> = None;
        let mut is_guarded: Option<bool> = None;
        let mut expr: Option<Box<Expr>> = None;
        let mut guards: Option<Vec<Guard>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "binders" => 0u8,
                    "isGuarded" => 1u8,
                    "expression" => 2u8,
                    "expressions" => 3u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut bs = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                bs.push(Box::new(self.decode_binder(table)?));
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in alt binders".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        binders = Some(bs);
                    }
                    1 => is_guarded = Some(self.parse_bool()?),
                    2 => expr = Some(Box::new(self.decode_expr(table)?)),
                    3 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut gs = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                gs.push(self.decode_guard(table)?);
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in alt guards".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        guards = Some(gs);
                    }
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in CaseAlternative".to_owned()),
                }
            }
        }
        self.pos += 1;
        let guarded = is_guarded.ok_or_else(|| "missing CaseAlternative.isGuarded".to_owned())?;
        let result = if guarded {
            CaseGuard::Guarded(guards.ok_or_else(|| "missing CaseAlternative.expressions".to_owned())?)
        } else {
            CaseGuard::Unconditional(expr.ok_or_else(|| "missing CaseAlternative.expression".to_owned())?)
        };
        Ok(CaseAlternative {
            binders: binders.ok_or_else(|| "missing CaseAlternative.binders".to_owned())?,
            result,
        })
    }

    fn decode_expr(&mut self, table: &TypeTable) -> Result<Expr, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut ann: Option<Ann> = None;
        let mut kind: u8 = 255;
        let mut qual_val: Option<Qualified> = None;
        let mut lit_val: Option<Literal<Box<Expr>>> = None;
        let mut deferred_value: Option<(usize, usize)> = None;
        let mut type_name: Option<String> = None;
        let mut name_field: Option<String> = None;
        let mut ctor_name: Option<String> = None;
        let mut fields: Option<Vec<String>> = None;
        let mut field_names: Option<Vec<String>> = None;
        let mut expression: Option<Box<Expr>> = None;
        let mut field_name: Option<String> = None;
        let mut updates: Option<Vec<(String, Box<Expr>)>> = None;
        let mut abs_arg: Option<String> = None;
        let mut app_arg: Option<Box<Expr>> = None;
        let mut body: Option<Box<Expr>> = None;
        let mut abstraction: Option<Box<Expr>> = None;
        let mut case_exprs: Option<Vec<Box<Expr>>> = None;
        let mut case_alts: Option<Vec<CaseAlternative>> = None;
        let mut binds: Option<Vec<Bind>> = None;
        let mut type_arg: Option<i64> = None;

        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "annotation" => 0u8,
                    "type" => 1u8,
                    "value" => 2u8,
                    "abstraction" => 3u8,
                    "argument" => 4u8,
                    "expression" => 5u8,
                    "fieldName" => 6u8,
                    "body" => 7u8,
                    "binds" => 8u8,
                    "caseExpressions" => 9u8,
                    "caseAlternatives" => 10u8,
                    "typeArgument" => 11u8,
                    "typeName" => 12u8,
                    "name" => 13u8,
                    "constructorName" => 14u8,
                    "fields" => 15u8,
                    "fieldNames" => 16u8,
                    "updates" => 17u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => ann = Some(self.decode_ann(table, true)?),
                    1 => {
                        let s = self.parse_str_ref(&mut scratch)?;
                        kind = match s {
                            "Var" => 0,
                            "Literal" => 1,
                            "Constructor" => 2,
                            "Accessor" => 3,
                            "ObjectUpdate" => 4,
                            "Abs" => 5,
                            "App" => 6,
                            "Case" => 7,
                            "Let" => 8,
                            "TypeApp" => 9,
                            _ => return Err(format!("unknown Expr type {}", s)),
                        };
                    }
                    2 => {
                        if kind == 0 {
                            qual_val = Some(self.decode_qualified()?);
                        } else if kind == 1 {
                            lit_val = Some(self.decode_literal(|sc| Ok(Box::new(sc.decode_expr(table)?)))?);
                        } else {
                            deferred_value = Some(self.skip_value_span()?);
                        }
                    }
                    3 => abstraction = Some(Box::new(self.decode_expr(table)?)),
                    4 => {
                        self.skip_ws();
                        if self.peek() == Some(b'"') {
                            abs_arg = Some(self.parse_string()?);
                        } else {
                            app_arg = Some(Box::new(self.decode_expr(table)?));
                        }
                    }
                    5 => expression = Some(Box::new(self.decode_expr(table)?)),
                    6 => field_name = Some(self.decode_string_literal()?),
                    7 => body = Some(Box::new(self.decode_expr(table)?)),
                    8 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut bs = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                bs.push(self.decode_bind(table)?);
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in Let.binds".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        binds = Some(bs);
                    }
                    9 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut es = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                es.push(Box::new(self.decode_expr(table)?));
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in caseExpressions".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        case_exprs = Some(es);
                    }
                    10 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut alts = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                alts.push(self.decode_case_alternative(table)?);
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in caseAlternatives".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        case_alts = Some(alts);
                    }
                    11 => type_arg = Some(self.parse_i64()?),
                    12 => type_name = Some(self.parse_string()?),
                    13 => {
                        if !self.try_null() {
                            name_field = Some(self.parse_string()?);
                        }
                    }
                    14 => ctor_name = Some(self.parse_string()?),
                    15 => {
                        if !self.try_null() {
                            fields = Some(self.decode_string_literal_list()?);
                        }
                    }
                    16 => field_names = Some(self.decode_string_literal_list()?),
                    17 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut props = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                self.expect_byte(b'[')?;
                                let k = self.decode_string_literal()?;
                                self.expect_byte(b',')?;
                                let v = Box::new(self.decode_expr(table)?);
                                self.expect_byte(b']')?;
                                props.push((k, v));
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in updates".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        updates = Some(props);
                    }
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in Expr".to_owned()),
                }
            }
        }
        self.pos += 1;
        let ann = ann.ok_or_else(|| "missing Expr.annotation".to_owned())?;
        match kind {
            0 => {
                let q = match qual_val {
                    Some(v) => v,
                    None => {
                        let (s, e) = deferred_value.ok_or_else(|| "missing Var.value".to_owned())?;
                        Scanner::from_range(self.bytes, s, e).decode_qualified()?
                    }
                };
                Ok(Expr::Var(ann, q))
            }
            1 => {
                let l = match lit_val {
                    Some(v) => v,
                    None => {
                        let (s, e) = deferred_value.ok_or_else(|| "missing Literal.value".to_owned())?;
                        Scanner::from_range(self.bytes, s, e)
                            .decode_literal(|sc| Ok(Box::new(sc.decode_expr(table)?)))?
                    }
                };
                Ok(Expr::Lit(ann, Box::new(l)))
            }
            2 => Ok(Expr::Constructor(
                ann,
                type_name.ok_or_else(|| "missing Constructor.typeName".to_owned())?,
                name_field
                    .or(ctor_name)
                    .ok_or_else(|| "missing Constructor.constructorName".to_owned())?,
                fields
                    .or(field_names)
                    .ok_or_else(|| "missing Constructor.fieldNames".to_owned())?,
            )),
            3 => Ok(Expr::Accessor(
                ann,
                expression.ok_or_else(|| "missing Accessor.expression".to_owned())?,
                field_name.ok_or_else(|| "missing Accessor.fieldName".to_owned())?,
            )),
            4 => Ok(Expr::Update(
                ann,
                expression.ok_or_else(|| "missing ObjectUpdate.expression".to_owned())?,
                updates.ok_or_else(|| "missing ObjectUpdate.updates".to_owned())?,
            )),
            5 => Ok(Expr::Abs(
                ann,
                abs_arg.ok_or_else(|| "missing Abs.argument".to_owned())?,
                body.ok_or_else(|| "missing Abs.body".to_owned())?,
            )),
            6 => Ok(Expr::App(
                ann,
                abstraction.ok_or_else(|| "missing App.abstraction".to_owned())?,
                app_arg.ok_or_else(|| "missing App.argument".to_owned())?,
            )),
            7 => Ok(Expr::Case(
                ann,
                case_exprs.ok_or_else(|| "missing Case.caseExpressions".to_owned())?,
                case_alts.ok_or_else(|| "missing Case.caseAlternatives".to_owned())?,
            )),
            8 => Ok(Expr::Let(
                ann,
                binds.ok_or_else(|| "missing Let.binds".to_owned())?,
                expression.ok_or_else(|| "missing Let.expression".to_owned())?,
            )),
            9 => Ok(Expr::TypeApp(
                ann,
                expression.ok_or_else(|| "missing TypeApp.expression".to_owned())?,
                table.resolve_checked(type_arg.ok_or_else(|| "missing TypeApp.typeArgument".to_owned())?)?,
            )),
            _ => Err("missing Expr.type".to_owned()),
        }
    }

    fn decode_binder(&mut self, table: &TypeTable) -> Result<Binder, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut ann: Option<Ann> = None;
        let mut kind: u8 = 255;
        let mut ident: Option<String> = None;
        let mut inner: Option<Box<Binder>> = None;
        let mut literal: Option<Literal<Box<Binder>>> = None;
        let mut type_name: Option<Qualified> = None;
        let mut name_field: Option<Qualified> = None;
        let mut ctor_name: Option<Qualified> = None;
        let mut binders: Option<Vec<Box<Binder>>> = None;

        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "annotation" => 0u8,
                    "binderType" => 1u8,
                    "identifier" => 2u8,
                    "binder" => 3u8,
                    "literal" => 4u8,
                    "typeName" => 5u8,
                    "name" => 6u8,
                    "constructorName" => 7u8,
                    "binders" => 8u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => ann = Some(self.decode_ann(table, true)?),
                    1 => {
                        let s = self.parse_str_ref(&mut scratch)?;
                        kind = match s {
                            "NullBinder" => 0,
                            "VarBinder" => 1,
                            "NamedBinder" => 2,
                            "LiteralBinder" => 3,
                            "ConstructorBinder" => 4,
                            _ => return Err("unknown binderType".to_owned()),
                        };
                    }
                    2 => ident = Some(self.parse_string()?),
                    3 => inner = Some(Box::new(self.decode_binder(table)?)),
                    4 => literal = Some(self.decode_literal(|sc| Ok(Box::new(sc.decode_binder(table)?)))?),
                    5 => type_name = Some(self.decode_qualified()?),
                    6 => {
                        if !self.try_null() {
                            name_field = Some(self.decode_qualified()?);
                        }
                    }
                    7 => ctor_name = Some(self.decode_qualified()?),
                    8 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut bs = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                bs.push(Box::new(self.decode_binder(table)?));
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in ConstructorBinder.binders".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        binders = Some(bs);
                    }
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in Binder".to_owned()),
                }
            }
        }
        self.pos += 1;
        let ann = ann.ok_or_else(|| "missing Binder.annotation".to_owned())?;
        match kind {
            0 => Ok(Binder::Null(ann)),
            1 => Ok(Binder::Var(
                ann,
                ident.ok_or_else(|| "missing VarBinder.identifier".to_owned())?,
            )),
            2 => Ok(Binder::Named(
                ann,
                ident.ok_or_else(|| "missing NamedBinder.identifier".to_owned())?,
                inner.ok_or_else(|| "missing NamedBinder.binder".to_owned())?,
            )),
            3 => Ok(Binder::Lit(
                ann,
                Box::new(literal.ok_or_else(|| "missing LiteralBinder.literal".to_owned())?),
            )),
            4 => Ok(Binder::Constructor(
                ann,
                type_name.ok_or_else(|| "missing ConstructorBinder.typeName".to_owned())?,
                name_field
                    .or(ctor_name)
                    .ok_or_else(|| "missing ConstructorBinder.constructorName".to_owned())?,
                binders.ok_or_else(|| "missing ConstructorBinder.binders".to_owned())?,
            )),
            _ => Err("missing binderType".to_owned()),
        }
    }

    fn decode_import(&mut self, table: &TypeTable) -> Result<Import, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut ann: Option<Ann> = None;
        let mut module: Option<String> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "annotation" => 0u8,
                    "moduleName" => 1u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => ann = Some(self.decode_ann(table, true)?),
                    1 => module = Some(self.decode_module_name()?),
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in Import".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(Import {
            ann: ann.ok_or_else(|| "missing Import.annotation".to_owned())?,
            module: module.ok_or_else(|| "missing Import.moduleName".to_owned())?,
        })
    }

    fn decode_data_constructor(&mut self, table: &TypeTable) -> Result<DataConstructor, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut name_field: Option<String> = None;
        let mut ctor_name: Option<String> = None;
        let mut fields: Option<Vec<i64>> = None;
        let mut field_types: Option<Vec<i64>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "name" => 0u8,
                    "constructorName" => 1u8,
                    "fields" => 2u8,
                    "fieldTypes" => 3u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => {
                        if !self.try_null() {
                            name_field = Some(self.parse_string()?);
                        }
                    }
                    1 => ctor_name = Some(self.parse_string()?),
                    2 => {
                        if !self.try_null() {
                            fields = Some(self.decode_id_list()?);
                        }
                    }
                    3 => field_types = Some(self.decode_id_list()?),
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in DataConstructor".to_owned()),
                }
            }
        }
        self.pos += 1;
        let ids = fields
            .or(field_types)
            .ok_or_else(|| "missing DataConstructor fields".to_owned())?;
        let mut resolved = Vec::with_capacity(ids.len());
        for id in ids {
            resolved.push(table.resolve_checked(id)?);
        }
        Ok(DataConstructor {
            name: name_field
                .or(ctor_name)
                .ok_or_else(|| "missing DataConstructor name".to_owned())?,
            fields: resolved,
        })
    }

    fn decode_data_decl(&mut self, table: &TypeTable) -> Result<DataDecl, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut name_field: Option<String> = None;
        let mut type_name: Option<String> = None;
        let mut vars: Option<Vec<String>> = None;
        let mut type_vars: Option<Vec<String>> = None;
        let mut constructors: Option<Vec<DataConstructor>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "name" => 0u8,
                    "typeName" => 1u8,
                    "vars" => 2u8,
                    "typeVars" => 3u8,
                    "constructors" => 4u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => {
                        if !self.try_null() {
                            name_field = Some(self.parse_string()?);
                        }
                    }
                    1 => type_name = Some(self.parse_string()?),
                    2 => {
                        if !self.try_null() {
                            vars = Some(self.decode_string_list()?);
                        }
                    }
                    3 => {
                        if !self.try_null() {
                            type_vars = Some(self.decode_string_list()?);
                        }
                    }
                    4 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut cs = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                cs.push(self.decode_data_constructor(table)?);
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in constructors".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        constructors = Some(cs);
                    }
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in DataDecl".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(DataDecl {
            name: name_field
                .or(type_name)
                .ok_or_else(|| "missing DataDecl name".to_owned())?,
            vars: vars.or(type_vars).unwrap_or_default(),
            constructors: constructors.ok_or_else(|| "missing DataDecl.constructors".to_owned())?,
        })
    }

    fn decode_constraint(&mut self, table: &TypeTable) -> Result<Constraint, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut parts: Option<Vec<String>> = None;
        let mut arg_ids: Option<Vec<i64>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "fqn" => 0u8,
                    "args" => 1u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => parts = Some(self.decode_string_list()?),
                    1 => arg_ids = Some(self.decode_id_list()?),
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in Constraint".to_owned()),
                }
            }
        }
        self.pos += 1;
        let ids = arg_ids.ok_or_else(|| "missing Constraint.args".to_owned())?;
        let mut args = Vec::with_capacity(ids.len());
        for id in ids {
            args.push(table.resolve_checked(id)?);
        }
        Ok(Constraint {
            parts: parts.ok_or_else(|| "missing Constraint.fqn".to_owned())?,
            args,
        })
    }

    fn decode_class_decl(&mut self, table: &TypeTable) -> Result<ClassDecl, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut name: Option<String> = None;
        let mut vars: Option<Vec<String>> = None;
        let mut superclasses: Option<Vec<Constraint>> = None;
        let mut methods: Option<Vec<(String, TypePtr)>> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "name" => 0u8,
                    "vars" => 1u8,
                    "superclasses" => 2u8,
                    "methods" => 3u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => name = Some(self.parse_string()?),
                    1 => {
                        if !self.try_null() {
                            vars = Some(self.decode_string_list()?);
                        }
                    }
                    2 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut cs = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                cs.push(self.decode_constraint(table)?);
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in superclasses".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        superclasses = Some(cs);
                    }
                    3 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut ms = Vec::new();
                        if self.peek() != Some(b']') {
                            let mut mscratch = String::new();
                            loop {
                                self.expect_byte(b'{')?;
                                self.skip_ws();
                                let mut mname: Option<String> = None;
                                let mut mty: Option<i64> = None;
                                if self.peek() != Some(b'}') {
                                    loop {
                                        let mk = self.parse_str_ref(&mut mscratch)?;
                                        let mfk = match mk {
                                            "name" => 0u8,
                                            "type" => 1u8,
                                            _ => 255u8,
                                        };
                                        self.expect_byte(b':')?;
                                        match mfk {
                                            0 => mname = Some(self.parse_string()?),
                                            1 => mty = Some(self.parse_i64()?),
                                            _ => {
                                                let _ = self.skip_value_span()?;
                                            }
                                        }
                                        self.skip_ws();
                                        match self.peek() {
                                            Some(b',') => self.pos += 1,
                                            Some(b'}') => break,
                                            _ => return Err("expected ',' or '}' in method".to_owned()),
                                        }
                                    }
                                }
                                self.pos += 1;
                                ms.push((
                                    mname.ok_or_else(|| "missing method.name".to_owned())?,
                                    table.resolve_checked(
                                        mty.ok_or_else(|| "missing method.type".to_owned())?,
                                    )?,
                                ));
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in methods".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        methods = Some(ms);
                    }
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in ClassDecl".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(ClassDecl {
            name: name.ok_or_else(|| "missing ClassDecl.name".to_owned())?,
            vars: vars.unwrap_or_default(),
            superclasses: superclasses.ok_or_else(|| "missing ClassDecl.superclasses".to_owned())?,
            methods: methods.ok_or_else(|| "missing ClassDecl.methods".to_owned())?,
        })
    }

    fn decode_comment(&mut self) -> Result<Comment, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut line: Option<String> = None;
        let mut block: Option<String> = None;
        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "LineComment" => 0u8,
                    "BlockComment" => 1u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => {
                        if !self.try_null() {
                            line = Some(self.parse_string()?);
                        }
                    }
                    1 => {
                        if !self.try_null() {
                            block = Some(self.parse_string()?);
                        }
                    }
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in Comment".to_owned()),
                }
            }
        }
        self.pos += 1;
        if let Some(s) = line {
            return Ok(Comment::Line(s));
        }
        Ok(Comment::Block(
            block.ok_or_else(|| "missing Comment payload".to_owned())?,
        ))
    }

    fn decode_re_exports(&mut self) -> Result<Vec<ReExport>, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();
        let mut grouped: Vec<(String, Vec<String>)> = Vec::new();
        if self.peek() != Some(b'}') {
            loop {
                let mod_name = self.parse_string()?;
                self.expect_byte(b':')?;
                let idents = self.decode_string_list()?;
                grouped.push((mod_name, idents));
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in reExports".to_owned()),
                }
            }
        }
        self.pos += 1;
        grouped.sort_by(|a, b| a.0.cmp(&b.0));
        let total: usize = grouped.iter().map(|(_, v)| v.len()).sum();
        let mut out = Vec::with_capacity(total);
        for (mod_name, idents) in grouped {
            for ident in idents {
                out.push(ReExport {
                    module: mod_name.clone(),
                    ident,
                });
            }
        }
        Ok(out)
    }

    fn decode_foreign_annotations(
        &mut self,
        table: &TypeTable,
    ) -> Result<BTreeMap<String, Option<TypePtr>>, String> {
        let mut map = BTreeMap::new();
        if self.try_null() {
            return Ok(map);
        }
        self.expect_byte(b'{')?;
        self.skip_ws();
        if self.peek() != Some(b'}') {
            loop {
                let ident = self.parse_string()?;
                self.expect_byte(b':')?;
                let ann = self.decode_ann(table, false)?;
                map.insert(ident, ann.ty);
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in foreignAnnotations".to_owned()),
                }
            }
        }
        self.pos += 1;
        Ok(map)
    }

    fn decode_module(&mut self) -> Result<Module, String> {
        self.expect_byte(b'{')?;
        self.skip_ws();

        // Decode type-independent top-level sections immediately and capture byte spans
        // for sections that reference typeTable (which appears alphabetically late).
        let mut name: Option<String> = None;
        let mut path: Option<String> = None;
        let mut span_slice: Option<(usize, usize)> = None;
        let mut exports: Option<Vec<String>> = None;
        let mut re_exports: Option<Vec<ReExport>> = None;
        let mut foreign_idents: Option<Vec<String>> = None;
        let mut comments: Option<Vec<Comment>> = None;

        let mut type_table: Option<TypeTable> = None;
        let mut imports_span: Option<(usize, usize)> = None;
        let mut data_decls_span: Option<(usize, usize)> = None;
        let mut class_decls_span: Option<(usize, usize)> = None;
        let mut decls_span: Option<(usize, usize)> = None;
        let mut foreign_ann_span: Option<(usize, usize)> = None;

        if self.peek() != Some(b'}') {
            let mut scratch = String::new();
            loop {
                let key = self.parse_str_ref(&mut scratch)?;
                let fk = match key {
                    "moduleName" => 0u8,
                    "modulePath" => 1u8,
                    "sourceSpan" => 2u8,
                    "exports" => 3u8,
                    "reExports" => 4u8,
                    "foreign" => 5u8,
                    "comments" => 6u8,
                    "typeTable" => 7u8,
                    "imports" => 8u8,
                    "dataDecls" => 9u8,
                    "classDecls" => 10u8,
                    "decls" => 11u8,
                    "foreignAnnotations" => 12u8,
                    _ => 255u8,
                };
                self.expect_byte(b':')?;
                match fk {
                    0 => name = Some(self.decode_module_name()?),
                    1 => path = Some(self.parse_string()?),
                    2 => span_slice = Some(self.skip_value_span()?),
                    3 => exports = Some(self.decode_string_list()?),
                    4 => re_exports = Some(self.decode_re_exports()?),
                    5 => foreign_idents = Some(self.decode_string_list()?),
                    6 => {
                        self.expect_byte(b'[')?;
                        self.skip_ws();
                        let mut cs = Vec::new();
                        if self.peek() != Some(b']') {
                            loop {
                                cs.push(self.decode_comment()?);
                                self.skip_ws();
                                match self.peek() {
                                    Some(b',') => self.pos += 1,
                                    Some(b']') => break,
                                    _ => return Err("expected ',' or ']' in comments".to_owned()),
                                }
                            }
                        }
                        self.pos += 1;
                        comments = Some(cs);
                    }
                    7 => type_table = Some(self.decode_type_table()?),
                    8 => imports_span = Some(self.skip_value_span()?),
                    9 => data_decls_span = Some(self.skip_value_span()?),
                    10 => class_decls_span = Some(self.skip_value_span()?),
                    11 => decls_span = Some(self.skip_value_span()?),
                    12 => foreign_ann_span = Some(self.skip_value_span()?),
                    _ => {
                        let _ = self.skip_value_span()?;
                    }
                }
                self.skip_ws();
                match self.peek() {
                    Some(b',') => self.pos += 1,
                    Some(b'}') => break,
                    _ => return Err("expected ',' or '}' in Module".to_owned()),
                }
            }
        }
        self.pos += 1;
        self.skip_ws();
        if self.pos != self.bytes.len() {
            return Err("trailing tokens after Module".to_owned());
        }

        let name = name.ok_or_else(|| "missing moduleName".to_owned())?;
        let path = path.ok_or_else(|| "missing modulePath".to_owned())?;
        let (sp_s, sp_e) = span_slice.ok_or_else(|| "missing sourceSpan".to_owned())?;
        let span = Scanner::from_range(self.bytes, sp_s, sp_e).decode_source_span(&path)?;
        let table = type_table.unwrap_or_else(|| TypeTable::build(Vec::new(), Rc::new(ExprType::Any)));

        // Stream-decode type-referencing sections directly from their byte slices (zero DOM!).
        let imports = {
            let (s, e) = imports_span.ok_or_else(|| "missing imports".to_owned())?;
            let mut sc = Scanner::from_range(self.bytes, s, e);
            sc.expect_byte(b'[')?;
            sc.skip_ws();
            let mut list = Vec::new();
            if sc.peek() != Some(b']') {
                loop {
                    list.push(sc.decode_import(&table)?);
                    sc.skip_ws();
                    match sc.peek() {
                        Some(b',') => sc.pos += 1,
                        Some(b']') => break,
                        _ => return Err("expected ',' or ']' in imports".to_owned()),
                    }
                }
            }
            sc.pos += 1;
            list
        };

        let data_decls = match data_decls_span {
            Some((s, e)) => {
                let mut sc = Scanner::from_range(self.bytes, s, e);
                if sc.try_null() {
                    Vec::new()
                } else {
                    sc.expect_byte(b'[')?;
                    sc.skip_ws();
                    let mut list = Vec::new();
                    if sc.peek() != Some(b']') {
                        loop {
                            list.push(sc.decode_data_decl(&table)?);
                            sc.skip_ws();
                            match sc.peek() {
                                Some(b',') => sc.pos += 1,
                                Some(b']') => break,
                                _ => return Err("expected ',' or ']' in dataDecls".to_owned()),
                            }
                        }
                    }
                    sc.pos += 1;
                    list
                }
            }
            None => Vec::new(),
        };

        let class_decls = match class_decls_span {
            Some((s, e)) => {
                let mut sc = Scanner::from_range(self.bytes, s, e);
                if sc.try_null() {
                    Vec::new()
                } else {
                    sc.expect_byte(b'[')?;
                    sc.skip_ws();
                    let mut list = Vec::new();
                    if sc.peek() != Some(b']') {
                        loop {
                            list.push(sc.decode_class_decl(&table)?);
                            sc.skip_ws();
                            match sc.peek() {
                                Some(b',') => sc.pos += 1,
                                Some(b']') => break,
                                _ => return Err("expected ',' or ']' in classDecls".to_owned()),
                            }
                        }
                    }
                    sc.pos += 1;
                    list
                }
            }
            None => Vec::new(),
        };

        let decls = {
            let (s, e) = decls_span.ok_or_else(|| "missing decls".to_owned())?;
            let mut sc = Scanner::from_range(self.bytes, s, e);
            sc.expect_byte(b'[')?;
            sc.skip_ws();
            let mut list = Vec::new();
            if sc.peek() != Some(b']') {
                loop {
                    list.push(sc.decode_bind(&table)?);
                    sc.skip_ws();
                    match sc.peek() {
                        Some(b',') => sc.pos += 1,
                        Some(b']') => break,
                        _ => return Err("expected ',' or ']' in decls".to_owned()),
                    }
                }
            }
            sc.pos += 1;
            list
        };

        let mut foreign_anns = match foreign_ann_span {
            Some((s, e)) => Scanner::from_range(self.bytes, s, e).decode_foreign_annotations(&table)?,
            None => BTreeMap::new(),
        };
        let foreign_idents = foreign_idents.ok_or_else(|| "missing foreign".to_owned())?;
        let mut foreign = Vec::with_capacity(foreign_idents.len());
        for ident in foreign_idents {
            let ty = foreign_anns.remove(&ident).flatten();
            foreign.push(ForeignEntry { ident, ty });
        }
        foreign.sort_by(|a, b| a.ident.cmp(&b.ident));

        let module = Module {
            name,
            path,
            span,
            imports,
            exports: exports.ok_or_else(|| "missing exports".to_owned())?,
            re_exports: re_exports.ok_or_else(|| "missing reExports".to_owned())?,
            data_decls,
            class_decls,
            decls,
            foreign,
            comments: comments.ok_or_else(|| "missing comments".to_owned())?,
        };
        UsageValidator::new().validate(&module)?;
        Ok(module)
    }
}

// ---------------------------------------------------------------------------
// Lexical source-usage validation (mirror of typed-ast.cc UsageValidator)
// ---------------------------------------------------------------------------

struct UsageValidator {
    seen: HashSet<i64>,
}

impl UsageValidator {
    fn new() -> Self {
        Self {
            seen: HashSet::new(),
        }
    }

    #[inline]
    fn plain(ann: &Ann) -> Result<(), String> {
        if let Some(ref u) = ann.usage {
            if u.binding.is_some() || u.variable.is_some() {
                return Err("unexpected usage fact".to_owned());
            }
        }
        Ok(())
    }

    #[inline]
    fn register_local<'a>(
        &mut self,
        scope: &mut Vec<(&'a str, Option<i64>)>,
        ann: &Ann,
        name: &'a str,
    ) -> Result<(), String> {
        let mut identity = None;
        if let Some(ref u) = ann.usage {
            if u.variable.is_some() {
                return Err("unexpected variableUse on binder".to_owned());
            }
            if let Some(ref b) = u.binding {
                if !self.seen.insert(b.binding_id) {
                    return Err("duplicate bindingId".to_owned());
                }
                identity = Some(b.binding_id);
            }
        }
        scope.push((name, identity));
        Ok(())
    }

    fn validate_expr<'a>(
        &mut self,
        scope: &mut Vec<(&'a str, Option<i64>)>,
        expr: &'a Expr,
    ) -> Result<(), String> {
        let outer = scope.len();
        match expr {
            Expr::Var(ann, qual) => {
                if let Some(ref u) = ann.usage {
                    if u.binding.is_some() {
                        return Err("unexpected bindingUsage on Var".to_owned());
                    }
                    if let Some(ref v) = u.variable {
                        let mut target = None;
                        if qual.module.is_none() {
                            for &(n, id) in scope.iter().rev() {
                                if n == qual.name.as_str() {
                                    target = id;
                                    break;
                                }
                            }
                        }
                        if target != Some(v.binding_id) {
                            return Err("variableUse mismatch".to_owned());
                        }
                    }
                }
            }
            Expr::Lit(ann, lit) => {
                Self::plain(ann)?;
                match lit.as_ref() {
                    Literal::Array(items) => {
                        for item in items {
                            self.validate_expr(scope, item)?;
                        }
                    }
                    Literal::Record(props) => {
                        for (_, v) in props {
                            self.validate_expr(scope, v)?;
                        }
                    }
                    _ => {}
                }
            }
            Expr::Constructor(ann, _, _, _) => Self::plain(ann)?,
            Expr::Accessor(ann, inner, _) | Expr::TypeApp(ann, inner, _) => {
                Self::plain(ann)?;
                self.validate_expr(scope, inner)?;
            }
            Expr::Update(ann, inner, props) => {
                Self::plain(ann)?;
                self.validate_expr(scope, inner)?;
                for (_, v) in props {
                    self.validate_expr(scope, v)?;
                }
            }
            Expr::Abs(ann, name, body) => {
                self.register_local(scope, ann, name)?;
                self.validate_expr(scope, body)?;
            }
            Expr::App(ann, f, a) => {
                Self::plain(ann)?;
                self.validate_expr(scope, f)?;
                self.validate_expr(scope, a)?;
            }
            Expr::Case(ann, values, alts) => {
                Self::plain(ann)?;
                for v in values {
                    self.validate_expr(scope, v)?;
                }
                for alt in alts {
                    for b in &alt.binders {
                        self.validate_binder(scope, b)?;
                    }
                    match &alt.result {
                        CaseGuard::Guarded(guards) => {
                            for g in guards {
                                self.validate_expr(scope, &g.condition)?;
                                self.validate_expr(scope, &g.value)?;
                            }
                        }
                        CaseGuard::Unconditional(e) => self.validate_expr(scope, e)?,
                    }
                    scope.truncate(outer);
                }
            }
            Expr::Let(ann, binds, body) => {
                Self::plain(ann)?;
                for bind in binds {
                    match bind {
                        Bind::NonRec(b) => {
                            self.validate_expr(scope, &b.expr)?;
                            self.register_local(scope, &b.ann, &b.name)?;
                        }
                        Bind::Rec(group) => {
                            for b in group {
                                self.register_local(scope, &b.ann, &b.name)?;
                            }
                            for b in group {
                                self.validate_expr(scope, &b.expr)?;
                            }
                        }
                    }
                }
                self.validate_expr(scope, body)?;
            }
        }
        scope.truncate(outer);
        Ok(())
    }

    fn validate_binder<'a>(
        &mut self,
        scope: &mut Vec<(&'a str, Option<i64>)>,
        binder: &'a Binder,
    ) -> Result<(), String> {
        match binder {
            Binder::Null(ann) => Self::plain(ann)?,
            Binder::Var(ann, name) => self.register_local(scope, ann, name)?,
            Binder::Named(ann, name, inner) => {
                self.register_local(scope, ann, name)?;
                self.validate_binder(scope, inner)?;
            }
            Binder::Lit(ann, lit) => {
                Self::plain(ann)?;
                match lit.as_ref() {
                    Literal::Array(items) => {
                        for item in items {
                            self.validate_binder(scope, item)?;
                        }
                    }
                    Literal::Record(props) => {
                        for (_, v) in props {
                            self.validate_binder(scope, v)?;
                        }
                    }
                    _ => {}
                }
            }
            Binder::Constructor(ann, _, _, fields) => {
                Self::plain(ann)?;
                for child in fields {
                    self.validate_binder(scope, child)?;
                }
            }
        }
        Ok(())
    }

    fn validate(&mut self, module: &Module) -> Result<(), String> {
        for imp in &module.imports {
            Self::plain(&imp.ann)?;
        }
        let mut scope = Vec::with_capacity(64);
        for bind in &module.decls {
            match bind {
                Bind::NonRec(b) => {
                    Self::plain(&b.ann)?;
                    scope.clear();
                    self.validate_expr(&mut scope, &b.expr)?;
                }
                Bind::Rec(group) => {
                    for b in group {
                        Self::plain(&b.ann)?;
                        scope.clear();
                        self.validate_expr(&mut scope, &b.expr)?;
                    }
                }
            }
        }
        Ok(())
    }
}

#[inline(never)]
fn decode_module_imp(input: &str) -> Result<Module, String> {
    let mut scanner = Scanner::new(std::hint::black_box(input.as_bytes()));
    let module = scanner.decode_module()?;
    Ok(std::hint::black_box(module))
}

// ---------------------------------------------------------------------------
// Untimed harness helpers: corpus parsing, canonical JSON, moduleJson, SHA-256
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

fn open_tag(out: &mut String, name: &str) {
    out.push_str("[\"");
    out.push_str(name);
    out.push('"');
}

fn write_opt_i64(out: &mut String, val: Option<i64>) {
    match val {
        Some(v) => {
            open_tag(out, "Just");
            out.push(',');
            out.push_str(&v.to_string());
            out.push(']');
        }
        None => out.push_str("[\"Nothing\"]"),
    }
}

fn write_opt_bool(out: &mut String, val: Option<bool>) {
    match val {
        Some(b) => {
            open_tag(out, "Just");
            out.push(',');
            out.push_str(if b { "true" } else { "false" });
            out.push(']');
        }
        None => out.push_str("[\"Nothing\"]"),
    }
}

fn write_source_pos(out: &mut String, pos: &SourcePos) {
    open_tag(out, "SourcePos");
    out.push(',');
    out.push_str(&pos.line.to_string());
    out.push(',');
    out.push_str(&pos.column.to_string());
    out.push(']');
}

fn write_source_span(out: &mut String, span: &SourceSpan) {
    open_tag(out, "SourceSpan");
    out.push(',');
    append_escaped(out, &span.path);
    out.push(',');
    write_source_pos(out, &span.start);
    out.push(',');
    write_source_pos(out, &span.end);
    out.push(']');
}

fn write_constraint(out: &mut String, c: &Constraint) {
    out.push_str("[[");
    for (i, p) in c.parts.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        append_escaped(out, p);
    }
    out.push_str("],[");
    for (i, a) in c.args.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        write_expr_type(out, a);
    }
    out.push_str("]]");
}

fn write_expr_type(out: &mut String, ty: &ExprType) {
    match ty {
        ExprType::Int => out.push_str("[\"Int\"]"),
        ExprType::Number => out.push_str("[\"Number\"]"),
        ExprType::String => out.push_str("[\"String\"]"),
        ExprType::Char => out.push_str("[\"Char\"]"),
        ExprType::Boolean => out.push_str("[\"Boolean\"]"),
        ExprType::Unit => out.push_str("[\"Unit\"]"),
        ExprType::Any => out.push_str("[\"Any\"]"),
        ExprType::TypeLevelString(s) => {
            open_tag(out, "TypeLevelString");
            out.push(',');
            append_escaped(out, s);
            out.push(']');
        }
        ExprType::Array(el) => {
            open_tag(out, "Array");
            out.push(',');
            write_expr_type(out, el);
            out.push(']');
        }
        ExprType::TypeVar(s) => {
            open_tag(out, "TypeVar");
            out.push(',');
            append_escaped(out, s);
            out.push(']');
        }
        ExprType::Adt { parts, args } => {
            open_tag(out, "ADT");
            out.push(',');
            let joined = parts.join(".");
            append_escaped(out, &joined);
            out.push_str(",[");
            for (i, p) in parts.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                append_escaped(out, p);
            }
            out.push_str("],[");
            for (i, a) in args.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                write_expr_type(out, a);
            }
            out.push_str("]]");
        }
        ExprType::TypeApp { constructor, args } => {
            open_tag(out, "TypeApp");
            out.push(',');
            write_expr_type(out, constructor);
            out.push_str(",[");
            for (i, a) in args.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                write_expr_type(out, a);
            }
            out.push_str("]]");
        }
        ExprType::Func { args, ret } => {
            open_tag(out, "Func");
            out.push_str(",[");
            for (i, a) in args.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                write_expr_type(out, a);
            }
            out.push_str("],");
            write_expr_type(out, ret);
            out.push(']');
        }
        ExprType::Row { fields, tail } => {
            open_tag(out, "Row");
            out.push_str(",[");
            for (i, (label, fty)) in fields.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                out.push('[');
                append_escaped(out, label);
                out.push(',');
                write_expr_type(out, fty);
                out.push(']');
            }
            out.push_str("],");
            write_opt_type(out, tail.as_deref());
            out.push(']');
        }
        ExprType::Record(row) => {
            open_tag(out, "Record");
            out.push(',');
            write_expr_type(out, row);
            out.push(']');
        }
        ExprType::ForAll { vars, body } => {
            open_tag(out, "ForAll");
            out.push_str(",[");
            for (i, v) in vars.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                append_escaped(out, v);
            }
            out.push_str("],");
            write_expr_type(out, body);
            out.push(']');
        }
        ExprType::ConstrainedType { constraints, body } => {
            open_tag(out, "ConstrainedType");
            out.push_str(",[");
            for (i, c) in constraints.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                write_constraint(out, c);
            }
            out.push_str("],");
            write_expr_type(out, body);
            out.push(']');
        }
    }
}

fn write_opt_type(out: &mut String, ty: Option<&ExprType>) {
    match ty {
        Some(t) => {
            open_tag(out, "Just");
            out.push(',');
            write_expr_type(out, t);
            out.push(']');
        }
        None => out.push_str("[\"Nothing\"]"),
    }
}

fn write_meta(out: &mut String, meta: &Meta) {
    match meta {
        Meta::IsConstructor(ct, idents) => {
            open_tag(out, "IsConstructor");
            out.push(',');
            match ct {
                ConstructorType::ProductType => out.push_str("[\"ProductType\"]"),
                ConstructorType::SumType => out.push_str("[\"SumType\"]"),
            }
            out.push_str(",[");
            for (i, id) in idents.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                append_escaped(out, id);
            }
            out.push_str("]]");
        }
        Meta::IsNewtype => out.push_str("[\"IsNewtype\"]"),
        Meta::IsTypeClassConstructor => out.push_str("[\"IsTypeClassConstructor\"]"),
        Meta::IsForeign => out.push_str("[\"IsForeign\"]"),
        Meta::IsWhere => out.push_str("[\"IsWhere\"]"),
        Meta::IsSyntheticApp => out.push_str("[\"IsSyntheticApp\"]"),
    }
}

fn write_source_binding_id(out: &mut String, module_name: &str, id: i64) {
    open_tag(out, "SourceBindingId");
    out.push(',');
    append_escaped(out, module_name);
    out.push(',');
    out.push_str(&id.to_string());
    out.push(']');
}

fn write_ann(out: &mut String, ann: &Ann, module_name: &str) {
    open_tag(out, "Ann");
    out.push(',');
    write_source_span(out, &ann.span);
    out.push(',');
    match &ann.meta {
        Some(m) => {
            open_tag(out, "Just");
            out.push(',');
            write_meta(out, m);
            out.push(']');
        }
        None => out.push_str("[\"Nothing\"]"),
    }
    out.push(',');
    write_opt_type(out, ann.ty.as_deref());
    out.push(',');
    match &ann.usage {
        None => out.push_str("[\"Nothing\"]"),
        Some(u) => {
            open_tag(out, "Just");
            out.push(',');
            open_tag(out, "SourceUsage");
            out.push(',');
            match &u.binding {
                Some(b) => {
                    open_tag(out, "Just");
                    out.push(',');
                    open_tag(out, "BindingUsage");
                    out.push(',');
                    write_source_binding_id(out, module_name, b.binding_id);
                    out.push(',');
                    write_opt_i64(out, b.max_uses);
                    out.push(',');
                    write_opt_bool(out, b.has_escaping);
                    out.push_str("]]");
                }
                None => out.push_str("[\"Nothing\"]"),
            }
            out.push(',');
            match &u.variable {
                Some(v) => {
                    open_tag(out, "Just");
                    out.push(',');
                    open_tag(out, "VariableUse");
                    out.push(',');
                    write_source_binding_id(out, module_name, v.binding_id);
                    out.push(',');
                    write_opt_bool(out, v.last_local);
                    out.push_str("]]");
                }
                None => out.push_str("[\"Nothing\"]"),
            }
            out.push_str("]]");
        }
    }
    out.push(']');
}

fn write_qualified(out: &mut String, q: &Qualified) {
    open_tag(out, "Qualified");
    out.push(',');
    match &q.module {
        Some(m) => {
            open_tag(out, "Just");
            out.push(',');
            append_escaped(out, m);
            out.push(']');
        }
        None => out.push_str("[\"Nothing\"]"),
    }
    out.push(',');
    append_escaped(out, &q.name);
    out.push(']');
}

fn write_literal<T, F>(out: &mut String, lit: &Literal<T>, write_item: F)
where
    F: Fn(&mut String, &T),
{
    match lit {
        Literal::Int(v) => {
            open_tag(out, "LitInt");
            out.push(',');
            out.push_str(&v.to_string());
            out.push(']');
        }
        Literal::Number(v) => {
            open_tag(out, "LitNumber");
            out.push(',');
            append_number(out, *v);
            out.push(']');
        }
        Literal::String(s) => {
            open_tag(out, "LitString");
            out.push(',');
            append_escaped(out, s);
            out.push(']');
        }
        Literal::Char(s) => {
            open_tag(out, "LitChar");
            out.push(',');
            append_escaped(out, s);
            out.push(']');
        }
        Literal::Boolean(b) => {
            open_tag(out, "LitBoolean");
            out.push(',');
            out.push_str(if *b { "true" } else { "false" });
            out.push(']');
        }
        Literal::Array(items) => {
            open_tag(out, "LitArray");
            out.push_str(",[");
            for (i, item) in items.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                write_item(out, item);
            }
            out.push_str("]]");
        }
        Literal::Record(props) => {
            open_tag(out, "LitRecord");
            out.push_str(",[");
            for (i, (k, v)) in props.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                open_tag(out, "Prop");
                out.push(',');
                append_escaped(out, k);
                out.push(',');
                write_item(out, v);
                out.push(']');
            }
            out.push_str("]]");
        }
    }
}

fn write_binding(out: &mut String, b: &Binding, module_name: &str) {
    open_tag(out, "Binding");
    out.push(',');
    write_ann(out, &b.ann, module_name);
    out.push(',');
    append_escaped(out, &b.name);
    out.push(',');
    write_expr(out, &b.expr, module_name);
    out.push(']');
}

fn write_bind(out: &mut String, bind: &Bind, module_name: &str) {
    match bind {
        Bind::NonRec(b) => {
            open_tag(out, "NonRec");
            out.push(',');
            write_binding(out, b, module_name);
            out.push(']');
        }
        Bind::Rec(group) => {
            open_tag(out, "Rec");
            out.push_str(",[");
            for (i, b) in group.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                write_binding(out, b, module_name);
            }
            out.push_str("]]");
        }
    }
}

fn write_binder(out: &mut String, binder: &Binder, module_name: &str) {
    match binder {
        Binder::Null(ann) => {
            open_tag(out, "BinderNull");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(']');
        }
        Binder::Var(ann, name) => {
            open_tag(out, "BinderVar");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(',');
            append_escaped(out, name);
            out.push(']');
        }
        Binder::Named(ann, name, inner) => {
            open_tag(out, "BinderNamed");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(',');
            append_escaped(out, name);
            out.push(',');
            write_binder(out, inner, module_name);
            out.push(']');
        }
        Binder::Lit(ann, lit) => {
            open_tag(out, "BinderLit");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(',');
            write_literal(out, lit, |o, b| write_binder(o, b, module_name));
            out.push(']');
        }
        Binder::Constructor(ann, proper, ctor, fields) => {
            open_tag(out, "BinderConstructor");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(',');
            write_qualified(out, proper);
            out.push(',');
            write_qualified(out, ctor);
            out.push_str(",[");
            for (i, f) in fields.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                write_binder(out, f, module_name);
            }
            out.push_str("]]");
        }
    }
}

fn write_expr(out: &mut String, expr: &Expr, module_name: &str) {
    match expr {
        Expr::Var(ann, q) => {
            open_tag(out, "ExprVar");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(',');
            write_qualified(out, q);
            out.push(']');
        }
        Expr::Lit(ann, lit) => {
            open_tag(out, "ExprLit");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(',');
            write_literal(out, lit, |o, e| write_expr(o, e, module_name));
            out.push(']');
        }
        Expr::Constructor(ann, type_name, ctor_name, fields) => {
            open_tag(out, "ExprConstructor");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(',');
            append_escaped(out, type_name);
            out.push(',');
            append_escaped(out, ctor_name);
            out.push_str(",[");
            for (i, f) in fields.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                append_escaped(out, f);
            }
            out.push_str("]]");
        }
        Expr::Accessor(ann, inner, key) => {
            open_tag(out, "ExprAccessor");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(',');
            write_expr(out, inner, module_name);
            out.push(',');
            append_escaped(out, key);
            out.push(']');
        }
        Expr::Update(ann, inner, props) => {
            open_tag(out, "ExprUpdate");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(',');
            write_expr(out, inner, module_name);
            out.push_str(",[");
            for (i, (k, v)) in props.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                open_tag(out, "Prop");
                out.push(',');
                append_escaped(out, k);
                out.push(',');
                write_expr(out, v, module_name);
                out.push(']');
            }
            out.push_str("]]");
        }
        Expr::Abs(ann, name, body) => {
            open_tag(out, "ExprAbs");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(',');
            append_escaped(out, name);
            out.push(',');
            write_expr(out, body, module_name);
            out.push(']');
        }
        Expr::App(ann, f, a) => {
            open_tag(out, "ExprApp");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(',');
            write_expr(out, f, module_name);
            out.push(',');
            write_expr(out, a, module_name);
            out.push(']');
        }
        Expr::Case(ann, values, alts) => {
            open_tag(out, "ExprCase");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push_str(",[");
            for (i, v) in values.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                write_expr(out, v, module_name);
            }
            out.push_str("],[");
            for (i, alt) in alts.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                open_tag(out, "CaseAlternative");
                out.push_str(",[");
                for (j, b) in alt.binders.iter().enumerate() {
                    if j > 0 {
                        out.push(',');
                    }
                    write_binder(out, b, module_name);
                }
                out.push_str("],");
                match &alt.result {
                    CaseGuard::Guarded(guards) => {
                        open_tag(out, "Guarded");
                        out.push_str(",[");
                        for (j, g) in guards.iter().enumerate() {
                            if j > 0 {
                                out.push(',');
                            }
                            open_tag(out, "Guard");
                            out.push(',');
                            write_expr(out, &g.condition, module_name);
                            out.push(',');
                            write_expr(out, &g.value, module_name);
                            out.push(']');
                        }
                        out.push_str("]]");
                    }
                    CaseGuard::Unconditional(e) => {
                        open_tag(out, "Unconditional");
                        out.push(',');
                        write_expr(out, e, module_name);
                        out.push(']');
                    }
                }
                out.push(']');
            }
            out.push_str("]]");
        }
        Expr::Let(ann, binds, body) => {
            open_tag(out, "ExprLet");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push_str(",[");
            for (i, b) in binds.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                write_bind(out, b, module_name);
            }
            out.push_str("],");
            write_expr(out, body, module_name);
            out.push(']');
        }
        Expr::TypeApp(ann, inner, ty) => {
            open_tag(out, "ExprTypeApp");
            out.push(',');
            write_ann(out, ann, module_name);
            out.push(',');
            write_expr(out, inner, module_name);
            out.push(',');
            write_expr_type(out, ty);
            out.push(']');
        }
    }
}

fn module_fingerprint(m: &Module) -> String {
    let mut out = String::with_capacity(4096);
    open_tag(&mut out, "Module");
    out.push(',');
    append_escaped(&mut out, &m.name);
    out.push(',');
    append_escaped(&mut out, &m.path);
    out.push(',');
    write_source_span(&mut out, &m.span);
    out.push_str(",[");
    for (i, imp) in m.imports.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        open_tag(&mut out, "Import");
        out.push(',');
        write_ann(&mut out, &imp.ann, &m.name);
        out.push(',');
        append_escaped(&mut out, &imp.module);
        out.push(']');
    }
    out.push_str("],[");
    for (i, exp) in m.exports.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        append_escaped(&mut out, exp);
    }
    out.push_str("],[");
    for (i, re) in m.re_exports.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        open_tag(&mut out, "ReExport");
        out.push(',');
        append_escaped(&mut out, &re.module);
        out.push(',');
        append_escaped(&mut out, &re.ident);
        out.push(']');
    }
    out.push_str("],[");
    for (i, decl) in m.data_decls.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        open_tag(&mut out, "DataDecl");
        out.push(',');
        append_escaped(&mut out, &decl.name);
        out.push_str(",[");
        for (j, v) in decl.vars.iter().enumerate() {
            if j > 0 {
                out.push(',');
            }
            append_escaped(&mut out, v);
        }
        out.push_str("],[");
        for (j, ctor) in decl.constructors.iter().enumerate() {
            if j > 0 {
                out.push(',');
            }
            open_tag(&mut out, "DataConstructor");
            out.push(',');
            append_escaped(&mut out, &ctor.name);
            out.push_str(",[");
            for (k, f) in ctor.fields.iter().enumerate() {
                if k > 0 {
                    out.push(',');
                }
                write_expr_type(&mut out, f);
            }
            out.push_str("]]");
        }
        out.push_str("]]");
    }
    out.push_str("],[");
    for (i, decl) in m.class_decls.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        open_tag(&mut out, "ClassDecl");
        out.push(',');
        append_escaped(&mut out, &decl.name);
        out.push_str(",[");
        for (j, v) in decl.vars.iter().enumerate() {
            if j > 0 {
                out.push(',');
            }
            append_escaped(&mut out, v);
        }
        out.push_str("],[");
        for (j, sc) in decl.superclasses.iter().enumerate() {
            if j > 0 {
                out.push(',');
            }
            write_constraint(&mut out, sc);
        }
        out.push_str("],[");
        for (j, (mname, mty)) in decl.methods.iter().enumerate() {
            if j > 0 {
                out.push(',');
            }
            out.push('[');
            append_escaped(&mut out, mname);
            out.push(',');
            write_expr_type(&mut out, mty);
            out.push(']');
        }
        out.push_str("]]");
    }
    out.push_str("],[");
    for (i, bind) in m.decls.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        write_bind(&mut out, bind, &m.name);
    }
    out.push_str("],[");
    for (i, fe) in m.foreign.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        out.push('[');
        append_escaped(&mut out, &fe.ident);
        out.push(',');
        write_opt_type(&mut out, fe.ty.as_deref());
        out.push(']');
    }
    out.push_str("],[");
    for (i, c) in m.comments.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        match c {
            Comment::Line(s) => {
                open_tag(&mut out, "LineComment");
                out.push(',');
                append_escaped(&mut out, s);
                out.push(']');
            }
            Comment::Block(s) => {
                open_tag(&mut out, "BlockComment");
                out.push(',');
                append_escaped(&mut out, s);
                out.push(']');
            }
        }
    }
    out.push_str("]]");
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

pub fn Test_JsonTypedAstFFICheatcode_decodeText(doc: crate::UnknownType) -> crate::UnknownType {
    match doc.resolve() {
        purust_core::Value::Class(native) => {
            let text = native
                .downcast_ref::<String>()
                .expect("Test.JsonTypedAstFFICheatcode: invalid DocText");
            let module = decode_module_imp(text.as_str()).unwrap_or_else(|err| {
                panic!("Test.JsonTypedAstFFICheatcode: decode error: {}", err)
            });
            purust_core::Value::Class(Rc::new(module))
        }
        _ => panic!("Test.JsonTypedAstFFICheatcode: expected DocText"),
    }
}

pub fn Test_JsonTypedAstFFICheatcode_fingerprint(res: crate::UnknownType) -> String {
    match res.resolve() {
        purust_core::Value::Class(native) => {
            let module = native
                .downcast_ref::<Module>()
                .expect("Test.JsonTypedAstFFICheatcode: invalid ModuleResult");
            sha256_hex(module_fingerprint(module).as_bytes())
        }
        _ => panic!("Test.JsonTypedAstFFICheatcode: expected ModuleResult"),
    }
}

pub fn Test_JsonTypedAstFFICheatcode_drive(
    decode_text: purust_core::Func1<crate::UnknownType, crate::UnknownType>,
    fingerprint: purust_core::Func1<crate::UnknownType, String>,
) -> crate::UnknownType {
    crate::Value::Func1(purust_core::Func1::Shared(Rc::new(move |_| {
        let path = std::env::var("DIAG_CORPUS")
            .expect("Test.JsonTypedAstFFICheatcode: DIAG_CORPUS must be set");
        let raw = std::fs::read_to_string(&path).unwrap_or_else(|e| {
            panic!("Test.JsonTypedAstFFICheatcode: cannot read {}: {}", path, e)
        });
        let corpus_val = Scanner::new(raw.as_bytes())
            .parse_generic()
            .unwrap_or_else(|e| panic!("Test.JsonTypedAstFFICheatcode: invalid corpus: {}", e));
        let entries = match corpus_val {
            GenericJson::Array(arr) => arr,
            _ => panic!("Test.JsonTypedAstFFICheatcode: corpus must be an array"),
        };
        assert!(
            !entries.is_empty(),
            "Test.JsonTypedAstFFICheatcode: empty corpus"
        );

        let mut names = Vec::with_capacity(entries.len());
        let mut docs = Vec::with_capacity(entries.len());
        let mut raw_contents = Vec::with_capacity(entries.len());
        let mut indices = Vec::with_capacity(entries.len());

        for (index, entry) in entries.into_iter().enumerate() {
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
            let timed = match obj.remove("benchmark") {
                None | Some(GenericJson::Null) => true,
                Some(GenericJson::Bool(b)) => b,
                _ => panic!("invalid benchmark flag"),
            };
            names.push(name);
            docs.push(purust_core::Value::Class(Rc::new(contents.clone())));
            raw_contents.push(contents);
            if timed {
                indices.push(index);
            }
        }
        let modules = names.len();
        assert!(
            !indices.is_empty(),
            "Test.JsonTypedAstFFICheatcode: no timed cases"
        );

        let mut expected_json = Vec::with_capacity(modules);
        let mut expected_ast = Vec::with_capacity(modules);
        for content in &raw_contents {
            let dom = Scanner::new(content.as_bytes())
                .parse_generic()
                .expect("module must be valid JSON");
            let mut canonical = String::new();
            append_canonical_generic(&mut canonical, &dom);
            expected_json.push(sha256_hex(canonical.as_bytes()));
        }
        for doc in &docs {
            let fp = fingerprint(decode_text(doc.clone()));
            expected_ast.push(fp);
        }

        // 2 warmups + 5 samples, dropping decoded modules outside timed window.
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
                assert_eq!(
                    fp, expected_ast[idx],
                    "Test.JsonTypedAstFFICheatcode: unstable combined output on {}",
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
            report.push_str(&json_string_quoted(fp));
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
