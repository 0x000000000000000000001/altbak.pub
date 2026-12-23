/*
 * Idiomatic C11 reference implementation (-O3) for mtl/tagless-appm-2000.
 *
 * Timing protocol matches src/common/Bench.purs and bin/benchmark/c-reference/optics.c.
 */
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

typedef struct {
    int32_t mul;
    int32_t bias;
    int32_t limit;
} Config;

typedef struct {
    int32_t balance;
    int32_t fee_acc;
    int32_t tx_count;
    int32_t streak;
} AccountState;

static int32_t bench_mtl_tagless(void) {
    int32_t n = opaque_i32(2000);
    Config cfg = { opaque_i32(17), opaque_i32(31), opaque_i32(650) };
    AccountState st = { opaque_i32(100), opaque_i32(0), opaque_i32(0), opaque_i32(1) };

    for (int32_t i = 0; i < n; i++) {
        int32_t amount = ps_mod((int64_t)i * cfg.mul + cfg.bias + (int64_t)st.tx_count * 7, 1009);
        int32_t fee = ps_mod((int64_t)amount + (int64_t)st.streak * 3, 41);
        if (amount > cfg.limit && (i % 5 == 0)) {
            int32_t code = ps_mod(amount - cfg.limit, 251);
            st.fee_acc = ps_mod((int64_t)st.fee_acc + code + 1, 1000003);
            st.streak = 0;
        } else {
            st.balance = ps_mod((int64_t)st.balance + amount, 1000003);
            st.fee_acc = ps_mod((int64_t)st.fee_acc + fee, 1000003);
            st.tx_count += 1;
            if (i % 3 == 0) {
                int32_t bonus = ps_mod((int64_t)st.streak * cfg.mul + fee + cfg.bias, 97);
                st.balance = ps_mod((int64_t)st.balance + bonus, 1000003);
                st.streak += 1;
            }
        }
    }
    return ps_mod((int64_t)st.balance + (int64_t)st.fee_acc * 3 + (int64_t)st.tx_count * 7 + (int64_t)st.streak * 13, 1000003);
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
    int32_t expected = bench_mtl_tagless();
    bench_mtl_tagless();
    bench_mtl_tagless();

    int iters = 1;
    double target = 10000.0;
    while (iters < 16777216) {
        double elapsed = measure_batch(iters, expected, bench_mtl_tagless);
        if (elapsed >= target) break;
        iters *= 2;
        target *= 0.5;
    }
    double best = 1e18;
    for (int k = 0; k < 10; k++) {
        double d = measure_batch(iters, expected, bench_mtl_tagless);
        if (d < best) best = d;
    }
    printf("{\n  \"mtl/tagless-appm-2000\": {\"oracle\": %d, \"us\": %.6f, \"iters\": %d}\n}\n",
           expected, best, iters);
    return 0;
}
