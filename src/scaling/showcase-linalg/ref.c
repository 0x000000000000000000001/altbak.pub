#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <time.h>

static double now_us(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (double)ts.tv_sec * 1e6 + (double)ts.tv_nsec * 1e-3;
}

static volatile int32_t g_sink = 0;

static inline const void *opaque_ptr(const void *p) {
    __asm__ volatile("" : "+r"(p));
    return p;
}

static int32_t euclid_mod(int32_t a, int32_t b) {
    int32_t r = a % b;
    return r < 0 ? r + b : r;
}

static int32_t *mk_int_vec(int32_t mul, int32_t off, int n) {
    int32_t *v = (int32_t *)malloc((size_t)n * sizeof(int32_t));
    for (int i = 0; i < n; i++) v[i] = euclid_mod(i * mul + off, 15) - 7;
    return v;
}

static double *mk_f64_vec(int32_t mul, int32_t off, int n) {
    double *v = (double *)malloc((size_t)n * sizeof(double));
    for (int i = 0; i < n; i++) v[i] = (double)(euclid_mod(i * mul + off, 21) - 10) * 0.0625;
    return v;
}

static float *mk_f32_vec(int32_t mul, int32_t off, int n) {
    float *v = (float *)malloc((size_t)n * sizeof(float));
    for (int i = 0; i < n; i++) v[i] = (float)((double)(euclid_mod(i * mul + off, 21) - 10) * 0.0625);
    return v;
}

static int32_t *mk_mat_int(int32_t mul, int32_t off, int n) {
    int nn = n * n;
    int32_t *v = (int32_t *)malloc((size_t)nn * sizeof(int32_t));
    for (int i = 0; i < nn; i++) v[i] = euclid_mod(i * mul + off, 11) - 5;
    return v;
}

static double *mk_mat_f64(int32_t mul, int32_t off, int n) {
    int nn = n * n;
    double *v = (double *)malloc((size_t)nn * sizeof(double));
    for (int i = 0; i < nn; i++) v[i] = (double)(euclid_mod(i * mul + off, 11) - 5) * 0.25;
    return v;
}

static float *mk_mat_f32(int32_t mul, int32_t off, int n) {
    int nn = n * n;
    float *v = (float *)malloc((size_t)nn * sizeof(float));
    for (int i = 0; i < nn; i++) v[i] = (float)((double)(euclid_mod(i * mul + off, 11) - 5) * 0.25);
    return v;
}

__attribute__((noinline))
static int32_t run_dot_int(const int32_t *a, const int32_t *b, int n) {
    int32_t acc = 0;
    for (int i = 0; i < n; i++) acc = (int32_t)((uint32_t)acc + (uint32_t)(a[i] * b[i]));
    return acc;
}

static double cheb16_f64(double x) {
    double two_x = 2.0 * x;
    double tp = 1.0, tc = x;
    for (int k = 0; k < 15; k++) {
        double tn = two_x * tc - tp;
        tp = tc;
        tc = tn;
    }
    return tc;
}

__attribute__((noinline))
static int32_t run_vec_f64(const double *xs, const double *ys, int n) {
    double d = 0.0;
    for (int i = 0; i < n; i++) {
        double z = 0.5 * xs[i] + ys[i];
        double w = cheb16_f64(z);
        d += w * xs[i];
    }
    return (int32_t)(d * 1000.0);
}

static float cheb16_f32(float x) {
    float two_x = 2.0f * x;
    float tp = 1.0f, tc = x;
    for (int k = 0; k < 15; k++) {
        float tn = two_x * tc - tp;
        tp = tc;
        tc = tn;
    }
    return tc;
}

__attribute__((noinline))
static int32_t run_vec_f32(const float *xs, const float *ys, int n) {
    double s = 0.0;
    for (int i = 0; i < n; i++) {
        float z = 0.5f * xs[i] + ys[i];
        float w = cheb16_f32(z);
        s += (double)w;
    }
    return (int32_t)(s * 1000.0);
}

__attribute__((noinline))
static int32_t run_matmul_int(const int32_t *a, const int32_t *b, int n) {
    int32_t total = 0;
    for (int r = 0; r < n; r++) {
        const int32_t *ar = a + r * n;
        for (int c = 0; c < n; c++) {
            int32_t acc = 0;
            for (int k = 0; k < n; k++) acc += ar[k] * b[k * n + c];
            total += acc;
        }
    }
    return total;
}

__attribute__((noinline))
static int32_t run_matmul_f64(const double *a, const double *b, int n) {
    double total = 0.0;
    for (int r = 0; r < n; r++) {
        const double *ar = a + r * n;
        for (int c = 0; c < n; c++) {
            double acc = 0.0;
            for (int k = 0; k < n; k++) acc += ar[k] * b[k * n + c];
            total += acc;
        }
    }
    return (int32_t)(total * 16.0);
}

__attribute__((noinline))
static int32_t run_matmul_f32(const float *a, const float *b, int n) {
    double total = 0.0;
    for (int r = 0; r < n; r++) {
        const float *ar = a + r * n;
        for (int c = 0; c < n; c++) {
            float acc = 0.0f;
            for (int k = 0; k < n; k++) acc += ar[k] * b[k * n + c];
            total += (double)acc;
        }
    }
    return (int32_t)(total * 16.0);
}

#define BENCH(label, iters, expr) do { \
    int32_t first = (expr); \
    g_sink ^= first; \
    int _n = (iters); \
    double t0 = now_us(); \
    for (int _it = 0; _it < _n; _it++) { \
        int32_t _v = (expr); \
        g_sink ^= _v; \
        __asm__ volatile("" : : "r"(_v) : "memory"); \
    } \
    double t1 = now_us(); \
    printf("%s|%d|%.4f\n", (label), first, (t1 - t0) / (double)_n); \
} while (0)

int main(void) {
    int32_t *diAs = mk_int_vec(17, 3, 256), *diBs = mk_int_vec(29, 5, 256);
    int32_t *diAm = mk_int_vec(17, 3, 65536), *diBm = mk_int_vec(29, 5, 65536);
    int32_t *diAb = mk_int_vec(17, 3, 4194304), *diBb = mk_int_vec(29, 5, 4194304);

    double *vf64As = mk_f64_vec(19, 3, 256), *vf64Bs = mk_f64_vec(23, 7, 256);
    double *vf64Am = mk_f64_vec(19, 3, 32768), *vf64Bm = mk_f64_vec(23, 7, 32768);
    double *vf64Ab = mk_f64_vec(19, 3, 1048576), *vf64Bb = mk_f64_vec(23, 7, 1048576);

    float *vf32As = mk_f32_vec(19, 3, 256), *vf32Bs = mk_f32_vec(23, 7, 256);
    float *vf32Am = mk_f32_vec(19, 3, 32768), *vf32Bm = mk_f32_vec(23, 7, 32768);
    float *vf32Ab = mk_f32_vec(19, 3, 1048576), *vf32Bb = mk_f32_vec(23, 7, 1048576);

    int32_t *miAs = mk_mat_int(13, 7, 16), *miBs = mk_mat_int(19, 3, 16);
    int32_t *miAm = mk_mat_int(13, 7, 128), *miBm = mk_mat_int(19, 3, 128);
    int32_t *miAb = mk_mat_int(13, 7, 512), *miBb = mk_mat_int(19, 3, 512);

    double *m64As = mk_mat_f64(13, 7, 16), *m64Bs = mk_mat_f64(19, 3, 16);
    double *m64Am = mk_mat_f64(13, 7, 128), *m64Bm = mk_mat_f64(19, 3, 128);
    double *m64Ab = mk_mat_f64(13, 7, 512), *m64Bb = mk_mat_f64(19, 3, 512);

    float *m32As = mk_mat_f32(13, 7, 16), *m32Bs = mk_mat_f32(19, 3, 16);
    float *m32Am = mk_mat_f32(13, 7, 128), *m32Bm = mk_mat_f32(19, 3, 128);
    float *m32Ab = mk_mat_f32(13, 7, 512), *m32Bb = mk_mat_f32(19, 3, 512);

    BENCH("dot-int/small", 5000, run_dot_int((const int32_t *)opaque_ptr(diAs), (const int32_t *)opaque_ptr(diBs), 256));
    BENCH("dot-int/mid", 50, run_dot_int((const int32_t *)opaque_ptr(diAm), (const int32_t *)opaque_ptr(diBm), 65536));
    BENCH("dot-int/big", 5, run_dot_int((const int32_t *)opaque_ptr(diAb), (const int32_t *)opaque_ptr(diBb), 4194304));

    BENCH("vec-f64/small", 500, run_vec_f64((const double *)opaque_ptr(vf64As), (const double *)opaque_ptr(vf64Bs), 256));
    BENCH("vec-f64/mid", 10, run_vec_f64((const double *)opaque_ptr(vf64Am), (const double *)opaque_ptr(vf64Bm), 32768));
    BENCH("vec-f64/big", 1, run_vec_f64((const double *)opaque_ptr(vf64Ab), (const double *)opaque_ptr(vf64Bb), 1048576));

    BENCH("vec-f32/small", 500, run_vec_f32((const float *)opaque_ptr(vf32As), (const float *)opaque_ptr(vf32Bs), 256));
    BENCH("vec-f32/mid", 10, run_vec_f32((const float *)opaque_ptr(vf32Am), (const float *)opaque_ptr(vf32Bm), 32768));
    BENCH("vec-f32/big", 1, run_vec_f32((const float *)opaque_ptr(vf32Ab), (const float *)opaque_ptr(vf32Bb), 1048576));

    BENCH("matmul-int/small", 500, run_matmul_int((const int32_t *)opaque_ptr(miAs), (const int32_t *)opaque_ptr(miBs), 16));
    BENCH("matmul-int/mid", 5, run_matmul_int((const int32_t *)opaque_ptr(miAm), (const int32_t *)opaque_ptr(miBm), 128));
    BENCH("matmul-int/big", 1, run_matmul_int((const int32_t *)opaque_ptr(miAb), (const int32_t *)opaque_ptr(miBb), 512));

    BENCH("matmul-f64/small", 500, run_matmul_f64((const double *)opaque_ptr(m64As), (const double *)opaque_ptr(m64Bs), 16));
    BENCH("matmul-f64/mid", 5, run_matmul_f64((const double *)opaque_ptr(m64Am), (const double *)opaque_ptr(m64Bm), 128));
    BENCH("matmul-f64/big", 1, run_matmul_f64((const double *)opaque_ptr(m64Ab), (const double *)opaque_ptr(m64Bb), 512));

    BENCH("matmul-f32/small", 500, run_matmul_f32((const float *)opaque_ptr(m32As), (const float *)opaque_ptr(m32Bs), 16));
    BENCH("matmul-f32/mid", 5, run_matmul_f32((const float *)opaque_ptr(m32Am), (const float *)opaque_ptr(m32Bm), 128));
    BENCH("matmul-f32/big", 1, run_matmul_f32((const float *)opaque_ptr(m32Ab), (const float *)opaque_ptr(m32Bb), 512));

    return 0;
}
