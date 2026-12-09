// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumImageBlur32FFI

func m29fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m29fp_runST(f func() int) int { return f() }

func m29fp_peekOr(idx int, arr []int) int {
	if idx >= 0 && idx < len(arr) {
		return arr[idx]
	}
	return 0
}

func m29fp_poke(idx, val int, arr []int) {
	if idx >= 0 && idx < len(arr) {
		arr[idx] = val
	}
}

func m29fp_absInt(v int) int {
	if v < 0 {
		return 0 - v
	}
	return v
}

func m29fp_blurCols(x, xEnd, r0, r1, r2 int, src, dst []int) {
	if x >= xEnd {
		return
	}
	p00 := m29fp_peekOr(r0+x-1, src)
	p01 := m29fp_peekOr(r0+x, src)
	p02 := m29fp_peekOr(r0+x+1, src)
	p10 := m29fp_peekOr(r1+x-1, src)
	p11 := m29fp_peekOr(r1+x, src)
	p12 := m29fp_peekOr(r1+x+1, src)
	p20 := m29fp_peekOr(r2+x-1, src)
	p21 := m29fp_peekOr(r2+x, src)
	p22 := m29fp_peekOr(r2+x+1, src)
	v := (p00 + p01*2 + p02 + p10*2 + p11*4 + p12*2 + p20 + p21*2 + p22) / 16
	m29fp_poke(r1+x, v, dst)
	m29fp_blurCols(x+1, xEnd, r0, r1, r2, src, dst)
}

func m29fp_blurRows(y, yEnd, sz int, src, dst []int) {
	if y >= yEnd {
		return
	}
	m29fp_blurCols(1, sz-1, (y-1)*sz, y*sz, (y+1)*sz, src, dst)
	m29fp_blurRows(y+1, yEnd, sz, src, dst)
}

func m29fp_sobelCols(x, xEnd, r0, r1, r2, acc int, imgA []int) int {
	if x >= xEnd {
		return acc
	}
	p00 := m29fp_peekOr(r0+x-1, imgA)
	p01 := m29fp_peekOr(r0+x, imgA)
	p02 := m29fp_peekOr(r0+x+1, imgA)
	p10 := m29fp_peekOr(r1+x-1, imgA)
	p12 := m29fp_peekOr(r1+x+1, imgA)
	p20 := m29fp_peekOr(r2+x-1, imgA)
	p21 := m29fp_peekOr(r2+x, imgA)
	p22 := m29fp_peekOr(r2+x+1, imgA)
	gx := (p02 + p12*2 + p22) - (p00 + p10*2 + p20)
	gy := (p20 + p21*2 + p22) - (p00 + p01*2 + p02)
	mag := m29fp_absInt(gx) + m29fp_absInt(gy)
	return m29fp_sobelCols(x+1, xEnd, r0, r1, r2, m29fp_mod(acc*3+mag, 1000003), imgA)
}

func m29fp_sobelRows(y, yEnd, sz, acc int, imgA []int) int {
	if y >= yEnd {
		return acc
	}
	acc2 := m29fp_sobelCols(1, sz-1, (y-1)*sz, y*sz, (y+1)*sz, acc, imgA)
	return m29fp_sobelRows(y+1, yEnd, sz, acc2, imgA)
}

func m29fp_filterImage(sz int, img []int) int {
	return m29fp_runST(func() int {
		src := make([]int, len(img))
		copy(src, img)
		blur := make([]int, sz*sz)
		m29fp_blurRows(1, sz-1, sz, src, blur)
		return m29fp_sobelRows(1, sz-1, sz, 0, blur)
	})
}

func MakeAction(sz int) func() func(int) int {
	return func() func(int) int {
		total := sz * sz
		img := make([]int, total)
		for i := 0; i < total; i++ {
			img[i] = m29fp_mod(i*53+17, 256)
		}
		return func(count int) int {
			return m29fp_filterImage(count, img[:count*count])
		}
	}
}
