package ffi

import (
	"fmt"
	"sync/atomic"
	"time"
)

var benchmarkEpoch = time.Now()
var benchmarkResult int64

func BenchNow() float64 {
	return float64(time.Since(benchmarkEpoch).Nanoseconds()) / 1e3
}

func FormatNumber(n float64) string {
	return fmt.Sprintf("%.6f", n)
}

//go:noinline
func Opaque[A any](a A) A {
	return a
}

func MeasureBatch(count int, expected int, action func() int) float64 {
	result := 0
	start := time.Now()
	for range count {
		result = action()
		atomic.StoreInt64(&benchmarkResult, int64(result))
	}
	elapsed := float64(time.Since(start).Nanoseconds()) / 1e3
	if result != expected {
		panic("Unstable benchmark result")
	}
	return elapsed / float64(count)
}
