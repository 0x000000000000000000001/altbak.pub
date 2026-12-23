/*
 * Idiomatic C11 reference implementation (-O3) for variant/open-dispatch-2000.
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

typedef enum {
    EV_ADD = 0,
    EV_MUL = 1,
    EV_CLAMP = 2,
    EV_SHIFT = 3,
    EV_PAIR = 4,
    EV_MAYBE_BOOST = 5
} EventTag;

typedef struct {
    EventTag tag;
    int32_t a;
    int32_t b;
    bool present;
} Event;

typedef struct {
    int32_t total;
    int32_t energy;
    int32_t count;
} State;

static inline void apply_event(State *st, Event ev) {
    switch (ev.tag) {
    case EV_ADD:
        st->total = ps_mod((int64_t)st->total + (int64_t)ev.a * ev.b, 1000003);
        st->count += 1;
        break;
    case EV_MUL:
        st->total = ps_mod((int64_t)st->total * ev.a + ev.b, 1000003);
        st->energy = ps_mod((int64_t)st->energy + ev.b, 1009);
        break;
    case EV_CLAMP:
        if (st->total < ev.a) st->total = ev.a;
        else if (st->total > ev.b) st->total = ev.b;
        st->count += 1;
        break;
    case EV_SHIFT:
        st->total = ps_mod((int64_t)st->total + (int64_t)ev.a * 7 + st->energy, 1000003);
        st->energy = ps_mod((int64_t)st->energy + ev.a, 1009);
        break;
    case EV_PAIR:
        st->total = ps_mod((int64_t)st->total + (int64_t)ev.a * 3 + (int64_t)ev.b * 5, 1000003);
        st->energy = ps_mod((int64_t)st->energy + ev.a + ev.b, 1009);
        st->count += 1;
        break;
    case EV_MAYBE_BOOST:
        if (ev.present) {
            st->total = ps_mod((int64_t)st->total + (int64_t)ev.a * 11, 1000003);
            st->energy = ps_mod((int64_t)st->energy + ev.a, 1009);
        } else {
            st->count += 1;
        }
        break;
    }
}

static inline int32_t score_event(Event ev) {
    switch (ev.tag) {
    case EV_ADD:         return ps_mod((int64_t)ev.a + (int64_t)ev.b * 3, 997);
    case EV_MUL:         return ps_mod((int64_t)ev.a * 13 + ev.b, 997);
    case EV_CLAMP:       return ps_mod((int64_t)ev.b - ev.a + 7, 997);
    case EV_SHIFT:       return ps_mod((int64_t)ev.a * 19 + 5, 997);
    case EV_PAIR:        return ps_mod((int64_t)ev.a * 7 + (int64_t)ev.b * 11, 997);
    case EV_MAYBE_BOOST: return ev.present ? ps_mod((int64_t)ev.a * 23 + 1, 997) : 13;
    }
    return 0;
}

static inline Event mk_step_event(int32_t i, int32_t seed) {
    switch (i % 6) {
    case 0: return (Event){ EV_ADD, ps_mod((int64_t)i * 7 + seed, 97) + 1, (i % 5) + 1, false };
    case 1: return (Event){ EV_MUL, (i % 7) + 2, ps_mod((int64_t)i * 3 + 11, 89), false };
    case 2: return (Event){ EV_CLAMP, 100, 500000, false };
    case 3: return (Event){ EV_SHIFT, ps_mod((int64_t)i * 11 + 3, 43), 0, false };
    case 4: return (Event){ EV_PAIR, ps_mod((int64_t)i * 5 + 2, 61), ps_mod((int64_t)seed + i, 59), false };
    default:
        if (i % 12 == 5) return (Event){ EV_MAYBE_BOOST, 0, 0, false };
        return (Event){ EV_MAYBE_BOOST, ps_mod((int64_t)i * 3 + 7, 37), 0, true };
    }
}

static Event g_table[8] = {
    { EV_ADD, 17, 3, false },
    { EV_MUL, 3, 19, false },
    { EV_SHIFT, 11, 0, false },
    { EV_PAIR, 23, 29, false },
    { EV_MAYBE_BOOST, 13, 0, true },
    { EV_CLAMP, 50, 400000, false },
    { EV_MAYBE_BOOST, 0, 0, false },
    { EV_ADD, 31, 2, false },
};

static int32_t bench_variant_dispatch(void) {
    int32_t n = opaque_i32(2000);
    Event tbl[8];
    for (int j = 0; j < 8; j++) tbl[j] = g_table[j];
    __asm__ volatile("" : "+m"(tbl));
    State st = { opaque_i32(42), opaque_i32(7), opaque_i32(0) };
    int32_t acc = 0;

    for (int32_t i = 0; i < n; i++) {
        Event ev1 = mk_step_event(i, st.total);
        Event ev2 = tbl[i & 7];
        apply_event(&st, ev1);
        apply_event(&st, ev2);
        int32_t s1 = score_event(ev1);
        int32_t s2 = score_event(ev2);
        acc = ps_mod((int64_t)acc + s1 + (int64_t)s2 * 3, 1000003);
    }
    return ps_mod((int64_t)acc + st.total + (int64_t)st.energy * 3 + (int64_t)st.count * 7, 1000003);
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
    int32_t expected = bench_variant_dispatch();
    bench_variant_dispatch();
    bench_variant_dispatch();

    int iters = 1;
    double target = 10000.0;
    while (iters < 16777216) {
        double elapsed = measure_batch(iters, expected, bench_variant_dispatch);
        if (elapsed >= target) break;
        iters *= 2;
        target *= 0.5;
    }
    double best = 1e18;
    for (int k = 0; k < 10; k++) {
        double d = measure_batch(iters, expected, bench_variant_dispatch);
        if (d < best) best = d;
    }
    printf("{\n  \"variant/open-dispatch-2000\": {\"oracle\": %d, \"us\": %.6f, \"iters\": %d}\n}\n",
           expected, best, iters);
    return 0;
}
