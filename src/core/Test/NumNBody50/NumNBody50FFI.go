// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumNBody50FFI

import (
	"math"
)

type m27fp_body struct {
	x, y, z, vx, vy, vz, mass float64
}

func m27fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m27fp_runST(f func() float64) float64 { return f() }

func m27fp_peekBody(i int, arr []m27fp_body) m27fp_body {
	if i >= 0 && i < len(arr) {
		return arr[i]
	}
	return m27fp_body{mass: 1.0}
}

func m27fp_pokeBody(i int, b m27fp_body, arr []m27fp_body) {
	if i >= 0 && i < len(arr) {
		arr[i] = b
	}
}

func m27fp_pairInner(dt float64, j, n int, bi m27fp_body, bodies []m27fp_body) m27fp_body {
	if j >= n {
		return bi
	}
	bj := m27fp_peekBody(j, bodies)
	dx := bi.x - bj.x
	dy := bi.y - bj.y
	dz := bi.z - bj.z
	d2 := dx*dx + dy*dy + dz*dz + 0.01
	invDist := 1.0 / math.Sqrt(d2)
	mag := dt * invDist * invDist * invDist
	bi2 := m27fp_body{
		x:    bi.x,
		y:    bi.y,
		z:    bi.z,
		vx:   bi.vx - dx*bj.mass*mag,
		vy:   bi.vy - dy*bj.mass*mag,
		vz:   bi.vz - dz*bj.mass*mag,
		mass: bi.mass,
	}
	bj2 := m27fp_body{
		x:    bj.x,
		y:    bj.y,
		z:    bj.z,
		vx:   bj.vx + dx*bi.mass*mag,
		vy:   bj.vy + dy*bi.mass*mag,
		vz:   bj.vz + dz*bi.mass*mag,
		mass: bj.mass,
	}
	m27fp_pokeBody(j, bj2, bodies)
	return m27fp_pairInner(dt, j+1, n, bi2, bodies)
}

func m27fp_pairOuter(dt float64, i, n int, bodies []m27fp_body) {
	if i >= n {
		return
	}
	bi := m27fp_peekBody(i, bodies)
	bi2 := m27fp_pairInner(dt, i+1, n, bi, bodies)
	m27fp_pokeBody(i, bi2, bodies)
	m27fp_pairOuter(dt, i+1, n, bodies)
}

func m27fp_advance(dt float64, i, n int, bodies []m27fp_body) {
	if i >= n {
		return
	}
	b := m27fp_peekBody(i, bodies)
	b2 := m27fp_body{
		x:    b.x + dt*b.vx,
		y:    b.y + dt*b.vy,
		z:    b.z + dt*b.vz,
		vx:   b.vx,
		vy:   b.vy,
		vz:   b.vz,
		mass: b.mass,
	}
	m27fp_pokeBody(i, b2, bodies)
	m27fp_advance(dt, i+1, n, bodies)
}

func m27fp_stepLoop(dt float64, s, maxS, n int, bodies []m27fp_body) {
	if s >= maxS {
		return
	}
	m27fp_pairOuter(dt, 0, n, bodies)
	m27fp_advance(dt, 0, n, bodies)
	m27fp_stepLoop(dt, s+1, maxS, n, bodies)
}

func m27fp_energy(i, n int, acc float64, bodies []m27fp_body) float64 {
	if i >= n {
		return acc
	}
	b := m27fp_peekBody(i, bodies)
	ke := 0.5 * b.mass * (b.vx*b.vx + b.vy*b.vy + b.vz*b.vz)
	pos := math.Abs(b.x) + math.Abs(b.y) + math.Abs(b.z)
	return m27fp_energy(i+1, n, acc+ke+pos*0.01, bodies)
}

func m27fp_stepNBody(dt float64, steps int, initial []m27fp_body) float64 {
	return m27fp_runST(func() float64 {
		n := len(initial)
		bodies := make([]m27fp_body, n)
		copy(bodies, initial)
		m27fp_stepLoop(dt, 0, steps, n, bodies)
		return m27fp_energy(0, n, 0.0, bodies)
	})
}

func m27fp_mkBodies(n int) []m27fp_body {
	out := make([]m27fp_body, n)
	for i := 0; i < n; i++ {
		fi := float64(i + 1)
		out[i] = m27fp_body{
			x:    math.Sin(fi*0.7) * 2.5,
			y:    math.Cos(fi*1.1) * 2.5,
			z:    math.Sin(fi*1.7) * 1.2,
			vx:   math.Cos(fi*0.5) * 0.2,
			vy:   math.Sin(fi*0.9) * 0.2,
			vz:   math.Cos(fi*1.3) * 0.1,
			mass: 0.5 + float64(m27fp_mod(i, 5))*0.25,
		}
	}
	return out
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		bodies0 := m27fp_mkBodies(24)
		return func(steps int) int {
			e := m27fp_stepNBody(0.01, steps, bodies0)
			return m27fp_mod(int(math.Floor(e*1000.0)), 1000003)
		}
	}
}
