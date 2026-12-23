package Bench

import (
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"time"
)

var (
	benchmarkEpoch = time.Now()
	benchMemstats  = os.Getenv("POLYPURS_MEMSTATS") == "1"
	lastMemAct     func() int
	lastMemIters   int
	memstatsIndex  int
)

func BenchNow() float64 {
	return float64(time.Since(benchmarkEpoch).Nanoseconds()) / 1e3
}

func FormatNumber(n float64) string {
	if benchMemstats && lastMemAct != nil {
		act := lastMemAct
		probe := lastMemIters
		lastMemAct = nil
		if probe > 32 {
			probe = 32
		}
		if probe < 1 {
			probe = 1
		}
		var m1, m2 runtime.MemStats
		runtime.ReadMemStats(&m1)
		for i := 0; i < probe; i++ {
			r := act()
			atomic.StoreInt64(&benchmarkResult, int64(r))
		}
		runtime.ReadMemStats(&m2)
		bytesPerOp := (m2.TotalAlloc - m1.TotalAlloc) / uint64(probe)
		allocsPerOp := (m2.Mallocs - m1.Mallocs) / uint64(probe)
		fmt.Fprintf(os.Stderr, "POLYPURS_MEMSTATS %d %d %d\n", memstatsIndex, bytesPerOp, allocsPerOp)
		memstatsIndex++
	}
	return fmt.Sprintf("%.6f", n)
}

func Opaque(a interface{}) func() interface{} {
	return func() interface{} {
		return opaqueValue(a)
	}
}

// Keep benchmark inputs opaque to the Go compiler without constraining kernels.
//
//go:noinline
func opaqueValue(a interface{}) interface{} {
	return a
}

var benchmarkResult int64

func MeasureBatch(iterations int, expected int, act func() int) func() float64 {
	return func() float64 {
		result := 0
		start := time.Now()
		for i := 0; i < iterations; i++ {
			result = act()
			atomic.StoreInt64(&benchmarkResult, int64(result))
		}
		elapsed := float64(time.Since(start).Nanoseconds()) / 1e3
		if result != expected {
			panic("Unstable benchmark result")
		}
		if benchMemstats {
			lastMemAct = act
			lastMemIters = iterations
		}
		return elapsed / float64(iterations)
	}
}
