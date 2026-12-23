/*
 * Idiomatic C11 reference implementation (-O3) for rowtolist/record-codec-2000.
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

typedef struct {
    bool active;
    int32_t priority;
    bool has_bonus;
    int32_t bonus;
} Flags;

typedef struct {
    int32_t score;
    int32_t delta;
    int32_t cap;
} Metrics;

typedef struct {
    int32_t id;
    Flags flags;
    Metrics metrics;
    int32_t tag;
} Payload;

static inline int32_t hash_int(int32_t x) {
    return ps_mod((int64_t)x * 31 + 17, 1000003);
}

static inline int32_t hash_bool(bool b) {
    return b ? 1231 : 1237;
}

static inline int32_t hash_maybe_int(bool has, int32_t v) {
    if (!has) return 7;
    return ps_mod((int64_t)hash_int(v) * 3 + 11, 1000003);
}

static inline int32_t hash_payload(const Payload *p) {
    int32_t hf = 17;
    hf = ps_mod((int64_t)hf * 37 + ps_mod(8 * 131 + hash_int(p->flags.priority), 1000003), 1000003);
    hf = ps_mod((int64_t)hf * 37 + ps_mod(5 * 131 + hash_maybe_int(p->flags.has_bonus, p->flags.bonus), 1000003), 1000003);
    hf = ps_mod((int64_t)hf * 37 + ps_mod(6 * 131 + hash_bool(p->flags.active), 1000003), 1000003);

    int32_t hm = 17;
    hm = ps_mod((int64_t)hm * 37 + ps_mod(5 * 131 + hash_int(p->metrics.score), 1000003), 1000003);
    hm = ps_mod((int64_t)hm * 37 + ps_mod(5 * 131 + hash_int(p->metrics.delta), 1000003), 1000003);
    hm = ps_mod((int64_t)hm * 37 + ps_mod(3 * 131 + hash_int(p->metrics.cap), 1000003), 1000003);

    int32_t hp = 17;
    hp = ps_mod((int64_t)hp * 37 + ps_mod(3 * 131 + hash_int(p->tag), 1000003), 1000003);
    hp = ps_mod((int64_t)hp * 37 + ps_mod(7 * 131 + hm, 1000003), 1000003);
    hp = ps_mod((int64_t)hp * 37 + ps_mod(2 * 131 + hash_int(p->id), 1000003), 1000003);
    hp = ps_mod((int64_t)hp * 37 + ps_mod(5 * 131 + hf, 1000003), 1000003);
    return hp;
}

static inline bool eq_payload(const Payload *a, const Payload *b) {
    return a->flags.active == b->flags.active
        && a->flags.priority == b->flags.priority
        && a->flags.has_bonus == b->flags.has_bonus
        && (!a->flags.has_bonus || a->flags.bonus == b->flags.bonus)
        && a->id == b->id
        && a->metrics.cap == b->metrics.cap
        && a->metrics.delta == b->metrics.delta
        && a->metrics.score == b->metrics.score
        && a->tag == b->tag;
}

static Payload g_initial_payload = {
    .id = 11,
    .flags = { .active = true, .priority = 5, .has_bonus = true, .bonus = 19 },
    .metrics = { .score = 42, .delta = 9, .cap = 500 },
    .tag = 3
};

static int32_t bench_rowtolist_codec(void) {
    int32_t n = opaque_i32(2000);
    Payload cur = g_initial_payload;
    __asm__ volatile("" : "+m"(cur));
    int32_t acc = 0;

    for (int32_t i = 0; i < n; i++) {
        int32_t d = ps_mod((int64_t)i * 5 + 1, 53);
        Payload next = cur;
        next.id = ps_mod((int64_t)cur.id + d + 3, 1000003);
        next.tag = ps_mod((int64_t)cur.tag + d + 3, 1000003);
        next.flags.active = (d % 2 == 1) ? !cur.flags.active : cur.flags.active;
        next.flags.priority = ps_mod((int64_t)cur.flags.priority + d + 3, 1000003);
        if (!cur.flags.has_bonus) {
            next.flags.has_bonus = true;
            next.flags.bonus = ps_mod(d, 97);
        } else if (ps_mod((int64_t)cur.flags.bonus + d, 7) == 0) {
            next.flags.has_bonus = false;
            next.flags.bonus = 0;
        } else {
            next.flags.has_bonus = true;
            next.flags.bonus = ps_mod((int64_t)cur.flags.bonus + d + 5, 251);
        }
        next.metrics.score = ps_mod((int64_t)cur.metrics.score + d + 3, 1000003);
        next.metrics.delta = ps_mod((int64_t)cur.metrics.delta + d + 3, 1000003);
        next.metrics.cap = ps_mod((int64_t)cur.metrics.cap + d + 3, 1000003);

        int32_t same = eq_payload(&cur, &next) ? 1 : 0;
        int32_t h = hash_payload(&next);
        acc = ps_mod((int64_t)acc + h + same, 1000003);
        cur = next;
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
    int32_t expected = bench_rowtolist_codec();
    bench_rowtolist_codec();
    bench_rowtolist_codec();

    int iters = 1;
    double target = 10000.0;
    while (iters < 16777216) {
        double elapsed = measure_batch(iters, expected, bench_rowtolist_codec);
        if (elapsed >= target) break;
        iters *= 2;
        target *= 0.5;
    }
    double best = 1e18;
    for (int k = 0; k < 10; k++) {
        double d = measure_batch(iters, expected, bench_rowtolist_codec);
        if (d < best) best = d;
    }
    printf("{\n  \"rowtolist/record-codec-2000\": {\"oracle\": %d, \"us\": %.6f, \"iters\": %d}\n}\n",
           expected, best, iters);
    return 0;
}
