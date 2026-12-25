# FP-style native Python SHA3-256 (NIST FIPS 202); preparation is outside the timed action.

from functools import reduce
from typing import Callable

_MASK64 = 0xFFFFFFFFFFFFFFFF

_RC = (
    0x0000000000000001, 0x0000000000008082, 0x800000000000808A, 0x8000000080008000,
    0x000000000000808B, 0x0000000080000001, 0x8000000080008081, 0x8000000000008009,
    0x000000000000008A, 0x0000000000000088, 0x0000000080008009, 0x000000008000000A,
    0x000000008000808B, 0x800000000000008B, 0x8000000000008089, 0x8000000000008003,
    0x8000000000008002, 0x8000000000000080, 0x000000000000800A, 0x800000008000000A,
    0x8000000080008081, 0x8000000000008080, 0x0000000080000001, 0x8000000080008008,
)

_ROT = (
    0, 1, 62, 28, 27,
    36, 44, 6, 55, 20,
    3, 10, 43, 25, 39,
    41, 45, 15, 21, 8,
    18, 2, 61, 56, 14,
)

_PI_SRC = tuple(x * 5 + ((x + 3 * y) % 5) for y in range(5) for x in range(5))
_ZERO_STATE = (0,) * 25


def _rotl64(x: int, n: int) -> int:
    return x if n == 0 else (((x << n) | (x >> (64 - n))) & _MASK64)


def _keccak_round(s: tuple[int, ...], rc: int) -> tuple[int, ...]:
    c0 = s[0] ^ s[5] ^ s[10] ^ s[15] ^ s[20]
    c1 = s[1] ^ s[6] ^ s[11] ^ s[16] ^ s[21]
    c2 = s[2] ^ s[7] ^ s[12] ^ s[17] ^ s[22]
    c3 = s[3] ^ s[8] ^ s[13] ^ s[18] ^ s[23]
    c4 = s[4] ^ s[9] ^ s[14] ^ s[19] ^ s[24]
    d = (
        c4 ^ _rotl64(c1, 1),
        c0 ^ _rotl64(c2, 1),
        c1 ^ _rotl64(c3, 1),
        c2 ^ _rotl64(c4, 1),
        c3 ^ _rotl64(c0, 1),
    )
    t = tuple(s[i] ^ d[i % 5] for i in range(25))
    b = tuple(_rotl64(t[_PI_SRC[i]], _ROT[_PI_SRC[i]]) for i in range(25))
    a = tuple(
        b[y5 + x] ^ ((~b[y5 + (x + 1) % 5]) & b[y5 + (x + 2) % 5] & _MASK64)
        for y5 in (0, 5, 10, 15, 20)
        for x in range(5)
    )
    return (a[0] ^ rc,) + a[1:]


def _keccak_f1600(s: tuple[int, ...]) -> tuple[int, ...]:
    return reduce(_keccak_round, _RC, s)


def _absorb_block(s: tuple[int, ...], block: bytes) -> tuple[int, ...]:
    mixed = tuple(
        s[i] ^ int.from_bytes(block[i * 8 : i * 8 + 8], "little")
        if i < 17
        else s[i]
        for i in range(25)
    )
    return _keccak_f1600(mixed)


def makeAction(size: int) -> Callable[[int], int]:
    fixture = bytes(((i * 31 + 17) & 0xFF) for i in range(size))

    def _run(count: int) -> int:
        msg = fixture if count == len(fixture) else fixture[:count]
        n = len(msg)
        full_end = (n // 136) * 136
        blocks = [msg[off : off + 136] for off in range(0, full_end, 136)]
        rem = msg[full_end:]
        pad_len = 136 - len(rem)
        final_block = (
            rem + b"\x86"
            if pad_len == 1
            else rem + b"\x06" + (b"\x00" * (pad_len - 2)) + b"\x80"
        )
        blocks.append(final_block)
        fin = reduce(_absorb_block, blocks, _ZERO_STATE)
        w0 = fin[0] & 0xFFFFFFFF
        return w0 - 0x100000000 if w0 >= 0x80000000 else w0

    return _run
