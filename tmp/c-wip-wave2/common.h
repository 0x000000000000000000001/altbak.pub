#ifndef POLYPURS_C_WIP_WAVE2_COMMON_H
#define POLYPURS_C_WIP_WAVE2_COMMON_H

#include <math.h>
#include <regex.h>
#include <setjmp.h>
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
    uint8_t tag;
    Int a, b, c;
} COp;

typedef struct {
    const char *key;
    size_t key_len;
    Int val;
} CKV;

typedef struct {
    const char *data;
    size_t length;
} CStr;

typedef struct {
    uint8_t tag;
    Int a, b, c;
} CAstNode;

typedef struct {
    Int count;
    Int extra;
    CArray left, right;
    const CArray *chunks;
    size_t chunk_count;
    const COp *ops;
    size_t op_count;
    const CKV *kvs;
    size_t kv_count;
    const CKV *kvs2;
    size_t kv2_count;
    const CStr *strs;
    size_t str_count;
    CStr text;
    CStr pat;
    CStr rep;
    const regex_t *regex;
    const Int *keys;
    const Int *vals;
    const Int *queries;
    const Int *deletes;
    size_t del_count;
    const CAstNode *ast;
    size_t ast_count;
    Int ast_root;
} WipInput;

typedef Int (*WipAction)(const WipInput *);

static inline void *xmalloc(size_t n, size_t sz) {
    if (sz && n > SIZE_MAX / sz) { fputs("Allocation overflow\n", stderr); exit(1); }
    void *p = malloc(n * sz);
    if (!p && n && sz) { perror("malloc"); exit(1); }
    return p;
}

static inline void *xcalloc(size_t n, size_t sz) {
    void *p = calloc(n, sz);
    if (!p && n && sz) { perror("calloc"); exit(1); }
    return p;
}

/* Group 1 & 2 */
Int wip_pure_pattern_match(const WipInput *);
Int wip_pure_mutual_rec(const WipInput *);
Int wip_pure_ackermann_cps(const WipInput *);
Int wip_pure_list_cons(const WipInput *);
Int wip_array_map_maybe(const WipInput *);
Int wip_array_concat_100x100(const WipInput *);
Int wip_array_zip_unzip(const WipInput *);
Int wip_array_st_push(const WipInput *);
Int wip_st_array_peek_poke(const WipInput *);

/* Group 3 & 4 */
Int wip_fo_from_foldable(const WipInput *);
Int wip_fo_lookup_loop(const WipInput *);
Int wip_fo_union(const WipInput *);
Int wip_fo_map_filter(const WipInput *);
Int wip_str_uncons_count_prefix(const WipInput *);
Int wip_str_replace_all(const WipInput *);
Int wip_str_to_lower(const WipInput *);
Int wip_str_show_escapes(const WipInput *);
Int wip_str_regex_tokenize(const WipInput *);

/* Group 5, 6, 7 & 8 */
Int wip_foldable_traverse_effect(const WipInput *);
Int wip_foldable_foldmap_string(const WipInput *);
Int wip_unfoldable_unfoldr_range(const WipInput *);
Int wip_exceptions_try_loop(const WipInput *);
Int wip_exceptions_throw_catch_loop(const WipInput *);
Int wip_int_from_string_loop(const WipInput *);
Int wip_number_math_chain(const WipInput *);
Int wip_record_merge_show(const WipInput *);
Int wip_map_ordered_ops(const WipInput *);
Int wip_ast_rewrite(const WipInput *);

#endif
