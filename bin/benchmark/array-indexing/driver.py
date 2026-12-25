#!/usr/bin/env python3
"""Timing/input harness only: both indexed-read loops come from ArrayIndexing.purs."""
import json
from pathlib import Path
import sys
import time

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parent / "output"))

from _ps import m_Test__ArrayIndexing as mod  # type: ignore

accesses = int(sys.argv[1]) if len(sys.argv) > 1 else (1 << 23)
batches = int(sys.argv[2]) if len(sys.argv) > 2 else 10
seed = int(sys.argv[3]) if len(sys.argv) > 3 else 5

if accesses < 16384 or accesses > (1 << 23) or batches < 3 or seed < 0 or seed > 1000:
    print("invalid accesses, batches or seed", file=sys.stderr)
    sys.exit(1)

native_fn = getattr(mod, "nativeReads_u", None)
if native_fn is None:
    native_fn = lambda s, sz, cnt, st: mod.nativeReads(s)(sz)(cnt)(st)

boxed_fn = getattr(mod, "boxedReads_u", None)
if boxed_fn is None:
    boxed_fn = lambda s, sz, cnt, st: mod.boxedReads(s)(sz)(cnt)(st)

sink = 0
for size in (16, 1024, 16384):
    source = [((i * 17 + seed * 31) % 251) + 1 for i in range(size)]
    sum_all = sum(source)
    start = seed % size
    rem = accesses % size
    rem_sum = sum(source[(start + i) % size] for i in range(rem))
    expected = sum_all * (accesses // size) + rem_sum

    for representation, kernel in (("native", native_fn), ("boxed", boxed_fn)):
        for _ in range(3):
            sink = kernel(source, size, accesses, start)
            if sink != expected:
                raise RuntimeError(
                    f"warm-up checksum mismatch: got {sink}, expected {expected}"
                )
        nanoseconds = []
        for _ in range(batches):
            t0 = time.perf_counter_ns()
            sink = kernel(source, size, accesses, start)
            elapsed = time.perf_counter_ns() - t0
            if sink != expected or elapsed <= 0:
                raise RuntimeError(
                    f"invalid measured result: got {sink}, expected {expected}"
                )
            nanoseconds.append(elapsed / accesses)
        print(
            json.dumps(
                {
                    "runtime": "python",
                    "representation": representation,
                    "size": size,
                    "accesses": accesses,
                    "seed": seed,
                    "checksum": sink,
                    "warmups": 3,
                    "ns_per_access": nanoseconds,
                    "bytes_per_access": None,
                }
            )
        )
