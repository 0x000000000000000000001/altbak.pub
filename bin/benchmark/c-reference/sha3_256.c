/*
 * Idiomatic portable scalar C11 reference implementation (-O3) for crypto/sha3-256.
 * Standard uint64_t Keccak-f[1600] (no FEAT_SHA3 asm, no OpenSSL).
 *
 * Timing protocol matches src/common/Bench.purs and bin/benchmark/c-reference/foldstream.c.
 */
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

static volatile int32_t g_opaque_sink = 0;

static inline const uint8_t *opaque_ptr(const uint8_t *p) {
    const uint8_t *volatile v = p;
    return v;
}

static inline double now_us(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (double)ts.tv_sec * 1e6 + (double)ts.tv_nsec * 1e-3;
}

static inline uint64_t rotl64(uint64_t x, unsigned n) {
    return (x << n) | (x >> (64u - n));
}

static const uint64_t KECCAK_RC[24] = {
    0x0000000000000001ULL, 0x0000000000008082ULL, 0x800000000000808aULL,
    0x8000000080008000ULL, 0x000000000000808bULL, 0x0000000080000001ULL,
    0x8000000080008081ULL, 0x8000000000008009ULL, 0x000000000000008aULL,
    0x0000000000000088ULL, 0x0000000080008009ULL, 0x000000008000000aULL,
    0x000000008000808bULL, 0x800000000000008bULL, 0x8000000000008089ULL,
    0x8000000000008003ULL, 0x8000000000008002ULL, 0x8000000000000080ULL,
    0x000000000000800aULL, 0x800000008000000aULL, 0x8000000080008081ULL,
    0x8000000000008080ULL, 0x0000000080000001ULL, 0x8000000080008008ULL,
};

static const unsigned ROT_OFFSETS[25] = {
     0,  1, 62, 28, 27,
    36, 44,  6, 55, 20,
     3, 10, 43, 25, 39,
    41, 45, 15, 21,  8,
    18,  2, 61, 56, 14,
};

static const unsigned PI_LANES[25] = {
     0, 10, 20,  5, 15,
    16,  1, 11, 21,  6,
     7, 17,  2, 12, 22,
    23,  8, 18,  3, 13,
    14, 24,  9, 19,  4,
};

static void keccak_f1600(uint64_t st[25]) {
    uint64_t b[25];
    uint64_t c[5];
    uint64_t d[5];

    for (int r = 0; r < 24; r++) {
        for (int x = 0; x < 5; x++) {
            c[x] = st[x] ^ st[x + 5] ^ st[x + 10] ^ st[x + 15] ^ st[x + 20];
        }
        for (int x = 0; x < 5; x++) {
            d[x] = c[(x + 4) % 5] ^ rotl64(c[(x + 1) % 5], 1);
        }
        for (int i = 0; i < 25; i++) {
            uint64_t t = st[i] ^ d[i % 5];
            unsigned rot = ROT_OFFSETS[i];
            b[PI_LANES[i]] = rot ? rotl64(t, rot) : t;
        }
        for (int y = 0; y < 25; y += 5) {
            uint64_t b0 = b[y], b1 = b[y + 1], b2 = b[y + 2], b3 = b[y + 3], b4 = b[y + 4];
            st[y + 0] = b0 ^ ((~b1) & b2);
            st[y + 1] = b1 ^ ((~b2) & b3);
            st[y + 2] = b2 ^ ((~b3) & b4);
            st[y + 3] = b3 ^ ((~b4) & b0);
            st[y + 4] = b4 ^ ((~b0) & b1);
        }
        st[0] ^= KECCAK_RC[r];
    }
}

static inline uint64_t load_le64(const uint8_t *p) {
    return ((uint64_t)p[0])
         | ((uint64_t)p[1] << 8)
         | ((uint64_t)p[2] << 16)
         | ((uint64_t)p[3] << 24)
         | ((uint64_t)p[4] << 32)
         | ((uint64_t)p[5] << 40)
         | ((uint64_t)p[6] << 48)
         | ((uint64_t)p[7] << 56);
}

static uint8_t g_input[8192];

static int32_t bench_sha3_256(void) {
    const uint8_t *msg = opaque_ptr(g_input);
    const size_t len = sizeof(g_input);
    const size_t rate = 136;

    uint64_t st[25];
    memset(st, 0, sizeof(st));

    size_t off = 0;
    while (off + rate <= len) {
        for (size_t i = 0; i < 17; i++) {
            st[i] ^= load_le64(msg + off + i * 8);
        }
        keccak_f1600(st);
        off += rate;
    }

    uint8_t block[136];
    memset(block, 0, sizeof(block));
    size_t rem = len - off;
    if (rem > 0) {
        memcpy(block, msg + off, rem);
    }
    block[rem] = 0x06;
    block[rate - 1] |= 0x80;
    for (size_t i = 0; i < 17; i++) {
        st[i] ^= load_le64(block + i * 8);
    }
    keccak_f1600(st);

    uint8_t out[32];
    for (size_t i = 0; i < 4; i++) {
        uint64_t lane = st[i];
        for (size_t b = 0; b < 8; b++) {
            out[i * 8 + b] = (uint8_t)((lane >> (b * 8)) & 0xFFu);
        }
    }
    uint32_t w0 = ((uint32_t)out[0])
                | ((uint32_t)out[1] << 8)
                | ((uint32_t)out[2] << 16)
                | ((uint32_t)out[3] << 24);
    return (int32_t)w0;
}

static double measure_batch(int iters, int32_t expected, int32_t (*fn)(void)) {
    double t0 = now_us();
    int32_t sink = 0;
    for (int i = 0; i < iters; i++) {
        int32_t v = fn();
        if (v != expected) {
            fprintf(stderr, "Oracle mismatch: got %d expected %d\n", v, expected);
            abort();
        }
        sink ^= v;
    }
    double t1 = now_us();
    g_opaque_sink ^= sink;
    return (t1 - t0) / (double)iters;
}

int main(void) {
    for (size_t i = 0; i < sizeof(g_input); i++) {
        g_input[i] = (uint8_t)((i * 31u + 17u) & 0xFFu);
    }

    int32_t expected = bench_sha3_256();
    if (expected != -1577802728) {
        fprintf(stderr, "NIST SHA3-256 mismatch: got %d expected -1577802728\n", expected);
        return 1;
    }
    bench_sha3_256();
    bench_sha3_256();

    int iters = 1;
    double target = 10000.0;
    while (iters < 16777216) {
        double elapsed = measure_batch(iters, expected, bench_sha3_256);
        if (elapsed >= target) break;
        iters *= 2;
        target *= 0.5;
    }
    double best = 1e18;
    for (int k = 0; k < 10; k++) {
        double d = measure_batch(iters, expected, bench_sha3_256);
        if (d < best) best = d;
    }
    printf("{\n  \"crypto/sha3-256\": {\"oracle\": %d, \"us\": %.6f, \"iters\": %d}\n}\n",
           expected, best, iters);
    return 0;
}

