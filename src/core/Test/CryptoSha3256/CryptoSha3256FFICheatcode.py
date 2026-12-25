# Imperative native Python SHA3-256 (NIST FIPS 202); preparation is outside the timed action.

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


def _keccak_f1600_inplace(s: list[int]) -> None:
    mask = _MASK64
    for rc in _RC:
        c0 = s[0] ^ s[5] ^ s[10] ^ s[15] ^ s[20]
        c1 = s[1] ^ s[6] ^ s[11] ^ s[16] ^ s[21]
        c2 = s[2] ^ s[7] ^ s[12] ^ s[17] ^ s[22]
        c3 = s[3] ^ s[8] ^ s[13] ^ s[18] ^ s[23]
        c4 = s[4] ^ s[9] ^ s[14] ^ s[19] ^ s[24]

        d0 = c4 ^ (((c1 << 1) | (c1 >> 63)) & mask)
        d1 = c0 ^ (((c2 << 1) | (c2 >> 63)) & mask)
        d2 = c1 ^ (((c3 << 1) | (c3 >> 63)) & mask)
        d3 = c2 ^ (((c4 << 1) | (c4 >> 63)) & mask)
        d4 = c3 ^ (((c0 << 1) | (c0 >> 63)) & mask)

        t00 = s[0] ^ d0;  t10 = s[1] ^ d1;  t20 = s[2] ^ d2;  t30 = s[3] ^ d3;  t40 = s[4] ^ d4
        t01 = s[5] ^ d0;  t11 = s[6] ^ d1;  t21 = s[7] ^ d2;  t31 = s[8] ^ d3;  t41 = s[9] ^ d4
        t02 = s[10] ^ d0; t12 = s[11] ^ d1; t22 = s[12] ^ d2; t32 = s[13] ^ d3; t42 = s[14] ^ d4
        t03 = s[15] ^ d0; t13 = s[16] ^ d1; t23 = s[17] ^ d2; t33 = s[18] ^ d3; t43 = s[19] ^ d4
        t04 = s[20] ^ d0; t14 = s[21] ^ d1; t24 = s[22] ^ d2; t34 = s[23] ^ d3; t44 = s[24] ^ d4

        b00 = t00
        b10 = ((t11 << 44) | (t11 >> 20)) & mask
        b20 = ((t22 << 43) | (t22 >> 21)) & mask
        b30 = ((t33 << 21) | (t33 >> 43)) & mask
        b40 = ((t44 << 14) | (t44 >> 50)) & mask

        b01 = ((t30 << 28) | (t30 >> 36)) & mask
        b11 = ((t41 << 20) | (t41 >> 44)) & mask
        b21 = ((t02 << 3) | (t02 >> 61)) & mask
        b31 = ((t13 << 45) | (t13 >> 19)) & mask
        b41 = ((t24 << 61) | (t24 >> 3)) & mask

        b02 = ((t10 << 1) | (t10 >> 63)) & mask
        b12 = ((t21 << 6) | (t21 >> 58)) & mask
        b22 = ((t32 << 25) | (t32 >> 39)) & mask
        b32 = ((t43 << 8) | (t43 >> 56)) & mask
        b42 = ((t04 << 18) | (t04 >> 46)) & mask

        b03 = ((t40 << 27) | (t40 >> 37)) & mask
        b13 = ((t01 << 36) | (t01 >> 28)) & mask
        b23 = ((t12 << 10) | (t12 >> 54)) & mask
        b33 = ((t23 << 15) | (t23 >> 49)) & mask
        b43 = ((t34 << 56) | (t34 >> 8)) & mask

        b04 = ((t20 << 62) | (t20 >> 2)) & mask
        b14 = ((t31 << 55) | (t31 >> 9)) & mask
        b24 = ((t42 << 39) | (t42 >> 25)) & mask
        b34 = ((t03 << 41) | (t03 >> 23)) & mask
        b44 = ((t14 << 2) | (t14 >> 62)) & mask

        s[0] = (b00 ^ ((~b10) & b20 & mask)) ^ rc
        s[1] = b10 ^ ((~b20) & b30 & mask)
        s[2] = b20 ^ ((~b30) & b40 & mask)
        s[3] = b30 ^ ((~b40) & b00 & mask)
        s[4] = b40 ^ ((~b00) & b10 & mask)

        s[5] = b01 ^ ((~b11) & b21 & mask)
        s[6] = b11 ^ ((~b21) & b31 & mask)
        s[7] = b21 ^ ((~b31) & b41 & mask)
        s[8] = b31 ^ ((~b41) & b01 & mask)
        s[9] = b41 ^ ((~b01) & b11 & mask)

        s[10] = b02 ^ ((~b12) & b22 & mask)
        s[11] = b12 ^ ((~b22) & b32 & mask)
        s[12] = b22 ^ ((~b32) & b42 & mask)
        s[13] = b32 ^ ((~b42) & b02 & mask)
        s[14] = b42 ^ ((~b02) & b12 & mask)

        s[15] = b03 ^ ((~b13) & b23 & mask)
        s[16] = b13 ^ ((~b23) & b33 & mask)
        s[17] = b23 ^ ((~b33) & b43 & mask)
        s[18] = b33 ^ ((~b43) & b03 & mask)
        s[19] = b43 ^ ((~b03) & b13 & mask)

        s[20] = b04 ^ ((~b14) & b24 & mask)
        s[21] = b14 ^ ((~b24) & b34 & mask)
        s[22] = b24 ^ ((~b34) & b44 & mask)
        s[23] = b34 ^ ((~b44) & b04 & mask)
        s[24] = b44 ^ ((~b04) & b14 & mask)


def makeAction(size: int) -> Callable[[int], int]:
    fixture = bytes(((i * 31 + 17) & 0xFF) for i in range(size))

    def _run(count: int) -> int:
        msg = fixture if count == len(fixture) else fixture[:count]
        s = [0] * 25
        n = len(msg)
        off = 0
        from_bytes = int.from_bytes
        while off + 136 <= n:
            for i in range(17):
                p = off + i * 8
                s[i] ^= from_bytes(msg[p : p + 8], "little")
            _keccak_f1600_inplace(s)
            off += 136
        rem = msg[off:]
        pad_len = 136 - len(rem)
        if pad_len == 1:
            final_block = rem + b"\x86"
        else:
            final_block = rem + b"\x06" + (b"\x00" * (pad_len - 2)) + b"\x80"
        for i in range(17):
            p = i * 8
            s[i] ^= from_bytes(final_block[p : p + 8], "little")
        _keccak_f1600_inplace(s)
        w0 = s[0] & 0xFFFFFFFF
        return w0 - 0x100000000 if w0 >= 0x80000000 else w0

    return _run
