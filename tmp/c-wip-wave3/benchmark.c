/* Idiomatic C11 reference benchmark harness for the 24 Wave-3 cases. */
#include "common.h"
#include <inttypes.h>
#include <stdatomic.h>
#include <time.h>

typedef struct {
    const char *name;
    Wave3Action action;
    Int expected;
    Wave3Input input;
} Case;

static Case cases[] = {
    {"transformers/state-except-eval-1000", w3_transformers_state_except, 509609, {0}},
    {"transformers/reader-state-effect-1000", w3_transformers_reader_state_effect, 37854, {0}},
    {"transformers/writer-tell-1000", w3_transformers_writer_tell, 149270, {0}},
    {"either/traverse-either-1000", w3_either_traverse, 502574, {0}},
    {"tailrec/tailRecM-either-10000", w3_tailrec_either, 43048, {0}},
    {"tailrec/tailRecM-effect-10000", w3_tailrec_effect, 534062, {0}},
    {"map/string-keys-1000", w3_map_string_keys, 570623, {0}},
    {"map/composite-key-1000", w3_map_composite_key, 338245, {0}},
    {"set/ops-1000", w3_set_ops, 753692, {0}},
    {"parser/combinator-expr-100", w3_parser_combinator_expr, 27962, {0}},
    {"graph/bfs-topo-500", w3_graph_bfs_topo, 205498, {0}},
    {"list/pipeline-10000", w3_list_pipeline, 39550, {0}},
    {"list/sort-groupby-2000", w3_list_sort_groupby, 97733, {0}},
    {"array/sortWith-records-2000", w3_array_sortwith_records, 555807, {0}},
    {"array/partition-span-5000", w3_array_partition_span, 109165, {0}},
    {"array/st-splice-sort-5000", w3_array_st_splice_sort, 483889, {0}},
    {"typeclass/generic-eq-ord-show-2000", w3_typeclass_generic, 10684, {0}},
    {"typeclass/polymorphic-dispatch-10000", w3_typeclass_poly_dispatch, 358722, {0}},
    {"record/builder-rowops-1000", w3_record_builder_rowops, 9994, {0}},
    {"int/bits-hash-10000", w3_int_bits_hash, 1440583287, {0}},
    {"string/char-enum-fold-2000", w3_string_char_enum_fold, 914735, {0}},
    {"string/regex-replace-fn-500", w3_string_regex_replace_fn, 19729, {0}},
    {"foldable/foldM-effect-5000", w3_foldable_foldm_effect, 99981, {0}},
    {"closures/compose-chain-5000", w3_closures_compose_chain, 540105, {0}},
};
#define CASE_COUNT (sizeof cases / sizeof *cases)

static Int ops1k[1000], seq1k[1000];
static char pa_buf[500][16], pb_buf[500][16], q_buf[1000][16];
static W3StrIntPair pairsA[500], pairsB[500];
static CStr queries1k[1000];
static char tag_buf[1000][16];
static W3CompKey comp_keys[1000];
static Int setA[1000], setB[1000], setQ[1000];
static char expr_buf[100][96];
static CStr exprs100[100];
static Int bfs_adj[500 * 3];
static Int list_rand[2000];
static char item_tag[2000][16];
static W3Item items2k[2000];
static Int part_in[5000], st_in[5000];
static char gval_str[2000][16];
static W3GVal gvals2k[2000];
static Int poly_ints[2500];
static double poly_nums[2500];
static W3Pair poly_pairs[2500];
static Int hash_in[10000];
static char big_str_buf[63 * 64];
static char rx_in_buf[500][64];
static CStr rx_strs[500];
static regex_t rx_compiled;
static Int foldm_in[2500];
static W3Stage stages500[500];

static W3BTree *build_btree(Int d, Int seed) {
    W3BTree *n = xmalloc3(1, sizeof *n);
    if (d <= 0) {
        n->leaf = true; n->v = (seed * 17 + 3) % 997; n->l = n->r = NULL;
    } else {
        n->leaf = false; n->v = (seed * 31 + d) % 997;
        n->l = build_btree(d - 1, seed * 2 + 1);
        n->r = build_btree(d - 1, seed * 2 + 2);
    }
    return n;
}

static void prepare(void) {
    for (Int i = 0; i < 1000; ++i) {
        ops1k[i] = (i * 37 + 13) % 997;
        seq1k[i] = i + 1;
        snprintf(q_buf[i], sizeof q_buf[i], "key_%d", (int)((i * 53) % 800));
        queries1k[i] = (CStr){q_buf[i], strlen(q_buf[i])};
        snprintf(tag_buf[i], sizeof tag_buf[i], "tag_%d", (int)(i % 29));
        comp_keys[i] = (W3CompKey){(i * 19) % 97, tag_buf[i], strlen(tag_buf[i])};
        setA[i] = (i * 37 + 11) % 1500;
        setB[i] = 500 + (i * 43 + 7) % 1500;
        setQ[i] = (i * 29) % 2200;
    }
    for (Int i = 0; i < 500; ++i) {
        snprintf(pa_buf[i], sizeof pa_buf[i], "key_%d", (int)((i * 37) % 500));
        pairsA[i] = (W3StrIntPair){pa_buf[i], strlen(pa_buf[i]), i + 1};
        snprintf(pb_buf[i], sizeof pb_buf[i], "key_%d", (int)(250 + (i * 41) % 500));
        pairsB[i] = (W3StrIntPair){pb_buf[i], strlen(pb_buf[i]), i * 2 + 3};
        bfs_adj[i * 3 + 0] = (i * 3 + 1) % 500;
        bfs_adj[i * 3 + 1] = (i * 7 + 5) % 500;
        bfs_adj[i * 3 + 2] = (i + 13) % 500;
        snprintf(rx_in_buf[i], sizeof rx_in_buf[i], "user_%d sent msg_%d with code_%d",
                 (int)i, (int)((i * 17) % 99), (int)((i * 31) % 500));
        rx_strs[i] = (CStr){rx_in_buf[i], strlen(rx_in_buf[i])};
        stages500[i] = (W3Stage){(i * 7 + 3) % 19 + 1, (i * 13 + 5) % 97, (i * 29 + 11) % 251};
    }
    for (Int i = 0; i < 100; ++i) {
        Int a = (i * 7 + 3) % 40 + 1, b = (i * 11 + 5) % 30 + 1, c = (i * 13 + 2) % 15 + 1, d = (i * 5 + 1) % 12 + 1;
        snprintf(expr_buf[i], sizeof expr_buf[i], "(%d+%d)*%d-(%d*%d+%d)+(%d+%d)*3",
                 (int)a, (int)b, (int)c, (int)d, (int)(c + 1), (int)a, (int)b, (int)d);
        exprs100[i] = (CStr){expr_buf[i], strlen(expr_buf[i])};
    }
    for (Int i = 0; i < 2000; ++i) {
        list_rand[i] = ((i + 1) * 73 + 19) % 199;
        snprintf(item_tag[i], sizeof item_tag[i], "item_%d", (int)(i % 17));
        items2k[i] = (W3Item){i, (i * 97 + 31) % 503, item_tag[i]};
        Int t = i % 6;
        gvals2k[i] = (W3GVal){t, false, 0, 0, "", 0};
        if (t == 1) gvals2k[i].b = (i % 2 == 0);
        else if (t == 2) gvals2k[i].a = i * 7;
        else if (t == 3) { snprintf(gval_str[i], sizeof gval_str[i], "str_%d", (int)(i % 31)); gvals2k[i].s = gval_str[i]; gvals2k[i].slen = strlen(gval_str[i]); }
        else if (t == 4) { snprintf(gval_str[i], sizeof gval_str[i], "p_%d", (int)(i % 19)); gvals2k[i].a = i; gvals2k[i].s = gval_str[i]; gvals2k[i].slen = strlen(gval_str[i]); }
        else if (t == 5) { snprintf(gval_str[i], sizeof gval_str[i], "n_%d", (int)(i % 23)); gvals2k[i].a = i; gvals2k[i].c = i * 3; gvals2k[i].s = gval_str[i]; gvals2k[i].slen = strlen(gval_str[i]); }
    }
    for (Int i = 0; i < 5000; ++i) {
        part_in[i] = (i * 41 + 7) % 5000;
        st_in[i] = (i * 79 + 17) % 5000;
    }
    for (Int i = 0; i < 2500; ++i) {
        poly_ints[i] = (i * 13 + 5) % 97;
        poly_nums[i] = ((i % 2 == 0) ? 1.5 : 0.5) + ((i % 5 == 0) ? 2.0 : 0.25);
        poly_pairs[i] = (W3Pair){i % 53, (i * 7) % 41};
        foldm_in[i] = (i * 23 + 7) % 997;
    }
    for (Int i = 0; i < 10000; ++i) {
        int64_t p = (int64_t)i * (int64_t)(-1640531535);
        hash_in[i] = ((Int)p) ^ (i * 31 + 17);
    }
    const char *chunk = "Hello_World_0123_\xc3\xa9\xc3\xa0\xc3\xbc_PureScript_";
    size_t clen = strlen(chunk);
    for (int i = 0; i < 63; ++i) memcpy(big_str_buf + i * clen, chunk, clen);
    big_str_buf[63 * clen] = '\0';
    if (regcomp(&rx_compiled, "([a-z]+)_([0-9]+)", REG_EXTENDED) != 0) {
        fputs("regcomp failed\n", stderr); exit(1);
    }

    cases[0].input.ints = (CArray){ops1k, 1000}; cases[0].input.seed = 42;
    cases[1].input.count = 1000;
    cases[2].input.tree = build_btree(9, 5);
    cases[3].input.ints = (CArray){seq1k, 1000}; cases[3].input.ok_lim = 2000; cases[3].input.fail_lim = 950;
    cases[4].input.count = 10000;
    cases[5].input.count = 10000;
    cases[6].input.pairsA = pairsA; cases[6].input.pairsA_count = 500;
    cases[6].input.pairsB = pairsB; cases[6].input.pairsB_count = 500;
    cases[6].input.strs = queries1k; cases[6].input.str_count = 1000;
    cases[7].input.comp_keys = comp_keys; cases[7].input.comp_keys_count = 1000;
    cases[8].input.ints = (CArray){setA, 1000}; cases[8].input.ints2 = (CArray){setB, 1000}; cases[8].input.ints3 = (CArray){setQ, 1000};
    cases[9].input.strs = exprs100; cases[9].input.str_count = 100;
    cases[10].input.count = 500; cases[10].input.adj = bfs_adj;
    cases[11].input.count = 10000;
    cases[12].input.ints = (CArray){list_rand, 2000};
    cases[13].input.items = items2k; cases[13].input.item_count = 2000;
    cases[14].input.ints = (CArray){part_in, 5000};
    cases[15].input.ints = (CArray){st_in, 5000};
    cases[16].input.gvals = gvals2k; cases[16].input.gval_count = 2000;
    cases[17].input.ints = (CArray){poly_ints, 2500}; cases[17].input.nums = poly_nums; cases[17].input.num_count = 2500; cases[17].input.pairs = poly_pairs; cases[17].input.pair_count = 2500;
    cases[18].input.count = 1000;
    cases[19].input.ints = (CArray){hash_in, 10000}; cases[19].input.seed = (Int)-2128831035;
    cases[20].input.big_str = (CStr){big_str_buf, 63 * clen};
    cases[21].input.strs = rx_strs; cases[21].input.str_count = 500; cases[21].input.rx = &rx_compiled;
    cases[22].input.ints = (CArray){foldm_in, 2500}; cases[22].input.count = 2500;
    cases[23].input.stages = stages500; cases[23].input.stage_count = 500;
}

__attribute__((noinline))
static const Wave3Input *opaque_input(const Wave3Input *input) {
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
        }
        puts("Verified all 24 C11 Wave-3 oracles.");
        return 0;
    }
    if (argc != 1) { fputs("Usage: benchmark [--verify]\n", stderr); return 2; }
    for (int warmup = 0; warmup < 3; ++warmup)
        for (size_t i = 0; i < CASE_COUNT; ++i) expect(&cases[i], invoke(&cases[i]));
    for (size_t i = 0; i < CASE_COUNT; ++i) bench(&cases[i]);
    return 0;
}
