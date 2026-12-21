/*
 * Idiomatic C11 reference implementations (-O3) for the 40 algorithmic/macro
 * benchmarks added to altbak.pub (cases 107..146).
 *
 * Timing protocol matches src/common/Bench.purs exactly:
 *   - 3 warm-up runs validating the exact int32 oracle
 *   - adaptive batch calibration up to 10,000 us (or 16,777,216 iters)
 *   - best of 10 measured batches (us/invocation)
 *   - volatile opaque barriers preventing compile-time folding of inputs
 */
#include <math.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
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

/* ============================================================================
 * 1. perceus/rbtree-ck-2000 (persistent RBTree with every-5th checkpoints)
 * ============================================================================ */
typedef struct RBNode {
    uint8_t color; /* 0 = Red, 1 = Black */
    int32_t key;
    int32_t val;
    struct RBNode *left;
    struct RBNode *right;
} RBNode;

static RBNode *rb_pool = NULL;
static size_t rb_pool_cap = 0;
static size_t rb_pool_len = 0;

static inline RBNode *rb_alloc(uint8_t color, RBNode *l, int32_t k, int32_t v, RBNode *r) {
    if (rb_pool_len >= rb_pool_cap) {
        fprintf(stderr, "rb_pool overflow\n");
        abort();
    }
    RBNode *n = &rb_pool[rb_pool_len++];
    n->color = color;
    n->key = k;
    n->val = v;
    n->left = l;
    n->right = r;
    return n;
}

static inline bool rb_is_red(const RBNode *t) { return t != NULL && t->color == 0; }

static RBNode *rb_balance1(int32_t kv, int32_t vv, RBNode *t, RBNode *x) {
    if (!x) return NULL;
    if (x->left && x->left->color == 0) {
        RBNode *ll = x->left;
        return rb_alloc(0, rb_alloc(1, ll->left, ll->key, ll->val, ll->right),
                        x->key, x->val, rb_alloc(1, x->right, kv, vv, t));
    }
    if (x->right && x->right->color == 0) {
        RBNode *lr = x->right;
        return rb_alloc(0, rb_alloc(1, x->left, x->key, x->val, lr->left),
                        lr->key, lr->val, rb_alloc(1, lr->right, kv, vv, t));
    }
    return rb_alloc(1, rb_alloc(0, x->left, x->key, x->val, x->right), kv, vv, t);
}

static RBNode *rb_balance2(RBNode *t, int32_t kv, int32_t vv, RBNode *x) {
    if (!x) return NULL;
    if (x->left && x->left->color == 0) {
        RBNode *rl = x->left;
        return rb_alloc(0, rb_alloc(1, t, kv, vv, rl->left),
                        rl->key, rl->val, rb_alloc(1, rl->right, x->key, x->val, x->right));
    }
    if (x->right && x->right->color == 0) {
        RBNode *rr = x->right;
        return rb_alloc(0, rb_alloc(1, t, kv, vv, x->left),
                        x->key, x->val, rb_alloc(1, rr->left, rr->key, rr->val, rr->right));
    }
    return rb_alloc(1, t, kv, vv, rb_alloc(0, x->left, x->key, x->val, x->right));
}

static RBNode *rb_ins(RBNode *t, int32_t kx, int32_t vx) {
    if (!t) return rb_alloc(0, NULL, kx, vx, NULL);
    if (t->color == 0) {
        if (kx < t->key) return rb_alloc(0, rb_ins(t->left, kx, vx), t->key, t->val, t->right);
        if (t->key < kx) return rb_alloc(0, t->left, t->key, t->val, rb_ins(t->right, kx, vx));
        return rb_alloc(0, t->left, kx, vx, t->right);
    } else {
        if (kx < t->key) {
            if (rb_is_red(t->left)) return rb_balance1(t->key, t->val, t->right, rb_ins(t->left, kx, vx));
            return rb_alloc(1, rb_ins(t->left, kx, vx), t->key, t->val, t->right);
        }
        if (t->key < kx) {
            if (rb_is_red(t->right)) return rb_balance2(t->left, t->key, t->val, rb_ins(t->right, kx, vx));
            return rb_alloc(1, t->left, t->key, t->val, rb_ins(t->right, kx, vx));
        }
        return rb_alloc(1, t->left, kx, vx, t->right);
    }
}

static RBNode *rb_insert(RBNode *t, int32_t k, int32_t v) {
    RBNode *res = rb_ins(t, k, v);
    if (rb_is_red(t) && res) {
        return rb_alloc(1, res->left, res->key, res->val, res->right);
    }
    return res;
}

static int32_t rb_find(const RBNode *t, int32_t k) {
    while (t) {
        if (k < t->key) t = t->left;
        else if (t->key < k) t = t->right;
        else return t->val;
    }
    return 0;
}

static int32_t bench_perceus_rbtree_ck(void) {
    int32_t n = opaque_i32(2000);
    if (!rb_pool) {
        rb_pool_cap = 100000;
        rb_pool = (RBNode *)malloc(rb_pool_cap * sizeof(RBNode));
    }
    rb_pool_len = 0;
    RBNode *snaps[512];
    int nsnaps = 0;
    RBNode *t = NULL;
    for (int32_t i = 0; i < n; i++) {
        int32_t key = (i * 37 + 13) % n;
        t = rb_insert(t, key, (i * 7 + 1) % 997);
        if (i % 5 == 0) snaps[nsnaps++] = t;
    }
    snaps[nsnaps++] = t;
    int32_t total = 0;
    for (int s = nsnaps - 1; s >= 0; s--) {
        int32_t acc = 0;
        for (int32_t i = 12; i > 0; i--) {
            acc = (acc + rb_find(snaps[s], (i * 167) % 2000)) % 1000003;
        }
        total = (int32_t)(((int64_t)total * 3 + acc) % 1000003);
    }
    return total;
}

/* ============================================================================
 * 2. perceus/deriv-6 (symbolic differentiation DAG)
 * ============================================================================ */
enum { DE_VAL = 0, DE_VAR, DE_ADD, DE_MUL, DE_POW, DE_LN };
typedef struct DExpr {
    uint8_t tag;
    int32_t val;
    struct DExpr *a;
    struct DExpr *b;
} DExpr;

static DExpr *de_pool = NULL;
static size_t de_cap = 0;
static size_t de_len = 0;

static inline DExpr *de_mk(uint8_t tag, int32_t val, DExpr *a, DExpr *b) {
    if (de_len >= de_cap) {
        fprintf(stderr, "de_pool overflow\n");
        abort();
    }
    DExpr *e = &de_pool[de_len++];
    e->tag = tag; e->val = val; e->a = a; e->b = b;
    return e;
}

static int32_t de_pown(int32_t a, int32_t n) {
    int32_t acc = 1;
    while (n-- > 0) acc = ps_mod((int64_t)acc * a, 1000003);
    return acc;
}

static DExpr *de_add(DExpr *a, DExpr *b) {
    if (a->tag == DE_VAL && b->tag == DE_VAL) return de_mk(DE_VAL, ps_mod((int64_t)a->val + b->val, 1000003), NULL, NULL);
    if (a->tag == DE_VAL && a->val == 0) return b;
    if (b->tag == DE_VAL && b->val == 0) return a;
    if (b->tag == DE_VAL) return de_add(b, a);
    if (a->tag == DE_VAL && b->tag == DE_ADD && b->a->tag == DE_VAL)
        return de_add(de_mk(DE_VAL, ps_mod((int64_t)a->val + b->a->val, 1000003), NULL, NULL), b->b);
    if (b->tag == DE_ADD && b->a->tag == DE_VAL) return de_add(b->a, de_add(a, b->b));
    if (a->tag == DE_ADD) return de_add(a->a, de_add(a->b, b));
    return de_mk(DE_ADD, 0, a, b);
}

static DExpr *de_mul(DExpr *a, DExpr *b) {
    if (a->tag == DE_VAL && b->tag == DE_VAL) return de_mk(DE_VAL, ps_mod((int64_t)a->val * b->val, 1000003), NULL, NULL);
    if ((a->tag == DE_VAL && a->val == 0) || (b->tag == DE_VAL && b->val == 0)) return de_mk(DE_VAL, 0, NULL, NULL);
    if (a->tag == DE_VAL && a->val == 1) return b;
    if (b->tag == DE_VAL && b->val == 1) return a;
    if (b->tag == DE_VAL) return de_mul(b, a);
    if (a->tag == DE_VAL && b->tag == DE_MUL && b->a->tag == DE_VAL)
        return de_mul(de_mk(DE_VAL, ps_mod((int64_t)a->val * b->a->val, 1000003), NULL, NULL), b->b);
    if (b->tag == DE_MUL && b->a->tag == DE_VAL) return de_mul(b->a, de_mul(a, b->b));
    if (a->tag == DE_MUL) return de_mul(a->a, de_mul(a->b, b));
    return de_mk(DE_MUL, 0, a, b);
}

static DExpr *de_pow(DExpr *a, DExpr *b) {
    if (a->tag == DE_VAL && b->tag == DE_VAL) return de_mk(DE_VAL, de_pown(a->val, b->val), NULL, NULL);
    if (b->tag == DE_VAL && b->val == 0) return de_mk(DE_VAL, 1, NULL, NULL);
    if (b->tag == DE_VAL && b->val == 1) return a;
    if (a->tag == DE_VAL && a->val == 0) return de_mk(DE_VAL, 0, NULL, NULL);
    return de_mk(DE_POW, 0, a, b);
}

static DExpr *de_ln(DExpr *a) {
    if (a->tag == DE_VAL && a->val == 1) return de_mk(DE_VAL, 0, NULL, NULL);
    return de_mk(DE_LN, 0, a, NULL);
}

static DExpr *de_d(int32_t x, DExpr *e) {
    switch (e->tag) {
    case DE_VAL: return de_mk(DE_VAL, 0, NULL, NULL);
    case DE_VAR: return de_mk(DE_VAL, e->val == x ? 1 : 0, NULL, NULL);
    case DE_ADD: return de_add(de_d(x, e->a), de_d(x, e->b));
    case DE_MUL: return de_add(de_mul(e->a, de_d(x, e->b)), de_mul(e->b, de_d(x, e->a)));
    case DE_POW:
        return de_mul(de_pow(e->a, e->b),
                      de_add(de_mul(de_mul(e->b, de_d(x, e->a)), de_pow(e->a, de_mk(DE_VAL, -1, NULL, NULL))),
                             de_mul(de_ln(e->a), de_d(x, e->b))));
    default:
        return de_mul(de_d(x, e->a), de_pow(e->a, de_mk(DE_VAL, -1, NULL, NULL)));
    }
}

static int32_t de_count(const DExpr *e) {
    switch (e->tag) {
    case DE_VAL: case DE_VAR: return 1;
    case DE_LN: return 1 + de_count(e->a);
    default: return 1 + de_count(e->a) + de_count(e->b);
    }
}

static int32_t bench_perceus_deriv(void) {
    int32_t n = opaque_i32(6);
    if (!de_pool) {
        de_cap = 200000;
        de_pool = (DExpr *)malloc(de_cap * sizeof(DExpr));
    }
    de_len = 0;
    DExpr *e = de_mk(DE_POW, 0, de_mk(DE_VAR, 1, NULL, NULL), de_mk(DE_VAR, 1, NULL, NULL));
    int32_t acc = 0;
    for (int32_t i = 0; i < n; i++) {
        e = de_d(1, e);
        acc = (int32_t)(((int64_t)acc * 31 + de_count(e)) % 1000003);
    }
    return acc;
}

/* ============================================================================
 * 3. perceus/cfold-12
 * ============================================================================ */
enum { CF_VAR = 0, CF_VAL, CF_ADD, CF_MUL };
typedef struct CFExpr {
    uint8_t tag;
    int32_t val;
    struct CFExpr *l;
    struct CFExpr *r;
} CFExpr;

static CFExpr *cf_pool = NULL;
static size_t cf_cap = 0;
static size_t cf_len = 0;

static inline CFExpr *cf_mk(uint8_t tag, int32_t val, CFExpr *l, CFExpr *r) {
    CFExpr *e = &cf_pool[cf_len++];
    e->tag = tag; e->val = val; e->l = l; e->r = r;
    return e;
}

static CFExpr *cf_build(int32_t n, int32_t v) {
    if (n == 0) return v == 0 ? cf_mk(CF_VAR, 1, NULL, NULL) : cf_mk(CF_VAL, v, NULL, NULL);
    return cf_mk(CF_ADD, 0, cf_build(n - 1, v + 1), cf_build(n - 1, v > 1 ? v - 1 : 0));
}

static CFExpr *cf_append_add(CFExpr *e1, CFExpr *e2) {
    if (e1->tag == CF_ADD) return cf_mk(CF_ADD, 0, e1->l, cf_append_add(e1->r, e2));
    return cf_mk(CF_ADD, 0, e1, e2);
}

static CFExpr *cf_append_mul(CFExpr *e1, CFExpr *e2) {
    if (e1->tag == CF_MUL) return cf_mk(CF_MUL, 0, e1->l, cf_append_mul(e1->r, e2));
    return cf_mk(CF_MUL, 0, e1, e2);
}

static CFExpr *cf_reassoc(CFExpr *e) {
    if (e->tag == CF_ADD) return cf_append_add(cf_reassoc(e->l), cf_reassoc(e->r));
    if (e->tag == CF_MUL) return cf_append_mul(cf_reassoc(e->l), cf_reassoc(e->r));
    return e;
}

static CFExpr *cf_fold(CFExpr *e) {
    if (e->tag == CF_ADD) {
        CFExpr *a = cf_fold(e->l), *b = cf_fold(e->r);
        if (a->tag == CF_VAL && b->tag == CF_VAL) return cf_mk(CF_VAL, (a->val + b->val) % 1000003, NULL, NULL);
        if (a->tag == CF_VAL && b->tag == CF_ADD && b->r->tag == CF_VAL)
            return cf_mk(CF_ADD, 0, cf_mk(CF_VAL, (a->val + b->r->val) % 1000003, NULL, NULL), b->l);
        if (a->tag == CF_VAL && b->tag == CF_ADD && b->l->tag == CF_VAL)
            return cf_mk(CF_ADD, 0, cf_mk(CF_VAL, (a->val + b->l->val) % 1000003, NULL, NULL), b->r);
        return cf_mk(CF_ADD, 0, a, b);
    }
    if (e->tag == CF_MUL) {
        CFExpr *a = cf_fold(e->l), *b = cf_fold(e->r);
        if (a->tag == CF_VAL && b->tag == CF_VAL) return cf_mk(CF_VAL, (int32_t)(((int64_t)a->val * b->val) % 1000003), NULL, NULL);
        if (a->tag == CF_VAL && b->tag == CF_MUL && b->r->tag == CF_VAL)
            return cf_mk(CF_MUL, 0, cf_mk(CF_VAL, (int32_t)(((int64_t)a->val * b->r->val) % 1000003), NULL, NULL), b->l);
        if (a->tag == CF_VAL && b->tag == CF_MUL && b->l->tag == CF_VAL)
            return cf_mk(CF_MUL, 0, cf_mk(CF_VAL, (int32_t)(((int64_t)a->val * b->l->val) % 1000003), NULL, NULL), b->r);
        return cf_mk(CF_MUL, 0, a, b);
    }
    return e;
}

static int32_t cf_eval(const CFExpr *e) {
    if (e->tag == CF_VAR) return 0;
    if (e->tag == CF_VAL) return e->val;
    if (e->tag == CF_ADD) return (cf_eval(e->l) + cf_eval(e->r)) % 1000003;
    return (int32_t)(((int64_t)cf_eval(e->l) * cf_eval(e->r)) % 1000003);
}

static int32_t bench_perceus_cfold(void) {
    int32_t n = opaque_i32(12);
    if (!cf_pool) {
        cf_cap = 200000;
        cf_pool = (CFExpr *)malloc(cf_cap * sizeof(CFExpr));
    }
    cf_len = 0;
    CFExpr *e = cf_build(n, 1);
    int32_t v1 = cf_eval(e);
    int32_t v2 = cf_eval(cf_fold(cf_reassoc(e)));
    return (int32_t)(((int64_t)v1 * 3 + v2) % 1000003);
}

/* ============================================================================
 * 4. perceus/nqueens-9
 * ============================================================================ */
static int32_t nq_solve(int32_t n, int32_t row, int32_t *placed) {
    if (row == n) return 1;
    int32_t count = 0;
    for (int32_t q = 1; q <= n; q++) {
        bool ok = true;
        for (int32_t i = 0; i < row; i++) {
            int32_t d = row - i;
            if (placed[i] == q || placed[i] == q + d || placed[i] == q - d) { ok = false; break; }
        }
        if (ok) {
            placed[row] = q;
            count += nq_solve(n, row + 1, placed);
        }
    }
    return count;
}

static int32_t bench_perceus_nqueens(void) {
    int32_t n = opaque_i32(9);
    int32_t placed[32];
    return nq_solve(n, 0, placed);
}

/* ============================================================================
 * 5. perceus/quicksort-st-4000
 * ============================================================================ */
static int32_t qs_input[4000];
static int32_t qs_buf[4000];

static void init_qs(void) {
    int32_t seed = 12345;
    for (int i = 0; i < 4000; i++) {
        seed = (seed * 11035 + 12345) % 65521;
        qs_input[i] = seed;
    }
}

static void qs_sort(int32_t *a, int lo, int hi) {
    if (lo >= hi) return;
    int mid = (lo + hi) >> 1;
    int32_t tmp = a[mid]; a[mid] = a[hi]; a[hi] = tmp;
    int32_t pivot = a[hi];
    int i = lo;
    for (int j = lo; j < hi; j++) {
        if (a[j] <= pivot) {
            tmp = a[i]; a[i] = a[j]; a[j] = tmp;
            i++;
        }
    }
    tmp = a[i]; a[i] = a[hi]; a[hi] = tmp;
    qs_sort(a, lo, i - 1);
    qs_sort(a, i + 1, hi);
}

static int32_t bench_perceus_quicksort(void) {
    int32_t n = opaque_i32(4000);
    memcpy(qs_buf, qs_input, (size_t)n * sizeof(int32_t));
    qs_sort(qs_buf, 0, n - 1);
    int32_t acc = 0;
    for (int32_t i = 0; i < n; i++) {
        acc = (int32_t)(((int64_t)acc * 31 + qs_buf[i] + i) % 1000003);
    }
    return acc;
}

/* ============================================================================
 * 6. vm/stack-machine-5000
 * ============================================================================ */
enum { VM_PUSH, VM_ADD, VM_SUB, VM_MUL, VM_MOD, VM_DUP, VM_SWAP, VM_LOAD, VM_STORE, VM_JNZ, VM_HALT };
typedef struct { uint8_t op; int32_t arg; } VmOp;
static VmOp vm_prog[40];
static int vm_prog_len = 0;

static void init_vm(void) {
    VmOp p[] = {
        {VM_PUSH, 250}, {VM_STORE, 0},
        {VM_PUSH, 1}, {VM_STORE, 1},
        {VM_PUSH, 2}, {VM_STORE, 2},
        {VM_PUSH, 0}, {VM_STORE, 3},
        {VM_LOAD, 1}, {VM_LOAD, 2}, {VM_ADD, 0}, {VM_MOD, 1000003}, {VM_DUP, 0},
        {VM_LOAD, 3}, {VM_ADD, 0}, {VM_MOD, 1000003}, {VM_STORE, 3},
        {VM_LOAD, 2}, {VM_STORE, 1},
        {VM_STORE, 2},
        {VM_LOAD, 1}, {VM_LOAD, 2}, {VM_SWAP, 0}, {VM_SUB, 0}, {VM_PUSH, 1000003}, {VM_ADD, 0}, {VM_MOD, 1000003},
        {VM_LOAD, 3}, {VM_ADD, 0}, {VM_MOD, 1000003}, {VM_STORE, 3},
        {VM_LOAD, 0}, {VM_PUSH, 1}, {VM_SUB, 0}, {VM_DUP, 0}, {VM_STORE, 0},
        {VM_JNZ, 8},
        {VM_LOAD, 3}, {VM_HALT, 0}
    };
    vm_prog_len = (int)(sizeof(p) / sizeof(p[0]));
    memcpy(vm_prog, p, sizeof(p));
}

static int32_t bench_vm_stack_machine(void) {
    int32_t stack[64] = {0}, regs[8] = {0};
    int pc = opaque_i32(0), sp = 0;
    while (pc < vm_prog_len) {
        VmOp o = vm_prog[pc];
        switch (o.op) {
        case VM_HALT: return sp > 0 ? stack[sp - 1] : regs[3];
        case VM_PUSH: stack[sp++] = o.arg; pc++; break;
        case VM_ADD: stack[sp - 2] = stack[sp - 2] + stack[sp - 1]; sp--; pc++; break;
        case VM_SUB: stack[sp - 2] = stack[sp - 2] - stack[sp - 1]; sp--; pc++; break;
        case VM_MUL: stack[sp - 2] = stack[sp - 2] * stack[sp - 1]; sp--; pc++; break;
        case VM_MOD: stack[sp - 1] = ps_mod(stack[sp - 1], o.arg); pc++; break;
        case VM_DUP: stack[sp] = stack[sp - 1]; sp++; pc++; break;
        case VM_SWAP: { int32_t t = stack[sp - 2]; stack[sp - 2] = stack[sp - 1]; stack[sp - 1] = t; pc++; break; }
        case VM_LOAD: stack[sp++] = regs[o.arg]; pc++; break;
        case VM_STORE: regs[o.arg] = stack[--sp]; pc++; break;
        case VM_JNZ: { int32_t v = stack[--sp]; pc = v != 0 ? o.arg : pc + 1; break; }
        }
    }
    return regs[3];
}

/* ============================================================================
 * 7. vm/brainfuck-interp
 * ============================================================================ */
static const char *bf_src =
    "+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>.";

static int32_t bench_vm_brainfuck(void) {
    const char *volatile s_vol = bf_src;
    const char *s = s_vol;
    int len = (int)strlen(s);
    uint8_t ops[256];
    int32_t jmp[256];
    int stk[64], sp = 0, nops = 0;
    for (int i = 0; i < len; i++) {
        char c = s[i];
        if (c == '>' || c == '<' || c == '+' || c == '-' || c == '.') {
            ops[nops++] = (uint8_t)c;
        } else if (c == '[') {
            stk[sp++] = nops;
            ops[nops++] = '[';
        } else if (c == ']') {
            int o = stk[--sp];
            jmp[o] = nops;
            jmp[nops] = o;
            ops[nops++] = ']';
        }
    }
    int32_t tape[256] = {0};
    int pc = 0, dp = 0;
    int32_t acc = 0;
    while (pc < nops) {
        switch (ops[pc]) {
        case '>': dp++; pc++; break;
        case '<': dp--; pc++; break;
        case '+': tape[dp] = (tape[dp] + 1) & 255; pc++; break;
        case '-': tape[dp] = (tape[dp] + 255) & 255; pc++; break;
        case '.': acc = (int32_t)(((int64_t)acc * 31 + tape[dp]) % 1000003); pc++; break;
        case '[': pc = tape[dp] == 0 ? jmp[pc] + 1 : pc + 1; break;
        case ']': pc = tape[dp] != 0 ? jmp[pc] + 1 : pc + 1; break;
        }
    }
    return acc;
}

/* ============================================================================
 * 8. dsl/expr-eval-500
 * ============================================================================ */
static char dsl_progs[500][96];
static void init_dsl_expr(void) {
    for (int i = 0; i < 500; i++) {
        int a = (i * 7 + 3) % 41 + 1;
        int b = (i * 11 + 5) % 29 + 1;
        int c = (i * 13 + 2) % 19 + 1;
        snprintf(dsl_progs[i], sizeof(dsl_progs[i]),
                 "let x = %d * %d + %d in let y = x - %d * 3 in if y ? (x + y) * %d : x * 2 + %d",
                 a, b, c, b, c, a);
    }
}

typedef struct { char name[8]; int32_t val; } EnvEntry;
typedef struct { const char *s; int pos; EnvEntry env[8]; int nenv; } ExprParser;

static void ep_ws(ExprParser *p) { while (p->s[p->pos] == ' ') p->pos++; }
static int32_t ep_expr(ExprParser *p);

static int32_t ep_atom(ExprParser *p) {
    ep_ws(p);
    char c = p->s[p->pos];
    if (c == '(') {
        p->pos++;
        int32_t v = ep_expr(p);
        ep_ws(p);
        p->pos++;
        return v;
    }
    if (c >= '0' && c <= '9') {
        int32_t v = 0;
        while (p->s[p->pos] >= '0' && p->s[p->pos] <= '9') v = v * 10 + (p->s[p->pos++] - '0');
        return v;
    }
    char nm[8]; int k = 0;
    while ((p->s[p->pos] >= 'a' && p->s[p->pos] <= 'z') || (p->s[p->pos] >= '0' && p->s[p->pos] <= '9'))
        nm[k++] = p->s[p->pos++];
    nm[k] = '\0';
    for (int i = p->nenv - 1; i >= 0; i--) if (strcmp(p->env[i].name, nm) == 0) return p->env[i].val;
    return 0;
}

static int32_t ep_mul(ExprParser *p) {
    int32_t lhs = ep_atom(p);
    for (;;) {
        ep_ws(p);
        if (p->s[p->pos] == '*') { p->pos++; lhs = (int32_t)(((int64_t)lhs * ep_atom(p)) % 1000003); }
        else break;
    }
    return lhs;
}

static int32_t ep_add(ExprParser *p) {
    int32_t lhs = ep_mul(p);
    for (;;) {
        ep_ws(p);
        if (p->s[p->pos] == '+') { p->pos++; lhs = (lhs + ep_mul(p)) % 1000003; }
        else if (p->s[p->pos] == '-') { p->pos++; lhs = (lhs - ep_mul(p) + 1000003) % 1000003; }
        else break;
    }
    return lhs;
}

static int32_t ep_expr(ExprParser *p) {
    ep_ws(p);
    if (strncmp(p->s + p->pos, "let ", 4) == 0) {
        p->pos += 4; ep_ws(p);
        char nm[8]; int k = 0;
        while ((p->s[p->pos] >= 'a' && p->s[p->pos] <= 'z') || (p->s[p->pos] >= '0' && p->s[p->pos] <= '9'))
            nm[k++] = p->s[p->pos++];
        nm[k] = '\0';
        ep_ws(p); p->pos++; /* '=' */
        int32_t rhs = ep_expr(p);
        ep_ws(p); p->pos += 3; /* "in " */
        int saved = p->nenv;
        strcpy(p->env[p->nenv].name, nm);
        p->env[p->nenv].val = rhs;
        p->nenv++;
        int32_t body = ep_expr(p);
        p->nenv = saved;
        return body;
    }
    if (strncmp(p->s + p->pos, "if ", 3) == 0) {
        p->pos += 3;
        int32_t cond = ep_expr(p);
        ep_ws(p); p->pos++; /* '?' */
        int32_t tbr = ep_expr(p);
        ep_ws(p); p->pos++; /* ':' */
        int32_t fbr = ep_expr(p);
        return cond > 0 ? tbr : fbr;
    }
    return ep_add(p);
}

static int32_t bench_dsl_expr_eval(void) {
    int32_t n = opaque_i32(500);
    int32_t total = 0;
    for (int32_t i = 0; i < n; i++) {
        ExprParser p = { dsl_progs[i], 0, {{ "", 0 }}, 0 };
        total = (int32_t)(((int64_t)total * 31 + ep_expr(&p)) % 1000003);
    }
    return total;
}

/* ============================================================================
 * 9. dsl/regex-deriv-500 (Brzozowski derivatives for (a|b)*abb(a|b)*)
 * ============================================================================ */
enum { RX_EMPTY = 0, RX_EPS, RX_LIT, RX_ALT, RX_SEQ, RX_STAR };
typedef struct Rx { uint8_t tag; char ch; struct Rx *a; struct Rx *b; } Rx;
static Rx rx_pool[32768];
static int rx_len = 0;
static char rx_samples[500][16];

static void init_rx(void) {
    const char *bodies[5] = { "aababbaaba", "bbbaabaaab", "abababbbaa", "aaaaaaaaab", "bababababb" };
    for (int i = 0; i < 500; i++) {
        if (i % 2 == 0) snprintf(rx_samples[i], 16, "%sab", bodies[i % 5]);
        else snprintf(rx_samples[i], 16, "ba%s", bodies[i % 5]);
    }
}

static inline Rx *rx_mk(uint8_t t, char c, Rx *a, Rx *b) {
    Rx *r = &rx_pool[rx_len++];
    r->tag = t; r->ch = c; r->a = a; r->b = b;
    return r;
}

static bool rx_eq(const Rx *x, const Rx *y) {
    if (x == y) return true;
    if (x->tag != y->tag) return false;
    switch (x->tag) {
    case RX_EMPTY: case RX_EPS: return true;
    case RX_LIT: return x->ch == y->ch;
    case RX_STAR: return rx_eq(x->a, y->a);
    default: return rx_eq(x->a, y->a) && rx_eq(x->b, y->b);
    }
}

static bool rx_nullable(const Rx *r) {
    switch (r->tag) {
    case RX_EMPTY: case RX_LIT: return false;
    case RX_EPS: case RX_STAR: return true;
    case RX_ALT: return rx_nullable(r->a) || rx_nullable(r->b);
    default: return rx_nullable(r->a) && rx_nullable(r->b);
    }
}

static Rx *rx_alt(Rx *a, Rx *b) {
    if (a->tag == RX_EMPTY) return b;
    if (b->tag == RX_EMPTY) return a;
    return rx_eq(a, b) ? a : rx_mk(RX_ALT, 0, a, b);
}

static Rx *rx_seq(Rx *a, Rx *b) {
    if (a->tag == RX_EMPTY || b->tag == RX_EMPTY) return rx_mk(RX_EMPTY, 0, NULL, NULL);
    if (a->tag == RX_EPS) return b;
    if (b->tag == RX_EPS) return a;
    return rx_mk(RX_SEQ, 0, a, b);
}

static Rx *rx_deriv(char c, Rx *r) {
    switch (r->tag) {
    case RX_EMPTY: case RX_EPS: return rx_mk(RX_EMPTY, 0, NULL, NULL);
    case RX_LIT: return r->ch == c ? rx_mk(RX_EPS, 0, NULL, NULL) : rx_mk(RX_EMPTY, 0, NULL, NULL);
    case RX_ALT: return rx_alt(rx_deriv(c, r->a), rx_deriv(c, r->b));
    case RX_SEQ: {
        Rx *da = rx_seq(rx_deriv(c, r->a), r->b);
        return rx_nullable(r->a) ? rx_alt(da, rx_deriv(c, r->b)) : da;
    }
    default: return rx_seq(rx_deriv(c, r->a), r);
    }
}

static int32_t bench_dsl_regex_deriv(void) {
    int32_t n = opaque_i32(500);
    int32_t acc = 0;
    for (int32_t i = 0; i < n; i++) {
        rx_len = 0;
        Rx *ab = rx_mk(RX_STAR, 0, rx_mk(RX_ALT, 0, rx_mk(RX_LIT, 'a', NULL, NULL), rx_mk(RX_LIT, 'b', NULL, NULL)), NULL);
        Rx *pat = rx_mk(RX_SEQ, 0, ab, rx_mk(RX_SEQ, 0, rx_mk(RX_LIT, 'a', NULL, NULL),
                  rx_mk(RX_SEQ, 0, rx_mk(RX_LIT, 'b', NULL, NULL),
                  rx_mk(RX_SEQ, 0, rx_mk(RX_LIT, 'b', NULL, NULL), ab))));
        const char *s = rx_samples[i];
        Rx *cur = pat;
        for (int j = 0; s[j] && cur->tag != RX_EMPTY; j++) cur = rx_deriv(s[j], cur);
        bool ok = cur->tag != RX_EMPTY && rx_nullable(cur);
        acc = (int32_t)(((int64_t)acc * 3 + (ok ? 1 : 0)) % 1000003);
    }
    return acc;
}

/* ============================================================================
 * 10. dsl/free-run-2000 (direct C interpreter for the 3-effect state+emit DSL)
 * ============================================================================ */
static int32_t bench_dsl_free_run(void) {
    int32_t n = opaque_i32(2000);
    int32_t st = 17, em = 0;
    for (int32_t x = 0; x < n; x++) {
        st = (st + x * 3 + 7) % 1000003;
        if ((x & 3) == 0) em = (int32_t)(((int64_t)em * 31 + st) % 1000003);
    }
    return (int32_t)(((int64_t)st * 7 + em) % 1000003);
}

/* ============================================================================
 * 11. dp/edit-distance-80
 * ============================================================================ */
static int32_t ed_a[80], ed_b[80], ed_c[80];
static void init_ed(void) {
    for (int i = 0; i < 80; i++) {
        ed_a[i] = 97 + (i * 5 + 7) % 13;
        ed_b[i] = 97 + (i * 9 + 7) % 13;
        ed_c[i] = 97 + (i * 11 + 7) % 13;
    }
}
static int32_t edit_dist(const int32_t *a, int m, const int32_t *b, int n) {
    int32_t buf0[81], buf1[81];
    int32_t *prev = buf0, *curr = buf1;
    for (int j = 0; j <= n; j++) prev[j] = j;
    for (int i = 1; i <= m; i++) {
        curr[0] = i;
        int32_t ca = a[i - 1];
        for (int j = 1; j <= n; j++) {
            int32_t diag = prev[j - 1];
            if (ca == b[j - 1]) curr[j] = diag;
            else {
                int32_t mn = diag < prev[j] ? diag : prev[j];
                if (curr[j - 1] < mn) mn = curr[j - 1];
                curr[j] = 1 + mn;
            }
        }
        int32_t *tmp = prev; prev = curr; curr = tmp;
    }
    return prev[n];
}
static int32_t bench_dp_edit_distance(void) {
    int n = opaque_i32(80);
    int32_t d1 = edit_dist(ed_a, n, ed_b, n);
    int32_t d2 = edit_dist(ed_b, n, ed_c, n);
    int32_t d3 = edit_dist(ed_a, n, ed_c, n);
    return d1 * 10000 + d2 * 100 + d3;
}

/* ============================================================================
 * 12. dp/matrix-chain-40
 * ============================================================================ */
static int32_t mc_dims[41];
static void init_mc(void) {
    for (int i = 0; i <= 40; i++) mc_dims[i] = 5 + (i * 17 + 11) % 43;
}
static int32_t bench_dp_matrix_chain(void) {
    int n = opaque_i32(40);
    int32_t dp[40 * 40];
    memset(dp, 0, sizeof(dp));
    for (int cl = 2; cl <= n; cl++) {
        for (int i = 0; i <= n - cl; i++) {
            int j = i + cl - 1;
            int32_t best = 1000000000;
            for (int k = i; k < j; k++) {
                int32_t cost = dp[i * n + k] + dp[(k + 1) * n + j] + mc_dims[i] * mc_dims[k + 1] * mc_dims[j + 1];
                if (cost < best) best = cost;
            }
            dp[i * n + j] = best;
        }
    }
    return dp[n - 1] % 1000003;
}

/* ============================================================================
 * 13. dp/wildcard-match-100
 * ============================================================================ */
static int32_t wc_txt[10][100], wc_pat[10][66];
static void init_wc(void) {
    for (int s = 0; s < 10; s++) {
        for (int i = 0; i < 100; i++) wc_txt[s][i] = 2 + (i * 3 + s) % 4;
        for (int j = 0; j < 66; j++) {
            if (j == 65 || j % 11 == 0) wc_pat[s][j] = 0;
            else if (j % 7 == 0) wc_pat[s][j] = 1;
            else wc_pat[s][j] = 2 + (j * 3 + s + (s % 3 == 0 && j == 50 ? 1 : 0)) % 4;
        }
    }
}
static bool wc_match(const int32_t *t, int n, const int32_t *p, int m) {
    bool b0[67] = {false}, b1[67] = {false};
    bool *prev = b0, *curr = b1;
    prev[0] = true;
    for (int j = 1; j <= m && p[j - 1] == 0; j++) prev[j] = true;
    for (int i = 1; i <= n; i++) {
        curr[0] = false;
        int32_t tc = t[i - 1];
        for (int j = 1; j <= m; j++) {
            int32_t pc = p[j - 1];
            if (pc == 0) curr[j] = prev[j] || curr[j - 1];
            else if (pc == 1 || pc == tc) curr[j] = prev[j - 1];
            else curr[j] = false;
        }
        bool *tmp = prev; prev = curr; curr = tmp;
    }
    return prev[m];
}
static int32_t bench_dp_wildcard(void) {
    int pairs = opaque_i32(10);
    int32_t acc = 0;
    for (int s = 0; s < pairs; s++) acc = acc * 2 + (wc_match(wc_txt[s], 100, wc_pat[s], 66) ? 1 : 0);
    return acc;
}

/* ============================================================================
 * 14. sim/game-of-life-32
 * ============================================================================ */
static uint8_t gol_init[1024];
static void init_gol(void) {
    for (int i = 0; i < 1024; i++) gol_init[i] = ((i * 17 + 3) % 5 < 2) ? 1 : 0;
}
static int32_t bench_sim_game_of_life(void) {
    int gens = opaque_i32(25);
    uint8_t a[1024], b[1024];
    memcpy(a, gol_init, 1024);
    uint8_t *cur = a, *nxt = b;
    for (int g = 0; g < gens; g++) {
        for (int y = 0; y < 32; y++) {
            int ym = (y == 0 ? 31 : y - 1) * 32;
            int y0 = y * 32;
            int yp = (y == 31 ? 0 : y + 1) * 32;
            for (int x = 0; x < 32; x++) {
                int xm = x == 0 ? 31 : x - 1;
                int xp = x == 31 ? 0 : x + 1;
                int nb = cur[ym + xm] + cur[ym + x] + cur[ym + xp]
                       + cur[y0 + xm] + cur[y0 + xp]
                       + cur[yp + xm] + cur[yp + x] + cur[yp + xp];
                nxt[y0 + x] = (nb == 3 || (cur[y0 + x] == 1 && nb == 2)) ? 1 : 0;
            }
        }
        uint8_t *tmp = cur; cur = nxt; nxt = tmp;
    }
    int32_t acc = 0;
    for (int i = 0; i < 1024; i++) acc = (acc + cur[i] * (i + 1)) % 1000003;
    return acc;
}

/* ============================================================================
 * 15. game/sudoku-solver
 * ============================================================================ */
static const int32_t sud_puzzles[3][81] = {
    { 5,3,0, 0,7,0, 0,0,0, 6,0,0, 1,9,5, 0,0,0, 0,9,8, 0,0,0, 0,6,0,
      8,0,0, 0,6,0, 0,0,3, 4,0,0, 8,0,3, 0,0,1, 7,0,0, 0,2,0, 0,0,6,
      0,6,0, 0,0,0, 2,8,0, 0,0,0, 4,1,9, 0,0,5, 0,0,0, 0,8,0, 0,7,9 },
    { 0,0,0, 2,6,0, 7,0,1, 6,8,0, 0,7,0, 0,9,0, 1,9,0, 0,0,4, 5,0,0,
      8,2,0, 1,0,0, 0,4,0, 0,0,4, 6,0,2, 9,0,0, 0,5,0, 0,0,3, 0,2,8,
      0,0,9, 3,0,0, 0,7,4, 0,4,0, 0,5,0, 0,3,6, 7,0,3, 0,1,8, 0,0,0 },
    { 0,2,0, 6,0,8, 0,0,0, 5,8,0, 0,0,9, 7,0,0, 0,0,0, 0,4,0, 0,0,0,
      3,7,0, 0,0,0, 5,0,0, 6,0,0, 0,0,0, 0,0,4, 0,0,8, 0,0,0, 0,1,3,
      0,0,0, 0,2,0, 0,0,0, 0,0,9, 8,0,0, 0,3,6, 0,0,0, 3,0,6, 0,9,0 }
};
static bool sud_bt(int pos, int nemp, int32_t *bd, uint16_t *rows, uint16_t *cols, uint16_t *boxes, const int *emp) {
    if (pos >= nemp) return true;
    int cell = emp[pos], r = cell / 9, c = cell % 9, b = (r / 3) * 3 + (c / 3);
    uint16_t used = rows[r] | cols[c] | boxes[b];
    for (int d = 1; d <= 9; d++) {
        uint16_t bit = (uint16_t)(1u << d);
        if (used & bit) continue;
        bd[cell] = d; rows[r] |= bit; cols[c] |= bit; boxes[b] |= bit;
        if (sud_bt(pos + 1, nemp, bd, rows, cols, boxes, emp)) return true;
        bd[cell] = 0; rows[r] &= (uint16_t)~bit; cols[c] &= (uint16_t)~bit; boxes[b] &= (uint16_t)~bit;
    }
    return false;
}
static int32_t bench_game_sudoku(void) {
    int np = opaque_i32(3);
    int32_t acc = 0;
    for (int p = 0; p < np; p++) {
        int32_t bd[81]; memcpy(bd, sud_puzzles[p], sizeof(bd));
        uint16_t rows[9] = {0}, cols[9] = {0}, boxes[9] = {0};
        int emp[81], nemp = 0;
        for (int i = 0; i < 81; i++) {
            if (bd[i] == 0) emp[nemp++] = i;
            else {
                int r = i / 9, c = i % 9, b = (r / 3) * 3 + (c / 3);
                uint16_t bit = (uint16_t)(1u << bd[i]);
                rows[r] |= bit; cols[c] |= bit; boxes[b] |= bit;
            }
        }
        sud_bt(0, nemp, bd, rows, cols, boxes, emp);
        int32_t sc = 0;
        for (int i = 0; i < 81; i++) sc = (int32_t)(((int64_t)sc * 11 + bd[i]) % 1000003);
        acc = (int32_t)(((int64_t)acc * 31 + sc) % 1000003);
    }
    return acc;
}

/* ============================================================================
 * 16. graph/grid-dijkstra-24
 * ============================================================================ */
static int32_t dj_w[576];
static void init_dj(void) {
    for (int i = 0; i < 576; i++) dj_w[i] = 1 + (i * 29 + 13) % 19;
}
static int32_t bench_graph_dijkstra(void) {
    int sz = opaque_i32(24);
    int total = sz * sz;
    int32_t dist[576], hd[4608], hn[4608];
    for (int i = 0; i < total; i++) dist[i] = 1000000000;
    dist[0] = dj_w[0]; hd[0] = dj_w[0]; hn[0] = 0;
    int hsz = 1;
    while (hsz > 0) {
        int32_t d = hd[0], u = hn[0];
        hsz--;
        if (hsz > 0) {
            hd[0] = hd[hsz]; hn[0] = hn[hsz];
            int idx = 0;
            for (;;) {
                int l = idx * 2 + 1;
                if (l >= hsz) break;
                int s = (l + 1 < hsz && hd[l + 1] < hd[l]) ? l + 1 : l;
                if (hd[s] < hd[idx]) {
                    int32_t td = hd[idx]; hd[idx] = hd[s]; hd[s] = td;
                    int32_t tn = hn[idx]; hn[idx] = hn[s]; hn[s] = tn;
                    idx = s;
                } else break;
            }
        }
        if (d > dist[u]) continue;
        int r = u / sz, c = u % sz;
        int nbs[4], nn = 0;
        if (r > 0) nbs[nn++] = u - sz;
        if (r + 1 < sz) nbs[nn++] = u + sz;
        if (c > 0) nbs[nn++] = u - 1;
        if (c + 1 < sz) nbs[nn++] = u + 1;
        for (int k = 0; k < nn; k++) {
            int v = nbs[k];
            int32_t nd = d + dj_w[v];
            if (nd < dist[v]) {
                dist[v] = nd;
                int idx = hsz++;
                hd[idx] = nd; hn[idx] = v;
                while (idx > 0) {
                    int p = (idx - 1) >> 1;
                    if (hd[idx] < hd[p]) {
                        int32_t td = hd[idx]; hd[idx] = hd[p]; hd[p] = td;
                        int32_t tn = hn[idx]; hn[idx] = hn[p]; hn[p] = tn;
                        idx = p;
                    } else break;
                }
            }
        }
    }
    int32_t acc = 0;
    for (int i = 0; i < total; i++) acc = (int32_t)(((int64_t)acc * 7 + dist[i]) % 1000003);
    return acc;
}

/* ============================================================================
 * 17. graph/kruskal-uf-1000
 * ============================================================================ */
typedef struct { int32_t u, v, w; } KEdge;
static KEdge kr_edges[3000], kr_sorted[3000];
static void init_kr(void) {
    int n = 1000, k = 0;
    for (int u = 0; u < n; u++) {
        kr_edges[k++] = (KEdge){ u, (u + 1) % n, 1 + (u * 17 + 3) % 997 };
        kr_edges[k++] = (KEdge){ u, (u * 7 + 13) % n, 1 + (u * 31 + 11) % 997 };
        kr_edges[k++] = (KEdge){ u, (u * 13 + 29) % n, 1 + (u * 47 + 5) % 997 };
    }
}
static int cmp_kedge(const void *a, const void *b) {
    int32_t wa = ((const KEdge *)a)->w, wb = ((const KEdge *)b)->w;
    return (wa > wb) - (wa < wb);
}
static int uf_find(int *par, int x) {
    while (par[x] != x) { par[x] = par[par[x]]; x = par[x]; }
    return x;
}
static int32_t bench_graph_kruskal(void) {
    int n = opaque_i32(1000), m = 3000;
    memcpy(kr_sorted, kr_edges, sizeof(kr_edges));
    qsort(kr_sorted, (size_t)m, sizeof(KEdge), cmp_kedge);
    int par[1000], rnk[1000];
    for (int i = 0; i < n; i++) { par[i] = i; rnk[i] = 0; }
    int32_t total = 0, taken = 0;
    for (int i = 0; i < m && taken < n - 1; i++) {
        int ru = uf_find(par, kr_sorted[i].u), rv = uf_find(par, kr_sorted[i].v);
        if (ru != rv) {
            if (rnk[ru] < rnk[rv]) par[ru] = rv;
            else if (rnk[ru] > rnk[rv]) par[rv] = ru;
            else { par[rv] = ru; rnk[ru]++; }
            total = (total + kr_sorted[i].w) % 1000003;
            taken++;
        }
    }
    return (int32_t)(((int64_t)total * 13 + taken) % 1000003);
}

/* ============================================================================
 * 18. graph/huffman-tree-1000
 * ============================================================================ */
typedef struct HNode { int32_t w, sym; struct HNode *l, *r; } HNode;
static int32_t huf_syms[1000];
static void init_huf(void) {
    for (int i = 0; i < 1000; i++) huf_syms[i] = (i * 37 + 11) % 256;
}
static int32_t huf_wsum(const HNode *n, int depth) {
    if (!n->l) return (int32_t)(((int64_t)n->w * depth + n->sym) % 1000003);
    return (huf_wsum(n->l, depth + 1) + huf_wsum(n->r, depth + 1)) % 1000003;
}
static void huf_up(HNode **h, int idx) {
    while (idx > 0) {
        int p = (idx - 1) >> 1;
        if (h[idx]->w < h[p]->w) { HNode *t = h[idx]; h[idx] = h[p]; h[p] = t; idx = p; }
        else break;
    }
}
static void huf_down(HNode **h, int sz, int idx) {
    for (;;) {
        int l = idx * 2 + 1;
        if (l >= sz) break;
        int s = (l + 1 < sz && h[l + 1]->w < h[l]->w) ? l + 1 : l;
        if (h[s]->w < h[idx]->w) { HNode *t = h[idx]; h[idx] = h[s]; h[s] = t; idx = s; }
        else break;
    }
}
static int32_t bench_graph_huffman(void) {
    int n = opaque_i32(1000);
    int32_t freqs[256] = {0};
    for (int i = 0; i < n; i++) freqs[huf_syms[i]]++;
    HNode pool[512]; int np = 0;
    HNode *heap[256]; int hsz = 0;
    for (int i = 0; i < 256; i++) {
        if (freqs[i] > 0) {
            pool[np] = (HNode){ freqs[i], i, NULL, NULL };
            heap[hsz] = &pool[np++];
            huf_up(heap, hsz++);
        }
    }
    while (hsz > 1) {
        HNode *a = heap[0]; heap[0] = heap[--hsz]; if (hsz > 0) huf_down(heap, hsz, 0);
        HNode *b = heap[0]; heap[0] = heap[--hsz]; if (hsz > 0) huf_down(heap, hsz, 0);
        pool[np] = (HNode){ a->w + b->w, -1, a, b };
        heap[hsz] = &pool[np++];
        huf_up(heap, hsz++);
    }
    int32_t bits = huf_wsum(heap[0], 0);
    for (int i = 0; i < 256; i++) bits = (int32_t)(((int64_t)bits * 3 + freqs[i]) % 1000003);
    return bits;
}

/* ============================================================================
 * 19. graph/word-ladder-bfs (real 4-char string hash set + BFS)
 * ============================================================================ */
static char wl_words[256][5];
static int wl_nwords = 0;
static void init_wl(void) {
    static const char alpha[4] = { 'a', 'b', 'c', 'd' };
    wl_nwords = 0;
    for (int i = 0; i < 256; i++) {
        if ((i * 7 + 3) % 10 < 7 || i == 0 || i == 255) {
            wl_words[wl_nwords][0] = alpha[(i / 64) & 3];
            wl_words[wl_nwords][1] = alpha[(i / 16) & 3];
            wl_words[wl_nwords][2] = alpha[(i / 4) & 3];
            wl_words[wl_nwords][3] = alpha[i & 3];
            wl_words[wl_nwords][4] = '\0';
            wl_nwords++;
        }
    }
}
static inline uint32_t hash_str4(const char *s) {
    uint32_t h = 2166136261u;
    for (int i = 0; i < 4; i++) { h ^= (uint8_t)s[i]; h *= 16777619u; }
    return h;
}
static int cmp_str_dist(const void *a, const void *b) {
    return strcmp(*(const char *const *)a, *(const char *const *)b);
}
static int32_t bench_graph_word_ladder(void) {
    int nw = opaque_i32(wl_nwords);
    /* Open-addressing hash table of 512 slots storing word index + distance */
    int ht_idx[512]; int32_t dist[256];
    for (int i = 0; i < 512; i++) ht_idx[i] = -1;
    for (int i = 0; i < nw; i++) {
        dist[i] = -1;
        uint32_t slot = hash_str4(wl_words[i]) & 511u;
        while (ht_idx[slot] != -1) slot = (slot + 1) & 511u;
        ht_idx[slot] = i;
    }
    static const char alpha[4] = { 'a', 'b', 'c', 'd' };
    int q[256], qh = 0, qt = 0;
    dist[0] = 0; q[qt++] = 0;
    while (qh < qt) {
        int u = q[qh++];
        char cand[5]; memcpy(cand, wl_words[u], 5);
        for (int pos = 0; pos < 4; pos++) {
            char orig = cand[pos];
            for (int c = 0; c < 4; c++) {
                if (alpha[c] == orig) continue;
                cand[pos] = alpha[c];
                uint32_t slot = hash_str4(cand) & 511u;
                while (ht_idx[slot] != -1) {
                    int v = ht_idx[slot];
                    if (memcmp(wl_words[v], cand, 4) == 0) {
                        if (dist[v] < 0) { dist[v] = dist[u] + 1; q[qt++] = v; }
                        break;
                    }
                    slot = (slot + 1) & 511u;
                }
            }
            cand[pos] = orig;
        }
    }
    /* wl_words is already in sorted lexicographic order */
    (void)cmp_str_dist;
    int32_t total = 0;
    for (int i = 0; i < nw; i++) {
        if (dist[i] >= 0) total = (int32_t)(((int64_t)total * 31 + dist[i] + 1) % 1000003);
    }
    return total;
}

/* ============================================================================
 * 20. geom/rect-sweep-500
 * ============================================================================ */
typedef struct { int32_t x, y1, y2, delta; } REvent;
static REvent rs_ev[1000], rs_sorted[1000];
static void init_rs(void) {
    for (int i = 0; i < 500; i++) {
        int x1 = (i * 37 + 11) % 420;
        int y1 = (i * 53 + 7) % 420;
        int w = 10 + (i * 19 + 3) % 70;
        int h = 10 + (i * 23 + 5) % 70;
        rs_ev[i * 2] = (REvent){ x1, y1, y1 + h, 1 };
        rs_ev[i * 2 + 1] = (REvent){ x1 + w, y1, y1 + h, -1 };
    }
}
static int cmp_rev(const void *a, const void *b) {
    int32_t xa = ((const REvent *)a)->x, xb = ((const REvent *)b)->x;
    return (xa > xb) - (xa < xb);
}
static int32_t bench_geom_rect_sweep(void) {
    int n = opaque_i32(1000);
    memcpy(rs_sorted, rs_ev, sizeof(rs_ev));
    qsort(rs_sorted, (size_t)n, sizeof(REvent), cmp_rev);
    int32_t cover[500] = {0};
    int32_t prev_x = 0, active = 0, area = 0;
    for (int i = 0; i < n; i++) {
        REvent ev = rs_sorted[i];
        area = (int32_t)((area + (int64_t)(ev.x - prev_x) * active) % 1000003);
        for (int y = ev.y1; y < ev.y2; y++) {
            int32_t c = cover[y], c2 = c + ev.delta;
            cover[y] = c2;
            if (c == 0 && c2 > 0) active++;
            else if (c > 0 && c2 == 0) active--;
        }
        prev_x = ev.x;
    }
    return area;
}

/* ============================================================================
 * 21. cache/lru-2000 & 22. cache/lfu-2000 (idiomatic C hash table + O(1) DLL / heap)
 * ============================================================================ */
typedef struct { uint8_t is_put; int32_t k, v; } CacheOp;
static CacheOp lru_ops[2000], lfu_ops[2000];
static void init_caches(void) {
    for (int i = 0; i < 2000; i++) {
        lru_ops[i] = (CacheOp){ (uint8_t)(i % 3 == 0), (i * 37 + 13) % 192, (i * 11 + 5) % 997 };
        lfu_ops[i] = (CacheOp){ (uint8_t)(i % 3 == 0), (i * 29 + 7) % 180, (i * 13 + 3) % 997 };
    }
}
static inline uint32_t hash_i32(int32_t k) {
    uint32_t x = (uint32_t)k;
    x = ((x >> 16) ^ x) * 0x45d9f3bu;
    return (x >> 16) ^ x;
}
static int32_t bench_cache_lru(void) {
    int n = opaque_i32(2000);
    /* Open-addressing hash map (512 slots) -> node index in doubly-linked list (cap=128) */
    typedef struct { int32_t k, v; int prev, next; } LruNode;
    LruNode nodes[128];
    int ht_key[512], ht_node[512]; /* ht_node: -1 empty, -2 tombstone */
    for (int i = 0; i < 512; i++) ht_node[i] = -1;
    int head = -1, tail = -1, sz = 0;
    int32_t acc = 0;
    for (int i = 0; i < n; i++) {
        CacheOp op = lru_ops[i];
        uint32_t s = hash_i32(op.k) & 511u;
        int found = -1, first_tomb = -1;
        while (ht_node[s] != -1) {
            if (ht_node[s] == -2) { if (first_tomb < 0) first_tomb = (int)s; }
            else if (ht_key[s] == op.k) { found = ht_node[s]; break; }
            s = (s + 1) & 511u;
        }
        if (!op.is_put) {
            if (found < 0) { acc = (int32_t)(((int64_t)acc * 3 + 1) % 1000003); continue; }
            acc = (int32_t)(((int64_t)acc * 3 + nodes[found].v) % 1000003);
            /* move found to head */
            if (found != head) {
                if (nodes[found].prev >= 0) nodes[nodes[found].prev].next = nodes[found].next;
                if (nodes[found].next >= 0) nodes[nodes[found].next].prev = nodes[found].prev;
                if (found == tail) tail = nodes[found].prev;
                nodes[found].prev = -1; nodes[found].next = head;
                if (head >= 0) nodes[head].prev = found;
                head = found;
            }
        } else {
            if (found >= 0) {
                nodes[found].v = op.v;
                if (found != head) {
                    if (nodes[found].prev >= 0) nodes[nodes[found].prev].next = nodes[found].next;
                    if (nodes[found].next >= 0) nodes[nodes[found].next].prev = nodes[found].prev;
                    if (found == tail) tail = nodes[found].prev;
                    nodes[found].prev = -1; nodes[found].next = head;
                    if (head >= 0) nodes[head].prev = found;
                    head = found;
                }
            } else {
                int idx;
                if (sz < 128) {
                    idx = sz++;
                } else {
                    /* evict tail */
                    idx = tail;
                    uint32_t es = hash_i32(nodes[idx].k) & 511u;
                    while (ht_node[es] != -1) {
                        if (ht_node[es] == idx) { ht_node[es] = -2; break; }
                        es = (es + 1) & 511u;
                    }
                    tail = nodes[idx].prev;
                    if (tail >= 0) nodes[tail].next = -1;
                    else head = -1;
                }
                nodes[idx] = (LruNode){ op.k, op.v, -1, head };
                if (head >= 0) nodes[head].prev = idx;
                else tail = idx;
                head = idx;
                uint32_t ins = first_tomb >= 0 ? (uint32_t)first_tomb : s;
                ht_key[ins] = op.k; ht_node[ins] = idx;
            }
        }
    }
    return acc;
}
static int32_t bench_cache_lfu(void) {
    int n = opaque_i32(2000);
    /* Hash map (512 slots) -> indexed min-heap (cap=128) ordered by (freq, tick) */
    typedef struct { int32_t k, v, freq, tick; } LfuItem;
    LfuItem items[128];
    int ht_key[512], ht_pos[512];
    for (int i = 0; i < 512; i++) ht_pos[i] = -1;
    int sz = 0, clk = 0;
    int32_t acc = 0;
    /* Helpers via inline loops keeping ht_pos synchronized on heap swaps */
    #define LFU_LESS(a, b) ((a).freq < (b).freq || ((a).freq == (b).freq && (a).tick < (b).tick))
    #define LFU_HT_SET(key, newp) do { \
        uint32_t _ht_slot = hash_i32(key) & 511u; \
        while (ht_pos[_ht_slot] != -1) { if (ht_pos[_ht_slot] >= 0 && ht_key[_ht_slot] == (key)) { ht_pos[_ht_slot] = (newp); break; } _ht_slot = (_ht_slot + 1) & 511u; } \
    } while (0)
    #define LFU_SIFT_DOWN(start) do { \
        int _i = (start); \
        for (;;) { \
            int _l = _i * 2 + 1; if (_l >= sz) break; \
            int _s = (_l + 1 < sz && LFU_LESS(items[_l + 1], items[_l])) ? _l + 1 : _l; \
            if (LFU_LESS(items[_s], items[_i])) { \
                LfuItem _t = items[_i]; items[_i] = items[_s]; items[_s] = _t; \
                LFU_HT_SET(items[_i].k, _i); LFU_HT_SET(items[_s].k, _s); \
                _i = _s; \
            } else break; \
        } \
    } while (0)
    #define LFU_SIFT_UP(start) do { \
        int _i = (start); \
        while (_i > 0) { \
            int _p = (_i - 1) >> 1; \
            if (LFU_LESS(items[_i], items[_p])) { \
                LfuItem _t = items[_i]; items[_i] = items[_p]; items[_p] = _t; \
                LFU_HT_SET(items[_i].k, _i); LFU_HT_SET(items[_p].k, _p); \
                _i = _p; \
            } else break; \
        } \
    } while (0)
    for (int i = 0; i < n; i++) {
        CacheOp op = lfu_ops[i];
        uint32_t s = hash_i32(op.k) & 511u;
        int found = -1, first_tomb = -1;
        while (ht_pos[s] != -1) {
            if (ht_pos[s] == -2) { if (first_tomb < 0) first_tomb = (int)s; }
            else if (ht_key[s] == op.k) { found = ht_pos[s]; break; }
            s = (s + 1) & 511u;
        }
        if (!op.is_put) {
            if (found < 0) { acc = (int32_t)(((int64_t)acc * 5 + 1) % 1000003); continue; }
            acc = (int32_t)(((int64_t)acc * 5 + items[found].v) % 1000003);
            items[found].freq++; items[found].tick = ++clk;
            LFU_SIFT_DOWN(found);
        } else {
            ++clk;
            if (found >= 0) {
                items[found].v = op.v; items[found].freq++; items[found].tick = clk;
                LFU_SIFT_DOWN(found);
            } else {
                if (sz >= 128) {
                    LFU_HT_SET(items[0].k, -2);
                    items[0] = (LfuItem){ op.k, op.v, 1, clk };
                    uint32_t ins = first_tomb >= 0 ? (uint32_t)first_tomb : s;
                    ht_key[ins] = op.k; ht_pos[ins] = 0;
                    LFU_SIFT_DOWN(0);
                } else {
                    int idx = sz++;
                    items[idx] = (LfuItem){ op.k, op.v, 1, clk };
                    uint32_t ins = first_tomb >= 0 ? (uint32_t)first_tomb : s;
                    ht_key[ins] = op.k; ht_pos[ins] = idx;
                    LFU_SIFT_UP(idx);
                }
            }
        }
    }
    #undef LFU_LESS
    #undef LFU_HT_SET
    #undef LFU_SIFT_DOWN
    #undef LFU_SIFT_UP
    return acc;
}

/* ============================================================================
 * 23. trie/prefix-scores-1000
 * ============================================================================ */
static uint8_t tr_words[1000][8];
static uint8_t tr_lens[1000];
static void init_trie(void) {
    for (int i = 0; i < 1000; i++) {
        int len = 4 + (i % 5);
        tr_lens[i] = (uint8_t)len;
        for (int j = 0; j < len; j++) tr_words[i][j] = (uint8_t)((i * (j + 3) + j * 5 + 1) % 8);
    }
}
static int32_t bench_trie_prefix_scores(void) {
    int n = opaque_i32(1000);
    int32_t children[6000 * 8], counts[6000];
    memset(children, -1, sizeof(children));
    memset(counts, 0, sizeof(counts));
    int next_node = 1;
    for (int i = 0; i < n; i++) {
        int node = 0;
        for (int j = 0; j < tr_lens[i]; j++) {
            int slot = node * 8 + tr_words[i][j];
            int nxt = children[slot];
            if (nxt == -1) { nxt = next_node++; children[slot] = nxt; counts[nxt] = 1; }
            else counts[nxt]++;
            node = nxt;
        }
    }
    int32_t acc = 0;
    for (int i = 0; i < n; i++) {
        int node = 0, s = 0;
        for (int j = 0; j < tr_lens[i]; j++) {
            int nxt = children[node * 8 + tr_words[i][j]];
            if (nxt == -1) break;
            s += counts[nxt];
            node = nxt;
        }
        acc = (int32_t)(((int64_t)acc * 7 + s) % 1000003);
    }
    return acc;
}

/* ============================================================================
 * 24. bits/bloom-filter-5000
 * ============================================================================ */
static inline int32_t bf_h1(int32_t x) { return ps_mod((x * 26543 + 17) ^ ((uint32_t)x >> 4), 16384); }
static inline int32_t bf_h2(int32_t x) { return ps_mod((x * 15973 + 97) ^ ((uint32_t)x >> 6), 16384); }
static inline int32_t bf_h3(int32_t x) { return ps_mod((x * 31337 + 53) ^ ((uint32_t)x >> 3), 16384); }
static int32_t bench_bits_bloom(void) {
    int32_t n = opaque_i32(2500);
    uint16_t words[1024] = {0};
    for (int32_t i = 0; i < n; i++) {
        int32_t k = i * 2;
        int32_t p1 = bf_h1(k), p2 = bf_h2(k), p3 = bf_h3(k);
        words[p1 >> 4] |= (uint16_t)(1u << (p1 & 15));
        words[p2 >> 4] |= (uint16_t)(1u << (p2 & 15));
        words[p3 >> 4] |= (uint16_t)(1u << (p3 & 15));
    }
    int32_t hits = 0;
    for (int32_t i = 0; i < n * 2; i++) {
        int32_t p1 = bf_h1(i);
        if (!(words[p1 >> 4] & (1u << (p1 & 15)))) continue;
        int32_t p2 = bf_h2(i);
        if (!(words[p2 >> 4] & (1u << (p2 & 15)))) continue;
        int32_t p3 = bf_h3(i);
        if (words[p3 >> 4] & (1u << (p3 & 15))) hits++;
    }
    return hits;
}

/* ============================================================================
 * 25. algo/sliding-window-5000
 * ============================================================================ */
static int32_t sw_xs[5000];
static void init_sw(void) {
    for (int i = 0; i < 5000; i++) sw_xs[i] = 1 + (i * 73 + 19) % 1000;
}
static int32_t bench_algo_sliding_window(void) {
    int n = opaque_i32(5000), k = 64;
    int deq[5000], hd = 0, tl = 0;
    int32_t s1 = 0;
    for (int i = 0; i < n; i++) {
        int32_t v = sw_xs[i];
        if (hd < tl && deq[hd] <= i - k) hd++;
        while (tl > hd && sw_xs[deq[tl - 1]] <= v) tl--;
        deq[tl++] = i;
        if (i >= k - 1) s1 = (s1 + sw_xs[deq[hd]]) % 1000003;
    }
    int stk[5001], sp = 0;
    int32_t best = 0;
    for (int i = 0; i <= n; i++) {
        int32_t h = i < n ? sw_xs[i] : 0;
        while (sp > 0 && sw_xs[stk[sp - 1]] > h) {
            int32_t th = sw_xs[stk[--sp]];
            int width = sp == 0 ? i : i - stk[sp - 1] - 1;
            int32_t area = th * width;
            if (area > best) best = area;
        }
        stk[sp++] = i;
    }
    return (s1 + best) % 1000003;
}

/* ============================================================================
 * 26. num/dot-product-5000
 * ============================================================================ */
static double dp_xs[5000], dp_ys[5000];
static void init_dot(void) {
    for (int i = 0; i < 5000; i++) {
        dp_xs[i] = (double)((i * 17 + 3) % 97) * 0.125 + 0.5;
        dp_ys[i] = (double)((i * 31 + 7) % 89) * 0.125 + 0.25;
    }
}
static double c_dot_norm(const double *a, const double *b, int n) {
    double dot = 0.0, sx = 0.0, sy = 0.0;
    for (int i = 0; i < n; i++) { dot += a[i] * b[i]; sx += a[i] * a[i]; sy += b[i] * b[i]; }
    return dot / (sqrt(sx) * sqrt(sy) + 1.0) + dot * 0.001;
}
static double c_taxed(double rate, const double *a, int n) {
    double acc = 0.0;
    for (int i = 0; i < n; i++) acc += a[i] * rate + 0.25;
    return acc;
}
static int32_t bench_num_dot_product(void) {
    int n = opaque_i32(5000);
    double r1 = c_dot_norm(dp_xs, dp_ys, n);
    double r2 = c_dot_norm(dp_ys, dp_xs, n);
    double r3 = c_taxed(1.07, dp_xs, n) + c_taxed(1.13, dp_ys, n);
    return ps_mod((int64_t)floor((r1 + r2 + r3 * 0.01) * 100.0), 1000003);
}

/* ============================================================================
 * 27. num/n-body-50
 * ============================================================================ */
typedef struct { double x, y, z, vx, vy, vz, mass; } Body;
static Body nb_init[24];
static void init_nbody(void) {
    for (int i = 0; i < 24; i++) {
        double fi = (double)(i + 1);
        nb_init[i] = (Body){
            sin(fi * 0.7) * 2.5, cos(fi * 1.1) * 2.5, sin(fi * 1.7) * 1.2,
            cos(fi * 0.5) * 0.2, sin(fi * 0.9) * 0.2, cos(fi * 1.3) * 0.1,
            0.5 + (double)(i % 5) * 0.25
        };
    }
}
static int32_t bench_num_nbody(void) {
    int steps = opaque_i32(25);
    Body b[24]; memcpy(b, nb_init, sizeof(b));
    const double dt = 0.01;
    for (int s = 0; s < steps; s++) {
        for (int i = 0; i < 24; i++) {
            for (int j = i + 1; j < 24; j++) {
                double dx = b[i].x - b[j].x, dy = b[i].y - b[j].y, dz = b[i].z - b[j].z;
                double d2 = dx * dx + dy * dy + dz * dz + 0.01;
                double inv = 1.0 / sqrt(d2);
                double mag = dt * inv * inv * inv;
                b[i].vx -= dx * b[j].mass * mag; b[i].vy -= dy * b[j].mass * mag; b[i].vz -= dz * b[j].mass * mag;
                b[j].vx += dx * b[i].mass * mag; b[j].vy += dy * b[i].mass * mag; b[j].vz += dz * b[i].mass * mag;
            }
        }
        for (int i = 0; i < 24; i++) { b[i].x += dt * b[i].vx; b[i].y += dt * b[i].vy; b[i].z += dt * b[i].vz; }
    }
    double e = 0.0;
    for (int i = 0; i < 24; i++) {
        double ke = 0.5 * b[i].mass * (b[i].vx * b[i].vx + b[i].vy * b[i].vy + b[i].vz * b[i].vz);
        double pos = fabs(b[i].x) + fabs(b[i].y) + fabs(b[i].z);
        e += ke + pos * 0.01;
    }
    return ps_mod((int64_t)floor(e * 1000.0), 1000003);
}

/* ============================================================================
 * 28. num/kmeans-200
 * ============================================================================ */
static double km_px[200], km_py[200];
static void init_kmeans(void) {
    for (int i = 0; i < 200; i++) {
        int cl = i % 8;
        km_px[i] = (double)(cl % 4) * 10.0 + (double)((i * 37 + 11) % 29 - 14) * 0.25;
        km_py[i] = (double)(cl / 4) * 10.0 + (double)((i * 53 + 7) % 29 - 14) * 0.25;
    }
}
static int32_t bench_num_kmeans(void) {
    int n = opaque_i32(200);
    double cx[8], cy[8];
    for (int c = 0; c < 8; c++) { cx[c] = km_px[c * 19]; cy[c] = km_py[c * 19]; }
    for (int it = 0; it < 15; it++) {
        double sx[8] = {0}, sy[8] = {0};
        int cnt[8] = {0};
        for (int i = 0; i < n; i++) {
            int best = 0; double best_d = 1e18;
            for (int c = 0; c < 8; c++) {
                double dx = km_px[i] - cx[c], dy = km_py[i] - cy[c], d = dx * dx + dy * dy;
                if (d < best_d) { best_d = d; best = c; }
            }
            sx[best] += km_px[i]; sy[best] += km_py[i]; cnt[best]++;
        }
        for (int c = 0; c < 8; c++) if (cnt[c] > 0) { double inv = 1.0 / cnt[c]; cx[c] = sx[c] * inv; cy[c] = sy[c] * inv; }
    }
    double s = 0.0;
    for (int c = 0; c < 8; c++) s += cx[c] * (double)(c + 1) + cy[c] * 2.0;
    return ps_mod((int64_t)floor(s * 100.0) + 1000003, 1000003);
}

/* ============================================================================
 * 29. num/image-blur-32
 * ============================================================================ */
static int32_t img_src[1024];
static void init_img(void) {
    for (int i = 0; i < 1024; i++) img_src[i] = (i * 53 + 17) % 256;
}
static int32_t bench_num_image_blur(void) {
    int sz = opaque_i32(32);
    int32_t blur[1024] = {0};
    for (int y = 1; y < sz - 1; y++) {
        int r0 = (y - 1) * sz, r1 = y * sz, r2 = (y + 1) * sz;
        for (int x = 1; x < sz - 1; x++) {
            blur[r1 + x] = (img_src[r0 + x - 1] + img_src[r0 + x] * 2 + img_src[r0 + x + 1]
                          + img_src[r1 + x - 1] * 2 + img_src[r1 + x] * 4 + img_src[r1 + x + 1] * 2
                          + img_src[r2 + x - 1] + img_src[r2 + x] * 2 + img_src[r2 + x + 1]) / 16;
        }
    }
    int32_t acc = 0;
    for (int y = 1; y < sz - 1; y++) {
        int r0 = (y - 1) * sz, r1 = y * sz, r2 = (y + 1) * sz;
        for (int x = 1; x < sz - 1; x++) {
            int32_t gx = (blur[r0 + x + 1] + blur[r1 + x + 1] * 2 + blur[r2 + x + 1])
                       - (blur[r0 + x - 1] + blur[r1 + x - 1] * 2 + blur[r2 + x - 1]);
            int32_t gy = (blur[r2 + x - 1] + blur[r2 + x] * 2 + blur[r2 + x + 1])
                       - (blur[r0 + x - 1] + blur[r0 + x] * 2 + blur[r0 + x + 1]);
            int32_t mag = (gx < 0 ? -gx : gx) + (gy < 0 ? -gy : gy);
            acc = (int32_t)(((int64_t)acc * 3 + mag) % 1000003);
        }
    }
    return acc;
}

/* ============================================================================
 * 30. num/matmul-24
 * ============================================================================ */
static double mm_a[576], mm_b[576];
static void init_mm(void) {
    for (int i = 0; i < 576; i++) {
        mm_a[i] = (double)((i * 13 + 5) % 23) * 0.25;
        mm_b[i] = (double)((i * 19 + 7) % 29) * 0.25;
    }
}
static int32_t bench_num_matmul(void) {
    int n = opaque_i32(24);
    double c[576] = {0};
    for (int i = 0; i < n; i++) {
        for (int k = 0; k < n; k++) {
            double aik = mm_a[i * n + k];
            for (int j = 0; j < n; j++) c[i * n + j] += aik * mm_b[k * n + j];
        }
    }
    double s = 0.0;
    for (int i = 0; i < n * n; i++) s += c[i];
    return ps_mod((int64_t)floor(s * 10.0), 1000003);
}

/* ============================================================================
 * 31. text/json-printer-500
 * ============================================================================ */
typedef struct { char *buf; size_t len, cap; } StrBuf;
static inline void sb_reserve(StrBuf *sb, size_t add) {
    if (sb->len + add + 1 > sb->cap) {
        sb->cap = (sb->cap ? sb->cap * 2 : 1024);
        while (sb->len + add + 1 > sb->cap) sb->cap *= 2;
        sb->buf = (char *)realloc(sb->buf, sb->cap);
    }
}
static inline void sb_ch(StrBuf *sb, char c) { sb_reserve(sb, 1); sb->buf[sb->len++] = c; }
static inline void sb_str(StrBuf *sb, const char *s) { size_t n = strlen(s); sb_reserve(sb, n); memcpy(sb->buf + sb->len, s, n); sb->len += n; }
static inline void sb_esc(StrBuf *sb, const char *s) {
    sb_ch(sb, '"');
    for (const char *p = s; *p; p++) {
        if (*p == '"') sb_str(sb, "\\\"");
        else if (*p == '\\') sb_str(sb, "\\\\");
        else if (*p == '\n') sb_str(sb, "\\n");
        else sb_ch(sb, *p);
    }
    sb_ch(sb, '"');
}
static inline void sb_int(StrBuf *sb, int32_t v) { char tmp[16]; int n = snprintf(tmp, sizeof(tmp), "%d", v); sb_reserve(sb, (size_t)n); memcpy(sb->buf + sb->len, tmp, (size_t)n); sb->len += (size_t)n; }

static char jp_names[100][32];
static void init_jp(void) {
    for (int i = 0; i < 100; i++) {
        if (i % 7 == 0) snprintf(jp_names[i], 32, "item_%d\\\"ok", i);
        else snprintf(jp_names[i], 32, "item_%d", i);
    }
}
static int32_t bench_text_json_printer(void) {
    int n = opaque_i32(100);
    StrBuf sb = { NULL, 0, 0 };
    sb_reserve(&sb, 16384);
    sb_ch(&sb, '[');
    for (int i = 0; i < n; i++) {
        if (i > 0) sb_ch(&sb, ',');
        sb_str(&sb, "{\"id\":"); sb_int(&sb, i);
        sb_str(&sb, ",\"name\":"); sb_esc(&sb, jp_names[i]);
        sb_str(&sb, ",\"active\":"); sb_str(&sb, (i % 2 == 0) ? "true" : "false");
        sb_str(&sb, ",\"tags\":["); sb_int(&sb, i % 5); sb_ch(&sb, ','); sb_int(&sb, (i * 3) % 11); sb_ch(&sb, ',');
        if (i % 4 == 0) sb_str(&sb, "null"); else sb_esc(&sb, "std");
        sb_str(&sb, "]}");
    }
    sb_ch(&sb, ']');
    int32_t h = 0;
    for (size_t i = 0; i < sb.len; i++) h = (int32_t)(((int64_t)h * 31 + (unsigned char)sb.buf[i]) % 1000003);
    int32_t res = (int32_t)(((int64_t)sb.len * 17 + h) % 1000003);
    free(sb.buf);
    return res;
}

/* ============================================================================
 * 32. text/json-diff-200 (real dynamic JSON object tree + recursive patch diff)
 * ============================================================================ */
enum { JV_NULL = 0, JV_BOOL, JV_INT, JV_STR, JV_OBJ };
typedef struct JField JField;
typedef struct JVal {
    uint8_t tag;
    int32_t iv;
    const char *sv;
    JField *fields;
    int nfields;
} JVal;
struct JField { const char *key; JVal val; };
enum { PT_ADD = 0, PT_REM, PT_CHG, PT_NEST };
typedef struct JPatch { uint8_t tag; const char *key; JVal val; struct JPatch *sub; int nsub; } JPatch;

static JVal jd_left_objs[200], jd_right_objs[200];
static JField jd_field_pool[4096];
static int jd_fp_len = 0;

static JVal make_jobj(int variant, int i) {
    JField *meta = &jd_field_pool[jd_fp_len]; jd_fp_len += 2;
    meta[0] = (JField){ "tag", (JVal){ JV_STR, 0, (variant == 1 && i % 6 == 0) ? "new" : "old", NULL, 0 } };
    meta[1] = (JField){ "ver", (JVal){ JV_INT, 1 + (variant == 1 && i % 4 == 0 ? 1 : 0), NULL, NULL, 0 } };
    /* Keep keys in sorted lexicographic order just like Data.Map */
    JField *top = &jd_field_pool[jd_fp_len];
    int k = 0;
    if (variant == 1 && i % 13 == 0) top[k++] = (JField){ "extra", (JVal){ JV_INT, i + 1, NULL, NULL, 0 } };
    top[k++] = (JField){ "flag", (JVal){ JV_BOOL, ((i + variant * (i % 9 == 0 ? 1 : 0)) % 2) == 0, NULL, NULL, 0 } };
    top[k++] = (JField){ "id", (JVal){ JV_INT, i, NULL, NULL, 0 } };
    if (variant == 0 && i % 11 == 0) top[k++] = (JField){ "legacy", (JVal){ JV_NULL, 0, NULL, NULL, 0 } };
    top[k++] = (JField){ "meta", (JVal){ JV_OBJ, 0, NULL, meta, 2 } };
    top[k++] = (JField){ "score", (JVal){ JV_INT, (i * 13 + variant * (i % 5 == 0 ? 7 : 0)) % 500, NULL, NULL, 0 } };
    jd_fp_len += k;
    return (JVal){ JV_OBJ, 0, NULL, top, k };
}
static void init_jd(void) {
    jd_fp_len = 0;
    for (int i = 0; i < 200; i++) {
        jd_left_objs[i] = make_jobj(0, i);
        jd_right_objs[i] = make_jobj(1, i);
    }
}
static bool jval_eq(const JVal *a, const JVal *b) {
    if (a->tag != b->tag) return false;
    switch (a->tag) {
    case JV_NULL: return true;
    case JV_BOOL: case JV_INT: return a->iv == b->iv;
    case JV_STR: return strcmp(a->sv, b->sv) == 0;
    default:
        if (a->nfields != b->nfields) return false;
        for (int i = 0; i < a->nfields; i++) {
            if (strcmp(a->fields[i].key, b->fields[i].key) != 0 || !jval_eq(&a->fields[i].val, &b->fields[i].val)) return false;
        }
        return true;
    }
}
static const JVal *jobj_lookup(const JVal *o, const char *key) {
    int lo = 0, hi = o->nfields - 1;
    while (lo <= hi) {
        int mid = (lo + hi) >> 1;
        int c = strcmp(o->fields[mid].key, key);
        if (c == 0) return &o->fields[mid].val;
        if (c < 0) lo = mid + 1; else hi = mid - 1;
    }
    return NULL;
}
static JPatch jd_patch_pool[2048];
static int jd_pp_len = 0;
static int jdiff_obj(const JVal *a, const JVal *b, JPatch **out_ptr) {
    JPatch tmp[16]; int nt = 0;
    for (int i = 0; i < a->nfields; i++) {
        const char *k = a->fields[i].key;
        const JVal *vb = jobj_lookup(b, k);
        if (!vb) tmp[nt++] = (JPatch){ PT_REM, k, {0}, NULL, 0 };
        else if (!jval_eq(&a->fields[i].val, vb)) {
            if (a->fields[i].val.tag == JV_OBJ && vb->tag == JV_OBJ) {
                JPatch *sub = NULL;
                int nsub = jdiff_obj(&a->fields[i].val, vb, &sub);
                if (nsub > 0) tmp[nt++] = (JPatch){ PT_NEST, k, {0}, sub, nsub };
            } else {
                tmp[nt++] = (JPatch){ PT_CHG, k, *vb, NULL, 0 };
            }
        }
    }
    for (int i = 0; i < b->nfields; i++) {
        if (!jobj_lookup(a, b->fields[i].key)) tmp[nt++] = (JPatch){ PT_ADD, b->fields[i].key, b->fields[i].val, NULL, 0 };
    }
    JPatch *dst = &jd_patch_pool[jd_pp_len];
    memcpy(dst, tmp, (size_t)nt * sizeof(JPatch));
    jd_pp_len += nt;
    *out_ptr = dst;
    return nt;
}
static int32_t score_patch(const JPatch *p) {
    if (p->tag == PT_ADD) return 3;
    if (p->tag == PT_REM) return 5;
    if (p->tag == PT_CHG) {
        if (p->val.tag == JV_INT) return 7 + (p->val.iv % 19);
        if (p->val.tag == JV_BOOL) return p->val.iv ? 11 : 13;
        return 17;
    }
    int32_t acc = 1;
    for (int i = 0; i < p->nsub; i++) acc = (int32_t)(((int64_t)acc * 3 + score_patch(&p->sub[i])) % 1000003);
    return acc;
}
static int32_t bench_text_json_diff(void) {
    int n = opaque_i32(200);
    int32_t total = 0;
    for (int i = 0; i < n; i++) {
        jd_pp_len = 0;
        JPatch *ps = NULL;
        int np = jdiff_obj(&jd_left_objs[i], &jd_right_objs[i], &ps);
        for (int k = 0; k < np; k++) total = (int32_t)(((int64_t)total * 7 + score_patch(&ps[k])) % 1000003);
    }
    return total;
}

/* ============================================================================
 * 33. text/csv-report-500
 * ============================================================================ */
static char *csv_text = NULL;
static void init_csv(void) {
    const char *cats[8] = { "books", "food", "tech", "home", "music", "games", "tools", "sport" };
    StrBuf sb = { NULL, 0, 0 };
    sb_reserve(&sb, 32768);
    for (int i = 0; i < 500; i++) {
        if (i > 0) sb_ch(&sb, '\n');
        char line[96];
        int qty = 1 + (i * 3) % 9;
        int price = 100 + (i * 47 + 19) % 900;
        if (i % 5 == 0) snprintf(line, sizeof(line), "%d,%s,%d,%d,\"item, %d\"", i, cats[i % 8], qty, price, i);
        else snprintf(line, sizeof(line), "%d,%s,%d,%d,item_%d", i, cats[i % 8], qty, price, i);
        sb_str(&sb, line);
    }
    sb_ch(&sb, '\0');
    csv_text = sb.buf;
}
static int32_t bench_text_csv_report(void) {
    const char *volatile sv = csv_text;
    const char *p = sv;
    /* Sorted category order: books(0), food(1), games(2), home(3), music(4), sport(5), tech(6), tools(7) */
    const char *sorted_cats[8] = { "books", "food", "games", "home", "music", "sport", "tech", "tools" };
    int32_t cnt[8] = {0}, tot[8] = {0}, mx[8] = {0};
    while (*p) {
        /* field 0: id */
        while (*p && *p != ',' && *p != '\n') p++;
        if (*p == ',') p++;
        /* field 1: cat */
        const char *cs = p;
        while (*p && *p != ',' && *p != '\n') p++;
        size_t clen = (size_t)(p - cs);
        if (*p == ',') p++;
        /* field 2: qty */
        int32_t qty = 0;
        while (*p >= '0' && *p <= '9') qty = qty * 10 + (*p++ - '0');
        while (*p && *p != ',' && *p != '\n') p++;
        if (*p == ',') p++;
        /* field 3: price */
        int32_t price = 0;
        while (*p >= '0' && *p <= '9') price = price * 10 + (*p++ - '0');
        while (*p && *p != '\n') p++;
        if (*p == '\n') p++;
        int ci = -1;
        for (int k = 0; k < 8; k++) if (strlen(sorted_cats[k]) == clen && memcmp(sorted_cats[k], cs, clen) == 0) { ci = k; break; }
        if (ci >= 0) {
            int32_t amt = qty * price;
            cnt[ci]++;
            tot[ci] += amt;
            if (amt > mx[ci]) mx[ci] = amt;
        }
    }
    int32_t acc = 0;
    for (int k = 0; k < 8; k++) {
        if (cnt[k] > 0) acc = (int32_t)(((int64_t)acc * 31 + cnt[k] * 7 + tot[k] + mx[k]) % 1000003);
    }
    return acc;
}

/* ============================================================================
 * 34. text/markdown-render-200
 * ============================================================================ */
static char *md_doc = NULL;
static void init_md(void) {
    StrBuf sb = { NULL, 0, 0 };
    sb_reserve(&sb, 16384);
    for (int i = 0; i < 200; i++) {
        if (i > 0) sb_ch(&sb, '\n');
        char line[128];
        switch (i % 5) {
        case 0: snprintf(line, sizeof(line), "# Section %d with `code_%d`", i, i); break;
        case 1: snprintf(line, sizeof(line), "## Sub **bold%d** item", i); break;
        case 2: snprintf(line, sizeof(line), "- bullet `k%d` and **val%d**", i, i); break;
        case 3: snprintf(line, sizeof(line), "### Note %d", i); break;
        default: snprintf(line, sizeof(line), "Plain text line %d with `inline` and **emphasis** end.", i); break;
        }
        sb_str(&sb, line);
    }
    sb_ch(&sb, '\0');
    md_doc = sb.buf;
}
static void md_render_inlines(StrBuf *sb, const char *s, size_t n) {
    for (size_t i = 0; i < n; ) {
        if (s[i] == '`') {
            size_t e = i + 1;
            while (e < n && s[e] != '`') e++;
            sb_str(sb, "<code>");
            sb_reserve(sb, e - (i + 1));
            memcpy(sb->buf + sb->len, s + i + 1, e - (i + 1));
            sb->len += e - (i + 1);
            sb_str(sb, "</code>");
            i = e + 1;
        } else if (s[i] == '*' && i + 1 < n && s[i + 1] == '*') {
            size_t e = i + 2;
            while (e < n && s[e] != '*') e++;
            sb_str(sb, "<strong>");
            sb_reserve(sb, e - (i + 2));
            memcpy(sb->buf + sb->len, s + i + 2, e - (i + 2));
            sb->len += e - (i + 2);
            sb_str(sb, "</strong>");
            i = e + 2;
        } else {
            sb_ch(sb, s[i++]);
        }
    }
}
static int32_t bench_text_markdown(void) {
    const char *volatile sv = md_doc;
    const char *p = sv;
    StrBuf sb = { NULL, 0, 0 };
    sb_reserve(&sb, 16384);
    bool first = true;
    while (*p) {
        const char *ls = p;
        while (*p && *p != '\n') p++;
        size_t len = (size_t)(p - ls);
        if (!first) sb_ch(&sb, '\n');
        first = false;
        if (len >= 3 && memcmp(ls, "###", 3) == 0) {
            sb_str(&sb, "<h3>"); if (len > 4) md_render_inlines(&sb, ls + 4, len - 4); sb_str(&sb, "</h3>");
        } else if (len >= 2 && memcmp(ls, "##", 2) == 0) {
            sb_str(&sb, "<h2>"); if (len > 3) md_render_inlines(&sb, ls + 3, len - 3); sb_str(&sb, "</h2>");
        } else if (len >= 1 && ls[0] == '#') {
            sb_str(&sb, "<h1>"); if (len > 2) md_render_inlines(&sb, ls + 2, len - 2); sb_str(&sb, "</h1>");
        } else if (len >= 2 && memcmp(ls, "- ", 2) == 0) {
            sb_str(&sb, "<li>"); md_render_inlines(&sb, ls + 2, len - 2); sb_str(&sb, "</li>");
        } else {
            sb_str(&sb, "<p>"); md_render_inlines(&sb, ls, len); sb_str(&sb, "</p>");
        }
        if (*p == '\n') p++;
    }
    int32_t h = 0;
    for (size_t i = 0; i < sb.len; i++) h = (int32_t)(((int64_t)h * 31 + (unsigned char)sb.buf[i]) % 1000003);
    int32_t res = (int32_t)(((int64_t)sb.len * 13 + h) % 1000003);
    free(sb.buf);
    return res;
}

/* ============================================================================
 * 35. text/lz77-rle-1000
 * ============================================================================ */
static int32_t lz_in[1000];
static void init_lz(void) {
    for (int i = 0; i < 1000; i++) {
        int blk = i % 32;
        lz_in[i] = blk < 16 ? 65 + (blk % 6) : 65 + (i * 7 + blk) % 12;
    }
}
static int32_t bench_text_lz77(void) {
    int n = opaque_i32(1000);
    typedef struct { uint8_t is_match; int16_t a, b; } Tok;
    Tok toks[1000]; int nt = 0;
    for (int pos = 0; pos < n; ) {
        int start = pos > 64 ? pos - 64 : 0;
        int best_dist = 0, best_len = 0;
        for (int cur = start; cur < pos; cur++) {
            int l = 0;
            while (l < 18 && pos + l < n && lz_in[cur + l] == lz_in[pos + l]) l++;
            if (l > best_len) { best_len = l; best_dist = pos - cur; }
        }
        if (best_len >= 3) { toks[nt++] = (Tok){ 1, (int16_t)best_dist, (int16_t)best_len }; pos += best_len; }
        else { toks[nt++] = (Tok){ 0, (int16_t)lz_in[pos], 0 }; pos++; }
    }
    int32_t out[1000]; int no = 0;
    for (int i = 0; i < nt; i++) {
        if (!toks[i].is_match) out[no++] = toks[i].a;
        else {
            for (int k = 0; k < toks[i].b; k++) { out[no] = out[no - toks[i].a]; no++; }
        }
    }
    int32_t ck = 0;
    for (int i = 0; i < no; i++) ck = (int32_t)(((int64_t)ck * 31 + out[i]) % 1000003);
    return (int32_t)(((int64_t)nt * 17 + ck) % 1000003);
}

/* ============================================================================
 * 36. app/inventory-reducer-2000
 * ============================================================================ */
enum { ACT_ADD, ACT_RESTOCK, ACT_SELL, ACT_RESERVE, ACT_RELEASE, ACT_REPRICE, ACT_MOVE, ACT_RENAME, ACT_DISC, ACT_AUDIT };
typedef struct { uint8_t tag; int32_t a, b, c, d; char s[16]; } InvAct;
typedef struct { bool used; int32_t sku, qty, reserved, price, bin, cat; char name[16]; } InvItem;
static InvAct inv_acts[2000];
static void init_inv(void) {
    for (int i = 0; i < 2000; i++) {
        if (i < 64) {
            inv_acts[i] = (InvAct){ ACT_ADD, i, 100 + (i * 37) % 900, i % 6, i % 16, "" };
            snprintf(inv_acts[i].s, 16, "sku_%d", i);
        } else {
            int sku = (i * 23 + 7) % 64;
            switch (i % 10) {
            case 0: inv_acts[i] = (InvAct){ ACT_RESTOCK, sku, 1 + i % 12, 0, 0, "" }; break;
            case 1: inv_acts[i] = (InvAct){ ACT_SELL, sku, 1 + i % 7, 0, 0, "" }; break;
            case 2: inv_acts[i] = (InvAct){ ACT_RESERVE, sku, 1 + i % 5, 0, 0, "" }; break;
            case 3: inv_acts[i] = (InvAct){ ACT_RELEASE, sku, 1 + i % 4, 0, 0, "" }; break;
            case 4: inv_acts[i] = (InvAct){ ACT_REPRICE, sku, 120 + (i * 19) % 800, 0, 0, "" }; break;
            case 5: inv_acts[i] = (InvAct){ ACT_MOVE, sku, (i * 5) % 16, 0, 0, "" }; break;
            case 6: inv_acts[i] = (InvAct){ ACT_RENAME, sku, 0, 0, 0, "" }; snprintf(inv_acts[i].s, 16, "rn_%d", i % 31); break;
            case 7: inv_acts[i] = (InvAct){ ACT_SELL, sku, 2, 0, 0, "" }; break;
            case 8:
                if (i % 40 == 8) inv_acts[i] = (InvAct){ ACT_DISC, i % 6, 5, 0, 0, "" };
                else inv_acts[i] = (InvAct){ ACT_RESTOCK, sku, 3, 0, 0, "" };
                break;
            default: inv_acts[i] = (InvAct){ ACT_AUDIT, i % 97, 0, 0, 0, "" }; break;
            }
        }
    }
}
static int cmp_inv_sku(const void *a, const void *b) {
    int32_t sa = ((const InvItem *)a)->sku, sb = ((const InvItem *)b)->sku;
    return (sa > sb) - (sa < sb);
}
static int32_t bench_app_inventory(void) {
    int n = opaque_i32(2000);
    /* Generic open-addressing hash map (256 slots) keyed by arbitrary int32 sku */
    InvItem ht[256]; memset(ht, 0, sizeof(ht));
    int count = 0; int32_t rev = 0, aud = 0;
    #define INV_FIND(sku_val, out_slot) do { \
        uint32_t _s = hash_i32(sku_val) & 255u; \
        while (ht[_s].used && ht[_s].sku != (sku_val)) _s = (_s + 1) & 255u; \
        out_slot = (int)_s; \
    } while (0)
    for (int i = 0; i < n; i++) {
        InvAct act = inv_acts[i];
        int slot;
        switch (act.tag) {
        case ACT_ADD:
            INV_FIND(act.a, slot);
            if (!ht[slot].used) count++;
            ht[slot] = (InvItem){ true, act.a, 10, 0, act.b, act.d, act.c, "" };
            strcpy(ht[slot].name, act.s);
            break;
        case ACT_RESTOCK: INV_FIND(act.a, slot); if (ht[slot].used) ht[slot].qty += act.b; break;
        case ACT_SELL:
            INV_FIND(act.a, slot);
            if (ht[slot].used) {
                int avail = ht[slot].qty - ht[slot].reserved;
                int sold = avail < act.b ? avail : act.b;
                if (sold > 0) { ht[slot].qty -= sold; rev = (int32_t)((rev + (int64_t)sold * ht[slot].price) % 1000003); }
            }
            break;
        case ACT_RESERVE:
            INV_FIND(act.a, slot);
            if (ht[slot].used) {
                int av = ht[slot].qty - ht[slot].reserved;
                ht[slot].reserved += av < act.b ? av : act.b;
            }
            break;
        case ACT_RELEASE:
            INV_FIND(act.a, slot);
            if (ht[slot].used) {
                int r = ht[slot].reserved < act.b ? ht[slot].reserved : act.b;
                ht[slot].reserved -= r;
            }
            break;
        case ACT_REPRICE: INV_FIND(act.a, slot); if (ht[slot].used) ht[slot].price = act.b; break;
        case ACT_MOVE: INV_FIND(act.a, slot); if (ht[slot].used) ht[slot].bin = act.b; break;
        case ACT_RENAME: INV_FIND(act.a, slot); if (ht[slot].used) strcpy(ht[slot].name, act.s); break;
        case ACT_DISC:
            for (int k = 0; k < 256; k++) if (ht[k].used && ht[k].cat == act.a) {
                int np = (ht[k].price * (100 - act.b)) / 100;
                ht[k].price = np < 10 ? 10 : np;
            }
            break;
        case ACT_AUDIT: aud = (aud + act.a + count) % 1000003; break;
        }
    }
    #undef INV_FIND
    InvItem list[128]; int nl = 0;
    for (int k = 0; k < 256; k++) if (ht[k].used) list[nl++] = ht[k];
    qsort(list, (size_t)nl, sizeof(InvItem), cmp_inv_sku);
    int32_t sh = 0;
    for (int k = 0; k < nl; k++) {
        sh = (int32_t)(((int64_t)sh * 7 + list[k].qty * 3 + list[k].reserved + list[k].price + list[k].bin) % 1000003);
    }
    return (int32_t)((rev + (int64_t)aud * 13 + sh) % 1000003);
}

/* ============================================================================
 * 37. app/order-book-1000 (generic sorted price-level maps for bids & asks)
 * ============================================================================ */
typedef struct { uint8_t is_buy; int32_t price, qty; } ObOrder;
static ObOrder ob_orders[1000];
static void init_ob(void) {
    for (int i = 0; i < 1000; i++) {
        ob_orders[i] = (ObOrder){ (uint8_t)(i % 2 == 0), 95 + (i * 17 + 3) % 20, 1 + (i * 7 + 2) % 15 };
    }
}
typedef struct { int32_t price; int32_t *q; int h, t, cap; } PriceLvl;
static void lvl_push(PriceLvl *lv, int32_t qty) {
    if (lv->t >= lv->cap) {
        int nc = lv->cap ? lv->cap * 2 : 16;
        lv->q = (int32_t *)realloc(lv->q, (size_t)nc * sizeof(int32_t));
        lv->cap = nc;
    }
    lv->q[lv->t++] = qty;
}
static int lvl_find_or_insert(PriceLvl *arr, int *n, int32_t price) {
    int lo = 0, hi = *n;
    while (lo < hi) { int m = (lo + hi) >> 1; if (arr[m].price < price) lo = m + 1; else hi = m; }
    if (lo < *n && arr[lo].price == price) return lo;
    memmove(&arr[lo + 1], &arr[lo], (size_t)(*n - lo) * sizeof(PriceLvl));
    arr[lo] = (PriceLvl){ price, NULL, 0, 0, 0 };
    (*n)++;
    return lo;
}
static void lvl_remove(PriceLvl *arr, int *n, int idx) {
    free(arr[idx].q);
    memmove(&arr[idx], &arr[idx + 1], (size_t)(*n - idx - 1) * sizeof(PriceLvl));
    (*n)--;
}
static int32_t bench_app_order_book(void) {
    int n = opaque_i32(1000);
    PriceLvl bids[64], asks[64];
    int nb = 0, na = 0;
    int32_t vol = 0, turn = 0;
    for (int i = 0; i < n; i++) {
        ObOrder o = ob_orders[i];
        int32_t rem = o.qty;
        if (o.is_buy) {
            while (rem > 0 && na > 0 && asks[0].price <= o.price) {
                int32_t filled = 0, ap = asks[0].price;
                while (rem > 0 && asks[0].h < asks[0].t) {
                    int32_t q = asks[0].q[asks[0].h];
                    if (q <= rem) { rem -= q; filled += q; asks[0].h++; }
                    else { asks[0].q[asks[0].h] -= rem; filled += rem; rem = 0; }
                }
                if (asks[0].h >= asks[0].t) lvl_remove(asks, &na, 0);
                vol = (vol + filled) % 1000003;
                turn = (int32_t)((turn + (int64_t)filled * ap) % 1000003);
            }
            if (rem > 0) { int idx = lvl_find_or_insert(bids, &nb, o.price); lvl_push(&bids[idx], rem); }
        } else {
            while (rem > 0 && nb > 0 && bids[nb - 1].price >= o.price) {
                int top = nb - 1;
                int32_t filled = 0, bp = bids[top].price;
                while (rem > 0 && bids[top].h < bids[top].t) {
                    int32_t q = bids[top].q[bids[top].h];
                    if (q <= rem) { rem -= q; filled += q; bids[top].h++; }
                    else { bids[top].q[bids[top].h] -= rem; filled += rem; rem = 0; }
                }
                if (bids[top].h >= bids[top].t) lvl_remove(bids, &nb, top);
                vol = (vol + filled) % 1000003;
                turn = (int32_t)((turn + (int64_t)filled * bp) % 1000003);
            }
            if (rem > 0) { int idx = lvl_find_or_insert(asks, &na, o.price); lvl_push(&asks[idx], rem); }
        }
    }
    int32_t bc = 0, ac = 0;
    for (int k = 0; k < nb; k++) { bc += bids[k].t - bids[k].h; free(bids[k].q); }
    for (int k = 0; k < na; k++) { ac += asks[k].t - asks[k].h; free(asks[k].q); }
    return (int32_t)((turn + (int64_t)vol * 7 + bc * 13 + ac * 19) % 1000003);
}

/* ============================================================================
 * 38. app/bank-ledger-2000 (real string-keyed hash table over account names)
 * ============================================================================ */
typedef struct { uint8_t kind; const char *src; const char *dst; int32_t amt; } BankTx;
static BankTx bl_txs[2000];
static char bl_names[64][12];
static inline uint32_t hash_cstr(const char *s) {
    uint32_t h = 2166136261u;
    while (*s) { h ^= (uint8_t)*s++; h *= 16777619u; }
    return h;
}
typedef struct { const char *name; int32_t bal; } AcctPair;
static int cmp_acct_pair(const void *a, const void *b) {
    return strcmp(((const AcctPair *)a)->name, ((const AcctPair *)b)->name);
}
static void init_bl(void) {
    for (int i = 0; i < 64; i++) snprintf(bl_names[i], 12, "acct_%d", i);
    for (int i = 0; i < 2000; i++) {
        if (i < 64) bl_txs[i] = (BankTx){ 0, bl_names[i], NULL, 500 + (i * 37) % 500 };
        else if (i % 5 == 0) bl_txs[i] = (BankTx){ 0, bl_names[(i * 7) % 64], NULL, 50 + (i * 13) % 200 };
        else if (i % 5 == 1) bl_txs[i] = (BankTx){ 1, bl_names[(i * 11) % 64], NULL, 30 + (i * 17) % 300 };
        else bl_txs[i] = (BankTx){ 2, bl_names[(i * 13 + 3) % 64], bl_names[(i * 29 + 7) % 64], 20 + (i * 19) % 180 };
    }
}
static int bl_ht_get_or_ins(const char **keys, int32_t *vals, const char *name, bool insert_if_missing) {
    uint32_t s = hash_cstr(name) & 255u;
    while (keys[s] != NULL) {
        if (strcmp(keys[s], name) == 0) return (int)s;
        s = (s + 1) & 255u;
    }
    if (!insert_if_missing) return -1;
    keys[s] = name; vals[s] = 0;
    return (int)s;
}
static int32_t bench_app_bank_ledger(void) {
    int n = opaque_i32(2000);
    const char *keys[256] = {NULL};
    int32_t vals[256] = {0};
    int32_t rej = 0, fees = 0;
    for (int i = 0; i < n; i++) {
        BankTx tx = bl_txs[i];
        if (tx.kind == 0) {
            int s = bl_ht_get_or_ins(keys, vals, tx.src, true);
            vals[s] += tx.amt;
        } else if (tx.kind == 1) {
            int s = bl_ht_get_or_ins(keys, vals, tx.src, false);
            int32_t cur = s >= 0 ? vals[s] : 0;
            if (cur < tx.amt) rej++;
            else { int si = s >= 0 ? s : bl_ht_get_or_ins(keys, vals, tx.src, true); vals[si] = cur - tx.amt; }
        } else {
            int32_t fee = tx.amt / 50; if (fee < 1) fee = 1;
            int ss = bl_ht_get_or_ins(keys, vals, tx.src, false);
            int32_t cur_s = ss >= 0 ? vals[ss] : 0;
            if (strcmp(tx.src, tx.dst) == 0 || cur_s < tx.amt + fee) rej++;
            else {
                int sd = bl_ht_get_or_ins(keys, vals, tx.dst, true);
                vals[ss] -= tx.amt + fee;
                vals[sd] += tx.amt;
                fees = (fees + fee) % 1000003;
            }
        }
    }
    AcctPair list[128]; int nl = 0;
    for (int i = 0; i < 256; i++) if (keys[i]) list[nl++] = (AcctPair){ keys[i], vals[i] };
    qsort(list, (size_t)nl, sizeof(AcctPair), cmp_acct_pair);
    int32_t bsum = 0;
    for (int i = 0; i < nl; i++) bsum = (int32_t)(((int64_t)bsum * 3 + list[i].bal) % 1000003);
    return (int32_t)((bsum + (int64_t)fees * 7 + rej * 19) % 1000003);
}

/* ============================================================================
 * 39. app/sales-join-1000 (real hash-join + composite-key hash aggregation)
 * ============================================================================ */
typedef struct { int32_t id, cat, price, cost; } SProd;
typedef struct { int32_t prod_id, region, qty; } SSale;
typedef struct { bool used; int32_t region, cat, rev, prof, units; } SGrp;
static SProd sj_prods[100];
static SSale sj_sales[1000];
static void init_sj(void) {
    for (int i = 0; i < 100; i++) {
        int c = 20 + (i * 19 + 5) % 180;
        sj_prods[i] = (SProd){ i, i % 10, c + 10 + (i * 13) % 90, c };
    }
    for (int i = 0; i < 1000; i++) {
        sj_sales[i] = (SSale){ (i * 37 + 11) % 120, (i * 7 + 3) % 8, 1 + (i * 5) % 12 };
    }
}
static int cmp_sgrp(const void *a, const void *b) {
    const SGrp *ga = (const SGrp *)a, *gb = (const SGrp *)b;
    if (ga->prof != gb->prof) return ga->prof < gb->prof ? 1 : -1;
    if (ga->region != gb->region) return ga->region - gb->region;
    return ga->cat - gb->cat;
}
static int32_t bench_app_sales_join(void) {
    int ns = opaque_i32(1000);
    /* Build product hash table (256 slots) */
    int p_ht[256]; for (int i = 0; i < 256; i++) p_ht[i] = -1;
    for (int i = 0; i < 100; i++) {
        uint32_t s = hash_i32(sj_prods[i].id) & 255u;
        while (p_ht[s] != -1) s = (s + 1) & 255u;
        p_ht[s] = i;
    }
    /* Composite (region, cat) hash aggregation table (256 slots) */
    SGrp g_ht[256]; memset(g_ht, 0, sizeof(g_ht));
    for (int i = 0; i < ns; i++) {
        SSale sa = sj_sales[i];
        uint32_t ps = hash_i32(sa.prod_id) & 255u;
        int pi = -1;
        while (p_ht[ps] != -1) {
            if (sj_prods[p_ht[ps]].id == sa.prod_id) { pi = p_ht[ps]; break; }
            ps = (ps + 1) & 255u;
        }
        if (pi < 0) continue;
        SProd p = sj_prods[pi];
        uint32_t gs = hash_i32(sa.region * 1000 + p.cat) & 255u;
        while (g_ht[gs].used && (g_ht[gs].region != sa.region || g_ht[gs].cat != p.cat)) gs = (gs + 1) & 255u;
        if (!g_ht[gs].used) g_ht[gs] = (SGrp){ true, sa.region, p.cat, 0, 0, 0 };
        g_ht[gs].rev += sa.qty * p.price;
        g_ht[gs].prof += sa.qty * (p.price - p.cost);
        g_ht[gs].units += sa.qty;
    }
    SGrp list[128]; int nl = 0;
    for (int i = 0; i < 256; i++) if (g_ht[i].used) list[nl++] = g_ht[i];
    qsort(list, (size_t)nl, sizeof(SGrp), cmp_sgrp);
    int32_t acc = 0;
    for (int i = 0; i < nl; i++) {
        acc = (int32_t)(((int64_t)acc * 31 + list[i].rev + list[i].prof * 3 + list[i].units) % 1000003);
    }
    return acc;
}

/* ============================================================================
 * 40. app/spreadsheet-eval-200
 * ============================================================================ */
static int32_t ss_eval_cell(int idx, int32_t *vals, bool *done) {
    if (done[idx]) return vals[idx];
    int32_t v;
    if (idx < 20) v = 3 + (idx * 11 + 5) % 47;
    else {
        switch (idx % 5) {
        case 0: v = (ss_eval_cell(idx - 1, vals, done) + (int32_t)(((int64_t)ss_eval_cell(idx - 7, vals, done) * 3) % 1000003)) % 1000003; break;
        case 1: {
            int lo = idx > 8 ? idx - 8 : 0; int32_t s = 0;
            for (int k = lo; k < idx; k++) s = (s + ss_eval_cell(k, vals, done)) % 1000003;
            v = s; break;
        }
        case 2: {
            int32_t c = ss_eval_cell(idx - 3, vals, done);
            if ((c & 1) == 0) v = (ss_eval_cell(idx - 2, vals, done) + 11) % 1000003;
            else v = (int32_t)(((int64_t)ss_eval_cell(idx - 5, vals, done) * 2) % 1000003);
            break;
        }
        case 3: {
            int32_t a = ss_eval_cell((idx * 3) % idx, vals, done);
            int32_t b = (ss_eval_cell(idx - 1, vals, done) + 1) % 1000003;
            v = (int32_t)(((int64_t)a * b) % 1000003); break;
        }
        default: {
            int lo = idx > 5 ? idx - 5 : 0; int32_t s = 0;
            for (int k = lo; k < idx; k++) s = (s + ss_eval_cell(k, vals, done)) % 1000003;
            v = (s + ss_eval_cell(idx - 9, vals, done)) % 1000003; break;
        }
        }
    }
    vals[idx] = v; done[idx] = true;
    return v;
}
static int32_t bench_app_spreadsheet(void) {
    int n = opaque_i32(200);
    int32_t vals[200]; bool done[200] = {false};
    int32_t acc = 0;
    for (int i = 0; i < n; i++) acc = (int32_t)(((int64_t)acc * 7 + ss_eval_cell(i, vals, done)) % 1000003);
    return acc;
}

/* ============================================================================
 * Harness (identical adaptive best-of-10 batch protocol as Bench.purs)
 * ============================================================================ */
typedef struct { const char *label; int32_t (*fn)(void); } BenchEntry;

static double measure_batch(int iters, int32_t expected, int32_t (*fn)(void)) {
    double t0 = now_us();
    int32_t last = 0;
    for (int i = 0; i < iters; i++) {
        last = fn();
        g_opaque_sink ^= last;
    }
    double t1 = now_us();
    if (last != expected) {
        fprintf(stderr, "Oracle mismatch during batch: got %d expected %d\n", last, expected);
        abort();
    }
    return (t1 - t0) / (double)iters;
}

int main(void) {
    init_qs(); init_vm(); init_dsl_expr(); init_rx(); init_ed(); init_mc();
    init_wc(); init_gol(); init_dj(); init_kr(); init_huf(); init_wl();
    init_rs(); init_caches(); init_trie(); init_sw(); init_dot(); init_nbody();
    init_kmeans(); init_img(); init_mm(); init_jp(); init_jd(); init_csv();
    init_md(); init_lz(); init_inv(); init_ob(); init_bl(); init_sj();

    BenchEntry entries[] = {
        { "perceus/rbtree-ck-2000",     bench_perceus_rbtree_ck },
        { "perceus/deriv-6",            bench_perceus_deriv },
        { "perceus/cfold-12",           bench_perceus_cfold },
        { "perceus/nqueens-9",          bench_perceus_nqueens },
        { "perceus/quicksort-st-4000",  bench_perceus_quicksort },
        { "vm/stack-machine-5000",      bench_vm_stack_machine },
        { "vm/brainfuck-interp",        bench_vm_brainfuck },
        { "dsl/expr-eval-500",          bench_dsl_expr_eval },
        { "dsl/regex-deriv-500",        bench_dsl_regex_deriv },
        { "dsl/free-run-2000",          bench_dsl_free_run },
        { "dp/edit-distance-80",        bench_dp_edit_distance },
        { "dp/matrix-chain-40",         bench_dp_matrix_chain },
        { "dp/wildcard-match-100",      bench_dp_wildcard },
        { "sim/game-of-life-32",        bench_sim_game_of_life },
        { "game/sudoku-solver",         bench_game_sudoku },
        { "graph/grid-dijkstra-24",     bench_graph_dijkstra },
        { "graph/kruskal-uf-1000",      bench_graph_kruskal },
        { "graph/huffman-tree-1000",    bench_graph_huffman },
        { "graph/word-ladder-bfs",      bench_graph_word_ladder },
        { "geom/rect-sweep-500",        bench_geom_rect_sweep },
        { "cache/lru-2000",             bench_cache_lru },
        { "cache/lfu-2000",             bench_cache_lfu },
        { "trie/prefix-scores-1000",    bench_trie_prefix_scores },
        { "bits/bloom-filter-5000",     bench_bits_bloom },
        { "algo/sliding-window-5000",   bench_algo_sliding_window },
        { "num/dot-product-5000",       bench_num_dot_product },
        { "num/n-body-50",              bench_num_nbody },
        { "num/kmeans-200",             bench_num_kmeans },
        { "num/image-blur-32",          bench_num_image_blur },
        { "num/matmul-24",              bench_num_matmul },
        { "text/json-printer-500",      bench_text_json_printer },
        { "text/json-diff-200",         bench_text_json_diff },
        { "text/csv-report-500",        bench_text_csv_report },
        { "text/markdown-render-200",   bench_text_markdown },
        { "text/lz77-rle-1000",         bench_text_lz77 },
        { "app/inventory-reducer-2000", bench_app_inventory },
        { "app/order-book-1000",        bench_app_order_book },
        { "app/bank-ledger-2000",       bench_app_bank_ledger },
        { "app/sales-join-1000",        bench_app_sales_join },
        { "app/spreadsheet-eval-200",   bench_app_spreadsheet },
    };
    int count = (int)(sizeof(entries) / sizeof(entries[0]));
    /* Global warm-up */
    for (int r = 0; r < 3; r++)
        for (int i = 0; i < count; i++) g_opaque_sink ^= entries[i].fn();

    printf("{\n");
    for (int i = 0; i < count; i++) {
        int32_t expected = entries[i].fn();
        entries[i].fn(); entries[i].fn();
        int iters = 1;
        double target = 10000.0;
        while (iters < 16777216) {
            double elapsed = measure_batch(iters, expected, entries[i].fn);
            if (elapsed >= target) break;
            iters *= 2;
            target *= 0.5;
        }
        double best = 1e18;
        for (int k = 0; k < 10; k++) {
            double d = measure_batch(iters, expected, entries[i].fn);
            if (d < best) best = d;
        }
        printf("  \"%s\": {\"oracle\": %d, \"us\": %.6f, \"iters\": %d}%s\n",
               entries[i].label, expected, best, iters, i + 1 < count ? "," : "");
    }
    printf("}\n");
    return 0;
}
