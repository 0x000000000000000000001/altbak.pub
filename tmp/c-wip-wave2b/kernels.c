#include "common.h"

static Int weighted_checksum(const Int *arr, size_t n) {
    Int total = 0;
    for (size_t i = 0; i < n; ++i) total += (Int)(1 + (i & 1u)) * arr[i];
    return total;
}

Int wip2b_enum_from_to(const Wip2bInput *in) {
    size_t n = (size_t)in->count;
    Int *arr = (Int *)xmalloc2b(n, sizeof(Int));
    for (size_t i = 0; i < n; ++i) arr[i] = (Int)(i + 1);
    Int res = weighted_checksum(arr, n);
    free(arr);
    return res;
}

Int wip2b_functions_curried5(const Wip2bInput *in) {
    Int acc = 1;
    Int (*f)(Int, Int, Int, Int, Int) = in->fn5;
    for (Int i = 0; i < in->count; ++i) {
        acc = f(acc, i + 1, i % 17, i % 7, (i % 13) + 1);
    }
    return acc;
}

Int wip2b_functions_uncurried5(const Wip2bInput *in) {
    Int acc = 1;
    Int (*f)(Int, Int, Int, Int, Int) = in->fn5;
    for (Int i = 0; i < in->count; ++i) {
        acc = f(acc, i + 1, i % 17, i % 7, (i % 13) + 1);
    }
    return acc;
}

Int wip2b_number_from_string(const Wip2bInput *in) {
    double total = 0.0;
    for (size_t i = 0; i < in->str_count; ++i) {
        const char *s = in->strs[i].data;
        if (*s == '\0') { total -= 1.0; continue; }
        char *end = NULL;
        errno = 0;
        double v = strtod(s, &end);
        if (errno == 0 && end > s && *end == '\0' && isfinite(v)) {
            total += v;
        } else {
            total -= 1.0;
        }
    }
    return (Int)floor(total * 100.0);
}

Int wip2b_number_show(const Wip2bInput *in) {
    char buf[64];
    Int acc = 0;
    for (size_t i = 0; i < in->num_count; ++i) {
        int len = snprintf(buf, sizeof buf, "%.15g", in->nums[i]);
        bool has_dot = false;
        for (int j = 0; j < len; ++j) {
            if (buf[j] == '.' || buf[j] == 'e' || buf[j] == 'E') { has_dot = true; break; }
        }
        if (!has_dot) len += 2; /* ".0" */
        acc += (Int)len;
    }
    return acc;
}

Int wip2b_foldable_find_last(const Wip2bInput *in) {
    Int a = 0;
    for (size_t i = 0; i < in->ints.length; ++i) {
        if (in->ints.data[i] == in->target1) { a = in->ints.data[i]; break; }
    }
    Int b = -1;
    for (size_t i = 0; i < in->ints.length; ++i) {
        if (in->ints.data[i] == in->target2) { b = in->ints.data[i]; break; }
    }
    return a + b;
}

Int wip2b_foldable_traverse_with_index(const Wip2bInput *in) {
    size_t n = in->ints.length;
    Int *out = (Int *)xmalloc2b(n, sizeof(Int));
    for (size_t i = 0; i < n; ++i) {
        Int x = in->ints.data[i];
        if (x <= 0) { free(out); return -1; }
        out[i] = x + (Int)(i % 7);
    }
    Int res = weighted_checksum(out, n);
    free(out);
    return res;
}

/* Open-addressing int set for O(n) order-preserving deduplication. */
Int wip2b_array_nub(const Wip2bInput *in) {
    size_t n = in->ints.length;
    size_t cap = 2048;
    size_t mask = cap - 1;
    Int *keys = (Int *)xmalloc2b(cap, sizeof(Int));
    uint8_t *used = (uint8_t *)calloc(cap, 1);
    Int *out = (Int *)xmalloc2b(n, sizeof(Int));
    if (!used) { perror("calloc"); exit(1); }
    size_t len = 0;
    for (size_t i = 0; i < n; ++i) {
        Int v = in->ints.data[i];
        size_t idx = ((uint32_t)v * UINT32_C(2654435761)) & mask;
        bool found = false;
        while (used[idx]) {
            if (keys[idx] == v) { found = true; break; }
            idx = (idx + 1) & mask;
        }
        if (!found) {
            used[idx] = 1;
            keys[idx] = v;
            out[len++] = v;
        }
    }
    Int res = weighted_checksum(out, len);
    free(out);
    free(used);
    free(keys);
    return res;
}

static int cmp_cstr(const void *a, const void *b) {
    const CStr *sa = (const CStr *)a;
    const CStr *sb = (const CStr *)b;
    size_t mn = sa->length < sb->length ? sa->length : sb->length;
    int c = memcmp(sa->data, sb->data, mn);
    if (c != 0) return c;
    return (sa->length > sb->length) - (sa->length < sb->length);
}

Int wip2b_string_sort(const Wip2bInput *in) {
    size_t n = in->str_count;
    CStr *arr = (CStr *)xmalloc2b(n, sizeof(CStr));
    memcpy(arr, in->strs, n * sizeof(CStr));
    qsort(arr, n, sizeof(CStr), cmp_cstr);
    Int acc = 0;
    for (size_t idx = 0; idx < n; ++idx) {
        acc += (Int)(1 + (idx % 3)) * ((Int)arr[idx].length * 17 + (uint8_t)arr[idx].data[5]);
    }
    free(arr);
    return acc;
}

Int wip2b_string_from_cp_array(const Wip2bInput *in) {
    size_t n = in->cp_count;
    uint8_t *buf = (uint8_t *)xmalloc2b(n * 4 + 1, 1);
    size_t pos = 0;
    for (size_t i = 0; i < n; ++i) {
        uint32_t cp = in->cps[i];
        if (cp < 0x80) {
            buf[pos++] = (uint8_t)cp;
        } else if (cp < 0x800) {
            buf[pos++] = (uint8_t)(0xC0 | (cp >> 6));
            buf[pos++] = (uint8_t)(0x80 | (cp & 0x3F));
        } else if (cp < 0x10000) {
            buf[pos++] = (uint8_t)(0xE0 | (cp >> 12));
            buf[pos++] = (uint8_t)(0x80 | ((cp >> 6) & 0x3F));
            buf[pos++] = (uint8_t)(0x80 | (cp & 0x3F));
        } else {
            buf[pos++] = (uint8_t)(0xF0 | (cp >> 18));
            buf[pos++] = (uint8_t)(0x80 | ((cp >> 12) & 0x3F));
            buf[pos++] = (uint8_t)(0x80 | ((cp >> 6) & 0x3F));
            buf[pos++] = (uint8_t)(0x80 | (cp & 0x3F));
        }
    }
    /* Decode UTF-8 back to code points and sum, matching StringFixtures.checksum. */
    Int total = 0;
    size_t p = 0;
    while (p < pos) {
        uint8_t b0 = buf[p];
        if (b0 < 0x80) {
            total += (Int)b0;
            p += 1;
        } else if ((b0 & 0xE0) == 0xC0) {
            total += (Int)(((uint32_t)(b0 & 0x1F) << 6) | (buf[p + 1] & 0x3F));
            p += 2;
        } else if ((b0 & 0xF0) == 0xE0) {
            total += (Int)(((uint32_t)(b0 & 0x0F) << 12) | ((uint32_t)(buf[p + 1] & 0x3F) << 6) | (buf[p + 2] & 0x3F));
            p += 3;
        } else {
            total += (Int)(((uint32_t)(b0 & 0x07) << 18) | ((uint32_t)(buf[p + 1] & 0x3F) << 12) |
                           ((uint32_t)(buf[p + 2] & 0x3F) << 6) | (buf[p + 3] & 0x3F));
            p += 4;
        }
    }
    free(buf);
    return total;
}

Int wip2b_lazy_chain(const Wip2bInput *in) {
    Int total = 0;
    Int depth = in->count;
    for (Int r = 10; r > 0; --r) {
        Int x = r;
        for (Int k = depth; k > 0; --k) {
            x = (x + k) % 1000003;
            x = (x * 2 + 1) % 1000003;
            x = (x + k) % 1000003;
        }
        total += x;
    }
    return total;
}
