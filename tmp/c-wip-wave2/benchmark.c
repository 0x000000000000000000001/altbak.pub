/* Idiomatic C11 reference benchmark harness for the 28 Wave-2 WIP cases.
 * Matches tmp/c-library/benchmark.c protocol: separate TUs, no LTO, opaque barrier,
 * seq_cst consumption, 3 global + 3 local warmups, 10 batches calibrated >= 10 ms. */
#include "common.h"
#include <inttypes.h>
#include <stdatomic.h>
#include <time.h>

typedef struct {
    const char *name;
    WipAction action;
    Int expected;
    WipInput input;
} Case;

static Case cases[] = {
    {"pure/pattern-match-10000", wip_pure_pattern_match, 269967, {0}},
    {"pure/mutual-rec-1000", wip_pure_mutual_rec, 5048245, {0}},
    {"pure/ackermann-cps-3-3", wip_pure_ackermann_cps, 61, {0}},
    {"pure/list-cons-100000", wip_pure_list_cons, 75050000, {0}},
    {"array/mapMaybe-10000", wip_array_map_maybe, 100013334, {0}},
    {"array/concat-100x100", wip_array_concat_100x100, 75010000, {0}},
    {"array/zip-unzip-10000", wip_array_zip_unzip, 78765000, {0}},
    {"array/st-push-10000", wip_array_st_push, 75010000, {0}},
    {"st/array-peek-poke-10000", wip_st_array_peek_poke, 75025000, {0}},
    {"foreign-object/fromFoldable-1000", wip_fo_from_foldable, 501500, {0}},
    {"foreign-object/lookup-loop-1000", wip_fo_lookup_loop, 250000, {0}},
    {"foreign-object/union-1000", wip_fo_union, 5877250, {0}},
    {"foreign-object/map-filter-1000", wip_fo_map_filter, 751000, {0}},
    {"string/uncons-countPrefix-1k", wip_str_uncons_count_prefix, 26518, {0}},
    {"string/replace-all-1k", wip_str_replace_all, 120900, {0}},
    {"string/toLower-1k", wip_str_to_lower, 100720, {0}},
    {"string/show-escapes-1k", wip_str_show_escapes, 95818, {0}},
    {"string/regex-tokenize-1k", wip_str_regex_tokenize, 2211, {0}},
    {"foldable/traverse-effect-1000", wip_foldable_traverse_effect, 250875750, {0}},
    {"foldable/foldMap-string-100", wip_foldable_foldmap_string, 14517, {0}},
    {"unfoldable/unfoldr-range-10000", wip_unfoldable_unfoldr_range, 75010000, {0}},
    {"exceptions/try-loop-100", wip_exceptions_try_loop, 5050, {0}},
    {"exceptions/throw-catch-loop-100", wip_exceptions_throw_catch_loop, 5450, {0}},
    {"int/fromString-loop-1000", wip_int_from_string_loop, 1375000, {0}},
    {"number/math-chain-10000", wip_number_math_chain, 1506191, {0}},
    {"record/merge-show-1000", wip_record_merge_show, 57804, {0}},
    {"map/ordered-ops-1000", wip_map_ordered_ops, 626500, {0}},
    {"ast/rewrite-10000", wip_ast_rewrite, 40066, {0}},
};
#define CASE_COUNT (sizeof cases / sizeof *cases)

static Int range10k[10000], zip_right[10000];
static CArray chunks100[100];
static COp ops10k[10000];
static char key_buf[1500][16];
static char miss_buf[1000][16];
static CKV kvs_left[1000], kvs_right[1000];
static CStr lookup_queries[1000];
static char int_samples_buf[1000][32];
static CStr int_samples[1000];
static char uncons_text[40 * 29 + 1];
static char replace_text[100 * 10 + 1];
static char tolower_text[40 * 26 + 1];
static char escapes_text[50 * 20 + 1];
static char regex_text[25 * 44 + 1];
static regex_t compiled_regex;
static Int map_keys[1000], map_vals[1000], map_queries[1000], map_deletes[250];
static CAstNode ast_nodes[32768];
static size_t ast_len = 0;

static Int mk_map_key(Int i) { return (i * 7919 + 104729) % 100003; }

static Int build_ast(Int n, Int seed) {
    if (ast_len >= sizeof(ast_nodes) / sizeof(*ast_nodes)) { fputs("ast_nodes overflow\n", stderr); exit(1); }
    Int id = (Int)ast_len++;
    if (n <= 1) {
        ast_nodes[id] = (seed % 3 == 0)
            ? (CAstNode){ 1, seed % 31, -1, -1 }
            : (CAstNode){ 0, seed % 7, -1, -1 };
        return id;
    }
    if (n == 2) {
        ast_nodes[id] = (CAstNode){ 2, build_ast(1, (seed + 1) % 100003), -1, -1 };
        return id;
    }
    switch (seed % 4) {
        case 0: {
            Int l = (n - 1) / 2;
            ast_nodes[id] = (CAstNode){ 3, build_ast(l, (seed * 3 + 1) % 100003),
                build_ast(n - 1 - l, (seed * 5 + 2) % 100003), -1 };
            break;
        }
        case 1: {
            Int l = (n - 1) / 2;
            ast_nodes[id] = (CAstNode){ 4, build_ast(l, (seed * 7 + 3) % 100003),
                build_ast(n - 1 - l, (seed * 11 + 4) % 100003), -1 };
            break;
        }
        case 2:
            ast_nodes[id] = (CAstNode){ 2, build_ast(n - 1, (seed + 13) % 100003), -1, -1 };
            break;
        default: {
            Int a = (n - 1) / 3, b = (n - 1 - a) / 2;
            ast_nodes[id] = (CAstNode){ 5, build_ast(a, (seed + 1) % 100003),
                build_ast(b, (seed + 2) % 100003), build_ast(n - 1 - a - b, (seed + 3) % 100003) };
            break;
        }
    }
    return id;
}

static void fill_repeat(char *dst, const char *unit, size_t count) {
    size_t ulen = strlen(unit);
    for (size_t i = 0; i < count; ++i) memcpy(dst + i * ulen, unit, ulen);
    dst[count * ulen] = '\0';
}

static void prepare(void) {
    for (Int i = 0; i < 10000; ++i) {
        range10k[i] = i + 1;
        zip_right[i] = ((i + 1) % 500) + 1;
        switch (i % 6) {
            case 0: ops10k[i] = (COp){ 0, i % 97, 0, 0 }; break;
            case 1: ops10k[i] = (COp){ 1, i % 53, 0, 0 }; break;
            case 2: ops10k[i] = (COp){ 2, i % 41, i % 29, 0 }; break;
            case 3: ops10k[i] = (COp){ 3, i % 83, i % 19, 0 }; break;
            case 4: ops10k[i] = (COp){ 4, i % 17, (i % 13) + 1, 0 }; break;
            default: ops10k[i] = (COp){ 5, i % 3, i % 61, i % 37 }; break;
        }
    }
    for (size_t i = 0; i < 100; ++i) chunks100[i] = (CArray){ range10k + i * 100, 100 };
    for (Int i = 0; i < 1500; ++i) snprintf(key_buf[i], sizeof key_buf[i], "k%d", (int)i);
    for (Int i = 0; i < 1000; ++i) {
        snprintf(miss_buf[i], sizeof miss_buf[i], "m%d", (int)i);
        kvs_left[i] = (CKV){ key_buf[i], strlen(key_buf[i]), i + 1 };
        kvs_right[i] = (CKV){ key_buf[i + 500], strlen(key_buf[i + 500]), i + 10001 };
        const char *q = (i % 2 == 0) ? key_buf[i] : miss_buf[i];
        lookup_queries[i] = (CStr){ q, strlen(q) };
        switch (i % 4) {
            case 0: snprintf(int_samples_buf[i], sizeof int_samples_buf[i], "%d", (int)(i * 13 + 7)); break;
            case 1: snprintf(int_samples_buf[i], sizeof int_samples_buf[i], "%d", (int)(-(i * 7 + 3))); break;
            case 2: snprintf(int_samples_buf[i], sizeof int_samples_buf[i], "notanint%d", (int)i); break;
            default: snprintf(int_samples_buf[i], sizeof int_samples_buf[i], "%d", (int)(i * 5 + 11)); break;
        }
        int_samples[i] = (CStr){ int_samples_buf[i], strlen(int_samples_buf[i]) };
        map_keys[i] = mk_map_key(i);
        map_vals[i] = i + 1;
        map_queries[i] = (i % 2 == 0) ? mk_map_key(i) : mk_map_key(i + 1000);
    }
    for (Int i = 0; i < 250; ++i) map_deletes[i] = mk_map_key(i * 4);

    fill_repeat(uncons_text, "alpha123 + beta_45 = gamma9; ", 40);
    fill_repeat(replace_text, "abc_foo_12", 100);
    fill_repeat(tolower_text, "HelloWorld_PureScript2026 ", 40);
    fill_repeat(escapes_text, "line\"a\\b\tc\n123456789", 50);
    fill_repeat(regex_text, "let value42 = (alpha + beta9) * 123 - gamma\n", 25);

    if (regcomp(&compiled_regex, "^([a-zA-Z_][a-zA-Z0-9_]*|[0-9]+|[+*/=()-]+|[ \t\n]+)", REG_EXTENDED) != 0) {
        fputs("regcomp failed\n", stderr);
        exit(1);
    }
    Int ast_root = build_ast(10000, 17);

    cases[0].input.ops = ops10k; cases[0].input.op_count = 10000;
    cases[1].input.count = 1000;
    cases[2].input.count = 3;
    cases[3].input.count = 100000;
    cases[4].input.left = (CArray){ range10k, 10000 };
    cases[5].input.chunks = chunks100; cases[5].input.chunk_count = 100;
    cases[6].input.left = (CArray){ range10k, 10000 }; cases[6].input.right = (CArray){ zip_right, 10000 };
    cases[7].input.count = 10000;
    cases[8].input.left = (CArray){ range10k, 10000 };
    cases[9].input.kvs = kvs_left; cases[9].input.kv_count = 1000;
    cases[10].input.kvs = kvs_left; cases[10].input.kv_count = 1000;
    cases[10].input.kvs2 = kvs_right; cases[10].input.kv2_count = 1000;
    cases[10].input.strs = lookup_queries; cases[10].input.str_count = 1000;
    cases[11].input.kvs = kvs_left; cases[11].input.kv_count = 1000;
    cases[11].input.kvs2 = kvs_right; cases[11].input.kv2_count = 1000;
    cases[12].input.kvs = kvs_left; cases[12].input.kv_count = 1000;
    cases[12].input.kvs2 = kvs_right; cases[12].input.kv2_count = 1000;
    cases[13].input.text = (CStr){ uncons_text, strlen(uncons_text) };
    cases[14].input.text = (CStr){ replace_text, strlen(replace_text) };
    cases[14].input.pat = (CStr){ "foo", 3 };
    cases[14].input.rep = (CStr){ "barbaz", 6 };
    cases[15].input.text = (CStr){ tolower_text, strlen(tolower_text) };
    cases[16].input.text = (CStr){ escapes_text, strlen(escapes_text) };
    cases[17].input.text = (CStr){ regex_text, strlen(regex_text) };
    cases[17].input.regex = &compiled_regex;
    cases[18].input.left = (CArray){ range10k, 1000 };
    cases[19].input.left = (CArray){ range10k, 100 };
    cases[20].input.count = 10000;
    cases[21].input.count = 100;
    cases[22].input.count = 100;
    cases[23].input.strs = int_samples; cases[23].input.str_count = 1000;
    cases[24].input.count = 10000;
    cases[25].input.count = 1000;
    cases[26].input.count = 1000;
    cases[26].input.keys = map_keys; cases[26].input.vals = map_vals;
    cases[26].input.queries = map_queries; cases[26].input.deletes = map_deletes;
    cases[26].input.del_count = 250;
    cases[27].input.ast = ast_nodes; cases[27].input.ast_count = ast_len;
    cases[27].input.ast_root = ast_root;
}

__attribute__((noinline))
static const WipInput *opaque_input(const WipInput *input) {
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
        puts("Verified all 28 C11 Wave-2 WIP oracles.");
        return 0;
    }
    if (argc != 1) { fputs("Usage: benchmark-c-wip-wave2 [--verify]\n", stderr); return 2; }
    for (int warmup = 0; warmup < 3; ++warmup)
        for (size_t i = 0; i < CASE_COUNT; ++i) expect(&cases[i], invoke(&cases[i]));
    for (size_t i = 0; i < CASE_COUNT; ++i) bench(&cases[i]);
    regfree(&compiled_regex);
    return 0;
}
