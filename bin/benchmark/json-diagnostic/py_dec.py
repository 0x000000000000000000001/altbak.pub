#!/usr/bin/env python3
"""FP-style and imperative Python FFI benchmarks for JSON Decoding diagnostic."""
import hashlib
import json
import math
import os
import sys
import time

sys.dont_write_bytecode = True

mode = sys.argv[1] if len(sys.argv) > 1 else "ffi"
if mode not in ("ffi", "fficc"):
    print("Usage: python3 py_dec.py <ffi|fficc>", file=sys.stderr)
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


def hash_obj(value) -> str:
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


def _reject_const(val):
    raise ValueError(f"Invalid JSON constant: {val}")


def parse_json(text: str):
    return json.loads(text, parse_constant=_reject_const)


def is_int32(v) -> bool:
    if isinstance(v, bool):
        return False
    if isinstance(v, int):
        return -2147483648 <= v <= 2147483647
    if isinstance(v, float):
        return math.isfinite(v) and math.floor(v) == v and -2147483648.0 <= v <= 2147483647.0
    return False


def is_num(v) -> bool:
    if isinstance(v, bool):
        return False
    if isinstance(v, int):
        return True
    if isinstance(v, float):
        return math.isfinite(v)
    return False


# --- FP-style Python FFI: Either combinators, immutable dicts, functional helpers ---
def _ok(value):
    return (True, value)


def _err(msg: str):
    return (False, msg)


def _bind(r, f):
    return f(r[1]) if r[0] else r


def _map_res(r, f):
    return (True, f(r[1])) if r[0] else r


def _traverse_arr(xs, f):
    if not isinstance(xs, list):
        return _err("Array")
    out = []
    for item in xs:
        r = f(item)
        if not r[0]:
            return r
        out.append(r[1])
    return _ok(out)


def _req(o: dict, k: str, f):
    return f(o[k]) if k in o else _err("Missing " + k)


def _opt(o: dict, k: str, f):
    if k not in o or o[k] is None:
        return _ok(None)
    return f(o[k])


def _d_str(v):
    return _ok(v) if isinstance(v, str) else _err("String")


def _d_num(v):
    return _ok(v) if is_num(v) else _err("Number")


def _d_bool(v):
    return _ok(v) if isinstance(v, bool) else _err("Boolean")


def _d_int(v):
    return _ok(int(v)) if is_int32(v) else _err("Int")


def _d_profile_fp(v):
    if not isinstance(v, dict):
        return _err("Object")
    return _bind(
        _req(v, "city", _d_str),
        lambda city: _bind(
            _opt(v, "note", _d_str),
            lambda note: _map_res(
                _req(v, "scores", lambda xs: _traverse_arr(xs, _d_num)),
                lambda scores: {"city": city, "note": note, "scores": scores},
            ),
        ),
    )


def _d_user_fp(v):
    if not isinstance(v, dict):
        return _err("Object")
    return _bind(
        _req(v, "id", _d_int),
        lambda uid: _bind(
            _req(v, "name", _d_str),
            lambda name: _bind(
                _req(v, "active", _d_bool),
                lambda active: _bind(
                    _opt(v, "profile", _d_profile_fp),
                    lambda profile: _map_res(
                        _req(v, "tags", lambda xs: _traverse_arr(xs, _d_str)),
                        lambda tags: {
                            "id": uid,
                            "name": name,
                            "active": active,
                            "profile": profile,
                            "tags": tags,
                        },
                    ),
                ),
            ),
        ),
    )


def _d_item_fp(v):
    if not isinstance(v, dict):
        return _err("Object")
    return _bind(
        _req(v, "sku", _d_str),
        lambda sku: _bind(
            _req(v, "quantity", _d_int),
            lambda quantity: _map_res(
                _req(v, "price", _d_num),
                lambda price: {"sku": sku, "quantity": quantity, "price": price},
            ),
        ),
    )


def _d_event_fp(v):
    if not isinstance(v, dict):
        return _err("Object")

    def _on_tag(tag):
        if tag == "view":
            return _bind(
                _req(v, "path", _d_str),
                lambda path: _map_res(
                    _opt(v, "duration", _d_int),
                    lambda duration: {"tag": "view", "path": path, "duration": duration},
                ),
            )
        if tag == "purchase":
            return _bind(
                _req(v, "orderId", _d_int),
                lambda order_id: _map_res(
                    _req(v, "items", lambda xs: _traverse_arr(xs, _d_item_fp)),
                    lambda items: {"tag": "purchase", "orderId": order_id, "items": items},
                ),
            )
        return _err("Event tag")

    return _bind(_req(v, "tag", _d_str), _on_tag)


def _d_payload_fp(v):
    if not isinstance(v, dict):
        return _err("Object")
    return _bind(
        _req(v, "version", _d_int),
        lambda version: _bind(
            _opt(v, "next", _d_str),
            lambda nxt: _bind(
                _req(v, "users", lambda xs: _traverse_arr(xs, _d_user_fp)),
                lambda users: _map_res(
                    _req(v, "events", lambda xs: _traverse_arr(xs, _d_event_fp)),
                    lambda events: {
                        "version": version,
                        "next": nxt,
                        "users": users,
                        "events": events,
                    },
                ),
            ),
        ),
    )


# --- Imperative Python FFI: direct loops & direct field checks ---
def decode_payload_imp(v):
    if not isinstance(v, dict):
        return None
    if "version" not in v or not is_int32(v["version"]):
        return None
    version = int(v["version"])
    nxt = None
    if "next" in v and v["next"] is not None:
        if not isinstance(v["next"], str):
            return None
        nxt = v["next"]
    raw_users = v.get("users")
    if not isinstance(raw_users, list):
        return None
    users = []
    for u in raw_users:
        if not isinstance(u, dict):
            return None
        if "id" not in u or not is_int32(u["id"]):
            return None
        if "name" not in u or not isinstance(u["name"], str):
            return None
        if "active" not in u or not isinstance(u["active"], bool):
            return None
        profile = None
        if "profile" in u and u["profile"] is not None:
            p = u["profile"]
            if not isinstance(p, dict) or "city" not in p or not isinstance(p["city"], str):
                return None
            note = None
            if "note" in p and p["note"] is not None:
                if not isinstance(p["note"], str):
                    return None
                note = p["note"]
            raw_scores = p.get("scores")
            if not isinstance(raw_scores, list):
                return None
            scores = []
            for s in raw_scores:
                if not is_num(s):
                    return None
                scores.append(s)
            profile = {"city": p["city"], "note": note, "scores": scores}
        raw_tags = u.get("tags")
        if not isinstance(raw_tags, list):
            return None
        tags = []
        for t in raw_tags:
            if not isinstance(t, str):
                return None
            tags.append(t)
        users.append(
            {
                "id": int(u["id"]),
                "name": u["name"],
                "active": u["active"],
                "profile": profile,
                "tags": tags,
            }
        )
    raw_events = v.get("events")
    if not isinstance(raw_events, list):
        return None
    events = []
    for e in raw_events:
        if not isinstance(e, dict) or "tag" not in e or not isinstance(e["tag"], str):
            return None
        tag = e["tag"]
        if tag == "view":
            if "path" not in e or not isinstance(e["path"], str):
                return None
            duration = None
            if "duration" in e and e["duration"] is not None:
                if not is_int32(e["duration"]):
                    return None
                duration = int(e["duration"])
            events.append({"tag": "view", "path": e["path"], "duration": duration})
        elif tag == "purchase":
            if "orderId" not in e or not is_int32(e["orderId"]):
                return None
            raw_items = e.get("items")
            if not isinstance(raw_items, list):
                return None
            items = []
            for it in raw_items:
                if not isinstance(it, dict):
                    return None
                if "sku" not in it or not isinstance(it["sku"], str):
                    return None
                if "quantity" not in it or not is_int32(it["quantity"]):
                    return None
                if "price" not in it or not is_num(it["price"]):
                    return None
                items.append(
                    {
                        "sku": it["sku"],
                        "quantity": int(it["quantity"]),
                        "price": it["price"],
                    }
                )
            events.append({"tag": "purchase", "orderId": int(e["orderId"]), "items": items})
        else:
            return None
    return {"version": version, "next": nxt, "users": users, "events": events}


def _decode_fp(j):
    r = _d_payload_fp(j)
    return r[1] if r[0] else None


decode_fn = _decode_fp if mode == "ffi" else decode_payload_imp


def decode_text(txt: str):
    try:
        j = parse_json(txt)
    except Exception:
        return None
    return decode_fn(j)


def fp(val) -> str:
    return "" if val is None else hash_obj({"value": val})


corpus_path = os.environ.get("DIAG_CORPUS", "")
if not corpus_path:
    raise RuntimeError("DIAG_CORPUS is required")

files = json.loads(open(corpus_path, encoding="utf-8").read())
texts = []
names = []
indices = []
parsed = []
expected_json = []
expected_ast = []

for i, f in enumerate(files):
    texts.append(f["contents"])
    names.append(f["name"])
    if f.get("benchmark"):
        indices.append(i)
    p = parse_json(f["contents"])
    parsed.append(p)
    expected_json.append(hash_obj(p))
    expected_ast.append(fp(decode_fn(p)))

_sink = None
phases = {}
for phase in ("parse", "decode", "combined"):
    samples = []
    for p_idx in range(7):
        results = [None] * len(indices)
        start = time.perf_counter_ns()
        for slot, i in enumerate(indices):
            if phase == "parse":
                r = parse_json(texts[i])
            elif phase == "decode":
                r = decode_fn(parsed[i])
            else:
                r = decode_text(texts[i])
            results[slot] = r
            _sink = r
        elapsed = (time.perf_counter_ns() - start) / 1000.0
        fps = [hash_obj(results[slot]) if phase == "parse" else fp(results[slot]) for slot in range(len(indices))]
        exp = [expected_json[i] if phase == "parse" else expected_ast[i] for i in indices]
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
            "modules": len(files),
            "timed_cases": len(indices),
            "names": names,
            "fingerprints": expected_ast,
            "json_fingerprints": expected_json,
            "phases": phases,
            "python": sys.version.split()[0],
        }
    )
)
