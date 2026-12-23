/*
 * Idiomatic C11 reference implementation (-O3) for optics/profunctor-lens-2000.
 *
 * Timing protocol matches src/common/Bench.purs and bin/benchmark/c-reference/macro40.c:
 *   - 3 warm-up runs validating the exact int32 oracle
 *   - adaptive batch calibration up to 10,000 us (or 16,777,216 iters)
 *   - best of 10 measured batches (us/invocation)
 *   - volatile opaque barriers preventing compile-time folding of inputs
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
    DISC_NONE = 0,
    DISC_NO_DISCOUNT = 1,
    DISC_FLAT = 2,
    DISC_PERCENT = 3
} DiscountTag;

typedef struct {
    int32_t base;
    int32_t tax;
    DiscountTag disc_tag;
    int32_t disc_val;
} Price;

typedef struct {
    int32_t sku;
    int32_t qty;
    Price price;
} LineItem;

typedef struct {
    int32_t id;
    int32_t region;
    int32_t priority;
    bool has_primary;
    int32_t primary_err;
    LineItem primary_item;
    int32_t item_count;
    LineItem items[6];
} Order;

static LineItem mk_item(int32_t i) {
    LineItem it;
    it.sku = 100 + i;
    it.qty = ps_mod(i, 5) + 1;
    it.price.base = 50 + i * 17;
    it.price.tax = ps_mod(i * 7 + 3, 41);
    int32_t m = ps_mod(i, 3);
    if (m == 0) {
        it.price.disc_tag = DISC_FLAT;
        it.price.disc_val = 10 + i;
    } else if (m == 1) {
        it.price.disc_tag = DISC_PERCENT;
        it.price.disc_val = 5 + i;
    } else {
        it.price.disc_tag = DISC_NONE;
        it.price.disc_val = 0;
    }
    return it;
}

static Order mk_initial_order(void) {
    Order o;
    o.id = 42;
    o.region = 7;
    o.priority = 3;
    o.has_primary = true;
    o.primary_err = 0;
    o.primary_item = mk_item(0);
    o.item_count = 6;
    for (int32_t i = 0; i < 6; i++) {
        o.items[i] = mk_item(i + 1);
    }
    return o;
}

static Order g_initial_order;

static int32_t bench_optics_profunctor(void) {
    int32_t n = opaque_i32(2000);
    Order ord = g_initial_order;
    __asm__ volatile("" : "+m"(ord));
    int32_t acc = 0;
    int32_t tmp_tax[6];

    for (int32_t i = 0; i < n; i++) {
        ord.priority = ps_mod((int64_t)ord.priority + (int64_t)i * 3 + 1, 1009);
        ord.region = ps_mod((int64_t)ord.priority + i, 97);

        if (ord.has_primary) {
            ord.primary_item.price.base =
                ps_mod((int64_t)ord.primary_item.price.base + ord.region + 7, 1000003);
            if (ord.primary_item.price.disc_tag == DISC_FLAT) {
                ord.primary_item.price.disc_val =
                    ps_mod((int64_t)ord.primary_item.price.disc_val + 5, 251);
            }
        }

        int32_t flat_val = (ord.has_primary && ord.primary_item.price.disc_tag == DISC_FLAT)
            ? ord.primary_item.price.disc_val
            : 0;

        for (int32_t j = 0; j < ord.item_count; j++) {
            ord.items[j].price.base =
                ps_mod((int64_t)ord.items[j].price.base + flat_val + 1, 1000003);
        }

        bool ok = true;
        bool check_fail = (ps_mod(i, 16) == 15);
        for (int32_t j = 0; j < ord.item_count; j++) {
            int32_t t = ord.items[j].price.tax;
            if (check_fail && ps_mod(t, 5) == 0) {
                ok = false;
                break;
            }
            tmp_tax[j] = ps_mod((int64_t)t + 1, 503);
        }
        if (ok) {
            for (int32_t j = 0; j < ord.item_count; j++) {
                ord.items[j].price.tax = tmp_tax[j];
            }
        }

        int32_t base_sum = 0;
        int32_t qty_sum = 0;
        for (int32_t j = 0; j < ord.item_count; j++) {
            base_sum += ord.items[j].price.base;
            qty_sum += ord.items[j].qty;
        }
        int32_t p_base = ord.has_primary ? ord.primary_item.price.base : 0;
        acc = ps_mod((int64_t)acc + base_sum + qty_sum * 3 + p_base + ord.priority + flat_val, 1000003);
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
    g_initial_order = mk_initial_order();
    int32_t expected = bench_optics_profunctor();
    bench_optics_profunctor();
    bench_optics_profunctor();

    int iters = 1;
    double target = 10000.0;
    while (iters < 16777216) {
        double elapsed = measure_batch(iters, expected, bench_optics_profunctor);
        if (elapsed >= target) break;
        iters *= 2;
        target *= 0.5;
    }
    double best = 1e18;
    for (int k = 0; k < 10; k++) {
        double d = measure_batch(iters, expected, bench_optics_profunctor);
        if (d < best) best = d;
    }
    printf("{\n  \"optics/profunctor-lens-2000\": {\"oracle\": %d, \"us\": %.6f, \"iters\": %d}\n}\n",
           expected, best, iters);
    return 0;
}
