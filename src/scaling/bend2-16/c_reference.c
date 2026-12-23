/* Single-core C (-O3 -ffp-contract=off) reference twin for all 16 official pinned
 * Bend 2 runtime benchmarks (bend/bench/runtime/_pin_/apple_m4_max.txt).
 *
 * Every kernel is verbatim from bend/bench/runtime/<name>/main.c, parameterized
 * cleanly for both `small` and official `big` scales, timed in-process with
 * CLOCK_MONOTONIC. Optional CLI args select specific benchmark names (e.g.
 * `./c_ref bfs nbody`) or `--scale small|big|both` (default: both).
 */
#include <math.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

static double now_us(void) {
  struct timespec ts;
  clock_gettime(CLOCK_MONOTONIC, &ts);
  return (double)ts.tv_sec * 1e6 + (double)ts.tv_nsec * 1e-3;
}

static volatile uint64_t g_sink = 0;

static __attribute__((noinline)) uint32_t opaque_u32(uint32_t x) {
  __asm__ volatile("" : "+r"(x) : : "memory");
  return x;
}

static uint32_t prng32(uint32_t x) {
  uint32_t b = x ^ (x << 13u);
  uint32_t d = b ^ (b >> 17u);
  return d ^ (d << 5u);
}

/* ============================================================================
 * 1. bfs (big: depth=19 -> 651176970)
 * ============================================================================ */
#define BFS_CELLS 1024u
#define BFS_UNSEEN 0xFFFFFFFFu

typedef struct {
  uint32_t g[BFS_CELLS], q[BFS_CELLS], d[BFS_CELLS];
  uint32_t head, tail;
} BfsState;

static uint32_t bfs_cell_open(uint32_t s, uint32_t c) {
  uint32_t h = prng32(s ^ ((c + 1u) * 340573321u));
  return c == 0u || h % 100u >= 30u;
}

static void bfs_look(BfsState *b, uint32_t n, uint32_t v, int inb) {
  if (inb && b->g[n] != 0u && b->d[n] == BFS_UNSEEN) {
    b->d[n] = v;
    b->q[b->tail] = n;
    b->tail += 1u;
  }
}

static void bfs_pop(BfsState *b) {
  uint32_t c = b->q[b->head];
  uint32_t v = b->d[c] + 1u;
  uint32_t x = c & 31u;
  uint32_t y = c >> 5u;
  b->head += 1u;
  bfs_look(b, c - 1u, v, x > 0u);
  bfs_look(b, c + 1u, v, x < 31u);
  bfs_look(b, c - 32u, v, y > 0u);
  bfs_look(b, c + 32u, v, y < 31u);
}

static uint32_t bfs_fold(const BfsState *b) {
  uint32_t acc = 0u, cnt = 0u;
  for (uint32_t c = 0u; c < BFS_CELLS; ++c) {
    uint32_t v = b->d[c];
    uint32_t hit = v != BFS_UNSEEN;
    acc = (acc * 2654435761u) ^ (hit ? v * (c + 1u) : 0u);
    cnt += hit;
  }
  return acc ^ (cnt * 2246822519u);
}

static uint32_t bfs_maze_run(uint32_t m) {
  BfsState b;
  uint32_t s = (m + 1u) * 2654435761u;
  for (uint32_t c = 0u; c < BFS_CELLS; ++c) {
    b.g[c] = bfs_cell_open(s, c);
    b.d[c] = BFS_UNSEEN;
    b.q[c] = 0u;
  }
  b.d[0] = 0u;
  b.head = 0u;
  b.tail = 1u;
  while (b.head < b.tail) bfs_pop(&b);
  return bfs_fold(&b);
}

static uint32_t bfs_batch(uint32_t k, uint32_t i) {
  if (k == 0u) return bfs_maze_run(i);
  uint32_t a = bfs_batch(k - 1u, i);
  uint32_t b = bfs_batch(k - 1u, i + (1u << (k - 1u)));
  return a + b;
}

static uint32_t run_bfs(uint32_t depth) { return bfs_batch(depth, 0u); }

/* ============================================================================
 * 2. editdist (big: depth=15 -> 2229810577)
 * ============================================================================ */
#define ED_N 256u

static uint32_t ed_min(uint32_t x, uint32_t y) { return x < y ? x : y; }

static void ed_seq_gen(uint32_t s, uint8_t *x) {
  for (uint32_t k = 0u; k < ED_N; ++k) {
    s = prng32(s);
    x[k] = (uint8_t)(s & 3u);
  }
}

static uint32_t ed_dist(const uint8_t *a, const uint8_t *b) {
  uint32_t rows[2][ED_N + 1u];
  uint32_t *prev = rows[0], *cur = rows[1];
  for (uint32_t k = 0u; k <= ED_N; ++k) prev[k] = k;
  for (uint32_t i = 0u; i < ED_N; ++i) {
    uint32_t ai = a[i];
    cur[0] = i + 1u;
    for (uint32_t j = 0u; j < ED_N; ++j) {
      uint32_t cost = ai != b[j] ? 1u : 0u;
      cur[j + 1u] = ed_min(ed_min(prev[j + 1u] + 1u, cur[j] + 1u), prev[j] + cost);
    }
    uint32_t *t = prev; prev = cur; cur = t;
  }
  return prev[ED_N];
}

static uint32_t ed_pair_run(uint32_t p) {
  uint8_t a[ED_N], b[ED_N];
  uint32_t s = (p + 1u) * 2654435761u;
  ed_seq_gen(s, a);
  ed_seq_gen(s * 340573321u, b);
  return (ed_dist(a, b) * 2654435761u) ^ (p + 1u);
}

static uint32_t ed_batch(uint32_t d, uint32_t p) {
  if (d == 0u) return ed_pair_run(p);
  uint32_t x = ed_batch(d - 1u, p);
  uint32_t y = ed_batch(d - 1u, p + (1u << (d - 1u)));
  return x + y;
}

static uint32_t run_editdist(uint32_t depth) { return ed_batch(depth, 0u); }

/* ============================================================================
 * 3. gameoflife (big: size=18, gens=32 -> 2016151040)
 * ============================================================================ */
typedef struct { uint32_t pop, still, osc, mix; } GolCensus;

static uint32_t gol_cell_get(uint32_t board, uint32_t r, uint32_t c) {
  return (board >> (((r & 3u) * 4u + (c & 3u)) & 31u)) & 1u;
}
static uint32_t gol_neighbors(uint32_t b, uint32_t r, uint32_t c) {
  return gol_cell_get(b, r - 1u, c - 1u) + gol_cell_get(b, r - 1u, c) +
         gol_cell_get(b, r - 1u, c + 1u) + gol_cell_get(b, r, c - 1u) +
         gol_cell_get(b, r, c + 1u) + gol_cell_get(b, r + 1u, c - 1u) +
         gol_cell_get(b, r + 1u, c) + gol_cell_get(b, r + 1u, c + 1u);
}
static uint32_t gol_step_cell(uint32_t b, uint32_t pos) {
  uint32_t r = pos >> 2u, c = pos & 3u;
  uint32_t alive = gol_cell_get(b, r, c);
  uint32_t n = gol_neighbors(b, r, c);
  uint32_t next = (alive == 0u) ? (n == 3u) : ((n == 2u) | (n == 3u));
  return next << (pos & 31u);
}
static inline __attribute__((always_inline)) uint32_t gol_board_step(uint32_t b) {
  return gol_step_cell(b, 0u) | gol_step_cell(b, 1u) | gol_step_cell(b, 2u) |
         gol_step_cell(b, 3u) | gol_step_cell(b, 4u) | gol_step_cell(b, 5u) |
         gol_step_cell(b, 6u) | gol_step_cell(b, 7u) | gol_step_cell(b, 8u) |
         gol_step_cell(b, 9u) | gol_step_cell(b, 10u) | gol_step_cell(b, 11u) |
         gol_step_cell(b, 12u) | gol_step_cell(b, 13u) | gol_step_cell(b, 14u) |
         gol_step_cell(b, 15u);
}
static uint32_t gol_board_run(uint32_t n, uint32_t b) {
  while (n != 0u) { b = gol_board_step(b); --n; }
  return b;
}
static uint32_t gol_popcount(uint32_t b) {
  uint32_t a = b - ((b >> 1u) & 21845u);
  uint32_t c = (a & 13107u) + ((a >> 2u) & 13107u);
  uint32_t d = (c + (c >> 4u)) & 3855u;
  return ((d * 257u) >> 8u) & 31u;
}
static GolCensus gol_chunk(uint32_t i, uint32_t gens) {
  uint32_t pa = 0u, sa = 0u, oa = 0u, mx = 0u;
  for (uint32_t j = 64u; j > 0u; --j) {
    uint32_t p = j - 1u;
    uint32_t bd = gol_board_run(gens, ((i + p) * 2654435761u) & 65535u);
    uint32_t n1 = gol_board_step(bd);
    uint32_t cd = (n1 == bd) ? 0u : ((gol_board_step(n1) == bd) ? 1u : 2u);
    pa += gol_popcount(bd);
    sa += (cd == 0u);
    oa += (cd == 1u);
    mx = (mx * 2654435761u) ^ bd;
  }
  return (GolCensus){pa, sa, oa, mx};
}
static GolCensus gol_batch(uint32_t d, uint32_t i, uint32_t gens) {
  if (d == 0u) return gol_chunk(i, gens);
  uint32_t p = d - 1u;
  GolCensus a = gol_batch(p, i, gens);
  GolCensus b = gol_batch(p, i + (64u << p), gens);
  return (GolCensus){a.pop + b.pop, a.still + b.still, a.osc + b.osc,
                     a.mix * 2654435761u + b.mix};
}
static uint32_t run_gameoflife(uint32_t size, uint32_t gens) {
  GolCensus c = gol_batch(size, 0u, gens);
  return (((c.pop * 2654435761u + c.still) * 2654435761u) + c.osc) * 2654435761u + c.mix;
}

/* ============================================================================
 * 4. hashmap (big: tables=11, keys=16384 -> 1307803744)
 * ============================================================================ */
#define HM_NIL 0xFFFFFFFFu

typedef struct {
  uint32_t head[4096];
  uint32_t key[16384];
  uint32_t next[16384];
  uint32_t used;
} HmTable;

static HmTable g_hm_tab;

static uint32_t hm_draw_key(uint32_t s, uint32_t j) {
  return prng32(((j + 1u) * 2654435761u) ^ (s * 340573321u)) & 1048575u;
}
static uint32_t hm_has(const HmTable *t, uint32_t b, uint32_t k) {
  for (uint32_t n = t->head[b]; n != HM_NIL; n = t->next[n]) {
    if (t->key[n] == k) return 1u;
  }
  return 0u;
}
static void hm_ins(HmTable *t, uint32_t k) {
  uint32_t b = k & 4095u;
  if (!hm_has(t, b, k)) {
    uint32_t n = t->used++;
    t->key[n] = k;
    t->next[n] = t->head[b];
    t->head[b] = n;
  }
}
static uint32_t hm_len(const HmTable *t, uint32_t b) {
  uint32_t l = 0u;
  for (uint32_t n = t->head[b]; n != HM_NIL; n = t->next[n]) l++;
  return l;
}
static uint32_t hm_table_run(uint32_t ti, uint32_t d) {
  HmTable *t = &g_hm_tab;
  memset(t->head, 0xFF, sizeof(t->head));
  t->used = 0u;
  uint32_t s = (ti + 1u) * 2654435761u;
  for (uint32_t j = 0u; j < d; ++j) hm_ins(t, hm_draw_key(s, j));
  uint32_t s2 = prng32(s), hits = 0u;
  for (uint32_t j = 0u; j < d; ++j) {
    uint32_t k = hm_draw_key(s2, j);
    hits += hm_has(t, k & 4095u, k);
  }
  uint32_t cnt = 0u, acc = 0u;
  for (uint32_t i = 0u; i < 4096u; ++i) {
    uint32_t l = hm_len(t, i);
    cnt += l;
    acc = (acc * 2654435761u) ^ (l * (i + 3u));
  }
  return (acc ^ (hits * 2654435761u)) + cnt * 340573321u;
}
static uint32_t hm_batch(uint32_t p, uint32_t t, uint32_t d) {
  if (p == 0u) return hm_table_run(t, d);
  uint32_t a = hm_batch(p - 1u, t, d);
  uint32_t b = hm_batch(p - 1u, t + (1u << (p - 1u)), d);
  return a + b;
}
static uint32_t run_hashmap(uint32_t tables, uint32_t keys) {
  return hm_batch(tables, 0u, keys);
}

/* ============================================================================
 * 5. kmeans (big: b=6, r=20, d=19 -> 1616398086)
 * ============================================================================ */
typedef struct { uint32_t c0, c1, c2, c3, c4, c5, c6, c7; } KmCs;
typedef struct {
  uint32_t sx[8], sy[8], sn[8];
} KmAcc;

static uint32_t km_min2(uint32_t a, uint32_t b) { return a < b ? a : b; }
static uint32_t km_dst(uint32_t x, uint32_t y, uint32_t c, uint32_t k) {
  uint32_t cx = c & 65535u, cy = c >> 16u;
  uint32_t dx = x < cx ? cx - x : x - cx;
  uint32_t dy = y < cy ? cy - y : y - cy;
  return ((dx * dx + dy * dy) << 3u) | k;
}
static KmAcc km_chunk(uint32_t i, KmCs cs) {
  KmAcc a;
  memset(&a, 0, sizeof(a));
  for (uint32_t j = 64u; j > 0u; --j) {
    uint32_t hh = prng32((i + j) * 2654435761u);
    uint32_t xx = hh & 1023u, yy = (hh >> 16u) & 1023u;
    uint32_t bk = km_min2(
        km_min2(km_min2(km_dst(xx, yy, cs.c0, 0), km_dst(xx, yy, cs.c1, 1)),
                km_min2(km_dst(xx, yy, cs.c2, 2), km_dst(xx, yy, cs.c3, 3))),
        km_min2(km_min2(km_dst(xx, yy, cs.c4, 4), km_dst(xx, yy, cs.c5, 5)),
                km_min2(km_dst(xx, yy, cs.c6, 6), km_dst(xx, yy, cs.c7, 7)))) & 7u;
    a.sx[bk] += xx;
    a.sy[bk] += yy;
    a.sn[bk] += 1u;
  }
  return a;
}
static uint32_t km_cnew(uint32_t sx, uint32_t sy, uint32_t sn, uint32_t old) {
  if (sn == 0u) return old;
  return (sx / sn) | ((sy / sn) << 16u);
}
static KmCs km_step(uint32_t d, KmCs cs) {
  uint32_t nchunks = 1u << (d - 6u);
  KmAcc tot;
  memset(&tot, 0, sizeof(tot));
  for (uint32_t c = 0u; c < nchunks; ++c) {
    KmAcc cur = km_chunk(c << 6u, cs);
    for (int k = 0; k < 8; ++k) {
      tot.sx[k] += cur.sx[k];
      tot.sy[k] += cur.sy[k];
      tot.sn[k] += cur.sn[k];
    }
  }
  return (KmCs){
      km_cnew(tot.sx[0], tot.sy[0], tot.sn[0], cs.c0),
      km_cnew(tot.sx[1], tot.sy[1], tot.sn[1], cs.c1),
      km_cnew(tot.sx[2], tot.sy[2], tot.sn[2], cs.c2),
      km_cnew(tot.sx[3], tot.sy[3], tot.sn[3], cs.c3),
      km_cnew(tot.sx[4], tot.sy[4], tot.sn[4], cs.c4),
      km_cnew(tot.sx[5], tot.sy[5], tot.sn[5], cs.c5),
      km_cnew(tot.sx[6], tot.sy[6], tot.sn[6], cs.c6),
      km_cnew(tot.sx[7], tot.sy[7], tot.sn[7], cs.c7),
  };
}
static uint32_t km_cini(uint32_t k) {
  uint32_t hh = prng32(12345u + k);
  return (hh & 1023u) | (((hh >> 16u) & 1023u) << 16u);
}
static uint32_t km_rst(uint32_t r, uint32_t rounds, uint32_t d) {
  uint32_t rr = r * 8u;
  KmCs cs = {km_cini(rr + 1), km_cini(rr + 2), km_cini(rr + 3), km_cini(rr + 4),
             km_cini(rr + 5), km_cini(rr + 6), km_cini(rr + 7), km_cini(rr + 8)};
  for (uint32_t t = 0u; t < rounds; ++t) cs = km_step(d, cs);
  uint32_t m1 = cs.c0 * 2654435761u + cs.c1;
  uint32_t m2 = m1 * 2654435761u + cs.c2;
  uint32_t m3 = m2 * 2654435761u + cs.c3;
  uint32_t m4 = m3 * 2654435761u + cs.c4;
  uint32_t m5 = m4 * 2654435761u + cs.c5;
  uint32_t m6 = m5 * 2654435761u + cs.c6;
  return m6 * 2654435761u + cs.c7;
}
static uint32_t run_kmeans(uint32_t b, uint32_t rounds, uint32_t d) {
  uint32_t sum = 0u;
  for (uint32_t r = 0u; r < (1u << b); ++r) sum += km_rst(r, rounds, d);
  return sum;
}

/* ============================================================================
 * 6. lexer (big: depth=23 -> 2401049475)
 * ============================================================================ */
static const char LEX_TPL[] = "i = ( n o i ) o ( n o i ) o ( n o i ) ;";

static uint32_t lex_gen(uint32_t s, char *buf) {
  uint32_t n = 0u;
  for (uint32_t k = 0u; LEX_TPL[k]; ++k) {
    uint32_t t = prng32(s ^ (k * 2654435761u));
    switch (LEX_TPL[k]) {
    case 'i':
      for (uint32_t j = 1u + (t & 7u); j; --j) {
        t = prng32(t);
        buf[n++] = (char)('a' + t % 26u);
      }
      break;
    case 'n':
      for (uint32_t j = 1u + t % 6u; j; --j) {
        t = prng32(t);
        buf[n++] = (char)('0' + t % 10u);
      }
      break;
    case 'o':
      buf[n++] = "+-*/"[t & 3u];
      break;
    default:
      buf[n++] = LEX_TPL[k];
    }
  }
  return n;
}
static uint32_t lex_mix(uint32_t acc, uint32_t kind, uint32_t x) {
  return (acc * 2654435761u) ^ (kind * 40503u + x);
}
static uint32_t lex_scan(const char *p, uint32_t n) {
  uint32_t acc = 0u, i = 0u;
  while (i < n) {
    char c = p[i];
    if (c >= 'a' && c <= 'z') {
      uint32_t h = 2166136261u;
      while (i < n && p[i] >= 'a' && p[i] <= 'z') {
        h = (h ^ (uint32_t)p[i]) * 16777619u;
        i++;
      }
      acc = lex_mix(acc, 1u, h);
    } else if (c >= '0' && c <= '9') {
      uint32_t v = 0u;
      while (i < n && p[i] >= '0' && p[i] <= '9') {
        v = v * 10u + (uint32_t)(p[i] - '0');
        i++;
      }
      acc = lex_mix(acc, 2u, v);
    } else if (c == ' ') {
      i++;
    } else {
      acc = lex_mix(acc, 3u, (uint32_t)c);
      i++;
    }
  }
  return acc;
}
static uint32_t run_lexer(uint32_t depth) {
  char buf[128];
  uint32_t sum = 0u;
  for (uint32_t i = 0u; i < (1u << depth); ++i) {
    uint32_t s = prng32((i + 1u) * 2654435761u);
    sum += lex_scan(buf, lex_gen(s, buf));
  }
  return sum;
}

/* ============================================================================
 * 7. mandelbrot (big: hd=18, its=51 -> 3101455856)
 * ============================================================================ */
typedef struct { uint32_t h[8]; } MbHist;

static uint32_t mb_pix(uint32_t tn, uint32_t id) {
  uint32_t cr = (((id & 4095u) * 768u) >> 12u) - 512u;
  uint32_t ci = (((id >> 12u) * 768u) >> 12u) - 384u;
  int32_t zr = 0, zi = 0;
  uint32_t esc = 0u, it = 0u;
  for (uint32_t n = tn; n > 0u; --n) {
    int32_t r2 = (zr * zr) >> 8;
    int32_t i2 = (zi * zi) >> 8;
    uint32_t e2 = esc | (((uint32_t)(r2 + i2) > 1024u) ? 1u : 0u);
    int32_t nzr = r2 - i2 + (int32_t)cr;
    int32_t nzi = (((zr * zi) << 1) >> 8) + (int32_t)ci;
    zr = (e2 == 0u) ? nzr : zr;
    zi = (e2 == 0u) ? nzi : zi;
    it += (e2 == 0u);
    esc = e2;
  }
  return it;
}
static uint32_t mb_bkt(uint32_t tn, uint32_t it) {
  uint32_t bq = (it * 8u) / tn;
  return bq > 7u ? 7u : bq;
}
static uint32_t run_mandelbrot(uint32_t hd, uint32_t tn) {
  uint32_t nchunks = 1u << hd;
  MbHist h = {{0}};
  for (uint32_t c = 0u; c < nchunks; ++c) {
    uint32_t base = c << 6u;
    for (uint32_t p = 0u; p < 64u; ++p) h.h[mb_bkt(tn, mb_pix(tn, base + p))]++;
  }
  uint32_t cum[8], k[8];
  cum[0] = h.h[0];
  for (int i = 1; i < 8; ++i) cum[i] = cum[i - 1] + h.h[i];
  for (int i = 0; i < 8; ++i) k[i] = (uint32_t)(((uint64_t)cum[i] * 255ull) / cum[7]);
  uint32_t m = k[0];
  for (int i = 1; i < 8; ++i) m = m * 2654435761u + k[i];
  uint32_t r = 0u;
  for (uint32_t c = 0u; c < nchunks; ++c) {
    uint32_t base = c << 6u;
    for (uint32_t p = 0u; p < 64u; ++p) {
      uint32_t idx = base + p;
      uint32_t it = mb_pix(tn, idx);
      uint32_t col = k[mb_bkt(tn, it)];
      r += col * (idx * 2654435761u + 1u) + it;
    }
  }
  return m * 2654435761u + r;
}

/* ============================================================================
 * 8. merkle (big: d=22, probe=1337 -> 3104235417)
 * ============================================================================ */
static const uint16_t MK_RK[22] = {
    256, 5394, 24957, 5208, 26905, 30690, 3209, 52443, 61418, 20019, 30452,
    22902, 61067, 56068, 17943, 62334, 34740, 36554, 60827, 14930, 33321, 60772};

static uint32_t mk_speck(uint32_t x, uint32_t y) {
  for (int i = 0; i < 22; ++i) {
    uint32_t rx = ((x >> 7u) | (x << 9u)) & 65535u;
    uint32_t nx = (((rx + y) & 65535u) ^ MK_RK[i]) & 65535u;
    uint32_t ry = ((y << 2u) | (y >> 14u)) & 65535u;
    y = (ry ^ nx) & 65535u;
    x = nx;
  }
  return x | (y << 16u);
}
static uint32_t mk_leaf(uint32_t b) {
  uint32_t acc = b + 1u, blk = b * 30u;
  for (uint32_t c = 0u; c < 30u; ++c, ++blk) {
    acc = acc * 2654435761u + mk_speck(blk & 65535u, (blk >> 16u) & 65535u);
  }
  return acc;
}
static uint32_t mk_join(uint32_t l, uint32_t r) {
  uint32_t h = (l * 2654435761u) ^ r;
  uint32_t h2 = ((h + 2246822519u) * 2246822519u) ^ (h >> 13u);
  return h2 ^ (h2 >> 16u);
}
static uint32_t mk_hashtree(uint32_t d, uint32_t start) {
  if (d == 0u) return mk_leaf(start);
  uint32_t p = d - 1u;
  return mk_join(mk_hashtree(p, start), mk_hashtree(p, start + (1u << p)));
}
static uint32_t run_merkle(uint32_t d, uint32_t probe) {
  uint32_t n = 1u << d;
  uint32_t *cur = (uint32_t *)malloc(n * sizeof(uint32_t));
  for (uint32_t i = 0u; i < n; ++i) cur[i] = mk_leaf(i);
  uint32_t *levels[24];
  levels[0] = cur;
  for (uint32_t lv = 1u; lv <= d; ++lv) {
    uint32_t sz = n >> lv;
    uint32_t *row = (uint32_t *)malloc(sz * sizeof(uint32_t));
    uint32_t *prev = levels[lv - 1u];
    for (uint32_t i = 0u; i < sz; ++i) row[i] = mk_join(prev[2u * i], prev[2u * i + 1u]);
    levels[lv] = row;
  }
  uint32_t *aud = (uint32_t *)malloc(n * sizeof(uint32_t));
  memcpy(aud, levels[0], n * sizeof(uint32_t));
  for (uint32_t lv = 1u; lv <= d; ++lv) {
    uint32_t sz = n >> lv;
    uint32_t *stored = levels[lv];
    for (uint32_t i = 0u; i < sz; ++i) {
      uint32_t m = mk_join(aud[2u * i], aud[2u * i + 1u]);
      aud[i] = m + (m ^ stored[i]);
    }
  }
  uint32_t root = aud[0];
  free(aud);
  for (uint32_t lv = 0u; lv <= d; ++lv) free(levels[lv]);
  uint32_t sibs[24], sides[24];
  uint32_t b = 0u;
  for (uint32_t lv = d; lv > 0u; --lv) {
    uint32_t p = lv - 1u;
    uint32_t bit = (probe >> p) & 1u;
    uint32_t half = 1u << p;
    sides[p] = bit;
    sibs[p] = mk_hashtree(p, bit == 0u ? b + half : b);
    if (bit != 0u) b += half;
  }
  uint32_t hh = mk_leaf(probe);
  for (uint32_t p = 0u; p < d; ++p) {
    hh = sides[p] == 0u ? mk_join(hh, sibs[p]) : mk_join(sibs[p], hh);
  }
  return mk_join(root, hh);
}

/* ============================================================================
 * 9. nbody (big: sy=17, st=300 -> 3516450380 with -ffp-contract=off)
 * ============================================================================ */
typedef struct { uint32_t h0, h1, h2, h3, h4, h5, h6, h7, cs; } NbHs;
typedef struct { uint32_t cs, eb; } NbV2;

static uint32_t nb_f32_to_u32(float f) {
  uint32_t b;
  memcpy(&b, &f, 4);
  if (b >> 31u) return 0u;
  uint32_t e = (b >> 23u) & 0xffu;
  if (e < 127u || e >= 159u) return 0u;
  uint32_t m = (b & 0x7fffffu) | 0x800000u;
  return e >= 150u ? m << (e - 150u) : m >> (150u - e);
}

static NbV2 nb_loop3(uint32_t s, float x0, float y0, float z0, float x1, float y1,
                     float z1, float x2, float y2, float z2, float vx0, float vy0,
                     float vz0, float vx1, float vy1, float vz1, float vx2,
                     float vy2, float vz2, float m0, float m1, float m2) {
  while (s > 0u) {
    float ax = x1 - x0, ay = y1 - y0, az = z1 - z0;
    float da = (ax * ax + (ay * ay + az * az)) + 0.05f;
    float ia = 1.0f / sqrtf(da);
    float i3a = (ia * ia) * ia;
    float qax = ax * i3a, qay = ay * i3a, qaz = az * i3a;
    float bx = x2 - x0, by = y2 - y0, bz = z2 - z0;
    float db = (bx * bx + (by * by + bz * bz)) + 0.05f;
    float ib = 1.0f / sqrtf(db);
    float i3b = (ib * ib) * ib;
    float qbx = bx * i3b, qby = by * i3b, qbz = bz * i3b;
    float cx = x2 - x1, cy = y2 - y1, cz = z2 - z1;
    float dc = (cx * cx + (cy * cy + cz * cz)) + 0.05f;
    float ic = 1.0f / sqrtf(dc);
    float i3c = (ic * ic) * ic;
    float qcx = cx * i3c, qcy = cy * i3c, qcz = cz * i3c;
    vx0 = vx0 + (qax * m1 + qbx * m2) * 0.001f;
    vy0 = vy0 + (qay * m1 + qby * m2) * 0.001f;
    vz0 = vz0 + (qaz * m1 + qbz * m2) * 0.001f;
    vx1 = vx1 + (qcx * m2 - qax * m0) * 0.001f;
    vy1 = vy1 + (qcy * m2 - qay * m0) * 0.001f;
    vz1 = vz1 + (qcz * m2 - qaz * m0) * 0.001f;
    vx2 = vx2 - (qbx * m0 + qcx * m1) * 0.001f;
    vy2 = vy2 - (qby * m0 + qcy * m1) * 0.001f;
    vz2 = vz2 - (qbz * m0 + qcz * m1) * 0.001f;
    x0 = x0 + vx0 * 0.001f; y0 = y0 + vy0 * 0.001f; z0 = z0 + vz0 * 0.001f;
    x1 = x1 + vx1 * 0.001f; y1 = y1 + vy1 * 0.001f; z1 = z1 + vz1 * 0.001f;
    x2 = x2 + vx2 * 0.001f; y2 = y2 + vy2 * 0.001f; z2 = z2 + vz2 * 0.001f;
    s--;
  }
  float s0 = vx0 * vx0 + (vy0 * vy0 + vz0 * vz0);
  float s1 = vx1 * vx1 + (vy1 * vy1 + vz1 * vz1);
  float s2 = vx2 * vx2 + (vy2 * vy2 + vz2 * vz2);
  float ke = (0.5f * m0) * s0 + ((0.5f * m1) * s1 + (0.5f * m2) * s2);
  float ax = x1 - x0, ay = y1 - y0, az = z1 - z0;
  float da = (ax * ax + (ay * ay + az * az)) + 0.05f;
  float bx = x2 - x0, by = y2 - y0, bz = z2 - z0;
  float db = (bx * bx + (by * by + bz * bz)) + 0.05f;
  float cx = x2 - x1, cy = y2 - y1, cz = z2 - z1;
  float dc = (cx * cx + (cy * cy + cz * cz)) + 0.05f;
  float pe = (m0 * m1) / sqrtf(da) + ((m0 * m2) / sqrtf(db) + (m1 * m2) / sqrtf(dc));
  float e = ke - pe;
  uint32_t nb = nb_f32_to_u32(0.0f - e);
  uint32_t eb = nb > 7u ? 7u : nb;
  uint32_t w0 = nb_f32_to_u32((x0 + 8.0f) * 65536.0f) * 31u + nb_f32_to_u32((y0 + 8.0f) * 65536.0f);
  uint32_t w1 = nb_f32_to_u32((x1 + 8.0f) * 65536.0f) * 31u + nb_f32_to_u32((y1 + 8.0f) * 65536.0f);
  uint32_t w2 = nb_f32_to_u32((x2 + 8.0f) * 65536.0f) * 31u + nb_f32_to_u32((y2 + 8.0f) * 65536.0f);
  uint32_t w3 = nb_f32_to_u32((z0 + 8.0f) * 65536.0f) * 31u + nb_f32_to_u32((z1 + 8.0f) * 65536.0f);
  uint32_t w4 = w0 * 2654435761u + w1;
  uint32_t w5 = w4 * 2654435761u + w2;
  uint32_t w6 = w5 * 2654435761u + w3;
  uint32_t cs = w6 * 2654435761u + nb_f32_to_u32((z2 + 8.0f) * 65536.0f);
  return (NbV2){cs, eb};
}

static NbV2 nb_sim(uint32_t sd, uint32_t st) {
  uint32_t a1 = prng32((sd * 12u + 1u) * 2654435761u);
  uint32_t a2 = prng32((sd * 12u + 2u) * 2654435761u);
  uint32_t a3 = prng32((sd * 12u + 3u) * 2654435761u);
  uint32_t a4 = prng32((sd * 12u + 4u) * 2654435761u);
  uint32_t b1 = prng32((sd * 12u + 5u) * 2654435761u);
  uint32_t b2 = prng32((sd * 12u + 6u) * 2654435761u);
  uint32_t b3 = prng32((sd * 12u + 7u) * 2654435761u);
  uint32_t b4 = prng32((sd * 12u + 8u) * 2654435761u);
  uint32_t c1 = prng32((sd * 12u + 9u) * 2654435761u);
  uint32_t c2 = prng32((sd * 12u + 10u) * 2654435761u);
  uint32_t c3 = prng32((sd * 12u + 11u) * 2654435761u);
  uint32_t c4 = prng32((sd * 12u + 12u) * 2654435761u);
  float x0 = (float)(a1 & 65535u) / 32768.0f - 1.0f;
  float y0 = (float)(a2 & 65535u) / 32768.0f - 1.0f;
  float z0 = (float)(a3 & 65535u) / 32768.0f - 1.0f;
  float m0 = (float)(a4 & 65535u) / 65536.0f + 0.5f;
  float x1 = (float)(b1 & 65535u) / 32768.0f - 1.0f;
  float y1 = (float)(b2 & 65535u) / 32768.0f - 1.0f;
  float z1 = (float)(b3 & 65535u) / 32768.0f - 1.0f;
  float m1 = (float)(b4 & 65535u) / 65536.0f + 0.5f;
  float x2 = (float)(c1 & 65535u) / 32768.0f - 1.0f;
  float y2 = (float)(c2 & 65535u) / 32768.0f - 1.0f;
  float z2 = (float)(c3 & 65535u) / 32768.0f - 1.0f;
  float m2 = (float)(c4 & 65535u) / 65536.0f + 0.5f;
  return nb_loop3(st, x0, y0, z0, x1, y1, z1, x2, y2, z2,
                  y0 * 0.1f, 0.0f - x0 * 0.1f, 0.0f,
                  y1 * 0.1f, 0.0f - x1 * 0.1f, 0.0f,
                  y2 * 0.1f, 0.0f - x2 * 0.1f, 0.0f, m0, m1, m2);
}

static uint32_t run_nbody(uint32_t sy, uint32_t st) {
  uint32_t total = 8u << sy;
  NbHs t = {0, 0, 0, 0, 0, 0, 0, 0, 0};
  for (uint32_t idx = 0u; idx < total; ++idx) {
    NbV2 w = nb_sim(idx, st);
    uint32_t bb = w.eb;
    t.h0 += (bb == 0u); t.h1 += (bb == 1u); t.h2 += (bb == 2u); t.h3 += (bb == 3u);
    t.h4 += (bb == 4u); t.h5 += (bb == 5u); t.h6 += (bb == 6u); t.h7 += (bb == 7u);
    t.cs += w.cs * (idx * 2654435761u + 1u);
  }
  uint32_t g1 = t.h0 * 2654435761u + t.h1;
  uint32_t g2 = g1 * 2654435761u + t.h2;
  uint32_t g3 = g2 * 2654435761u + t.h3;
  uint32_t g4 = g3 * 2654435761u + t.h4;
  uint32_t g5 = g4 * 2654435761u + t.h5;
  uint32_t g6 = g5 * 2654435761u + t.h6;
  uint32_t g7 = g6 * 2654435761u + t.h7;
  return g7 * 2654435761u + t.cs;
}

/* ============================================================================
 * 10. queens (big: depth=17, size=17, limit=11730 -> 2063750025)
 * ============================================================================ */
typedef struct { uint32_t sols, nodes; } QStats;

static QStats q_solve(uint32_t cand, uint32_t cols, uint32_t ld, uint32_t rd,
                      uint32_t full, uint32_t sols, uint32_t nodes) {
  while (cand != 0u) {
    uint32_t bit = cand & (0u - cand);
    uint32_t nc = cols | bit;
    if (nc == full) {
      sols += 1u; nodes += 1u;
    } else {
      uint32_t nl = (ld | bit) << 1u;
      uint32_t nr = (rd | bit) >> 1u;
      QStats w = q_solve(full & ~(nc | nl | nr), nc, nl, nr, full, sols, nodes + 1u);
      sols = w.sols; nodes = w.nodes;
    }
    cand -= bit;
  }
  return (QStats){sols, nodes};
}

static QStats q_pfx(uint32_t j, uint32_t depth, uint32_t nn, uint32_t full, uint32_t bound) {
  uint32_t i = (j * 2654435761u) & ((1u << depth) - 1u);
  if (!(i < bound)) return (QStats){0u, 0u};
  uint32_t nn2 = nn * nn;
  uint32_t b0 = 1u << (i / (nn2 * nn));
  uint32_t b1 = 1u << ((i / nn2) % nn);
  if ((b1 & (b0 | (b0 << 1u) | (b0 >> 1u))) != 0u) return (QStats){0u, 0u};
  uint32_t b2 = 1u << ((i / nn) % nn);
  uint32_t c2 = b0 | b1;
  uint32_t l2 = ((b0 << 1u) | b1) << 1u;
  uint32_t r2 = ((b0 >> 1u) | b1) >> 1u;
  if ((b2 & (c2 | l2 | r2)) != 0u) return (QStats){0u, 0u};
  uint32_t b3 = 1u << (i % nn);
  uint32_t c3 = c2 | b2;
  uint32_t l3 = (l2 | b2) << 1u;
  uint32_t r3 = (r2 | b2) >> 1u;
  if ((b3 & (c3 | l3 | r3)) != 0u) return (QStats){0u, 0u};
  uint32_t c4 = c3 | b3;
  uint32_t l4 = (l3 | b3) << 1u;
  uint32_t r4 = (r3 | b3) >> 1u;
  return q_solve(full & ~(c4 | l4 | r4), c4, l4, r4, full, 0u, 0u);
}

static uint32_t run_queens(uint32_t depth, uint32_t nn, uint32_t lim) {
  uint32_t full = (1u << nn) - 1u;
  uint32_t nnnn = nn * nn * nn * nn;
  uint32_t bound = lim < nnnn ? lim : nnnn;
  uint32_t sols = 0u, nodes = 0u;
  for (uint32_t i = 0u; i < (1u << depth); ++i) {
    QStats s = q_pfx(i, depth, nn, full, bound);
    sols += s.sols;
    nodes += s.nodes;
  }
  return (sols * 2654435761u) ^ nodes;
}

/* ============================================================================
 * 11. raytrace (big: rows=12, width=6000 -> 1924309504 with -ffp-contract=off)
 * ============================================================================ */
#define RT_NS 9u
#define RT_DEPTH 4u
typedef struct { float x, y, z, r, kr; } RtSph;
static const RtSph RT_SP[RT_NS] = {
    {0.0f, -10001.0f, 5.0f, 10000.0f, 0.3f},
    {0.0f, 0.0f, 5.0f, 1.0f, 0.7f},
    {2.0f, 0.5f, 6.0f, 1.0f, 0.4f},
    {-2.0f, 0.5f, 6.0f, 1.0f, 0.4f},
    {1.0f, -0.6f, 3.5f, 0.4f, 0.9f},
    {-1.0f, -0.6f, 3.5f, 0.4f, 0.9f},
    {0.0f, 1.6f, 7.0f, 1.2f, 0.1f},
    {3.5f, 0.2f, 8.0f, 1.0f, 0.6f},
    {-3.5f, 0.2f, 8.0f, 1.0f, 0.6f},
};
typedef struct { float t; uint32_t i; } RtHit;

static float rt_isect(uint32_t i, float ox, float oy, float oz, float dx, float dy, float dz) {
  float px = ox - RT_SP[i].x, py = oy - RT_SP[i].y, pz = oz - RT_SP[i].z;
  float r = RT_SP[i].r;
  float b = (px * dx + py * dy) + pz * dz;
  float c = ((px * px + py * py) + pz * pz) - r * r;
  float disc = b * b - c;
  if (disc < 0.0f) return 1e9f;
  float t = (0.0f - b) - sqrtf(disc);
  if (t < 0.001f) return 1e9f;
  return t;
}
static RtHit rt_nearest(float ox, float oy, float oz, float dx, float dy, float dz) {
  float bt = 1e9f; uint32_t bi = RT_NS;
  for (uint32_t i = RT_NS; i > 0u; --i) {
    float t = rt_isect(i - 1u, ox, oy, oz, dx, dy, dz);
    if (t < bt) { bt = t; bi = i - 1u; }
  }
  return (RtHit){bt, bi};
}
static float rt_nearest_t(float ox, float oy, float oz, float dx, float dy, float dz) {
  float bt = 1e9f;
  for (uint32_t i = RT_NS; i > 0u; --i) {
    float t = rt_isect(i - 1u, ox, oy, oz, dx, dy, dz);
    if (t < bt) bt = t;
  }
  return bt;
}
static float rt_trace(uint32_t dep, float ox, float oy, float oz,
                      float dx, float dy, float dz, float acc, float w) {
  while (1) {
    RtHit h = rt_nearest(ox, oy, oz, dx, dy, dz);
    if (h.i == RT_NS) return acc;
    float t = h.t;
    RtSph s = RT_SP[h.i];
    float hx = ox + t * dx, hy = oy + t * dy, hz = oz + t * dz;
    float nx = (hx - s.x) / s.r, ny = (hy - s.y) / s.r, nz = (hz - s.z) / s.r;
    float lvx = -3.0f - hx, lvy = 8.0f - hy, lvz = 1.0f - hz;
    float ll = sqrtf((lvx * lvx + lvy * lvy) + lvz * lvz);
    float lx = lvx / ll, ly = lvy / ll, lz = lvz / ll;
    float dot = (nx * lx + ny * ly) + nz * lz;
    float df = dot < 0.0f ? 0.0f : dot;
    float sox = hx + 0.001f * nx, soy = hy + 0.001f * ny, soz = hz + 0.001f * nz;
    float st = rt_nearest_t(sox, soy, soz, lx, ly, lz);
    float lum = 0.1f + 0.85f * (st < ll ? 0.0f : df);
    if (dep == 0u) return acc + w * lum;
    float k2 = 2.0f * ((dx * nx + dy * ny) + dz * nz);
    ox = sox; oy = soy; oz = soz;
    dx = dx - k2 * nx; dy = dy - k2 * ny; dz = dz - k2 * nz;
    acc = acc + (w * lum) * (1.0f - s.kr);
    w = w * s.kr;
    dep--;
  }
}
static float rt_sub(float fx, float fy) {
  float dl = sqrtf((fx * fx + fy * fy) + 1.0f);
  return rt_trace(RT_DEPTH, 0.0f, 0.0f, 0.0f, fx / dl, fy / dl, 1.0f / dl, 0.0f, 1.0f);
}
static uint32_t rt_pixel(uint32_t x, uint32_t y, float hw, float hh) {
  float xf = (float)x, yf = (float)y;
  float l1 = rt_sub(((xf + 0.25f) - hw) / hw, (hh - (yf + 0.25f)) / hw);
  float l2 = rt_sub(((xf + 0.75f) - hw) / hw, (hh - (yf + 0.25f)) / hw);
  float l3 = rt_sub(((xf + 0.25f) - hw) / hw, (hh - (yf + 0.75f)) / hw);
  float l4 = rt_sub(((xf + 0.75f) - hw) / hw, (hh - (yf + 0.75f)) / hw);
  float avg = ((l1 + l2) + (l3 + l4)) * 0.25f;
  float cl = avg < 0.0f ? 0.0f : (avg > 1.0f ? 1.0f : avg);
  return (uint32_t)(255.0f * cl);
}
static uint32_t run_raytrace(uint32_t rows, uint32_t width) {
  uint32_t h = 1u << rows;
  float hw = (float)(width / 2u), hh = (float)(h / 2u);
  uint32_t acc = 0u;
  for (uint32_t y = 0u; y < h; ++y) {
    for (uint32_t x = 0u; x < width; ++x) acc += rt_pixel(x, y, hw, hh);
  }
  return acc;
}

/* ============================================================================
 * 12. symreg (big: size=18, pts=110, rounds=32 -> 2383953211)
 * ============================================================================ */
enum { SR_VAR, SR_LIT, SR_ADD, SR_SUB, SR_MUL, SR_XOR };
typedef struct SrExpr SrExpr;
struct SrExpr { uint32_t tag, lit; const SrExpr *a, *b; };
static SrExpr sr_arena[64];
static uint32_t sr_arena_len;
static const SrExpr *sr_push(uint32_t tag, uint32_t lit, const SrExpr *a, const SrExpr *b) {
  SrExpr *n = &sr_arena[sr_arena_len++];
  *n = (SrExpr){tag, lit, a, b};
  return n;
}
static const SrExpr *sr_gen(uint32_t d, uint32_t h) {
  if (d == 0u) {
    return (((h >> 8u) & 1u) == 0u) ? sr_push(SR_VAR, 0u, 0, 0) : sr_push(SR_LIT, h & 255u, 0, 0);
  }
  const SrExpr *a = sr_gen(d - 1u, prng32(h ^ 2654435761u));
  const SrExpr *b = sr_gen(d - 1u, prng32(h + 340573321u));
  uint32_t o = h & 3u;
  return sr_push(o == 0u ? SR_ADD : o == 1u ? SR_SUB : o == 2u ? SR_MUL : SR_XOR, 0u, a, b);
}
static uint32_t sr_eval(const SrExpr *e, uint32_t x) {
  switch (e->tag) {
  case SR_VAR: return x;
  case SR_LIT: return e->lit;
  case SR_ADD: return sr_eval(e->a, x) + sr_eval(e->b, x);
  case SR_SUB: return sr_eval(e->a, x) - sr_eval(e->b, x);
  case SR_MUL: return sr_eval(e->a, x) * sr_eval(e->b, x);
  default:     return sr_eval(e->a, x) ^ sr_eval(e->b, x);
  }
}
static uint32_t sr_size(const SrExpr *e) {
  if (e->tag == SR_VAR || e->tag == SR_LIT) return 1u;
  return 1u + sr_size(e->a) + sr_size(e->b);
}
typedef struct { uint32_t fit, seed, sum; } SrSel;
static SrSel sr_eval_cand(uint32_t s, uint32_t pts) {
  sr_arena_len = 0u;
  const SrExpr *t = sr_gen(5u, prng32(s));
  uint32_t acc = 0u;
  for (uint32_t j = pts; j > 0u; --j) {
    uint32_t x = j - 1u;
    uint32_t p = sr_eval(t, x);
    uint32_t target = x * x + (3u * x + 7u);
    acc += (p < target) ? (target - p) : (p - target);
  }
  uint32_t f = acc + sr_size(t) * 8u;
  return (SrSel){f, s, f ^ (s * 2654435761u)};
}
static SrSel sr_batch(uint32_t d, uint32_t s, uint32_t pts) {
  if (d == 0u) return sr_eval_cand(prng32(s), pts);
  SrSel a = sr_batch(d - 1u, s * 1664525u + 1u, pts);
  SrSel b = sr_batch(d - 1u, s * 214013u + 3u, pts);
  if (a.fit < b.fit) return (SrSel){a.fit, a.seed, a.sum + b.sum};
  return (SrSel){b.fit, b.seed, a.sum + b.sum};
}
static uint32_t run_symreg(uint32_t size, uint32_t pts, uint32_t rounds) {
  SrSel w = sr_batch(size, 42u, pts);
  uint32_t bs = w.seed, bf = w.fit;
  for (uint32_t r = rounds; r > 0u; --r) {
    SrSel cn = sr_eval_cand(prng32(bs ^ (r * 40503u)), pts);
    if (cn.fit < bf) { bs = cn.seed; bf = cn.fit; }
  }
  return (bf ^ (bs * 2654435761u)) + w.sum;
}

/* ============================================================================
 * 13. terrain (big: size=16, epass=5 -> 2572468224)
 * ============================================================================ */
static uint32_t tr_hash(uint32_t gx, uint32_t gz) {
  return prng32((gx * 2654435761u) ^ (gz * 340573321u)) & 255u;
}
static uint32_t tr_ground(uint32_t x, uint32_t z) {
  uint32_t gx = (x >> 8u) & 63u, gz = (z >> 8u) & 63u;
  uint32_t fx = x & 255u, fz = z & 255u;
  uint32_t gx1 = (gx + 1u) & 63u, gz1 = (gz + 1u) & 63u;
  uint32_t t0 = (tr_hash(gx, gz) * (256u - fx) + tr_hash(gx1, gz) * fx) >> 8u;
  uint32_t t1 = (tr_hash(gx, gz1) * (256u - fx) + tr_hash(gx1, gz1) * fx) >> 8u;
  return (t0 * (256u - fz) + t1 * fz) >> 8u;
}
static uint32_t tr_tile(uint32_t t, uint32_t e) {
  uint32_t h[4096], g[64];
  uint32_t ox = (t & 255u) << 6u, oz = (t >> 8u) << 6u;
  for (uint32_t i = 0u; i < 4096u; ++i) {
    h[i] = tr_ground((ox + (i & 63u)) << 6u, (oz + (i >> 6u)) << 6u);
  }
  for (uint32_t p = e; p > 0u; --p) {
    for (uint32_t i = 0u; i < 4096u; ++i) {
      uint32_t xc = i & 63u, zc = i >> 6u;
      uint32_t hc = h[i];
      uint32_t hl = h[i - (xc > 0u ? 1u : 0u)];
      uint32_t hr = h[i + (xc < 63u ? 1u : 0u)];
      uint32_t hu = h[i - ((zc > 0u ? 1u : 0u) << 6u)];
      uint32_t hd = h[i + ((zc < 63u ? 1u : 0u) << 6u)];
      uint32_t rough = prng32(i ^ (p * 2654435761u)) & 1u;
      h[i] = ((hc * 4u + hl + hr + hu + hd) >> 3u) + rough;
    }
  }
  memset(g, 0, sizeof(g));
  uint32_t acc = t + 1u;
  for (uint32_t i = 0u; i < 4096u; ++i) {
    uint32_t v = h[i];
    g[(v >> 2u) & 63u] += 1u;
    acc = acc * 2654435761u + v * (i + 1u);
  }
  for (uint32_t i = 0u; i < 64u; ++i) acc = (acc * 2654435761u) ^ (g[i] * (i + 3u));
  return acc;
}
static uint32_t run_terrain(uint32_t size, uint32_t epass) {
  uint32_t sum = 0u;
  for (uint32_t t = 0u; t < (1u << size); ++t) sum += tr_tile(t, epass);
  return sum;
}

/* ============================================================================
 * 14. tree-bitonic (big: size=23 -> 3787129428)
 * ============================================================================ */
typedef uint64_t TbTerm;
#define TB_LEAF (1ull << 32)
#define TB_NIL 0xFFFFFFFFu
typedef struct { TbTerm a, b; } TbNode;
typedef struct { TbNode *items; size_t len, cap; uint32_t free_head; } TbArena;

static uint32_t tb_push(TbArena *ar, TbNode val) {
  if (ar->free_head != TB_NIL) {
    uint32_t i = ar->free_head;
    ar->free_head = (uint32_t)ar->items[i].a;
    ar->items[i] = val;
    return i;
  }
  if (ar->len == ar->cap) {
    size_t n = ar->cap ? ar->cap * 2 : 1024;
    ar->items = (TbNode *)realloc(ar->items, n * sizeof(TbNode));
    ar->cap = n;
  }
  uint32_t i = (uint32_t)ar->len++;
  ar->items[i] = val;
  return i;
}
static void tb_drop(TbArena *ar, uint32_t i) {
  ar->items[i].a = ar->free_head;
  ar->free_head = i;
}
static TbTerm tb_warp(TbArena *a, TbTerm x, TbTerm y, uint32_t s) {
  if ((x & TB_LEAF) && (y & TB_LEAF)) {
    uint32_t xv = (uint32_t)x, yv = (uint32_t)y;
    if (s ^ (xv > yv ? 1u : 0u)) return tb_push(a, (TbNode){TB_LEAF | yv, TB_LEAF | xv});
    return tb_push(a, (TbNode){TB_LEAF | xv, TB_LEAF | yv});
  }
  uint32_t i = (uint32_t)x, j = (uint32_t)y;
  TbNode p = a->items[i], q = a->items[j];
  tb_drop(a, i); tb_drop(a, j);
  TbTerm wa = tb_warp(a, p.a, q.a, s);
  TbTerm wb = tb_warp(a, p.b, q.b, s);
  uint32_t wi = (uint32_t)wa, wj = (uint32_t)wb;
  TbTerm a1 = a->items[wi].b;
  a->items[wi].b = a->items[wj].a;
  a->items[wj].a = a1;
  return tb_push(a, (TbNode){wa, wb});
}
static TbTerm tb_warp_node(TbArena *a, TbTerm t, uint32_t s) {
  if (t & TB_LEAF) return t;
  uint32_t i = (uint32_t)t;
  TbNode n = a->items[i];
  tb_drop(a, i);
  return tb_warp(a, n.a, n.b, s);
}
static TbTerm tb_flow(TbArena *a, uint32_t d, uint32_t s, TbTerm w) {
  if (d == 0u || (w & TB_LEAF)) return w;
  uint32_t i = (uint32_t)w;
  TbNode n = a->items[i];
  TbTerm fa = tb_flow(a, d - 1u, s, tb_warp_node(a, n.a, s));
  TbTerm fb = tb_flow(a, d - 1u, s, tb_warp_node(a, n.b, s));
  a->items[i] = (TbNode){fa, fb};
  return w;
}
static TbTerm tb_bsort(TbArena *a, uint32_t d, uint32_t s, uint32_t x) {
  if (d == 0u) return TB_LEAF | prng32((x + 1u) * 2654435761u);
  TbTerm sa = tb_bsort(a, d - 1u, 0u, x * 2u + 1u);
  TbTerm sb = tb_bsort(a, d - 1u, 1u, x * 2u);
  return tb_flow(a, d - 1u, s, tb_warp(a, sa, sb, s));
}
typedef struct { uint32_t lo, hi, ok, mx; } TbStat;
static TbStat tb_scan(TbArena *a, TbTerm t) {
  if (t & TB_LEAF) { uint32_t v = (uint32_t)t; return (TbStat){v, v, 1u, v}; }
  TbNode n = a->items[(uint32_t)t];
  TbStat l = tb_scan(a, n.a), r = tb_scan(a, n.b);
  return (TbStat){l.lo, r.hi, (l.hi <= r.lo) ? (l.ok & r.ok) : 0u, l.mx * 2654435761u + r.mx};
}
static uint32_t run_tree_bitonic(uint32_t size) {
  size_t cap = ((size_t)1 << size) + 1024;
  TbArena ar = {(TbNode *)malloc(cap * sizeof(TbNode)), 0, cap, TB_NIL};
  TbTerm t = tb_bsort(&ar, size, 0u, 0u);
  TbStat s = tb_scan(&ar, t);
  free(ar.items);
  return ((s.mx * 2654435761u) ^ (s.hi + s.lo * 340573321u)) + s.ok * 2246822519u;
}

/* ============================================================================
 * 15. tree-matmul (big: size=7, blog=9, nchain=384 -> 3797651056)
 * ============================================================================ */
typedef struct TmNode {
  union { uint32_t v; struct TmNode *k[4]; };
} TmNode;
#define TM_IS_LEAF(p) ((uintptr_t)(p) & 1u)
#define TM_PTR(p) ((TmNode *)((uintptr_t)(p) & ~(uintptr_t)1u))
#define TM_LV(p) (TM_PTR(p)->v)

typedef struct { TmNode *free_list; TmNode *blocks[64]; int nblocks; size_t used, cap; } TmPool;
static TmNode *tm_alloc(TmPool *pl) {
  if (pl->free_list) { TmNode *n = pl->free_list; pl->free_list = n->k[0]; return n; }
  if (pl->used == pl->cap) {
    pl->cap = 1u << 20;
    TmNode *blk = (TmNode *)malloc(pl->cap * sizeof(TmNode));
    pl->blocks[pl->nblocks++] = blk;
    pl->used = 0;
  }
  return &pl->blocks[pl->nblocks - 1][pl->used++];
}
static void tm_free_one(TmPool *pl, TmNode *n) { n->k[0] = pl->free_list; pl->free_list = n; }
static void tm_free_tree(TmPool *pl, TmNode *t) {
  TmNode *n = TM_PTR(t);
  if (!TM_IS_LEAF(t)) {
    tm_free_tree(pl, n->k[0]); tm_free_tree(pl, n->k[1]);
    if (n->k[2]) { tm_free_tree(pl, n->k[2]); tm_free_tree(pl, n->k[3]); }
  }
  tm_free_one(pl, n);
}
static TmNode *tm_leaf(TmPool *pl, uint32_t v) {
  TmNode *n = tm_alloc(pl); n->v = v; return (TmNode *)((uintptr_t)n | 1u);
}
static TmNode *tm_quad(TmPool *pl, TmNode *a, TmNode *b, TmNode *c, TmNode *d) {
  TmNode *n = tm_alloc(pl); n->k[0] = a; n->k[1] = b; n->k[2] = c; n->k[3] = d; return n;
}
static TmNode *tm_vbr(TmPool *pl, TmNode *l, TmNode *r) {
  TmNode *n = tm_alloc(pl); n->k[0] = l; n->k[1] = r; n->k[2] = NULL; n->k[3] = NULL; return n;
}
static TmNode *tm_mgen(TmPool *pl, uint32_t d, uint32_t s) {
  if (d == 0u) return tm_leaf(pl, s % 100u);
  return tm_quad(pl, tm_mgen(pl, d - 1u, s * 1664525u + 1u),
                     tm_mgen(pl, d - 1u, s * 214013u + 3u),
                     tm_mgen(pl, d - 1u, s * 16843009u + 5u),
                     tm_mgen(pl, d - 1u, s * 48271u + 7u));
}
static TmNode *tm_vgen(TmPool *pl, uint32_t d, uint32_t s) {
  if (d == 0u) return tm_leaf(pl, (s * 2654435761u) % 100u + 1u);
  return tm_vbr(pl, tm_vgen(pl, d - 1u, s * 1664525u + 1u),
                    tm_vgen(pl, d - 1u, s * 214013u + 3u));
}
static TmNode *tm_madd(TmPool *pl, TmNode *a, TmNode *b) {
  if (TM_IS_LEAF(a)) { TM_LV(a) += TM_LV(b); tm_free_one(pl, TM_PTR(b)); return a; }
  a->k[0] = tm_madd(pl, a->k[0], b->k[0]); a->k[1] = tm_madd(pl, a->k[1], b->k[1]);
  a->k[2] = tm_madd(pl, a->k[2], b->k[2]); a->k[3] = tm_madd(pl, a->k[3], b->k[3]);
  tm_free_one(pl, b); return a;
}
static TmNode *tm_mmul(TmPool *pl, TmNode *a, TmNode *b) {
  if (TM_IS_LEAF(a)) return tm_leaf(pl, TM_LV(a) * TM_LV(b));
  return tm_quad(pl,
      tm_madd(pl, tm_mmul(pl, a->k[0], b->k[0]), tm_mmul(pl, a->k[1], b->k[2])),
      tm_madd(pl, tm_mmul(pl, a->k[0], b->k[1]), tm_mmul(pl, a->k[1], b->k[3])),
      tm_madd(pl, tm_mmul(pl, a->k[2], b->k[0]), tm_mmul(pl, a->k[3], b->k[2])),
      tm_madd(pl, tm_mmul(pl, a->k[2], b->k[1]), tm_mmul(pl, a->k[3], b->k[3])));
}
static TmNode *tm_vadd(TmPool *pl, TmNode *x, TmNode *y) {
  if (TM_IS_LEAF(x)) { TM_LV(x) += TM_LV(y); tm_free_one(pl, TM_PTR(y)); return x; }
  x->k[0] = tm_vadd(pl, x->k[0], y->k[0]); x->k[1] = tm_vadd(pl, x->k[1], y->k[1]);
  tm_free_one(pl, y); return x;
}
static TmNode *tm_mvm(TmPool *pl, TmNode *m, TmNode *v) {
  if (TM_IS_LEAF(m)) return tm_leaf(pl, TM_LV(m) * TM_LV(v));
  return tm_vbr(pl,
      tm_vadd(pl, tm_mvm(pl, m->k[0], v->k[0]), tm_mvm(pl, m->k[1], v->k[1])),
      tm_vadd(pl, tm_mvm(pl, m->k[2], v->k[0]), tm_mvm(pl, m->k[3], v->k[1])));
}
static uint32_t tm_cksum(TmNode *m) {
  if (TM_IS_LEAF(m)) return TM_LV(m);
  return tm_cksum(m->k[0]) + tm_cksum(m->k[1]) + tm_cksum(m->k[2]) + tm_cksum(m->k[3]);
}
static uint32_t tm_vdif(TmNode *x, TmNode *y) {
  if (TM_IS_LEAF(x)) return TM_LV(x) ^ TM_LV(y);
  return tm_vdif(x->k[0], y->k[0]) | tm_vdif(x->k[1], y->k[1]);
}
static uint32_t tm_round(TmPool *pl, uint32_t d, uint32_t s) {
  TmNode *a = tm_mgen(pl, d, s + 1u), *b = tm_mgen(pl, d, s + 2u), *r = tm_vgen(pl, d, s + 3u);
  TmNode *c = tm_mmul(pl, a, b);
  uint32_t k = tm_cksum(c);
  TmNode *t1 = tm_mvm(pl, c, r), *u = tm_mvm(pl, b, r), *t2 = tm_mvm(pl, a, u);
  uint32_t v = tm_vdif(t1, t2);
  tm_free_tree(pl, a); tm_free_tree(pl, b); tm_free_tree(pl, r); tm_free_tree(pl, c);
  tm_free_tree(pl, t1); tm_free_tree(pl, u); tm_free_tree(pl, t2);
  return (k ^ (s * 2654435761u)) + (v == 0u ? 1u : 0u);
}
static uint32_t run_tree_matmul(uint32_t size, uint32_t blog, uint32_t nchain) {
  TmPool pl; memset(&pl, 0, sizeof(pl));
  uint32_t mm = (1u << blog) - 1u, sum = 0u;
  for (uint32_t i = 0u; i < (1u << blog); ++i) {
    uint32_t pp = (i * 2654435761u) & mm;
    if (pp < nchain) sum += tm_round(&pl, size, pp * 2654435761u);
  }
  for (int i = 0; i < pl.nblocks; ++i) free(pl.blocks[i]);
  return sum;
}

/* ============================================================================
 * 16. tree-radix (big: depth=22 -> 1998173798)
 * ============================================================================ */
#define RX_NIL 0xFFFFFFFFu
#define RX_EMP 0u
#define RX_SINGLE 0x80000000u
#define RX_FREE 0u
#define RX_BUSY 1u
typedef struct { uint32_t l, r; } RxPair;
typedef struct { RxPair *items; uint32_t len, cap, free_head; } RxArena;

static uint32_t rx_push(RxArena *ar, uint32_t l, uint32_t r) {
  uint32_t i = ar->free_head;
  if (i != RX_NIL) { ar->free_head = ar->items[i].l; }
  else {
    if (ar->len >= ar->cap) {
      uint32_t n = ar->cap ? ar->cap * 2u : (1u << 20);
      ar->items = (RxPair *)realloc(ar->items, (size_t)n * sizeof(RxPair));
      ar->cap = n;
    }
    i = ar->len++;
  }
  ar->items[i].l = l; ar->items[i].r = r;
  return i;
}
static void rx_drop(RxArena *ar, uint32_t i) { ar->items[i].l = ar->free_head; ar->free_head = i; }
static void rx_drop_deep(RxArena *ar, uint32_t i) {
  if (i < 2u) return;
  RxPair x = ar->items[i]; rx_drop(ar, i); rx_drop_deep(ar, x.l); rx_drop_deep(ar, x.r);
}
static uint32_t rx_merge(RxArena *ma, uint32_t a, uint32_t b) {
  if (a == RX_FREE) return b;
  if (a == RX_BUSY) { rx_drop_deep(ma, b); return RX_BUSY; }
  if (b == RX_FREE) return a;
  if (b == RX_BUSY) { rx_drop_deep(ma, a); return RX_BUSY; }
  RxPair p = ma->items[a], q = ma->items[b];
  rx_drop(ma, b);
  uint32_t l = rx_merge(ma, p.l, q.l), r = rx_merge(ma, p.r, q.r);
  ma->items[a] = (RxPair){l, r};
  return a;
}
static uint32_t rx_gen(RxArena *aa, uint32_t n, uint32_t x) {
  if (!n) return RX_SINGLE | (prng32((x + 1u) * 2654435761u) & 16777215u);
  uint32_t l = rx_gen(aa, n - 1u, x * 2u);
  uint32_t r = rx_gen(aa, n - 1u, x * 2u + 1u);
  return rx_push(aa, l, r);
}
static uint32_t rx_radix(RxArena *ma, uint32_t n) {
  uint32_t r = RX_BUSY, k = 1u;
  for (uint32_t i = 24u; i > 0u; --i, k <<= 1u) {
    r = ((n & k) == 0u) ? rx_push(ma, r, RX_FREE) : rx_push(ma, RX_FREE, r);
  }
  return r;
}
static uint32_t rx_to_map(RxArena *aa, RxArena *ma, uint32_t a) {
  if (a == RX_EMP) return RX_FREE;
  if (a & RX_SINGLE) return rx_radix(ma, a & 16777215u);
  RxPair x = aa->items[a]; rx_drop(aa, a);
  uint32_t l = rx_to_map(aa, ma, x.l), r = rx_to_map(aa, ma, x.r);
  return rx_merge(ma, l, r);
}
static uint32_t rx_to_arr(RxArena *aa, RxArena *ma, uint32_t m, uint32_t k) {
  if (m == RX_FREE) return RX_EMP;
  if (m == RX_BUSY) return RX_SINGLE | k;
  RxPair x = ma->items[m];
  uint32_t l = rx_to_arr(aa, ma, x.l, k * 2u), r = rx_to_arr(aa, ma, x.r, k * 2u + 1u);
  return rx_push(aa, l, r);
}
typedef struct { uint32_t nil, lo, hi, ok, cnt, sum; } RxChk;
static RxChk rx_chk(RxArena *aa, uint32_t a) {
  if (a == RX_EMP) return (RxChk){1u, 0u, 0u, 0u, 0u, 0u};
  if (a & RX_SINGLE) { uint32_t w = a & 16777215u; return (RxChk){0u, w, w, 1u, 1u, w}; }
  RxPair x = aa->items[a];
  RxChk l = rx_chk(aa, x.l), r = rx_chk(aa, x.r);
  if (l.nil) return r;
  if (r.nil) return l;
  return (RxChk){0u, l.lo, r.hi, (l.ok & r.ok) & (l.hi < r.lo ? 1u : 0u), l.cnt + r.cnt, l.sum + r.sum};
}
static uint32_t run_tree_radix(uint32_t depth) {
  RxArena aa = {0, 1u, 0u, RX_NIL}, ma = {0, 2u, 0u, RX_NIL};
  uint32_t sorted = rx_to_arr(&aa, &ma, rx_to_map(&aa, &ma, rx_gen(&aa, depth, 0u)), 0u);
  RxChk c = rx_chk(&aa, sorted);
  free(aa.items); free(ma.items);
  if (c.nil) return 0u;
  return ((c.sum + c.cnt * 2654435761u) ^ (c.hi + c.lo * 340573321u)) + c.ok * 2246822519u;
}

/* ============================================================================
 * Harness
 * ============================================================================ */
#define BENCH_U32(label, iters, expr) do { \
  uint32_t first = (expr); \
  g_sink ^= first; \
  double t0 = now_us(); \
  uint32_t acc = first; \
  for (int _k = 0; _k < (iters); _k++) { \
    acc = (expr); \
    g_sink ^= acc; \
  } \
  double t1 = now_us(); \
  printf("%s|%u|%.6f\n", (label), first, (t1 - t0) / (double)(iters)); \
  fflush(stdout); \
} while (0)

static int want_bench(int argc, char **argv, const char *name) {
  int saw_name = 0;
  for (int i = 1; i < argc; ++i) {
    if (strcmp(argv[i], "--scale") == 0) { i++; continue; }
    saw_name = 1;
    if (strcmp(argv[i], name) == 0) return 1;
  }
  return !saw_name;
}

int main(int argc, char **argv) {
  int do_small = 1, do_big = 1;
  for (int i = 1; i < argc; ++i) {
    if (strcmp(argv[i], "--scale") == 0 && i + 1 < argc) {
      i++;
      if (strcmp(argv[i], "small") == 0) { do_small = 1; do_big = 0; }
      else if (strcmp(argv[i], "big") == 0) { do_small = 0; do_big = 1; }
    }
  }
  if (want_bench(argc, argv, "bfs")) {
    if (do_small) BENCH_U32("bfs/small", 200, run_bfs(opaque_u32(3u)));
    if (do_big)   BENCH_U32("bfs/big", 1, run_bfs(opaque_u32(19u)));
  }
  if (want_bench(argc, argv, "editdist")) {
    if (do_small) BENCH_U32("editdist/small", 50, run_editdist(opaque_u32(2u)));
    if (do_big)   BENCH_U32("editdist/big", 1, run_editdist(opaque_u32(15u)));
  }
  if (want_bench(argc, argv, "gameoflife")) {
    if (do_small) BENCH_U32("gameoflife/small", 500, run_gameoflife(opaque_u32(1u), opaque_u32(2u)));
    if (do_big)   BENCH_U32("gameoflife/big", 1, run_gameoflife(opaque_u32(18u), opaque_u32(32u)));
  }
  if (want_bench(argc, argv, "hashmap")) {
    if (do_small) BENCH_U32("hashmap/small", 200, run_hashmap(opaque_u32(1u), opaque_u32(64u)));
    if (do_big)   BENCH_U32("hashmap/big", 1, run_hashmap(opaque_u32(11u), opaque_u32(16384u)));
  }
  if (want_bench(argc, argv, "kmeans")) {
    if (do_small) BENCH_U32("kmeans/small", 200, run_kmeans(opaque_u32(1u), opaque_u32(2u), opaque_u32(8u)));
    if (do_big)   BENCH_U32("kmeans/big", 1, run_kmeans(opaque_u32(6u), opaque_u32(20u), opaque_u32(19u)));
  }
  if (want_bench(argc, argv, "lexer")) {
    if (do_small) BENCH_U32("lexer/small", 500, run_lexer(opaque_u32(5u)));
    if (do_big)   BENCH_U32("lexer/big", 1, run_lexer(opaque_u32(23u)));
  }
  if (want_bench(argc, argv, "mandelbrot")) {
    if (do_small) BENCH_U32("mandelbrot/small", 500, run_mandelbrot(opaque_u32(2u), opaque_u32(7u)));
    if (do_big)   BENCH_U32("mandelbrot/big", 1, run_mandelbrot(opaque_u32(18u), opaque_u32(51u)));
  }
  if (want_bench(argc, argv, "merkle")) {
    if (do_small) BENCH_U32("merkle/small", 500, run_merkle(opaque_u32(4u), opaque_u32(13u)));
    if (do_big)   BENCH_U32("merkle/big", 1, run_merkle(opaque_u32(22u), opaque_u32(1337u)));
  }
  if (want_bench(argc, argv, "nbody")) {
    if (do_small) BENCH_U32("nbody/small", 500, run_nbody(opaque_u32(1u), opaque_u32(10u)));
    if (do_big)   BENCH_U32("nbody/big", 1, run_nbody(opaque_u32(17u), opaque_u32(300u)));
  }
  if (want_bench(argc, argv, "queens")) {
    if (do_small) BENCH_U32("queens/small", 50, run_queens(opaque_u32(12u), opaque_u32(8u), opaque_u32(4096u)));
    if (do_big)   BENCH_U32("queens/big", 1, run_queens(opaque_u32(17u), opaque_u32(17u), opaque_u32(11730u)));
  }
  if (want_bench(argc, argv, "raytrace")) {
    if (do_small) BENCH_U32("raytrace/small", 200, run_raytrace(opaque_u32(4u), opaque_u32(32u)));
    if (do_big)   BENCH_U32("raytrace/big", 1, run_raytrace(opaque_u32(12u), opaque_u32(6000u)));
  }
  if (want_bench(argc, argv, "symreg")) {
    if (do_small) BENCH_U32("symreg/small", 200, run_symreg(opaque_u32(4u), opaque_u32(16u), opaque_u32(4u)));
    if (do_big)   BENCH_U32("symreg/big", 1, run_symreg(opaque_u32(18u), opaque_u32(110u), opaque_u32(32u)));
  }
  if (want_bench(argc, argv, "terrain")) {
    if (do_small) BENCH_U32("terrain/small", 200, run_terrain(opaque_u32(2u), opaque_u32(2u)));
    if (do_big)   BENCH_U32("terrain/big", 1, run_terrain(opaque_u32(16u), opaque_u32(5u)));
  }
  if (want_bench(argc, argv, "tree-bitonic")) {
    if (do_small) BENCH_U32("tree-bitonic/small", 500, run_tree_bitonic(opaque_u32(6u)));
    if (do_big)   BENCH_U32("tree-bitonic/big", 1, run_tree_bitonic(opaque_u32(23u)));
  }
  if (want_bench(argc, argv, "tree-matmul")) {
    if (do_small) BENCH_U32("tree-matmul/small", 200, run_tree_matmul(opaque_u32(3u), opaque_u32(2u), opaque_u32(3u)));
    if (do_big)   BENCH_U32("tree-matmul/big", 1, run_tree_matmul(opaque_u32(7u), opaque_u32(9u), opaque_u32(384u)));
  }
  if (want_bench(argc, argv, "tree-radix")) {
    if (do_small) BENCH_U32("tree-radix/small", 500, run_tree_radix(opaque_u32(6u)));
    if (do_big)   BENCH_U32("tree-radix/big", 1, run_tree_radix(opaque_u32(22u)));
  }
  return 0;
}
