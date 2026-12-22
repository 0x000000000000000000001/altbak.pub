#ifndef POLYPURS_C_WIP_WAVE3_COMMON_H
#define POLYPURS_C_WIP_WAVE3_COMMON_H

#include <math.h>
#include <regex.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef int32_t Int;

typedef struct {
    const Int *data;
    size_t length;
} CArray;

typedef struct {
    const char *data;
    size_t length;
} CStr;

typedef struct W3BTree {
    bool leaf;
    Int v;
    struct W3BTree *l;
    struct W3BTree *r;
} W3BTree;

typedef struct {
    const char *k;
    size_t klen;
    Int v;
} W3StrIntPair;

typedef struct {
    Int a;
    const char *b;
    size_t blen;
} W3CompKey;

typedef struct {
    Int id;
    Int score;
    const char *tag;
} W3Item;

typedef struct {
    Int tag;
    bool b;
    Int a;
    Int c;
    const char *s;
    size_t slen;
} W3GVal;

typedef struct {
    Int x;
    Int y;
} W3Pair;

typedef struct {
    Int a;
    Int b;
    Int c;
} W3Stage;

typedef struct {
    Int count;
    Int seed;
    Int ok_lim;
    Int fail_lim;
    CArray ints;
    CArray ints2;
    CArray ints3;
    const double *nums;
    size_t num_count;
    const CStr *strs;
    size_t str_count;
    const W3BTree *tree;
    const W3StrIntPair *pairsA;
    size_t pairsA_count;
    const W3StrIntPair *pairsB;
    size_t pairsB_count;
    const W3CompKey *comp_keys;
    size_t comp_keys_count;
    const Int *adj;
    const W3Item *items;
    size_t item_count;
    const W3GVal *gvals;
    size_t gval_count;
    const W3Pair *pairs;
    size_t pair_count;
    const W3Stage *stages;
    size_t stage_count;
    CStr big_str;
    const regex_t *rx;
} Wave3Input;

typedef Int (*Wave3Action)(const Wave3Input *);

static inline void *xmalloc3(size_t n, size_t sz) {
    if (sz && n > SIZE_MAX / sz) { fputs("Allocation overflow\n", stderr); exit(1); }
    void *p = malloc(n * sz);
    if (!p && n && sz) { perror("malloc"); exit(1); }
    return p;
}

Int w3_transformers_state_except(const Wave3Input *);
Int w3_transformers_reader_state_effect(const Wave3Input *);
Int w3_transformers_writer_tell(const Wave3Input *);
Int w3_either_traverse(const Wave3Input *);
Int w3_tailrec_either(const Wave3Input *);
Int w3_tailrec_effect(const Wave3Input *);
Int w3_map_string_keys(const Wave3Input *);
Int w3_map_composite_key(const Wave3Input *);
Int w3_set_ops(const Wave3Input *);
Int w3_parser_combinator_expr(const Wave3Input *);
Int w3_graph_bfs_topo(const Wave3Input *);
Int w3_list_pipeline(const Wave3Input *);
Int w3_list_sort_groupby(const Wave3Input *);
Int w3_array_sortwith_records(const Wave3Input *);
Int w3_array_partition_span(const Wave3Input *);
Int w3_array_st_splice_sort(const Wave3Input *);
Int w3_typeclass_generic(const Wave3Input *);
Int w3_typeclass_poly_dispatch(const Wave3Input *);
Int w3_record_builder_rowops(const Wave3Input *);
Int w3_int_bits_hash(const Wave3Input *);
Int w3_string_char_enum_fold(const Wave3Input *);
Int w3_string_regex_replace_fn(const Wave3Input *);
Int w3_foldable_foldm_effect(const Wave3Input *);
Int w3_closures_compose_chain(const Wave3Input *);

#endif
