#include "common.h"

static Int weighted_checksum(const Int *arr, size_t n) {
    Int total = 0;
    for (size_t i = 0; i < n; ++i) {
        total += (Int)(1 + (i & 1u)) * arr[i];
    }
    return total;
}

Int wip_pure_pattern_match(const WipInput *in) {
    Int acc = 0;
    for (size_t i = 0; i < in->op_count; ++i) {
        COp op = in->ops[i];
        switch (op.tag) {
            case 0: acc += op.a; break;
            case 1: acc -= op.a; break;
            case 2: acc += op.a + op.b; break;
            case 3: acc += op.a - op.b; break;
            case 4: acc += op.a * op.b; break;
            default: acc += (op.a == 0) ? op.b : op.c; break;
        }
    }
    return acc;
}

Int wip_pure_mutual_rec(const WipInput *in) {
    Int total = 0;
    Int depth = in->count;
    for (Int r = 10; r > 0; --r) {
        Int acc = r;
        int state = 0;
        for (Int n = depth; n > 0; --n) {
            if (state == 0) {
                acc = (acc + n) % 1000003;
                state = 1;
            } else if (state == 1) {
                acc = (acc + n * 2 + 1) % 1000003;
                state = 2;
            } else {
                acc = (acc + (n % 17) + 3) % 1000003;
                state = 0;
            }
        }
        total += acc;
    }
    return total;
}

Int wip_pure_ackermann_cps(const WipInput *in) {
    Int stack[256];
    size_t sp = 0;
    stack[sp++] = in->count;
    Int n = 3;
    while (sp > 0) {
        Int m = stack[--sp];
        if (m == 0) {
            n += 1;
        } else if (n == 0) {
            stack[sp++] = m - 1;
            n = 1;
        } else {
            stack[sp++] = m - 1;
            stack[sp++] = m;
            n -= 1;
        }
    }
    return n;
}

typedef struct ListNode {
    Int head;
    struct ListNode *tail;
} ListNode;

Int wip_pure_list_cons(const WipInput *in) {
    size_t n = (size_t)in->count;
    ListNode *pool = (ListNode *)xmalloc(n, sizeof(ListNode));
    ListNode *head = NULL;
    for (size_t k = n; k > 0; --k) {
        ListNode *nd = &pool[k - 1];
        nd->head = (Int)(k % 1000) + 1;
        nd->tail = head;
        head = nd;
    }
    Int total = 0;
    size_t idx = 0;
    for (ListNode *cur = head; cur != NULL; cur = cur->tail) {
        total += (Int)(1 + (idx & 1u)) * cur->head;
        ++idx;
    }
    free(pool);
    return total;
}

Int wip_array_map_maybe(const WipInput *in) {
    size_t n = in->left.length;
    Int *out = (Int *)xmalloc(n, sizeof(Int));
    size_t len = 0;
    for (size_t i = 0; i < n; ++i) {
        Int x = in->left.data[i];
        if (x % 3 != 0) out[len++] = x * 2 + 1;
    }
    Int res = weighted_checksum(out, len);
    free(out);
    return res;
}

Int wip_array_concat_100x100(const WipInput *in) {
    size_t total_len = 0;
    for (size_t i = 0; i < in->chunk_count; ++i) total_len += in->chunks[i].length;
    Int *flat = (Int *)xmalloc(total_len, sizeof(Int));
    size_t pos = 0;
    for (size_t i = 0; i < in->chunk_count; ++i) {
        size_t len = in->chunks[i].length;
        memcpy(flat + pos, in->chunks[i].data, len * sizeof(Int));
        pos += len;
    }
    Int res = weighted_checksum(flat, total_len);
    free(flat);
    return res;
}

typedef struct { Int fst, snd; } IntPair;

Int wip_array_zip_unzip(const WipInput *in) {
    size_t n = in->left.length;
    IntPair *zipped = (IntPair *)xmalloc(n, sizeof(IntPair));
    for (size_t i = 0; i < n; ++i) {
        zipped[i].fst = in->left.data[i];
        zipped[i].snd = in->right.data[i];
    }
    Int *left = (Int *)xmalloc(n, sizeof(Int));
    Int *right = (Int *)xmalloc(n, sizeof(Int));
    for (size_t i = 0; i < n; ++i) {
        left[i] = zipped[i].fst;
        right[i] = zipped[i].snd;
    }
    Int res = weighted_checksum(left, n) + weighted_checksum(right, n);
    free(right);
    free(left);
    free(zipped);
    return res;
}

Int wip_array_st_push(const WipInput *in) {
    size_t cap = 16, len = 0;
    Int *arr = (Int *)xmalloc(cap, sizeof(Int));
    for (Int i = 1; i <= in->count; ++i) {
        if (len == cap) {
            cap *= 2;
            Int *next = (Int *)realloc(arr, cap * sizeof(Int));
            if (!next) { perror("realloc"); exit(1); }
            arr = next;
        }
        arr[len++] = i;
    }
    Int res = weighted_checksum(arr, len);
    free(arr);
    return res;
}

Int wip_st_array_peek_poke(const WipInput *in) {
    size_t n = in->left.length;
    Int *arr = (Int *)xmalloc(n, sizeof(Int));
    memcpy(arr, in->left.data, n * sizeof(Int));
    for (size_t i = 0; i < n; ++i) arr[i] = arr[i] + 1;
    Int res = weighted_checksum(arr, n);
    free(arr);
    return res;
}
