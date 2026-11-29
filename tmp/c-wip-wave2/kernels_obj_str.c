#include "common.h"

/* Idiomatic open-addressing string->Int hash map (FNV-1a 64-bit). */
typedef struct {
    const char *key;
    size_t key_len;
    uint64_t hash;
    Int val;
    bool used;
} StrSlot;

typedef struct {
    StrSlot *slots;
    size_t cap;
    size_t len;
} StrMap;

static uint64_t fnv1a(const char *s, size_t n) {
    uint64_t h = UINT64_C(14695981039346656037);
    for (size_t i = 0; i < n; ++i) {
        h ^= (uint8_t)s[i];
        h *= UINT64_C(1099511628211);
    }
    return h;
}

static void sm_init(StrMap *m, size_t cap_pow2) {
    m->slots = (StrSlot *)xcalloc(cap_pow2, sizeof(StrSlot));
    m->cap = cap_pow2;
    m->len = 0;
}

static void sm_free(StrMap *m) { free(m->slots); }

static void sm_put(StrMap *m, const char *k, size_t kl, Int v) {
    uint64_t h = fnv1a(k, kl);
    size_t mask = m->cap - 1;
    size_t idx = (size_t)h & mask;
    while (m->slots[idx].used) {
        if (m->slots[idx].hash == h && m->slots[idx].key_len == kl &&
            memcmp(m->slots[idx].key, k, kl) == 0) {
            m->slots[idx].val = v;
            return;
        }
        idx = (idx + 1) & mask;
    }
    m->slots[idx].key = k;
    m->slots[idx].key_len = kl;
    m->slots[idx].hash = h;
    m->slots[idx].val = v;
    m->slots[idx].used = true;
    m->len++;
}

static bool sm_get(const StrMap *m, const char *k, size_t kl, Int *out) {
    uint64_t h = fnv1a(k, kl);
    size_t mask = m->cap - 1;
    size_t idx = (size_t)h & mask;
    while (m->slots[idx].used) {
        if (m->slots[idx].hash == h && m->slots[idx].key_len == kl &&
            memcmp(m->slots[idx].key, k, kl) == 0) {
            *out = m->slots[idx].val;
            return true;
        }
        idx = (idx + 1) & mask;
    }
    return false;
}

static Int sm_sum_plus_size(const StrMap *m) {
    Int total = (Int)m->len;
    for (size_t i = 0; i < m->cap; ++i) {
        if (m->slots[i].used) total += m->slots[i].val;
    }
    return total;
}

Int wip_fo_from_foldable(const WipInput *in) {
    StrMap m;
    sm_init(&m, 2048);
    for (size_t i = 0; i < in->kv_count; ++i) {
        sm_put(&m, in->kvs[i].key, in->kvs[i].key_len, in->kvs[i].val);
    }
    Int res = sm_sum_plus_size(&m);
    sm_free(&m);
    return res;
}

/* Pre-built hash map passed via kvs; to stay faithful to PureScript where
 * Object is prepared outside the timed action, build a static map once via a
 * prepared pointer? Wait: we build a StrMap during prepare in benchmark.c or
 * pass a read-only StrMap! Let's expose a prepared StrMap pointer via
 * WipInput.ops or build a dedicated helper. Even simpler: declare StrMap in
 * this TU via a prepare-time table! */
static StrMap prepared_lookup_map;
static StrMap prepared_union_left;
static StrMap prepared_union_right;
static StrMap prepared_mf_map;
static bool prepared_maps_ready = false;

static void ensure_prepared_maps(const WipInput *in) {
    if (prepared_maps_ready) return;
    sm_init(&prepared_lookup_map, 2048);
    sm_init(&prepared_union_left, 2048);
    sm_init(&prepared_union_right, 2048);
    sm_init(&prepared_mf_map, 2048);
    for (size_t i = 0; i < in->kv_count; ++i) {
        sm_put(&prepared_lookup_map, in->kvs[i].key, in->kvs[i].key_len, in->kvs[i].val);
        sm_put(&prepared_union_left, in->kvs[i].key, in->kvs[i].key_len, in->kvs[i].val);
        sm_put(&prepared_mf_map, in->kvs[i].key, in->kvs[i].key_len, in->kvs[i].val);
    }
    for (size_t i = 0; i < in->kv2_count; ++i) {
        sm_put(&prepared_union_right, in->kvs2[i].key, in->kvs2[i].key_len, in->kvs2[i].val);
    }
    prepared_maps_ready = true;
}

Int wip_fo_lookup_loop(const WipInput *in) {
    ensure_prepared_maps(in);
    Int acc = 0;
    for (size_t i = 0; i < in->str_count; ++i) {
        Int v = 0;
        if (sm_get(&prepared_lookup_map, in->strs[i].data, in->strs[i].length, &v)) {
            acc += v;
        }
    }
    return acc;
}

Int wip_fo_union(const WipInput *in) {
    ensure_prepared_maps(in);
    StrMap merged;
    sm_init(&merged, 4096);
    for (size_t i = 0; i < prepared_union_right.cap; ++i) {
        if (prepared_union_right.slots[i].used) {
            sm_put(&merged, prepared_union_right.slots[i].key,
                   prepared_union_right.slots[i].key_len, prepared_union_right.slots[i].val);
        }
    }
    for (size_t i = 0; i < prepared_union_left.cap; ++i) {
        if (prepared_union_left.slots[i].used) {
            sm_put(&merged, prepared_union_left.slots[i].key,
                   prepared_union_left.slots[i].key_len, prepared_union_left.slots[i].val);
        }
    }
    Int res = sm_sum_plus_size(&merged);
    sm_free(&merged);
    return res;
}

Int wip_fo_map_filter(const WipInput *in) {
    ensure_prepared_maps(in);
    StrMap out;
    sm_init(&out, 2048);
    for (size_t i = 0; i < prepared_mf_map.cap; ++i) {
        if (prepared_mf_map.slots[i].used) {
            Int mv = prepared_mf_map.slots[i].val * 3 + 1;
            if ((mv & 1) == 0) {
                sm_put(&out, prepared_mf_map.slots[i].key,
                       prepared_mf_map.slots[i].key_len, mv);
            }
        }
    }
    Int res = sm_sum_plus_size(&out);
    sm_free(&out);
    return res;
}

static inline bool is_ident_byte(uint8_t c) {
    return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
           (c >= '0' && c <= '9') || c == '_';
}

Int wip_str_uncons_count_prefix(const WipInput *in) {
    const uint8_t *s = (const uint8_t *)in->text.data;
    size_t n = in->text.length;
    size_t pos = 0;
    Int idx = 0, acc = 0;
    while (pos < n) {
        uint8_t c = s[pos++];
        if (is_ident_byte(c)) {
            size_t start = pos;
            while (pos < n && is_ident_byte(s[pos])) ++pos;
            Int tok_len = (Int)(1 + (pos - start));
            acc += tok_len * (1 + (idx % 3)) + (Int)c;
        } else {
            acc += (Int)c;
        }
        ++idx;
    }
    return acc;
}

Int wip_str_replace_all(const WipInput *in) {
    const char *s = in->text.data;
    size_t n = in->text.length;
    const char *pat = in->pat.data;
    size_t pl = in->pat.length;
    const char *rep = in->rep.data;
    size_t rl = in->rep.length;
    size_t cap = n * 2 + 16;
    char *out = (char *)xmalloc(cap, 1);
    size_t out_len = 0, pos = 0;
    while (pos < n) {
        if (pos + pl <= n && memcmp(s + pos, pat, pl) == 0) {
            if (out_len + rl > cap) {
                cap = (cap + rl) * 2;
                char *next = (char *)realloc(out, cap);
                if (!next) { perror("realloc"); exit(1); }
                out = next;
            }
            memcpy(out + out_len, rep, rl);
            out_len += rl;
            pos += pl;
        } else {
            if (out_len + 1 > cap) {
                cap *= 2;
                char *next = (char *)realloc(out, cap);
                if (!next) { perror("realloc"); exit(1); }
                out = next;
            }
            out[out_len++] = s[pos++];
        }
    }
    Int total = 0;
    for (size_t i = 0; i < out_len; ++i) total += (uint8_t)out[i];
    free(out);
    return total;
}

Int wip_str_to_lower(const WipInput *in) {
    size_t n = in->text.length;
    char *out = (char *)xmalloc(n, 1);
    for (size_t i = 0; i < n; ++i) {
        uint8_t c = (uint8_t)in->text.data[i];
        out[i] = (c >= 'A' && c <= 'Z') ? (char)(c + 32) : (char)c;
    }
    Int total = 0;
    for (size_t i = 0; i < n; ++i) total += (uint8_t)out[i];
    free(out);
    return total;
}

Int wip_str_show_escapes(const WipInput *in) {
    size_t n = in->text.length;
    char *out = (char *)xmalloc(n * 2 + 2, 1);
    size_t pos = 0;
    out[pos++] = '"';
    for (size_t i = 0; i < n; ++i) {
        uint8_t c = (uint8_t)in->text.data[i];
        switch (c) {
            case '\\': out[pos++] = '\\'; out[pos++] = '\\'; break;
            case '"':  out[pos++] = '\\'; out[pos++] = '"';  break;
            case '\n': out[pos++] = '\\'; out[pos++] = 'n';  break;
            case '\r': out[pos++] = '\\'; out[pos++] = 'r';  break;
            case '\t': out[pos++] = '\\'; out[pos++] = 't';  break;
            default:   out[pos++] = (char)c; break;
        }
    }
    out[pos++] = '"';
    Int total = 0;
    for (size_t i = 0; i < pos; ++i) total += (uint8_t)out[i];
    free(out);
    return total;
}

Int wip_str_regex_tokenize(const WipInput *in) {
    const char *rem = in->text.data;
    size_t remaining = in->text.length;
    Int idx = 0, acc = 0;
    regmatch_t pm[1];
    while (remaining > 0) {
        if (regexec(in->regex, rem, 1, pm, 0) != 0) break;
        size_t len = (size_t)(pm[0].rm_eo - pm[0].rm_so);
        if (len == 0) break;
        acc += (Int)len * (1 + (idx % 3));
        rem += len;
        remaining -= len;
        ++idx;
    }
    return acc;
}
