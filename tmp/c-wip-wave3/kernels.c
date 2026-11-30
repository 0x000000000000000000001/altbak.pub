/* Idiomatic C11 reference kernels for the 24 Wave-3 benchmarks. */
#include "common.h"

static inline Int js_imul_double(Int a, Int b) {
    double p = (double)a * (double)b;
    uint64_t bits;
    memcpy(&bits, &p, sizeof bits);
    int exp = (int)((bits >> 52) & 0x7ffu) - 1023;
    if (exp < 0) return 0;
    uint64_t mant = (bits & ((UINT64_C(1) << 52) - 1)) | (UINT64_C(1) << 52);
    uint32_t u = 0;
    if (exp <= 52) u = (uint32_t)(mant >> (52 - exp));
    else if (exp < 84) u = (uint32_t)(mant << (exp - 52));
    return (bits >> 63) ? (Int)(-(int32_t)u) : (Int)u;
}

static inline uint32_t fnv1a_bytes(const char *s, size_t n) {
    uint32_t h = 2166136261u;
    for (size_t i = 0; i < n; ++i) h = (h ^ (uint8_t)s[i]) * 16777619u;
    return h;
}

/* 1. transformers/state-except-eval-1000 */
Int w3_transformers_state_except(const Wave3Input *in) {
    Int r0 = in->seed, r1 = in->seed + 1, acc = 0;
    for (size_t i = 0; i < in->ints.length; ++i) {
        Int op = in->ints.data[i];
        Int kind = op % 5;
        if (kind == 0) {
            Int nr0 = (r0 + op * 3 + 7) % 1000003;
            acc = (acc + r0) % 1000003;
            r0 = nr0;
        } else if (kind == 1) {
            Int nr1 = (r1 + r0 + 11) % 1000003;
            acc = (acc + r1) % 1000003;
            r1 = nr1;
        } else if (kind == 2) {
            r0 = (r0 * 3 + r1 + 1) % 1000003;
        } else if (kind == 3) {
            acc = (acc + (op % 15 == 3 ? 17 : op)) % 1000003;
        } else {
            Int t = r0;
            acc = (acc + r0 + r1) % 1000003;
            r0 = r1;
            r1 = t;
        }
    }
    return (acc + r0 * 7 + r1 * 13) % 1000003;
}

/* 2. transformers/reader-state-effect-1000 */
Int w3_transformers_reader_state_effect(const Wave3Input *in) {
    uint32_t st = 1, ref = 7;
    const uint32_t mul = 1103515245u, bias = 12345u, mask = 1048575u;
    for (Int i = 0; i < in->count; ++i) {
        st = (st * mul + bias + (uint32_t)i) & mask;
        if ((i & 3) == 0) ref = (ref + st) & mask;
    }
    return (Int)((st + ref) & mask);
}

/* 3. transformers/writer-tell-1000 */
static void collect_tree(const W3BTree *n, Int *out, size_t *len) {
    out[(*len)++] = n->v;
    if (!n->leaf) {
        collect_tree(n->l, out, len);
        collect_tree(n->r, out, len);
    }
}
Int w3_transformers_writer_tell(const Wave3Input *in) {
    Int *out = xmalloc3(2048, sizeof *out);
    size_t len = 0;
    collect_tree(in->tree, out, &len);
    Int acc = 0;
    for (size_t i = 0; i < len; ++i) acc = (acc * 31 + out[i]) % 1000003;
    free(out);
    return acc;
}

/* 4. either/traverse-either-1000 */
Int w3_either_traverse(const Wave3Input *in) {
    size_t n = in->ints.length;
    Int *buf = xmalloc3(n, sizeof *buf);
    bool ok1 = true;
    for (size_t i = 0; i < n; ++i) {
        if (in->ints.data[i] > in->ok_lim) { ok1 = false; break; }
        buf[i] = in->ints.data[i] * 3 + 1;
    }
    Int r1 = -1;
    if (ok1) {
        r1 = 0;
        for (size_t i = 0; i < n; ++i) r1 = (r1 + buf[i]) % 1000003;
    }
    bool ok2 = true;
    for (size_t i = 0; i < n; ++i) {
        if (in->ints.data[i] > in->fail_lim) { ok2 = false; break; }
    }
    free(buf);
    return r1 + (ok2 ? (Int)n : 77);
}

/* 5. tailrec/tailRecM-either-10000 */
Int w3_tailrec_either(const Wave3Input *in) {
    Int a = 1, b = 2;
    for (Int i = 0; i < in->count; ++i) {
        if (a < 0) return -1;
        Int na = (a + b + i) % 1000003;
        Int nb = (b * 3 + a + 1) % 1000003;
        a = na;
        b = nb;
    }
    return (a * 7 + b * 13) % 1000003;
}

/* 6. tailrec/tailRecM-effect-10000 */
Int w3_tailrec_effect(const Wave3Input *in) {
    Int v = 1;
    for (Int i = 0; i < in->count; ++i) v = (v * 3 + i + 7) % 1000003;
    return v;
}

/* 7. map/string-keys-1000 */
typedef struct {
    const char *k;
    size_t klen;
    Int v;
    bool used;
} StrMapSlot;

static void strmap_add(StrMapSlot *tab, size_t mask, const char *k, size_t klen, Int delta) {
    size_t idx = fnv1a_bytes(k, klen) & mask;
    for (;;) {
        if (!tab[idx].used) {
            tab[idx] = (StrMapSlot){k, klen, delta, true};
            return;
        }
        if (tab[idx].klen == klen && memcmp(tab[idx].k, k, klen) == 0) {
            tab[idx].v += delta;
            return;
        }
        idx = (idx + 1) & mask;
    }
}
static Int strmap_get(const StrMapSlot *tab, size_t mask, const char *k, size_t klen) {
    size_t idx = fnv1a_bytes(k, klen) & mask;
    for (;;) {
        if (!tab[idx].used) return 0;
        if (tab[idx].klen == klen && memcmp(tab[idx].k, k, klen) == 0) return tab[idx].v;
        idx = (idx + 1) & mask;
    }
}
Int w3_map_string_keys(const Wave3Input *in) {
    const size_t cap = 2048, mask = cap - 1;
    StrMapSlot *tab = calloc(cap, sizeof *tab);
    for (size_t i = 0; i < in->pairsA_count; ++i)
        strmap_add(tab, mask, in->pairsA[i].k, in->pairsA[i].klen, in->pairsA[i].v);
    for (size_t i = 0; i < in->pairsB_count; ++i)
        strmap_add(tab, mask, in->pairsB[i].k, in->pairsB[i].klen, in->pairsB[i].v);
    StrMapSlot *filt = calloc(cap, sizeof *filt);
    Int foldSum = 0;
    for (size_t i = 0; i < cap; ++i) {
        if (tab[i].used && tab[i].klen >= 5 && (tab[i].v & 1) == 1) {
            strmap_add(filt, mask, tab[i].k, tab[i].klen, tab[i].v);
            foldSum = (foldSum + (Int)tab[i].klen + tab[i].v) % 1000003;
        }
    }
    Int hitSum = 0;
    for (size_t i = 0; i < in->str_count; ++i)
        hitSum += strmap_get(filt, mask, in->strs[i].data, in->strs[i].length);
    free(tab);
    free(filt);
    return (hitSum + foldSum) % 1000003;
}

/* 8. map/composite-key-1000 */
typedef struct {
    Int a;
    const char *b;
    size_t blen;
    Int v;
    uint8_t state; /* 0 empty, 1 full, 2 deleted */
} CompSlot;

static inline uint32_t hash_comp(Int a, const char *b, size_t blen) {
    return (uint32_t)a * 2654435761u ^ fnv1a_bytes(b, blen);
}
static CompSlot *comp_find(CompSlot *tab, size_t mask, Int a, const char *b, size_t blen, bool insert) {
    size_t idx = hash_comp(a, b, blen) & mask;
    size_t first_del = SIZE_MAX;
    for (;;) {
        if (tab[idx].state == 0) {
            if (!insert) return NULL;
            size_t t = first_del != SIZE_MAX ? first_del : idx;
            tab[t] = (CompSlot){a, b, blen, 0, 1};
            return &tab[t];
        }
        if (tab[idx].state == 1 && tab[idx].a == a && tab[idx].blen == blen && memcmp(tab[idx].b, b, blen) == 0)
            return &tab[idx];
        if (tab[idx].state == 2 && first_del == SIZE_MAX) first_del = idx;
        idx = (idx + 1) & mask;
    }
}
Int w3_map_composite_key(const Wave3Input *in) {
    const size_t cap = 2048, mask = cap - 1;
    CompSlot *tab = calloc(cap, sizeof *tab);
    for (size_t i = 0; i < in->comp_keys_count; ++i) {
        CompSlot *s = comp_find(tab, mask, in->comp_keys[i].a, in->comp_keys[i].b, in->comp_keys[i].blen, true);
        s->v++;
    }
    size_t delN = in->comp_keys_count < 200 ? in->comp_keys_count : 200;
    for (size_t i = 0; i < delN; ++i) {
        CompSlot *s = comp_find(tab, mask, in->comp_keys[i].a, in->comp_keys[i].b, in->comp_keys[i].blen, false);
        if (s && s->v % 3 == 0) s->state = 2;
    }
    Int hitSum = 0;
    for (size_t i = 0; i < in->comp_keys_count; ++i) {
        CompSlot *s = comp_find(tab, mask, in->comp_keys[i].a, in->comp_keys[i].b, in->comp_keys[i].blen, false);
        if (s) hitSum += s->v;
    }
    Int foldSum = 0;
    for (size_t i = 0; i < cap; ++i) {
        if (tab[i].state == 1) foldSum = (foldSum + tab[i].a * 7 + tab[i].v) % 1000003;
    }
    free(tab);
    return (hitSum + foldSum) % 1000003;
}

/* 9. set/ops-1000 */
Int w3_set_ops(const Wave3Input *in) {
    uint8_t sa[2200] = {0}, sb[2200] = {0};
    for (size_t i = 0; i < in->ints.length; ++i) sa[in->ints.data[i]] = 1;
    for (size_t i = 0; i < in->ints2.length; ++i) sb[in->ints2.data[i]] = 1;
    Int suSize = 0, s1 = 0, s2 = 0;
    for (Int x = 0; x < 2200; ++x) {
        if (sa[x] | sb[x]) suSize++;
        if (sa[x]) {
            if (sb[x]) s1 = (s1 + x) % 1000003;
            else s2 = (s2 + x) % 1000003;
        }
    }
    Int hits = 0;
    for (size_t i = 0; i < in->ints3.length; ++i) {
        Int x = in->ints3.data[i];
        if (sa[x] | sb[x]) hits++;
    }
    return (hits * 13 + s1 + s2 + suSize) % 1000003;
}

/* 10. parser/combinator-expr-100 */
typedef struct { const char *s; size_t pos, len; } ExprP;
static Int ep_expr(ExprP *p);
static Int ep_atom(ExprP *p) {
    if (p->pos < p->len && p->s[p->pos] == '(') {
        p->pos++;
        Int v = ep_expr(p);
        if (p->pos < p->len && p->s[p->pos] == ')') p->pos++;
        return v;
    }
    Int v = 0;
    while (p->pos < p->len && p->s[p->pos] >= '0' && p->s[p->pos] <= '9') {
        v = v * 10 + (p->s[p->pos++] - '0');
    }
    return v;
}
static Int ep_term(ExprP *p) {
    Int v = ep_atom(p);
    while (p->pos < p->len && p->s[p->pos] == '*') { p->pos++; v *= ep_atom(p); }
    return v;
}
static Int ep_expr(ExprP *p) {
    Int v = ep_term(p);
    while (p->pos < p->len) {
        if (p->s[p->pos] == '+') { p->pos++; v += ep_term(p); }
        else if (p->s[p->pos] == '-') { p->pos++; v -= ep_term(p); }
        else break;
    }
    return v;
}
Int w3_parser_combinator_expr(const Wave3Input *in) {
    Int acc = 0;
    for (size_t i = 0; i < in->str_count; ++i) {
        ExprP p = {in->strs[i].data, 0, in->strs[i].length};
        Int v = ep_expr(&p);
        acc = ((acc + v + 1000003) % 1000003 + 1000003) % 1000003;
    }
    return acc;
}

/* 11. graph/bfs-topo-500 */
Int w3_graph_bfs_topo(const Wave3Input *in) {
    Int n = in->count;
    uint8_t *vis = calloc((size_t)n, 1);
    Int *qNode = xmalloc3((size_t)n, sizeof *qNode);
    Int *qDepth = xmalloc3((size_t)n, sizeof *qDepth);
    Int head = 0, tail = 0, acc = 0;
    vis[0] = 1; qNode[tail] = 0; qDepth[tail] = 0; tail++;
    while (head < tail) {
        Int node = qNode[head], depth = qDepth[head];
        head++;
        const Int *nbr = &in->adj[node * 3];
        for (int k = 0; k < 3; ++k) {
            Int nxt = nbr[k];
            if (!vis[nxt]) {
                vis[nxt] = 1;
                qNode[tail] = nxt; qDepth[tail] = depth + 1; tail++;
            }
        }
        acc = (acc + node * 17 + depth * 31) % 1000003;
    }
    free(vis); free(qNode); free(qDepth);
    return acc;
}

/* 12. list/pipeline-10000 */
Int w3_list_pipeline(const Wave3Input *in) {
    size_t m = (size_t)(in->count / 2);
    Int *arr = xmalloc3(m, sizeof *arr);
    for (size_t i = 0; i < m; ++i) arr[i] = ((Int)((i + 1) * 6 + 1)) % 1000003;
    Int acc = 0;
    for (size_t i = 0; i < m; ++i) acc = (acc + (arr[i] + arr[m - 1 - i]) % 1000003) % 1000003;
    free(arr);
    return acc;
}

/* 13. list/sort-groupby-2000 */
static int cmp_int_asc(const void *a, const void *b) {
    Int x = *(const Int *)a, y = *(const Int *)b;
    return (x > y) - (x < y);
}
Int w3_list_sort_groupby(const Wave3Input *in) {
    size_t n = in->ints.length;
    Int *buf = xmalloc3(n, sizeof *buf);
    memcpy(buf, in->ints.data, n * sizeof *buf);
    qsort(buf, n, sizeof *buf, cmp_int_asc);
    Int acc = 0;
    for (size_t i = 0; i < n;) {
        Int v = buf[i];
        size_t j = i + 1;
        while (j < n && buf[j] == v) j++;
        acc = (acc * 31 + v * (Int)(j - i)) % 1000003;
        i = j;
    }
    free(buf);
    return acc;
}

/* 14. array/sortWith-records-2000 */
static int cmp_item_stable(const void *a, const void *b) {
    const W3Item *x = (const W3Item *)a, *y = (const W3Item *)b;
    if (x->score != y->score) return (x->score > y->score) - (x->score < y->score);
    return (x->id > y->id) - (x->id < y->id);
}
Int w3_array_sortwith_records(const Wave3Input *in) {
    size_t n = in->item_count;
    W3Item *buf = xmalloc3(n, sizeof *buf);
    memcpy(buf, in->items, n * sizeof *buf);
    qsort(buf, n, sizeof *buf, cmp_item_stable);
    Int acc = 0;
    for (size_t i = 0; i < n; ++i)
        acc = (acc + (Int)(i + 1) * (buf[i].score + 1) + buf[i].id) % 1000003;
    free(buf);
    return acc;
}

/* 15. array/partition-span-5000 */
Int w3_array_partition_span(const Wave3Input *in) {
    Int s1 = 0, yesIdx = 0, s2 = 0, restLen = 0;
    bool spanOpen = true;
    for (size_t i = 0; i < in->ints.length; ++i) {
        Int x = in->ints.data[i];
        if (x % 3 == 0) {
            s1 = (s1 + (x + yesIdx * 2) % 1000003) % 1000003;
            yesIdx++;
        } else if (spanOpen && x < 4500) {
            s2 = (s2 + x) % 1000003;
        } else {
            spanOpen = false;
            restLen++;
        }
    }
    return (s1 + s2 + restLen) % 1000003;
}

/* 16. array/st-splice-sort-5000 */
static void c_splice(Int **arr, size_t *len, size_t *cap, int start, int del, const Int *ins, size_t ins_n) {
    int n = (int)*len;
    if (start < 0) { start += n; if (start < 0) start = 0; }
    else if (start > n) start = n;
    if (del < 0) del = 0;
    else if (del > n - start) del = n - start;
    size_t new_len = (size_t)(n - del) + ins_n;
    if (new_len > *cap) {
        *cap = new_len * 2;
        *arr = realloc(*arr, *cap * sizeof **arr);
    }
    Int *a = *arr;
    memmove(a + start + ins_n, a + start + del, (size_t)(n - start - del) * sizeof *a);
    if (ins_n) memcpy(a + start, ins, ins_n * sizeof *a);
    *len = new_len;
}
Int w3_array_st_splice_sort(const Wave3Input *in) {
    size_t len = in->ints.length, cap = len + 128;
    Int *st = xmalloc3(cap, sizeof *st);
    memcpy(st, in->ints.data, len * sizeof *st);
    for (Int i = 0; i < 50; ++i) {
        Int idx = i * 50;
        Int ins[3] = {idx + 1, idx + 2, idx + 3};
        c_splice(&st, &len, &cap, idx, 2, ins, 3);
    }
    Int ins2[2] = {999, 998};
    c_splice(&st, &len, &cap, -5, 2, ins2, 2);
    Int ins3[1] = {777};
    c_splice(&st, &len, &cap, 999999, 5, ins3, 1);
    for (Int i = 0; i < 500; ++i) st[i * 7] = (i * 53 + 11) % 1000;
    st[len++] = 42;
    qsort(st, len, sizeof *st, cmp_int_asc);
    Int acc = 0;
    for (size_t i = 0; i < len; ++i) acc = (acc * 3 + st[i]) % 1000003;
    free(st);
    return acc;
}

/* 17. typeclass/generic-eq-ord-show-2000 */
Int w3_typeclass_generic(const Wave3Input *in) {
    Int acc = 0;
    char buf[64];
    for (size_t i = 0; i + 1 < in->gval_count; ++i) {
        const W3GVal *x = &in->gvals[i], *y = &in->gvals[i + 1];
        int c = x->tag - y->tag;
        if (c == 0) {
            if (x->tag == 1) c = (int)x->b - (int)y->b;
            else if (x->tag == 2) c = (x->a > y->a) - (x->a < y->a);
            else if (x->tag == 3) c = strcmp(x->s, y->s);
            else if (x->tag == 4) c = x->a != y->a ? ((x->a > y->a) - (x->a < y->a)) : strcmp(x->s, y->s);
            else if (x->tag == 5) {
                if (x->a != y->a) c = (x->a > y->a) - (x->a < y->a);
                else if ((c = strcmp(x->s, y->s)) == 0) c = (x->c > y->c) - (x->c < y->c);
            }
        }
        Int eqBit = c == 0 ? 1 : 0;
        Int cmpBit = c < 0 ? 2 : (c == 0 ? 3 : 5);
        Int showLen = 0;
        if ((i & 3) == 0) {
            if (x->tag == 0) showLen = 5;
            else if (x->tag == 1) showLen = x->b ? 12 : 13;
            else if (x->tag == 2) showLen = snprintf(buf, sizeof buf, "(GInt %d)", (int)x->a);
            else if (x->tag == 3) showLen = 9 + (Int)x->slen;
            else if (x->tag == 4) showLen = snprintf(buf, sizeof buf, "(GPair %d \"%s\")", (int)x->a, x->s);
            else showLen = snprintf(buf, sizeof buf, "(GNode %d \"%s\" %d)", (int)x->a, x->s, (int)x->c);
        }
        acc = (acc + eqBit + cmpBit + showLen) % 1000003;
    }
    return acc;
}

/* 18. typeclass/polymorphic-dispatch-10000 */
Int w3_typeclass_poly_dispatch(const Wave3Input *in) {
    Int s1 = 0, s3 = 0, sx = 0, sy = 0;
    double s2 = 0.0;
    for (size_t i = 0; i < in->ints.length; ++i) {
        s1 += in->ints.data[i];
        s2 += in->nums[i];
        s3 += in->ints.data[i];
        sx = (sx + in->pairs[i].x) % 1000003;
        sy = (sy + in->pairs[i].y) % 1000003;
    }
    return ((s1 % 1000003) + ((Int)floor(s2) % 1000003) + (s3 % 1000003) + ((sx + sy) % 1000003)) % 1000003;
}

/* 19. record/builder-rowops-1000 */
typedef struct { Int a; const char *b; Int count; Int extra; const char *tag; } BuiltRec;
Int w3_record_builder_rowops(const Wave3Input *in) {
    Int acc = 0;
    for (Int i = 0; i < in->count; ++i) {
        BuiltRec built = {10 + i, "alpha", 99, i * 3 + 1, "v1"};
        BuiltRec exp = {10 + i, "alpha", 99, i * 3 + 1, "v1"};
        Int eq = (built.a == exp.a && strcmp(built.b, exp.b) == 0 && built.count == exp.count
                  && built.extra == exp.extra && strcmp(built.tag, exp.tag) == 0) ? 1 : 0;
        acc = (acc + built.a + built.extra + eq) % 1000003;
    }
    return acc;
}

/* 20. int/bits-hash-10000 */
Int w3_int_bits_hash(const Wave3Input *in) {
    Int h = in->seed;
    for (size_t i = 0; i < in->ints.length; ++i) {
        Int h1 = js_imul_double(h ^ in->ints.data[i], 16777619);
        Int h2 = (Int)(((uint32_t)h1 << 13) | ((uint32_t)h1 >> 19));
        h = (js_imul_double(h2, 5) + 386429219) ^ (Int)((uint32_t)h2 >> 16);
    }
    return h & 2147483647;
}

/* 21. string/char-enum-fold-2000 */
Int w3_string_char_enum_fold(const Wave3Input *in) {
    const uint8_t *s = (const uint8_t *)in->big_str.data;
    size_t n = in->big_str.length;
    Int hash = 0, cuLen = 0;
    for (size_t i = 0; i < n;) {
        uint32_t cp;
        if (s[i] < 0x80) { cp = s[i++]; }
        else if ((s[i] & 0xE0) == 0xC0) { cp = ((uint32_t)(s[i] & 0x1F) << 6) | (s[i+1] & 0x3F); i += 2; }
        else { cp = ((uint32_t)(s[i] & 0x0F) << 12) | ((uint32_t)(s[i+1] & 0x3F) << 6) | (s[i+2] & 0x3F); i += 3; }
        if (cp >= 97 && cp <= 122) cp -= 32;
        else if (cp >= 65 && cp <= 90) cp += 32;
        else if (cp >= 224 && cp <= 246) cp -= 32;
        hash = (hash * 31 + (Int)cp) % 1000003;
        cuLen++;
    }
    return (hash + cuLen) % 1000003;
}

/* 22. string/regex-replace-fn-500 */
Int w3_string_regex_replace_fn(const Wave3Input *in) {
    Int acc = 0;
    char out[256];
    for (size_t i = 0; i < in->str_count; ++i) {
        const char *s = in->strs[i].data;
        size_t pos = 0, olen = 0;
        regmatch_t pm[3];
        while (regexec(in->rx, s + pos, 3, pm, 0) == 0) {
            size_t pre = (size_t)pm[0].rm_so;
            memcpy(out + olen, s + pos, pre); olen += pre;
            out[olen++] = '[';
            size_t klen = (size_t)(pm[1].rm_eo - pm[1].rm_so);
            memcpy(out + olen, s + pos + pm[1].rm_so, klen); olen += klen;
            out[olen++] = ':';
            size_t vlen = (size_t)(pm[2].rm_eo - pm[2].rm_so);
            memcpy(out + olen, s + pos + pm[2].rm_so, vlen); olen += vlen;
            out[olen++] = ']';
            pos += (size_t)pm[0].rm_eo;
        }
        size_t tail = in->strs[i].length - pos;
        memcpy(out + olen, s + pos, tail); olen += tail;
        acc = (acc + (Int)olen) % 1000003;
    }
    return acc;
}

/* 23. foldable/foldM-effect-5000 */
Int w3_foldable_foldm_effect(const Wave3Input *in) {
    Int ref = 0;
    for (Int i = 0; i < in->count; ++i) ref = (ref + i * 3) % 1000003;
    for (size_t i = 0; i < in->ints.length; ++i) ref = (ref + in->ints.data[i]) % 1000003;
    Int eRes = 0;
    for (size_t i = 0; i < in->ints.length; ++i) {
        if (in->ints.data[i] < 0) { eRes = -1; break; }
        eRes = (eRes + in->ints.data[i] * 5) % 1000003;
    }
    Int effRes = 0, r17 = ref % 17;
    for (size_t i = 0; i < in->ints.length; ++i)
        effRes = (effRes + in->ints.data[i] + r17) % 1000003;
    return (eRes + effRes + ref) % 1000003;
}

/* 24. closures/compose-chain-5000 */
Int w3_closures_compose_chain(const Wave3Input *in) {
    Int acc = 7;
    for (Int k = 10; k > 0; --k) {
        Int x = acc + k;
        for (size_t i = 0; i < in->stage_count; ++i) {
            const W3Stage *s = &in->stages[i];
            x = ((x * s->a + s->b) ^ s->c) & 1048575;
        }
        acc = (acc + x) % 1000003;
    }
    return acc;
}
