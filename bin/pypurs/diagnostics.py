#!/usr/bin/env python3
"""Build, validate, and measure the 3 Python diagnostic benchmarks (pure, ffi, fficc).

Suites:
  - ArrayIndexing: boxed 16384-element array, 8,388,608 accesses, 10 batches, 3 processes (seeds 5, 13, 29)
  - JsonDecoding: 17-case corpus (5 timed), combined phase min of 5 passes after 2 warmups, 3 processes
  - JsonTypedAst: 12-module fixture12 corpus, combined phase min of 5 passes after 2 warmups, 3 processes
"""
import argparse
import gzip
import json
import os
from pathlib import Path
import shutil
import statistics
import subprocess
import sys

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
HTDOCS = ROOT.parent
PYPURS_NATIVE = HTDOCS / "pypurs/pypurs/bin/pypurs-native"
PYPURS_JS = HTDOCS / "pypurs/pypurs/bin/pypurs.js"
PBO_PYPURS = (
    HTDOCS / "purescript-backend-optimizer-pypurs"
    if (HTDOCS / "purescript-backend-optimizer-pypurs").is_dir()
    else HTDOCS / "purescript-backend-optimizer"
)
GOPURS_CODECS = HTDOCS / "gopurs/gopurs-argonaut-codecs"

# General Python Argonaut schema-plan FFI mirroring gopurs-argonaut-codecs Record.go / Parser.go.
CODECS_PARSER_PY = r'''# pypurs: raw
import json as _json

textDecoderABI1 = 1
streamDecoderABI1 = 1
streamDecoderABI2 = 1


def _reject_const(val):
    raise ValueError(f"Invalid JSON constant: {val}")


def decodeJsonStringImpl(_abi):
    def _step1(fallback):
        def _step2(decoder):
            if getattr(decoder, "_pypurs_argonaut_decoder", False):
                def _decode(text):
                    try:
                        decoded = _json.loads(text, parse_constant=_reject_const)
                    except Exception:
                        sup = decoder.support
                        return sup.mk_left(sup.type_mismatch("JSON"))
                    return decoder.decode_top(decoded)

                return _decode
            return fallback

        return _step2

    return _step1
'''

CODECS_RECORD_PY = r'''# pypurs: raw
import math as _math

_KIND_JSON = 0
_KIND_INT = 1
_KIND_NUMBER = 2
_KIND_STRING = 3
_KIND_BOOLEAN = 4
_KIND_MAYBE = 5
_KIND_ARRAY = 6
_KIND_RECORD = 7


class _ArgonautSupport:
    __slots__ = (
        "at_key", "missing_value", "type_mismatch", "named", "at_index",
        "left_of", "nothing", "just", "is_right", "right_value", "left", "right",
        "just_tag", "right_tag", "left_tag",
    )

    def __init__(self, support, left=None, right=None, is_right=None, right_value=None, nothing=None, just=None):
        self.at_key = support["atKey"]
        self.missing_value = support["missingValue"]
        self.type_mismatch = support["typeMismatch"]
        self.named = support["named"]
        self.at_index = support["atIndex"]
        self.left_of = support["leftOf"]
        self.nothing = support["nothing"] if nothing is None else nothing
        self.just = support["just"] if just is None else just
        self.is_right = support["isRight"] if is_right is None else is_right
        self.right_value = support["rightValue"] if right_value is None else right_value
        self.left = support["left"] if left is None else left
        self.right = support["right"] if right is None else right

        pj = self.just(0)
        self.just_tag = pj[0] if isinstance(pj, tuple) and len(pj) == 2 and pj[1] == 0 else None
        pr = self.right(0)
        self.right_tag = pr[0] if isinstance(pr, tuple) and len(pr) == 2 and pr[1] == 0 else None
        pl = self.left(self.missing_value)
        self.left_tag = pl[0] if isinstance(pl, tuple) and len(pl) == 2 and pl[1] == self.missing_value else None

    def mk_just(self, v):
        t = self.just_tag
        return (t, v) if t is not None else self.just(v)

    def mk_right(self, v):
        t = self.right_tag
        return (t, v) if t is not None else self.right(v)

    def mk_left(self, e):
        t = self.left_tag
        return (t, e) if t is not None else self.left(e)


class _ArgonautKind:
    __slots__ = ("tag", "inner", "plan", "custom")

    def __init__(self, tag, inner=None, plan=None, custom=None):
        self.tag = tag
        self.inner = inner
        self.plan = plan
        self.custom = custom

    def decode_value(self, sup, raw):
        tag = self.tag
        if tag == _KIND_JSON:
            return raw, None
        if tag == _KIND_INT:
            if type(raw) is int:
                if -2147483648 <= raw <= 2147483647:
                    return raw, None
                return None, sup.type_mismatch("Integer")
            if type(raw) is float:
                if _math.isfinite(raw) and _math.floor(raw) == raw and -2147483648.0 <= raw <= 2147483647.0:
                    return int(raw), None
                return None, sup.type_mismatch("Integer")
            return None, sup.type_mismatch("Number")
        if tag == _KIND_NUMBER:
            t = type(raw)
            if t is float:
                return raw, None
            if t is int:
                return float(raw), None
            return None, sup.type_mismatch("Number")
        if tag == _KIND_STRING:
            if type(raw) is str:
                return raw, None
            return None, sup.type_mismatch("String")
        if tag == _KIND_BOOLEAN:
            if type(raw) is bool:
                return raw, None
            return None, sup.type_mismatch("Boolean")
        if tag == _KIND_MAYBE:
            if raw is None:
                return sup.nothing, None
            inner = self.inner
            if inner is not None:
                v, err = inner.decode_value(sup, raw)
                if err is not None:
                    return None, err
                jt = sup.just_tag
                return ((jt, v) if jt is not None else sup.just(v)), None
            res = self.custom(raw)
            rt = sup.right_tag
            if rt is not None:
                if res[0] == rt:
                    jt = sup.just_tag
                    return ((jt, res[1]) if jt is not None else sup.just(res[1])), None
                lt = sup.left_tag
                return None, (res[1] if lt is not None and res[0] == lt else sup.left_of(res))
            if sup.is_right(res):
                return sup.mk_just(sup.right_value(res)), None
            return None, sup.left_of(res)
        if tag == _KIND_ARRAY:
            if type(raw) is not list:
                return None, sup.type_mismatch("Array")
            out = []
            append = out.append
            inner = self.inner
            if inner is not None:
                dec = inner.decode_value
                for i, item in enumerate(raw):
                    v, ferr = dec(sup, item)
                    if ferr is not None:
                        return None, sup.named("Array")(sup.at_index(i)(ferr))
                    append(v)
                return out, None
            custom = self.custom
            rt = sup.right_tag
            lt = sup.left_tag
            for i, item in enumerate(raw):
                res = custom(item)
                if rt is not None:
                    if res[0] == rt:
                        append(res[1])
                        continue
                    ferr = res[1] if lt is not None and res[0] == lt else sup.left_of(res)
                    return None, sup.named("Array")(sup.at_index(i)(ferr))
                if sup.is_right(res):
                    append(sup.right_value(res))
                else:
                    return None, sup.named("Array")(sup.at_index(i)(sup.left_of(res)))
            return out, None
        if tag == _KIND_RECORD:
            if type(raw) is dict:
                return self.plan.decode_obj(raw)
            return None, sup.type_mismatch("Object")
        return None, sup.type_mismatch("Unknown")


class _ArgonautRecordPlan:
    __slots__ = ("support", "fields")

    def __init__(self, support, fields):
        self.support = support
        self.fields = fields

    def decode_obj(self, obj):
        sup = self.support
        rec = {}
        for key, step, kind in self.fields:
            if kind is not None:
                if key not in obj:
                    if kind.tag == _KIND_MAYBE:
                        rec[key] = sup.nothing
                        continue
                    return None, sup.at_key(key)(sup.missing_value)
                val, ferr = kind.decode_value(sup, obj[key])
                if ferr is not None:
                    return None, sup.at_key(key)(ferr)
                rec[key] = val
            else:
                res = step(key)(obj)
                rt = sup.right_tag
                if rt is not None:
                    if res[0] == rt:
                        rec[key] = res[1]
                        continue
                    lt = sup.left_tag
                    return None, (res[1] if lt is not None and res[0] == lt else sup.left_of(res))
                if sup.is_right(res):
                    rec[key] = sup.right_value(res)
                else:
                    return None, sup.left_of(res)
        return rec, None

    def decode_direct(self, obj):
        if type(obj) is not dict:
            return self.support.mk_left(self.support.type_mismatch("Object"))
        rec, err = self.decode_obj(obj)
        if err is not None:
            return self.support.mk_left(err)
        return self.support.mk_right(rec)

    def __call__(self, obj):
        return lambda _proxy: self.decode_direct(obj)


class _ArgonautDecoder:
    __slots__ = ("kind", "support", "fallback")
    _pypurs_argonaut_decoder = True

    def __init__(self, kind, support, fallback):
        self.kind = kind
        self.support = support
        self.fallback = fallback

    def decode_top(self, j):
        val, err = self.kind.decode_value(self.support, j)
        if err is not None:
            return self.support.mk_left(err)
        return self.support.mk_right(val)

    def __call__(self, j):
        return self.decode_top(j)


class _ArgonautTagged:
    __slots__ = ("kind", "support", "impl")

    def __init__(self, kind, support, impl):
        self.kind = kind
        self.support = support
        self.impl = impl

    def __call__(self, x):
        return self.impl(x)


class _ArgonautObjDecoder:
    __slots__ = ("fallback", "right", "right_tag")

    def __init__(self, fallback, right):
        self.fallback = fallback
        self.right = right
        pr = right(0)
        self.right_tag = pr[0] if isinstance(pr, tuple) and len(pr) == 2 and pr[1] == 0 else None

    def __call__(self, j):
        if type(j) is dict:
            c = j.copy()
            rt = self.right_tag
            return (rt, c) if rt is not None else self.right(c)
        return self.fallback(j)


_support_cache = None


def _get_support(support):
    global _support_cache
    if _support_cache is None:
        _support_cache = _ArgonautSupport(support)
    return _support_cache


def _kind_of(decoder):
    if isinstance(decoder, (_ArgonautDecoder, _ArgonautTagged)):
        return decoder.kind, decoder.support
    if isinstance(decoder, _ArgonautRecordPlan):
        return _ArgonautKind(_KIND_RECORD, None, decoder), decoder.support
    return None


def recordNilImpl(left):
    return lambda support: lambda right: _ArgonautRecordPlan(_ArgonautSupport(support, left, right), ())


def recordConsImpl(reflect):
    def _c1(step):
        def _c2(tail):
            def _c3(fallback):
                def _c4(is_right):
                    def _c5(right_value):
                        def _c6(right):
                            def _c7(left):
                                def _c8(support):
                                    def _c9(nothing):
                                        def _c10(just):
                                            if not isinstance(tail, _ArgonautRecordPlan):
                                                return fallback
                                            key = reflect(None)
                                            info = _kind_of(step)
                                            kind = info[0] if info is not None else None
                                            sup = _ArgonautSupport(support, left, right, is_right, right_value, nothing, just)
                                            return _ArgonautRecordPlan(sup, ((key, step, kind),) + tail.fields)

                                        return _c10

                                    return _c9

                                return _c8

                            return _c7

                        return _c6

                    return _c5

                return _c4

            return _c3

        return _c2

    return _c1


def typedInt(support):
    return lambda decoder: _ArgonautDecoder(_ArgonautKind(_KIND_INT), _get_support(support), decoder)


def typedJson(support):
    return lambda decoder: _ArgonautDecoder(_ArgonautKind(_KIND_JSON), _get_support(support), decoder)


def typedNumber(support):
    return lambda decoder: _ArgonautDecoder(_ArgonautKind(_KIND_NUMBER), _get_support(support), decoder)


def typedString(support):
    return lambda decoder: _ArgonautDecoder(_ArgonautKind(_KIND_STRING), _get_support(support), decoder)


def typedBoolean(support):
    return lambda decoder: _ArgonautDecoder(_ArgonautKind(_KIND_BOOLEAN), _get_support(support), decoder)


def typedMaybe(support):
    def _s1(inner):
        def _s2(decoder):
            info = _kind_of(inner)
            kind = _ArgonautKind(_KIND_MAYBE, info[0]) if info is not None else _ArgonautKind(_KIND_MAYBE, None, None, inner)
            return _ArgonautDecoder(kind, _get_support(support), decoder)

        return _s2

    return _s1


def typedArray(support):
    def _s1(inner):
        def _s2(decoder):
            info = _kind_of(inner)
            kind = _ArgonautKind(_KIND_ARRAY, info[0]) if info is not None else _ArgonautKind(_KIND_ARRAY, None, None, inner)
            return _ArgonautDecoder(kind, _get_support(support), decoder)

        return _s2

    return _s1


def typedRecord(support):
    def _s1(row):
        def _s2(decoder):
            if not isinstance(row, _ArgonautRecordPlan):
                return decoder
            return _ArgonautDecoder(_ArgonautKind(_KIND_RECORD, None, row), _get_support(support), decoder)

        return _s2

    return _s1


def typedObject(inner):
    def _s1(decoder):
        def _s2(right):
            info = _kind_of(inner)
            if info is None or info[0].tag != _KIND_JSON:
                return decoder
            return _ArgonautObjDecoder(decoder, right)

        return _s2

    return _s1


def typedFieldId(inner):
    def _s1(impl):
        info = _kind_of(inner)
        return _ArgonautTagged(info[0], info[1], impl) if info is not None else impl

    return _s1


def typedFieldMaybe(inner):
    def _s1(impl):
        info = _kind_of(inner)
        return _ArgonautTagged(_ArgonautKind(_KIND_MAYBE, info[0]), info[1], impl) if info is not None else impl

    return _s1


def fieldStep(field):
    def _s1(step):
        info = _kind_of(field)
        return _ArgonautTagged(info[0], info[1], step) if info is not None else step

    return _s1


def decodeFieldFast(decoder):
    if isinstance(decoder, _ArgonautDecoder):
        return decoder.decode_top
    if isinstance(decoder, _ArgonautRecordPlan):
        return decoder.decode_direct
    return decoder


def _make_get_field(optional, nullable):
    def _g0(fallback):
        def _g1(decoder):
            if not isinstance(decoder, _ArgonautDecoder):
                return fallback(decoder)
            sup = decoder.support
            dec = decoder.kind.decode_value

            def _g2(obj):
                if type(obj) is not dict:
                    return fallback(decoder)(obj)

                def _g3(key):
                    if key not in obj:
                        if optional:
                            return sup.mk_right(sup.nothing)
                        return sup.mk_left(sup.at_key(key)(sup.missing_value))
                    raw = obj[key]
                    if nullable and raw is None:
                        return sup.mk_right(sup.nothing)
                    val, err = dec(sup, raw)
                    if err is not None:
                        return sup.mk_left(sup.at_key(key)(err))
                    return sup.mk_right(sup.mk_just(val) if optional else val)

                return _g3

            return _g2

        return _g1

    return _g0


getFieldImpl = _make_get_field(False, False)
getFieldOptionalImpl = _make_get_field(True, False)
getFieldOptionalNullableImpl = _make_get_field(True, True)


def borrowObject(decoder):
    if isinstance(decoder, _ArgonautObjDecoder):
        rt = decoder.right_tag
        if rt is not None:
            return lambda j: (rt, j) if type(j) is dict else decoder.fallback(j)
        return lambda j: decoder.right(j) if type(j) is dict else decoder.fallback(j)
    return decoder


schemaDecoderABI1 = 1
'''

DECODING_EXPECTED_SUCCESS = {
    "empty-arrays",
    "flat-record-arrays",
    "nested-records-and-variants",
    "null-and-missing-optionals",
    "unicode-escaping-and-numbers",
    "optional-fields-missing",
    "optional-fields-null",
}


def detect_python(preferred=None):
    candidates = []
    if preferred:
        candidates.append(preferred)
    env_py = os.environ.get("PYPURS_PYTHON")
    if env_py:
        candidates.append(env_py)
    candidates.extend(["python3.13", "python3.12", "python3"])
    for exe in candidates:
        found = shutil.which(exe)
        if found:
            return found
    return sys.executable


def pypurs_cmd():
    if os.environ.get("PYPURS_JS") != "1" and PYPURS_NATIVE.is_file() and os.access(PYPURS_NATIVE, os.X_OK):
        return [str(PYPURS_NATIVE)]
    return ["node", "--stack-size=4096", str(PYPURS_JS)]


def pypurs_packages():
    pkgs = {}
    for directory in sorted((HTDOCS / "pypurs").glob("pypurs-*")):
        cfg = directory / "spago.yaml"
        if not cfg.is_file():
            continue
        for line in cfg.read_text().splitlines():
            s = line.strip()
            if s.startswith("name:"):
                name = s.split(":", 1)[1].strip().strip('"').strip("'")
                if name and name != "starter":
                    pkgs[name] = directory
                break
    return pkgs


def prepare_codecs_copy(work):
    dest = work.parent / "local-argonaut-codecs"
    if dest.exists():
        shutil.rmtree(dest)
    shutil.copytree(GOPURS_CODECS / "src", dest / "src")
    raw = (GOPURS_CODECS / "spago.yaml").read_text()
    pkg_only = raw.split("\nworkspace:", 1)[0] + "\n"
    (dest / "spago.yaml").write_text(pkg_only)
    (dest / "src/Data/Argonaut/Decode/Parser.py").write_text(CODECS_PARSER_PY)
    (dest / "src/Data/Argonaut/Decode/Internal/Record.py").write_text(CODECS_RECORD_PY)
    return dest


def array_indexing_oracle(size, accesses, seed):
    source = [(i * 17 + seed * 31) % 251 + 1 for i in range(size)]
    start = seed % size
    return sum(source) * (accesses // size) + sum(
        source[(start + i) % size] for i in range(accesses % size)
    )


def build_array_indexing_pure(work, env):
    if work.exists():
        shutil.rmtree(work)
    (work / "src/Test/ArrayIndexing").mkdir(parents=True)
    shutil.copy2(
        ROOT / "src/core/Test/ArrayIndexing/ArrayIndexing.purs",
        work / "src/Test/ArrayIndexing/ArrayIndexing.purs",
    )
    (work / "src/ArrayIndexingMain.purs").write_text(
        """module ArrayIndexingMain (main) where
import Prelude (pure)
import Effect (Effect)
import Test.ArrayIndexing (BoxedArray, nativeReads, boxedReads)
main :: Effect
  { nativeReads :: Array Int -> Int -> Int -> Int -> Int
  , boxedReads :: BoxedArray -> Int -> Int -> Int -> Int
  }
main = pure { nativeReads, boxedReads }
"""
    )
    pkgs = pypurs_packages()
    config = (
        "package:\n"
        "  name: py-array-indexing-diagnostic\n"
        "  dependencies:\n"
        "    - arrays\n"
        "    - effect\n"
        "    - partial\n"
        "    - prelude\n"
        "    - unsafe-coerce\n"
        "workspace:\n"
        "  packageSet:\n"
        "    registry: 77.10.1\n"
        "  extraPackages:\n"
    )
    for name, path in sorted(pkgs.items()):
        config += f"    {name}:\n      path: {json.dumps(str(path))}\n"
    (work / "spago.yaml").write_text(config)
    cached_spago = ROOT / "run/bak/pypurs/.spago"
    if cached_spago.is_dir():
        shutil.copytree(cached_spago, work / ".spago", symlinks=False)
    subprocess.run(["spago", "fetch"], cwd=work, env=env, check=True)
    subprocess.run(
        pypurs_cmd() + ["--spago", "--main", "ArrayIndexingMain"],
        cwd=work,
        env=env,
        check=True,
    )
    shutil.copy2(ROOT / "bin/benchmark/array-indexing/driver.py", work / "driver.py")


def run_array_indexing(work, modes, accesses, batches, env, py_exe, processes=3, run_only=False):
    out = {}
    default_seeds = [5, 13, 29]
    seeds = (
        default_seeds + [47 + 2 * i for i in range(max(0, processes - len(default_seeds)))]
    )[:processes]
    if "pure" in modes:
        pure_dir = work / "ArrayIndexing-pure"
        if run_only:
            if not (pure_dir / "driver.py").is_file():
                raise FileNotFoundError(f"Missing frozen build: {pure_dir}")
        else:
            build_array_indexing_pure(pure_dir, env)
        proc_runs = []
        minima_boxed_16384 = []
        for seed in seeds:
            cmd = [py_exe, "-B", str(pure_dir / "driver.py"), str(accesses), str(batches), str(seed)]
            raw = subprocess.check_output(cmd, cwd=pure_dir, env=env, text=True)
            rows = [json.loads(line) for line in raw.splitlines() if line.strip()]
            assert len(rows) == 6
            for row in rows:
                assert row["checksum"] == array_indexing_oracle(row["size"], accesses, seed)
                assert len(row["ns_per_access"]) == batches
                if row["representation"] == "boxed" and row["size"] == 16384:
                    minima_boxed_16384.append(min(row["ns_per_access"]))
            proc_runs.append({"seed": seed, "rows": rows})
        ns = statistics.median(minima_boxed_16384)
        out["pypurs-pure"] = {
            "ns_per_access": ns,
            "boxed_16384_us": ns * accesses / 1000.0,
            "process_minima_ns": minima_boxed_16384,
            "process_runs": proc_runs,
        }
    for mode in ["ffi", "fficc"]:
        if mode not in modes:
            continue
        proc_runs = []
        minima_16384 = []
        for seed in seeds:
            cmd = [
                py_exe,
                "-B",
                str(ROOT / "bin/benchmark/array-indexing/driver_ffi.py"),
                mode,
                str(accesses),
                str(batches),
                str(seed),
            ]
            raw = subprocess.check_output(cmd, cwd=ROOT, env=env, text=True)
            rows = [json.loads(line) for line in raw.splitlines() if line.strip()]
            assert len(rows) == 3
            for row in rows:
                assert row["checksum"] == array_indexing_oracle(row["size"], accesses, seed)
                assert len(row["ns_per_access"]) == batches
                if row["size"] == 16384:
                    minima_16384.append(min(row["ns_per_access"]))
            proc_runs.append({"seed": seed, "rows": rows})
        ns = statistics.median(minima_16384)
        out["pypurs-" + mode] = {
            "ns_per_access": ns,
            "boxed_16384_us": ns * accesses / 1000.0,
            "process_minima_ns": minima_16384,
            "process_runs": proc_runs,
        }
    return out


def build_json_pure(work, suite, env):
    if work.exists():
        shutil.rmtree(work)
    (work / "src/Test" / suite).mkdir(parents=True)
    shutil.copy2(ROOT / f"src/core/Test/{suite}/{suite}.purs", work / f"src/Test/{suite}/{suite}.purs")
    shutil.copy2(ROOT / f"src/core/Test/{suite}/{suite}.py", work / f"src/Test/{suite}/{suite}.py")
    entry = f"Test.{suite}"
    if suite == "JsonTypedAst":
        (work / "src/JsonTypedAstEntry.purs").write_text(
            """module JsonTypedAstEntry (main) where
import Prelude
import Effect (Effect)
import PureScript.Backend.Optimizer.CoreFn.TypeTable (decodeTypeTablePS) as TT
import Test.JsonTypedAst (main) as Suite

keepTypeTable = TT.decodeTypeTablePS

main :: Effect Unit
main = Suite.main
"""
        )
        entry = "JsonTypedAstEntry"
    codecs = prepare_codecs_copy(work)
    deps = [
        "argonaut-core",
        "argonaut-codecs",
        "arrays",
        "effect",
        "either",
        "integers",
        "maybe",
        "ordered-collections",
        "partial",
        "prelude",
        "strings",
        "tuples",
    ]
    if suite == "JsonTypedAst":
        deps.append("backend-optimizer")
    pkgs = pypurs_packages()
    pkgs["argonaut-codecs"] = codecs
    if suite == "JsonTypedAst":
        pkgs["backend-optimizer"] = PBO_PYPURS
    config = "package:\n  name: py-json-diagnostic\n  dependencies:\n"
    for dep in sorted(deps):
        config += f"    - {dep}\n"
    config += "workspace:\n  packageSet:\n    registry: 77.10.1\n  extraPackages:\n"
    for name, path in sorted(pkgs.items()):
        config += f"    {name}:\n      path: {json.dumps(str(path))}\n"
    (work / "spago.yaml").write_text(config)
    cached_spago = ROOT / "run/bak/pypurs/.spago"
    if cached_spago.is_dir():
        shutil.copytree(cached_spago, work / ".spago", symlinks=False)
    subprocess.run(["spago", "fetch"], cwd=work, env=env, check=True)
    subprocess.run(
        pypurs_cmd() + ["--spago", "--main", entry],
        cwd=work,
        env=env,
        check=True,
    )
    return work / "output" / entry / "main.py"


def validate_json_result(suite, mode, res, oracle):
    assert res["modules"] == oracle["modules"], f"{suite}/{mode}: modules mismatch"
    assert res["json_fingerprints"] == oracle["json_fingerprints"], f"{suite}/{mode}: json_fingerprints mismatch"
    if suite == "JsonTypedAst":
        assert res["fingerprints"] == oracle["fingerprints"], f"{suite}/{mode}: fingerprints mismatch"
    else:
        assert res["names"] == oracle["names"] and res["timed_cases"] == oracle["timed_cases"]
        if mode == "pure":
            assert res["fingerprints"] == oracle["fingerprints"], f"{suite}/pure: fingerprints mismatch"
        else:
            for name, got, want in zip(res["names"], res["fingerprints"], oracle["fingerprints"]):
                if name in DECODING_EXPECTED_SUCCESS:
                    assert got == want, f"{suite}/{mode}: {name} mismatch"
                else:
                    assert got == "", f"{suite}/{mode}: {name} accepted malformed input"


def run_json_suite(work, suite, modes, processes, env, py_exe, run_only=False):
    if suite == "JsonDecoding":
        corpus_path = ROOT / "test/fixtures/json-decoding/corpus.json"
        oracle = json.loads((ROOT / "test/fixtures/json-decoding/expected.json").read_text())
        ffi_script = ROOT / "bin/benchmark/json-diagnostic/py_dec.py"
    else:
        work.mkdir(parents=True, exist_ok=True)
        corpus_path = work / "tast-corpus.json"
        if not (run_only and corpus_path.is_file()):
            corpus_path.write_bytes(
                gzip.decompress((ROOT / "test/fixtures/json-typed-ast/tast-corpus.json.gz").read_bytes())
            )
        oracle = json.loads((ROOT / "test/fixtures/json-typed-ast/expected.json").read_text())
        ffi_script = ROOT / "bin/benchmark/json-diagnostic/py_tast.py"

    run_env = dict(env, DIAG_CORPUS=str(corpus_path))
    out = {}
    if "pure" in modes:
        entry_name = "JsonTypedAstEntry" if suite == "JsonTypedAst" else f"Test.{suite}"
        pure_dir = work / f"{suite}-pure"
        if run_only:
            entry_py = pure_dir / "output" / entry_name / "main.py"
            if not entry_py.is_file():
                raise FileNotFoundError(f"Missing frozen build: {entry_py}")
        else:
            entry_py = build_json_pure(pure_dir, suite, env)
        runs = []
        for _ in range(processes):
            raw = subprocess.check_output(
                [py_exe, "-B", str(entry_py)],
                cwd=pure_dir,
                env=run_env,
                text=True,
            )
            res = json.loads(raw)
            validate_json_result(suite, "pure", res, oracle)
            runs.append(res)
        out["pypurs-pure"] = {
            "parse_us": statistics.median(r["phases"]["parse"]["time_us"] for r in runs),
            "decode_us": statistics.median(r["phases"]["decode"]["time_us"] for r in runs),
            "combined_us": statistics.median(r["phases"]["combined"]["time_us"] for r in runs),
            "process_runs": runs,
        }
    for mode in ["ffi", "fficc"]:
        if mode not in modes:
            continue
        runs = []
        for _ in range(processes):
            raw = subprocess.check_output(
                [py_exe, "-B", str(ffi_script), mode],
                cwd=ROOT,
                env=run_env,
                text=True,
            )
            res = json.loads(raw)
            validate_json_result(suite, mode, res, oracle)
            runs.append(res)
        out["pypurs-" + mode] = {
            "parse_us": statistics.median(r["phases"]["parse"]["time_us"] for r in runs),
            "decode_us": statistics.median(r["phases"]["decode"]["time_us"] for r in runs),
            "combined_us": statistics.median(r["phases"]["combined"]["time_us"] for r in runs),
            "process_runs": runs,
        }
    return out


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--suite", choices=["ArrayIndexing", "JsonDecoding", "JsonTypedAst", "all"], default="all")
    parser.add_argument("--mode", choices=["pure", "ffi", "fficc", "all"], default="all")
    parser.add_argument("--processes", type=int, default=3)
    parser.add_argument("--accesses", type=int, default=1 << 23)
    parser.add_argument("--batches", type=int, default=10)
    parser.add_argument("--python", help="Python interpreter override")
    parser.add_argument("--work", type=Path, default=ROOT / "run/bak/pypurs/diagnostics-work")
    parser.add_argument("--output", type=Path)
    parser.add_argument("--run-only", action="store_true")
    args = parser.parse_args()

    suites = ["ArrayIndexing", "JsonDecoding", "JsonTypedAst"] if args.suite == "all" else [args.suite]
    modes = ["pure", "ffi", "fficc"] if args.mode == "all" else [args.mode]
    py_exe = detect_python(args.python)
    env = dict(os.environ)
    spago_paths = [
        str(p)
        for p in (HTDOCS / "pypurs/pypurs/node_modules/.bin", ROOT / "run/bak/js/node_modules/.bin")
        if p.is_dir()
    ]
    if spago_paths:
        env["PATH"] = env.get("PATH", "") + os.pathsep + os.pathsep.join(spago_paths)

    work = args.work.resolve()
    work.mkdir(parents=True, exist_ok=True)
    results = {}
    for suite in suites:
        print(f"=== {suite} ({','.join(modes)}, processes={args.processes}) ===", flush=True)
        if suite == "ArrayIndexing":
            res = run_array_indexing(work, modes, args.accesses, args.batches, env, py_exe, args.processes, args.run_only)
            for k, v in res.items():
                print(f"  {k}: {v['boxed_16384_us']:.2f} us ({v['ns_per_access']:.2f} ns/access)", flush=True)
        else:
            res = run_json_suite(work, suite, modes, args.processes, env, py_exe, args.run_only)
            for k, v in res.items():
                print(
                    f"  {k}: parse={v['parse_us']:.2f} us decode={v['decode_us']:.2f} us combined={v['combined_us']:.2f} us",
                    flush=True,
                )
        results[suite] = res

    if args.output:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(json.dumps(results, indent=2) + "\n")
        print(f"Wrote {args.output}", flush=True)


if __name__ == "__main__":
    main()
