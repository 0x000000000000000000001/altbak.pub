/* Single-core C (-O3) reference twin for Phase 5 scaling-bend2.
 * Uses the verbatim Bend 2 C kernels from bend/bench/runtime/{gameoflife,mandelbrot,merkle}/main.c
 * plus the exact IEEE-754 f64-wave witness, timed in-process with CLOCK_MONOTONIC.
 */
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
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

static __attribute__((noinline)) size_t opaque_size(size_t x) {
  __asm__ volatile("" : "+r"(x) : : "memory");
  return x;
}

/* ============================================================================
 * 1. Bend 2 gameoflife/main.c (verbatim kernel)
 * ============================================================================ */

typedef enum Cls { CLS_STILL, CLS_OSC, CLS_CHAOS } Cls;
typedef struct Census { uint32_t pop, still, osc, mix; } Census;

static uint32_t gol_b2u(uint32_t b) { return b ? 1u : 0u; }
static uint32_t gol_cell_get(uint32_t board, uint32_t r, uint32_t c) {
  return (board >> (((r & 3u) * 4u + (c & 3u)) & 31u)) & 1u;
}
static uint32_t gol_neighbor_count(uint32_t board, uint32_t r, uint32_t c) {
  return gol_cell_get(board, r - 1u, c - 1u) + gol_cell_get(board, r - 1u, c) +
         gol_cell_get(board, r - 1u, c + 1u) + gol_cell_get(board, r, c - 1u) +
         gol_cell_get(board, r, c + 1u) + gol_cell_get(board, r + 1u, c - 1u) +
         gol_cell_get(board, r + 1u, c) + gol_cell_get(board, r + 1u, c + 1u);
}
static uint32_t gol_step_cell(uint32_t board, uint32_t pos) {
  uint32_t r = pos >> 2u;
  uint32_t c = pos & 3u;
  uint32_t alive = gol_cell_get(board, r, c);
  uint32_t n = gol_neighbor_count(board, r, c);
  uint32_t next = (alive == 0u) ? gol_b2u(n == 3u) : gol_b2u((n == 2u) | (n == 3u));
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
static uint32_t gol_board_run(uint32_t n, uint32_t board) {
  if (n == 0u) return board;
  return gol_board_run(n - 1u, gol_board_step(board));
}
static uint32_t gol_board_popcount(uint32_t b) {
  uint32_t a = b - ((b >> 1u) & 21845u);
  uint32_t c = (a & 13107u) + ((a >> 2u) & 13107u);
  uint32_t d = (c + (c >> 4u)) & 3855u;
  return (d * 257u >> 8u) & 31u;
}
static Cls gol_board_classify(uint32_t b) {
  uint32_t n1 = gol_board_step(b);
  if (n1 == b) return CLS_STILL;
  return (gol_board_step(n1) == b) ? CLS_OSC : CLS_CHAOS;
}
static Census gol_chunk_run(uint32_t j, uint32_t i, uint32_t g, uint32_t pa,
                            uint32_t sa, uint32_t oa, uint32_t mx) {
  if (j == 0u) return (Census){pa, sa, oa, mx};
  uint32_t p = j - 1u;
  uint32_t bd = gol_board_run(g, ((i + p) * 2654435761u) & 65535u);
  uint32_t cd = (uint32_t)gol_board_classify(bd);
  return gol_chunk_run(p, i, g, pa + gol_board_popcount(bd), sa + gol_b2u(cd == 0u),
                       oa + gol_b2u(cd == 1u), (mx * 2654435761u) ^ bd);
}
static Census gol_census_zip(Census a, Census b) {
  return (Census){a.pop + b.pop, a.still + b.still, a.osc + b.osc,
                  a.mix * 2654435761u + b.mix};
}
static Census gol_batch_run(uint32_t d, uint32_t i, uint32_t g) {
  if (d == 0u) return gol_chunk_run(64u, i, g, 0u, 0u, 0u, 0u);
  Census a = gol_batch_run(d - 1u, i, g);
  Census b = gol_batch_run(d - 1u, i + (64u << (d - 1u)), g);
  return gol_census_zip(a, b);
}
static uint32_t __attribute__((noinline)) run_gameoflife(uint32_t size, uint32_t gens) {
  Census c = gol_batch_run(size, 0u, gens);
  return ((c.pop * 2654435761u + c.still) * 2654435761u + c.osc) * 2654435761u + c.mix;
}

/* ============================================================================
 * 2. Bend 2 mandelbrot/main.c (verbatim kernel)
 * ============================================================================ */

typedef struct { uint32_t h0, h1, h2, h3, h4, h5, h6, h7; } Hs;
typedef struct { uint32_t k0, k1, k2, k3, k4, k5, k6, k7; } Lut;

static uint32_t man_sel(uint32_t t, uint32_t x, uint32_t y) { return (t == 0u) ? x : y; }
static uint32_t man_asr8(uint32_t v) { return (uint32_t)((int32_t)v >> 8); }
static uint32_t man_mit(uint32_t n, uint32_t cr, uint32_t ci, uint32_t zr, uint32_t zi, uint32_t esc, uint32_t it) {
  if (n == 0u) return it;
  uint32_t r2 = man_asr8(zr * zr);
  uint32_t i2 = man_asr8(zi * zi);
  uint32_t e2 = esc | (r2 + i2 > 1024u);
  uint32_t nzr = r2 - i2 + cr;
  uint32_t nzi = man_asr8(2u * (zr * zi)) + ci;
  uint32_t sr = man_sel(e2, nzr, zr);
  uint32_t si = man_sel(e2, nzi, zi);
  return man_mit(n - 1u, cr, ci, sr, si, e2, it + (e2 == 0u));
}
static uint32_t man_pix(uint32_t id, uint32_t tn) {
  uint32_t cr = (id & 4095u) * 768u / 4096u - 512u;
  uint32_t ci = (id >> 12u) * 768u / 4096u - 384u;
  return man_mit(tn, cr, ci, 0u, 0u, 0u, 0u);
}
static uint32_t man_bkt(uint32_t it, uint32_t tn) {
  uint32_t bq = it * 8u / tn;
  return man_sel(bq > 7u, bq, 7u);
}
static Hs man_hchunk(uint32_t j, uint32_t i, uint32_t tn, uint32_t h0, uint32_t h1, uint32_t h2, uint32_t h3, uint32_t h4, uint32_t h5, uint32_t h6, uint32_t h7) {
  if (j == 0u) return (Hs){h0, h1, h2, h3, h4, h5, h6, h7};
  uint32_t p = j - 1u;
  uint32_t bk = man_bkt(man_pix(i + p, tn), tn);
  return man_hchunk(p, i, tn, h0 + (bk == 0u), h1 + (bk == 1u), h2 + (bk == 2u), h3 + (bk == 3u),
                    h4 + (bk == 4u), h5 + (bk == 5u), h6 + (bk == 6u), h7 + (bk == 7u));
}
static Hs man_hfold(uint32_t d, uint32_t i, uint32_t tn) {
  if (d == 0u) return man_hchunk(64u, i, tn, 0u, 0u, 0u, 0u, 0u, 0u, 0u, 0u);
  uint32_t p = d - 1u;
  Hs a = man_hfold(p, i, tn);
  Hs b = man_hfold(p, i + (64u << p), tn);
  return (Hs){a.h0 + b.h0, a.h1 + b.h1, a.h2 + b.h2, a.h3 + b.h3,
              a.h4 + b.h4, a.h5 + b.h5, a.h6 + b.h6, a.h7 + b.h7};
}
static uint32_t man_rcol(uint32_t d, uint32_t i, uint32_t tn, uint32_t k0, uint32_t k1, uint32_t k2, uint32_t k3, uint32_t k4, uint32_t k5, uint32_t k6, uint32_t k7) {
  if (d == 0u) {
    uint32_t it = man_pix(i, tn);
    uint32_t bk = man_bkt(it, tn);
    uint32_t col = (bk == 0u) * k0 + (bk == 1u) * k1 + (bk == 2u) * k2 + (bk == 3u) * k3 +
                   (bk == 4u) * k4 + (bk == 5u) * k5 + (bk == 6u) * k6 + (bk == 7u) * k7;
    return col * (i * 2654435761u + 1u) + it;
  }
  uint32_t p = d - 1u;
  return man_rcol(p, i, tn, k0, k1, k2, k3, k4, k5, k6, k7) +
         man_rcol(p, i + (1u << p), tn, k0, k1, k2, k3, k4, k5, k6, k7);
}
static uint32_t __attribute__((noinline)) run_mandelbrot(uint32_t hd, uint32_t tn) {
  Hs h = man_hfold(hd, 0u, tn);
  uint32_t c0 = h.h0, c1 = c0 + h.h1, c2 = c1 + h.h2, c3 = c2 + h.h3;
  uint32_t c4 = c3 + h.h4, c5 = c4 + h.h5, c6 = c5 + h.h6, c7 = c6 + h.h7;
  uint32_t k0 = c0 * 255u / c7, k1 = c1 * 255u / c7, k2 = c2 * 255u / c7, k3 = c3 * 255u / c7;
  uint32_t k4 = c4 * 255u / c7, k5 = c5 * 255u / c7, k6 = c6 * 255u / c7, k7 = c7 * 255u / c7;
  uint32_t m = ((((((k0 * 2654435761u + k1) * 2654435761u + k2) * 2654435761u + k3) *
                   2654435761u + k4) * 2654435761u + k5) * 2654435761u + k6) * 2654435761u + k7;
  uint32_t r = man_rcol(hd + 6u, 0u, tn, k0, k1, k2, k3, k4, k5, k6, k7);
  return m * 2654435761u + r;
}

/* ============================================================================
 * 3. Bend 2 merkle/main.c (verbatim kernel)
 * ============================================================================ */

static uint32_t mrk_round_key(uint32_t index) {
  static const uint16_t keys[22] = {
      256,   5394,  24957, 5208,  26905, 30690, 3209,  52443,
      61418, 20019, 30452, 22902, 61067, 56068, 17943, 62334,
      34740, 36554, 60827, 14930, 33321, 60772,
  };
  return keys[index < 21u ? index : 21u];
}
static uint32_t mrk_speck_run(uint32_t rounds, uint32_t index, uint32_t x, uint32_t y) {
#pragma clang loop unroll(full)
  while (rounds != 0u) {
    uint32_t next_x = (((((x >> 7) | (x << 9)) & 65535u) + y) & 65535u) ^ mrk_round_key(index);
    next_x &= 65535u;
    y = ((((y << 2) | (y >> 14)) & 65535u) ^ next_x) & 65535u;
    x = next_x;
    ++index;
    --rounds;
  }
  return x | (y << 16);
}
static uint32_t mrk_leaf_hash(uint32_t b) {
  uint32_t count = 30u, block = b * 30u, acc = b + 1u;
#pragma clang loop unroll_count(6)
  while (count != 0u) {
    uint32_t ct = mrk_speck_run(22u, 0u, block & 65535u, (block >> 16) & 65535u);
    acc = acc * 2654435761u + ct;
    ++block;
    --count;
  }
  return acc;
}
static uint32_t mrk_hash_join(uint32_t left, uint32_t right) {
  uint32_t h = left * 2654435761u ^ right;
  uint32_t h2 = (h + 2246822519u) * 2246822519u ^ (h >> 13);
  return h2 ^ (h2 >> 16);
}
static uint32_t mrk_hash_tree(uint32_t depth, uint32_t block) {
  if (depth == 0u) return mrk_leaf_hash(block);
  uint32_t l = mrk_hash_tree(depth - 1u, block);
  uint32_t r = mrk_hash_tree(depth - 1u, block + (1u << (depth - 1u)));
  return mrk_hash_join(l, r);
}
typedef enum MtTag { MT_LEAF, MT_NODE } MtTag;
typedef struct Mt { uint32_t tag, h, l, r; } Mt;
typedef struct MtArena { Mt *items; size_t length, capacity; } MtArena;
static uint32_t mt_push(MtArena *arena, Mt value) {
  if (arena->length == arena->capacity) {
    size_t n = arena->capacity ? arena->capacity * 2 : 64;
    Mt *p = realloc(arena->items, n * sizeof(*p));
    if (!p) exit(2);
    arena->items = p;
    arena->capacity = n;
  }
  uint32_t i = (uint32_t)arena->length++;
  arena->items[i] = value;
  return i;
}
static uint32_t mt_build(MtArena *a, uint32_t d, uint32_t b) {
  if (d == 0u) return mt_push(a, (Mt){MT_LEAF, mrk_leaf_hash(b), 0u, 0u});
  uint32_t l = mt_build(a, d - 1u, b);
  uint32_t r = mt_build(a, d - 1u, b + (1u << (d - 1u)));
  uint32_t h = mrk_hash_join(a->items[l].h, a->items[r].h);
  return mt_push(a, (Mt){MT_NODE, h, l, r});
}
static uint32_t mt_audit(const MtArena *a, uint32_t t) {
  Mt n = a->items[t];
  if (n.tag == MT_LEAF) return n.h;
  uint32_t x = mt_audit(a, n.l);
  uint32_t y = mt_audit(a, n.r);
  uint32_t m = mrk_hash_join(x, y);
  return m + (m ^ n.h);
}
typedef struct Path { uint32_t nil, side, sib, rest; } Path;
typedef struct PathArena { Path items[64]; size_t length; } PathArena;
static uint32_t path_gen(PathArena *a, uint32_t d, uint32_t k, uint32_t b) {
  if (d == 0u) {
    uint32_t i = (uint32_t)a->length++;
    a->items[i] = (Path){1u, 0u, 0u, 0u};
    return i;
  }
  uint32_t bit = (k >> (d - 1u)) & 1u;
  uint32_t half = 1u << (d - 1u);
  uint32_t sib = mrk_hash_tree(d - 1u, bit == 0u ? b + half : b);
  uint32_t rest = path_gen(a, d - 1u, k, bit == 0u ? b : b + half);
  uint32_t i = (uint32_t)a->length++;
  a->items[i] = (Path){0u, bit, sib, rest};
  return i;
}
static uint32_t path_verify(const PathArena *a, uint32_t p, uint32_t lh) {
  Path n = a->items[p];
  if (n.nil) return lh;
  uint32_t hh = path_verify(a, n.rest, lh);
  return n.side == 0u ? mrk_hash_join(hh, n.sib) : mrk_hash_join(n.sib, hh);
}
static uint32_t __attribute__((noinline)) run_merkle(uint32_t d, uint32_t probe) {
  MtArena arena = {0};
  arena.capacity = (2u << d) - 1u;
  arena.items = malloc(arena.capacity * sizeof(Mt));
  if (!arena.items) exit(2);
  PathArena paths = {0};
  uint32_t tree = mt_build(&arena, d, 0u);
  uint32_t root = mt_audit(&arena, tree);
  uint32_t prf = path_gen(&paths, d, probe, 0u);
  uint32_t verified = path_verify(&paths, prf, mrk_leaf_hash(probe));
  free(arena.items);
  return mrk_hash_join(root, verified);
}

/* ============================================================================
 * 4. CPU-favorable witness: exact IEEE-754 f64-wave
 * ============================================================================ */

static double f64_step(double x0) {
  double x = x0;
  for (int n = 0; n < 32; n++) {
    x = x * 0.5 + (x0 + 0.5) / (x + 1.25);
  }
  return x;
}
static int32_t __attribute__((noinline)) run_f64_wave(const double *xs, size_t n) {
  double s = 0.0;
  for (size_t i = 0; i < n; i++) {
    s += f64_step(xs[i]);
  }
  double avg = s / (double)n;
  return (int32_t)(avg * 100000000.0);
}

static double *mk_wave(size_t n) {
  double *arr = malloc(n * sizeof(double));
  if (!arr) exit(2);
  for (size_t i = 0; i < n; i++) {
    arr[i] = (double)(i % 997u) / 997.0;
  }
  return arr;
}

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

#define BENCH_I32(label, iters, expr) do { \
  int32_t first = (expr); \
  g_sink ^= (uint32_t)first; \
  double t0 = now_us(); \
  int32_t acc = first; \
  for (int _k = 0; _k < (iters); _k++) { \
    acc = (expr); \
    g_sink ^= (uint32_t)acc; \
  } \
  double t1 = now_us(); \
  printf("%s|%d|%.6f\n", (label), first, (t1 - t0) / (double)(iters)); \
  fflush(stdout); \
} while (0)

int main(void) {
  double *f100 = mk_wave(100);
  double *f10k = mk_wave(10000);
  double *f500k = mk_wave(500000);

  BENCH_U32("gameoflife/small", 500, run_gameoflife(opaque_u32(1u), opaque_u32(2u)));
  BENCH_U32("gameoflife/mid", 5, run_gameoflife(opaque_u32(11u), opaque_u32(32u)));
  BENCH_U32("gameoflife/big", 1, run_gameoflife(opaque_u32(18u), opaque_u32(32u)));

  BENCH_U32("mandelbrot/small", 500, run_mandelbrot(opaque_u32(2u), opaque_u32(7u)));
  BENCH_U32("mandelbrot/mid", 5, run_mandelbrot(opaque_u32(11u), opaque_u32(51u)));
  BENCH_U32("mandelbrot/big", 1, run_mandelbrot(opaque_u32(18u), opaque_u32(51u)));

  BENCH_U32("merkle/small", 500, run_merkle(opaque_u32(4u), opaque_u32(13u)));
  BENCH_U32("merkle/mid", 10, run_merkle(opaque_u32(12u), opaque_u32(1337u)));
  BENCH_U32("merkle/big", 1, run_merkle(opaque_u32(22u), opaque_u32(1337u)));

  BENCH_I32("f64-wave/small", 500, run_f64_wave(f100, opaque_size(100)));
  BENCH_I32("f64-wave/mid", 30, run_f64_wave(f10k, opaque_size(10000)));
  BENCH_I32("f64-wave/big", 3, run_f64_wave(f500k, opaque_size(500000)));

  free(f100);
  free(f10k);
  free(f500k);
  return 0;
}
