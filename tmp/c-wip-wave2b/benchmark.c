/* Idiomatic C11 reference benchmark harness for the 11 Wave-2b WIP cases. */
#include "common.h"
#include <inttypes.h>
#include <stdatomic.h>
#include <time.h>

typedef struct {
    const char *name;
    Wip2bAction action;
    Int expected;
    Wip2bInput input;
} Case;

static Case cases[] = {
    {"enum/enumFromTo-10000", wip2b_enum_from_to, 75010000, {0}},
    {"functions/curried-5-loop-10000", wip2b_functions_curried5, 477344, {0}},
    {"functions/uncurried-fn5-loop-10000", wip2b_functions_uncurried5, 477344, {0}},
    {"number/fromString-loop-1000", wip2b_number_from_string, 14206950, {0}},
    {"number/show-loop-1000", wip2b_number_show, 4591, {0}},
    {"foldable/find-last-10000", wip2b_foldable_find_last, 9998, {0}},
    {"foldable/traverseWithIndex-10000", wip2b_foldable_traverse_with_index, 75054992, {0}},
    {"array/nub-1000", wip2b_array_nub, 47128, {0}},
    {"string/sort-100", wip2b_string_sort, 43701, {0}},
    {"string/fromCodePointArray-1k", wip2b_string_from_cp_array, 42904508, {0}},
    {"lazy/chain-100", wip2b_lazy_chain, 6183549, {0}},
};
#define CASE_COUNT (sizeof cases / sizeof *cases)

__attribute__((noinline))
static Int calc5_impl(Int a, Int b, Int c, Int d, Int e) {
    return (a * 3 + b * 2 + c - d + e) % 1000003;
}

static Int range10k[10000], nub_in[1000];
static char num_str_buf[1000][32];
static CStr num_strs[1000];
static double nums1k[1000];
static char word_buf[100][32];
static CStr words100[100];
static uint32_t cps1k[1000];

static void prepare(void) {
    for (Int i = 0; i < 10000; ++i) range10k[i] = i + 1;
    for (Int i = 0; i < 1000; ++i) {
        nub_in[i] = (i * 37 + 13) % 251;
        switch (i % 4) {
            case 0:
                snprintf(num_str_buf[i], sizeof num_str_buf[i], "%d.25", (int)(i % 97));
                nums1k[i] = (double)(i % 97) + 0.25;
                break;
            case 1:
                snprintf(num_str_buf[i], sizeof num_str_buf[i], "-%d.5", (int)((i % 53) + 1));
                nums1k[i] = -((double)((i % 53) + 1) + 0.5);
                break;
            case 2:
                snprintf(num_str_buf[i], sizeof num_str_buf[i], "%d.5e2", (int)((i % 9) + 1));
                nums1k[i] = (double)((i % 89) + 1);
                break;
            default:
                snprintf(num_str_buf[i], sizeof num_str_buf[i], "badnum%d", (int)i);
                nums1k[i] = (double)(i % 41) + 0.75;
                break;
        }
        num_strs[i] = (CStr){ num_str_buf[i], strlen(num_str_buf[i]) };
    }
    for (Int i = 0; i < 100; ++i) {
        snprintf(word_buf[i], sizeof word_buf[i], "word_%d_%d", (int)((i * 73 + 19) % 97), (int)i);
        words100[i] = (CStr){ word_buf[i], strlen(word_buf[i]) };
    }
    for (size_t i = 0; i < 333; ++i) {
        cps1k[i * 3 + 0] = 'a';
        cps1k[i * 3 + 1] = 0x1F600;
        cps1k[i * 3 + 2] = 0xE9;
    }
    cps1k[999] = 'z';

    cases[0].input.count = 10000;
    cases[1].input.count = 10000; cases[1].input.fn5 = calc5_impl;
    cases[2].input.count = 10000; cases[2].input.fn5 = calc5_impl;
    cases[3].input.strs = num_strs; cases[3].input.str_count = 1000;
    cases[4].input.nums = nums1k; cases[4].input.num_count = 1000;
    cases[5].input.ints = (CArray){ range10k, 10000 }; cases[5].input.target1 = 9999; cases[5].input.target2 = -1;
    cases[6].input.ints = (CArray){ range10k, 10000 };
    cases[7].input.ints = (CArray){ nub_in, 1000 };
    cases[8].input.strs = words100; cases[8].input.str_count = 100;
    cases[9].input.cps = cps1k; cases[9].input.cp_count = 1000;
    cases[10].input.count = 100;
}

__attribute__((noinline))
static const Wip2bInput *opaque_input(const Wip2bInput *input) {
    __asm__ volatile("" : "+r"(input) : : "memory");
    return input;
}
static _Atomic Int sink;
static Int invoke(const Case *test) {
    Int result = test->action(opaque_input(&test->input));
    atomic_store_explicit(&sink, result, memory_order_seq_cst);
    return result;
}
static void expect(const Case *test, Int actual) {
    if (actual != test->expected) {
        fprintf(stderr, "%s: got %" PRId32 ", expected %" PRId32 "\n", test->name, actual, test->expected);
        exit(1);
    }
}
static uint64_t now_ns(void) {
    struct timespec now;
    if (clock_gettime(CLOCK_MONOTONIC, &now)) { perror("clock_gettime"); exit(1); }
    return (uint64_t)now.tv_sec * UINT64_C(1000000000) + (uint64_t)now.tv_nsec;
}
__attribute__((noinline))
static uint64_t batch(const Case *test, int iterations) {
    uint64_t start = now_ns();
    for (int i = 0; i < iterations; ++i) invoke(test);
    return now_ns() - start;
}
static void bench(const Case *test) {
    for (int i = 0; i < 3; ++i) expect(test, invoke(test));
    int iterations = 1;
    while (batch(test, iterations) < UINT64_C(10000000) && iterations < 16777216) iterations *= 2;
    uint64_t durations[10], best = UINT64_MAX;
    for (size_t i = 0; i < 10; ++i) {
        durations[i] = batch(test, iterations);
        expect(test, atomic_load_explicit(&sink, memory_order_seq_cst));
        if (durations[i] < best) best = durations[i];
    }
    printf("{\"case\":\"%s\",\"value\":%" PRId32 ",\"iterations\":%d,\"minimum_us\":%.12f,\"batches_ns\":[",
           test->name, test->expected, iterations, (double)best / 1000.0 / iterations);
    for (size_t i = 0; i < 10; ++i) printf("%s%" PRIu64, i ? "," : "", durations[i]);
    puts("]}"); fflush(stdout);
}

int main(int argc, char **argv) {
    prepare();
    if (argc == 2 && !strcmp(argv[1], "--verify")) {
        for (size_t i = 0; i < CASE_COUNT; ++i) {
            expect(&cases[i], invoke(&cases[i]));
            printf("Verified %s\n", cases[i].name);
        }
        puts("Verified all 11 C11 Wave-2b WIP oracles.");
        return 0;
    }
    if (argc != 1) { fputs("Usage: benchmark-c-wip-wave2b [--verify]\n", stderr); return 2; }
    for (int warmup = 0; warmup < 3; ++warmup)
        for (size_t i = 0; i < CASE_COUNT; ++i) expect(&cases[i], invoke(&cases[i]));
    for (size_t i = 0; i < CASE_COUNT; ++i) bench(&cases[i]);
    return 0;
}
