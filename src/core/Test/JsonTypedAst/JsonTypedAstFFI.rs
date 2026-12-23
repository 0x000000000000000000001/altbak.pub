// FP-style Rust FFI diagnostic for JSON to Typed AST:
// Two-stage functional architecture:
//   1. Recursive-descent parser into an owned immutable `Json` DOM (`Rc`/`BTreeMap`/`Vec`).
//   2. Functional decoding into owned immutable `Rc`/`Box` CoreFn `Module` AST +
//      eager fixed-point type-table resolution + lexical source-usage validation.
// Canonical `moduleJson` fingerprint + SHA-256 computed strictly outside timed intervals.
// Uses only std + purust_core (no extra crates).

use std::collections::{BTreeMap, HashSet};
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
            return Err("trailing characters after JSON document".to_owned());
        }
        Ok(value)
    }

    fn parse_value(&mut self) -> Result<Json, String> {
        self.skip_ws();
        match self.peek() {
            Some(b'n') => self.expect_literal(b"null").map(|()| Json::Null),
            Some(b't') => self.expect_literal(b"true").map(|()| Json::Bool(true)),
            Some(b'f') => self.expect_literal(b"false").map(|()| Json::Bool(false)),
            Some(b'"') => self.parse_string().map(|s| Json::String(Rc::from(s))),
            Some(b'[') => self.parse_array(),
            Some(b'{') => self.parse_object(),
            Some(b'-' | b'0'..=b'9') => self.parse_number().map(Json::Number),
            Some(c) => Err(format!("unexpected byte 0x{:02x}", c)),
            None => Err("unexpected end of JSON input".to_owned()),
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
                    .map_err(|_| "invalid UTF-8".to_owned())?
                    .to_owned();
                self.pos += 1;
                return Ok(s);
            }
            if b == b'\\' {
                break;
            }
            if b < 0x20 {
                return Err("unescaped control character".to_owned());
            }
            self.pos += 1;
        }
        let mut out = String::from(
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
                return Err("invalid fraction".to_owned());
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
            .map_err(|_| "invalid UTF-8".to_owned())?;
        let val = s
            .parse::<f64>()
            .map_err(|_| "number parse error".to_owned())?;
        if !val.is_finite() {
            return Err("non-finite number".to_owned());
        }
        Ok(val)
    }

    fn parse_array(&mut self) -> Result<Json, String> {
        self.pos += 1;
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
                Some(b',') => self.pos += 1,
                Some(b']') => {
                    self.pos += 1;
                    return Ok(Json::Array(Rc::new(items)));
                }
                _ => return Err("expected ',' or ']'".to_owned()),
            }
        }
    }

    fn parse_object(&mut self) -> Result<Json, String> {
        self.pos += 1;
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
                return Err("expected ':'".to_owned());
            }
            self.pos += 1;
            let value = self.parse_value()?;
            map.insert(key, value);
            self.skip_ws();
            match self.peek() {
                Some(b',') => self.pos += 1,
                Some(b'}') => {
                    self.pos += 1;
                    return Ok(Json::Object(Rc::new(map)));
                }
                _ => return Err("expected ',' or '}'".to_owned()),
            }
        }
    }
}

fn parse_json(input: &str) -> Result<Json, String> {
    Parser::new(input).parse_document()
}

// ---------------------------------------------------------------------------
// Stage 2: Immutable CoreFn + Typed AST model
// ---------------------------------------------------------------------------

#[derive(Clone, Debug)]
struct SourcePos {
    line: i64,
    column: i64,
}

#[derive(Clone, Debug)]
struct SourceSpan {
    path: String,
    start: SourcePos,
    end: SourcePos,
}

type TypePtr = Rc<ExprType>;

#[derive(Clone, Debug)]
struct Constraint {
    parts: Vec<String>,
    args: Vec<TypePtr>,
}

#[derive(Clone, Debug)]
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

#[derive(Clone, Debug)]
struct BindingUsage {
    binding_id: i64,
    max_uses: Option<i64>,
    has_escaping: Option<bool>,
}

#[derive(Clone, Debug)]
struct VariableUse {
    binding_id: i64,
    last_local: Option<bool>,
}

#[derive(Clone, Debug)]
struct SourceUsage {
    binding: Option<BindingUsage>,
    variable: Option<VariableUse>,
}

#[derive(Clone, Copy, Debug)]
enum ConstructorType {
    ProductType,
    SumType,
}

#[derive(Clone, Debug)]
enum Meta {
    IsConstructor(ConstructorType, Vec<String>),
    IsNewtype,
    IsTypeClassConstructor,
    IsForeign,
    IsWhere,
    IsSyntheticApp,
}

#[derive(Clone, Debug)]
struct Ann {
    span: SourceSpan,
    meta: Option<Meta>,
    ty: Option<TypePtr>,
    usage: Option<SourceUsage>,
}

#[derive(Clone, Debug)]
struct Qualified {
    module: Option<String>,
    name: String,
}

#[derive(Clone, Debug)]
enum Literal<T> {
    Int(i64),
    Number(f64),
    String(String),
    Char(String),
    Boolean(bool),
    Array(Vec<T>),
    Record(Vec<(String, T)>),
}

#[derive(Clone, Debug)]
struct Guard {
    condition: Rc<Expr>,
    value: Rc<Expr>,
}

#[derive(Clone, Debug)]
enum CaseGuard {
    Unconditional(Rc<Expr>),
    Guarded(Vec<Guard>),
}

#[derive(Clone, Debug)]
struct CaseAlternative {
    binders: Vec<Rc<Binder>>,
    result: CaseGuard,
}

#[derive(Clone, Debug)]
struct Binding {
    ann: Ann,
    name: String,
    expr: Rc<Expr>,
}

#[derive(Clone, Debug)]
enum Bind {
    NonRec(Binding),
    Rec(Vec<Binding>),
}

#[derive(Clone, Debug)]
enum Expr {
    Var(Ann, Qualified),
    Lit(Ann, Box<Literal<Rc<Expr>>>),
    Constructor(Ann, String, String, Vec<String>),
    Accessor(Ann, Rc<Expr>, String),
    Update(Ann, Rc<Expr>, Vec<(String, Rc<Expr>)>),
    Abs(Ann, String, Rc<Expr>),
    App(Ann, Rc<Expr>, Rc<Expr>),
    Case(Ann, Vec<Rc<Expr>>, Vec<CaseAlternative>),
    Let(Ann, Vec<Bind>, Rc<Expr>),
    TypeApp(Ann, Rc<Expr>, TypePtr),
}

#[derive(Clone, Debug)]
enum Binder {
    Null(Ann),
    Var(Ann, String),
    Named(Ann, String, Rc<Binder>),
    Lit(Ann, Box<Literal<Rc<Binder>>>),
    Constructor(Ann, Qualified, Qualified, Vec<Rc<Binder>>),
}

#[derive(Clone, Debug)]
struct Import {
    ann: Ann,
    module: String,
}

#[derive(Clone, Debug)]
struct ReExport {
    module: String,
    ident: String,
}

#[derive(Clone, Debug)]
struct DataConstructor {
    name: String,
    fields: Vec<TypePtr>,
}

#[derive(Clone, Debug)]
struct DataDecl {
    name: String,
    vars: Vec<String>,
    constructors: Vec<DataConstructor>,
}

#[derive(Clone, Debug)]
struct ClassDecl {
    name: String,
    vars: Vec<String>,
    superclasses: Vec<Constraint>,
    methods: Vec<(String, TypePtr)>,
}

#[derive(Clone, Debug)]
enum Comment {
    Line(String),
    Block(String),
}

#[derive(Clone, Debug)]
struct ForeignEntry {
    ident: String,
    ty: Option<TypePtr>,
}

#[derive(Clone, Debug)]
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
// JSON combinators
// ---------------------------------------------------------------------------

fn as_object(json: &Json) -> Result<&BTreeMap<String, Json>, String> {
    match json {
        Json::Object(o) => Ok(o.as_ref()),
        _ => Err("expected object".to_owned()),
    }
}

fn as_array(json: &Json) -> Result<&[Json], String> {
    match json {
        Json::Array(a) => Ok(a.as_slice()),
        _ => Err("expected array".to_owned()),
    }
}

fn as_str(json: &Json) -> Result<&str, String> {
    match json {
        Json::String(s) => Ok(s.as_ref()),
        _ => Err("expected string".to_owned()),
    }
}

fn as_string(json: &Json) -> Result<String, String> {
    as_str(json).map(|s| s.to_owned())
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

fn as_i64(json: &Json) -> Result<i64, String> {
    match json {
        Json::Number(n) if n.is_finite() && n.fract() == 0.0 => Ok(*n as i64),
        _ => Err("expected integer".to_owned()),
    }
}

fn req<'a, T, F>(obj: &'a BTreeMap<String, Json>, key: &str, f: F) -> Result<T, String>
where
    F: FnOnce(&'a Json) -> Result<T, String>,
{
    obj.get(key)
        .ok_or_else(|| format!("missing field {}", key))
        .and_then(f)
}

fn opt<'a>(obj: &'a BTreeMap<String, Json>, key: &str) -> Option<&'a Json> {
    match obj.get(key) {
        None | Some(Json::Null) => None,
        Some(v) => Some(v),
    }
}

fn decode_string_list(json: &Json) -> Result<Vec<String>, String> {
    as_array(json)?.iter().map(as_string).collect()
}

fn decode_id_list(json: &Json) -> Result<Vec<i64>, String> {
    as_array(json)?.iter().map(as_i64).collect()
}

fn decode_module_name(json: &Json) -> Result<String, String> {
    let parts: Result<Vec<&str>, _> = as_array(json)?.iter().map(as_str).collect();
    Ok(parts?.join("."))
}

fn decode_string_literal(json: &Json) -> Result<String, String> {
    if let Json::String(s) = json {
        return Ok(s.to_string());
    }
    let codes = decode_id_list(json)?;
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

// ---------------------------------------------------------------------------
// Eager fixed-point TypeTable resolution (exact mirror of typed-ast.cc)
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

struct TypeTable {
    memo: Vec<TypePtr>,
    any: TypePtr,
}

impl TypeTable {
    fn build(raw_entries: Vec<RawType>) -> Self {
        let any = Rc::new(ExprType::Any);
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
            let mut next_pending = Vec::with_capacity(pending.len());
            for idx in pending {
                if is_ready(&memo, entries[idx].as_ref().unwrap()) {
                    let raw = entries[idx].take().unwrap();
                    memo[idx] = Some(instantiate(&memo, raw));
                } else {
                    next_pending.push(idx);
                }
            }
            if next_pending.len() == previous {
                let first = next_pending.remove(0);
                let raw = entries[first].take().unwrap();
                memo[first] = Some(instantiate(&memo, raw));
            }
            pending = next_pending;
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

    fn size(&self) -> usize {
        self.memo.len()
    }

    fn resolve(&self, id: i64) -> TypePtr {
        if id >= 0 && (id as usize) < self.memo.len() {
            self.memo[id as usize].clone()
        } else {
            self.any.clone()
        }
    }

    fn resolve_checked(&self, id: i64) -> Result<TypePtr, String> {
        if id < 0 || (id as usize) >= self.memo.len() {
            return Err(format!("type id {} out of bounds", id));
        }
        Ok(self.memo[id as usize].clone())
    }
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

fn parse_raw_type(prims: &PrimCache, json: &Json) -> Result<RawType, String> {
    if let Json::String(name) = json {
        return prims
            .lookup(name)
            .map(RawType::Prim)
            .ok_or_else(|| format!("unknown prim type {}", name));
    }
    let obj = as_object(json)?;
    let kind = match obj.get("type").and_then(|v| as_str(v).ok()) {
        Some(k) => k,
        None => {
            let var = req(obj, "TypeVar", as_string)?;
            return Ok(RawType::TypeVar(var));
        }
    };
    if let Some(p) = prims.lookup(kind) {
        return Ok(RawType::Prim(p));
    }
    match kind {
        "Adt" => Ok(RawType::Adt {
            parts: req(obj, "fqn", decode_string_list)?,
            args: req(obj, "args", decode_id_list)?,
        }),
        "TypeApp" => Ok(RawType::TypeApp {
            constructor: req(obj, "constructor", as_i64)?,
            args: req(obj, "args", decode_id_list)?,
        }),
        "Func" => Ok(RawType::Func {
            args: req(obj, "args", decode_id_list)?,
            ret: req(obj, "ret", as_i64)?,
        }),
        "Array" => Ok(RawType::Array(req(obj, "element", as_i64)?)),
        "TypeVar" => Ok(RawType::TypeVar(req(obj, "name", as_string)?)),
        "Record" => Ok(RawType::Record(req(obj, "row", as_i64)?)),
        "Row" => {
            let fields = req(obj, "fields", |v| {
                as_array(v)?
                    .iter()
                    .map(|f| {
                        let fo = as_object(f)?;
                        Ok((req(fo, "label", as_string)?, req(fo, "type", as_i64)?))
                    })
                    .collect()
            })?;
            let tail = match opt(obj, "tail") {
                Some(t) => Some(as_i64(t)?),
                None => None,
            };
            Ok(RawType::Row { fields, tail })
        }
        "ForAll" => Ok(RawType::ForAll {
            vars: req(obj, "vars", decode_string_list)?,
            body: req(obj, "body", as_i64)?,
        }),
        "ConstrainedType" => {
            let constraints = req(obj, "constraints", |v| {
                as_array(v)?
                    .iter()
                    .map(|c| {
                        let co = as_object(c)?;
                        Ok((
                            req(co, "fqn", decode_string_list)?,
                            req(co, "args", decode_id_list)?,
                        ))
                    })
                    .collect()
            })?;
            let body = req(obj, "body", as_i64)?;
            Ok(RawType::ConstrainedType { constraints, body })
        }
        "TypeLevelString" => Ok(RawType::TypeLevelString(req(obj, "value", as_string)?)),
        _ => Err(format!("unknown type kind {}", kind)),
    }
}

// ---------------------------------------------------------------------------
// CoreFn AST functional decoders
// ---------------------------------------------------------------------------

fn empty_span() -> SourceSpan {
    SourceSpan {
        path: "<internal>".to_owned(),
        start: SourcePos { line: 0, column: 0 },
        end: SourcePos { line: 0, column: 0 },
    }
}

fn decode_source_pos(json: &Json) -> Result<SourcePos, String> {
    let vals = decode_id_list(json)?;
    if vals.len() != 2 {
        return Err("SourcePos must have 2 elements".to_owned());
    }
    Ok(SourcePos {
        line: vals[0],
        column: vals[1],
    })
}

fn decode_source_span(path: &str, json: &Json) -> Result<SourceSpan, String> {
    let obj = as_object(json)?;
    Ok(SourceSpan {
        path: path.to_owned(),
        start: req(obj, "start", decode_source_pos)?,
        end: req(obj, "end", decode_source_pos)?,
    })
}

fn decode_meta(json: &Json) -> Result<Meta, String> {
    let obj = as_object(json)?;
    match req(obj, "metaType", as_str)? {
        "IsConstructor" => {
            let ct = match req(obj, "constructorType", as_str)? {
                "SumType" => ConstructorType::SumType,
                "ProductType" => ConstructorType::ProductType,
                _ => return Err("unknown constructorType".to_owned()),
            };
            let idents = req(obj, "identifiers", decode_string_list)?;
            Ok(Meta::IsConstructor(ct, idents))
        }
        "IsNewtype" => Ok(Meta::IsNewtype),
        "IsTypeClassConstructor" => Ok(Meta::IsTypeClassConstructor),
        "IsForeign" => Ok(Meta::IsForeign),
        "IsWhere" => Ok(Meta::IsWhere),
        "IsSyntheticApp" => Ok(Meta::IsSyntheticApp),
        _ => Err("unknown metaType".to_owned()),
    }
}

fn decode_source_binding_id(json: &Json) -> Result<i64, String> {
    let v = as_number(json)?;
    if !v.is_finite() || v < 0.0 || v > 2147483647.0 || v.fract() != 0.0 {
        return Err("invalid bindingId".to_owned());
    }
    Ok(v as i64)
}

fn decode_source_usage(obj: &BTreeMap<String, Json>) -> Result<Option<SourceUsage>, String> {
    let binding = match opt(obj, "bindingUsage") {
        Some(v) => {
            let bo = as_object(v)?;
            let binding_id = req(bo, "bindingId", decode_source_binding_id)?;
            let max_uses = match opt(bo, "maxUses") {
                Some(mv) => {
                    let count = as_number(mv)?;
                    if !count.is_finite() || count < 0.0 || count.fract() != 0.0 {
                        return Err("invalid maxUses".to_owned());
                    }
                    if count <= 2147483647.0 {
                        Some(count as i64)
                    } else {
                        None
                    }
                }
                None => None,
            };
            let has_escaping = match opt(bo, "hasEscapingUseContext") {
                Some(ev) => Some(as_bool(ev)?),
                None => None,
            };
            Some(BindingUsage {
                binding_id,
                max_uses,
                has_escaping,
            })
        }
        None => None,
    };
    let variable = match opt(obj, "variableUse") {
        Some(v) => {
            let vo = as_object(v)?;
            let binding_id = req(vo, "bindingId", decode_source_binding_id)?;
            let last_local = match opt(vo, "lastLocalUse") {
                Some(lv) => {
                    let b = as_bool(lv)?;
                    if !b {
                        return Err("lastLocalUse cannot be false".to_owned());
                    }
                    Some(true)
                }
                None => None,
            };
            Some(VariableUse {
                binding_id,
                last_local,
            })
        }
        None => None,
    };
    if binding.is_none() && variable.is_none() {
        Ok(None)
    } else {
        Ok(Some(SourceUsage { binding, variable }))
    }
}

fn decode_ann(table: &TypeTable, json: &Json, with_usage: bool) -> Result<Ann, String> {
    let obj = as_object(json)?;
    let meta = match opt(obj, "meta") {
        Some(m) => Some(decode_meta(m)?),
        None => None,
    };
    let ty = match opt(obj, "type") {
        Some(t) => {
            let id = as_i64(t)?;
            if id >= 0 && (id as usize) < table.size() {
                Some(table.resolve(id))
            } else {
                None
            }
        }
        None => None,
    };
    let usage = if with_usage {
        decode_source_usage(obj)?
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

fn decode_qualified(json: &Json) -> Result<Qualified, String> {
    let obj = as_object(json)?;
    let module = match opt(obj, "moduleName") {
        Some(m) => Some(decode_module_name(m)?),
        None => None,
    };
    let name = req(obj, "identifier", as_string)?;
    Ok(Qualified { module, name })
}

fn decode_literal<T, F>(json: &Json, decode_child: F) -> Result<Literal<T>, String>
where
    F: Fn(&Json) -> Result<T, String>,
{
    let obj = as_object(json)?;
    match req(obj, "literalType", as_str)? {
        "IntLiteral" => Ok(Literal::Int(req(obj, "value", as_i64)?)),
        "NumberLiteral" => Ok(Literal::Number(req(obj, "value", as_number)?)),
        "StringLiteral" => Ok(Literal::String(req(obj, "value", decode_string_literal)?)),
        "CharLiteral" => Ok(Literal::Char(req(obj, "value", decode_string_literal)?)),
        "BooleanLiteral" => Ok(Literal::Boolean(req(obj, "value", as_bool)?)),
        "ArrayLiteral" => {
            let items = req(obj, "value", |v| {
                as_array(v)?.iter().map(&decode_child).collect()
            })?;
            Ok(Literal::Array(items))
        }
        "ObjectLiteral" => {
            let props = req(obj, "value", |v| {
                as_array(v)?
                    .iter()
                    .map(|pair| {
                        let arr = as_array(pair)?;
                        if arr.len() != 2 {
                            return Err("ObjectLiteral prop must be pair".to_owned());
                        }
                        Ok((decode_string_literal(&arr[0])?, decode_child(&arr[1])?))
                    })
                    .collect()
            })?;
            Ok(Literal::Record(props))
        }
        _ => Err("unknown literalType".to_owned()),
    }
}

fn decode_binding(table: &TypeTable, json: &Json) -> Result<Binding, String> {
    let obj = as_object(json)?;
    Ok(Binding {
        ann: req(obj, "annotation", |v| decode_ann(table, v, true))?,
        name: req(obj, "identifier", as_string)?,
        expr: req(obj, "expression", |v| decode_expr(table, v))?,
    })
}

fn decode_bind(table: &TypeTable, json: &Json) -> Result<Bind, String> {
    let obj = as_object(json)?;
    match req(obj, "bindType", as_str)? {
        "NonRec" => Ok(Bind::NonRec(decode_binding(table, json)?)),
        "Rec" => {
            let group = req(obj, "binds", |v| {
                as_array(v)?
                    .iter()
                    .map(|item| decode_binding(table, item))
                    .collect()
            })?;
            Ok(Bind::Rec(group))
        }
        _ => Err("unknown bindType".to_owned()),
    }
}

fn decode_guard(table: &TypeTable, json: &Json) -> Result<Guard, String> {
    let obj = as_object(json)?;
    Ok(Guard {
        condition: req(obj, "guard", |v| decode_expr(table, v))?,
        value: req(obj, "expression", |v| decode_expr(table, v))?,
    })
}

fn decode_case_alternative(table: &TypeTable, json: &Json) -> Result<CaseAlternative, String> {
    let obj = as_object(json)?;
    let binders = req(obj, "binders", |v| {
        as_array(v)?
            .iter()
            .map(|b| decode_binder(table, b))
            .collect()
    })?;
    let guarded = req(obj, "isGuarded", as_bool)?;
    let result = if guarded {
        let guards = req(obj, "expressions", |v| {
            as_array(v)?
                .iter()
                .map(|g| decode_guard(table, g))
                .collect()
        })?;
        CaseGuard::Guarded(guards)
    } else {
        CaseGuard::Unconditional(req(obj, "expression", |v| decode_expr(table, v))?)
    };
    Ok(CaseAlternative { binders, result })
}

fn decode_expr(table: &TypeTable, json: &Json) -> Result<Rc<Expr>, String> {
    let obj = as_object(json)?;
    let ann = req(obj, "annotation", |v| decode_ann(table, v, true))?;
    let node = match req(obj, "type", as_str)? {
        "Var" => Expr::Var(ann, req(obj, "value", decode_qualified)?),
        "Literal" => Expr::Lit(
            ann,
            Box::new(req(obj, "value", |v| {
                decode_literal(v, |e| decode_expr(table, e))
            })?),
        ),
        "Constructor" => {
            let type_name = req(obj, "typeName", as_string)?;
            let ctor_name = match opt(obj, "name") {
                Some(n) => as_string(n)?,
                None => req(obj, "constructorName", as_string)?,
            };
            let fields_json = match opt(obj, "fields") {
                Some(f) => f,
                None => obj
                    .get("fieldNames")
                    .ok_or_else(|| "missing constructor fields".to_owned())?,
            };
            let fields: Result<Vec<String>, _> = as_array(fields_json)?
                .iter()
                .map(decode_string_literal)
                .collect();
            Expr::Constructor(ann, type_name, ctor_name, fields?)
        }
        "Accessor" => Expr::Accessor(
            ann,
            req(obj, "expression", |v| decode_expr(table, v))?,
            req(obj, "fieldName", decode_string_literal)?,
        ),
        "ObjectUpdate" => {
            let inner = req(obj, "expression", |v| decode_expr(table, v))?;
            let updates = req(obj, "updates", |v| {
                as_array(v)?
                    .iter()
                    .map(|pair| {
                        let arr = as_array(pair)?;
                        if arr.len() != 2 {
                            return Err("ObjectUpdate pair length != 2".to_owned());
                        }
                        Ok((decode_string_literal(&arr[0])?, decode_expr(table, &arr[1])?))
                    })
                    .collect()
            })?;
            Expr::Update(ann, inner, updates)
        }
        "Abs" => Expr::Abs(
            ann,
            req(obj, "argument", as_string)?,
            req(obj, "body", |v| decode_expr(table, v))?,
        ),
        "App" => Expr::App(
            ann,
            req(obj, "abstraction", |v| decode_expr(table, v))?,
            req(obj, "argument", |v| decode_expr(table, v))?,
        ),
        "Case" => {
            let values = req(obj, "caseExpressions", |v| {
                as_array(v)?
                    .iter()
                    .map(|e| decode_expr(table, e))
                    .collect()
            })?;
            let alts = req(obj, "caseAlternatives", |v| {
                as_array(v)?
                    .iter()
                    .map(|a| decode_case_alternative(table, a))
                    .collect()
            })?;
            Expr::Case(ann, values, alts)
        }
        "Let" => {
            let binds = req(obj, "binds", |v| {
                as_array(v)?
                    .iter()
                    .map(|b| decode_bind(table, b))
                    .collect()
            })?;
            let body = req(obj, "expression", |v| decode_expr(table, v))?;
            Expr::Let(ann, binds, body)
        }
        "TypeApp" => {
            let inner = req(obj, "expression", |v| decode_expr(table, v))?;
            let ty_id = req(obj, "typeArgument", as_i64)?;
            let ty = table.resolve_checked(ty_id)?;
            Expr::TypeApp(ann, inner, ty)
        }
        _ => return Err("unknown Expr type".to_owned()),
    };
    Ok(Rc::new(node))
}

fn decode_binder(table: &TypeTable, json: &Json) -> Result<Rc<Binder>, String> {
    let obj = as_object(json)?;
    let ann = req(obj, "annotation", |v| decode_ann(table, v, true))?;
    let node = match req(obj, "binderType", as_str)? {
        "NullBinder" => Binder::Null(ann),
        "VarBinder" => Binder::Var(ann, req(obj, "identifier", as_string)?),
        "NamedBinder" => Binder::Named(
            ann,
            req(obj, "identifier", as_string)?,
            req(obj, "binder", |v| decode_binder(table, v))?,
        ),
        "LiteralBinder" => Binder::Lit(
            ann,
            Box::new(req(obj, "literal", |v| {
                decode_literal(v, |b| decode_binder(table, b))
            })?),
        ),
        "ConstructorBinder" => {
            let proper = req(obj, "typeName", decode_qualified)?;
            let ctor = match opt(obj, "name") {
                Some(n) => decode_qualified(n)?,
                None => req(obj, "constructorName", decode_qualified)?,
            };
            let fields = req(obj, "binders", |v| {
                as_array(v)?
                    .iter()
                    .map(|b| decode_binder(table, b))
                    .collect()
            })?;
            Binder::Constructor(ann, proper, ctor, fields)
        }
        _ => return Err("unknown binderType".to_owned()),
    };
    Ok(Rc::new(node))
}

fn decode_import(table: &TypeTable, json: &Json) -> Result<Import, String> {
    let obj = as_object(json)?;
    Ok(Import {
        ann: req(obj, "annotation", |v| decode_ann(table, v, true))?,
        module: req(obj, "moduleName", decode_module_name)?,
    })
}

fn decode_data_constructor(table: &TypeTable, json: &Json) -> Result<DataConstructor, String> {
    let obj = as_object(json)?;
    let name = match opt(obj, "name") {
        Some(n) => as_string(n)?,
        None => req(obj, "constructorName", as_string)?,
    };
    let fields_json = match opt(obj, "fields") {
        Some(f) => f,
        None => obj
            .get("fieldTypes")
            .ok_or_else(|| "missing data constructor fields".to_owned())?,
    };
    let fields = decode_id_list(fields_json)?
        .into_iter()
        .map(|id| table.resolve_checked(id))
        .collect::<Result<Vec<_>, _>>()?;
    Ok(DataConstructor { name, fields })
}

fn decode_data_decl(table: &TypeTable, json: &Json) -> Result<DataDecl, String> {
    let obj = as_object(json)?;
    let name = match opt(obj, "name") {
        Some(n) => as_string(n)?,
        None => req(obj, "typeName", as_string)?,
    };
    let vars = match opt(obj, "vars").or_else(|| opt(obj, "typeVars")) {
        Some(v) => decode_string_list(v)?,
        None => Vec::new(),
    };
    let constructors = req(obj, "constructors", |v| {
        as_array(v)?
            .iter()
            .map(|c| decode_data_constructor(table, c))
            .collect()
    })?;
    Ok(DataDecl {
        name,
        vars,
        constructors,
    })
}

fn decode_constraint(table: &TypeTable, json: &Json) -> Result<Constraint, String> {
    let obj = as_object(json)?;
    let parts = req(obj, "fqn", decode_string_list)?;
    let args = req(obj, "args", decode_id_list)?
        .into_iter()
        .map(|id| table.resolve_checked(id))
        .collect::<Result<Vec<_>, _>>()?;
    Ok(Constraint { parts, args })
}

fn decode_class_decl(table: &TypeTable, json: &Json) -> Result<ClassDecl, String> {
    let obj = as_object(json)?;
    let name = req(obj, "name", as_string)?;
    let vars = match opt(obj, "vars") {
        Some(v) => decode_string_list(v)?,
        None => Vec::new(),
    };
    let superclasses = req(obj, "superclasses", |v| {
        as_array(v)?
            .iter()
            .map(|c| decode_constraint(table, c))
            .collect()
    })?;
    let methods = req(obj, "methods", |v| {
        as_array(v)?
            .iter()
            .map(|m| {
                let mo = as_object(m)?;
                Ok((
                    req(mo, "name", as_string)?,
                    table.resolve_checked(req(mo, "type", as_i64)?)?,
                ))
            })
            .collect()
    })?;
    Ok(ClassDecl {
        name,
        vars,
        superclasses,
        methods,
    })
}

fn decode_comment(json: &Json) -> Result<Comment, String> {
    let obj = as_object(json)?;
    if let Some(line) = opt(obj, "LineComment") {
        return Ok(Comment::Line(as_string(line)?));
    }
    Ok(Comment::Block(req(obj, "BlockComment", as_string)?))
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

    fn plain(ann: &Ann) -> Result<(), String> {
        if let Some(ref u) = ann.usage {
            if u.binding.is_some() || u.variable.is_some() {
                return Err("unexpected usage fact on non-binder/non-var".to_owned());
            }
        }
        Ok(())
    }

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
                    return Err("duplicate bindingId in module".to_owned());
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
                        let target = if qual.module.is_none() {
                            scope
                                .iter()
                                .rev()
                                .find(|(n, _)| *n == qual.name.as_str())
                                .and_then(|(_, id)| *id)
                        } else {
                            None
                        };
                        if target != Some(v.binding_id) {
                            return Err("variableUse does not match enclosing local".to_owned());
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
        for bind in &module.decls {
            match bind {
                Bind::NonRec(b) => {
                    Self::plain(&b.ann)?;
                    let mut scope = Vec::new();
                    self.validate_expr(&mut scope, &b.expr)?;
                }
                Bind::Rec(group) => {
                    for b in group {
                        Self::plain(&b.ann)?;
                        let mut scope = Vec::new();
                        self.validate_expr(&mut scope, &b.expr)?;
                    }
                }
            }
        }
        Ok(())
    }
}

fn decode_module(root: &Json) -> Result<Module, String> {
    let obj = as_object(root)?;
    let name = req(obj, "moduleName", decode_module_name)?;
    let path = req(obj, "modulePath", as_string)?;
    let span = req(obj, "sourceSpan", |v| decode_source_span(&path, v))?;

    let prims = PrimCache::new();
    let raw_types = match opt(obj, "typeTable") {
        Some(t) => as_array(t)?
            .iter()
            .map(|entry| parse_raw_type(&prims, entry))
            .collect::<Result<Vec<_>, _>>()?,
        None => Vec::new(),
    };
    let table = TypeTable::build(raw_types);

    let imports = req(obj, "imports", |v| {
        as_array(v)?
            .iter()
            .map(|i| decode_import(&table, i))
            .collect()
    })?;
    let exports = req(obj, "exports", decode_string_list)?;

    // BTreeMap keys are already sorted lexicographically by module name.
    let re_exports_obj = req(obj, "reExports", as_object)?;
    let mut re_exports = Vec::new();
    for (mod_name, idents_json) in re_exports_obj {
        for ident in as_array(idents_json)? {
            re_exports.push(ReExport {
                module: mod_name.clone(),
                ident: as_string(ident)?,
            });
        }
    }

    let data_decls = match opt(obj, "dataDecls") {
        Some(v) => as_array(v)?
            .iter()
            .map(|d| decode_data_decl(&table, d))
            .collect::<Result<Vec<_>, _>>()?,
        None => Vec::new(),
    };
    let class_decls = match opt(obj, "classDecls") {
        Some(v) => as_array(v)?
            .iter()
            .map(|c| decode_class_decl(&table, c))
            .collect::<Result<Vec<_>, _>>()?,
        None => Vec::new(),
    };
    let decls = req(obj, "decls", |v| {
        as_array(v)?
            .iter()
            .map(|d| decode_bind(&table, d))
            .collect()
    })?;

    let foreign_idents = req(obj, "foreign", decode_string_list)?;
    let foreign_anns = match opt(obj, "foreignAnnotations") {
        Some(v) => Some(as_object(v)?),
        None => None,
    };
    let mut foreign: Vec<ForeignEntry> = foreign_idents
        .into_iter()
        .map(|ident| {
            let ty = match foreign_anns.and_then(|anns| anns.get(&ident)) {
                Some(ann_json) => decode_ann(&table, ann_json, false)?.ty,
                None => None,
            };
            Ok(ForeignEntry { ident, ty })
        })
        .collect::<Result<Vec<_>, String>>()?;
    foreign.sort_by(|a, b| a.ident.cmp(&b.ident));

    let comments = req(obj, "comments", |v| {
        as_array(v)?.iter().map(decode_comment).collect()
    })?;

    let module = Module {
        name,
        path,
        span,
        imports,
        exports,
        re_exports,
        data_decls,
        class_decls,
        decls,
        foreign,
        comments,
    };
    UsageValidator::new().validate(&module)?;
    Ok(module)
}

#[inline(never)]
fn decode_module_fp(input: &str) -> Result<Module, String> {
    let dom = parse_json(std::hint::black_box(input))?;
    let module = decode_module(&dom)?;
    Ok(std::hint::black_box(module))
}

// ---------------------------------------------------------------------------
// Canonical moduleJson fingerprint writer + pure-std SHA-256
// (Exact mirror of Test.JsonTypedAst.moduleJson & typed-ast.cc)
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

pub fn Test_JsonTypedAstFFI_decodeText(doc: crate::UnknownType) -> crate::UnknownType {
    match doc.resolve() {
        purust_core::Value::Class(native) => {
            let text = native
                .downcast_ref::<String>()
                .expect("Test.JsonTypedAstFFI: invalid DocText");
            let module = decode_module_fp(text.as_str())
                .unwrap_or_else(|err| panic!("Test.JsonTypedAstFFI: decode error: {}", err));
            purust_core::Value::Class(Rc::new(module))
        }
        _ => panic!("Test.JsonTypedAstFFI: expected DocText"),
    }
}

pub fn Test_JsonTypedAstFFI_fingerprint(res: crate::UnknownType) -> String {
    match res.resolve() {
        purust_core::Value::Class(native) => {
            let module = native
                .downcast_ref::<Module>()
                .expect("Test.JsonTypedAstFFI: invalid ModuleResult");
            sha256_hex(module_fingerprint(module).as_bytes())
        }
        _ => panic!("Test.JsonTypedAstFFI: expected ModuleResult"),
    }
}

pub fn Test_JsonTypedAstFFI_drive(
    decode_text: purust_core::Func1<crate::UnknownType, crate::UnknownType>,
    fingerprint: purust_core::Func1<crate::UnknownType, String>,
) -> crate::UnknownType {
    crate::Value::Func1(purust_core::Func1::Shared(Rc::new(move |_| {
        let path =
            std::env::var("DIAG_CORPUS").expect("Test.JsonTypedAstFFI: DIAG_CORPUS must be set");
        let raw = std::fs::read_to_string(&path)
            .unwrap_or_else(|e| panic!("Test.JsonTypedAstFFI: cannot read {}: {}", path, e));
        let corpus_dom = parse_json(&raw)
            .unwrap_or_else(|e| panic!("Test.JsonTypedAstFFI: corpus is not JSON: {}", e));
        let entries = as_array(&corpus_dom).expect("Test.JsonTypedAstFFI: corpus must be an array");
        assert!(!entries.is_empty(), "Test.JsonTypedAstFFI: empty corpus");

        let mut names = Vec::with_capacity(entries.len());
        let mut docs = Vec::with_capacity(entries.len());
        let mut raw_contents = Vec::with_capacity(entries.len());
        let mut indices = Vec::with_capacity(entries.len());

        for (index, entry) in entries.iter().enumerate() {
            let obj = as_object(entry).expect("corpus entry must be object");
            let name = req(obj, "name", as_string).expect("corpus entry name");
            let contents = req(obj, "contents", as_string).expect("corpus entry contents");
            let timed = match opt(obj, "benchmark") {
                None => true,
                Some(v) => as_bool(v).expect("corpus entry benchmark"),
            };
            names.push(name);
            docs.push(purust_core::Value::Class(Rc::new(contents.clone())));
            raw_contents.push(contents);
            if timed {
                indices.push(index);
            }
        }
        let modules = names.len();
        assert!(!indices.is_empty(), "Test.JsonTypedAstFFI: no timed cases");

        let mut expected_json = Vec::with_capacity(modules);
        let mut expected_ast = Vec::with_capacity(modules);
        for content in &raw_contents {
            let dom = parse_json(content).expect("module must be valid JSON");
            let mut canonical = String::new();
            append_canonical_json(&mut canonical, &dom);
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
                    "Test.JsonTypedAstFFI: unstable combined output on {}",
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
