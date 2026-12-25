#!/usr/bin/env python3
"""FP-style and imperative Python FFI benchmarks for JSON to Typed AST diagnostic."""
import hashlib
import json
import math
import os
import sys
import time

sys.dont_write_bytecode = True

mode = sys.argv[1] if len(sys.argv) > 1 else "ffi"
if mode not in ("ffi", "fficc"):
    print("Usage: python3 py_tast.py <ffi|fficc>", file=sys.stderr)
    sys.exit(1)


def canonical(value):
    if isinstance(value, bool):
        return value
    if isinstance(value, float) and math.isfinite(value) and value == int(value) and abs(value) < 1e16:
        return int(value)
    if isinstance(value, list):
        return [canonical(item) for item in value]
    if isinstance(value, dict):
        return {k: canonical(value[k]) for k in sorted(value.keys())}
    return value


def hash_val(value) -> str:
    s = json.dumps(canonical(value), separators=(",", ":"), ensure_ascii=False)
    for ch, esc in (
        ("<", "\\u003c"),
        (">", "\\u003e"),
        ("&", "\\u0026"),
        ("\u2028", "\\u2028"),
        ("\u2029", "\\u2029"),
    ):
        s = s.replace(ch, esc)
    return hashlib.sha256(s.encode("utf-8")).hexdigest()


def decode_str_lit(v) -> str:
    if isinstance(v, str):
        return v
    if isinstance(v, list):
        return "".join(chr(int(cp)) for cp in v)
    raise RuntimeError("StringLiteral")


def decode_str_tt(v) -> str:
    if isinstance(v, str):
        return v
    if isinstance(v, list):
        return "".join(chr(int(u)) for u in v)
    raise RuntimeError("StrTT")


def decode_int(v) -> int:
    if isinstance(v, bool):
        raise RuntimeError("Int")
    if isinstance(v, float):
        if not math.isfinite(v) or math.floor(v) != v:
            raise RuntimeError("Int")
        v = int(v)
    elif not isinstance(v, int):
        raise RuntimeError("Int")
    if v == 2147483648:
        return -2147483648
    if v < -2147483648 or v > 2147483647:
        raise RuntimeError("Int")
    return v


def parse_type_ref(j):
    if isinstance(j, str):
        return {"k": "Static", "v": {"k": j}}
    if isinstance(j, dict):
        if "type" not in j and "TypeVar" in j:
            return {"k": "Static", "v": {"k": "TypeVar", "v": decode_str_tt(j["TypeVar"])}}
        t = j.get("type")
        if t in ("Int", "Number", "String", "Char", "Boolean", "Unit", "Any"):
            return {"k": "Static", "v": {"k": t}}
        if t == "TypeVar":
            return {"k": "Static", "v": {"k": "TypeVar", "v": decode_str_tt(j["name"])}}
        if t == "TypeLevelString":
            return {"k": "Static", "v": {"k": "TypeLevelString", "v": decode_str_tt(j["value"])}}
        if t == "Adt":
            fqn = j["fqn"]
            return {"k": "Adt", "name": ".".join(fqn), "fqn": fqn, "args": j["args"]}
        if t == "TypeApp":
            return {"k": "TypeApp", "ctor": j["constructor"], "args": j["args"]}
        if t == "Func":
            return {"k": "Func", "args": j["args"], "ret": j["ret"]}
        if t == "Array":
            return {"k": "Array", "el": j["element"]}
        if t == "Record":
            return {"k": "Record", "row": j["row"]}
        if t == "Row":
            fields = [{"label": decode_str_tt(f["label"]), "typeId": f["type"]} for f in j["fields"]]
            return {"k": "Row", "fields": fields, "tail": j.get("tail")}
        if t == "ForAll":
            return {"k": "ForAll", "vars": j["vars"], "body": j["body"]}
        if t == "ConstrainedType":
            cs = [{"fqn": c["fqn"], "args": c["args"]} for c in j["constraints"]]
            return {"k": "Constrained", "cs": cs, "body": j["body"]}
    raise RuntimeError("Bad typeRef")


def resolve_type_table(raw: list, fp_style: bool) -> list:
    n = len(raw)
    refs = list(map(parse_type_ref, raw)) if fp_style else [parse_type_ref(x) for x in raw]
    res = [None] * n
    pending = list(range(n))

    def get_id(force: bool, idx: int):
        v = res[idx] if 0 <= idx < n else None
        if v is not None:
            return v
        return {"k": "Any"} if force else None

    def get_args(force: bool, ids: list):
        out = []
        for idx in ids:
            v = get_id(force, idx)
            if v is None:
                return None
            out.append(v)
        return out

    def resolve_one(force: bool, r: dict):
        k = r["k"]
        if k == "Static":
            return r["v"]
        if k == "Adt":
            a = get_args(force, r["args"])
            return {"k": "ADT", "name": r["name"], "fqn": r["fqn"], "args": a} if a is not None else None
        if k == "TypeApp":
            c = get_id(force, r["ctor"])
            if c is None:
                return None
            a = get_args(force, r["args"])
            return {"k": "TypeApp", "base": c, "args": a} if a is not None else None
        if k == "Func":
            a = get_args(force, r["args"])
            ret = get_id(force, r["ret"])
            return {"k": "Func", "args": a, "ret": ret} if (a is not None and ret is not None) else None
        if k == "Array":
            e = get_id(force, r["el"])
            return {"k": "Array", "el": e} if e is not None else None
        if k == "Record":
            row = get_id(force, r["row"])
            return {"k": "Record", "row": row} if row is not None else None
        if k == "Row":
            fs = []
            for f in r["fields"]:
                t = get_id(force, f["typeId"])
                if t is None:
                    return None
                fs.append([f["label"], t])
            if r["tail"] is None:
                return {"k": "Row", "fields": fs, "tail": None}
            tl = get_id(force, r["tail"])
            return {"k": "Row", "fields": fs, "tail": tl} if tl is not None else None
        if k == "ForAll":
            b = get_id(force, r["body"])
            return {"k": "ForAll", "vars": r["vars"], "body": b} if b is not None else None
        if k == "Constrained":
            cs = []
            for c in r["cs"]:
                a = get_args(force, c["args"])
                if a is None:
                    return None
                cs.append([c["fqn"], a])
            b = get_id(force, r["body"])
            return {"k": "ConstrainedType", "cs": cs, "body": b} if b is not None else None
        return None

    def settle():
        nonlocal pending
        while True:
            nxt = []
            for ix in pending:
                v = resolve_one(False, refs[ix])
                if v is not None:
                    res[ix] = v
                else:
                    nxt.append(ix)
            if len(nxt) == len(pending):
                break
            pending = nxt

    settle()
    while pending:
        ix = pending.pop(0)
        res[ix] = resolve_one(True, refs[ix])
        settle()
    return res


EMPTY_SPAN = {"path": "<internal>", "start": {"line": 0, "column": 0}, "end": {"line": 0, "column": 0}}


def decode_usage(mod_name: str, obj: dict):
    bu = None
    u_bu = obj.get("bindingUsage")
    if u_bu is not None:
        bid = decode_int(u_bu["bindingId"])
        mu = None
        if "maxUses" in u_bu and u_bu["maxUses"] is not None:
            mv = u_bu["maxUses"]
            if isinstance(mv, bool) or (isinstance(mv, float) and (not math.isfinite(mv) or math.floor(mv) != mv)) or mv < 0:
                raise RuntimeError("maxUses")
            mu = int(mv) if mv <= 2147483647 else None
        bu = {"binding": {"modName": mod_name, "id": bid}, "maxUses": mu, "esc": u_bu.get("hasEscapingUseContext")}
    vu = None
    u_vu = obj.get("variableUse")
    if u_vu is not None:
        bid = decode_int(u_vu["bindingId"])
        llu = u_vu.get("lastLocalUse")
        if llu is not None and llu is not True:
            raise RuntimeError("lastLocalUse")
        vu = {"binding": {"modName": mod_name, "id": bid}, "lastLocalUse": llu}
    return None if (bu is None and vu is None) else {"bu": bu, "vu": vu}


def decode_meta(m):
    if m is None:
        return None
    mt = m["metaType"]
    if mt == "IsConstructor":
        return {"k": "IsConstructor", "ct": m["constructorType"], "ids": m["identifiers"]}
    return {"k": mt}


def decode_ann(mod_name: str, tt: list, obj: dict, with_usage: bool) -> dict:
    meta = decode_meta(obj.get("meta"))
    tid = obj.get("type")
    ty = tt[tid] if (tid is not None and 0 <= tid < len(tt)) else None
    usage = decode_usage(mod_name, obj) if with_usage else None
    return {"span": EMPTY_SPAN, "meta": meta, "type": ty, "usage": usage}


# --- FP-style Python decoder (map, pure nested closures) ---
def decode_module_fp(obj: dict) -> dict:
    tt = resolve_type_table(obj["typeTable"], True) if "typeTable" in obj and obj["typeTable"] is not None else []
    name = ".".join(obj["moduleName"])
    path = obj["modulePath"]
    sp = obj["sourceSpan"]
    span = {
        "path": path,
        "start": {"line": sp["start"][0], "column": sp["start"][1]},
        "end": {"line": sp["end"][0], "column": sp["end"][1]},
    }
    dec_ann = lambda a: decode_ann(name, tt, a, True)
    dec_qual = lambda q: {
        "mod": ".".join(q["moduleName"]) if q.get("moduleName") is not None else None,
        "id": q["identifier"],
    }

    def dec_lit(dec, lit):
        lt = lit["literalType"]
        if lt == "IntLiteral":
            return {"k": "LitInt", "v": decode_int(lit["value"])}
        if lt == "NumberLiteral":
            return {"k": "LitNumber", "v": lit["value"]}
        if lt == "StringLiteral":
            return {"k": "LitString", "v": decode_str_lit(lit["value"])}
        if lt == "CharLiteral":
            return {"k": "LitChar", "v": lit["value"]}
        if lt == "BooleanLiteral":
            return {"k": "LitBoolean", "v": lit["value"]}
        if lt == "ArrayLiteral":
            return {"k": "LitArray", "v": list(map(dec, lit["value"]))}
        if lt == "ObjectLiteral":
            return {"k": "LitRecord", "v": list(map(lambda kv: [decode_str_lit(kv[0]), dec(kv[1])], lit["value"]))}
        raise RuntimeError("Bad literal")

    def dec_binder(b):
        ann = dec_ann(b["annotation"])
        bt = b["binderType"]
        if bt == "NullBinder":
            return {"k": "BinderNull", "ann": ann}
        if bt == "VarBinder":
            return {"k": "BinderVar", "ann": ann, "id": b["identifier"]}
        if bt == "LiteralBinder":
            return {"k": "BinderLit", "ann": ann, "lit": dec_lit(dec_binder, b["literal"])}
        if bt == "ConstructorBinder":
            return {
                "k": "BinderConstructor",
                "ann": ann,
                "ty": dec_qual(b["typeName"]),
                "ct": dec_qual(b.get("name") if b.get("name") is not None else b["constructorName"]),
                "bs": list(map(dec_binder, b["binders"])),
            }
        if bt == "NamedBinder":
            return {"k": "BinderNamed", "ann": ann, "id": b["identifier"], "b": dec_binder(b["binder"])}
        raise RuntimeError("Bad binder")

    def dec_expr(e):
        ann = dec_ann(e["annotation"])
        et = e["type"]
        if et == "Var":
            return {"k": "ExprVar", "ann": ann, "v": dec_qual(e["value"])}
        if et == "Literal":
            return {"k": "ExprLit", "ann": ann, "lit": dec_lit(dec_expr, e["value"])}
        if et == "Constructor":
            fs = e.get("fields") if e.get("fields") is not None else e["fieldNames"]
            ct = e.get("name") if e.get("name") is not None else e["constructorName"]
            return {"k": "ExprConstructor", "ann": ann, "ty": e["typeName"], "ct": ct, "fs": list(map(decode_str_lit, fs))}
        if et == "Accessor":
            return {"k": "ExprAccessor", "ann": ann, "e": dec_expr(e["expression"]), "f": decode_str_lit(e["fieldName"])}
        if et == "ObjectUpdate":
            return {
                "k": "ExprUpdate",
                "ann": ann,
                "e": dec_expr(e["expression"]),
                "us": list(map(lambda kv: [decode_str_lit(kv[0]), dec_expr(kv[1])], e["updates"])),
            }
        if et == "Abs":
            return {"k": "ExprAbs", "ann": ann, "arg": e["argument"], "body": dec_expr(e["body"])}
        if et == "App":
            return {"k": "ExprApp", "ann": ann, "fn": dec_expr(e["abstraction"]), "arg": dec_expr(e["argument"])}
        if et == "TypeApp":
            return {"k": "ExprTypeApp", "ann": ann, "e": dec_expr(e["expression"]), "t": tt[e["typeArgument"]]}
        if et == "Case":
            return {
                "k": "ExprCase",
                "ann": ann,
                "es": list(map(dec_expr, e["caseExpressions"])),
                "alts": list(
                    map(
                        lambda a: {
                            "bs": list(map(dec_binder, a["binders"])),
                            "g": {
                                "k": "Guarded",
                                "gs": list(map(lambda g: {"c": dec_expr(g["guard"]), "e": dec_expr(g["expression"])}, a["expressions"])),
                            }
                            if a.get("isGuarded")
                            else {"k": "Unconditional", "e": dec_expr(a["expression"])},
                        },
                        e["caseAlternatives"],
                    )
                ),
            }
        if et == "Let":
            return {"k": "ExprLet", "ann": ann, "bs": list(map(dec_bind, e["binds"])), "e": dec_expr(e["expression"])}
        raise RuntimeError("Bad expr")

    dec_binding = lambda b: {"ann": dec_ann(b["annotation"]), "id": b["identifier"], "e": dec_expr(b["expression"])}
    dec_bind = lambda b: (
        {"k": "NonRec", "b": dec_binding(b)}
        if b["bindType"] == "NonRec"
        else {"k": "Rec", "bs": list(map(dec_binding, b["binds"]))}
    )

    imports = list(map(lambda im: {"ann": dec_ann(im["annotation"]), "mod": ".".join(im["moduleName"])}, obj["imports"]))
    re_exports = [{"mod": str(mn), "id": ident} for mn, ids in obj["reExports"].items() for ident in ids]
    data_decls = list(
        map(
            lambda d: {
                "name": d.get("name") if d.get("name") is not None else d["typeName"],
                "vars": d.get("vars") if d.get("vars") is not None else d.get("typeVars", []),
                "ctors": list(
                    map(
                        lambda c: {
                            "name": c.get("name") if c.get("name") is not None else c["constructorName"],
                            "fields": list(map(lambda i: tt[i], c.get("fields") if c.get("fields") is not None else c["fieldTypes"])),
                        },
                        d["constructors"],
                    )
                ),
            },
            obj.get("dataDecls") or [],
        )
    )
    class_decls = list(
        map(
            lambda c: {
                "name": c["name"],
                "vars": c.get("vars") or [],
                "scs": list(map(lambda s: [s["fqn"], list(map(lambda i: tt[i], s["args"]))], c["superclasses"])),
                "ms": list(map(lambda m: [m["name"], tt[m["type"]]], c["methods"])),
            },
            obj.get("classDecls") or [],
        )
    )
    decls = list(map(dec_bind, obj["decls"]))
    f_anns = obj.get("foreignAnnotations") or {}
    foreign = sorted(
        list(
            map(
                lambda ident: [
                    ident,
                    decode_ann(name, tt, f_anns[ident], False)["type"] if ident in f_anns else None,
                ],
                obj["foreign"],
            )
        ),
        key=lambda kv: kv[0],
    )
    comments = list(
        map(
            lambda c: {"k": "LineComment", "v": c["LineComment"]}
            if "LineComment" in c
            else {"k": "BlockComment", "v": c["BlockComment"]},
            obj["comments"],
        )
    )
    return {
        "name": name,
        "path": path,
        "span": span,
        "imports": imports,
        "exports": obj["exports"],
        "reExports": re_exports,
        "dataDecls": data_decls,
        "classDecls": class_decls,
        "decls": decls,
        "foreign": foreign,
        "comments": comments,
    }


# --- Imperative Python decoder (direct loops, named functions) ---
def imp_dec_qual(q: dict) -> dict:
    mn = q.get("moduleName")
    return {"mod": ".".join(mn) if mn is not None else None, "id": q["identifier"]}


def imp_dec_lit(mod_name: str, tt: list, is_expr: bool, lit: dict) -> dict:
    lt = lit["literalType"]
    if lt == "IntLiteral":
        return {"k": "LitInt", "v": decode_int(lit["value"])}
    if lt == "NumberLiteral":
        return {"k": "LitNumber", "v": lit["value"]}
    if lt == "StringLiteral":
        return {"k": "LitString", "v": decode_str_lit(lit["value"])}
    if lt == "CharLiteral":
        return {"k": "LitChar", "v": lit["value"]}
    if lt == "BooleanLiteral":
        return {"k": "LitBoolean", "v": lit["value"]}
    if lt == "ArrayLiteral":
        out = []
        for item in lit["value"]:
            out.append(imp_dec_expr(mod_name, tt, item) if is_expr else imp_dec_binder(mod_name, tt, item))
        return {"k": "LitArray", "v": out}
    if lt == "ObjectLiteral":
        out = []
        for kv in lit["value"]:
            out.append([decode_str_lit(kv[0]), imp_dec_expr(mod_name, tt, kv[1]) if is_expr else imp_dec_binder(mod_name, tt, kv[1])])
        return {"k": "LitRecord", "v": out}
    raise RuntimeError("Bad literal")


def imp_dec_binder(mod_name: str, tt: list, b: dict) -> dict:
    ann = decode_ann(mod_name, tt, b["annotation"], True)
    bt = b["binderType"]
    if bt == "NullBinder":
        return {"k": "BinderNull", "ann": ann}
    if bt == "VarBinder":
        return {"k": "BinderVar", "ann": ann, "id": b["identifier"]}
    if bt == "LiteralBinder":
        return {"k": "BinderLit", "ann": ann, "lit": imp_dec_lit(mod_name, tt, False, b["literal"])}
    if bt == "ConstructorBinder":
        bs = [imp_dec_binder(mod_name, tt, child) for child in b["binders"]]
        ct = b.get("name") if b.get("name") is not None else b["constructorName"]
        return {"k": "BinderConstructor", "ann": ann, "ty": imp_dec_qual(b["typeName"]), "ct": imp_dec_qual(ct), "bs": bs}
    if bt == "NamedBinder":
        return {"k": "BinderNamed", "ann": ann, "id": b["identifier"], "b": imp_dec_binder(mod_name, tt, b["binder"])}
    raise RuntimeError("Bad binder")


def imp_dec_expr(mod_name: str, tt: list, e: dict) -> dict:
    ann = decode_ann(mod_name, tt, e["annotation"], True)
    et = e["type"]
    if et == "Var":
        return {"k": "ExprVar", "ann": ann, "v": imp_dec_qual(e["value"])}
    if et == "Literal":
        return {"k": "ExprLit", "ann": ann, "lit": imp_dec_lit(mod_name, tt, True, e["value"])}
    if et == "Constructor":
        raw_fs = e.get("fields") if e.get("fields") is not None else e["fieldNames"]
        ct = e.get("name") if e.get("name") is not None else e["constructorName"]
        return {"k": "ExprConstructor", "ann": ann, "ty": e["typeName"], "ct": ct, "fs": [decode_str_lit(f) for f in raw_fs]}
    if et == "Accessor":
        return {"k": "ExprAccessor", "ann": ann, "e": imp_dec_expr(mod_name, tt, e["expression"]), "f": decode_str_lit(e["fieldName"])}
    if et == "ObjectUpdate":
        us = [[decode_str_lit(kv[0]), imp_dec_expr(mod_name, tt, kv[1])] for kv in e["updates"]]
        return {"k": "ExprUpdate", "ann": ann, "e": imp_dec_expr(mod_name, tt, e["expression"]), "us": us}
    if et == "Abs":
        return {"k": "ExprAbs", "ann": ann, "arg": e["argument"], "body": imp_dec_expr(mod_name, tt, e["body"])}
    if et == "App":
        return {"k": "ExprApp", "ann": ann, "fn": imp_dec_expr(mod_name, tt, e["abstraction"]), "arg": imp_dec_expr(mod_name, tt, e["argument"])}
    if et == "TypeApp":
        return {"k": "ExprTypeApp", "ann": ann, "e": imp_dec_expr(mod_name, tt, e["expression"]), "t": tt[e["typeArgument"]]}
    if et == "Case":
        es = [imp_dec_expr(mod_name, tt, ce) for ce in e["caseExpressions"]]
        alts = []
        for a in e["caseAlternatives"]:
            bs = [imp_dec_binder(mod_name, tt, bd) for bd in a["binders"]]
            if a.get("isGuarded"):
                gs = [{"c": imp_dec_expr(mod_name, tt, ge["guard"]), "e": imp_dec_expr(mod_name, tt, ge["expression"])} for ge in a["expressions"]]
                g = {"k": "Guarded", "gs": gs}
            else:
                g = {"k": "Unconditional", "e": imp_dec_expr(mod_name, tt, a["expression"])}
            alts.append({"bs": bs, "g": g})
        return {"k": "ExprCase", "ann": ann, "es": es, "alts": alts}
    if et == "Let":
        bs = [imp_dec_bind(mod_name, tt, b) for b in e["binds"]]
        return {"k": "ExprLet", "ann": ann, "bs": bs, "e": imp_dec_expr(mod_name, tt, e["expression"])}
    raise RuntimeError("Bad expr")


def imp_dec_bind(mod_name: str, tt: list, b: dict) -> dict:
    if b["bindType"] == "NonRec":
        return {
            "k": "NonRec",
            "b": {
                "ann": decode_ann(mod_name, tt, b["annotation"], True),
                "id": b["identifier"],
                "e": imp_dec_expr(mod_name, tt, b["expression"]),
            },
        }
    bs = [
        {
            "ann": decode_ann(mod_name, tt, item["annotation"], True),
            "id": item["identifier"],
            "e": imp_dec_expr(mod_name, tt, item["expression"]),
        }
        for item in b["binds"]
    ]
    return {"k": "Rec", "bs": bs}


def decode_module_imp(obj: dict) -> dict:
    tt = resolve_type_table(obj["typeTable"], False) if "typeTable" in obj and obj["typeTable"] is not None else []
    name = ".".join(obj["moduleName"])
    path = obj["modulePath"]
    sp = obj["sourceSpan"]
    span = {
        "path": path,
        "start": {"line": sp["start"][0], "column": sp["start"][1]},
        "end": {"line": sp["end"][0], "column": sp["end"][1]},
    }
    imports = [{"ann": decode_ann(name, tt, im["annotation"], True), "mod": ".".join(im["moduleName"])} for im in obj["imports"]]
    re_exports = []
    for mn, arr in obj["reExports"].items():
        for ident in arr:
            re_exports.append({"mod": str(mn), "id": ident})
    data_decls = []
    for d in obj.get("dataDecls") or []:
        cs = []
        for c in d["constructors"]:
            raw_fs = c.get("fields") if c.get("fields") is not None else c["fieldTypes"]
            cs.append({"name": c.get("name") if c.get("name") is not None else c["constructorName"], "fields": [tt[fid] for fid in raw_fs]})
        data_decls.append({
            "name": d.get("name") if d.get("name") is not None else d["typeName"],
            "vars": d.get("vars") if d.get("vars") is not None else d.get("typeVars", []),
            "ctors": cs,
        })
    class_decls = []
    for c in obj.get("classDecls") or []:
        scs = [[s["fqn"], [tt[aid] for aid in s["args"]]] for s in c["superclasses"]]
        ms = [[m["name"], tt[m["type"]]] for m in c["methods"]]
        class_decls.append({"name": c["name"], "vars": c.get("vars") or [], "scs": scs, "ms": ms})
    decls = [imp_dec_bind(name, tt, b) for b in obj["decls"]]
    f_anns = obj.get("foreignAnnotations") or {}
    foreign = [
        [ident, decode_ann(name, tt, f_anns[ident], False)["type"] if ident in f_anns else None]
        for ident in obj["foreign"]
    ]
    foreign.sort(key=lambda kv: kv[0])
    comments = [
        {"k": "LineComment", "v": c["LineComment"]} if "LineComment" in c else {"k": "BlockComment", "v": c["BlockComment"]}
        for c in obj["comments"]
    ]
    return {
        "name": name,
        "path": path,
        "span": span,
        "imports": imports,
        "exports": obj["exports"],
        "reExports": re_exports,
        "dataDecls": data_decls,
        "classDecls": class_decls,
        "decls": decls,
        "foreign": foreign,
        "comments": comments,
    }


# Canonical fingerprinter matching Test.JsonTypedAst.purs 1-to-1
def f_opt(f, v):
    return ["Nothing"] if v is None else ["Just", f(v)]


def f_span(s):
    return ["SourceSpan", s["path"], ["SourcePos", s["start"]["line"], s["start"]["column"]], ["SourcePos", s["end"]["line"], s["end"]["column"]]]


def f_type(t):
    k = t["k"]
    if k in ("Int", "Number", "String", "Char", "Boolean", "Unit", "Any"):
        return [k]
    if k in ("TypeLevelString", "TypeVar"):
        return [k, t["v"]]
    if k == "Array":
        return ["Array", f_type(t["el"])]
    if k == "ADT":
        return ["ADT", t["name"], t["fqn"], [f_type(x) for x in t["args"]]]
    if k == "TypeApp":
        return ["TypeApp", f_type(t["base"]), [f_type(x) for x in t["args"]]]
    if k == "Func":
        return ["Func", [f_type(x) for x in t["args"]], f_type(t["ret"])]
    if k == "Row":
        return ["Row", [[kv[0], f_type(kv[1])] for kv in t["fields"]], f_opt(f_type, t["tail"])]
    if k == "Record":
        return ["Record", f_type(t["row"])]
    if k == "ForAll":
        return ["ForAll", t["vars"], f_type(t["body"])]
    if k == "ConstrainedType":
        return ["ConstrainedType", [[ca[0], [f_type(x) for x in ca[1]]] for ca in t["cs"]], f_type(t["body"])]
    raise RuntimeError(f"Bad type {k}")


def f_meta(m):
    return ["IsConstructor", [m["ct"]], m["ids"]] if m["k"] == "IsConstructor" else [m["k"]]


def f_bid(b):
    return ["SourceBindingId", b["modName"], b["id"]]


def f_usage(u):
    ident = lambda x: x
    return [
        "SourceUsage",
        f_opt(lambda b: ["BindingUsage", f_bid(b["binding"]), f_opt(ident, b["maxUses"]), f_opt(ident, b["esc"])], u["bu"]),
        f_opt(lambda v: ["VariableUse", f_bid(v["binding"]), f_opt(ident, v["lastLocalUse"])], u["vu"]),
    ]


def f_ann(a):
    return ["Ann", f_span(a["span"]), f_opt(f_meta, a["meta"]), f_opt(f_type, a["type"]), f_opt(f_usage, a["usage"])]


def f_qual(q):
    return ["Qualified", f_opt(lambda x: x, q["mod"]), q["id"]]


def f_lit(f, lit):
    k = lit["k"]
    if k in ("LitInt", "LitNumber", "LitString", "LitChar", "LitBoolean"):
        return [k, lit["v"]]
    if k == "LitArray":
        return ["LitArray", [f(x) for x in lit["v"]]]
    if k == "LitRecord":
        return ["LitRecord", [["Prop", kv[0], f(kv[1])] for kv in lit["v"]]]
    raise RuntimeError(f"Bad lit {k}")


def f_binder(b):
    k = b["k"]
    if k == "BinderNull":
        return ["BinderNull", f_ann(b["ann"])]
    if k == "BinderVar":
        return ["BinderVar", f_ann(b["ann"]), b["id"]]
    if k == "BinderNamed":
        return ["BinderNamed", f_ann(b["ann"]), b["id"], f_binder(b["b"])]
    if k == "BinderLit":
        return ["BinderLit", f_ann(b["ann"]), f_lit(f_binder, b["lit"])]
    if k == "BinderConstructor":
        return ["BinderConstructor", f_ann(b["ann"]), f_qual(b["ty"]), f_qual(b["ct"]), [f_binder(x) for x in b["bs"]]]
    raise RuntimeError(f"Bad binder {k}")


def f_expr(e):
    k = e["k"]
    if k == "ExprVar":
        return ["ExprVar", f_ann(e["ann"]), f_qual(e["v"])]
    if k == "ExprLit":
        return ["ExprLit", f_ann(e["ann"]), f_lit(f_expr, e["lit"])]
    if k == "ExprConstructor":
        return ["ExprConstructor", f_ann(e["ann"]), e["ty"], e["ct"], e["fs"]]
    if k == "ExprAccessor":
        return ["ExprAccessor", f_ann(e["ann"]), f_expr(e["e"]), e["f"]]
    if k == "ExprUpdate":
        return ["ExprUpdate", f_ann(e["ann"]), f_expr(e["e"]), [["Prop", kv[0], f_expr(kv[1])] for kv in e["us"]]]
    if k == "ExprAbs":
        return ["ExprAbs", f_ann(e["ann"]), e["arg"], f_expr(e["body"])]
    if k == "ExprApp":
        return ["ExprApp", f_ann(e["ann"]), f_expr(e["fn"]), f_expr(e["arg"])]
    if k == "ExprCase":
        return [
            "ExprCase",
            f_ann(e["ann"]),
            [f_expr(x) for x in e["es"]],
            [
                [
                    "CaseAlternative",
                    [f_binder(bd) for bd in a["bs"]],
                    ["Unconditional", f_expr(a["g"]["e"])]
                    if a["g"]["k"] == "Unconditional"
                    else ["Guarded", [["Guard", f_expr(g["c"]), f_expr(g["e"])] for g in a["g"]["gs"]]],
                ]
                for a in e["alts"]
            ],
        ]
    if k == "ExprLet":
        return ["ExprLet", f_ann(e["ann"]), [f_bind(b) for b in e["bs"]], f_expr(e["e"])]
    if k == "ExprTypeApp":
        return ["ExprTypeApp", f_ann(e["ann"]), f_expr(e["e"]), f_type(e["t"])]
    raise RuntimeError(f"Bad expr {k}")


def f_binding(b):
    return ["Binding", f_ann(b["ann"]), b["id"], f_expr(b["e"])]


def f_bind(b):
    return ["NonRec", f_binding(b["b"])] if b["k"] == "NonRec" else ["Rec", [f_binding(x) for x in b["bs"]]]


def f_module(m):
    return [
        "Module",
        m["name"],
        m["path"],
        f_span(m["span"]),
        [["Import", f_ann(i["ann"]), i["mod"]] for i in m["imports"]],
        m["exports"],
        [["ReExport", r["mod"], r["id"]] for r in m["reExports"]],
        [["DataDecl", d["name"], d["vars"], [["DataConstructor", c["name"], [f_type(x) for x in c["fields"]]] for c in d["ctors"]]] for d in m["dataDecls"]],
        [["ClassDecl", c["name"], c["vars"], [[s[0], [f_type(x) for x in s[1]]] for s in c["scs"]], [[ms[0], f_type(ms[1])] for ms in c["ms"]]] for c in m["classDecls"]],
        [f_bind(b) for b in m["decls"]],
        [[f[0], f_opt(f_type, f[1])] for f in m["foreign"]],
        [[c["k"], c["v"]] for c in m["comments"]],
    ]


decode_fn = decode_module_fp if mode == "ffi" else decode_module_imp
decode_text = lambda txt: decode_fn(json.loads(txt))

corpus_path = os.environ.get("DIAG_CORPUS", "")
if not corpus_path:
    raise RuntimeError("DIAG_CORPUS is required")

files = json.loads(open(corpus_path, encoding="utf-8").read())
texts = []
parsed = []
expected_json = []
expected_ast = []
for f in files:
    texts.append(f["contents"])
    p = json.loads(f["contents"])
    parsed.append(p)
    expected_json.append(hash_val(p))
    expected_ast.append(hash_val(f_module(decode_fn(p))))

n = len(texts)
_sink = None
phases = {}
for phase in ("parse", "decode", "combined"):
    samples = []
    for p_idx in range(7):
        results = [None] * n
        start = time.perf_counter_ns()
        for i in range(n):
            if phase == "parse":
                r = json.loads(texts[i])
            elif phase == "decode":
                r = decode_fn(parsed[i])
            else:
                r = decode_text(texts[i])
            results[i] = r
            _sink = r
        elapsed = (time.perf_counter_ns() - start) / 1000.0
        fps = [hash_val(results[i] if phase == "parse" else f_module(results[i])) for i in range(n)]
        exp = expected_json if phase == "parse" else expected_ast
        if fps != exp:
            raise RuntimeError(f"Unstable {phase}")
        del results
        if p_idx >= 2:
            samples.append({"time_us": elapsed})
    phases[phase] = {"samples": samples, "time_us": min(s["time_us"] for s in samples)}

print(
    json.dumps(
        {
            "backend": "python-" + mode,
            "modules": n,
            "fingerprints": expected_ast,
            "json_fingerprints": expected_json,
            "phases": phases,
            "python": sys.version.split()[0],
        }
    )
)
