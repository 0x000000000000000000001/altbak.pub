/*
 * Idiomatic C11 reference implementation (-O3) for fold/existential-stream-2000.
 *
 * Timing protocol matches src/common/Bench.purs and bin/benchmark/c-reference/optics.c.
 */
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <time.h>

static volatile int32_t g_opaque_sink = 0;

static inline int32_t opaque_i32(int32_t x) {
    volatile int32_t v = x;
    return v;
}

static inline int32_t ps_mod(int64_t a, int32_t b) {
    int64_t r = a % b;
    if (r < 0) r += b;
    return (int32_t)r;
}

static inline double now_us(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (double)ts.tv_sec * 1e6 + (double)ts.tv_nsec * 1e-3;
}

static int32_t bench_fold_stream(void) {
    int32_t rounds = opaque_i32(40);
    int32_t len = opaque_i32(2000);
    int32_t acc = 0;

    for (int32_t r = 0; r < rounds; r++) {
        int32_t sum = 0;
        int32_t count = 0;
        int32_t w_idx = 0;
        int32_t w_acc = 0;
        bool empty = true;
        int32_t lo = 0;
        int32_t hi = 0;

        for (int32_t k = 0; k < len; k++) {
            int32_t v = ps_mod((int64_t)k * 13 + acc + 7, 1009);
            if (v % 3 == 0) continue;
            if (v % 7 == 0) continue;
            int32_t a = ps_mod((int64_t)v * 5 + 11, 10007);
            sum = ps_mod((int64_t)sum + a, 1000003);
            count += 1;
            w_acc = ps_mod((int64_t)w_acc + (int64_t)a * ((w_idx % 17) + 1), 1000003);
            w_idx += 1;
            if (empty) {
                empty = false;
                lo = a;
                hi = a;
            } else {
                if (a < lo) lo = a;
                if (a > hi) hi = a;
            }
        }
        int32_t res = ps_mod((int64_t)sum + (int64_t)count * 17 + (int64_t)w_acc * 3 + (hi - lo), 1000003);
        acc = ps_mod((int64_t)acc + res, 1000003);
    }
    return acc;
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
    int32_t expected = bench_fold_stream();
    bench_fold_stream();
    bench_fold_stream();

    int iters = 1;
    double target = 10000.0;
    while (iters < 16777216) {
        double elapsed = measure_batch(iters, expected, bench_fold_stream);
        if (elapsed >= target) break;
        iters *= 2;
        target *= 0.5;
    }
    double best = 1e18;
    for (int k = 0; k < 10; k++) {
        double d = measure_batch(iters, expected, bench_fold_stream);
        if (d < best) best = d;
    }
    printf("{\n  \"fold/existential-stream-2000\": {\"oracle\": %d, \"us\": %.6f, \"iters\": %d}\n}\n",
           expected, best, iters);
    return 0;
}
