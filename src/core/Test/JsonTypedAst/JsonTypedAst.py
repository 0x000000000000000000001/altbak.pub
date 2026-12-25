import hashlib
import json
import math
import os
import sys
import time


def _canonical(value):
    if isinstance(value, bool):
        return value
    if isinstance(value, float) and math.isfinite(value) and value == int(value) and abs(value) < 1e16:
        return int(value)
    if isinstance(value, list):
        return [_canonical(v) for v in value]
    if isinstance(value, dict):
        return {k: _canonical(value[k]) for k in sorted(value.keys())}
    return value


def _hash_val(value) -> str:
    s = json.dumps(_canonical(value), separators=(",", ":"), ensure_ascii=False)
    for ch, esc in (("<", "\\u003c"), (">", "\\u003e"), ("&", "\\u0026"), ("\u2028", "\\u2028"), ("\u2029", "\\u2029")):
        s = s.replace(ch, esc)
    return hashlib.sha256(s.encode("utf-8")).hexdigest()


_sink = None


def drive(parse, decode, decodeText, encode, fingerprint) -> None:
    global _sink
    files = json.loads(open(os.environ["DIAG_CORPUS"], encoding="utf-8").read())
    texts = [x["contents"] for x in files]
    parsed = [parse(t) for t in texts]
    expected_json = [_hash_val(json.loads(t)) for t in texts]
    expected_ast = [_hash_val(json.loads(fingerprint(decode(p)))) for p in parsed]
    phases = {}
    for phase in ("parse", "decode", "combined"):
        samples = []
        for p_idx in range(7):
            results = [None] * len(texts)
            start = time.perf_counter_ns()
            for i in range(len(texts)):
                if phase == "parse":
                    result = parse(texts[i])
                elif phase == "decode":
                    result = decode(parsed[i])
                else:
                    result = decodeText(texts[i])
                results[i] = result
                _sink = result
            elapsed = (time.perf_counter_ns() - start) / 1000.0
            fps = [
                _hash_val(json.loads(encode(x) if phase == "parse" else fingerprint(x)))
                for x in results
            ]
            exp = expected_json if phase == "parse" else expected_ast
            if fps != exp:
                raise RuntimeError(f"Unstable {phase} output")
            if p_idx >= 2:
                samples.append({"time_us": elapsed})
        phases[phase] = {"samples": samples, "time_us": min(s["time_us"] for s in samples)}
    print(
        json.dumps(
            {
                "backend": "pypurs",
                "modules": len(files),
                "fingerprints": expected_ast,
                "json_fingerprints": expected_json,
                "phases": phases,
                "python": sys.version.split()[0],
            }
        )
    )
