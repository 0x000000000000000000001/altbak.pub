#ifndef POLYPURS_C_WIP_WAVE2B_COMMON_H
#define POLYPURS_C_WIP_WAVE2B_COMMON_H

#include <errno.h>
#include <math.h>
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

typedef struct {
    Int count;
    Int target1, target2;
    CArray ints;
    const double *nums;
    size_t num_count;
    const CStr *strs;
    size_t str_count;
    const uint32_t *cps;
    size_t cp_count;
    Int (*fn5)(Int, Int, Int, Int, Int);
} Wip2bInput;

typedef Int (*Wip2bAction)(const Wip2bInput *);

static inline void *xmalloc2b(size_t n, size_t sz) {
    if (sz && n > SIZE_MAX / sz) { fputs("Allocation overflow\n", stderr); exit(1); }
    void *p = malloc(n * sz);
    if (!p && n && sz) { perror("malloc"); exit(1); }
    return p;
}

Int wip2b_enum_from_to(const Wip2bInput *);
Int wip2b_functions_curried5(const Wip2bInput *);
Int wip2b_functions_uncurried5(const Wip2bInput *);
Int wip2b_number_from_string(const Wip2bInput *);
Int wip2b_number_show(const Wip2bInput *);
Int wip2b_foldable_find_last(const Wip2bInput *);
Int wip2b_foldable_traverse_with_index(const Wip2bInput *);
Int wip2b_array_nub(const Wip2bInput *);
Int wip2b_string_sort(const Wip2bInput *);
Int wip2b_string_from_cp_array(const Wip2bInput *);
Int wip2b_lazy_chain(const Wip2bInput *);

#endif
