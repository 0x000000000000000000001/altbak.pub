/*
 * Idiomatic single-core C11 reference (-O3) for the 3-tier scaling benchmarks.
 * Exact bit-for-bit counterpart of Scaling3Tier.purs using the same Bench.purs
 * timing protocol (opaque barriers, 3 warm-ups, 10 ms batch calibration, best of 10).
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

static inline const int32_t *opaque_ptr(const int32_t *p) {
    const int32_t *volatile v = p;
    return v;
}

static inline double now_us(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (double)ts.tv_sec * 1e6 + (double)ts.tv_nsec * 1e-3;
}

static inline int32_t bitmix64(int32_t x0) {
    uint32_t x = (uint32_t)x0;
    for (int32_t i = 0; i < 64; i++) {
        uint32_t x1 = x ^ (x >> 16);
        uint32_t x2 = (x1 + (x1 << 3)) + 1664525u;
        uint32_t x3 = x2 ^ (x2 >> 13);
        x = (x3 + (x3 << 5)) + (uint32_t)i;
    }
    return (int32_t)x;
}

static inline int32_t mul_q16(int32_t a, int32_t b) {
    int32_t ah = a >> 8;
    int32_t al = a & 255;
    int32_t bh = b >> 8;
    int32_t bl = b & 255;
    return (ah * bh) + (((ah * bl) + (al * bh)) >> 8) + ((al * bl) >> 16);
}

static inline int32_t mandelbrot_q16_pixel(int32_t side, int32_t idx) {
    int32_t px = idx % side;
    int32_t py = idx / side;
    int32_t cr = ((px * 196608) / side) - 131072;
    int32_t ci = ((py * 196608) / side) - 98304;
    int32_t zr = 0;
    int32_t zi = 0;
    for (int32_t iter = 0; iter < 256; iter++) {
        int32_t zr2 = mul_q16(zr, zr);
        int32_t zi2 = mul_q16(zi, zi);
        if (zr2 + zi2 > 262144) {
            return iter;
        }
        int32_t zri = mul_q16(zr, zi);
        zr = (zr2 - zi2) + cr;
        zi = (zri + zri) + ci;
    }
    return 256;
}

static inline int32_t pcg32_mc_100(int32_t seed0) {
    uint32_t st = (uint32_t)seed0 + 1013904223u;
    int32_t hits = 0;
    for (int32_t step = 0; step < 100; step++) {
        st = st * 1664525u + 1013904223u;
        uint32_t xsh = (st >> 15) ^ st;
        uint32_t rot = st >> 27;
        uint32_t rrot = (32u - rot) & 31u;
        uint32_t out = (xsh >> rot) | (xsh << rrot);
        int32_t ux = (int32_t)(out & 4095u);
        int32_t uy = (int32_t)((out >> 12) & 4095u);
        if (ux * ux + uy * uy < 16777216) {
            hits += 1;
        }
    }
    return hits;
}

typedef struct {
    const int32_t *arr;
    int32_t n;
    int32_t side;
} BenchArgs;

static int32_t run_bitmix(const BenchArgs *a) {
    const int32_t *xs = opaque_ptr(a->arr);
    int32_t n = a->n;
    uint32_t acc = 0;
    for (int32_t i = 0; i < n; i++) {
        acc ^= (uint32_t)bitmix64(xs[i]);
    }
    return (int32_t)acc;
}

static int32_t run_mandelbrot(const BenchArgs *a) {
    const int32_t *xs = opaque_ptr(a->arr);
    (void)xs;
    int32_t n = a->n;
    int32_t side = a->side;
    int32_t acc = 0;
    for (int32_t i = 0; i < n; i++) {
        acc += mandelbrot_q16_pixel(side, i);
    }
    return acc;
}

static int32_t run_mc(const BenchArgs *a) {
    const int32_t *xs = opaque_ptr(a->arr);
    int32_t n = a->n;
    int32_t acc = 0;
    for (int32_t i = 0; i < n; i++) {
        acc += pcg32_mc_100(xs[i]);
    }
    return acc;
}

static double measure_batch(int iters, int32_t expected, int32_t (*fn)(const BenchArgs *), const BenchArgs *args) {
    double t0 = now_us();
    int32_t result = 0;
    for (int i = 0; i < iters; i++) {
        result = fn(args);
        g_opaque_sink = result;
    }
    double t1 = now_us();
    if (result != expected) {
        fprintf(stderr, "Oracle mismatch: got %d expected %d\n", result, expected);
        abort();
    }
    return (t1 - t0) / (double)iters;
}

static void run_bench(const char *label, int32_t (*fn)(const BenchArgs *), const BenchArgs *args) {
    printf("--------------------------------------------------\n\n(Test)\n\n%s\n\n(Output & Warm-up)\n\n", label);
    int32_t out = fn(args);
    printf("%d\n", out);
    (void)fn(args);
    (void)fn(args);

    int iters = 1;
    double target = 10000.0;
    while (iters < 16777216) {
        double elapsed = measure_batch(iters, out, fn, args);
        if (elapsed >= target) break;
        iters *= 2;
        target *= 0.5;
    }
    double best = 1e18;
    for (int k = 0; k < 10; k++) {
        double d = measure_batch(iters, out, fn, args);
        if (d < best) best = d;
    }
    printf("\n(Execution time - best of 10)\n\n%.6f μs\n\nBatch iterations: %d\n", best, iters);
}

static int32_t *make_range(int32_t start, int32_t count) {
    int32_t *arr = (int32_t *)malloc((size_t)count * sizeof(int32_t));
    if (!arr) abort();
    for (int32_t i = 0; i < count; i++) {
        arr[i] = start + i;
    }
    return arr;
}

int main(void) {
    int32_t *r100 = make_range(1, 100);
    int32_t *r10k = make_range(1, 10000);
    int32_t *r1m = make_range(1, 1000000);
    int32_t *m10 = make_range(0, 100);
    int32_t *m100 = make_range(0, 10000);
    int32_t *m1024 = make_range(0, 1024 * 1024);

    BenchArgs bm100 = { r100, opaque_i32(100), 0 };
    BenchArgs bm10k = { r10k, opaque_i32(10000), 0 };
    BenchArgs bm1m = { r1m, opaque_i32(1000000), 0 };

    BenchArgs mb10 = { m10, opaque_i32(100), opaque_i32(10) };
    BenchArgs mb100 = { m100, opaque_i32(10000), opaque_i32(100) };
    BenchArgs mb1024 = { m1024, opaque_i32(1024 * 1024), opaque_i32(1024) };

    BenchArgs mc100 = { r100, opaque_i32(100), 0 };
    BenchArgs mc10k = { r10k, opaque_i32(10000), 0 };
    BenchArgs mc1m = { r1m, opaque_i32(1000000), 0 };

    run_bench("bitmix64/N=100", run_bitmix, &bm100);
    run_bench("bitmix64/N=10k", run_bitmix, &bm10k);
    run_bench("bitmix64/N=1M", run_bitmix, &bm1m);

    run_bench("mandelbrot-q16/10x10", run_mandelbrot, &mb10);
    run_bench("mandelbrot-q16/100x100", run_mandelbrot, &mb100);
    run_bench("mandelbrot-q16/1024x1024", run_mandelbrot, &mb1024);

    run_bench("mc-pcg32/N=100", run_mc, &mc100);
    run_bench("mc-pcg32/N=10k", run_mc, &mc10k);
    run_bench("mc-pcg32/N=1M", run_mc, &mc1m);

    free(r100);
    free(r10k);
    free(r1m);
    free(m10);
    free(m100);
    free(m1024);
    return 0;
}
