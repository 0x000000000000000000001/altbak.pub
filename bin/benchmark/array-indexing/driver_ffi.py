#!/usr/bin/env python3
"""FP-style and imperative Python FFI kernels for Array Indexing diagnostic."""
import json
import sys
import time

sys.dont_write_bytecode = True

mode = sys.argv[1] if len(sys.argv) > 1 else "ffi"
accesses = int(sys.argv[2]) if len(sys.argv) > 2 else (1 << 23)
batches = int(sys.argv[3]) if len(sys.argv) > 3 else 10
seed = int(sys.argv[4]) if len(sys.argv) > 4 else 5

if mode not in ("ffi", "fficc") or accesses < 16384 or accesses > (1 << 23) or batches < 3 or seed < 0 or seed > 1000:
    print("invalid mode, accesses, batches or seed", file=sys.stderr)
    sys.exit(1)


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def boxed_reads_ffi(source: list[int], size: int, count: int, start: int) -> int:
    # FP-style Python FFI: curried functional access/step helpers + TCO loop
    unsafe_index = lambda arr: lambda i: arr[i]
    next_index = lambda sz: lambda i: 0 if i + 1 == sz else i + 1
    add_int = lambda a: lambda b: ((a + b + 0x80000000) & 0xFFFFFFFF) - 0x80000000
    read = unsafe_index(source)
    adv = next_index(size)
    rem = count
    idx = start
    acc = 0
    while rem != 0:
        acc = add_int(acc)(read(idx))
        idx = adv(idx)
        rem = add_int(rem)(-1)
    return acc


def boxed_reads_fficc(source: list[int], size: int, count: int, start: int) -> int:
    # Imperative Python FFI: direct tight loop over the list
    acc = 0
    idx = start
    rem = count
    while rem > 0:
        acc += source[idx]
        idx += 1
        if idx == size:
            idx = 0
        rem -= 1
    return _i32(acc)


kernel = boxed_reads_ffi if mode == "ffi" else boxed_reads_fficc
sink = 0
for size in (16, 1024, 16384):
    source = [((i * 17 + seed * 31) % 251) + 1 for i in range(size)]
    sum_all = sum(source)
    start = seed % size
    rem = accesses % size
    rem_sum = sum(source[(start + i) % size] for i in range(rem))
    expected = sum_all * (accesses // size) + rem_sum

    for _ in range(3):
        sink = kernel(source, size, accesses, start)
        if sink != expected:
            raise RuntimeError(
                f"warmup checksum mismatch: got {sink}, expected {expected}"
            )
    ns = []
    for _ in range(batches):
        t0 = time.perf_counter_ns()
        sink = kernel(source, size, accesses, start)
        dt = time.perf_counter_ns() - t0
        if sink != expected or dt <= 0:
            raise RuntimeError(
                f"checksum mismatch: got {sink}, expected {expected}"
            )
        ns.append(dt / accesses)
    print(
        json.dumps(
            {
                "mode": mode,
                "size": size,
                "accesses": accesses,
                "seed": seed,
                "ns_per_access": ns,
                "checksum": sink,
            }
        )
    )
