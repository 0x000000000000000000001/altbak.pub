/*
 * Idiomatic C11 reference implementation (-O3) for array/record-pipeline.
 *
 * Timing protocol matches src/common/Bench.purs and bin/benchmark/c-reference/foldstream.c.
 */
#include <math.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <time.h>

typedef struct {
    bool active;
    double energy;
    int32_t tag;
} Cell;

typedef struct {
    double w;
    double x;
    double y;
    double z;
} Particle;

static volatile int32_t g_opaque_sink = 0;

static inline int32_t opaque_i32(int32_t x) {
    volatile int32_t v = x;
    return v;
}

static inline double now_us(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (double)ts.tv_sec * 1e6 + (double)ts.tv_nsec * 1e-3;
}

static const double STEP_WEIGHTS[8] = {
    0.125, 0.25, 0.375, 0.5, 0.625, 0.75, 0.875, 1.0
};

static const int32_t TAG_OFFSETS[8] = {
    3, 7, 11, 13, 17, 19, 23, 29
};

static inline double wrap16(double v) {
    while (v >= 16.0) v -= 32.0;
    while (v < -16.0) v += 32.0;
    return v;
}

static int32_t bench_array_record_pipeline(void) {
    int32_t rounds = opaque_i32(400);
    int32_t seed = opaque_i32(7);

    Cell cells_a[24], cells_b[24];
    Particle parts_a[24], parts_b[24];
    Cell *cells = cells_a;
    Cell *next_cells = cells_b;
    Particle *parts = parts_a;
    Particle *next_parts = parts_b;

    for (int i = 0; i < 24; i++) {
        int k = (i * 5 + seed) & 7;
        double w = STEP_WEIGHTS[k];
        cells[i].active = (((i + seed) & 1) == 0);
        cells[i].energy = wrap16(w + ((((i + seed) & 2) == 0) ? 1.0 : -0.5));
        cells[i].tag = (i * 13 + seed * 7) & 255;

        double w0 = STEP_WEIGHTS[(i + seed) & 7];
        double w1 = STEP_WEIGHTS[(i * 3 + seed) & 7];
        parts[i].w = wrap16(w0 + 0.5);
        parts[i].x = wrap16(w1 - 0.75);
        parts[i].y = wrap16(w0 - w1);
        parts[i].z = wrap16(w0 + w1 - 0.25);
    }

    for (int32_t r = 0; r < rounds; r++) {
        for (int i = 0; i < 24; i++) {
            Cell c = cells[i];
            Cell prev = cells[(i + 23) % 24];
            Cell next = cells[(i + 1) % 24];
            double w = STEP_WEIGHTS[(i + r) & 7];
            int32_t off = TAG_OFFSETS[(i * 3 + r) & 7];
            double delta = c.active
                ? (w + prev.energy - next.energy)
                : (next.energy - prev.energy - w);
            double e_next = wrap16(c.energy + delta);
            int32_t t_next = (c.tag ^ (prev.tag + next.tag + off)) & 1023;
            bool act_next = ((t_next & 1) == 0) || (c.active != next.active);
            next_cells[i].active = act_next;
            next_cells[i].energy = e_next;
            next_cells[i].tag = t_next;
        }
        int pivot = (int)((r * 7) % 24);
        next_cells[pivot].active = !next_cells[pivot].active;
        next_cells[pivot].energy = wrap16(next_cells[pivot].energy + 0.375);
        next_cells[pivot].tag ^= (r * 17);

        for (int i = 0; i < 24; i++) {
            Particle p = parts[i];
            Cell c = next_cells[i];
            Particle nbr = parts[(i + 5) % 24];
            double bias = c.active ? 0.25 : -0.125;
            double s = STEP_WEIGHTS[(c.tag + r) & 7];
            next_parts[i].w = wrap16(p.w + c.energy - nbr.z + bias);
            next_parts[i].x = wrap16(p.x + nbr.w - p.y + s);
            next_parts[i].y = wrap16(p.y + nbr.x - p.z - bias);
            next_parts[i].z = wrap16(p.z + nbr.y - p.w + c.energy);
        }
        next_parts[pivot].w = wrap16(next_parts[pivot].w + 0.5);
        next_parts[pivot].x = wrap16(next_parts[pivot].x - 0.25);
        next_parts[pivot].y = wrap16(next_parts[pivot].y + 0.125);
        next_parts[pivot].z = wrap16(next_parts[pivot].z - 0.375);

        Cell *tmp_c = cells;
        cells = next_cells;
        next_cells = tmp_c;
        Particle *tmp_p = parts;
        parts = next_parts;
        next_parts = tmp_p;
    }

    uint32_t acc = 0;
    for (int i = 0; i < 24; i++) {
        uint32_t e8 = (uint32_t)(int32_t)floor(cells[i].energy * 8.0);
        uint32_t tag = (uint32_t)cells[i].tag;
        uint32_t b = cells[i].active ? 1u : 0u;
        acc = (acc * 31u + tag * 17u + e8 * 7u + b) ^ (tag * 131u + e8);
    }
    for (int i = 0; i < 24; i++) {
        uint32_t q = (uint32_t)(int32_t)floor(parts[i].w * 8.0) * 3u
                   + (uint32_t)(int32_t)floor(parts[i].x * 8.0) * 5u
                   + (uint32_t)(int32_t)floor(parts[i].y * 8.0) * 7u
                   + (uint32_t)(int32_t)floor(parts[i].z * 8.0) * 11u;
        acc = (acc * 37u + q) ^ (q * 19u + 1u);
    }
    return (int32_t)acc;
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
    int32_t expected = bench_array_record_pipeline();
    bench_array_record_pipeline();
    bench_array_record_pipeline();

    int iters = 1;
    double target = 10000.0;
    while (iters < 16777216) {
        double elapsed = measure_batch(iters, expected, bench_array_record_pipeline);
        if (elapsed >= target) break;
        iters *= 2;
        target *= 0.5;
    }
    double best = 1e18;
    for (int k = 0; k < 10; k++) {
        double d = measure_batch(iters, expected, bench_array_record_pipeline);
        if (d < best) best = d;
    }
    printf("{\n  \"array/record-pipeline\": {\"oracle\": %d, \"us\": %.6f, \"iters\": %d}\n}\n",
           expected, best, iters);
    return 0;
}

