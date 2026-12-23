// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumNBody50FFICheatcode

import (
	"math"
)

type m27imp_body struct {
	x, y, z, vx, vy, vz, mass float64
}

func m27imp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		var init [24]m27imp_body
		for i := 0; i < 24; i++ {
			fi := float64(i + 1)
			init[i] = m27imp_body{
				x:    math.Sin(fi*0.7) * 2.5,
				y:    math.Cos(fi*1.1) * 2.5,
				z:    math.Sin(fi*1.7) * 1.2,
				vx:   math.Cos(fi*0.5) * 0.2,
				vy:   math.Sin(fi*0.9) * 0.2,
				vz:   math.Cos(fi*1.3) * 0.1,
				mass: 0.5 + float64(i%5)*0.25,
			}
		}
		return func(steps int) int {
			b := init
			const dt = 0.01
			for s := 0; s < steps; s++ {
				for i := 0; i < 24; i++ {
					bix, biy, biz := b[i].x, b[i].y, b[i].z
					bvx, bvy, bvz := b[i].vx, b[i].vy, b[i].vz
					bm := b[i].mass
					for j := i + 1; j < 24; j++ {
						dx := bix - b[j].x
						dy := biy - b[j].y
						dz := biz - b[j].z
						d2 := dx*dx + dy*dy + dz*dz + 0.01
						inv := 1.0 / math.Sqrt(d2)
						mag := dt * inv * inv * inv
						jm := b[j].mass * mag
						im := bm * mag
						bvx -= dx * jm
						bvy -= dy * jm
						bvz -= dz * jm
						b[j].vx += dx * im
						b[j].vy += dy * im
						b[j].vz += dz * im
					}
					b[i].vx, b[i].vy, b[i].vz = bvx, bvy, bvz
				}
				for i := 0; i < 24; i++ {
					b[i].x += dt * b[i].vx
					b[i].y += dt * b[i].vy
					b[i].z += dt * b[i].vz
				}
			}
			e := 0.0
			for i := 0; i < 24; i++ {
				ke := 0.5 * b[i].mass * (b[i].vx*b[i].vx + b[i].vy*b[i].vy + b[i].vz*b[i].vz)
				pos := math.Abs(b[i].x) + math.Abs(b[i].y) + math.Abs(b[i].z)
				e += ke + pos*0.01
			}
			return m27imp_mod(int(math.Floor(e*1000.0)), 1000003)
		}
	}
}
