#include "common.h"
#include <errno.h>
#include <limits.h>

static Int weighted_checksum_misc(const Int *arr, size_t n) {
    Int total = 0;
    for (size_t i = 0; i < n; ++i) {
        total += (Int)(1 + (i & 1u)) * arr[i];
    }
    return total;
}

Int wip_foldable_traverse_effect(const WipInput *in) {
    size_t n = in->left.length;
    Int *out = (Int *)xmalloc(n, sizeof(Int));
    Int acc = 0;
    for (size_t i = 0; i < n; ++i) {
        acc += in->left.data[i];
        out[i] = acc;
    }
    Int res = weighted_checksum_misc(out, n);
    free(out);
    return res;
}

Int wip_foldable_foldmap_string(const WipInput *in) {
    size_t n = in->left.length;
    char *buf = (char *)xmalloc(n * 16 + 1, 1);
    size_t pos = 0;
    for (size_t i = 0; i < n; ++i) {
        int written = snprintf(buf + pos, 16, "%d,", (int)in->left.data[i]);
        pos += (size_t)written;
    }
    Int total = 0;
    for (size_t i = 0; i < pos; ++i) total += (uint8_t)buf[i];
    free(buf);
    return total;
}

Int wip_unfoldable_unfoldr_range(const WipInput *in) {
    size_t n = (size_t)in->count;
    Int *arr = (Int *)xmalloc(n, sizeof(Int));
    for (size_t i = 0; i < n; ++i) arr[i] = (Int)(i + 1);
    Int res = weighted_checksum_misc(arr, n);
    free(arr);
    return res;
}

__attribute__((noinline))
static Int try_body(Int acc, Int i, jmp_buf *env) {
    (void)env;
    return acc + i;
}

Int wip_exceptions_try_loop(const WipInput *in) {
    volatile Int acc = 0;
    Int n = in->count;
    for (Int i = 1; i <= n; ++i) {
        jmp_buf env;
        if (setjmp(env) == 0) {
            acc = try_body(acc, i, &env);
        }
    }
    return acc;
}

static const char *volatile thrown_msg = NULL;

__attribute__((noinline))
static void throw_boom(jmp_buf *env, const char *msg) {
    thrown_msg = msg;
    longjmp(*env, 1);
}

Int wip_exceptions_throw_catch_loop(const WipInput *in) {
    volatile Int acc = 0;
    Int n = in->count;
    for (Int i = 1; i <= n; ++i) {
        jmp_buf env;
        if (setjmp(env) == 0) {
            throw_boom(&env, "boom");
        } else {
            acc = acc + i + (Int)strlen(thrown_msg);
        }
    }
    return acc;
}

Int wip_int_from_string_loop(const WipInput *in) {
    Int acc = 0;
    for (size_t i = 0; i < in->str_count; ++i) {
        const char *s = in->strs[i].data;
        if (*s == '\0' || *s == ' ' || *s == '\t') { acc -= 1; continue; }
        char *end = NULL;
        errno = 0;
        long v = strtol(s, &end, 10);
        if (errno == 0 && end > s && *end == '\0' && v >= INT32_MIN && v <= INT32_MAX) {
            acc += (Int)v;
        } else {
            acc -= 1;
        }
    }
    return acc;
}

Int wip_number_math_chain(const WipInput *in) {
    double acc = 0.0;
    Int n = in->count;
    for (Int i = 0; i < n; ++i) {
        double x = (double)i * 0.001 + 1.0;
        acc += sqrt(fabs(sin(x)) + fabs(cos(x)) + 1.0);
    }
    return (Int)floor(acc * 100.0);
}

Int wip_record_merge_show(const WipInput *in) {
    Int acc = 0;
    Int n = in->count;
    char buf[128];
    for (Int i = 0; i < n; ++i) {
        struct { Int a; const char *b; bool c; Int d; const char *e; Int f; } m = {
            1 + i, "hello", true, 42, "world", 7 + i
        };
        int len = snprintf(buf, sizeof buf,
            "{ a: %d, b: \"%s\", c: %s, d: %d, e: \"%s\", f: %d }",
            (int)m.a, m.b, m.c ? "true" : "false", (int)m.d, m.e, (int)m.f);
        acc += (Int)len;
    }
    return acc;
}

/* Idiomatic C11 AVL ordered map (pool-allocated per timed invocation). */
typedef struct AvlNode {
    Int k, v;
    int8_t h;
    struct AvlNode *l, *r;
} AvlNode;

static inline int8_t avl_h(const AvlNode *t) { return t ? t->h : 0; }
static inline void avl_upd(AvlNode *t) {
    int8_t hl = avl_h(t->l), hr = avl_h(t->r);
    t->h = (int8_t)((hl > hr ? hl : hr) + 1);
}
static AvlNode *avl_rotR(AvlNode *y) {
    AvlNode *x = y->l;
    y->l = x->r;
    x->r = y;
    avl_upd(y);
    avl_upd(x);
    return x;
}
static AvlNode *avl_rotL(AvlNode *x) {
    AvlNode *y = x->r;
    x->r = y->l;
    y->l = x;
    avl_upd(x);
    avl_upd(y);
    return y;
}
static AvlNode *avl_bal(AvlNode *t) {
    avl_upd(t);
    int d = avl_h(t->l) - avl_h(t->r);
    if (d > 1) {
        if (avl_h(t->l->l) < avl_h(t->l->r)) t->l = avl_rotL(t->l);
        return avl_rotR(t);
    }
    if (d < -1) {
        if (avl_h(t->r->r) < avl_h(t->r->l)) t->r = avl_rotR(t->r);
        return avl_rotL(t);
    }
    return t;
}
static AvlNode *avl_ins(AvlNode *t, Int k, Int v, AvlNode *pool, size_t *next) {
    if (!t) {
        AvlNode *nd = &pool[(*next)++];
        nd->k = k; nd->v = v; nd->h = 1; nd->l = NULL; nd->r = NULL;
        return nd;
    }
    if (k < t->k) t->l = avl_ins(t->l, k, v, pool, next);
    else if (k > t->k) t->r = avl_ins(t->r, k, v, pool, next);
    else { t->v = v; return t; }
    return avl_bal(t);
}
static AvlNode *avl_pop_min(AvlNode *t, AvlNode **out_min) {
    if (!t->l) { *out_min = t; return t->r; }
    t->l = avl_pop_min(t->l, out_min);
    return avl_bal(t);
}
static AvlNode *avl_del(AvlNode *t, Int k) {
    if (!t) return NULL;
    if (k < t->k) t->l = avl_del(t->l, k);
    else if (k > t->k) t->r = avl_del(t->r, k);
    else {
        if (!t->l) return t->r;
        if (!t->r) return t->l;
        AvlNode *mn = NULL;
        AvlNode *nr = avl_pop_min(t->r, &mn);
        mn->l = t->l;
        mn->r = nr;
        return avl_bal(mn);
    }
    return avl_bal(t);
}
static void avl_sum_size(const AvlNode *t, Int *sum, Int *cnt) {
    if (!t) return;
    avl_sum_size(t->l, sum, cnt);
    *sum += t->v;
    *cnt += 1;
    avl_sum_size(t->r, sum, cnt);
}

Int wip_map_ordered_ops(const WipInput *in) {
    size_t n = (size_t)in->count;
    AvlNode *pool = (AvlNode *)xmalloc(n, sizeof(AvlNode));
    size_t next = 0;
    AvlNode *root = NULL;
    for (size_t i = 0; i < n; ++i) root = avl_ins(root, in->keys[i], in->vals[i], pool, &next);
    Int lsum = 0;
    for (size_t i = 0; i < n; ++i) {
        Int k = in->queries[i];
        const AvlNode *cur = root;
        while (cur) {
            if (k < cur->k) cur = cur->l;
            else if (k > cur->k) cur = cur->r;
            else { lsum += cur->v; break; }
        }
    }
    for (size_t i = 0; i < in->del_count; ++i) root = avl_del(root, in->deletes[i]);
    Int rsum = 0, sz = 0;
    avl_sum_size(root, &rsum, &sz);
    free(pool);
    return lsum + rsum + sz;
}

typedef struct {
    CAstNode *data;
    size_t len;
    size_t cap;
} AstBuf;

static Int ast_emit(AstBuf *b, uint8_t tag, Int x, Int y, Int z) {
    if (b->len == b->cap) {
        b->cap *= 2;
        CAstNode *next = (CAstNode *)realloc(b->data, b->cap * sizeof(CAstNode));
        if (!next) { perror("realloc"); exit(1); }
        b->data = next;
    }
    Int id = (Int)b->len++;
    b->data[id] = (CAstNode){ tag, x, y, z };
    return id;
}

static Int ast_rw(const CAstNode *src, Int id, AstBuf *out) {
    CAstNode nd = src[id];
    switch (nd.tag) {
        case 0: return ast_emit(out, 0, nd.a, -1, -1);
        case 1: return ast_emit(out, 1, nd.a + 1, -1, -1);
        case 2: {
            Int r = ast_rw(src, nd.a, out);
            CAstNode rn = out->data[r];
            if (rn.tag == 2) return rn.a;
            if (rn.tag == 0) return ast_emit(out, 0, (10007 - rn.a) % 10007, -1, -1);
            return ast_emit(out, 2, r, -1, -1);
        }
        case 3: {
            Int l = ast_rw(src, nd.a, out);
            Int r = ast_rw(src, nd.b, out);
            CAstNode ln = out->data[l], rn = out->data[r];
            if (ln.tag == 0 && rn.tag == 0) return ast_emit(out, 0, (ln.a + rn.a) % 10007, -1, -1);
            if (rn.tag == 0 && rn.a == 0) return l;
            if (ln.tag == 0 && ln.a == 0) return r;
            return ast_emit(out, 3, l, r, -1);
        }
        case 4: {
            Int l = ast_rw(src, nd.a, out);
            Int r = ast_rw(src, nd.b, out);
            CAstNode ln = out->data[l], rn = out->data[r];
            if (ln.tag == 0 && rn.tag == 0) return ast_emit(out, 0, (ln.a * rn.a) % 10007, -1, -1);
            if ((rn.tag == 0 && rn.a == 0) || (ln.tag == 0 && ln.a == 0)) return ast_emit(out, 0, 0, -1, -1);
            if (rn.tag == 0 && rn.a == 1) return l;
            if (ln.tag == 0 && ln.a == 1) return r;
            return ast_emit(out, 4, l, r, -1);
        }
        default: {
            Int c = ast_rw(src, nd.a, out);
            CAstNode cn = out->data[c];
            if (cn.tag == 0) return (cn.a == 0) ? ast_rw(src, nd.c, out) : ast_rw(src, nd.b, out);
            Int t = ast_rw(src, nd.b, out);
            Int f = ast_rw(src, nd.c, out);
            return ast_emit(out, 5, c, t, f);
        }
    }
}

static Int ast_hash(const CAstNode *nodes, Int id) {
    CAstNode nd = nodes[id];
    switch (nd.tag) {
        case 0: return (nd.a * 3 + 1) % 1000003;
        case 1: return (nd.a * 5 + 2) % 1000003;
        case 2: return (ast_hash(nodes, nd.a) * 7 + 3) % 1000003;
        case 3: return (ast_hash(nodes, nd.a) * 11 + ast_hash(nodes, nd.b) * 13 + 5) % 1000003;
        case 4: return (ast_hash(nodes, nd.a) * 17 + ast_hash(nodes, nd.b) * 19 + 7) % 1000003;
        default: return (ast_hash(nodes, nd.a) * 23 + ast_hash(nodes, nd.b) * 29 + ast_hash(nodes, nd.c) * 31 + 11) % 1000003;
    }
}

Int wip_ast_rewrite(const WipInput *in) {
    AstBuf out = { (CAstNode *)xmalloc(in->ast_count + 16, sizeof(CAstNode)), 0, in->ast_count + 16 };
    Int root = ast_rw(in->ast, in->ast_root, &out);
    Int res = ast_hash(out.data, root);
    free(out.data);
    return res;
}
