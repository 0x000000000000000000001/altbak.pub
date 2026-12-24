# FP-style native Python implementation; preparation is outside the timed action.

from typing import Callable, Sequence


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(size: int) -> Callable[[int], int]:
    def _run_st(f: Callable[[], int]) -> int:
        return f()

    def _peek_or(idx: int, arr: Sequence[int]) -> int:
        return arr[idx] if 0 <= idx < len(arr) else 0

    def _poke(idx: int, val: int, arr: list[int]) -> None:
        if 0 <= idx < len(arr):
            arr[idx] = val

    def _blur_cols(
        x: int, x_end: int, r0: int, r1: int, r2: int, src: Sequence[int], dst: list[int]
    ) -> None:
        if x >= x_end:
            return
        p00 = _peek_or(r0 + x - 1, src)
        p01 = _peek_or(r0 + x, src)
        p02 = _peek_or(r0 + x + 1, src)
        p10 = _peek_or(r1 + x - 1, src)
        p11 = _peek_or(r1 + x, src)
        p12 = _peek_or(r1 + x + 1, src)
        p20 = _peek_or(r2 + x - 1, src)
        p21 = _peek_or(r2 + x, src)
        p22 = _peek_or(r2 + x + 1, src)
        v = (p00 + p01 * 2 + p02 + p10 * 2 + p11 * 4 + p12 * 2 + p20 + p21 * 2 + p22) >> 4
        _poke(r1 + x, v, dst)
        _blur_cols(x + 1, x_end, r0, r1, r2, src, dst)

    def _blur_rows(y: int, y_end: int, sz: int, src: Sequence[int], dst: list[int]) -> None:
        if y >= y_end:
            return
        _blur_cols(1, sz - 1, (y - 1) * sz, y * sz, (y + 1) * sz, src, dst)
        _blur_rows(y + 1, y_end, sz, src, dst)

    def _sobel_cols(
        x: int, x_end: int, r0: int, r1: int, r2: int, acc: int, img_a: Sequence[int]
    ) -> int:
        if x >= x_end:
            return acc
        p00 = _peek_or(r0 + x - 1, img_a)
        p01 = _peek_or(r0 + x, img_a)
        p02 = _peek_or(r0 + x + 1, img_a)
        p10 = _peek_or(r1 + x - 1, img_a)
        p12 = _peek_or(r1 + x + 1, img_a)
        p20 = _peek_or(r2 + x - 1, img_a)
        p21 = _peek_or(r2 + x, img_a)
        p22 = _peek_or(r2 + x + 1, img_a)
        gx = (p02 + p12 * 2 + p22) - (p00 + p10 * 2 + p20)
        gy = (p20 + p21 * 2 + p22) - (p00 + p01 * 2 + p02)
        mag = abs(gx) + abs(gy)
        return _sobel_cols(x + 1, x_end, r0, r1, r2, (acc * 3 + mag) % 1000003, img_a)

    def _sobel_rows(y: int, y_end: int, sz: int, acc: int, img_a: Sequence[int]) -> int:
        if y >= y_end:
            return acc
        acc2 = _sobel_cols(1, sz - 1, (y - 1) * sz, y * sz, (y + 1) * sz, acc, img_a)
        return _sobel_rows(y + 1, y_end, sz, acc2, img_a)

    def _filter_image(sz: int, img: Sequence[int]) -> int:
        def _body() -> int:
            blur = [0] * (sz * sz)
            _blur_rows(1, sz - 1, sz, img, blur)
            return _sobel_rows(1, sz - 1, sz, 0, blur)

        return _run_st(_body)

    total = max(0, size) * max(0, size)
    img0 = tuple((i * 53 + 17) % 256 for i in range(total))

    def _run(count: int) -> int:
        ct = count * count
        sliced = img0 if ct == len(img0) else img0[: max(0, ct)]
        return _i32(_filter_image(count, sliced))

    return _run
